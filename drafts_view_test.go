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

	"github.com/LaPingvino/accolade/internal/scriptdiff"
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
func versionsNewestFirst(t *testing.T, w *MainWindow) []savedDraft {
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
			cv.choose(cv.changeIDs[1], choiceTake)
		}
		shot(w, "merge-"+size.name+".png")
		cv.step(1)
		cv.step(1)
		shot(w, "merge-"+size.name+"-2.png")
	}
}
