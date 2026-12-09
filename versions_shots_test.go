// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"github.com/LaPingvino/lexington/versions"
)

// TestVersionsScreenshots draws the Versions tab and the Versions view,
// Rigid and Flexible, in English and in a right-to-left language:
//
//	VERSIONS_SHOTS=dir [VERSIONS_SHOT_LANGS="en he"] go test -run TestVersionsScreenshots .
func TestVersionsScreenshots(t *testing.T) {
	dir := os.Getenv("VERSIONS_SHOTS")
	if dir == "" {
		t.Skip("VERSIONS_SHOTS=dir draws the Versions tab and view")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer setUILanguage("en")
	langs := strings.Fields(os.Getenv("VERSIONS_SHOT_LANGS"))
	if len(langs) == 0 {
		langs = []string{"en", "he"}
	}
	shot := func(w *MainWindow, name string) {
		t.Helper()
		c := w.fyneWindow.Canvas()
		crisp(c)
		w.fyneWindow.Content().Refresh()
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
			holdUI(t)
			setUILanguage(tag)
			w, _ := scriptWindow(t, revScript)
			crisp(w.fyneWindow.Canvas())
			keepDockSettings(t, w)
			r := ribbonOnFor(t, w)
			size := fyne.NewSize(1280, 800)
			w.fyneWindow.Resize(size)
			w.onWindowWidth(size.Width)
			// a history: a saved version, White and Blue sent out, a
			// version kept on the producer's line
			saveDraftNow(t, w, "First draft")
			issueNow(t, w, "White", time.Date(2026, 11, 2, 0, 0, 0, 0, time.Local))
			replaceText(t, w, "Mud everywhere.", "Mud everywhere, and a dog.")
			called := false
			w.recordSentOut("Blue", "Anna (producer)", time.Date(2026, 11, 20, 0, 0, 0, 0, time.Local), func(versions.Version, error) { called = true })
			waitFor(t, "Blue", func() bool { return called })
			replaceText(t, w, "Dry at last.", "Dry at long last.")
			notes, _ := saveDraftNow(t, w, "Anna's notes")
			done := false
			w.writeHistory(func(h *versions.History) error {
				for i := range h.Versions {
					if h.Versions[i].ID == notes.ID {
						h.Versions[i].Line, h.Versions[i].From = "anna", "Anna (producer)"
					}
				}
				h.Lines = append(h.Lines, versions.Line{ID: "anna", Name: "Anna"})
				return nil
			}, func(err error) {
				if err != nil {
					t.Error(err)
				}
				done = true
			})
			waitFor(t, "edited", func() bool { return done })
			w.versionsChanged()

			r.selectTab("Versions")
			w.showVersions()
			w.ribbonRefresh()
			shot(w, "versions-rigid-"+tag+".png")
			w.settings.SetString(revisionStylePref, styleFlexible)
			w.styleChanged()
			r.selectTab("Versions")
			w.ribbonRefresh()
			shot(w, "versions-flexible-"+tag+".png")
			w.settings.SetString(revisionStylePref, styleRigid)
			w.styleChanged()
		})
	}
}
