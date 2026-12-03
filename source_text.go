// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/LaPingvino/accolade/internal/prose"
)

// The source as the pane shows it to read and to choose from: its
// passages as their page shows them, one paragraph each, a blank line
// between. Any stretch of it can be selected, a few words or several
// chapters, and a selection is a span of the source (srcSpan): the
// words in it, as links name them (textfrag.go). Each passage's place in
// the text is known exactly, so a span and the text's runes map onto
// each other both ways.

// sourceText is the source laid out for reading.
type sourceText struct {
	text  string
	at    []int        // each passage's first rune (its shown text's), in text
	words [][]textWord // each passage's words, as links count them (wordsAt of its shown text)
	runes []int        // each passage's shown text's length, in runes
	lines []int        // each passage's first line in text
}

// sourceTextOf lays the passages out.
func sourceTextOf(ps []passage) *sourceText {
	st := &sourceText{at: make([]int, len(ps)), words: make([][]textWord, len(ps)), runes: make([]int, len(ps)), lines: make([]int, len(ps))}
	var b strings.Builder
	n, line := 0, 0
	write := func(s string) {
		b.WriteString(s)
		n += utf8.RuneCountInString(s)
		line += strings.Count(s, "\n")
	}
	for i, p := range ps {
		if i > 0 {
			write("\n\n")
		}
		switch p.Kind {
		case prose.Heading:
			write(strings.Repeat("#", max(p.Level, 1)) + " ")
		case prose.Quote:
			write("> ")
		case prose.Item:
			write("- ")
		}
		shown := p.shown()
		if p.Kind == prose.Rule {
			shown = "* * *"
		}
		st.at[i], st.lines[i] = n, line
		if p.linkable() {
			st.words[i] = wordsAt(shown)
		}
		st.runes[i] = utf8.RuneCountInString(shown)
		write(shown)
	}
	st.text = b.String()
	return st
}

// offsets is where a span is in the text: runes [start, end).
func (st *sourceText) offsets(sp srcSpan) (start, end int) {
	if sp.First < 0 || sp.Last >= len(st.at) {
		return 0, 0
	}
	start = st.at[sp.First]
	if ws := st.words[sp.First]; sp.From > 0 && sp.From < len(ws) {
		start += ws[sp.From].Start
	}
	end = st.at[sp.Last] + st.runes[sp.Last]
	if ws := st.words[sp.Last]; sp.To > 0 && sp.To <= len(ws) {
		end = st.at[sp.Last] + ws[sp.To-1].End
	}
	return start, max(end, start)
}

// passageAt is the passage the rune at offset is in, or the last before
// it (-1: none).
func (st *sourceText) passageAt(off int) int {
	return sort.Search(len(st.at), func(i int) bool { return st.at[i] > off }) - 1
}

// spanOf is the span of the words runes [start, end) touch; ok false if
// they touch none. A selection over all of a passage's words is the
// whole passage.
func (st *sourceText) spanOf(start, end int) (sp srcSpan, ok bool) {
	if end < start {
		start, end = end, start
	}
	if end == start {
		end = start + 1 // a cursor: the word it is in (or the next)
	}
	// the first word ending after start
	p := max(st.passageAt(start), 0)
	first, from := -1, 0
	for q := p; q < len(st.at) && first < 0; q++ {
		for k, w := range st.words[q] {
			if st.at[q]+w.End > start {
				if st.at[q]+w.Start >= end {
					return srcSpan{}, false // between words, none in it
				}
				first, from = q, k
				break
			}
		}
	}
	if first < 0 {
		return srcSpan{}, false
	}
	// the last word starting before end
	last, to := -1, 0
	for q := st.passageAt(end - 1); q >= first && last < 0; q-- {
		ws := st.words[q]
		for k := len(ws) - 1; k >= 0; k-- {
			if st.at[q]+ws[k].Start < end {
				last, to = q, k+1
				break
			}
		}
	}
	if last < 0 || last == first && to <= from {
		return srcSpan{}, false
	}
	if to == len(st.words[last]) {
		to = 0
	}
	return srcSpan{First: first, From: from, Last: last, To: to}, true
}

// line is the text's line a passage starts on.
func (st *sourceText) line(p int) int { return st.lines[p] }

// passageOfLine is the passage a line of the text is in, or the last
// before it (-1: none).
func (st *sourceText) passageOfLine(line int) int {
	return sort.Search(len(st.lines), func(i int) bool { return st.lines[i] > line }) - 1
}

// contains reports whether span a holds the word of passage p at w.
func (sp srcSpan) contains(p, w int) bool {
	if p < sp.First || p > sp.Last {
		return false
	}
	if p == sp.First && w < sp.From {
		return false
	}
	return !(p == sp.Last && sp.To > 0 && w >= sp.To)
}
