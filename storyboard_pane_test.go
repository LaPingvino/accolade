// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

const boardPaneFountain = "INT. HARBOUR - DAWN\n\nThe boats come in.\n[[board: boats.png, duration: 2.50]]\n[[board: nets.png]]\n\nEXT. CLIFF - DAY\n\nANNA\nThere he is.\n[[board: cliff.png, duration: 12]]\n"

// The pane's model: scenes, context, running time, untimed counting
// the OTIO default, and no picture read to collect it (lazy).
func TestBoardItems(t *testing.T) {
	probed := []string{}
	items := collectBoardItems(boardPaneFountain, nil, func(src string) float64 {
		probed = append(probed, src)
		return 9
	})
	if len(items) != 3 {
		t.Fatalf("%d items, want 3", len(items))
	}
	if len(probed) != 0 {
		t.Errorf("stills probed for their length: %v (lazy: never)", probed)
	}
	if items[0].scene != "INT. HARBOUR - DAWN" || items[0].context != "The boats come in." ||
		items[0].at != 0 || items[0].secs != 2.5 || !items[0].timed {
		t.Errorf("first %+v", items[0])
	}
	if items[1].at != 2.5 || items[1].secs != otioDefaultSecs || items[1].timed {
		t.Errorf("untimed %+v", items[1])
	}
	if items[2].scene != "EXT. CLIFF - DAY" || items[2].at != 4.5 || boardTotal(items) != 16.5 {
		t.Errorf("third %+v, total %v", items[2], boardTotal(items))
	}
	if items[0].line != 3 || items[1].line != 4 || items[2].line != 10 {
		t.Errorf("lines %d %d %d, want 3 4 10 (the advancing cursor)", items[0].line, items[1].line, items[2].line)
	}
	if boardClock(16.5) != "0:17" || boardClock(7525) != "2:05:25" {
		t.Errorf("clock %s %s", boardClock(16.5), boardClock(7525))
	}
	// an untimed animated frame takes its file's length
	anim := collectBoardItems("INT. A - DAY\n\nRun.\n[[board: run.json]]\n", nil,
		func(string) float64 { return 3.25 })
	if len(anim) != 1 || anim[0].secs != 3.25 || !anim[0].timed {
		t.Errorf("animated %+v", anim)
	}
	// the filter: file, scene and context
	if !boardMatches(items[2], "cliff") || !boardMatches(items[0], "boats come") ||
		boardMatches(items[0], "cliff") || !boardMatches(items[0], " ") {
		t.Error("filter matching wrong")
	}
}

// The pane itself: grid/timeline/detail, filter, prev/next, and its
// View command opening it in the middle (as Cards).
func TestStoryboardPane(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"boats.png", "nets.png", "cliff.png"} {
		os.WriteFile(filepath.Join(dir, name), testPicture(t, 320, 180), 0o644)
	}
	script := filepath.Join(dir, "harbour.fountain")
	os.WriteFile(script, []byte(boardPaneFountain), 0o644)
	w := newTestWindow(t, "")
	if err := w.LoadFile(script); err != nil {
		t.Fatal(err)
	}
	cmd("view.storyboard").run(w)
	if w.mid.shown != "storyboard" {
		t.Fatalf("middle shows %q, want storyboard", w.mid.shown)
	}
	p := w.storyboardPane()
	if len(p.items) != 3 || len(p.shown) != 3 || !strings.Contains(p.head.Text, "3 frames") {
		t.Fatalf("pane %d/%d head %q", len(p.items), len(p.shown), p.head.Text)
	}
	// a shown grid cell fills without error and names its frame
	card := p.card()
	p.fillCard(card, 0)
	if got := card.(*fyne.Container).Objects[0].(*fyne.Container).Objects[1].(*widget.Label).Text; !strings.Contains(got, "boats.png") {
		t.Errorf("card name %q", got)
	}
	row := p.row()
	p.fillRow(row, 2)
	outer := row.(*fyne.Container).Objects[0].(*fyne.Container)
	title := outer.Objects[0].(*fyne.Container).Objects[0].(*widget.Label).Text
	left := outer.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container)
	if at := left.Objects[0].(*widget.Label).Text; at != "0:05" || !strings.Contains(title, "CLIFF") {
		t.Errorf("row %q %q", at, title)
	}
	// filter narrows, selection follows its frame
	p.pick(2, false)
	p.filter.SetText("cliff")
	if len(p.shown) != 1 || p.sel != 0 {
		t.Fatalf("filtered %v sel %d", p.shown, p.sel)
	}
	p.filter.SetText("")
	// tap to detail, step wraps
	p.pick(2, true)
	if p.mode != boardModeDetail {
		t.Fatal("tap did not open detail")
	}
	p.step(1)
	if p.sel != 0 {
		t.Errorf("step wrapped to %d, want 0", p.sel)
	}
	p.setMode(boardModeTimeline)
	if p.body.Objects[0] != fyne.CanvasObject(p.list) {
		t.Error("timeline not shown")
	}
	p.setMode(boardModeGrid)
	if p.body.Objects[0] != fyne.CanvasObject(p.grid) {
		t.Error("grid not shown")
	}
	// returning from Detail, the same card taps again (pick unselects:
	// a still-selected item fires no OnSelected)
	p.grid.Select(1)
	if p.mode != boardModeDetail || p.sel != 1 {
		t.Fatalf("grid tap: mode %v sel %d", p.mode, p.sel)
	}
	p.setMode(boardModeGrid)
	p.grid.Select(1)
	if p.mode != boardModeDetail {
		t.Error("same card did not tap again after Detail")
	}
	p.setMode(boardModeTimeline)
	p.list.Select(1)
	if p.mode != boardModeDetail {
		t.Fatal("timeline tap did not open detail")
	}
	p.setMode(boardModeTimeline)
	p.list.Select(1)
	if p.mode != boardModeDetail {
		t.Error("same row did not tap again after Detail")
	}
	// edited recollects (debounced; at once in tests)
	p.items = nil
	p.edited()
	if len(p.items) != 3 {
		t.Errorf("edited recollected %d frames, want 3", len(p.items))
	}
}

// TestStoryboardPaneScreenshot renders grid (middle + sidebar width),
// timeline and detail (SHOT_DIR as TestScreenshots).
func TestStoryboardPaneScreenshot(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render screenshots")
	}
	os.MkdirAll(dir, 0o755)
	setTestHome(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := test.NewApp()
	t.Cleanup(a.Quit)
	w := NewMainWindow(&Application{fyneApp: a})
	t.Cleanup(w.stopTimers)
	work := t.TempDir()
	var text strings.Builder
	for i, scene := range []string{"INT. HARBOUR - DAWN", "EXT. CLIFF - DAY", "INT. LIGHTHOUSE - NIGHT"} {
		text.WriteString(scene + "\n\nThe boats come in, one by one.\n")
		for j := 0; j < 4; j++ {
			name := filepath.Base(filepath.Join(work, strings.ToLower(strings.Fields(scene)[1])+"-"+string(rune('a'+j))+".png"))
			os.WriteFile(filepath.Join(work, name), testPicture(t, 320, 180), 0o644)
			text.WriteString("[[board: " + name + ", duration: " + []string{"2.50", "4", "1.25", "6"}[j] + "]]\n")
			_ = i
		}
		text.WriteString("\n")
	}
	script := filepath.Join(work, "harbour.fountain")
	os.WriteFile(script, []byte(text.String()), 0o644)
	if err := w.LoadFile(script); err != nil {
		t.Fatal(err)
	}
	w.fyneWindow.Resize(fyne.NewSize(1200, 750))
	cmd("view.storyboard").run(w)
	p := w.storyboardPane()
	for _, shot := range []struct {
		name string
		mode boardMode
		size fyne.Size
	}{
		{"storyboard-grid", boardModeGrid, fyne.NewSize(1200, 750)},
		{"storyboard-sidebar", boardModeGrid, fyne.NewSize(420, 750)},
		{"storyboard-timeline", boardModeTimeline, fyne.NewSize(1200, 750)},
		{"storyboard-detail", boardModeDetail, fyne.NewSize(1200, 750)},
	} {
		w.fyneWindow.Resize(shot.size)
		p.setMode(shot.mode)
		w.fyneWindow.Content().Refresh()
		f, err := os.Create(filepath.Join(dir, shot.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, w.fyneWindow.Canvas().Capture()); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}

// Table Read frames only: the big picture, reading lines hidden;
// Storyboard off hides the frames instead (either side hideable).
// The frame viewer steps Previous/Next through the script's frames.
func TestFramesOnlyAndViewerNav(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"boats.png", "nets.png", "cliff.png"} {
		os.WriteFile(filepath.Join(dir, name), testPicture(t, 320, 180), 0o644)
	}
	script := filepath.Join(dir, "harbour.fountain")
	os.WriteFile(script, []byte(boardPaneFountain), 0o644)
	w := newTestWindow(t, "")
	if err := w.LoadFile(script); err != nil {
		t.Fatal(err)
	}
	w.openTableRead()
	v := w.tableRead
	cmd("tableread.framesOnly").run(w)
	if !v.framesOnly || !v.boards {
		t.Fatal("frames only did not turn the storyboard on")
	}
	got := strings.Join(v.shownTexts(), "|")
	if strings.Contains(got, "The boats come in.") || !strings.Contains(got, "HARBOUR") {
		t.Errorf("frames only shows %q", got)
	}
	cmd("tableread.framesOnly").run(w)
	if v.framesOnly {
		t.Error("frames only did not turn off")
	}
	// Storyboard off while frames only: frames only clears with it,
	// or the lines stay hidden with no frames either (a blank scene)
	v.setFramesOnly(true)
	v.setBoards(false)
	if v.framesOnly || v.checks.framesOnly.Checked {
		t.Error("frames only survived Storyboard off")
	}
	if got := strings.Join(v.shownTexts(), "|"); !strings.Contains(got, "The boats come in.") {
		t.Errorf("lines after Storyboard off: %q", got)
	}
	// viewer navigation: the dialog for frame 2 says 2/3 and offers
	// Previous and Next
	frames := findFrames(w.textEditor.Text())
	w.showFrame(frames[1].board, frames[1].board.File, frames[1].start)
	textsOf := func() string {
		var texts []string
		var walk func(o fyne.CanvasObject)
		walk = func(o fyne.CanvasObject) {
			switch o := o.(type) {
			case *widget.Button:
				texts = append(texts, o.Text)
			case *bidiLabel:
				texts = append(texts, o.Text)
			case *widget.Label:
				texts = append(texts, o.Text)
			case *fyne.Container:
				for _, c := range o.Objects {
					walk(c)
				}
			case fyne.Widget:
				for _, c := range test.WidgetRenderer(o).Objects() {
					walk(c)
				}
			}
		}
		for _, o := range w.fyneWindow.Canvas().Overlays().List() {
			walk(o)
		}
		return strings.Join(texts, "|")
	}
	if got := textsOf(); !strings.Contains(got, "2/3") || !strings.Contains(got, "Previous") || !strings.Contains(got, "Next") {
		t.Errorf("viewer: %q", got)
	}
	overlayButton(t, w, "Next").OnTapped()
	if got := textsOf(); !strings.Contains(got, "3/3") {
		t.Errorf("viewer after Next: %q", got)
	}
	overlayButton(t, w, "Next").OnTapped() // wraps
	if got := textsOf(); !strings.Contains(got, "1/3") {
		t.Errorf("viewer after wrap: %q", got)
	}
	overlayButton(t, w, "Previous").OnTapped() // wraps back
	if got := textsOf(); !strings.Contains(got, "3/3") {
		t.Errorf("viewer after Previous: %q", got)
	}
}
