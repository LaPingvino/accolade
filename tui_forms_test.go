// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// foundIn are d's tags as found in text, as found(w) gives a window's.
func foundIn(d *docFile, text string) []string {
	_, bt, ps := d.breakdownFound(text)
	var out []string
	for _, p := range ps {
		if p.lost {
			out = append(out, p.element.Name+"@lost")
			continue
		}
		line, col := bt.lineCol(p.start)
		out = append(out, p.element.Name+"@"+string(bt.runes[p.start:p.end])+"@"+itoa(line)+":"+itoa(col))
	}
	return out
}

// tuiOn is a terminal session on the file at path with the settings
// given (a window's: where its extras are kept), in a test terminal.
func tuiOn(t *testing.T, settings *Settings, path string) (*tuiTerm, *tuiSession) {
	t.Helper()
	settings.SetString("editor-keys", "standard")
	ts, err := newTUISession(settings, path)
	if err != nil {
		t.Fatal(err)
	}
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(100, 40)
	t.Cleanup(s.Fini)
	m := newTUITerm(s, ts)
	m.draw()
	return m, ts
}

// Rename Everywhere in the window and in the terminal: the same text, the
// breakdown's tags following alike, Undo taking both back.
func TestCharacterRenameBothFrontEnds(t *testing.T) {
	w, path := scriptWindow(t, charsScript)
	tagNow(t, w, "BEN", 0, "Cast")
	tagNow(t, w, "the window", 0, "Props")
	before, text := found(w), w.textEditor.Text()
	// the window: its dialog, the name typed, Rename
	w.showPane("characters", false)
	w.charactersPane().askRename("BEN")
	if w.asked == nil || w.asked.entries[0] == nil || w.asked.entries[0].Text != "BEN" {
		t.Fatalf("the window's dialog: %+v", w.asked)
	}
	w.asked.entries[0].SetText("Hale")
	w.asked.ok()
	wantText, wantTags := w.textEditor.Text(), found(w)
	if !strings.Contains(wantText, "HALE (O.S.)") || strings.Join(wantTags, " ") == strings.Join(before, " ") {
		t.Fatalf("the window did not rename:\n%s\n%q", wantText, wantTags)
	}
	w.undo()
	if w.textEditor.Text() != text || strings.Join(found(w), " ") != strings.Join(before, " ") {
		t.Fatal("the window's Undo")
	}

	// the terminal, on the same file: the cursor on a cue of BEN's, the
	// command from the palette's ex line, the form typed in
	m, ts := tuiOn(t, w.settings, path)
	if got := foundIn(&ts.docFile, ts.ed.Text()); strings.Join(got, " ") != strings.Join(before, " ") {
		t.Fatalf("the terminal finds %q, the window %q", got, before)
	}
	ts.ed.SetCursorOffset(strings.Index(ts.ed.Text(), "BEN (O.S.)"))
	tuiType(m, "<Esc>rename-character<Enter>")
	if ts.list == nil || ts.list.title != "Rename BEN" {
		t.Fatalf("no form: %+v (%s)", ts.list, ts.status)
	}
	tuiType(m, "<Enter><C-u>Hale<Enter><C-s>")
	if got := ts.ed.Text(); got != wantText {
		t.Errorf("the terminal's text:\n%s\nthe window's:\n%s", got, wantText)
	}
	if got := foundIn(&ts.docFile, ts.ed.Text()); strings.Join(got, " ") != strings.Join(wantTags, " ") {
		t.Errorf("the terminal's tags %q, the window's %q", got, wantTags)
	}
	if !strings.Contains(ts.status, "renamed") {
		t.Errorf("status %q", ts.status)
	}
	ts.undo()
	if ts.ed.Text() != text {
		t.Fatal("the terminal's Undo left the text renamed")
	}
	if got := foundIn(&ts.docFile, ts.ed.Text()); strings.Join(got, " ") != strings.Join(before, " ") {
		t.Errorf("after Undo the terminal's tags %q, want %q", got, before)
	}
	ts.redo()
	if got := foundIn(&ts.docFile, ts.ed.Text()); ts.ed.Text() != wantText || strings.Join(got, " ") != strings.Join(wantTags, " ") {
		t.Errorf("after Redo %q", got)
	}
}

// The characters in the terminal: the list, a character's commands, the
// one asked for when the cursor is on no cue; Merge, Alias and Not a
// Character as the window's pane does them.
func TestTUICharacters(t *testing.T) {
	m, s := newTestTUI(t, charsScript, "standard", 100, 40)
	ts := m.t
	if !cmd("chars.rename").inTUI() || !cmd("view.characters").inTUI() {
		t.Fatal("the character commands are the window's")
	}
	tuiType(m, "<Esc>characters<Enter>")
	if !onScreen(s, "BEN · ") || !onScreen(s, "ANNA · ") {
		t.Fatalf("no characters:\n%s", strings.Join(screenText(s), "\n"))
	}
	// BEN's commands: Next Cue
	for ts.list != nil && !strings.HasPrefix(ts.list.rows[ts.list.at].text, "BEN") {
		tuiType(m, "<Down>")
	}
	tuiType(m, "<Enter>")
	if !onScreen(s, "Rename Everywhere") || !onScreen(s, "Next Cue") {
		t.Fatalf("BEN's commands:\n%s", strings.Join(screenText(s), "\n"))
	}
	for !strings.HasPrefix(ts.list.rows[ts.list.at].text, "Next Cue") {
		tuiType(m, "<Down>")
	}
	tuiType(m, "<Enter>")
	a, b := ts.ed.Buffer().Selection()
	if got := string([]rune(ts.ed.Text())[min(a, b):max(a, b)]); got != "BEN" || !strings.Contains(ts.status, "BEN: cue 1 of 2") {
		t.Errorf("next cue: %q, %q", got, ts.status)
	}
	// the cursor on no cue: the character asked for, narrowed by typing
	ts.ed.SetCursorOffset(0)
	tuiType(m, "<Esc>merge-character<Enter>")
	if ts.list == nil || !onScreen(s, "Which character?") {
		t.Fatalf("not asked which:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "mcc<Enter>")
	if !onScreen(s, "Merge McCLANE Into") {
		t.Fatalf("no merge form:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Enter>ben<Enter><C-s>")
	if got := ts.ed.Text(); strings.Contains(got, "McCLANE") || !strings.Contains(got, "BEN\nYippee") {
		t.Errorf("merged:\n%s", got)
	}
	// an alias and not a character, by name
	if err := ts.runCommand(cmd("chars.alias"), "BEN"); err != nil {
		t.Fatal(err)
	}
	tuiType(m, "<Enter>Benjamin<Enter><C-s>")
	if !strings.Contains(ts.ed.Text(), "BEN = Benjamin") {
		t.Errorf("alias: %q", ts.ed.Text())
	}
	if err := ts.runCommand(cmd("chars.not"), "ANNA"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ts.ed.Text(), "not characters: Monday, ANNA") || !strings.Contains(ts.status, "not a character now") {
		t.Errorf("not a character: %q", ts.status)
	}
	// a rename into a name taken: said, nothing done
	before := ts.ed.Text()
	ts.ed.SetCursorOffset(strings.Index(before, "BEN (O.S.)"))
	tuiType(m, "<Esc>rename-character<Enter><Enter><C-u>ANNA<Enter><C-s>")
	if ts.ed.Text() != before || !strings.Contains(ts.status, "a character already") {
		t.Errorf("renamed into ANNA: %q", ts.status)
	}
}
