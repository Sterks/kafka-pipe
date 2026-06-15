package supervisor

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, dir, file, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", file, err)
	}
}

func TestLoad_RegistersConnectors(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "a.yaml", "name: alpha\nclass: pg.Source\n")
	writeConfig(t, dir, "b.yml", "name: beta\nclass: ch.Sink\n")
	writeConfig(t, dir, "notes.txt", "ignored")

	s := New()
	if err := Load(s, dir, nil, nil); err != nil {
		t.Fatalf("Load: %v", err)
	}

	snap := s.Snapshot()
	if len(snap) != 2 {
		t.Fatalf("registered %d connectors, want 2", len(snap))
	}
	// Sorted by filename: a.yaml -> alpha, b.yml -> beta.
	if snap[0].Name != "alpha" || snap[0].Class != "pg.Source" {
		t.Errorf("conn[0] = %+v, want alpha/pg.Source", snap[0])
	}
	if snap[1].Name != "beta" || snap[1].Class != "ch.Sink" {
		t.Errorf("conn[1] = %+v, want beta/ch.Sink", snap[1])
	}
	for _, st := range snap {
		if st.State != StatePending {
			t.Errorf("connector %q state = %v, want pending", st.Name, st.State)
		}
	}
}

func TestLoad_EmptyDir(t *testing.T) {
	if err := Load(New(), t.TempDir(), nil, nil); err == nil {
		t.Fatal("expected error for dir with no configs")
	}
}

func TestLoad_MissingNameOrClass(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "bad.yaml", "class: pg.Source\n") // no name
	if err := Load(New(), dir, nil, nil); err == nil {
		t.Fatal("expected error for config missing name")
	}
}

func TestLoad_NotADir(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f.yaml")
	writeConfig(t, dir, "f.yaml", "name: x\nclass: y\n")
	if err := Load(New(), file, nil, nil); err == nil {
		t.Fatal("expected error when path is a file, not a dir")
	}
}
