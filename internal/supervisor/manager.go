package supervisor

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/dgraph-io/badger/v4"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v3"

	"github.com/Sterks/kafka-pipe/internal/confenv"
	"github.com/Sterks/kafka-pipe/internal/core"
	"github.com/Sterks/kafka-pipe/internal/metrics"
	"github.com/Sterks/kafka-pipe/internal/registry"
)

var nameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// Manager owns the connector config directory: it loads configs into the
// supervisor, persists create/update/delete to disk, expands ${ENV} references
// when building connectors, and watches the directory for out-of-band changes.
type Manager struct {
	sup *Supervisor
	dir string
	db  *badger.DB
	reg *metrics.Registry

	mu    sync.Mutex
	files map[string]fileEntry // connector name -> source file
}

type fileEntry struct {
	path string
	hash string
}

func NewManager(sup *Supervisor, dir string, db *badger.DB, reg *metrics.Registry) *Manager {
	return &Manager{sup: sup, dir: dir, db: db, reg: reg, files: make(map[string]fileEntry)}
}

// Sup exposes the underlying supervisor for read-only API handlers.
func (m *Manager) Sup() *Supervisor { return m.sup }

// LoadAll registers every config file in the directory (pending state).
func (m *Manager) LoadAll() error {
	files, err := configFiles(m.dir)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.Errorf("supervisor: no connector configs (*.yaml) in %q", m.dir)
	}
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			return errors.Wrapf(err, "read config %q", path)
		}
		name, class, err := parseHeader(raw)
		if err != nil {
			return errors.Wrapf(err, "config %q", path)
		}
		if err := m.sup.Add(m.managedConfig(name, class, raw)); err != nil {
			return err
		}
		m.track(name, path, raw)
	}
	return nil
}

// StartAll starts every registered connector.
func (m *Manager) StartAll(ctx context.Context) { m.sup.StartAll(ctx) }

// Create validates, persists and starts a new connector from raw config bytes.
func (m *Manager) Create(ctx context.Context, raw []byte) (name, class string, err error) {
	name, class, err = parseHeader(raw)
	if err != nil {
		return "", "", err
	}
	if _, ok := m.sup.Status(name); ok {
		return "", "", errors.Errorf("connector %q already exists", name)
	}

	path := filepath.Join(m.dir, name+".yaml")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return "", "", errors.Wrap(err, "write config file")
	}
	if err := m.sup.Add(m.managedConfig(name, class, raw)); err != nil {
		_ = os.Remove(path)
		return "", "", err
	}
	m.track(name, path, raw)
	if err := m.sup.Start(ctx, name); err != nil {
		return "", "", err
	}
	return name, class, nil
}

// Update applies new config to an existing connector and persists it.
func (m *Manager) Update(ctx context.Context, name string, raw []byte, restart bool) error {
	if err := m.sup.UpdateConfig(ctx, name, raw, restart); err != nil {
		return err
	}
	m.mu.Lock()
	path := m.files[name].path
	m.mu.Unlock()
	if path == "" {
		path = filepath.Join(m.dir, name+".yaml")
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return errors.Wrap(err, "persist config file")
	}
	m.track(name, path, raw)
	return nil
}

// Delete stops a connector and removes its config file.
func (m *Manager) Delete(name string) error {
	if err := m.sup.Remove(name); err != nil {
		return err
	}
	m.mu.Lock()
	path := m.files[name].path
	delete(m.files, name)
	m.mu.Unlock()
	if path != "" {
		_ = os.Remove(path)
	}
	return nil
}

// Watch polls the config directory and reconciles added/changed/removed files
// without a process restart.
func (m *Manager) Watch(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.reconcile(ctx)
		}
	}
}

func (m *Manager) reconcile(ctx context.Context) {
	files, err := configFiles(m.dir)
	if err != nil {
		return
	}
	seen := make(map[string]struct{})
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		name, class, err := parseHeader(raw)
		if err != nil {
			continue
		}
		seen[name] = struct{}{}

		m.mu.Lock()
		entry, known := m.files[name]
		m.mu.Unlock()
		h := hashBytes(raw)

		switch {
		case !known:
			if err := m.sup.Add(m.managedConfig(name, class, raw)); err != nil {
				log.Warn().Str("connector", name).Err(err).Msg("Watch: add failed")
				continue
			}
			m.track(name, path, raw)
			_ = m.sup.Start(ctx, name)
			log.Info().Str("connector", name).Str("path", path).Msg("Watch: connector added")
		case entry.hash != h:
			if err := m.sup.UpdateConfig(ctx, name, raw, true); err != nil {
				log.Warn().Str("connector", name).Err(err).Msg("Watch: update failed")
				continue
			}
			m.track(name, path, raw)
			log.Info().Str("connector", name).Msg("Watch: connector reloaded")
		}
	}

	// Removed files -> remove connectors.
	m.mu.Lock()
	var gone []string
	for name := range m.files {
		if _, ok := seen[name]; !ok {
			gone = append(gone, name)
		}
	}
	m.mu.Unlock()
	for _, name := range gone {
		if err := m.Delete(name); err == nil {
			log.Info().Str("connector", name).Msg("Watch: connector removed")
		}
	}
}

func (m *Manager) managedConfig(name, class string, raw []byte) ManagedConfig {
	var mc *metrics.Connector
	if m.reg != nil {
		mc = m.reg.Connector(name)
	}
	db := m.db
	return ManagedConfig{
		Name:    name,
		Class:   class,
		Raw:     append([]byte(nil), raw...),
		Metrics: mc,
		Restart: RestartPolicy{Enabled: true},
		Build: func(raw []byte) (core.Connector, error) {
			// Expand ${ENV} only at build time so the stored config keeps secrets
			// as references (GET config never leaks expanded values).
			return registry.Get(class, registry.Config{
				Raw:     confenv.Expand(raw),
				Storage: db,
				Metrics: mc,
			})
		},
	}
}

func (m *Manager) track(name, path string, raw []byte) {
	m.mu.Lock()
	m.files[name] = fileEntry{path: path, hash: hashBytes(raw)}
	m.mu.Unlock()
}

func parseHeader(raw []byte) (name, class string, err error) {
	var pre preConfig
	if err := yaml.Unmarshal(raw, &pre); err != nil {
		return "", "", errors.Wrap(err, "parse config header")
	}
	if pre.Name == "" || pre.Class == "" {
		return "", "", errors.New("both name and class are required")
	}
	if !nameRe.MatchString(pre.Name) {
		return "", "", errors.Errorf("invalid connector name %q (allowed: letters, digits, . _ -)", pre.Name)
	}
	return pre.Name, pre.Class, nil
}

func hashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
