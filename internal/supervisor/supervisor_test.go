package supervisor

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pkg/errors"

	"github.com/Sterks/kafka-pipe/internal/core"
)

// connector aliases the supervised interface for terse test builders.
type connector = core.Connector

// stubConnector is a controllable fake connector for lifecycle tests.
type stubConnector struct {
	runs     atomic.Int32
	failWith error // if set, Run returns it immediately
}

func (s *stubConnector) Run(ctx context.Context) error {
	s.runs.Add(1)
	if s.failWith != nil {
		return s.failWith
	}
	<-ctx.Done()
	return ctx.Err()
}

func waitState(t *testing.T, s *Supervisor, name string, want State) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		st, ok := s.Status(name)
		if ok && st.State == want {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("connector %q state = %v, want %v", name, st.State, want)
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func TestSupervisor_StartStop(t *testing.T) {
	s := New()
	stub := &stubConnector{}
	if err := s.Add(ManagedConfig{
		Name:  "c1",
		Class: "test",
		Build: func(_ []byte) (connector, error) { return stub, nil },
	}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := s.Start(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	waitState(t, s, "c1", StateRunning)

	if err := s.Stop("c1"); err != nil {
		t.Fatal(err)
	}
	st, _ := s.Status("c1")
	if st.State != StateStopped {
		t.Fatalf("state after Stop = %v, want stopped", st.State)
	}
	if stub.runs.Load() != 1 {
		t.Fatalf("runs = %d, want 1", stub.runs.Load())
	}
}

func TestSupervisor_DuplicateName(t *testing.T) {
	s := New()
	b := func(_ []byte) (connector, error) { return &stubConnector{}, nil }
	if err := s.Add(ManagedConfig{Name: "dup", Build: b}); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(ManagedConfig{Name: "dup", Build: b}); err == nil {
		t.Fatal("expected duplicate-name error, got nil")
	}
}

func TestSupervisor_StartTwiceErrors(t *testing.T) {
	s := New()
	if err := s.Add(ManagedConfig{Name: "c", Build: func(_ []byte) (connector, error) { return &stubConnector{}, nil }}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := s.Start(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	waitState(t, s, "c", StateRunning)
	if err := s.Start(ctx, "c"); err == nil {
		t.Fatal("expected error starting already-running connector")
	}
}

func TestSupervisor_Restart(t *testing.T) {
	s := New()
	stub := &stubConnector{}
	if err := s.Add(ManagedConfig{Name: "c", Build: func(_ []byte) (connector, error) { return stub, nil }}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := s.Start(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	waitState(t, s, "c", StateRunning)

	if err := s.Restart(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	waitState(t, s, "c", StateRunning)

	if stub.runs.Load() != 2 {
		t.Fatalf("runs after restart = %d, want 2", stub.runs.Load())
	}
	st, _ := s.Status("c")
	if st.Restarts != 1 {
		t.Fatalf("restarts = %d, want 1", st.Restarts)
	}
}

func TestSupervisor_CrashIsolation(t *testing.T) {
	s := New()
	good := &stubConnector{}
	bad := &stubConnector{failWith: errors.New("boom")}

	if err := s.Add(ManagedConfig{Name: "good", Build: func(_ []byte) (connector, error) { return good, nil }}); err != nil {
		t.Fatal(err)
	}
	// No restart for the crashing connector so the test is deterministic.
	if err := s.Add(ManagedConfig{Name: "bad", Build: func(_ []byte) (connector, error) { return bad, nil }}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.StartAll(ctx)

	waitState(t, s, "bad", StateErrored)
	// The crash of "bad" must not affect "good".
	waitState(t, s, "good", StateRunning)

	st, _ := s.Status("bad")
	if st.Error == "" {
		t.Fatal("errored connector has empty error message")
	}
}

func TestSupervisor_AutoRestartOnCrash(t *testing.T) {
	s := New()
	var attempts atomic.Int32
	stub := &stubConnector{}

	build := func(_ []byte) (connector, error) {
		n := attempts.Add(1)
		if n == 1 {
			return &stubConnector{failWith: errors.New("transient")}, nil
		}
		return stub, nil // second build succeeds and blocks
	}

	if err := s.Add(ManagedConfig{
		Name:    "flaky",
		Build:   build,
		Restart: RestartPolicy{Enabled: true, Backoff: 10 * time.Millisecond, MaxBackoff: 20 * time.Millisecond},
	}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := s.Start(ctx, "flaky"); err != nil {
		t.Fatal(err)
	}

	// After the transient crash + backoff, it should be running again.
	waitState(t, s, "flaky", StateRunning)
	if attempts.Load() < 2 {
		t.Fatalf("build attempts = %d, want >= 2", attempts.Load())
	}
	st, _ := s.Status("flaky")
	if st.Restarts < 1 {
		t.Fatalf("restarts = %d, want >= 1", st.Restarts)
	}
}

func TestSupervisor_Shutdown(t *testing.T) {
	s := New()
	for _, name := range []string{"a", "b", "c"} {
		stub := &stubConnector{}
		if err := s.Add(ManagedConfig{Name: name, Build: func(_ []byte) (connector, error) { return stub, nil }}); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.StartAll(ctx)
	waitState(t, s, "a", StateRunning)
	waitState(t, s, "b", StateRunning)
	waitState(t, s, "c", StateRunning)

	s.Shutdown(2 * time.Second)
	for _, st := range s.Snapshot() {
		if st.State != StateStopped {
			t.Fatalf("connector %q state after shutdown = %v, want stopped", st.Name, st.State)
		}
	}
}

func TestSupervisor_UpdateConfig(t *testing.T) {
	s := New()
	var lastRaw atomic.Value
	stub := &stubConnector{}
	if err := s.Add(ManagedConfig{
		Name: "c",
		Raw:  []byte("v1"),
		Build: func(raw []byte) (connector, error) {
			lastRaw.Store(string(raw))
			return stub, nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := s.Start(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	waitState(t, s, "c", StateRunning)
	if got := lastRaw.Load(); got != "v1" {
		t.Fatalf("initial build raw = %v, want v1", got)
	}

	if err := s.UpdateConfig(ctx, "c", []byte("v2"), false); err != nil {
		t.Fatal(err)
	}
	waitState(t, s, "c", StateRunning)

	if raw, _ := s.Config("c"); string(raw) != "v2" {
		t.Fatalf("Config = %q, want v2", raw)
	}
	if got := lastRaw.Load(); got != "v2" {
		t.Fatalf("rebuilt with raw = %v, want v2", got)
	}
}

func TestSupervisor_UnknownConnector(t *testing.T) {
	s := New()
	if err := s.Start(context.Background(), "nope"); err == nil {
		t.Fatal("expected error for unknown connector")
	}
	if _, ok := s.Status("nope"); ok {
		t.Fatal("Status ok=true for unknown connector")
	}
}
