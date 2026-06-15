// Package metrics holds thread-safe runtime counters and gauges for connectors.
// A Registry owns one *Connector per connector name; connectors push values into
// their handle, the supervisor/API reads immutable Snapshots.
package metrics

import (
	"sync"
	"sync/atomic"
	"time"
)

// Registry maps connector name -> metrics handle.
type Registry struct {
	mu    sync.RWMutex
	conns map[string]*Connector
}

func NewRegistry() *Registry {
	return &Registry{conns: make(map[string]*Connector)}
}

// Connector returns the handle for name, creating it on first use.
func (r *Registry) Connector(name string) *Connector {
	r.mu.RLock()
	c, ok := r.conns[name]
	r.mu.RUnlock()
	if ok {
		return c
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if c, ok = r.conns[name]; ok {
		return c
	}
	c = newConnector()
	r.conns[name] = c
	return c
}

// Snapshot returns a point-in-time copy of every connector's metrics.
func (r *Registry) Snapshot() map[string]Snapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]Snapshot, len(r.conns))
	for name, c := range r.conns {
		out[name] = c.Snapshot()
	}
	return out
}

// Connector is the per-connector set of counters and gauges. All methods are
// safe for concurrent use.
type Connector struct {
	produced   atomic.Int64 // total records produced to Kafka
	consumed   atomic.Int64 // total records consumed from Kafka
	errors     atomic.Int64 // total handled errors
	reconnects atomic.Int64 // total reconnect attempts
	lsn        atomic.Uint64
	lagBytes   atomic.Int64 // pg: head WAL LSN - committed LSN
	slotWAL    atomic.Int64 // pg: WAL bytes retained by the replication slot
	batchSize  atomic.Int64 // last batch size
	batches    atomic.Int64 // total batches/chunks sent (ch.Sink: flushes to ClickHouse)
	startedAt  atomic.Int64 // unix nano; 0 = never started

	mu      sync.RWMutex
	offsets map[string]map[int32]int64 // topic -> partition -> committed offset
	topics  map[string]*topicCounters  // topic -> per-topic produced/consumed
}

type topicCounters struct {
	produced int64
	consumed int64
}

func newConnector() *Connector {
	return &Connector{
		offsets: make(map[string]map[int32]int64),
		topics:  make(map[string]*topicCounters),
	}
}

// NewConnector returns a standalone metrics handle not attached to any Registry.
// Connectors use it as a default sink so metric calls are always safe; in
// control-plane mode the registry-owned handle is injected instead.
func NewConnector() *Connector { return newConnector() }

func (c *Connector) AddProduced(n int)   { c.produced.Add(int64(n)) }
func (c *Connector) AddConsumed(n int)   { c.consumed.Add(int64(n)) }
func (c *Connector) IncError()           { c.errors.Add(1) }
func (c *Connector) IncReconnect()       { c.reconnects.Add(1) }
func (c *Connector) SetLSN(lsn uint64)   { c.lsn.Store(lsn) }
func (c *Connector) SetLagBytes(b int64) { c.lagBytes.Store(b) }
func (c *Connector) SetSlotWAL(b int64)  { c.slotWAL.Store(b) }
func (c *Connector) SetBatchSize(n int)  { c.batchSize.Store(int64(n)) }
func (c *Connector) AddBatch()           { c.batches.Add(1) }

// MarkStarted stamps the start time used to derive uptime. Resets on restart.
func (c *Connector) MarkStarted(t time.Time) { c.startedAt.Store(t.UnixNano()) }

func (c *Connector) topic(name string) *topicCounters {
	tc, ok := c.topics[name]
	if !ok {
		tc = &topicCounters{}
		c.topics[name] = tc
	}
	return tc
}

// AddTopicProduced records records produced to a specific topic.
func (c *Connector) AddTopicProduced(topic string, n int) {
	c.mu.Lock()
	c.topic(topic).produced += int64(n)
	c.mu.Unlock()
}

// AddTopicConsumed records records consumed from a specific topic.
func (c *Connector) AddTopicConsumed(topic string, n int) {
	c.mu.Lock()
	c.topic(topic).consumed += int64(n)
	c.mu.Unlock()
}

// SetOffset records the latest committed offset for a topic partition.
func (c *Connector) SetOffset(topic string, partition int32, offset int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	parts, ok := c.offsets[topic]
	if !ok {
		parts = make(map[int32]int64)
		c.offsets[topic] = parts
	}
	parts[partition] = offset
}

// Snapshot is an immutable copy of a connector's metrics at one instant.
type Snapshot struct {
	Produced   int64                      `json:"produced"`
	Consumed   int64                      `json:"consumed"`
	Errors     int64                      `json:"errors"`
	Reconnects int64                      `json:"reconnects"`
	LSN        uint64                     `json:"lsn"`
	LagBytes   int64                      `json:"lag_bytes"`
	SlotWAL    int64                      `json:"slot_wal_bytes"`
	BatchSize  int64                      `json:"batch_size"`
	Batches    int64                      `json:"batches"`
	Uptime     time.Duration              `json:"uptime_ns"`
	Offsets    map[string]map[int32]int64 `json:"offsets"`
	Topics     map[string]TopicStat       `json:"topics"`
}

// TopicStat is the per-topic produced/consumed counters at one instant.
type TopicStat struct {
	Produced int64 `json:"produced"`
	Consumed int64 `json:"consumed"`
}

func (c *Connector) Snapshot() Snapshot {
	s := Snapshot{
		Produced:   c.produced.Load(),
		Consumed:   c.consumed.Load(),
		Errors:     c.errors.Load(),
		Reconnects: c.reconnects.Load(),
		LSN:        c.lsn.Load(),
		LagBytes:   c.lagBytes.Load(),
		SlotWAL:    c.slotWAL.Load(),
		BatchSize:  c.batchSize.Load(),
		Batches:    c.batches.Load(),
	}
	if started := c.startedAt.Load(); started != 0 {
		s.Uptime = time.Since(time.Unix(0, started))
	}

	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.offsets) > 0 {
		s.Offsets = make(map[string]map[int32]int64, len(c.offsets))
		for topic, parts := range c.offsets {
			cp := make(map[int32]int64, len(parts))
			for p, off := range parts {
				cp[p] = off
			}
			s.Offsets[topic] = cp
		}
	}
	if len(c.topics) > 0 {
		s.Topics = make(map[string]TopicStat, len(c.topics))
		for topic, tc := range c.topics {
			s.Topics[topic] = TopicStat{Produced: tc.produced, Consumed: tc.consumed}
		}
	}
	return s
}

// Rate returns records/sec between two snapshots given the elapsed duration.
// Used by the SSE layer to derive throughput from cumulative counters.
func Rate(prev, cur int64, elapsed time.Duration) float64 {
	if elapsed <= 0 {
		return 0
	}
	delta := max(cur-prev, 0)
	return float64(delta) / elapsed.Seconds()
}
