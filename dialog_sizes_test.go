// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// walkDialogObjects walks an overlay and everything in it.
func walkDialogObjects(o fyne.CanvasObject, fn func(fyne.CanvasObject)) {
	fn(o)
	if c, ok := o.(*fyne.Container); ok {
		for _, x := range c.Objects {
			walkDialogObjects(x, fn)
		}
	}
	if wr, ok := o.(fyne.Widget); ok {
		for _, x := range test.WidgetRenderer(wr).Objects() {
			walkDialogObjects(x, fn)
		}
	}
}

// dialogEntry is the first text entry in the dialog up, and its form.
func dialogEntry(t *testing.T, w *MainWindow) (*widget.Entry, *widget.Form) {
	t.Helper()
	var entry *widget.Entry
	var form *widget.Form
	walkDialogObjects(w.fyneWindow.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if e, ok := o.(*widget.Entry); ok && entry == nil {
			entry = e
		}
		if f, ok := o.(*widget.Form); ok && form == nil {
			form = f
		}
	})
	if entry == nil {
		t.Fatal("no text entry in the dialog up")
	}
	return entry, form
}

// A dialog's text field is wide enough to write in: the link to paste
// into Join, a name to rename to. Fyne sizes a form dialog to its
// fields' minimums unless told otherwise, which left both under
// 120 wide. On a phone the dialog takes the width there is, less a
// margin, and no more.
func TestDialogFieldSizes(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	for _, tc := range []struct {
		name      string
		window    fyne.Size
		entryMin  float32 // the field at least this wide
		dialogMax float32 // the form at most this wide (0: no bound)
	}{
		{"desktop", fyne.NewSize(1100, 650), 380, 0},
		{"phone", fyne.NewSize(360, 640), 190, 360 - dialogMargin},
	} {
		w.fyneWindow.Resize(tc.window)
		for _, open := range []struct {
			what string
			show func()
		}{
			{"join link", w.joinDialog},
			{"rename", func() {
				windowAsker{w}.askText("Rename Everywhere", "Name", "DALIAS", nil, func(string) {})
			}},
		} {
			open.show()
			entry, form := dialogEntry(t, w)
			if entry.Size().Width < tc.entryMin {
				t.Errorf("%s %s: entry %.0f wide, want at least %.0f", tc.name, open.what, entry.Size().Width, tc.entryMin)
			}
			if form != nil && tc.dialogMax > 0 && form.Size().Width > tc.dialogMax {
				t.Errorf("%s %s: form %.0f wide, want at most %.0f", tc.name, open.what, form.Size().Width, tc.dialogMax)
			}
			w.fyneWindow.Canvas().Overlays().Top().Hide()
		}
		// a question's words wrap at a readable width, not the
		// label's minimum
		windowAsker{w}.askYesNo("Merge Everywhere", "DALIAS already stands in this script as DALLAS. Merge every cue, action line and dialogue mention into DALLAS, keeping its notes?", "Merge", "Back", true, func(answer) {})
		var label *bidiLabel
		walkDialogObjects(w.fyneWindow.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
			if l, ok := o.(*bidiLabel); ok && label == nil {
				label = l
			}
		})
		if label == nil || label.Size().Width < tc.entryMin {
			t.Errorf("%s question: label %v wide, want at least %.0f", tc.name, label, tc.entryMin)
		}
		w.fyneWindow.Canvas().Overlays().Top().Hide()
	}
}

// fitDialogWidth: as wanted, at least 360 when the window has room,
// never past the window less the margin.
func TestFitDialogWidth(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	for _, tc := range []struct {
		window, want, got float32
	}{
		{1100, 560, 560},
		{1100, 200, 360},
		{360, 560, 360 - dialogMargin},
		{320, 560, 320 - dialogMargin},
	} {
		w.fyneWindow.Resize(fyne.NewSize(tc.window, 640))
		if got := fitDialogWidth(w.fyneWindow, tc.want); got != tc.got {
			t.Errorf("window %.0f want %.0f: got %.0f, want %.0f", tc.window, tc.want, got, tc.got)
		}
	}
}

// The dialogs at desktop and phone widths, light and dark
// (SHOT_DIR=… go test -run TestDialogSizesScreenshots).
func TestDialogSizesScreenshots(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	for _, tc := range []struct {
		name   string
		window fyne.Size
	}{
		{"desktop", fyne.NewSize(1100, 650)},
		{"phone", fyne.NewSize(360, 640)},
	} {
		w.fyneWindow.Resize(tc.window)
		w.joinDialog()
		capture(t, w.fyneWindow.Canvas(), "dialog-join-"+tc.name+".png")
		w.fyneWindow.Canvas().Overlays().Top().Hide()
		windowAsker{w}.askText("Rename Everywhere", "Name", "DALIAS", nil, func(string) {})
		capture(t, w.fyneWindow.Canvas(), "dialog-rename-"+tc.name+".png")
		w.fyneWindow.Canvas().Overlays().Top().Hide()
		w.shareLinkDialog()
		capture(t, w.fyneWindow.Canvas(), "dialog-share-"+tc.name+".png")
		w.fyneWindow.Canvas().Overlays().Top().Hide()
	}
	was := fyne.CurrentApp().Settings().Theme()
	fyne.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	defer fyne.CurrentApp().Settings().SetTheme(was)
	w.fyneWindow.Resize(fyne.NewSize(360, 640))
	w.joinDialog()
	capture(t, w.fyneWindow.Canvas(), "dialog-join-phone-dark.png")
	w.fyneWindow.Canvas().Overlays().Top().Hide()
}
