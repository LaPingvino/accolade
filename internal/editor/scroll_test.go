// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import (
	"runtime"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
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
	if cur < offset || cur+(1+scrollLines)*e.cellHeight() > offset+view+0.5 {
		t.Fatalf("the cursor's line at %.0f–%.0f, the view %.0f–%.0f: not %d lines from its bottom", cur, cur+e.cellHeight(), offset, offset+view, scrollLines)
	}
	room := s.Content.MinSize().Height - e.MinSize().Height
	if room < view-2*e.cellHeight() {
		t.Errorf("room below the last line %.0f, the view %.0f", room, view)
	}
}

// Typewriter scrolling keeps the line typed in the middle.
func TestPageScrollTypewriter(t *testing.T) {
	e, _, at := pageScroll(t, strings.Repeat("Line.\n", 80), 300)
	e.SetTypewriter(true)
	e.SetCursorOffset(len(e.Text()) / 2)
	typeLines(e, 3)
	offset, view := at()
	mid := e.CursorPosition().Y + e.Position().Y + e.cellHeight()/2 - offset
	if d := mid - view/2; d > e.cellHeight() || d < -e.cellHeight() {
		t.Errorf("the line %.0f from the middle of the view (%.0f)", d, view)
	}
}

// Ctrl+←/→, Ctrl+Backspace/Delete and Ctrl+Home/End, as in every editor.
func TestWordKeys(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("a Mac's are Option and Cmd")
	}
	e := newEditor(t, "One two's three.\nFour", 40)
	ctrl := func(name fyne.KeyName, shift bool) {
		mod := fyne.KeyModifierControl
		if shift {
			mod |= fyne.KeyModifierShift
		}
		e.TypedShortcut(&desktop.CustomShortcut{KeyName: name, Modifier: mod})
	}
	ctrl(fyne.KeyRight, false)
	ctrl(fyne.KeyRight, false)
	if e.CursorOffset() != 9 {
		t.Fatalf("Ctrl+→ twice: at %d", e.CursorOffset())
	}
	ctrl(fyne.KeyLeft, true)
	if e.SelectedText() != "two's" {
		t.Fatalf("Ctrl+Shift+←: %q selected", e.SelectedText())
	}
	ctrl(fyne.KeyEnd, false)
	if e.CursorOffset() != len(e.Text()) {
		t.Fatalf("Ctrl+End: at %d", e.CursorOffset())
	}
	ctrl(fyne.KeyBackspace, false)
	if e.Text() != "One two's three.\n" {
		t.Fatalf("Ctrl+Backspace: %q", e.Text())
	}
	ctrl(fyne.KeyHome, false)
	ctrl(fyne.KeyDelete, false)
	if e.Text() != " two's three.\n" || e.CursorOffset() != 0 {
		t.Fatalf("Ctrl+Home, Ctrl+Delete: %q at %d", e.Text(), e.CursorOffset())
	}
}

// A script shorter than the window gets no room below it, so no scroll bar.
func TestPageScrollShortHasNoRoom(t *testing.T) {
	e, s, _ := pageScroll(t, "INT. BARN - DAY\n\nRain.\n", 300)
	if room := s.Content.MinSize().Height - e.MinSize().Height; room > 3*e.cellHeight() {
		t.Errorf("a short script has %.0f of room below it", room)
	}
}

// In typewriter scrolling even a new script's first line stands in the
// middle: the page has room above it.
func TestPageScrollTypewriterFirstLine(t *testing.T) {
	e, _, at := pageScroll(t, "INT. BARN - DAY\n", 300)
	e.SetTypewriter(true)
	offset, view := at()
	mid := e.CursorPosition().Y + e.Position().Y + e.cellHeight()/2 - offset
	if d := mid - view/2; d > e.cellHeight() || d < -e.cellHeight() {
		t.Errorf("the first line %.0f from the middle of the view (%.0f)", d, view)
	}
	e.SetTypewriter(false)
	if e.Position().Y > 50 {
		t.Errorf("typewriter off: the text still starts at %.0f", e.Position().Y)
	}
}
