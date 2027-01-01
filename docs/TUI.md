# The terminal (`accolade --tui`)

What the terminal front end does today, how it is built, and which
commands stay the window's and why. The user's page is
[help/tui.md](help/tui.md); the history of how it got here is in git.

Of the registry's 441 commands, 354 run in the terminal and 87 are the
window's. TestTUIMarks logs the count and fails on a command that is
not decided; TestTUIDocWindowOnly keeps the list at the end of this
page equal to `tuiWindowOnly`, and this line's numbers right.

## How a command reaches the terminal (tui_marks.go)

Every command of the registry is marked one of three ways:

- **A session's run** (`command.sess`): the command works on a
  `session`, so it runs in the terminal as it is — the same code as the
  window's.
- **The terminal's own way** (`tuiRuns` and the `tui*Runs` maps of
  tui_forms.go, tui_rename.go, tui_revision.go, tui_versions.go,
  tui_production.go, tui_strips.go, tui_tableread.go, tui_folds.go,
  tui_writing.go, tui_source.go, tui_stages.go): a list in place of a
  pane, the bottom line or the asker in place of a dialog. What the
  command does is shared code; only the drawing is the terminal's.
- **The window's** (`tuiWindowOnly`): the terminal's menu keeps it,
  marked "(in the window)", and giving it says where it is in the
  window (`tuiWayOut`: its menu path, else its ribbon tab and group, else
  the palette) and, where one does the job, the terminal's or
  Lexington's line (`:export pdf` for the preview and Print).

The help pages and cheat sheets (`help.page.*`, `help.cheat-*`) all run,
shown as text. A new command panics at start-up if it is marked twice
or for no command, and fails TestTUIMarks if it is not marked at all.

## What runs, by area

- **Files:** new, open (`:e`, Recent, a folder, the samples), save and
  Save As, Rename and Undo Rename, imports of every format the window
  reads (FDX, FDR, Celtx, Fade In, Trelby, KIT Scenarist, OPML, PDF as
  screenplay or Markdown with OCR, pandoc), every export (`:export`,
  Writer's and Shooting Version, Clean Fountain, Treatment, Outline,
  OTIO), Page Setup as a list of its sections (tui_pagesetup.go), New
  from Structure, Add to My Settings.
- **Writing:** the editor keys (Standard, Vim, Helix), Find and Replace,
  the clipboard, selections and their structure (`select.*`), Markdown's
  commands (`md.*`), the writing pickers (Character Name…, Inside or
  Outside…, New Character, New Scene…, New Unsorted Note, Table…),
  Include, markers, structures, Fix Lines Like This… and the Fix-Up
  tab, the Title Page and its Add.
- **Structure and folding:** every `structure.*` move and `:move` /
  `:swap` (the breakdown, schedule and numbers move along), Outline and
  Cards as lists, folding, Open Alone and its parts (tui_folds.go).
- **Characters:** the list, Rename Everywhere (to a name that stands already: asked, then merged everywhere), Merge Into, Add Alias,
  Not a Character, Remove from the List, cues, scenes, a character's note.
- **Format and language:** script format, Script Language…, the
  languages and formats of new scripts, scene numbers (Number, Lock,
  Unlock, Renumber, Omit, Restore), the settings the exports print with.
- **Revision and versions:** the Revision tab's items and F8 stepping,
  import notes, Where the Beats Land; versions (save, list, compare as a
  word diff, Changes Since, Continue from Here, the style, Line by
  Line), Import as Version…, Add a Document…, Edit Relations File…,
  Merge Changes… (PDFs too), Record as Sent Out….
- **Production:** issue and withdraw, lock and unlock pages, Revised
  Pages, tags and Show Tagged Words, Break Down… and Schedule… as the
  stages' rows (tui_stages.go), the stripboard as a table of days and
  strips (tui_strips.go), the reports as tables or PDF, shoot days as
  `.ics`.
- **Adaptation:** the source in the side pane or full screen, linking
  from it (select, link here, new scene, guess, Link Up, headings to
  sections, what was learned), Choose Source…, Save Source As…, Keep
  Source in the Script, Update Source Links, Lock/Unlock Source, Relink
  From Here, Start a Screenplay from This Source.
- **The Table Read:** scene by scene as text, no audio
  (tui_tableread.go): the pick, narrator and tints.
- **Together:** Edit Together (Share, or Share and record as sent out),
  Join, the links, Follow and Stop Following, Leave; the info row says
  who is here and where. The chat (collab_chat.go) opens in the side
  pane on sharing or joining (`:chat` there on a wide terminal, full
  screen on a narrow one; `:chat <text>` sends, Enter on your own
  message deletes it). The sent-out hand-off (collab_handoff.go,
  0.27.0) reaches the terminal as a status line naming
  `:record-as-sent-out`, which opens Record as Sent Out… with the peer
  and the snapshot they saved filled in. Saves and exports through `:w`,
  Save and the export commands announce the save to the peers
  (`saySaved`). The shared source and the Table Read's follow link stay
  the window's (collab_source.go works on the window).
- **Help:** every help page and cheat sheet, About, the palette as the
  command line, the menu bar (F10 or F9) and the ribbon (F10 with the Ribbon look), Report a Problem and Online
  Help (the address said on the bottom line).

## Asking in both front ends (ask.go)

A command that asks something builds what it asks — a text with its
default and check, a choice, yes/no/cancel, a small form (`askForm`:
fields of `askText`, `askChoice`, `askCheck` and `askNote`, a `live`
hook that rewrites notes as the fields change, a `back` for where a
cancelled form returns) — and gives it to its session's asker
(`askerOf`), which gathers the answer and calls back. The window's
asker shows Fyne dialogs (ask_window.go); the terminal's draws the same
on its bottom line and as lists (tui_ask.go), keyboard only, plain
text. What the answer does is one function for both, so Rename
Everywhere renames the same in either, and a test can drive a command
in both front ends and compare what was kept (the `…BothFrontEnds`
tests).

In the terminal: a text is typed on the bottom line, a wrong one said
in front of it; a choice is a list that typing narrows; yes/no/cancel a
list of the answers, the first letter taking one; a form one row a
field, then OK and Cancel, Ctrl+S taking it from anywhere and a wrong
field keeping it open with the cursor on it.

Why the terminal's primitives are its own and not tview's: tview (on
tcell, like the terminal) has InputField, List, Modal and Form, but its
widgets take tcell events and want their own focus and drawing, while
the terminal's state and keys (tui_ui.go) are kept apart from tcell
(tui_term.go) so they build for the browser too (tui_js.go) and the
tests type keys without a screen. The bottom line and the lists already
were a prompt and a list; the asker is a few functions on them, and the
editor's key handling is untouched.

## The screen, the side pane and the keys

From the top: the file's name (`[+]` with changes), the text at its
format's page columns, the info row (keys mode, element, line and
column, who is here), the keys row, the bottom line (what happened, or
what a command asks).

**The side pane** (tui_side.go) is the window's dock the terminal's
way: a screenplay is about 60 columns and a terminal often twice that.
When the terminal fits the script's columns, a rule and `tuiSideMin`
(32) columns — 94 for a 61-column screenplay, 105 for Markdown's 72 —
a list shows beside the script (`tuiLayoutOf`); narrower, the lists
open full screen. The kinds (`sideKinds`) are the dock's ids where the
dock has the pane — outline, cards, notes, importNotes, characters,
source, chat — and revision, versions, compare; `:side kind` opens one in
either front end (the window shows its dock pane). They are the
full-screen lists, made by the same functions. The pane follows the
cursor (`tuiList.here`, marked ▸), is made again once typing pauses
(`followPause`), never on a keystroke, and keeps a list a key opened
over its own (a version's comparison, a character's commands: Escape
back). Questions stay full screen. The kind open is kept in
`tui-side-pane`.

**Keys:**

- **F1** the keys of where the keyboard is (writing, the pane, a list,
  the menu, a question, a part open alone), then the help page.
- **F6** (`view.nextPane`) between the script and the pane; `:side`
  too; Escape back to the script; **q** in the pane, `:side off` or
  View > Side Panes closes it.
- **F8** / **Shift+F8** the next and previous open item (the Revision
  tab's Next and Previous).
- **F10** the menu bar, made from the registry's menus; with the Ribbon
  look (`look` = `ribbon`, the window's setting: Preferences > Look,
  View > Ribbon) the ribbon (below). **F9** is always the menu bar.
- **:** (Escape with the standard keys) the command line: every
  command's ex name, vim's, Tab completion, history.
- **Ctrl** keys: the window's shortcuts of commands that run here;
  Ctrl+Q closes.
- **The keys row** (tui_hints.go): the keys that matter where the
  keyboard is, from the registry's labels and keys (`keyOf`: an F or
  Ctrl key, vim's z key, else the ex name) and the lists' own
  (`tuiList.hints`), shrunk to fit; off with `tui-key-hints`.
- **In the pane's lists:** Enter acts as full screen; the open items
  take d Done, r Restore, x Dismiss, k Keep, e Edit, t Take Theirs,
  m Keep Mine; the source's list v select, k link here, a new scene,
  s show the part, o / Enter go, O open alone, g guess, L Link Up,
  h headings to sections, l learned (x forgets).

## The ribbon (tui_ribbon.go)

With the Ribbon look — the window's setting, so a writer who chose it
there finds it here — F10 opens the ribbon over the top of the screen,
as the menu bar opens; View > Ribbon (`set.ribbon`) and Preferences >
Look turn it on and off here too, and Ribbon Key Tips (`view.keyTips`;
`:ribbon-key-tips`, offered with the Ribbon look as in the window)
opens it. It is made from the window's
ribbon as the menu is made from the menus — `ribbonLayout()`, each tab's
and group's `when`, the Production tab's stage group, Markdown's group
titles, the ribbon labels, each group's `more` — nothing by hand:

- **The tab row** replaces the title row: the tabs that apply, then
  the window's tab-row end that runs here (Commands, and its ☰ as
  Menus, in words), scrolled
  to the chosen one (‹ › where more are). Contextual tabs come forward
  as in the window (Fix-Up, the Session, the Stripboard); the
  Characters tab stays where it is, the characters being always at hand
  in the terminal (`tuiRibbonStays`).
- **The groups** follow, over the text: "Group: Button · Button ⋯ │
  Group: …", as many groups to a row as fit, a group too wide going on
  in the next row. A button of the window's is marked ↗; a group's ⋯
  (the window's launcher) opens a list of its `more` commands, Escape
  back to it. Homes that are window widgets, not commands (the Quick
  tab, the format's own buttons, the title template, the page count,
  the people here) are left out: `tuiRibbonWindowHomes`, kept complete
  by TestTUIRibbonHomes. A screenplay's elements are their commands.
- **Keys:** ←→ along the row, ↓ from the tab row to its buttons, ↑↓
  between rows of buttons and back up to the tabs, Tab / Shift+Tab to
  the next or previous group, Home / End, Enter or Space gives it
  (through `runCommand`, as the menu: a window's command says where it
  is), Escape from the buttons to the tabs and then out, F10 out, F9 to
  the menu bar. The key tips are the window's (`keyTipsFor`,
  `tabKeyTips`): a letter on each tab shows its buttons, a letter on a
  button gives it; the letter is underlined in the label, or put after
  it in brackets where the label has it not.
- **Said:** the status line says where the keyboard is — the tab, or
  "Tab > Group > the full label (its Ctrl key)", "in the window" for
  the window's, the key tip, n/N — and the cursor sits on the item.

- **Spelling:** unknown words underlined orange in the text, `:spell`
  the list grouped by misspelling (Enter to the word, 1-3 fix it everywhere at once, a add, i ignore),
  `:spell-toggle`, `:spell-settings` with arguments (on/off, language,
  download, languagetool on/off, languagetool-url for a self-hosted
  server), `:languagetool` the explicit check (spell_tui.go).
  `:document-language <code>` sets the language the document is
  written in (spell-check, LanguageTool, ghost suggestions),
  kept in its metadata, distinct from the interface language
  and the script language; `auto` clears it
  (document_language.go).
- **Local models and AI writing help:** one entry point, as in
  the window's settings: `:ai-writing-help local` the list
  (recommended for this machine marked; Enter downloads and uses,
  uses, or stops), `:ai-writing-help local recommended|refresh|download|
  use|stop|cancel|delete [model]` (refresh looks the model
  list up online, metadata only; the list is sorted by best
  fit for the machine and the document's language) from the ex line, download
  progress (% and bytes) on the status line, `:ai-writing-help`
  the state and on/off, Markov fallback, ghost eagerness
  (llm_tui.go).
  Headless-safe, for a VPS: nothing needs a window, and a model
  runs on that machine with the text staying there.

## What stays the window's (87)

Grouped by why; each with what the terminal gives instead. The ids are
checked against `tuiWindowOnly` by TestTUIDocWindowOnly, both ways.

<!-- window-only: begin -->

**Pages as pictures** — the terminal writes the pages instead:
`:export pdf`, to open in a PDF viewer (the command line it says).

- `view.preview`, `file.print`, and the preview's own: `preview.fit`,
  `preview.actual`, `preview.zoomIn`, `preview.zoomOut`,
  `preview.previousPage`, `preview.nextPage`, `preview.openViewer`,
  `preview.pageSetup`, `preview.text`, `preview.pages`,
  `preview.refresh`, `preview.follow`, `preview.close` → `:export pdf`

**Drawn views** — a picture of the story, not text. The terminal's
cards are the Cards list (View > Cards, `:side cards`); storyboard
frames are kept and exported (`:export`, OTIO), not drawn.

- The cards' grid, timeline and lanes: `cards.grid`, `cards.timeline`,
  `cards.lanesCharacters`, `cards.lanesTags`, `cards.zoomIn`,
  `cards.zoomOut`, `cards.foldSynopses`, `cards.groupSection`,
  `cards.groupColor`, `cards.groupCharacter`, `cards.groupTag`,
  `cards.makeOrder`, `cards.newScene`, `cards.open`, `cards.tapSelect`,
  `cards.tapJump`, `cards.tapOpen`, `cards.close`
- `view.timelineStrip`
- Storyboard frames: `write.storyboardFrame`, `write.newFrame`,
  `write.editFrame`, `file.importStoryboarder`, and their grid/
  timeline/detail pane, `view.storyboard`

**Two things side by side** — the terminal shows one column and a pane.
Compare is the Versions list's word diff (`:side compare`, d to step
through with F8); the source is in the side pane (`:side source`).

- Compare's view: `compare.previous`, `compare.next`, `compare.take`,
  `compare.leave`, `compare.takeScene`, `compare.merge`,
  `compare.stepThrough`, `compare.close`
- `set.draftsSide`, `source.middle`

**The Table Read's screen** — the terminal reads it scene by scene
(View > Table Read); full screen and following another screen are the
window's.

- `tableread.fullscreen`, `tableread.follow`, `tableread.followLink`,
  `tableread.framesOnly`

**Windows** — the terminal is one screen: another document is `:e`, or
another terminal.

- `file.newWindow`, `file.newEmptyWindow`, `view.fullscreen`
- Closing: `file.close`, `app.quit` → `:q`

**The window's looks, bars and panes** — settings with no meaning in a
terminal, which has its own font, size and colours.

- Looks: `set.theme`, `set.font`, `set.textLarger`, `set.textSmaller`
- Bars and rows: `set.statusBar`, `set.toolbar`,
  `set.tips`, `set.quickRow`, `view.ribbonLock`, `view.foldRibbon`,
  `view.topRowAdd`, `view.topRowReset`, `view.tip`,
  `write.elementKind`, `write.formatBlocks`
- The dock and the middle: `view.paneTop`, `view.paneBottom`,
  `view.paneMiddle`, `view.paneSide`, `view.midNext`, `view.midPrev`,
  `chars.close`

**Not yet in the terminal** — text at heart, each could be a list or a
choice; they wait, not by nature.

- `view.production` (the Production pane; Break Down… and Schedule…
  run as lists), `view.stages` (the Stages… dialog), `view.changes`
  (the Changes pane), `view.references` (a Markdown document's
  citations), `format.color` (a choice of colour for the scene or
  section), `set.suggest` (the source's suggestion while writing, a
  ghost line Tab takes), `file.newFromPrompt` (New from a Writing
  Prompt's dialog; the empty document's ghost prompt itself runs
  in the terminal, Tab takes it, Escape rerolls)

<!-- window-only: end -->

## Design reasons that still hold

- **Parity is not the aim; the work is shared.** Each command reaches
  the terminal through the code the window uses (a model, the asker, a
  session's run), the window keeping its own drawing. A writer in a
  terminal is never stuck — rename, numbers, title page, merge,
  preferences all run — but pictures stay pictures.
- **Plain text, keyboard only.** Nothing is said by a picture alone,
  so a screen reader reads the terminal as it reads any terminal;
  colours mark what words already say.
- **Typing is never slowed.** The side pane and the following lists are
  made once typing pauses; a cursor move only asks where it is.
- **Questions full screen.** A question takes the whole screen even
  with the pane open, so it is never half seen beside the script.
- **Decided, not forgotten.** Every command is marked; a new one fails
  TestTUIMarks until it runs or is placed among the window's with a way
  out.
