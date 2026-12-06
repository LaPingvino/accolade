// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

const diffVersion = `INT. HARBOUR - NIGHT

Lidia waits by the door.

A gull cries.

ANNA
Where is the boat?

The rope is cut. The bell rings.
`

const diffNow = `INT. HARBOUR - NIGHT

Lydia waits by the door.

ANNA
where is the boat?

The rope is cut.

The bell rings.

Bram runs in.
`

// diffStops steps from the top through every stop, saying what each is.
func diffStops(t *testing.T, w *MainWindow) (kinds []openKind, said []string, at []int) {
	t.Helper()
	w.textEditor.SetCursorOffset(0)
	n := len(w.shownOpenItems())
	for range n {
		w.stepOpen(1)
		items := w.shownOpenItems()
		i := currentOpen(items, w.textEditor.CursorOffset())
		if i < 0 {
			t.Fatal("Next stopped on no item")
		}
		kinds = append(kinds, items[i].Kind)
		said = append(said, w.statusText())
		at = append(at, w.textEditor.CursorOffset())
	}
	return
}

// Next and Previous (F8) stop at each place the script differs from the
// version, form-only changes when asked for; the readout says Change
// over the count, the status bar and the readout's name the phrase.
func TestRevisionDiffsStep(t *testing.T) {
	w, _ := scriptWindow(t, diffNow)
	w.startDiffs("v1", "", "First Draft", diffVersion, false, nil)
	if !strings.Contains(w.statusText(), "differences from First Draft") {
		t.Errorf("status %q", w.statusText())
	}
	kinds, said, at := diffStops(t, w)
	want := []string{ // the split is the same words: form only
		"Change 1 of 3: “Lidia” → “Lydia”",
		"Change 2 of 3: Cut: 3 words",
		"Change 3 of 3: New: 3 words",
	}
	for i, k := range kinds {
		if k != openDiff {
			t.Errorf("stop %d a %v", i, k)
		}
	}
	if strings.Join(said, "\n") != strings.Join(want, "\n") {
		t.Errorf("said:\n%s\nwant:\n%s", strings.Join(said, "\n"), strings.Join(want, "\n"))
	}
	rs := []rune(diffNow)
	if got := string(rs[at[0] : at[0]+5]); got != "Lydia" {
		t.Errorf("the first stop before %q", got)
	}
	w.textEditor.SetCursorOffset(at[0])
	if got := w.revisionReadout(); got != "Change 1/3" {
		t.Errorf("readout %q", got)
	}
	if got := w.revisionNamed(); !strings.Contains(got, "“Lidia” → “Lydia”") || !strings.Contains(got, "First Draft") {
		t.Errorf("readout's name %q", got)
	}
	if e := w.cmdEnv(); !e.rev.diff || !e.rev.diffs || e.rev.dismissable || e.rev.notes {
		t.Errorf("on a difference: %+v", e.rev)
	}
	if w.keepLabel() != "Keep Mine" || w.takeNamed() != "Take Theirs" {
		t.Errorf("Keep %q, Take %q", w.keepLabel(), w.takeNamed())
	}
	// form only: "where" for "Where", a paragraph split, stop only when asked for
	w.setDiffForm(true)
	want = []string{
		"Change 1 of 6: “Lidia” → “Lydia”",
		"Change 2 of 6: Cut: 3 words",
		"Change 3 of 6: Case only",
		"Change 4 of 6: Was one paragraph with the next",
		"Change 5 of 6: Was one paragraph with the previous",
		"Change 6 of 6: New: 3 words",
	}
	if _, said, _ = diffStops(t, w); strings.Join(said, "\n") != strings.Join(want, "\n") {
		t.Errorf("with form:\n%s", strings.Join(said, "\n"))
	}
	w.setDiffForm(false)
	// Show > Changes off: passed over
	w.openHide[openDiff] = true
	if kinds, _, _ = diffStops(t, w); len(kinds) != 0 {
		t.Errorf("hidden, still stopped at %v", kinds)
	}
	w.openHide[openDiff] = false
	w.stopDiffs()
	if len(w.shownOpenItems()) != 0 {
		t.Error("stopped, still stops")
	}
}

// Take Theirs puts the version's text there, a join undone and an
// element the script has alone taken out, each one undo step; Keep Mine
// changes no text, sets the difference aside, and Undo brings it back.
func TestRevisionDiffsTakeKeep(t *testing.T) {
	w, _ := scriptWindow(t, diffNow)
	w.startDiffs("v1", "", "First Draft", diffVersion, true, nil) // form too: the split
	_, _, at := diffStops(t, w)
	take := func(at int, want func(string) bool, what string) {
		t.Helper()
		before := w.textEditor.Text()
		w.textEditor.SetCursorOffset(at)
		w.takeTheirs()
		after := w.textEditor.Text()
		if !want(after) {
			t.Fatalf("%s: took\n%s", what, after)
		}
		w.textEditor.Undo()
		if got := w.textEditor.Text(); got != before {
			t.Fatalf("%s: one undo gave\n%s", what, got)
		}
	}
	take(at[0], func(s string) bool { return strings.Contains(s, "Lidia waits") && !strings.Contains(s, "Lydia") }, "a word")
	take(at[1], func(s string) bool { return strings.Contains(s, "door.\n\nA gull cries.\n\nANNA") }, "the version's alone")
	take(at[2], func(s string) bool { return strings.Contains(s, "ANNA\nWhere is") }, "case")
	take(at[3], func(s string) bool { return strings.Contains(s, "The rope is cut. The bell rings.\n\nBram") }, "a split, joined again")
	take(at[4], func(s string) bool { return strings.Contains(s, "The rope is cut. The bell rings.\n\nBram") }, "its other piece")
	take(at[5], func(s string) bool { return !strings.Contains(s, "Bram") && strings.HasSuffix(s, "The bell rings.\n") }, "the script's alone")
	// Keep Mine
	w.textEditor.SetCursorOffset(at[0])
	text := w.textEditor.Text()
	n := len(w.shownOpenItems())
	w.keepMine()
	if w.textEditor.Text() != text || len(w.shownOpenItems()) != n-1 {
		t.Fatalf("Keep Mine: %d stops of %d, text changed: %v", len(w.shownOpenItems()), n, w.textEditor.Text() != text)
	}
	if !strings.HasPrefix(w.statusText(), "Kept yours: “Lidia” → “Lydia”") {
		t.Errorf("status %q", w.statusText())
	}
	w.textEditor.Undo()
	if w.textEditor.Text() != text || len(w.shownOpenItems()) != n {
		t.Fatalf("Undo of Keep Mine: %d stops of %d", len(w.shownOpenItems()), n)
	}
	w.textEditor.Redo()
	if len(w.shownOpenItems()) != n-1 {
		t.Fatal("Redo of Keep Mine")
	}
	// Keep on the ribbon is Keep Mine there
	w.textEditor.Undo()
	w.textEditor.SetCursorOffset(at[0])
	w.keepCurrent()
	if len(w.shownOpenItems()) != n-1 {
		t.Error("Keep on a difference kept nothing")
	}
}

// Take Theirs keeps what the script carries that the version has not:
// a note and a source link stay when the version has none.
func TestRevisionDiffsTakeCarries(t *testing.T) {
	now := "INT. HARBOUR - NIGHT\n\nLydia waits. [[from: p. 3]]\n"
	w, _ := scriptWindow(t, now)
	w.startDiffs("v1", "", "First Draft", "INT. HARBOUR - NIGHT\n\nLidia waits.\n", false, nil)
	w.textEditor.SetCursorOffset(strings.Index(now, "Lydia"))
	w.takeTheirs()
	if got := w.textEditor.Text(); got != "INT. HARBOUR - NIGHT\n\nLidia waits. [[from: p. 3]]\n" {
		t.Errorf("took:\n%s", got)
	}
}

// bigDiffScript is a script of n scenes (five paragraphs each) and a
// version of it differing in every scene.
func bigDiffScript(n int) (version, now string) {
	var v, s strings.Builder
	for i := range n {
		fmt.Fprintf(&v, "INT. ROOM %d - NIGHT\n\nAnna waits by door %d.\n\nANNA\nWhere is boat %d?\n\nThe rope is cut.\n\n", i, i, i)
		fmt.Fprintf(&s, "INT. ROOM %d - NIGHT\n\nAnna waits by the door %d.\n\nANNA\nWhere is boat %d?\n\nThe rope is cut.\n\n", i, i, i)
	}
	return v.String(), s.String()
}

// On a large script (2,000+ paragraphs) typing compares nothing: the
// stops move with the edit, and the comparison waits for the pause; it
// and Take Theirs stay quick.
func TestRevisionDiffsLarge(t *testing.T) {
	version, now := bigDiffScript(520)
	w, _ := scriptWindow(t, now)
	start := time.Now()
	w.startDiffs("v1", "", "First Draft", version, false, nil)
	t.Logf("compared in %v", time.Since(start))
	items := w.shownOpenItems()
	var diffs []openItem
	for _, it := range items {
		if it.Kind == openDiff {
			diffs = append(diffs, it)
		}
	}
	if len(diffs) != 520 {
		t.Fatalf("%d differences", len(diffs))
	}
	before := diffComparisons.Load()
	w.textEditor.SetCursorOffset(0)
	heldDebounce(func() {
		typeText(w, "Hello. ")
		for range 3 {
			w.ribbonRefresh()
			w.shownOpenItems()
		}
		if n := diffComparisons.Load() - before; n != 0 {
			t.Errorf("%d comparisons while typing", n)
		}
		moved := w.diffItems(w.textEditor.Text())
		if moved[5].Start != diffs[5].Start+7 {
			t.Errorf("a stop at %d, moved to %d while typing", diffs[5].Start, moved[5].Start)
		}
	})
	if n := diffComparisons.Load() - before; n != 1 {
		t.Errorf("%d comparisons after typing", n)
	}
	var on openItem
	for _, it := range w.diffItems(w.textEditor.Text()) {
		if strings.Contains(it.Raw, "the door 300.") {
			on = it
		}
	}
	w.textEditor.SetCursorOffset(on.Start)
	was := len(w.diffItems(w.textEditor.Text()))
	w.diffsNow()
	heldDebounce(func() { // what waits for a pause in typing, after it, as the app does
		start = time.Now()
		w.takeTheirs()
		t.Logf("took in %v", time.Since(start))
	})
	if !strings.Contains(w.textEditor.Text(), "Anna waits by door 300.") {
		t.Error("Take Theirs on the large script")
	}
	if n := len(w.diffItems(w.textEditor.Text())); n != was-1 {
		t.Errorf("%d differences after Take", n)
	}
}

// Compare's Step Through in the Script steps through the differences
// from the version compared, on the Revision tab, from the first.
func TestCompareStepThrough(t *testing.T) {
	w := draftsShotWindow(t, fyne.NewSize(1100, 700))
	w.showVersions()
	test.Tap(w.versions.compare)
	cv := w.compare
	id, ok := cv.stepVersion()
	if !ok {
		t.Fatal("no version to step through")
	}
	if e := w.cmdEnv(); !cmd("compare.stepThrough").applies(e) || !e.compareVersion {
		t.Error("Step Through not on")
	}
	cv.stepThrough()
	if w.diffs == nil || w.diffs.id != id {
		t.Fatalf("stepping %+v", w.diffs)
	}
	if !w.scriptInMain() {
		t.Error("the script not in front")
	}
	items := w.shownOpenItems()
	i := currentOpen(items, w.textEditor.CursorOffset())
	if i < 0 || items[i].Kind != openDiff {
		t.Fatalf("the cursor not on a difference: %q", w.statusText())
	}
	if !strings.HasPrefix(w.statusText(), "Change ") {
		t.Errorf("status %q", w.statusText())
	}
}

// roundOf steps by dir from the top through one full round, giving each
// stop's kind and phrase; it fails if Next stops twice at one before
// going round.
func roundOf(t *testing.T, w *MainWindow, dir int) []string {
	t.Helper()
	w.stepped = nil
	w.textEditor.SetCursorOffset(len([]rune(w.textEditor.Text()))) // on none: the first step is the first (or last) stop
	n := len(w.shownOpenItems())
	var seen []string
	for range n {
		w.stepOpen(dir)
		items := w.shownOpenItems()
		i := w.currentAt(items, w.textEditor.CursorOffset())
		if i < 0 {
			t.Fatal("stopped on no item")
		}
		seen = append(seen, fmt.Sprintf("%v@%d %s", items[i].Kind, items[i].Start, items[i].Text))
		if got := w.revisionReadout(); !strings.HasSuffix(got, fmt.Sprintf(" %d/%d", i+1, n)) {
			t.Errorf("readout %q at stop %d of %d", got, i+1, n)
		}
	}
	for a := range seen {
		for b := range a {
			if seen[a] == seen[b] {
				t.Fatalf("stopped twice at %s: %q", seen[a], seen)
			}
		}
	}
	return seen
}

// Paragraphs only the version has, at the very top, where the script's
// first paragraph changed too: both stops are at the text's start, and
// Next and Previous go through each once, in order; Take Theirs takes the
// one stepped to.
func TestRevisionDiffsSameOffsetTop(t *testing.T) {
	now := "INT. HARBOR - NIGHT\n\nLydia waits.\n"
	version := "FADE IN:\n\nA quiet sea.\n\nINT. HARBOUR - NIGHT\n\nLidia waits.\n"
	w, _ := scriptWindow(t, now)
	w.startDiffs("v1", "", "First Draft", version, false, nil)
	fwd := roundOf(t, w, 1)
	if len(fwd) != 3 || !strings.HasPrefix(fwd[0], fmt.Sprintf("%v@0 ", openDiff)) || !strings.HasPrefix(fwd[1], fmt.Sprintf("%v@0 ", openDiff)) || !strings.Contains(fwd[2], "Lydia") {
		t.Fatalf("forward: %q", fwd)
	}
	back := roundOf(t, w, -1)
	for i := range back {
		if back[i] != fwd[len(fwd)-1-i] {
			t.Fatalf("back %q, forward %q", back, fwd)
		}
	}
	// Take Theirs on the second stop at 0: the heading, not the paragraphs before it
	w.stepped = nil
	w.textEditor.SetCursorOffset(len([]rune(now)))
	w.stepOpen(1)
	w.stepOpen(1)
	items := w.shownOpenItems()
	want := items[w.currentAt(items, w.textEditor.CursorOffset())].Text
	w.takeTheirs()
	got := w.textEditor.Text()
	if strings.Contains(want, "Cut") || strings.Contains(want, "paragraph") {
		if !strings.Contains(got, "A quiet sea.") || !strings.Contains(got, "HARBOR") {
			t.Errorf("took %q:\n%s", want, got)
		}
	} else if strings.Contains(got, "A quiet sea.") || !strings.Contains(got, "HARBOUR") {
		t.Errorf("took %q:\n%s", want, got)
	}
}

// Stops of several kinds at one place in the middle (a to-do at the
// start of a paragraph that differs): Next and Previous each take them
// once, in their order.
func TestRevisionDiffsSameOffsetMiddle(t *testing.T) {
	now := "INT. HARBOUR - NIGHT\n\n[[todo: call Bram]] Lydia waits.\n\nThe rope.\n"
	version := "INT. HARBOUR - NIGHT\n\nLidia waits.\n\nThe rope.\n"
	w, _ := scriptWindow(t, now)
	w.startDiffs("v1", "", "First Draft", version, false, nil)
	at := strings.Index(now, "[[todo")
	fwd := roundOf(t, w, 1)
	same := 0
	for _, s := range fwd {
		if strings.Contains(s, fmt.Sprintf("@%d ", at)) {
			same++
		}
	}
	if same < 2 {
		t.Fatalf("not two stops at %d: %q", at, fwd)
	}
	back := roundOf(t, w, -1)
	for i := range back {
		if back[i] != fwd[len(fwd)-1-i] {
			t.Fatalf("back %q, forward %q", back, fwd)
		}
	}
}
