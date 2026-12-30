// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import (
	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/editor/wrap"
	"github.com/LaPingvino/inquire/syntax"
)

// A headless editor is the editor without a window: its text, cursor,
// selections, undo, keys and hooks, laid out as ever (wrapped,
// arranged, classified, folded), but never drawn by Fyne and never
// asking for a running app or its theme. A terminal (accolade --tui)
// draws it itself from View; vim's and helix's keys, which drive a
// ScriptEditor, drive this one the same way.

// NewHeadless creates a headless editor holding text, wrapped to columns.
func NewHeadless(text string, columns int) *ScriptEditor {
	e := &ScriptEditor{buf: buffer.New(text), columns: max(columns, 1), goalCol: -1, headless: true, pageSize: 24}
	e.grid = newRunGrid(e)
	e.ExtendBaseWidget(e)
	e.relayout()
	return e
}

// Headless reports whether the editor is headless (NewHeadless).
func (e *ScriptEditor) Headless() bool { return e.headless }

// SetColumns wraps the text to n columns: a headless editor's width (a
// window's follows its size).
func (e *ScriptEditor) SetColumns(n int) {
	if n = max(n, 1); n != e.columns {
		e.columns = n
		e.relayout()
	}
}

// SetPageRows is how many rows a headless editor shows: Page Up and Page
// Down move by them.
func (e *ScriptEditor) SetPageRows(n int) { e.pageSize = max(n, 1) }

// View is the text as laid out now, for a front end that draws it itself.
type View struct {
	Text   []rune
	Layout wrap.Layout // its rows, folded lines left out
	Kinds  []syntax.Kind
	// Inline is a Markdown line's emphasis, code and links, by line;
	// LineStart each line's first offset
	Inline    map[int][]syntax.Span
	LineStart []int
	// Folded are the folded headings' lines (" …" after them); Blocks the
	// folded blocks' lines, drawn as BlockLabel
	Folded, Blocks map[int]bool
	// Gutter is the columns before the text (line numbers, fold marks)
	Gutter int
	// Ghost is the suggestion to draw dimmed after the cursor
	// (ScriptEditor.Ghost, ghost.go), "" for none: not text, and only
	// the cursor at its line's end has one drawn
	Ghost string
	// GhostSegs is the ghost wrapped to the editor's width: the
	// first segment on the cursor's row, the rest on extra rows
	// under it, pushing the text below down (ghost.go)
	GhostSegs []string
}

// View lays the editor out if it must and gives what it shows.
func (e *ScriptEditor) View() View {
	e.fresh()
	return View{Text: e.laid.text, Layout: e.layout, Kinds: e.laid.kinds, Inline: e.laid.inline, LineStart: e.laid.lineStart,
		Folded: e.foldAt, Blocks: e.blockAt, Gutter: e.gutter(), Ghost: e.Ghost, GhostSegs: e.draw.ghostSegs}
}

// BlockLabel is what a folded block's line shows instead of its text.
func (e *ScriptEditor) BlockLabel(line int) string {
	if e.FoldLabel != nil {
		return e.FoldLabel(line)
	}
	return "…"
}

// RowRTL reports whether row i reads right to left.
func (e *ScriptEditor) RowRTL(i int) bool { return e.rowRTL(i) }
