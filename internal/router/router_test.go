package router

import "testing"

func TestRouter_Route(t *testing.T) {
	r, err := NewRouter(map[string]string{
		`^public\.transaction(_\d+)?$`: "transactions",
	})
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}

	tests := []struct {
		name string
		from string
		want string
	}{
		{"base relation matches", "public.transaction", "transactions"},
		{"partitioned relation matches", "public.transaction_42", "transactions"},
		{"no match returns input", "public.users", "public.users"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.Route(tt.from); got != tt.want {
				t.Fatalf("Route(%q) = %q, want %q", tt.from, got, tt.want)
			}
		})
	}
}

func TestRouter_EmptyRoutesPassthrough(t *testing.T) {
	r, err := NewRouter(nil)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	if got := r.Route("anything"); got != "anything" {
		t.Fatalf("Route = %q, want passthrough", got)
	}
}

func TestRouter_InvalidRegex(t *testing.T) {
	if _, err := NewRouter(map[string]string{"[": "x"}); err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}
