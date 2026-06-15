package set

import (
	"sort"
	"testing"
)

func TestSet_AddDedup(t *testing.T) {
	s := NewSet[string]()
	s.Add("a")
	s.Add("a")
	s.Add("b")

	got := s.Slice()
	sort.Strings(got)

	want := []string{"a", "b"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestSet_Empty(t *testing.T) {
	s := NewSet[int]()
	if got := s.Slice(); len(got) != 0 {
		t.Fatalf("empty set Slice() = %v, want []", got)
	}
}

func TestSet_IntDedup(t *testing.T) {
	s := NewSet[int]()
	for _, v := range []int{1, 2, 2, 3, 3, 3} {
		s.Add(v)
	}
	if got := len(s.Slice()); got != 3 {
		t.Fatalf("distinct count = %d, want 3", got)
	}
}
