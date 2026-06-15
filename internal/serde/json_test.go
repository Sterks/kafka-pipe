package serde

import (
	"testing"
	"time"
)

type jsonRec struct {
	ID int       `json:"id"`
	T  time.Time `json:"t"`
}

func TestJSON_Deserialize_RFC3339(t *testing.T) {
	j := NewJSON(RFC3339)
	var rec jsonRec
	if err := j.Deserialize(&rec, "topic", []byte(`{"id":1,"t":"2023-06-13T10:20:30Z"}`)); err != nil {
		t.Fatalf("Deserialize: %v", err)
	}
	want := time.Date(2023, 6, 13, 10, 20, 30, 0, time.UTC)
	if !rec.T.Equal(want) {
		t.Fatalf("T = %v, want %v", rec.T, want)
	}
	if rec.ID != 1 {
		t.Fatalf("ID = %d, want 1", rec.ID)
	}
}

func TestJSON_Deserialize_TimestampMilli(t *testing.T) {
	j := NewJSON(TimestampMilli)
	var rec jsonRec
	ms := int64(1686651630000) // 2023-06-13T10:20:30Z
	if err := j.Deserialize(&rec, "topic", []byte(`{"id":2,"t":1686651630000}`)); err != nil {
		t.Fatalf("Deserialize: %v", err)
	}
	if !rec.T.Equal(time.UnixMilli(ms)) {
		t.Fatalf("T = %v, want %v", rec.T, time.UnixMilli(ms))
	}
}

func TestJSON_Deserialize_Timestamp(t *testing.T) {
	j := NewJSON(Timestamp)
	var rec jsonRec
	sec := int64(1686651630)
	if err := j.Deserialize(&rec, "topic", []byte(`{"id":3,"t":1686651630}`)); err != nil {
		t.Fatalf("Deserialize: %v", err)
	}
	if !rec.T.Equal(time.Unix(sec, 0)) {
		t.Fatalf("T = %v, want %v", rec.T, time.Unix(sec, 0))
	}
}

func TestJSON_Tag(t *testing.T) {
	if got := NewJSON(RFC3339).Tag(); got != "json" {
		t.Fatalf("Tag = %q, want json", got)
	}
}
