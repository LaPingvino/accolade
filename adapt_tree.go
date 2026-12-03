// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
)

// The script's parts that adapt the source, at any level (Joop, adapting
// "Kredu min, sinjorino!": "a kind of fractal workflow, from high level
// to details at any point"). A link belongs to the part it is written
// in, and a part's link covers what is inside it:
//
//   - on a section's heading, or in its lead (before its first scene or
//     part): the section's, an act or a sequence adapting a block;
//   - in a beat (a synopsis standing on its own, `= …`), or on the line
//     right under it: the beat's;
//   - in a heading's own synopsis, or anywhere else in a scene: the
//     scene's;
//   - before the first heading: the script's own.
//
// Nothing is stored apart from the text: the tree is read from it.

// nodeKind is what a part of the script is.
type nodeKind int

const (
	nodeScript nodeKind = iota // the whole script (what comes before any heading)
	nodeSection
	nodeBeat
	nodeScene
)

// adaptNode is a part of the script, lines [Line, End).
type adaptNode struct {
	Kind      nodeKind
	Line, End int
	Text      string // its heading, or the beat's synopsis
	Parent    int    // the part it is in (-1: the script's)
	Depth     int    // the script 0, a section in it 1, …
	Item      int    // its outline item (-1: the script, a beat)
	Links     []int  // its own links (the model's indexes)
}

// adaptTree is the script's parts, in the text's order (the script's
// first), and its outline.
type adaptTree struct {
	nodes []adaptNode
	items []outlineItem
	lines []string
}

// adaptTreeOf reads the parts of a script, and gives each of its links
// (parseLinks') to the part it is in.
func adaptTreeOf(text string, starts []string, links []sourceLink) *adaptTree {
	lines := strings.Split(text, "\n")
	t := &adaptTree{items: outlineOf(text, starts), lines: lines}
	n := len(lines)
	t.nodes = []adaptNode{{Kind: nodeScript, Line: 0, End: n, Parent: -1, Item: -1}}
	var open []int // the sections around, outermost first
	lastItem := -1
	closeTo := func(line int) {
		if lastItem >= 0 && t.nodes[lastItem].Kind == nodeScene {
			t.nodes[lastItem].End = line
		}
	}
	for i, it := range t.items {
		closeTo(it.Line)
		parent := 0
		if !it.Scene {
			for len(open) > 0 && t.items[t.nodes[open[len(open)-1]].Item].Level >= it.Level {
				t.nodes[open[len(open)-1]].End = it.Line
				open = open[:len(open)-1]
			}
		}
		if len(open) > 0 {
			parent = open[len(open)-1]
		}
		kind := nodeSection
		if it.Scene {
			kind = nodeScene
		}
		t.nodes = append(t.nodes, adaptNode{Kind: kind, Line: it.Line, End: n, Text: it.Text, Parent: parent,
			Depth: t.nodes[parent].Depth + 1, Item: i})
		self := len(t.nodes) - 1
		if !it.Scene {
			open = append(open, self)
		}
		lastItem = self
		for _, lo := range it.Loose {
			t.nodes = append(t.nodes, adaptNode{Kind: nodeBeat, Line: lo.Line, End: beatParaEnd(lines, lo.Line), Text: lo.Text,
				Parent: self, Depth: t.nodes[self].Depth + 1, Item: -1})
		}
	}
	for k, l := range links {
		o := t.owner(l.Line)
		t.nodes[o].Links = append(t.nodes[o].Links, k)
	}
	return t
}

// beatParaEnd is the line after a beat that starts at line: its synopsis
// lines and the notes right under them.
func beatParaEnd(lines []string, line int) int {
	k := line + 1
	for k < len(lines) {
		s := strings.TrimSpace(lines[k])
		if !isSynopsisLine(s) && !isNoteLine(s) {
			break
		}
		k++
	}
	return k
}

// at is the part a line is in: the deepest whose lines hold it.
func (t *adaptTree) at(line int) int {
	k := 0
	for i, n := range t.nodes {
		if n.Line > line {
			break
		}
		k = i
	}
	for k > 0 && line >= t.nodes[k].End {
		k = t.nodes[k].Parent
	}
	return max(k, 0)
}

// owner is the part a link on line belongs to (see the top of the file).
func (t *adaptTree) owner(line int) int {
	return t.at(line)
}

// inside reports whether part a is part b or inside it.
func (t *adaptTree) inside(a, b int) bool {
	for ; a >= 0; a = t.nodes[a].Parent {
		if a == b {
			return true
		}
	}
	return false
}

// under are the links of part k and of every part inside it; the
// script's own (before its first heading) alone: not all of it.
func (t *adaptTree) under(k int) []int {
	if k == 0 {
		return t.nodes[0].Links
	}
	var out []int
	for i := k; i < len(t.nodes); i++ {
		if i == k || t.inside(i, k) {
			out = append(out, t.nodes[i].Links...)
		}
	}
	return out
}

// linkedAbove is the nearest part around k (not k) with links of its
// own; -1 if none.
func (t *adaptTree) linkedAbove(k int) int {
	for a := t.nodes[k].Parent; a >= 0; a = t.nodes[a].Parent {
		if len(t.nodes[a].Links) > 0 {
			return a
		}
	}
	return -1
}

// name is how a part is called: its heading, the beat's first words.
func (t *adaptTree) name(k int) string {
	n := t.nodes[k]
	switch n.Kind {
	case nodeScript:
		return T("Before the first scene")
	case nodeBeat:
		return "= " + shortQuote(n.Text)
	}
	return n.Text
}
