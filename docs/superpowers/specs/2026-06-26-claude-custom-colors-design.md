# claude-colors — Design Spec

**Date:** 2026-06-26
**Status:** Approved for planning
**Approach:** D — native Claude Code custom theme (no binary patching, no internals hacking)

## 1. Purpose & goals

In long Claude Code sessions it is hard to visually separate *your* messages from
Claude's. `claude-colors` is a single-binary macOS tool with a visual in-terminal
color picker that recolors **your** text so it stands out at a glance.

It works by writing a Claude Code **custom theme** — a first-class, supported
feature — so the change survives Claude Code updates, requires no patching of the
(compiled, native) binary, and renders identically in iTerm2, VS Code, Cursor, and
Obsidian integrated terminals (Claude Code emits the colors itself).

### Goals
- **Primary:** give your text a distinct, user-chosen color.
- Optionally recolor Claude's accent color.
- Toggle the gray message background on/off.
- Restore the default (current) Claude Code colors.
- One command to re-apply if colors ever get reset.

### Non-goals (YAGNI)
- Windows/Linux packaging (the mechanism is OS-agnostic, but we target macOS).
- Per-project themes, cloud sync, sharing.
- Anything that patches or inspects the Claude Code binary at runtime.

## 2. Background — how Claude Code coloring works (from spike)

Verified against Claude Code `2.1.193` (native compiled binary at
`~/.local/share/claude/versions/`), by capturing raw ANSI from a live PTY session.

| Element | Emitted escape | Color | Theme key |
|---|---|---|---|
| **Your text** (input + messages) | `\x1b[38;2;255;255;255m` | `#FFFFFF` | `text` |
| **Your message background** | `\x1b[48;2;55;55;55m` | `#373737` | `background` |
| **Claude's reply body** | `\x1b[39m` | terminal default fg | *(none — default)* |
| **Claude accent** (`●`, spinner) | `\x1b[38;2;215;119;87m` | `#d77757` | `claude` |

**Key consequence:** your text uses an *explicit* `text` color while Claude's prose
uses the terminal *default* foreground. Changing the `text` color recolors your
messages and leaves Claude's prose untouched — exactly the primary goal.

### Custom theme storage (to be confirmed in Step 0)
Claude Code supports user custom themes (`/theme` → "New custom theme" / "Fork … to
your themes"). Storage shape observed in the binary:

```jsonc
{
  "customThemes": [
    { "name": "claude-colors", "colors": { "text": "#RRGGBB", "claude": "#RRGGBB", /* …all 17 keys… */ } }
  ],
  "activeCustomTheme": "claude-colors"
}
```

The 17 color keys confirmed in the binary: `text`, `claude`, `background`,
`suggestion`, `permission`, `thinking`, `success`, `warning`, `error`, `planMode`,
`bashBorder`, `autoAccept`, `diffAdded`, `diffAddedDimmed`, `diffRemoved`,
`diffRemovedDimmed`, `inverseText`. Color values are hex strings (`#rrggbb`), matching
the `#ffffff` / `#da7756` literals embedded in the binary. (The canonical set actually
written is whatever `/theme` produces — locked in Step 0.)

**Open detail resolved in Step 0:** exact settings file (`~/.claude/settings.json`
vs `~/.claude.json`), the precise key set a custom theme requires, and the accepted
color value format. A throwaway theme is created via `/theme` and the settings files
are diffed before/after.

## 3. Mechanism

1. Read Claude Code's settings JSON.
2. Build a **complete** `colors` object = baked-in base palette (default `dark`) **+**
   the user's overrides (`text`, optionally `claude`, and `background` when enabled).
3. Insert/update a custom theme named `claude-colors` in `customThemes[]` and set
   `activeCustomTheme` to it.
4. Write atomically (temp file + rename), after writing a timestamped backup of the
   settings file.

A full palette is emitted (not a partial override) because a custom theme "forks" a
complete preset; emitting all keys guarantees a valid theme regardless of how Claude
merges it.

## 4. Architecture / components

- **`settings`** — locate the settings file; parse JSON (preserving unknown keys);
  merge/replace the `claude-colors` theme + `activeCustomTheme`; atomic write;
  timestamped backup; restore.
- **`palette`** — embedded base palettes (`dark`, `light`) with all theme keys, so the
  tool can always emit a complete, valid `colors` object.
- **`picker` (Bubble Tea TUI)** — the mockup UI (see §6).
- **`cli`** — argument parsing and the subcommands in §5.
- **`state`** — the source of truth is the `claude-colors` theme already in settings.
  A tiny internal state file (e.g. `~/.config/claude-colors/state.json`) records the
  last chosen colors so `--reapply` works even if settings are wiped. The user never
  edits it.

Each component is independently testable: `settings` and `palette` are pure
data/IO with no TUI; `picker` emits a chosen color set; `cli` wires them together.

## 5. CLI surface

| Command | Behavior |
|---|---|
| `claude-colors` | Open the picker; load current colors; `Enter` saves & activates the theme |
| `claude-colors --reapply` | Re-insert & re-activate the theme from saved state |
| `claude-colors --uninstall` | Remove the `claude-colors` theme; restore the prior/default theme |
| `claude-colors --print` | Print the current chosen colors (hex) and active state |

"Restore default colors" is available both as `--uninstall` and as an in-picker action
(`R`), which reverts the preview to the default palette and, on save, removes the
custom theme.

## 6. TUI picker (matches mockup)

- Two panels: **Your text** (primary) and **Claude's text** (accent); `Tab` switches.
- Per panel: 2D color field (hue/sat) + value strip, three RGB sliders, hex + rgb
  readout, and a live **Preview** swatch plus a sample line ("Your text looks like
  this").
- `B` toggles the gray message background (on/off), with a status line.
- `R` resets to default colors. `Enter` saves. `Esc` cancels.
- Mouse: click/drag the color field and sliders; click values to type directly.
- Keyboard: arrows fine-adjust; `Shift+Arrow` ×10.

## 7. Tech stack

- **Go**, TUI via **Bubble Tea** + **Lipgloss** (mouse support included).
- Output: a single statically-linked binary; **zero runtime dependencies** (build-time
  libraries only). Trivial to cross-compile if Linux/Windows are wanted later.

## 8. Persistence, reapply, uninstall, updates

- Colors persist because they live in Claude Code settings (`customThemes` +
  `activeCustomTheme`), which survive Claude Code updates.
- `--reapply` rewrites the theme from internal state — covers the case where the user
  switches themes via `/theme` or settings get cleared.
- `--uninstall` removes the `claude-colors` theme and restores the previously active
  theme (or default), and deletes internal state.
- Every write makes a timestamped backup of the settings file first.

## 9. Implementation order (high level)

0. **Schema spike** — create a throwaway custom theme via `/theme`; diff settings
   files; lock exact file path, key set, and color format.
1. `settings` + `palette` modules (read/merge/atomic-write/backup; embedded palettes).
2. `cli` with `--print`, `--reapply`, `--uninstall` against a fixed color set.
3. `picker` TUI (your text → `text`); wire `Enter`/`Esc`.
4. Add Claude accent panel (`claude`), background toggle (`background`), reset (`R`).
5. End-to-end verification in iTerm2 + one Electron terminal (VS Code/Cursor).
