// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"maps"
	"slices"
	"strings"

	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/scriptdiff"
)

// The Revision tab's items and what is done with one, for the window and
// the terminal alike (revision_tab.go has the window's tab): the items of
// a text with its checks' findings, the kinds shown, the item at the
// cursor, and each action on it as one undo step. The window finds the
// item in the document in front (the script or its source); the terminal
// in the script.

// itemsOfText are text's open items with its checks' findings among them
// (in their places), the findings in gone (dismissed) left out.
func (w *docFile) itemsOfText(text string, markdown bool, gone map[string]bool) []openItem {
	starts := w.sceneStarts()
	items := openItemsOf(text, starts, markdown, w.everySectionBeat)
	found := proseItemsOf
	if !markdown {
		found = func(text string) []openItem { return checkItemsOf(text, starts) }
	}
	all := found(text)
	if len(all) == 0 {
		return items
	}
	var kept []openItem
	for _, f := range all {
		if !gone[f.dismissKey()] {
			kept = append(kept, f)
		}
	}
	return mergeFindings(items, kept)
}

// scriptItems are the script's items as Next steps through them: its
// open items and findings, its import notes, the differences from a
// version (compared at once if the last comparison is not of text).
func (w *docFile) scriptItems(text string) []openItem {
	items := w.itemsOfText(text, w.markdown, w.allDismissedOf(text))
	if !w.markdown {
		items = withImports(items, importItems(text))
	}
	if d := w.diffs; d != nil {
		if !d.fresh(text) && !d.running {
			d.take(text, d.gen, compareForSteps(text, d.theirs, d.old, w.diffHeading(), w.markdown, d.form))
		}
		items = withImports(items, w.diffItems(text))
	}
	return items
}

// shownOf are items of the kinds shown (the filters); the dismissed
// findings' paragraph is the Notes pane's.
func (w *docFile) shownOf(items []openItem) []openItem {
	var out []openItem
	for _, it := range items {
		if !w.openHide[it.Kind] && !(it.Kind == openUnsorted && strings.HasPrefix(it.Text, dismissedHead)) {
			out = append(out, it)
		}
	}
	return out
}

// currentIn is the item at cur among items in ed: the one Next went to
// last while the cursor is where it put it, else currentOpen's.
func (w *docFile) currentIn(ed *editor.ScriptEditor, items []openItem, cur int) int {
	if s := w.stepped; s != nil && s.cur == cur && s.ed == ed {
		for i, it := range items {
			if sameItem(it, s.it) {
				return i
			}
		}
	}
	return currentOpen(items, cur)
}

// stepFrom is the item Next (dir 1) or Previous (-1) goes to from the
// cursor's (i, -1 none) at cur, and whether it went round an end.
func stepFrom(items []openItem, i, cur, dir int) (k int, round bool) {
	switch {
	case i >= 0: // from it by its place in the list: one at the same place is not skipped
		k = i + dir
		round = k < 0 || k >= len(items)
		return (k + len(items)) % len(items), round
	case dir > 0:
		for j, it := range items {
			if it.Start > cur {
				return j, false
			}
		}
		return 0, true
	}
	for j := len(items) - 1; j >= 0; j-- {
		if items[j].Start < cur {
			return j, false
		}
	}
	return len(items) - 1, true
}

// toggleOpenKindOf shows or hides filter k's kinds.
func (w *docFile) toggleOpenKindOf(k int) {
	h := !w.openHide[noteFilters[k][0]]
	for _, kind := range noteFilters[k] {
		w.openHide[kind] = h
	}
}

// applyTextEditIn makes edit te in e as one undo step, the cursor put at
// cursor (-1: the edit's start).
func applyTextEditIn(e *editor.ScriptEditor, te textEdit, cursor int) {
	if cursor < 0 {
		cursor = te.Start
	}
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			b.Replace(te.Start, te.End, te.Text)
			b.SetCursor(min(cursor, b.Len()), false)
		})
	})
}

// applyTextEditsIn makes edits (not overlapping) in e as one undo step,
// the last first so that each one's place holds; the cursor kept.
func applyTextEditsIn(e *editor.ScriptEditor, edits []textEdit) {
	slices.SortFunc(edits, func(a, b textEdit) int { return b.Start - a.Start })
	cur := e.CursorOffset()
	text := e.Text()
	var made []textEdit
	limit := len([]rune(text)) + 1
	for _, te := range edits {
		if te.End > limit { // overlaps the one after it: left
			continue
		}
		made = append(made, te)
		limit = te.Start
	}
	for _, te := range made {
		cur = keptCursor(cur, te, text)
	}
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			for _, te := range made {
				b.Replace(te.Start, te.End, te.Text)
			}
			b.SetCursor(max(0, min(cur, b.Len())), false)
		})
	})
}

// markDoneIn marks the to-do it done, or a done one to do again.
func markDoneIn(s session, it openItem) {
	if it.Kind != openTodo {
		s.setStatus(T("Done is for a to-do: [[todo: …]]"))
		return
	}
	e := s.scriptEditor()
	te := it.doneEdit(s.isMarkdown())
	applyTextEditIn(e, te, keptCursor(e.CursorOffset(), te, e.Text()))
	if it.Done {
		s.setStatus(T("To do again: %s", firstLine(it.Text)))
	} else {
		s.setStatus(T("Done: %s (Remove Done To-dos takes the done ones out)", firstLine(it.Text)))
	}
}

// restoreItemIn restores the cut (any boneyard) it.
func restoreItemIn(s session, it openItem) {
	if !it.restorable() {
		s.setStatus(T("Restore is for a cut, or any /* … */ boneyard"))
		return
	}
	e := s.scriptEditor()
	te, ok := it.restore(e.Text(), s.isMarkdown())
	if !ok {
		s.setStatus(T("Scene %s's text is not as Omit Scene kept it: Restore Scene cannot bring it back", it.Omitted))
		return
	}
	applyTextEditIn(e, te, -1)
	s.setStatus(T("Restored: %s", firstLine(itemWords(it))))
}

// dismissNoteIn takes the note, to-do or revision note it out of the
// script (Dismiss on one).
func dismissNoteIn(s session, it openItem) {
	if !it.noteLike() { // a cut has Restore, a beat New Scene: the Notes pane's bin takes them out
		s.setStatus(T("Dismiss takes out a [[note]], a to-do or a revision note; a cut or a beat goes with the Notes pane's bin"))
		return
	}
	e := s.scriptEditor()
	applyTextEditIn(e, it.removal(e.Text()), -1)
	s.setStatus(T("%s taken out (Undo brings it back)", it.Kind.String()))
}

// keepFindingIn writes the finding it into the script as a revision note
// at the end of its line: kept with the script, listed as a revision
// note.
func keepFindingIn(s session, it openItem) {
	if it.Kind != openCheck {
		s.setStatus(T("Keep is for a check's finding: a note is in the script already"))
		return
	}
	if !it.keepable() {
		s.setStatus(T("This one is fixed in the text, not kept: a note on its line would change it"))
		return
	}
	e := s.scriptEditor()
	if !it.still(e.Text()) {
		s.setStatus(T("That line has changed since: nothing written"))
		return
	}
	te := it.keepEdit()
	applyTextEditIn(e, te, te.Start+len([]rune(te.Text)))
	s.setStatus(T("Kept as a revision note: %s", firstLine(it.Text)))
}

// dismissedKeys are the dismissals to keep with finding it dismissed:
// it, the Source pane's decisions, and the dismissed ones a text in
// texts still finds (the others let go); with the source not read now
// (sourceUnread) none is let go.
func (w *docFile) dismissedKeys(it openItem, gone map[string]bool, texts []string, markdown []bool, sourceUnread bool) []string {
	now := map[string]bool{it.dismissKey(): true}
	for k := range gone {
		if sourceDecision(k) { // the Source pane's (screenplay_pages.go): no finding's
			now[k] = true
		}
	}
	if sourceUnread {
		maps.Copy(now, gone)
	}
	for i, text := range texts {
		all := proseItemsOf
		if !markdown[i] {
			all = func(t string) []openItem { return checkItemsOf(t, w.sceneStarts()) }
		}
		for _, f := range all(text) {
			if k := f.dismissKey(); gone[k] {
				now[k] = true
			}
		}
	}
	return slices.Collect(maps.Keys(now))
}

// dismissedSaid says where a dismissal went (or that it could not be
// kept).
func (w *docFile) dismissedSaid(it openItem, err error) string {
	switch {
	case err != nil:
		return T("Could not keep the dismissal beside the document: %s", err.Error())
	case w.dismissInDocument():
		return T("Dismissed (kept in the notes at the end, where deleting its line brings it back): %s", firstLine(it.Text))
	}
	return T("Dismissed (kept beside the document, where deleting its line brings it back): %s", firstLine(it.Text))
}

// confirmIn asks a yes or no in s's front end; yes runs on Yes.
func confirmIn(s session, title, question string, yes func()) {
	askerOf(s).askYesNo(title, question, T("Yes"), T("No"), false, func(a answer) {
		if a == answerYes {
			yes()
		}
	})
}

// removeDoneIn takes every done to-do among all out of the script, one
// undo step, asked first; then runs after (may be nil).
func removeDoneIn(s session, all []openItem, after func()) {
	var done []openItem
	for _, it := range all {
		if it.Kind == openTodo && it.Done {
			done = append(done, it)
		}
	}
	if len(done) == 0 {
		s.setStatus(T("No done to-dos: Done marks one ([[done: …]])"))
		return
	}
	confirmIn(s, T("Remove Done To-dos"), T("Take the %s out of the script? (One undo step brings them back.)", TN(len(done), "%d done to-do", "%d done to-dos")), func() {
		e := s.scriptEditor()
		text := e.Text()
		var edits []textEdit
		for _, it := range done {
			if it.still(text) {
				edits = append(edits, it.removal(text))
			}
		}
		applyTextEditsIn(e, edits)
		s.setStatus(T("%s taken out (Undo brings them back)", TN(len(edits), "%d done to-do", "%d done to-dos")))
		if after != nil {
			after()
		}
	})
}

// restoreSceneCutsIn restores every cut in the cursor's scene, one undo
// step, asked first; then runs after (may be nil).
func restoreSceneCutsIn(s session, all []openItem, after func()) {
	e := s.scriptEditor()
	cuts := sceneCuts(all, e.Text(), e.CursorOffset(), s.sceneStarts(), s.isMarkdown())
	if len(cuts) == 0 {
		s.setStatus(T("No cuts in this scene: a cut is a /* boneyard */ that reads as script"))
		return
	}
	where := cuts[0].Ctx
	if where == "" {
		where = T("before the first scene")
	}
	confirmIn(s, T("Restore Cuts"), T("Restore the %s in %s? (One undo step takes them out again.)", TN(len(cuts), "%d cut", "%d cuts"), where), func() {
		text := e.Text()
		var edits []textEdit
		for _, it := range cuts {
			if !it.still(text) {
				continue
			}
			if te, ok := it.restore(text, s.isMarkdown()); ok {
				edits = append(edits, te)
			}
		}
		applyTextEditsIn(e, edits)
		s.setStatus(T("%s restored (Undo takes them out again)", TN(len(edits), "%d cut", "%d cuts")))
		if after != nil {
			after()
		}
	})
}

// editItemIn asks the note, to-do or cut it's text again and writes it
// in its place (the terminal's Edit Item; the window's is the Notes
// pane's editor).
func editItemIn(s session, it openItem) {
	switch it.Kind {
	case openCheck:
		s.setStatus(T("A finding is the checks', not the script's: Keep makes it a revision note to edit"))
		return
	case openImport:
		s.setStatus(T("An import note is taken or kept: Take, Keep, or the Import Notes pane"))
		return
	case openDiff:
		s.setStatus(T("A difference is taken or kept: Take Theirs or Keep Mine"))
		return
	}
	askerOf(s).askText(cmd("revision.edit").labelIn(s.cmdEnv()), it.Kind.String(), onOneLine(it.Text), nil, func(typed string) {
		e := s.scriptEditor()
		text := e.Text()
		if !it.still(text) {
			s.setStatus(T("That note has changed in the script since: picked again, nothing written"))
			return
		}
		te := textEdit{it.Start, it.End, it.written(fromOneLine(typed), s.isMarkdown())}
		applyTextEditIn(e, te, it.Start)
		s.setStatus(T("%s written (Undo takes it back)", it.Kind.String()))
	})
}

// takeTheirsIn puts the version's text in the place of the difference it
// (a join or a split: all its pieces), through Merge into Now's
// machinery: the script with the version's text there merged in, what
// the version does not carry kept (links, notes, a locked number), the
// extras following; one undo step.
func takeTheirsIn(s session, it openItem) {
	w, e := s.doc(), s.scriptEditor()
	d := w.diffs
	text := e.Text()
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
		s.setStatus(T("Nothing to take here: what %s has differently, the script keeps (its notes, links or scene number)", d.label))
		return
	}
	after, lineMap, pos := inWindow(text, ws, we, subAfter, subMap, subPos)
	applyMergedIn(s, text, after, lineMap, pos, T("Took from %s: %s (Undo takes it back)", d.label, it.Text))
}

// keepMineIn sets the difference it aside (a join or a split: all its
// pieces): Next no longer stops there; one undo step, which brings it
// back.
func keepMineIn(s session, it openItem) {
	d := s.doc().diffs
	var keys []string
	for _, y := range d.diffGroup(it.Diff) {
		keys = append(keys, d.keys[y])
	}
	d.keep(keys, true)
	s.scriptEditor().MarkStep(&diffKept{d: d, keys: keys})
	s.setStatus(T("Kept yours: %s (Undo brings the difference back)", it.Text))
}

// noteDoubtsIn writes doubts found in the script and not noted in it
// yet as import notes, one undo step, and shows the import notes: how
// many it wrote.
func noteDoubtsIn(s session, ds []lex.Doubt) int {
	e := s.scriptEditor()
	old := e.Text()
	var put []lex.Doubt
	for _, d := range ds {
		if d.At <= len(old) && !strings.HasPrefix(old[d.At:], " [[import "+d.Kind) {
			put = append(put, d)
		}
	}
	if len(put) == 0 {
		return 0
	}
	replaceTextIn(e, old, fountain.NoteDoubts(old, put))
	s.doc().openHide[openImport] = false
	return len(put)
}

// notesMeantPrintedIn notes each note that reads as a sound or music cue
// (fountain.NotesMeantPrinted) as an import note, to print it or leave
// it a note; how many it noted.
func notesMeantPrintedIn(s session) int {
	n := noteDoubtsIn(s, fountain.NotesMeantPrinted(s.scriptEditor().Text()))
	if n == 0 {
		s.setStatus(T("No note reads as a sound or music cue: nothing that may be meant printed"))
		return 0
	}
	s.setStatus(T("%s noted: Take prints one, Keep leaves it a note (Undo takes the notes out)", TN(n, "%d note that may be meant printed", "%d notes that may be meant printed")))
	return n
}
