# Accolade 0.22.0

## The Page tab: how the script prints, in one place

Page Setup was hard to find. Everything about how the script prints now has its own tab on the ribbon, **Page**, and a Page menu in the Menus look. Each setting is a toggle or a picker that shows its current state:

- the script format (moved here from Write > Script Format), the paper and the page breaks;
- the title page and its template;
- scene numbers, CONTINUEDs, and (MORE)/(CONT'D);
- revision marks in print, scene colours and their style;
- a speech and its translation under the same name, and dual dialogue's parentheticals;
- Preview and Page Setup….

Page's key tip is G, so Production keeps P.

## Final Draft layouts kept with the script

- **A Final Draft file (.fdr, .fdt, .fdx) prints in its own layout.** The layout is kept with the script as a format of its own, "From Film.fdr". In an .accolade it travels inside the file. For any other file it is remembered on this machine, and follows Rename and Save As.
- **A layout that matches a standard format** is simply that format.
- **Every format list** shows the standard formats and your own, then a line, then the ones that came with files. While one of those is in use, the nearest standard format is one click away, and so is the way back. **Copy to My Formats…** keeps it for other scripts.
- **File > New as:** starts a new script in one of your own formats.

## Fix Lines, rebuilt: corrections you can read and change

Fix Lines Like This… no longer guesses behind your back. Every fix is now a **correction**: a rule that says which lines it matches and what it does to them, shown in plain words.

- **Change it to:** edit the example line by hand, and Accolade writes the correction that does exactly that to every line like it. It shows how many lines that is, lights them up in the script and previews the result. One Undo takes it all back.
- **Every part is editable:** which elements, a pattern ("Scene <number> - <text>") or a regular expression, an emphasis; and the actions: rewrite, remove emphasis, collapse spaces, split, change case, set the element, put a cue above, join, drop.
- **Three lists under the editor:**
  - **This script's** corrections, kept in its Fix-Up block;
  - **My Corrections**, for every script (Copy to My Corrections…);
  - **Ready-made** ones: split glued cues, NAME: speech, parentheticals off the cue's line, join across blank lines or hyphens, remove emphasis or underlining, page numbers, (MORE)/(CONT'D), and more.
- **Underlining from a Final Draft template** belongs to the script's format, not its text, so no correction can remove it. Fix Lines now says so and points to Page > Script Format.
- **Apply the Kept Rules Again…** is now **Apply the Script's Corrections Again…**. A script's old rules still read.
- **Join across blank lines** now joins only when the next paragraph starts with a lower-case letter. This keeps it from gluing a heading line onto the action under it.

The same corrections work on the command line, over many files at once: `lexington -fix split-glued-cues -i '*.pdf' -o '*.fountain'`, with `-dryrun` to see per correction what would change.

## Dual dialogue

- **A parenthetical under a name printed once** (a speech and its translation side by side) now goes in the middle, under the name, when only one side has it. Page > **Parenthetical Over Its Column** keeps it over its own column.
- **Scene colours as a marker over the whole scene** now cover both columns of dual dialogue too.

## Smaller changes

- The interface languages are no longer labelled "(draft)" in Preferences.

## Lexington 1.74

Corrections (`-fix`, `-fixes`, `-dryrun`, `-corrections`) and the dual dialogue fixes above.
