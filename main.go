package main

import (
	"fmt"
	"os"

	"github.com/asloutsman/claude-colors/internal/claudeconfig"
	"github.com/asloutsman/claude-colors/internal/cli"
	"github.com/asloutsman/claude-colors/internal/picker"
	"github.com/asloutsman/claude-colors/internal/theme"
)

func main() {
	settings, err := claudeconfig.DefaultPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	themesDir, err := claudeconfig.ThemesDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	p := theme.Paths{Settings: settings, ThemesDir: themesDir}

	if err := cli.Run(os.Args[1:], p, picker.Run, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
