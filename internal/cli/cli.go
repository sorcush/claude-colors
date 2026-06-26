// Package cli dispatches claude-colors subcommands.
package cli

import (
	"fmt"
	"io"

	"github.com/asloutsman/claude-colors/internal/theme"
)

// LaunchFunc opens the interactive picker, returning the chosen options and
// whether the user saved (vs cancelled).
type LaunchFunc func(theme.Options) (theme.Options, bool, error)

// Run dispatches based on args (os.Args[1:]). With no flag it launches the picker.
func Run(args []string, p theme.Paths, launchPicker LaunchFunc, out io.Writer) error {
	flag := ""
	if len(args) > 0 {
		flag = args[0]
	}
	switch flag {
	case "":
		return runPicker(p, launchPicker, out)
	case "--reapply":
		if err := theme.Reapply(p); err != nil {
			return err
		}
		fmt.Fprintln(out, "Colors reapplied. Open a new terminal tab to see them.")
		return nil
	case "--uninstall":
		if err := theme.Uninstall(p); err != nil {
			return err
		}
		fmt.Fprintln(out, "Removed claude-colors theme; default colors restored.")
		return nil
	case "--print":
		cur, found, err := theme.Current(p)
		if err != nil {
			return err
		}
		if !found {
			fmt.Fprintln(out, "no claude-colors theme is active")
			return nil
		}
		fmt.Fprintf(out, "your text:    %s\nclaude text:  %s\n", cur.UserColor, orNone(cur.ClaudeColor))
		return nil
	case "-h", "--help":
		fmt.Fprintln(out, usage)
		return nil
	default:
		return fmt.Errorf("unknown flag %q\n%s", flag, usage)
	}
}

func runPicker(p theme.Paths, launchPicker LaunchFunc, out io.Writer) error {
	cur, _, _ := theme.Current(p)
	if cur.UserColor == "" {
		cur = theme.Options{UserColor: "#FFFFFF"}
	}
	result, saved, err := launchPicker(cur)
	if err != nil {
		return err
	}
	if !saved {
		fmt.Fprintln(out, "Cancelled; colors unchanged.")
		return nil
	}
	if err := theme.Apply(p, result); err != nil {
		return err
	}
	fmt.Fprintln(out, "Saved. Open a new terminal tab to see your colors.")
	return nil
}

func orNone(s string) string {
	if s == "" {
		return "(default)"
	}
	return s
}

const usage = `claude-colors — customize your Claude Code text color

usage:
  claude-colors             open the visual color picker
  claude-colors --reapply   re-apply your saved colors
  claude-colors --uninstall remove colors, restore defaults
  claude-colors --print     show current colors`
