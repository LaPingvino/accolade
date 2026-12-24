# Accolade 0.38.0

## New

- **Typewriter Scrolling** (View, beside Fullscreen; in the ribbon's View tab next to Fullscreen): the line you write stays in the middle of the screen, from a new script's first line on (the page has room above and below while it is on). In the terminal too (`:set.typewriter` and the ribbon).
- **Room below the last line.** Once the script reaches the window's bottom, the page scrolls on a screen past its end, so the line you write at the end can come up from the status bar; a script shorter than the window has no scroll bar. The scroll keeps two lines between the line you write and the window's edge.
- **Scene numbers: None.** Page Setup's "Scene numbers" is a choice now: As written, Number every scene, or None. None prints no scene numbers at all, in the preview, the PDF and the other exports, not even the script's own or a locked script's; the script keeps them. The Page menu and the ribbon's Page tab have it as No Scene Numbers in Exports.
- **F11** toggles Fullscreen, as well as Ctrl+Shift+F and Alt+Enter.
- **The keys every editor has.** In the script: Ctrl+Left and Ctrl+Right go a word back or on, Ctrl+Backspace and Ctrl+Delete delete a word, Ctrl+Home and Ctrl+End go to the script's start and end, and with Shift they select (on a Mac Option for the words, Cmd+Up and Cmd+Down for the ends). The terminal's editor has them too. Ctrl+= and Ctrl+- make the text larger and smaller.
- **Readline's keys on the terminal's bottom line** (the command line, a search, a name asked for): Ctrl+A/E, Ctrl+B/F, Alt+B/F, Ctrl+W, Alt+D, Ctrl+K, Ctrl+U, Ctrl+Y, Ctrl+T, Ctrl+P/N, and Ctrl+D on an empty line closes it.
- **× on the notices.** The notice over the status bar (an import with readings in doubt, a loose reading's question) has an × that puts it away unanswered; the doubts stay noted in the script. The "Got a screenplay as a PDF?" line has one too, and once closed it stays away; Help > Fun Things to Try still says it.

## Fixes

- Typing at the end of a long script kept the line just written at the window's bottom edge, half under the status bar: the scroll left out the page's top margin, and stopped at the old end before the new line was laid out.
