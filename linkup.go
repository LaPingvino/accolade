// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// Linking up a free adaptation: a script written from its source before
// it had links (LOOP.md, 2026-11-23). Rules: (R1) nothing is written into
// the script from a guess: guesses live beside it, a faint "↗ link?" tag
// after a scene's heading and the source pane's section labels, until
// the writer accepts one (one undo step); (R2) quiet: only confident
// guesses show (scene_align.go stays silent otherwise), no dialog full
// of suggestions unless asked for (Link Up the Script…). Nothing is
// offered as cut: what no scene adapts is simply not used.
//
// linkUp is the pane's guesses and what they were made from.
type linkUp struct {
	guesses []sceneGuess
	forText string
	forPS   []passage
	working bool   // a look under way
	again   bool   // the script changed meanwhile: look again when it is done
	then    func() // to do once the look is in (Link Up the Script…)

	// by line of the script as it is now: the guess at each scene heading
	byLine  map[int]sceneGuess
	lineFor string

	checks []*widget.Check // Link Up the Script…'s, as shown
	apply  func()          // its Link Up
}

// updateGuesses looks at the script against the source again when
// either changed, in the background: the guesses, the sections, the
// tags. Nothing is written.
func (s *sourcePane) updateGuesses() {
	if s.loading != nil || s.ref.Origin == sourceNone || !slices.ContainsFunc(s.passages, passage.counted) || s.w.markdown {
		if s.up.guesses != nil {
			s.up = linkUp{}
			s.w.textEditor.RedrawMarks()
		}
		return
	}
	text, ps := s.w.textEditor.Text(), s.passages
	if sameString(text, s.up.forText) && samePassages(ps, s.up.forPS) {
		return
	}
	if s.up.working {
		s.up.again = true
		return
	}
	m := s.current()
	starts := s.w.sceneStarts()
	l := learnedOf(text)
	skipped := l.skippedFor(ps)
	s.up.working = true
	inBackground(func() []sceneGuess {
		gs := guessScenes(text, starts, m)
		for k := range gs { // Not This: not that guess again
			g := &gs[k]
			if g.guessed() && slices.ContainsFunc(skipped[wordsKey(g.Heading)], func(p int) bool { return p >= g.First && p <= g.Last }) {
				g.First, g.Last = -1, -1
			}
		}
		return gs
	}, func(gs []sceneGuess) {
		s.up.working = false
		if !samePassages(ps, s.passages) {
			s.updateGuesses()
			return
		}
		s.up.guesses, s.up.forText, s.up.forPS = gs, text, ps
		s.up.lineFor = ""
		s.w.textEditor.RedrawMarks() // the tags
		s.model = nil                // its anchors (guessEnd) again
		if s.up.again {
			s.up.again = false
			s.updateGuesses()
			return
		}
		if then := s.up.then; then != nil {
			s.up.then = nil
			then()
		}
	})
}

// guessesByLine are the guesses by the line of their scene's heading in
// the script as it is now: the k-th scene still under the heading it was
// guessed for, else the first scene with that heading not taken.
func (s *sourcePane) guessesByLine() map[int]sceneGuess {
	text := s.w.textEditor.Text()
	if s.up.guesses == nil {
		return nil
	}
	if s.up.byLine != nil && sameString(s.up.lineFor, text) {
		return s.up.byLine
	}
	var heads []outlineItem
	for _, it := range outlineOf(text[:bodyEndByte(text)], s.w.sceneStarts()) {
		if it.Scene {
			heads = append(heads, it)
		}
	}
	out := map[int]sceneGuess{}
	taken := map[int]bool{}
	for _, g := range s.up.guesses {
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
	s.up.byLine, s.up.lineFor = out, text
	return out
}

// guessTags are the editor's tags: "↗ link?" after each scene heading
// with a guess and no link yet.
func (w *MainWindow) guessTags() map[int]editor.Tag {
	if w.source == nil || w.markdown {
		return nil
	}
	s := w.source
	var out map[int]editor.Tag
	for line, g := range s.guessesByLine() {
		if !g.guessed() || g.Last >= len(s.passages) {
			continue
		}
		if out == nil {
			out = map[int]editor.Tag{}
		}
		out[line] = editor.Tag{Label: T("↗ link?"), Short: "↗?", Tip: s.guessTip(g)}
	}
	return out
}

// guessTip says what a guess is: where, and that it is one.
func (s *sourcePane) guessTip(g sceneGuess) string {
	q := "“" + shortQuote(s.passages[g.First].Plain) + "”"
	if g.Last > g.First {
		q += " … “" + shortQuote(s.passages[g.Last].Plain) + "”"
	}
	where := ""
	if ch := chapterOf(s.passages, g.First); ch >= 0 {
		where = " (" + shortQuote(s.passages[ch].Plain) + ")"
	}
	return T("Reads like %s%s: a guess, nothing is linked yet. Tap: Accept, Adjust or Not This", q, where)
}

// guessTagTapped opens a tag's menu: Accept, Adjust, Not This.
func (w *MainWindow) guessTagTapped(line int, t editor.Tag, at fyne.Position, cell fyne.Size) {
	if w.source == nil {
		return
	}
	g, ok := w.source.guessesByLine()[line]
	if !ok || !g.guessed() {
		return
	}
	s := w.source
	menu := fyne.NewMenu("",
		fyne.NewMenuItem(T("Accept"), func() { s.acceptGuess(line, g) }),
		fyne.NewMenuItem(T("Adjust…"), func() { s.adjustGuess(line, g) }),
		fyne.NewMenuItem(T("Not This"), func() { s.notThisGuess(g) }))
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(w.textEditor).Add(at).AddXY(0, cell.Height)
	showMenuAt(menu, w.fyneWindow.Canvas(), pos)
	w.showEditorTip(t.Tip, at, cell)
}

// linkGuessHere is Adaptation > Link Guess for This Scene… (Ctrl+Alt+G;
// vim's gs): the tag's menu of the cursor's scene, from the keyboard.
func (w *MainWindow) linkGuessHere() {
	if w.markdown || w.source == nil {
		w.setStatus(T("No guess here: the source pane guesses once it has the source"))
		return
	}
	e := w.textEditor
	text := e.Text()
	cur, _ := e.Buffer().Position(e.CursorOffset())
	line := -1
	for _, it := range outlineOf(text[:bodyEndByte(text)], w.sceneStarts()) {
		if it.Scene && it.Line <= cur {
			line = it.Line
		}
	}
	g, ok := w.source.guessesByLine()[line]
	if line < 0 || !ok || !g.guessed() {
		w.setStatus(T("No guess for this scene"))
		return
	}
	at, cell, shown := e.TagRect(line)
	if !shown { // folded away, or no room: the menu at the heading's start
		at, cell = fyne.Position{}, fyne.NewSize(0, 0)
	}
	w.guessTagTapped(line, editor.Tag{Label: T("↗ link?"), Short: "↗?", Tip: w.source.guessTip(g)}, at, cell)
}

// acceptGuess links the scene at line to its guess: the link on a line
// below its heading, one undo step.
func (s *sourcePane) acceptGuess(line int, g sceneGuess) {
	if g.Last >= len(s.passages) || !samePassages(s.passages, s.up.forPS) {
		return
	}
	e := s.w.textEditor
	text := e.Text()
	note, _ := linkNoteFor(matcherFor(s.passages), wholeSpan(g.First, g.Last))
	b := e.Buffer()
	_, end := lineBounds([]rune(text), b.LineStart(line))
	at, insert, _ := insertLink(text, end, note, s.w.sceneStarts())
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() { b.Replace(at, at, insert) })
	})
	s.w.setStatus(T("Linked %s (Undo takes it back)", g.Heading))
	s.follow()
}

// adjustGuess shows the guess in the source pane, the cursor on its
// scene: the writer picks the passage it adapts and links it (Link to
// Source Passage).
func (s *sourcePane) adjustGuess(line int, g sceneGuess) {
	w := s.w
	if !s.shown() {
		w.showPane("source", false)
	}
	s.jumping = true
	w.textEditor.Navigate(func(b *buffer.Buffer) { b.SetCursor(b.LineStart(line), false) })
	s.jumping = false
	s.follow()
	if g.Last < len(s.passages) && s.text != nil {
		a, b := s.text.offsets(wholeSpan(g.First, g.Last))
		s.jumping = true
		s.reader.Select(a, b)
		s.jumping = false
		s.readSelection()
		s.syncButtons()
	}
	w.setStatus(T("The guess is selected in the source: select the words this scene adapts, then Link Selection Here"))
}

// notThisGuess remembers a guess turned down (the adaptation block's
// skipped links:): it is not offered for that scene again.
func (s *sourcePane) notThisGuess(g sceneGuess) {
	if g.Last >= len(s.passages) {
		return
	}
	d, _ := fragmentFor(matcherFor(s.passages), wholeSpan(g.First, g.Last))
	l := learnedOf(s.w.textEditor.Text())
	l.addSkip(g.Heading, cutOf(linkRef{Dir: d}))
	s.w.writeLearned(l, false)
	s.w.setStatus(T("Not offered for %s again (Undo takes it back)", g.Heading))
	s.follow()
}

// guessEnd is, by the script's span lines, the last passage guessed for
// the scene there: where Next goes on from after a scene with no link.
func (s *sourcePane) guessEnd() map[int]int {
	out := map[int]int{}
	for line, g := range s.guessesByLine() {
		if g.guessed() {
			out[line] = g.Last
		}
	}
	return out
}

// linkUpScript is Adaptation > Link Up the Script…: the guesses and the
// skipped sections in one list to go through, each with its box: the
// scenes' links checked, the cuts not; Link Up writes what is checked,
// one undo step.
func (w *MainWindow) linkUpScript() {
	if w.markdown {
		return
	}
	s := w.sourcePane()
	if !s.shown() {
		w.showPane("source", false)
	}
	s.load()
	if s.ref.Origin == sourceNone {
		w.setStatus(T("No source: %s", w.sourceWhere()))
		return
	}
	s.up.then = nil
	s.updateGuesses()
	if s.up.working {
		w.setStatus(T("Reading the script against the source…"))
		s.up.then = s.showLinkUp
		return
	}
	s.showLinkUp()
}

// showLinkUp is the Link Up dialog for the guesses as they are.
func (s *sourcePane) showLinkUp() {
	w := s.w
	type item struct {
		check *widget.Check
		line  int
		g     sceneGuess
	}
	var items []item
	rows := container.NewVBox()
	byLine := s.guessesByLine()
	lines := make([]int, 0, len(byLine))
	for l := range byLine {
		lines = append(lines, l)
	}
	slices.Sort(lines)
	labels := spanLabels(w.textEditor.Text(), w.sceneStarts())
	for _, l := range lines {
		g := byLine[l]
		if !g.guessed() {
			continue
		}
		q := "“" + shortQuote(s.passages[g.First].Plain) + "”"
		c := widget.NewCheck(labels[l]+": "+g.Heading+" ↗ "+q, nil)
		c.SetChecked(true)
		items = append(items, item{check: c, line: l, g: g})
		rows.Add(c)
	}
	if len(items) == 0 {
		w.setStatus(T("Link Up: no scene without a link reads surely enough like a part of the source"))
		return
	}
	intro := wrappedLabel(T("Guesses from the words and the scenes' order: rough. Nothing is written until Link Up; Undo takes it all back at once."))
	content := border(intro, nil, nil, nil, container.NewVScroll(rows))
	apply := func(ok bool) {
		if !ok {
			return
		}
		var links []item
		for _, it := range items {
			if it.check.Checked {
				links = append(links, it)
			}
		}
		gs := make([]sceneGuess, len(links))
		ls := make([]int, len(links))
		for k, it := range links {
			gs[k], ls[k] = it.g, it.line
		}
		s.linkUpWrite(ls, gs)
	}
	d := dialog.NewCustomConfirm(T("Link Up the Script"), T("Link Up"), T("Cancel"), content, apply, w.fyneWindow)
	s.linkUpDialog = d
	s.up.checks, s.up.apply = nil, func() { d.Hide(); apply(true) }
	for _, it := range items {
		s.up.checks = append(s.up.checks, it.check)
	}
	d.Resize(fitDialog(w.fyneWindow, 620, 700))
	d.Show()
}

// linkUpWrite writes the links of the scenes at lines (their guesses
// gs): one undo step.
func (s *sourcePane) linkUpWrite(lines []int, gs []sceneGuess) {
	if len(lines) == 0 {
		return
	}
	e := s.w.textEditor
	starts := s.w.sceneStarts()
	lm := matcherFor(s.passages)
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
	s.w.setStatus(T("%s (Undo takes it back)", say))
	s.follow()
}
