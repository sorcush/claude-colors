package theme

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/asloutsman/claude-colors/internal/claudeconfig"
	"github.com/asloutsman/claude-colors/internal/state"
)

func setup(t *testing.T) Paths {
	t.Helper()
	state.DirOverride = t.TempDir()
	root := t.TempDir()
	return Paths{
		Settings:  filepath.Join(root, "settings.json"),
		ThemesDir: filepath.Join(root, "themes"),
	}
}

func readTheme(t *testing.T, p Paths) themeFile {
	t.Helper()
	b, err := os.ReadFile(p.themePath())
	if err != nil {
		t.Fatalf("read theme file: %v", err)
	}
	var tf themeFile
	if err := json.Unmarshal(b, &tf); err != nil {
		t.Fatalf("parse theme file: %v", err)
	}
	return tf
}

func TestApplyWritesThemeFileAndActivates(t *testing.T) {
	p := setup(t)
	if err := Apply(p, Options{UserColor: "#00FFFF", ClaudeColor: "#FFC107"}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	tf := readTheme(t, p)
	if tf.Name != Name || tf.Overrides["text"] != "#00FFFF" || tf.Overrides["claude"] != "#FFC107" {
		t.Errorf("theme file = %+v", tf)
	}
	m, _ := claudeconfig.Read(p.Settings)
	if m["theme"] != activation {
		t.Errorf("settings theme = %v, want %q", m["theme"], activation)
	}
	got, found, err := Current(p)
	if err != nil || !found {
		t.Fatalf("Current: found=%v err=%v", found, err)
	}
	if got.UserColor != "#00FFFF" || got.ClaudeColor != "#FFC107" {
		t.Errorf("Current = %+v", got)
	}
}

func TestApplyOmitsClaudeWhenEmpty(t *testing.T) {
	p := setup(t)
	_ = Apply(p, Options{UserColor: "#123456"})
	tf := readTheme(t, p)
	if _, ok := tf.Overrides["claude"]; ok {
		t.Error("claude override should be absent when ClaudeColor empty")
	}
}

func TestApplyUsesCurrentPresetAsBase(t *testing.T) {
	p := setup(t)
	_ = claudeconfig.Write(p.Settings, map[string]any{"theme": "light"})
	if err := Apply(p, Options{UserColor: "#222222"}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if tf := readTheme(t, p); tf.Base != "light" {
		t.Errorf("base = %q, want light", tf.Base)
	}
	st, _, _ := state.Load()
	if st.PrevTheme != "light" {
		t.Errorf("PrevTheme = %q, want light", st.PrevTheme)
	}
}

func TestUninstallRestoresPrevTheme(t *testing.T) {
	p := setup(t)
	_ = claudeconfig.Write(p.Settings, map[string]any{"theme": "dark"})
	_ = Apply(p, Options{UserColor: "#333333"})
	if err := Uninstall(p); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if _, found, _ := Current(p); found {
		t.Error("theme file still present after Uninstall")
	}
	m, _ := claudeconfig.Read(p.Settings)
	if m["theme"] != "dark" {
		t.Errorf("theme = %v, want dark restored", m["theme"])
	}
	if _, ok, _ := state.Load(); ok {
		t.Error("state still present after Uninstall")
	}
}

func TestUninstallDeletesThemeKeyWhenNoPrev(t *testing.T) {
	p := setup(t)
	_ = Apply(p, Options{UserColor: "#444444"}) // no prior theme key
	_ = Uninstall(p)
	m, _ := claudeconfig.Read(p.Settings)
	if _, ok := m["theme"]; ok {
		t.Errorf("theme key should be deleted, got %v", m["theme"])
	}
}

func TestReapplyUsesSavedState(t *testing.T) {
	p := setup(t)
	_ = Apply(p, Options{UserColor: "#0A0B0C"})
	// Simulate Claude resetting the active theme.
	m, _ := claudeconfig.Read(p.Settings)
	delete(m, "theme")
	_ = claudeconfig.Write(p.Settings, m)
	if err := Reapply(p); err != nil {
		t.Fatalf("Reapply: %v", err)
	}
	m2, _ := claudeconfig.Read(p.Settings)
	if m2["theme"] != activation {
		t.Error("Reapply did not re-activate theme")
	}
}

func TestReapplyWithoutStateErrors(t *testing.T) {
	p := setup(t)
	if err := Reapply(p); err == nil {
		t.Error("expected error reapplying with no state")
	}
}
