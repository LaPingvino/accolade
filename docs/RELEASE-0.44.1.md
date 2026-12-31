# Accolade 0.44.1

## Character Pane & Dialogs

- **Rename dialog typing & Enter:** Pre-filled form entries (including character rename) now select their initial value on open so typing replaces it instead of prepending, and pressing Enter submits the form cleanly. Invalid values keep the form open behind the error dialog so they can be fixed and resubmitted, and a latch prevents double-submit.
- **Honest rename messages & Remove from the List…:** Case-only renames report that nothing changed (no empty undo step), list-only renames report that the character list was updated, and **Remove from the List…** removes a character's entry (note and fields) in one undo step while keeping cues intact — in both desktop and `--tui`.

## Terminal Chat & Tests

- **TUI chat side pane:** `:chat` / `:side chat` now opens chat in the side pane beside the script on wide terminals (full screen on narrow terminals) and opens automatically when sharing or joining, with wrapped messages, live read updates, and Enter-to-delete on your own messages.
- **Native PDF test readback:** Replaced all remaining conditional `pdftotext` test calls with Accolade's own PDF reader so exported PDF assertions run unconditionally on every OS.
