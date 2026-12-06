// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/scriptdiff"
)

// The differences from a version, stepped through on the Revision tab
// (Joop, 2026-12-06: "a previous/next interface to things that changed
// similar to and maybe even integrated in the Revision system. When you
// compare two files, you might want to go through the differences and see
// if you want to correct things based on the underlying differences").
//
// Show > Since (Differences From…) picks a version, a Markdown
// document's own or one of its documents' (the version filter's picker,
// version_filter.go), or Compare's Step Through in the Script starts with
// the version compared. Next and Previous (F8) then also stop at each
// place the script differs from it: the rows Compare shows
// (scriptdiff.DiffAt), form-only ones (case, punctuation, spacing, notes)
// only when asked for. At each stop the readout says "Change" over its
// count, the status bar the change's phrase (changePhrase), as the
// readout's name does for a screen reader; Take Theirs puts the
// version's text there through Merge into Now's machinery (merge.go:
// what the script carries that the version has not stays, the extras
// follow), Keep Mine sets the difference aside; each one undo step.
//
// The rows are computed in the background when typing pauses, as the
// revision marks are (revisions.go); meanwhile the stops move with the
// edit (shiftStops), so nothing is compared on the way of a keystroke.

// diffStep is the step through the differences from one version.
type diffStep struct {
	key           string // the script it is for (storeKey): another one's, it ends
	id, doc       string // the version (outsideID: a copy Compare read), its document ("" the window's)
	label, theirs string // its name, its text
	form          bool   // form-only changes stop too
	gen           int    // the inputs' generation (form): a result of an older one is computed again
	old           []scriptdiff.Element
	// kept are the differences set aside (Keep Mine), by their texts
	kept    map[string]bool
	keptGen int

	// the last comparison: the text it is of, its rows and their places,
	// a stop for each difference (kept ones too)
	done   bool
	text   string
	doneAt int // its gen
	rows   []scriptdiff.Row
	ats    []scriptdiff.At
	placed []scriptdiff.Placed
	stops  []openItem
	keys   []string // each row's (Keep Mine's)

	// shown: the stops not kept, moved to the text shown
	shown     []openItem
	shownText string
	shownGen  int
	shownOK   bool

	running, again bool
	taken          int // comparisons kept: one made at once meanwhile wins over the background's
	timer          *uiTimer
	landed         func() // once the first comparison is in
}

// diffKept is Keep Mine's undo step: undone, the differences show again.
type diffKept struct {
	d    *diffStep
	keys []string
}

// diffComparisons counts the comparisons made (tests: none while typing).
var diffComparisons atomic.Int64

// diffComputed is a comparison made.
type diffComputed struct {
	old    []scriptdiff.Element
	rows   []scriptdiff.Row
	ats    []scriptdiff.At
	placed []scriptdiff.Placed
	stops  []openItem
	keys   []string
}

// diffHeading tells a heading's line as Compare does (cv.headingTest).
func (w *MainWindow) diffHeading() func(string) bool {
	if w.markdown {
		return func(l string) bool { return strings.HasPrefix(l, "#") }
	}
	starts := w.sceneStarts()
	return func(l string) bool { return isSceneHeadingIn(l, starts) || forcedHeading(l) }
}

// diffBody is where a text's part to compare ends: a screenplay's blocks
// at the end (notes, source, production) are Accolade's, not the script.
func diffBody(text string, markdown bool) int {
	if markdown {
		return len(text)
	}
	return bodyEndByte(text)
}

// runeCount turns byte offsets, mostly rising, into runes and lines.
type runeCount struct {
	text       string
	b, r, line int
}

func (c *runeCount) at(off int) (runes, line int) {
	if off < c.b {
		c.b, c.r, c.line = 0, 0, 0
	}
	c.r += utf8.RuneCountInString(c.text[c.b:off])
	c.line += strings.Count(c.text[c.b:off], "\n")
	c.b = off
	return c.r, c.line
}

// compareForSteps compares the version's elements (old; nil: split from
// theirs) with text, and places a stop at each difference: a changed
// element over its text, a piece of a joined one over the piece, one only
// the version has where it would be (no width).
func compareForSteps(text, theirs string, old []scriptdiff.Element, heading func(string) bool, markdown, form bool) diffComputed {
	diffComparisons.Add(1)
	if old == nil {
		old = scriptdiff.Split(theirs[:diffBody(theirs, markdown)], heading)
	}
	placed := scriptdiff.SplitAt(text[:diffBody(text, markdown)], heading)
	es := make([]scriptdiff.Element, len(placed))
	for i, p := range placed {
		es[i] = p.Element
	}
	rows, ats := scriptdiff.DiffAt(old, es)
	c := diffComputed{old: old, rows: rows, ats: ats, placed: placed, keys: make([]string, len(rows))}
	count := &runeCount{text: text}
	lastNew, from := -1, 0
	for x, r := range rows {
		c.keys[x] = r.Old + "\x00" + r.New
		a := ats[x]
		var s, e int
		switch {
		case a.New < 0: // the version's only: where it would be, at the end of the
			// element before it (at its start, no other stop starts there)
			if x > 0 && ats[x-1].New < 0 {
				continue // one stop for those together (diffGroup)
			}
			switch {
			case lastNew >= 0:
				s = placed[lastNew].TextEnd
			case len(placed) > 0:
				s = placed[0].Start
			}
			e = s
		default:
			p := placed[a.New]
			if a.New != lastNew {
				from = p.Start
			}
			lastNew = a.New
			s, e = p.Start, p.TextEnd
			if r.Piece == scriptdiff.JoinsNext || r.Piece == scriptdiff.JoinsPrev { // a piece of it
				piece := strings.TrimSpace(r.New)
				first, _, _ := strings.Cut(piece, "\n")
				if i := strings.Index(text[from:p.TextEnd], first); first != "" && i >= 0 {
					s = from + i
					e = min(p.TextEnd, s+len(piece))
					from = e
				}
			}
		}
		if r.Kind == scriptdiff.Same && (!r.Form || !form) {
			continue
		}
		rs, line := count.at(s)
		re, _ := count.at(e)
		raw := r.New
		if a.New >= 0 {
			raw = text[s:e]
		}
		phrase := changePhrase(r)
		if a.New < 0 { // with the others the version has there
			n, moved := 1, r.Moved
			for y := x + 1; y < len(rows) && ats[y].New < 0; y++ {
				n++
				moved = moved && rows[y].Moved
			}
			switch {
			case n > 1 && moved:
				phrase = T("Moved: %s", TN(n, "%d paragraph", "%d paragraphs"))
			case n > 1:
				phrase = T("Cut: %s", TN(n, "%d paragraph", "%d paragraphs"))
			}
		}
		c.stops = append(c.stops, openItem{Kind: openDiff, Shape: shapeDiff, Start: rs, End: re, Line: line,
			Raw: raw, Text: phrase, CtxLine: -1, Section: -1, Diff: x})
	}
	slices.SortStableFunc(c.stops, func(a, b openItem) int { return a.Start - b.Start }) // in the text's order; at one place, the rows'
	return c
}

// take keeps a comparison made of text.
func (d *diffStep) take(text string, gen int, c diffComputed) {
	d.old = c.old
	d.taken++
	d.done, d.text, d.doneAt = true, text, gen
	d.rows, d.ats, d.placed, d.stops, d.keys = c.rows, c.ats, c.placed, c.stops, c.keys
	d.shownOK = false
}

// fresh tells whether the comparison is of text, as asked now.
func (d *diffStep) fresh(text string) bool {
	return d.done && d.doneAt == d.gen && sameString(d.text, text)
}

// scheduleDiffs compares again once typing pauses.
func (w *MainWindow) scheduleDiffs() {
	if d := w.diffs; d != nil {
		w.debounce(&d.timer, revisionPause, w.updateDiffs)
	}
}

// updateDiffs compares the script now with the version in the
// background, one comparison at a time (a later text's after the one
// under way), then shows it.
func (w *MainWindow) updateDiffs() {
	d := w.diffs
	if d == nil || w.textEditor == nil {
		return
	}
	if d.key != w.storeKey() { // another script now
		w.stopDiffs()
		return
	}
	if d.running {
		d.again = true
		return
	}
	text := w.textEditor.Text()
	if d.fresh(text) {
		w.diffsLanded()
		return
	}
	d.running = true
	gen, theirs, old, heading, md, form, taken := d.gen, d.theirs, d.old, w.diffHeading(), w.markdown, d.form, d.taken
	inBackground(func() diffComputed {
		return compareForSteps(text, theirs, old, heading, md, form)
	}, func(c diffComputed) {
		d.running = false
		if w.diffs != d {
			return // stopped, or another version's
		}
		if d.taken == taken { // (not if Take made one of a later text meanwhile)
			d.take(text, gen, c)
		}
		if d.again {
			d.again = false
			w.updateDiffs()
			return
		}
		w.diffsLanded()
	})
}

// diffsLanded shows the comparison made: the readout, and who waited.
func (w *MainWindow) diffsLanded() {
	d := w.diffs
	if f := d.landed; f != nil {
		d.landed = nil
		f()
	}
	w.ribbonRefresh()
}

// diffsNow is the comparison of the script now, made at once if the
// last is not of it (Take Theirs, Keep Mine: on the text as it is).
func (w *MainWindow) diffsNow() {
	d := w.diffs
	text := w.textEditor.Text()
	if d.fresh(text) {
		return
	}
	cancel(&d.timer)
	d.take(text, d.gen, compareForSteps(text, d.theirs, d.old, w.diffHeading(), w.markdown, d.form))
}

// diffItems are the stops in text (the script's now): the differences
// not set aside, moved with the edits since they were compared.
func (w *MainWindow) diffItems(text string) []openItem {
	d := w.diffs
	if d == nil || !d.done || d.key != w.storeKey() {
		return nil
	}
	if d.shownOK && d.shownGen == d.keptGen && sameString(d.shownText, text) {
		return d.shown
	}
	stops := d.stops
	if !sameString(d.text, text) {
		stops = shiftStops(stops, d.text, text)
	}
	var out []openItem
	for _, s := range stops {
		if !d.kept[d.keys[s.Diff]] {
			out = append(out, s)
		}
	}
	d.shown, d.shownText, d.shownGen, d.shownOK = out, text, d.keptGen, true
	return out
}

// shiftStops are stops in was moved to now: those after what changed by
// as much as it grew, those in it into what took its place.
func shiftStops(stops []openItem, was, now string) []openItem {
	p := 0
	for p < len(was) && p < len(now) && was[p] == now[p] {
		p++
	}
	for p > 0 && p < len(was) && !utf8.RuneStart(was[p]) {
		p--
	}
	s := 0
	for s < len(was)-p && s < len(now)-p && was[len(was)-1-s] == now[len(now)-1-s] {
		s++
	}
	for s > 0 && !utf8.RuneStart(was[len(was)-s]) {
		s--
	}
	from := utf8.RuneCountInString(was[:p])
	wasEnd := from + utf8.RuneCountInString(was[p:len(was)-s])
	nowEnd := from + utf8.RuneCountInString(now[p:len(now)-s])
	move := func(x int) int {
		switch {
		case x <= from:
			return x
		case x >= wasEnd:
			return x + nowEnd - wasEnd
		}
		return min(x, nowEnd)
	}
	out := make([]openItem, len(stops))
	for i, st := range stops {
		st.Start, st.End = move(st.Start), move(st.End)
		out[i] = st
	}
	return out
}

// startDiffs steps through the differences from a version (its text
// theirs) from now on; then, if not nil, runs once it is compared.
func (w *MainWindow) startDiffs(id, doc, label, theirs string, form bool, then func()) {
	if old := w.diffs; old != nil {
		cancel(&old.timer)
	}
	w.diffs = &diffStep{key: w.storeKey(), id: id, doc: doc, label: label, theirs: theirs, form: form,
		kept: map[string]bool{}, landed: then}
	w.openHide[openDiff] = false
	if then == nil {
		w.diffs.landed = func() {
			n := len(w.diffItems(w.textEditor.Text()))
			if n == 0 {
				w.setStatus(T("The script does not differ from %s", label))
				return
			}
			w.setStatus(T("%s from %s: Next (F8) stops at each, Take Theirs or Keep Mine", TN(n, "%d difference", "%d differences"), label))
		}
	}
	w.updateDiffs()
}

// stopDiffs stops stepping through the differences.
func (w *MainWindow) stopDiffs() {
	if d := w.diffs; d != nil {
		cancel(&d.timer)
	}
	w.diffs = nil
	w.ribbonRefresh()
}

// setDiffForm makes form-only changes stops too (or not).
func (w *MainWindow) setDiffForm(on bool) {
	d := w.diffs
	if d == nil || d.form == on {
		return
	}
	d.form = on
	d.gen++
	w.updateDiffs()
}

// diffsShown tells whether Next stops at the differences from a version.
func (w *MainWindow) diffsShown() bool { return w.diffs != nil && !w.openHide[openDiff] }

// diffGroup are the rows taken or kept with row x: the pieces of the
// element a piece is of (a join undone, or a split, at once), else x.
func (d *diffStep) diffGroup(x int) []int {
	r, a := d.rows[x], d.ats[x]
	same := func(y int) bool { return false }
	switch r.Piece {
	case scriptdiff.JoinsNext, scriptdiff.JoinsPrev:
		same = func(y int) bool { return d.ats[y].New == a.New && d.rows[y].Piece != scriptdiff.NoPiece }
	case scriptdiff.SplitNext, scriptdiff.SplitPrev:
		same = func(y int) bool { return d.ats[y].Old == a.Old && d.rows[y].Piece != scriptdiff.NoPiece }
	}
	if a.New < 0 { // the version's only: those together, in one place
		same = func(y int) bool { return d.ats[y].New < 0 }
	}
	lo, hi := x, x
	for lo > 0 && same(lo-1) {
		lo--
	}
	for hi+1 < len(d.rows) && same(hi+1) {
		hi++
	}
	out := make([]int, 0, hi-lo+1)
	for y := lo; y <= hi; y++ {
		out = append(out, y)
	}
	return out
}

// theirsAt is the script with the version's text in the place of rows
// (a diffGroup): the bytes [a, b) of text replaced by repl.
func (d *diffStep) theirsAt(text string, rows []int) (a, b int, repl string) {
	x := rows[0]
	at, r := d.ats[x], d.rows[x]
	oldText := func(i int) string { return d.old[i].Text }
	switch {
	case r.Piece == scriptdiff.JoinsNext || r.Piece == scriptdiff.JoinsPrev: // the version had them apart
		p := d.placed[at.New]
		var parts []string
		seen := map[int]bool{}
		for _, y := range rows {
			if o := d.ats[y].Old; o >= 0 && !seen[o] {
				seen[o] = true
				parts = append(parts, oldText(o))
			}
		}
		return p.Start, p.TextEnd, strings.Join(parts, "\n\n")
	case r.Piece == scriptdiff.SplitNext || r.Piece == scriptdiff.SplitPrev: // the version had them in one
		first, last := -1, -1
		for _, y := range rows {
			if n := d.ats[y].New; n >= 0 {
				if first < 0 {
					first = n
				}
				last = n
			}
		}
		return d.placed[first].Start, d.placed[last].TextEnd, oldText(at.Old)
	case at.New >= 0 && at.Old >= 0:
		p := d.placed[at.New]
		return p.Start, p.TextEnd, oldText(at.Old)
	case at.New >= 0: // the script's only: out, with the blank lines after it
		p := d.placed[at.New]
		if p.End == p.TextEnd && at.New > 0 { // the last: the blank lines before it
			return d.placed[at.New-1].TextEnd, p.TextEnd, ""
		}
		return p.Start, p.End, ""
	}
	// the version's only: in, after the script's element before them
	var parts []string
	for _, y := range rows {
		parts = append(parts, oldText(d.ats[y].Old))
	}
	in := strings.Join(parts, "\n\n")
	for y := x - 1; y >= 0; y-- {
		if n := d.ats[y].New; n >= 0 {
			e := d.placed[n].TextEnd
			return e, e, "\n\n" + in
		}
	}
	if len(d.placed) > 0 {
		s := d.placed[0].Start
		return s, s, in + "\n\n"
	}
	return 0, 0, in + "\n\n"
}

// window is the stretch of the script Take Theirs merges for the bytes
// [a, b): the elements there and one on each side (the merge is of
// that stretch alone, however long the script).
func (d *diffStep) window(a, b, n int) (ws, we int) {
	ps := d.placed
	if len(ps) == 0 {
		return 0, n
	}
	lo := sort.Search(len(ps), func(k int) bool { return ps[k].End > a })
	hi := sort.Search(len(ps), func(k int) bool { return ps[k].Start >= b }) - 1
	lo, hi = min(lo, hi), max(lo, hi)
	ws = ps[max(0, min(lo-1, len(ps)-1))].Start
	we = ps[max(0, min(hi+1, len(ps)-1))].End
	if hi+1 >= len(ps) || lo-1 < 0 { // the first or last: to the text's start or the body's end
		if lo-1 < 0 {
			ws = 0
		}
		if hi+1 >= len(ps) {
			we = ps[len(ps)-1].End
		}
	}
	return ws, we
}

// inWindow is the whole text with the window [ws, we) merged (its text
// sub, its lines' map and places, Merge.Apply's): the lines before it
// as they are, those after it moved by as many lines as it grew.
func inWindow(text string, ws, we int, sub string, subMap, subPos []int) (after string, lineMap, pos []int) {
	after = text[:ws] + sub + text[we:]
	before := strings.Count(text[:ws], "\n")
	n := strings.Count(text, "\n") + 1
	grew := strings.Count(sub, "\n") - strings.Count(text[ws:we], "\n")
	lineMap, pos = make([]int, n), make([]int, n)
	inside := len(subMap) // the window's lines; its last, empty, is the next's first when it ends with one
	if we < len(text) && strings.HasSuffix(text[ws:we], "\n") {
		inside--
	}
	for l := range n {
		switch {
		case l < before:
			lineMap[l], pos[l] = l, l
		case l-before < inside:
			lineMap[l], pos[l] = shiftLine(subMap[l-before], before), shiftLine(subPos[l-before], before)
		default:
			lineMap[l], pos[l] = l+grew, l+grew
		}
	}
	return after, lineMap, pos
}

func shiftLine(l, by int) int {
	if l < 0 {
		return l
	}
	return l + by
}

// currentDiff is the difference at the cursor, the script compared as
// it is now; false (said in the status bar) if there is none.
func (w *MainWindow) currentDiff(what string) (openItem, bool) {
	d := w.diffs
	if d == nil || w.textEditor == nil {
		w.setStatus(T("%s: no version to step through the differences from (Show > Since picks one)", what))
		return openItem{}, false
	}
	if w.inSource(what) || w.scriptAway(what) {
		return openItem{}, false
	}
	w.diffsNow()
	ed := w.textEditor
	stops := w.diffItems(ed.Text())
	i := w.currentAt(stops, ed.CursorOffset())
	if i < 0 {
		w.setStatus(T("%s: the cursor is on no difference from %s (Next, F8, goes to one)", what, d.label))
		return openItem{}, false
	}
	return stops[i], true
}

// takeTheirs puts the version's text in the place of the difference at
// the cursor (a join or a split: all its pieces), through Merge into
// Now's machinery: the script with the version's text there merged in,
// what the version does not carry kept (links, notes, a locked number),
// the extras following; one undo step.
func (w *MainWindow) takeTheirs() {
	it, ok := w.currentDiff(T("Take Theirs"))
	if !ok {
		return
	}
	d := w.diffs
	text := w.textEditor.Text()
	group := d.diffGroup(it.Diff)
	a, b, repl := d.theirsAt(text, group)
	ws, we := d.window(a, b, len(text))
	o := w.mergeOptions(d.theirs, false)
	o.Key = nil  // every difference theirs, form too: only this place differs
	o.Body = nil // the window is the script's body
	sub := text[ws:we]
	m := scriptdiff.NewMerge(sub, sub, sub[:a-ws]+repl+sub[b-ws:], o)
	take := map[int]bool{}
	for _, c := range m.Changes {
		take[c.ID] = true
	}
	subAfter, subMap, subPos := m.Apply(take, nil)
	if subAfter == sub {
		w.setStatus(T("Nothing to take here: what %s has differently, the script keeps (its notes, links or scene number)", d.label))
		return
	}
	after, lineMap, pos := inWindow(text, ws, we, subAfter, subMap, subPos)
	w.applyMerged(text, after, lineMap, pos, T("Took from %s: %s (Undo takes it back)", d.label, it.Text))
	w.ribbonRefresh()
}

// keepMine sets the difference at the cursor aside (a join or a split:
// all its pieces): Next no longer stops there; one undo step, which
// brings it back.
func (w *MainWindow) keepMine() {
	it, ok := w.currentDiff(T("Keep Mine"))
	if !ok {
		return
	}
	d := w.diffs
	var keys []string
	for _, y := range d.diffGroup(it.Diff) {
		keys = append(keys, d.keys[y])
	}
	d.keep(keys, true)
	w.textEditor.MarkStep(&diffKept{d: d, keys: keys})
	w.setStatus(T("Kept yours: %s (Undo brings the difference back)", it.Text))
	w.ribbonRefresh()
}

// keep sets differences aside, or (on false) brings them back.
func (d *diffStep) keep(keys []string, on bool) {
	for _, k := range keys {
		if on {
			d.kept[k] = true
		} else {
			delete(d.kept, k)
		}
	}
	d.keptGen++
}

// diffKeptStep follows Keep Mine's step undone (the difference back) or
// redone.
func (w *MainWindow) diffKeptStep(k *diffKept, redo bool) {
	k.d.keep(k.keys, redo)
	w.ribbonRefresh()
}

// keptText is a kept version's text.
func (w *MainWindow) keptText(d savedDraft) (string, error) {
	data, err := w.extrasHome().readExtra(d.Text)
	if err != nil {
		return "", err
	}
	text, _ := decodeScript(data)
	return text, nil
}

// diffChoice is a version Differences From… offers.
type diffChoice struct {
	d     savedDraft
	label string
}

// diffChoices are the versions to step through the differences from,
// newest first: the window's, and a Markdown document's documents'.
func (w *MainWindow) diffChoices(h *history) []diffChoice {
	var out []diffChoice
	add := func(doc, prefix string) {
		ds := slices.Clone(h.orderedOf(doc))
		slices.Reverse(ds)
		for _, d := range ds {
			out = append(out, diffChoice{d, prefix + draftLabel(d)})
		}
	}
	add("", "")
	if w.markdown { // its documents are prose too
		for _, doc := range h.documentIDs() {
			add(doc, h.docName(doc)+" · ")
		}
	}
	return out
}

// showDiffsFrom is Show > Since (Differences From…): a version to
// step through the differences from, form-only changes or not; or stop.
func (w *MainWindow) showDiffsFrom() {
	if w.textEditor == nil || w.inSource(T("Differences From…")) {
		return
	}
	w.afterBundleWrites(func() {
		h, err := readHistory(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		cs := w.diffChoices(h)
		if len(cs) == 0 {
			w.setStatus(T("No version to step through the differences from yet: Save Version… keeps one"))
			return
		}
		labels := make([]string, len(cs))
		chosen := 0
		for i, c := range cs {
			labels[i] = c.label
			if w.diffs != nil && w.diffs.id == c.d.ID {
				chosen = i
			}
		}
		pick := newFilterSelect(labels, func(i int) string { return versionHaystack(cs[i].d) + " " + labels[i] }, nil)
		pick.SetSelectedIndex(chosen)
		fyne.SetAccessibleLabel(pick, T("The version"))
		form := widget.NewCheck(T("Form-only changes too (case, punctuation, spacing, notes)"), nil)
		form.SetChecked(w.diffs != nil && w.diffs.form)
		content := container.NewVBox(wrappedLabel(T("Next and Previous (F8) also stop at each place the script differs from:")), pick, form)
		var dlg *dialog.ConfirmDialog
		if w.diffs != nil {
			content.Add(widget.NewButton(T("Stop Stepping Through Changes"), func() {
				dlg.Hide()
				w.stopDiffs()
				w.setStatus(T("Next no longer stops at the differences"))
			}))
		}
		dlg = dialog.NewCustomConfirm(T("Differences From…"), T("Step Through"), T("Cancel"), content, func(ok bool) {
			i := pick.SelectedIndex()
			if !ok || i < 0 {
				return
			}
			c := cs[i]
			if d := w.diffs; d != nil && d.id == c.d.ID { // the same version: the choice of form, shown again
				w.setDiffForm(form.Checked)
				w.openHide[openDiff] = false
				w.ribbonRefresh()
				return
			}
			text, err := w.keptText(c.d)
			if err != nil {
				showErrorDialog(err, w.fyneWindow)
				return
			}
			w.startDiffs(c.d.ID, c.d.Document, c.label, text, form.Checked, nil)
		}, w.fyneWindow)
		dlg.Resize(fyne.NewSize(min(520, w.fyneWindow.Canvas().Size().Width-20), 0))
		dlg.Show()
	})
}

// stepThrough is Compare's Step Through in the Script: the differences
// from the version compared stepped through in the script, from its
// first.
func (cv *compareView) stepThrough() {
	w := cv.w
	id, ok := cv.stepVersion()
	if !ok {
		w.setStatus(T("Step Through in the Script compares a version with the script: choose one of the script's versions"))
		return
	}
	text, err := cv.version(id, false)
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	label := T(cv.labelOf(id))
	form := w.diffs != nil && w.diffs.form
	w.startDiffs(id, cv.doc, label, text, form, func() {
		w.showMiddle("")
		if w.ribbonOn() && w.ribbon != nil {
			w.ribbon.selectTab("Revision")
		}
		stops := w.diffItems(w.textEditor.Text())
		if len(stops) == 0 {
			w.setStatus(T("The script does not differ from %s", label))
			return
		}
		w.textEditor.SetCursorOffset(0)
		w.stepOpen(1)
	})
}

// stepVersion is the version Step Through in the Script compares the
// script with: the side of the compare that is not the script now (To
// when neither is: the one whose changes Compare shows); false when it
// compares the source, or a document's versions in a screenplay.
func (cv *compareView) stepVersion() (string, bool) {
	if cv.what != nil && cv.what.SelectedIndex() > 0 && cv.whatDocs[cv.what.SelectedIndex()] == "" { // the source
		return "", false
	}
	if cv.doc != "" && !cv.w.markdown {
		return "", false
	}
	from, to := cv.idOf(fromUI(cv.from.Selected)), cv.idOf(fromUI(cv.to.Selected))
	switch {
	case to != nowID:
		return to, true
	case from != nowID:
		return from, true
	}
	return "", false
}

// compareDiffs is the readout's list on a difference: Compare, the
// version against the script now; false when it is no version of the
// script's own (a document's, a file's).
func (w *MainWindow) compareDiffs() bool {
	d := w.diffs
	if d == nil || d.doc != "" || d.id == outsideID {
		return false
	}
	id := d.id
	w.afterBundleWrites(func() {
		ds, err := readDrafts(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		slices.Reverse(ds) // newest first, as Compare lists them
		showCompare(w, ds, id, nowID)
	})
	return true
}
