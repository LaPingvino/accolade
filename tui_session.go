// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/lexington/fountain"
	lexreport "github.com/LaPingvino/lexington/report"
	"github.com/LaPingvino/lexington/rules"
	"github.com/LaPingvino/lexington/versions"

	"github.com/LaPingvino/accolade/internal/editor"
)

// accolade --tui: a script in a terminal (Joop, 2026-12-06: "a useful
// in-between from the Lexington CLI to the full GUI"; "full parity is
// literally impossible, so we don't need to try that"). A tuiSession is
// the document being written in there: the same file layer as the
// window (docFile: open, save, bundles, history), a headless editor
// (internal/editor's, laid out as the window's, drawn by the terminal),
// and vim's, helix's and the standard keys through the same code as the
// window's (attachKeys). What the window has that a terminal does not —
// dialogs, panes, pages — is named on the status line with the way to it
// (tui_marks.go). The terminal itself is tui_term.go.

// tuiSession is a document in a terminal.
type tuiSession struct {
	docFile
	ed    *editor.ScriptEditor
	vim   *vim
	llm   *llmGhost      // AI ghost text (llm_ghost.go)
	spell spellScanCache // spelling scan as last made (spell_tui.go)
	// a local-model download/setup under way (llm_tui.go):
	// :ai-writing-help local cancel stops it
	localStop func()
	localBusy bool
	// status is the status line's message, said once
	status string
	// quit: the terminal is to close
	quit bool
	// clip is the clipboard: the terminal's own (Cut, Copy, Paste)
	clip string
	// what is open over the text: the bottom line (ex, a prompt, the
	// search), the menu (F10), a list (scenes, notes, versions …)
	line *tuiLine
	// lineKill is what Ctrl+K, Ctrl+U or Ctrl+W last cut from the line, for Ctrl+Y
	lineKill []rune
	menu     *tuiMenu
	list     *tuiList
	// ribbon: the ribbon open (F10 with the Ribbon look, tui_ribbon.go);
	// ribbonTab its tab chosen last, ribbonCtx the contextual tabs shown
	// as it looked last, ribbonBefore the tab before one came forward
	ribbon       *tuiRibbon
	ribbonTab    string
	ribbonCtx    map[string]bool
	ribbonBefore string
	// exVisual are the lines visual mode gave the ex line, -1 none
	exVisual [2]int
	// search is the last search, for Find Next and n
	search struct {
		pattern string
		back    bool
	}
	// told draws the status line at once, while something slow says how
	// far it is (tell); nil before the screen is up
	told func()
	// editing together (tui_collab.go): the work the network and the
	// timers hand the terminal's loop (uiRun), and wake, which wakes it;
	// the session's timers; copyOut puts text on the system's clipboard
	// through the terminal (nil: none)
	jobsMu  sync.Mutex
	jobs    []func()
	wake    func()
	timers  uiTimers
	copyOut func(string)
	// newFormat is the format New starts a script in, picked for this
	// terminal (set.newFormat, tui_forms.go); "" the settings'
	newFormat string
	// folds are the editor's folds (tui_folds.go); tableRead the Table
	// Read, while it is open (tui_tableread.go)
	folds     *folds
	tableRead *trState
	// side is the side pane open (tui_side.go), src the source it reads;
	// sideFits, sideCols and sideWidthNeeded are the terminal's say: a
	// pane fits beside the script, how wide it is, the width it needs;
	// screenCols the screen's width; sideBuilding, the pane's list being
	// made (showList puts it there)
	side            *tuiSide
	src             sourceState
	sideFits        bool
	sideCols        int
	sideWidthNeeded int
	screenCols      int
	sideBuilding    bool
	// linking from the source (tui_source.go): srcOffs are the source
	// list's rows' runes of the source's text ([-1 -1] a blank row);
	// srcMarkOn, a selection started at the row of runes [srcMark,
	// srcMarkEnd); srcPicked, the source's selection is one made (not
	// just a row: the source's cursor); learn, the lessons forgotten
	srcOffs              [][2]int
	srcMarkOn, srcPicked bool
	srcMark, srcMarkEnd  int
	learn                learner
	// board is the stripboard as last listed (tui_strips.go), its days
	// folded to their heads with boardFolded
	board       *tuiBoard
	boardFolded bool
	// the stages' reports, for the text they are of; the tagged words
	// as drawn, for the text's revision (tui_stages.go)
	stageRep    *lexreport.Report
	stageRepFor string
	tagsShown   []tuiTagSpan
	tagsFor     uint64
	tagsColours bool
	// beats is the last page layout Where the Beats Land read (tui_revision.go)
	beats beatLayout
}

// newTUISession is a session in a terminal, with the file at path open
// ("" a new screenplay).
func newTUISession(settings *Settings, path string) (*tuiSession, error) {
	t := &tuiSession{docFile: docFile{settings: settings}, exVisual: [2]int{-1, -1}}
	t.timers.run = t.uiRun // a timer's function runs in the terminal's loop
	e := editor.NewHeadless("", 80)
	e.Syntax = true
	t.ed = e
	e.OnEnter = func() bool { return enterLine(t, e) }
	t.llm = &llmGhost{
		ed:         func() *editor.ScriptEditor { return t.ed },
		markdownFn: func() bool { return t.markdown },
		docLangFn:  func() string { return t.docLanguage },
		statusFn:   t.setStatus,
		startsFn:   t.sceneStarts,
		runFn:      t.timers.runInTurn,
		adaptFn:    t.llmAdaptPrep,
		schedule: func(d time.Duration, f func()) func() {
			var slot *uiTimer
			t.timers.debounce(&slot, d, f)
			return func() { slot.Stop() }
		},
	}
	e.OnTab = func() bool { return t.folds.cycleHere() || t.llm.accept() || flowTab(t) } // Tab at a heading's start cycles its fold (editor_folds.go)
	t.vim = attachKeys(t, e, true)
	onKey := e.OnKey
	e.OnKey = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyEscape && t.llm.dismiss() && !t.vim.active() {
			return true
		}
		return onKey(k)
	}
	t.attachFolds() // folding and Open Alone, as the window's (tui_folds.go)
	// evil-org's keys (org.go), as the window's: Tab and Shift+Tab
	// cycle folds, gj gk gh gl the headings, gs the guessed link, the
	// Alt moves (tui_folds.go)
	t.vim.org = t.org
	e.OnTaggedStep = t.onTaggedStep // Keep Mine's step (tui_revision.go)
	e.OnChanged = func(text string) {
		t.hasChanges = true
		t.llm.changed()
		shareEdit(t, text) // shared: to the others (collab_session.go)
		t.followUndone()   // an Undo of a rename: the extras with it (tui_forms.go)
	}
	e.OnCursorChanged = func() {
		flowCursorMoved(t)
		t.llm.changed()
		sayPlace(t, false) // the line the others see this side on
	}
	t.vim.reset(t.editorKeys() != "standard")
	if _, err := os.Stat(path); path != "" && errors.Is(err, os.ErrNotExist) { // a new file: written by :w
		t.newDoc(isMarkdownFile(path), "")
		t.setFilePath(path)
		return t, nil
	}
	if path != "" {
		if err := t.open(path); err != nil {
			return nil, err
		}
		return t, nil
	}
	t.newDoc(false, "")
	return t, nil
}

// applyFormat lays the editor out as the script's format and language
// say (the window's applyScriptFormat and setLanguage).
func (t *tuiSession) applyFormat() {
	e, conf := t.ed, t.lex()
	e.Markdown = t.markdown
	e.Format, e.PageColumns = editorFormat(t.currentScriptFormat())
	e.Arrange = editorArrange(t.currentScriptFormat())
	if t.markdown {
		e.Format, e.PageColumns, e.Arrange = nil, markdownColumns, nil
	}
	e.SceneStarts = conf.starts(t.language)
	e.Dialect = fountain.NewDialect(conf.Language(t.language))
	e.LanguageRTL = conf.RTL(t.language)
	e.Refresh()
}

// open opens the file at path in the session as the window does
// (readFile, open_file.go): a script, a bundle, a Markdown document, or
// an import, unsaved; a PDF read as the kind it is, scanned pages in the
// language guessed, how far it is told as it goes (tell).
func (t *tuiSession) open(path string) error {
	how, garbled := pdfRead{}, ""
	if isPDF(path) {
		how, garbled = t.pdfReadFor(path)
		if how.ocrLang != "" {
			t.tell(T("%s has no text layer: reading it with OCR…", filepath.Base(path)))
		}
		how.progress = func(n, pages int) { t.tell(T("Read %d of %d pages", n, pages)) }
	}
	r, err := t.readFile(path, how)
	if err != nil {
		return err
	}
	r.said = append(r.said, garbled)
	t.show(r)
	return nil
}

// tell says how far something slow is: on the status line, drawn at
// once (the terminal's told), else on stderr (before the screen is up).
func (t *tuiSession) tell(msg string) {
	t.status = msg
	if t.told != nil {
		t.told()
		return
	}
	fmt.Fprintf(os.Stderr, "\r\033[Kaccolade: %s", msg)
	progressOpen = true
}

// progressOpen: tell left a line open on stderr.
var progressOpen bool

// endProgress ends tell's line on stderr, so that what follows (an error,
// the screen) starts on a line of its own.
func endProgress() {
	if progressOpen {
		fmt.Fprintln(os.Stderr)
		progressOpen = false
	}
}

// show makes r the session's document (readFile), with what came with
// it kept (keepOpened) as the window keeps it.
func (t *tuiSession) show(r opened) {
	left := t.leaveForAnother()
	t.dropRenameUndo() // another document: the last rename is not taken back now
	text := r.text
	var carried []rules.Correction
	if r.imported && !r.markdown { // a re-import keeps the fix-up rules (fixup_dialog.go)
		text, carried = t.carryFixRules(t.ed.Text(), r.source, text)
	}
	t.dropUnsavedExtras()
	t.docFile = docFile{settings: t.settings, exState: t.exState} // the ex line's history stays
	t.foldsAnew()
	t.tableRead = nil // another script: read anew
	t.src = sourceState{ref: sourceRef{Origin: -1}}
	t.takeOpened(r)
	t.diffs, t.stepped = nil, nil
	t.applyFormat()
	text, said, err := t.keepOpened(text, r, nil, false)
	if err != nil {
		said = append(said, err.Error())
	}
	if len(r.skipped) > 0 {
		said = append(said, T("These pages could not be read:\n%s", strings.Join(r.skipped, ", ")))
	}
	t.ed.SetText(text)
	t.ed.SetCursorOffset(0)
	if r.imported {
		t.filledWith = text // read again as it came: nothing to ask (contextual.go)
	}
	t.noteNumbersOf(text) // what an export's renumbered scenes are followed from (followNumbersIn)
	t.hasChanges = r.imported || r.before != ""
	t.keepRecent(r.recentPath())
	t.vim.reset(t.editorKeys() != "standard")
	t.sideAnew() // the side pane's list of this one (tui_side.go)
	t.setStatus(cmp.Or(statusOf(append(said, left)), T("Opened %s", filepath.Base(r.path))))
	if len(carried) > 0 { // offered again, as the window offers them (offerFixRules)
		askApplySavedIn(t, carried, nil)
	}
}

// leaveForAnother leaves a shared script before the session takes
// another document: it stays with the others, not replaced for them by
// this one. It says so ("" it was not shared).
func (t *tuiSession) leaveForAnother() string {
	if t.shared == nil {
		return ""
	}
	leaveSharing(t)
	return T("Left the shared script: it goes on with the others")
}

// newDoc starts a new document in the session: a screenplay (the
// sample one, or empty) or a Markdown document.
func (t *tuiSession) newDoc(markdown bool, text string) {
	if left := t.leaveForAnother(); left != "" {
		t.setStatus(left)
	}
	t.dropRenameUndo() // another document: the last rename is not taken back now
	t.dropUnsavedExtras()
	t.docFile = docFile{settings: t.settings, exState: t.exState} // the ex line's history stays
	t.foldsAnew()
	t.tableRead = nil // another script: read anew
	t.src = sourceState{ref: sourceRef{Origin: -1}}
	t.markdown = markdown
	t.ownFormat = t.newFormat // New as:'s, else the settings'
	t.language = t.languageFor(t.lex(), "")
	t.diffs, t.stepped = nil, nil
	t.applyFormat()
	t.ed.SetText(text)
	t.ed.SetCursorOffset(0)
	t.hasChanges = false
	t.vim.reset(t.editorKeys() != "standard")
	t.sideAnew() // the side pane's list of this one (tui_side.go)
}

// SaveFile writes the document to its file: a plain file, or its bundle
// (an .accolade with its versions), as the window writes them.
func (t *tuiSession) SaveFile() error {
	path := t.currentFile
	if path == "" {
		return errors.New(T("No file name yet: :w name.fountain (or name.accolade) saves it"))
	}
	if err := t.saveToFile(path); err != nil {
		return err
	}
	t.keepRecent(path)
	return nil
}

// saveToFile writes the document to path, as the window's saveToFile:
// a plain file, or a bundle (in the form a rename chose, a plain
// script's source carried in). A bundle becomes a plain file only in a
// rename, which asked where its drafts go (tui_rename.go).
func (t *tuiSession) saveToFile(path string) error {
	data, native, utf8Instead := t.encodeFor(path, t.ed.Text())
	if t.writesBundle(path) {
		s, err := t.bundleSaveOf(path, data, native)
		if err != nil {
			return err
		}
		s.form = t.bundleForm
		if t.bundle == nil { // and its source (relocate.go)
			s.source = t.carrySource
		}
		nb, err := saveBundleText(t.bundle, path, s)
		if err != nil {
			return fmt.Errorf(T("failed to write file: %v"), err)
		}
		t.bundle, t.plainBundle = nb, ""
	} else {
		b := t.bundle
		if b != nil && t.relocating == nil { // its versions would have to go somewhere: Rename asks where
			return errors.New(T("%s is in Accolade's window: %s", T("Saving a bundle as a plain file"), T("File")+" > "+T("Save As…")))
		}
		if err := writeFileAtomic(path, data); err != nil {
			return fmt.Errorf(T("failed to write file: %v"), err)
		}
		if b != nil {
			t.bundle = nil
			if err := t.leftBundle(b, path, b.source, b.srcText); err != nil {
				return err
			}
		}
		if bundleKindOf(path) != notBundle {
			t.plainBundle = path
		}
	}
	if utf8Instead {
		t.format.Windows1252 = false
		t.setStatus(T("Saved as UTF-8: Windows-1252 cannot hold every character now in the script"))
	}
	t.hasChanges = false
	t.fixupFrom = "" // saved: fixed up (contextual.go)
	return nil
}

// versions are the script's versions, newest first.
func (t *tuiSession) versions() ([]versions.Version, error) {
	h, err := versions.Read(t.extrasHome())
	if err != nil || h == nil {
		return nil, err
	}
	ds := h.Ordered()
	out := make([]versions.Version, 0, len(ds))
	for i := len(ds) - 1; i >= 0; i-- {
		out = append(out, ds[i])
	}
	return out, nil
}

// versionText is a version's text.
func (t *tuiSession) versionText(d versions.Version) (string, error) {
	data, err := t.extrasHome().ReadExtra(d.Text)
	if err != nil {
		return "", err
	}
	text, _ := decodeScript(data)
	return text, nil
}

// The session interface (session.go).

func (t *tuiSession) scriptEditor() *editor.ScriptEditor { return t.ed }
func (t *tuiSession) writeEditor() *editor.ScriptEditor  { return t.ed }
func (t *tuiSession) setStatus(text string)              { t.status = text }
func (t *tuiSession) prefs() *Settings                   { return t.settings }
func (t *tuiSession) isMarkdown() bool                   { return t.markdown }
func (t *tuiSession) everySection() bool                 { return t.everySectionBeat }
func (t *tuiSession) filePath() string                   { return t.currentFile }
func (t *tuiSession) flowState() *keyFlow                { return &t.flow }
func (t *tuiSession) exLineState() *exState              { return &t.exState }
func (t *tuiSession) mainVim() *vim                      { return t.vim }
func (t *tuiSession) scriptVim() *vim                    { return t.vim }
func (t *tuiSession) doc() *docFile                      { return &t.docFile }
func (t *tuiSession) undo()                              { t.ed.Undo() }
func (t *tuiSession) redo()                              { t.ed.Redo() }
func (t *tuiSession) updateCurrentElement()              {}
func (t *tuiSession) showFind()                          { t.askSearch(false) }
func (t *tuiSession) caseReadOf(e *editor.ScriptEditor, lost []int) caseRead {
	if t.markdown {
		return caseRead{}
	}
	return readForCase(e.Text(), t.sceneStarts(), lost)
}

func (t *tuiSession) setFilePath(p string) {
	t.currentFile = p
	if l := languageOf(p); l != "" && bundleKindOf(p) == notBundle {
		t.language = t.languageFor(t.lex(), l)
		t.languageSaid = true
		t.applyFormat()
		t.shareMeta("language", t.language) // shared: the others' too
	}
}

func (t *tuiSession) quitDoc(force bool) {
	if t.hasChanges && !force {
		t.setStatus(T("E37: No write since last change (add ! to override)"))
		return
	}
	t.quit = true
}

// cmdEnv is what the commands' rules look at, as a terminal has it: a
// screenplay or Markdown, its locks; nothing of the window's views.
func (t *tuiSession) cmdEnv() cmdEnv {
	e := cmdEnv{markdown: t.markdown, kiosk: kioskMode, pandoc: hasPandoc(), editorKeys: t.editorKeys(), renamed: t.canUndoRename(), brought: !t.carried.empty()}
	tuiCharactersEnv(&e)
	t.sessionEnv(&e)                                    // shared: the Session menu (session_tab.go)
	t.fixupEnv(&e, t.ed.Text())                         // the Fix-Up tab's (contextual.go)
	t.sourceEnv(&e)                                     // the source, its lock (tui_source.go)
	t.boardEnv(&e)                                      // the stripboard in front (tui_strips.go)
	e.zoomed = t.zoom.on && !t.markdown                 // a part open alone (tui_folds.go)
	e.tableReadOpen = t.tableRead != nil && !t.markdown // the Table Read open (tui_tableread.go)
	e.tableRead = e.tableReadOpen
	if !t.markdown {
		text := t.ed.Text()
		e.locked = sceneLockOf(text).locked
		e.pages = pageLockOf(text) != nil
	}
	if t.settings != nil {
		e.fontSize = t.settings.GetInt("font-size")
	}
	e.ribbon = t.ribbonLook() // the look chosen: F10 opens the ribbon (tui_ribbon.go)
	return e
}

func (t *tuiSession) showExWith(visual [2]int, text string) {
	t.exVisual = visual
	if visual[0] >= 0 {
		text = "'<,'>" + text
	}
	t.askEx(text)
}

func (t *tuiSession) showPromptNames(label string, names []string, done func(string)) {
	t.ask(label, "", names, done)
}

// exMoveUnits is :move, as the window's (ex_production.go).
func (t *tuiSession) exMoveUnits(arg string, from, to int, given bool) error {
	return exMoveUnitsIn(t, arg, from, to, given)
}

// shellQuote is s as a shell reads it as one word.
func shellQuote(s string) string {
	if s != "" && !strings.ContainsAny(s, " \t'\"\\$`!*?[]{}()<>|&;#~") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
