// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
	isyntax "github.com/LaPingvino/inquire/syntax"
	"github.com/LaPingvino/lexington/rules"
	"github.com/LaPingvino/lexington/syntax"
)

// The Format menu: emphasis around the selection, the element of the
// current line, moving lines. Each change is one undo step.

// toggleEmphasis puts Fountain's emphasis marker (** bold, * italic,
// _ underline) around every selection there is, or takes it away
// where it is there already; without a selection it types the pair
// with the cursor between.
func toggleEmphasis(e *editor.ScriptEditor, marker string) {
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			spans := b.Spans()
			if len(spans) == 1 && spans[0].Start() == spans[0].End() {
				start := spans[0].Start()
				b.Insert(marker + marker)
				b.SetCursor(start+len([]rune(marker)), false)
				return
			}
			spans = textSpans(spans)
			n := len([]rune(marker))
			type edit struct {
				from, to int
				text     string
				sel      [2]int
			}
			var edits []edit
			for _, sp := range spans {
				start, end := sp.Start(), sp.End()
				sel := b.Slice(start, end)
				switch {
				case len([]rune(sel)) >= 2*n && strings.HasPrefix(sel, marker) && strings.HasSuffix(sel, marker) &&
					!(marker == "*" && strings.HasPrefix(sel, "**") != strings.HasPrefix(sel, "***")):
					inner := string([]rune(sel)[n : len([]rune(sel))-n])
					edits = append(edits, edit{start, end, inner, [2]int{start, start + len([]rune(inner))}})
				case start >= n && end+n <= b.Len() && b.Slice(start-n, start) == marker && b.Slice(end, end+n) == marker &&
					!(marker == "*" && start > n && b.Slice(start-n-1, start-n) == "*" && !(start > n+1 && b.Slice(start-n-2, start-n-1) == "*")):
					edits = append(edits, edit{start - n, end + n, sel, [2]int{start - n, end - n}})
				default:
					edits = append(edits, edit{start, end, marker + sel + marker, [2]int{start + n, end + n}})
				}
			}
			// the last first, so an edit moves only what is after it;
			// the selections kept, shifted by the edits before them
			slices.SortFunc(edits, func(a, b edit) int { return b.from - a.from })
			for _, ed := range edits {
				b.Replace(ed.from, ed.to, ed.text)
			}
			var kept []buffer.Span
			for _, ed := range edits {
				shift := 0
				for _, o := range edits {
					if o.from < ed.from {
						shift += len([]rune(o.text)) - (o.to - o.from)
					}
				}
				kept = append(kept, buffer.Span{Anchor: ed.sel[0] + shift, Cursor: ed.sel[1] + shift})
			}
			slices.Reverse(kept)
			b.SetSpans(kept)
		})
	})
}

// textSpans are the spans that hold text, if any does: an empty one
// among them (a block's line short of it) has no part in the
// selection. All empty (carets), they all are.
func textSpans(spans []buffer.Span) []buffer.Span {
	var out []buffer.Span
	for _, sp := range spans {
		if sp.Start() < sp.End() {
			out = append(out, sp)
		}
	}
	if len(out) == 0 {
		return spans
	}
	return out
}

// Elements the Format menu can make the current line.
const (
	elementScene         = "Scene Heading"
	elementAction        = "Action"
	elementCharacter     = "Character"
	elementParenthetical = "Parenthetical"
	elementDialogue      = "Dialogue"
	elementTransition    = "Transition"
	elementCentered      = "Centered"
	elementLyrics        = "Lyrics"
)

// asElement is the line written as the element, with the Fountain
// markers that make other Fountain apps read it so.
func asElement(line, element string, starts []string) string {
	bare := strings.TrimSpace(line)
	for _, m := range []string{".", "!", "@", ">", "~"} { // forcing markers
		if strings.HasPrefix(bare, m) && !strings.HasPrefix(bare, "...") {
			bare = strings.TrimSpace(bare[len(m):])
			break
		}
	}
	bare = strings.TrimSpace(strings.TrimSuffix(bare, "<"))
	if element != elementParenthetical && len(bare) > 1 && strings.HasPrefix(bare, "(") && strings.HasSuffix(bare, ")") {
		bare = strings.TrimSpace(bare[1 : len(bare)-1])
	}
	switch element {
	case elementScene:
		s := strings.ToUpper(bare)
		if !isSceneHeadingIn(s, starts) {
			s = "." + s
		}
		return s
	case elementCharacter:
		s := strings.ToUpper(bare)
		if !isCharacterCue(s) {
			s = "@" + s
		}
		return s
	case elementParenthetical:
		if !strings.HasPrefix(bare, "(") {
			bare = "(" + bare
		}
		if !strings.HasSuffix(bare, ")") {
			bare += ")"
		}
		return bare
	case elementDialogue:
		return bare
	case elementTransition:
		s := strings.ToUpper(bare)
		if !strings.HasSuffix(s, "TO:") {
			s = "> " + s
		}
		return s
	case elementCentered:
		return "> " + bare + " <"
	case elementLyrics:
		return "~" + bare
	}
	// action: forced if it would read as something else
	if isSceneHeadingIn(bare, starts) || isCharacterCue(bare) || isTransition(bare) {
		return "!" + bare
	}
	return bare
}

// setLineElement makes line the element (keeping its direction mark).
func setLineElement(e *editor.ScriptEditor, line int, element string, starts []string) {
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			start, end := b.LineStart(line), b.LineEnd(line)
			text := b.Slice(start, end)
			bare := strings.TrimLeft(text, directionMarks)
			to := text[:len(text)-len(bare)] + asElement(bare, element, starts)
			b.Replace(start, end, to)
			b.SetCursor(start+len([]rune(to)), false)
		})
	})
}

// directionMarks are the marks that set a line's direction (editor.RTL).
const directionMarks = "\u200E\u200F"

// toggleDirection turns the selected lines (the cursor's, without a
// selection) around: right to left if they read left to right, and
// back. A mark at a line's start says so when its letters would not
// (an Arabic line starting with a name in Latin).
func toggleDirection(e *editor.ScriptEditor) {
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			lines := selectedLineSet(b)
			first := b.Slice(b.LineStart(lines[0]), b.LineEnd(lines[0]))
			want := !e.LineRTL(first)
			spans := b.Spans() // kept in their place in the text, past the marks
			for i := len(lines) - 1; i >= 0; i-- {
				start, end := b.LineStart(lines[i]), b.LineEnd(lines[i])
				text := b.Slice(start, end)
				bare := strings.TrimLeft(text, directionMarks)
				to := bare
				if e.LineRTL(bare) != want {
					to = string(editor.LRM) + bare
					if want {
						to = string(editor.RLM) + bare
					}
				}
				if to != text {
					b.Replace(start, end, to)
					// the marks at the line's start: what was after them moves
					removed := len([]rune(text)) - len([]rune(bare))
					shift := len([]rune(to)) - len([]rune(bare)) - removed
					move := func(o int) int {
						switch {
						case o < start:
							return o
						case o < start+removed: // within the old marks
							return start + len([]rune(to)) - len([]rune(bare))
						default:
							return o + shift
						}
					}
					for k := range spans {
						spans[k] = buffer.Span{Anchor: move(spans[k].Anchor), Cursor: move(spans[k].Cursor)}
					}
				}
			}
			b.SetSpans(spans)
		})
	})
}

// selectedLineSet is every line a selection touches (the cursor's
// without one), in order, each once. A selection ending at a line's
// start leaves that line.
func selectedLineSet(b *buffer.Buffer) []int {
	seen := map[int]bool{}
	var lines []int
	for _, sp := range b.Spans() {
		first, _ := b.Position(sp.Start())
		last, _ := b.Position(sp.End())
		if sp.End() > sp.Start() && last > first && sp.End() == b.LineStart(last) {
			last--
		}
		for i := first; i <= last; i++ {
			if !seen[i] {
				seen[i] = true
				lines = append(lines, i)
			}
		}
	}
	slices.Sort(lines)
	return lines
}

// moveLines moves the line with the cursor, or the selected lines, one
// line up (-1) or down (1), keeping them selected.
func moveLines(e *editor.ScriptEditor, dir int) {
	e.Edit(func(b *buffer.Buffer) {
		start, end := b.Selection()
		first, _ := b.Position(start)
		last, _ := b.Position(end)
		if end > start && last > first && end == b.LineStart(last) {
			last-- // a selection ending at a line's start leaves that line
		}
		if (dir < 0 && first == 0) || (dir > 0 && last >= b.LineCount()-1) {
			return
		}
		lines := strings.Split(b.Text(), "\n")
		block := append([]string(nil), lines[first:last+1]...)
		var moved []string
		if dir < 0 {
			moved = append(append(append(moved, lines[:first-1]...), block...), lines[first-1])
			moved = append(moved, lines[last+1:]...)
		} else {
			moved = append(append(append(moved, lines[:first]...), lines[last+1]), block...)
			moved = append(moved, lines[last+2:]...)
		}
		_, col := b.Position(b.Cursor())
		cursorLine, _ := b.Position(b.Cursor())
		b.Group(func() {
			b.Replace(0, b.Len(), strings.Join(moved, "\n"))
			if start == end {
				b.SetCursor(b.Offset(cursorLine+dir, col), false)
			} else {
				from := b.LineStart(first + dir)
				b.Select(from, b.LineEnd(last+dir))
			}
		})
	})
}

// markLineElement makes the line with the cursor the element, as the
// script's language reads it (Lexington's rules for it, LOOP.md's
// language rules): a line marked Character that the rules would not read
// as a cue is made one so that it reads back the same — in capitals with
// @ where needed in a language written in capitals; else its name put in
// the script's character list (the list rule, one undo step with the
// line), or, where the language has no list (Hekaya's .hekaya keeps its
// registry in the script's own @ uses), @ before it.
func markLineElement(s session, element string) {
	e := s.scriptEditor()
	if e == nil {
		return
	}
	// every selected line, the cursor's without a selection, one undo
	// step; of several, a blank one is left blank (no element, no sample)
	lines := selectedLineSet(e.Buffer())
	steps := e.Buffer().Steps()
	for _, line := range lines {
		markLineElementAt(s, element, line, len(lines) > 1)
	}
	e.JoinStepsSince(steps)
}

func markLineElementAt(s session, element string, line int, several bool) {
	e := s.scriptEditor()
	d := s.dialect()
	text := e.Text()
	lines := strings.Split(text, "\n")
	if several && line < len(lines) && strings.TrimSpace(strings.TrimLeft(lines[line], directionMarks)) == "" {
		return
	}
	if !several && line < len(lines) && elementSample(s, line, lines[line], element) {
		return
	}
	if line >= len(lines) || element != elementCharacter && element != elementAction && element != elementTransition {
		setLineElement(e, line, element, s.sceneStarts())
		return
	}
	bare := strings.TrimSpace(strings.TrimLeft(lines[line], directionMarks))
	bare = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(bare, "@"), "!"))
	if element != elementCharacter {
		// Action: ! only where the language's rules would read another
		// element; Transition: none where its words make one (- قطع -)
		b := strings.TrimSpace(strings.TrimPrefix(bare, ">"))
		to := ""
		switch {
		case element == elementAction && readsAsIn(s, lines, line, b) != isyntax.Action:
			to = "!" + b
		case element == elementAction:
			to = b
		case d.Transition(b):
			to = b
		default:
			setLineElement(e, line, element, s.sceneStarts())
			return
		}
		replaceLineIn(e, line, to)
		return
	}
	cased := strings.ToUpper(bare) != strings.ToLower(bare)
	if bare == "" || cased && d.Lang.Has(rules.CueCaps) {
		setLineElement(e, line, element, s.sceneStarts())
		return
	}
	cue := bare
	var listEdit func(b *buffer.Buffer)
	switch {
	case readsAsIn(s, lines, line, bare) == syntax.Character:
	case d.Lang.Has(rules.CueList) && s.doc().language != rules.Hekaya:
		if start, end, block, ok := addedName(text, bare); ok {
			listEdit = func(b *buffer.Buffer) { replaceLeast(b, start, end, block) }
		}
	default:
		cue = "@" + bare
	}
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			if listEdit != nil {
				listEdit(b) // the list is after the line: its place stays
			}
			start, end := b.LineStart(line), b.LineEnd(line)
			old := b.Slice(start, end)
			to := old[:len(old)-len(strings.TrimLeft(old, directionMarks))] + cue
			b.Replace(start, end, to)
			b.SetCursor(start+len([]rune(to)), false)
		})
	})
	if listEdit != nil {
		s.setStatus(T("%s is in the character list now, so the script reads it as a character", bare))
	}
}

// elementSamples are, for the elements whose marks say little on an
// empty line (a bare ".", "()", ">  <"), a sample in their shape: the
// marks around it and its words, in English; elsewhere "…".
var elementSamples = map[string][3]string{ // before, words, after
	elementScene:         {"", "", ""}, // headingPlaceholder's
	elementParenthetical: {"(", "quietly", ")"},
	elementTransition:    {"> ", "CUT TO:", ""},
	elementCentered:      {"> ", "THE END", " <"},
	elementLyrics:        {"~", "A line of the song", ""},
}

// elementSample writes, on an empty line made one of elementSamples, the
// element's sample, its words selected to type over (one undo step), so
// the line shows what the element looks like; it reports whether it did.
// Not in vim's or helix's normal mode, where typing does not replace a
// selection.
func elementSample(ss session, line int, text, element string) bool {
	s, ok := elementSamples[element]
	if !ok || strings.TrimSpace(strings.TrimLeft(text, directionMarks)) != "" {
		return false
	}
	if v := ss.mainVim(); v != nil && v.active() && v.mode != vimInsert {
		return false
	}
	start, words := headingPlaceholder(ss.sceneStarts())
	english := start == "INT."
	before, after := s[0], s[2]
	if element == elementScene {
		h := asElement(start+" "+words, elementScene, ss.sceneStarts())
		before = strings.TrimSuffix(h, words)
	} else if !english {
		words = "…"
	} else {
		words = s[1]
	}
	ss.scriptEditor().Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			from, to := b.LineStart(line), b.LineEnd(line)
			old := b.Slice(from, to)
			mark := old[:len(old)-len(strings.TrimLeft(old, directionMarks))]
			b.Replace(from, to, mark+before+words+after)
			at := from + len([]rune(mark+before))
			b.Select(at, at+len([]rune(words)))
		})
	})
	ss.setStatus(T("%s: type over the sample", element))
	return true
}

// replaceLine puts to in place of a line (keeping its direction mark),
// the cursor at its end.
func replaceLineIn(e *editor.ScriptEditor, line int, to string) {
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			start, end := b.LineStart(line), b.LineEnd(line)
			old := b.Slice(start, end)
			to := old[:len(old)-len(strings.TrimLeft(old, directionMarks))] + to
			b.Replace(start, end, to)
			b.SetCursor(start+len([]rune(to)), false)
		})
	})
}

// readsAs is the element line reads as with its text bare, by the
// language's rules and everything before and after it (the cues before
// it register names: the list rule).
func readsAsIn(s session, lines []string, line int, bare string) isyntax.Kind {
	typed := slices.Clone(lines)
	typed[line] = bare
	return syntax.ClassifyIn(typed, s.sceneStarts(), s.dialect())[line]
}
