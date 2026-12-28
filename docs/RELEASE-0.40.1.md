# Accolade 0.40.1

## Fixes

- **Paste works again with vim keys.** In vim's normal and visual mode every Paste started a block selection: the Edit menu's, the ribbon's, the context menu's, Shift+Insert and a paste in the terminal. Now only the Ctrl+V key starts a block; Paste pastes (in visual mode over the selection), and Cmd+V pastes on a Mac. Helix keys and insert mode paste as before.
- **A block over short lines works as in vim:** the case keys, bold, italic and underline and `:tag` leave a line shorter than the block alone, and moving down through a short line keeps the block's column. Cut and Copy take every row of a block.
- **Putting as vim does:** a block put at the end of the text adds no line break and pads no space on an empty line; `Vp` on a last line without a line break keeps the register a line.
- `VJ` on one line joins it with the next.
- After `:` from visual mode and leaving the line with Esc, the selection is gone, as in vim (`gv` brings it back): `i` inserts instead of typing over it.
- `:element` over several lines changes all of them in one undo step, and leaves blank lines blank.
- Right to Left Line keeps the cursor where it was.
- `:script-language`, `:inside-outside` and the other commands with a list open their list again without an argument; the terminal's `:recent list` opens list.fountain instead of clearing the list.
- A share key starting with `-` (one in 64) joins when given alone on the command line, as every other key does.

## New

- **In vim's normal mode, d x y c act on a selection already there**, made with Shift and the keys or the mouse, as in visual mode. A search's match is not such a selection: `dw` after a find is still the word.
- Helix's several selections are copied and cut together.
