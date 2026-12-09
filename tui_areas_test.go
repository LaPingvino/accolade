// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/lexington/rules"
	"github.com/LaPingvino/lexington/versions"
	"github.com/gdamore/tcell/v2"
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
	if ts.shownList() == nil || !strings.Contains(ts.shownList().title, "2 changes from x.fountain") {
		t.Fatalf("no merge list: %+v (%s)", ts.shownList(), ts.status)
	}
	if row := ts.shownList().rows[ts.shownList().at].text; !strings.Contains(row, "[Leave] Both changed this") {
		t.Fatalf("the cursor on %q", row)
	}
	tuiType(m, "e<C-u>"+edited+"<Enter>")
	if row := ts.shownList().rows[ts.shownList().at].text; !strings.Contains(row, "[Leave] They changed:") {
		t.Fatalf("after the edit, on %q", row)
	}
	tuiType(m, "t")
	if !strings.Contains(ts.shownList().title, "2 taken") {
		t.Fatalf("title %q", ts.shownList().title)
	}
	tuiType(m, "m")
	got := ts.ed.Text()
	if !strings.Contains(got, edited) || !strings.Contains(got, "Dogs howl.") {
		t.Fatalf("the terminal merged:\n%s (%s)", got, ts.status)
	}
	// what is left is offered still: theirs where the writer edited it
	if ts.shownList() == nil || !strings.Contains(ts.shownList().title, "1 change from x.fountain") || !strings.Contains(ts.status, "Merged 2 changes") {
		t.Errorf("after the merge: %+v (%s)", ts.shownList(), ts.status)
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
	cv.choices[0].SetSelected(versions.ChoiceEdit)
	cv.merge.Edits[0] = edited
	cv.choices[1].SetSelected(versions.ChoiceTake)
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
	if ts.shownList() == nil || !strings.Contains(ts.shownList().rows[ts.shownList().at].text, "First") {
		t.Fatalf("no choice of versions: %+v (%s)", ts.shownList(), ts.status)
	}
	tuiType(m, "<Enter>y")
	if ts.ed.Text() != script || !strings.Contains(ts.status, "Continuing from") {
		t.Fatalf("not continued: %q (%s)", ts.ed.Text(), ts.status)
	}
	h, _ := versions.Read(ts.extrasHome())
	first := draftsOf(t, w)[0]
	if h.Head != first.ID {
		t.Errorf("the head %q, want %q", h.Head, first.ID)
	}
	ds, _ := ts.versionsNewest()
	if len(ds) != 2 || !strings.HasPrefix(ds[0].Name, "Before continuing from First") {
		t.Errorf("versions %v", ds)
	}
	ts.undo()
	if h, _ := versions.Read(ts.extrasHome()); ts.ed.Text() != later || h.Head == first.ID {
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
	if ts.shownList() == nil || len(ts.shownList().rows) < 2 {
		t.Fatalf("no choice: %+v", ts.shownList())
	}
	tuiType(m, "<Down><Down><Enter>")
	if d, ok := ts.sinceVersion(); !ok || !strings.Contains(ts.status, d.Name) {
		t.Errorf("since %v %v (%s)", d, ok, ts.status)
	}
}

// Production as text: Issue Draft… in the window and the terminal makes
// the same script and the same issue; Withdraw takes it back in both;
// a tag at the cursor and the reports in the terminal.
func TestTUIProductionBothFrontEnds(t *testing.T) {
	const script = "INT. BARN - DAY\n\nRain falls on the roof.\n\nJOHN\nIt's coming.\n\nEXT. FIELD - NIGHT\n\nMud.\n"
	w, _ := scriptWindow(t, script)
	p2 := filepath.Join(t.TempDir(), "other.fountain")
	os.WriteFile(p2, []byte(script), 0o644)
	m, ts := tuiOn(t, w.settings, p2)

	// the window: its form, as it opens
	runCmd(w, "production.issue")
	if w.asked == nil || w.asked.ok == nil {
		t.Fatal("the window asked nothing")
	}
	w.asked.ok()
	waitFor(t, "the window's issue", func() bool { ds := draftsOf(t, w); return len(ds) == 1 })
	// the terminal: the form, taken as it is
	if err := ts.runCommand(cmd("production.issue"), ""); err != nil {
		t.Fatal(err)
	}
	if ts.shownList() == nil || !strings.HasPrefix(ts.shownList().title, "Issue White") {
		t.Fatalf("no form: %+v (%s)", ts.shownList(), ts.status)
	}
	tuiType(m, "<C-s>")
	if !strings.Contains(ts.status, "White issued") {
		t.Fatalf("not issued: %s", ts.status)
	}
	if got, want := ts.ed.Text(), w.textEditor.Text(); got != want {
		t.Errorf("the terminal issued:\n%s\nthe window:\n%s", got, want)
	}
	ds, _ := ts.versionsNewest()
	if len(ds) != 1 || ds[0].Kind != versions.KindIssue || ds[0].Name != "White" {
		t.Errorf("the terminal's store: %+v", ds)
	}
	if pageLockOf(ts.ed.Text()) == nil {
		t.Error("the pages are not locked as White prints them")
	}

	// Withdraw: asked, then taken back as if not issued
	if err := ts.runCommand(cmd("production.withdraw"), ""); err != nil {
		t.Fatal(err)
	}
	if ts.shownList() == nil || !strings.Contains(ts.shownList().title, "Withdraw White") {
		t.Fatalf("not asked: %+v (%s)", ts.shownList(), ts.status)
	}
	tuiType(m, "<Enter>")
	if !strings.Contains(ts.status, "White withdrawn") {
		t.Fatalf("not withdrawn: %s", ts.status)
	}
	if ds, _ := ts.versionsNewest(); len(ds) != 0 {
		t.Errorf("the store keeps %v", ds)
	}
	wd, err := w.planWithdrawal()
	if err != nil {
		t.Fatal(err)
	}
	w.withdrawNow(wd)
	if got, want := ts.ed.Text(), w.textEditor.Text(); got != want {
		t.Errorf("withdrawn, the terminal:\n%s\nthe window:\n%s", got, want)
	}
	ts.undo() // Undo issues it again
	if ds, _ := ts.versionsNewest(); len(ds) != 1 {
		t.Errorf("Undo of the withdrawal: %v (%s)", ds, ts.status)
	}

	// a tag at the cursor, by :tag and by the list
	ts.ed.SetCursorOffset(strings.Index(ts.ed.Text(), "roof") + 1)
	if err := ts.runCommand(cmd("production.tag"), "prop"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ts.status, `Tagged "roof" as Props`) {
		t.Fatalf("not tagged: %s", ts.status)
	}
	ts.ed.SetCursorOffset(strings.Index(ts.ed.Text(), "Mud") + 1)
	ts.runCommand(cmd("production.tag"), "")
	if ts.shownList() == nil || !strings.Contains(ts.shownList().rows[0].text, "Props") {
		t.Fatalf("no categories, the last first: %+v", ts.shownList())
	}
	tuiType(m, "<Enter>")
	got := strings.Join(foundIn(&ts.docFile, ts.ed.Text()), " ")
	if !strings.Contains(got, "@roof@") || !strings.Contains(got, "@Mud@") {
		t.Errorf("tags %s", got)
	}
	ts.runCommand(cmd("production.untag"), "")
	if strings.Contains(strings.Join(foundIn(&ts.docFile, ts.ed.Text()), " "), "@Mud@") {
		t.Error("Untag left the tag")
	}

	// the reports: the elements, saved as CSV beside the script
	if err := ts.runCommand(cmd("production.reports"), ""); err != nil {
		t.Fatal(err)
	}
	if ts.shownList() == nil {
		t.Fatalf("no report: %s", ts.status)
	}
	tuiType(m, "k")
	for i, r := range ts.shownList().rows {
		if strings.Contains(r.text, "Elements") {
			ts.shownList().at = i
		}
	}
	tuiType(m, "<Enter>")
	if !strings.Contains(strings.Join(func() []string {
		var s []string
		for _, r := range ts.shownList().rows {
			s = append(s, r.text)
		}
		return s
	}(), "\n"), "roof") {
		t.Errorf("the elements report has no roof: %+v", ts.shownList().rows)
	}
	tuiType(m, "c")
	if _, err := os.Stat(filepath.Join(filepath.Dir(p2), "other - Elements.csv")); err != nil {
		t.Errorf("no CSV: %v (%s)", err, ts.status)
	}
}

// The stripboard in the terminal: a day added, a strip moved to it and
// down, the board's Undo; the schedule as the window's board makes it.
func TestTUIStripboardBothFrontEnds(t *testing.T) {
	const script = "INT. BARN - DAY\n\nRain.\n\nEXT. FIELD - NIGHT\n\nMud.\n\nINT. KITCHEN - DAY\n\nTea.\n"
	w, _ := scriptWindow(t, script)
	p2 := filepath.Join(t.TempDir(), "other.fountain")
	os.WriteFile(p2, []byte(script), 0o644)
	m, ts := tuiOn(t, w.settings, p2)

	if err := ts.runCommand(cmd("production.stripboard"), ""); err != nil {
		t.Fatal(err)
	}
	if ts.shownList() == nil || !strings.Contains(ts.shownList().rows[ts.shownList().at].text, "BARN") {
		t.Fatalf("no board, or not on the first strip: %+v", ts.shownList())
	}
	tuiType(m, "a")
	if len(ts.scheduleNow().Days) != 1 {
		t.Fatalf("no day: %s", ts.status)
	}
	// the barn and the kitchen onto Day 1, then the kitchen up
	for _, h := range []string{"BARN", "KITCHEN"} {
		for i, r := range ts.shownList().rows {
			if strings.Contains(r.text, h) {
				ts.shownList().at = i
			}
		}
		tuiType(m, "m<Enter>")
		if !strings.Contains(ts.status, "on Day 1") {
			t.Fatalf("%s not moved: %s", h, ts.status)
		}
	}
	tuiType(m, "<A-Up>")
	_, bt, p := scheduleFoundIn(ts)
	day := p.ScenesOf(0)
	if len(day) != 2 || !strings.Contains(bt.Scenes[day[0]].Heading, "KITCHEN") {
		t.Fatalf("Day 1: %v", day)
	}
	tuiType(m, "z")
	if _, _, p := scheduleFoundIn(ts); !strings.Contains(bt.Scenes[p.ScenesOf(0)[0]].Heading, "BARN") {
		t.Errorf("the board's Undo: %v (%s)", p.ScenesOf(0), ts.status)
	}

	// the window's board, the same moves
	runCmd(w, "production.addDay")
	_, wbt, _ := scheduleFoundIn(w)
	moveStripIn(w, 0, 0, 0)
	moveStripIn(w, 2, 0, 1)
	_, _, wp := scheduleFoundIn(w)
	_, _, tp := scheduleFoundIn(ts)
	if fmt.Sprint(wp.ScenesOf(0)) != fmt.Sprint(tp.ScenesOf(0)) || len(wbt.Scenes) != len(bt.Scenes) {
		t.Errorf("the window's Day 1 %v, the terminal's %v", wp.ScenesOf(0), tp.ScenesOf(0))
	}
}

// rowAt puts the terminal list's cursor on the row starting with want.
func rowAt(t *testing.T, ts *tuiSession, want string) {
	t.Helper()
	if ts.shownList() == nil {
		t.Fatalf("no list for %q (%s)", want, ts.status)
	}
	for i, r := range ts.shownList().rows {
		if strings.HasPrefix(strings.TrimSpace(r.text), want) {
			ts.shownList().at = i
			return
		}
	}
	var rows []string
	for _, r := range ts.shownList().rows {
		rows = append(rows, r.text)
	}
	t.Fatalf("no row %q in:\n%s", want, strings.Join(rows, "\n"))
}

// The writing pickers in the window and in the terminal: a character's
// cue, the place word, a new character, a new scene and an unsorted
// note written alike, each through the code both share.
func TestTUIWritingPickersBothFrontEnds(t *testing.T) {
	const script = "INT. KITCHEN - NIGHT\n\nANNA\nHello.\n\nBEN\nHi.\n\nEXT. YARD - DAY\n\nDogs bark.\n"
	w, path := scriptWindow(t, script)
	m, ts := tuiOn(t, w.settings, path)
	same := func(what string) {
		t.Helper()
		if got, want := ts.ed.Text(), w.textEditor.Text(); got != want {
			t.Fatalf("%s: the terminal:\n%s\nthe window:\n%s", what, got, want)
		}
	}
	end := func() {
		w.textEditor.SetCursorOffset(len([]rune(w.textEditor.Text())))
		ts.ed.SetCursorOffset(len([]rune(ts.ed.Text())))
	}
	// Character Name…: the first offered, a cue
	end()
	characterPicks(w, nil)[0].do()
	if err := ts.runCommand(cmd("write.character"), ""); err != nil {
		t.Fatal(err)
	}
	tuiType(m, "<Enter>")
	same("Character Name")
	if !strings.HasSuffix(ts.ed.Text(), "\nANNA\n") {
		t.Fatalf("no cue: %q", ts.ed.Text())
	}
	// Inside or Outside…: a line made a heading
	for _, e := range []interface{ SetText(string) }{w.textEditor, ts.ed} {
		e.SetText(script + "\ngarden\n")
	}
	end()
	w.textEditor.SetCursorOffset(w.textEditor.CursorOffset() - 2)
	ts.ed.SetCursorOffset(ts.ed.CursorOffset() - 2)
	for _, p := range placePicks(w, nil, nil, nil) {
		if p.label == "EXT." {
			p.do()
		}
	}
	ts.runCommand(cmd("write.place"), "")
	rowAt(t, ts, "EXT.")
	tuiType(m, "<Enter>")
	same("Inside or Outside")
	if !strings.Contains(ts.ed.Text(), "\nEXT. garden\n") {
		t.Fatalf("no place: %q", ts.ed.Text())
	}
	// New Character: asked, written with a sample line
	end()
	runCmd(w, "write.newCharacter")
	w.asked.entries[0].SetText("Clara")
	w.asked.ok()
	ts.runCommand(cmd("write.newCharacter"), "")
	tuiType(m, "<Enter>Clara<Enter><C-s>")
	same("New Character")
	if !strings.Contains(ts.ed.Text(), "CLARA\nWhat Clara says") {
		t.Fatalf("no new character: %q (%s)", ts.ed.Text(), ts.status)
	}
	// New Scene…: the form, the place typed; refused while it reads as
	// no heading
	w.textEditor.SetCursorOffset(3)
	ts.ed.SetCursorOffset(3)
	d, at := w.newSceneDraft()
	d.values[rules.SlotPlace] = "GARDEN"
	d.values[rules.SlotTime] = slotSourceOf(w.textEditor.Text(), d.l, w.sceneStarts()).timeWords()[0] // as the form fills it in
	w.insertScene(at, d.heading())
	ts.runCommand(cmd("write.newScene"), "")
	if ts.shownList() == nil || !strings.Contains(ts.shownList().title, "New Scene") {
		t.Fatalf("no form: %+v", ts.shownList())
	}
	rowAt(t, ts, "Place:")
	tuiType(m, "<Enter>GARDEN<Enter>")
	rowAt(t, ts, "Heading:")
	if row := ts.shownList().rows[ts.shownList().at].text; !strings.Contains(row, "INT. GARDEN - NIGHT") {
		t.Errorf("the heading said: %q", row)
	}
	tuiType(m, "<C-s>")
	same("New Scene")
	if !strings.Contains(ts.ed.Text(), "\nINT. GARDEN - NIGHT\n") {
		t.Fatalf("no scene: %q (%s)", ts.ed.Text(), ts.status)
	}
	// New Unsorted Note: kept at the script's end
	w.showNotes()
	w.notesPane().newUnsorted()
	w.notesPane().entry.SetText("Who is Clara?")
	w.notesPane().commit()
	ts.runCommand(cmd("write.unsortedNote"), "")
	tuiType(m, "Who is Clara?<Enter>")
	same("Unsorted Note")
	if !strings.Contains(ts.ed.Text(), "Who is Clara?") {
		t.Fatalf("no note: %q", ts.ed.Text())
	}
	ts.ed.Undo()
	w.textEditor.Undo()
	same("Undo")
	// New Scene from Beat: the beat at the cursor, New Scene's form there
	beat := "INT. KITCHEN - NIGHT\n\nRain.\n\n= Anna finds the key.\n"
	ts.ed.SetText(beat)
	ts.ed.SetCursorOffset(strings.Index(beat, "finds"))
	ts.runCommand(cmd("revision.newScene"), "")
	rowAt(t, ts, "Place:")
	tuiType(m, "<Enter>CELLAR<Enter><C-s>")
	if !strings.Contains(ts.ed.Text(), "INT. CELLAR - NIGHT\n\n= Anna finds the key.") {
		t.Errorf("no scene from the beat: %q (%s)", ts.ed.Text(), ts.status)
	}
}

// A Markdown table asked in the window and in the terminal.
func TestTUITableBothFrontEnds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.md")
	os.WriteFile(path, []byte("# Notes\n\nText.\n"), 0o644)
	w := newTestWindow(t, "")
	w.openPath(path)
	m, ts := tuiOn(t, w.settings, path)
	runCmd(w, "md.table")
	w.asked.entries[0].SetText("2")
	w.asked.entries[1].SetText("4")
	w.asked.ok()
	ts.runCommand(cmd("md.table"), "")
	tuiType(m, "<Enter><C-u>2<Enter><Down><Enter><C-u>4<Enter><C-s>")
	if got, want := ts.ed.Text(), w.textEditor.Text(); got != want || !strings.Contains(got, "|") {
		t.Fatalf("the terminal:\n%s\nthe window:\n%s", got, want)
	}
	if err := ts.runCommand(cmd("md.table"), "1 30"); err == nil {
		t.Error("a table of 30 columns")
	}
}

// Fix Lines and the Fix-Up tab in the window and in the terminal: the
// correction the cursor's line proposes applied alike and kept; an
// import's tab there until Done Fixing.
func TestTUIFixLinesBothFrontEnds(t *testing.T) {
	w, path := scriptWindow(t, fixScript)
	m, ts := tuiOn(t, w.settings, path)
	at := len([]rune(fixScript[:strings.Index(fixScript, "Scene 4")]))
	w.textEditor.SetCursorOffset(at)
	ts.ed.SetCursorOffset(at)
	f := w.newPatternFixer()
	f.d.Show()
	f.applyNow()
	if err := ts.runCommand(cmd("edit.fixLines"), ""); err != nil {
		t.Fatal(err)
	}
	rowAt(t, ts, "On action, like")
	rowAt(t, ts, "3 lines match")
	rowAt(t, ts, "[ Apply to 3 ]")
	tuiType(m, "a")
	if got, want := ts.ed.Text(), w.textEditor.Text(); got != want || !strings.Contains(got, "EXT. YARD #4#") {
		t.Fatalf("the terminal:\n%s\nthe window:\n%s (%s)", got, want, ts.status)
	}
	// the correction loaded and edited as a form: capitals off
	ts.runCommand(cmd("edit.fixLines"), "")
	rowAt(t, ts, "The correction")
	tuiType(m, "<Enter>")
	rowAt(t, ts, "Case:")
	tuiType(m, "<Enter><Home><Enter><C-s>")
	if ts.shownList() == nil || strings.Contains(strings.Join(listRows(ts), "\n"), "write it in capitals") {
		t.Errorf("still in capitals:\n%s", strings.Join(listRows(ts), "\n"))
	}
	tuiType(m, "<Esc>")

	// an import: its Fix-Up commands, until Done Fixing
	opml := filepath.Join(t.TempDir(), "plan.opml")
	os.WriteFile(opml, []byte(`<?xml version="1.0"?><opml version="2.0"><body><outline text="Act One"><outline text="Scene 9 - int. hall"/></outline></body></opml>`), 0o644)
	if err := ts.runCommand(cmd("file.open"), opml); err != nil {
		t.Fatal(err)
	}
	tuiType(m, "y<Enter>") // the changes not saved: replaced
	if e := ts.cmdEnv(); !e.fixup || e.fixupPDF {
		t.Fatalf("no Fix-Up after the import: %v %q %q", e.fixup, ts.fixupFrom, ts.status)
	}
	if err := ts.runCommand(cmd("fixup.checkText"), ""); err == nil {
		t.Error("an outline's text checked as a PDF's")
	}
	ts.runCommand(cmd("fixup.done"), "")
	if ts.cmdEnv().fixup || !strings.Contains(ts.status, "Done fixing up") {
		t.Errorf("Done Fixing: %s", ts.status)
	}
	// the corrections kept, applied again (asked first)
	ts.ed.SetText(fixScript + "\n" + fixupBlockOf(w.textEditor.Text()))
	ts.runCommand(cmd("fixup.applyRules"), "")
	tuiType(m, "a") // Apply
	if !strings.Contains(ts.ed.Text(), "EXT. YARD #4#") {
		t.Errorf("not applied again: %q (%s)", ts.ed.Text(), ts.status)
	}
}

// listRows are the terminal list's rows.
func listRows(ts *tuiSession) []string {
	var out []string
	if ts.shownList() != nil {
		for _, r := range ts.shownList().rows {
			out = append(out, r.text)
		}
	}
	return out
}

// fixupBlockOf is text's /* Fix-Up */ block.
func fixupBlockOf(text string) string {
	i := strings.Index(text, "/* Fix-Up")
	if i < 0 {
		return ""
	}
	j := strings.Index(text[i:], "*/")
	return text[i : i+j+2]
}

// shownLines are the lines an editor lays out (folded and hidden ones
// left out), a folded heading marked with …
func shownLines(e *editor.ScriptEditor) string {
	v := e.View()
	var out []string
	last := -1
	for _, r := range v.Layout.Rows {
		if r.Line == last {
			continue
		}
		last = r.Line
		s := strconv.Itoa(r.Line)
		if v.Folded[r.Line] || v.Blocks[r.Line] {
			s += "…"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

// Folding and Open Alone in the window and in the terminal: the same
// lines shown after each command, the part open alone named, the cursor
// kept out of what is hidden.
func TestTUIFoldingBothFrontEnds(t *testing.T) {
	const script = "Title: Kite\n\n# Act One\n\nINT. KITCHEN - NIGHT\n\nANNA\nHello.\n\nThe kettle boils.\n\nBEN\nHi.\n\nEXT. YARD - DAY\n\nDogs bark.\n\n# Act Two\n\nINT. HALL - DAY\n\nRain.\n"
	w, path := scriptWindow(t, script)
	m, ts := tuiOn(t, w.settings, path)
	at := func(s string) int { return len([]rune(script[:strings.Index(script, s)])) }
	both := func(id string, cursor int) {
		t.Helper()
		if cursor >= 0 {
			w.textEditor.SetCursorOffset(cursor)
			ts.ed.SetCursorOffset(cursor)
		}
		runCmd(w, id)
		if err := ts.runCommand(cmd(id), ""); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		m.draw()
		if got, want := shownLines(ts.ed), shownLines(w.textEditor); got != want {
			t.Fatalf("%s: the terminal shows %s, the window %s", id, got, want)
		}
		if got, want := ts.ed.CursorOffset(), w.textEditor.CursorOffset(); got != want {
			t.Errorf("%s: the cursor at %d in the terminal, %d in the window", id, got, want)
		}
	}
	all := shownLines(ts.ed)
	both("view.foldHere", at("ANNA"))
	if shownLines(ts.ed) == all || !strings.Contains(shownLines(ts.ed), "4…") {
		t.Fatalf("not folded: %s", shownLines(ts.ed))
	}
	if !strings.Contains(strings.Join(screenText(m.s.(tcell.SimulationScreen)), "\n"), "INT. KITCHEN - NIGHT …") {
		t.Errorf("no fold marker:\n%s", strings.Join(screenText(m.s.(tcell.SimulationScreen)), "\n"))
	}
	both("view.unfoldAll", -1)
	both("view.foldSections", -1)
	both("view.headingsOnly", -1)
	both("view.unfoldAll", -1)
	// Open Alone: the scene, its name on the info row; the next one; its
	// speeches alone
	both("view.openAlone", at("Hello"))
	if shownLines(ts.ed) == all {
		t.Fatal("Open Alone shows all")
	}
	if !strings.Contains(strings.Join(screenText(m.s.(tcell.SimulationScreen)), "\n"), "Script › Act One › Scene 1") {
		t.Errorf("the part not named:\n%s", strings.Join(screenText(m.s.(tcell.SimulationScreen)), "\n"))
	}
	tuiType(m, "<Up><Up><Up><Up><Up><Up><Up><Up>")
	if line, _ := ts.ed.Buffer().Position(ts.ed.CursorOffset()); ts.ed.HiddenLine(line) {
		t.Errorf("the cursor on line %d, out of sight", line)
	}
	if e := ts.cmdEnv(); !e.zoomed || !cmd("view.nextPart").canRun(e) {
		t.Error("Next Part not enabled while a part is open alone")
	}
	both("view.nextPart", -1)
	both("view.showAll", -1)
	both("view.dialogueOnly", at("Hello"))
	if strings.Contains(" "+shownLines(ts.ed)+" ", " 9 ") || !strings.Contains(" "+shownLines(ts.ed)+" ", " 7 ") {
		t.Errorf("Dialogue Only shows %s", shownLines(ts.ed))
	}
	both("view.showAll", -1)
	if shownLines(ts.ed) != all {
		t.Errorf("Show All: %s, was %s", shownLines(ts.ed), all)
	}
	both("view.hideTitlePage", 0)
	both("view.hideTitlePage", -1)
	// vim's z keys fold as the window's
	ts.settings.SetString("editor-keys", "vim")
	ts.vim.reset(true)
	ts.ed.SetCursorOffset(at("Dogs"))
	tuiType(m, "zc")
	if !strings.Contains(shownLines(ts.ed), "14…") {
		t.Errorf("zc: %s", shownLines(ts.ed))
	}
	tuiType(m, "zR")
	if shownLines(ts.ed) != all {
		t.Errorf("zR: %s", shownLines(ts.ed))
	}
}

// The Table Read in the window and in the terminal: the same scene at
// the cursor, the same steps, the same pick of a character's scenes,
// the terminal's scene as text.
func TestTUITableReadBothFrontEnds(t *testing.T) {
	w, path := scriptWindow(t, trSample)
	m, ts := tuiOn(t, w.settings, path)
	at := len([]rune(trSample[:strings.Index(trSample, "Tea?")]))
	w.textEditor.SetCursorOffset(at)
	ts.ed.SetCursorOffset(at)
	runCmd(w, "view.tableRead")
	t.Cleanup(w.closeTableRead)
	v := w.tableRead
	if err := ts.runCommand(cmd("view.tableRead"), ""); err != nil {
		t.Fatal(err)
	}
	same := func(what string) {
		t.Helper()
		if got, want := ts.tableRead.position(), v.position(); got != want {
			t.Fatalf("%s: the terminal at %q, the window at %q", what, got, want)
		}
	}
	same("open")
	if !cmd("tableread.next").canRun(ts.cmdEnv()) {
		t.Error("Next Scene Read not enabled while the Table Read is open")
	}
	if ts.shownList() == nil || !strings.Contains(strings.Join(listRows(ts), "\n"), "      Tea?") || !strings.Contains(ts.shownList().title, "INT. KITCHEN - DAY") {
		t.Fatalf("the scene as text:\n%s", strings.Join(listRows(ts), "\n"))
	}
	runCmd(w, "tableread.next")
	tuiType(m, "<Right>")
	same("next")
	tuiType(m, "<Right>")
	if !strings.Contains(ts.status, "The last scene picked") {
		t.Errorf("past the last: %q", ts.status)
	}
	if rows := strings.Join(listRows(ts), "\n"); !strings.Contains(rows, ts.tableRead.script.Narrator) || !strings.Contains(rows, "CUT TO:") {
		t.Errorf("no narrator or transition:\n%s", rows)
	}
	runCmd(w, "tableread.previous")
	tuiType(m, "<Left>")
	same("previous")
	// BEN's scenes picked: the pick as the window's panel makes it
	v.pickCharacter("BEN")
	tuiType(m, "p")
	rowAt(t, ts, "Character:")
	tuiType(m, "<Enter>BEN<Enter><C-s>")
	same("BEN's scenes")
	if !slices.Equal(ts.tableRead.order, v.order) {
		t.Errorf("picked %v, the window %v", ts.tableRead.order, v.order)
	}
	// narrator off: no mark
	tuiType(m, "n")
	if ts.tableRead.narrator {
		t.Error("narrator still on")
	}
	// Enter on a line: there in the script
	rowAt(t, ts, "Tea?")
	tuiType(m, "<Enter>")
	if line, _ := ts.ed.Buffer().Position(ts.ed.CursorOffset()); !strings.HasPrefix(strings.Split(trSample, "\n")[line], "Tea?") {
		t.Errorf("Enter took the cursor to line %d", line)
	}
	ts.runCommand(cmd("tableread.close"), "")
	if err := ts.runCommand(cmd("tableread.next"), ""); err == nil {
		t.Error("a closed Table Read stepped")
	}
}

// The Stripboard tab's commands as the terminal's menu items, on the
// board's cursor: Move Strip Up, Unschedule Strip, Group by Location,
// Undo Board Change, the same schedule as the window's; Fold All Days
// leaves the days' heads; Close Stripboard closes it.
func TestTUIStripCommandsBothFrontEnds(t *testing.T) {
	const script = "INT. BARN - DAY\n\nRain.\n\nEXT. FIELD - NIGHT\n\nMud.\n\nINT. KITCHEN - DAY\n\nTea.\n"
	w, _ := scriptWindow(t, script)
	p2 := filepath.Join(t.TempDir(), "other.fountain")
	os.WriteFile(p2, []byte(script), 0o644)
	_, ts := tuiOn(t, w.settings, p2)
	runCmd(w, "production.stripboard")
	if err := ts.runCommand(cmd("production.stripboard"), ""); err != nil {
		t.Fatal(err)
	}
	if !cmd("strips.up").applies(ts.cmdEnv()) {
		t.Fatal("the board's commands are not in the terminal's menus with the board in front")
	}
	runCmd(w, "production.addDay")
	_ = ts.runCommand(cmd("production.addDay"), "")
	for _, sc := range []int{0, 2} {
		moveStripIn(w, sc, 0, len(func() []int { _, _, p := scheduleFoundIn(w); return p.ScenesOf(0) }()))
		moveStripIn(ts, sc, 0, len(func() []int { _, _, p := scheduleFoundIn(ts); return p.ScenesOf(0) }()))
	}
	ts.showStrips(-1, -1)
	same := func(what string) {
		t.Helper()
		_, _, wp := scheduleFoundIn(w)
		_, _, tp := scheduleFoundIn(ts)
		if fmt.Sprint(wp.ScenesOf(0)) != fmt.Sprint(tp.ScenesOf(0)) {
			t.Errorf("%s: the window's Day 1 %v, the terminal's %v", what, wp.ScenesOf(0), tp.ScenesOf(0))
		}
	}
	on := func(sc int, words, id string) {
		t.Helper()
		w.stripboard.selectScene(sc, false)
		runCmd(w, id)
		rowAt(t, ts, words)
		if err := ts.runCommand(cmd(id), ""); err != nil {
			t.Fatal(err)
		}
		same(id)
	}
	on(2, "3 INT. KITCHEN", "strips.up")
	if _, _, p := scheduleFoundIn(ts); p.ScenesOf(0)[0] != 2 {
		t.Errorf("the kitchen not up: %v (%s)", p.ScenesOf(0), ts.status)
	}
	on(0, "1 INT. BARN", "strips.unschedule")
	on(2, "3 INT. KITCHEN", "strips.undo")
	if !strings.Contains(ts.shownList().title, cmd("production.stripboard").labelIn(ts.cmdEnv())) {
		t.Error("the board is not in front after its commands")
	}
	// Fold All Days: the days' heads, no strip of theirs
	_ = ts.runCommand(cmd("strips.fold"), "")
	for _, r := range ts.shownList().rows {
		if strings.Contains(r.text, "KITCHEN") {
			t.Errorf("folded, a day's strip shows: %q", r.text)
		}
	}
	_ = ts.runCommand(cmd("strips.unfold"), "")
	rowAt(t, ts, "3 INT. KITCHEN")
	_ = ts.runCommand(cmd("strips.close"), "")
	if ts.list != nil {
		t.Error("Close Stripboard left it open")
	}
}

// The Production pane's stages in the terminal, from the rows the
// window's pane draws: Break down's count and rows (a name introduced,
// Not Cast Here with x; a prop tagged in one scene offered in the next,
// tagged there with Enter), the window doing the same; Schedule's count;
// Show Tagged Words underlining the tagged words, and off.
func TestTUIStagesBothFrontEnds(t *testing.T) {
	const script = "INT. BARN - DAY\n\nBEN carries a lamp.\n\nANNA\nHello.\n\nEXT. FIELD - NIGHT\n\nThe lamp goes out.\n\nBEN\nDark.\n"
	w, _ := scriptWindow(t, script)
	p2 := filepath.Join(t.TempDir(), "other.fountain")
	os.WriteFile(p2, []byte(script), 0o644)
	m, ts := tuiOn(t, w.settings, p2)
	m.s.SetSize(100, 40)
	tagNow(t, w, "lamp", 0, "Props")
	ts.ed.Select(strings.Index(script, "lamp"), strings.Index(script, "lamp")+4)
	tagSelectionIn(ts, "Props", "")

	runCmd(w, "production.breakdown")
	if err := ts.runCommand(cmd("production.breakdown"), ""); err != nil {
		t.Fatal(err)
	}
	if l := ts.shownList(); l == nil || !strings.HasSuffix(l.title, w.production.count.Text) {
		t.Fatalf("Break down: the terminal %+v, the window %q", ts.shownList(), w.production.count.Text)
	}
	rowAt(t, ts, "1 BEN (introduced)")
	tuiType(m, "x")
	w.setIntroduced("BEN", 0, false)
	if ws, ts := fmt.Sprint(w.breakdownNow().NotIntroduced), fmt.Sprint(ts.breakdownNow().NotIntroduced); ws != ts || !strings.Contains(ws, "BEN") {
		t.Errorf("Not Cast Here: the window %s, the terminal %s", ws, ts)
	}
	// the field: the lamp offered, tagged with Enter
	field := strings.Count(script[:strings.Index(script, "EXT. FIELD")], "\n")
	ts.goToLine(field)
	w.goToLine(field)
	_ = ts.runCommand(cmd("production.breakdown"), "")
	rowAt(t, ts, T("Tag “%s” here (%s)", "lamp", "Props"))
	tuiType(m, "<Enter>")
	_, bt, ps := w.breakdownNowFound()
	for _, r := range breakdownStageRows(w.breakdownNow(), bt, ps, 1, nil, nil) {
		if r.own == ownTagHere {
			w.tagWordsAs(r.wi, r.wj, r.category)
		}
	}
	if got, want := fmt.Sprint(len(ts.breakdownNow().Tags)), fmt.Sprint(len(w.breakdownNow().Tags)); got != want || want != "2" {
		t.Errorf("Tag Here: the terminal %s tags, the window %s", got, want)
	}

	// Schedule: its count, a day added with a
	runCmd(w, "production.addDay")
	runCmd(w, "production.schedule")
	if err := ts.runCommand(cmd("production.schedule"), ""); err != nil {
		t.Fatal(err)
	}
	tuiType(m, "a")
	if l := ts.shownList(); l == nil || !strings.HasSuffix(l.title, w.production.count.Text) {
		t.Errorf("Schedule: the terminal %+v, the window %q", ts.shownList(), w.production.count.Text)
	}

	// Show Tagged Words: the tags drawn, then not
	if len(ts.tagSpans(false)) != 2 {
		t.Fatalf("the tagged words: %v", ts.tagSpans(false))
	}
	_ = ts.runCommand(cmd("production.showTags"), "")
	if ts.tagSpans(false) != nil || commands().byID["production.showTags"].checked(w) {
		t.Error("Show Tagged Words off: still shown")
	}
}

// Where the Beats Land and Next/Previous Off in both front ends: the
// terminal's list has the window's menu labels, Enter goes to the
// section with its advice, and Next/Previous Off land on the same lines
// with the same status.
func TestTUIBeatsBothFrontEnds(t *testing.T) {
	var b strings.Builder
	b.WriteString("Title: X\n\n# Act One\n\nINT. A - DAY\n\n")
	for range 120 {
		b.WriteString("Anna waits and waits, a long line of action here.\n\n")
	}
	b.WriteString("# Midpoint\n\nINT. B - DAY\n\nHi.\n\n# Act Three\n\nINT. C - DAY\n\nBye.\n")
	script := b.String()
	w, _ := scriptWindow(t, script)
	p := filepath.Join(t.TempDir(), "beats.fountain")
	os.WriteFile(p, []byte(script), 0o644)
	m, ts := tuiOn(t, w.settings, p)
	m.s.SetSize(120, 40)

	waitFor(t, "the beats layout", func() bool { _, _, ok := w.beatPlaces(); return ok })
	menu := w.beatsMenu()
	if err := ts.runCommand(cmd("revision.beats"), ""); err != nil {
		t.Fatal(err)
	}
	l := ts.shownList()
	if l == nil || len(l.rows) < 3 {
		t.Fatalf("Where the Beats Land list: %+v", l)
	}
	for i := range 3 {
		if l.rows[i].text != menu.Items[i].Label {
			t.Errorf("row %d: terminal %q, window %q", i, l.rows[i].text, menu.Items[i].Label)
		}
	}
	// Enter on Midpoint goes there with the same status
	rowAt(t, ts, "⚑ Midpoint")
	tuiType(m, "<Enter>")
	menu.Items[1].Action()
	tLine, _ := ts.ed.Buffer().Position(ts.ed.CursorOffset())
	if tLine != w.scriptCursorLine() || ts.status != w.statusLabel.Text {
		t.Errorf("Midpoint: terminal line %d (%q), window line %d (%q)", tLine, ts.status, w.scriptCursorLine(), w.statusLabel.Text)
	}
	// Next Off and Previous Off
	ts.goToLine(0)
	w.goToLine(0)
	if err := ts.runCommand(cmd("revision.nextOff"), ""); err != nil {
		t.Fatal(err)
	}
	runCmd(w, "revision.nextOff")
	tLine, _ = ts.ed.Buffer().Position(ts.ed.CursorOffset())
	if tLine != w.scriptCursorLine() || ts.status != w.statusLabel.Text {
		t.Errorf("Next Off: terminal line %d (%q), window line %d (%q)", tLine, ts.status, w.scriptCursorLine(), w.statusLabel.Text)
	}
	if err := ts.runCommand(cmd("revision.previousOff"), ""); err != nil {
		t.Fatal(err)
	}
	runCmd(w, "revision.previousOff")
	tLine, _ = ts.ed.Buffer().Position(ts.ed.CursorOffset())
	if tLine != w.scriptCursorLine() || ts.status != w.statusLabel.Text {
		t.Errorf("Previous Off: terminal line %d (%q), window line %d (%q)", tLine, ts.status, w.scriptCursorLine(), w.statusLabel.Text)
	}
}

// Edit Relations File in both front ends: a bad history.toml is refused
// and stays open, a valid edit renames the version and updates both
// history.toml and drafts.json.
func TestTUIEditHistoryBothFrontEnds(t *testing.T) {
	const script = "INT. ROOM - DAY\n\nHi.\n"
	w, _ := scriptWindow(t, script)
	p := filepath.Join(t.TempDir(), "rel.fountain")
	if err := os.WriteFile(p, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	m, ts := tuiOn(t, w.settings, p)
	m.s.SetSize(100, 40)
	if err := ts.runCommand(cmd("file.saveDraft"), "First"); err != nil {
		t.Fatal(err)
	}
	// save the same version in the window
	var wDone bool
	w.addDraftLike(versions.Version{Name: "First", Kind: versions.KindDraft}, false, func(_ versions.Version, _ bool, err error) {
		if err != nil {
			t.Fatal(err)
		}
		wDone = true
	})
	waitFor(t, "window version", func() bool { return wDone })

	// terminal: open Edit Relations File, make a bad line -> refused, then fix to "Renamed" -> saved
	if err := ts.runCommand(cmd("versions.editHistory"), ""); err != nil {
		t.Fatal(err)
	}
	rowAt(t, ts, "name")
	tuiType(m, "<Enter>")
	ts.line.text = []rune(`name = "unclosed`)
	ts.line.cur = len(ts.line.text)
	tuiType(m, "<Enter>")
	tuiType(m, "s")
	if ts.list == nil {
		t.Fatal("invalid history.toml closed the editor")
	}
	tuiType(m, "<Enter>")
	ts.line.text = []rune(`name = "Renamed"`)
	ts.line.cur = len(ts.line.text)
	tuiType(m, "<Enter>")
	tuiType(m, "s")
	if ts.list != nil || ts.status != T("history.toml saved") {
		t.Fatalf("after save: list=%v status=%q", ts.list != nil, ts.status)
	}

	// window: saveHistoryText does the same rename
	wData, err := historyFileText(w.extrasHome())
	if err != nil {
		t.Fatal(err)
	}
	wSaved := false
	saveHistoryText(w, []byte(strings.Replace(string(wData), `"First"`, `"Renamed"`, 1)), func(err error) {
		if err != nil {
			t.Fatal(err)
		}
		wSaved = true
	})
	waitFor(t, "window history saved", func() bool { return wSaved })

	th, err := ts.historyNow()
	if err != nil {
		t.Fatal(err)
	}
	wh, err := w.historyNow()
	if err != nil {
		t.Fatal(err)
	}
	if len(th.Versions) != 1 || th.Versions[0].Name != "Renamed" || wh.Versions[0].Name != "Renamed" {
		t.Errorf("versions: terminal %+v, window %+v", th.Versions, wh.Versions)
	}
}

// Merge Changes… with a PDF, Import as Version… and Add a Document… in
// both front ends: the PDF is kept as a received version and its change
// offered to merge; Import as Version imports a copy on their line; Add
// a Document keeps a prose file as a document beside the script.
func TestTUIImportVersionAndMergePDFBothFrontEnds(t *testing.T) {
	base := longRevScript()
	theirs := strings.Replace(base, "Dry at last.", "Dry at last, and warm.", 1)
	dir := t.TempDir()

	// 1. Merge Changes with a PDF
	w, _ := scriptWindow(t, base)
	pdfPath := filepath.Join(dir, "office.pdf")
	if err := exportAs(theirs, pdfPath, "pdf", w.layoutJob()); err != nil {
		t.Fatal(err)
	}
	scriptPath := filepath.Join(dir, "script.fountain")
	if err := os.WriteFile(scriptPath, []byte(base), 0o644); err != nil {
		t.Fatal(err)
	}
	m, ts := tuiOn(t, w.settings, scriptPath)
	m.s.SetSize(120, 40)

	if err := ts.runCommand(cmd("file.mergeChanges"), pdfPath); err != nil {
		t.Fatal(err)
	}
	if ts.list == nil || !strings.Contains(ts.status, "kept as a version") {
		t.Fatalf("mergePDF: list=%v status=%q", ts.list != nil, ts.status)
	}
	th, err := ts.historyNow()
	if err != nil || len(th.Versions) != 1 || !th.Versions[0].Received || th.Versions[0].Name != "office" {
		t.Fatalf("terminal PDF version: %+v err=%v", th, err)
	}
	// take and merge their change in the terminal
	rowAt(t, ts, "[Leave]")
	tuiType(m, "tm")
	if !strings.Contains(ts.ed.Text(), "and warm") {
		t.Errorf("merged PDF text did not take their change: %q", ts.ed.Text())
	}

	// window does the same PDF merge
	w.mergePDF(pdfPath)
	waitFor(t, "window mergePDF", func() bool { return w.compare != nil && w.compare.merge != nil && w.compare.merge.M != nil })
	wh := mustHistory(t, w)
	if len(wh.Versions) != 1 || wh.Versions[0].Name != th.Versions[0].Name {
		t.Errorf("PDF versions differ: terminal %+v, window %+v", th.Versions[0], wh.Versions)
	}

	// 2. Import as Version (.fountain) and 3. Add a Document (.md)
	copyPath := filepath.Join(dir, "notes_draft.fountain")
	if err := os.WriteFile(copyPath, []byte(theirs), 0o644); err != nil {
		t.Fatal(err)
	}
	synPath := filepath.Join(dir, "synopsis.md")
	if err := os.WriteFile(synPath, []byte("# Synopsis\n\nA short story about a barn.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ts.runCommand(cmd("versions.import"), copyPath); err != nil {
		t.Fatal(err)
	}
	tuiType(m, "i")
	if ts.list != nil || !strings.Contains(ts.status, "version imported") {
		t.Fatalf("Import as Version: list=%v status=%q", ts.list != nil, ts.status)
	}
	if err := ts.runCommand(cmd("versions.addDocument"), synPath); err != nil {
		t.Fatal(err)
	}
	tuiType(m, "i")
	if ts.list != nil || !strings.Contains(ts.status, "a document of its own") {
		t.Fatalf("Add a Document: list=%v status=%q", ts.list != nil, ts.status)
	}
	th, err = ts.historyNow()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(th.Versions, func(d versions.Version) bool { return d.Name == "notes_draft" && d.Received }) {
		t.Errorf("imported version missing: %+v", th.Versions)
	}
	if len(th.DocumentIDs()) != 1 {
		t.Errorf("added document missing: %+v", th.DocumentIDs())
	}
}

// Expand/Shrink Selection, Character Note, New from Structure, Start
// Screenplay from Source, Export Storyboard Timeline (OTIO) and Add to
// My Settings in both front ends.
func TestTUIExtraCommandsBothFrontEnds(t *testing.T) {
	const script = "INT. BARN - DAY\n\nANNA\nHello.\nStill here.\n\nBEN\nHi.\n"
	w, _ := scriptWindow(t, script)
	dir := t.TempDir()
	p := filepath.Join(dir, "s.fountain")
	if err := os.WriteFile(p, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	m, ts := tuiOn(t, w.settings, p)
	m.s.SetSize(100, 40)

	// 1. Expand and Shrink Selection
	pos := strings.Index(script, "Hello.")
	w.textEditor.SetCursorOffset(pos)
	ts.ed.SetCursorOffset(pos)
	for range 3 {
		runCmd(w, "structure.expand")
		if err := ts.runCommand(cmd("structure.expand"), ""); err != nil {
			t.Fatal(err)
		}
		ws, we := w.textEditor.Buffer().Selection()
		tsS, tsE := ts.ed.Buffer().Selection()
		if ws != tsS || we != tsE {
			t.Fatalf("expand: window [%d,%d], terminal [%d,%d]", ws, we, tsS, tsE)
		}
	}
	runCmd(w, "structure.shrink")
	if err := ts.runCommand(cmd("structure.shrink"), ""); err != nil {
		t.Fatal(err)
	}
	ws, we := w.textEditor.Buffer().Selection()
	tsS, tsE := ts.ed.Buffer().Selection()
	if ws != tsS || we != tsE {
		t.Fatalf("shrink: window [%d,%d], terminal [%d,%d]", ws, we, tsS, tsE)
	}

	// 2. Character Note
	if err := ts.runCommand(cmd("chars.note"), "BEN"); err != nil {
		t.Fatal(err)
	}
	ts.line.text = []rune("The neighbour")
	ts.line.cur = len(ts.line.text)
	tuiType(m, "<Enter>")
	writeCharEntryIn(w, "BEN", "BEN", nil, func(e *charEntry) { e.Note = "The neighbour" })
	if ts.ed.Text() != w.textEditor.Text() || !strings.Contains(ts.ed.Text(), "BEN: The neighbour") {
		t.Errorf("chars.note:\nterminal: %q\nwindow:   %q", ts.ed.Text(), w.textEditor.Text())
	}

	// 3. Export Storyboard Timeline (OTIO)
	boardScript := "INT. BARN - DAY\n\n[[board: shot1.png | 3s | Wide shot]]\n\nRain falls.\n"
	bp := filepath.Join(dir, "boards.fountain")
	os.WriteFile(bp, []byte(boardScript), 0o644)
	_, tsB := tuiOn(t, w.settings, bp)
	otioPath := filepath.Join(dir, "out.otio")
	if err := tsB.runCommand(cmd("file.exportBoards"), otioPath); err != nil {
		t.Fatal(err)
	}
	gotOTIO, err := os.ReadFile(otioPath)
	if err != nil {
		t.Fatal(err)
	}
	_, wantOTIO, wantN := boardTimelineData(&tsB.docFile, boardScript, nil, nil, tsB.frameURLFor, printedCount{}, false)
	if wantN != 1 || string(gotOTIO) != string(wantOTIO) {
		t.Errorf("exportBoards: n=%d, mismatch", wantN)
	}

	// 4. New from Structure
	tsB.hasChanges = false
	if err := tsB.runCommand(cmd("file.newStructure"), ""); err != nil {
		t.Fatal(err)
	}
	mB := newTUITerm(m.s, tsB)
	rowAt(t, tsB, "Three Acts")
	tuiType(mB, "<Enter>")
	three, _ := templateNamed("Three Acts")
	w.hasChanges = false
	w.newFromStructure(three)
	if tsB.ed.Text() != w.textEditor.Text() {
		t.Errorf("newStructure text differs")
	}

	// 5. Start Screenplay from Source (on a Markdown doc)
	mdPath := filepath.Join(dir, "novel.md")
	const novel = "# My Novel\n\n## Chapter One\n\nRain falls on the barn.\n"
	os.WriteFile(mdPath, []byte(novel), 0o644)
	_, tsM := tuiOn(t, w.settings, mdPath)
	if err := tsM.runCommand(cmd("file.startScreenplay"), ""); err != nil {
		t.Fatal(err)
	}
	if tsM.markdown || !strings.Contains(tsM.ed.Text(), "# Chapter One") || tsM.sourceRef().Origin == sourceNone {
		t.Errorf("startScreenplay: md=%v src=%+v text=%q", tsM.markdown, tsM.sourceRef(), tsM.ed.Text())
	}

	// 6. Add to My Settings (none carried)
	if err := tsM.runCommand(cmd("file.addSettings"), ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tsM.status, "nothing") {
		t.Errorf("addSettings status: %q", tsM.status)
	}
}
