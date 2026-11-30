// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import "golang.org/x/text/unicode/bidi"

// The interface's own text in a right-to-left language (Accolade's labels
// in Arabic or Hebrew) is laid out with the same bidi algorithm as the
// script's lines: these are the editor's levels and order, for a widget
// that draws a paragraph piece by piece.

// Piece is a stretch of a line the text drawer draws whole: its text in
// the order written, and its embedding level (odd: right to left).
type Piece struct {
	Text  string
	Level int8
}

// ParagraphRTL is a paragraph's direction by its first strong letter
// (rule P2), or def for a paragraph with none ("…", "12").
func ParagraphRTL(rs []rune, def bool) bool {
	for _, r := range rs {
		switch bidiClass(r) {
		case bidi.L:
			return false
		case bidi.R, bidi.AL:
			return true
		}
	}
	return def
}

// HasRTL tells whether rs holds a right-to-left letter.
func HasRTL(rs []rune) bool {
	for _, r := range rs {
		if c := bidiClass(r); c == bidi.R || c == bidi.AL {
			return true
		}
	}
	return false
}

// ParagraphLevels are the embedding levels of a paragraph's characters
// read in the direction given.
func ParagraphLevels(rs []rune, rtl bool) []int8 { return bidiLevels(rs, rtl) }

// Pieces are a line's pieces (rs at levels lv, a stretch of a paragraph's
// levels) in the order they are drawn, left to right. A neutral in right
// to left text stands alone, mirrored ("(" becomes ")"): the text drawer
// would read it left to right.
func Pieces(rs []rune, lv []int8) []Piece {
	if len(rs) == 0 {
		return nil
	}
	joins := bidiJoins(rs, lv)
	piece := make([]int, len(rs)) // each character's piece, in the order written
	starts := []int{0}
	for k := 1; k < len(rs); k++ {
		if !joins[k] {
			starts = append(starts, k)
		}
		piece[k] = len(starts) - 1
	}
	text := func(p int) string {
		from, to := starts[p], len(rs)
		if p+1 < len(starts) {
			to = starts[p+1]
		}
		s := rs[from:to]
		if lv[from]%2 == 1 && len(s) == 1 {
			if m, ok := mirrorRune[s[0]]; ok {
				return string(m)
			}
		}
		return string(s)
	}
	var out []Piece
	last := -1
	for _, k := range visualOrder(lv) {
		if p := piece[k]; p != last {
			out = append(out, Piece{Text: text(p), Level: lv[starts[p]]})
			last = p
		}
	}
	return out
}

// mirrorRune is a bracket's or quote's mirror image (Bidi_Mirroring_Glyph),
// for the ones interface text uses.
var mirrorRune = map[rune]rune{
	'(': ')', ')': '(', '[': ']', ']': '[', '{': '}', '}': '{', '<': '>', '>': '<',
	'«': '»', '»': '«', '‹': '›', '›': '‹',
}
