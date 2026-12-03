// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

// Hidden lines: lines kept out of sight that do not open as a fold does
// (Accolade's Open Alone shows one part of the script, a hidden title
// page). The cursor never rests on one: a step into one goes on to the
// next line shown, and a jump into one asks OnHidden first.

// keepShown takes the cursor out of the hidden lines, before a layout. A
// step into them goes on to the next line shown that way (back if there
// is none that way), a selection's anchor kept: an arrow or a word motion
// past the last line shown, the text's very start or end (Ctrl+Home,
// vim's G), the text as it was and the anchor shown. Anything else that
// takes the cursor there (a search's match, Undo, an edit that made its
// line another part's, Go to Line further off) asks OnHidden first,
// which may show the line.
func (e *ScriptEditor) keepShown() {
	e.hidden = nil
	if e.Hidden == nil {
		return
	}
	e.hidden = e.Hidden()
	same := e.buf.Rev() == e.shownRev
	e.shownRev = e.buf.Rev()
	line, _ := e.buf.Position(e.buf.Cursor())
	if !inRanges(e.hidden, line) {
		e.shownLine = line
		return
	}
	prev := e.shownLine
	last := e.buf.LineCount() - 1
	anchorShown := true
	if e.buf.HasSelection() {
		a := e.buf.Anchor()
		al, _ := e.buf.Position(a)
		anchorShown = !inRanges(e.hidden, al)
	}
	step := same && anchorShown && (line == 0 || line == last || !e.shownBetween(prev, line))
	if !step && e.OnHidden != nil && e.OnHidden(line) {
		e.hidden = e.Hidden()
		if !inRanges(e.hidden, line) {
			e.shownLine = line
			return
		}
	}
	forward := line >= prev
	to, ok := e.nextShown(line, forward)
	end := !forward // back: to the end of the line before
	if !ok {
		to, ok = e.nextShown(line, !forward)
		end = forward
	}
	if !ok {
		e.hidden = nil // nothing shown: all of it
		return
	}
	off := e.buf.LineStart(to)
	if end {
		off = e.buf.LineEnd(to)
	}
	e.buf.SetCursor(off, e.buf.HasSelection() && anchorShown)
	e.shownLine = to
}

// inRanges reports whether line is in one of the ranges [from, to).
func inRanges(rs [][2]int, line int) bool {
	for _, r := range rs {
		if line >= r[0] && line < r[1] {
			return true
		}
	}
	return false
}

// shownBetween reports whether a line strictly between a and b is shown.
func (e *ScriptEditor) shownBetween(a, b int) bool {
	if a > b {
		a, b = b, a
	}
	for l := a + 1; l < b; {
		moved := false
		for _, r := range e.hidden {
			if l >= r[0] && l < r[1] {
				l, moved = r[1], true
			}
		}
		if !moved {
			return true
		}
	}
	return false
}

// nextShown is the first line shown after line (before it: back).
func (e *ScriptEditor) nextShown(line int, forward bool) (int, bool) {
	n := e.buf.LineCount()
	step := 1
	if !forward {
		step = -1
	}
	for l := line + step; l >= 0 && l < n; {
		jumped := false
		for _, r := range e.hidden {
			if l >= r[0] && l < r[1] {
				if forward {
					l = r[1]
				} else {
					l = r[0] - 1
				}
				jumped = true
			}
		}
		if !jumped {
			return l, true
		}
	}
	return 0, false
}

// HiddenLine reports whether line is out of sight (Hidden).
func (e *ScriptEditor) HiddenLine(line int) bool { return inRanges(e.hidden, line) }

// shownSpan is the text shown, from the first line shown to the last
// (Select All's while lines are hidden).
func (e *ScriptEditor) shownSpan() (start, end int) {
	if len(e.hidden) == 0 {
		return 0, e.buf.Len()
	}
	first, ok := e.nextShown(-1, true)
	if !ok {
		return 0, e.buf.Len()
	}
	last, _ := e.nextShown(e.buf.LineCount(), false)
	return e.buf.LineStart(first), e.buf.LineEnd(last)
}

// joinsHidden reports whether deleting the character before the cursor
// (after it: !before) would join a hidden line to one shown: a line
// break at the edge of what is shown stays.
func (e *ScriptEditor) joinsHidden(before bool) bool {
	if len(e.hidden) == 0 || e.buf.HasSelection() || e.buf.HasOthers() {
		return false
	}
	cur := e.buf.Cursor()
	line, col := e.buf.Position(cur)
	switch {
	case before && col == 0 && line > 0:
		return inRanges(e.hidden, line-1)
	case !before && cur == e.buf.LineEnd(line) && line+1 < e.buf.LineCount():
		return inRanges(e.hidden, line+1)
	}
	return false
}
