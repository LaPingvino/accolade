// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"

	"github.com/LaPingvino/lexington/textfrag"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/storyread"
)

// Linking from the source, in either front end (docs/TUI.md, Adaptation):
// what Link Selection Here, New Scene from Selection, Show in the
// Source, Go to the Script, Link Up, the guesses, Update Source Links and
// Source Headings as Sections do to the script, on a sourceState and the
// script's editor. The window's source pane selects in its reader and
// draws what follows (source_view.go, linkup.go); the terminal selects
// rows of its source list (tui_source.go). What they say is said here,
// so both say the same.

// now is the model of script as it is now (modelOf, the front end's
// guesses' ends with it), the front end told when the passages' matcher
// was made anew.
func (s *sourceState) now(script string, starts []string) *sourceModel {
	m, fresh := s.modelOf(script, starts, s.ends)
	if fresh && s.onFresh != nil {
		s.onFresh()
	}
	return m
}

// usedBy are the script's parts using the words at the start of sp, the
// deepest first.
func (s *sourceState) usedBy(script string, starts []string, sp srcSpan) []int {
	s.now(script, starts)
	return s.partsCovering(sp.First, sp.From)
}

// linkSpanIn links span sp to the part of e's script the cursor is in
// (linkPlace): one undo step. It says what it did.
func (s *sourceState) linkSpanIn(e *editor.ScriptEditor, starts []string, sp srcSpan) string {
	d, unique := fragmentFor(matcherFor(s.passages), sp)
	note := fragmentNote("", []textfrag.Directive{d})
	text := e.Text()
	at, end, insert, after := linkPlace(text, e.CursorOffset(), note, starts, s.now(text, starts))
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			b.Replace(at, end, insert)
			b.SetCursor(after, false)
		})
	})
	line, _ := e.Buffer().Position(at)
	s.now(e.Text(), starts) // the parts read again
	part := s.tree.name(s.tree.at(line))
	switch {
	case !unique:
		return T("Linked, but these words are in the source more than once alike: the link cannot tell which")
	case end > at:
		return T("%s now adapts “%s”", part, shortQuote(d.Start))
	}
	return T("Linked %s to “%s”", part, shortQuote(d.Start))
}

// newSceneIn puts a scene for span sp in e's script, after the cursor's
// scene (in a section's lead or a beat: after the cursor's paragraph),
// with heading (none: the language's placeholder) and the link; the
// heading's words after its first selected, to type over. One undo step.
// It says what it did, and gives the new heading's line.
func (s *sourceState) newSceneIn(e *editor.ScriptEditor, starts []string, sp srcSpan, heading string) (say string, line int) {
	text := e.Text()
	s.now(text, starts)
	cur := runeLineOf(text, e.CursorOffset())
	k := s.tree.at(cur)
	place := afterParagraph(text, cur)
	if n := s.tree.nodes[k]; n.Kind == nodeScene {
		place = n.End
	}
	if k == 0 && len(s.tree.nodes) > 1 { // before the first heading: the title page's
		place = scriptBodyLines(text)
	}
	if heading == "" {
		start, words := headingPlaceholder(starts)
		heading = start + " " + words
	}
	d, _ := fragmentFor(matcherFor(s.passages), sp)
	block := heading + "\n\n" + fragmentNote("", []textfrag.Directive{d})
	ed := insertBlock(text, place, block)
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			b.Replace(ed.At, ed.Replace, ed.Text)
			at := ed.At + len([]rune(ed.Text[:strings.Index(ed.Text, block)]))
			if sp := strings.IndexByte(heading, ' '); sp > 0 {
				sel := at + len([]rune(heading[:sp+1]))
				b.Select(sel, at+len([]rune(heading)))
			} else {
				b.SetCursor(at+len([]rune(block)), false)
			}
		})
	})
	line, _ = e.Buffer().Position(e.CursorOffset())
	return T("A scene for “%s”: write its heading (Undo takes it back)", shortQuote(d.Start)), line
}

// readingOf is the source as storyread reads it, for script (its learned
// notes' hints) in language: read again when either changed.
func (s *sourceState) readingOf(script, language string) *storyread.Reading {
	l, key := readLearned(script)
	key = language + "\x00" + key + "\x00" + s.src
	if s.reading == nil || s.readingFor != key {
		lang, _ := readingLanguage(s.src, language)
		s.reading, s.readingFor = storyread.Read(storyPassages(s.passages), lang, l.hints()), key
	}
	return s.reading
}

// sourceHeading is the heading the source suggests for a scene adapting
// sp (its first passage's place, as read), "" none: New Scene from
// Selection's. headers are the script language's scene headers.
func (s *sourceState) sourceHeading(sp srcSpan, script, language string, headers []string) string {
	lang, _ := readingLanguage(s.src, language)
	o := offersOf(s.passages, lang, language, s.readingOf(script, language))
	if sp.First < 0 || sp.First >= len(o.places) {
		return ""
	}
	if hs := placeHeadings(o.places[sp.First], headers); len(hs) > 0 {
		return hs[0]
	}
	return ""
}

// adaptedStretch is the stretch of the source the part of the script at
// line adapts (its links and those inside it; none, the part around it
// with a link's): runes [a, b) of the source's text, and what to say. ok
// false if it has none (say says so).
func (s *sourceState) adaptedStretch(script string, starts []string, line int) (a, b int, say string, ok bool) {
	m := s.now(script, starts)
	k := s.tree.at(line)
	links := s.tree.under(k)
	if len(links) == 0 {
		if up := s.tree.linkedAbove(k); up >= 0 {
			links = s.tree.nodes[up].Links
		}
	}
	var sps []srcSpan
	for _, i := range links {
		if mt := m.matches[i]; mt.found() {
			sps = append(sps, mt.span())
		}
	}
	if len(sps) == 0 {
		return 0, 0, T("%s has no stretch of the source: select one there and Link it", s.tree.name(k)), false
	}
	a, b = s.text.offsets(sps[0])
	for _, sp := range sps[1:] {
		x, y := s.text.offsets(sp)
		a, b = min(a, x), max(b, y)
	}
	return a, b, T("%s adapts %s", s.tree.name(k), s.spansLabel(sps)), true
}

// nextUse is Go to the Script's part: of used (the parts using the
// source's words, the deepest first), the one after here (the cursor's
// part) if it is one of them, else the first; say, when there are more.
func (s *sourceState) nextUse(used []int, here int) (k int, say string) {
	at := slices.Index(used, here)
	s.cycle = (at + 1) % len(used)
	if at < 0 {
		s.cycle = 0
	}
	k = used[s.cycle]
	if len(used) > 1 {
		say = T("%s, %d of %d parts using these words (again: the next)", s.tree.name(k), s.cycle+1, len(used))
	}
	return k, say
}

// sectionsIn is Source Headings as Sections in e's script: the source's
// headings not in it yet, as its sections, each linked to its chapter;
// one undo step. It says what it did.
func (s *sourceState) sectionsIn(e *editor.ScriptEditor, starts []string) string {
	edits := sectionsFromSource(e.Text(), starts, sourceHeadings(s.passages), s.now(e.Text(), starts))
	if len(edits) == 0 {
		return T("The source's headings are all in the script already")
	}
	n := 0
	for _, ed := range edits {
		n += strings.Count("\n"+ed.Text, "\n#")
	}
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			cursor := b.Cursor()
			for _, ed := range edits { // the last first: the offsets before stay
				b.Replace(ed.At, ed.At, ed.Text)
				if ed.At <= cursor {
					cursor += len([]rune(ed.Text))
				}
			}
			b.SetCursor(cursor, false)
		})
	})
	return T("%s from the source's headings, each linked to its chapter", TN(n, "%d section", "%d sections"))
}

// applyLinkEditsIn makes edits (the last first) to e's script as one
// undo step, the cursor kept where it was in the text.
func applyLinkEditsIn(e *editor.ScriptEditor, edits []linkEdit) {
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			cursor := b.Cursor()
			for _, ed := range edits { // the last first: the offsets before stay
				b.Replace(ed.Start, ed.End, ed.Text)
				switch {
				case cursor >= ed.End:
					cursor += len([]rune(ed.Text)) - (ed.End - ed.Start)
				case cursor > ed.Start:
					cursor = ed.Start
				}
			}
			b.SetCursor(cursor, false)
		})
	})
}

// updateLinksIn is Update Source Links in e's script, against passages
// ps: the links written again in the new form. It says what it did.
func updateLinksIn(e *editor.ScriptEditor, ps []passage) string {
	edits, updated, left := updateLinksEdits(e.Text(), matcherFor(ps))
	if len(edits) > 0 {
		applyLinkEditsIn(e, edits)
	}
	switch {
	case updated == 0 && left == 0:
		return T("The source links are all in the new form already")
	case left == 0:
		return T("Updated %s to the new form", TN(updated, "%d source link", "%d source links"))
	}
	return T("Updated %s to the new form; %d left as they were (ambiguous or not found)", TN(updated, "%d source link", "%d source links"), left)
}

// The scenes' guessed links (linkup.go): worked out from the script and
// the source, by line of the scene's heading, accepted, turned down, or
// all checked at once (Link Up the Script…).

// guessScenesFor are the scenes' guesses for text against model m (of
// passages ps), without those turned down (Not This: the learned notes'
// skipped links).
func guessScenesFor(text string, starts []string, m *sourceModel, ps []passage) []sceneGuess {
	l := learnedOf(text)
	skipped := l.skippedFor(ps)
	gs := guessScenes(text, starts, m)
	for k := range gs {
		g := &gs[k]
		if g.guessed() && slices.ContainsFunc(skipped[wordsKey(g.Heading)], func(p int) bool { return p >= g.First && p <= g.Last }) {
			g.First, g.Last = -1, -1
		}
	}
	return gs
}

// guessesByLineOf are guesses by the line of their scene's heading in
// text: the k-th scene still under the heading it was guessed for, else
// the first scene with that heading not taken.
func guessesByLineOf(guesses []sceneGuess, text string, starts []string) map[int]sceneGuess {
	var heads []outlineItem
	for _, it := range outlineOf(text[:bodyEndByte(text)], starts) {
		if it.Scene {
			heads = append(heads, it)
		}
	}
	out := map[int]sceneGuess{}
	taken := map[int]bool{}
	for _, g := range guesses {
		if g.First < 0 {
			continue
		}
		at := -1
		if g.Scene < len(heads) && heads[g.Scene].Text == g.Heading {
			at = g.Scene
		} else {
			at = slices.IndexFunc(heads, func(it outlineItem) bool { return it.Text == g.Heading && !taken[it.Line] })
		}
		if at >= 0 && !taken[heads[at].Line] {
			taken[heads[at].Line] = true
			out[heads[at].Line] = g
		}
	}
	return out
}

// sceneLineAt is the line of the heading of the scene the cursor's line
// cur is in (-1: before the first).
func sceneLineAt(text string, starts []string, cur int) int {
	line := -1
	for _, it := range outlineOf(text[:bodyEndByte(text)], starts) {
		if it.Scene && it.Line <= cur {
			line = it.Line
		}
	}
	return line
}

// guessTipOf says what a guess is: where, and that it is one.
func guessTipOf(ps []passage, g sceneGuess) string {
	q := "“" + shortQuote(ps[g.First].Plain) + "”"
	if g.Last > g.First {
		q += " … “" + shortQuote(ps[g.Last].Plain) + "”"
	}
	where := ""
	if ch := chapterOf(ps, g.First); ch >= 0 {
		where = " (" + shortQuote(ps[ch].Plain) + ")"
	}
	return T("Reads like %s%s: a guess, nothing is linked yet. Tap: Accept, Adjust or Not This", q, where)
}

// acceptGuessIn links the scene at line of e's script to its guess g
// (of passages ps): the link on a line below its heading, one undo step.
// It says what it did.
func acceptGuessIn(e *editor.ScriptEditor, starts []string, ps []passage, line int, g sceneGuess) string {
	text := e.Text()
	note, _ := linkNoteFor(matcherFor(ps), wholeSpan(g.First, g.Last))
	_, end := lineBounds([]rune(text), e.Buffer().LineStart(line))
	at, insert, _ := insertLink(text, end, note, starts)
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() { b.Replace(at, at, insert) })
	})
	return T("Linked %s (Undo takes it back)", g.Heading)
}

// linkUpWriteIn writes the links of the scenes at lines of e's script
// (their guesses gs, of passages ps): one undo step. It says what it did.
func linkUpWriteIn(e *editor.ScriptEditor, starts []string, ps []passage, lines []int, gs []sceneGuess) string {
	lm := matcherFor(ps)
	order := make([]int, len(lines)) // bottom up: the earlier offsets stay
	for k := range order {
		order[k] = k
	}
	slices.SortFunc(order, func(a, b int) int { return lines[b] - lines[a] })
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			for _, k := range order {
				text := b.Text()
				note, _ := linkNoteFor(lm, wholeSpan(gs[k].First, gs[k].Last))
				_, end := lineBounds([]rune(text), b.LineStart(lines[k]))
				at, insert, _ := insertLink(text, end, note, starts)
				b.Replace(at, at, insert)
			}
		})
	})
	say := T("Linked up: %s", TN(len(lines), "%d scene", "%d scenes"))
	return T("%s (Undo takes it back)", say)
}

// notThisIn remembers guess g (of passages ps) turned down, in s's
// script's learned notes (skipped links:): it is not offered for that
// scene again. It says what it did ("" nothing written).
func notThisIn(s session, ps []passage, g sceneGuess) string {
	d, _ := fragmentFor(matcherFor(ps), wholeSpan(g.First, g.Last))
	l := learnedOf(s.scriptEditor().Text())
	l.addSkip(g.Heading, cutOf(linkRef{Dir: d}))
	if !writeLearnedIn(s, l) {
		return ""
	}
	return T("Not offered for %s again (Undo takes it back)", g.Heading)
}

// linkUpRows are Link Up the Script…'s rows for guesses by line (in
// text): each guessed scene's line, its label and its guess, in the
// script's order.
func linkUpRows(byLine map[int]sceneGuess, text string, starts []string, ps []passage) (lines []int, labels []string, gs []sceneGuess) {
	ls := make([]int, 0, len(byLine))
	for l := range byLine {
		ls = append(ls, l)
	}
	slices.Sort(ls)
	spans := spanLabels(text, starts)
	for _, l := range ls {
		g := byLine[l]
		if !g.guessed() || g.Last >= len(ps) {
			continue
		}
		q := "“" + shortQuote(ps[g.First].Plain) + "”"
		lines = append(lines, l)
		labels = append(labels, spans[l]+": "+g.Heading+" ↗ "+q)
		gs = append(gs, g)
	}
	return lines, labels, gs
}

// forgetLessonIn takes lesson ls out of s's script's learned notes (one
// undo step), ln not learning it again; it says so ("" nothing written).
func forgetLessonIn(s session, ls lesson, ln *learner) string {
	l := learnedOf(s.scriptEditor().Text())
	ls.forget(&l, ln)
	if !writeLearnedIn(s, l) {
		return ""
	}
	return T("Forgotten: %s", ls.text)
}
