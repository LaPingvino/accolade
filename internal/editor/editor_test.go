// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import (
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func newEditor(t *testing.T, text string, columns int) *ScriptEditor {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	e := New(text)
	w := test.NewWindow(e)
	t.Cleanup(w.Close)
	e.Resize(fyne.NewSize(e.cellWidth()*float32(columns)+1, 300))
	w.Canvas().Focus(e)
	return e
}

func key(e *ScriptEditor, name fyne.KeyName) { e.TypedKey(&fyne.KeyEvent{Name: name}) }

func shift(e *ScriptEditor, down bool) {
	if down {
		e.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	} else {
		e.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	}
}

// gridText is what the grid shows, one string per row.
func gridText(e *ScriptEditor) []string {
	var out []string
	for i := range e.grid.Rows {
		out = append(out, strings.TrimRight(e.grid.RowText(i), " "))
	}
	return out
}

func TestTypingAndEditingKeys(t *testing.T) {
	e := newEditor(t, "", 40)
	var changes int
	e.OnChanged = func(string) { changes++ }
	test.Type(e, "INT. BARN")
	key(e, fyne.KeyReturn)
	test.Type(e, "Rainn")
	key(e, fyne.KeyBackspace)
	key(e, fyne.KeyLeft)
	key(e, fyne.KeyLeft)
	key(e, fyne.KeyDelete) // removes the "i"
	if got := e.Text(); got != "INT. BARN\nRan" {
		t.Errorf("text %q", got)
	}
	if changes != len("INT. BARN")+1+len("Rainn")+2 {
		t.Errorf("OnChanged called %d times", changes)
	}
}

func TestWrappingAndResize(t *testing.T) {
	e := newEditor(t, "Rain hammers the roof.", 10)
	if got := gridText(e); strings.Join(got, "|") != "Rain|hammers|the roof." {
		t.Errorf("wrapped rows %q", got)
	}
	e.Resize(fyne.NewSize(e.cellWidth()*40+1, 300))
	if e.Columns() != 40 || len(e.grid.Rows) != 1 {
		t.Errorf("after widening: %d columns, %d rows", e.Columns(), len(e.grid.Rows))
	}
}

func TestVerticalMovesKeepColumn(t *testing.T) {
	e := newEditor(t, "abcdef\nab\nabcdef", 40)
	e.Buffer().SetCursor(4, false) // "abcd|ef"
	key(e, fyne.KeyDown)           // short line: end of "ab"
	if e.Buffer().Cursor() != 9 {
		t.Fatalf("down to the short line: %d", e.Buffer().Cursor())
	}
	key(e, fyne.KeyDown) // back to column 4
	if e.Buffer().Cursor() != 14 {
		t.Errorf("down again: %d, want 14 (column kept)", e.Buffer().Cursor())
	}
	key(e, fyne.KeyUp)
	key(e, fyne.KeyUp)
	key(e, fyne.KeyUp) // past the top: start of text
	if e.Buffer().Cursor() != 0 {
		t.Errorf("up past the top: %d", e.Buffer().Cursor())
	}
}

func TestHomeEndOnWrappedRow(t *testing.T) {
	e := newEditor(t, "Rain hammers the roof.", 10) // "Rain " | "hammers " | "the roof."
	e.Buffer().SetCursor(8, false)                  // in "hammers"
	key(e, fyne.KeyHome)
	if e.Buffer().Cursor() != 5 {
		t.Errorf("Home: %d, want 5", e.Buffer().Cursor())
	}
	key(e, fyne.KeyEnd)
	if e.Buffer().Cursor() != 12 {
		t.Errorf("End: %d, want 12 (before the wrap)", e.Buffer().Cursor())
	}
}

func TestShiftSelectionAndClipboard(t *testing.T) {
	e := newEditor(t, "one two three", 40)
	clip := test.NewClipboard()
	e.Buffer().SetCursor(4, false)
	shift(e, true)
	for i := 0; i < 3; i++ {
		key(e, fyne.KeyRight)
	}
	shift(e, false)
	if e.Buffer().SelectedText() != "two" {
		t.Fatalf("selected %q", e.Buffer().SelectedText())
	}
	e.TypedShortcut(&fyne.ShortcutCut{Clipboard: clip})
	if e.Text() != "one  three" || clip.Content() != "two" {
		t.Errorf("cut: %q, clipboard %q", e.Text(), clip.Content())
	}
	e.TypedShortcut(&fyne.ShortcutPaste{Clipboard: clip})
	e.TypedShortcut(&fyne.ShortcutPaste{Clipboard: clip})
	if e.Text() != "one twotwo three" {
		t.Errorf("paste: %q", e.Text())
	}
	e.TypedShortcut(&fyne.ShortcutUndo{})
	if e.Text() != "one two three" {
		t.Errorf("undo of a paste is one step: %q", e.Text())
	}
	e.TypedShortcut(&fyne.ShortcutRedo{})
	e.TypedShortcut(&fyne.ShortcutSelectAll{})
	e.TypedShortcut(&fyne.ShortcutCopy{Clipboard: clip})
	if clip.Content() != e.Text() {
		t.Errorf("select all + copy: %q", clip.Content())
	}
	key(e, fyne.KeyLeft) // collapses the selection to its start
	if e.Buffer().HasSelection() || e.Buffer().Cursor() != 0 {
		t.Errorf("left with a selection: cursor %d", e.Buffer().Cursor())
	}
}

func TestSelectionAndCursorStyles(t *testing.T) {
	e := newEditor(t, "abc", 40)
	e.Buffer().Select(1, 2)
	e.changed(false)
	row := e.grid.Rows[0]
	if row.Cells[1].Style == nil || row.Cells[0].Style != nil {
		t.Errorf("selection style on the wrong cells")
	}
	if row.Cells[2].Style == nil {
		t.Errorf("cursor cell (offset 2) not drawn")
	}
	e.FocusLost()
	if e.grid.Rows[0].Cells[2].Style != nil {
		t.Errorf("cursor drawn without focus")
	}
}

func TestPageColumnIsCentred(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	e := New(strings.Repeat("word ", 60))
	s := NewPageScroll(e, 40)
	w := test.NewWindow(s)
	t.Cleanup(w.Close)
	col := e.cellWidth() * 40

	w.Resize(fyne.NewSize(col*2, 400))
	if e.Columns() != 40 {
		t.Errorf("wide window: %d columns, want 40", e.Columns())
	}
	left, right := e.Position().X, s.Size().Width-e.Position().X-e.Size().Width
	if left < col/3 || abs(left-right) > 2 {
		t.Errorf("column not centred: %v left, %v right", left, right)
	}

	w.Resize(fyne.NewSize(col/2, 400))
	if e.Columns() >= 40 || e.Position().X > 1 {
		t.Errorf("narrow window: %d columns at x=%v, want the full width", e.Columns(), e.Position().X)
	}
}

func TestClickInMarginPlacesCursor(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	e := New("first line\nsecond line")
	s := NewPageScroll(e, 40)
	w := test.NewWindow(s)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(e.cellWidth()*80, 300))

	row2 := e.Position().Y + e.cellHeight()*1.5
	test.TapCanvas(w.Canvas(), fyne.NewPos(e.Position().X/2, row2))
	if got := e.CursorOffset(); got != len("first line\n") {
		t.Errorf("click left of the second line: cursor at %d, want its start", got)
	}
	// the right margin's middle: its edge has the scroll bar (the page
	// scrolls on past the last line, so even two lines have one)
	right := e.Position().X + e.Size().Width
	test.TapCanvas(w.Canvas(), fyne.NewPos((right+s.Size().Width)/2, e.Position().Y+e.cellHeight()/2))
	if got := e.CursorOffset(); got != len("first line") {
		t.Errorf("click right of the first line: cursor at %d, want its end", got)
	}
}

func abs(f float32) float32 { return max(f, -f) }

// In a scroll, the grid holds the rows in view (and a margin), not a
// whole long script's: those took seconds at every resize and keystroke.
func TestOnlyRowsInViewAreDrawn(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	var b strings.Builder
	for i := 0; i < 3000; i++ {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	e := New(b.String())
	s := NewPageScroll(e, 40)
	w := test.NewWindow(s)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(500, 400))
	if n := len(e.grid.Rows); n == 0 || n > 400 {
		t.Fatalf("the grid holds %d of %d rows", n, len(e.layout.Rows))
	}
	if got := strings.TrimSpace(e.grid.RowText(0)); got != "line 0" {
		t.Errorf("first row %q", got)
	}
	// scrolled far down: the rows there are drawn, where they belong
	s.ScrollToOffset(fyne.NewPos(0, e.cellHeight()*2000))
	s.OnScrolled(s.Offset)
	if e.gridFirst > 2000 || e.gridEnd <= 2000 {
		t.Fatalf("row 2000 not in the grid's %d..%d", e.gridFirst, e.gridEnd)
	}
	if got := strings.TrimSpace(e.grid.RowText(2000 - e.gridFirst)); got != "line 2000" {
		t.Errorf("row 2000 is %q", got)
	}
	if y := e.grid.Position().Y; y != float32(e.gridFirst)*e.cellHeight() {
		t.Errorf("grid at %v, want %v", y, float32(e.gridFirst)*e.cellHeight())
	}
	if got := strings.TrimSpace(string(e.GridRow(2500).Cells[0].Rune)); got != "l" {
		t.Errorf("GridRow outside the grid: %q", got)
	}
}

// The editor keeps Tab (Fyne otherwise moves the focus on and Tab never
// arrives); Ctrl+Tab and Ctrl+Shift+Tab leave it.
func TestTabStaysCtrlTabLeaves(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	e := New("INT. A - DAY\n")
	other := widget.NewEntry()
	w := test.NewWindow(container.NewVBox(e, other))
	t.Cleanup(w.Close)
	if !e.AcceptsTab() {
		t.Fatal("the editor does not keep Tab")
	}
	w.Canvas().Focus(e)
	e.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyTab, Modifier: fyne.KeyModifierControl})
	if w.Canvas().Focused() != other {
		t.Errorf("Ctrl+Tab: focus on %T", w.Canvas().Focused())
	}
	w.Canvas().Focus(e)
	e.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyTab, Modifier: fyne.KeyModifierControl | fyne.KeyModifierShift})
	if w.Canvas().Focused() != other { // the only other stop, going back
		t.Errorf("Ctrl+Shift+Tab: focus on %T", w.Canvas().Focused())
	}
}

// What a screen reader reads of the editor: its text, the caret while it
// has the focus, the selection and the lines as shown (wrapped).
func TestAccessibility(t *testing.T) {
	e := newEditor(t, "INT. BARN - DAY\n\nRain falls on the roof all night long.", 20)
	if e.AccessibilityLabel() != "Script" || e.AccessibilityRole() != "textArea" {
		t.Errorf("label %q role %q", e.AccessibilityLabel(), e.AccessibilityRole())
	}
	e.AccessibilitySetCaret(5)
	if e.AccessibilityCaret() != 5 {
		t.Errorf("caret %d", e.AccessibilityCaret())
	}
	e.AccessibilitySetSelection(0, 4)
	if s, end := e.AccessibilitySelection(); s != 0 || end != 4 || e.SelectedText() != "INT." {
		t.Errorf("selection %d-%d %q", s, end, e.SelectedText())
	}
	lines := e.AccessibilityTextLines()
	if lines[0] != 0 || len(lines) < 4 { // the long line wraps at 20 columns
		t.Errorf("lines %v", lines)
	}
	text := []rune(e.AccessibilityText())
	if got := string(text[lines[2]:lines[3]]); !strings.HasPrefix(got, "Rain") {
		t.Errorf("third line %q", got)
	}
	e.FocusLost()
	if e.AccessibilityCaret() != -1 {
		t.Error("caret without the focus")
	}
}

// A wide character takes two cells, a combining accent none of its own:
// the cursor after them is drawn where wrap counts its column, and a click
// there puts it back.
func TestWideAndCombining(t *testing.T) {
	e := newEditor(t, "田永望 êt", 40)
	e.FocusGained()
	e.Buffer().SetCursor(2, false) // before 望
	e.changed(false)
	cells := e.grid.Rows[0].Cells
	if cells[1].Rune != wideFill || cells[4].Rune != '望' || cells[4].Style == nil || cells[5].Style == nil {
		t.Errorf("cursor on 望: %+v", cells[:6])
	}
	if got := e.grid.RowText(0); !strings.HasPrefix(got, "田永望 êt") {
		t.Errorf("row %q", got)
	}
	e.Buffer().SetCursor(6, false) // before t, after ê (e + U+0302)
	e.changed(false)
	cells = e.grid.Rows[0].Cells
	if cells[9].Rune != 't' || cells[9].Style == nil || cells[8].Style != nil {
		t.Errorf("cursor on t: %+v", cells[7:10])
	}
	pos := e.CursorPosition()
	if want := float32(e.gutter()+8) * e.cellWidth(); pos.X != want {
		t.Errorf("cursor at %v, want %v", pos.X, want)
	}
	if off := e.offsetAt(fyne.NewPos(pos.X+1, 1)); off != 6 {
		t.Errorf("click at the cursor: offset %d", off)
	}
}

// Out of sight, an edit is laid out only when asked for (a row, the
// cursor's place) or back in sight.
func TestOffstage(t *testing.T) {
	e := New("one")
	e.SetOffstage(true)
	rev := e.laid.key.rev
	e.Replace(3, 3, " two")
	if e.laid.key.rev != rev || !e.stale {
		t.Fatal("laid out out of sight")
	}
	row := e.GridRow(0)
	var got []rune
	for _, c := range row.Cells {
		got = append(got, c.Rune)
	}
	if !strings.Contains(string(got), "one two") {
		t.Errorf("the row asked for: %q", string(got))
	}
	e.Replace(0, 0, ">")
	e.SetOffstage(false)
	if e.stale || e.laid.key.rev != e.Buffer().Rev() {
		t.Error("not laid out back in sight")
	}
}
