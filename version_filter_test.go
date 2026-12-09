// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/LaPingvino/lexington/versions"
)

// A version is found by its name, who it is from, its colour (in the
// interface's language too) and its date; every word typed must match.
func TestVersionHaystack(t *testing.T) {
	d := versions.Version{Name: "Pilot template", From: "Anna (producer)", To: "Studio", Colour: "Blue",
		Date: time.Date(2026, 11, 20, 9, 30, 0, 0, time.Local)}
	hay := versionHaystack(d)
	for _, q := range []string{"", "pilot", "TEMPL", "anna", "blue", "studio", "2026-11", "20 Nov 2026", "pilot blue", "  anna   pilot "} {
		if !filterMatches(hay, q) {
			t.Errorf("%q does not find %q", q, hay)
		}
	}
	for _, q := range []string{"pink", "pilot pink", "2025", "bob"} {
		if filterMatches(hay, q) {
			t.Errorf("%q finds %q", q, hay)
		}
	}
	if filterMatches(versionHaystack(versions.Version{Name: "Mine", From: versions.Me}), versions.Me) {
		t.Error("my own versions are found by the word kept for me")
	}
	defer setUILanguage("en")
	setUILanguage("nl")
	if hay := versionHaystack(d); !filterMatches(hay, "blauw") || !filterMatches(hay, "blue") {
		t.Errorf("the colour in Dutch and as kept: %q", hay)
	}
}

// templateWords name filterWindow's versions: words no date holds.
var templateWords = []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot", "Golf", "Hotel", "India", "Juliett", "Kilo", "Lima"}

// filterWindow is the Versions view's window with n versions more than
// draftsShotWindow's two: "Template Alpha"…, the seventh from Rebecca in
// Blue.
func filterWindow(t *testing.T, n int) (*MainWindow, versions.Version) {
	t.Helper()
	w := draftsShotWindow(t, fyne.NewSize(1100, 700))
	var reb versions.Version
	for i := 1; i <= n; i++ {
		d, _ := saveDraftNow(t, w, "Template "+templateWords[i-1])
		if i == 7 {
			reb = d
		}
	}
	if n >= 7 {
		done := false
		w.writeHistory(func(h *versions.History) error {
			for i := range h.Versions {
				if h.Versions[i].ID == reb.ID {
					h.Versions[i].From, h.Versions[i].Colour = "Rebecca", "Blue"
				}
			}
			return nil
		}, func(err error) {
			if err != nil {
				t.Error(err)
			}
			done = true
		})
		waitFor(t, "edited", func() bool { return done })
	}
	w.versionsChanged()
	return w, reb
}

// A few versions: no filter, the view as it was.
func TestVersionsFilterHiddenWhenShort(t *testing.T) {
	w, _ := filterWindow(t, versionFilterMin-2)
	w.showVersions()
	vv := w.versions
	if len(vv.rows) != versionFilterMin || !vv.filter.field.Hidden || vv.filter.none.Visible() {
		t.Fatalf("%d versions: the filter shown (%v)", len(vv.rows), !vv.filter.field.Hidden)
	}
	if vv.selected != 0 || len(vv.filter.shown) != len(vv.rows) {
		t.Errorf("selected %d, %d shown", vv.selected, len(vv.filter.shown))
	}
	if f := w.fyneWindow.Canvas().Focused(); f == vv.filter.field {
		t.Error("the hidden filter has the keyboard")
	}
}

// Many versions: the filter has the keyboard; typing narrows the list,
// the arrows choose, Enter opens; the buttons act on the version chosen
// and Compare still has every version.
func TestVersionsFilter(t *testing.T) {
	w, reb := filterWindow(t, 12)
	w.showVersions()
	vv := w.versions
	f := vv.filter.field
	if f.Hidden || w.fyneWindow.Canvas().Focused() != f {
		t.Fatal("14 versions: no filter with the keyboard")
	}
	all := len(vv.rows)
	test.Type(f, "rebecca")
	if len(vv.filter.shown) != 1 || vv.rows[vv.filter.shown[0]].ID != reb.ID {
		t.Fatalf("rebecca: %d shown", len(vv.filter.shown))
	}
	if d, ok := vv.chosen(); !ok || d.ID != reb.ID || vv.compare.Disabled() {
		t.Fatalf("Rebecca's not chosen: %+v", d)
	}
	f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if w.mid.shown != "version" || w.versionText == nil || w.versionText.d.ID != reb.ID {
		t.Fatalf("Enter: %q in front", w.mid.shown)
	}
	w.showVersions()
	if f.Text != "rebecca" || len(vv.filter.shown) != 1 {
		t.Errorf("the filter lost on coming back: %q, %d shown", f.Text, len(vv.filter.shown))
	}
	// Compare with Now from a narrowed list: every version to compare
	test.Tap(vv.compare)
	if cv := w.compare; cv == nil || len(cv.drafts) != all || cv.idOf(fromUI(cv.from.Selected)) != reb.ID {
		t.Fatal("Compare with Now from the filter")
	}
	w.showVersions()
	// Esc clears: every version again, the one chosen staying chosen
	f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if f.Text != "" || len(vv.filter.shown) != all {
		t.Fatalf("Esc: %q, %d shown", f.Text, len(vv.filter.shown))
	}
	if d, _ := vv.chosen(); d.ID != reb.ID {
		t.Errorf("Esc: %q chosen", d.Name)
	}
	// the arrows go down the list narrowed, newest first
	test.Type(f, "template")
	if len(vv.filter.shown) != 12 {
		t.Fatalf("template: %d shown", len(vv.filter.shown))
	}
	first, _ := vv.chosen()
	f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	second, _ := vv.chosen()
	if first.Name != "Template Lima" || second.Name != "Template Kilo" { // the newest first, then down
		t.Errorf("down: %q then %q", first.Name, second.Name)
	}
	f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
	if d, _ := vv.chosen(); d.Name != "Template Charlie" {
		t.Errorf("page down: %q", d.Name)
	}
	f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if d, _ := vv.chosen(); d.Name != "Template Delta" {
		t.Errorf("up: %q", d.Name)
	}
	// nothing matching: said, the buttons off
	f.SetText("nowhere")
	if len(vv.filter.shown) != 0 || !vv.filter.none.Visible() || !vv.open.Disabled() {
		t.Error("no match: not said, or a version still chosen")
	}
	f.SetText("")
	// a letter typed in the list goes to the filter; Enter in the list opens
	w.fyneWindow.Canvas().Focus(vv.list)
	vv.list.TypedRune('b')
	if f.Text != "b" || w.fyneWindow.Canvas().Focused() != f {
		t.Errorf("typed in the list: %q", f.Text)
	}
	test.Type(f, "lue")
	w.fyneWindow.Canvas().Focus(vv.list)
	vv.list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if w.versionText == nil || w.versionText.d.ID != reb.ID {
		t.Error("Enter in the list did not open the version chosen")
	}
}

// Compare's From and To: a plain drop-down for a few versions, past
// them a filter; the one taken is compared.
func TestCompareFilterSelect(t *testing.T) {
	w, reb := filterWindow(t, 12)
	showCompare(w, versionsNewestFirst(t, w), reb.ID, nowID)
	cv := w.compare
	if !cv.from.filtered() || cv.from.pop != nil {
		t.Fatal("no filter for 15 choices")
	}
	cv.to.TypedRune('t')
	p := cv.to.pop
	if p == nil || p.field.Text != "t" || w.fyneWindow.Canvas().Focused() != p.field {
		t.Fatal("a letter did not open the filter")
	}
	test.Type(p.field, "emplate bravo")
	if len(p.shown) != 1 {
		t.Fatalf("template bravo: %d shown", len(p.shown))
	}
	p.field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if cv.to.pop != nil || p.pop.Visible() {
		t.Error("Enter left the filter open")
	}
	if got := cv.idOf(fromUI(cv.to.Selected)); got == nowID || !filterMatches(cv.to.Selected, "Template Bravo") {
		t.Errorf("to: %q", cv.to.Selected)
	}
	if cv.summary.Text == "" {
		t.Error("not compared")
	}
	// the colour and who from find a version; "now" the script now
	test.Tap(cv.to)
	p = cv.to.pop
	if p == nil || len(p.shown) != len(cv.to.Options) || p.shown[p.chosen] != cv.to.SelectedIndex() {
		t.Fatal("a tap: not every choice, or not the one chosen")
	}
	test.Type(p.field, "blue rebecca")
	if len(p.shown) != 1 || cv.ids[p.shown[0]] != reb.ID {
		t.Errorf("blue rebecca: %v", p.shown)
	}
	p.field.SetText("now")
	if len(p.shown) != 1 || cv.ids[p.shown[0]] != nowID {
		t.Errorf("now: %v", p.shown)
	}
	p.field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) // clears
	p.field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) // closes
	if cv.to.pop != nil || cv.idOf(fromUI(cv.to.Selected)) == nowID {
		t.Error("Esc: still open, or a choice made")
	}

	// a few versions: the drop-down as it was
	w2, _ := filterWindow(t, 2)
	showCompare(w2, versionsNewestFirst(t, w2), nowID, nowID)
	if w2.compare.to.filtered() {
		t.Error("5 choices filtered")
	}
	w2.compare.to.TypedRune('t')
	if w2.compare.to.pop != nil {
		t.Error("a short list opened the filter")
	}
}
