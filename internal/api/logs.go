package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Sterks/kafka-pipe/internal/logbuf"
)

const defaultLogLimit = 300

// recentLogs returns the recent log backlog, optionally filtered by connector
// and minimum level. Query: ?limit=&connector=&level=.
func (s *Server) recentLogs(w http.ResponseWriter, r *http.Request) {
	if s.logs == nil {
		writeJSON(w, http.StatusOK, []logbuf.Entry{})
		return
	}
	limit := defaultLogLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	entries := s.logs.Recent(limit, r.URL.Query().Get("connector"), r.URL.Query().Get("level"))
	writeJSON(w, http.StatusOK, entries)
}

// logStream is an SSE feed of log entries: the recent backlog first, then live
// tail. Query filters: ?connector=&level=.
func (s *Server) logStream(w http.ResponseWriter, r *http.Request) {
	if s.logs == nil {
		writeError(w, http.StatusServiceUnavailable, "log buffer unavailable")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	connector := r.URL.Query().Get("connector")
	level := r.URL.Query().Get("level")

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	feed, cancel := s.logs.Subscribe()
	defer cancel()

	// Replay backlog so the client renders immediately.
	for _, e := range s.logs.Recent(defaultLogLimit, connector, level) {
		if !writeLogEvent(w, e) {
			return
		}
	}
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case e, ok := <-feed:
			if !ok {
				return
			}
			if connector != "" && e.Connector != connector {
				continue
			}
			if !levelAtLeast(e.Level, level) {
				continue
			}
			if !writeLogEvent(w, e) {
				return
			}
			flusher.Flush()
		}
	}
}

func writeLogEvent(w http.ResponseWriter, e logbuf.Entry) bool {
	data, err := json.Marshal(e)
	if err != nil {
		return true // skip a bad entry, keep the stream alive
	}
	_, err = fmt.Fprintf(w, "event: log\ndata: %s\n\n", data)
	return err == nil
}

// levelAtLeast mirrors logbuf level ranking for stream-side filtering.
var levelRank = map[string]int{
	"trace": 0, "debug": 1, "info": 2, "warn": 3, "error": 4, "fatal": 5, "panic": 6,
}

func levelAtLeast(level, min string) bool {
	if min == "" {
		return true
	}
	return levelRank[level] >= levelRank[min]
}
