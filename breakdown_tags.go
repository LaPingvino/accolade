// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"
)

// Tagging the breakdown, for the window and the terminal alike
// (docs/TUI.md): the selection (or the word at the cursor) tagged as a
// category, untagged, the next scene to break down, a scene marked done.
// The window's Tag Selection… is its picker; the terminal's a list of
// the categories, the last used first.

// breakdownFront is a session that keeps a breakdown.
type breakdownFront interface {
	session
	// breakdownNowFound is the breakdown found in the text as it is now
	breakdownNowFound() (*breakdownFile, *bdText, []placed)
	// saveBreakdown writes the breakdown, shared, and shows it again
	saveBreakdown()
	goToLine(line int)
}

// tagSelectionIn tags the words selected (or at the cursor) as an
// element of category, given the short name short for the lists and
// reports ("": as it is, the words if new).
func tagSelectionIn(f breakdownFront, category, short string) {
	e0 := f.scriptEditor()
	if f.isMarkdown() || e0 == nil {
		return
	}
	bf, bt, _ := f.breakdownNowFound()
	start, end := e0.Buffer().Selection()
	i, j := bt.wordRange(start, end)
	if i == j && bt.inNote(start, end) {
		f.setStatus(T("Tags go on the script's words, not a note's or a source link's"))
		return
	}
	if i == j {
		f.setStatus(T("Select the words to tag (or put the cursor in a word)"))
		return
	}
	if bt.sceneOf[i] < 0 {
		f.setStatus(T("Tags go in a scene: these words are before the first"))
		return
	}
	if l1, _ := bt.lineCol(bt.words[i].start); func() bool { l2, _ := bt.lineCol(bt.words[j-1].start); return l1 != l2 }() {
		f.setStatus(T("Tag words on one line"))
		return
	}
	e, added := bf.tagWords(bt, i, j, category)
	renamed := strings.TrimSpace(short) != "" && bf.setShort(e.ID, short)
	if el, ok := bf.element(e.ID); ok {
		e = el
	}
	f.doc().lastTagCategory = e.Category
	if !added && !renamed {
		f.setStatus(T("%q is tagged as %s here already", e.shown(), e.Category))
		return
	}
	f.saveBreakdown()
	scene := bt.scenes[bt.sceneOf[i]].label
	if added {
		f.setStatus(T("Tagged %q as %s in scene %s", e.shown(), e.Category, scene))
	} else {
		f.setStatus(T("Renamed to %q", e.shown()))
	}
}

// untagSelectionIn takes away the tags on the words selected (or at the
// cursor).
func untagSelectionIn(f breakdownFront) {
	e := f.scriptEditor()
	if f.isMarkdown() || e == nil {
		return
	}
	bf, bt, _ := f.breakdownNowFound()
	start, end := e.Buffer().Selection()
	if n := bf.untag(bt, start, end); n > 0 {
		f.saveBreakdown()
		f.setStatus(T("Untagged %s", TN(n, "%d tag", "%d tags")))
		return
	}
	f.setStatus(T("No tag here"))
}

// tagCategoryNamesIn are the breakdown's categories.
func tagCategoryNamesIn(f breakdownFront) []string {
	if f.isMarkdown() || f.scriptEditor() == nil {
		return nil
	}
	bf, _, _ := f.breakdownNowFound()
	var out []string
	for _, c := range bf.categories() {
		out = append(out, c.Name)
	}
	return out
}

// lastFirst are names with last (the category tagged in last) first.
func lastFirst(names []string, last string) []string {
	if k := slices.Index(names, last); k > 0 {
		return append([]string{last}, slices.Delete(slices.Clone(names), k, k+1)...)
	}
	return names
}

// nextBreakdownSceneIn is Next Scene to Break Down: the cursor to the
// first scene not marked done.
func nextBreakdownSceneIn(f breakdownFront) {
	bf, bt, _ := f.breakdownNowFound()
	prog := bf.progress(bt)
	if prog.next < 0 {
		f.setStatus(T("Every scene is broken down"))
		return
	}
	s := bt.scenes[prog.next]
	f.goToLine(s.line)
	f.setStatus(T("Scene %s: %d%% broken down, %s to go", s.label, prog.percent(), TN(prog.total-prog.done, "%d scene", "%d scenes")))
}

// markSceneDoneIn marks scene sc done (or, if it is, not done).
func markSceneDoneIn(f breakdownFront, sc int) {
	bf, bt, _ := f.breakdownNowFound()
	if sc < 0 || sc >= len(bt.scenes) {
		return
	}
	s := bt.scenes[sc]
	done := !bf.isDone(s)
	bf.setDone(s, done)
	f.saveBreakdown()
	if done {
		f.setStatus(T("Scene %s broken down", s.label))
	} else {
		f.setStatus(T("Scene %s not done", s.label))
	}
}
