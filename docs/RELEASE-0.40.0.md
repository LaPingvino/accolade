# Accolade 0.40.0

## New

- **Vim visual mode, complete.** `v`, `V` and `Ctrl+V` switch between characters, lines and a block; the same key again leaves, and a count takes characters, lines or columns. In a block, motions widen the rectangle, `d` `x` `y` `c` and the case keys act on it, `I`/`A` type on every line, and `p`/`P` put a copied block as columns. In visual mode `p`/`P` put over the selection, `J` joins the lines, `o` swaps the ends, and `gv` selects again. `Ctrl+V` is the block outside insert mode with vim keys; helix keys and insert mode keep it as Paste.
- **Ex commands on the selection.** `:` from visual mode keeps the selection, and `'<,'>` offers every command that works on it: the case commands (and a new `:cycle-case`), bold, italic and underline, right to left, `:element`, `:heading`, `:tag`, Fix Lines (only within the selected lines), cut and copy, the moves, and Markdown's block marks.
- **Completion in the terminal for every command's options.** Tab completes the choices of `:editor-keys`, `:omit`, `:move`, `:swap`, `:renumber`, `:tag` and the rest, and the Ex Commands help page lists every command's options, so they can be read without Tab.

## Fixes

- `v` then `V` (or `V` then `v`) left visual mode instead of switching, and a count before `V` was ignored.
- `VG` gave `'<,'>` a line past the end of the text.
- The Ex Commands help page was different on a machine without pandoc or with its own `lexington.toml`.
