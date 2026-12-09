// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
)

// Taking a lock back, and numbering again (docs/PRODUCTION.md §15).
//
// Lock Scene Numbers notes which headings had a number before it, on a
// line of its own in the production block:
//
//	/* Production
//	scene numbers: locked, 10A
//	numbered before the lock: 3, 7A
//	*/
//
// ("none" when no heading had one), so Unlock Scene Numbers… can offer to
// take out exactly what the lock wrote: the numbers it gave and the
// letters new scenes got while locked; the ones the writer typed stay. A
// lock made before this line existed has no record: then Remove takes
// every number out, and the dialog says so.
//
// Production > Renumber Scenes… asks how (renumber_dialog.go,
// renumber_strategy.go; Lexington's lex.Renumber does the numbering):
// which scenes, which numbers stay or only which go, A-scenes folded or
// kept, OMITTED dropped or kept (a run printed as one "12-14 OMITTED" or
// not: omitted_runs.go), with
// presets (Clean 1…n; after an issue, keep sent scenes; last used) and a
// preview of old → new made by the plan Apply writes. Clean 1…n numbers
// the scenes 1…n again, in script order: A-numbers and gaps go. An
// OMITTED scene loses its number too: OMITTED keeps a number that went
// out with the script from being given again (Wikipedia, Shooting
// script), and renumbering is what closes those gaps (StudioBinder, Scene
// numbering). Its text stays where it was, as boneyard (/* Omitted scene
// … */), as Remove leaves an OMITTED scene whose number goes. After an
// issue the dialog warns that what went out uses the old numbers, and
// offers to save a draft first. Each is one undo step, the page lock's
// scene numbers following in the same step; the breakdown and the
// schedule, kept beside the script, follow by the scenes' places
// (renumber_follow.go).

// handNumbersKey is the key of the line naming the numbers there before
// the lock.
const handNumbersKey = fountain.HandNumbersKey

// handNumbersOf are the numbers the script had before its lock; known is
// false for a lock without the line (made before it existed).
func handNumbersOf(text string) (nums map[string]bool, known bool) {
	inside, ok := productionBlock(text)
	if !ok {
		return nil, false
	}
	return fountain.HandNumbersIn(inside)
}

// handNumbersLine is the line's value for the headings' numbers now.
func handNumbersLine(heads []sceneHead) string {
	return lex.HandNumbers(renumberScenes(heads))
}

// numberPlan is what Remove or Renumber does to each heading: its new
// number ("" none), or, for an OMITTED one, drop: its number goes, and
// with it the heading; its scene stays as boneyard. Free are the
// headings Renumber gave a new number (nil for Remove).
type numberPlan = lex.RenumberPlan

// isOmitted tells whether a heading is an OMITTED one.
func isOmitted(h sceneHead) bool {
	_, omitted := lex.OmittedNumber(h.text)
	return omitted
}

// removePlan takes out every number but keep's, and the labels out of
// Lexington's scheme (I-1-A, PROLOGUE), which no lock writes.
func removePlan(heads []sceneHead, keep map[string]bool) numberPlan {
	return lex.UnlockPlan(renumberScenes(heads), keep)
}

// planEdits are the edits of a plan, in order through the text
// (fountain.PlanEdits): a heading with another number written anew; an
// OMITTED heading dropped, its "/* Omitted 12" block becoming "/*
// Omitted scene", the old heading in it without its number (no OMITTED
// heading, no number: nothing to restore it as).
// The numbers are written by nw (scene_numbers.go): in a heading's words
// or as #12#.
func planEdits(b *buffer.Buffer, lines []string, heads []sceneHead, p numberPlan, nw numberWriter) []lineEdit {
	var out []lineEdit
	for _, e := range fountain.PlanEdits(lines, fountainHeads(heads), p, nw) {
		out = append(out, bufferEdit(b, len(lines), e))
	}
	return out
}

// bufferEdit is a line edit as the buffer makes it: the lines' runes
// and their new text; lines taken out go with their line end (the last
// line's own text only).
func bufferEdit(b *buffer.Buffer, lines int, e fountain.LineEdit) lineEdit {
	if len(e.Lines) == 0 {
		end := b.LineEnd(e.To - 1)
		if e.To < lines {
			end = b.LineStart(e.To)
		}
		return lineEdit{b.LineStart(e.From), end, ""}
	}
	return lineEdit{b.LineStart(e.From), b.LineEnd(e.To - 1), strings.Join(e.Lines, "\n")}
}

// pageLockFollowing is the block's inside with the page lock's scenes
// renamed: old number → new ("" for a scene whose number went).
func pageLockFollowing(inside string, heads []sceneHead, p numberPlan) string {
	return fountain.WithPageLockRenamed(inside, lex.RenumberedScenes(renumberScenes(heads), p))
}

// applyNumberPlan makes a plan and the block's new inside one undo step,
// the cursor kept on its line; the numbers written where the script has
// them (in the headings' words or as #12#).
func (w *MainWindow) applyNumberPlan(heads []sceneHead, p numberPlan, inside string) {
	applyNumberPlan(w, heads, p, inside)
}

// applyNumberPlan is it in any session.
func applyNumberPlan(s session, heads []sceneHead, p numberPlan, inside string) {
	applyNumberPlanWith(s, heads, p, inside, s.doc().numberWriterFor(s.scriptEditor().Text()))
}

// firstIssue tells whether the script has an issue: its numbers went
// out with it. The name and date of the first, for the dialogs.
func (w *docFile) firstIssue() (bool, string) {
	chain, err := w.revisionChainNow()
	if err != nil || chain == nil || len(chain.issues) == 0 {
		return false, ""
	}
	first := chain.issues[0].set
	what := first.Name
	if what == "" {
		what = "White"
	}
	if !first.Date.IsZero() {
		what += " (" + first.Date.Format("2 Jan 2006") + ")"
	}
	return true, what
}

// unlockSceneNumbers is Production > Unlock Scene Numbers…: Keep the
// numbers, or Remove the numbers the lock gave.
func (w *MainWindow) unlockSceneNumbers() {
	if w.markdown || w.textEditor == nil {
		return
	}
	if !sceneLockOf(w.textEditor.Text()).locked {
		w.setStatus(T("The scene numbers are not locked"))
		return
	}
	w.afterBundleWrites(func() { w.unlockDialog().Show() })
}

// unlockQuestion is what Unlock asks, said: whether the script was
// issued, and how many numbers Remove takes out (gone).
func unlockQuestion(w *docFile, text string) (question string, issued bool, gone int) {
	heads := sceneHeads(text[:bodyEndByte(text)], w.sceneStarts())
	keep, known := handNumbersOf(text)
	p := removePlan(heads, keep)
	kept, omitted := []string{}, 0
	for i, h := range heads {
		switch {
		case h.num == "":
		case p.Numbers[i] != "":
			kept = append(kept, h.num)
		default:
			gone++
			if p.Drop[i] {
				omitted++
			}
		}
	}
	issued, what := w.firstIssue()

	var msg strings.Builder
	if issued {
		fmt.Fprintf(&msg, T("The script was issued: %s. Its numbers have gone out with it, on sides, schedules and printed pages, so keeping them is safest."), what)
	} else {
		msg.WriteString(T("Nothing has been issued since the lock: the numbers have not gone out yet."))
	}
	msg.WriteString(T("\n\nKeep the numbers: every number stays as it is.\nRemove the numbers: "))
	switch {
	case !known:
		fmt.Fprintf(&msg, T("every number goes (%s): this lock was made before Accolade noted which numbers were typed before it."), TN(gone, "%d number", "%d numbers"))
	case len(kept) > 0:
		fmt.Fprintf(&msg, T("the %s the lock gave go; the ones you typed before locking stay (%s)."), TN(gone, "%d number", "%d numbers"), strings.Join(kept, ", "))
	default:
		fmt.Fprintf(&msg, T("the %s the lock gave go, and the script is as it was before the lock."), TN(gone, "%d number", "%d numbers"))
	}
	if omitted > 0 {
		fmt.Fprintf(&msg, T(" %s lose their number too; their text stays as boneyard."),
			map[bool]string{true: T("The OMITTED scene"), false: T("The %d OMITTED scenes", omitted)}[omitted == 1])
	}
	msg.WriteString(T("\n\nEither way, new scenes get no number until you lock again, and Undo takes it back."))

	return msg.String(), issued, gone
}

// unlockDialog is the Unlock dialog (not shown).
func (w *MainWindow) unlockDialog() dialog.Dialog {
	question, issued, gone := unlockQuestion(&w.docFile, w.textEditor.Text())
	label := wrappedLabel(question)
	var d dialog.Dialog
	keepBtn := widget.NewButton(T("Keep the Numbers"), func() { d.Hide(); w.unlockNow(false) })
	removeBtn := widget.NewButton(T("Remove the Numbers"), func() { d.Hide(); w.unlockNow(true) })
	cancel := widget.NewButton(T("Cancel"), func() { d.Hide() })
	if issued {
		keepBtn.Importance = widget.HighImportance
	} else {
		removeBtn.Importance = widget.HighImportance
	}
	if gone == 0 {
		removeBtn.Disable()
	}
	d = dialog.NewCustomWithoutButtons(T("Unlock Scene Numbers"), border(nil, w.dialogButtons(cancel, keepBtn, removeBtn), nil, nil, label), w.fyneWindow)
	d.Resize(fitDialog(w.fyneWindow, 520, 330))
	return d
}

// dialogButtons are a dialog's buttons: in a row at the right, Cancel
// first; one under the other on a phone, the default first.
func (w *MainWindow) dialogButtons(cancel *widget.Button, bs ...*widget.Button) fyne.CanvasObject {
	if c := w.fyneWindow.Canvas().Size(); c.Width > 0 && c.Width < 600 {
		var col []fyne.CanvasObject
		for _, b := range bs {
			if b.Importance == widget.HighImportance {
				col = append([]fyne.CanvasObject{b}, col...)
			} else {
				col = append(col, b)
			}
		}
		return container.NewVBox(append(col, cancel)...)
	}
	row := []fyne.CanvasObject{layout.NewSpacer(), cancel}
	for _, b := range bs {
		row = append(row, b)
	}
	return hbox(row...)
}

// unlockNow takes the lock's lines out of the production block (the
// block too if nothing else is in it), and with remove the numbers the
// lock wrote: one undo step.
func (w *MainWindow) unlockNow(remove bool) { unlockNumbersIn(w, remove) }

// unlockNumbersIn is it in any session.
func unlockNumbersIn(s session, remove bool) {
	w, e := s.doc(), s.scriptEditor()
	text := e.Text()
	inside, _ := productionBlock(text)
	inside = fountain.WithoutBlockLine(withSceneLock(inside, nil), handNumbersKey)
	heads := sceneHeads(text[:bodyEndByte(text)], w.sceneStarts())
	p := lex.KeepPlan(renumberScenes(heads))
	if remove {
		keep, _ := handNumbersOf(text)
		p = removePlan(heads, keep)
		inside = pageLockFollowing(inside, heads, p)
	}
	applyNumberPlan(s, heads, p, inside)
	if !remove {
		s.setStatus(T("Scene numbers unlocked; the numbers stay in the script"))
		return
	}
	n := 0
	for i, h := range heads {
		if h.num != "" && p.Numbers[i] == "" {
			n++
		}
	}
	s.setStatus(T("Scene numbers unlocked: %s taken out (Undo puts them back)", TN(n, "%d number", "%d numbers")))
}

// renumberScenes is Production > Renumber Scenes…: the dialog of
// strategies (renumber_dialog.go).
func (w *MainWindow) renumberScenes() {
	if w.markdown || w.textEditor == nil {
		return
	}
	text := w.textEditor.Text()
	heads := sceneHeads(text[:bodyEndByte(text)], w.sceneStarts())
	numbered := false
	for _, h := range heads {
		numbered = numbered || h.num != ""
	}
	if !numbered {
		w.setStatus(T("No scene numbers to renumber: Lock Scene Numbers numbers the scenes"))
		return
	}
	w.afterBundleWrites(func() {
		w.renumbering = w.newRenumberDialog()
		w.renumbering.d.Show()
	})
}

// renumberNow numbers the scenes 1…n again (the Clean preset): one undo
// step. It says so in the status bar, and returns what it said.
func (w *MainWindow) renumberNow() string {
	text := w.textEditor.Text()
	heads := sceneHeads(text[:bodyEndByte(text)], w.sceneStarts())
	return w.renumberWith(cleanChoice(), w.renumberContextNow(text, heads))
}

// renumberWith numbers the scenes as c says, read against ctx: one undo
// step, the lock's "numbered before" line, the locked pages and (after)
// the breakdown and the schedule following. It says what it did in the
// status bar, and returns that.
func (w *MainWindow) renumberWith(c renumberChoice, ctx renumberContext) string {
	return renumberWithIn(w, c, ctx)
}

// renumberWithIn is it in any session.
func renumberWithIn(s session, c renumberChoice, ctx renumberContext) string {
	w, e := s.doc(), s.scriptEditor()
	text := e.Text()
	heads := sceneHeads(text[:bodyEndByte(text)], w.sceneStarts())
	if bad := choiceProblems(c, heads); len(bad) > 0 {
		msg := T("Not renumbered: %s", strings.Join(bad, "; "))
		s.setStatus(msg)
		return msg
	}
	p := strategyPlan(heads, c, ctx)
	inside, _ := productionBlock(text)
	if sceneLockOf(text).locked {
		inside = withBlockLine(inside, handNumbersKey, handLineAfter(heads, p, ctx))
	}
	printRunsWas := omittedRunsPrinted(text)
	if c.Omitted != omitDrop { // drop leaves the setting as it is
		inside = withOmittedRuns(inside, c.Omitted == omitPrintRuns)
	}
	inside = pageLockFollowing(inside, heads, p)
	applyNumberPlan(s, heads, p, inside)
	_, changed := previewRows(heads, p, nil)
	dropped := 0
	for i := range heads {
		if p.Drop[i] {
			dropped++
		}
	}
	msg := T("Scenes renumbered: %s changed", TN(changed, "%d heading", "%d headings"))
	if dropped > 0 {
		msg += T("; %s kept as boneyard", TN(dropped, "%d OMITTED scene", "%d OMITTED scenes"))
	}
	if now := omittedRunsPrinted(e.Text()); now != printRunsWas {
		msg += map[bool]string{true: T("; OMITTED runs now print as one (12-14 OMITTED)"), false: T("; OMITTED runs now print one heading a scene")}[now]
	}
	msg += T(" (Undo takes it back)")
	s.setStatus(msg)
	return msg
}
