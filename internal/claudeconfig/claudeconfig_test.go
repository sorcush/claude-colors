package claudeconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadMissingReturnsEmptyMap(t *testing.T) {
	m, err := Read(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatalf("Read missing: %v", err)
	}
	if len(m) != 0 {
		t.Errorf("want empty map, got %v", m)
	}
}

func TestWriteThenReadPreservesUnknownKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(`{"model":"opus","permissions":{"x":1}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m, _ := Read(p)
	m["theme"] = "custom:claude-colors"
	if err := Write(p, m); err != nil {
		t.Fatalf("Write: %v", err)
	}
	back, _ := Read(p)
	if back["model"] != "opus" {
		t.Error("lost unknown key 'model'")
	}
	if back["theme"] != "custom:claude-colors" {
		t.Error("did not persist new key")
	}
}

func TestBackupCopiesExistingFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(p, []byte(`{"a":1}`), 0o644)
	bp, err := Backup(p)
	if err != nil {
		t.Fatalf("Backup: %v", err)
	}
	if b, _ := os.ReadFile(bp); string(b) != `{"a":1}` {
		t.Error("backup content mismatch")
	}
	if !strings.Contains(bp, ".claude-colors.bak.") {
		t.Errorf("unexpected backup name %q", bp)
	}
}

func TestThemesDirEndsCorrectly(t *testing.T) {
	d, err := ThemesDir()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(d, filepath.Join(".claude", "themes")) {
		t.Errorf("ThemesDir = %q, want suffix .claude/themes", d)
	}
}
