// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
)

// zoomScript has a title page, two acts, a sequence, beats and speeches.
const zoomScript = `Title: Zoom Test
Author: Joop

# Act One

= the setup

INT. BARN - DAY

Rain on the roof.

ANNA
(quietly)
It never stops.

Anna looks up.

BOB
Not here.

## Sequence Two

= the sky

The sky turns.

= the storm comes

Thunder.

EXT. FIELD - DAY

Wind.

ANNA
Come on.

# Act Two

INT. HOUSE - NIGHT

Dark.

CAROL
Who is there?
`

// zoomWindow is a window with zoomScript, the cursor at its start.
func zoomWindow(t *testing.T) *MainWindow {
	t.Helper()
	w, _ := newDialogTestWindow(t)
	w.textEditor.SetText(zoomScript)
	w.textEditor.SetCursorOffset(0)
	return w
}

// shownText are the editor's rows as drawn, one string.
func shownText(w *MainWindow) string { return strings.Join(shownRows(w), "\n") }

// cursorLine is the script's cursor's line's text.
func zoomCursorText(w *MainWindow) string {
	b := w.textEditor.Buffer()
	l, _ := b.Position(b.Cursor())
	return b.Line(l)
}

// putCursor puts the script's cursor at the start of the line holding s.
func putCursor(t *testing.T, w *MainWindow, s string) {
	t.Helper()
	w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(lineWith(t, w, s)))
}

func zoomShows(t *testing.T, w *MainWindow, yes []string, no []string) {
	t.Helper()
	got := shownText(w)
	for _, s := range yes {
		if !strings.Contains(got, s) {
			t.Errorf("%q not shown:\n%s", s, got)
		}
	}
	for _, s := range no {
		if strings.Contains(got, s) {
			t.Errorf("%q shown:\n%s", s, got)
		}
	}
}

// Open Alone shows the cursor's part alone; the text is the whole script;
// Zoom Out goes up a level at a time to the whole script.
func TestZoomOpenAloneLevels(t *testing.T) {
	w := zoomWindow(t)
	putCursor(t, w, "Rain on the roof.")
	w.openAloneHere()
	zoomShows(t, w, []string{"INT. BARN", "Rain on the roof", "Not here."}, []string{"Title:", "# Act One", "EXT. FIELD", "Dark."})
	if w.textEditor.Text() != zoomScript {
		t.Fatal("the text changed")
	}
	if got := w.zoomBarOf().shown; got != "Script\x00Act One\x00Scene 1" {
		t.Errorf("crumbs %q", got)
	}
	if !w.zoomBarOf().box.Visible() {
		t.Error("no breadcrumb")
	}
	w.zoomIn() // the dialogue level
	zoomShows(t, w, []string{"INT. BARN", "ANNA", "(quietly)", "It never stops.", "BOB", "Not here."}, []string{"Rain on the roof", "Anna looks up"})
	if got := w.zoomBarOf().shown; got != "Script\x00Act One\x00Scene 1\x00Dialogue" {
		t.Errorf("crumbs %q", got)
	}
	w.zoomOut()
	zoomShows(t, w, []string{"Rain on the roof"}, []string{"EXT. FIELD"})
	w.zoomOut() // Act One, with its sequence
	zoomShows(t, w, []string{"# Act One", "INT. BARN", "## Sequence Two", "EXT. FIELD"}, []string{"Title:", "# Act Two", "Dark."})
	w.zoomOut()
	if w.zoom.on {
		t.Fatal("still zoomed after zooming out of the outermost part")
	}
	zoomShows(t, w, []string{"Title:", "Dark."}, nil)
	if w.zoomBarOf().box.Visible() {
		t.Error("the breadcrumb stays")
	}
}

// Zoom In from the whole script goes a level at a time toward the cursor.
func TestZoomInFractal(t *testing.T) {
	w := zoomWindow(t)
	putCursor(t, w, "Wind.")
	want := []string{"Script\x00Act One", "Script\x00Act One\x00Sequence Two", "Script\x00Act One\x00Sequence Two\x00Scene 2",
		"Script\x00Act One\x00Sequence Two\x00Scene 2\x00Dialogue"}
	for i, crumbs := range want {
		w.zoomIn()
		shownText(w)
		if got := w.zoomBarOf().shown; got != crumbs {
			t.Fatalf("zoom in %d: %q", i+1, got)
		}
	}
	if l := zoomCursorText(w); l != "EXT. FIELD - DAY" { // the heading: Wind. is action, out of sight
		t.Errorf("the cursor on %q", zoomCursorText(w))
	}
}

// Paging goes scene to scene, stops at the ends; at the dialogue level
// speech to speech, across scenes.
func TestZoomPaging(t *testing.T) {
	w := zoomWindow(t)
	putCursor(t, w, "INT. BARN")
	w.openAloneHere()
	w.zoomPage(-1)
	if !strings.Contains(w.statusText(), "No scene before") {
		t.Errorf("status %q", w.statusText())
	}
	w.zoomPage(1)
	zoomShows(t, w, []string{"EXT. FIELD", "Wind."}, []string{"INT. BARN", "Rain"})
	w.zoomPage(1)
	zoomShows(t, w, []string{"INT. HOUSE", "Dark."}, []string{"EXT. FIELD"})
	w.zoomPage(1)
	if !strings.Contains(w.statusText(), "No scene after") {
		t.Errorf("status %q", w.statusText())
	}
	zoomShows(t, w, []string{"INT. HOUSE"}, nil)

	putCursor(t, w, "INT. HOUSE")
	w.zoomDialogue()
	var cues []string
	for range 6 {
		w.zoomPage(-1)
		cues = append(cues, zoomCursorText(w))
	}
	if want := []string{"ANNA", "BOB", "ANNA", "ANNA", "ANNA", "ANNA"}; !slices.Equal(cues, want) {
		t.Errorf("speeches back: %q", cues)
	}
	zoomShows(t, w, []string{"INT. BARN", "ANNA"}, []string{"Rain on the roof", "EXT. FIELD"})
	w.zoomPage(1)
	if zoomCursorText(w) != "BOB" {
		t.Errorf("next speech %q", zoomCursorText(w))
	}
}

// Sections page at their level; a beat opens with what is under it.
func TestZoomSectionsAndBeats(t *testing.T) {
	w := zoomWindow(t)
	putCursor(t, w, "# Act One")
	w.openAloneHere()
	zoomShows(t, w, []string{"# Act One", "## Sequence Two"}, []string{"# Act Two"})
	w.zoomPage(1)
	zoomShows(t, w, []string{"# Act Two", "Dark."}, []string{"# Act One", "Sequence Two"})
	w.openAloneAt(lineWith(t, w, "= the storm comes"))
	zoomShows(t, w, []string{"= the storm comes", "Thunder."}, []string{"EXT. FIELD", "## Sequence Two", "The sky turns."})
	if got := w.zoomBarOf().shown; !strings.HasSuffix(got, "\x00= the storm comes") {
		t.Errorf("crumbs %q", got)
	}
}

// Edits while zoomed are edits of the whole script, undone over all of
// it; a heading retyped keeps its part open; an undo outside the part
// takes the zoom there.
func TestZoomEditsAndUndo(t *testing.T) {
	w := zoomWindow(t)
	e := w.textEditor
	putCursor(t, w, "Dark.")
	e.TypedRune('X') // an edit in Act Two's scene, before zooming
	putCursor(t, w, "Wind.")
	w.openAloneHere()
	e.SetCursorOffset(e.Buffer().LineEnd(lineWith(t, w, "Wind.")))
	for _, r := range " Hard." {
		e.TypedRune(r)
	}
	// the heading retyped: the part stays open
	at := e.Buffer().LineStart(lineWith(t, w, "EXT. FIELD"))
	e.Select(at, at+len("EXT. FIELD"))
	for _, r := range "EXT. MEADOW" {
		e.TypedRune(r)
	}
	zoomShows(t, w, []string{"EXT. MEADOW", "Wind. Hard."}, []string{"INT. BARN", "Dark."})
	if !strings.Contains(e.Text(), "EXT. MEADOW - DAY\n\nWind. Hard.") {
		t.Fatalf("the edits: %q", e.Text())
	}
	// lines added above the part: still the same part
	e.SetCursorOffset(e.Buffer().LineStart(lineWith(t, w, "EXT. MEADOW")))
	e.Key(fyne.KeyReturn, false)
	zoomShows(t, w, []string{"EXT. MEADOW", "Wind. Hard."}, []string{"INT. BARN"})
	for strings.Contains(e.Text(), "XDark.") {
		e.Undo()
	}
	if strings.Contains(e.Text(), "MEADOW") || strings.Contains(e.Text(), "Hard.") {
		t.Errorf("undo did not take back the zoomed edits first: %q", e.Text())
	}
	if !w.zoom.on {
		t.Fatal("the zoom went off")
	}
	zoomShows(t, w, []string{"INT. HOUSE", "Dark."}, []string{"EXT. FIELD"}) // the zoom went to the undone edit
	if e.Text() != zoomScript {
		t.Errorf("not the script again: %q", e.Text())
	}
}

// Find reaches a match outside the part (the zoom goes along); Select
// All selects the part; Backspace at its start joins nothing hidden.
func TestZoomSearchSelectJoin(t *testing.T) {
	w := zoomWindow(t)
	e := w.textEditor
	putCursor(t, w, "Rain on the roof.")
	w.openAloneHere()
	search(w, "Who is there")
	w.searchBar.findNext()
	if !strings.Contains(e.SelectedText(), "Who is there") {
		t.Fatalf("found %q", e.SelectedText())
	}
	zoomShows(t, w, []string{"INT. HOUSE", "Who is there"}, []string{"INT. BARN"})
	w.searchBar.Hide()
	e.TypedShortcut(&fyne.ShortcutSelectAll{})
	if got := e.SelectedText(); !strings.HasPrefix(got, "INT. HOUSE") || strings.Contains(got, "BARN") {
		t.Errorf("Select All: %q", got)
	}
	putCursor(t, w, "INT. HOUSE")
	before := e.Text()
	e.Key(fyne.KeyBackspace, false)
	if e.Text() != before {
		t.Error("Backspace joined the heading to the hidden line before it")
	}
	// Ctrl+End and Up at the top stay in the part
	e.Key(fyne.KeyUp, false)
	if !strings.HasPrefix(zoomCursorText(w), "INT. HOUSE") {
		t.Errorf("Up at the top: %q", zoomCursorText(w))
	}
}

// What reads the whole script reads it whole while zoomed: the page
// count and statistics, the completions, the saved text.
func TestZoomWholeScriptStays(t *testing.T) {
	w := zoomWindow(t)
	e := w.textEditor
	putCursor(t, w, "INT. HOUSE")
	w.updateStatusBar()
	stats := w.statsLabel.Text
	w.zoomDialogue()
	w.updateStatusBar()
	if w.statsLabel.Text != stats {
		t.Errorf("statistics %q, unzoomed %q", w.statsLabel.Text, stats)
	}
	w.zoomOut()
	e.SetCursorOffset(e.Buffer().LineEnd(lineWith(t, w, "Dark.")))
	e.Key(fyne.KeyReturn, false)
	e.Key(fyne.KeyReturn, false)
	e.TypedRune('B')
	e.Key(fyne.KeyTab, false)
	if !strings.HasPrefix(zoomCursorText(w), "BOB") { // BOB speaks only out of sight
		t.Errorf("B and Tab: %q", zoomCursorText(w))
	}
}

// Hide Title Page hides it, is kept per script, and Go To shows the
// whole script again.
func TestHideTitlePage(t *testing.T) {
	w := zoomWindow(t)
	w.toggleTitleHidden()
	zoomShows(t, w, []string{"# Act One"}, []string{"Title:", "Author:"})
	if !w.titleHidden() {
		t.Fatal("not hidden")
	}
	w.textEditor.SetCursorOffset(0) // Ctrl+Home: the first line shown
	shownText(w)
	if zoomCursorText(w) == "Title: Zoom Test" {
		t.Errorf("the cursor stays in the hidden title page")
	}
	w.toggleTitleHidden()
	zoomShows(t, w, []string{"Title:"}, nil)

	putCursor(t, w, "Wind.")
	w.openAloneHere()
	w.goToFull(lineWith(t, w, "Dark."))
	if w.zoom.on {
		t.Error("Go To left the zoom on")
	}
	zoomShows(t, w, []string{"INT. BARN", "Dark."}, nil)
}

// A scene heading typed at the end of a scene open alone starts a new
// scene, written as typed; the zoom goes along to it.
func TestZoomNewHeadingTyped(t *testing.T) {
	w := zoomWindow(t)
	e := w.textEditor
	putCursor(t, w, "Rain on the roof.")
	w.openAloneHere()
	at := e.Buffer().LineEnd(lineWith(t, w, "Not here."))
	e.Replace(at, at, "\n\n")
	e.SetCursorOffset(at + 2)
	for _, r := range "INT. NEW PLACE - DAY" {
		e.TypedRune(r)
	}
	if !strings.Contains(e.Text(), "Not here.\n\nINT. NEW PLACE - DAY\n") {
		t.Fatalf("typed: %q", e.Text())
	}
	if zoomCursorText(w) != "INT. NEW PLACE - DAY" {
		t.Errorf("the cursor on %q", zoomCursorText(w))
	}
	zoomShows(t, w, []string{"INT. NEW PLACE - DAY"}, []string{"EXT. FIELD"})
}

// A match found from the part's last line, in the next part: the zoom
// goes there with the match selected, and typing replaces the match only.
func TestZoomFindFromTheEdge(t *testing.T) {
	w := zoomWindow(t)
	e := w.textEditor
	putCursor(t, w, "Rain on the roof.")
	w.openAloneHere()
	e.SetCursorOffset(e.Buffer().LineEnd(lineWith(t, w, "Not here.")))
	search(w, "Wind")
	w.searchBar.findNext()
	if e.SelectedText() != "Wind" {
		t.Fatalf("found %q", e.SelectedText())
	}
	zoomShows(t, w, []string{"EXT. FIELD", "Wind."}, []string{"INT. BARN"})
	w.searchBar.Hide()
	e.TypedRune('G')
	if !strings.Contains(e.Text(), "\nG.\n") || !strings.Contains(e.Text(), "BOB\nNot here.\n\n## Sequence Two") {
		t.Errorf("typing over the match: %q", e.Text())
	}
	// at the dialogue level, a match in the action shows the scene whole
	putCursor(t, w, "INT. BARN")
	w.zoomDialogue()
	search(w, "Anna looks up")
	w.searchBar.findNext()
	if w.zoom.dialogue {
		t.Error("still at the dialogue level, the match in the action")
	}
	zoomShows(t, w, []string{"Anna looks up."}, nil)
}

// An undo on the script's last line, out of sight, shows it; a scene
// moved while open alone stays open, and so after Undo.
func TestZoomUndoLastLineAndMoves(t *testing.T) {
	w := zoomWindow(t)
	e := w.textEditor
	e.SetCursorOffset(e.Buffer().LineEnd(lineWith(t, w, "Who is there?")))
	e.TypedRune('!')
	putCursor(t, w, "Rain on the roof.")
	w.openAloneHere()
	e.Undo()
	zoomShows(t, w, []string{"INT. HOUSE", "Who is there?"}, []string{"INT. BARN"})

	w.zoomShowAll()
	e.SetText("INT. ALPHA - DAY\n\nOne.\n\nINT. BETA - DAY\n\nTwo.\n\nINT. GAMMA - DAY\n\nThree.\n")
	putCursor(t, w, "INT. BETA")
	w.openAloneHere()
	w.fyneWindow.Canvas().Focus(e)
	typeShortcut(w, cmd("structure.up").keys[0]) // Alt+Up: Beta before Alpha, the cursor with it
	if !strings.HasPrefix(e.Text(), "INT. BETA") {
		t.Fatalf("not moved (%q): %q", w.statusText(), e.Text())
	}
	zoomShows(t, w, []string{"INT. BETA", "Two."}, []string{"INT. ALPHA", "Three."})
	e.Undo()
	zoomShows(t, w, []string{"INT. BETA", "Two."}, []string{"INT. ALPHA", "Three."})
}

// Zoomed, the file saved, the export and the margin's marks are the
// whole script's, as unzoomed.
func TestZoomSaveExportMarks(t *testing.T) {
	w := zoomWindow(t)
	e := w.textEditor
	e.SetText(strings.Replace(zoomScript, "Wind.", "Wind. [[todo: more wind]]", 1))
	w.updateOpen()
	marks := w.marksShown()
	dir := t.TempDir()
	html := func(name string) string {
		out := filepath.Join(dir, name)
		if err := exportAs(e.Text(), out, "html", exportJob{format: "default"}); err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(out)
		return string(data)
	}
	whole := html("whole.html")
	putCursor(t, w, "Dark.")
	w.openAloneHere()
	path := filepath.Join(dir, "zoomed.fountain")
	if err := w.saveToFile(path); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), "Rain on the roof.") || !strings.Contains(string(data), "Title: Zoom Test") {
		t.Errorf("saved zoomed: %q", data)
	}
	if html("zoomed.html") != whole {
		t.Error("the export differs while zoomed")
	}
	if got := w.marksShown(); len(got) != len(marks) || len(marks) == 0 {
		t.Errorf("marks %v, unzoomed %v", got, marks)
	}
}

// Hide Title Page is kept for each saved script, carried by Save As.
func TestHideTitlePagePerScript(t *testing.T) {
	w := zoomWindow(t)
	dir := t.TempDir()
	a, b, c := filepath.Join(dir, "a.fountain"), filepath.Join(dir, "b.fountain"), filepath.Join(dir, "c.fountain")
	for _, p := range []string{a, b} {
		if err := os.WriteFile(p, []byte(zoomScript), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.LoadFile(a); err != nil {
		t.Fatal(err)
	}
	w.toggleTitleHidden()
	if err := w.LoadFile(b); err != nil {
		t.Fatal(err)
	}
	if w.titleHidden() {
		t.Error("b's title page hidden too")
	}
	zoomShows(t, w, []string{"Title:"}, nil)
	if err := w.LoadFile(a); err != nil {
		t.Fatal(err)
	}
	if !w.titleHidden() {
		t.Fatal("a's choice not kept")
	}
	zoomShows(t, w, []string{"# Act One"}, []string{"Title:"})
	w.saveAs(c)
	if !w.titleHidden() {
		t.Error("not carried to the new name")
	}
	search(w, "Zoom Test") // found in the title page: shown while the cursor is there
	w.searchBar.findNext()
	zoomShows(t, w, []string{"Title: Zoom Test"}, nil)
}
