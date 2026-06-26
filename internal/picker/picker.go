package picker

import (
	"fmt"
	"strings"

	"github.com/asloutsman/claude-colors/internal/color"
	"github.com/asloutsman/claude-colors/internal/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// teaModel adapts Model to the Bubble Tea interface.
type teaModel struct{ m Model }

func (t teaModel) Init() tea.Cmd { return nil }

func (t teaModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch ev := msg.(type) {
	case tea.KeyMsg:
		switch ev.String() {
		case "shift+right":
			t.m = t.m.adjust(+10, t.m.Channel)
		case "shift+left":
			t.m = t.m.adjust(-10, t.m.Channel)
		default:
			t.m = t.m.handleKey(ev.String())
		}
		if t.m.Quit {
			return t, tea.Quit
		}
	case tea.MouseMsg:
		switch ev.Button {
		case tea.MouseButtonWheelUp:
			t.m = t.m.adjust(+5, t.m.Channel)
		case tea.MouseButtonWheelDown:
			t.m = t.m.adjust(-5, t.m.Channel)
		}
	}
	return t, nil
}

func swatch(c color.RGB) string {
	return lipgloss.NewStyle().Background(lipgloss.Color(c.Hex())).Width(20).Render(" ")
}

func channelBar(label string, v uint8, selected bool) string {
	const width = 24
	filled := int(int(v) * width / 255)
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	marker := "  "
	if selected {
		marker = "▸ "
	}
	line := fmt.Sprintf("%s%-6s %s %3d", marker, label, bar, v)
	if selected {
		return lipgloss.NewStyle().Bold(true).Render(line)
	}
	return line
}

func (t teaModel) View() string {
	m := t.m
	title := lipgloss.NewStyle().Bold(true).Render("Claude Colors")
	hint := lipgloss.NewStyle().Faint(true).Render(
		"Tab: you/Claude · ↑↓: pick R/G/B · ←→: adjust · Shift+←→: ×10 · wheel: adjust · R: reset · Enter: save · Esc: cancel")

	userHdr, claudeHdr := "  Your text", "  Claude's text"
	if m.Active == TargetUser {
		userHdr = "> Your text"
	} else {
		claudeHdr = "> Claude's text"
	}

	userLine := lipgloss.NewStyle().Foreground(lipgloss.Color(m.User.Hex())).Render("Your text looks like this")
	claudeLine := lipgloss.NewStyle().Foreground(lipgloss.Color(m.Claude.Hex())).Render("Claude's text looks like this")

	cur := m.active()

	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", title)
	fmt.Fprintf(&b, "%-22s%s\n", userHdr, claudeHdr)
	fmt.Fprintf(&b, "%s   %s\n", swatch(m.User), swatch(m.Claude))
	fmt.Fprintf(&b, "%-22s%s\n\n", m.User.Hex(), m.Claude.Hex())
	fmt.Fprintf(&b, "%s\n%s\n\n", userLine, claudeLine)
	fmt.Fprintf(&b, "Editing: %s\n", targetName(m.Active))
	fmt.Fprintf(&b, "%s\n%s\n%s\n\n",
		channelBar("Red", cur.R, m.Channel == 0),
		channelBar("Green", cur.G, m.Channel == 1),
		channelBar("Blue", cur.B, m.Channel == 2))
	fmt.Fprintf(&b, "%s\n", hint)
	return b.String()
}

func targetName(tg Target) string {
	if tg == TargetClaude {
		return "Claude's text"
	}
	return "Your text"
}

// Run launches the interactive picker and returns the chosen options.
func Run(in theme.Options) (theme.Options, bool, error) {
	p := tea.NewProgram(teaModel{m: New(in)}, tea.WithAltScreen(), tea.WithMouseCellMotion())
	out, err := p.Run()
	if err != nil {
		return theme.Options{}, false, err
	}
	final := out.(teaModel).m
	return final.Result(), final.Saved, nil
}
