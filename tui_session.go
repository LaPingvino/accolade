// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/LaPingvino/lexington/fountain"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/structure"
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
	ed  *editor.ScriptEditor
	vim *vim
	// status is the status line's message, said once
	status string
	// quit: the terminal is to close
	quit bool
	// clip is the clipboard: the terminal's own (Cut, Copy, Paste)
	clip string
	// what is open over the text: the bottom line (ex, a prompt, the
	// search), the menu (F10), a list (scenes, notes, versions …)
	line *tuiLine
	menu *tuiMenu
	list *tuiList
	// exVisual are the lines visual mode gave the ex line, -1 none
	exVisual [2]int
	// search is the last search, for Find Next and n
	search struct {
		pattern string
		back    bool
	}
	// diffs are the differences from a version F8 steps through too
	// (Compare's Step Through), nil none
	diffs *tuiDiffs
	// stepped is the item F8 went to last, and where it left the cursor
	stepped *steppedAt
}

// tuiDiffs are the differences from a version, as stops.
type tuiDiffs struct {
	label, theirs string
	stops         []openItem
	text          string // the text they were computed for
}

// newTUISession is a session in a terminal, with the file at path open
// ("" a new screenplay).
func newTUISession(settings *Settings, path string) (*tuiSession, error) {
	t := &tuiSession{docFile: docFile{settings: settings}, exVisual: [2]int{-1, -1}}
	e := editor.NewHeadless("", 80)
	e.Syntax = true
	t.ed = e
	e.OnEnter = func() bool { return enterLine(t, e) }
	e.OnTab = func() bool { return flowTab(t) }
	t.vim = attachKeys(t, e, true)
	// the outline's jumps (gj gk); folding and Open Alone are the window's
	t.vim.org = func(c string) bool {
		switch c {
		case "gj", "gk":
			if err := t.headingStep(map[string]int{"gj": 1, "gk": -1}[c]); err != nil {
				t.setStatus(err.Error())
			}
			return true
		}
		return false
	}
	t.vim.fold = func(rune) {
		t.setStatus(tuiWayOut(cmd("view.foldHere"), t.cmdEnv(), t.currentFile))
	}
	e.OnChanged = func(string) { t.hasChanges = true }
	e.OnCursorChanged = func() { flowCursorMoved(t) }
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

// open opens the file at path in the session, as the window does a
// script or a Markdown document; what it imports (Final Draft, a PDF,
// another app's file, an outline) is the window's.
func (t *tuiSession) open(path string) error {
	if _, ok := otherFormat(path); ok || isOutlineFile(path) || strings.EqualFold(filepath.Ext(path), ".fdx") || strings.EqualFold(filepath.Ext(path), ".pdf") || isFDRFile(path) {
		return errors.New(T("%s is imported in Accolade's window (File > Open…); or as Fountain with: %s",
			filepath.Base(path), "lexington -i "+shellQuote(path)+" -o "+shellQuote(strings.TrimSuffix(path, filepath.Ext(path))+".fountain")))
	}
	r, err := t.readScript(path)
	if err != nil {
		return err
	}
	t.currentFile = r.path
	t.plainBundle = r.plain
	t.bundle = r.bundle
	t.carried, t.ownFormat = r.carried, r.ownFormat
	t.openTitleChoice(r.path, r.bundle)
	t.openDualNames(r.path, r.bundle)
	t.format = r.format
	t.markdown = r.markdown
	t.noFountainCopy, t.everySectionBeat = r.noFountainCopy, r.everySectionBeat
	t.language = t.languageFor(t.lex(), r.lang)
	t.languageSaid = r.lang != ""
	t.diffs, t.stepped = nil, nil
	t.applyFormat()
	if r.before != "" { // another app changed text.fountain: kept as a version first (as the window does)
		if _, err := t.addVersion(T("Before the change to text.fountain made in another app"), r.before); err != nil {
			t.setStatus(err.Error())
		}
	}
	t.ed.SetText(r.text)
	t.ed.SetCursorOffset(0)
	t.hasChanges = r.before != ""
	t.keepRecent(r.path)
	t.vim.reset(t.editorKeys() != "standard")
	switch {
	case r.before != "":
		t.setStatus(T("text.fountain was changed in another app: that change is the script now; the script before it is kept as a draft (Collaboration > Compare… shows the change)"))
	default:
		t.setStatus(T("Opened %s", filepath.Base(r.path)))
	}
	return nil
}

// newDoc starts a new document in the session: a screenplay (the
// sample one, or empty) or a Markdown document.
func (t *tuiSession) newDoc(markdown bool, text string) {
	t.docFile = docFile{settings: t.settings, exState: t.exState} // the ex line's history stays
	t.markdown = markdown
	t.language = t.languageFor(t.lex(), "")
	t.diffs, t.stepped = nil, nil
	t.applyFormat()
	t.ed.SetText(text)
	t.ed.SetCursorOffset(0)
	t.hasChanges = false
	t.vim.reset(t.editorKeys() != "standard")
}

// SaveFile writes the document to its file: a plain file, or its bundle
// (an .accolade with its versions), as the window writes them.
func (t *tuiSession) SaveFile() error {
	path := t.currentFile
	if path == "" {
		return errors.New(T("No file name yet: :w name.fountain (or name.accolade) saves it"))
	}
	data, native, utf8Instead := t.encodeFor(path, t.ed.Text())
	if t.writesBundle(path) {
		var extra []bundleFile
		if t.bundle == nil { // a plain script made a bundle: its versions carried in
			var err error
			if extra, err = t.extrasHome().all(); err != nil {
				return fmt.Errorf(T("could not read the drafts to carry in: %v"), err)
			}
		}
		s := t.bundleSaveOf(path, data, native)
		s.extra = extra
		nb, err := saveBundleText(t.bundle, path, s)
		if err != nil {
			return fmt.Errorf(T("failed to write file: %v"), err)
		}
		t.bundle, t.plainBundle = nb, ""
	} else {
		if t.bundle != nil { // its versions would have to go somewhere: the window asks where
			return errors.New(T("%s is in Accolade's window: %s", T("Saving a bundle as a plain file"), T("File")+" > "+T("Save As…")))
		}
		if err := writeFileAtomic(path, data); err != nil {
			return fmt.Errorf(T("failed to write file: %v"), err)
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
	t.keepRecent(path)
	return nil
}

// addVersion keeps text as a version named name (Save Version…): in the
// bundle, else in the script's kept copy or its folder beside it, as
// the window keeps them (drafts.go).
func (t *tuiSession) addVersion(name, text string) (savedDraft, error) {
	like := savedDraft{Name: name, Kind: kindDraft}
	data, ext, now := []byte(text), draftExt(t.markdown), time.Now()
	if t.bundle != nil {
		d, files, ok, err := newDraftAs(t.bundle, like, data, ext, nil, now, false)
		if err != nil || !ok {
			return d, err
		}
		nb, err := saveBundleFiles(t.bundle, files, false)
		if err != nil {
			return d, err
		}
		t.bundle = nb
		return d, nil
	}
	if t.currentFile == "" {
		return savedDraft{}, errors.New(T("Save the script first (:w name.fountain): its versions are kept beside it"))
	}
	home := t.extrasHome()
	if home.kind == extrasNone {
		dir, err := newKeptExtras(t.currentFile)
		if err != nil {
			return savedDraft{}, err
		}
		t.rememberExtras(t.currentFile, string(dir))
		home = extrasHome{kind: extrasKept, dir: dir}
	}
	d, files, ok, err := newDraftAs(home, like, data, ext, nil, now, false)
	if err == nil && ok {
		err = home.dir.write(files)
	}
	return d, err
}

// versions are the script's versions, newest first.
func (t *tuiSession) versions() ([]savedDraft, error) {
	h, err := readHistory(t.extrasHome())
	if err != nil || h == nil {
		return nil, err
	}
	ds := h.ordered()
	out := make([]savedDraft, 0, len(ds))
	for i := len(ds) - 1; i >= 0; i-- {
		out = append(out, ds[i])
	}
	return out, nil
}

// versionText is a version's text.
func (t *tuiSession) versionText(d savedDraft) (string, error) {
	data, err := t.extrasHome().readExtra(d.Text)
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
func (t *tuiSession) sceneStarts() []string              { return t.lex().starts(t.language) }
func (t *tuiSession) dialect() *fountain.Dialect {
	return fountain.NewDialect(t.lex().Language(t.language))
}
func (t *tuiSession) everySection() bool    { return t.everySectionBeat }
func (t *tuiSession) filePath() string      { return t.currentFile }
func (t *tuiSession) flowState() *keyFlow   { return &t.flow }
func (t *tuiSession) exLineState() *exState { return &t.exState }
func (t *tuiSession) mainVim() *vim         { return t.vim }
func (t *tuiSession) scriptVim() *vim       { return t.vim }
func (t *tuiSession) doc() *docFile         { return &t.docFile }
func (t *tuiSession) undo()                 { t.ed.Undo() }
func (t *tuiSession) redo()                 { t.ed.Redo() }
func (t *tuiSession) updateCurrentElement() {}
func (t *tuiSession) showFind()             { t.askSearch(false) }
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
	}
}

func (t *tuiSession) quitDoc(force bool) {
	if t.hasChanges && !force {
		t.setStatus(T("E37: No write since last change (add ! to override)"))
		return
	}
	t.quit = true
}

func (t *tuiSession) structTree(text string) (*structure.Tree, structure.Reader) {
	read := structReaderOf(t.sceneStarts(), t.markdown, t.dialect())
	return structure.Parse(read(structure.Lines(text))), read
}

// cmdEnv is what the commands' rules look at, as a terminal has it: a
// screenplay or Markdown, its locks; nothing of the window's views.
func (t *tuiSession) cmdEnv() cmdEnv {
	e := cmdEnv{markdown: t.markdown, pandoc: hasPandoc(), editorKeys: t.editorKeys()}
	if !t.markdown {
		text := t.ed.Text()
		e.locked = sceneLockOf(text).locked
		e.pages = pageLockOf(text) != nil
	}
	if t.settings != nil {
		e.fontSize = t.settings.GetInt("font-size")
	}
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

// exMoveUnits: the structural moves carry the script's breakdown,
// schedule and numbers with them: the window's.
func (t *tuiSession) exMoveUnits(string, int, int, bool) error {
	return errors.New(T("%s is in Accolade's window: %s", ":move X..Y after Z", T("View")+" > "+T("Structure")))
}

// shellQuote is s as a shell reads it as one word.
func shellQuote(s string) string {
	if s != "" && !strings.ContainsAny(s, " \t'\"\\$`!*?[]{}()<>|&;#~") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
