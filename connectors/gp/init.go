package gp

import (
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"

	"github.com/Sterks/kafka-pipe/internal/core"
	"github.com/Sterks/kafka-pipe/internal/registry"
)

func init() {
	build := func(config registry.Config) (core.Connector, error) {
		var cfg SinkConfig
		if err := yaml.Unmarshal(config.Raw, &cfg); err != nil {
			return nil, errors.Wrap(err, "parse greenplum.Sink config")
		}
		sink := NewSink(cfg)
		sink.SetMetrics(config.Metrics)
		return sink, nil
	}
	registry.Register("greenplum.Sink", build)
	registry.Register("gp.Sink", build) // alias
}
