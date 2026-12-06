# The terminal's dialogs, and what still needs the window

`accolade --tui` gives every command of the registry its own way, or
says where it is in the window (tui_marks.go; TestTUIMarks keeps each
one decided). At 0.26.1 that was 162 commands running in the terminal
and 261 the window's. Joop, trying it (2026-12-06): "one of the parts
that doesn't work yet is e.g. the rename one, which is a bit unfortunate
because that is pretty critical… we lack some UI for that." The rename
was the window's only because its input was a Fyne dialog: the work
itself is text and files. This note ranks the 261 by how much a writer
needs them in a terminal session, and says how the dialogs reach the
terminal.

## The ranking (0.26.1's window-only commands)

**Critical** — a writer working only in a terminal is stuck or wrong
without them:

- Characters: `chars.rename` (Rename Everywhere), `chars.merge`,
  `chars.alias`, `chars.not`, and a way to choose the character
  (`view.characters`, a list in the terminal).
- The file: `file.rename`, `file.undoRename`.
- The script's language and the defaults: `format.language`,
  `set.defaultLanguage`, `set.newLanguage`, `set.newFormat`.
- Scene numbers: `format.numberScenes`, `production.lockNumbers`,
  `production.unlockNumbers`, `production.renumber`, `production.omit`,
  `production.restore`.
- The title page: `file.titlePage`, `titlepage.add.*` (8),
  `titlepage.toScript`.
- `file.mergeChanges` (a copy edited elsewhere: Highland, Final Draft).
- `app.preferences`: its basics — editor keys, auto-indent, auto-save.

**Useful** — a terminal does them well, they wait for time:

- Writing: `write.character`, `write.newCharacter`, `write.place`,
  `write.newScene`, `write.unsortedNote`, `md.table`, `edit.fixLines`,
  `fixup.*`.
- Characters' places: `chars.nextCue`, `chars.previousCue`,
  `chars.scenes`, `chars.note`.
- Structure moves: `structure.*` (15) and `:move` — they carry the
  breakdown, schedule and numbers with them, through the window's
  code still.
- Folding: `view.foldHere`, `view.foldSections`, `view.headingsOnly`,
  `view.unfoldAll`, `view.openAlone`, `view.showAll`, `view.nextPart`,
  `view.previousPart`, `view.dialogueOnly`.
- Production as text: `production.issue`, `production.withdraw`,
  `production.lockPages`, `production.unlockPages`,
  `production.revisedPages`, `production.tag`, `production.untag`,
  `production.showTags`, `production.nextScene`, `production.sceneDone`,
  `production.sheets`, `production.reports`, `production.oneLiner`,
  `production.dood`, `production.ics`, `production.addDay`.
- Versions: `versions.*` (8 of them), `set.draftsSide`,
  `set.compareLines`; the Revision tab's other items (`revision.*`, 21).
- `file.addSettings`, `file.startScreenplay`, `file.newStructure`,
  `file.exportBoards`, `file.pageSetup`, `file.print` (a PDF to print).
- The adaptation's text side: `source.choose`, `source.link`,
  `source.linkUp`, `source.linkGuess`, `source.update`, `source.lock`,
  `source.unlock`, `source.learned`, `source.saveAs`,
  `source.keepInside`.

**Truly the window's** — a picture, a pane beside the text, or the
window itself:

- The cards (`cards.*`, `view.cards`), the stripboard (`strips.*`,
  `production.stripboard`, `production.schedule`), the preview and page
  view (`preview.*`, `view.preview`, `view.hideTitlePage`), the Table
  Read (`tableread.*`, `view.tableRead`), storyboards
  (`write.storyboardFrame`, `write.newFrame`, `write.editFrame`,
  `file.importStoryboarder`), Compare's side by side (`compare.*`), the
  timeline strip, the source beside the script (`source.show`,
  `source.openAlone`, `source.goScene`, `source.next`,
  `source.previous`, `source.sections`, `source.middle`,
  `source.relinkFromHere`, `source.newScene`, `view.source`).
- The window's own looks and layout: `view.zoom*`, `view.fullscreen`,
  the panes and dock (`view.pane*`, `view.dock`, `view.mid*`,
  `view.nextPane`, `view.previousPane`, `view.stages`, `view.ribbonLock`,
  `view.topRow*`, `view.keyTips`, `view.tip`), `set.theme`,
  `set.textLarger`, `set.textSmaller`, `set.statusBar`, `set.ribbon`,
  `set.font`, `set.toolbar`, `set.tips`, `set.quickRow`, `set.suggest`,
  `format.color`, `write.formatBlocks`, `write.elementKind`,
  `file.newWindow`, `file.newEmptyWindow`, the panes' closers
  (`chars.close`), `view.characters`'s pane, `view.references`,
  `view.changes`, `view.production`, `view.timelineStrip`.
- Sharing (`file.share`, `file.join`, `session.*`): the terminal's
  collaboration is its own branch (tuicollab).

## Asking in both front ends (ask.go)

A command that asks something builds what it asks — a text with its
default and check, a choice, yes/no/cancel, a small form — and gives it
to the session's asker (`askerOf`); the asker gathers the answer and
calls back. The window's asker shows Fyne dialogs (ask_window.go: the
choice is the Versions view's filterSelect past a few options); the
terminal's draws the same on its bottom line and lists (tui_ask.go),
keyboard only and plain text. What the answer does is one function for
both, so Rename Everywhere renames the same in either.

The terminal's primitives are its own, not tview's. tview (on tcell,
like the terminal) has InputField, List, Modal and Form, but its widgets
take tcell events and want their own focus and drawing, while the
terminal's state and keys (tui_ui.go) are kept apart from tcell
(tui_term.go) so they build for the browser too and the tests type
keys without a screen. The bottom line and the lists already were a
prompt and a list; the four primitives are a few functions on them,
and the editor's key handling is untouched.
