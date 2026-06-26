// Package theme applies the claude-colors custom theme to Claude Code.
//
// A custom theme is a file ~/.claude/themes/claude-colors.json of shape
//
//	{ "name": "claude-colors", "base": "dark", "overrides": { "text": "#RRGGBB" } }
//
// activated by setting settings.json "theme" to "custom:claude-colors".
package theme

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/asloutsman/claude-colors/internal/claudeconfig"
	"github.com/asloutsman/claude-colors/internal/state"
)

// Name is the custom theme's name (and file/activation stem).
const Name = "claude-colors"

// activation is the settings.json "theme" value that selects this theme.
const activation = "custom:" + Name

// defaultBase is used when no current preset can be inferred.
const defaultBase = "dark"

// Paths locates the settings file and the custom-themes directory.
type Paths struct {
	Settings  string
	ThemesDir string
}

// Options describes the user's chosen colors.
type Options struct {
	UserColor   string // "#RRGGBB"; required
	ClaudeColor string // "#RRGGBB"; "" leaves the base claude color
}

type themeFile struct {
	Name      string            `json:"name"`
	Base      string            `json:"base"`
	Overrides map[string]string `json:"overrides"`
}

func (p Paths) themePath() string { return filepath.Join(p.ThemesDir, Name+".json") }

// isPreset reports whether s names a built-in preset (not empty, not a custom theme).
func isPreset(s string) bool { return s != "" && !strings.HasPrefix(s, "custom:") }

func readThemeFile(path string) (themeFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return themeFile{}, err
	}
	var tf themeFile
	if err := json.Unmarshal(b, &tf); err != nil {
		return themeFile{}, err
	}
	return tf, nil
}

func writeThemeFile(path string, tf themeFile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(tf, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// Apply writes the theme file, activates it in settings, and saves state.
func Apply(p Paths, opts Options) error {
	if opts.UserColor == "" {
		return errors.New("UserColor is required")
	}
	m, err := claudeconfig.Read(p.Settings)
	if err != nil {
		return err
	}
	cur, _ := m["theme"].(string)

	// Pick a base preset: prefer the current preset, else the existing theme
	// file's base, else the default.
	base := defaultBase
	if isPreset(cur) {
		base = cur
	} else if tf, err := readThemeFile(p.themePath()); err == nil && tf.Base != "" {
		base = tf.Base
	}

	// Remember the theme to restore on uninstall. If we already own the active
	// theme, keep the previously recorded PrevTheme.
	prev := cur
	if cur == activation {
		prev = ""
		if st, ok, _ := state.Load(); ok {
			prev = st.PrevTheme
		}
	}

	overrides := map[string]string{"text": opts.UserColor}
	if opts.ClaudeColor != "" {
		overrides["claude"] = opts.ClaudeColor
	}
	if err := writeThemeFile(p.themePath(), themeFile{Name: Name, Base: base, Overrides: overrides}); err != nil {
		return err
	}

	if _, err := claudeconfig.Backup(p.Settings); err != nil {
		return err
	}
	m["theme"] = activation
	if err := claudeconfig.Write(p.Settings, m); err != nil {
		return err
	}

	return state.Save(state.State{
		UserColor:   opts.UserColor,
		ClaudeColor: opts.ClaudeColor,
		PrevTheme:   prev,
	})
}

// Reapply re-applies the last saved colors.
func Reapply(p Paths) error {
	st, ok, err := state.Load()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("no saved colors to reapply; run claude-colors first")
	}
	return Apply(p, Options{UserColor: st.UserColor, ClaudeColor: st.ClaudeColor})
}

// Uninstall removes the theme file, restores the prior theme, and clears state.
func Uninstall(p Paths) error {
	if err := os.Remove(p.themePath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	m, err := claudeconfig.Read(p.Settings)
	if err != nil {
		return err
	}
	if _, err := claudeconfig.Backup(p.Settings); err != nil {
		return err
	}
	if cur, _ := m["theme"].(string); cur == activation {
		st, _, _ := state.Load()
		if st.PrevTheme != "" {
			m["theme"] = st.PrevTheme
		} else {
			delete(m, "theme")
		}
		if err := claudeconfig.Write(p.Settings, m); err != nil {
			return err
		}
	}
	return state.Remove()
}

// Current reads the applied claude-colors overrides, if the theme file exists.
func Current(p Paths) (Options, bool, error) {
	tf, err := readThemeFile(p.themePath())
	if errors.Is(err, os.ErrNotExist) {
		return Options{}, false, nil
	}
	if err != nil {
		return Options{}, false, err
	}
	return Options{
		UserColor:   tf.Overrides["text"],
		ClaudeColor: tf.Overrides["claude"],
	}, true, nil
}
