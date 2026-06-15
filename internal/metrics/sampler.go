package metrics

import (
	"sync"
	"time"
)

// Rates holds per-second throughput derived from cumulative counters between
// two samples.
type Rates struct {
	Produced float64 `json:"produced_per_sec"`
	Consumed float64 `json:"consumed_per_sec"`
	Errors   float64 `json:"errors_per_sec"`
}

// Sampler converts cumulative counters into rates by diffing successive
// snapshots. It is the source of the realtime throughput pushed over SSE.
type Sampler struct {
	mu     sync.Mutex
	prev   map[string]Snapshot
	prevAt time.Time
}

func NewSampler() *Sampler {
	return &Sampler{prev: make(map[string]Snapshot)}
}

// Sample computes rates for every connector in snaps relative to the previous
// call. now is injected for deterministic testing. The first call (no prior
// baseline) yields zero rates and just records the baseline.
func (s *Sampler) Sample(snaps map[string]Snapshot, now time.Time) map[string]Rates {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make(map[string]Rates, len(snaps))
	elapsed := now.Sub(s.prevAt)
	hasBaseline := !s.prevAt.IsZero()

	for name, cur := range snaps {
		if hasBaseline {
			if prev, ok := s.prev[name]; ok {
				out[name] = Rates{
					Produced: Rate(prev.Produced, cur.Produced, elapsed),
					Consumed: Rate(prev.Consumed, cur.Consumed, elapsed),
					Errors:   Rate(prev.Errors, cur.Errors, elapsed),
				}
			} else {
				out[name] = Rates{} // first time we see this connector
			}
		} else {
			out[name] = Rates{}
		}
	}

	s.prev = snaps
	s.prevAt = now
	return out
}
