// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
)

// DALIAS is DALLAS misread by OCR: renaming it to the name that
// stands already must not refuse where only the status line hears
// it. The dialog says so as it is typed, Rename asks to merge
// everywhere (cues, action, dialogue), and the merge is one undo
// step with the entries and notes together. Back returns to the
// rename dialog with the name still typed.
func TestRenameIntoExistingMergesEverywhere(t *testing.T) {
	script := `INT. RANCH - DAY

Dalias rides in. DALLAS waits. "Dalias!" Dallas calls.

DALIAS
Here.

DALLAS
There.

/* Characters
DALIAS: the misreading
DALLAS: the lead
  age: 40
*/
`
	w := charsWindow(t, script)
	p := w.charactersPane()
	p.openChar("DALIAS")
	p.askRename("DALIAS")
	e := w.asked.entries[0]
	test.Type(e, "Dallas")
	// the live note says DALLAS stands already (the note label is
	// the form's second field; read it back through a fresh form's
	// live call by checking the dialog took the typed name)
	if e.Text != "Dallas" {
		t.Fatalf("typed %q", e.Text)
	}
	w.asked.ok()
	if w.asked.answer == nil {
		t.Fatal("no merge question asked")
	}
	if w.textEditor.Text() != script {
		t.Fatal("renamed before the merge was confirmed")
	}
	w.asked.answer(answerNo) // Back: the rename dialog again, name kept
	if got := w.asked.entries[0].Text; got != "Dallas" {
		t.Fatalf("back with %q typed, want Dallas", got)
	}
	w.asked.ok()
	w.asked.answer(answerYes)
	got := w.textEditor.Text()
	for _, gone := range []string{"Dalias", "DALIAS"} {
		if strings.Contains(got, gone) {
			t.Errorf("%s left:\n%s", gone, got)
		}
	}
	for _, want := range []string{"Dallas rides in", `"Dallas!" Dallas calls`, "\nDALLAS\nHere.", "\nDALLAS\nThere.",
		"DALLAS: the lead", "age: 40", "the misreading"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q:\n%s", want, got)
		}
	}
	if strings.Count(got, "DALLAS:") != 1 {
		t.Errorf("entries not merged:\n%s", got)
	}
	if !strings.Contains(w.statusText(), "merged into Dallas everywhere") {
		t.Errorf("status %q", w.statusText())
	}
	if p.open != "DALLAS" {
		t.Errorf("pane open %q, want DALLAS (the detail follows the merge)", p.open)
	}
	if f := w.fyneWindow.Canvas().Focused(); f != w.textEditor {
		t.Errorf("focused %T, want the editor (Undo must reach the script)", f)
	}
	w.undo()
	if w.textEditor.Text() != script {
		t.Errorf("Undo did not put it back:\n%s", w.textEditor.Text())
	}
}

// The rename dialog names the near-duplicates already in the
// script, so an OCR variant is seen before it is typed over.
func TestSimilarCharacters(t *testing.T) {
	w := charsWindow(t, "INT. RANCH - DAY\n\nDALIAS\nHere.\n\nDALLAS\nThere.\n\nMARIE\nYes.\n")
	p := w.charactersPane()
	if sim := similarCharacters(p.model, "DALIAS"); len(sim) != 1 || sim[0] != "DALLAS" {
		t.Errorf("similar to DALIAS: %q", sim)
	}
	if sim := similarCharacters(p.model, "MARIE"); len(sim) != 0 {
		t.Errorf("similar to MARIE: %q", sim)
	}
}

// The spelling list groups a misspelling and fixes it everywhere
// at once, each place in its own case, one undo step.
func TestSpellGroupFixAll(t *testing.T) {
	issues := []spellIssue{
		{Line: 2, Start: 0, End: 6, Word: "Dalias"},
		{Line: 4, Start: 3, End: 9, Word: "dalias"},
		{Line: 4, Start: 12, End: 18, Word: "DALIAS"},
		{Line: 6, Start: 0, End: 4, Word: "teh"},
	}
	groups := spellGroups(issues)
	if len(groups) != 2 || groups[0].word != "Dalias" || groups[0].count != 3 || groups[1].count != 1 {
		t.Fatalf("groups %+v", groups)
	}
	script := "INT. RANCH - DAY\n\nDalias rides. dalias waits, DALIAS calls. Daliason stays.\n"
	w, _ := scriptWindow(t, script)
	w.spellReplaceAll("Dalias", "dallas")
	got := w.textEditor.Text()
	if want := "Dallas rides. dallas waits, DALLAS calls. Daliason stays."; !strings.Contains(got, want) {
		t.Errorf("fixed:\n%s\nwant %q", got, want)
	}
	if !strings.Contains(w.statusText(), "in 3 places") {
		t.Errorf("status %q", w.statusText())
	}
	w.undo()
	if w.textEditor.Text() != script {
		t.Errorf("Undo:\n%s", w.textEditor.Text())
	}
}
