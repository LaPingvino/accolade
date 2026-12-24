# Accolade 0.38.0

## New

- **Typewriter Scrolling** (View, beside Fullscreen; in the ribbon's View tab next to Fullscreen): the line you write stays in the middle of the screen. In the terminal too (`:set.typewriter` and the ribbon).
- **Room below the last line.** The page scrolls on a screen past the end of the script, so the line you write at the end can sit anywhere on the screen, not only at its bottom edge.
- **F11** toggles Fullscreen, as well as Ctrl+Shift+F and Alt+Enter.
- **× on the notices.** The notice over the status bar (an import with readings in doubt, a loose reading's question) has an × that puts it away unanswered; the doubts stay noted in the script. The "Got a screenplay as a PDF?" line has one too, and once closed it stays away; Help > Fun Things to Try still says it.

## Fixes

- Typing at the end of a long script kept the line just written at the window's bottom edge, half under the status bar: the scroll left out the page's top margin, and stopped at the old end before the new line was laid out.
