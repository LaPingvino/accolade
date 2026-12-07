// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// setTestHome isolates HOME and USERPROFILE (Windows) to a fresh temp folder.
func setTestHome(t testing.TB) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

func newDialogTestWindow(t *testing.T) (*MainWindow, *Application) {
	t.Helper()
	setTestHome(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	resetSettings()
	t.Cleanup(resetSettings)
	a := test.NewApp()
	t.Cleanup(a.Quit)
	app := &Application{fyneApp: a}
	w := NewMainWindow(app)
	app.windows = append(app.windows, w)
	t.Cleanup(func() { // no timer or Preview of this test's fires into the next one
		for i := 0; previewsMaking.Load() > 0 && i < 6000; i++ {
			uiSleep(10 * time.Millisecond)
		}
		w.stopTimers()
		for _, o := range app.windows {
			o.stopTimers()
		}
	})
	w.fyneWindow.Resize(fyne.NewSize(1100, 650))
	return w, app
}

func capture(t *testing.T, c fyne.Canvas, name string) {
	if dir := os.Getenv("SHOT_DIR"); dir != "" {
		f, _ := os.Create(filepath.Join(dir, name))
		png.Encode(f, c.Capture())
		f.Close()
	}
}

// No dialog has an empty dismiss button any more, and Preferences is a
// window of its own.
func TestDialogsHaveNoEmptyButton(t *testing.T) {
	w, app := newDialogTestWindow(t)
	empty := func(o fyne.CanvasObject) int {
		n := 0
		var walk func(fyne.CanvasObject)
		walk = func(o fyne.CanvasObject) {
			if b, ok := o.(*widget.Button); ok && b.Text == "" && b.Icon == nil && b.Visible() {
				n++
			}
			if c, ok := o.(*fyne.Container); ok {
				for _, x := range c.Objects {
					walk(x)
				}
			}
			if wr, ok := o.(fyne.Widget); ok {
				r := test.WidgetRenderer(wr)
				for _, x := range r.Objects() {
					walk(x)
				}
			}
		}
		walk(o)
		return n
	}
	tp := NewTitlePageDialog(w)
	tp.Show()
	if n := empty(w.fyneWindow.Canvas().Overlays().Top()); n != 0 {
		t.Errorf("title page dialog: %d empty buttons", n)
	}
	capture(t, w.fyneWindow.Canvas(), "titlepage.png")
	tp.dialog.Hide()
	ed := NewExportDialog(w)
	ed.Show()
	if n := empty(w.fyneWindow.Canvas().Overlays().Top()); n != 0 {
		t.Errorf("export dialog: %d empty buttons", n)
	}
	capture(t, w.fyneWindow.Canvas(), "export.png")
	ed.dialog.Hide()
	pd := NewPreferencesDialog(app, w.fyneWindow)
	pd.Show()
	if pd.win == w.fyneWindow || w.fyneWindow.Canvas().Overlays().Top() != nil {
		t.Error("preferences is not a window of its own")
	}
	pd.win.Resize(fyne.NewSize(640, 420)) // smaller than its content: it scrolls, the buttons stay
	capture(t, pd.win.Canvas(), "preferences.png")
	pd.close()
}

// Opening or importing a file replaces a window that holds only what it
// was filled with (the sample, an import not edited since); a window with
// edits stays, and the file opens in a new one.
func TestImportsReplaceUntouchedWindows(t *testing.T) {
	_, app := newDialogTestWindow(t)
	w := app.newWindow()
	fdx := filepath.Join(t.TempDir(), "barn.fdx")
	if err := exportAs(accoladeScript, fdx, "fdx", exportJob{}); err != nil {
		t.Fatal(err)
	}
	windows := len(app.windows)
	w.openPath(fdx) // over the sample
	w.openPath(fdx) // over the import
	if len(app.windows) != windows {
		t.Fatalf("%d new windows for imports over untouched ones", len(app.windows)-windows)
	}
	test.Type(w.textEditor, "x") // an edit
	w.openPath(fdx)
	if len(app.windows) != windows+1 {
		t.Errorf("the edited import was replaced")
	}
}
