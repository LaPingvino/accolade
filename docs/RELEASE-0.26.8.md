# Accolade 0.26.8

## Fixed in the terminal

- **`:w ~/Documents/film.accolade`** (and `:wq`, `:x`) writes in your home folder, as in vim. The `~` was taken as a folder name, so saving failed, for a script joined from a share link too.
- **Quit's hint** in the keys row is now the command line's q (`:q`, or `Esc q` with standard keys). Some terminals, COSMIC's among them, close themselves on Ctrl+Q before Accolade sees it. Ctrl+Q still quits where the terminal passes it on, and the first menu (F10) ends with Quit.
