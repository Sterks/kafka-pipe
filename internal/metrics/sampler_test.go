package metrics

import (
	"testing"
	"time"
)

func TestSampler_FirstCallZeroRates(t *testing.T) {
	s := NewSampler()
	t0 := time.Unix(1000, 0)
	rates := s.Sample(map[string]Snapshot{"a": {Produced: 100}}, t0)
	if rates["a"].Produced != 0 {
		t.Fatalf("first-call rate = %v, want 0 (baseline only)", rates["a"].Produced)
	}
}

func TestSampler_ComputesRates(t *testing.T) {
	s := NewSampler()
	t0 := time.Unix(1000, 0)
	s.Sample(map[string]Snapshot{"a": {Produced: 100, Consumed: 50, Errors: 1}}, t0)

	t1 := t0.Add(2 * time.Second)
	rates := s.Sample(map[string]Snapshot{"a": {Produced: 300, Consumed: 150, Errors: 1}}, t1)

	if got := rates["a"].Produced; got != 100 { // (300-100)/2s
		t.Errorf("Produced rate = %v, want 100", got)
	}
	if got := rates["a"].Consumed; got != 50 { // (150-50)/2s
		t.Errorf("Consumed rate = %v, want 50", got)
	}
	if got := rates["a"].Errors; got != 0 { // no change
		t.Errorf("Errors rate = %v, want 0", got)
	}
}

func TestSampler_NewConnectorMidStream(t *testing.T) {
	s := NewSampler()
	t0 := time.Unix(1000, 0)
	s.Sample(map[string]Snapshot{"a": {Produced: 10}}, t0)

	t1 := t0.Add(time.Second)
	rates := s.Sample(map[string]Snapshot{
		"a": {Produced: 20},
		"b": {Produced: 999}, // appeared this round, no baseline
	}, t1)

	if rates["a"].Produced != 10 {
		t.Errorf("a rate = %v, want 10", rates["a"].Produced)
	}
	if rates["b"].Produced != 0 {
		t.Errorf("b rate = %v, want 0 (no baseline)", rates["b"].Produced)
	}
}

func TestSampler_CounterResetClamped(t *testing.T) {
	s := NewSampler()
	t0 := time.Unix(1000, 0)
	s.Sample(map[string]Snapshot{"a": {Produced: 500}}, t0)
	t1 := t0.Add(time.Second)
	rates := s.Sample(map[string]Snapshot{"a": {Produced: 10}}, t1) // restarted
	if rates["a"].Produced != 0 {
		t.Fatalf("rate after counter reset = %v, want 0", rates["a"].Produced)
	}
}
