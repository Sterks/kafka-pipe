package serde

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamba/avro/v2"
)

const avroSchema = `{
	"type": "record",
	"name": "Rec",
	"fields": [
		{"name": "id", "type": "long"},
		{"name": "name", "type": "string"}
	]
}`

type avroRec struct {
	ID   int64  `avro:"id"`
	Name string `avro:"name"`
}

func writeSchemaFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "schema.avsc")
	if err := os.WriteFile(path, []byte(avroSchema), 0o600); err != nil {
		t.Fatalf("write schema file: %v", err)
	}
	return path
}

func TestAvro_DeserializeRoundTrip(t *testing.T) {
	path := writeSchemaFile(t)
	a, err := NewAvro(map[string]string{"topic": "file://" + path})
	if err != nil {
		t.Fatalf("NewAvro: %v", err)
	}

	schema := avro.MustParse(avroSchema)
	encoded, err := avro.Marshal(schema, avroRec{ID: 7, Name: "neo"})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var got avroRec
	if err := a.Deserialize(&got, "topic", encoded); err != nil {
		t.Fatalf("Deserialize: %v", err)
	}
	if got.ID != 7 || got.Name != "neo" {
		t.Fatalf("got %+v, want {7 neo}", got)
	}
}

func TestAvro_UnknownTopic(t *testing.T) {
	path := writeSchemaFile(t)
	a, err := NewAvro(map[string]string{"topic": "file://" + path})
	if err != nil {
		t.Fatalf("NewAvro: %v", err)
	}
	if err := a.Deserialize(&avroRec{}, "other", []byte{}); err == nil {
		t.Fatal("expected error for unknown topic, got nil")
	}
}

func TestAvro_UnsupportedURI(t *testing.T) {
	if _, err := NewAvro(map[string]string{"topic": "ftp://nope"}); err == nil {
		t.Fatal("expected error for unsupported URI scheme, got nil")
	}
}

func TestAvro_Tag(t *testing.T) {
	a, _ := NewAvro(nil)
	if got := a.Tag(); got != "avro" {
		t.Fatalf("Tag = %q, want avro", got)
	}
}
