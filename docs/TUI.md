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
  `file.exportBoards`, `file.print` (a PDF to print). `file.pageSetup`
  runs since tuipagesetup: see below.
- The adaptation's text side: `source.choose`, `source.link`,
  `source.linkUp`, `source.linkGuess`, `source.update`, `source.lock`,
  `source.unlock`, `source.learned`, `source.saveAs`,
  `source.keepInside`.

**Truly the window's** — a picture, a pane beside the text, or the
window itself:

- The cards' looks (`cards.*`: grid, timeline, lanes, zoom), the stripboard (`strips.*`,
  `production.stripboard`, `production.schedule`), the preview and page
  view (`preview.*`, `view.preview`), the Table Read's full screen
  and following (`tableread.fullscreen`, `tableread.follow*`; the rest
  of it runs in the terminal since tuirest2), storyboards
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

## Where it stands (tuipagesetup, 2026-12-06)

Of the registry's 423 commands, 291 run in the terminal and 132 are the
window's (290 and 133 after tuirest2; 257 and 166 after tuirest; 213 and 210 at 0.26.2; 162 and 261
at 0.26.1). TestTUIMarks logs the count. Each came in through code
shared with the window, the window keeping its own drawing.

What came in on tuipagesetup:

- **File > Page Setup…** (tui_pagesetup.go): every setting of the
  window's dialog, as a list of its sections — the script format, the
  paper and template, the title page and scenes (template, scene
  numbers, CONTINUEDs, storyboard frames), colours, page breaks, the
  header and footer, dual dialogue (the name once, the parenthetical
  over its column, the shared parenthetical, what follows (CONT'D)),
  revision marks once issued — each row saying what is set, Enter
  opening its form. A form starts from the page setup as it is, changes
  only its fields, and Save keeps it at once through storePageSetup, as
  the window's OK does; Escape goes back to the sections. Defaults asks,
  then puts it back as it starts (defaultPageSetup, the window's
  Defaults too). The script's own {{HEADER}} or {{FOOTER}} is shown and
  changed in the script, the setting left (editPageTexts, shared). A
  Markdown document's Page Setup is one form, kept by mdPageSetup's
  writeTo, the window's too. The choices are the Page tab's (pageOpt),
  the page breaks' through paginationOf/paginationValue, shared with the
  dialog; TestPageSetupBothFrontEnds sets everything in each front end
  and compares the page setup kept and the PDF's pages and paper.
- askForm has a back: where a cancelled form goes in the terminal.

What came in on tuirest:

- **Merge Changes** (tui_merge.go over merge.go's mergeIn and the
  mergeState's choices): the copy's file typed, its base found among the
  versions, theirs listed by scene, each `[Take]`/`[Leave]`/`[Edit]`;
  t or Enter takes, l leaves, e edits a conflict's text on the bottom
  line (lines between ⏎), a takes the scene, m merges (the script kept
  as a draft first, one undo step, a new draft) and offers what is left.
  A PDF is merged in the window (it is read back and kept as a version
  first).
- **The Revision tab's items** (revision_items.go, tui_revision.go):
  F8 steps through the window's items now (findings and the kinds shown
  included); Done, Restore, Dismiss (a finding kept dismissed where the
  setting says), Keep, Edit (the text on the bottom line), Take Theirs
  and Keep Mine (the window's diffStep, Undo of Keep Mine followed),
  Remove Done To-dos, Restore Cuts in This Scene, the Show filters,
  Notes Meant Printed, Dismissed in Doc.
- **Versions** (versions_front.go, a versionsFront: the window writes
  the store through its queue, the terminal at once): Continue from
  Here (its Undo moves the head back), Changes Since, the style, Line by
  Line.
- **Production as text** (issue_ask.go, breakdown_tags.go,
  reports_data.go, tui_production.go): Issue Draft… and Record as Sent
  Out… as forms, Withdraw asked, an issue's Undo and Redo following the
  store; Lock and Unlock Pages; the Revised Pages PDF; Compare with the
  Last Issue; Tag Selection (`:tag props`, or the categories listed, the
  last used first, or a new one), Untag, Next Scene, Mark Scene Done;
  the reports as tables (k another, c CSV, p the PDF Lexington draws),
  the shoot days as .ics.
- **The stripboard** (schedule_board.go, tui_strips.go): the days with
  their strips (length, INT/EXT, D/N, cast), then the unscheduled;
  Alt+Up/Down moves a strip, m to a day, u unschedules, c checks a
  changed one, a adds a day, e edits the day (the window's Edit Day… is
  that form too), g groups by location or cast, z is the board's Undo.

What came in on tuirest2 (TestTUIWritingPickersBothFrontEnds,
TestTUITableBothFrontEnds, TestTUIFixLinesBothFrontEnds,
TestTUIFoldingBothFrontEnds, TestTUITableReadBothFrontEnds run each in
both front ends):

- **The writing pickers** (writing_ask.go, tui_writing.go): Character
  Name… and Inside or Outside… are one list of rows for both
  (characterPicks, placePicks: the window's menus, the terminal's
  lists); New Character and Table… are the asker's forms in both;
  New Scene… keeps its form in the window, the terminal asks the same
  draft (newSceneDraftIn) field by field, the heading it makes said
  under them and a heading that does not read asked again; New Scene
  from Beat goes to the beat, then the same; New Unsorted Note asks the
  note on the bottom line (addUnsortedIn, the Notes pane's too).
- **Fix Lines and the Fix-Up tab** (fixup_model.go, tui_writing.go):
  Fix Lines Like This… is a Fyne-free model now (the example, the rule
  proposed or learnt from Change It To, its words, count and changes,
  Apply, the corrections there are) which the window's dialog shows;
  the terminal shows it as a list: Change it to on the bottom line, the
  correction's fields as a form, the changes previewed, Keep it with
  the script, a to apply, c to copy to My Corrections, d to remove, the
  script's own, mine and the ready-made ones to load. The Fix-Up tab's
  state is the document's (docFile.fixupFrom), so an import in the
  terminal has it too: its corrections applied again (asked), Check for
  Garbled Text, Read with OCR Again… (the language chosen from a list),
  Done Fixing; a re-import offers the corrections it carried.
- **Folding and Open Alone** (tui_folds.go): the folds
  (editor_folds.go, block_folds.go) take a front end (foldHost), and
  Open Alone (zoom.go) a zoomHost, its state the document's: the
  headless editor lays folded lines out as the window's does, a folded
  heading drawn with " …" after it, Accolade's blocks as their one-line
  summaries, the cursor kept out of what is hidden; Fold Here, Fold
  Sections, Headings Only, Unfold All, Open Alone, Zoom In and Out, Show
  All, Next and Previous Part, Dialogue Only, Hide Title Page; vim's z
  keys, Tab at a heading's start. The part open alone is named on the
  info row (Script › Act One › Scene 1), from the names the window's
  breadcrumb shows.
- **The Table Read** (tableread_state.go, tui_tableread.go): its state
  (the script as read, the pick, the scene, narrator, tints) is shared;
  the terminal steps through it scene by scene as text, no audio: the
  heading, the narrator's mark where narration starts, each cue with a
  letter for its actor's tint, the speech under it, the transitions to
  the right; → or Space and ← step, p picks (from, to, a character's
  scenes, a tag's: the window's panel as a form), n and t switch the
  narrator and the tints, Enter on a line goes there in the script.
  Full screen and following another screen stay the window's.

Still the window's, the brief's order, with rough sizes:

- **The source beside the script** (8): its passages as a list (or a
  toggle to the source as the document), the links' keys: Show in the
  Source, Go to the Script, Next and Previous Difference, Link
  Selection Here, New Scene from Selection, Link Up, Link Guess, Update
  Links, Source Headings as Sections, What Accolade Learned, the
  source's lock. source_view.go and source_pane.go hold the passages'
  state with the pane's widgets; it wants the same split as the Table
  Read's (a state shared, the pane drawing it). One day.
- Smaller (9): the stripboard's own commands (`strips.*`) as menu items
  on the board's cursor, Show Tagged Words, Import as Version… and Add
  a Document… (the received-file reading asks a lot), Edit Relations
  File…, Break Down… and Schedule… as the Production pane's stages,
  the beats' places (`revision.beats`, Next/Previous Off: the pages laid
  out at once in the terminal), Merge Changes' PDF.

Window-only by nature: the preview and page view (`:export pdf` and the
file), Print, the cards' grid and timeline looks, storyboard frames, the
window's looks and panes, Compare's side by side, the Table Read's full
screen and following another screen.
