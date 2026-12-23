// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Where the ribbon replaces the menu bar, a chord runs its command from the
// key preview, whatever has the focus (menuChord): a widget that takes
// shortcuts no longer keeps them. A text field keeps its copy and paste, a
// dialog its keys; with the menu bar, Fyne's menu has them.
func TestMenuChordInRibbon(t *testing.T) {
	if nativeMenus {
		t.Skip("the native menu bar has the chords (macOS): no ribbon in its place")
	}
	holdUI(t)
	w := newTestWindow(t, "INT. BARN - DAY\n\nRain.\n")
	ctrlShift := fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift
	if w.menuChord(fyne.KeyF, ctrlShift) {
		t.Error("with the menu bar the chord is Fyne's menu's")
	}
	ribbonOnFor(t, w)
	if w.menuShortcuts == nil {
		t.Fatal("the ribbon on, but no menu shortcuts")
	}
	c := w.fyneWindow.Canvas()
	field := widget.NewEntry() // a widget that takes shortcuts, in the window
	w.fyneWindow.SetContent(field)
	c.Focus(field)
	if !w.keyPreview(fyne.KeyF, ctrlShift) || !w.isFullscreen {
		t.Fatalf("Ctrl+Shift+F with a field focused: full screen %v", w.isFullscreen)
	}
	if !w.keyPreview(fyne.KeyF, ctrlShift) || w.isFullscreen {
		t.Fatal("Ctrl+Shift+F again: still full screen")
	}
	if w.menuChord(fyne.KeyC, fyne.KeyModifierShortcutDefault) || w.menuChord(fyne.KeyV, fyne.KeyModifierShortcutDefault) {
		t.Error("a focused field's copy or paste taken")
	}
	if w.menuChord(fyne.KeyF, fyne.KeyModifierShift) {
		t.Error("Shift alone taken as a chord")
	}
	d := widget.NewModalPopUp(widget.NewLabel("a dialog"), c)
	d.Show()
	if w.menuChord(fyne.KeyF, ctrlShift) || w.isFullscreen {
		t.Error("a chord taken from under a dialog")
	}
	d.Hide()
}
