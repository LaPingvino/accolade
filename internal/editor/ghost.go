// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import (
	"strings"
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
// itself). A tag on the same row gives way to it.
//
// A ghost longer than the row wraps (Joop, 2026-12-30: the writing
// prompt overran the text space instead of wrapping): the first
// segment fills the cursor's row, the rest continue on extra
// display rows under it, indented as the line is, pushing the text
// below down while the ghost stands — never cut, never over the
// editor's edge, at any width. The extra rows are display only:
// layout.Rows, offsets and the cursor never see them, and the
// display-row mapping (displayRow) is the one place that knows.

// SetGhost sets the ghost text and redraws the rows with it (the
// text's layout kept, as RedrawMarks): setting Ghost directly and
// calling Refresh does the same at the price of laying the whole
// script out again.
func (e *ScriptEditor) SetGhost(s string) {
	e.layoutMu.Lock()
	defer e.layoutMu.Unlock()
	if e.Ghost == s {
		return
	}
	e.Ghost = s
	e.relayoutLocked()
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

// GhostSegments wraps ghost text to the room there is: firstRoom
// columns on the cursor's row, contRoom on each continuation row
// under it. Words wrap whole where they can, a word longer than a
// row breaks across rows, and no segment is wider than its room
// (a room of 0 gives an empty first segment: the ghost starts on
// the row below). Shared by the window's editor and the terminal,
// so both wrap the same suggestion the same way.
func GhostSegments(ghost string, firstRoom, contRoom int) []string {
	if ghost == "" {
		return nil
	}
	contRoom = max(contRoom, 1)
	var segs []string
	room := firstRoom
	rest := ghost
	for rest != "" {
		if room <= 0 {
			segs = append(segs, "")
			room = contRoom
			continue
		}
		if cluster.Width(rest) <= room {
			segs = append(segs, rest)
			break
		}
		// the widest prefix that fits, cut at its last space if
		// that space is not the segment's first character (a
		// leading space is the ghost's own: " that." after a word)
		rs := []rune(rest)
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
			n = cluster.End(rs, 0) // one cluster wider than the room: it goes anyway, alone
		}
		cut := n
		if i := strings.LastIndex(string(rs[:n]), " "); i > 0 {
			cut = len([]rune(string(rs[:n])[:i]))
		}
		segs = append(segs, string(rs[:cut]))
		rest = strings.TrimPrefix(string(rs[cut:]), " ")
		room = contRoom
	}
	return segs
}

// ghostSegments is the ghost as wrapped for this editor now, or
// nil when none is drawn. spare is the columns kept clear at the
// right edge (the window's scroll bar; the terminal keeps none).
func (e *ScriptEditor) ghostSegments(spare int) []string {
	if !e.ghostOnRow(e.draw.curRow) {
		return nil
	}
	r := e.layout.Rows[e.draw.curRow]
	firstRoom := e.columns - (e.draw.gutter + e.draw.curCol) - spare
	contRoom := e.columns - e.draw.gutter - r.Indent - spare
	return GhostSegments(e.Ghost, firstRoom, contRoom)
}

// ghostExtra is how many extra display rows the wrapped ghost
// takes under the cursor's row.
func (e *ScriptEditor) ghostExtra() int {
	return max(len(e.draw.ghostSegs)-1, 0)
}

// displayRows is how many rows are shown: the layout's, plus the
// ghost's continuation rows.
func (e *ScriptEditor) displayRows() int {
	return len(e.layout.Rows) + e.ghostExtra()
}

// displayRow maps a display row to its layout row, or to the
// ghost segment it shows (seg >= 1: a continuation row, layout
// row -1).
func (e *ScriptEditor) displayRow(d int) (row, seg int) {
	extra := e.ghostExtra()
	if extra == 0 || d <= e.draw.curRow {
		return d, 0
	}
	if d <= e.draw.curRow+extra {
		return -1, d - e.draw.curRow
	}
	return d - extra, 0
}

// layoutToDisplay is the display row a layout row is drawn on:
// below the ghost's continuation rows, shifted by them.
func (e *ScriptEditor) layoutToDisplay(row int) int {
	if row > e.draw.curRow {
		return row + e.ghostExtra()
	}
	return row
}

// ghostStyle is the dim italic a ghost is drawn in.
func (e *ScriptEditor) ghostStyle() widget.TextGridStyle {
	_, _, dim := ElementColors(e.draw.th, e.draw.v)
	return &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Italic: true}, FGColor: dim}
}

// drawGhost puts the ghost's first segment in b after row i's
// text; the rest are continuation rows (ghostRowCells). The
// cursor is drawn over its first cell by the caller (rowCells),
// so where the writing is stays plain.
func (e *ScriptEditor) drawGhost(b *rowBuilder, i int) {
	if !e.ghostOnRow(i) || len(e.draw.ghostSegs) == 0 {
		return
	}
	for b.width() < e.draw.gutter+e.draw.curCol {
		b.plain(' ', nil)
	}
	style := e.ghostStyle()
	b.label([]rune(e.draw.ghostSegs[0]), func(int) widget.TextGridStyle { return style })
}

// ghostRowCells is a ghost continuation row: the gutter and the
// line's indent blank, then the segment dimmed.
func (e *ScriptEditor) ghostRowCells(seg int) (widget.TextGridRow, []cellCol, int, int) {
	b := rowBuilder{}
	indent := 0
	if e.draw.curRow < len(e.layout.Rows) {
		indent = e.layout.Rows[e.draw.curRow].Indent
	}
	for c := 0; c < e.draw.gutter+indent; c++ {
		b.plain(' ', nil)
	}
	style := e.ghostStyle()
	b.label([]rune(e.draw.ghostSegs[seg]), func(int) widget.TextGridStyle { return style })
	return widget.TextGridRow{Cells: b.cells}, b.cols, len(b.cells), len(b.cells)
}
