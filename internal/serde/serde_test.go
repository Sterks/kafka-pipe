package serde

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

func nodeFromYAML(t *testing.T, src string) yaml.Node {
	t.Helper()
	var n yaml.Node
	if err := yaml.Unmarshal([]byte(src), &n); err != nil {
		t.Fatalf("unmarshal yaml: %v", err)
	}
	// yaml.Unmarshal wraps content in a document node; unwrap to mapping node.
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		return *n.Content[0]
	}
	return n
}

func TestNewSerdeFromYAML_JSONDefault(t *testing.T) {
	s, err := NewSerdeFromYAML(nodeFromYAML(t, "time_format: rfc3339"))
	if err != nil {
		t.Fatalf("NewSerdeFromYAML: %v", err)
	}
	if s.Tag() != "json" {
		t.Fatalf("Tag = %q, want json (empty format defaults to json)", s.Tag())
	}
}

func TestNewSerdeFromYAML_JSONExplicit(t *testing.T) {
	s, err := NewSerdeFromYAML(nodeFromYAML(t, "format: json\ntime_format: timestamp"))
	if err != nil {
		t.Fatalf("NewSerdeFromYAML: %v", err)
	}
	if s.Tag() != "json" {
		t.Fatalf("Tag = %q, want json", s.Tag())
	}
}

func TestNewSerdeFromYAML_Avro(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schema.avsc")
	if err := os.WriteFile(path, []byte(avroSchema), 0o600); err != nil {
		t.Fatalf("write schema: %v", err)
	}
	src := "format: avro\nschemas:\n  topic: \"file://" + path + "\""
	s, err := NewSerdeFromYAML(nodeFromYAML(t, src))
	if err != nil {
		t.Fatalf("NewSerdeFromYAML: %v", err)
	}
	if s.Tag() != "avro" {
		t.Fatalf("Tag = %q, want avro", s.Tag())
	}
}

func TestNewSerdeFromYAML_Unknown(t *testing.T) {
	if _, err := NewSerdeFromYAML(nodeFromYAML(t, "format: protobuf")); err == nil {
		t.Fatal("expected error for unknown serde format, got nil")
	}
}

func TestNewSerdeFromYAML_AvroMissingSchemas(t *testing.T) {
	_, err := NewSerdeFromYAML(nodeFromYAML(t, "format: avro"))
	if err == nil {
		t.Fatal("expected validation error for missing schemas, got nil")
	}
}
