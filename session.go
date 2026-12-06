// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"github.com/LaPingvino/lexington/fountain"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/structure"
)

// session is a document being written in, whatever shows it: Accolade's
// window (MainWindow) or a terminal (accolade --tui, tui_session.go).
// vim's and helix's keys (vim.go), the Final Draft flow (keyflow.go)
// and the ex line (ex.go, ex_run.go) work on a session, so both front
// ends type, move and give commands the same way.
//
// The text, its cursor, selections and undo (MarkStep, steps) are the
// editor's buffer; the rest is what the methods say.
type session interface {
	// scriptEditor holds the script's text; writeEditor is what the
	// writer's commands act on (the script, or a document in front of it
	// in the window)
	scriptEditor() *editor.ScriptEditor
	writeEditor() *editor.ScriptEditor
	// setStatus says something on the status line
	setStatus(text string)
	// prefs are the preferences (settings.json): the editor keys,
	// auto-indent, closing brackets…; nil for none
	prefs() *Settings
	// editorKeys is "standard", "vim" or "helix"
	editorKeys() string
	// isMarkdown: a Markdown document, not a screenplay
	isMarkdown() bool
	// the script's language: what its scene headings start with, its
	// elements' rules
	sceneStarts() []string
	dialect() *fountain.Dialect
	// everySection: Every Section Is a Beat (the bundle's choice)
	everySection() bool
	// filePath is the file the document is saved to ("" none yet);
	// setFilePath names another (:w name); SaveFile writes it, with its
	// bundle and history as the file keeps them
	filePath() string
	setFilePath(p string)
	SaveFile() error
	// quitDoc closes the document (:q), without asking with force
	quitDoc(force bool)
	// cmdEnv is what the commands' rules look at
	cmdEnv() cmdEnv
	undo()
	redo()
	// the keys' state: the flow's, the ex line's, the main editor's vim
	flowState() *keyFlow
	exLineState() *exState
	mainVim() *vim
	scriptVim() *vim
	// the lines asked for: the ex line (with the lines given and text
	// typed), a prompt completing names, the search
	showExWith(visual [2]int, text string)
	showPromptNames(label string, names []string, done func(string))
	showFind()
	// structTree is the text read as its units, the language's way
	structTree(text string) (*structure.Tree, structure.Reader)
	// caseReadOf reads e's text for a case change (case.go)
	caseReadOf(e *editor.ScriptEditor, lost []int) caseRead
	// runExCommand runs a command of the ex line that is not a line
	// command (ex_table.go); exMoveUnits a structural move (:move scene)
	runExCommand(name, arg string) error
	exMoveUnits(arg string, from, to int, given bool) error
	// doc is the document's file and keys' state (doc_file.go)
	doc() *docFile
	// updateCurrentElement shows the cursor's element (the window's
	// header bar; a terminal's status line asks itself)
	updateCurrentElement()
}

// MainWindow is a session: these are the methods it did not have under
// these names. Each takes a nil window (an editor made without one, in
// the tests).

func (w *MainWindow) scriptEditor() *editor.ScriptEditor {
	if w == nil {
		return nil
	}
	return w.textEditor
}

func (w *MainWindow) prefs() *Settings {
	if w == nil {
		return nil
	}
	return w.settings
}

func (w *MainWindow) isMarkdown() bool { return w != nil && w.markdown }

func (w *MainWindow) everySection() bool { return w != nil && w.everySectionBeat }

func (w *MainWindow) filePath() string { return w.currentFile }

func (w *MainWindow) setFilePath(p string) {
	w.currentFile = p
	if l := languageOf(p); l != "" && bundleKindOf(p) == notBundle {
		w.setLanguage(l) // a bundle's is its own
	}
}

func (w *MainWindow) quitDoc(force bool) {
	if force {
		w.hasChanges = false // :q! closes without asking
	}
	w.flushBundleWrites() // the write just asked for, before the window goes
	w.fyneWindow.Close()
}

func (w *MainWindow) flowState() *keyFlow   { return &w.flow }
func (w *MainWindow) exLineState() *exState { return &w.exState }

// isNilSession reports whether s is none: nil, or a nil window.
func isNilSession(s session) bool {
	if s == nil {
		return true
	}
	w, ok := s.(*MainWindow)
	return ok && w == nil
}

// autoIndent reports whether auto-indent is on (Preferences > Look &
// Keys > Editor keys): the flow, Enter's formatting.
func autoIndent(s session) bool {
	p := s.prefs()
	return p == nil || p.GetBoolean("auto-indent")
}

// doc is the document's file and keys' state (doc_file.go).
func (w *MainWindow) doc() *docFile { return &w.docFile }

// scriptVim is the script's editor's vim state.
func (w *MainWindow) scriptVim() *vim { return w.vim }
