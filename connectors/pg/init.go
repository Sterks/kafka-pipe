package pg

import (
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"

	"github.com/Sterks/kafka-pipe/internal/core"
	"github.com/Sterks/kafka-pipe/internal/registry"
)

func init() {
	registry.Register("pg.Source", func(config registry.Config) (core.Connector, error) {
		var cfg SourceConfig
		if err := yaml.Unmarshal(config.Raw, &cfg); err != nil {
			return nil, errors.Wrap(err, "parse pg.Source config")
		}
		cfg.Storage = config.Storage
		src := NewSource(cfg)
		src.SetMetrics(config.Metrics)
		return src, nil
	})
	registry.Register("pg.Snapshot", func(config registry.Config) (core.Connector, error) {
		var cfg SnapshotConfig
		if err := yaml.Unmarshal(config.Raw, &cfg); err != nil {
			return nil, errors.Wrap(err, "parse pg.Snapshot config")
		}
		return NewSnapshot(cfg), nil
	})
}
