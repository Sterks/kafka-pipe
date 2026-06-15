package pg

import "testing"

func newCfg(prefix string, routes map[string]string) *SourceConfig {
	cfg := &SourceConfig{}
	cfg.Kafka.Topic.Prefix = prefix
	cfg.Kafka.Topic.Routes = routes
	return cfg
}

func TestTopicResolver_PrefixOnly(t *testing.T) {
	r, err := newTopicResolver(newCfg("cdc", nil))
	if err != nil {
		t.Fatalf("newTopicResolver: %v", err)
	}
	if got := r.resolve("public.users"); got != "cdc.public.users" {
		t.Fatalf("resolve = %q, want cdc.public.users", got)
	}
}

func TestTopicResolver_NoPrefix(t *testing.T) {
	r, err := newTopicResolver(newCfg("", nil))
	if err != nil {
		t.Fatalf("newTopicResolver: %v", err)
	}
	if got := r.resolve("public.users"); got != "public.users" {
		t.Fatalf("resolve = %q, want public.users", got)
	}
}

func TestTopicResolver_RouteMatch(t *testing.T) {
	r, err := newTopicResolver(newCfg("cdc", map[string]string{
		`^public\.transaction(_\d+)?$`: "public.transaction",
	}))
	if err != nil {
		t.Fatalf("newTopicResolver: %v", err)
	}

	for _, rel := range []string{"public.transaction", "public.transaction_7"} {
		if got := r.resolve(rel); got != "cdc.public.transaction" {
			t.Fatalf("resolve(%q) = %q, want cdc.public.transaction", rel, got)
		}
	}
}

func TestTopicResolver_Cache(t *testing.T) {
	r, err := newTopicResolver(newCfg("cdc", nil))
	if err != nil {
		t.Fatalf("newTopicResolver: %v", err)
	}
	first := r.resolve("public.orders")
	if _, ok := r.cache["public.orders"]; !ok {
		t.Fatal("resolve did not populate cache")
	}
	if second := r.resolve("public.orders"); second != first {
		t.Fatalf("cached resolve = %q, want %q", second, first)
	}
}

func TestTopicResolver_InvalidRegex(t *testing.T) {
	if _, err := newTopicResolver(newCfg("cdc", map[string]string{"[": "x"})); err == nil {
		t.Fatal("expected error for invalid route regex, got nil")
	}
}
