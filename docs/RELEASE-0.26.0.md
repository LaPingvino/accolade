# Accolade 0.26.0

## Accolade in a terminal

`accolade --tui script.fountain` opens a script in the terminal: something between Lexington's command line and Accolade's window, for a server, an SSH session or a screen reader.

- **Editing:** the script is laid out in its format's columns, with its elements coloured. Your keys work as in the window: vim, helix or standard, as your preference says.
- **Command line:** `:` (or Escape with standard keys) takes the same commands as the window's, with completion and history: `:w`, `:export pdf`, `:uppercase`, `:help`…
- **F10, the menu bar:** it's made from the window's own menus.
  - Commands that need the window stay listed, marked "(in the window)". Choosing one says where it is, and the `lexington` line that does the same job, where there is one.
- **Lists:** the outline (jump to a scene); notes, to-dos and cuts; import notes (1–9 takes a reading, k keeps it); versions (Save Version, the list, Compare as a word diff with the same phrases as the window).
- **Stepping:** F8 and Shift+F8 step through what's open, the differences from a version included.
- **Files:** the same `.fountain`, `.md` and `.accolade` files. A script saved in the terminal opens unchanged in the window, versions and all.
- **Quitting** with unsaved changes asks first; the terminal has no autosave.

The help page is `:help tui` (F1), and Help > Accolade in a Terminal in the window.

## Smaller changes

- `accolade --help` names `--tui` first, before Lexington's options.
- A failed `:w name` keeps the script's old file name.
