// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"

	"github.com/LaPingvino/lexington/production"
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
	breakdownNowFound() (*production.Breakdown, *production.Text, []production.Placed)
	// saveBreakdown writes the breakdown, shared, and shows it again
	saveBreakdown()
	goToLine(line int)
}

// tagSelectionIn tags the words selected (every selection there is;
// or at the cursor) as an element of category, given the short name
// short for the lists and reports ("": as it is, the words if new).
func tagSelectionIn(f breakdownFront, category, short string) {
	e0 := f.scriptEditor()
	if f.isMarkdown() || e0 == nil {
		return
	}
	bf, bt, _ := f.breakdownNowFound()
	tagged, renamedAny := 0, false
	var lastShown, lastCategory, lastScene string
	for _, sp := range textSpans(e0.Buffer().Spans()) { // a caret alone: its word
		start, end := sp.Start(), sp.End()
		i, j := bt.WordRange(start, end)
		if i == j {
			continue
		}
		if bt.SceneOf[i] < 0 {
			continue
		}
		if l1, _ := bt.LineCol(bt.Words[i].Start); func() bool { l2, _ := bt.LineCol(bt.Words[j-1].Start); return l1 != l2 }() {
			continue // tag words on one line
		}
		e, added := bf.TagWords(bt, i, j, category)
		renamed := strings.TrimSpace(short) != "" && bf.SetShort(e.ID, short)
		if el, ok := bf.Element(e.ID); ok {
			e = el
		}
		f.doc().lastTagCategory = e.Category
		lastShown, lastCategory = e.Shown(), e.Category
		lastScene = bt.Scenes[bt.SceneOf[i]].Label
		if added {
			tagged++
		}
		renamedAny = renamedAny || renamed
	}
	switch {
	case tagged == 1:
		f.saveBreakdown()
		f.setStatus(T("Tagged %q as %s in scene %s", lastShown, lastCategory, lastScene))
	case tagged > 1:
		f.saveBreakdown()
		f.setStatus(T("Tagged %s as %s", TN(tagged, "%d selection", "%d selections"), lastCategory))
	case renamedAny:
		f.saveBreakdown()
		f.setStatus(T("Renamed to %q", lastShown))
	default:
		// nothing tagged: say why, for the primary selection
		start, end := e0.Buffer().Selection()
		i, j := bt.WordRange(start, end)
		switch {
		case i == j && bt.InNote(start, end):
			f.setStatus(T("Tags go on the script's words, not a note's or a source link's"))
		case i == j:
			f.setStatus(T("Select the words to tag (or put the cursor in a word)"))
		case bt.SceneOf[i] < 0:
			f.setStatus(T("Tags go in a scene: these words are before the first"))
		default:
			if l1, _ := bt.LineCol(bt.Words[i].Start); func() bool { l2, _ := bt.LineCol(bt.Words[j-1].Start); return l1 != l2 }() {
				f.setStatus(T("Tag words on one line"))
			} else {
				f.setStatus(T("%q is tagged as %s here already", lastShown, lastCategory))
			}
		}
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
	n := 0
	for _, sp := range e.Buffer().Spans() {
		n += bf.Untag(bt, sp.Start(), sp.End())
	}
	if n > 0 {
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
	for _, c := range bf.AllCategories() {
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
	prog := bf.Progress(bt)
	if prog.Next < 0 {
		f.setStatus(T("Every scene is broken down"))
		return
	}
	s := bt.Scenes[prog.Next]
	f.goToLine(s.Line)
	f.setStatus(T("Scene %s: %d%% broken down, %s to go", s.Label, prog.Percent(), TN(prog.Total-prog.Done, "%d scene", "%d scenes")))
}

// markSceneDoneIn marks scene sc done (or, if it is, not done).
func markSceneDoneIn(f breakdownFront, sc int) {
	bf, bt, _ := f.breakdownNowFound()
	if sc < 0 || sc >= len(bt.Scenes) {
		return
	}
	s := bt.Scenes[sc]
	done := !bf.IsDone(s)
	bf.SetDone(s, done)
	f.saveBreakdown()
	if done {
		f.setStatus(T("Scene %s broken down", s.Label))
	} else {
		f.setStatus(T("Scene %s not done", s.Label))
	}
}
