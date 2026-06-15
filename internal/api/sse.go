package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Sterks/kafka-pipe/internal/metrics"
)

// streamInterval is how often the SSE stream pushes a metrics frame.
const streamInterval = time.Second

// stream serves Server-Sent Events: one JSON frame per second carrying every
// connector's status, cumulative metrics and freshly sampled rates.
func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ticker := time.NewTicker(streamInterval)
	defer ticker.Stop()

	// Per-connection sampler: each client keeps its own rate baseline, so two
	// open panels don't corrupt each other's throughput deltas.
	sampler := metrics.NewSampler()

	// Push one frame immediately so clients render without waiting a full tick.
	s.pushFrame(w, flusher, sampler, time.Now())

	for {
		select {
		case <-r.Context().Done():
			return
		case now := <-ticker.C:
			if !s.pushFrame(w, flusher, sampler, now) {
				return
			}
		}
	}
}

func (s *Server) pushFrame(w http.ResponseWriter, flusher http.Flusher, sampler *metrics.Sampler, now time.Time) bool {
	rates := sampler.Sample(s.reg.Snapshot(), now)
	data, err := json.Marshal(s.views(rates))
	if err != nil {
		return false
	}
	if _, err := fmt.Fprintf(w, "event: metrics\ndata: %s\n\n", data); err != nil {
		return false
	}
	flusher.Flush()
	return true
}
