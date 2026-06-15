package registry

import (
	"github.com/dgraph-io/badger/v4"
	"github.com/pkg/errors"

	"github.com/Sterks/kafka-pipe/internal/core"
	"github.com/Sterks/kafka-pipe/internal/metrics"
)

type Init func(cfg Config) (core.Connector, error)

type Config struct {
	Raw     []byte
	Storage *badger.DB
	// Metrics is the per-connector metrics handle. May be nil in legacy
	// single-connector mode; connectors must nil-check before use.
	Metrics *metrics.Connector
}

var connectors = make(map[string]Init)

func Register(class string, conn Init) {
	connectors[class] = conn
}

func Get(class string, cfg Config) (core.Connector, error) {
	init, ok := connectors[class]
	if !ok {
		return nil, errors.Errorf("unknown connector class: %s", class)
	}
	return init(cfg)
}
