# Accolade 0.42.1

## Fixes

- **Markov fallback moved out of AI providers:** Markov + dictionary completion now sits as a baseline fallback (on by default, `deterministic → Markov → AI provider`), with automatic migration from older `Built-in Markov` settings.
- **Simplified local AI setup & no lockups:** `AI Writing Help…` now opens with a single recommended local model card and one **Download & use** flow; fixes dialog underfit/sizing after `Show`, adds a download stall watchdog, bounds local server stop, and indexes spell suggestions for fast lookup.
- **Writing prompts:** Simplified **New from a Writing Prompt…** to a single random prompt line with **Reroll**, editable text, and **Start writing**, plus empty-file ghost prompts (`Tab`/`Esc`/type-over) and a visible `Prompt` ribbon button.

## New

- **Spell-check everywhere:** Orange underlines and spell-check list in window, web, and `--tui` with suggestions, personal dictionary add/ignore, character-name exemption, and hunspell affix expansion. On-demand dictionary downloads with licence display in the web version, plus optional explicit **LanguageTool** checking (off by default, custom server URL supported) and `:spell-settings` in the terminal.
