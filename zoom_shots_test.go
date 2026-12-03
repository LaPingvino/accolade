// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
)

// TestZoomScreenshots renders Open Alone (SHOT_DIR as in
// screenshot_test.go): a scene alone with its breadcrumb, its dialogue
// level, an act alone, the title page hidden, the cards' switch, and a
// scene alone and the cards at a phone's width.
func TestZoomScreenshots(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render screenshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	w := zoomWindow(t)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1100, 700))
	snap := func(name string) {
		t.Helper()
		w.fyneWindow.Content().Refresh()
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, w.fyneWindow.Canvas().Capture()); err != nil {
			t.Fatal(err)
		}
	}
	putCursor(t, w, "Rain on the roof.")
	w.openAloneHere()
	snap("1-scene-alone")
	r.selectTab("View") // its Open Alone group
	snap("0-view-tab")
	w.zoomIn()
	snap("2-dialogue-level")
	w.zoomShowAll()
	putCursor(t, w, "# Act One")
	w.openAloneHere()
	snap("3-act-alone")
	w.zoomShowAll()
	w.toggleTitleHidden()
	w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(lineWith(t, w, "# Act One")))
	snap("4-title-page-hidden")
	w.toggleTitleHidden()
	w.toggleCards()
	w.setCardsTap("open")
	snap("5-cards-switch")
	w.toggleCards()
	w.showMiddle("")
	w.ribbonRefresh()
	w.fyneWindow.Resize(fyne.NewSize(380, 800))
	putCursor(t, w, "Wind.")
	w.openAloneHere()
	w.zoomPage(-1)
	snap("6-phone-scene-alone")
	w.zoomDialogue()
	snap("7-phone-dialogue")
	w.zoomShowAll()
	w.toggleCards()
	snap("8-phone-cards")
}
