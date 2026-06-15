package validate

import (
	"strings"
	"testing"
	"time"
)

type sample struct {
	Name string        `yaml:"name" validate:"required"`
	Size uint          `yaml:"size" validate:"default=10"`
	Flag bool          `yaml:"flag" validate:"default=true"`
	Dur  time.Duration `yaml:"dur" validate:"default=5s"`
	Str  string        `yaml:"str" validate:"default=hello"`
}

func TestStruct_AppliesDefaults(t *testing.T) {
	s := sample{Name: "x"}
	if err := Struct(&s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.Size != 10 {
		t.Errorf("Size = %d, want 10", s.Size)
	}
	if !s.Flag {
		t.Errorf("Flag = false, want true")
	}
	if s.Dur != 5*time.Second {
		t.Errorf("Dur = %v, want 5s", s.Dur)
	}
	if s.Str != "hello" {
		t.Errorf("Str = %q, want hello", s.Str)
	}
}

func TestStruct_DefaultsDoNotOverrideSetValues(t *testing.T) {
	s := sample{Name: "x", Size: 99, Str: "custom"}
	if err := Struct(&s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Size != 99 {
		t.Errorf("Size = %d, want 99 (preserved)", s.Size)
	}
	if s.Str != "custom" {
		t.Errorf("Str = %q, want custom (preserved)", s.Str)
	}
}

func TestStruct_RequiredError(t *testing.T) {
	err := Struct(&sample{})
	if err == nil {
		t.Fatal("expected validation error for missing Name, got nil")
	}
	var errs Errors
	if !errorsAs(err, &errs) {
		t.Fatalf("error type = %T, want validate.Errors", err)
	}
	if !strings.Contains(err.Error(), "name") {
		t.Fatalf("error %q does not mention field name", err.Error())
	}
}

type nested struct {
	Inner struct {
		Field string `yaml:"field" validate:"required"`
	} `yaml:"inner"`
}

func TestStruct_NamespacedPath(t *testing.T) {
	err := Struct(&nested{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "inner:field") {
		t.Fatalf("error %q missing namespaced path inner:field", err.Error())
	}
}

func TestErrors_WithNamespace(t *testing.T) {
	e := Errors{"field is required"}
	got := e.WithNamespace("serde").Error()
	want := "serde:field is required"
	if got != want {
		t.Fatalf("WithNamespace = %q, want %q", got, want)
	}
}

// errorsAs is a tiny local helper to avoid importing errors twice across files.
func errorsAs(err error, target *Errors) bool {
	e, ok := err.(Errors)
	if ok {
		*target = e
	}
	return ok
}
