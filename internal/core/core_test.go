package core

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func saslNode(t *testing.T, src string) yaml.Node {
	t.Helper()
	var n yaml.Node
	if err := yaml.Unmarshal([]byte(src), &n); err != nil {
		t.Fatalf("unmarshal yaml: %v", err)
	}
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		return *n.Content[0]
	}
	return n
}

func TestNewSASLFromYAML(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantName string
		wantErr  bool
	}{
		{
			name:     "plain",
			src:      "protocol: plain\nuser: u\npass: p",
			wantName: "PLAIN",
		},
		{
			name:     "scram-256",
			src:      "protocol: scram-256\nuser: u\npass: p",
			wantName: "SCRAM-SHA-256",
		},
		{
			name:     "scram-512",
			src:      "protocol: scram-512\nuser: u\npass: p",
			wantName: "SCRAM-SHA-512",
		},
		{
			name:     "oauth",
			src:      "protocol: oauth\ntoken: tok",
			wantName: "OAUTHBEARER",
		},
		{
			name:    "unknown protocol",
			src:     "protocol: kerberos",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := newSASLFromYAML(saslNode(t, tt.src))
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("newSASLFromYAML: %v", err)
			}
			if m.Name() != tt.wantName {
				t.Fatalf("mechanism name = %q, want %q", m.Name(), tt.wantName)
			}
		})
	}
}

func TestConsumerPoolConfig_UnmarshalYAML_WithSASL(t *testing.T) {
	src := `
group: g
brokers: ["kafka:9092"]
topics: ["t"]
sasl:
  protocol: plain
  user: u
  pass: p
`
	var cfg ConsumerPoolConfig
	if err := yaml.Unmarshal([]byte(src), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if cfg.Group != "g" {
		t.Fatalf("Group = %q, want g", cfg.Group)
	}
	if cfg.SASL == nil {
		t.Fatal("SASL is nil, want plain mechanism")
	}
	if cfg.SASL.Name() != "PLAIN" {
		t.Fatalf("SASL name = %q, want PLAIN", cfg.SASL.Name())
	}
}

func TestConsumerPoolConfig_UnmarshalYAML_NoSASL(t *testing.T) {
	src := `
group: g
brokers: ["kafka:9092"]
topics: ["t"]
`
	var cfg ConsumerPoolConfig
	if err := yaml.Unmarshal([]byte(src), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if cfg.SASL != nil {
		t.Fatalf("SASL = %v, want nil", cfg.SASL)
	}
}
