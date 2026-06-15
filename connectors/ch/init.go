package ch

import (
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"

	"github.com/Sterks/kafka-pipe/internal/core"
	"github.com/Sterks/kafka-pipe/internal/registry"
)

func init() {
	registry.Register("ch.Sink", func(config registry.Config) (core.Connector, error) {
		var cfg SinkConfig
		if err := yaml.Unmarshal(config.Raw, &cfg); err != nil {
			return nil, errors.Wrap(err, "parse ch.Sink config")
		}
		cfg.DB = config.Storage
		sink := NewSink(cfg)
		sink.SetMetrics(config.Metrics)
		return sink, nil
	})
}
