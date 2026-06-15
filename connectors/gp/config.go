package gp

import (
	"gopkg.in/yaml.v3"

	"github.com/Sterks/kafka-pipe/internal/core"
	"github.com/Sterks/kafka-pipe/internal/serde"
)

type SinkConfig struct {
	Name      string                  `yaml:"name" validate:"required"`
	Kafka     core.ConsumerPoolConfig `yaml:"kafka"`
	Greenplum GreenplumConfig         `yaml:"greenplum"`
	Routes    map[string]string       `yaml:"routes"`
	Serde     serde.Serde             `yaml:"-" validate:"required"`
}

type GreenplumConfig struct {
	// Url is a Postgres-protocol connection string (Greenplum is wire-compatible).
	Url    string `yaml:"url" validate:"required,url"`
	Schema string `yaml:"schema" validate:"default=public"`
	// AppendOnly disables ON CONFLICT upsert (plain INSERT). Required for
	// Greenplum 6 (PG 9.4 base, no ON CONFLICT); CDC updates then duplicate.
	AppendOnly bool `yaml:"append_only"`
}

func (c *SinkConfig) UnmarshalYAML(node *yaml.Node) error {
	type inline SinkConfig // avoid recursive UnmarshalYAML
	var cfg struct {
		inline `yaml:",inline"`
		Serde  yaml.Node `yaml:"serde"`
	}
	if err := node.Decode(&cfg); err != nil {
		return err
	}
	*c = SinkConfig(cfg.inline)
	var err error
	c.Serde, err = serde.NewSerdeFromYAML(cfg.Serde)
	return err
}
