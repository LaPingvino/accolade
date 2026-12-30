// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/lex"
)

// Fixing spelling is a revision: with an issued script, a
// correction is recorded in the open revision set (its colour
// in the margin, its name in the status line), Undo rejects
// it and Redo accepts it again. Without an issue, no revision
// is claimed.
func TestSpellFixRecordedAsRevision(t *testing.T) {
	text := "INT. HARBOUR - DAWN\n\nMARA\nI never siad that.\n"
	w := newTestWindow(t, text)
	// no issue yet: plain fix, no revision named
	if _, ok := w.correctionRevision(); ok {
		t.Fatal("revision claimed before any issue")
	}
	// White issued with this text: the next set is Blue
	w.revisions = revisionState{
		key: w.revisionKey(),
		chain: &revisionChain{issues: []issue{{
			set:   lex.RevisionSet{Name: "White"},
			lines: bodyLines(text),
		}}},
	}
	set, ok := w.correctionRevision()
	if !ok || set.Name != "Blue" {
		t.Fatalf("correction revision = %+v ok=%v, want Blue", set, ok)
	}
	// the mark the diff makes for the corrected line is Blue,
	// in Blue's ink
	fixed := strings.Replace(text, "siad", "said", 1)
	marks, _, current := w.revisions.chain.marksOf(fixed, false, set.Date)
	found := false
	for _, m := range marks {
		if m == "Blue" {
			found = true
		}
	}
	if !found || current.Name != "Blue" {
		t.Errorf("marks %v current %q, want a Blue mark", marks, current.Name)
	}
	if revisionInk("Blue") == revisionInk("White") {
		t.Error("Blue and White share an ink")
	}
	// applying the fix: status names the set, Undo rejects,
	// Redo accepts
	is := spellIssue{Line: 3, Start: 8, End: 12, Word: "siad"}
	w.spellReplace(is, "said")
	if !strings.Contains(w.textEditor.Text(), "I never said that.") {
		t.Fatalf("fix not applied: %q", w.textEditor.Text())
	}
	if got := w.statusLabel.Text; !strings.Contains(got, "Blue revision") ||
		!strings.Contains(got, "Undo rejects") {
		t.Errorf("status %q, want the Blue revision named", got)
	}
	w.textEditor.Undo()
	if !strings.Contains(w.textEditor.Text(), "siad") {
		t.Errorf("Undo did not reject the fix: %q", w.textEditor.Text())
	}
	w.textEditor.Redo()
	if !strings.Contains(w.textEditor.Text(), "I never said that.") {
		t.Errorf("Redo did not accept the fix again: %q", w.textEditor.Text())
	}
	// Markdown has no revision sets
	w.markdown = true
	if _, ok := w.correctionRevision(); ok {
		t.Error("Markdown claimed a revision set")
	}
}
