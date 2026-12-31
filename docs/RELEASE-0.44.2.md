# Accolade 0.44.2

## Character Merge Everywhere

- **Live existing-name warning & Merge Everywhere:** Typing an existing character name in **Rename Everywhere…** (e.g. fixing an OCR typo like `DALIAS` → `DALLAS`) now warns live in the dialog alongside near-duplicate hints, and **Rename** offers **Merge Everywhere / Back** — merging cues, action, dialogue, headings, character-list entries, and notes in one undo step (with **Back** returning to the form with the typed name kept).
- **Clean pane & editor focus:** The Characters pane follows the new key before the edit lands, and closing/confirming dialogs returns keyboard focus to the editor so `Ctrl+Z` immediately undoes the change.

## Grouped Spelling Fixes

- **Fix a misspelling everywhere at once:** Spelling lists (desktop **Edit > Spelling…** and TUI `:spell`) now group repeated misspellings (`word ×N`) and apply a chosen suggestion across the document in one undo step, preserving each occurrence's casing and syncing minimal edits for collaborative sessions.
- **Protected metadata & tail blocks:** Grouped spelling fixes cover the body plus authored prose metadata (screenplay `Title`/`Logline`/`Notes`, Markdown `title`/`subtitle`/`description`/`summary`, continuations included), while protecting attribution/identifiers (`Author`, `Contact`, `lang`, `slug`, etc.), `[[from: …]]` source links, and tail blocks (`Source`, `Adaptation`, `Characters`, `Notes`).
