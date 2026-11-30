// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
)

// TestI18nScreenshots draws the window (the ribbon, the sample) and
// Preferences in interface languages, for a look at a translation:
//
//	I18N_SHOTS=dir [I18N_SHOT_LANGS="pt-BR ar"] go test -run TestI18nScreenshots .
func TestI18nScreenshots(t *testing.T) {
	dir := os.Getenv("I18N_SHOTS")
	if dir == "" {
		t.Skip("I18N_SHOTS=dir draws the window and Preferences in each language")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer setUILanguage("en")
	langs := strings.Fields(os.Getenv("I18N_SHOT_LANGS"))
	if len(langs) == 0 {
		for _, l := range uiLanguages() {
			langs = append(langs, l.tag)
		}
	}
	shot := func(win fyne.Window, name string) {
		t.Helper()
		c := win.Canvas()
		crisp(c)
		win.Content().Refresh()
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, c.Capture()); err != nil {
			t.Fatal(err)
		}
	}
	for _, tag := range langs {
		t.Run(tag, func(t *testing.T) {
			setUILanguage(tag)
			w := sampleWindow(t, sampleAccolade)
			crisp(w.fyneWindow.Canvas())
			keepDockSettings(t, w)
			ribbonOnFor(t, w)
			size := fyne.NewSize(1280, 800)
			w.fyneWindow.Resize(size)
			w.onWindowWidth(size.Width)
			shot(w.fyneWindow, "ribbon-"+tag+".png")
			// a message with Latin inside it, and a question's buttons
			size = fyne.NewSize(900, 560)
			w.fyneWindow.Resize(size)
			w.onWindowWidth(size.Width)
			showInfoDialog(T("Export"), T("The script's text as it is: a copy of the .fountain file, Accolade's blocks and links in it (File > Export Clean Fountain… leaves them out)."), w.fyneWindow)
			shot(w.fyneWindow, "dialog-"+tag+".png")
			w.fyneWindow.Canvas().Overlays().Top().Hide()
			showConfirmDialog(T("Unsaved Changes"), T("You have unsaved changes. Are you sure you want to close?"), func(bool) {}, w.fyneWindow)
			shot(w.fyneWindow, "confirm-"+tag+".png")
			w.fyneWindow.Canvas().Overlays().Top().Hide()
			pd := NewPreferencesDialog(w.app, w.fyneWindow)
			if pd.win != nil {
				pd.win.Resize(fyne.NewSize(640, 600))
				shot(pd.win, "preferences-"+tag+".png")
				pd.win.Close()
			}
		})
	}
}
