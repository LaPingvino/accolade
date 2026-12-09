// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/versions"

	"github.com/LaPingvino/lexington/lex"
)

// Taking an issue back (LOOP.md, Joop 2026-11-20; PRODUCTION.md §10).
//
// An issue is one undo step (revisions.go's issueDraft joins the scene
// lock, the page lock and the revision line into one), tagged with an
// issueStep. Undo right after it takes the step's text back and the
// issue's entry out of the drafts store; Redo writes the text again and
// puts the entry back as it was. Production > Withdraw Last Issue… does
// the same later, to the newest issue only (a later issue is built on
// it): what the issue made, as its entry noted it (versions.IssueMade), is taken
// out of the production block where the block still holds it, in one
// undo step tagged the other way round: Undo issues it again.
//
// An entry taken out keeps its files in memory (versions.Taken), in the
// step's record, so Redo or Undo can put it back for as long as the undo
// history lasts: this session, this document (opening another forgets
// the history, and the records with it).
//
// A sent-out version is strict: it is never deleted, and its colour is
// never given to other changes (Joop 2026-12-03). Whether an issue went
// out can only be known for one issued in this session, while nothing
// was output since: no Export…, Save As another format, Print, PDF from
// the page view (noteOutput), and the script not shared. Only such an
// issue is taken out of the store, by Undo or by Withdraw. Any other is
// kept and marked withdrawn (versions.Version.Withdrawn): its text and colour
// stay, and only its marks fold into the next set. Withdraw then leaves
// the script's text as it is too (the scene numbers, the locked pages
// and the revision line went out with the issue); Undo still takes its
// own step's text back, and Redo takes the mark off again.

// outputsMade counts the outputs that may have taken the script out of
// Accolade (noteOutput): an issue made before the last of them may have
// gone out with it. All windows' together: counting too many only keeps
// an issue that could have gone.
var outputsMade atomic.Int64

// noteOutput is called by every way a script leaves Accolade as a file
// or on paper: Export…, Save As another format, Print, the page view's
// Save PDF…, Download and Open in Viewer.
func noteOutput() { outputsMade.Add(1) }

// issueRecord is one issue as the undo steps that issue or withdraw it
// know it.
type issueRecord struct {
	name    string // its set, for the status lines
	id      string // its entry in the drafts store ("" not written)
	inStore bool   // the entry is in the store now
	pending bool   // a store write for it is under way
	kept    *versions.Taken
	outputs int64 // outputsMade when it was issued
	marked  bool  // in the store marked withdrawn (it may have gone out)
}

// goneOut tells whether rec's issue may have gone out: shared, or
// something was output since it was issued.
func (w *docFile) goneOut(rec *issueRecord) bool {
	return w.shared != nil || outputsMade.Load() != rec.outputs
}

// keepRecord keeps rec as this session's record of its issue, for
// Withdraw (sessionRecord).
func (w *docFile) keepRecord(rec *issueRecord) {
	if w.issueRecords == nil {
		w.issueRecords = map[string]*issueRecord{}
	}
	w.issueRecords[w.storeKey()+"|"+rec.id] = rec
}

// sessionRecord is this session's record of the store's issue id (nil:
// issued in another session, or another script's).
func (w *docFile) sessionRecord(id string) *issueRecord {
	return w.issueRecords[w.storeKey()+"|"+id]
}

// issueStep tags an undo step: one that issued (Undo withdraws), or one
// that withdrew (withdraw: Undo issues again).
type issueStep struct {
	rec      *issueRecord
	withdraw bool
}

// newIssueRecord is the record of an issue being written.
func (w *docFile) newIssueRecord(name string) *issueRecord {
	return &issueRecord{name: name, pending: true, outputs: outputsMade.Load()}
}

// onTaggedStep is the editor's OnTaggedStep: the drafts store follows an
// issue's step being undone or redone. Only a store write still under
// way keeps the step (try again in a moment); otherwise the text always
// goes, and the status line says when the store could not follow.
func (w *MainWindow) onTaggedStep(tag any, redo bool) bool {
	if hs, ok := tag.(*headStep); ok { // Continue from Here's (versions_view.go)
		return w.headStepTaken(hs, redo)
	}
	if k, ok := tag.(*diffKept); ok { // Keep Mine's (revision_diffs.go)
		w.diffKeptStep(k, redo)
		return true
	}
	if st, ok := tag.(*issueStep); ok {
		return issueStepIn(w, st, redo)
	}
	return true
}

// issueStepIn follows an issue's step being undone or redone in either
// front end: the drafts store follows. Only a store write still under
// way keeps the step (try again in a moment); otherwise the text always
// goes, and the status line says when the store could not follow.
func issueStepIn(f versionsFront, st *issueStep, redo bool) bool {
	w := f.doc()
	rec := st.rec
	if rec.pending {
		f.setStatus(T("%s is still being written to the drafts store: try again in a moment", rec.name))
		return false
	}
	out := redo == st.withdraw // the store loses it: undo an issue, redo a withdraw
	today := time.Now().Format("2006-01-02")
	switch {
	case out && rec.inStore && !rec.marked && w.goneOut(rec):
		markWithdrawnIn(f, rec, today, func(err error) {
			if err != nil {
				showErrorIn(f, fmt.Errorf(T("could not mark %s withdrawn: %v"), rec.name, err))
				return
			}
			f.setStatus(T("%s may have gone out (output or shared since it was issued): it stays in the drafts store, marked withdrawn, its colour its own (Redo issues it again)", rec.name))
		})
	case !out && rec.marked:
		markWithdrawnIn(f, rec, "", func(err error) {
			if err != nil {
				showErrorIn(f, fmt.Errorf(T("could not put %s back in the drafts store: %v"), rec.name, err))
				return
			}
			f.setStatus(T("%s issued again, as it was", rec.name))
		})
	case out && rec.inStore && !rec.marked:
		if err := w.checkNewestIssue(rec.id); err != nil {
			f.setStatus(T("%s stays in the drafts store (%s): only its text is taken back", rec.name, err.Error()))
			return true
		}
		withdrawFromStoreIn(f, rec, func(err error) {
			if err != nil {
				showErrorIn(f, fmt.Errorf(T("could not take %s out of the drafts store: %v"), rec.name, err))
				return
			}
			f.setStatus(T("%s taken back: no longer issued (Redo issues it again)", rec.name))
		})
	case !out && !rec.inStore && rec.kept != nil:
		putBackInStoreIn(f, rec, func(err error) {
			if err != nil {
				showErrorIn(f, fmt.Errorf(T("could not put %s back in the drafts store: %v"), rec.name, err))
				return
			}
			f.setStatus(T("%s issued again, as it was", rec.name))
		})
	}
	return true
}

// checkNewestIssue tells why the store's issue id is not the newest one
// (nil if it is).
func (w *docFile) checkNewestIssue(id string) error {
	ds, err := versions.ReadIssues(w.extrasHome())
	if err != nil {
		return err
	}
	for i := len(ds) - 1; i >= 0; i-- {
		if ds[i].Kind != versions.KindIssue {
			continue
		}
		if ds[i].ID == id {
			return nil
		}
		return fmt.Errorf(T("%s was issued after it"), ds[i].Name)
	}
	return errors.New(T("it is not in the drafts store"))
}

// withdrawFromStore takes rec's entry out of the drafts store (a bundle
// write in the background), keeping it in rec; done gets the error.
func (w *MainWindow) withdrawFromStore(rec *issueRecord, done func(error)) {
	withdrawFromStoreIn(w, rec, done)
}

// putBackInStore puts rec's kept entry back in the drafts store, last;
// done gets the error.
func (w *MainWindow) putBackInStore(rec *issueRecord, done func(error)) {
	putBackInStoreIn(w, rec, done)
}

// hasStore tells whether the script has a drafts store to change.
func (w *docFile) hasStore() bool {
	home := w.extrasHome()
	return w.bundle != nil || (home.kind != extrasNone && home.kind != extrasBundle)
}

// withdrawFromStoreIn takes rec's entry out of the drafts store, keeping
// it in rec; done gets the error.
func withdrawFromStoreIn(f versionsFront, rec *issueRecord, done func(error)) {
	var kept versions.Taken
	finish := func(err error) {
		rec.pending = false
		if err == nil {
			rec.kept, rec.inStore = &kept, false
		}
		f.versionsChanged()
		done(err)
	}
	if !f.doc().hasStore() {
		finish(errors.New(T("the script has no drafts store")))
		return
	}
	rec.pending = true
	f.writeStoreFiles(func(r versions.Reader) ([]lb.File, []string, error) {
		files, gone, k, err := versions.Without(r, rec.id)
		kept = k
		return files, gone, err
	}, finish)
}

// markWithdrawnIn marks rec's entry withdrawn on day in the drafts store,
// or takes the mark off (""); done gets the error.
func markWithdrawnIn(f versionsFront, rec *issueRecord, day string, done func(error)) {
	finish := func(err error) {
		rec.pending = false
		if err == nil {
			rec.marked = day != ""
		}
		f.versionsChanged()
		done(err)
	}
	if !f.doc().hasStore() {
		finish(errors.New(T("the script has no drafts store")))
		return
	}
	rec.pending = true
	f.writeStoreFiles(func(r versions.Reader) ([]lb.File, []string, error) {
		files, err := versions.MarkWithdrawn(r, rec.id, day)
		return files, nil, err
	}, finish)
}

// putBackInStoreIn puts rec's kept entry back in the drafts store, last;
// done gets the error.
func putBackInStoreIn(f versionsFront, rec *issueRecord, done func(error)) {
	var d versions.Version
	finish := func(err error) {
		rec.pending = false
		if err == nil {
			rec.id, rec.inStore, rec.kept = d.ID, true, nil
			f.doc().keepRecord(rec)
		}
		f.versionsChanged()
		done(err)
	}
	k := *rec.kept
	rec.pending = true
	f.writeStoreFiles(func(r versions.Reader) ([]lb.File, []string, error) {
		d0, files, err := versions.Back(r, k)
		d = d0
		return files, nil, err
	}, finish)
}

// withdrawal is what Withdraw Last Issue… would do: the issue, the
// production block's new inside and the scenes' numbers (one undo step,
// applyNumberPlan), and what it says.
type withdrawal struct {
	d versions.Version
	// rec is this session's record of it when it is known not to have
	// gone out (taken out of the store); nil: it is kept, marked
	// withdrawn, and the text stays as it is
	rec      *issueRecord
	next     string // the set the changes are marked in after it
	heads    []sceneHead
	plan     numberPlan
	inside   string
	takes    []string // what goes, for the dialog
	stays    []string // what stays, and why
	previous string   // the issue before it ("" none)
}

// planWithdrawal is the withdrawal of the newest issue from the script as
// it is now, or why there is none.
func (w *MainWindow) planWithdrawal() (*withdrawal, error) {
	return w.planWithdrawalOf(w.textEditor.Text())
}

// planWithdrawalOf is planWithdrawal of text, the script as it is now.
func (w *docFile) planWithdrawalOf(text string) (*withdrawal, error) {
	home := w.extrasHome()
	ds, err := versions.ReadIssues(home)
	if err != nil {
		return nil, err
	}
	var issues []versions.Version // the issues not withdrawn
	newest := ""                  // the newest issue, withdrawn or not
	for _, d := range ds {
		if d.Kind == versions.KindIssue {
			newest = d.ID
			if d.Withdrawn == "" {
				issues = append(issues, d)
			}
		}
	}
	if len(issues) == 0 {
		return nil, errors.New(T("nothing has been issued"))
	}
	d := issues[len(issues)-1]
	var imp versions.RevisionsFile
	if data, err := home.ReadExtra(versions.RevisionsName); err == nil && json.Unmarshal(data, &imp) == nil &&
		imp.Imported != nil && imp.Imported.Draft == d.ID {
		return nil, fmt.Errorf(T("%s came in from %s with its revisions: it is the imported script's own record, not an issue made here"), d.Name, imp.Imported.From)
	}
	data, err := home.ReadExtra(d.Text)
	if err != nil {
		return nil, fmt.Errorf(T("could not read %s: %v"), d.Name, err)
	}
	issued, _ := decodeScript(data)
	inside, _ := productionBlock(text)
	issuedInside, _ := productionBlock(issued)
	wd := &withdrawal{d: d}
	if len(issues) > 1 {
		wd.previous = issues[len(issues)-2].Name
	}
	// the set after it: its colour taken whichever way it goes, unless it
	// is taken out (then it is free again: nothing went out in it)
	if c, err := readRevisionChain(home); err == nil && len(c.issues) > 0 {
		set := c.issues[len(c.issues)-1].set.Name
		c.issues = c.issues[:len(c.issues)-1]
		c.order = w.revisionOrder()
		free := c.nextSet(time.Now()).Name
		c.reserved = append(c.reserved, set)
		wd.next = c.nextSet(time.Now()).Name
		if rec := w.sessionRecord(d.ID); rec != nil && rec.inStore && !rec.marked && !rec.pending && !w.goneOut(rec) && newest == d.ID {
			wd.rec, wd.next = rec, free
		}
	}
	if wd.rec == nil { // it may have gone out: kept, and the text stays as it went
		return wd, nil
	}

	// the revision line: back to the one before, if it is still the issue's
	if cur := currentRevisionOf(text); cur != "" && cur == currentRevisionOf(issued) {
		before := ""
		if d.Made != nil {
			before = d.Made.Revision
		} else if len(issues) > 1 {
			if data, err := home.ReadExtra(issues[len(issues)-2].Text); err == nil {
				prev, _ := decodeScript(data)
				before = currentRevisionOf(prev)
			}
		}
		if before == "" {
			inside = withoutBlockLine(inside, revisionLineKey)
			wd.takes = append(wd.takes, T("the revision line (%s) goes", cur))
		} else {
			inside = withBlockLine(inside, revisionLineKey, before)
			wd.takes = append(wd.takes, T("the revision line goes back to %s", before))
		}
	} else if cur != "" {
		wd.stays = append(wd.stays, T("the revision line (%s) was changed since: it stays", cur))
	}

	// the pages and the scene numbers: what the issue made, as it noted it
	curLock, issLock := pageLockIn(inside), pageLockIn(issuedInside)
	pagesBack := false
	switch {
	case d.Made == nil:
		wd.stays = append(wd.stays, T("%s was issued before Accolade noted what an issue locks: the scene numbers and the pages stay as they are (Unlock Scene Numbers… and Unlock Pages… take them back)", d.Name))
	case d.Made.PageLock && curLock != nil && issLock != nil && curLock.text() == issLock.text():
		pagesBack = true
		if d.Made.PagesBefore == "" {
			wd.takes = append(wd.takes, T("the page lock %s made is taken out", d.Name))
		} else {
			wd.takes = append(wd.takes, T("the pages are locked again as they were before %s", d.Name))
		}
	case d.Made.PageLock && curLock != nil:
		wd.stays = append(wd.stays, T("the locked pages changed since %s: they stay (Unlock Pages… takes them out)", d.Name))
	}
	wd.heads = sceneHeads(text[:bodyEndByte(text)], w.sceneStarts())
	wd.plan = lex.KeepPlan(renumberScenes(wd.heads))
	if d.Made != nil && d.Made.SceneLock && sceneLockOf(text).locked {
		keep, _ := handNumbersOf(text)
		wd.plan = removePlan(wd.heads, keep)
		inside = pageLockFollowing(withoutBlockLine(withSceneLock(inside, nil), handNumbersKey), wd.heads, wd.plan)
		gone := 0
		for i, h := range wd.heads {
			if h.num != "" && wd.plan.Numbers[i] == "" {
				gone++
			}
		}
		wd.takes = append(wd.takes, T("the scene numbers are unlocked, and the %s the lock gave go", TN(gone, "%d number", "%d numbers")))
	}
	if pagesBack {
		inside = withPageLock(inside, pageLockIn(d.Made.PagesBefore))
	}
	wd.inside = inside
	return wd, nil
}

// withdrawLastIssue is Production > Withdraw Last Issue…: asks, then
// takes the newest issue back.
func (w *MainWindow) withdrawLastIssue() {
	if w.markdown || w.textEditor == nil {
		return
	}
	w.afterBundleWrites(func() {
		wd, err := w.planWithdrawal()
		if err != nil {
			w.setStatus(T("No issue to withdraw: %s", err.Error()))
			return
		}
		w.withdrawDialog(wd).Show()
	})
}

// withdrawSaid is what Withdraw says it does: its title, its words, and
// its button's.
func withdrawSaid(wd *withdrawal) (title, words, verb string) {
	d := wd.d
	when := d.Issued
	if t := issueDate(d); !t.IsZero() {
		when = t.Format("2 Jan 2006")
	}
	var msg strings.Builder
	if wd.rec == nil {
		fmt.Fprintf(&msg, T("%s, issued %s, may already have gone out: Accolade cannot tell that it was not exported, printed or sent since. A version that went out is never deleted, so %s is marked withdrawn: it stays in the drafts store as it was issued, and keeps its colour, so the next issue is %s."), d.Name, when, d.Name, wd.next)
		if wd.previous != "" {
			fmt.Fprintf(&msg, T(" The changes since %s are the open set again, marked %s."), wd.previous, wd.next)
		} else {
			msg.WriteString(T(" Nothing is issued then, and the script has no revision marks."))
		}
		fmt.Fprintf(&msg, T("\n\nThe script's text stays as it is: its scene numbers, locked pages and revision line went out with %s, and the copies people have still use them."), d.Name)
		return T("Withdraw %s", d.Name), msg.String(), T("Mark %s Withdrawn", d.Name)
	}
	fmt.Fprintf(&msg, T("%s, issued %s, is taken back as if it had not been issued: it leaves the drafts store"), d.Name, when)
	for _, t := range wd.takes {
		msg.WriteString("; " + t)
	}
	msg.WriteString(".")
	if wd.previous != "" {
		fmt.Fprintf(&msg, T(" The changes since %s are the open set again, marked %s; the next issue is %s."), wd.previous, d.Name, d.Name)
	} else {
		msg.WriteString(T(" Nothing is issued then, and the script has no revision marks."))
	}
	for _, s := range wd.stays {
		msg.WriteString("\n\n" + strings.ToUpper(s[:1]) + s[1:] + ".")
	}
	fmt.Fprintf(&msg, T("\n\nNothing was exported, printed or shared since %s was issued, so it can be taken out, and its colour is free again."), d.Name)
	msg.WriteString(T("\n\nUndo puts it back."))
	return T("Withdraw %s", d.Name), msg.String(), T("Withdraw %s", d.Name)
}

// withdrawDialog is the Withdraw dialog (not shown).
func (w *MainWindow) withdrawDialog(wd *withdrawal) dialog.Dialog {
	title, words, verb := withdrawSaid(wd)
	var dl dialog.Dialog
	cancel := widget.NewButton(T("Cancel"), func() { dl.Hide() })
	act := widget.NewButton(verb, func() { dl.Hide(); w.withdrawNow(wd) })
	act.Importance = widget.DangerImportance
	label := wrappedLabel(words)
	dl = dialog.NewCustomWithoutButtons(title, border(nil, w.dialogButtons(cancel, act), nil, nil, container.NewVScroll(label)), w.fyneWindow)
	dl.Resize(fitDialog(w.fyneWindow, 540, 500))
	return dl
}

// markWithdrawnNow keeps the issue, marked withdrawn: the text stays as
// it is.
func (w *MainWindow) markWithdrawnNow(wd *withdrawal) { markWithdrawnNowIn(w, wd) }

// withdrawNow takes the issue back (withdrawNowIn).
func (w *MainWindow) withdrawNow(wd *withdrawal) { withdrawNowIn(w, wd) }

// markWithdrawnNowIn keeps the issue, marked withdrawn: the text stays
// as it is.
func markWithdrawnNowIn(f versionsFront, wd *withdrawal) {
	rec := f.doc().sessionRecord(wd.d.ID) // the issue step's own, so that its Undo knows the mark
	if rec == nil {
		rec = &issueRecord{name: wd.d.Name, id: wd.d.ID, inStore: true}
	}
	markWithdrawnIn(f, rec, time.Now().Format("2006-01-02"), func(err error) {
		if err != nil {
			showErrorIn(f, fmt.Errorf(T("could not mark %s withdrawn: %v"), wd.d.Name, err))
			return
		}
		f.setStatus(T("%s marked withdrawn: kept in the drafts store with its colour; changes are marked %s now", wd.d.Name, wd.next))
	})
}

// withdrawNowIn takes the issue back: the production block and the
// numbers in one undo step, tagged, and its entry out of the drafts
// store; one that may have gone out is marked withdrawn instead.
func withdrawNowIn(f versionsFront, wd *withdrawal) {
	if wd.rec == nil { // it may have gone out: never taken out
		markWithdrawnNowIn(f, wd)
		return
	}
	e := f.scriptEditor()
	mark := e.UndoSteps()
	applyNumberPlan(f, wd.heads, wd.plan, wd.inside)
	rec := wd.rec
	if e.UndoSteps() > mark {
		e.JoinStepsSince(mark)
		e.TagLastStep(&issueStep{rec: rec, withdraw: true})
	}
	withdrawFromStoreIn(f, rec, func(err error) {
		if err != nil {
			showErrorIn(f, fmt.Errorf(T("could not withdraw %s: %v"), wd.d.Name, err))
			return
		}
		f.setStatus(T("%s withdrawn: no longer issued (Undo puts it back)", wd.d.Name))
	})
}
