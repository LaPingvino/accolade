# Accolade 0.26.6

## A side pane in the terminal

A screenplay is about 60 columns wide, and most terminals are much wider. On a terminal of 94 columns or more (105 for Markdown), a side pane now shows next to the script. It can hold:

- the outline or cards;
- notes and import notes;
- the open items;
- characters;
- versions and Compare;
- the source beside the script.

It follows the cursor: the current scene or item is marked ▸, and the source shows the passages your part adapts. F6 moves between the script and the pane, `:side outline` chooses one, and q closes it. On a narrower terminal, lists open full screen as before.

## Keys you can find

A row at the bottom shows the keys that matter where you are: writing, the pane, a list, the menu, the bottom line, or a part open alone. F1 lists all of them. The row can be turned off in Preferences.

**Open Alone is no longer a dead end,** in the window too. Page Down at the end of a part goes on to the next part, and Page Up at the top to the one before. In the terminal, the info row says where you are and how to get back to the whole script.

## Join from a link

- **`accolade --join <link or key>`** joins a shared script at once, in the window or the terminal.
- **A share link where a file name would go** joins too.
- **Edit Together** now also offers an "Open in Accolade" link (`accolade://join#k=…`). It opens the app directly on Linux and Windows, where the installers register it. On a Mac, use the web link or `--join`.

## AV and joined lines: every line in reach

In formats that put lines side by side, such as AV's picture and sound or NAME: speech on one line, Up and Down now follow the order of the script's text instead of the rows on screen. Every line can be reached from the keyboard. The same goes for Page Up and Page Down, Shift+arrows, and vim's and helix's j and k, in the window and the terminal.
