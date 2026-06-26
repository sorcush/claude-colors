package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/asloutsman/claude-colors/internal/state"
	"github.com/asloutsman/claude-colors/internal/theme"
)

func paths(t *testing.T) theme.Paths {
	t.Helper()
	state.DirOverride = t.TempDir()
	root := t.TempDir()
	return theme.Paths{
		Settings:  filepath.Join(root, "settings.json"),
		ThemesDir: filepath.Join(root, "themes"),
	}
}

func noPicker(o theme.Options) (theme.Options, bool, error) { return o, false, nil }

func TestPrintWhenNothingApplied(t *testing.T) {
	var out bytes.Buffer
	if err := Run([]string{"--print"}, paths(t), noPicker, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), "no claude-colors theme") {
		t.Errorf("unexpected output: %q", out.String())
	}
}

func TestReapplyWithoutStateErrors(t *testing.T) {
	if err := Run([]string{"--reapply"}, paths(t), noPicker, &bytes.Buffer{}); err == nil {
		t.Error("expected error reapplying with no saved state")
	}
}

func TestUnknownFlagErrors(t *testing.T) {
	if err := Run([]string{"--bogus"}, paths(t), noPicker, &bytes.Buffer{}); err == nil {
		t.Error("expected error for unknown flag")
	}
}

func TestCancelledPickerLeavesNoTheme(t *testing.T) {
	p := paths(t)
	var out bytes.Buffer
	// noPicker returns saved=false -> cancelled.
	if err := Run(nil, p, noPicker, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), "Cancelled") {
		t.Errorf("expected Cancelled, got %q", out.String())
	}
	if _, found, _ := theme.Current(p); found {
		t.Error("theme should not be applied after cancel")
	}
}

func TestSavedPickerApplies(t *testing.T) {
	p := paths(t)
	save := func(o theme.Options) (theme.Options, bool, error) {
		return theme.Options{UserColor: "#ABCDEF"}, true, nil
	}
	if err := Run(nil, p, save, &bytes.Buffer{}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	cur, found, _ := theme.Current(p)
	if !found || cur.UserColor != "#ABCDEF" {
		t.Errorf("expected applied #ABCDEF, got found=%v %+v", found, cur)
	}
}
