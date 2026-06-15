package metrics

import (
	"sync"
	"testing"
	"time"
)

func TestConnector_CountersAndGauges(t *testing.T) {
	c := newConnector()
	c.AddProduced(10)
	c.AddProduced(5)
	c.AddConsumed(7)
	c.IncError()
	c.IncReconnect()
	c.IncReconnect()
	c.SetLSN(0x2FA8)
	c.SetLagBytes(4096)
	c.SetBatchSize(256)

	s := c.Snapshot()
	if s.Produced != 15 {
		t.Errorf("Produced = %d, want 15", s.Produced)
	}
	if s.Consumed != 7 {
		t.Errorf("Consumed = %d, want 7", s.Consumed)
	}
	if s.Errors != 1 {
		t.Errorf("Errors = %d, want 1", s.Errors)
	}
	if s.Reconnects != 2 {
		t.Errorf("Reconnects = %d, want 2", s.Reconnects)
	}
	if s.LSN != 0x2FA8 {
		t.Errorf("LSN = %d, want 0x2FA8", s.LSN)
	}
	if s.LagBytes != 4096 {
		t.Errorf("LagBytes = %d, want 4096", s.LagBytes)
	}
	if s.BatchSize != 256 {
		t.Errorf("BatchSize = %d, want 256", s.BatchSize)
	}
}

func TestConnector_Offsets_SnapshotIsolated(t *testing.T) {
	c := newConnector()
	c.SetOffset("orders", 0, 100)
	c.SetOffset("orders", 1, 200)
	c.SetOffset("orders", 0, 150) // overwrite

	s := c.Snapshot()
	if got := s.Offsets["orders"][0]; got != 150 {
		t.Errorf("offset[orders][0] = %d, want 150", got)
	}
	if got := s.Offsets["orders"][1]; got != 200 {
		t.Errorf("offset[orders][1] = %d, want 200", got)
	}

	// Mutating the snapshot must not affect the live connector.
	s.Offsets["orders"][0] = -1
	if got := c.Snapshot().Offsets["orders"][0]; got != 150 {
		t.Errorf("snapshot mutation leaked into connector: got %d, want 150", got)
	}
}

func TestConnector_Uptime(t *testing.T) {
	c := newConnector()
	if s := c.Snapshot(); s.Uptime != 0 {
		t.Errorf("uptime before start = %v, want 0", s.Uptime)
	}
	c.MarkStarted(time.Now().Add(-2 * time.Second))
	if s := c.Snapshot(); s.Uptime < time.Second {
		t.Errorf("uptime = %v, want >= 1s", s.Uptime)
	}
}

func TestRegistry_GetOrCreateAndSnapshot(t *testing.T) {
	r := NewRegistry()
	a := r.Connector("a")
	if same := r.Connector("a"); same != a {
		t.Fatal("Registry.Connector returned different handle for same name")
	}
	a.AddProduced(3)
	r.Connector("b").AddConsumed(9)

	snap := r.Snapshot()
	if len(snap) != 2 {
		t.Fatalf("snapshot size = %d, want 2", len(snap))
	}
	if snap["a"].Produced != 3 {
		t.Errorf("a.Produced = %d, want 3", snap["a"].Produced)
	}
	if snap["b"].Consumed != 9 {
		t.Errorf("b.Consumed = %d, want 9", snap["b"].Consumed)
	}
}

func TestRegistry_ConcurrentAccess(t *testing.T) {
	r := NewRegistry()
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := r.Connector("shared")
			c.AddProduced(1)
			c.SetOffset("t", 0, 1)
			_ = r.Snapshot()
		}()
	}
	wg.Wait()
	if got := r.Connector("shared").Snapshot().Produced; got != 50 {
		t.Fatalf("Produced = %d, want 50", got)
	}
}

func TestRate(t *testing.T) {
	tests := []struct {
		name             string
		prev, cur        int64
		elapsed          time.Duration
		want             float64
	}{
		{"normal", 100, 200, time.Second, 100},
		{"half second", 0, 50, 500 * time.Millisecond, 100},
		{"counter reset clamps to zero", 500, 10, time.Second, 0},
		{"zero elapsed", 0, 100, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Rate(tt.prev, tt.cur, tt.elapsed); got != tt.want {
				t.Fatalf("Rate = %v, want %v", got, tt.want)
			}
		})
	}
}
