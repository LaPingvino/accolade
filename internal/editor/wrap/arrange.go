// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package wrap

import (
	"strings"

	"github.com/LaPingvino/accolade/internal/editor/cluster"
)

// The page's arrangement in the editor (Joop: "make the editor show what
// the page will show"): what a format prints that is no part of the text
// (a prefix and a postfix, BOB:), a line printed on the row of the line
// before it (Lexington's Join: a parenthetical on the name's line, NAME:
// text, a transition at the end of the action), and an AV script's shot
// and its sound side by side. A row then holds stretches of more than one
// line (Row.Also); what is shown and is not text has no offset, so the
// text, the cursor's places and every offset are the same as without.

// The ways a line goes on the row of the line before it (Format.Join),
// as Lexington's rules.Format.Join has them.
const (
	JoinAfter  = "after"  // right after its text, past the separator
	JoinIndent = "indent" // at its own column, when that row ends before it; else after
	JoinRight  = "right"  // at the right of its own columns, when there is room
)

// The columns of an AV script (Format.Side): a shot's lines in the
// first, the sound after it beside them.
const (
	SideShot  = 1
	SideSound = 2
)

// Seg is a stretch of a row: the runes [Start, End) of logical line Line,
// shown from column Col, its Pre before them and its Post after them
// (shown, not text); Last: the line's last stretch.
type Seg struct {
	Line, Start, End int
	Col              int
	Pre, Post        string
	Last             bool
}

// seg is the row's own stretch.
func (r Row) seg() Seg {
	return Seg{Line: r.Line, Start: r.Start, End: r.End, Col: r.Indent, Pre: r.Pre, Post: r.Post, Last: r.Last}
}

// Segs are the row's stretches in order: its own, then Also.
func (r Row) Segs() []Seg {
	if len(r.Also) == 0 {
		return []Seg{r.seg()}
	}
	return append([]Seg{r.seg()}, r.Also...)
}

// TextCol is the column the stretch's text starts at (past its Pre).
func (s Seg) TextCol() int { return s.Col + cluster.Width(s.Pre) }

// SegCols is how many columns the stretch's text takes.
func (l Layout) SegCols(s Seg) int { return l.cols(s.Start, s.End) }

// segEnd is the column after the stretch (its Post in).
func (l Layout) segEnd(s Seg) int {
	return s.TextCol() + l.cols(s.Start, s.End) + cluster.Width(s.Post)
}

// rowEnd is the column after the row's last stretch.
func (l Layout) rowEnd(r Row) int {
	if len(r.Also) > 0 {
		return l.segEnd(r.Also[len(r.Also)-1])
	}
	return l.segEnd(r.seg())
}

// arranged is whether a format arranges anything (a default format's
// rows are laid out as they always were).
func (f Format) arranged() bool {
	return f.Pre != "" || f.Post != "" || f.Join != "" || f.Side != 0
}

// columns are the format's first column and how many it has, in a text
// width columns wide.
func (f Format) columns(width int) (col, room int) {
	col, room = f.Indent, f.Width
	if col < 0 || col >= width {
		col = 0
	}
	if room <= 0 || col+room > width {
		room = width - col
	}
	return col, room
}

// formatRows are a line's rows in its format, its Pre on the first and
// its Post on the last; first, if not nil, is the first row's column and
// room (a line joined to another's row starts where that row ends).
func formatRows(ln line, base, number, width int, f Format, first *[2]int) []Row {
	line := ln.r
	col, room := f.columns(width)
	pre, post := cluster.Width(f.Pre), cluster.Width(f.Post)
	var rows []Row
	for pos := 0; ; {
		c, r := col, room
		lead := 0
		if pos == 0 {
			if first != nil {
				c, r = first[0], first[1]
			}
			lead = pre
		}
		avail := max(r-lead, 1)
		end := len(line)
		if !ln.fits(pos, len(line), avail-post) {
			lim := avail
			if ln.fits(pos, len(line), avail) {
				lim = max(avail-post, 1) // only the postfix is past the edge: the last word goes down with it
			}
			end = ln.fit(pos, lim)
			for b := end; b > pos+1; b-- {
				if ln.breakable(b) {
					end = b
					break
				}
			}
			for used := ln.cols(pos, end); end < len(line) && line[end] == ' ' && !ln.inside(end) && ln.boundary(end+1) && used < lim; end++ {
				used += ln.w(end)
			}
			end = ln.whole(end, pos)
		}
		done := end == len(line)
		last := end
		for last > pos && line[last-1] == ' ' && !ln.inside(last-1) {
			last--
		}
		shown := lead + ln.cols(pos, last)
		row := Row{Line: number, Start: base + pos, End: base + end, Last: done}
		if pos == 0 {
			row.Pre = f.Pre
		}
		if done {
			row.Post = f.Post
			shown += post
		}
		pad := c
		switch f.Align {
		case 'R':
			pad += max(0, r-shown)
		case 'C':
			pad += max(0, r-shown) / 2
		}
		row.Indent = pad
		rows = append(rows, row)
		if done {
			return rows
		}
		pos = end
	}
}

// firstWord is how many columns the line's first word takes (its leading
// spaces in).
func (ln line) firstWord() int {
	i := 0
	for i < len(ln.r) && ln.r[i] == ' ' {
		i++
	}
	for i < len(ln.r) && ln.r[i] != ' ' {
		i++
	}
	return ln.cols(0, i)
}

// joined is rows with the line joined to the last row (Format.Join), as
// Lexington's layout lays a joined row out: after the row's text past
// the separator, its next rows at its own columns; at its own column
// (indent) when the row ends before it; at the right of its columns
// (right) when it fits there. One that does not fit has rows of its own.
// An empty line takes no columns: it is a column past the row's end (the
// blank lines between two rows joined), the cursor's place on it. With a row centred or at the right (anchor),
// the two are centred or put at the right together, as one.
func (l *Layout) joined(rows []Row, ln line, base, number, width int, f Format, anchor Format) []Row {
	prev := &rows[len(rows)-1]
	end := l.rowEnd(*prev)
	if len(ln.r) == 0 { // (a column past the row's end: the end's place is the row's own)
		prev.Also = append(prev.Also, Seg{Line: number, Start: base, End: base, Col: end + 1, Last: true})
		return rows
	}
	col, room := f.columns(width)
	right := col + room
	n := cluster.Width(f.Pre) + ln.cols(0, len(ln.r)) + cluster.Width(f.Post)
	own := func(f Format) []Row { return append(rows, formatRows(ln, base, number, width, f, nil)...) }
	if f.Join == JoinRight {
		if end+1+n > right {
			f.Align = 'R'
			return own(f)
		}
		prev.Also = append(prev.Also, Seg{Line: number, Start: base, End: base + len(ln.r), Col: right - n, Pre: f.Pre, Post: f.Post, Last: true})
		return rows
	}
	sep := f.Sep
	if sep == "" {
		sep = " "
	}
	if anchor.Align == 'C' || anchor.Align == 'R' { // centred (or at the right) as one
		acol, aroom := anchor.columns(width)
		total := end - prev.Indent + cluster.Width(sep) + n
		if !prev.Last || total > aroom {
			return own(f)
		}
		shift := acol - prev.Indent
		if anchor.Align == 'C' {
			shift += (aroom - total) / 2
		} else {
			shift += aroom - total
		}
		prev.Indent += shift
		for k := range prev.Also {
			prev.Also[k].Col += shift
		}
		prev.Also = append(prev.Also, Seg{Line: number, Start: base, End: base + len(ln.r), Col: end + shift,
			Pre: sep + f.Pre, Post: f.Post, Last: true})
		return rows
	}
	start, pre := end, sep+f.Pre
	if strings.TrimSpace(sep) == "" { // (spaces only: no cells of their own)
		start, pre = end+cluster.Width(sep), f.Pre
	}
	if f.Join == JoinIndent && end+1 <= col {
		start, pre = col, f.Pre
	}
	if start+cluster.Width(pre)+ln.firstWord() > right {
		return own(f) // not even its first word fits: rows of its own
	}
	f.Pre, f.Align = pre, 'L'
	rs := formatRows(ln, base, number, width, f, &[2]int{start, right - start})
	prev.Also = append(prev.Also, rs[0].seg()) // its next rows at its own columns
	return append(rows, rs[1:]...)
}

// side places a line of the sound beside a shot (SideSound): its rows on
// the shot's rows from at on, then rows of their own past them; at is
// where the next goes.
func (l *Layout) side(rows []Row, ln line, base, number, width int, f Format, at int) ([]Row, int) {
	for _, r := range formatRows(ln, base, number, width, f, nil) {
		if at < len(rows) {
			rows[at].Also = append(rows[at].Also, r.seg())
		} else {
			rows = append(rows, r)
		}
		at++
	}
	return rows, at
}
