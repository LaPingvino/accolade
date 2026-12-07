// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/structure"
)

// Open Alone: the script's editor zoomed into one part of it (Joop: "a
// fractal editor zoom"). A section, a beat or a scene shows by itself,
// to be written as ever; inside a scene, the dialogue level shows its
// speeches alone (character, parenthetical, dialogue), the action folded
// away. A breadcrumb over the editor (Act 2 › Sequence 3 › Scene 14)
// zooms out a level at a time; Next and Previous page at the level
// open; Show All brings the whole script back. Hide Title Page, kept per
// script, is the same kind of view of the title page.
//
// A view only, built on the folds (editor_folds.go): the lines outside
// the part are the editor's Hidden, lines kept out of sight that do not
// open as a fold does. The text, the file, undo, search, completion, the
// revision marks, the page count and export all have the whole script.
// The part is kept by a pin in the buffer at its first line, which
// moves with the text as it is edited (a heading retyped, lines added
// above it); the cursor never rests out of sight: the editor steps it on
// past what is hidden, and a jump there (a search, Undo, Go to Line, a
// following co-writer) takes the zoom along to the part it lands in.

// zoomState is the window's zoom: off, or a part open alone.
type zoomState struct {
	on       bool
	kind     nodeKind // the part's: nodeSection, nodeBeat or nodeScene
	level    int      // a section's level (# 1, ## 2): the level paged
	dialogue bool     // a scene's speeches only
	// peek: the hidden title page shows while the cursor is in it (a
	// search, Ctrl+Home went there)
	peek bool
	// the script read for the zoom, once a change (the parts, the
	// speeches), and the lines hidden as last worked out
	read struct {
		ok       bool
		rev      uint64
		starts   []string
		tree     *adaptTree
		body     int // the lines before the blocks at the script's end
		title    int // the title page's lines and the blank after it
		speeches []structure.Speech
		spoke    bool // speeches read
	}
	laid struct {
		ok   bool
		key  zoomKey
		hide [][2]int
		part int
	}
	// the title page hidden, as last read from the preferences, for file
	titleFor  string
	titleHide bool
	bar       *zoomBar
	view      *fyne.Container // the editor with the bar over it (scriptView)
	pinRev    uint64          // the text's revision the part open was found for
	held      int             // inside a move (zoomAcross): nothing hidden meanwhile
}

// zoomHost is a front end that opens parts alone: the window (its bar
// over the editor, the commands' states, the script in front) or the
// terminal (nothing to show but the text).
type zoomHost interface {
	session
	// zoomChanged follows a change of the zoom: the bar, the commands'
	// states; zoomBarShow shows the bar as the zoom is
	zoomChanged()
	zoomBarShow()
	// zoomEditor reports whether the zoom can work (a screenplay, its
	// script in front; the status says why not)
	zoomEditor() bool
}

// zm is Open Alone on a front end: the zoom's code, one for both.
type zm struct{ zoomHost }

// z is the zoom's state, the document's.
func (w zm) z() *zoomState { return &w.doc().zoom }

// zm is the window's Open Alone.
func (w *MainWindow) zm() zm { return zm{w} }

// The window's Open Alone, as its other code and tests call it.
func (w *MainWindow) titleHidden() bool           { return w.zm().titleHidden() }
func (w *MainWindow) zoomHidden() [][2]int        { return w.zm().zoomHidden() }
func (w *MainWindow) zoomReach(line int) bool     { return w.zm().zoomReach(line) }
func (w *MainWindow) zoomShows(line int) bool     { return w.zm().zoomShows(line) }
func (w *MainWindow) zoomOff()                    { w.zm().zoomOff() }
func (w *MainWindow) zoomTo(k int, dialogue bool) { w.zm().zoomTo(k, dialogue) }
func (w *MainWindow) openAloneHere()              { w.zm().openAloneHere() }
func (w *MainWindow) openAloneAt(line int)        { w.zm().openAloneAt(line) }
func (w *MainWindow) zoomShowAll()                { w.zm().zoomShowAll() }
func (w *MainWindow) zoomOut()                    { w.zm().zoomOut() }
func (w *MainWindow) zoomIn()                     { w.zm().zoomIn() }
func (w *MainWindow) zoomDialogue()               { w.zm().zoomDialogue() }
func (w *MainWindow) zoomPage(dir int)            { w.zm().zoomPage(dir) }
func (w *MainWindow) partName(k int) string       { return w.zm().partName(k) }
func (w *MainWindow) toggleTitleHidden()          { w.zm().toggleTitleHidden() }
func (w *MainWindow) titleHiddenFollow()          { w.zm().titleHiddenFollow() }
func (w *MainWindow) zoomAcross() func()          { return w.zm().zoomAcross() }
func (w *MainWindow) zoomShowCursor()             { w.zm().zoomShowCursor() }
func (w *MainWindow) zoomPart() int               { return w.zm().zoomPart() }

// zoomKey is what the hidden lines depend on.
type zoomKey struct {
	rev                       uint64
	pin                       int
	on, dialogue, title, peek bool
	kind                      nodeKind
	level                     int
}

// zoomRead reads the script for the zoom (once a change).
func (w zm) zoomRead() *zoomState {
	z := w.z()
	e := w.scriptEditor()
	rev, starts := e.Buffer().Rev(), w.sceneStarts()
	if z.read.ok && z.read.rev == rev && slices.Equal(z.read.starts, starts) {
		return z
	}
	text := e.Text()
	z.read.ok, z.read.rev, z.read.starts = true, rev, starts
	z.read.tree = adaptTreeOf(text, starts, nil)
	z.read.body = strings.Count(text, "\n") + 1
	if end := bodyEnd(text); end < len([]rune(text)) {
		z.read.body = strings.Count(string([]rune(text)[:end]), "\n")
	}
	z.read.title = titlePageLines(text)
	if t := z.read.title; t > 0 {
		lines := strings.SplitN(text, "\n", t+2)
		if t < len(lines) && strings.TrimSpace(lines[t]) == "" {
			z.read.title++ // the blank line after it too
		}
	}
	z.read.speeches, z.read.spoke = nil, false
	return z
}

// speeches are the script's speeches (read when the dialogue level asks).
func (w zm) zoomSpeeches() []structure.Speech {
	z := w.zoomRead()
	if !z.read.spoke {
		tr, _ := w.structTree(w.scriptEditor().Text())
		z.read.speeches, z.read.spoke = tr.Speeches(), true
	}
	return z.read.speeches
}

// partExtent is where part k of t runs, lines [from, to): a section or a
// scene to the next of its level or higher; a beat to the next beat or
// heading (what is written under it is its); none past the blocks at the
// script's end.
func partExtent(t *adaptTree, k, body int) (from, to int) {
	n := t.nodes[k]
	from, to = n.Line, n.End
	if n.Kind == nodeBeat {
		to = t.nodes[n.Parent].End
		for _, m := range t.nodes[k+1:] {
			if m.Line > n.Line {
				to = min(to, m.Line)
				break
			}
		}
	}
	if k > 0 {
		to = min(to, max(body, from+1))
	}
	return from, max(to, from+1)
}

// fits reports whether part k is of the zoom's kind (a section of its level).
func (z *zoomState) fits(t *adaptTree, k int, level bool) bool {
	n := t.nodes[k]
	if n.Kind != z.kind {
		return false
	}
	return !level || n.Kind != nodeSection || t.items[n.Item].Level == z.level
}

// holding is the part of the zoom's kind (and level) that holds line;
// -1 if none does.
func (z *zoomState) holding(t *adaptTree, line int) int {
	at := -1
	for k := 1; k < len(t.nodes); k++ {
		if t.nodes[k].Line > line {
			break
		}
		if from, to := partExtent(t, k, z.read.body); z.fits(t, k, true) && line >= from && line < to {
			at = k // the last such: the innermost
		}
	}
	return at
}

// deepestAt is the deepest part that holds line, a beat's lines its
// own (0: before any heading).
func deepestAt(t *adaptTree, line, body int) int {
	at := 0
	for k := 1; k < len(t.nodes); k++ {
		if t.nodes[k].Line > line {
			break
		}
		if from, to := partExtent(t, k, body); line >= from && line < to && t.nodes[k].Depth >= t.nodes[at].Depth {
			at = k
		}
	}
	return at
}

// part is the part open alone: the one whose first line holds the pin
// (-1: none there, its heading being retyped: ghostExtent).
func (w zm) zoomPart() int {
	z := w.zoomRead()
	if !z.on {
		return -1
	}
	t := z.read.tree
	b := w.scriptEditor().Buffer()
	k, pinLine := -1, -1
	if pins := b.Pins(); len(pins) > 0 {
		pinLine, _ = b.Position(pins[0])
		for i := 1; i < len(t.nodes); i++ {
			if t.nodes[i].Line == pinLine && z.fits(t, i, false) {
				if n := t.nodes[i]; n.Kind == nodeSection {
					z.level = t.items[n.Item].Level
				}
				k = i
				break
			}
		}
	}
	if z.pinRev == z.read.rev { // no edit since the part was found: it holds
		return k
	}
	// an edit: the part is the one the cursor is in, the cursor having
	// been in it (a scene moved by Alt+Up carries it; a heading typed
	// in the part starts another, the cursor in it)
	z.pinRev = z.read.rev
	cur, _ := b.Position(b.Cursor())
	if k >= 0 {
		if from, to := partExtent(t, k, z.read.body); cur >= from && cur < to {
			return k
		}
	} else if cur == pinLine {
		return -1 // its heading being retyped (ghostExtent)
	}
	if h := z.holding(t, cur); h >= 0 {
		w.pinPart(h)
		return h
	}
	return k
}

// ghostExtent is where the part open alone runs while its first line is
// no heading (being retyped, "EXT. FIELD" selected and typed over): from
// the pin's line to the next heading that would end a part of its kind.
func (w zm) ghostExtent() (from, to int, ok bool) {
	z := w.z()
	b := w.scriptEditor().Buffer()
	pins := b.Pins()
	if len(pins) == 0 {
		return 0, 0, false
	}
	from, _ = b.Position(pins[0])
	t := z.read.tree
	to = z.read.body
	for k := 1; k < len(t.nodes); k++ {
		n := t.nodes[k]
		if n.Line <= from {
			continue
		}
		ends := n.Kind != nodeBeat || z.kind == nodeBeat
		if z.kind == nodeSection && n.Kind != nodeBeat {
			ends = n.Kind == nodeSection && t.items[n.Item].Level <= z.level
		}
		if ends {
			to = min(to, n.Line)
			break
		}
	}
	return from, max(to, from+1), true
}

// pinPart puts the pin at part k's first line.
func (w zm) pinPart(k int) {
	b := w.scriptEditor().Buffer()
	b.SetPins([]int{b.LineStart(w.z().read.tree.nodes[k].Line)})
	w.z().pinRev = w.z().read.rev // chosen for this text
}

// titleHidden reports whether the script's title page is hidden (View >
// Hide Title Page, kept per script).
func (w zm) titleHidden() bool {
	z := w.z()
	if w.isMarkdown() {
		return false
	}
	if z.titleFor != w.doc().currentFile || w.doc().currentFile == "" {
		z.titleFor = w.doc().currentFile
		z.titleHide = w.perScript(hideTitlePref, w.doc().hideTitleUnsaved)
	}
	return z.titleHide
}

// hideTitlePref keeps the scripts whose title page is hidden, by path.
const hideTitlePref = "hide-title-page"

// zoomHidden are the lines out of sight (the editor's Hidden): all but
// the part open alone, the action at the dialogue level, the title page
// hidden.
func (w zm) zoomHidden() [][2]int {
	z := w.z()
	title := w.titleHidden()
	if !z.on && !title || z.held > 0 {
		return nil
	}
	w.zoomRead()
	b := w.scriptEditor().Buffer()
	if z.peek && !z.on { // the title page shown until the cursor leaves it
		if line, _ := b.Position(b.Cursor()); line >= z.read.title {
			z.peek = false
		}
	}
	key := zoomKey{rev: z.read.rev, on: z.on, dialogue: z.dialogue, title: title, peek: z.peek, kind: z.kind, level: z.level}
	if pins := b.Pins(); len(pins) > 0 {
		key.pin = pins[0]
	}
	if z.laid.ok && z.laid.key == key {
		return z.laid.hide
	}
	var hide [][2]int
	n := b.LineCount()
	part := -1
	if z.on {
		part = w.zoomPart()
		var from, to int
		if part >= 0 {
			from, to = partExtent(z.read.tree, part, z.read.body)
		} else if f, e, ok := w.ghostExtent(); ok {
			from, to = f, e
		} else { // no pin: all of it
			w.zoomOff()
			return w.zoomHidden()
		}
		if from > 0 {
			hide = append(hide, [2]int{0, from})
		}
		if z.dialogue && z.kind == nodeScene {
			hide = append(hide, dialogueHidden(w.sceneSpeeches(from, to), w.scriptEditor().Text(), from, to)...)
		}
		if to < n {
			hide = append(hide, [2]int{to, n})
		}
	} else if title && !z.peek && z.read.title > 0 {
		hide = append(hide, [2]int{0, min(z.read.title, n)})
	}
	if pins := b.Pins(); len(pins) > 0 {
		key.pin = pins[0] // pinned again
	}
	z.laid.ok, z.laid.key, z.laid.hide, z.laid.part = true, key, hide, part
	w.zoomBarShow()
	return hide
}

// dialogueHidden are the lines of the scene [from, to) that are not its
// speeches: its heading and each speech (the cue, its parentheticals,
// its dialogue) with the blank line after it stay.
func dialogueHidden(ss []structure.Speech, text string, from, to int) [][2]int {
	lines := strings.Split(text, "\n")
	shown := []int{from}
	for _, s := range ss {
		if s.Cue <= from || s.Cue >= to {
			continue
		}
		for l := s.Cue; l <= s.Last && l < to; l++ {
			shown = append(shown, l)
		}
		if l := s.Last + 1; l < to && l < len(lines) && strings.TrimSpace(lines[l]) == "" {
			shown = append(shown, l)
		}
	}
	slices.Sort(shown)
	shown = slices.Compact(shown)
	var out [][2]int
	next := from + 1
	for _, l := range shown[1:] {
		if l > next {
			out = append(out, [2]int{next, l})
		}
		next = l + 1
	}
	if next < to {
		out = append(out, [2]int{next, to})
	}
	return out
}

// zoomReach is the editor's OnHidden: the cursor was taken to line, out
// of sight (a search, Undo, Go to Line, a co-writer followed). The zoom
// goes along: to the part of its kind there, else the deepest part
// there; the title page hidden shows while the cursor is in it.
func (w zm) zoomReach(line int) bool {
	z := w.zoomRead()
	if !z.on {
		// words found there (a selection) show it; the cursor put at the
		// very start (a file opened, Undo) goes on to the first line shown
		if w.titleHidden() && line < z.read.title && w.scriptEditor().Buffer().HasSelection() {
			z.peek = true
			return true
		}
		return false
	}
	t := z.read.tree
	k := z.holding(t, line)
	if k < 0 {
		k = deepestAt(t, line, z.read.body)
		if k == 0 { // before the first heading, or past the script's end: all of it
			w.zoomOff()
			w.setStatus(T("Shown all: the cursor went outside the part open alone"))
			return true
		}
		z.kind = t.nodes[k].Kind
		if z.kind == nodeSection {
			z.level = t.items[t.nodes[k].Item].Level
		}
	}
	// at the dialogue level, a line not in a speech (the action) shows
	// its scene whole
	z.dialogue = z.dialogue && z.kind == nodeScene && (w.inSpeechLine(line) || line == t.nodes[k].Line)
	w.pinPart(k)
	z.laid.ok = false
	w.setStatus(T("Open alone: %s", w.partName(k)))
	return true
}

// inSpeechLine reports whether line is a speech's (its cue to its last line).
func (w zm) inSpeechLine(line int) bool {
	for _, s := range w.zoomSpeeches() {
		if line >= s.Cue && line <= s.Last {
			return true
		}
	}
	return false
}

// inLineRanges reports whether line is in one of the ranges [from, to).
func inLineRanges(rs [][2]int, line int) bool {
	for _, r := range rs {
		if line >= r[0] && line < r[1] {
			return true
		}
	}
	return false
}

// zoomShows reports whether line is in sight (not hidden by the zoom or
// the title page): a follower that should not move the zoom asks.
func (w zm) zoomShows(line int) bool {
	return !inLineRanges(w.zoomHidden(), line)
}

// --- the commands ---

// zoomEditor is the script's editor when the zoom can work: a
// screenplay, its script in front (the status says why not).
func (w *MainWindow) zoomEditor() bool {
	if w.textEditor == nil {
		return false
	}
	if w.markdown {
		w.setStatus(T("Open Alone works in a screenplay"))
		return false
	}
	if !w.scriptInMain() {
		w.showMiddle("")
	}
	return true
}

// zoomTo opens part k alone (at the dialogue level: its speeches), the
// cursor in it.
func (w zm) zoomTo(k int, dialogue bool) {
	z := w.zoomRead()
	t := z.read.tree
	if k <= 0 || k >= len(t.nodes) {
		w.zoomOff()
		w.zoomShowCursor()
		return
	}
	n := t.nodes[k]
	z.on, z.kind, z.dialogue, z.peek = true, n.Kind, dialogue && n.Kind == nodeScene, false
	if n.Kind == nodeSection {
		z.level = t.items[n.Item].Level
	}
	w.pinPart(k)
	z.laid.ok = false
	e := w.scriptEditor()
	line, _ := e.Buffer().Position(e.CursorOffset())
	if from, to := partExtent(t, k, z.read.body); line < from || line >= to || !w.zoomShows(line) {
		e.Navigate(func(b *buffer.Buffer) { b.SetCursor(b.LineStart(n.Line), false) })
	} else {
		w.zoomShowCursor()
	}
	e.Refresh()
	w.zoomChanged()
	w.setStatus(T("Open alone: %s", w.partName(k)))
}

// zoomOff shows the whole script again (the state only: zoomShowAll is
// the command).
func (w zm) zoomOff() {
	z := w.z()
	z.on, z.dialogue, z.laid.ok, z.peek = false, false, false, false
	if w.scriptEditor() != nil {
		w.scriptEditor().Buffer().SetPins(nil)
	}
}

// zoomShowCursor lays the editor out again with the cursor in view.
func (w zm) zoomShowCursor() {
	w.scriptEditor().Navigate(func(*buffer.Buffer) {})
}

// zoomChanged follows a change of the zoom: the bar, the commands' states.
func (w *MainWindow) zoomChanged() {
	w.zoomBarShow()
	w.ribbonRefresh()
	w.refreshMenu()
	if w.fyneWindow != nil && w.scriptInMain() {
		w.fyneWindow.Canvas().Focus(w.textEditor)
	}
}

// openAloneHere is Open Alone: the deepest part at the cursor.
func (w zm) openAloneHere() {
	if !w.zoomEditor() {
		return
	}
	z := w.zoomRead()
	b := w.scriptEditor().Buffer()
	line, _ := b.Position(b.Cursor())
	k := deepestAt(z.read.tree, line, z.read.body)
	if k == 0 {
		w.setStatus(T("Nothing to open alone here: the cursor is before the first heading"))
		return
	}
	w.zoomTo(k, false)
}

// openAloneAt opens alone the part whose first line is line (a heading,
// a beat), from the outline, the cards, the source.
func (w zm) openAloneAt(line int) {
	if !w.zoomEditor() {
		return
	}
	z := w.zoomRead()
	t := z.read.tree
	for k := 1; k < len(t.nodes); k++ {
		if t.nodes[k].Line == line {
			w.zoomTo(k, false)
			return
		}
	}
	if k := deepestAt(t, line, z.read.body); k > 0 {
		w.zoomTo(k, false)
	}
}

// goToFull is Go to: line in the whole script (the zoom off).
func (w *MainWindow) goToFull(line int) {
	if w.zoom.on {
		w.zoomOff()
		w.textEditor.Refresh()
		w.zoomChanged()
	}
	w.goToScript(line)
}

// zoomShowAll is Show All: the whole script again, the cursor where it is.
func (w zm) zoomShowAll() {
	if !w.z().on {
		w.setStatus(T("The whole script is shown"))
		return
	}
	w.zoomOff()
	w.scriptEditor().Refresh()
	w.zoomShowCursor()
	w.zoomChanged()
	w.setStatus(T("The whole script is shown"))
}

// zoomOut is Zoom Out: the dialogue level back to its scene, a part to
// the part it is in, the outermost to the whole script.
func (w zm) zoomOut() {
	z := w.z()
	if !z.on {
		w.setStatus(T("The whole script is shown"))
		return
	}
	if z.dialogue {
		z.dialogue, z.laid.ok = false, false
		w.scriptEditor().Refresh()
		w.zoomShowCursor()
		w.zoomChanged()
		w.setStatus(T("Open alone: %s", w.partName(w.zoomPart())))
		return
	}
	k := w.zoomPart()
	if k < 0 {
		w.zoomShowAll()
		return
	}
	parent := w.z().read.tree.nodes[k].Parent
	if parent <= 0 {
		w.zoomShowAll()
		return
	}
	w.zoomTo(parent, false)
}

// zoomIn is Zoom In: from the whole script the outermost part at the
// cursor, from a part the part in it at the cursor, from a scene its
// dialogue level.
func (w zm) zoomIn() {
	if !w.zoomEditor() {
		return
	}
	z := w.zoomRead()
	t := z.read.tree
	b := w.scriptEditor().Buffer()
	line, _ := b.Position(b.Cursor())
	p := 0
	if z.on {
		if p = w.zoomPart(); p < 0 {
			p = 0
		}
	}
	if p > 0 && t.nodes[p].Kind == nodeScene {
		if z.dialogue {
			w.setStatus(T("The dialogue level is the deepest"))
			return
		}
		w.zoomTo(p, true)
		return
	}
	for k := 1; k < len(t.nodes); k++ {
		if t.nodes[k].Parent != p {
			continue
		}
		if from, to := partExtent(t, k, z.read.body); line >= from && line < to {
			w.zoomTo(k, false)
			return
		}
	}
	if p == 0 {
		w.setStatus(T("Nothing to open alone here: the cursor is before the first heading"))
		return
	}
	w.setStatus(T("Nothing inside %s at the cursor to open alone", w.partName(p)))
}

// zoomDialogue is Dialogue Only: the cursor's scene's speeches alone, or
// back to the whole scene.
func (w zm) zoomDialogue() {
	if !w.zoomEditor() {
		return
	}
	z := w.zoomRead()
	if z.on && z.dialogue {
		w.zoomOut()
		return
	}
	t := z.read.tree
	b := w.scriptEditor().Buffer()
	line, _ := b.Position(b.Cursor())
	for k := deepestAt(t, line, z.read.body); k > 0; k = t.nodes[k].Parent {
		if t.nodes[k].Kind == nodeScene {
			w.zoomTo(k, true)
			return
		}
	}
	w.setStatus(T("Dialogue Only works in a scene: the cursor is in none"))
}

// zoomPage is Next Part (dir 1) and Previous Part (-1): the next part of
// the level open, the next speech at the dialogue level.
func (w zm) zoomPage(dir int) {
	z := w.z()
	if !z.on {
		w.setStatus(T("Nothing is open alone: Open Alone a scene or a section first"))
		return
	}
	if !w.zoomEditor() {
		return
	}
	w.zoomRead()
	if z.dialogue {
		w.pageSpeech(dir)
		return
	}
	t := z.read.tree
	cur := w.zoomPart()
	if cur < 0 {
		return
	}
	at := -1
	for k := cur + dir; k > 0 && k < len(t.nodes); k += dir {
		if z.fits(t, k, true) {
			at = k
			break
		}
	}
	if at < 0 {
		w.setStatus(pageEnd(z.kind, dir))
		return
	}
	w.zoomTo(at, false)
}

// pageEdge is the editor's OnPageEdge: Page Down on the last line of the
// part open alone goes on to the next part (Page Up on its first, to the
// one before), as Next Part and Previous Part do; within a longer part
// they page as ever, so it is never a dead end (Joop: Open Alone "can
// kinda get you stuck"). Nothing open alone: false, the key pages.
func (w zm) pageEdge(dir int) bool {
	if !w.z().on || !w.zoomEditor() {
		return false
	}
	w.zoomPage(dir)
	return true
}

// pageEnd says there is no part that way.
func pageEnd(kind nodeKind, dir int) string {
	switch {
	case kind == nodeScene && dir > 0:
		return T("No scene after this one")
	case kind == nodeScene:
		return T("No scene before this one")
	case kind == nodeBeat && dir > 0:
		return T("No beat after this one")
	case kind == nodeBeat:
		return T("No beat before this one")
	case dir > 0:
		return T("No section after this one at this level")
	}
	return T("No section before this one at this level")
}

// pageSpeech goes to the next (previous) speech in a scene, the zoom
// along to its scene.
func (w zm) pageSpeech(dir int) {
	z := w.z()
	e := w.scriptEditor()
	line, _ := e.Buffer().Position(e.CursorOffset())
	ss := w.zoomSpeeches()
	t := z.read.tree
	inScene := func(l int) int {
		for k := deepestAt(t, l, z.read.body); k > 0; k = t.nodes[k].Parent {
			if t.nodes[k].Kind == nodeScene {
				return k
			}
		}
		return -1
	}
	here := line
	for _, s := range ss { // the speech the cursor is in counts from its cue
		if line >= s.Cue && line <= s.Last {
			here = s.Cue
		}
	}
	to := -1
	if dir > 0 {
		for _, s := range ss {
			if s.Cue > here && inScene(s.Cue) > 0 {
				to = s.Cue
				break
			}
		}
	} else {
		for i := len(ss) - 1; i >= 0; i-- {
			if ss[i].Cue < here && inScene(ss[i].Cue) > 0 {
				to = ss[i].Cue
				break
			}
		}
	}
	if to < 0 {
		if dir > 0 {
			w.setStatus(T("No speech after this one"))
		} else {
			w.setStatus(T("No speech before this one"))
		}
		return
	}
	w.pinPart(inScene(to))
	z.laid.ok = false
	e.Navigate(func(b *buffer.Buffer) { b.SetCursor(b.LineStart(to), false) })
	w.zoomChanged()
}

// partName is how the breadcrumb and the status call part k: a
// section's heading, a scene by its number (Scene 14), a beat's first
// words.
func (w zm) partName(k int) string {
	t := w.z().read.tree
	if k <= 0 || t == nil || k >= len(t.nodes) {
		return T("Script")
	}
	n := t.nodes[k]
	if n.Kind == nodeScene {
		num := 0
		for _, m := range t.nodes[1 : k+1] {
			if m.Kind == nodeScene {
				num++
			}
		}
		return T("Scene %d", num)
	}
	return t.name(k)
}

// crumbs are the way back up from the part open alone, as the
// breadcrumb names them (Script, Act 2, Sequence 3, Scene 14, Dialogue),
// and the parts after Script, outermost first; none while nothing is.
func (w zm) crumbs() (names []string, chain []int) {
	z := w.z()
	if !z.on || z.laid.part <= 0 || z.read.tree == nil || z.laid.part >= len(z.read.tree.nodes) {
		return nil, nil
	}
	t := z.read.tree
	for k := z.laid.part; k > 0; k = t.nodes[k].Parent {
		chain = append([]int{k}, chain...)
	}
	names = []string{T("Script")}
	for _, k := range chain {
		names = append(names, w.partName(k))
	}
	if z.dialogue {
		names = append(names, T("Dialogue"))
	}
	return names, chain
}

// --- the breadcrumb ---

// zoomBar is the bar over the editor while a part is open alone: the
// way back up (Script › Act 2 › Sequence 3 › Scene 14), the level's
// Previous and Next, Zoom Out and Show All.
type zoomBar struct {
	box    *fyne.Container
	crumbs *fyne.Container
	scroll *container.Scroll
	shown  string // the crumbs shown, as one string
}

// zoomBarOf is the window's bar (made once).
func (w *MainWindow) zoomBarOf() *zoomBar {
	z := &w.zoom
	if z.bar != nil {
		return z.bar
	}
	b := &zoomBar{crumbs: container.NewHBox()}
	b.scroll = container.NewHScroll(b.crumbs)
	icon := func(res fyne.Resource, label string, f func()) *widget.Button {
		bt := widget.NewButtonWithIcon("", res, f)
		bt.Importance = widget.LowImportance
		fyne.SetAccessibleLabel(bt, label)
		return bt
	}
	prev := icon(theme.NavigateBackIcon(), T("Previous Part"), func() { w.zoomPage(-1) })
	next := icon(theme.NavigateNextIcon(), T("Next Part"), func() { w.zoomPage(1) })
	out := icon(theme.ZoomOutIcon(), T("Zoom Out"), w.zoomOut)
	all := icon(theme.ViewRestoreIcon(), T("Show All"), w.zoomShowAll)
	b.box = container.NewVBox(border(nil, nil, nil, hbox(prev, next, out, all), b.scroll), widget.NewSeparator())
	b.box.Hide()
	z.bar = b
	return b
}

// zoomBarShow shows the bar as the zoom is (hidden while off).
func (w *MainWindow) zoomBarShow() {
	z := &w.zoom
	if z.bar == nil {
		return
	}
	b := z.bar
	if !z.on {
		if b.box.Visible() {
			b.box.Hide()
		}
		b.shown = ""
		return
	}
	if z.laid.part <= 0 || z.read.tree == nil || z.laid.part >= len(z.read.tree.nodes) {
		return // its heading being retyped: the crumbs as they were
	}
	names, chain := w.zm().crumbs()
	shown := strings.Join(names, "\x00")
	if shown != b.shown {
		b.shown = shown
		var objs []fyne.CanvasObject
		for i, name := range names {
			if i > 0 {
				sep := widget.NewLabel("›")
				sep.Importance = widget.LowImportance
				objs = append(objs, sep)
			}
			if i == len(names)-1 { // where it is: no button
				l := widget.NewLabel(name)
				l.TextStyle = fyne.TextStyle{Bold: true}
				objs = append(objs, l)
				continue
			}
			var to func()
			switch {
			case i == 0:
				to = w.zoomShowAll
			case i-1 < len(chain):
				k := chain[i-1]
				to = func() { w.zoomTo(k, false) }
			}
			bt := widget.NewButton(name, to)
			bt.Importance = widget.LowImportance
			fyne.SetAccessibleLabel(bt, T("Zoom out to %s", name))
			objs = append(objs, bt)
		}
		b.crumbs.Objects = objs
		b.crumbs.Refresh()
		b.scroll.ScrollToOffset(fyne.NewPos(b.crumbs.MinSize().Width, 0)) // where it is in sight
	}
	if !b.box.Visible() {
		b.box.Show()
	}
}

// --- per script: Hide Title Page ---

// toggleTitleHidden is View > Hide Title Page.
func (w zm) toggleTitleHidden() {
	hide := !w.titleHidden()
	w.doc().hideTitleUnsaved = w.doc().keepPerScript(hideTitlePref, w.doc().currentFile, hide, w.doc().hideTitleUnsaved)
	w.z().titleFor, w.z().titleHide, w.z().peek, w.z().laid.ok = w.doc().currentFile, hide, false, false
	if w.scriptEditor() != nil {
		w.scriptEditor().Refresh()
		w.zoomShowCursor()
	}
	w.zoomChanged()
	if hide {
		w.setStatus(T("Title page hidden in this script: View > Hide Title Page shows it again"))
	} else {
		w.setStatus(T("Title page shown"))
	}
}

// perScript reports whether the script is in the preference's list of
// paths (unsaved: the window's own).
func (w zm) perScript(pref string, unsaved bool) bool {
	if w.doc().currentFile == "" || w.doc().settings == nil {
		return unsaved
	}
	return slices.Contains(w.doc().settings.GetStringSlice(pref), absPath(w.doc().currentFile))
}

// keepPerScript puts the script at path in the preference's list or
// takes it out; the window keeps an unsaved script's (returned).
func (w *docFile) keepPerScript(pref, path string, on, unsaved bool) bool {
	if path == "" || w.settings == nil {
		return on
	}
	path = absPath(path)
	old := w.settings.GetStringSlice(pref)
	var list []string
	if on {
		list = append(list, path)
	}
	for _, p := range old {
		if p != path && len(list) < maxDocumentTypes {
			list = append(list, p)
		}
	}
	if len(list) == 0 && len(old) == 0 {
		return unsaved
	}
	w.settings.SetStringSlice(pref, list)
	_ = w.settings.Save()
	return unsaved
}

// perScriptAfterRename carries the script's place in the list to its new
// name.
func (w *docFile) titleHiddenAfterRename(from, to string) {
	if to == "" {
		return
	}
	on := w.hideTitleUnsaved
	if from != "" && w.settings != nil {
		on = slices.Contains(w.settings.GetStringSlice(hideTitlePref), absPath(from))
	}
	w.hideTitleUnsaved = false
	if on {
		w.keepPerScript(hideTitlePref, to, true, false)
	}
}

// titleHiddenFollow shows the script's title page as the script has it
// hidden or not, after another script came (Open, New, Save As).
func (w zm) titleHiddenFollow() {
	z := w.z()
	was := z.titleHide
	z.titleFor = "-" // read again
	if w.scriptEditor() != nil && w.titleHidden() != was {
		z.laid.ok = false
		w.scriptEditor().Refresh()
	}
}

// zoomAcross brackets a change made in steps (a structure move: the text
// replaced, then the cursor put where the moved part went): nothing is
// hidden meanwhile, and after it the part open alone is the cursor's.
// defer w.zoomAcross()()
func (w zm) zoomAcross() func() {
	z := w.z()
	if !z.on {
		return func() {}
	}
	z.held++
	return func() {
		z.held--
		if z.held > 0 || !z.on || w.scriptEditor() == nil {
			return
		}
		w.zoomRead()
		b := w.scriptEditor().Buffer()
		cur, _ := b.Position(b.Cursor())
		if k := z.holding(z.read.tree, cur); k >= 0 {
			w.pinPart(k)
		}
		z.laid.ok = false
		w.scriptEditor().Refresh()
		w.zoomShowCursor()
	}
}

// sceneSpeeches are the speeches of the scene in lines [from, to), read
// from its lines alone (at each key while its dialogue shows: the whole
// script's parse would be a long script's cost every key).
func (w zm) sceneSpeeches(from, to int) []structure.Speech {
	lines := strings.Split(w.scriptEditor().Text(), "\n")
	to = min(to, len(lines))
	if from >= to {
		return nil
	}
	tr, _ := w.structTree(strings.Join(lines[from:to], "\n"))
	ss := tr.Speeches()
	for i := range ss {
		ss[i].Cue += from
		ss[i].Last += from
		ss[i].InnerFirst += from
		ss[i].Block[0] += from
		ss[i].Block[1] += from
	}
	return ss
}
