// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// pageScroll is an editor in a page scroll in a window of height h.
func pageScroll(t *testing.T, text string, h float32) (*ScriptEditor, *container.Scroll, func() (offset, view float32)) {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	e := New(text)
	s := NewPageScroll(e, 60)
	w := test.NewWindow(s)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(600, h))
	w.Canvas().Focus(e)
	return e, s, func() (float32, float32) { return s.Offset.Y, s.Size().Height }
}

// typeLines types n lines at the end, Enter after each.
func typeLines(e *ScriptEditor, n int) {
	for i := 0; i < n; i++ {
		for _, r := range "Rain falls on the barn." {
			e.TypedRune(r)
		}
		key(e, fyne.KeyReturn)
	}
}

// Typing at the end, the line typed is in view whole (Joop: it went under
// the status bar), and the page scrolls a screen on below the last line.
func TestPageScrollFollowsTheEnd(t *testing.T) {
	e, s, at := pageScroll(t, "", 300)
	typeLines(e, 60)
	offset, view := at()
	cur := e.CursorPosition().Y + e.Position().Y
	if cur < offset || cur+e.cellHeight() > offset+view+0.5 {
		t.Fatalf("the cursor's line at %.0f–%.0f, the view %.0f–%.0f", cur, cur+e.cellHeight(), offset, offset+view)
	}
	room := s.Content.MinSize().Height - e.MinSize().Height
	if room < view-2*e.cellHeight() {
		t.Errorf("room below the last line %.0f, the view %.0f", room, view)
	}
}

// Typewriter scrolling keeps the line typed in the middle.
func TestPageScrollTypewriter(t *testing.T) {
	e, _, at := pageScroll(t, strings.Repeat("Line.\n", 80), 300)
	e.Typewriter = true
	e.SetCursorOffset(len(e.Text()) / 2)
	typeLines(e, 3)
	offset, view := at()
	mid := e.CursorPosition().Y + e.Position().Y + e.cellHeight()/2 - offset
	if d := mid - view/2; d > e.cellHeight() || d < -e.cellHeight() {
		t.Errorf("the line %.0f from the middle of the view (%.0f)", d, view)
	}
}
