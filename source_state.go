// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"time"

	"github.com/LaPingvino/accolade/internal/storyread"
)

// The source's state in either front end (docs/TUI.md, Adaptation), as the
// Table Read's is (tableread_state.go): the source read, its passages and
// how they are laid out to read, the script's links matched against them
// and its parts (adapt_tree.go), and what the cursor's part adapts. The
// window's source pane draws it with its widgets (source_pane.go,
// source_view.go); the terminal lists its passages beside the script
// (tui_side.go).

// sourceState is a script's source as read, and its links into it.
type sourceState struct {
	ref      sourceRef // where the source is
	modTime  time.Time
	size     int64
	src      string
	passages []passage
	err      error

	model    *sourceModel
	modelFor string       // the script text the model was made from
	matcher  *linkMatcher // the passages' links found, kept while they stay
	tree     *adaptTree   // the script's parts and the links each holds, for modelFor

	text *sourceText // the source as it is shown to read (source_text.go)

	changed map[int]bool // linked passages changed since they were linked

	screenplay bool // the source reads as a screenplay: compared, not adapted (screenplay_source.go)

	sel   srcSpan // the source's selection (or the cursor's word): what links take (source_links.go)
	selOK bool
	cycle int // which of the parts there Go to the Script went to last

	reading    *storyread.Reading // what the source shows (source_reading.go), for readingFor
	readingFor string

	// ends, if set, are the scenes' guessed ends for the model (the
	// window's guesses: where Next goes on from); onFresh is told when the
	// passages' matcher was made anew
	ends    func() map[int]int
	onFresh func()
}

// readSource reads ref's source as host gives it (its text, and its
// file's time and size), unless it is the one read already; false if it
// is.
func (s *sourceState) readSource(ref sourceRef, text func(sourceRef) (string, error), starts []string) bool {
	src, err := text(ref)
	if ref == s.ref && sameString(src, s.src) && (err == nil) == (s.err == nil) {
		return false
	}
	s.ref, s.src, s.err = ref, src, err
	s.model, s.modelFor, s.matcher, s.tree = nil, "", nil, nil
	if err == nil && screenplayShaped(src, starts) {
		s.screenplay, s.passages, s.text = true, nil, nil
		return true
	}
	s.screenplay = false
	s.passages = passagesOf(src)
	s.text = sourceTextOf(s.passages)
	return true
}

// modelOf is the model of script as it is now, made again if the script
// changed (guessEnd: the scenes' guesses, nil none); fresh: the passages'
// matcher was made anew.
func (s *sourceState) modelOf(script string, starts []string, guessEnd func() map[int]int) (m *sourceModel, fresh bool) {
	if s.model == nil || !sameString(s.modelFor, script) {
		if s.matcher == nil || !samePassages(s.matcher.ps, s.passages) {
			s.matcher = matcherFor(s.passages)
			fresh = true
		}
		s.model, s.modelFor = newSourceModelWith(s.matcher, script, starts), script
		if guessEnd != nil {
			s.model.guessEnd = guessEnd()
		}
		s.tree = adaptTreeOf(script, starts, s.model.links)
	}
	return s.model, fresh
}

// partCovering are the script's parts whose links name the words of
// passage p at w, the deepest first (the script's order among equals),
// in the model as made last.
func (s *sourceState) partsCovering(p, w int) []int {
	m, t := s.model, s.tree
	if m == nil || t == nil {
		return nil
	}
	var out []int
	for k, n := range t.nodes {
		for _, i := range n.Links {
			if mt := m.matches[i]; mt.found() && mt.span().contains(p, w) {
				out = append(out, k)
				break
			}
		}
	}
	slices.SortStableFunc(out, func(a, b int) int { return t.nodes[b].Depth - t.nodes[a].Depth })
	return out
}

// sourceLit is what the source shows for a part of the script: the
// stretches it adapts (its links and those of the parts in it), and, if
// it has none, the stretches of the part around it with a link of its
// own (above, -1 none); where says it in words.
type sourceLit struct {
	part         int
	strong, soft []srcSpan
	above        int
	where        string
}

// litFor is what part k of the script lights in the source, in the model
// as made last.
func (s *sourceState) litFor(k int) sourceLit {
	t, m := s.tree, s.model
	spans := func(links []int) (out []srcSpan) {
		for _, i := range links {
			if mt := m.matches[i]; mt.found() {
				out = append(out, mt.span())
			}
		}
		return out
	}
	l := sourceLit{part: k, strong: spans(t.under(k)), above: t.linkedAbove(k)}
	if l.above >= 0 {
		l.soft = spans(t.nodes[l.above].Links)
	}
	l.where = t.name(k)
	switch {
	case len(l.strong) > 0:
		l.where += " ↗ " + s.spansLabel(l.strong)
	case l.above >= 0:
		l.where += T(" · in %s ↗ %s", t.name(l.above), s.spansLabel(l.soft))
	default:
		l.where += T(" · no source")
	}
	return l
}

// litAt is litFor the part the script's line is in, the model made for
// script first; false without passages to light.
func (s *sourceState) litAt(script string, starts []string, line int) (sourceLit, bool) {
	if s.ref.Origin == sourceNone || s.screenplay || s.text == nil {
		return sourceLit{}, false
	}
	s.modelOf(script, starts, nil)
	return s.litFor(s.tree.at(line)), true
}

// passagesIn are the passages the spans reach, in order, each once.
func passagesIn(sps []srcSpan) []int {
	seen := map[int]bool{}
	var out []int
	for _, sp := range sps {
		for p := sp.First; p <= sp.Last; p++ {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	slices.Sort(out)
	return out
}

// spansLabel says where stretches of the source are: their chapters (or
// first words) and how far into the story, "Chapter 2 – Chapter 4 ·
// 10–35%".
func (s *sourceState) spansLabel(sps []srcSpan) string {
	if len(sps) == 0 {
		return ""
	}
	first, last := sps[0], sps[0]
	for _, sp := range sps[1:] {
		if sp.First < first.First || sp.First == first.First && sp.From < first.From {
			first = sp
		}
		if sp.Last > last.Last || sp.Last == last.Last && (sp.To == 0 || last.To != 0 && sp.To > last.To) {
			last = sp
		}
	}
	return spanLabel(s.passages, s.text, srcSpan{First: first.First, From: first.From, Last: last.Last, To: last.To})
}
