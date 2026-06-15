package logbuf

import (
	"sync"
	"testing"
)

func TestBuffer_WriteAndRecent(t *testing.T) {
	b := New(10)
	b.Write([]byte(`{"level":"info","time":"t1","message":"hello","connector":"a","topic":"x"}`))
	b.Write([]byte(`{"level":"warn","time":"t2","message":"careful","connector":"b"}`))

	all := b.Recent(0, "", "")
	if len(all) != 2 {
		t.Fatalf("recent = %d, want 2", len(all))
	}
	if all[0].Message != "hello" || all[0].Connector != "a" {
		t.Errorf("entry0 = %+v", all[0])
	}
	if all[0].Fields["topic"] != "x" {
		t.Errorf("extra field topic missing: %+v", all[0].Fields)
	}
	if all[0].Seq != 1 || all[1].Seq != 2 {
		t.Errorf("seq = %d,%d want 1,2", all[0].Seq, all[1].Seq)
	}
}

func TestBuffer_RingEviction(t *testing.T) {
	b := New(3)
	for _, m := range []string{"1", "2", "3", "4", "5"} {
		b.Write([]byte(`{"level":"info","message":"` + m + `"}`))
	}
	got := b.Recent(0, "", "")
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3 (ring cap)", len(got))
	}
	if got[0].Message != "3" || got[2].Message != "5" {
		t.Fatalf("ring contents = %v, want [3 4 5]", []string{got[0].Message, got[1].Message, got[2].Message})
	}
}

func TestBuffer_FilterConnectorAndLevel(t *testing.T) {
	b := New(10)
	b.Write([]byte(`{"level":"info","message":"i","connector":"a"}`))
	b.Write([]byte(`{"level":"error","message":"e","connector":"a"}`))
	b.Write([]byte(`{"level":"info","message":"i2","connector":"b"}`))

	if got := b.Recent(0, "a", ""); len(got) != 2 {
		t.Errorf("connector=a -> %d, want 2", len(got))
	}
	if got := b.Recent(0, "", "error"); len(got) != 1 {
		t.Errorf("minLevel=error -> %d, want 1", len(got))
	}
	if got := b.Recent(0, "a", "warn"); len(got) != 1 {
		t.Errorf("connector=a minLevel=warn -> %d, want 1", len(got))
	}
}

func TestBuffer_LimitKeepsNewest(t *testing.T) {
	b := New(10)
	for _, m := range []string{"1", "2", "3", "4"} {
		b.Write([]byte(`{"message":"` + m + `"}`))
	}
	got := b.Recent(2, "", "")
	if len(got) != 2 || got[0].Message != "3" || got[1].Message != "4" {
		t.Fatalf("limit=2 -> %v, want [3 4]", got)
	}
}

func TestBuffer_Subscribe(t *testing.T) {
	b := New(10)
	feed, cancel := b.Subscribe()
	defer cancel()

	b.Write([]byte(`{"level":"info","message":"live"}`))
	select {
	case e := <-feed:
		if e.Message != "live" {
			t.Fatalf("got %q, want live", e.Message)
		}
	default:
		t.Fatal("subscriber received nothing")
	}

	cancel()
	if _, ok := <-feed; ok {
		t.Fatal("feed not closed after cancel")
	}
}

func TestBuffer_NonJSONLine(t *testing.T) {
	b := New(5)
	b.Write([]byte("plain text line"))
	got := b.Recent(0, "", "")
	if len(got) != 1 || got[0].Message != "plain text line" {
		t.Fatalf("non-json handling = %+v", got)
	}
}

func TestBuffer_ConcurrentWrites(t *testing.T) {
	b := New(1000)
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.Write([]byte(`{"message":"x"}`))
			_ = b.Recent(10, "", "")
		}()
	}
	wg.Wait()
	if got := len(b.Recent(0, "", "")); got != 50 {
		t.Fatalf("entries = %d, want 50", got)
	}
}
