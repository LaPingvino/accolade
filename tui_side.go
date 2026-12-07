// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mattn/go-runewidth"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/prose"
)

// The side pane: the window's dock done the terminal's way (Joop,
// 2026-12-07: "the script on most terminal screens fills very little,
// because of the fixed column formatting of script formats, so
// everything like outline and what not can use that to just show on the
// side as well"). The script stays at its format's columns on the left;
// a terminal wide enough for a pane beside it (tuiSideLayout) shows one
// of the lists there — the outline, the cards, the notes, the import
// notes, the Revision tab's items, the characters, the versions and
// Compare, the source — the same lists the terminal shows full screen,
// made by the same functions. The pane follows the cursor (the current
// scene, item or character marked ▸, the source's passage that the
// cursor's part adapts), takes the keyboard with F6 (Escape or F6 gives
// it back), and acts with Enter as the full-screen list does. Which one
// is open is remembered. On a narrow terminal it is out of sight and the
// lists open full screen, as before.

// The settings: the pane open ("" none), by the dock's ids where it has
// one; the hint row.
const (
	tuiSidePref  = "tui-side-pane"
	tuiHintsPref = "tui-key-hints"
)

// tuiSideMin is the least a pane needs to be of use, in columns; with
// the script's columns and the rule between them, the terminal's width
// it shows from (a screenplay of 61 columns: 94).
const tuiSideMin = 32

// sideKind is a list the pane shows: its name (the dock's id where the
// window's dock has the pane), the registry command that shows it full
// screen (its label, and whether it applies), and how it is made.
type sideKind struct {
	id, cmd string
	// static: made from the versions, not the text (rebuilt when shown
	// again, not as the text changes)
	static bool
	show   func(t *tuiSession)
}

// sideKinds are the pane's lists, in the order :side lists them.
func sideKinds() []sideKind {
	title := func(id string) func(t *tuiSession) {
		return func(t *tuiSession) { t.showCards(cmd(id).labelIn(t.cmdEnv())) }
	}
	versions := func(compare bool) func(t *tuiSession) {
		return func(t *tuiSession) {
			if err := t.showVersions(compare); err != nil {
				t.showList(&tuiList{title: cmd("file.drafts").labelIn(t.cmdEnv()), rows: []tuiRow{{text: err.Error()}}})
			}
		}
	}
	return []sideKind{
		{id: "outline", cmd: "view.outline", show: title("view.outline")},
		{id: "cards", cmd: "view.cards", show: title("view.cards")},
		{id: "notes", cmd: "view.notes", show: (*tuiSession).showOpenItems},
		{id: "importNotes", cmd: "view.importNotes", show: (*tuiSession).showImportNotes},
		{id: "revision", cmd: "revision.where", show: (*tuiSession).showRevisionItems},
		{id: "characters", cmd: "view.characters", show: (*tuiSession).showCharacters},
		{id: "versions", cmd: "file.drafts", static: true, show: versions(false)},
		{id: "compare", cmd: "collab.compare", static: true, show: versions(true)},
		{id: "source", cmd: "view.source", show: (*tuiSession).showSourceList},
	}
}

// sideKindOf is the kind named id (its :side name too: import-notes);
// false if none.
func sideKindOf(id string) (sideKind, bool) {
	id = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(id), "-", ""))
	for _, k := range sideKinds() {
		if strings.ToLower(k.id) == id {
			return k, true
		}
	}
	return sideKind{}, false
}

// sideKindFor is the kind command id shows; false if it shows none.
func sideKindFor(id string) (sideKind, bool) {
	for _, k := range sideKinds() {
		if k.cmd == id {
			return k, true
		}
	}
	return sideKind{}, false
}

// sideName is a kind's :side name: outline, import-notes …
func sideName(id string) string {
	var b strings.Builder
	for _, r := range id {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('-')
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// tuiSide is the pane: its kind, its list (and a list acting in it
// opened: a version's comparison, a character's commands), whether it
// has the keyboard, and what its list was made from.
type tuiSide struct {
	kind sideKind
	base *tuiList
	sub  *tuiList // over base: Escape goes back to it
	// focus: the pane has the keyboard
	focus bool
	// rev and cols are the text's revision and the pane's width the list
	// was made for; timer makes it again once typing pauses
	rev   uint64
	cols  int
	timer *uiTimer
	// acting: a key of the pane is being done; a list shown meanwhile is
	// the pane's
	acting, shown bool
	// builds counts the lists made (the tests: typing does not make them)
	builds int
}

// list is what the pane shows.
func (sd *tuiSide) list() *tuiList {
	if sd.sub != nil {
		return sd.sub
	}
	return sd.base
}

// sideShown is the pane, when it is in sight (a kind open, the terminal
// wide enough for it); nil when not.
func (t *tuiSession) sideShown() *tuiSide {
	if t.side == nil || !t.sideFits {
		return nil
	}
	return t.side
}

// openSide shows kind k in the pane (focus: with the keyboard), made
// now, and remembers it; a kind that does not apply to the document is
// said, and nothing changes.
func (t *tuiSession) openSide(k sideKind, focus bool) error {
	if c := cmd(k.cmd); !c.applies(t.cmdEnv()) {
		return fmt.Errorf(T(":%s is not for this document (%s)"), "side "+sideName(k.id), strings.TrimSuffix(c.labelIn(t.cmdEnv()), "…"))
	}
	if t.side != nil {
		cancel(&t.side.timer)
	}
	t.side = &tuiSide{kind: k, focus: focus && t.sideFits}
	t.buildSide()
	t.keepSide(k.id)
	if t.side.focus {
		t.saySideRow()
	}
	return nil
}

// closeSide takes the pane away (and forgets it).
func (t *tuiSession) closeSide() {
	if t.side != nil {
		cancel(&t.side.timer)
	}
	t.side = nil
	t.keepSide("")
}

// keepSide remembers the pane open, for the next session.
func (t *tuiSession) keepSide(id string) {
	if t.settings != nil && t.settings.GetString(tuiSidePref) != id {
		t.settings.SetString(tuiSidePref, id)
		_ = t.settings.Save()
	}
}

// sideRemembered opens the pane the last session had, if it applies.
func (t *tuiSession) sideRemembered() {
	if t.settings == nil {
		return
	}
	if k, ok := sideKindOf(t.settings.GetString(tuiSidePref)); ok && cmd(k.cmd).applies(t.cmdEnv()) {
		t.side = &tuiSide{kind: k}
		t.buildSide()
	}
}

// sideAnew makes the pane's list again for another document (one that
// it does not apply to: the pane is out of sight, still remembered).
func (t *tuiSession) sideAnew() {
	sd := t.side
	if sd == nil {
		if t.settings != nil && t.settings.GetString(tuiSidePref) != "" {
			t.sideRemembered()
		}
		return
	}
	cancel(&sd.timer)
	sd.sub = nil
	if !cmd(sd.kind.cmd).applies(t.cmdEnv()) {
		t.side = nil // a Markdown document has no cards: kept for the next screenplay
		return
	}
	t.buildSide()
}

// buildSide makes the pane's list: its kind's list, shown into the pane
// (showList while it is being made), the row chosen kept while the pane
// has the keyboard, else on the cursor's.
func (t *tuiSession) buildSide() {
	sd := t.side
	old := sd.base
	sd.timer = nil
	sd.rev, sd.cols = t.ed.Buffer().Rev(), t.sideCols
	sd.builds++
	t.sideBuilding = true
	sd.kind.show(t)
	t.sideBuilding = false
	if sd.base == nil {
		sd.base = &tuiList{title: T(cmd(sd.kind.cmd).label), rows: []tuiRow{{text: T("(empty)")}}}
	}
	if sd.focus && old != nil {
		sd.base.at = min(old.at, len(sd.base.rows)-1)
	}
	t.followSide()
}

// followSide brings the pane up to date: its list made again once typing
// pauses (at once if the pane's width changed: the source's rows are
// wrapped to it), the row of the cursor's scene, item or passage chosen
// while the pane has not the keyboard.
func (t *tuiSession) followSide() {
	sd := t.sideShown()
	if sd == nil {
		return
	}
	if sd.base == nil || sd.cols != t.sideCols && sd.kind.id == "source" {
		t.buildSide()
		return
	}
	if !sd.kind.static && sd.rev != t.ed.Buffer().Rev() && sd.timer == nil {
		sd.timer = t.timers.after(followPause, func() {
			if t.side == sd {
				t.buildSide()
			}
		})
	}
	if l := sd.base; !sd.focus && l.here != nil {
		if rows := l.here(); len(rows) > 0 && !slices.Contains(rows, l.at) {
			l.at = rows[0]
		}
	}
}

// sideHere are the rows of the pane's list marked as the cursor's (▸).
func (sd *tuiSide) sideHere() map[int]bool {
	l := sd.list()
	if l.here == nil {
		return nil
	}
	out := map[int]bool{}
	for _, r := range l.here() {
		out[r] = true
	}
	return out
}

// focusSide gives the keyboard to the pane (on) or back to the script.
func (t *tuiSession) focusSide(on bool) {
	sd := t.sideShown()
	if sd == nil {
		return
	}
	sd.focus = on
	if on {
		t.saySideRow()
		return
	}
	sd.sub = nil
	t.setStatus(T("Back in the script"))
}

// switchSide is F6 (Next Pane): from the script to the pane and back; no
// pane open, the one remembered (else the outline) opens.
func (t *tuiSession) switchSide() error {
	if !t.sideFits {
		return fmt.Errorf("%s", T("The terminal is too narrow for a pane beside the script: %d columns at least", t.sideWidthNeeded))
	}
	if t.side == nil {
		k, ok := sideKind{}, false
		if t.settings != nil {
			k, ok = sideKindOf(t.settings.GetString(tuiSidePref))
		}
		if !ok || !cmd(k.cmd).applies(t.cmdEnv()) {
			k, _ = sideKindOf("outline")
		}
		return t.openSide(k, true)
	}
	t.focusSide(!t.side.focus)
	return nil
}

// sideArg is :side: a kind shown in the pane (off, or close: the pane
// taken away); none, F6's.
func (t *tuiSession) sideArg(arg string) error {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "":
		return t.switchSide()
	case "off", "close", "none":
		t.closeSide()
		return nil
	}
	k, ok := sideKindOf(arg)
	if !ok {
		return fmt.Errorf(T(":%s has no %q (Tab lists them)"), "side", arg)
	}
	if !t.sideFits { // narrow: the list full screen, the pane remembered for a wider terminal
		t.keepSide(k.id)
		k.show(t)
		return nil
	}
	return t.openSide(k, true)
}

// showInSide shows kind k for its command: in the pane on a wide
// terminal (with the keyboard), else false: full screen.
func (t *tuiSession) showInSide(k sideKind) bool {
	if !t.sideFits {
		return false
	}
	if sd := t.side; sd != nil && sd.kind.id == k.id {
		sd.sub = nil
		t.buildSide()
		t.focusSide(true)
		return true
	}
	if err := t.openSide(k, true); err != nil {
		t.setStatus(err.Error())
	}
	return true
}

// sideTook reports whether the list l being shown is the pane's: its
// kind's list being made, or one shown by a key acting in the pane (the
// kind's list again: in its place; another: over it).
func (t *tuiSession) sideTook(l *tuiList) bool {
	sd := t.side
	switch {
	case sd == nil:
		return false
	case t.sideBuilding:
		sd.base = l
		return true
	case !sd.acting:
		return false
	}
	sd.shown = true
	if sd.base != nil && l.title == sd.base.title { // the kind's list again, after a key: in its place, the row kept
		if l.at == 0 {
			l.at = min(sd.list().at, len(l.rows)-1)
		}
		sd.base, sd.sub = l, nil
		sd.rev = t.ed.Buffer().Rev()
		return true
	}
	sd.sub = l
	return true
}

// actInSide does do as a key in the pane, a list it shows going there;
// true if it showed one (the pane keeps the keyboard).
func (t *tuiSession) actInSide(do func()) bool {
	sd := t.side
	sd.acting, sd.shown = true, false
	defer func() { sd.acting = false }()
	do()
	return sd.shown
}

// sideKey is a key while the pane has the keyboard: the list's keys as
// the full-screen list has them; Escape goes back from a list over the
// kind's, else to the script; q takes the pane away.
func (t *tuiSession) sideKey(k tuiKey, page int) {
	sd := t.side
	l := sd.list()
	n := len(l.rows)
	if k.alt && l.more != nil && t.actInSide(func() { l.more(k, l.at) }) {
		return
	}
	switch k.name {
	case "Esc":
		if sd.sub != nil {
			esc := sd.sub.esc
			sd.sub = nil
			if esc != nil {
				t.actInSide(esc)
			}
			t.saySideRow()
			return
		}
		t.focusSide(false)
		return
	case "Up":
		l.at = max(l.at-1, 0)
	case "Down":
		l.at = min(l.at+1, n-1)
	case "PgUp":
		l.at = max(l.at-page, 0)
	case "PgDn":
		l.at = min(l.at+page, n-1)
	case "Home":
		l.at = 0
	case "End":
		l.at = n - 1
	case "Enter":
		act := l.rows[l.at].act
		if act == nil {
			break
		}
		if !t.actInSide(act) && t.side == sd { // gone to the script: the keyboard with it
			sd.focus, sd.sub = false, nil
			return
		}
	default:
		if l.more != nil {
			handled := false
			t.actInSide(func() { handled = l.more(k, l.at) })
			if handled {
				return
			}
		}
		if k.r == 'q' && !k.ctrl && !k.alt {
			if sd.sub != nil {
				sd.sub = nil
				return
			}
			t.closeSide()
			return
		}
	}
	if t.status == "" {
		t.saySideRow()
	}
}

// saySideRow says the pane's chosen row on the status line, for a
// screen reader: its text, and where it is in the list.
func (t *tuiSession) saySideRow() {
	sd := t.side
	if sd == nil || sd.list() == nil {
		return
	}
	l := sd.list()
	if l.at < 0 || l.at >= len(l.rows) {
		return
	}
	t.setStatus(fmt.Sprintf("%s · %s %d/%d", strings.TrimSpace(l.rows[l.at].text), l.title, l.at+1, len(l.rows)))
}

// The lists the pane shows that the terminal had not: the Revision tab's
// items, and the source.

// showRevisionItems lists the items the Revision tab steps through (F8),
// the cursor's marked, each with the tab's commands on its key: Enter
// goes there, d Done, r Restore, x Dismiss, k Keep, e Edit, t Take
// Theirs, m Keep Mine.
func (t *tuiSession) showRevisionItems() {
	items := t.openItems()
	l := &tuiList{title: cmd("revision.where").labelIn(t.cmdEnv())}
	for _, it := range items {
		start := it.Start
		l.rows = append(l.rows, tuiRow{text: fmt.Sprintf("%s · %d: %s", it.Kind, it.Line+1, firstLine(itemWords(it))),
			act: func() { t.ed.Navigate(func(b *buffer.Buffer) { b.SetCursor(min(start, b.Len()), false) }) }})
	}
	if len(items) == 0 {
		l.rows = []tuiRow{{text: T("Nothing open of the kinds shown: no to-dos, cuts, notes, beats without a scene, revision notes, findings, import notes or changes")}}
	}
	keys := []struct {
		r  rune
		id string
	}{{'d', "revision.done"}, {'r', "revision.restore"}, {'x', "revision.dismiss"}, {'k', "revision.keep"}, {'e', "revision.edit"}, {'t', "revision.takeTheirs"}, {'m', "revision.keepMine"}}
	runs := tuiRevisionRuns()
	for _, k := range keys {
		l.hints = append(l.hints, tuiKeyHint{key: string(k.r), label: cmd(k.id).labelIn(t.cmdEnv())})
	}
	l.here = func() []int {
		if i := t.currentIn(t.ed, items, t.ed.CursorOffset()); i >= 0 {
			return []int{i}
		}
		return nil
	}
	l.more = func(k tuiKey, row int) bool {
		if row < 0 || row >= len(items) || k.ctrl || k.alt {
			return false
		}
		for _, key := range keys {
			if key.r != k.r {
				continue
			}
			it := items[row]
			t.ed.Navigate(func(b *buffer.Buffer) { b.SetCursor(min(it.Start, b.Len()), false) })
			t.stepped = &steppedAt{ed: t.ed, cur: t.ed.CursorOffset(), it: it}
			if err := runs[key.id](t, ""); err != nil {
				t.setStatus(err.Error())
			}
			said := t.status
			if t.line == nil { // an Edit asks on the bottom line: the list again after it
				t.showRevisionItems()
			}
			t.setStatus(said)
			return true
		}
		return false
	}
	t.showList(l)
}

// showSourceList lists the source's passages (View > Source Pane), each
// wrapped to the width it is shown at: those the cursor's part of the
// script adapts marked (▸; the part around it's, if it has none of its
// own), and under the title where that is. Enter on a passage goes to
// the part of the script that uses its words, the deepest first.
func (t *tuiSession) showSourceList() {
	s := &t.src
	title := T(cmd("view.source").label)
	ref := t.sourceRef()
	if ref.Origin == sourceNone {
		t.showList(&tuiList{title: title, rows: tuiWrapRows(noSourceText(), t.listCols())})
		return
	}
	starts := t.sceneStarts()
	s.readSource(ref, t.sourceText, starts)
	title = ref.describe()
	switch {
	case s.err != nil:
		t.showList(&tuiList{title: title, rows: tuiWrapRows(T("Could not read it: %s", s.err.Error()), t.listCols())})
		return
	case s.screenplay:
		l := &tuiList{title: T("%s · a screenplay", ref.describe())}
		for _, ln := range strings.Split(s.src, "\n") {
			l.rows = append(l.rows, tuiRow{text: ln})
		}
		t.showList(l)
		return
	}
	s.modelOf(t.ed.Text(), starts, nil)
	l := &tuiList{title: title}
	first := map[int]int{} // a passage's first row
	cols := t.listCols()
	for p, ps := range s.passages {
		if !ps.linkable() {
			continue
		}
		text := []rune(s.text.text)
		shown := string(text[s.text.at[p]:min(s.text.at[p]+s.text.runes[p], len(text))])
		if ps.Kind == prose.Heading {
			shown = strings.ToUpper(shown)
		}
		if len(l.rows) > 0 {
			l.rows = append(l.rows, tuiRow{})
		}
		first[p] = len(l.rows)
		for _, r := range tuiWrapRows(shown, cols) {
			r.act = func() { t.goToPassageUse(p) }
			l.rows = append(l.rows, r)
		}
	}
	rowsOf := func(p int) []int {
		var out []int
		for r := first[p]; r < len(l.rows) && l.rows[r].act != nil; r++ {
			out = append(out, r)
		}
		return out
	}
	var lit sourceLit
	litKey := -1
	litFor := func() sourceLit {
		if s.tree == nil || len(s.tree.nodes) == 0 {
			return sourceLit{above: -1}
		}
		line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
		if k := s.tree.at(line); k != litKey {
			lit, litKey = s.litFor(k), k
		}
		return lit
	}
	l.here = func() []int {
		lt := litFor()
		sps := lt.strong
		if len(sps) == 0 {
			sps = lt.soft
		}
		var out []int
		for _, p := range passagesIn(sps) {
			if _, ok := first[p]; ok {
				out = append(out, rowsOf(p)...)
			}
		}
		return out
	}
	l.say = func() string { return litFor().where }
	t.showList(l)
}

// goToPassageUse puts the script's cursor on the deepest part using
// passage p's words, and says which; none, says so.
func (t *tuiSession) goToPassageUse(p int) {
	s := &t.src
	if s.tree == nil {
		return
	}
	var parts []int
	for w := range max(len(s.text.words[p]), 1) {
		for _, k := range s.partsCovering(p, w) {
			if !slices.Contains(parts, k) {
				parts = append(parts, k)
			}
		}
	}
	if len(parts) == 0 {
		t.setStatus(T("No part of the script adapts these words yet"))
		return
	}
	slices.SortStableFunc(parts, func(a, b int) int { return s.tree.nodes[b].Depth - s.tree.nodes[a].Depth })
	t.goToLine(s.tree.nodes[parts[0]].Line)
	t.setStatus(T("%s adapts this", s.tree.name(parts[0])))
}

// listCols is how wide a list is shown: the pane's width while the pane
// is being made or acted in, else the screen's.
func (t *tuiSession) listCols() int {
	if t.side != nil && (t.sideBuilding || t.side.acting) && t.sideCols > 0 {
		return t.sideCols
	}
	return max(t.screenCols, 20)
}

// tuiWrapRows are text's lines wrapped at cols (the words kept whole
// where they fit), as rows to read.
func tuiWrapRows(text string, cols int) []tuiRow {
	cols = max(cols, 10)
	var rows []tuiRow
	for _, para := range strings.Split(text, "\n") {
		line, w := "", 0
		for _, word := range strings.Fields(para) {
			ww := runewidth.StringWidth(word)
			if w > 0 && w+1+ww > cols {
				rows = append(rows, tuiRow{text: line})
				line, w = "", 0
			}
			for ww > cols { // a word longer than the row: cut
				cut := runewidth.Truncate(word, cols, "")
				rows = append(rows, tuiRow{text: cut})
				word = strings.TrimPrefix(word, cut)
				ww = runewidth.StringWidth(word)
			}
			if w > 0 {
				line += " "
				w++
			}
			line += word
			w += ww
		}
		rows = append(rows, tuiRow{text: line})
	}
	return rows
}
