package picker

import (
	"testing"

	"github.com/asloutsman/claude-colors/internal/theme"
)

func TestNewLoadsOptions(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFC107", ClaudeColor: "#00FF00"})
	if m.User.Hex() != "#FFC107" || m.Claude.Hex() != "#00FF00" {
		t.Errorf("New mapped wrong: %+v", m)
	}
	if m.Active != TargetUser {
		t.Error("expected user panel active first")
	}
}

func TestNewWithoutClaudeUsesBaseAndDoesNotOverride(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFFFFF"})
	if m.hasClaude {
		t.Error("claude should not be marked overridden")
	}
	if m.Result().ClaudeColor != "" {
		t.Error("Result should omit claude when not edited")
	}
}

func TestTabSwitchesTarget(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFFFFF"})
	m = m.handleKey("tab")
	if m.Active != TargetClaude {
		t.Error("tab did not switch to claude")
	}
	m = m.handleKey("tab")
	if m.Active != TargetUser {
		t.Error("tab did not switch back to user")
	}
}

func TestEditingClaudeMarksOverride(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFFFFF"})
	m = m.handleKey("tab").adjust(-10, 0)
	if !m.hasClaude {
		t.Error("editing claude should mark it overridden")
	}
	if m.Result().ClaudeColor == "" {
		t.Error("Result should include claude after edit")
	}
}

func TestAdjustClampsActiveChannel(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFFFFF"}) // 255,255,255
	m = m.adjust(+10, 0)                          // R clamps at 255
	if m.User.R != 255 {
		t.Errorf("R = %d, want 255", m.User.R)
	}
	m = m.adjust(-300, 1) // G -> 0
	if m.User.G != 0 {
		t.Errorf("G = %d, want 0", m.User.G)
	}
}

func TestResultReflectsEdits(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFFFFF"})
	m = m.adjust(-255, 0).adjust(-255, 1) // R=0,G=0,B=255 -> #0000FF
	if got := m.Result().UserColor; got != "#0000FF" {
		t.Errorf("UserColor = %s, want #0000FF", got)
	}
}

func TestEnterAndEscSetFlags(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFFFFF"})
	if e := m.handleKey("enter"); !e.Saved || !e.Quit {
		t.Error("enter should set Saved and Quit")
	}
	if e := m.handleKey("esc"); e.Saved || !e.Quit {
		t.Error("esc should set Quit, not Saved")
	}
}

func TestResetRestoresWhite(t *testing.T) {
	m := New(theme.Options{UserColor: "#123456"})
	m = m.handleKey("r")
	if m.User.Hex() != "#FFFFFF" {
		t.Errorf("reset User = %s, want #FFFFFF", m.User.Hex())
	}
}
