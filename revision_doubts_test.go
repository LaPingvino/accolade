// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
)

// The Revision tab steps through the import notes with the rest, in the
// script's order, from the word in doubt; Show > Import leaves them out;
// Keep keeps the reading and Take an alternative, each one undo step;
// Dismiss and Edit leave them to Take and Keep.
func TestRevisionImportNotes(t *testing.T) {
	text := ruleScript() + "\nBye. [[todo: call Bram]]\n"
	w, _ := scriptWindow(t, text)
	w.textEditor.SetCursorOffset(0)
	var kinds []openKind
	var at []int
	for range 3 {
		w.stepOpen(1)
		items := w.shownOpenItems()
		i := currentOpen(items, w.textEditor.CursorOffset())
		if i < 0 {
			t.Fatal("Next stopped on no item")
		}
		kinds = append(kinds, items[i].Kind)
		at = append(at, w.textEditor.CursorOffset())
	}
	if kinds[0] != openImport || kinds[1] != openImport || kinds[2] != openTodo {
		t.Fatalf("stepped: %v", kinds)
	}
	rs := []rune(text)
	if got := string(rs[at[0] : at[0]+4]); got != "jews" {
		t.Errorf("Next put the cursor before %q, not on the reading", got)
	}
	w.textEditor.SetCursorOffset(at[0])
	if got := w.revisionReadout(); got != "Import 1/3" {
		t.Errorf("readout %q", got)
	}
	// Show > Import: off, they are passed over
	w.toggleImports()
	w.textEditor.SetCursorOffset(0)
	w.stepOpen(1)
	if items := w.shownOpenItems(); items[currentOpen(items, w.textEditor.CursorOffset())].Kind != openTodo {
		t.Error("a hidden import note stepped to")
	}
	if e := w.cmdEnv(); e.rev.doubt {
		t.Error("Take and Keep on a hidden import note")
	}
	w.toggleImports()
	// the cursor on the first: Take and Keep, not Dismiss or Edit
	w.textEditor.SetCursorOffset(at[0] + 1)
	e := w.cmdEnv()
	if !e.rev.doubt || !e.rev.keepable || e.rev.dismissable || e.rev.notes {
		t.Fatalf("on an import note: %+v", e.rev)
	}
	if got := w.keepNamed(); got != "Keep “jews”" {
		t.Errorf("Keep named %q", got)
	}
	m := w.takeMenu()
	if len(m.Items) != 2 || m.Items[0].Label != "Take “Jews”" || !strings.Contains(m.Items[1].Label, "All Like It") {
		var ls []string
		for _, it := range m.Items {
			ls = append(ls, it.Label)
		}
		t.Fatalf("Take's menu: %q", ls)
	}
	w.editCurrent()
	w.dismissCurrent()
	if w.textEditor.Text() != text {
		t.Fatal("Edit or Dismiss changed an import note")
	}
	// Keep: the reading stays, its note goes; one undo step
	cmd("revision.keep").run(w)
	got := w.textEditor.Text()
	if !strings.HasPrefix(got, "INT. HARBOUR - NIGHT\n\nThe jews of the town") || strings.Count(got, "[[import ") != 1 {
		t.Fatalf("Keep: %q", got)
	}
	w.undo()
	if w.textEditor.Text() != text {
		t.Fatalf("Keep not one undo step: %q", w.textEditor.Text())
	}
	// Take: the alternative in its place
	w.textEditor.SetCursorOffset(at[0] + 1)
	w.takeMenu().Items[0].Action()
	got = w.textEditor.Text()
	if !strings.HasPrefix(got, "INT. HARBOUR - NIGHT\n\nThe Jews of the town") || strings.Count(got, "[[import ") != 1 {
		t.Fatalf("Take: %q", got)
	}
	w.undo()
	if w.textEditor.Text() != text {
		t.Fatalf("Take not one undo step: %q", w.textEditor.Text())
	}
	// Keep Reading, the palette's and :keep-reading
	w.textEditor.SetCursorOffset(at[1])
	cmd("revision.keepReading").run(w)
	if got := w.textEditor.Text(); strings.Count(got, "[[import ") != 1 || !strings.Contains(got, "The jews of Riga") {
		t.Fatalf("Keep Reading: %q", got)
	}
	// the Notes pane does not list them: the Import Notes pane does
	for _, it := range w.openItems() {
		if it.Kind == openImport {
			t.Error("the Notes pane lists an import note")
		}
	}
}

// The Revision tab with import notes, the cursor on one, fits at 1000 px
// (TestRibbonFitsDesktop's script has none), and has Take, Keep, Show >
// Import and the Import Notes pane.
func TestRevisionImportNotesFit(t *testing.T) {
	holdUI(t)
	text := ruleScript()
	w := suggestWindow(t, text)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1000, 700))
	r.selectTab("Revision")
	w.textEditor.SetCursorOffset(len([]rune(text[:strings.Index(text, "jews")])))
	r.refresh()
	w.fyneWindow.Canvas().Capture()
	if room, got := r.groups.Size().Width, r.groupBox.MinSize().Width; got > room {
		t.Errorf("the Revision tab %v wide, more than %v", got, room)
	}
	for _, id := range []string{"revision.keep", "revision.take", "revision.show.import", "edit.importNotes"} {
		bs := r.byID[id]
		if len(bs) == 0 {
			t.Errorf("no %s on the Revision tab", id)
			continue
		}
		if bs[0].disabled {
			t.Errorf("%s greyed on an import note", id)
		}
	}
}

// With the cursor on an import note, the palette finds Take, Keep
// Reading and Show Import Notes by the words one would type.
func TestReachImportNoteActions(t *testing.T) {
	text := ruleScript()
	w, _ := scriptWindow(t, text)
	w.textEditor.SetCursorOffset(len([]rune(text[:strings.Index(text, "jews")])))
	for _, c := range []struct{ query, id string }{
		{"take alternative", "revision.take"}, {"other reading", "revision.take"}, {"take jews", "revision.take"},
		{"keep reading", "revision.keepReading"}, {"keep as read", "revision.keepReading"},
		{"step through import notes", "revision.show.import"}, {"next import note", "revision.show.import"},
		{"import notes", "edit.importNotes"},
	} {
		m := paletteMatches(w.paletteEntries(w.cmdEnv()), c.query)
		found := false
		var got []string
		for i := 0; i < len(m) && i < 3; i++ {
			got = append(got, m[i].label)
			found = found || m[i].c.id == c.id
		}
		if !found {
			t.Errorf("%q offers %q, not %s", c.query, got, c.id)
		}
	}
}

// Off a note, the palette still finds Take: its menu has the Import
// Notes pane.
func TestReachTakeOffNote(t *testing.T) {
	w, _ := scriptWindow(t, ruleScript())
	w.textEditor.SetCursorOffset(0)
	m := paletteMatches(w.paletteEntries(w.cmdEnv()), "take alternative")
	if len(m) == 0 || m[0].c.id != "revision.take" {
		t.Fatalf("off a note, \"take alternative\" offers %d, not Take", len(m))
	}
}

// The readout is short ("Revision 125/240", large: the kind over the
// count), so that the Revision tab fits at 1000 px with two- and
// three-digit counts of every kind it steps through (460 import notes
// is an ordinary PDF), and four-digit ones as it is now (past that the
// groups scroll, as at any narrow width).
func TestRevisionReadoutFits(t *testing.T) {
	holdUI(t)
	many := func(n int, head, one, tail string) string {
		var b strings.Builder
		b.WriteString(head)
		for range n {
			b.WriteString(one)
		}
		return b.String() + tail
	}
	kinds := []struct {
		name    string
		text    func(n int) string
		version func(n int) string // a version to step through the differences from (revision_diffs.go)
	}{
		{"To do", func(n int) string { return many(n, "", "INT. HARBOUR - NIGHT\n\nRain. [[todo: call Bram]]\n\n", "") }, nil},
		{"Note", func(n int) string { return many(n, "", "INT. HARBOUR - NIGHT\n\nRain. [[the boat is late]]\n\n", "") }, nil},
		{"Cut", func(n int) string {
			return many(n, "INT. HARBOUR - NIGHT\n\nRain.\n\n", "/* EXT. QUAY - NIGHT\n\nGone.\n*/\n\n", "")
		}, nil},
		{"Beat", func(n int) string { return many(n, "", "= Anna waits for a letter.\n\n", "") }, nil},
		{"Unsorted", func(n int) string {
			return many(n, "INT. HARBOUR - NIGHT\n\nRain.\n\n/* Notes\n\n", "An idea for later.\n\n", "*/\n")
		}, nil},
		{"Revision", func(n int) string {
			return many(n, "", "INT. HARBOUR - NIGHT\n\nRain. [[revision: tighten this]]\n\n", "")
		}, nil},
		{"Check", func(n int) string { return many(n, "", "INT. HARBOUR\n\nRain.\n\n", "") }, nil},
		{"Import", func(n int) string { return many(n/2, "", ruleScript()+"\n", "") }, nil},
		{"Change", func(n int) string { _, now := bigDiffScript(n); return now }, func(n int) string { v, _ := bigDiffScript(n); return v }},
	}
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1000, 700))
	r.selectTab("Revision")
	for _, k := range kinds {
		for _, n := range []int{42, 460, 1250} {
			w.textEditor.SetText(k.text(n))
			if k.version != nil {
				w.startDiffs("v1", "", "First Draft", k.version(n), false, nil)
			} else {
				w.stopDiffs()
			}
			var of []openItem
			for _, it := range w.shownOpenItems() {
				if it.Kind.String() == k.name {
					of = append(of, it)
				}
			}
			if len(of) < n {
				t.Fatalf("%s: %d items, want %d", k.name, len(of), n)
			}
			last := of[len(of)-1] // the widest count: its own number
			w.textEditor.SetCursorOffset(last.Start)
			r.refresh()
			w.fyneWindow.Canvas().Capture()
			got := w.revisionReadout()
			if !strings.HasPrefix(got, k.name+" ") || !strings.Contains(got, "/") {
				t.Errorf("readout %q, of a %s", got, k.name)
			}
			room, width := r.groups.Size().Width, r.groupBox.MinSize().Width
			switch {
			case width > room: // four digits too
				t.Errorf("%s: the Revision tab %v wide, more than %v", got, width, room)
			case testing.Verbose():
				t.Logf("%-20s %4.0f of %4.0f", got, width, room)
			}
		}
	}
}
