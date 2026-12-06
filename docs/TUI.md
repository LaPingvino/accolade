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
  breakdown, schedule and numbers with them.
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

- The cards' looks (`cards.*`: grid, timeline, lanes, zoom), the stripboard (`strips.*`,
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

## Where it stands (tuiforms, 2026-12-06)

Of the registry's 423 commands, 213 run in the terminal and 210 are the
window's (162 and 261 at 0.26.1; main's collaboration in the terminal is
counted in both). In through the asker, the logic moved from the window
to the session or docFile so both run one code: Rename Everywhere,
Merge Into, Add Alias, Not a Character, the characters' cues and scenes
(characters_ask.go); File > Rename… and Undo Rename (relocate.go's
relocateIn over a relocFront); Script Language… and new scripts'
language and format; Lock, Unlock, Renumber, Omit, Restore and Number Scenes in
Headings; Title Page… and its tab's Add keys (titlepage_values.go);
Preferences (tui_prefs.go, with auto-save); the structural moves and
:move/:swap (applyStructIn); the cards and the outline as one list with
synopses, beats and tags, moved with Alt+arrows (tui_views.go).

Critical, still the window's:

- `file.mergeChanges`: Merge Changes is the Compare tab's take/leave view
  over internal/scriptdiff's merge (merge_view.go). The terminal needs
  that view as a list (each change: take, leave, edit; then merge) and
  applyMerged through applyStructIn, which is in now. About half a day.

Useful, next, with rough sizes:

- Production as text: Issue Draft…/Withdraw (forms over issue_undo.go),
  Lock/Unlock Pages, Revised Pages PDF (an export), tags (Tag Selection…
  as a choice of categories, Untag, Show Tags), Next Scene to Break Down,
  Mark Scene Done, and the reports (sheets, one-liner, DOOD, .ics) as
  `:export`-like writes. One day.
- The stripboard and schedule as a table of days and strips, strips
  moved with Alt+arrows and to a day by a choice (production_schedule.go's
  state is docFile's already). One day.
- Versions' other commands (Sent Out, Import as Version, Continue from
  Here, Since, Edit History, Style) and the Revision tab's items
  (Take Theirs, Keep Mine, Done, Restore …) as keys on the open items'
  list. One day.
- Writing pickers: Character Name…, Inside or Outside…, New Scene…, New
  Character, Unsorted Note, Markdown table; Fix Lines and the Fix-Up
  tab. Half a day each group.
- Folding (Fold Here, Headings Only, Open Alone …) needs the terminal's
  drawing to hide lines. Half a day.
- The Table Read has no audio: it is the script shown to read aloud,
  one scene at a time, each actor's lines tinted, the pick of what is
  read in a panel (tableread.go reads it, tableread_view.go shows it).
  In a terminal: the pick as a form, then a stepping view, scene by
  scene, with the cue names said. Half a day.
- The source beside the script: its passages as a list, the links' keys.
  One day.

Window-only by nature: the preview and page view (`:export pdf` and the
file), Print, the cards' grid and timeline looks, storyboard frames, the
window's looks and panes.
