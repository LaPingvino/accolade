// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"unicode/utf8"

	"github.com/LaPingvino/accolade/internal/editor/syntax"
	"github.com/LaPingvino/accolade/internal/prosecheck"
)

// Prose checks (LOOP.md, REVISION TOOLS): the findings of a Markdown
// document and of the source, computed in internal/prosecheck and
// formatted here as openItems.

const (
	checkRepeat   = prosecheck.CheckRepeat
	checkDouble   = prosecheck.CheckDouble
	checkSentence = prosecheck.CheckSentence
	checkFilter   = prosecheck.CheckFilter
	checkPassive  = prosecheck.CheckPassive
)

// proseFinding is a finding in bytes with its translated message.
type proseFinding struct {
	start, end int
	check, msg string
	para       prosecheck.Para
}

// proseFindings are a Markdown text's findings, in their order.
func proseFindings(text string) []proseFinding {
	raw := prosecheck.Find(text, markdownEndByte(text), codeSpans)
	out := make([]proseFinding, 0, len(raw))
	for _, f := range raw {
		var msg string
		switch f.Check {
		case checkDouble:
			msg = T("“%s %s”: the word twice in a row, one too many?", f.Word1, f.Word2)
		case checkRepeat:
			msg = T("“%s” twice in %d words: another word, or one less?", f.Word1, f.Count)
		case checkSentence:
			msg = T("A sentence of %d words: where could it break in two?", f.Count)
		case checkFilter:
			msg = T("%d filter words (%s): what if the reader saw it straight, not through someone?", f.Count, f.List)
		case checkPassive:
			msg = T("%d passives (%s): who is doing it?", f.Count, f.List)
		}
		out = append(out, proseFinding{start: f.Start, end: f.End, check: f.Check, msg: msg, para: f.Para})
	}
	return out
}

// proseMemo is the last text's findings.
var proseMemo struct {
	text  string
	items []openItem
	ok    bool
}

// proseItemsOf are a Markdown text's findings as items: each its span
// (Start, End in runes; Raw the span), KeepAt the end of its paragraph;
// one whose paragraph has a revision note saying the same left out.
func proseItemsOf(text string) []openItem {
	checkMemo.Lock()
	defer checkMemo.Unlock()
	if proseMemo.ok && sameString(proseMemo.text, text) {
		return proseMemo.items
	}
	items := proseItems(text)
	proseMemo.text, proseMemo.items, proseMemo.ok = text, items, true
	return items
}

func proseItems(text string) []openItem {
	found := proseFindings(text)
	if len(found) == 0 {
		return nil
	}
	lines := strings.Split(text, "\n")
	kinds := syntax.ClassifyMarkdown(lines)
	lineAt := lineIndex(text)
	var items []openItem
	for _, f := range found {
		if paraKept(lines, kinds, f.para.Last)[f.msg] {
			continue
		}
		items = append(items, openItem{Kind: openCheck, Shape: shapeFinding, Start: f.start, End: f.end, Line: lineAt(f.start),
			Text: f.msg, Check: f.check, Raw: text[f.start:f.end], KeepAt: f.para.End})
	}
	setContext(items, markdownOutline(text), lines)
	c, k := runeCounter{text: text}, runeCounter{text: text} // Start and KeepAt each in order
	for i := range items {
		it := &items[i]
		it.Start = c.runes(it.Start)
		it.End = it.Start + utf8.RuneCountInString(it.Raw)
		it.KeepAt = k.runes(it.KeepAt)
	}
	return items
}

// paraKept are the revision notes under a paragraph (whose last line is
// last): the one-line comments right after it, what they say.
func paraKept(lines []string, kinds []syntax.Kind, last int) map[string]bool {
	out := map[string]bool{}
	for i := last + 1; i < len(lines) && kinds[i] == syntax.MdComment; i++ {
		t := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(t, "<!--") || !strings.HasSuffix(t, "-->") {
			break
		}
		if _, rest, ok := revisionNote(strings.TrimSuffix(strings.TrimPrefix(t, "<!--"), "-->")); ok {
			out[strings.ReplaceAll(rest, "-- >", "-->")] = true
		}
	}
	return out
}
