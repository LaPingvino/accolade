// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/prose"
)

// The source to read and choose from (source_pane.go), and the two ways
// between it and the script, at any level:
//
//   - the script's cursor lights its part's stretch of the source: an
//     act's block, a beat's paragraphs, a scene's sentence; the part
//     around it with a link of its own fainter;
//   - the source's cursor shows where its words are used (a button for
//     each part, the deepest first) and, at rest, takes the script to the
//     part that adapts them, unless the script's cursor is in one of them
//     already (so a scene inside an act can be linked to a sentence of
//     the act's block: the cursor stays in the scene).
//
// A selection is linked with Link (Ctrl+Alt+K), to the part the script's
// cursor is in; New Scene (Ctrl+Alt+A) starts a scene for it. A quiet
// mark beside each paragraph some part uses, and a tag naming the parts
// whose stretch starts there, are the map: what nothing uses is simply
// not marked.

// newReader makes the reader: the source's text, read-only, selectable.
func (s *sourcePane) newReader() {
	e := editor.New("")
	e.Markdown, e.Syntax, e.ReadOnly = true, true, true
	e.AccessibleName = T("Source")
	e.OnCursorChanged = s.sourceMoved
	e.Headings = func() map[int]bool { return nil } // the column the marks are drawn in
	e.Marks = s.usedMarks
	e.Tags = s.usedTags
	e.OnTagTapped = func(line int, _ editor.Tag, at fyne.Position, cell fyne.Size) { s.tagTapped(line, at) }
	e.OnEnter = func() bool { s.w.goToScriptFromSource(); return true }
	e.OnSecondaryTapped = s.readerMenu
	family, size := "", 0
	if s.w.settings != nil {
		family, size = s.w.settings.GetString("font-family"), s.w.settings.GetInt("font-size")
	}
	s.reader = e
	least := canvas.NewRectangle(color.Transparent) // a few lines of the story at least: it is what the pane is for
	least.SetMinSize(fyne.NewSize(0, readerLeast))
	s.readerV = container.NewStack(least, container.NewThemeOverride(editor.NewScroll(e), newEditorTheme(family, size)))
}

// readerLeast is how tall the reader is at least.
const readerLeast = 140

// showText puts the source's passages in the reader, its cursor kept at
// the same words where it can be.
func (s *sourcePane) showText() {
	old, oldSel, ok := s.text, s.sel, s.selOK
	s.text = sourceTextOf(s.passages)
	s.hereLit = ""
	s.jumping = true
	s.reader.SetText(s.text.text)
	if ok && old != nil && oldSel.Last < len(s.passages) {
		a, b := s.text.offsets(oldSel)
		s.reader.Select(a, b)
	}
	s.jumping = false
	s.readSelection()
}

// readSelection reads the reader's selection as a span of the source.
func (s *sourcePane) readSelection() {
	s.selOK = false
	s.offered = -1
	if s.text == nil {
		return
	}
	a, b := s.reader.Buffer().Selection()
	if sp, ok := s.text.spanOf(a, b); ok {
		s.sel, s.selOK = sp, true
		if a != b {
			s.offered = sp.First
		}
	}
}

// selected reports whether words are selected in the reader (not just
// the cursor in a word).
func (s *sourcePane) selected() bool {
	a, b := s.reader.Buffer().Selection()
	return a != b && s.selOK
}

// sourceMoved is the reader's cursor or selection moved: where its
// words are used, what they show, and the script following once it
// rests (not while a selection is being made: that is for linking).
func (s *sourcePane) sourceMoved() {
	s.readSelection()
	s.showUsed()
	s.showReading(false)
	s.syncButtons()
	if s.jumping {
		return
	}
	if s.selected() {
		cancel(&s.settle)
		return
	}
	s.w.debounce(&s.settle, settlePause, s.followSourceCursor)
}

// settlePause is how long the source's cursor rests before the script
// follows it.
const settlePause = 350 * time.Millisecond

// syncButtons enables Link and New Scene while words are selected.
func (s *sourcePane) syncButtons() {
	if s.selected() {
		s.link.Enable()
		s.newScene.Enable()
	} else {
		s.link.Disable()
		s.newScene.Disable()
	}
}

// coveringAt are the script's parts whose links name the words of
// passage p at w, the deepest first (the script's order among equals).
func (s *sourcePane) coveringAt(p, w int) []int {
	m := s.current()
	t := s.tree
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

// usedHere are the parts using the words at the source's cursor.
func (s *sourcePane) usedHere() []int {
	if !s.selOK || s.ref.Origin == sourceNone {
		return nil
	}
	return s.coveringAt(s.sel.First, s.sel.From)
}

// showUsed shows the parts the source's cursor's words are used in, as
// buttons that go there.
func (s *sourcePane) showUsed() {
	var objs []fyne.CanvasObject
	if used := s.usedHere(); len(used) > 0 {
		l := widget.NewLabel(T("Used in:"))
		l.SizeName = theme.SizeNameCaptionText
		objs = append(objs, l)
		for _, k := range used {
			k := k
			b := widget.NewButton(s.tree.name(k), func() { s.goToPart(k, true) })
			b.Importance = widget.LowImportance
			fyne.SetAccessibleLabel(b, T("Go to %s in the script", s.tree.name(k)))
			objs = append(objs, b)
		}
	}
	s.used.Objects = objs
	s.used.Refresh()
	if s.alone != nil {
		if len(s.usedHere()) > 0 {
			s.alone.Enable()
		} else {
			s.alone.Disable()
		}
	}
}

// followSourceCursor takes the script to the deepest part that adapts the
// words at the source's cursor, unless its cursor is in one of the parts
// that do already.
func (s *sourcePane) followSourceCursor() {
	cancel(&s.settle)
	if s.selected() || s.ref.Origin == sourceNone || s.editing {
		return
	}
	used := s.usedHere()
	if len(used) == 0 {
		return
	}
	line, _ := s.w.textEditor.Buffer().Position(s.w.textEditor.CursorOffset())
	here := s.tree.at(line)
	for _, k := range used {
		if s.tree.inside(here, k) {
			return
		}
	}
	s.goToPart(used[0], false)
}

// goToPart puts the script's cursor on part k (focused when asked: a
// button pressed; not when the source's cursor took it there), which
// flashes; the source stays where it is.
func (s *sourcePane) goToPart(k int, focus bool) {
	w := s.w
	if k < 0 || k >= len(s.tree.nodes) {
		return
	}
	line := s.tree.nodes[k].Line
	if !focus && w.zoom.on && !w.zoomShows(line) {
		return // out of the part open alone: reading the source does not move it (zoom.go)
	}
	s.jumping = true
	if focus {
		w.goToFull(line) // Go To: in the whole script
	} else {
		e := w.textEditor
		e.Navigate(func(b *buffer.Buffer) {
			n, _ := b.Position(b.Len())
			b.SetCursor(b.LineStart(max(0, min(line, n))), false)
		})
		if !w.scriptInMain() {
			w.showMiddle("")
		}
	}
	s.jumping = false
	w.flashScene(line)
	w.setStatus(T("%s adapts this", s.tree.name(k)))
}

// lightHere lights the stretch part k adapts (its links and those of
// the parts in it), fainter the part around it with a link of its own,
// and says which; the source scrolls there if its cursor is not in it.
func (s *sourcePane) lightHere(k int) {
	t, m := s.tree, s.current()
	key := fmt.Sprint(k, "\x00", s.modelFor == s.w.textEditor.Text(), len(m.links), t.nodes[k].Line)
	spans := func(links []int) (out []srcSpan) {
		for _, i := range links {
			if mt := m.matches[i]; mt.found() {
				out = append(out, mt.span())
			}
		}
		return out
	}
	strong := spans(t.under(k))
	above := t.linkedAbove(k)
	var soft []srcSpan
	if above >= 0 {
		soft = spans(t.nodes[above].Links)
	}
	ranges := func(sps []srcSpan) (out [][2]int) {
		for _, sp := range sps {
			a, b := s.text.offsets(sp)
			out = append(out, [2]int{a, b})
		}
		return out
	}
	lit, faint := ranges(strong), ranges(soft)
	s.reader.SetLit(lit, faint)
	where := t.name(k)
	switch {
	case len(strong) > 0:
		where += " ↗ " + s.spansLabel(strong)
	case above >= 0:
		where += T(" · in %s ↗ %s", t.name(above), s.spansLabel(soft))
	default:
		where += T(" · no source")
	}
	s.where.SetText(where)
	if key == s.hereLit && k == s.here {
		return
	}
	moved := k != s.here
	s.here, s.hereLit = k, key
	if !moved || s.jumping {
		return
	}
	target := lit
	if len(target) == 0 {
		target = faint
	}
	if len(target) == 0 {
		return
	}
	cur := s.reader.CursorOffset()
	for _, r := range target {
		if cur >= r[0] && cur < r[1] {
			return // the source's cursor is in it already
		}
	}
	s.jumping = true
	s.reader.SetCursorOffset(target[0][0])
	s.jumping = false
	s.readSelection()
	s.showUsed()
}

// spansLabel says where stretches of the source are: their chapters (or
// first words) and how far into the story, "Chapter 2 – Chapter 4 ·
// 10–35%".
func (s *sourcePane) spansLabel(sps []srcSpan) string {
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

// spanLabel is spansLabel of one stretch.
func spanLabel(ps []passage, st *sourceText, sp srcSpan) string {
	head := func(p int) string {
		for q := p; q >= 0; q-- {
			if ps[q].Kind == prose.Heading {
				return shortQuote(ps[q].Plain)
			}
		}
		return ""
	}
	a, b := head(sp.First), head(sp.Last)
	fromHeading := sp.From == 0 && ps[sp.First].Kind == prose.Heading // a chapter, or chapters, whole
	var where string
	switch {
	case a != "" && a != b && b != "":
		where = a + " – " + b
	case fromHeading:
		where = a
	default:
		r := []rune(st.text)
		x, y := st.offsets(sp)
		q := "“" + shortQuote(string(r[x:min(y, x+80)])) + "”"
		if a != "" {
			where = a + ": " + q
		} else {
			where = q
		}
	}
	total, before := 0, map[int]int{}
	for p, ws := range st.words {
		before[p] = total
		total += len(ws)
	}
	if total == 0 {
		return where
	}
	to := sp.To
	if to == 0 {
		to = len(st.words[sp.Last])
	}
	from := 100 * (before[sp.First] + sp.From) / total
	till := (100*(before[sp.Last]+to) + total - 1) / total
	return fmt.Sprintf("%s · %d–%d%%", where, from, max(till, from))
}

// usedMarks are the reader's lines some part of the script uses a word
// of: a quiet bar beside them (the map, never a checklist).
func (s *sourcePane) usedMarks() map[int]color.Color {
	if s.text == nil || s.ref.Origin == sourceNone || s.screenplay {
		return nil
	}
	m := s.current()
	c := tint(theme.ColorNamePrimary, 0x90)
	out := map[int]color.Color{}
	last := strings.Count(s.text.text, "\n") + 1
	for _, mt := range m.matches {
		if !mt.found() {
			continue
		}
		for p := mt.Passages[0]; p <= mt.last() && p < len(s.passages); p++ {
			end := last
			if p+1 < len(s.text.lines) {
				end = s.text.lines[p+1] - 1
			}
			for l := s.text.lines[p]; l < end; l++ {
				out[l] = c
			}
		}
	}
	return out
}

// startsAt are the parts whose stretches start in passage p, the
// deepest first.
func (s *sourcePane) startsAt(p int) []int {
	m := s.current()
	var out []int
	for k, n := range s.tree.nodes {
		for _, i := range n.Links {
			if mt := m.matches[i]; mt.found() && mt.Passages[0] == p {
				out = append(out, k)
				break
			}
		}
	}
	slices.SortStableFunc(out, func(a, b int) int { return s.tree.nodes[b].Depth - s.tree.nodes[a].Depth })
	return out
}

// usedTags name, after a paragraph, the parts whose stretch starts in it.
func (s *sourcePane) usedTags() map[int]editor.Tag {
	if s.text == nil || s.ref.Origin == sourceNone || s.screenplay {
		return nil
	}
	m := s.current()
	seen := map[int]bool{}
	out := map[int]editor.Tag{}
	for _, mt := range m.matches {
		if !mt.found() || seen[mt.Passages[0]] {
			continue
		}
		p := mt.Passages[0]
		seen[p] = true
		parts := s.startsAt(p)
		if len(parts) == 0 {
			continue
		}
		label := "← " + shortTag(s.tree.name(parts[0]))
		if len(parts) > 1 {
			label += T(" +%d", len(parts)-1)
		}
		line := s.text.lines[p]
		if p+1 < len(s.text.lines) {
			line = s.text.lines[p+1] - 2 // the paragraph's last line
		}
		out[line] = editor.Tag{Label: label, Short: "←", Tip: T("Where this is used in the script: tap to go there")}
	}
	return out
}

// shortTag is a part's name cut for a tag.
func shortTag(name string) string {
	if r := []rune(name); len(r) > 24 {
		return string(r[:23]) + "…"
	}
	return name
}

// tagTapped goes to the part a tag names, or lists them to choose from.
func (s *sourcePane) tagTapped(line int, at fyne.Position) {
	p := s.text.passageOfLine(line)
	if p < 0 {
		return
	}
	parts := s.startsAt(p)
	switch len(parts) {
	case 0:
		return
	case 1:
		s.goToPart(parts[0], true)
		return
	}
	var items []*fyne.MenuItem
	for _, k := range parts {
		k := k
		items = append(items, fyne.NewMenuItem(s.tree.name(k), func() { s.goToPart(k, true) }))
	}
	showMenuAt(fyne.NewMenu("", items...), s.w.fyneWindow.Canvas(), fyne.CurrentApp().Driver().AbsolutePositionForObject(s.reader).Add(at))
}

// readerMenu is the reader's right-click (long press) menu: what the
// selection can do, and where its words are used.
func (s *sourcePane) readerMenu(at fyne.Position) {
	showMenuAt(fyne.NewMenu("", s.readerItems()...), s.w.fyneWindow.Canvas(), at)
}

// readerItems are the reader's menu's items.
func (s *sourcePane) readerItems() []*fyne.MenuItem {
	w := s.w
	link := fyne.NewMenuItem(T("Link Selection Here"), w.linkToSource)
	scene := fyne.NewMenuItem(T("New Scene from Selection"), w.newSceneFromSource)
	link.Disabled, scene.Disabled = !s.selected(), !s.selected()
	items := []*fyne.MenuItem{link, scene, fyne.NewMenuItemSeparator()}
	for _, k := range s.usedHere() {
		k := k
		items = append(items, fyne.NewMenuItem(T("Go to %s", s.tree.name(k)), func() { s.goToPart(k, true) }),
			fyne.NewMenuItem(T("Open %s Alone", s.tree.name(k)), func() { w.openAloneAt(s.tree.nodes[k].Line) }))
	}
	return append(items, fyne.NewMenuItem(T("Show the Cursor's Part Here"), w.showInSource))
}

// sourceReady shows the source pane and reads its source; false (and
// says why) without a story to adapt.
func (w *MainWindow) sourceReady(what string) (*sourcePane, bool) {
	if w.scriptAway(what) || w.markdown { // another middle tab in front (middle.go)
		return nil, false
	}
	s := w.sourcePane()
	if !s.shown() {
		w.showPane("source", true)
	}
	s.load()
	switch {
	case s.ref.Origin == sourceNone:
		w.setStatus(T("No source: %s", w.sourceWhere()))
		return s, false
	case s.screenplay:
		w.setStatus(T("The source is a screenplay: it is compared with the script, not linked"))
		return s, false
	}
	return s, true
}

// linkToSource is Adaptation > Link Selection Here: the words selected
// in the source, linked to the part of the script the cursor is in: a
// section's on its heading, a beat's at the end of its synopsis, a
// scene's at the cursor. With the cursor in a link, that link is the
// one written anew (an act's block made larger or smaller).
func (w *MainWindow) linkToSource() {
	s, ok := w.sourceReady(T("Link Selection Here"))
	if !ok {
		return
	}
	if !s.selected() {
		w.setStatus(T("Select the words in the source first: a sentence, paragraphs or chapters"))
		return
	}
	s.linkSpan(s.sel)
}

// linkSpan links span sp to the cursor's part: one undo step.
func (s *sourcePane) linkSpan(sp srcSpan) {
	w := s.w
	d, unique := fragmentFor(matcherFor(s.passages), sp)
	note := fragmentNote("", []textDirective{d})
	e := w.textEditor
	text := e.Text()
	cur := e.CursorOffset()
	at, end, insert, after := linkPlace(text, cur, note, w.sceneStarts(), s.current())
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			b.Replace(at, end, insert)
			b.SetCursor(after, false)
		})
	})
	line, _ := e.Buffer().Position(at)
	s.current() // the parts read again
	part := s.tree.name(s.tree.at(line))
	switch {
	case !unique:
		w.setStatus(T("Linked, but these words are in the source more than once alike: the link cannot tell which"))
	case end > at:
		w.setStatus(T("%s now adapts “%s”", part, shortQuote(d.Start)))
	default:
		w.setStatus(T("Linked %s to “%s”", part, shortQuote(d.Start)))
	}
	s.follow()
}

// linkPlace is where a link to the cursor's part goes (runes): the link
// the cursor is in is replaced; on a section's heading, at the line's
// end; on a synopsis (a beat, or a heading's own), at the end of its
// line; else as insertLink puts it (a scene's heading: under it).
func linkPlace(text string, cursor int, note string, starts []string, m *sourceModel) (at, end int, insert string, after int) {
	for _, l := range m.links {
		if cursor > l.Start && cursor < l.End || cursor == l.Start {
			return l.Start, l.End, note, l.Start + len([]rune(note))
		}
	}
	r := []rune(text)
	s, e := lineBounds(r, cursor)
	line := strings.TrimSpace(string(r[s:e]))
	if strings.HasPrefix(line, "#") || isSynopsisLine(line) {
		return e, e, " " + note, e + 1 + len([]rune(note))
	}
	at, insert, after = insertLink(text, cursor, note, starts)
	return at, at, insert, after
}

// newSceneFromSource is Adaptation > New Scene from Selection: a scene
// for the words selected in the source, after the cursor's scene (in a
// section's lead or a beat: after the cursor's paragraph), with the
// heading the source suggests (its words after INT. selected, to type
// over) and the link. One undo step.
func (w *MainWindow) newSceneFromSource() {
	s, ok := w.sourceReady(T("New Scene from Selection"))
	if !ok {
		return
	}
	if !s.selected() {
		w.setStatus(T("Select the words in the source first: what the new scene adapts"))
		return
	}
	sp := s.sel
	e := w.textEditor
	text := e.Text()
	s.current()
	line := runeLineOf(text, e.CursorOffset())
	k := s.tree.at(line)
	place := afterParagraph(text, line)
	if n := s.tree.nodes[k]; n.Kind == nodeScene {
		place = n.End
	}
	if k == 0 && len(s.tree.nodes) > 1 { // before the first heading: the title page's
		place = scriptBodyLines(text)
	}
	heading := ""
	sg := w.suggester()
	if o := sg.offersFor(s); o != nil && sp.First < len(o.places) {
		if hs := sg.headingsFor(o.places[sp.First]); len(hs) > 0 {
			heading = hs[0]
		}
	}
	if heading == "" {
		start, words := headingPlaceholder(w.sceneStarts())
		heading = start + " " + words
	}
	d, _ := fragmentFor(matcherFor(s.passages), sp)
	block := heading + "\n\n" + fragmentNote("", []textDirective{d})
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
	w.fyneWindow.Canvas().Focus(e)
	w.setStatus(T("A scene for “%s”: write its heading (Undo takes it back)", shortQuote(d.Start)))
	s.follow()
	nl, _ := e.Buffer().Position(e.CursorOffset())
	w.flashScene(nl)
}

// showInSource is Adaptation > Show in the Source: the source pane, the
// stretch the cursor's part adapts selected (the part around it's, if
// it has none), scrolled to.
func (w *MainWindow) showInSource() {
	s, ok := w.sourceReady(T("Show in the Source"))
	if !ok {
		return
	}
	m := s.current()
	line, _ := w.textEditor.Buffer().Position(w.textEditor.CursorOffset())
	k := s.tree.at(line)
	links := s.tree.under(k)
	if len(links) == 0 {
		if a := s.tree.linkedAbove(k); a >= 0 {
			links = s.tree.nodes[a].Links
		}
	}
	var sps []srcSpan
	for _, i := range links {
		if mt := m.matches[i]; mt.found() {
			sps = append(sps, mt.span())
		}
	}
	if len(sps) == 0 {
		w.setStatus(T("%s has no stretch of the source: select one there and Link it", s.tree.name(k)))
		return
	}
	a, _ := s.text.offsets(sps[0])
	_, b := s.text.offsets(sps[0])
	for _, sp := range sps {
		x, y := s.text.offsets(sp)
		a, b = min(a, x), max(b, y)
	}
	s.jumping = true
	s.reader.Select(a, b)
	s.jumping = false
	s.readSelection()
	s.showUsed()
	s.showReading(true)
	s.syncButtons()
	w.fyneWindow.Canvas().Focus(s.reader)
	w.setStatus(T("%s adapts %s", s.tree.name(k), s.spansLabel(sps)))
}

// goToScriptFromSource is Adaptation > Go to the Script: the part that
// adapts the words at the source's cursor, the deepest first; again, the
// next of them.
func (w *MainWindow) goToScriptFromSource() {
	s, ok := w.sourceReady(T("Go to the Script"))
	if !ok {
		return
	}
	used := s.usedHere()
	if len(used) == 0 {
		w.setStatus(T("No part of the script uses these words yet"))
		return
	}
	line, _ := w.textEditor.Buffer().Position(w.textEditor.CursorOffset())
	here := s.tree.at(line)
	k := slices.Index(used, here)
	s.cycle = (k + 1) % len(used)
	if k < 0 {
		s.cycle = 0
	}
	s.goToPart(used[s.cycle], true)
	if len(used) > 1 {
		w.setStatus(T("%s, %d of %d parts using these words (again: the next)", s.tree.name(used[s.cycle]), s.cycle+1, len(used)))
	}
}

// openAloneFromSource is Open Alone from the source: the deepest part of
// the script that uses the words at the source's cursor (its selection),
// open alone (zoom.go).
func (w *MainWindow) openAloneFromSource() {
	s, ok := w.sourceReady(T("Open Alone"))
	if !ok {
		return
	}
	used := s.usedHere()
	if len(used) == 0 {
		w.setStatus(T("No part of the script uses these words yet"))
		return
	}
	w.openAloneAt(s.tree.nodes[used[0]].Line)
}

// offeredPassage is the passage the suggestions go by when the scene has
// no link: the first of the words selected in the source (-1 none).
func (s *sourcePane) offeredPassage() int { return s.offered }

// sourceSpanLabels are, by line, where the script's parts with links of
// their own are in the source (spansLabel): for the outline and the
// cards. None without a source, or before the source pane was made.
func (w *MainWindow) sourceSpanLabels() map[int]string {
	s := w.source
	if s == nil || w.textEditor == nil || !strings.Contains(w.textEditor.Text(), "[[") || s.ref.Origin == sourceNone || s.screenplay || s.text == nil {
		return nil
	}
	m := s.current()
	out := map[int]string{}
	for _, n := range s.tree.nodes {
		var sps []srcSpan
		for _, i := range n.Links {
			if mt := m.matches[i]; mt.found() {
				sps = append(sps, mt.span())
			}
		}
		if len(sps) > 0 && n.Kind != nodeScript {
			out[n.Line] = "↗ " + s.spansLabel(sps)
		}
	}
	return out
}

// flashTime is how long a part gone to from the source pane is lit.
const flashTime = 900 * time.Millisecond

// flashScene lights the scene (or section) at line for a moment, in the
// script's editor; not while another middle tab is in front.
func (w *MainWindow) flashScene(line int) {
	if !w.scriptInMain() {
		return
	}
	e := w.textEditor
	text := e.Text()
	span := spanAt(sceneSpans(text, w.sceneStarts()), line)
	b := e.Buffer()
	n, _ := b.Position(b.Len())
	start, end := b.LineStart(span.Line), b.Len()
	if span.End <= n {
		end = b.LineStart(span.End)
	}
	end = min(end, bodyEnd(text))
	e.SetFlash(start, end)
	cancel(&w.flashTimer)
	if debounceAtOnce { // the tests: no timer left to fire in another test; the next flash takes it away
		return
	}
	w.flashTimer = w.after(flashTime, func() {
		w.flashTimer = nil
		e.SetFlash(0, 0)
	})
}

// statusPrompt is the pane's question (starting from the source). Not a
// dialog: writing goes on, and the next question replaces it.
type statusPrompt struct {
	s       *sourcePane
	label   *bidiLabel
	yes, no *widget.Button
	box     *fyne.Container
	yesDo   func()
}

func newStatusPrompt(s *sourcePane) *statusPrompt {
	p := &statusPrompt{s: s}
	p.label = wrappedLabel("")
	p.yes = widget.NewButton("", func() {
		if do := p.yesDo; do != nil {
			p.hide()
			do()
		}
	})
	p.yes.Importance = widget.HighImportance
	p.no = widget.NewButton(T("Not Now"), func() {
		p.hide()
		s.w.fyneWindow.Canvas().Focus(s.w.textEditor)
	})
	fyne.SetAccessibleLabel(p.no, T("Not now: close the question"))
	bg := canvas.NewRectangle(tint(theme.ColorNamePrimary, 0x20))
	bg.CornerRadius = 4
	p.box = container.NewStack(bg, container.NewPadded(container.NewVBox(p.label, hbox(p.yes, p.no))))
	p.box.Hide()
	return p
}

// ask shows the question, with the action for its first button.
func (p *statusPrompt) ask(text, yes string, do func()) {
	p.yesDo = do
	p.label.SetText(text)
	p.yes.SetText(yes)
	fyne.SetAccessibleLabel(p.yes, yes)
	p.box.Show()
	p.box.Refresh()
	if p.s != nil {
		p.s.layoutTop()
	}
}

func (p *statusPrompt) hide() {
	p.yesDo = nil
	if p.box.Visible() {
		p.box.Hide()
		if p.s != nil {
			p.s.layoutTop()
		}
	}
}

// sectionsFromSourceHere is Adaptation > Source Headings as Sections:
// the source's headings, those not in the script yet, as its sections,
// each linked to its chapter.
func (w *MainWindow) sectionsFromSourceHere() {
	s, ok := w.sourceReady(T("Source Headings as Sections"))
	if !ok {
		return
	}
	e := w.textEditor
	edits := sectionsFromSource(e.Text(), w.sceneStarts(), sourceHeadings(s.passages), s.current())
	if len(edits) == 0 {
		w.setStatus(T("The source's headings are all in the script already"))
		return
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
	w.setStatus(T("%s from the source's headings, each linked to its chapter", TN(n, "%d section", "%d sections")))
	s.follow()
}

// sourceSpanLink is a part's stretch of the source, as the outline and
// the cards show it: tapped, the cursor goes to the part and the source
// shows the stretch.
func sourceSpanLink(w *MainWindow, line int, label string) *linkLabel {
	l := newLinkLabel(func() {
		w.goToScript(line)
		w.showInSource()
	})
	l.SetText(label)
	l.Importance = widget.LowImportance
	l.Truncation = fyne.TextTruncateEllipsis
	return l
}
