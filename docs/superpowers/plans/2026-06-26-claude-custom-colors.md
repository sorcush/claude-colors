# claude-colors Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build `claude-colors`, a single-binary macOS tool with an in-terminal visual color picker that recolors the user's Claude Code text by writing a native custom theme.

**Architecture:** A Go CLI. Pure data packages (`color`, `palette`, `state`, `claudeconfig`) handle hex math, the base palette, internal state, and reading/writing Claude Code's settings JSON. A `theme` package orchestrates them to apply/reapply/uninstall a custom theme named `claude-colors`. A Bubble Tea `picker` package provides the mouse-driven TUI. `main.go` dispatches subcommands.

**Tech Stack:** Go 1.22+, Bubble Tea + Lipgloss (TUI), standard library for JSON/IO. Ships as a single statically-linked binary with zero runtime dependencies.

## Global Constraints

- **Output artifact:** one statically-linked binary, **zero runtime dependencies** (build-time Go modules only).
- **Never patch or read the Claude Code binary at runtime.** The only persistence mechanism is writing a custom theme file and editing Claude Code's `settings.json` `theme` key.
- **Theme name is exactly** `claude-colors`. Color values are hex strings formatted `#RRGGBB` (uppercase).
- **Every settings write is preceded by a timestamped backup** and performed atomically (temp file + rename).
- **Target platform:** macOS (mechanism is OS-agnostic; do not add Windows/Linux-specific code).

---

## REVISION (post Task 0) — supersedes Tasks 2, 3, 5, 6, 7, 8 where they conflict

Task 0 confirmed the real schema (see `docs/superpowers/notes/schema-findings.md`). It is
simpler than the plan first assumed. **This revision is authoritative; follow it over the
original code blocks below where they differ.**

- **Custom theme = a file** `~/.claude/themes/<name>.json` of shape
  `{ "name": "<name>", "base": "dark", "overrides": { "text": "#RRGGBB", "claude": "#RRGGBB" } }`.
  `overrides` is partial; Claude fills the rest from `base`.
- **Activation** = `~/.claude/settings.json` → `"theme": "custom:<name>"`. There is no
  `customThemes` array and no `activeCustomTheme` key.
- **Task 2 (`palette`) is DROPPED.** No embedded palette / `base_dark.json` is needed.
- **`theme.Options` = `{ UserColor, ClaudeColor string }`** (no `Background`). The gray
  message background is not themeable → **background toggle dropped from v1** (no `b` key,
  no `Background` field anywhere).
- **`state.State` = `{ UserColor, ClaudeColor, PrevTheme string }`** (`PrevTheme` is the
  prior `settings.json` `theme` value, for restore on uninstall).
- **`theme` package API** (Task 5, rewritten):
  - `theme.Name = "claude-colors"`
  - `theme.Paths{ Settings, ThemesDir string }`
  - `theme.Apply(p Paths, opts Options) error` — choose `base` from the current
    `settings.theme` if it is a preset (`dark`/`light`/…) else `"dark"`; write the theme
    file (`overrides.text`=UserColor, `overrides.claude`=ClaudeColor when non-empty);
    backup + set `settings.theme = "custom:claude-colors"`; save state (`PrevTheme`).
  - `theme.Reapply(p Paths) error`; `theme.Uninstall(p Paths) error` (delete theme file,
    restore/clear `settings.theme`, remove state); `theme.Current(p Paths) (Options, bool, error)`.
- **`claudeconfig`** keeps `DefaultPath()` (settings.json) and adds
  `ThemesDir() (string, error)` → `~/.claude/themes`.
- **`cli`** `--print` shows your text + Claude text only (no background line). The injected
  picker signature is unchanged (`func(theme.Options) (theme.Options, bool, error)`).
- **`picker`** Model drops `Background`; `New`/`Result` use the 2-field `Options`; remove the
  `b` toggle and its view line.

---

## Task 0: Schema spike — lock the real settings shape

**Purpose:** Confirm (1) which file Claude Code writes a custom theme to, (2) the exact JSON shape (`customThemes` entry: full `colors` map vs `extends`+overrides; whether a top-level `theme` key must also be set), (3) the accepted color value format, and (4) the exact default `dark` palette. Subsequent tasks embed the captured palette and target the confirmed file.

**Files:**
- Create: `internal/palette/base_dark.json` (the captured default palette)
- Create: `docs/superpowers/notes/schema-findings.md` (documented findings)

- [ ] **Step 1: Snapshot settings before**

```bash
cp ~/.claude/settings.json /tmp/cc-settings.before.json 2>/dev/null || echo '{}' > /tmp/cc-settings.before.json
cp ~/.claude.json /tmp/cc-dotclaude.before.json 2>/dev/null || true
```

- [ ] **Step 2: Create a custom theme through the UI**

Run `claude`, then `/theme`, choose **New custom theme** (fork the `dark` preset), set the `text` color to an obvious value like `#FF00FF`, save, and exit Claude.

- [ ] **Step 3: Diff to find the file and shape**

```bash
diff <(jq -S . /tmp/cc-settings.before.json) <(jq -S . ~/.claude/settings.json) || true
diff <(jq -S . /tmp/cc-dotclaude.before.json 2>/dev/null) <(jq -S . ~/.claude.json) || true
```

Identify which file gained `customThemes` / `activeCustomTheme`. That file is the target path.

- [ ] **Step 4: Extract the captured base palette**

From whichever file changed, write the forked theme's full `colors` object to the embed file:

```bash
# adjust the file path below to whichever file Step 3 showed changed:
jq '.customThemes[] | select(.name|test("custom"; "i")) | .colors' ~/.claude/settings.json > internal/palette/base_dark.json
cat internal/palette/base_dark.json
```

Verify it is a JSON object whose keys are a superset of the 17 keys in Global Constraints and whose values are `#RRGGBB` strings.

- [ ] **Step 5: Record findings**

Write `docs/superpowers/notes/schema-findings.md` capturing, with exact values:
- Settings file path that holds custom themes (`SETTINGS_PATH`).
- Whether a custom theme entry stores a full `colors` map or `extends`+partial (`SCHEMA_KIND`).
- Whether a top-level `theme` key must also equal the theme name to activate it (`NEEDS_THEME_KEY`).
- Whether the `background` key controls the gray message block, and what value visually disables it (`BACKGROUND_OFF_VALUE`) — test by editing `background` and reopening Claude.
- The accepted color value format.

- [ ] **Step 6: Restore your settings**

In Claude, `/theme` → pick your normal theme (or restore from `/tmp/cc-settings.before.json`). Confirm `claude` runs normally.

- [ ] **Step 7: Commit**

```bash
git add internal/palette/base_dark.json docs/superpowers/notes/schema-findings.md
git commit -m "chore: capture Claude Code custom-theme schema and base dark palette"
```

> **Plan dependency:** Tasks below assume `SCHEMA_KIND = full colors map`, `SETTINGS_PATH = ~/.claude/settings.json`, and activation via `activeCustomTheme`. If Step 5 found otherwise, adjust the noted constants in Tasks 4–5 (the code locations are called out inline).

---

## Task 1: Project scaffold + `color` package

**Files:**
- Create: `go.mod`, `main.go`
- Create: `internal/color/color.go`, `internal/color/color_test.go`

**Interfaces:**
- Produces: `color.RGB{R,G,B uint8}`; `color.ParseHex(s string) (RGB, error)`; `(RGB).Hex() string`; `color.ClampInt(v int) uint8`.

- [ ] **Step 1: Initialize the module and a buildable stub**

```bash
go mod init github.com/asloutsman/claude-colors
printf 'package main\n\nfunc main() {}\n' > main.go
go build ./... && echo OK
```

- [ ] **Step 2: Write the failing test**

`internal/color/color_test.go`:

```go
package color

import "testing"

func TestParseHexRoundTrip(t *testing.T) {
	cases := map[string]RGB{
		"#FFFFFF": {255, 255, 255},
		"ffc107":  {255, 193, 7},
		"#000000": {0, 0, 0},
	}
	for in, want := range cases {
		got, err := ParseHex(in)
		if err != nil {
			t.Fatalf("ParseHex(%q) error: %v", in, err)
		}
		if got != want {
			t.Errorf("ParseHex(%q) = %+v, want %+v", in, got, want)
		}
	}
	if RGB{255, 193, 7}.Hex() != "#FFC107" {
		t.Errorf("Hex() = %q, want #FFC107", RGB{255, 193, 7}.Hex())
	}
}

func TestParseHexErrors(t *testing.T) {
	for _, bad := range []string{"", "#fff", "xyzxyz", "#12345g"} {
		if _, err := ParseHex(bad); err == nil {
			t.Errorf("ParseHex(%q) expected error", bad)
		}
	}
}

func TestClampInt(t *testing.T) {
	if ClampInt(-5) != 0 || ClampInt(300) != 255 || ClampInt(128) != 128 {
		t.Error("ClampInt out of range")
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/color/`
Expected: FAIL (undefined: RGB / ParseHex / ClampInt).

- [ ] **Step 4: Implement `color.go`**

`internal/color/color.go`:

```go
// Package color provides RGB values and hex (#RRGGBB) conversion.
package color

import (
	"fmt"
	"strings"
)

// RGB is a 24-bit color.
type RGB struct{ R, G, B uint8 }

// ParseHex accepts "#rrggbb" or "rrggbb" (case-insensitive).
func ParseHex(s string) (RGB, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return RGB{}, fmt.Errorf("invalid hex color %q: want 6 hex digits", s)
	}
	var r, g, b uint8
	if _, err := fmt.Sscanf(strings.ToLower(s), "%02x%02x%02x", &r, &g, &b); err != nil {
		return RGB{}, fmt.Errorf("invalid hex color %q: %w", s, err)
	}
	return RGB{r, g, b}, nil
}

// Hex returns the color as "#RRGGBB" (uppercase).
func (c RGB) Hex() string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

// ClampInt clamps an int to the 0..255 range and returns it as uint8.
func ClampInt(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./internal/color/`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add go.mod main.go internal/color/
git commit -m "feat: scaffold module and color (hex<->rgb) package"
```

---

## Task 2: `palette` package — base palette + theme builder

**Files:**
- Create: `internal/palette/palette.go`, `internal/palette/palette_test.go`
- Uses: `internal/palette/base_dark.json` (from Task 0)

**Interfaces:**
- Produces: `palette.Colors` (= `map[string]string`); `palette.Keys` (`[]string`, the 17 keys); `palette.BaseDark() Colors`; `palette.Build(base Colors, overrides map[string]string) Colors`.

- [ ] **Step 1: Write the failing test**

`internal/palette/palette_test.go`:

```go
package palette

import "testing"

func TestBaseDarkHasAllKeys(t *testing.T) {
	base := BaseDark()
	for _, k := range Keys {
		if _, ok := base[k]; !ok {
			t.Errorf("BaseDark missing key %q", k)
		}
	}
}

func TestBuildMergesOverridesWithoutMutating(t *testing.T) {
	base := BaseDark()
	out := Build(base, map[string]string{"text": "#FF00FF"})
	if out["text"] != "#FF00FF" {
		t.Errorf("text = %q, want #FF00FF", out["text"])
	}
	if base["text"] == "#FF00FF" {
		t.Error("Build mutated the base map")
	}
	if out["claude"] != base["claude"] {
		t.Error("Build dropped non-overridden keys")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/palette/`
Expected: FAIL (undefined symbols).

- [ ] **Step 3: Implement `palette.go`**

`internal/palette/palette.go`:

```go
// Package palette holds the embedded base theme palette and merges overrides.
package palette

import (
	_ "embed"
	"encoding/json"
)

// Colors maps a theme color key to a hex value ("#RRGGBB").
type Colors map[string]string

// Keys are the theme color keys a complete custom theme defines.
var Keys = []string{
	"text", "claude", "background", "suggestion", "permission", "thinking",
	"success", "warning", "error", "planMode", "bashBorder", "autoAccept",
	"diffAdded", "diffAddedDimmed", "diffRemoved", "diffRemovedDimmed", "inverseText",
}

//go:embed base_dark.json
var baseDarkJSON []byte

// BaseDark returns a fresh copy of the captured default dark palette.
func BaseDark() Colors {
	var c Colors
	if err := json.Unmarshal(baseDarkJSON, &c); err != nil {
		panic("palette: bad embedded base_dark.json: " + err.Error())
	}
	out := make(Colors, len(c))
	for k, v := range c {
		out[k] = v
	}
	return out
}

// Build returns a new complete palette = base with overrides applied.
func Build(base Colors, overrides map[string]string) Colors {
	out := make(Colors, len(base))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overrides {
		if v != "" {
			out[k] = v
		}
	}
	return out
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/palette/`
Expected: PASS.
(If FAIL on missing keys, `internal/palette/base_dark.json` from Task 0 lacked a key — add the missing key's value from the captured theme.)

- [ ] **Step 5: Commit**

```bash
git add internal/palette/palette.go internal/palette/palette_test.go
git commit -m "feat: palette package with embedded base dark palette and Build merge"
```

---

## Task 3: `state` package — internal reapply state

**Files:**
- Create: `internal/state/state.go`, `internal/state/state_test.go`

**Interfaces:**
- Produces: `state.State{UserColor, ClaudeColor string; Background bool; PrevActive string}`; `state.Path() (string, error)`; `state.Load() (State, bool, error)`; `state.Save(State) error`; `state.Remove() error`. Path is overridable in tests via `state.DirOverride`.

- [ ] **Step 1: Write the failing test**

`internal/state/state_test.go`:

```go
package state

import "testing"

func TestSaveLoadRemove(t *testing.T) {
	DirOverride = t.TempDir()
	if _, ok, _ := Load(); ok {
		t.Fatal("expected no state initially")
	}
	want := State{UserColor: "#00FFFF", ClaudeColor: "#FFC107", Background: true, PrevActive: "dark"}
	if err := Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, ok, err := Load()
	if err != nil || !ok {
		t.Fatalf("Load: ok=%v err=%v", ok, err)
	}
	if got != want {
		t.Errorf("Load = %+v, want %+v", got, want)
	}
	if err := Remove(); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, ok, _ := Load(); ok {
		t.Fatal("expected no state after Remove")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/state/`
Expected: FAIL (undefined symbols).

- [ ] **Step 3: Implement `state.go`**

`internal/state/state.go`:

```go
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
	Background  bool   `json:"background"`
	PrevActive  string `json:"prevActiveCustomTheme,omitempty"`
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
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/state/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/state/
git commit -m "feat: state package for reapply persistence"
```

---

## Task 4: `claudeconfig` package — locate, read, backup, atomic write

**Files:**
- Create: `internal/claudeconfig/claudeconfig.go`, `internal/claudeconfig/claudeconfig_test.go`

**Interfaces:**
- Produces: `claudeconfig.DefaultPath() (string, error)`; `claudeconfig.Read(path string) (map[string]any, error)`; `claudeconfig.Backup(path string) (string, error)`; `claudeconfig.Write(path string, data map[string]any) error`.

> **Step 0 dependency:** `DefaultPath` returns `~/.claude/settings.json`. If Task 0 Step 5 found `SETTINGS_PATH` is `~/.claude.json`, change the `filepath.Join` in `DefaultPath` accordingly.

- [ ] **Step 1: Write the failing test**

`internal/claudeconfig/claudeconfig_test.go`:

```go
package claudeconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadMissingReturnsEmptyMap(t *testing.T) {
	m, err := Read(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatalf("Read missing: %v", err)
	}
	if len(m) != 0 {
		t.Errorf("want empty map, got %v", m)
	}
}

func TestWriteThenReadPreservesUnknownKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(`{"model":"opus","permissions":{"x":1}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m, _ := Read(p)
	m["activeCustomTheme"] = "claude-colors"
	if err := Write(p, m); err != nil {
		t.Fatalf("Write: %v", err)
	}
	back, _ := Read(p)
	if back["model"] != "opus" {
		t.Error("lost unknown key 'model'")
	}
	if back["activeCustomTheme"] != "claude-colors" {
		t.Error("did not persist new key")
	}
}

func TestBackupCopiesExistingFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(p, []byte(`{"a":1}`), 0o644)
	bp, err := Backup(p)
	if err != nil {
		t.Fatalf("Backup: %v", err)
	}
	if b, _ := os.ReadFile(bp); string(b) != `{"a":1}` {
		t.Error("backup content mismatch")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/claudeconfig/`
Expected: FAIL (undefined symbols).

- [ ] **Step 3: Implement `claudeconfig.go`**

`internal/claudeconfig/claudeconfig.go`:

```go
// Package claudeconfig reads and writes Claude Code's settings JSON,
// preserving unknown keys and writing atomically with a backup.
package claudeconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// DefaultPath is the Claude Code settings file that holds custom themes.
func DefaultPath() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, ".claude", "settings.json"), nil
}

// Read parses the settings file into a map. A missing file yields an empty map.
func Read(path string) (map[string]any, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(b) == 0 {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}

// Backup copies path to "<path>.claude-colors.bak.<unixnanos>". No-op if absent.
func Backup(path string) (string, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	bp := fmt.Sprintf("%s.claude-colors.bak.%d", path, time.Now().UnixNano())
	if err := os.WriteFile(bp, b, 0o644); err != nil {
		return "", err
	}
	return bp, nil
}

// Write marshals data (2-space indent) and writes it atomically via temp+rename.
func Write(path string, data map[string]any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".claude-colors-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/claudeconfig/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/claudeconfig/
git commit -m "feat: claudeconfig read/backup/atomic-write preserving unknown keys"
```

---

## Task 5: `theme` package — apply / reapply / uninstall / current

**Files:**
- Create: `internal/theme/theme.go`, `internal/theme/theme_test.go`

**Interfaces:**
- Consumes: `color`, `palette`, `state`, `claudeconfig`.
- Produces:
  - `theme.Name = "claude-colors"`
  - `theme.Options{UserColor, ClaudeColor string; Background bool}` (colors are `#RRGGBB`; `ClaudeColor==""` means leave base)
  - `theme.Apply(cfgPath string, opts Options) error`
  - `theme.Reapply(cfgPath string) error`
  - `theme.Uninstall(cfgPath string) error`
  - `theme.Current(cfgPath string) (opts Options, found bool, err error)`

> **Step 0 dependencies:** (a) `backgroundOff` constant below uses `BACKGROUND_OFF_VALUE` from Task 0 Step 5. (b) If `NEEDS_THEME_KEY` was true, also set/clear `m["theme"]` alongside `activeCustomTheme` (marked inline). (c) If `SCHEMA_KIND` was `extends`+overrides, replace `palette.Build(...)` with writing only the overridden keys plus the `extends` field Task 0 observed.

- [ ] **Step 1: Write the failing test**

`internal/theme/theme_test.go`:

```go
package theme

import (
	"path/filepath"
	"testing"

	"github.com/asloutsman/claude-colors/internal/claudeconfig"
	"github.com/asloutsman/claude-colors/internal/state"
)

func setup(t *testing.T) string {
	t.Helper()
	state.DirOverride = t.TempDir()
	return filepath.Join(t.TempDir(), "settings.json")
}

func TestApplyWritesActiveCustomTheme(t *testing.T) {
	cfg := setup(t)
	if err := Apply(cfg, Options{UserColor: "#00FFFF", ClaudeColor: "#FFC107", Background: true}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	m, _ := claudeconfig.Read(cfg)
	if m["activeCustomTheme"] != Name {
		t.Errorf("activeCustomTheme = %v, want %q", m["activeCustomTheme"], Name)
	}
	got, found, err := Current(cfg)
	if err != nil || !found {
		t.Fatalf("Current: found=%v err=%v", found, err)
	}
	if got.UserColor != "#00FFFF" || got.ClaudeColor != "#FFC107" || !got.Background {
		t.Errorf("Current = %+v", got)
	}
}

func TestApplyIsIdempotentSingleEntry(t *testing.T) {
	cfg := setup(t)
	_ = Apply(cfg, Options{UserColor: "#111111"})
	_ = Apply(cfg, Options{UserColor: "#222222"})
	m, _ := claudeconfig.Read(cfg)
	arr, _ := m["customThemes"].([]any)
	count := 0
	for _, e := range arr {
		if em, ok := e.(map[string]any); ok && em["name"] == Name {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected exactly one %q theme, got %d", Name, count)
	}
}

func TestUninstallRemovesThemeAndState(t *testing.T) {
	cfg := setup(t)
	_ = Apply(cfg, Options{UserColor: "#333333"})
	if err := Uninstall(cfg); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if _, found, _ := Current(cfg); found {
		t.Error("theme still present after Uninstall")
	}
	if _, ok, _ := state.Load(); ok {
		t.Error("state still present after Uninstall")
	}
}

func TestReapplyUsesSavedState(t *testing.T) {
	cfg := setup(t)
	_ = Apply(cfg, Options{UserColor: "#0A0B0C", Background: true})
	// Simulate Claude resetting the active theme.
	m, _ := claudeconfig.Read(cfg)
	delete(m, "activeCustomTheme")
	_ = claudeconfig.Write(cfg, m)
	if err := Reapply(cfg); err != nil {
		t.Fatalf("Reapply: %v", err)
	}
	m2, _ := claudeconfig.Read(cfg)
	if m2["activeCustomTheme"] != Name {
		t.Error("Reapply did not re-activate theme")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/theme/`
Expected: FAIL (undefined symbols).

- [ ] **Step 3: Implement `theme.go`**

`internal/theme/theme.go`:

```go
// Package theme applies the claude-colors custom theme to Claude Code settings.
package theme

import (
	"errors"

	"github.com/asloutsman/claude-colors/internal/claudeconfig"
	"github.com/asloutsman/claude-colors/internal/palette"
	"github.com/asloutsman/claude-colors/internal/state"
)

// Name is the custom theme's name in Claude Code settings.
const Name = "claude-colors"

// backgroundOff is the value written to the "background" key when the gray
// message background is toggled off. Set from Task 0 (BACKGROUND_OFF_VALUE).
const backgroundOff = "#1A1A1A"

// Options describes the user's chosen colors.
type Options struct {
	UserColor   string // "#RRGGBB"; required
	ClaudeColor string // "#RRGGBB"; "" leaves the base claude color
	Background  bool   // true keeps the gray message background
}

// Apply builds the theme, writes it to settings, activates it, and saves state.
func Apply(cfgPath string, opts Options) error {
	if opts.UserColor == "" {
		return errors.New("UserColor is required")
	}
	m, err := claudeconfig.Read(cfgPath)
	if err != nil {
		return err
	}
	if _, err := claudeconfig.Backup(cfgPath); err != nil {
		return err
	}

	base := palette.BaseDark()
	overrides := map[string]string{"text": opts.UserColor}
	if opts.ClaudeColor != "" {
		overrides["claude"] = opts.ClaudeColor
	}
	if opts.Background {
		overrides["background"] = base["background"]
	} else {
		overrides["background"] = backgroundOff
	}
	colors := palette.Build(base, overrides)

	// Record the previously active custom theme (once) for restore on uninstall.
	prev, _ := m["activeCustomTheme"].(string)
	if prev == Name {
		prev = ""
	}
	if st, ok, _ := state.Load(); ok && st.PrevActive != "" {
		prev = st.PrevActive
	}

	upsertTheme(m, colorsToAny(colors))
	m["activeCustomTheme"] = Name
	// If Task 0 set NEEDS_THEME_KEY=true, also: m["theme"] = Name

	if err := claudeconfig.Write(cfgPath, m); err != nil {
		return err
	}
	return state.Save(state.State{
		UserColor:   opts.UserColor,
		ClaudeColor: opts.ClaudeColor,
		Background:  opts.Background,
		PrevActive:  prev,
	})
}

// Reapply re-applies the last saved colors.
func Reapply(cfgPath string) error {
	st, ok, err := state.Load()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("no saved colors to reapply; run claude-colors first")
	}
	return Apply(cfgPath, Options{
		UserColor:   st.UserColor,
		ClaudeColor: st.ClaudeColor,
		Background:  st.Background,
	})
}

// Uninstall removes the theme, restores the prior active theme, deletes state.
func Uninstall(cfgPath string) error {
	m, err := claudeconfig.Read(cfgPath)
	if err != nil {
		return err
	}
	if _, err := claudeconfig.Backup(cfgPath); err != nil {
		return err
	}
	removeTheme(m)
	st, _, _ := state.Load()
	if cur, _ := m["activeCustomTheme"].(string); cur == Name {
		if st.PrevActive != "" {
			m["activeCustomTheme"] = st.PrevActive
		} else {
			delete(m, "activeCustomTheme")
			// If NEEDS_THEME_KEY=true: delete(m, "theme")
		}
	}
	if err := claudeconfig.Write(cfgPath, m); err != nil {
		return err
	}
	return state.Remove()
}

// Current reads the active claude-colors theme's overrides, if present.
func Current(cfgPath string) (Options, bool, error) {
	m, err := claudeconfig.Read(cfgPath)
	if err != nil {
		return Options{}, false, err
	}
	arr, _ := m["customThemes"].([]any)
	for _, e := range arr {
		em, ok := e.(map[string]any)
		if !ok || em["name"] != Name {
			continue
		}
		colors, _ := em["colors"].(map[string]any)
		text, _ := colors["text"].(string)
		claude, _ := colors["claude"].(string)
		bg, _ := colors["background"].(string)
		return Options{
			UserColor:   text,
			ClaudeColor: claude,
			Background:  bg != backgroundOff,
		}, true, nil
	}
	return Options{}, false, nil
}

// --- helpers ---

func colorsToAny(c palette.Colors) map[string]any {
	out := make(map[string]any, len(c))
	for k, v := range c {
		out[k] = v
	}
	return out
}

func upsertTheme(m map[string]any, colors map[string]any) {
	entry := map[string]any{"name": Name, "colors": colors}
	arr, _ := m["customThemes"].([]any)
	for i, e := range arr {
		if em, ok := e.(map[string]any); ok && em["name"] == Name {
			arr[i] = entry
			m["customThemes"] = arr
			return
		}
	}
	m["customThemes"] = append(arr, entry)
}

func removeTheme(m map[string]any) {
	arr, _ := m["customThemes"].([]any)
	out := arr[:0]
	for _, e := range arr {
		if em, ok := e.(map[string]any); ok && em["name"] == Name {
			continue
		}
		out = append(out, e)
	}
	m["customThemes"] = out
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/theme/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/theme/
git commit -m "feat: theme apply/reapply/uninstall/current orchestration"
```

---

## Task 6: CLI dispatch for `--print`, `--reapply`, `--uninstall`

**Files:**
- Create: `internal/cli/cli.go`, `internal/cli/cli_test.go`
- Modify: `main.go`

**Interfaces:**
- Consumes: `theme`.
- Produces: `cli.Run(args []string, cfgPath string, launchPicker func(theme.Options) (theme.Options, bool, error), out io.Writer) error`. `launchPicker` is injected so the picker (Task 8) can be wired without `cli` importing Bubble Tea (keeps `cli` testable).

- [ ] **Step 1: Write the failing test**

`internal/cli/cli_test.go`:

```go
package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/asloutsman/claude-colors/internal/state"
	"github.com/asloutsman/claude-colors/internal/theme"
)

func noPicker(o theme.Options) (theme.Options, bool, error) { return o, false, nil }

func TestPrintWhenNothingApplied(t *testing.T) {
	state.DirOverride = t.TempDir()
	cfg := filepath.Join(t.TempDir(), "settings.json")
	var out bytes.Buffer
	if err := Run([]string{"--print"}, cfg, noPicker, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), "no claude-colors theme") {
		t.Errorf("unexpected output: %q", out.String())
	}
}

func TestReapplyWithoutStateErrors(t *testing.T) {
	state.DirOverride = t.TempDir()
	cfg := filepath.Join(t.TempDir(), "settings.json")
	err := Run([]string{"--reapply"}, cfg, noPicker, &bytes.Buffer{})
	if err == nil {
		t.Error("expected error reapplying with no saved state")
	}
}

func TestUnknownFlagErrors(t *testing.T) {
	if err := Run([]string{"--bogus"}, "x", noPicker, &bytes.Buffer{}); err == nil {
		t.Error("expected error for unknown flag")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/cli/`
Expected: FAIL (undefined: Run).

- [ ] **Step 3: Implement `cli.go`**

`internal/cli/cli.go`:

```go
// Package cli dispatches claude-colors subcommands.
package cli

import (
	"fmt"
	"io"

	"github.com/asloutsman/claude-colors/internal/theme"
)

// Run dispatches based on args (os.Args[1:]). With no flag it launches the picker.
func Run(args []string, cfgPath string, launchPicker func(theme.Options) (theme.Options, bool, error), out io.Writer) error {
	flag := ""
	if len(args) > 0 {
		flag = args[0]
	}
	switch flag {
	case "":
		return runPicker(cfgPath, launchPicker, out)
	case "--reapply":
		if err := theme.Reapply(cfgPath); err != nil {
			return err
		}
		fmt.Fprintln(out, "Colors reapplied. Open a new terminal tab to see them.")
		return nil
	case "--uninstall":
		if err := theme.Uninstall(cfgPath); err != nil {
			return err
		}
		fmt.Fprintln(out, "Removed claude-colors theme; default colors restored.")
		return nil
	case "--print":
		cur, found, err := theme.Current(cfgPath)
		if err != nil {
			return err
		}
		if !found {
			fmt.Fprintln(out, "no claude-colors theme is active")
			return nil
		}
		fmt.Fprintf(out, "your text:    %s\nclaude text:  %s\nbackground:   %v\n",
			cur.UserColor, orNone(cur.ClaudeColor), cur.Background)
		return nil
	case "-h", "--help":
		fmt.Fprintln(out, usage)
		return nil
	default:
		return fmt.Errorf("unknown flag %q\n%s", flag, usage)
	}
}

func runPicker(cfgPath string, launchPicker func(theme.Options) (theme.Options, bool, error), out io.Writer) error {
	cur, _, _ := theme.Current(cfgPath)
	if cur.UserColor == "" {
		cur = theme.Options{UserColor: "#FFFFFF", Background: true}
	}
	result, saved, err := launchPicker(cur)
	if err != nil {
		return err
	}
	if !saved {
		fmt.Fprintln(out, "Cancelled; colors unchanged.")
		return nil
	}
	if err := theme.Apply(cfgPath, result); err != nil {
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
```

- [ ] **Step 4: Wire `main.go`**

`main.go`:

```go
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
	cfgPath, err := claudeconfig.DefaultPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	launch := func(in theme.Options) (theme.Options, bool, error) {
		return picker.Run(in)
	}
	if err := cli.Run(os.Args[1:], cfgPath, launch, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
```

> `main.go` will not compile until Task 7/8 create `picker.Run`. To keep this task green on its own, temporarily add a stub `internal/picker/picker.go` with `package picker` and `func Run(in theme.Options) (theme.Options, bool, error) { return in, false, nil }`, committed here and fully implemented in Tasks 7–8.

- [ ] **Step 5: Run tests and build**

Run: `go test ./internal/cli/ && go build ./... && echo OK`
Expected: PASS then OK.

- [ ] **Step 6: Commit**

```bash
git add internal/cli/ main.go internal/picker/picker.go
git commit -m "feat: CLI dispatch for --print/--reapply/--uninstall with injected picker"
```

---

## Task 7: Picker model — color-editing reducer (testable, no TTY)

**Files:**
- Create: `internal/picker/model.go`, `internal/picker/model_test.go`
- Modify: `internal/picker/picker.go` (replace the Task 6 stub)

**Interfaces:**
- Consumes: `color`, `theme`.
- Produces:
  - `picker.Target` (`int`; `TargetUser=0`, `TargetClaude=1`)
  - `picker.Model` with fields `User, Claude color.RGB`, `Background bool`, `Active Target`, `Saved bool`, `Quit bool`
  - `picker.New(in theme.Options) Model`
  - `(Model).adjust(delta int, channel int) Model` (channel 0=R,1=G,2=B)
  - `(Model).Result() theme.Options`
  - `(Model).handleKey(key string) Model` (pure reducer used by both tests and the Bubble Tea Update)

- [ ] **Step 1: Write the failing test**

`internal/picker/model_test.go`:

```go
package picker

import (
	"testing"

	"github.com/asloutsman/claude-colors/internal/theme"
)

func TestNewLoadsOptions(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFC107", ClaudeColor: "#00FF00", Background: true})
	if m.User.Hex() != "#FFC107" || m.Claude.Hex() != "#00FF00" || !m.Background {
		t.Errorf("New mapped wrong: %+v", m)
	}
	if m.Active != TargetUser {
		t.Error("expected user panel active first")
	}
}

func TestTabSwitchesTargetAndBToggles(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFFFFF", Background: true})
	m = m.handleKey("tab")
	if m.Active != TargetClaude {
		t.Error("tab did not switch to claude")
	}
	m = m.handleKey("b")
	if m.Background {
		t.Error("b did not toggle background off")
	}
}

func TestAdjustClampsActiveChannel(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFFFFF", Background: true}) // user = 255,255,255
	m = m.adjust(+10, 0)                                            // R already 255 -> clamp
	if m.User.R != 255 {
		t.Errorf("R = %d, want 255", m.User.R)
	}
	m = m.adjust(-300, 1) // G -> 0
	if m.User.G != 0 {
		t.Errorf("G = %d, want 0", m.User.G)
	}
}

func TestResultReflectsEdits(t *testing.T) {
	m := New(theme.Options{UserColor: "#FFFFFF", Background: true})
	m = m.adjust(-255, 0).adjust(-255, 1) // -> #0000FF-ish (B stays 255)
	got := m.Result()
	if got.UserColor != "#0000FF" {
		t.Errorf("UserColor = %s, want #0000FF", got.UserColor)
	}
	if !got.Background {
		t.Error("background flag lost")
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/picker/`
Expected: FAIL (undefined symbols).

- [ ] **Step 3: Implement `model.go`**

`internal/picker/model.go`:

```go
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

// Model is the picker state and a pure reducer over key/mouse events.
type Model struct {
	User       color.RGB
	Claude     color.RGB
	hasClaude  bool // whether the claude override is set (vs base default)
	Background bool
	Active     Target
	Saved      bool
	Quit       bool
}

// New builds a Model from existing options, defaulting sensibly.
func New(in theme.Options) Model {
	u, err := color.ParseHex(in.UserColor)
	if err != nil {
		u = color.RGB{R: 255, G: 255, B: 255}
	}
	m := Model{User: u, Background: in.Background, Active: TargetUser}
	if c, err := color.ParseHex(in.ClaudeColor); err == nil {
		m.Claude, m.hasClaude = c, true
	} else {
		m.Claude = color.RGB{R: 215, G: 119, B: 87} // base claude accent
	}
	return m
}

func (m Model) active() *color.RGB {
	if m.Active == TargetClaude {
		return &m.Claude
	}
	return &m.User
}

// adjust changes one channel (0=R,1=G,2=B) of the active color by delta, clamped.
func (m Model) adjust(delta, channel int) Model {
	c := *m.active()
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

// handleKey is the pure reducer for keyboard events (Bubble Tea key strings).
func (m Model) handleKey(key string) Model {
	switch key {
	case "tab":
		if m.Active == TargetUser {
			m.Active = TargetClaude
		} else {
			m.Active = TargetUser
		}
	case "b":
		m.Background = !m.Background
	case "r":
		return New(theme.Options{UserColor: "#FFFFFF", Background: true})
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

// adjustAll nudges all three channels (used by plain arrows as a brightness nudge).
func (m Model) adjustAll(delta int) Model {
	return m.adjust(delta, 0).adjust(delta, 1).adjust(delta, 2)
}

// Result converts the model to theme.Options.
func (m Model) Result() theme.Options {
	o := theme.Options{UserColor: m.User.Hex(), Background: m.Background}
	if m.hasClaude {
		o.ClaudeColor = m.Claude.Hex()
	}
	return o
}
```

- [ ] **Step 4: Replace the picker stub so the package still builds**

Replace `internal/picker/picker.go` with a temporary real-signature stub (full TUI lands in Task 8):

```go
package picker

import "github.com/asloutsman/claude-colors/internal/theme"

// Run launches the interactive picker. Implemented fully in Task 8.
func Run(in theme.Options) (theme.Options, bool, error) {
	m := New(in)
	return m.Result(), false, nil
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/picker/ && go build ./... && echo OK`
Expected: PASS then OK.

- [ ] **Step 6: Commit**

```bash
git add internal/picker/model.go internal/picker/model_test.go internal/picker/picker.go
git commit -m "feat: picker color-editing reducer (keys, channel adjust, result)"
```

---

## Task 8: Picker TUI — Bubble Tea view, mouse, and `Run`

**Files:**
- Add dependencies: `github.com/charmbracelet/bubbletea`, `github.com/charmbracelet/lipgloss`
- Modify: `internal/picker/picker.go` (real `Run` + Bubble Tea `Init/Update/View`)

**Interfaces:**
- Consumes: `model.go` (`Model`, `handleKey`, `adjust`, `Result`).
- Produces: real `picker.Run(in theme.Options) (theme.Options, bool, error)`.

- [ ] **Step 1: Add the TUI dependencies**

```bash
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/lipgloss@latest
```

- [ ] **Step 2: Implement the Bubble Tea program**

Replace `internal/picker/picker.go`:

```go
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
		key := ev.String()
		// Shift+Arrow = x10 on the active channel set.
		switch key {
		case "shift+up", "shift+right":
			t.m = t.m.adjustAll(+10)
		case "shift+down", "shift+left":
			t.m = t.m.adjustAll(-10)
		default:
			t.m = t.m.handleKey(key)
		}
		if t.m.Quit {
			return t, tea.Quit
		}
	case tea.MouseMsg:
		// Mouse wheel adjusts brightness of the active color.
		if ev.Button == tea.MouseButtonWheelUp {
			t.m = t.m.adjustAll(+5)
		} else if ev.Button == tea.MouseButtonWheelDown {
			t.m = t.m.adjustAll(-5)
		}
	}
	return t, nil
}

func swatch(c color.RGB) string {
	style := lipgloss.NewStyle().Background(lipgloss.Color(c.Hex())).Width(20).Height(1)
	return style.Render("")
}

func (t teaModel) View() string {
	m := t.m
	title := lipgloss.NewStyle().Bold(true).Render("Claude Colors")
	hint := "Tab: switch · arrows: adjust · Shift+arrows: x10 · B: background · R: reset · Enter: save · Esc: cancel"

	userHdr := "  Your text"
	claudeHdr := "  Claude's text"
	if m.Active == TargetUser {
		userHdr = "> Your text"
	} else {
		claudeHdr = "> Claude's text"
	}

	userLine := lipgloss.NewStyle().Foreground(lipgloss.Color(m.User.Hex())).Render("Your text looks like this")
	claudeLine := lipgloss.NewStyle().Foreground(lipgloss.Color(m.Claude.Hex())).Render("Claude's text looks like this")

	bg := "ON"
	if !m.Background {
		bg = "OFF"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", title)
	fmt.Fprintf(&b, "%s    %s\n", userHdr, claudeHdr)
	fmt.Fprintf(&b, "%s   %s\n", swatch(m.User), swatch(m.Claude))
	fmt.Fprintf(&b, "%s   %s\n", m.User.Hex(), m.Claude.Hex())
	fmt.Fprintf(&b, "%s\n", userLine)
	fmt.Fprintf(&b, "%s\n\n", claudeLine)
	fmt.Fprintf(&b, "Text background: %s\n\n", bg)
	fmt.Fprintf(&b, "%s\n", lipgloss.NewStyle().Faint(true).Render(hint))
	return b.String()
}

// Run launches the interactive picker and returns the chosen options.
func Run(in theme.Options) (theme.Options, bool, error) {
	t := teaModel{m: New(in)}
	p := tea.NewProgram(t, tea.WithAltScreen(), tea.WithMouseCellMotion())
	out, err := p.Run()
	if err != nil {
		return theme.Options{}, false, err
	}
	final := out.(teaModel).m
	return final.Result(), final.Saved, nil
}
```

- [ ] **Step 3: Build and confirm tests still pass**

Run: `go build ./... && go test ./... && echo OK`
Expected: OK (model tests unaffected; the package compiles with the real TUI).

- [ ] **Step 4: Manual smoke test of the picker**

```bash
go run . 
```
Verify: the picker opens, `Tab` moves the `>` marker, arrows change the swatch/hex, `B` flips background ON/OFF, `R` resets to white, `Esc` prints "Cancelled".

- [ ] **Step 5: Commit**

```bash
git add go.mod go.sum internal/picker/picker.go
git commit -m "feat: Bubble Tea picker view with mouse and Run"
```

---

## Task 9: End-to-end verification + build artifact

**Files:**
- Create: `README.md`
- Create: `Makefile`

- [ ] **Step 1: Build the release binary**

```bash
go build -o claude-colors . && ./claude-colors --help
```
Expected: usage text prints.

- [ ] **Step 2: Apply colors for real and verify settings**

```bash
./claude-colors    # pick a cyan for your text, Enter
jq '.activeCustomTheme, (.customThemes[]|select(.name=="claude-colors").colors.text)' ~/.claude/settings.json
```
Expected: `"claude-colors"` and your chosen hex. Confirm a `*.claude-colors.bak.*` backup file now exists next to `settings.json`.

- [ ] **Step 3: Verify in a live session across terminals**

Open a **new** tab in iTerm2 and run `claude`; confirm your input/messages render in the chosen color and Claude's prose is unchanged. Repeat in the VS Code (or Cursor) integrated terminal.

- [ ] **Step 4: Verify reapply, print, and uninstall**

```bash
./claude-colors --print      # shows your color
./claude-colors --reapply    # re-activates
./claude-colors --uninstall  # removes theme
jq '.activeCustomTheme, (.customThemes|map(.name))' ~/.claude/settings.json
```
Expected after uninstall: `activeCustomTheme` restored/removed and `claude-colors` not in `customThemes`. Open a new Claude tab and confirm default colors are back.

- [ ] **Step 5: Write `README.md` and `Makefile`**

`README.md` (install + usage; document `--reapply`, `--uninstall`, `--print`, that colors are stored as a native custom theme and survive updates, and that it works in iTerm2/VS Code/Cursor/Obsidian).

`Makefile`:

```makefile
build:
	go build -o claude-colors .

test:
	go test ./...

install: build
	cp claude-colors /usr/local/bin/claude-colors
```

- [ ] **Step 6: Final test sweep and commit**

```bash
go test ./... && go vet ./... && echo OK
git add README.md Makefile
git commit -m "docs: README and Makefile; verified end-to-end"
```

---

## Self-Review notes

- **Spec coverage:** primary goal (recolor your text → Task 5/7/8), Claude accent (Task 5 `ClaudeColor`, Task 7 `TargetClaude`), background toggle (Task 5 `Background`, Task 7 `b`), restore default (Task 5 `Uninstall`, Task 7 `r`), `--reapply`/`--uninstall`/`--print` (Task 6), TUI matching mockup (Task 8), single binary/zero runtime deps (Task 9), custom-theme mechanism + backups + atomic writes (Tasks 4–5), schema confirmation (Task 0). All covered.
- **Type consistency:** `theme.Options{UserColor, ClaudeColor, Background}` used identically in Tasks 5–8; `color.RGB`/`ParseHex`/`Hex`/`ClampInt` consistent; `picker.Model`/`New`/`handleKey`/`adjust`/`Result` consistent across Tasks 7–8; `claudeconfig` and `state` signatures stable.
- **Step-0-dependent values** (`SETTINGS_PATH`, `SCHEMA_KIND`, `NEEDS_THEME_KEY`, `BACKGROUND_OFF_VALUE`) are flagged inline at every code site they affect (Tasks 4 and 5).
