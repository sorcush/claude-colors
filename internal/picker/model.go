package picker

import (
	"github.com/asloutsman/claude-colors/internal/color"
	"github.com/asloutsman/claude-colors/internal/theme"
)

// Target identifies which color the user is editing.
type Target int

const (
	TargetUser Target = iota
	TargetClaude
)

// baseClaude is the default Claude accent color shown until the user edits it.
var baseClaude = color.RGB{R: 215, G: 119, B: 87}

// Model is the picker state and a pure reducer over key/mouse events.
type Model struct {
	User      color.RGB
	Claude    color.RGB
	hasClaude bool // whether the claude override is set (vs base default)
	Active    Target
	Saved     bool
	Quit      bool
}

// New builds a Model from existing options, defaulting sensibly.
func New(in theme.Options) Model {
	u, err := color.ParseHex(in.UserColor)
	if err != nil {
		u = color.RGB{R: 255, G: 255, B: 255}
	}
	m := Model{User: u, Active: TargetUser, Claude: baseClaude}
	if c, err := color.ParseHex(in.ClaudeColor); err == nil {
		m.Claude, m.hasClaude = c, true
	}
	return m
}

func (m Model) active() color.RGB {
	if m.Active == TargetClaude {
		return m.Claude
	}
	return m.User
}

// adjust changes one channel (0=R,1=G,2=B) of the active color by delta, clamped.
func (m Model) adjust(delta, channel int) Model {
	c := m.active()
	switch channel {
	case 0:
		c.R = color.ClampInt(int(c.R) + delta)
	case 1:
		c.G = color.ClampInt(int(c.G) + delta)
	case 2:
		c.B = color.ClampInt(int(c.B) + delta)
	}
	if m.Active == TargetClaude {
		m.Claude, m.hasClaude = c, true
	} else {
		m.User = c
	}
	return m
}

// adjustAll nudges all three channels (used by plain arrows as a brightness nudge).
func (m Model) adjustAll(delta int) Model {
	return m.adjust(delta, 0).adjust(delta, 1).adjust(delta, 2)
}

// handleKey is the pure reducer for keyboard events (Bubble Tea key strings).
func (m Model) handleKey(key string) Model {
	switch key {
	case "tab":
		if m.Active == TargetUser {
			m.Active = TargetClaude
		} else {
			m.Active = TargetUser
		}
	case "r":
		return New(theme.Options{UserColor: "#FFFFFF"})
	case "enter":
		m.Saved, m.Quit = true, true
	case "esc", "ctrl+c":
		m.Quit = true
	case "up", "right":
		m = m.adjustAll(+1)
	case "down", "left":
		m = m.adjustAll(-1)
	}
	return m
}

// Result converts the model to theme.Options.
func (m Model) Result() theme.Options {
	o := theme.Options{UserColor: m.User.Hex()}
	if m.hasClaude {
		o.ClaudeColor = m.Claude.Hex()
	}
	return o
}
