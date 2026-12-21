# Accolade 0.34.1

## Fixes

- **A file opened at startup is no longer covered by the kept draft.** A Final Draft (.fdr/.fdt) or KIT Scenarist file opened when Accolade started was painted over by the draft kept from the last session, and only showed up again in the recent files. The file you open now wins; the kept draft only comes back when nothing else was opened.
- **Long menus scroll with the keyboard.** A menu taller than the window (such as File in the classic menu bar at 150% or in a small window) now scrolls to the item the arrow keys reach, so you can see what you're about to choose, Quit included.
