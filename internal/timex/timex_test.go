package timex

import (
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestDateTime_UnmarshalYAML(t *testing.T) {
	var v struct {
		At DateTime `yaml:"at"`
	}
	if err := yaml.Unmarshal([]byte(`at: "2023-06-13 10:20:30"`), &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	want := time.Date(2023, 6, 13, 10, 20, 30, 0, time.UTC)
	if !v.At.Equal(want) {
		t.Fatalf("At = %v, want %v", v.At.Time, want)
	}
}

func TestDateTime_UnmarshalYAML_Invalid(t *testing.T) {
	var v struct {
		At DateTime `yaml:"at"`
	}
	if err := yaml.Unmarshal([]byte(`at: "not-a-date"`), &v); err == nil {
		t.Fatal("expected parse error, got nil")
	}
}
