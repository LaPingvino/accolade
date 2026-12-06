// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"maps"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The Revision tab (LOOP.md, REVISION TOOLS; Joop 2026-11-24: "Maybe
// provide those as different colored in-work comments you can skip
// through and save, pick up whenever you want and sort through the type
// etc, with possibly mass-appliable actions"): the open items the Notes
// pane lists (open_items.go) and the checks' findings (revision_checks.go),
// stepped through as Find steps through matches. The current item is the
// one the cursor is in: nothing is kept but the text and the cursor.
// Next and Previous (F8, Shift+F8; :next-item, :previous-item) go from
// it; the kinds shown are the Notes pane's filters, one for both; the
// item's own actions (Keep a finding as a revision note, Dismiss, Done,
// Restore a cut, New Scene on a beat, Edit it in the pane) and those on
// many at once (Remove Done To-dos, Restore Cuts in This Scene) are each
// one undo step. Where the beats land (beat_place.go) is its statistic.

// revEnv is what the Revision tab's commands can do now: the current
// item's kind and the bulk actions' counts.
type revEnv struct {
	on                                     bool // an item at the cursor
	kind                                   openKind
	finding, todo, restorable, beat, notes bool
	keepable, dismissable                  bool
	doubt                                  bool // an import note: Take, Keep (revision_doubts.go)
	diff                                   bool // a difference from a version: Take Theirs, Keep Mine (revision_diffs.go)
	diffs                                  bool // the differences from a version are stepped through
	doneTodos, sceneCuts                   int
	any                                    bool // items to step through
	src                                    bool // in the source (revEditor)
}

// revisionEnv fills e's Revision part from the script and its cursor.
func (w *MainWindow) revisionEnv(e *cmdEnv) {
	ed, src := w.revEditor()
	if ed == nil || (e.away && !src) {
		return
	}
	items := w.shownOpenItems()
	r := revEnv{any: len(items) > 0, src: src, diffs: w.diffs != nil && !src}
	cur := ed.CursorOffset()
	if i := w.currentAt(items, cur); i >= 0 {
		it := items[i]
		r.on, r.kind = true, it.Kind
		r.finding = it.Kind == openCheck
		mine := !src // the source's notes are its own text's: written there
		r.todo = it.Kind == openTodo && mine
		r.restorable = it.restorable() && mine
		r.beat = it.Kind == openBeat && !w.markdown && mine
		r.doubt = it.Kind == openImport && mine
		r.diff = it.Kind == openDiff && mine
		r.notes = !r.finding && !r.doubt && !r.diff && mine
		r.keepable = (it.keepable() || r.doubt) && mine
		r.dismissable = r.finding || (it.noteLike() && mine)
	}
	if src {
		e.rev = r
		return
	}
	all := w.openItems()
	cuts := false
	for _, it := range all {
		if it.Kind == openTodo && it.Done {
			r.doneTodos++
		}
		cuts = cuts || it.Kind == openCut
	}
	if cuts {
		r.sceneCuts = len(sceneCuts(all, w.textEditor.Text(), cur, w.sceneStarts(), w.markdown))
	}
	e.rev = r
}

// shownOpenItems are the open items of the kinds shown.
func (w *MainWindow) shownOpenItems() []openItem {
	var out []openItem
	for _, it := range w.revItems() {
		if !w.openHide[it.Kind] && !(it.Kind == openUnsorted && strings.HasPrefix(it.Text, dismissedHead)) { // the dismissed: the pane's
			out = append(out, it)
		}
	}
	return out
}

// currentOpen is the item the cursor is in (the narrowest, a note in a
// finding's line before the line), -1 none.
func currentOpen(items []openItem, cur int) int {
	best := -1
	for i, it := range items {
		if it.Start <= cur && cur <= it.End && (best < 0 || it.End-it.Start < items[best].End-items[best].Start) {
			best = i
		}
	}
	return best
}

// steppedAt is the item Next or Previous went to last, and where the
// cursor was put: while the cursor is still there, that item is the
// current one, so that items at the same place (a difference only the
// version has, at the start of one the script changed) are stepped
// through in their order and Next never stops at one twice.
type steppedAt struct {
	ed  *editor.ScriptEditor
	cur int
	it  openItem
}

// sameItem tells whether a and b are the same item, read again.
func sameItem(a, b openItem) bool {
	return a.Kind == b.Kind && a.Start == b.Start && a.End == b.End && a.Diff == b.Diff && a.Raw == b.Raw && a.Text == b.Text
}

// currentAt is the item at cur among items: the one stepped to last
// while the cursor is where Next put it, else currentOpen's.
func (w *MainWindow) currentAt(items []openItem, cur int) int {
	if s := w.stepped; s != nil && s.cur == cur {
		if ed, _ := w.revEditor(); ed == s.ed {
			for i, it := range items {
				if sameItem(it, s.it) {
					return i
				}
			}
		}
	}
	return currentOpen(items, cur)
}

// stepOpen goes to the next (dir 1) or previous (-1) item shown from the
// cursor's, round at the ends, and says what it is.
func (w *MainWindow) stepOpen(dir int) {
	ed, src := w.revAway(T("Next Open Item"))
	if ed == nil {
		return
	}
	items := w.shownOpenItems()
	if len(items) == 0 {
		w.setStatus(T("Nothing open of the kinds shown: no to-dos, cuts, notes, beats without a scene, revision notes, findings, import notes or changes"))
		return
	}
	cur := ed.CursorOffset()
	from := cur
	k, round := -1, false
	if i := w.currentAt(items, cur); i >= 0 { // from it by its place in the list: one at the same place is not skipped
		k = i + dir
		round = k < 0 || k >= len(items)
		k = (k + len(items)) % len(items)
	} else if dir > 0 {
		for i, it := range items {
			if it.Start > from {
				k = i
				break
			}
		}
		if k < 0 {
			k, round = 0, true
		}
	} else {
		for i := len(items) - 1; i >= 0; i-- {
			if items[i].Start < from {
				k = i
				break
			}
		}
		if k < 0 {
			k, round = len(items)-1, true
		}
	}
	w.goToItem(ed, src, items, k, round)
}

// goToItem puts the cursor on items[k] (in the source if src) and says
// what it is, which of how many: round, after going round an end.
func (w *MainWindow) goToItem(ed *editor.ScriptEditor, src bool, items []openItem, k int, round bool) {
	it := items[k]
	if src {
		ed.Navigate(func(b *buffer.Buffer) { b.SetCursor(max(0, min(it.Start, b.Len())), false) })
		w.fyneWindow.Canvas().Focus(ed)
	} else {
		w.goToOffset(it.Start)
	}
	w.stepped = &steppedAt{ed: ed, cur: ed.CursorOffset(), it: it}
	if w.notes != nil && w.paneOn("notes") && !src { // the pane shows it too: one list, two places
		p := w.notes
		p.read()
		for i, a := range p.all {
			if a.Start == it.Start && a.Kind == it.Kind && a.Raw == it.Raw {
				p.pick(i, false)
				break
			}
		}
	}
	if it.Kind == openImport && w.doubts != nil && w.paneOn("importNotes") {
		w.doubts.reveal(it.End)
	}
	say := T("%s %d of %d: %s", it.Kind, k+1, len(items), firstLine(itemWords(it)))
	if round {
		say = T("Round again · %s", say)
	}
	w.setStatus(say)
	w.ribbonRefresh()
}

// itemWords is what an item says, as the status bar and the readout
// name it: a cut's title, else its text.
func itemWords(it openItem) string {
	if it.Kind == openCut && it.Title != "" {
		return it.Title
	}
	if it.Text == "" {
		return "(empty)"
	}
	return it.Text
}

// firstLine is the first line of s, cut short.
func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	if r := []rune(s); len(r) > 90 {
		s = string(r[:90]) + "…"
	}
	return s
}

// currentItem is the item at the cursor, of the kinds shown; false (said
// in the status bar) if there is none.
func (w *MainWindow) currentItem(what string) (openItem, bool) {
	ed, _ := w.revAway(what)
	if ed == nil {
		return openItem{}, false
	}
	items := w.shownOpenItems()
	i := w.currentAt(items, ed.CursorOffset())
	if i < 0 {
		w.setStatus(T("%s: the cursor is on no open item (Next Open Item, F8, goes to one)", what))
		return openItem{}, false
	}
	return items[i], true
}

// noteLike tells whether Dismiss takes the item out of the text: a note,
// a to-do, a revision note (in Markdown a comment).
func (it openItem) noteLike() bool {
	return it.Shape == shapeNote || it.Kind == openTodo || it.Kind == openRevision
}

// revAway is the editor the Revision tab works in (revEditor), and
// whether it is the source's; nil (said in the status bar) when neither
// the script nor the source is in front.
func (w *MainWindow) revAway(what string) (*editor.ScriptEditor, bool) {
	ed, src := w.revEditor()
	if ed == nil || (!src && w.scriptAway(what)) {
		return nil, false
	}
	return ed, src
}

// inSource tells (in the status bar) that what works on the script's
// own notes, not the source's: true when the Revision tab is in the source.
func (w *MainWindow) inSource(what string) bool {
	if _, src := w.revEditor(); src {
		w.setStatus(T("%s works on the script's notes: in the source, Next steps through its findings and Dismiss puts one away", what))
		return true
	}
	return false
}

// openChanged reads the items again where they show: the pane, the
// margin, the status bar's count, the ribbon.
func (w *MainWindow) openChanged() {
	if w.notes != nil && w.paneOn("notes") {
		w.notes.read()
	}
	w.updateOpen()
	w.ribbonRefresh()
}

// keepFinding writes a finding into the text as a revision note at the
// end of its line: kept with the script, listed as a revision note.
func (w *MainWindow) keepFinding(it openItem) {
	if it.Kind != openCheck {
		w.setStatus(T("Keep is for a check's finding: a note is in the script already"))
		return
	}
	if !it.keepable() {
		w.setStatus(T("This one is fixed in the text, not kept: a note on its line would change it"))
		return
	}
	if w.inSource(T("Keep")) { // a note in the source would be read as its passages' text
		return
	}
	text := w.textEditor.Text()
	if !it.still(text) {
		w.setStatus(T("That line has changed since: nothing written"))
		w.openChanged()
		return
	}
	e := it.keepEdit()
	w.applyTextEdit(e, e.Start+len([]rune(e.Text)))
	w.setStatus(T("Kept as a revision note: %s", firstLine(it.Text)))
	w.openChanged()
}

// dismissFinding puts a finding out of sight: a line beside the window's
// document or in its notes block, as the setting says (dismissed_place.go;
// the script's for its source's findings too), so it stays dismissed when
// the file is opened again (in the notes, one undo step). The dismissed
// lines no finding says any more are let go then.
func (w *MainWindow) dismissFinding(it openItem) {
	if it.Kind != openCheck || w.textEditor == nil {
		return
	}
	gone := w.allDismissed()
	now := map[string]bool{it.dismissKey(): true}
	for k := range gone {
		if sourceDecision(k) { // the Source pane's (screenplay_pages.go): no finding's
			now[k] = true
		}
	}
	if w.sourceRef().Origin != sourceNone && w.srcEditor() == nil { // the source's not read now: none let go
		maps.Copy(now, gone)
	}
	for _, ed := range []*editor.ScriptEditor{w.textEditor, w.srcEditor()} {
		if ed == nil {
			continue
		}
		md := w.markdown || ed != w.textEditor
		all := proseItemsOf
		if !md {
			all = func(t string) []openItem { return checkItemsOf(t, w.sceneStarts()) }
		}
		for _, f := range all(ed.Text()) {
			if k := f.dismissKey(); gone[k] {
				now[k] = true
			}
		}
	}
	keys := make([]string, 0, len(now))
	for k := range now {
		keys = append(keys, k)
	}
	switch err := w.storeDismissed(keys); {
	case err != nil:
		w.setStatus(T("Could not keep the dismissal beside the document: %s", err.Error()))
	case w.dismissInDocument():
		w.setStatus(T("Dismissed (kept in the notes at the end, where deleting its line brings it back): %s", firstLine(it.Text)))
	default:
		w.setStatus(T("Dismissed (kept beside the document, where deleting its line brings it back): %s", firstLine(it.Text)))
	}
	if w.notes != nil {
		w.notes.close()
	}
	w.openChanged()
}

// srcEditor is the source's editor, when the source is open as a
// document (nil: it is not).
func (w *MainWindow) srcEditor() *editor.ScriptEditor {
	if w.srcDoc != nil {
		return w.srcDoc.ed
	}
	return nil
}

// dismissCurrent dismisses the item at the cursor: a finding out of sight
// (nothing written), a note, a to-do or a revision note taken out of the
// text (one undo step: Undo brings it back).
func (w *MainWindow) dismissCurrent() {
	it, ok := w.currentItem(T("Dismiss"))
	if !ok {
		return
	}
	if it.Kind == openCheck {
		w.dismissFinding(it)
		return
	}
	if w.inSource(T("Dismiss of a note")) {
		return
	}
	if !it.noteLike() { // a cut has Restore, a beat New Scene: the Notes pane's bin takes them out
		w.setStatus(T("Dismiss takes out a [[note]], a to-do or a revision note; a cut or a beat goes with the Notes pane's bin"))
		return
	}
	e := it.removal(w.textEditor.Text())
	w.applyTextEdit(e, -1)
	w.setStatus(T("%s taken out (Undo brings it back)", it.Kind.String()))
	w.openChanged()
}

// doneEdit is the edit that marks a to-do done ([[done: …]]) or, done,
// to do again ([[todo: …]]).
func (it openItem) doneEdit(markdown bool) textEdit {
	n := it
	if it.Done {
		n.Prefix = "todo: "
		if strings.ToUpper(it.Prefix) == it.Prefix {
			n.Prefix = "TODO: "
		}
	} else {
		n.Prefix = "done: "
	}
	return textEdit{it.Start, it.End, n.written(n.Text, markdown)}
}

// markDone marks the to-do at the cursor done, or a done one to do again.
func (w *MainWindow) markDone() {
	if w.inSource(T("Done")) {
		return
	}
	it, ok := w.currentItem(T("Done"))
	if !ok {
		return
	}
	if it.Kind != openTodo {
		w.setStatus(T("Done is for a to-do: [[todo: …]]"))
		return
	}
	e := it.doneEdit(w.markdown)
	w.applyTextEdit(e, keptCursor(w.textEditor.CursorOffset(), e, w.textEditor.Text()))
	if it.Done {
		w.setStatus(T("To do again: %s", firstLine(it.Text)))
	} else {
		w.setStatus(T("Done: %s (Remove Done To-dos takes the done ones out)", firstLine(it.Text)))
	}
	w.openChanged()
}

// restoreCurrent restores the cut (any boneyard) at the cursor.
func (w *MainWindow) restoreCurrent() {
	if w.inSource(T("Restore")) {
		return
	}
	it, ok := w.currentItem(T("Restore"))
	if !ok {
		return
	}
	if !it.restorable() {
		w.setStatus(T("Restore is for a cut, or any /* … */ boneyard"))
		return
	}
	e, ok := it.restore(w.textEditor.Text(), w.markdown)
	if !ok {
		w.setStatus(T("Scene %s's text is not as Omit Scene kept it: Restore Scene cannot bring it back", it.Omitted))
		return
	}
	w.applyTextEdit(e, -1)
	w.setStatus(T("Restored: %s", firstLine(itemWords(it))))
	w.openChanged()
}

// sceneOfBeat grows the beat at the cursor into a scene: New Scene there.
func (w *MainWindow) sceneOfBeat() {
	if w.inSource(T("New Scene")) {
		return
	}
	it, ok := w.currentItem(T("New Scene"))
	if !ok {
		return
	}
	if it.Kind != openBeat {
		w.setStatus(T("New Scene from a beat: the cursor on a synopsis no scene grew from"))
		return
	}
	w.goToOffset(it.Start)
	w.showNewScene()
}

// editCurrent opens the item at the cursor in the Notes pane, its text
// to type in.
func (w *MainWindow) editCurrent() {
	if w.inSource(T("Edit")) {
		return
	}
	it, ok := w.currentItem(T("Edit"))
	if !ok {
		return
	}
	if it.Kind == openCheck {
		w.setStatus(T("A finding is the checks', not the script's: Keep makes it a revision note to edit"))
		return
	}
	if it.Kind == openImport {
		w.setStatus(T("An import note is taken or kept: Take, Keep, or the Import Notes pane"))
		return
	}
	w.showNotes()
	p := w.notesPane()
	p.read()
	for i, a := range p.all {
		if a.Start == it.Start && a.Kind == it.Kind {
			p.pick(i, false)
			w.fyneWindow.Canvas().Focus(p.entry)
			return
		}
	}
}

// applyTextEdits makes edits (not overlapping) in the script as one undo
// step, the last first so that each one's place holds; the cursor kept.
func (w *MainWindow) applyTextEdits(edits []textEdit) {
	slices.SortFunc(edits, func(a, b textEdit) int { return b.Start - a.Start })
	cur := w.textEditor.CursorOffset()
	text := w.textEditor.Text()
	var made []textEdit
	limit := len([]rune(text)) + 1
	for _, e := range edits {
		if e.End > limit { // overlaps the one after it: left
			continue
		}
		made = append(made, e)
		limit = e.Start
	}
	for _, e := range made {
		cur = keptCursor(cur, e, text)
	}
	w.textEditor.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			for _, e := range made {
				b.Replace(e.Start, e.End, e.Text)
			}
			b.SetCursor(max(0, min(cur, b.Len())), false)
		})
	})
}

// confirmCount asks before an action on n items, the count in the
// question; yes runs it.
func (w *MainWindow) confirmCount(title, question string, yes func()) {
	showConfirmDialog(title, question, func(ok bool) {
		if ok {
			yes()
		}
	}, w.fyneWindow)
}

// removeDoneTodos takes every done to-do out of the script, one undo step.
func (w *MainWindow) removeDoneTodos() {
	if w.textEditor == nil || w.scriptAway(T("Remove Done To-dos")) {
		return
	}
	var done []openItem
	for _, it := range w.openItems() {
		if it.Kind == openTodo && it.Done {
			done = append(done, it)
		}
	}
	if len(done) == 0 {
		w.setStatus(T("No done to-dos: Done marks one ([[done: …]])"))
		return
	}
	w.confirmCount(T("Remove Done To-dos"), T("Take the %s out of the script? (One undo step brings them back.)", TN(len(done), "%d done to-do", "%d done to-dos")), func() {
		text := w.textEditor.Text()
		var edits []textEdit
		for _, it := range done {
			if it.still(text) {
				edits = append(edits, it.removal(text))
			}
		}
		w.applyTextEdits(edits)
		w.setStatus(T("%s taken out (Undo brings them back)", TN(len(edits), "%d done to-do", "%d done to-dos")))
		w.openChanged()
	})
}

// sceneCuts are the cuts in the scene (or section) the cursor is in: the
// boneyards that read as script under its heading.
func sceneCuts(items []openItem, text string, cur int, starts []string, markdown bool) []openItem {
	if markdown {
		return nil
	}
	ctx := -1
	line := strings.Count(string([]rune(text)[:min(cur, len([]rune(text)))]), "\n")
	for _, o := range outlineOf(text, starts) {
		if o.Line > line {
			break
		}
		ctx = o.Line
	}
	var out []openItem
	for _, it := range items {
		if it.Kind == openCut && it.CtxLine == ctx {
			out = append(out, it)
		}
	}
	return out
}

// restoreSceneCuts restores every cut in the cursor's scene, one undo step.
func (w *MainWindow) restoreSceneCuts() {
	if w.textEditor == nil || w.scriptAway(T("Restore Cuts in This Scene")) {
		return
	}
	text := w.textEditor.Text()
	cuts := sceneCuts(w.openItems(), text, w.textEditor.CursorOffset(), w.sceneStarts(), w.markdown)
	if len(cuts) == 0 {
		w.setStatus(T("No cuts in this scene: a cut is a /* boneyard */ that reads as script"))
		return
	}
	where := cuts[0].Ctx
	if where == "" {
		where = T("before the first scene")
	}
	w.confirmCount(T("Restore Cuts"), T("Restore the %s in %s? (One undo step takes them out again.)", TN(len(cuts), "%d cut", "%d cuts"), where), func() {
		text := w.textEditor.Text()
		var edits []textEdit
		for _, it := range cuts {
			if !it.still(text) {
				continue
			}
			if e, ok := it.restore(text, w.markdown); ok {
				edits = append(edits, e)
			}
		}
		w.applyTextEdits(edits)
		w.setStatus(T("%s restored (Undo takes them out again)", TN(len(edits), "%d cut", "%d cuts")))
		w.openChanged()
	})
}

// revisionReadout is the Step group's readout: where the cursor is among
// the items shown ("Check 3 of 12"), else how many there are.
func (w *MainWindow) revisionReadout() string {
	ed, _ := w.revEditor()
	if ed == nil {
		return T("Open Items")
	}
	items := w.shownOpenItems()
	if len(items) == 0 {
		return T("None Open")
	}
	if i := w.currentAt(items, ed.CursorOffset()); i >= 0 {
		return T("%s %d/%d", items[i].Kind, i+1, len(items)) // short: the ribbon fits with three-digit counts
	}
	return TN(len(items), "%d Item", "%d Items")
}

// revisionNamed is the readout's tooltip: what the item at the cursor says.
func (w *MainWindow) revisionNamed() string {
	ed, _ := w.revEditor()
	if ed == nil {
		return T("Open items")
	}
	items := w.shownOpenItems()
	if i := w.currentAt(items, ed.CursorOffset()); i >= 0 {
		if items[i].Kind == openImport {
			return T("Open Items: %s, %s (the Import Notes pane lists them by group)", items[i].Kind.String(), firstLine(itemWords(items[i])))
		}
		if items[i].Kind == openDiff && w.diffs != nil {
			return T("Open Items: %s %d of %d, %s, from %s (Take Theirs or Keep Mine; the readout compares them)", items[i].Kind.String(), i+1, len(items), firstLine(itemWords(items[i])), w.diffs.label)
		}
		return T("Open Items: %s, %s (the Notes pane lists them all)", items[i].Kind.String(), firstLine(itemWords(items[i])))
	}
	return T("Open Items: %s of the kinds shown (the Notes pane lists them)", TN(len(items), "%d item", "%d items"))
}

// showOpenList is the readout's list: the Notes pane, the Import Notes
// pane for an import note.
func (w *MainWindow) showOpenList() {
	if ed, src := w.revEditor(); ed != nil && !src {
		items := w.shownOpenItems()
		if i := w.currentAt(items, ed.CursorOffset()); i >= 0 && items[i].Kind == openImport {
			w.showImportNotes()
			return
		}
		if i := w.currentAt(items, ed.CursorOffset()); i >= 0 && items[i].Kind == openDiff && w.compareDiffs() {
			return
		}
	}
	w.showNotes()
}

// revisionCommands are the Revision tab's.
func revisionCommands() []*command {
	script := func(e cmdEnv) bool { return !e.away || e.rev.src }
	cmds := []*command{
		{id: "revision.next", label: "Next Open Item", ribbonLabel: "Next", ex: "next-item", icon: theme.NavigateNextIcon,
			tip:  "The next to-do, cut, note, beat, revision note, finding or import note of the kinds shown, from the cursor (round at the end)",
			keys: []fyne.Shortcut{plainKey(fyne.KeyF8, 0)}, when: script, run: func(w *MainWindow) { w.stepOpen(1) }},
		{id: "revision.previous", label: "Previous Open Item", ribbonLabel: "Previous", ex: "previous-item", icon: theme.NavigateBackIcon,
			tip:  "The open item before the cursor's, of the kinds shown",
			keys: []fyne.Shortcut{plainKey(fyne.KeyF8, fyne.KeyModifierShift)}, when: script, run: func(w *MainWindow) { w.stepOpen(-1) }},
		{id: "revision.where", label: "Open Items", ex: "open-items", icon: theme.ListIcon,
			tip: "Where the cursor is among the open items: the Notes pane lists them", ribbonLabelFor: (*MainWindow).revisionReadout,
			nameFor: (*MainWindow).revisionNamed, run: (*MainWindow).showOpenList},
		{id: "revision.keep", label: "Keep as Revision Note", ribbonLabel: "Keep", ex: "keep-finding", icon: theme.DocumentSaveIcon,
			tip:     "The finding at the cursor written into the text as a revision note ([[revision: …]] at its line's end; in Markdown <!-- revision: … --> under its paragraph): saved with it, picked up later; an import note's reading kept as read, its note taken out",
			nameFor: (*MainWindow).keepNamed, ribbonLabelFor: (*MainWindow).keepLabel,
			when: script, enabled: func(e cmdEnv) bool { return e.rev.keepable || e.rev.diff }, run: (*MainWindow).keepCurrent},
		// the import note at the cursor's (revision_doubts.go): Keep above keeps its reading
		{id: "revision.take", label: "Take Alternative", ribbonLabel: "Take", ex: "take-alternative", icon: theme.SearchReplaceIcon,
			tip:     "The import note at the cursor: one of its alternatives in place of the reading, its note taken out (or on every line like it, previewed); Keep keeps the reading. A difference from a version: its text taken in place of the script's (Take Theirs)",
			nameFor: (*MainWindow).takeNamed, direct: (*MainWindow).onDiff, run: (*MainWindow).takeTheirs,
			when: func(e cmdEnv) bool { return !e.away && (!e.markdown || e.rev.diffs) }, enabled: func(e cmdEnv) bool { return e.rev.doubt || e.rev.diff }, submenu: (*MainWindow).takeMenu},
		// the difference at the cursor's (revision_diffs.go): Take and Keep above do them on the ribbon
		{id: "revision.takeTheirs", label: "Take Theirs", ex: "take-theirs", icon: theme.SearchReplaceIcon,
			tip:  "The difference at the cursor: the version's text in its place (a join or a split, all its pieces), what the script carries that the version has not kept; one undo step",
			when: func(e cmdEnv) bool { return !e.away && e.rev.diffs }, enabled: func(e cmdEnv) bool { return e.rev.diff }, run: (*MainWindow).takeTheirs},
		{id: "revision.keepMine", label: "Keep Mine", ex: "keep-mine", icon: theme.DocumentSaveIcon,
			tip:  "The difference at the cursor set aside: the script stays as it is, Next no longer stops there (Undo brings it back)",
			when: func(e cmdEnv) bool { return !e.away && e.rev.diffs }, enabled: func(e cmdEnv) bool { return e.rev.diff }, run: (*MainWindow).keepMine},
		{id: "revision.show.diffs", label: "Differences From…", ex: "differences-from",
			tip:            "Step through the places the script differs from a version too: a version picked (a Markdown document's documents' too), form-only changes or not; or stop",
			ribbonLabelFor: func(*MainWindow) string { return T("Since") }, // narrow: Show the changes since a version
			when:           func(e cmdEnv) bool { return !e.rev.src },
			checked:        (*MainWindow).diffsShown, run: (*MainWindow).showDiffsFrom},
		{id: "revision.keepReading", label: "Keep Reading", ex: "keep-reading", icon: theme.DocumentSaveIcon,
			tip:  "The import note at the cursor: its reading kept as it is, the note taken out (Undo brings it back)",
			when: func(e cmdEnv) bool { return !e.away && !e.markdown }, enabled: func(e cmdEnv) bool { return e.rev.doubt }, run: (*MainWindow).keepReading},
		{id: "revision.show.import", label: "Show Import Notes", ex: "show-import-notes",
			tip:            "Step through import notes too: the readings in doubt that a PDF import or a check of the script noted (the Import Notes pane lists them by group)",
			ribbonLabelFor: func(*MainWindow) string { return TC("note", "Import") },
			when:           func(e cmdEnv) bool { return !e.markdown && !e.rev.src },
			checked:        (*MainWindow).importsShown, run: (*MainWindow).toggleImports},
		{id: "revision.dismiss", label: "Dismiss Item", ribbonLabel: "Dismiss", ex: "dismiss-item", icon: theme.VisibilityOffIcon,
			tip:  "A finding out of sight, a line beside the document or in its notes, as Dismissed in Doc says (opening the file again keeps it so; deleting the line brings it back); a note, to-do or revision note taken out of the script (Undo brings it back)",
			when: script, enabled: func(e cmdEnv) bool { return e.rev.dismissable }, run: (*MainWindow).dismissCurrent},
		{id: "revision.done", label: "Mark To-do Done", ribbonLabel: "Done", ex: "todo-done", icon: theme.ConfirmIcon,
			tip:  "The to-do at the cursor written as done, [[done: …]] (again: to do again)",
			when: script, enabled: func(e cmdEnv) bool { return e.rev.todo }, run: (*MainWindow).markDone},
		{id: "revision.restore", label: "Restore Cut", ribbonLabel: "Restore", ex: "restore-cut", icon: theme.ContentUndoIcon,
			tip:  "The boneyard at the cursor back in the script: its /* */ taken away (an omitted scene with its number)",
			when: script, enabled: func(e cmdEnv) bool { return e.rev.restorable }, run: (*MainWindow).restoreCurrent},
		{id: "revision.newScene", label: "New Scene from Beat", ribbonLabel: "New Scene", ex: "beat-scene", icon: theme.ContentAddIcon,
			tip:  "The beat at the cursor grown into a scene: New Scene's form, the beat its synopsis",
			when: func(e cmdEnv) bool { return !e.away && !e.markdown }, enabled: func(e cmdEnv) bool { return e.rev.beat }, run: (*MainWindow).sceneOfBeat},
		{id: "revision.edit", label: "Edit Item", ribbonLabel: "Edit", ex: "edit-item", icon: theme.DocumentCreateIcon,
			tip:  "The note, to-do or cut at the cursor in the Notes pane, its text to type in",
			when: script, enabled: func(e cmdEnv) bool { return e.rev.notes }, run: (*MainWindow).editCurrent},
		{id: "revision.removeDone", label: "Remove Done To-dos…", ribbonLabel: "Remove Done", ex: "remove-done", icon: theme.DeleteIcon,
			tip:  "Every done to-do taken out of the script, one undo step",
			when: script, enabled: func(e cmdEnv) bool { return e.rev.doneTodos > 0 }, run: (*MainWindow).removeDoneTodos},
		{id: "revision.restoreScene", label: "Restore Cuts in This Scene…", ribbonLabel: "Restore in Scene", ex: "restore-scene-cuts", icon: theme.ContentUndoIcon,
			tip:  "Every cut in the cursor's scene back in the script, one undo step",
			when: func(e cmdEnv) bool { return !e.away && !e.markdown }, enabled: func(e cmdEnv) bool { return e.rev.sceneCuts > 0 }, run: (*MainWindow).restoreSceneCuts},
	}
	cmds = append(cmds, &command{id: "revision.notesMeantPrinted", label: "Find Notes Meant Printed", ribbonLabel: "Meant Printed?", ex: "notes-meant-printed",
		icon: theme.SearchIcon,
		tip:  "Notes that read as a sound or music cue ([[SFX: a door slams]]), which no output prints: each noted where it is, to print it (Take) or leave it a note (Keep)",
		when: func(e cmdEnv) bool { return !e.away && !e.markdown }, run: (*MainWindow).findNotesMeantPrinted})
	cmds = append(cmds, dismissedPlaceCommand())
	for k := range noteFilters {
		name, what := noteFilterNames[k], noteFilterLabels[k]
		cmds = append(cmds, &command{id: "revision.show." + strings.ToLower(strings.ReplaceAll(name, " ", "")), label: T("Show %s", what),
			ribbonLabel: name, ex: "show-" + strings.ToLower(strings.ReplaceAll(what, " ", "-")),
			tip:     T("Step through %s too: the Notes pane's filter, the same", strings.ToLower(what)),
			checked: func(w *MainWindow) bool { return !w.openHide[noteFilters[k][0]] },
			run:     func(w *MainWindow) { w.toggleOpenKind(k) }})
	}
	return cmds
}

// noteFilterLabels are the filters' commands' words: Show To-dos …
var noteFilterLabels = [len(noteFilters)]string{TL("To-dos"), TL("Cuts"), TL("Notes"), TL("Beats"), TL("Revision Notes"), TL("Findings")}

// revisionTab is the Revision tab: stepping through what is open, the
// kinds shown, the current item's actions, those on many, and where the
// beats land.
func revisionTab() ribbonTab {
	return ribbonTab{title: "Revision", groups: []ribbonGroup{
		// all three large: the readout, its kind over its count ("Import" /
		// "125/240"), stays narrow with four-digit counts
		{title: "Step", homes: []home{big("revision.next"), big("revision.previous"), {id: "revision.where", large: true, split: true}}},
		{title: "Show", homes: []home{at("revision.show.todo"), at("revision.show.cut"), at("revision.show.note"),
			at("revision.show.beats"), at("revision.show.revision"), at("revision.show.checks"), at("revision.show.import"), at("revision.show.diffs")}},
		// Keep keeps a finding or an import note's reading, Take takes an
		// alternative; the narrow ones in a column of their own
		{title: "Item", homes: []home{{id: "revision.keep", large: true, split: true}, at("revision.take"), at("revision.done"), at("revision.edit"),
			at("revision.dismiss"), at("revision.restore"), at("revision.newScene")},
			more: []home{at("revision.keepReading"), at("revision.takeTheirs"), at("revision.keepMine")}},
		// the Import Notes pane takes a group of them at once (doubts_pane.go);
		// where dismissed findings are kept is a setting, behind the launcher
		{title: "All at Once", homes: []home{at("revision.removeDone"), at("revision.restoreScene"), at("edit.importNotes")},
			more: []home{at("revision.notesMeantPrinted"), at("revision.dismissInDoc")}},
		// a statistic with its call to action (beat_place.go)
		{title: "Beats", when: func(e cmdEnv) bool { return !e.markdown }, homes: []home{big("revision.beats"), at("revision.nextOff"), at("revision.previousOff"), {id: "write.insertStructure", short: "Insert Beats"}},
			// its settings, behind its launcher
			more: []home{at("set.everySectionBeat")}},
	}}
}
