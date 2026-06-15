//go:build integration

// Integration tests run against the services in docker-compose.yml.
//   make up
//   make test-integration
//
// Override endpoints via env: PG_URL, KAFKA_BROKER.
package pg

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func pgURL() string  { return env("PG_URL", "postgres://pipe:pipe@localhost:5432/pipe") }
func broker() string { return env("KAFKA_BROKER", "localhost:29092") }

func TestSnapshot_Integration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	const table = "public.snap_items"
	topic := "snaptest." + table

	// Arrange: fresh table with known rows.
	pool, err := pgxpool.New(ctx, pgURL())
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	for _, sql := range []string{
		`DROP TABLE IF EXISTS ` + table,
		`CREATE TABLE ` + table + ` (id bigint primary key, name text)`,
		`INSERT INTO ` + table + ` (id, name) SELECT g, 'name-' || g FROM generate_series(1, 100) g`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatalf("exec %q: %v", sql, err)
		}
	}

	// Act: run snapshot connector (blocks until all rows produced).
	var cfg SnapshotConfig
	cfg.Pg.Url = pgURL()
	cfg.Pg.Tables = []string{table}
	cfg.Kafka.Brokers = []string{broker()}
	cfg.Kafka.Topic.Prefix = "snaptest"
	cfg.Kafka.Topic.Partitions = 1
	cfg.Kafka.Batch.Size = 1000
	cfg.Kafka.Batch.Timeout = 100 * time.Millisecond

	if err := NewSnapshot(cfg).Run(ctx); err != nil {
		t.Fatalf("snapshot run: %v", err)
	}

	// Assert: consume produced records and verify count + payload shape.
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(broker()),
		kgo.ConsumeTopics(topic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	)
	if err != nil {
		t.Fatalf("kafka client: %v", err)
	}
	defer cl.Close()

	got := make(map[int64]string)
	deadline := time.After(30 * time.Second)
	for len(got) < 100 {
		select {
		case <-deadline:
			t.Fatalf("timed out: consumed %d/100 records", len(got))
		default:
		}

		pollCtx, pollCancel := context.WithTimeout(ctx, 5*time.Second)
		fetches := cl.PollFetches(pollCtx)
		pollCancel()
		if errs := fetches.Errors(); len(errs) > 0 {
			t.Fatalf("poll: %v", errs)
		}
		fetches.EachRecord(func(rec *kgo.Record) {
			var v struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
			}
			if err := json.Unmarshal(rec.Value, &v); err != nil {
				t.Errorf("unmarshal value: %v", err)
				return
			}
			got[v.ID] = v.Name
		})
	}

	for i := int64(1); i <= 100; i++ {
		want := fmt.Sprintf("name-%d", i)
		if got[i] != want {
			t.Fatalf("row %d = %q, want %q", i, got[i], want)
		}
	}
}
