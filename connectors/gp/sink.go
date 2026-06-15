// Package gp implements a Kafka -> Greenplum sink. Greenplum speaks the Postgres
// wire protocol, so the same connector works against a Postgres instance (used
// as a stand-in in docker-compose) and a real Greenplum cluster.
package gp

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Sterks/kafka-pipe/internal/kgox"
	"github.com/Sterks/kafka-pipe/internal/metrics"
	"github.com/Sterks/kafka-pipe/internal/router"
	"github.com/Sterks/kafka-pipe/internal/validate"
)

// maxParams keeps a single multi-row INSERT under Postgres' 65535 bind-param cap.
const maxParams = 60000

type Sink struct {
	cfg     SinkConfig
	pool    *pgxpool.Pool
	router  *router.Router
	metrics *metrics.Connector
	log     zerolog.Logger
	tables  map[string]tableMeta // cache: table -> columns/pk
}

type column struct {
	name  string
	isInt bool // integer-family => coerce JSON float64 to int64 before insert
}

type tableMeta struct {
	columns []column
	pk      string // empty => append-only insert (no upsert)
}

func NewSink(cfg SinkConfig) *Sink {
	return &Sink{cfg: cfg, metrics: metrics.NewConnector(), tables: make(map[string]tableMeta)}
}

// SetMetrics injects a registry-owned metrics handle (control-plane mode).
func (s *Sink) SetMetrics(m *metrics.Connector) {
	if m != nil {
		s.metrics = m
	}
}

func (s *Sink) Run(ctx context.Context) error {
	if err := validate.Struct(&s.cfg); err != nil {
		return err
	}
	s.log = log.With().Str("connector", s.cfg.Name).Logger()

	var err error
	if s.router, err = router.NewRouter(s.cfg.Routes); err != nil {
		return err
	}

	consumPool, err := kgox.NewConsumerPool(s.cfg.Kafka)
	if err != nil {
		return err
	}

	if s.pool, err = pgxpool.New(ctx, s.cfg.Greenplum.Url); err != nil {
		return errors.Wrap(err, "Greenplum: connect")
	}
	if err := s.pool.Ping(ctx); err != nil {
		return errors.Wrap(err, "Greenplum: ping")
	}

	s.log.Info().Msg("Kafka: Listening to topics...")
	consumPool.Listen(ctx, s.write)
	s.log.Info().Msg("Kafka: Disconnect")
	consumPool.Close()
	s.pool.Close()
	return nil
}

func (s *Sink) write(ctx context.Context, fetches kgo.Fetches) error {
	var topic string
	var records []*kgo.Record
	fetches.EachPartition(func(p kgo.FetchTopicPartition) {
		topic = p.Topic
		records = append(records, p.Records...)
	})
	if len(records) == 0 {
		return nil
	}

	table := s.router.Route(topic)
	meta, err := s.tableMeta(ctx, table)
	if err != nil {
		return err
	}

	// Deserialize each record value into a column->value map, then project onto
	// the target table's columns in order.
	rows := make([][]any, 0, len(records))
	for _, rec := range records {
		var m map[string]any
		if err := s.cfg.Serde.Deserialize(&m, rec.Topic, rec.Value); err != nil {
			s.metrics.IncError()
			return errors.Wrapf(err, "Greenplum: deserialize (%s/%d/%d)", rec.Topic, rec.Partition, rec.Offset)
		}
		row := make([]any, len(meta.columns))
		for i, col := range meta.columns {
			v := m[col.name]
			if col.isInt {
				if f, ok := v.(float64); ok {
					v = int64(f) // JSON numbers decode to float64; bigint/int columns need int
				}
			}
			row[i] = v
		}
		rows = append(rows, row)
	}

	// A single INSERT ... ON CONFLICT cannot touch the same row twice, so collapse
	// duplicate PKs within the batch to the latest record (records are offset-ordered).
	rows = dedupeByPK(meta, rows)

	if err := s.upsert(ctx, table, meta, rows); err != nil {
		s.metrics.IncError()
		return err
	}

	s.metrics.AddConsumed(len(rows))
	s.metrics.AddTopicConsumed(topic, len(rows))
	s.metrics.SetBatchSize(len(rows))
	s.metrics.AddBatch()
	s.log.Info().Str("topic", topic).Str("table", table).Int("size", len(rows)).Msg("Greenplum: chunk upserted")
	return nil
}

// dedupeByPK keeps only the last row per primary-key value, preserving order.
// No-op when the table has no primary key.
func dedupeByPK(meta tableMeta, rows [][]any) [][]any {
	if meta.pk == "" {
		return rows
	}
	pkIdx := -1
	for i, c := range meta.columns {
		if c.name == meta.pk {
			pkIdx = i
			break
		}
	}
	if pkIdx < 0 {
		return rows
	}

	lastPos := make(map[any]int, len(rows))
	for i, row := range rows {
		lastPos[row[pkIdx]] = i
	}
	if len(lastPos) == len(rows) {
		return rows // no duplicates
	}
	out := make([][]any, 0, len(lastPos))
	for i, row := range rows {
		if lastPos[row[pkIdx]] == i {
			out = append(out, row)
		}
	}
	return out
}

// upsert writes rows in chunks, using ON CONFLICT when a primary key is known.
func (s *Sink) upsert(ctx context.Context, table string, meta tableMeta, rows [][]any) error {
	cols := len(meta.columns)
	if cols == 0 {
		return errors.Errorf("Greenplum: table %s has no columns", table)
	}
	perChunk := max(maxParams/cols, 1)

	for start := 0; start < len(rows); start += perChunk {
		end := min(start+perChunk, len(rows))
		sql, args := s.buildInsert(table, meta, rows[start:end])
		if _, err := s.pool.Exec(ctx, sql, args...); err != nil {
			return errors.Wrapf(err, "Greenplum: insert into %s", table)
		}
	}
	return nil
}

func (s *Sink) buildInsert(table string, meta tableMeta, rows [][]any) (string, []any) {
	cols := meta.columns
	var b strings.Builder
	fmt.Fprintf(&b, `INSERT INTO %s.%q (`, s.cfg.Greenplum.Schema, table)
	for i, c := range cols {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%q", c.name)
	}
	b.WriteString(") VALUES ")

	args := make([]any, 0, len(rows)*len(cols))
	n := 1
	for r, row := range rows {
		if r > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('(')
		for c := range cols {
			if c > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, "$%d", n)
			n++
			args = append(args, row[c])
		}
		b.WriteByte(')')
	}

	if meta.pk != "" && !s.cfg.Greenplum.AppendOnly {
		fmt.Fprintf(&b, ` ON CONFLICT (%q) DO UPDATE SET `, meta.pk)
		first := true
		for _, c := range cols {
			if c.name == meta.pk {
				continue
			}
			if !first {
				b.WriteByte(',')
			}
			first = false
			fmt.Fprintf(&b, "%q=EXCLUDED.%q", c.name, c.name)
		}
	}
	return b.String(), args
}

// isIntType reports whether an information_schema.data_type is integer-family.
func isIntType(dataType string) bool {
	switch dataType {
	case "smallint", "integer", "bigint":
		return true
	default:
		return false
	}
}

// tableMeta loads (and caches) the column list and primary key of a target table.
func (s *Sink) tableMeta(ctx context.Context, table string) (tableMeta, error) {
	if m, ok := s.tables[table]; ok {
		return m, nil
	}

	const colsSQL = `SELECT column_name, data_type FROM information_schema.columns
		WHERE table_schema = $1 AND table_name = $2 ORDER BY ordinal_position`
	rows, err := s.pool.Query(ctx, colsSQL, s.cfg.Greenplum.Schema, table)
	if err != nil {
		return tableMeta{}, errors.Wrap(err, "Greenplum: query columns")
	}
	var meta tableMeta
	for rows.Next() {
		var name, typ string
		if err := rows.Scan(&name, &typ); err != nil {
			rows.Close()
			return tableMeta{}, errors.Wrap(err, "Greenplum: scan column")
		}
		meta.columns = append(meta.columns, column{name: name, isInt: isIntType(typ)})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return tableMeta{}, errors.Wrap(err, "Greenplum: columns")
	}
	if len(meta.columns) == 0 {
		return tableMeta{}, errors.Errorf("Greenplum: table %s.%s not found or has no columns", s.cfg.Greenplum.Schema, table)
	}

	// Primary key (single column assumed). Absent => append-only insert.
	const pkSQL = `SELECT a.attname FROM pg_index i
		JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
		WHERE i.indrelid = ($1)::regclass AND i.indisprimary LIMIT 1`
	qualified := fmt.Sprintf("%s.%q", s.cfg.Greenplum.Schema, table)
	_ = s.pool.QueryRow(ctx, pkSQL, qualified).Scan(&meta.pk)

	s.tables[table] = meta
	return meta, nil
}
