package confdiff

import (
	"reflect"
	"testing"
)

func TestFlatten(t *testing.T) {
	raw := []byte(`
name: orders
kafka:
  batch:
    size: 10000
    timeout: 5s
  brokers:
    - a:9092
    - b:9092
`)
	got, err := Flatten(raw)
	if err != nil {
		t.Fatalf("Flatten: %v", err)
	}
	if got["name"] != "orders" {
		t.Errorf("name = %q", got["name"])
	}
	if got["kafka:batch:size"] != "10000" {
		t.Errorf("kafka:batch:size = %q, want 10000", got["kafka:batch:size"])
	}
	if got["kafka:batch:timeout"] != "5s" {
		t.Errorf("kafka:batch:timeout = %q, want 5s", got["kafka:batch:timeout"])
	}
	if _, ok := got["kafka:brokers"]; !ok {
		t.Error("kafka:brokers (sequence) missing as leaf key")
	}
}

func TestChanged_Modified(t *testing.T) {
	a := []byte("kafka:\n  batch:\n    size: 10000\n")
	b := []byte("kafka:\n  batch:\n    size: 20000\n")
	got, err := Changed(a, b)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"kafka:batch:size"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Changed = %v, want %v", got, want)
	}
}

func TestChanged_AddedAndRemoved(t *testing.T) {
	a := []byte("pg:\n  slot: s1\n  old: x\n")
	b := []byte("pg:\n  slot: s1\n  new: y\n")
	got, err := Changed(a, b)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"pg:new", "pg:old"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Changed = %v, want %v", got, want)
	}
}

func TestChanged_NoDiff(t *testing.T) {
	a := []byte("name: x\nkafka:\n  group: g\n")
	got, err := Changed(a, a)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("Changed = %v, want empty", got)
	}
}
