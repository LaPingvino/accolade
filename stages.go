// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/versions"
)

// The stages (docs/LAYERS.md; LOOP.md, Joop 2026-11-20: "lock the
// writer's source, start adding on top"). Each stage locks what came
// before and adds layers on top, never editing it:
//
//   - the source, locked when adaptation starts: kept in the drafts store
//     as a draft of the kind "source" (the script as it was then, and the
//     source); the source as it is now is measured against it, passage by
//     passage, in the source pane ("changed since the script was
//     linked", Relink From Here);
//   - the writer's draft, locked at Production's Lock: the White issue
//     (revisions.go);
//   - the shooting script: the writer's draft and production's layers
//     (scene numbers, OMITTED, the later issues, the sidecars).
//
// The window's title names the stage; View > Stages… lists the locked
// ones, each with Compare; Export has the writer's version and the
// shooting version (stages_export.go).

// storyStage is where a script is.
type storyStage int

const (
	stageNone     storyStage = iota // a Markdown document
	stageAtSource                   // a source, nothing adapted yet
	stageWriting                    // the writer's draft, open
	stageLocked                     // the writer's draft locked (White), unchanged since
	stageShooting                   // revisions after the lock
)

func (s storyStage) String() string {
	return [...]string{"", T("Source"), T("Writing"), T("Locked"), T("Shooting")}[s]
}

// about is what the stage means, for View > Stages.
func (s storyStage) about() string {
	switch s {
	case stageAtSource:
		return T("The source, nothing adapted yet: linking the first passage locks it.")
	case stageWriting:
		return T("The writer's draft, open: Production's Lock (Issue White) locks it.")
	case stageLocked:
		return T("The writer's draft is locked as White: changes from now on are revisions.")
	case stageShooting:
		return T("The shooting script: the writer's draft and production's revisions and layers on top.")
	}
	return ""
}

// stageFacts are what the stage is told by.
type stageFacts struct {
	markdown     bool // a Markdown document: no stage
	hasSource    bool
	linked       bool // the script links its source
	sourceLocked bool
	issues       int
	// changed: the text differs from the last issue
	changed bool
}

// stageOf is the stage the facts tell.
func stageOf(f stageFacts) storyStage {
	switch {
	case f.markdown:
		return stageNone
	case f.issues == 0 && f.hasSource && !f.linked && !f.sourceLocked:
		return stageAtSource
	case f.issues == 0:
		return stageWriting
	case f.issues == 1 && !f.changed:
		return stageLocked
	}
	return stageShooting
}

// stagesState is the store as the stages last read it, for the script
// (key), and the lock Unlock Source took out.
type stagesState struct {
	key     string
	gen     int // a lock written or taken out: read again
	locks   []versions.Version
	lockSrc string // the newest lock's source
	err     error
	// unlocked is the lock Unlock Source took out (for unlockedKey's
	// script), which Lock Source puts back as it was
	unlocked    *issueRecord
	unlockedKey string
	shown       storyStage // in the title
}

// stagesKey is what the stages are read again for.
func (w *docFile) stagesKey() string {
	return fmt.Sprintf("%s|%d", w.revisionKey(), w.stages.gen)
}

// storeOf names the script's drafts store: its extras' home, the script.
func (w *docFile) storeOf() string {
	k := w.revisionKey()
	return k[:strings.LastIndexByte(k, '|')]
}

// readSourceLock is the source draft d holds: its source.md, or the
// Source block of its text (a source kept in the script).
func readSourceLock(r versions.Reader, d versions.Version) (string, error) {
	if d.Source != "" {
		data, err := r.ReadExtra(d.Source)
		if err != nil {
			return "", err
		}
		md, _ := decodeScript(data)
		return md, nil
	}
	data, err := r.ReadExtra(d.Text)
	if err != nil {
		return "", err
	}
	text, _ := decodeScript(data)
	_, _, md, _ := sourceBlock(text)
	return md, nil
}

// sourceLocks are the script's source locks, oldest first, and the
// newest one's source; read again when the store changed.
func (w *docFile) sourceLocks() ([]versions.Version, string) {
	if w.markdown {
		return nil, ""
	}
	key := w.stagesKey()
	st := &w.stages
	if st.key == key {
		return st.locks, st.lockSrc
	}
	st.key, st.locks, st.lockSrc, st.err = key, nil, "", nil
	h := w.extrasHome()
	ds, err := versions.ReadMain(h)
	if err != nil {
		st.err = err
		return nil, ""
	}
	for _, d := range ds {
		if d.Kind == versions.KindSource {
			st.locks = append(st.locks, d)
		}
	}
	if n := len(st.locks); n > 0 {
		st.lockSrc, st.err = readSourceLock(h, st.locks[n-1])
	}
	return st.locks, st.lockSrc
}

// sourceLock is the newest source lock (nil none) and its source.
func (w *docFile) sourceLock() (*versions.Version, string) {
	locks, src := w.sourceLocks()
	if len(locks) == 0 {
		return nil, ""
	}
	return &locks[len(locks)-1], src
}

// stageFactsNow are the window's script's.
func (w *MainWindow) stageFactsNow() stageFacts {
	f := stageFacts{markdown: w.markdown || w.textEditor == nil}
	if f.markdown {
		return f
	}
	text := w.textEditor.Text()
	f.hasSource = w.sourceRef().Origin != sourceNone
	f.linked = strings.Contains(text[:bodyEndByte(text)], "[[from:")
	lock, _ := w.sourceLock()
	f.sourceLocked = lock != nil
	if c, err := w.revisionChainNow(); err == nil && c != nil && len(c.issues) > 0 {
		f.issues = len(c.issues)
		f.changed = !sameLines(bodyLines(text), c.issues[len(c.issues)-1].lines)
	}
	return f
}

// stageNow is the window's script's stage.
func (w *MainWindow) stageNow() storyStage { return stageOf(w.stageFactsNow()) }

// stageShown is the stage the title shows: none for a script with no
// source and nothing issued (writing, and nothing else to tell).
func (w *MainWindow) stageShown() storyStage {
	f := w.stageFactsNow()
	if !f.hasSource && !f.sourceLocked && f.issues == 0 {
		return stageNone
	}
	return stageOf(f)
}

// refreshStage shows the stage in the title if it changed (an issue, a
// lock, a link, typing after an issue: the revision marks' pause calls
// it, as the script is opened too). The title reads what it found.
func (w *MainWindow) refreshStage() {
	if w.fyneWindow == nil {
		return
	}
	if st := w.stageShown(); st != w.stages.shown {
		w.stages.shown = st
		w.updateTitle()
	}
}

// stageAfterStore follows a write to the drafts store: the stages read
// again, the title, the menus, the source pane's measure.
func (w *MainWindow) stageAfterStore() {
	w.stages.gen++
	w.refreshStage()
	w.refreshMenu()
	if s := w.source; s != nil && s.shown() { // measured from the lock now (not inside a follow that locked)
		w.debounce(&w.followTimer, followPause, s.follow)
	}
}

// sourceFront is a session adapting a source, with its versions: what
// locking the source needs of a front end beyond versionsFront.
type sourceFront interface {
	versionsFront
	sourceRef() sourceRef
	sourceText(r sourceRef) (string, error)
	// sourceWhere says where a source is chosen
	sourceWhere() string
	// autoLockLeft: the first link's lock is left for now (a .highland
	// not warned about Accolade's files yet)
	autoLockLeft() bool
	// stageAfterStore follows a write to the drafts store
	stageAfterStore()
}

// canLockSource tells why the script's source cannot be locked ("" it can).
func (w *MainWindow) canLockSource() string { return canLockSourceIn(w) }

// canLockSourceIn tells why f's script's source cannot be locked ("" it
// can).
func canLockSourceIn(f sourceFront) string {
	d := f.doc()
	switch {
	case f.isMarkdown():
		return T("A Markdown document is a source itself")
	case f.sourceRef().Origin == sourceNone:
		return T("No source to lock: %s first", f.sourceWhere())
	case d.shared != nil && (d.shared.followOnly || !d.shared.own):
		return T("The source is locked by the writer who shared the script")
	}
	return ""
}

// autoLockLeft: a .highland not warned about Accolade's files yet.
func (w *MainWindow) autoLockLeft() bool {
	return w.bundle != nil && w.warnsHighland(w.bundle.Path, []lb.File{{Name: versions.IndexName, Data: nil}})
}

// lockSource keeps the source as it is now as a locked source draft
// (lockSourceIn).
func (w *MainWindow) lockSource(auto bool, done func(bool)) { lockSourceIn(w, auto, done) }

// lockSourceIn keeps f's source as it is now as a locked source draft:
// the next "Source n" (the one Unlock Source took out, put back, if the
// source still reads as it did). auto: the first link of the session
// asked for it (the status line says so; a .highland not warned about
// Accolade's files yet is left, with a word on how). done (may be nil)
// gets whether a lock was written.
func lockSourceIn(f sourceFront, auto bool, done func(bool)) {
	finish := func(ok bool) {
		if done != nil {
			done(ok)
		}
	}
	if why := canLockSourceIn(f); why != "" {
		if !auto {
			f.setStatus(why)
		}
		finish(false)
		return
	}
	src, err := f.sourceText(f.sourceRef())
	if err != nil {
		f.setStatus(T("The source could not be read: %s", err.Error()))
		finish(false)
		return
	}
	d := f.doc()
	locks, lockSrc := d.sourceLocks()
	if auto && len(locks) > 0 { // locked when adapting started already
		finish(false)
		return
	}
	if len(locks) > 0 && sameString(lockSrc, src) {
		if !auto {
			f.setStatus(T("The source is locked as it is already: %s", locks[len(locks)-1].Name))
		}
		finish(false)
		return
	}
	if auto && f.autoLockLeft() {
		f.setStatus(T("The source is not locked: Highland may drop Accolade's files from a .highland. Adaptation > Lock Source keeps it (or save as .accolade first)"))
		finish(false)
		return
	}
	st := &d.stages
	if rec := st.unlocked; rec != nil && st.unlockedKey == d.storeOf() && rec.kept != nil {
		if was, err := readSourceLock(keptFiles(rec.kept.Files), rec.kept.Version); err == nil && sameString(was, src) {
			putBackInStoreIn(f, rec, func(err error) {
				if err != nil {
					showErrorIn(f, fmt.Errorf(T("could not lock the source: %v"), err))
					finish(false)
					return
				}
				st.unlocked = nil
				f.stageAfterStore()
				f.setStatus(T("The source is locked again: %s (Adaptation > Unlock Source takes it back)", rec.name))
				finish(true)
			})
			return
		}
	}
	name := T("Source %d", len(locks)+1)
	f.addDraftLike(versions.Version{Name: name, Kind: versions.KindSource}, false, func(dr versions.Version, ok bool, err error) {
		if err != nil {
			showErrorIn(f, fmt.Errorf(T("could not lock the source: %v"), err))
			finish(false)
			return
		}
		st.unlocked = nil
		f.stageAfterStore()
		say := T("The source is locked as %s", dr.Name)
		if auto {
			say = T("Adapting: the source is locked as adapted (%s)", dr.Name)
		}
		f.setStatus(T("%s: editing it makes the next source draft; Adaptation > Unlock Source takes it back", say))
		finish(ok)
	})
}

// keptFiles reads a withdrawn draft's files.
type keptFiles []lb.File

func (k keptFiles) ReadExtra(rel string) ([]byte, error) {
	for _, f := range k {
		if f.Name == rel {
			return f.Data, nil
		}
	}
	return nil, errors.New(T("%s is not in the draft", rel))
}

// unlockSource takes the newest source lock out of the store
// (unlockSourceIn).
func (w *MainWindow) unlockSource() { unlockSourceIn(w) }

// unlockSourceIn takes the newest source lock out of f's store, kept for
// the session: Lock Source puts it back as it was.
func unlockSourceIn(f sourceFront) {
	d := f.doc()
	lock, _ := d.sourceLock()
	if lock == nil {
		f.setStatus(T("The source is not locked"))
		return
	}
	rec := &issueRecord{name: lock.Name, id: lock.ID, inStore: true}
	key := d.storeOf()
	withdrawFromStoreIn(f, rec, func(err error) {
		if err != nil {
			showErrorIn(f, fmt.Errorf(T("could not unlock the source: %v"), err))
			return
		}
		d.stages.unlocked, d.stages.unlockedKey = rec, key
		f.stageAfterStore()
		f.setStatus(T("%s unlocked: no longer in the drafts store (Adaptation > Lock Source puts it back)", rec.name))
	})
}

// relinkAsk is Relink From Here's question: the source changed since
// lock (n linked passages changed), locks so far.
func relinkAsk(lock versions.Version, n, locks int) string {
	return T("The source changed since the script was linked (%s): %s changed. "+
		"Relink From Here looks at the links again from %s to the source as it is now (written only where that is certain) "+
		"and locks the source as it is now as Source %d. %s stays in the drafts store, to compare.",
		lock.Name, TN(n, "%d linked passage", "%d linked passages"), lock.Name, locks+1, lock.Name)
}

// relinkFromHere is Relink From Here: the links looked at from the
// locked source to the source as it is now (written where certain), and
// the source now locked as the next source draft, after asking.
func (w *MainWindow) relinkFromHere() {
	s := w.source
	if s == nil || w.markdown {
		return
	}
	s.load()
	n := len(s.changed)
	lock, lockSrc := w.sourceLock()
	if lock == nil { // measured from the session's first reading: locking is all
		w.lockSource(false, nil)
		return
	}
	if sameString(lockSrc, s.src) {
		w.setStatus(T("The source is as %s has it: nothing to relink", lock.Name))
		return
	}
	msg := relinkAsk(*lock, n, len(w.stages.locks))
	label := wrappedLabel(msg)
	compare := widget.NewButtonWithIcon(T("Compare the Source"), res(compareIcon)(), func() { w.compareStage(*lock) })
	content := container.NewVBox(label, hbox(compare))
	d := dialog.NewCustomConfirm(T("Relink From Here"), T("Relink From Here"), T("Cancel"), content, func(ok bool) {
		if !ok {
			return
		}
		w.relinkNow(lockSrc, nil)
	}, w.fyneWindow)
	d.Resize(fitDialog(w.fyneWindow, 480, 260))
	d.Show()
}

// relinkNow is Relink From Here, asked: the links looked at from the
// locked source (lockSrc) to the source now, then the source locked;
// done (may be nil) gets whether it was.
func (w *MainWindow) relinkNow(lockSrc string, done func(bool)) {
	s := w.source
	w.relinkInBackground(s.ref, lockSrc, s.src, s.passages, false, func(bool) {
		w.lockSource(false, done)
	})
}

// compareStage compares a locked stage with the script now, in the
// Compare middle tab: a source lock's source.
func (w *MainWindow) compareStage(d versions.Version) {
	w.afterBundleWrites(func() {
		ds, err := versions.ReadMain(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		cv := showCompare(w, ds, d.ID, nowID)
		if d.Kind == versions.KindSource && cv != nil && cv.what != nil {
			cv.what.SetSelected(T("Source"))
		}
	})
}

// stageLabel is how View > Stages names a locked stage.
func stageLabel(d versions.Version, first bool) string {
	switch {
	case d.Kind == versions.KindSource:
		return T("Source locked: %s", d.Name)
	case first:
		return T("Writer's draft locked: %s", d.Name)
	}
	return T("Revision issued: %s", d.Name)
}

// lockedStages are the drafts that are locked stages, oldest first: the
// source locks and the issues.
func lockedStages(ds []versions.Version) []versions.Version {
	var out []versions.Version
	for _, d := range ds {
		if d.Kind == versions.KindSource || d.Kind == versions.KindIssue {
			out = append(out, d)
		}
	}
	return out
}

// showStages is View > Stages…: the stage, the locked stages with
// Compare, and what can be done next.
func (w *MainWindow) showStages() {
	if w.markdown {
		w.setStatus(T("A Markdown document has no stages: it is a source"))
		return
	}
	w.afterBundleWrites(func() {
		ds, err := versions.ReadMain(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		w.stagesDialog(ds).Show()
	})
}

// stagesDialog is View > Stages' dialog for the store's drafts ds.
func (w *MainWindow) stagesDialog(ds []versions.Version) dialog.Dialog {
	st := w.stageNow()
	head := widget.NewLabelWithStyle(T("Stage: %s", st.String()), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	about := wrappedLabel(st.about())
	rows := container.NewVBox()
	var d dialog.Dialog
	issued := false
	stages := lockedStages(ds)
	for _, s := range stages {
		s := s
		first := s.Kind == versions.KindIssue && !issued
		issued = issued || s.Kind == versions.KindIssue
		name := wrappedLabel(stageLabel(s, first))
		when := widget.NewLabel(s.Date.Local().Format("2 Jan 2006 15:04"))
		when.SizeName = theme.SizeNameCaptionText
		when.Importance = widget.LowImportance
		cmp := widget.NewButtonWithIcon(T("Compare"), res(compareIcon)(), func() {
			d.Hide()
			w.compareStage(s)
		})
		fyne.SetAccessibleLabel(cmp, T("Compare %s with the script now", s.Name))
		rows.Add(border(nil, nil, nil, cmp, container.NewVBox(name, when)))
	}
	if len(stages) == 0 {
		none := widget.NewLabel(T("Nothing is locked yet."))
		none.Importance = widget.LowImportance
		rows.Add(none)
	}
	act := func(id string) fyne.CanvasObject {
		b := paneButton(w, id)
		c := cmd(id)
		inner := b.OnTapped
		b.OnTapped = func() { d.Hide(); inner() }
		if c.enabled != nil && !c.enabled(w.cmdEnv()) {
			b.Disable()
		}
		return b
	}
	acts := container.NewVBox()
	if lock, _ := w.sourceLock(); lock != nil {
		acts.Add(act("source.unlock"))
	} else if w.sourceRef().Origin != sourceNone {
		acts.Add(act("source.lock"))
	}
	if !issued {
		b := act("production.issue").(*widget.Button)
		b.SetText(T("Lock the Writer's Draft (Issue White)…"))
		acts.Add(b)
	}
	acts.Add(act("file.exportWriter"))
	acts.Add(act("file.exportShooting"))
	body := container.NewVBox(head, about, widget.NewSeparator(),
		caption(T("Locked, oldest first")), rows, widget.NewSeparator(), caption(T("Next")), acts)
	scroll := container.NewVScroll(body)
	d = dialog.NewCustom(T("Stages"), T("Close"), border(nil, nil, nil, nil, scroll), w.fyneWindow)
	d.Resize(fitDialog(w.fyneWindow, 520, 520))
	return d
}

// The stages' commands.
func sourceLockable(e cmdEnv) bool   { return !e.markdown && e.source && !e.sourceLocked }
func sourceUnlockable(e cmdEnv) bool { return !e.markdown && e.sourceLocked }
func sourceRelinkable(e cmdEnv) bool { return !e.markdown && e.source && e.sourceChanged }

func (w *MainWindow) stagesEnv(e *cmdEnv) {
	if e.markdown || w.textEditor == nil {
		return
	}
	lock, _ := w.sourceLock()
	e.sourceLocked = lock != nil
	e.sourceChanged = w.source != nil && len(w.source.changed) > 0
}

func stageCommands() []*command {
	return []*command{
		{id: "view.stages", label: "Stages…", tip: "The script's locked stages: the source, the writer's draft, the issues", ex: "stages",
			icon: theme.HistoryIcon, when: screenplayOnly, run: (*MainWindow).showStages},
		{id: "source.lock", label: "Lock Source", tip: "Keep the source as it is now as a locked source draft", ex: "lock-source",
			icon: res(lockIcon), when: screenplayOnly, enabled: sourceLockable, run: func(w *MainWindow) { w.lockSource(false, nil) }},
		{id: "source.unlock", label: "Unlock Source", tip: "Take the newest source lock out of the drafts store", ex: "unlock-source",
			icon: res(unlockIcon), when: screenplayOnly, enabled: sourceUnlockable, run: (*MainWindow).unlockSource},
		{id: "source.relinkFromHere", label: "Relink From Here…", tip: "Link the script to the source as it is now, and lock that", ex: "relink-from-here",
			icon: theme.ViewRefreshIcon, when: screenplayOnly, enabled: sourceRelinkable, run: (*MainWindow).relinkFromHere},
		{id: "file.exportWriter", label: "Export Writer's Version…", tip: "The writer's draft as locked, without production's layers", ex: "export-writer",
			icon: theme.DownloadIcon, when: screenplayOnly, run: func(w *MainWindow) { w.showVersionExport(versionWriter) }},
		{id: "file.exportShooting", label: "Export Shooting Version…", tip: "The shooting script: scene numbers, OMITTED, revisions", ex: "export-shooting",
			icon: theme.DownloadIcon, when: screenplayOnly, run: func(w *MainWindow) { w.showVersionExport(versionShooting) }},
	}
}
