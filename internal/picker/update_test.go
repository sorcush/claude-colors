package picker

import (
	"testing"

	"github.com/asloutsman/claude-colors/internal/theme"
	tea "github.com/charmbracelet/bubbletea"
)

func TestUpdateArrowSelectsChannelThenAdjusts(t *testing.T) {
	tm := teaModel{m: New(theme.Options{UserColor: "#808080"})}

	// Down arrow should select Green (channel 1).
	out, _ := tm.Update(tea.KeyMsg{Type: tea.KeyDown})
	tm = out.(teaModel)
	if tm.m.Channel != 1 {
		t.Fatalf("after KeyDown, Channel = %d, want 1; String()=%q", tm.m.Channel, tea.KeyMsg{Type: tea.KeyDown}.String())
	}

	// Left arrow should lower Green only.
	out, _ = tm.Update(tea.KeyMsg{Type: tea.KeyLeft})
	tm = out.(teaModel)
	if tm.m.User.G != 127 || tm.m.User.R != 128 || tm.m.User.B != 128 {
		t.Errorf("after KeyLeft on Green: %+v", tm.m.User)
	}
}
