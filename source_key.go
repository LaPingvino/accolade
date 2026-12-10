// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"

	"github.com/LaPingvino/inquire/cite"
	"github.com/LaPingvino/inquire/model"
)

// A source passage's key: its text (Plain, Shown) and so its words, by
// which the script's links and marks find it again (passage.Words).
// Saved links hold those words, so they are read here exactly as they
// were when the links were made: Markdown read by goldmark (GitHub's,
// with footnotes: imageMarkdown), its text taken node by node, as
// InQuire's prose package read it before InQuire's one model. The model
// (mdtext) reads Markdown more faithfully — escapes and entities
// resolved, a link's target once after all its text, non-breaking
// spaces made spaces, no www. links or task marks — and each of those
// would change some passage's words, and so lose its links. The
// passages' Markdown, what the source pane shows, is the model's.

// keyBlock is a block of the source as its key reads it.
type keyBlock struct {
	kind      model.Kind // Para, Heading, Quote, List, Item, Code, Break, Table
	level     int
	spans     []keySpan
	children  []*keyBlock
	ordered   bool
	start     int // an ordered list's first number
	text      string
	rows      [][][]keySpan
	from, end int // where it is in the source (bytes; -1: not known)
}

// keySpan is text with the link it is in, a line break or a footnote.
type keySpan struct {
	text string
	link string
	brk  bool
	note []*keyBlock
}

// keyBlocks are Markdown's top-level blocks as the key reads them; HTML
// blocks and the footnotes' list are left out (their notes are the
// spans' that refer to them).
func keyBlocks(src string) []*keyBlock {
	source := []byte(src)
	root := imageMarkdown.Parser().Parse(text.NewReader(source))
	r := &keyReader{src: source, notes: map[int][]*keyBlock{}}
	for n := root.FirstChild(); n != nil; n = n.NextSibling() { // the footnotes first: their links come before them
		if list, ok := n.(*east.FootnoteList); ok {
			for f := list.FirstChild(); f != nil; f = f.NextSibling() {
				if fn, ok := f.(*east.Footnote); ok {
					r.notes[fn.Index] = r.blocks(fn)
				}
			}
		}
	}
	return r.blocks(root)
}

type keyReader struct {
	src   []byte
	notes map[int][]*keyBlock
}

func (r *keyReader) blocks(parent ast.Node) []*keyBlock {
	var out []*keyBlock
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		if b := r.block(n); b != nil {
			b.from, b.end = nodeFrom(n), nodeEnd(n)
			out = append(out, b)
		}
	}
	return out
}

func (r *keyReader) block(n ast.Node) *keyBlock {
	switch n := n.(type) {
	case *ast.Paragraph, *ast.TextBlock:
		b := &keyBlock{kind: model.Para, spans: r.spans(n, "")}
		if len(b.spans) > 0 && strings.HasPrefix(b.spans[0].text, cite.EntryMark) { // a bibliography's entry
			b.spans[0].text = b.spans[0].text[len(cite.EntryMark):]
			if s := b.spans[0]; s.text == "" && s.note == nil && !s.brk {
				b.spans = b.spans[1:]
			}
		}
		return b
	case *ast.Heading:
		return &keyBlock{kind: model.Heading, level: n.Level, spans: r.spans(n, "")}
	case *ast.Blockquote:
		return &keyBlock{kind: model.Quote, children: r.blocks(n)}
	case *ast.List:
		l := &keyBlock{kind: model.List, ordered: n.IsOrdered(), start: n.Start}
		for it := n.FirstChild(); it != nil; it = it.NextSibling() {
			l.children = append(l.children, &keyBlock{kind: model.Item, children: r.blocks(it), from: nodeFrom(it), end: nodeEnd(it)})
		}
		return l
	case *ast.FencedCodeBlock, *ast.CodeBlock:
		var b strings.Builder
		lines := n.Lines()
		for i := 0; i < lines.Len(); i++ {
			s := lines.At(i)
			b.Write(s.Value(r.src))
		}
		return &keyBlock{kind: model.Code, text: b.String()}
	case *ast.ThematicBreak:
		return &keyBlock{kind: model.Break}
	case *east.Table:
		t := &keyBlock{kind: model.Table}
		for row := n.FirstChild(); row != nil; row = row.NextSibling() {
			var cells [][]keySpan
			for c := row.FirstChild(); c != nil; c = c.NextSibling() {
				cells = append(cells, r.spans(c, ""))
			}
			t.rows = append(t.rows, cells)
		}
		return t
	}
	return nil // HTML blocks (comments, the notes), the footnotes' list
}

// spans are an inline node's children as spans, in the link link.
func (r *keyReader) spans(parent ast.Node, link string) []keySpan {
	var out []keySpan
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		switch n := n.(type) {
		case *ast.Text:
			out = append(out, keySpan{text: string(n.Value(r.src)), link: link})
			if n.HardLineBreak() {
				out = append(out, keySpan{brk: true})
			} else if n.SoftLineBreak() {
				out = append(out, keySpan{text: " ", link: link})
			}
		case *ast.String:
			out = append(out, keySpan{text: string(n.Value), link: link})
		case *ast.CodeSpan:
			var b strings.Builder
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				if t, ok := c.(*ast.Text); ok {
					b.Write(t.Value(r.src))
				}
			}
			out = append(out, keySpan{text: b.String(), link: link})
		case *ast.Link:
			out = append(out, r.spans(n, string(n.Destination))...)
		case *ast.AutoLink:
			out = append(out, keySpan{text: string(n.Label(r.src)), link: string(n.URL(r.src))})
		case *ast.Image:
			out = append(out, keySpan{text: keySpansText(r.spans(n, "")), link: link})
		case *east.FootnoteLink:
			out = append(out, keySpan{note: r.notes[n.Index]})
		case *ast.RawHTML:
			// left out: comments, tags
		default:
			out = append(out, r.spans(n, link)...)
		}
	}
	return out
}

func keySpansText(ss []keySpan) string {
	var b strings.Builder
	for _, s := range ss {
		b.WriteString(s.text)
	}
	return b.String()
}

// nodeFrom and nodeEnd are where a block node's text starts and ends in
// the source (bytes; -1: it has none, a break's).
func nodeFrom(n ast.Node) int {
	if t, ok := n.(*ast.Text); ok {
		return t.Segment.Start
	}
	if n.Type() == ast.TypeBlock && n.Lines().Len() > 0 {
		return n.Lines().At(0).Start
	}
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if at := nodeFrom(c); at >= 0 {
			return at
		}
	}
	return -1
}

func nodeEnd(n ast.Node) int {
	for c := n.LastChild(); c != nil; c = c.PreviousSibling() {
		if at := nodeEnd(c); at >= 0 {
			return at
		}
	}
	if t, ok := n.(*ast.Text); ok {
		return t.Segment.Stop
	}
	if n.Type() == ast.TypeBlock && n.Lines().Len() > 0 {
		return n.Lines().At(n.Lines().Len() - 1).Stop
	}
	return -1
}

// passageText is blocks' text, block by block with a blank line between,
// their notes numbered after them: Plain, or with shown what a web page
// shows of them (no link targets, no list marks, no notes, a table's
// cells apart).
//
//nolint:gocyclo,funlen // one walk over the blocks and then their notes, kind by kind
func passageText(bs []*keyBlock, shown bool) string {
	var notes [][]*keyBlock
	spans := func(ss []keySpan) string {
		var t strings.Builder
		for _, s := range ss {
			switch {
			case s.brk:
				t.WriteString("\n")
			case s.note != nil && shown:
			case s.note != nil:
				notes = append(notes, s.note)
				fmt.Fprintf(&t, "[%d]", len(notes))
			default:
				t.WriteString(collapseSpace(s.text))
				if s.link != "" && s.link != s.text && !shown {
					t.WriteString(" (" + s.link + ")")
				}
			}
		}
		return strings.TrimSpace(t.String())
	}
	var walk func(b *strings.Builder, bs []*keyBlock, indent string)
	walk = func(b *strings.Builder, bs []*keyBlock, indent string) {
		line := func(s string) {
			for _, l := range strings.Split(s, "\n") {
				b.WriteString(strings.TrimRight(indent+l, " ") + "\n")
			}
			b.WriteString("\n")
		}
		for _, bl := range bs {
			switch bl.kind {
			case model.Para, model.Heading:
				line(spans(bl.spans))
			case model.Quote:
				walk(b, bl.children, indent+"    ")
			case model.List:
				for i, it := range bl.children {
					mark := "- "
					if bl.ordered {
						mark = strconv.Itoa(max(bl.start, 1)+i) + ". "
					}
					if shown {
						mark = ""
					}
					var sub strings.Builder
					walk(&sub, it.children, "")
					item := strings.TrimSpace(sub.String())
					line(mark + strings.ReplaceAll(item, "\n", "\n"+strings.Repeat(" ", len(mark))))
				}
			case model.Code:
				line(strings.TrimRight(bl.text, "\n"))
			case model.Break:
				line("* * *")
			case model.Table:
				for _, row := range bl.rows {
					var cells []string
					for _, c := range row {
						cells = append(cells, spans(c))
					}
					if shown {
						b.WriteString(strings.Join(cells, "\n\n") + "\n\n")
						continue
					}
					b.WriteString(indent + strings.Join(cells, "\t") + "\n")
				}
				b.WriteString("\n")
			}
		}
	}
	var b strings.Builder
	walk(&b, bs, "")
	for i := 0; i < len(notes); i++ {
		var sub strings.Builder
		walk(&sub, notes[i], "")
		fmt.Fprintf(&b, "[%d] %s\n", i+1, strings.TrimSpace(sub.String()))
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// keyShowsOtherwise reports whether blocks' page shows other text than
// their Plain: a link's target, a footnote, a list or a table in them.
func keyShowsOtherwise(bs []*keyBlock) bool {
	for _, b := range bs {
		if b.kind == model.List || b.kind == model.Table || keyShowsOtherwise(b.children) {
			return true
		}
		for _, sp := range b.spans {
			if sp.note != nil || (sp.link != "" && sp.link != sp.text) {
				return true
			}
		}
	}
	return false
}

// collapseSpace makes each run of spaces, tabs and line breaks one space
// (only those: a non-breaking space stays).
func collapseSpace(s string) string {
	if !strings.ContainsAny(s, "\t\r\n") && !strings.Contains(s, "  ") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case ' ', '\t', '\r', '\n':
			if !space {
				b.WriteByte(' ')
			}
			space = true
		default:
			b.WriteByte(c)
			space = false
		}
	}
	return b.String()
}
