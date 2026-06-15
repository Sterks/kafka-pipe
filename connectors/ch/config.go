package ch

import (
	"context"

	"github.com/dgraph-io/badger/v4"
	"github.com/twmb/franz-go/pkg/kgo"
	"gopkg.in/yaml.v3"

	"github.com/Sterks/kafka-pipe/internal/core"
	"github.com/Sterks/kafka-pipe/internal/serde"
)

type SinkConfig struct {
	Name         string                  `yaml:"name" validate:"required"`
	Kafka        core.ConsumerPoolConfig `yaml:"kafka"`
	ClickHouse   ClickHouseConfig        `yaml:"click_house"`
	Serde        serde.Serde             `yaml:"-" validate:"required"`
	DB           *badger.DB              `yaml:"-" validate:"required"`
	Routes       map[string]string       `yaml:"routes"`
	BeforeInsert BeforeInsert            `yaml:"-"`
}

func (c *SinkConfig) UnmarshalYAML(node *yaml.Node) error {
	type inline SinkConfig // Avoid stack overflow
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

type BeforeInsert func(ctx context.Context, ser serde.Serde, batch []*kgo.Record) ([]any, error)

type ClickHouseConfig struct {
	Database string   `yaml:"database" validate:"required"`
	User     string   `yaml:"user" validate:"required"`
	Password string   `yaml:"password"`
	Addrs    []string `yaml:"addrs" validate:"min=1,dive,url"`
}
