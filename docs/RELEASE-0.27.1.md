# Accolade 0.27.1

## Renumbering is Lexington's now

Renumber Scenes… keeps its dialog, presets and preview, but the work itself (which scenes, the keep list, letters or folding, what happens to OMITTED headings, the lock's lettering) now lives in Lexington, so the window, the terminal's `:renumber` and `lexington -renumber` give the same numbers. Nothing changes in how it behaves.

## Lexington 1.78.1

- **Help by topic:** `lexington -h` is short; `lexington help pdf`, `help colors`, `help fix` and the rest give each topic's flags. Accolade's Help > Lexington page is grouped the same way.
- **New on the command line:** `-renumber`, `-translate` (scene headings in another language's words), `-languages`, `-ocrlanguages`, `-pages`, and reports as printable HTML.
- **PDF import:** a speech that starts a little short of the dialogue indent is read as speech, not action.

## Documentation

- The terminal's design note (`docs/TUI.md`) describes the terminal as it is now, with every window-only command grouped by why and what to use instead; a test keeps it in step with the code.
