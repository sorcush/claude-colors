# claude-colors

Give **your** messages in Claude Code a distinct color so you can tell your text
from Claude's at a glance during long terminal sessions.

A single Go binary with an in-terminal visual color picker. It works by writing a
native Claude Code **custom theme** — so it:

- **Survives Claude Code updates** — no patching, no hacking internals
- **Works with Claude Code's own rendering** — colors are applied by Claude itself
- **Has zero runtime dependencies** — one binary
- **Works everywhere** — iTerm2, VS Code, Cursor, Obsidian integrated terminals (Claude
  emits the colors, so the terminal doesn't matter)

## How it works

Claude Code renders your text via the theme's `text` color and reads its active theme
from `~/.claude/settings.json`. `claude-colors` writes a custom theme file at
`~/.claude/themes/claude-colors.json`:

```json
{ "name": "claude-colors", "base": "dark", "overrides": { "text": "#00E5FF" } }
```

and sets `"theme": "custom:claude-colors"` in your settings. Your chosen color is the
only override (Claude's text uses the terminal default and is left untouched unless you
also pick a Claude accent color).

## Install

```bash
go build -o claude-colors .
cp claude-colors /usr/local/bin/claude-colors   # or: make install
```

## Usage

```bash
claude-colors             # open the visual picker
```

In the picker: **Tab** switches between *Your text* and *Claude's text*, arrow keys
adjust the active color (Shift+arrows ×10, mouse wheel for brightness), **R** resets to
white, **Enter** saves, **Esc** cancels. Open a new terminal tab and run `claude` to see
your colors.

```bash
claude-colors --print      # show current colors
claude-colors --reapply    # re-apply saved colors (e.g. if you switched themes)
claude-colors --uninstall  # remove the theme and restore your previous theme
```

Every change backs up `~/.claude/settings.json` first (look for
`settings.json.claude-colors.bak.*`).

## Notes

- macOS (the mechanism is OS-agnostic; only tested on macOS).
- The "gray message background" is not exposed as a themeable value in current Claude
  Code, so toggling it is out of scope for this version.
