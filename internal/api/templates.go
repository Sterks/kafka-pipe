package api

import "net/http"

// Template is a starter config skeleton for a connector class, shown in the UI's
// "new connector" dialog. ${ENV} references are expanded at connector build time.
type Template struct {
	Class       string `json:"class"`
	Label       string `json:"label"`
	Description string `json:"description"`
	YAML        string `json:"yaml"`
}

var templates = []Template{
	{
		Class:       "pg.Source",
		Label:       "PostgreSQL → Kafka",
		Description: "CDC via logical replication.",
		YAML: `name: my-source
class: pg.Source
log:
  pretty: true
  level: info
pg:
  url: postgres://${PG_USER:-pipe}:${PG_PASSWORD:-pipe}@postgres:5432/pipe
  publication: my_pub
  slot: my_slot
  tables:
    - public.orders
kafka:
  brokers:
    - kafka:9092
  topic:
    prefix: cdc
    partitions: 1
  batch:
    size: 2000
    timeout: 1s
`,
	},
	{
		Class:       "ch.Sink",
		Label:       "Kafka → ClickHouse",
		Description: "Batch insert into ClickHouse.",
		YAML: `name: my-ch-sink
class: ch.Sink
log:
  pretty: true
  level: info
kafka:
  group: my-ch
  brokers:
    - kafka:9092
  topics:
    - cdc.public.orders
  batch:
    size: 5000
    timeout: 1s
click_house:
  database: pipe
  user: ${CH_USER:-pipe}
  password: ${CH_PASSWORD:-pipe}
  addrs:
    - clickhouse:9000
routes:
  cdc.public.orders: orders
serde:
  format: json
`,
	},
	{
		Class:       "s3.Sink",
		Label:       "Kafka → S3",
		Description: "Archive gzip-JSON objects.",
		YAML: `name: my-s3-sink
class: s3.Sink
log:
  pretty: true
  level: info
kafka:
  group: my-s3
  brokers:
    - kafka:9092
  topics:
    - cdc.public.orders
  batch:
    size: 5000
    timeout: 5s
s3:
  ssl: false
  endpoint: minio:9000
  bucket: kafka-pipe
  id: ${S3_ID:-pipe}
  secret: ${S3_SECRET:-pipe12345}
group_time_interval: 1h
`,
	},
	{
		Class:       "greenplum.Sink",
		Label:       "Kafka → Greenplum",
		Description: "Upsert into Greenplum (Postgres-compatible).",
		YAML: `name: my-gp-sink
class: greenplum.Sink
log:
  pretty: true
  level: info
kafka:
  group: my-gp
  brokers:
    - kafka:9092
  topics:
    - cdc.public.orders
  batch:
    size: 5000
    timeout: 1s
greenplum:
  url: postgres://${GP_USER:-pipe}:${GP_PASSWORD:-pipe}@greenplum:5432/pipe
  schema: public
  append_only: false
routes:
  cdc.public.orders: orders
serde:
  format: json
`,
	},
	{
		Class:       "pg.Snapshot",
		Label:       "PostgreSQL snapshot → Kafka",
		Description: "One-off table dump to Kafka.",
		YAML: `name: my-snapshot
class: pg.Snapshot
log:
  pretty: true
  level: info
pg:
  url: postgres://${PG_USER:-pipe}:${PG_PASSWORD:-pipe}@postgres:5432/pipe
  tables:
    - public.orders
kafka:
  brokers:
    - kafka:9092
  topic:
    prefix: snapshot
`,
	},
}

func (s *Server) listTemplates(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, templates)
}
