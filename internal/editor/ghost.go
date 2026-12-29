// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import (
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor/cluster"
)

// Ghost text: a suggestion drawn dimmed after the cursor, as a tag is
// drawn after a line (Tags) — not text, never in the buffer, and the
// cursor never goes into it. The caller sets Ghost (or SetGhost) to
// the continuation it offers at the cursor and clears it when the
// writing moves on; taking it is the caller's edit, as one undo step.
//
// It is drawn only where it can be read as the cursor's continuation:
// the cursor at its line's end, nothing selected, the line not folded
// away and not read right to left (there the continuation belongs at
// the row's other end, which this drawing does not do — a caller that
// must not offer what cannot be seen checks the line's direction
// itself). A tag on the same row gives way to it. What does not fit
// the row is cut, without an ellipsis: the row shows as much of the
// suggestion as there is room for, and the whole of it is still the
// caller's to insert.

// SetGhost sets the ghost text and redraws the rows with it (the
// text's layout kept, as RedrawMarks): setting Ghost directly and
// calling Refresh does the same at the price of laying the whole
// script out again.
func (e *ScriptEditor) SetGhost(s string) {
	if e.Ghost == s {
		return
	}
	e.Ghost = s
	e.relayout()
}

// ghostOnRow reports whether the ghost text is drawn on row i.
func (e *ScriptEditor) ghostOnRow(i int) bool {
	if e.Ghost == "" || i != e.draw.curRow || i < 0 || i >= len(e.layout.Rows) {
		return false
	}
	r := e.layout.Rows[i]
	if e.blockAt[r.Line] || e.foldAt[r.Line] || e.rowRTL(i) {
		return false
	}
	if e.draw.selStart != e.draw.selEnd {
		return false
	}
	if segs := r.Segs(); len(segs) == 0 || segs[len(segs)-1].Line != r.Line {
		return false // another line is shown after this one on the row (arrange.go)
	}
	if r.Line >= len(e.laid.lines) || r.Line >= len(e.draw.lineStart) {
		return false
	}
	end := e.draw.lineStart[r.Line] + utf8.RuneCountInString(e.laid.lines[r.Line])
	return e.buf.Cursor() == end
}

// drawGhost puts the ghost text's cells in b after row i's text, in
// the dim colour and italic, cut to the room the row has left (the
// last column clear, as a tag's). The cursor is drawn over its first
// cell by the caller (rowCells), so where the writing is stays plain.
func (e *ScriptEditor) drawGhost(b *rowBuilder, i int) {
	if !e.ghostOnRow(i) {
		return
	}
	for b.width() < e.draw.gutter+e.draw.curCol {
		b.plain(' ', nil)
	}
	room := e.columns - b.width() - 1
	if room <= 0 {
		return
	}
	rs := []rune(e.Ghost)
	ws := cluster.Cells(rs)
	used, n := 0, 0
	for n < len(rs) {
		end, w := cluster.End(rs, n), 0
		for _, c := range ws[n:end] {
			w += c
		}
		if used+w > room {
			break
		}
		used, n = used+w, end
	}
	if n == 0 {
		return
	}
	_, _, dim := ElementColors(e.draw.th, e.draw.v)
	style := &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Italic: true}, FGColor: dim}
	b.label(rs[:n], func(int) widget.TextGridStyle { return style })
}
