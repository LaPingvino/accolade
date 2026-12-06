// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Merge Changes in the window and in the terminal: the same base found,
// a conflict edited and a change taken alike, the same text merged, and
// the drafts kept around it.
func TestTUIMergeChangesBothFrontEnds(t *testing.T) {
	const script = "INT. KITCHEN - NIGHT\n\nAnna loads the revolver.\n\nEXT. YARD - DAY\n\nDogs bark.\n"
	w, path := scriptWindow(t, script)
	saveDraftNow(t, w, "Sent")
	ours := strings.Replace(script, "loads", "hides", 1)
	w.textEditor.SetText(ours)
	if err := os.WriteFile(path, []byte(ours), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "x.fountain")
	theirs := strings.Replace(strings.Replace(script, "loads", "cleans", 1), "Dogs bark.", "Dogs howl.", 1)
	os.WriteFile(p, []byte(theirs), 0o644)
	ds := readDraftsNewest(t, w)
	oc, err := w.readOutside(p)
	if err != nil {
		t.Fatal(err)
	}
	base := w.mergeBase(ds, oc.text, ours, w.mergeOptions(oc.text, oc.lossy))
	const edited = "Anna hides and cleans the revolver."

	// the terminal: the command with the file, the conflict edited, the
	// other change taken, merged
	m, ts := tuiOn(t, w.settings, path)
	if err := ts.runCommand(cmd("file.mergeChanges"), p); err != nil {
		t.Fatal(err)
	}
	if ts.list == nil || !strings.Contains(ts.list.title, "2 changes from x.fountain") {
		t.Fatalf("no merge list: %+v (%s)", ts.list, ts.status)
	}
	if row := ts.list.rows[ts.list.at].text; !strings.Contains(row, "[Leave] Both changed this") {
		t.Fatalf("the cursor on %q", row)
	}
	tuiType(m, "e<C-u>"+edited+"<Enter>")
	if row := ts.list.rows[ts.list.at].text; !strings.Contains(row, "[Leave] They changed:") {
		t.Fatalf("after the edit, on %q", row)
	}
	tuiType(m, "t")
	if !strings.Contains(ts.list.title, "2 taken") {
		t.Fatalf("title %q", ts.list.title)
	}
	tuiType(m, "m")
	got := ts.ed.Text()
	if !strings.Contains(got, edited) || !strings.Contains(got, "Dogs howl.") {
		t.Fatalf("the terminal merged:\n%s (%s)", got, ts.status)
	}
	// what is left is offered still: theirs where the writer edited it
	if ts.list == nil || !strings.Contains(ts.list.title, "1 change from x.fountain") || !strings.Contains(ts.status, "Merged 2 changes") {
		t.Errorf("after the merge: %+v (%s)", ts.list, ts.status)
	}
	tuiType(m, "<Esc>")
	tds, _ := ts.versions()
	if len(tds) < 3 || !strings.HasPrefix(tds[0].Name, "Merged from x.fountain") {
		t.Errorf("the terminal's versions: %v", tds)
	}
	ts.undo()
	if ts.ed.Text() != ours {
		t.Errorf("the terminal's Undo: %q", ts.ed.Text())
	}

	// the window: its Compare tab, from the base it finds
	cv := showMerge(w, ds, base, oc)
	cv.choices[0].SetSelected(choiceEdit)
	cv.merge.edits[0] = edited
	cv.choices[1].SetSelected(choiceTake)
	var merr error
	w.applyMerge(cv.merge, func(e error) { merr = e })
	if merr != nil {
		t.Fatal(merr)
	}
	if w.textEditor.Text() != got {
		t.Errorf("the window merged:\n%s\nthe terminal:\n%s", w.textEditor.Text(), got)
	}
}

// The Revision tab's items in the window and the terminal: Done, Edit,
// Dismiss, Remove Done To-dos, a filter, and Take Theirs and Keep Mine on
// the differences from a version, leaving the same text.
func TestTUIRevisionItemsBothFrontEnds(t *testing.T) {
	const script = "INT. BARN - DAY\n\nRain [[todo: more rain]].\n\nMud [[a note]].\n\nEXT. YARD - DAY\n\nDogs bark.\n"
	w, path := scriptWindow(t, script)
	saveDraftNow(t, w, "Sent")
	m, ts := tuiOn(t, w.settings, path)
	at := func(s string) int { return strings.Index(script, s) + 2 }
	both := func(id string, cursor int, answer func()) {
		t.Helper()
		w.textEditor.SetCursorOffset(cursor)
		runCmd(w, id)
		if answer != nil {
			w.asked.answer(answerYes)
		}
		ts.ed.SetCursorOffset(cursor)
		if err := ts.runCommand(cmd(id), ""); err != nil {
			t.Fatal(err)
		}
		if answer != nil {
			answer()
		}
		if got, want := ts.ed.Text(), w.textEditor.Text(); got != want {
			t.Fatalf("%s: the terminal:\n%s\nthe window:\n%s", id, got, want)
		}
	}
	both("revision.done", at("more rain"), nil)
	if !strings.Contains(ts.ed.Text(), "[[done: more rain]]") {
		t.Fatalf("not done: %q (%s)", ts.ed.Text(), ts.status)
	}
	both("revision.dismiss", at("a note"), nil)
	if strings.Contains(ts.ed.Text(), "a note") {
		t.Fatalf("the note stays: %q", ts.ed.Text())
	}
	both("revision.removeDone", 0, func() { tuiType(m, "y") })
	if strings.Contains(ts.ed.Text(), "done:") {
		t.Fatalf("the done to-do stays: %q", ts.ed.Text())
	}
	// Edit Item: the terminal asks the text
	ts.ed.SetText(script)
	ts.ed.SetCursorOffset(at("more rain"))
	ts.runCommand(cmd("revision.edit"), "")
	tuiType(m, "<C-u>more snow<Enter>")
	if !strings.Contains(ts.ed.Text(), "[[todo: more snow]]") {
		t.Fatalf("not edited: %q (%s)", ts.ed.Text(), ts.status)
	}
	// a filter: to-dos hidden, F8 passes them by
	ts.runCommand(cmd("revision.show.todo"), "")
	for _, it := range ts.openItems() {
		if it.Kind == openTodo {
			t.Fatalf("a to-do shown with the filter off: %+v", it)
		}
	}
	ts.runCommand(cmd("revision.show.todo"), "")

	// the differences from the version kept: Take Theirs, Keep Mine
	changed := strings.Replace(strings.Replace(script, "Mud", "Sand", 1), "Dogs bark.", "Dogs howl.", 1)
	w.textEditor.SetText(changed)
	ts.ed.SetText(changed)
	ds := readDraftsNewest(t, w)
	w.startDiffs(ds[0].ID, "", ds[0].Name, script, false, func() {})
	w.diffsNow()
	if err := ts.stepVersion(ds[0]); err != nil {
		t.Fatal(err)
	}
	both("revision.takeTheirs", strings.Index(changed, "Sand")+1, nil)
	if strings.Contains(ts.ed.Text(), "Sand") {
		t.Fatalf("theirs not taken: %q (%s)", ts.ed.Text(), ts.status)
	}
	diffs := func() int {
		n := 0
		for _, it := range ts.openItems() {
			if it.Kind == openDiff {
				n++
			}
		}
		return n
	}
	before := diffs()
	ts.ed.SetCursorOffset(strings.Index(ts.ed.Text(), "howl"))
	ts.runCommand(cmd("revision.keepMine"), "")
	if diffs() != before-1 {
		t.Fatalf("Keep Mine: %d differences, %d before (%s)", diffs(), before, ts.status)
	}
	ts.undo()
	if diffs() != before {
		t.Errorf("after Undo of Keep Mine, %d differences, %d before", diffs(), before)
	}
}

// Continue from Here in the window and the terminal: the same text, the
// script kept as a version first, the head on the version continued
// from, Undo taking both back; Changes Since chosen in the terminal.
func TestTUIContinueFromHereBothFrontEnds(t *testing.T) {
	const script = "INT. BARN - DAY\n\nRain.\n"
	w, path := scriptWindow(t, script)
	saveDraftNow(t, w, "First")
	later := script + "\nSnow.\n"
	os.WriteFile(path, []byte(later), 0o644)
	m, ts := tuiOn(t, w.settings, path)
	if err := ts.runCommand(cmd("versions.continue"), ""); err != nil {
		t.Fatal(err)
	}
	if ts.list == nil || !strings.Contains(ts.list.rows[ts.list.at].text, "First") {
		t.Fatalf("no choice of versions: %+v (%s)", ts.list, ts.status)
	}
	tuiType(m, "<Enter>y")
	if ts.ed.Text() != script || !strings.Contains(ts.status, "Continuing from") {
		t.Fatalf("not continued: %q (%s)", ts.ed.Text(), ts.status)
	}
	h, _ := readHistory(ts.extrasHome())
	first := draftsOf(t, w)[0]
	if h.Head != first.ID {
		t.Errorf("the head %q, want %q", h.Head, first.ID)
	}
	ds, _ := ts.versionsNewest()
	if len(ds) != 2 || !strings.HasPrefix(ds[0].Name, "Before continuing from First") {
		t.Errorf("versions %v", ds)
	}
	ts.undo()
	if h, _ := readHistory(ts.extrasHome()); ts.ed.Text() != later || h.Head == first.ID {
		t.Errorf("Undo: %q, head %q", ts.ed.Text(), h.Head)
	}

	// the window, from the same version: the same text
	w.textEditor.SetText(later)
	var err error
	w.continueFrom(first, func(e error) { err = e })
	if err != nil || w.textEditor.Text() != script {
		t.Errorf("the window: %v %q", err, w.textEditor.Text())
	}

	// Changes Since: a version chosen
	ts.runCommand(cmd("versions.since"), "")
	if ts.list == nil || len(ts.list.rows) < 2 {
		t.Fatalf("no choice: %+v", ts.list)
	}
	tuiType(m, "<Down><Down><Enter>")
	if d, ok := ts.sinceVersion(); !ok || !strings.Contains(ts.status, d.Name) {
		t.Errorf("since %v %v (%s)", d, ok, ts.status)
	}
}
