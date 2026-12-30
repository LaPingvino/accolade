# Accolade 0.43.0

## New

- **Per-document language:** Set the writing language for a document separately from both the interface language and the Fountain script/format language (`Edit > Document Language…`, or `:document-language` in `--tui`). Saved in `.accolade` bundle `info.json`, plain Fountain boneyard metadata, or Markdown front matter (`lang:`, synced two-way with the editor buffer). Spell-check, LanguageTool, ghost suggestions, and Markov completion all follow it.
- **Combinatorial writing prompts:** Writing prompts now compose from character, setting, complication, object, and tone pools across varied templates, with per-part **Reroll only** buttons and weighted seed-file sections.
- **Spelling & LanguageTool fixes as revisions:** On an issued script, accepting a spelling or LanguageTool replacement records into the open revision set in both desktop and `--tui`, updating margin marks and naming the revision in the status line (Undo rejects, Redo accepts).
- **Full `--tui` AI & local-model flow:** `:ai-writing-help` now supports `on`/`off`, `markov`, `ghost`, and `local list|recommended|download|use|stop|cancel|delete` with live status progress and cancellation.

## Improvements & Fixes

- **Wrapped, type-along ghost text:** Ghost suggestions wrap cleanly onto extra display rows within the editor width on desktop, web, and `--tui` (keeping continuation rows scrolled into view), consume matching keystrokes character-by-character without being overwritten by pending responses, and keep writing prompts strictly on truly empty documents.
- **One entry point for local models:** Folded the separate Local Models dialog into the **AI Writing Help…** card with visible progress (% and bytes), **Cancel download**, checkbox repaint when a local model lands, and an idempotent close fix preventing a crash after **Use**.
- **Ribbon & stability:** `Writing Prompt` fits `File > New` cleanly and `Spelling…` sits directly visible in `Edit > Script` (`Edit > Document` for Markdown); made PDF preview generation tracking atomic to eliminate a preview data race.
