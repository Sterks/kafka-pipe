// Package api exposes the control-plane HTTP surface: connector listing,
// lifecycle control, config get/patch (with live vs structural classification)
// and a realtime SSE metrics stream.
package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/Sterks/kafka-pipe/internal/confdiff"
	"github.com/Sterks/kafka-pipe/internal/logbuf"
	"github.com/Sterks/kafka-pipe/internal/metrics"
	"github.com/Sterks/kafka-pipe/internal/supervisor"
)

// liveKeyPrefixes are config key paths that can be applied via a fast,
// connector-local restart. Anything else is "structural" and requires explicit
// opt-in because it may rebuild replication slots, consumer groups, etc.
var liveKeyPrefixes = []string{
	"pg:skip.delete",
	"kafka:batch:",
	"kafka:topic:routes",
	"routes",
}

// Server wires the supervisor, metrics and log buffer into HTTP handlers.
type Server struct {
	base    context.Context // base ctx for lifecycle ops (outlives requests)
	mgr     *supervisor.Manager
	sup     *supervisor.Supervisor
	reg     *metrics.Registry
	logs *logbuf.Buffer // may be nil
}

func New(base context.Context, mgr *supervisor.Manager, reg *metrics.Registry, logs *logbuf.Buffer) *Server {
	return &Server{base: base, mgr: mgr, sup: mgr.Sup(), reg: reg, logs: logs}
}

// ConnectorView merges lifecycle status, cumulative metrics and live rates.
type ConnectorView struct {
	supervisor.ConnectorStatus
	Metrics metrics.Snapshot `json:"metrics"`
	Rates   metrics.Rates    `json:"rates"`
}

// Register mounts API routes on mux (Go 1.22 method+path patterns).
func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/connectors", s.listConnectors)
	mux.HandleFunc("POST /api/connectors", s.createConnector)
	mux.HandleFunc("GET /api/connectors/{name}", s.getConnector)
	mux.HandleFunc("DELETE /api/connectors/{name}", s.deleteConnector)
	mux.HandleFunc("GET /api/connectors/{name}/config", s.getConfig)
	mux.HandleFunc("PATCH /api/connectors/{name}/config", s.patchConfig)
	mux.HandleFunc("POST /api/connectors/{name}/start", s.lifecycle("start"))
	mux.HandleFunc("POST /api/connectors/{name}/stop", s.lifecycle("stop"))
	mux.HandleFunc("POST /api/connectors/{name}/restart", s.lifecycle("restart"))
	mux.HandleFunc("GET /api/templates", s.listTemplates)
	mux.HandleFunc("GET /api/stream", s.stream)
	mux.HandleFunc("GET /api/logs", s.recentLogs)
	mux.HandleFunc("GET /api/logs/stream", s.logStream)
}

// createConnector persists and starts a new connector from a YAML body.
func (s *Server) createConnector(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "read body: "+err.Error())
		return
	}
	name, class, err := s.mgr.Create(s.base, body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"name": name, "class": class})
}

// deleteConnector stops and removes a connector and its config file.
func (s *Server) deleteConnector(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if _, ok := s.sup.Status(name); !ok {
		writeError(w, http.StatusNotFound, "unknown connector "+name)
		return
	}
	if err := s.mgr.Delete(name); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": name})
}

func (s *Server) views(rates map[string]metrics.Rates) []ConnectorView {
	statuses := s.sup.Snapshot()
	snaps := s.reg.Snapshot()
	out := make([]ConnectorView, 0, len(statuses))
	for _, st := range statuses {
		out = append(out, ConnectorView{
			ConnectorStatus: st,
			Metrics:         snaps[st.Name],
			Rates:           rates[st.Name],
		})
	}
	return out
}

func (s *Server) listConnectors(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.views(nil))
}

func (s *Server) getConnector(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	st, ok := s.sup.Status(name)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown connector "+name)
		return
	}
	snaps := s.reg.Snapshot()
	writeJSON(w, http.StatusOK, ConnectorView{ConnectorStatus: st, Metrics: snaps[name]})
}

func (s *Server) getConfig(w http.ResponseWriter, r *http.Request) {
	raw, ok := s.sup.Config(r.PathValue("name"))
	if !ok {
		writeError(w, http.StatusNotFound, "unknown connector "+r.PathValue("name"))
		return
	}
	w.Header().Set("Content-Type", "application/yaml")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

// patchConfig classifies the diff. Live-only changes are applied via a fast
// connector-local restart. Structural changes return 409 unless ?restart=true.
func (s *Server) patchConfig(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	old, ok := s.sup.Config(name)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown connector "+name)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "read body: "+err.Error())
		return
	}

	changed, err := confdiff.Changed(old, body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid config: "+err.Error())
		return
	}
	if len(changed) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"applied": false, "reason": "no changes"})
		return
	}

	structural := structuralKeys(changed)
	force := r.URL.Query().Get("restart") == "true"
	if len(structural) > 0 && !force {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":           "structural changes require restart",
			"structural_keys": structural,
			"changed":         changed,
			"hint":            "resend with ?restart=true to apply via connector restart",
		})
		return
	}

	if err := s.mgr.Update(s.base, name, body, len(structural) > 0); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"applied":     true,
		"changed":     changed,
		"structural":  structural,
		"applied_via": "connector-restart",
	})
}

func (s *Server) lifecycle(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		var err error
		switch action {
		case "start":
			err = s.sup.Start(s.base, name)
		case "stop":
			err = s.sup.Stop(name)
		case "restart":
			err = s.sup.Restart(s.base, name)
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		st, _ := s.sup.Status(name)
		writeJSON(w, http.StatusOK, st)
	}
}

func structuralKeys(changed []string) []string {
	var structural []string
	for _, key := range changed {
		if !isLive(key) {
			structural = append(structural, key)
		}
	}
	return structural
}

func isLive(key string) bool {
	for _, p := range liveKeyPrefixes {
		if key == p || strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
