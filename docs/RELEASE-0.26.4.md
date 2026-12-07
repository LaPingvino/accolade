# Accolade 0.26.4

## Page Setup in the terminal

File > Page Setup… (`:page-setup`) now works in `accolade --tui`. It opens as a list of sections, each showing what is set now:

- the script format;
- paper and template;
- the title page and scenes;
- colours;
- page breaks;
- header and footer;
- dual dialogue;
- revision marks;
- Defaults.

Each section opens a short form. The next `:export pdf` prints exactly as the window's PDF would with the same settings. A Markdown document gets its own form: paper, title page, notes and captions.

## Terminal fixes

- **Copy and Cut** (Ctrl+C, Ctrl+X) reach your system's clipboard, over SSH and through terminal multiplexers that pass it on (OSC 52).
- **A paste** comes in as one text, so completion and Enter's formatting no longer act on each pasted line.
