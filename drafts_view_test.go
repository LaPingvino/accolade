// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/versions"

	"github.com/LaPingvino/lexington/scriptdiff"
)

const draftScriptOld = `INT. KITCHEN - DAY

Bram cooks.

BRAM
Dinner's ready.

EXT. GARDEN - NIGHT

Rain falls on the roses.

INT. SHED - DAY

Tom waits by the door.
`

const draftScriptNew = `INT. KITCHEN - DAY

Bram cooks a stew, slowly.

BRAM
Dinner's ready.

INT. SHED - DAY

Tom waits by the door.

TOM
Who's there?
`

// draftsShotWindow is a window with Script.accolade open, two drafts in
// it, and the script changed since.
func draftsShotWindow(t *testing.T, size fyne.Size) *MainWindow {
	t.Helper()
	w := draftsWindow(t)
	p := filepath.Join(t.TempDir(), "Script.accolade")
	os.WriteFile(p, makeZip(t, bundleItems("Script.textbundle/")), 0o644)
	if err := w.LoadFile(p); err != nil {
		t.Fatal(err)
	}
	w.fyneWindow.Resize(size)
	w.textEditor.SetText(draftScriptOld)
	saveDraftNow(t, w, "First draft")
	w.textEditor.SetText(draftScriptOld + "\nTOM\nHello?\n")
	saveDraftNow(t, w, "For Anna")
	w.textEditor.SetText(draftScriptNew)
	return w
}

// versionsNewestFirst are the store's versions, newest first (as the
// Versions view and Compare list them).
func versionsNewestFirst(t *testing.T, w *MainWindow) []versions.Version {
	t.Helper()
	ds := draftsOf(t, w)
	slices.Reverse(ds)
	return ds
}

// The Versions view lists the versions newest first, the newest chosen,
// its buttons on; Compare with Now compares; Versions > Save Version…
// and Versions… are in the menu.
func TestVersionsView(t *testing.T) {
	w := draftsShotWindow(t, fyne.NewSize(1100, 700))
	w.showVersions()
	vv := w.versions
	if vv == nil || w.mid.shown != "versions" {
		t.Fatalf("the Versions view is not in front (%q)", w.mid.shown)
	}
	if len(vv.rows) != 2 || vv.rows[0].Name != "For Anna" || vv.selected != 0 {
		t.Fatalf("versions %+v, selected %d", vv.rows, vv.selected)
	}
	if vv.compare.Disabled() || vv.continueBtn.Disabled() || vv.open.Disabled() || vv.details.Disabled() {
		t.Error("buttons off with a version chosen")
	}
	if got := vv.describe(vv.rows[0]); !strings.Contains(got, "saved") || !strings.Contains(got, "based on First draft") {
		t.Errorf("second line %q", got)
	}
	// Compare with Now: the newest with the script now
	test.Tap(vv.compare)
	cv := w.compare
	if cv == nil || w.mid.shown != "compare" {
		t.Fatal("Compare with Now did not compare")
	}
	removed, added, changed := scriptdiff.Count(cv.rows)
	if removed != 3 || added != 1 || changed != 1 {
		t.Errorf("cut %d added %d changed %d", removed, added, changed)
	}
	if !strings.Contains(cv.summary.Text, "3 scenes changed") {
		t.Errorf("summary %q", cv.summary.Text)
	}
	// two versions
	cv.from.SetSelected(cv.labelOf(vv.rows[1].ID))
	cv.to.SetSelected(cv.labelOf(vv.rows[0].ID))
	if removed, added, changed := scriptdiff.Count(cv.rows); removed != 0 || added != 1 || changed != 0 {
		t.Errorf("versions: cut %d added %d changed %d", removed, added, changed)
	}
	cv.to.SetSelected(cv.labelOf(vv.rows[1].ID))
	if cv.summary.Text != "The same, word for word." {
		t.Errorf("the same: %q", cv.summary.Text)
	}
	// Open: read only, in a middle tab
	w.showVersions()
	test.Tap(vv.open)
	if w.mid.shown != "version" || w.versionText == nil || w.versionText.d.ID != vv.rows[0].ID {
		t.Errorf("Open: %q in front", w.mid.shown)
	}
	// in the menu
	found := 0
	for _, it := range w.fyneWindow.MainMenu().Items {
		for _, m := range it.Items {
			if it.Label == "Versions" && (m.Label == "Save Version…" || m.Label == "Versions…" || m.Label == "Record as Sent Out…") {
				found++
			}
		}
	}
	if found != 3 {
		t.Error("no Versions > Save Version…, Record as Sent Out… and Versions…")
	}
}

// On a phone the view fits, the compare (a middle tab) too, one under the other.
func TestVersionsViewPhone(t *testing.T) {
	w := draftsShotWindow(t, fyne.NewSize(380, 800))
	w.showVersions()
	if got := w.versions.box.MinSize().Width; got > 380 {
		t.Errorf("the Versions view is %v wide", got)
	}
	ds := versionsNewestFirst(t, w)
	cv := showCompare(w, ds, ds[0].ID, nowID)
	if !cv.narrow {
		t.Error("not narrow")
	}
	if w.mid.shown != "compare" || cv.box.MinSize().Width > 380 { // a middle tab, as narrow as the phone
		t.Errorf("compare in front %q, %v wide", w.mid.shown, cv.box.MinSize().Width)
	}
	for _, o := range cv.body.Objects {
		if b, ok := o.(*diffRowBox); ok {
			o = b.body
		}
		if _, ok := o.(*widget.RichText); ok {
			return // one under the other
		}
	}
	t.Error("no row one under the other on a phone")
}

// The Save Version dialog saves under the name typed.
func TestSaveDraftDialog(t *testing.T) {
	w := draftsShotWindow(t, fyne.NewSize(1100, 700))
	w.showSaveDraft()
	top := w.fyneWindow.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("no dialog")
	}
	entry := findEntry(top)
	if entry == nil {
		t.Fatal("no name field")
	}
	entry.SetText("Third")
	entry.OnSubmitted("Third")
	if ds := draftsOf(t, w); len(ds) != 3 || ds[2].Name != "Third" {
		t.Errorf("drafts %+v", ds)
	}
}

func findEntry(o fyne.CanvasObject) *widget.Entry {
	switch x := o.(type) {
	case *widget.Entry:
		return x
	case *fyne.Container:
		for _, c := range x.Objects {
			if e := findEntry(c); e != nil {
				return e
			}
		}
	case fyne.Widget:
		for _, c := range test.WidgetRenderer(x).Objects() {
			if e := findEntry(c); e != nil {
				return e
			}
		}
	}
	return nil
}

// TestDraftsScreenshots renders Drafts… and Compare at a desktop's size
// and a phone's (SHOT_DIR as in screenshot_test.go).
func TestDraftsScreenshots(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render screenshots")
	}
	os.MkdirAll(dir, 0o755)
	shot := func(w *MainWindow, name string) {
		w.fyneWindow.Content().Refresh()
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, w.fyneWindow.Canvas().Capture())
		f.Close()
	}
	for _, size := range []struct {
		name string
		size fyne.Size
	}{{"wide", fyne.NewSize(1100, 700)}, {"phone", fyne.NewSize(380, 800)}} {
		w := draftsShotWindow(t, size.size)
		w.showVersions()
		shot(w, "versions-"+size.name+".png")
		ds := versionsNewestFirst(t, w)
		showCompare(w, ds, ds[0].ID, nowID)
		shot(w, "compare-"+size.name+".png")
		// Merge Changes…: a copy of For Anna, changed elsewhere
		theirs := strings.NewReplacer("Bram cooks.", "Bram cooks soup.", "Rain falls on the roses.", "Rain falls on the dead roses.",
			"Tom waits by the door.", "Tom waits by the open door.").Replace(draftScriptOld+"\nTOM\nHello?\n") +
			"\nEXT. ROAD - NIGHT\n\nA car passes.\n"
		p := filepath.Join(t.TempDir(), "anna.fountain")
		os.WriteFile(p, []byte(theirs), 0o644)
		oc, err := w.readOutside(p)
		if err != nil {
			t.Fatal(err)
		}
		cv := showMerge(w, ds, ds[0].ID, oc)
		if len(cv.changeIDs) > 1 {
			cv.choose(cv.changeIDs[1], versions.ChoiceTake)
		}
		shot(w, "merge-"+size.name+".png")
		cv.step(1)
		cv.step(1)
		shot(w, "merge-"+size.name+"-2.png")
	}
}

// A copy retyped compares as the same text: its changes of form (case,
// a heading's dash, a scene number) and of the outline (a synopsis
// added) counted in the summary, its scenes not shown as changed.
func TestCompareFormAndOutline(t *testing.T) {
	w := draftsShotWindow(t, fyne.NewSize(1100, 700))
	w.showVersions()
	test.Tap(w.versions.compare)
	cv := w.compare
	h := cv.headingTest(false)
	old := "INT – KITCHEN - DAY #1#\n\nBRAM cooks a stew.\n\n.EXT – GARDEN - NIGHT\n\nRain falls.\n"
	retyped := "INT. KITCHEN - DAY\n\n= Bram cooks.\n\nBram cooks a stew.\n\nEXT. GARDEN - NIGHT\n\nRain falls.\n"
	cv.render(scriptdiff.Diff(scriptdiff.Split(old, h), scriptdiff.Split(retyped, h)))
	if want := "The text is the same. Outline: 1 element cut, added or changed. 3 elements the same but for case, punctuation, spacing or notes."; cv.summary.Text != want {
		t.Errorf("retyped: %q", cv.summary.Text)
	}
	changed := strings.Replace(retyped, "Rain falls.", "Rain falls hard.", 1)
	cv.render(scriptdiff.Diff(scriptdiff.Split(old, h), scriptdiff.Split(changed, h)))
	if !strings.HasPrefix(cv.summary.Text, "1 scene changed: 0 elements cut, 0 elements added, 1 element changed.") || len(cv.titles) != 1 || cv.titles[0] != "EXT. GARDEN - NIGHT" {
		t.Errorf("changed: %q, scenes shown %q", cv.summary.Text, cv.titles)
	}
}

// Line by line (git diff's way) or inline, word by word (the default):
// the view's check and the command toggle it, remembered.
func TestCompareLineByLine(t *testing.T) {
	w := draftsShotWindow(t, fyne.NewSize(1100, 700))
	w.showVersions()
	test.Tap(w.versions.compare)
	cv := w.compare
	if w.compareByLine() || cv.byLine.Checked {
		t.Fatal("line by line at first")
	}
	test.Tap(cv.byLine)
	if !w.compareByLine() || !w.settings.GetBoolean(compareLinesPref) {
		t.Error("the check did not remember line by line")
	}
	h := cv.headingTest(false)
	cv.render(scriptdiff.Diff(scriptdiff.Split("INT. A - DAY\n\nANNA\n(softly)\nHello there.\n", h), scriptdiff.Split("INT. A - DAY\n\nANNA\nHello there, Tom.\n", h)))
	if len(cv.titles) != 1 {
		t.Errorf("scenes shown %q", cv.titles)
	}
	compareByLineCommand().run(w)
	if w.compareByLine() || cv.byLine.Checked {
		t.Error("the command did not turn it off")
	}
}

// A row brought in front says its change in a phrase, under the summary
// and in the status bar; a screen reader has it with the row.
func TestCompareChangeNote(t *testing.T) {
	w := draftsShotWindow(t, fyne.NewSize(1100, 700))
	w.showVersions()
	test.Tap(w.versions.compare)
	cv := w.compare
	h := cv.headingTest(false)
	cv.render(scriptdiff.Diff(scriptdiff.Split("INT. A - DAY\n\nLidia waits by the door.\n", h), scriptdiff.Split("INT. A - DAY\n\nLydia waits by the door.\n", h)))
	var box *diffRowBox
	for _, o := range cv.body.Objects {
		if b, ok := o.(*diffRowBox); ok {
			box = b
		}
	}
	if box == nil {
		t.Fatal("no row to bring in front")
	}
	test.Tap(box)
	if want := "“Lidia” → “Lydia”"; cv.note.Text != want || !cv.note.Visible() || w.statusText() != want {
		t.Errorf("note %q, status %q", cv.note.Text, w.statusText())
	}
	if got := fyne.AccessibleLabel(box); !strings.HasPrefix(got, "“Lidia” → “Lydia”: Lydia waits") {
		t.Errorf("accessible label %q", got)
	}
	for _, c := range []struct{ o, n, want string }{
		{"LIDIA waits.", "Lidia waits.", "Case only"},
		{"Lidia waits by the door.", "Lidia waits by the old red door.", "2 words added: “old red”"},
		{"Lidia waits by the door at noon.", "Lydia waits by the door at night.", "2 words cut, 2 words added"},
	} {
		if got := changePhrase(scriptdiff.Diff(scriptdiff.Split(c.o, nil), scriptdiff.Split(c.n, nil))[0]); got != c.want {
			t.Errorf("%q → %q: %q", c.o, c.n, got)
		}
	}
}

// A document beside the script compares as aligned too, Markdown's
// headings its sections, and line by line when asked.
func TestCompareDocumentAligned(t *testing.T) {
	w := draftsShotWindow(t, fyne.NewSize(1100, 700))
	w.showVersions()
	test.Tap(w.versions.compare)
	cv := w.compare
	cv.doc = "notes.md"
	h := cv.headingTest(false)
	old := "# Ideas\n\nThe *storm* comes at night.\n\nANNA leaves.\n\n## Later\n\nShe returns.\n"
	new := "## Ideas\n\nThe storm comes at night.\n\nAnna leaves.\n\n## Later\n\nShe returns home.\n"
	cv.byLine.SetChecked(true)
	cv.render(scriptdiff.Diff(scriptdiff.Split(old, h), scriptdiff.Split(new, h)))
	if !strings.HasPrefix(cv.summary.Text, "1 section changed: 0 elements cut, 0 elements added, 1 element changed.") || len(cv.titles) != 1 || cv.titles[0] != "## Later" {
		t.Errorf("document: %q, sections shown %q", cv.summary.Text, cv.titles)
	}
}
