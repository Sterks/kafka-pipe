// Package logbuf captures structured zerolog output into a bounded ring buffer
// and fans it out to live subscribers. It implements io.Writer so it can be
// plugged into a zerolog MultiLevelWriter alongside stdout.
package logbuf

import (
	"encoding/json"
	"sync"
)

// Entry is one parsed log line.
type Entry struct {
	Seq       int64          `json:"seq"`
	Time      string         `json:"time"`
	Level     string         `json:"level"`
	Message   string         `json:"message"`
	Connector string         `json:"connector,omitempty"`
	Fields    map[string]any `json:"fields,omitempty"`
}

// reserved zerolog keys lifted into typed Entry fields; everything else goes
// into Fields.
var reserved = map[string]struct{}{
	"time": {}, "level": {}, "message": {}, "connector": {},
}

// Buffer is a thread-safe ring buffer of recent log entries with live fan-out.
type Buffer struct {
	mu     sync.RWMutex
	ring   []Entry
	size   int
	next   int
	count  int
	seq    int64
	subs   map[int]chan Entry
	nextID int
}

// New creates a buffer retaining the last size entries.
func New(size int) *Buffer {
	if size <= 0 {
		size = 1000
	}
	return &Buffer{
		ring: make([]Entry, size),
		size: size,
		subs: make(map[int]chan Entry),
	}
}

// Write parses one JSON log line and stores/broadcasts it. Always reports the
// full write as consumed so it never breaks the logger's MultiLevelWriter.
func (b *Buffer) Write(p []byte) (int, error) {
	e := parse(p)

	b.mu.Lock()
	defer b.mu.Unlock()
	b.seq++
	e.Seq = b.seq
	b.ring[b.next] = e
	b.next = (b.next + 1) % b.size
	if b.count < b.size {
		b.count++
	}
	// Broadcast under the lock so a concurrent cancel() can't close a channel
	// mid-send (which would panic). Non-blocking, so a slow subscriber is dropped.
	for _, ch := range b.subs {
		select {
		case ch <- e:
		default: // drop for slow subscribers; the ring keeps history
		}
	}
	return len(p), nil
}

func parse(p []byte) Entry {
	var raw map[string]any
	if err := json.Unmarshal(p, &raw); err != nil {
		return Entry{Level: "info", Message: string(p)}
	}
	e := Entry{Level: "info"}
	if v, ok := raw["level"].(string); ok {
		e.Level = v
	}
	if v, ok := raw["time"].(string); ok {
		e.Time = v
	}
	if v, ok := raw["message"].(string); ok {
		e.Message = v
	}
	if v, ok := raw["connector"].(string); ok {
		e.Connector = v
	}
	for k, v := range raw {
		if _, skip := reserved[k]; skip {
			continue
		}
		if e.Fields == nil {
			e.Fields = make(map[string]any)
		}
		e.Fields[k] = v
	}
	return e
}

// Recent returns up to limit most-recent entries (oldest first) matching the
// optional connector and minimum level. connector == "" matches all.
func (b *Buffer) Recent(limit int, connector string, minLevel string) []Entry {
	b.mu.RLock()
	defer b.mu.RUnlock()

	out := make([]Entry, 0, b.count)
	start := (b.next - b.count + b.size) % b.size
	for i := 0; i < b.count; i++ {
		e := b.ring[(start+i)%b.size]
		if connector != "" && e.Connector != connector {
			continue
		}
		if !levelAtLeast(e.Level, minLevel) {
			continue
		}
		out = append(out, e)
	}
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out
}

// Subscribe registers a live feed. cancel removes it and closes the channel.
func (b *Buffer) Subscribe() (feed <-chan Entry, cancel func()) {
	ch := make(chan Entry, 256)
	b.mu.Lock()
	id := b.nextID
	b.nextID++
	b.subs[id] = ch
	b.mu.Unlock()

	return ch, func() {
		b.mu.Lock()
		if _, ok := b.subs[id]; ok {
			delete(b.subs, id)
			close(ch)
		}
		b.mu.Unlock()
	}
}

var levelRank = map[string]int{
	"trace": 0, "debug": 1, "info": 2, "warn": 3, "error": 4, "fatal": 5, "panic": 6,
}

func levelAtLeast(level, min string) bool {
	if min == "" {
		return true
	}
	return levelRank[level] >= levelRank[min]
}
