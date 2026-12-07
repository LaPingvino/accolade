# Accolade 0.26.9

## The rest of the terminal (340 of 423 commands)

Every command that does not need a window widget now runs in `accolade --tui` through code shared with the window (up from 295 in 0.26.8; the remaining 83 are window-only by nature: preview, Print, cards grid/timeline, storyboard drawing, window looks and panes, side-by-side Compare, and Table Read full screen).

- **Linking from the source:** in the source pane beside the script, `v` (or Shift with ↑↓) selects rows word for word, `k` links the selection to the script's cursor, `a` makes a new scene from it, `s` shows the cursor's part in the source, `o` / Enter jumps to the script, `O` opens it alone, `g` guesses a scene's link, `L` runs Link Up the Script…, `h` turns source headings into sections, and `l` shows what Accolade learned (`x` forgets). Choose Source…, Save Source As…, Keep Source in the Script, Update Source Links, Next/Previous Difference, Lock/Unlock Source, Relink From Here, and **Start a Screenplay from This Source** all run in the terminal.
- **Production stages & stripboard:** **Break Down…** and **Schedule…** list the same rows as the window's Production pane (`x` runs a row's own action, `n`/`d`/`t` step, mark done, and tag; `a` adds a shoot day). **Show Tagged Words** underlines tagged words in their category's colour. With the stripboard open, the Stripboard tab's commands run from the menu and command line on the board's cursor (`f` folds days).
- **Where the Beats Land:** lists sections, page numbers, and typical ranges (`n`/`p` step to sections off their range), along with **Next** and **Previous Section Off Its Range**.
- **Versions & PDF merge:** **Merge Changes…** now merges PDFs in the terminal (keeping them as received versions, with revised-pages overlay review when applicable). **Import as Version…**, **Add a Document…**, and **Edit Relations File…** (`history.toml` line by line, validated before saving) all run in the terminal.
- **More commands in the terminal:** **Expand** and **Shrink Selection**, **Character Note**, **New from Structure**, **Export Storyboard Timeline (OTIO)…**, and **Add to My Settings…**.
- **Translations:** all new terminal strings translated across all 18 interface languages.

## Fixed

- **Windows home paths (`~\…`):** `pathOf` now handles `~\` as well as `~/`, and test helpers isolate `USERPROFILE` alongside `HOME` on Windows.
- **Internal structure:** extracted pure prose checks (`internal/prosecheck`) and text-preserving TOML editing (`internal/tomltext`) out of `package main` so they build and test independently in parallel.
