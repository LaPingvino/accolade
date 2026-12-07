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
  the panes and dock (`view.pane*`, `view.mid*`, `view.stages`, `view.ribbonLock`,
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

## Where it stands (tuilast, 2026-12-07)

Of the registry's 423 commands, 340 run in the terminal and 83 are the
window's (295 and 128 after tuiside; 291 and 132 after tuipagesetup; 290 and 133 after tuirest2; 257 and 166 after tuirest; 213 and 210 at 0.26.2; 162 and 261
at 0.26.1). TestTUIMarks logs the count. Each came in through code
shared with the window, the window keeping its own drawing.

What came in on tuilast (TestTUILinkFromSourceBothFrontEnds,
TestTUILinkUpBothFrontEnds, TestTUISourceLockBothFrontEnds,
TestTUISourceInsideBothFrontEnds, TestTUIStripCommandsBothFrontEnds,
TestTUIStagesBothFrontEnds, TestTUIBeatsBothFrontEnds,
TestTUIEditHistoryBothFrontEnds,
TestTUIImportVersionAndMergePDFBothFrontEnds,
TestTUIExtraCommandsBothFrontEnds):

- **Linking from the source** (`source_links.go`, `tui_source.go`):
  a row of the source's list is the source's cursor; `v` (or Shift with
  ↑↓) selects rows word for word (kept when the keyboard returns to the
  script), `k` links it here, `a` makes a scene of it, `s` shows the
  cursor's part in the source, `o` / Enter goes to the script, `O` opens
  it alone, `g` guesses a scene's link, `L` runs Link Up the Script…,
  `h` turns source headings into sections, `l` lists what Accolade
  learned (`x` forgets). Choose Source…, Save Source As…, Keep Source in
  the Script, Update Source Links, Next/Previous Difference, Lock/Unlock
  Source, Relink From Here and Start a Screenplay from This Source all
  run through the window's code; Source in the Middle stays the
  window's.
- **Stripboard commands as menu items** (`tui_strips.go`): with the
  stripboard in front (`boardEnv`), the Stripboard tab's commands run
  from the menu and command line on the board's cursor (`f` folds days
  to their heads).
- **Production stages and Show Tagged Words** (`production_stages.go`,
  `tui_stages.go`): Break Down… and Schedule… list the same rows the
  window's pane draws (Enter goes, `x` does a row's own action, `n`/`d`/`t`
  step, mark done, tag; `a` adds a day); Show Tagged Words underlines
  tagged words in their category's colour.
- **Where the Beats Land** (`beat_place.go`, `tui_revision.go`):
  `beatsRows` and `offStep` shared with the window; the terminal lays
  the pages out on demand, lists sections and ranges (`n`/`p` for
  Next/Previous Off), and runs Next/Previous Section Off Its Range.
- **Versions & PDF merge** (`versions_front.go`, `tui_versions.go`,
  `tui_versions_import.go`, `tui_merge.go`): Edit Relations File…
  edits `history.toml` line by line (`o` insert, `d` delete, `s`/`Ctrl+S`
  validates and saves); Merge Changes… accepts PDFs (kept as a received
  version, revised-pages review when applicable, then merged); Import as
  Version… and Add a Document… share `receivedReader`, `orderReceived`,
  `importReceived` and `pagesOver` with the window.
- **Remaining widget-free commands** (`tui_forms.go`, `tui_commands.go`):
  Expand and Shrink Selection, Character Note (`chars.note`), New from
  Structure, Export Storyboard Timeline (OTIO)… and Add to My Settings….

What came in on tuiside (TestTUISideLayout, TestTUISideFollows,
TestTUISideFocus, TestTUISideKinds, TestTUISideTyping,
TestTUISourceBesideBothFrontEnds, TestTUIKeyHints,
TestOpenAlonePagesOnBothFrontEnds):

- **The side pane** (tui_side.go), the window's dock the terminal's
  way. The script is laid out at its format's page columns (the
  editor's PageColumns, and the line numbers'); a terminal at least
  that, a rule and tuiSideMin (32) wide — 94 columns for a 61-column
  screenplay, 105 for Markdown's 72 — shows a list in the rest
  (tuiLayoutOf). The lists are the full-screen ones, made by the same
  functions: showList puts a list in the pane while the pane's kind is
  being made, or while a key in the pane acts (its own list again: in
  its place, the row kept; another, a version's comparison or a
  character's commands: over it, Escape back); questions (tui_ask.go's
  lists) stay full screen. A list says where the cursor is (tuiList.here:
  the scene, the item, the character's cue, the passages lit), marked
  ▸ and followed while the pane has not the keyboard; with it, the
  bottom line says the row. The list is made again once typing pauses
  (followPause, the window's source pane's), never on a keystroke; a
  cursor move only asks here. The kinds are the dock's ids where it has
  the pane (outline, cards, notes, importNotes, characters, source) and
  revision, versions, compare; `:side kind` in both front ends (the
  window shows its dock pane, or runs the list's command), F6 (Next
  Pane) between script and pane, View > Side Panes in and out; the one
  open is kept in tui-side-pane, the dock keeping no panes open.
- **The source beside the script** (area 8 of the ranking, its reading
  side): the source's state is the window pane's no more (source_state.go,
  a sourceState the pane embeds: the source read, its passages laid out,
  the links' model, the script's parts, what a part lights, litFor);
  the terminal lists the passages wrapped to the pane, marks those the
  cursor's part adapts and says where (the pane's where line, the same
  words: TestTUISourceBesideBothFrontEnds), Enter going to the deepest
  part that uses a passage. Linking (Link Selection Here, New Scene from
  Selection, Link Up …) stays the window's.
- **The keys row** (tui_hints.go): the keys that matter where the
  keyboard is, from the registry's labels and keys (keyOf: an F or Ctrl
  key, vim's z key, else the ex name) and the lists' own (tuiList.hints),
  shrunk to fit, off by Preferences (tui-key-hints). F1 lists them in
  full, with the Ctrl keys that run here, over this help page, from any
  list or the pane too.
- **Open Alone is no dead end:** the info row says "Open alone: …",
  the keys row Show All and Page Down/Up; Page Down on the part's last
  row goes to the next part, Page Up on its first to the one before
  (the editor's OnPageEdge, zm.pageEdge: the window's too).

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

Window-only by nature (the 83 remaining): new windows, the preview and
page view (`:export pdf` and the file), Print, scene/section colours,
the cards' grid and timeline looks, storyboard frame drawing and
importing, the window's looks, panes and bars (`source.middle`,
`view.production`, `chars.close`, `set.draftsSide`), Compare's side by
side, the Table Read's full screen and following another screen.
