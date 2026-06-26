# Task 0 — Schema findings (Claude Code 2.1.193, native binary)

Confirmed empirically on 2026-06-26 by creating a custom theme via `/theme`,
diffing settings, and re-capturing live ANSI from a PTY session.

## Storage & activation (the real schema — simpler than the plan assumed)

- **Theme file:** `~/.claude/themes/<name>.json` — one file per custom theme.
- **File shape:** `base` + `overrides` (NOT a full colors map):
  ```json
  { "name": "<name>", "base": "dark", "overrides": { "text": "#RRGGBB" } }
  ```
  `base` is a preset (`dark`, `light`, …); Claude fills every non-overridden key
  from it. `overrides` is a partial map of color-key → hex.
- **Activation:** `~/.claude/settings.json` → `"theme": "custom:<name>"`.
  There is **no** `customThemes` array and **no** `activeCustomTheme` key.
- **Color value format:** hex `#RRGGBB`.

### Resolved plan constants
- `SETTINGS_PATH` = `~/.claude/settings.json`
- `THEME_FILE` = `~/.claude/themes/<name>.json`
- `SCHEMA_KIND` = **base + overrides** (the alternate branch — no embedded palette needed)
- Activation key = `theme` set to `custom:<name>` (the `NEEDS_THEME_KEY` path)
- `base_dark.json` embed = **NOT NEEDED** (deleted from the plan)

## Confirmed behavior

- Setting `overrides.text = "#FF00FF"` → user/input text emitted `\x1b[38;2;255;0;255m`
  (white `255;255;255` disappeared). **Your text is recolored via `text`.** ✅
- Claude's accent/body codes (`38;2;215;119;87`, default-fg) were unchanged. ✅
- Setting `overrides.background = "#00FF00"` did **NOT** change the gray user-message
  block (stayed `\x1b[48;2;55;55;55m`, `#373737`). **The gray message background is
  not tied to a themeable key we can override.** ❌

## Impact on the plan

1. **Drop the `palette` package / `base_dark.json` embed (Task 2).** The theme is just
   `{name, base:"dark", overrides:{...}}`; no need to carry a full palette.
2. **`theme` package writes the theme FILE** (`~/.claude/themes/claude-colors.json`)
   and sets `settings.json.theme = "custom:claude-colors"`; uninstall removes the file
   and restores/clears the `theme` key.
3. **Background toggle is not feasible** via the custom-theme mechanism → pending a
   scope decision (recommend dropping from v1; primary goal — recoloring your text —
   is fully met).
