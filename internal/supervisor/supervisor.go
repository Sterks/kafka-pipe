// Package supervisor runs and manages the lifecycle of many connectors inside a
// single control-plane process: start, stop, restart, crash isolation and
// optional auto-restart with backoff.
//
// It is decoupled from the connector registry via the Builder func type so it
// can be unit-tested with stub connectors and never needs real infrastructure.
package supervisor

import (
	"context"
	"sync"
	"time"

	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"

	"github.com/Sterks/kafka-pipe/internal/core"
	"github.com/Sterks/kafka-pipe/internal/metrics"
)

// State is a connector lifecycle state. Health (e.g. "lagging") is derived
// separately from metrics and is intentionally not a lifecycle state.
type State string

const (
	StatePending  State = "pending"
	StateStarting State = "starting"
	StateRunning  State = "running"
	StateStopped  State = "stopped"
	StateErrored  State = "errored"
)

const (
	defaultBackoff    = 5 * time.Second
	defaultMaxBackoff = 2 * time.Minute
)

// Builder constructs a fresh connector instance from raw config bytes. Called on
// every (re)start so a crashed or reconfigured connector is rebuilt from scratch.
type Builder func(raw []byte) (core.Connector, error)

// RestartPolicy controls auto-restart on crash.
type RestartPolicy struct {
	Enabled    bool
	Backoff    time.Duration // initial backoff; defaults to 5s
	MaxBackoff time.Duration // backoff ceiling; defaults to 2m
}

// ManagedConfig describes one connector to supervise.
type ManagedConfig struct {
	Name    string
	Class   string
	Raw     []byte // current connector config bytes
	Build   Builder
	Metrics *metrics.Connector // optional; used to stamp uptime on start
	Restart RestartPolicy
}

type managed struct {
	cfg ManagedConfig

	mu       sync.Mutex
	raw      []byte // live config; swapped by UpdateConfig
	state    State
	lastErr  error
	restarts int
	cancel   context.CancelFunc
	done     chan struct{} // closed when the run loop exits
	stopping bool          // true when Stop/Shutdown requested an intentional halt
}

func (m *managed) currentRaw() []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.raw
}

func (m *managed) set(state State, err error) {
	m.mu.Lock()
	m.state, m.lastErr = state, err
	m.mu.Unlock()
}

func (m *managed) snapshot() ConnectorStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := ConnectorStatus{
		Name:     m.cfg.Name,
		Class:    m.cfg.Class,
		State:    m.state,
		Restarts: m.restarts,
	}
	if m.lastErr != nil {
		st.Error = m.lastErr.Error()
	}
	return st
}

// ConnectorStatus is the lifecycle view of one connector.
type ConnectorStatus struct {
	Name     string `json:"name"`
	Class    string `json:"class"`
	State    State  `json:"state"`
	Error    string `json:"error,omitempty"`
	Restarts int    `json:"restarts"`
}

// Supervisor owns the set of managed connectors.
type Supervisor struct {
	mu     sync.RWMutex
	conns  map[string]*managed
	order  []string
	parent context.Context
}

func New() *Supervisor {
	return &Supervisor{conns: make(map[string]*managed)}
}

// Add registers a connector in the pending state. Returns an error on duplicate
// name so two configs can never share internal storage keys.
func (s *Supervisor) Add(cfg ManagedConfig) error {
	if cfg.Name == "" {
		return errors.New("supervisor: connector name is required")
	}
	if cfg.Build == nil {
		return errors.Errorf("supervisor: connector %q has no builder", cfg.Name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.conns[cfg.Name]; ok {
		return errors.Errorf("supervisor: duplicate connector name %q", cfg.Name)
	}
	s.conns[cfg.Name] = &managed{cfg: cfg, raw: cfg.Raw, state: StatePending}
	s.order = append(s.order, cfg.Name)
	return nil
}

// Remove stops a connector and deletes it from the supervisor.
func (s *Supervisor) Remove(name string) error {
	m, err := s.get(name)
	if err != nil {
		return err
	}
	_ = stop(m)

	s.mu.Lock()
	delete(s.conns, name)
	for i, n := range s.order {
		if n == name {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	s.mu.Unlock()
	return nil
}

func (s *Supervisor) get(name string) (*managed, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.conns[name]
	if !ok {
		return nil, errors.Errorf("supervisor: unknown connector %q", name)
	}
	return m, nil
}

// Start launches a connector's run loop. No-op error if already active.
func (s *Supervisor) Start(ctx context.Context, name string) error {
	s.setParent(ctx)
	m, err := s.get(name)
	if err != nil {
		return err
	}
	return s.start(m)
}

func (s *Supervisor) setParent(ctx context.Context) {
	s.mu.Lock()
	if s.parent == nil {
		s.parent = ctx
	}
	s.mu.Unlock()
}

func (s *Supervisor) parentCtx() context.Context {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.parent == nil {
		return context.Background()
	}
	return s.parent
}

func (s *Supervisor) start(m *managed) error {
	m.mu.Lock()
	if m.state == StateRunning || m.state == StateStarting {
		m.mu.Unlock()
		return errors.Errorf("supervisor: connector %q already active", m.cfg.Name)
	}
	m.stopping = false
	m.done = make(chan struct{})
	m.mu.Unlock()

	go s.runLoop(m)
	return nil
}

// runLoop builds and runs the connector, applying the restart policy on crash.
func (s *Supervisor) runLoop(m *managed) {
	defer func() {
		m.mu.Lock()
		close(m.done)
		m.mu.Unlock()
	}()

	backoff := m.cfg.Restart.Backoff
	if backoff <= 0 {
		backoff = defaultBackoff
	}
	maxBackoff := m.cfg.Restart.MaxBackoff
	if maxBackoff <= 0 {
		maxBackoff = defaultMaxBackoff
	}

	for {
		m.set(StateStarting, nil)
		conn, err := m.cfg.Build(m.currentRaw())
		if err != nil {
			m.set(StateErrored, errors.Wrap(err, "build connector"))
			log.Error().Str("connector", m.cfg.Name).Err(err).Msg("Supervisor: build failed")
			if !s.shouldRestart(m) {
				return
			}
			if !s.sleepBackoff(m, &backoff, maxBackoff) {
				return
			}
			continue
		}

		parent := s.parentCtx()
		ctx, cancel := context.WithCancel(parent)
		m.mu.Lock()
		m.cancel = cancel
		m.mu.Unlock()

		if m.cfg.Metrics != nil {
			m.cfg.Metrics.MarkStarted(time.Now())
		}
		m.set(StateRunning, nil)
		log.Info().Str("connector", m.cfg.Name).Str("class", m.cfg.Class).Msg("Supervisor: connector running")

		runErr := conn.Run(ctx)
		cancel()

		// Intentional halt (Stop/Shutdown or parent cancelled): do not restart.
		m.mu.Lock()
		intentional := m.stopping
		m.mu.Unlock()
		if intentional || parent.Err() != nil {
			m.set(StateStopped, nil)
			log.Info().Str("connector", m.cfg.Name).Msg("Supervisor: connector stopped")
			return
		}

		if runErr != nil && !errors.Is(runErr, context.Canceled) {
			m.set(StateErrored, runErr)
			log.Error().Str("connector", m.cfg.Name).Stack().Err(runErr).Msg("Supervisor: connector crashed")
			if m.cfg.Metrics != nil {
				m.cfg.Metrics.IncReconnect()
			}
			if !s.shouldRestart(m) {
				return
			}
			if !s.sleepBackoff(m, &backoff, maxBackoff) {
				return
			}
			m.mu.Lock()
			m.restarts++
			m.mu.Unlock()
			continue
		}

		// Clean finish (e.g. pg.Snapshot completed).
		m.set(StateStopped, nil)
		log.Info().Str("connector", m.cfg.Name).Msg("Supervisor: connector finished")
		return
	}
}

func (s *Supervisor) shouldRestart(m *managed) bool {
	if !m.cfg.Restart.Enabled {
		return false
	}
	return s.parentCtx().Err() == nil
}

// sleepBackoff waits with the current backoff, then doubles it (capped). Returns
// false if the parent context was cancelled while waiting.
func (s *Supervisor) sleepBackoff(m *managed, backoff *time.Duration, maxBackoff time.Duration) bool {
	log.Warn().Str("connector", m.cfg.Name).Dur("backoff", *backoff).Msg("Supervisor: restarting after backoff")
	timer := time.NewTimer(*backoff)
	defer timer.Stop()

	if next := *backoff * 2; next < maxBackoff {
		*backoff = next
	} else {
		*backoff = maxBackoff
	}

	select {
	case <-timer.C:
		return true
	case <-s.parentCtx().Done():
		m.set(StateStopped, nil)
		return false
	}
}

// Stop requests an intentional halt and waits for the run loop to exit.
func (s *Supervisor) Stop(name string) error {
	m, err := s.get(name)
	if err != nil {
		return err
	}
	return stop(m)
}

func stop(m *managed) error {
	m.mu.Lock()
	if m.state != StateRunning && m.state != StateStarting {
		m.mu.Unlock()
		return nil
	}
	m.stopping = true
	cancel, done := m.cancel, m.done
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
	return nil
}

// Restart stops then starts a connector. Its restart counter is bumped.
func (s *Supervisor) Restart(ctx context.Context, name string) error {
	s.setParent(ctx)
	m, err := s.get(name)
	if err != nil {
		return err
	}
	if err := stop(m); err != nil {
		return err
	}
	m.mu.Lock()
	m.restarts++
	m.mu.Unlock()
	return s.start(m)
}

// StartAll starts every registered connector.
func (s *Supervisor) StartAll(ctx context.Context) {
	s.setParent(ctx)
	s.mu.RLock()
	order := append([]string(nil), s.order...)
	s.mu.RUnlock()
	for _, name := range order {
		if m, err := s.get(name); err == nil {
			_ = s.start(m)
		}
	}
}

// Shutdown stops all connectors, waiting up to timeout for each to exit.
func (s *Supervisor) Shutdown(timeout time.Duration) {
	s.mu.RLock()
	order := append([]string(nil), s.order...)
	conns := make([]*managed, 0, len(order))
	for _, name := range order {
		conns = append(conns, s.conns[name])
	}
	s.mu.RUnlock()

	var wg sync.WaitGroup
	for _, m := range conns {
		wg.Add(1)
		go func(m *managed) {
			defer wg.Done()
			_ = stop(m)
		}(m)
	}

	finished := make(chan struct{})
	go func() { wg.Wait(); close(finished) }()
	select {
	case <-finished:
	case <-time.After(timeout):
		log.Warn().Msg("Supervisor: shutdown timed out")
	}
}

// Config returns the current raw config bytes of one connector.
func (s *Supervisor) Config(name string) ([]byte, bool) {
	m, err := s.get(name)
	if err != nil {
		return nil, false
	}
	return m.currentRaw(), true
}

// UpdateConfig swaps a connector's raw config. When restart is true (or the
// connector is currently active) it is restarted so the new config takes effect;
// the control-plane and other connectors are left untouched.
func (s *Supervisor) UpdateConfig(ctx context.Context, name string, raw []byte, restart bool) error {
	s.setParent(ctx)
	m, err := s.get(name)
	if err != nil {
		return err
	}

	m.mu.Lock()
	m.raw = raw
	active := m.state == StateRunning || m.state == StateStarting
	m.mu.Unlock()

	if restart || active {
		return s.Restart(ctx, name)
	}
	return nil
}

// Status returns the lifecycle status of one connector.
func (s *Supervisor) Status(name string) (ConnectorStatus, bool) {
	m, err := s.get(name)
	if err != nil {
		return ConnectorStatus{}, false
	}
	return m.snapshot(), true
}

// Snapshot returns lifecycle status for all connectors in registration order.
func (s *Supervisor) Snapshot() []ConnectorStatus {
	s.mu.RLock()
	order := append([]string(nil), s.order...)
	conns := s.conns
	out := make([]ConnectorStatus, 0, len(order))
	for _, name := range order {
		out = append(out, conns[name].snapshot())
	}
	s.mu.RUnlock()
	return out
}
