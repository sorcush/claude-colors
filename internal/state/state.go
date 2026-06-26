// Package state persists the user's chosen colors so --reapply works
// even if Claude Code settings are wiped. Users never edit this file.
package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// State is the tool's internal record of the last applied colors.
type State struct {
	UserColor   string `json:"userColor"`
	ClaudeColor string `json:"claudeColor"`
	// PrevTheme is the settings.json "theme" value present before claude-colors
	// took over, restored on uninstall.
	PrevTheme string `json:"prevTheme,omitempty"`
}

// DirOverride, when non-empty, replaces the default config dir (tests).
var DirOverride string

func dir() (string, error) {
	if DirOverride != "" {
		return DirOverride, nil
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, ".config", "claude-colors"), nil
}

// Path returns the absolute path to the state file.
func Path() (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "state.json"), nil
}

// Load reads state; ok is false when no state file exists yet.
func Load() (State, bool, error) {
	p, err := Path()
	if err != nil {
		return State{}, false, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return State{}, false, nil
	}
	if err != nil {
		return State{}, false, err
	}
	var s State
	if err := json.Unmarshal(b, &s); err != nil {
		return State{}, false, err
	}
	return s, true, nil
}

// Save writes state, creating the config dir if needed.
func Save(s State) error {
	d, err := dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(d, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	p, _ := Path()
	return os.WriteFile(p, b, 0o644)
}

// Remove deletes the state file (no error if absent).
func Remove() error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
