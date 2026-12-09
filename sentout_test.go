// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/lexington/versions"
)

// Regression tests for the two bugs the production map found
// (2026-12-03): letters written into a script in plain writing, and
// Withdraw deleting a version that may have gone out.

// addSceneBefore writes a scene before the heading holding at, as the
// writer does, and lets typing pause with the cursor at the top.
func addSceneBefore(t *testing.T, w *MainWindow, at, scene string) {
	t.Helper()
	text := w.textEditor.Text()
	i := strings.Index(text, at)
	if i < 0 {
		t.Fatalf("no %q", at)
	}
	r := len([]rune(text[:i]))
	w.textEditor.Edit(func(b *buffer.Buffer) { b.Replace(r, r, scene) })
	w.textEditor.SetCursorOffset(0)
	w.numberNewScenes()
}

// A lock alone (nothing issued) writes no letter into a new scene: the
// PDF derives it, and the issue writes it. Once issued, the Flexible
// style writes none either (the next version sent out does); Rigid, as
// Final Draft, does.
func TestNoLettersInPlainWriting(t *testing.T) {
	w, _ := scriptWindow(t, revScript)
	w.lockSceneNumbers()
	addSceneBefore(t, w, "EXT. GARDEN", "INT. SHED - DAY\n\nTools.\n\n")
	if got := w.textEditor.Text(); strings.Contains(got, "#1A#") || !strings.Contains(got, "INT. SHED - DAY\n") {
		t.Fatalf("lettered before any issue:\n%s", got)
	}
	issueNow(t, w, "White", time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	if got := w.textEditor.Text(); !strings.Contains(got, "INT. SHED - DAY #1A#") {
		t.Fatalf("White did not letter the bare scene:\n%s", got)
	}
	ds := draftsOf(t, w)
	data, err := w.extrasHome().ReadExtra(ds[len(ds)-1].Text)
	if err != nil || !strings.Contains(string(data), "INT. SHED - DAY #1A#") {
		t.Fatalf("the issued text has no 1A (%v):\n%s", err, data)
	}

	w.settings.SetString(revisionStylePref, styleFlexible)
	t.Cleanup(func() { w.settings.SetString(revisionStylePref, styleRigid) })
	addSceneBefore(t, w, "INT. HOUSE - NIGHT", "INT. BARN - DAY\n\nHay.\n\n")
	if got := w.textEditor.Text(); strings.Contains(got, "INT. BARN - DAY #") {
		t.Fatalf("lettered in the Flexible style:\n%s", got)
	}
	if w.newSceneDraftLocked() {
		t.Error("New Scene writes the lock's number in the Flexible style")
	}
	w.settings.SetString(revisionStylePref, styleRigid)
	w.textEditor.Edit(func(b *buffer.Buffer) { b.Insert("") })
	w.textEditor.SetCursorOffset(0)
	w.numberNewScenes()
	if got := w.textEditor.Text(); !strings.Contains(got, "INT. BARN - DAY #2A#") {
		t.Fatalf("issued, Rigid, not lettered:\n%s", got)
	}
	if !w.newSceneDraftLocked() {
		t.Error("New Scene does not write the lock's number once issued")
	}
}

// newSceneDraftLocked tells whether New Scene writes the lock's number.
func (w *MainWindow) newSceneDraftLocked() bool {
	d, _ := w.newSceneDraft()
	return d.locked
}

// An issue from another session may have gone out: Withdraw keeps it,
// marked withdrawn, its text and colour; the script's text stays; the
// next issue is Pink, and the changes since White are marked Pink.
func TestWithdrawSentOutKeepsIt(t *testing.T) {
	holdUI(t)
	w, p := scriptWindow(t, revScript)
	issueNow(t, w, "White", time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	replaceText(t, w, "Mud everywhere.", "Mud everywhere, and a dog.")
	issueNow(t, w, "Blue", time.Date(2026, 11, 20, 0, 0, 0, 0, time.Local))
	if err := w.saveToFile(p); err != nil {
		t.Fatal(err)
	}
	w2 := againWindow(t, w)
	if err := w2.LoadFile(p); err != nil {
		t.Fatal(err)
	}
	issued := w2.textEditor.Text()
	w2.withdrawLastIssue()
	if !dialogShows(w2, "may already have gone out") || !dialogShows(w2, "Mark Blue Withdrawn") || !dialogShows(w2, "the next issue is Pink") {
		t.Fatal("no dialog saying Blue is kept, marked withdrawn")
	}
	wd, err := w2.planWithdrawal()
	if err != nil {
		t.Fatal(err)
	}
	w2.withdrawNow(wd) // the same as Mark Withdrawn: never taken out
	waitFor(t, "Blue marked", func() bool {
		return !strings.Contains(w2.statusText(), "Withdraw") && strings.Contains(w2.statusText(), "marked withdrawn")
	})
	if got := w2.textEditor.Text(); got != issued {
		t.Fatalf("the text changed:\n%s\nwant\n%s", got, issued)
	}
	w3 := againWindow(t, w2) // the store as on disk
	if err := w3.LoadFile(p); err != nil {
		t.Fatal(err)
	}
	ds := draftsOf(t, w3)
	if len(ds) != 2 || ds[1].Name != "Blue" || ds[1].Withdrawn == "" || ds[0].Withdrawn != "" {
		t.Fatalf("store %+v", ds)
	}
	if _, err := w3.extrasHome().ReadExtra(ds[1].Text); err != nil {
		t.Fatalf("Blue's text is gone: %v", err)
	}
	c, err := w3.revisionChainNow()
	if err != nil {
		t.Fatal(err)
	}
	if got := c.nextSet(time.Now()).Name; got != "Pink" {
		t.Errorf("next set %s, want Pink (Blue's colour kept)", got)
	}
	if got := marked(w3)["Mud everywhere, and a dog."]; got != "Pink" {
		t.Errorf("Blue's change marked %q, want Pink", got)
	}
	if !w3.scriptIssued() {
		t.Error("White no longer issued")
	}
	// Withdraw again: White, the only one left, may have gone out too
	wd, err = w3.planWithdrawal()
	if err != nil || wd.d.Name != "White" || wd.rec != nil {
		t.Fatalf("second withdrawal %+v, %v", wd, err)
	}
	w3.withdrawNow(wd)
	c, _ = w3.revisionChainNow()
	if got := c.nextSet(time.Now()).Name; got != "Pink" || len(c.issues) != 0 {
		t.Errorf("all withdrawn: next %s (%d issues), want Pink", got, len(c.issues))
	}
	if len(issueNames(t, w3)) != 2 {
		t.Error("an issue left the store")
	}
}

// White alone, withdrawn after an export in this session: kept, and the
// next issue is Blue, never White again.
func TestWithdrawWhiteAfterExport(t *testing.T) {
	w, _ := scriptWindow(t, revScript)
	issueNow(t, w, "White", time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	noteOutput() // exported, printed…
	wd, err := w.planWithdrawal()
	if err != nil {
		t.Fatal(err)
	}
	if wd.rec != nil || wd.next != "Blue" {
		t.Fatalf("plan rec %v next %q: want kept, next Blue", wd.rec, wd.next)
	}
	text := w.textEditor.Text()
	w.withdrawNow(wd)
	if w.textEditor.Text() != text {
		t.Error("the text changed")
	}
	ds := draftsOf(t, w)
	if len(ds) != 1 || ds[0].Withdrawn == "" {
		t.Fatalf("store %+v", ds)
	}
	c, _ := w.revisionChainNow()
	if got := c.nextSet(time.Now()).Name; got != "Blue" {
		t.Errorf("next %s, want Blue", got)
	}
}

// Issued in this session with nothing output since: Withdraw still takes
// it out, and its colour is free again.
func TestWithdrawNeverOut(t *testing.T) {
	w, _ := scriptWindow(t, revScript)
	issueNow(t, w, "White", time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	replaceText(t, w, "Mud everywhere.", "Mud everywhere, and a dog.")
	issueNow(t, w, "Blue", time.Date(2026, 11, 20, 0, 0, 0, 0, time.Local))
	wd, err := w.planWithdrawal()
	if err != nil || wd.rec == nil || wd.next != "Blue" {
		t.Fatalf("plan %+v, %v: want taken out, next Blue", wd, err)
	}
	w.withdrawNow(wd)
	if got := issueNames(t, w); len(got) != 1 || got[0] != "White" {
		t.Fatalf("store %v", got)
	}
	c, _ := w.revisionChainNow()
	if got := c.nextSet(time.Now()).Name; got != "Blue" {
		t.Errorf("next %s, want Blue", got)
	}
}

// Undo of an issue after an export takes its text back, but the issue
// stays, marked withdrawn; Redo takes the mark off.
func TestUndoIssueAfterExport(t *testing.T) {
	w, _ := scriptWindow(t, revScript)
	before := w.textEditor.Text()
	issueNow(t, w, "White", time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	noteOutput()
	w.undo()
	if w.textEditor.Text() != before {
		t.Fatalf("Undo did not take the text back:\n%s", w.textEditor.Text())
	}
	ds := draftsOf(t, w)
	if len(ds) != 1 || ds[0].Withdrawn == "" {
		t.Fatalf("store after Undo %+v", ds)
	}
	if !strings.Contains(w.statusText(), "may have gone out") {
		t.Errorf("status %q", w.statusText())
	}
	w.redo()
	ds = draftsOf(t, w)
	if len(ds) != 1 || ds[0].Withdrawn != "" {
		t.Fatalf("store after Redo %+v", ds)
	}
}

// lockIssued locks the scene numbers and writes the revision line an
// issue writes: the numbering a version that went out locked, without a
// drafts store (a shared script's peers have none of their own).
func lockIssued(t *testing.T, w *MainWindow) {
	t.Helper()
	w.lockSceneNumbers()
	text := w.textEditor.Text()
	inside, _ := productionBlock(text)
	start, end, block := withProductionBlock(text, withBlockLine(inside, revisionLineKey, "White, 2026-11-01"))
	w.textEditor.Edit(func(b *buffer.Buffer) { b.Replace(start, end, block) })
	if !w.lettersNewScenes(w.textEditor.Text()) {
		t.Fatal("not lettering once issued")
	}
}

// An issue marked withdrawn is never deleted, whichever way in: Undo of
// its issue step, even with nothing output since, keeps the entry and
// its text.
func TestUndoNeverDeletesWithdrawn(t *testing.T) {
	w, _ := scriptWindow(t, revScript)
	issueNow(t, w, "White", time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	ds := draftsOf(t, w)
	files, err := versions.MarkWithdrawn(w.extrasHome(), ds[0].ID, "2026-12-03") // marked behind the step's back
	if err != nil {
		t.Fatal(err)
	}
	if err := w.extrasHome().dir.write(files); err != nil {
		t.Fatal(err)
	}
	w.undo()
	ds = draftsOf(t, w)
	if len(ds) != 1 || ds[0].Withdrawn == "" {
		t.Fatalf("store after Undo %+v", ds)
	}
	if _, err := w.extrasHome().ReadExtra(ds[0].Text); err != nil {
		t.Fatalf("White's text is gone: %v", err)
	}
}

// Sharing counts as going out, also once the sharing stopped.
func TestSharingCountsAsOutput(t *testing.T) {
	n := outputsMade.Load()
	a, _, _ := sharedPair(t, lockScript)
	if outputsMade.Load() == n {
		t.Error("sharing is not noted as an output")
	}
	_ = a
}
