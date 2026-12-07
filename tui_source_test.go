// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sourceTwin is a copy of the script at p and its story beside it, for
// the terminal: each front end keeps its own drafts store.
func sourceTwin(t *testing.T, p string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{filepath.Base(p), "story.md"} {
		data, err := os.ReadFile(filepath.Join(filepath.Dir(p), name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, filepath.Base(p))
}

// srcRow is the source list's first row starting with words.
func srcRow(t *testing.T, ts *tuiSession, words string) int {
	t.Helper()
	for i, r := range ts.side.base.rows {
		if strings.HasPrefix(r.text, words) {
			return i
		}
	}
	t.Fatalf("no row %q in the source's list", words)
	return -1
}

// cursorsAt puts both front ends' script cursors at the start of the
// line holding words.
func cursorsAt(t *testing.T, w *MainWindow, ts *tuiSession, words string) {
	t.Helper()
	n := lineWith(t, w, words)
	w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(n))
	ts.ed.SetCursorOffset(ts.ed.Buffer().LineStart(n))
}

// sameIn checks the window and the terminal wrote the same script and
// said the same.
func sameIn(t *testing.T, what string, w *MainWindow, ts *tuiSession) {
	t.Helper()
	w.flushBundleWrites() // the window's store written (a lock says so when it is)
	if w.textEditor.Text() != ts.ed.Text() {
		t.Errorf("%s: the window wrote\n%s\nthe terminal\n%s", what, w.textEditor.Text(), ts.ed.Text())
	}
	if w.statusLabel.Text != ts.status {
		t.Errorf("%s: the window says %q, the terminal %q", what, w.statusLabel.Text, ts.status)
	}
}

// Linking from the source in both front ends: Link Selection Here with
// nothing selected, a row of a passage (part of it, word for word)
// linked with v and k, one undo taking it back; the first link locking
// the source in each one's store; New Scene from Selection of a passage
// selected over its rows (a); Show in the Source selecting the same
// stretch; Go to the Script and Source Headings as Sections alike.
func TestTUILinkFromSourceBothFrontEnds(t *testing.T) {
	const script = "Title: The Garden\n\nINT. HOUSE - NIGHT\n\nAnna at the door.\n\nEXT. GARDEN - DAY\n\nFrost on the grass.\n"
	w, p := sourceWindow(t, script, sourceStory)
	ws := w.sourcePane()
	m, ts := tuiOn(t, w.settings, sourceTwin(t, p))
	m.s.SetSize(100, 40) // a pane of some 36 columns: a passage wraps
	tuiType(m, "<Esc>side source<Enter>")
	if ts.side == nil || !ts.side.focus {
		t.Fatalf("no source pane: %q", ts.status)
	}
	// nothing selected: nothing linked, said alike
	w.linkToSource()
	tuiType(m, "k")
	sameIn(t, "nothing selected", w, ts)
	if ts.ed.Text() != script {
		t.Fatal("linked with nothing selected")
	}
	// a passage's first row: its words, linked to the house
	row := srcRow(t, ts, "She opened")
	words := ts.side.base.rows[row].text
	if strings.HasSuffix(words, "rain.") {
		t.Fatalf("the passage does not wrap: %q", words)
	}
	selectSource(t, ws, words)
	cursorsAt(t, w, ts, "Anna at the door")
	w.linkToSource()
	ts.side.base.at = row
	tuiType(m, "v")
	if !ts.side.base.marked(row) || ts.side.base.marked(row+1) {
		t.Error("the row is not the one marked selected")
	}
	tuiType(m, "k")
	sameIn(t, "a row linked", w, ts)
	if !strings.Contains(ts.ed.Text(), "[[from:") {
		t.Fatalf("not linked:\n%s", ts.ed.Text())
	}
	linked := ts.ed.Text()
	w.textEditor.Undo()
	ts.undo()
	if w.textEditor.Text() != script || ts.ed.Text() != script {
		t.Errorf("one undo: the window\n%s\nthe terminal\n%s", w.textEditor.Text(), ts.ed.Text())
	}
	w.textEditor.Redo()
	ts.redo()
	if ts.ed.Text() != linked || w.textEditor.Text() != linked {
		t.Fatal("redo")
	}
	// the first link locked the source, in each one's store
	w.flushBundleWrites()
	wl, _ := w.sourceLock()
	tl, _ := ts.sourceLock()
	if wl == nil || tl == nil || wl.Name != tl.Name {
		t.Errorf("the source's lock: the window %v, the terminal %v", wl, tl)
	}
	// a passage over its rows, from the script (the selection kept): a
	// scene for it after the garden's
	row = srcRow(t, ts, "The next morning")
	ts.side.base.at = row
	tuiType(m, "v")
	for ts.side.base.rows[ts.side.base.at+1].text != "" {
		tuiType(m, "<Down>")
	}
	tuiType(m, "<Esc>")
	if ts.side.focus || !ts.srcPicked {
		t.Fatal("the selection is not kept in the script")
	}
	selectSource(t, ws, "The next morning the garden was white with frost, and the door stood open.")
	cursorsAt(t, w, ts, "Frost on the grass")
	w.newSceneFromSource()
	if err := ts.runCommand(cmd("source.newScene"), ""); err != nil {
		t.Fatal(err)
	}
	sameIn(t, "New Scene from Selection", w, ts)
	if a, b := w.textEditor.Buffer().Selection(); true {
		if c, d := ts.ed.Buffer().Selection(); a != c || b != d {
			t.Errorf("the heading's words selected: the window %d–%d, the terminal %d–%d", a, b, c, d)
		}
	}
	// Show in the Source: the stretch the cursor's part adapts, selected
	cursorsAt(t, w, ts, "Anna at the door")
	w.showInSource()
	if err := ts.runCommand(cmd("source.show"), ""); err != nil {
		t.Fatal(err)
	}
	if ws.sel != ts.src.sel || !ts.srcPicked || !ts.side.focus {
		t.Errorf("Show in the Source: the window %v, the terminal %v", ws.sel, ts.src.sel)
	}
	if ws.where.Text == "" || w.statusLabel.Text != ts.status {
		t.Errorf("Show in the Source says %q, the terminal %q", w.statusLabel.Text, ts.status)
	}
	if !ts.side.base.marked(ts.side.base.at) {
		t.Error("the stretch is not marked")
	}
	// Go to the Script from there: the part using those words
	cursorsAt(t, w, ts, "Frost on the grass")
	w.goToScriptFromSource()
	tuiType(m, "o")
	wl2, _ := w.textEditor.Buffer().Position(w.textEditor.CursorOffset())
	tl2, _ := ts.ed.Buffer().Position(ts.ed.CursorOffset())
	if wl2 != tl2 || wl2 != lineWith(t, w, "INT. HOUSE") {
		t.Errorf("Go to the Script: the window's line %d, the terminal's %d", wl2, tl2)
	}
	// Source Headings as Sections
	w.sectionsFromSourceHere()
	if err := ts.runCommand(cmd("source.sections"), ""); err != nil {
		t.Fatal(err)
	}
	sameIn(t, "Source Headings as Sections", w, ts)
}

// The scenes' guesses in both front ends: Link Guess's Accept, Not This
// remembered, Link Up the Script… with one unchecked: the same script.
func TestTUILinkUpBothFrontEnds(t *testing.T) {
	w, p := sourceWindow(t, comboNoLinks, comboStory)
	s := w.sourcePane()
	m, ts := tuiOn(t, w.settings, sourceTwin(t, p))
	m.s.SetSize(100, 40)
	// Accept, from the keyboard
	cursorsAt(t, w, ts, "INT. LIGHTHOUSE STAIRS")
	stairs := lineWith(t, w, "INT. LIGHTHOUSE STAIRS")
	s.acceptGuess(stairs, s.guessesByLine()[stairs])
	if err := ts.runCommand(cmd("source.linkGuess"), ""); err != nil || ts.list == nil {
		t.Fatalf("no guess listed: %v %q", err, ts.status)
	}
	tuiType(m, "<Enter>") // Accept
	sameIn(t, "Accept", w, ts)
	// Not This
	cursorsAt(t, w, ts, "INT. LAMP ROOM")
	lamp := lineWith(t, w, "INT. LAMP ROOM")
	s.notThisGuess(s.guessesByLine()[lamp])
	_ = ts.runCommand(cmd("source.linkGuess"), "")
	tuiType(m, "<Down><Down><Enter>")
	sameIn(t, "Not This", w, ts)
	w.textEditor.Undo()
	ts.undo()
	sameText := w.textEditor.Text() == ts.ed.Text()
	if !sameText {
		t.Fatal("Not This undone differs")
	}
	// Link Up the Script…: the rows alike, the first unchecked
	w.linkUpScript()
	if err := ts.runCommand(cmd("source.linkUp"), ""); err != nil || ts.list == nil {
		t.Fatalf("Link Up: %v %q", err, ts.status)
	}
	if len(s.up.checks) == 0 || len(s.up.checks) != len(ts.list.rows)-2 {
		t.Fatalf("Link Up lists %d in the window, %d rows in the terminal", len(s.up.checks), len(ts.list.rows))
	}
	for k, c := range s.up.checks {
		if !strings.HasSuffix(ts.list.rows[k].text, c.Text) {
			t.Errorf("row %d: the window %q, the terminal %q", k, c.Text, ts.list.rows[k].text)
		}
	}
	s.up.checks[0].SetChecked(false)
	tuiType(m, " l")
	s.up.apply()
	sameIn(t, "Link Up", w, ts)
	w.textEditor.Undo()
	ts.undo()
	if w.textEditor.Text() != ts.ed.Text() {
		t.Error("Link Up undone differs")
	}
}

// The source's lock in both front ends: Lock Source, Unlock Source, Lock
// again; Update Source Links and What Accolade Learned said alike.
func TestTUISourceLockBothFrontEnds(t *testing.T) {
	w, p := sourceWindow(t, sourceScript, sourceStory)
	m, ts := tuiOn(t, w.settings, sourceTwin(t, p))
	m.s.SetSize(100, 40)
	run := func(id string) {
		t.Helper()
		runCmd(w, id)
		w.flushBundleWrites()
		if err := ts.runCommand(cmd(id), ""); err != nil {
			t.Fatal(err)
		}
		if w.statusLabel.Text != ts.status {
			t.Errorf("%s: the window says %q, the terminal %q", id, w.statusLabel.Text, ts.status)
		}
		wl, _ := w.sourceLock()
		tl, _ := ts.sourceLock()
		if (wl == nil) != (tl == nil) || wl != nil && wl.Name != tl.Name {
			t.Errorf("%s: the window's lock %v, the terminal's %v", id, wl, tl)
		}
	}
	run("source.lock")
	if !ts.cmdEnv().sourceLocked {
		t.Error("the terminal's commands do not see the lock")
	}
	run("source.lock")
	run("source.unlock")
	run("source.lock")
	run("source.update")
	run("source.learned")
}

// Keep Source in the Script and Save Source As… in the terminal: the
// source moved in and out as the window does it, written out as typed.
func TestTUISourceInsideBothFrontEnds(t *testing.T) {
	w, p := sourceWindow(t, sourceScript, sourceStory)
	m, ts := tuiOn(t, w.settings, sourceTwin(t, p))
	m.s.SetSize(100, 40)
	runCmd(w, "source.keepInside")
	if err := ts.runCommand(cmd("source.keepInside"), ""); err != nil {
		t.Fatal(err)
	}
	sameIn(t, "Keep Source in the Script", w, ts)
	if ts.sourceRef().Origin != sourceInside {
		t.Fatal("not inside")
	}
	out := filepath.Join(t.TempDir(), "out.md")
	if err := ts.runCommand(cmd("source.saveAs"), out); err != nil {
		t.Fatal(err)
	}
	md, _ := ts.sourceText(ts.sourceRef())
	if got, err := os.ReadFile(out); err != nil || string(got) != md {
		t.Errorf("saved as %q: %v", got, err)
	}
	runCmd(w, "source.keepInside")
	_ = ts.runCommand(cmd("source.keepInside"), "")
	sameIn(t, "out of the script", w, ts)
}
