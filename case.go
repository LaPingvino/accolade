// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// Case commands: a line or a selection set in UPPERCASE, lowercase,
// Sentence case or Title Case, for the capitals that went astray (a line
// made a cue and back, a speech typed with Caps Lock on, an import's
// small capitals). The Edit tab's Case group, the Edit menu, the
// editor's right click, Shift+F3 (the case in turn, as a word
// processor's), vim's gU gu g~ gS and helix's ` Alt+` ~ Alt+~.
//
// They act on the selections; without one, on the cursor's line. Sentence
// and Title Case keep the names as the script writes them and "I"
// (Lexington's Names: a word the script writes with a capital inside a
// sentence, a language, a people, a month …). Over several lines, a cue,
// a scene heading and a transition keep their capitals: they are those
// elements by them; the cursor's line alone changes whatever it is. A
// parenthetical's first word takes no capital in Sentence case: "(beat)".
// The notes ([[…]]), Highland's directives ({{…}}) and a heading's scene
// number (#12A#) are never changed: a frame's file, an included file's
// name are in them. Each change is one undo step, an edit like any
// other (revision marks, an edit shared with the others).

// caseChange is a way of setting the letters.
type caseChange int

const (
	caseUpper caseChange = iota
	caseLower
	caseSentence
	caseTitle
	caseToggle // each letter's case the other (vim's ~): no names
)

// lexCase is c as Lexington's Recase takes it.
func (c caseChange) lexCase() lex.Case {
	switch c {
	case caseUpper:
		return lex.CaseUpper
	case caseLower:
		return lex.CaseLower
	case caseTitle:
		return lex.CaseTitle
	}
	return lex.CaseSentence
}

// name is c's name for the status line.
func (c caseChange) name() string {
	switch c {
	case caseUpper:
		return T("UPPERCASE")
	case caseLower:
		return T("lowercase")
	case caseSentence:
		return T("Sentence case")
	case caseTitle:
		return T("Title Case")
	}
	return T("case toggled")
}

// caseRead is what a case change reads of the text: each line's element
// (nil: plain text, a Markdown document's) and the script's names.
type caseRead struct {
	types []lex.ElementType // by line, from 0
	names *lex.Names
}

// readForCase reads a script for a case change: its lines' elements, and
// its names. The lines in lost (from 0) are no evidence for the names:
// written without a capital, their case is what is being set right
// ("bob" lowered by mistake is not the script writing Bob in lower case).
// starts: the language's scene words (nil: English).
func readForCase(text string, starts []string, lost []int) caseRead {
	if starts == nil {
		starts = englishScenes
	}
	body := text[:bodyEndByte(text)]
	rows := fountain.ParseLinesIn(langFor(starts), strings.NewReader(body))
	n := strings.Count(text, "\n") + 1
	types := make([]lex.ElementType, n)
	for i := range types {
		types[i] = lex.TypeEmpty
	}
	for k, row := range rows {
		switch row.Type {
		case lex.TypeEmpty, lex.TypeDualOpen, lex.TypeDualNext, lex.TypeDualClose, lex.TypeNewPage: // (rows of no line's own)
			continue
		}
		if row.Source > 0 && row.Source <= n {
			types[row.Source-1] = row.Type
		}
		if slices.Contains(lost, row.Source-1) { // as if in capitals: its case shows nothing
			rows[k].Contents = strings.ToUpper(row.Contents)
		}
	}
	return caseRead{types: types, names: lex.NamesOf(rows)}
}

// caseCache is a window's last read for a case change: the script
// changes as it is written, so a read is good for one revision of one
// text (and the lines taken as lost).
type caseCache struct {
	key  string
	read caseRead
}

// caseReadOf is how the window reads e's text for a case change: the
// script's lines and names; a document's (the source, the notes, a
// Markdown file) plain lines with the script's names, if there is a
// script.
func (w *MainWindow) caseReadOf(e *editor.ScriptEditor, lost []int) caseRead {
	script := w.textEditor
	if w.markdown || script == nil {
		return caseRead{}
	}
	if e != script {
		lost = nil
	}
	key := fmt.Sprintf("%p/%d/%v", script.Buffer(), script.Buffer().Rev(), lost)
	if w.caseNames.key != key {
		w.caseNames = caseCache{key: key, read: readForCase(script.Text(), w.sceneStarts(), lost)}
	}
	if e != script {
		return caseRead{names: w.caseNames.read.names}
	}
	return w.caseNames.read
}

// caseKept are the pieces of text a case change leaves as they are: the
// notes, Highland's directives, a scene number.
var caseKept = regexp.MustCompile(`(?s)\[\[.*?\]\]|\{\{.*?\}\}|#[\p{L}\p{N}.\-]+#`)

// mdBlockStart is a line that starts a Markdown block of its own: a
// heading, an item, a quote.
var mdBlockStart = regexp.MustCompile(`^\s*(#|>|[-*+]\s|\d+[.)]\s)`)

// caseEdit is a piece of text to replace (rune offsets).
type caseEdit struct {
	from, to int
	text     string
}

// recaseEdits are the edits that set spans of text ([from, to) rune
// offsets; an empty one: its line) in case c, the last first; kept: the
// lines left as they were (a cue, a heading or a transition among other
// lines).
func recaseEdits(text string, spans [][2]int, c caseChange, rd caseRead) (edits []caseEdit, kept int) {
	t := []rune(text)
	lines := strings.Split(text, "\n")
	starts := make([]int, len(lines)+1) // each line's first rune; past the last
	at := 0
	for i, l := range lines {
		starts[i] = at
		at += len([]rune(l)) + 1
	}
	starts[len(lines)] = at
	lineOf := func(off int) int {
		i, found := slices.BinarySearch(starts, off)
		if !found {
			i--
		}
		return min(max(i, 0), len(lines)-1)
	}
	keep := make([]bool, len(t)) // the notes, directives, scene numbers
	runeAt := byteToRune(text)
	for _, m := range caseKept.FindAllStringIndex(text, -1) {
		from, to := runeAt(m[0]), runeAt(m[1])
		for i := from; i < to && i < len(keep); i++ {
			keep[i] = true
		}
	}
	typeOf := func(l int) lex.ElementType {
		if rd.types == nil || l >= len(rd.types) {
			return lex.TypeAction
		}
		return rd.types[l]
	}
	done := map[int]bool{} // the lines' pieces done ([from] of the piece)
	for _, s := range spans {
		from, to := min(s[0], s[1]), max(s[0], s[1])
		if from == to { // the line
			l := lineOf(from)
			from, to = starts[l], starts[l]+len([]rune(lines[l]))
		}
		first, last := lineOf(from), lineOf(max(from, to-1))
		for l := first; l <= last; l++ {
			ls, le := starts[l], starts[l]+len([]rune(lines[l]))
			a, z := max(from, ls), min(to, le)
			if a >= z || done[a] {
				continue
			}
			done[a] = true
			switch typeOf(l) {
			case lex.TypeSpeaker, lex.TypeScene, lex.TypeTrans:
				if first != last && c != caseUpper && c != caseToggle {
					kept++
					continue
				}
			}
			// the line with what goes before it in its paragraph (the
			// same element's lines above it; a Markdown document's up to
			// a heading, an item or a quote), for where sentences start
			ctx := []string{lines[l]}
			for k := l - 1; (c == caseSentence || c == caseTitle) && k >= 0 && k > l-20 && strings.TrimSpace(lines[k]) != "" && typeOf(k) == typeOf(l) &&
				(rd.types != nil || !mdBlockStart.MatchString(lines[k+1]) && !strings.HasPrefix(strings.TrimSpace(lines[k]), "#")); k-- {
				ctx = append([]string{lines[k]}, ctx...)
			}
			if typeOf(l) == lex.TypeParen && len(ctx) == 1 { // its first word inside a sentence: "(beat)"
				ctx = append([]string{"x"}, ctx...)
			}
			whole := strings.Join(ctx, " ")
			off := len([]rune(whole)) - len([]rune(lines[l])) + (a - ls) // a's place in whole
			was := t[a:z]
			got := []rune(recaseText(whole, c, rd.names))
			var now []rune
			if len(got) == len([]rune(whole)) {
				now = append([]rune(nil), got[off:off+(z-a)]...)
			} else { // (Recase keeps the letters' count; else the piece alone)
				now = []rune(recaseText(string(was), c, rd.names))
				if len(now) != len(was) {
					continue
				}
			}
			for i := range now {
				if keep[a+i] {
					now[i] = was[i]
				}
			}
			// the letters that changed alone: an edit as small as it is
			p, q := 0, len(now)
			for p < q && now[p] == was[p] {
				p++
			}
			for q > p && now[q-1] == was[q-1] {
				q--
			}
			if p < q {
				edits = append(edits, caseEdit{from: a + p, to: a + q, text: string(now[p:q])})
			}
		}
	}
	slices.SortFunc(edits, func(x, y caseEdit) int { return y.from - x.from })
	return edits, kept
}

// recaseText is text in case c (names: the script's, for Sentence and
// Title Case; nil none).
func recaseText(text string, c caseChange, names *lex.Names) string {
	if c == caseToggle {
		return strings.Map(func(r rune) rune {
			switch {
			case unicode.IsUpper(r):
				return unicode.ToLower(r)
			case unicode.IsLower(r):
				return unicode.ToUpper(r)
			}
			return r
		}, text)
	}
	if c == caseUpper || c == caseLower { // rune by rune: the count kept
		return strings.Map(map[bool]func(rune) rune{true: unicode.ToUpper, false: unicode.ToLower}[c == caseUpper], text)
	}
	return names.Recase(text, c.lexCase())
}

// lostLines are the lines spans touch (an empty span: its line) written
// without a capital: no evidence of the script's names (readForCase).
func lostLines(text string, spans [][2]int) []int {
	b := buffer.New(text)
	out := []int{}
	for _, s := range spans {
		first, _ := b.Position(min(s[0], s[1]))
		last, _ := b.Position(max(s[0], s[1]))
		for l := first; l <= last; l++ {
			if line := b.Line(l); !strings.ContainsFunc(line, unicode.IsUpper) && strings.ContainsFunc(line, unicode.IsLower) && !slices.Contains(out, l) {
				out = append(out, l)
			}
		}
	}
	slices.Sort(out)
	return out
}

// severalLines reports whether spans of text touch more than one line.
func severalLines(text string, spans [][2]int) bool {
	if len(spans) > 1 {
		return true
	}
	t := []rune(text)
	from, to := min(spans[0][0], spans[0][1]), max(spans[0][0], spans[0][1])
	return slices.Contains(t[min(from, len(t)):min(max(from, to-1), len(t))], '\n')
}

// spansOf are e's selections as [from, to) pairs.
func spansOf(e *editor.ScriptEditor) [][2]int {
	var out [][2]int
	for _, s := range e.Buffer().Spans() {
		out = append(out, [2]int{s.Start(), s.End()})
	}
	return out
}

// recase sets spans of e's text in case c, one undo step, the selections
// kept; read reads the text (nil: as a script in English). It says (say:
// the status line; nil none) what it left as it was, and reports whether
// it changed anything.
func recase(e *editor.ScriptEditor, spans [][2]int, c caseChange, read func(lost []int) caseRead, say func(string)) bool {
	if say == nil {
		say = func(string) {}
	}
	text := e.Text()
	var rd caseRead
	// the names for Sentence and Title Case; the lines' elements where
	// some may be kept (lowercase over several lines)
	if c == caseSentence || c == caseTitle || c == caseLower && severalLines(text, spans) {
		lost := lostLines(text, spans)
		if read != nil {
			rd = read(lost)
		} else {
			rd = readForCase(text, nil, lost)
		}
	}
	edits, kept := recaseEdits(text, spans, c, rd)
	if len(edits) == 0 {
		if kept > 0 {
			say(T("Nothing changed: cues, scene headings and transitions keep their capitals"))
		} else {
			say(T("Already %s", c.name()))
		}
		return false
	}
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			spans := b.Spans()
			for _, ed := range edits {
				b.Replace(ed.from, ed.to, ed.text)
			}
			b.SetSpans(spans) // (the letters' count kept: the same places)
		})
	})
	if kept > 0 {
		say(T("%s; %s kept in capitals", c.name(), TN(kept, "%d cue, heading or transition", "%d cues, headings or transitions")))
	}
	return true
}

// changeCase is a case command: the main editor's selections (or the
// cursor's line) in case c.
func changeCase(s session, c caseChange) {
	e := s.writeEditor()
	if e == nil {
		return
	}
	recase(e, spansOf(e), c, func(lost []int) caseRead { return s.caseReadOf(e, lost) }, s.setStatus)
}

// cycleCase is Shift+F3: the selection's (the line's) case in turn, as
// a word processor's: in capitals, Sentence case (the usual fix); in
// mixed case, lowercase; in lowercase, UPPERCASE.
func cycleCase(s session) {
	e := s.writeEditor()
	if e == nil {
		return
	}
	changeCase(s, nextCase(e.Text(), spansOf(e)))
}

// nextCase is the case Shift+F3 gives spans of text.
func nextCase(text string, spans [][2]int) caseChange {
	t := []rune(text)
	var b strings.Builder
	for _, s := range spans {
		from, to := min(s[0], s[1]), max(s[0], s[1])
		if from == to {
			for from > 0 && t[from-1] != '\n' {
				from--
			}
			for to < len(t) && t[to] != '\n' {
				to++
			}
		}
		b.WriteString(string(t[from:to]))
	}
	s := caseKept.ReplaceAllString(b.String(), "")
	switch {
	case !strings.ContainsFunc(s, unicode.IsLower):
		return caseSentence
	case !strings.ContainsFunc(s, unicode.IsUpper):
		return caseUpper
	}
	return caseLower
}

// caseCommands are the case commands.
func caseCommands() []*command {
	run := func(c caseChange) func(s session) { return func(s session) { changeCase(s, c) } }
	icon := func() fyne.Resource { return caseIcon }
	return []*command{
		{id: "edit.caseUpper", label: "UPPERCASE", ex: "uppercase", icon: icon, editing: true, sess: run(caseUpper),
			tip: "The selection (or the line) in capitals", keywords: []string{"upper case", "capitals", "caps", "change case"}},
		{id: "edit.caseLower", label: "lowercase", ex: "lowercase", icon: icon, editing: true, sess: run(caseLower),
			tip: "The selection (or the line) in lower case", keywords: []string{"lower case", "small letters", "change case"}},
		{id: "edit.caseSentence", label: "Sentence case", ex: "sentence-case", icon: icon, editing: true, sess: run(caseSentence),
			tip:      "The selection (or the line) with a capital at each sentence's start, the names as the script writes them: for a line left in capitals",
			keywords: []string{"capitals", "caps lock", "all caps", "fix case", "change case"}},
		{id: "edit.caseTitle", label: "Title Case", ex: "title-case", icon: icon, editing: true, sess: run(caseTitle),
			tip: "A capital at each word's start but the short words inside (of, the); names as the script writes them", keywords: []string{"capitalize", "change case"}},
		{id: "edit.caseCycle", label: "Cycle Case", ex: "cycle-case", icon: icon, editing: true, sess: cycleCase,
			keys: []fyne.Shortcut{plainKey(fyne.KeyF3, fyne.KeyModifierShift)},
			tip:  "The case in turn: capitals to Sentence case, then lowercase, then UPPERCASE", keywords: []string{"case", "capitals", "caps"}},
	}
}

// caseMenu is the Edit menu's Change Case: the three a screenplay
// uses, then Title Case and the case in turn (Shift+F3).
func caseMenu() []home {
	return []home{at("edit.caseUpper"), at("edit.caseLower"), at("edit.caseSentence"), sep(), at("edit.caseTitle"), at("edit.caseCycle")}
}

// caseOp is vim's case operator op (gU gu g~ gS) as a change.
func caseOp(op rune) (caseChange, bool) {
	switch op {
	case 'U':
		return caseUpper, true
	case 'u':
		return caseLower, true
	case '~':
		return caseToggle, true
	case 'S':
		return caseSentence, true
	}
	return 0, false
}

func isCaseOp(op rune) bool { _, ok := caseOp(op); return ok }

// applyCase is a case operator on [from, to): the cursor at its start
// (a line's: where it was), back in normal mode.
func (v *vim) applyCase(c caseChange, from, to int, lines bool) {
	cur := v.e.CursorOffset()
	v.setMode(vimNormal)
	if from < to {
		recase(v.e, [][2]int{{from, to}}, c, v.caseRead, v.say)
	}
	at := from
	if lines {
		at = cur
	}
	v.e.Navigate(func(b *buffer.Buffer) { b.SetCursor(min(at, b.Len()), false) })
}

// visualCase is U u ~ (and gU gu g~ gS) in visual mode: the selection.
func (v *vim) visualCase(r rune) {
	c, _ := caseOp(r)
	if v.mode == vimVisualBlock {
		t := []rune(v.e.Text())
		var spans [][2]int
		at := len(t)
		for _, sp := range v.blockSpans(t) {
			at = min(at, sp.Start())
			if sp.Start() < sp.End() { // a line short of the block has no part in it (an empty span is "its line" to recase)
				spans = append(spans, [2]int{sp.Start(), sp.End()})
			}
		}
		v.setMode(vimNormal)
		if len(spans) > 0 {
			recase(v.e, spans, c, v.caseRead, v.say)
		}
		v.e.Navigate(func(b *buffer.Buffer) { b.SetCursor(min(at, b.Len()), false) })
		return
	}
	from, to := v.selection([]rune(v.e.Text()))
	v.applyCase(c, from, to, false)
}

// tilde is vim's ~: the case of the characters under the cursor (a
// count: that many) turned, the cursor after them on the line.
func (v *vim) tilde() {
	n := v.times()
	t := []rune(v.e.Text())
	c := v.e.CursorOffset()
	_, end := lineBounds(t, c)
	to := min(c+n, end)
	if c < to {
		recase(v.e, [][2]int{{c, to}}, caseToggle, v.caseRead, v.say)
	}
	v.e.Navigate(func(b *buffer.Buffer) { b.SetCursor(max(min(to, end-1), c), false) })
}

// helixCase is helix's ` Alt+` ~ Alt+~ : the selections in case c (a
// cursor alone: its line), kept selected.
func (v *vim) helixCase(c caseChange) {
	recase(v.e, spansOf(v.e), c, v.caseRead, v.say)
}
