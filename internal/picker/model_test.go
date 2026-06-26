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

func TestUpDownSelectChannelAndLeftRightAdjustIt(t *testing.T) {
	m := New(theme.Options{UserColor: "#808080"}) // 128,128,128
	// default channel is R (0)
	m = m.handleKey("right") // R: 128 -> 129
	if m.User.R != 129 || m.User.G != 128 || m.User.B != 128 {
		t.Errorf("right should only change R: %+v", m.User)
	}
	m = m.handleKey("down")  // select G (1)
	m = m.handleKey("left")  // G: 128 -> 127
	if m.Channel != 1 || m.User.G != 127 || m.User.R != 129 {
		t.Errorf("down+left should only change G: ch=%d %+v", m.Channel, m.User)
	}
	m = m.handleKey("down").handleKey("down") // 1->2->0 wraps
	if m.Channel != 0 {
		t.Errorf("channel wrap = %d, want 0", m.Channel)
	}
	m = m.handleKey("up") // 0 -> 2 (B)
	if m.Channel != 2 {
		t.Errorf("up from 0 = %d, want 2 (B)", m.Channel)
	}
}

func TestResetRestoresWhite(t *testing.T) {
	m := New(theme.Options{UserColor: "#123456"})
	m = m.handleKey("r")
	if m.User.Hex() != "#FFFFFF" {
		t.Errorf("reset User = %s, want #FFFFFF", m.User.Hex())
	}
}
