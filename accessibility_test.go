// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
)

// unnamed lists what a screen reader would find in a canvas without a
// real name: focusable objects with no name, a placeholder for one
// ("(Select one)") or a file name ("foreground_cancel.svg"), walking the
// objects as the accessibility bridge does.
func unnamed(c fyne.Canvas) []string {
	var out []string
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if o == nil || !o.Visible() {
			return
		}
		if a, ok := o.(fyne.Accessible); ok && a.AccessibilityRole() != fyne.AccessibleRoleContainer {
			name := strings.TrimSpace(fyne.AccessibleLabel(o))
			if _, focusable := o.(fyne.Focusable); focusable &&
				(name == "" || strings.HasPrefix(name, "(") || strings.Contains(name, ".svg")) {
				out = append(out, fmt.Sprintf("%T %q", o, name))
			}
		}
		if ac, ok := o.(fyne.AccessibleChildren); ok {
			for _, k := range ac.AccessibilityChildren() {
				walk(k)
			}
		} else if ct, ok := o.(*fyne.Container); ok {
			for _, k := range ct.Objects {
				walk(k)
			}
		}
	}
	walk(c.Content())
	for _, o := range c.Overlays().List() {
		walk(o)
	}
	return out
}

// Everything a keyboard or screen reader user reaches has a name: the
// window with all its panes, every Preferences page and the dialogs.
func TestEverythingHasAName(t *testing.T) {
	w, app := newDialogTestWindow(t)
	w.textEditor.SetText("Title: X\n\nINT. BARN - DAY\n\nRain.\n\nANNA\nHi.\n")
	check := func(what string, c fyne.Canvas) {
		if u := unnamed(c); len(u) > 0 {
			t.Errorf("%s: no name for\n  %s", what, strings.Join(u, "\n  "))
		}
	}
	w.togglePane("outline")
	w.showFindReplace()
	check("window with outline and search", w.fyneWindow.Canvas())
	w.hideFindReplace()
	w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(2))
	w.pickColorHere(nil)
	check("color picker", w.fyneWindow.Canvas())
	w.fyneWindow.Canvas().Overlays().Top().Hide()
	w.togglePane("notes")
	check("window with notes", w.fyneWindow.Canvas())

	pd := NewPreferencesDialog(app, w.fyneWindow)
	for i, s := range pd.sections {
		pd.showSection(i)
		check("Preferences, "+s.title, pd.win.Canvas())
	}
	pd.search.SetText("language")
	check("Preferences, searched", pd.win.Canvas())
	pd.close()

	ed := NewExportDialog(w)
	ed.Show()
	check("Export", w.fyneWindow.Canvas())
	ed.cancel()

	tp := NewTitlePageDialog(w)
	tp.Show()
	check("Title Page", w.fyneWindow.Canvas())
}
