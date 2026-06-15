package confenv

import "testing"

func TestExpand(t *testing.T) {
	t.Setenv("PG_PASS", "secret")
	t.Setenv("EMPTY", "")

	tests := []struct {
		name string
		in   string
		want string
	}{
		{"set var", "pass: ${PG_PASS}", "pass: secret"},
		{"unset var to empty", "x: ${MISSING}", "x: "},
		{"default unset", "x: ${MISSING:-fallback}", "x: fallback"},
		{"default not used when set", "x: ${PG_PASS:-fallback}", "x: secret"},
		{"colon-default on empty uses default", "x: ${EMPTY:-fallback}", "x: fallback"},
		{"dash-default on empty keeps empty", "x: ${EMPTY-fallback}", "x: "},
		{"dash-default on unset uses default", "x: ${MISSING-fallback}", "x: fallback"},
		{"multiple", "${PG_PASS}/${MISSING:-d}", "secret/d"},
		{"no refs", "plain: text", "plain: text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(Expand([]byte(tt.in))); got != tt.want {
				t.Fatalf("Expand(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
