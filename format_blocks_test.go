// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"reflect"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
)

// At 790 px a TV series' Write tab does not fit with all its buttons:
// the Script group shows those that fit, its ⋯ in sight opens all of
// them on its More tab; at 1000 px all are on the group. The mouse wheel
// scrolls the ribbon sideways, a touchpad's slanted one too.
func TestRibbonNarrowFormatBlocks(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	w.settings.SetString("script-format", "series")
	defer w.settings.SetString("script-format", "default")
	blocks := []string{"Cold Open", "Main Titles", "Act", "End of Act", "Tag", "Intercut"}
	has := func(label string) bool {
		for _, b := range r.buttons {
			if b.label == label {
				return true
			}
		}
		return false
	}
	resize := func(width float32) {
		w.fyneWindow.Resize(fyne.NewSize(width, 700))
		w.fyneWindow.Canvas().Capture()
		r.selectTab("Write")
		w.fyneWindow.Canvas().Capture()
	}
	resize(1000)
	for _, b := range blocks {
		if !has(b) {
			t.Errorf("1000 px: no %s on the Script group", b)
		}
	}
	resize(790)
	if r.blocksShown == len(blocks) {
		t.Error("790 px: all of the format's buttons on the group, past the edge")
	}
	var launcher *ribbonButton
	for _, b := range r.buttons {
		if b.launcher && b.moreOf == "Script" {
			launcher = b
		}
	}
	if launcher == nil {
		t.Fatal("the Script group has no ⋯")
	}
	// the rest in a menu on the group, in sight (the ⋯ may be just past the edge)
	menu := buttonOf(r, formatBlocksID)
	if menu == nil {
		t.Fatal("790 px: no Format Blocks menu on the Script group")
	}
	if x := fyne.CurrentApp().Driver().AbsolutePositionForObject(menu).X + 40; x > w.fyneWindow.Canvas().Size().Width {
		t.Errorf("the Format Blocks menu starts at %v, out of sight", x-40)
	}
	var items []string
	for _, it := range cmd(formatBlocksID).submenu(w).Items {
		items = append(items, it.Label)
	}
	if !slices.Equal(items, blocks) {
		t.Errorf("its menu: %q", items)
	}
	launcher.onTap()
	w.fyneWindow.Canvas().Capture()
	for _, b := range blocks {
		if !has(b) {
			t.Errorf("More Script has no %s", b)
		}
	}
	r.closeMore()
	resize(1000)
	if !has("Intercut") {
		t.Error("wide again: the buttons did not come back")
	}

	resize(640) // the Write tab overflows whatever is left out
	if r.groupBox.MinSize().Width <= r.groups.Size().Width {
		t.Fatalf("640 px: the Write tab fits (%v)", r.groupBox.MinSize().Width)
	}
	r.groups.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: -120}})
	if r.groups.Offset.X <= 0 {
		t.Errorf("the wheel did not scroll the ribbon sideways: %v", r.groups.Offset)
	}
	was := r.groups.Offset.X
	r.groups.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DX: 1, DY: 40}}) // a touchpad's slant
	if r.groups.Offset.X >= was {
		t.Errorf("a slanted wheel did not scroll back: %v from %v", r.groups.Offset.X, was)
	}
}

// A format made from TV series keeps its buttons whole (Of, Before, In,
// Keywords), and the Buttons page's edits (a key set, a button moved, one
// dropped) keep each button's In with it.
func TestNewFormatFromSeries(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	key, err := newFormat("Mijn serie", "series")
	if err != nil {
		t.Fatal(err)
	}
	series, own := formatButtons("series"), formatButtons(key)
	if !reflect.DeepEqual(own, series) {
		t.Fatalf("its buttons:\n%+v\nwant\n%+v", own, series)
	}
	path := []string{"Accolade", "Buttons"}
	text := formatText(key)
	text, err = setInBlock(text, path, 2, "Restart", `"# COLD OPEN"`)
	if err == nil {
		text, err = moveBlock(text, path, 2, 0) // Act first
	}
	if err == nil {
		text, err = dropBlock(text, path, 1) // Cold Open, now second
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := saveFormat(key, text); err != nil {
		t.Fatal(err)
	}
	got := formatButtons(key)
	want := []formatButton{series[2], series[1], series[3], series[4], series[5]}
	want[0].Restart = "# COLD OPEN"
	if !reflect.DeepEqual(got, want) {
		t.Errorf("edited:\n%+v\nwant\n%+v\n%s", got, want, text)
	}
}
