package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Sterks/kafka-pipe/internal/core"
	"github.com/Sterks/kafka-pipe/internal/metrics"
	"github.com/Sterks/kafka-pipe/internal/supervisor"
)

type stubConn struct{}

func (stubConn) Run(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }

const baseConfig = "name: c1\nclass: test\nkafka:\n  batch:\n    size: 10000\n"

func newTestServer(t *testing.T) (*http.ServeMux, *supervisor.Supervisor) {
	t.Helper()
	sup := supervisor.New()
	reg := metrics.NewRegistry()
	if err := sup.Add(supervisor.ManagedConfig{
		Name:    "c1",
		Class:   "test",
		Raw:     []byte(baseConfig),
		Metrics: reg.Connector("c1"),
		Build:   func(_ []byte) (core.Connector, error) { return stubConn{}, nil },
	}); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	sup.StartAll(ctx)
	// Wait for running state.
	deadline := time.After(2 * time.Second)
	for {
		st, _ := sup.Status("c1")
		if st.State == supervisor.StateRunning {
			break
		}
		select {
		case <-deadline:
			t.Fatal("connector did not reach running")
		case <-time.After(5 * time.Millisecond):
		}
	}
	t.Cleanup(func() { sup.Shutdown(2 * time.Second) })

	mgr := supervisor.NewManager(sup, t.TempDir(), nil, reg)
	mux := http.NewServeMux()
	New(ctx, mgr, reg, nil).Register(mux)
	return mux, sup
}

func do(t *testing.T, mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	return rec
}

func TestAPI_ListConnectors(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := do(t, mux, "GET", "/api/connectors", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var views []ConnectorView
	if err := json.Unmarshal(rec.Body.Bytes(), &views); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(views) != 1 || views[0].Name != "c1" {
		t.Fatalf("views = %+v, want one c1", views)
	}
	if views[0].State != supervisor.StateRunning {
		t.Fatalf("state = %v, want running", views[0].State)
	}
}

func TestAPI_GetConnector_NotFound(t *testing.T) {
	mux, _ := newTestServer(t)
	if rec := do(t, mux, "GET", "/api/connectors/nope", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestAPI_GetConfig(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := do(t, mux, "GET", "/api/connectors/c1/config", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "name: c1") {
		t.Fatalf("config body = %q", rec.Body.String())
	}
}

func TestAPI_PatchConfig_NoChange(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := do(t, mux, "PATCH", "/api/connectors/c1/config", baseConfig)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["applied"] != false {
		t.Fatalf("applied = %v, want false", resp["applied"])
	}
}

func TestAPI_PatchConfig_LiveApplied(t *testing.T) {
	mux, sup := newTestServer(t)
	patch := "name: c1\nclass: test\nkafka:\n  batch:\n    size: 20000\n"
	rec := do(t, mux, "PATCH", "/api/connectors/c1/config", patch)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body)
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["applied"] != true {
		t.Fatalf("applied = %v, want true", resp["applied"])
	}
	raw, _ := sup.Config("c1")
	if !strings.Contains(string(raw), "20000") {
		t.Fatalf("config not updated: %s", raw)
	}
}

func TestAPI_PatchConfig_StructuralConflict(t *testing.T) {
	mux, _ := newTestServer(t)
	patch := baseConfig + "pg:\n  slot: s1\n"
	rec := do(t, mux, "PATCH", "/api/connectors/c1/config", patch)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	keys, _ := resp["structural_keys"].([]any)
	if len(keys) == 0 {
		t.Fatalf("structural_keys empty: %v", resp)
	}
}

func TestAPI_PatchConfig_StructuralForced(t *testing.T) {
	mux, sup := newTestServer(t)
	patch := baseConfig + "pg:\n  slot: s1\n"
	rec := do(t, mux, "PATCH", "/api/connectors/c1/config?restart=true", patch)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body)
	}
	raw, _ := sup.Config("c1")
	if !strings.Contains(string(raw), "slot: s1") {
		t.Fatalf("config not updated: %s", raw)
	}
}

func TestAPI_Lifecycle_StopStart(t *testing.T) {
	mux, _ := newTestServer(t)

	rec := do(t, mux, "POST", "/api/connectors/c1/stop", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("stop status = %d, want 200", rec.Code)
	}
	var st supervisor.ConnectorStatus
	_ = json.Unmarshal(rec.Body.Bytes(), &st)
	if st.State != supervisor.StateStopped {
		t.Fatalf("state after stop = %v, want stopped", st.State)
	}

	if rec := do(t, mux, "POST", "/api/connectors/c1/start", ""); rec.Code != http.StatusOK {
		t.Fatalf("start status = %d, want 200", rec.Code)
	}
}
