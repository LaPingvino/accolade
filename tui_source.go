// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"

	"github.com/LaPingvino/accolade/internal/prose"
)

// Linking from the source in the terminal (docs/TUI.md): the source's
// list beside the script (tui_side.go) is its reader. A row is the
// source's cursor (its words: what Enter, Go to the Script and Open
// Alone go by); v (or Shift with ↑↓) starts a selection there and the
// rows moved over are selected, word for word as their text runs, and
// the selection stays when the keyboard goes back to the script, to
// choose the part it is linked to. k links it there, a makes a scene of
// it; s shows the cursor's part's stretch selected. The edits and what
// they say are the window's (source_links.go); the source's lock and
// Relink From Here through the drafts store as the window has them
// (stages.go, a sourceFront).

// tuiSourceRuns are the Adaptation menu's commands in the terminal.
func tuiSourceRuns() map[string]func(t *tuiSession, arg string) error {
	do := func(f func(t *tuiSession)) func(t *tuiSession, _ string) error {
		return func(t *tuiSession, _ string) error { f(t); return nil }
	}
	return map[string]func(t *tuiSession, arg string) error{
		"source.link":           do(func(t *tuiSession) { t.linkFromSource(false) }),
		"source.newScene":       do(func(t *tuiSession) { t.linkFromSource(true) }),
		"source.show":           do((*tuiSession).showInSource),
		"source.goScene":        do((*tuiSession).goToScriptFromSource),
		"source.openAlone":      do((*tuiSession).openAloneFromSource),
		"source.next":           do(func(t *tuiSession) { t.stepSourceDifference(1) }),
		"source.previous":       do(func(t *tuiSession) { t.stepSourceDifference(-1) }),
		"source.linkUp":         do((*tuiSession).linkUpScript),
		"source.linkGuess":      do((*tuiSession).linkGuessHere),
		"source.update":         do((*tuiSession).updateSourceLinks),
		"source.sections":       do((*tuiSession).sectionsFromSource),
		"source.learned":        do((*tuiSession).showLearned),
		"source.lock":           do(func(t *tuiSession) { lockSourceIn(t, false, nil) }),
		"source.unlock":         do(func(t *tuiSession) { unlockSourceIn(t) }),
		"source.relinkFromHere": do((*tuiSession).relinkFromHere),
		"source.choose":         (*tuiSession).chooseSourceArg,
		"source.saveAs":         (*tuiSession).saveSourceAsArg,
		"source.keepInside":     do((*tuiSession).toggleSourceInside),
		"file.startScreenplay":  do((*tuiSession).startScreenplayFromSource),
	}
}

// The terminal as a sourceFront (stages.go).

func (t *tuiSession) sourceWhere() string { return T("Adaptation > Choose Source…") }

// autoLockLeft: a .highland not warned about Accolade's files yet.
func (t *tuiSession) autoLockLeft() bool {
	b := t.bundle
	return b != nil && strings.EqualFold(filepath.Ext(b.Path), ".highland") && !b.ours.HighlandWarned
}

func (t *tuiSession) stageAfterStore() {
	t.stages.gen++
	t.revisionGen++
}

// sourceEnv puts the source's state in the commands' rules: a source,
// locked, changed since the lock.
func (t *tuiSession) sourceEnv(e *cmdEnv) {
	if t.markdown {
		return
	}
	e.source = t.sourceRef().Origin != sourceNone
	lock, lockSrc := t.sourceLock()
	e.sourceLocked = lock != nil
	e.sourceChanged = lock != nil && t.src.ref.Origin != -1 && t.src.err == nil && !sameString(lockSrc, t.src.src)
}

// sourceReady reads the source (and shows it beside the script, where a
// pane fits); false, saying why, without a story to link.
func (t *tuiSession) sourceReady() (*sourceState, bool) {
	s := &t.src
	if t.markdown {
		t.setStatus(T("A Markdown document is a source itself"))
		return s, false
	}
	ref := t.sourceRef()
	if ref.Origin == sourceNone {
		t.setStatus(T("No source: %s", t.sourceWhere()))
		return s, false
	}
	if s.readSource(ref, t.sourceText, t.sceneStarts()) {
		t.srcMarkOn, t.srcPicked = false, false
	}
	switch {
	case s.err != nil:
		t.setStatus(T("Could not read it: %s", s.err.Error()))
		return s, false
	case s.screenplay:
		t.setStatus(T("The source is a screenplay: it is compared with the script, not linked"))
		return s, false
	}
	s.now(t.ed.Text(), t.sceneStarts())
	return s, true
}

// sourceBeside shows the source's list beside the script (focus: with
// the keyboard), made again; false on a terminal too narrow for a pane.
func (t *tuiSession) sourceBeside(focus bool) bool {
	if !t.sideFits {
		return false
	}
	k, _ := sideKindOf("source")
	if sd := t.side; sd != nil && sd.kind.id == k.id {
		sd.sub = nil
		t.buildSide()
		if focus && !sd.focus {
			sd.focus = true
		}
		return true
	}
	return t.openSide(k, focus) == nil
}

// srcPick is the selection made in the source's list, if one is.
func (t *tuiSession) srcPick() (srcSpan, bool) {
	if !t.srcPicked || !t.src.selOK {
		return srcSpan{}, false
	}
	return t.src.sel, true
}

// srcRowMoved follows the source list's chosen row: its words are the
// source's cursor; with a selection started, the selection runs from
// where it started to this row.
func (t *tuiSession) srcRowMoved(row int) {
	s := &t.src
	if s.text == nil || row < 0 || row >= len(t.srcOffs) || t.srcOffs[row][0] < 0 {
		return
	}
	r := t.srcOffs[row]
	a, b := r[0], r[1]
	if t.srcMarkOn { // from the row it started at, either way
		a, b = min(a, t.srcMark), max(b, t.srcMarkEnd)
	}
	if sp, ok := s.text.spanOf(a, b); ok {
		s.sel, s.selOK = sp, true
		t.srcPicked = t.srcMarkOn
	}
}

// srcSelect starts a selection at row (or ends the one there is).
func (t *tuiSession) srcSelect(row int) {
	if t.srcMarkOn || t.srcPicked {
		t.srcMarkOn, t.srcPicked = false, false
		t.srcRowMoved(row)
		t.setStatus(T("Selection cleared"))
		return
	}
	if row < 0 || row >= len(t.srcOffs) || t.srcOffs[row][0] < 0 {
		return
	}
	t.srcMarkOn, t.srcMark, t.srcMarkEnd = true, t.srcOffs[row][0], t.srcOffs[row][1]
	t.srcRowMoved(row)
	t.setStatus(T("Selecting: ↑↓ to the last row, then k links it to the script's cursor, a makes it a scene"))
}

// srcRowOf is the source list's row holding rune off of the source's
// text (its first row at or after it).
func (t *tuiSession) srcRowOf(off int) int {
	for i, r := range t.srcOffs {
		if r[0] >= 0 && r[1] > off {
			return i
		}
	}
	return max(len(t.srcOffs)-1, 0)
}

// srcSelected reports whether a row of the source's list is in the
// selection.
func (t *tuiSession) srcSelected(row int) bool {
	if !t.srcPicked || !t.src.selOK || t.src.text == nil || row < 0 || row >= len(t.srcOffs) || t.srcOffs[row][0] < 0 {
		return false
	}
	a, b := t.src.text.offsets(t.src.sel)
	return t.srcOffs[row][0] < b && t.srcOffs[row][1] > a
}

// linkFromSource is Link Selection Here (or New Scene from Selection:
// scene): the selection in the source's list, linked to the script's
// cursor's part (a scene made for it after the cursor's).
func (t *tuiSession) linkFromSource(scene bool) {
	s, ok := t.sourceReady()
	if !ok {
		return
	}
	sp, ok := t.srcPick()
	if !ok {
		t.sourceBeside(true)
		if scene {
			t.setStatus(T("Select the words in the source first: what the new scene adapts"))
		} else {
			t.setStatus(T("Select the words in the source first: a sentence, paragraphs or chapters"))
		}
		return
	}
	starts := t.sceneStarts()
	_, had := linkedChanged(s.now(t.ed.Text(), starts), nil)
	var say string
	if scene {
		heading := s.sourceHeading(sp, t.ed.Text(), t.language, t.sceneHeaders())
		say, _ = s.newSceneIn(t.ed, starts, sp, heading)
		if sd := t.side; sd != nil {
			sd.focus, sd.sub = false, nil // the heading to write
		}
	} else {
		say = s.linkSpanIn(t.ed, starts, sp)
	}
	t.srcMarkOn, t.srcPicked = false, false
	t.afterSourceLink(had)
	t.setStatus(say) // what was linked, over the lock's word (the window's too: the title says the stage)
}

// afterSourceLink follows a link written: the source's list made again;
// the first link of a script that had none locks the source, as
// adapting starts (the window's linksSeen).
func (t *tuiSession) afterSourceLink(had bool) {
	if sd := t.side; sd != nil && sd.kind.id == "source" && t.sideFits {
		t.buildSide()
	}
	if _, found := linkedChanged(t.src.now(t.ed.Text(), t.sceneStarts()), nil); found && !had {
		if lock, _ := t.sourceLock(); lock == nil {
			lockSourceIn(t, true, nil)
		}
	}
}

// showInSource is Show in the Source: the stretch the cursor's part
// adapts (the part around it's, if it has none) selected in the source's
// list, the keyboard there.
func (t *tuiSession) showInSource() {
	s, ok := t.sourceReady()
	if !ok {
		return
	}
	line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	a, b, say, found := s.adaptedStretch(t.ed.Text(), t.sceneStarts(), line)
	if !found {
		t.setStatus(say)
		return
	}
	if sp, ok := s.text.spanOf(a, b); ok {
		s.sel, s.selOK = sp, true
		t.srcPicked = true
	}
	t.srcMarkOn = false
	if t.sourceBeside(true) {
		t.side.base.at = t.srcRowOf(a)
	} else {
		t.showSourceList()
		if t.list != nil {
			t.list.at = t.srcRowOf(a)
		}
	}
	t.setStatus(say)
}

// srcUsed are the script's parts using the words at the source's cursor
// (or the selection's start), the deepest first.
func (t *tuiSession) srcUsed() ([]int, bool) {
	s, ok := t.sourceReady()
	if !ok {
		return nil, false
	}
	if !s.selOK {
		t.sourceBeside(true)
		t.setStatus(T("No part of the script uses these words yet"))
		return nil, false
	}
	used := s.usedBy(t.ed.Text(), t.sceneStarts(), s.sel)
	if len(used) == 0 {
		t.setStatus(T("No part of the script uses these words yet"))
		return nil, false
	}
	return used, true
}

// goToScriptFromSource is Go to the Script from the Source: the part
// using the words at the source's cursor, the deepest first; again, the
// next of them.
func (t *tuiSession) goToScriptFromSource() {
	used, ok := t.srcUsed()
	if !ok {
		return
	}
	s := &t.src
	line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	k, say := s.nextUse(used, s.tree.at(line))
	t.goToLine(s.tree.nodes[k].Line)
	if say == "" {
		say = T("%s adapts this", s.tree.name(k))
	}
	t.setStatus(say)
}

// openAloneFromSource is Open Alone from the Source: the deepest part
// using the words at the source's cursor, open alone.
func (t *tuiSession) openAloneFromSource() {
	used, ok := t.srcUsed()
	if !ok {
		return
	}
	zm{t}.openAloneAt(t.src.tree.nodes[used[0]].Line)
}

// stepSourceDifference is Next (1) or Previous (-1) Difference from the
// Source: with a screenplay as the source, the next scene that differs.
func (t *tuiSession) stepSourceDifference(dir int) {
	s := &t.src
	ref := t.sourceRef()
	if t.markdown || ref.Origin == sourceNone {
		t.setStatus(T("No source: %s", t.sourceWhere()))
		return
	}
	s.readSource(ref, t.sourceText, t.sceneStarts())
	if !s.screenplay {
		t.setStatus(T("Next Difference is for a screenplay as the source (a conversion to fix up); a story's is read, not stepped through"))
		return
	}
	text := t.ed.Text()
	sc := compareWithSource(text, s.src, t.sourceOptions(s.src), nil)
	line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	target, say := sc.stepFrom(t.allDismissedOf(text), line, dir)
	if target >= 0 {
		t.goToLine(target)
		if say == "" {
			_, head := sc.inScene(target, nil)
			say = head
		}
	}
	t.setStatus(say)
}

// sceneGuesses are the script's scenes' guessed links now, by the line of
// their headings (worked out at once: the terminal has no tags beside
// the script to keep).
func (t *tuiSession) sceneGuesses(s *sourceState) map[int]sceneGuess {
	text, starts := t.ed.Text(), t.sceneStarts()
	return guessesByLineOf(guessScenesFor(text, starts, s.now(text, starts), s.passages), text, starts)
}

// linkGuessHere is Link Guess for This Scene…: the cursor's scene's
// guess, to Accept, Adjust (selected in the source, to link the words it
// adapts) or turn down (Not This).
func (t *tuiSession) linkGuessHere() {
	s, ok := t.sourceReady()
	if !ok {
		return
	}
	text := t.ed.Text()
	cur, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	line := sceneLineAt(text, t.sceneStarts(), cur)
	g, ok := t.sceneGuesses(s)[line]
	if line < 0 || !ok || !g.guessed() || g.Last >= len(s.passages) {
		t.setStatus(T("No guess for this scene"))
		return
	}
	l := &tuiList{title: g.Heading, keys: guessTipOf(s.passages, g), ask: true}
	l.rows = []tuiRow{
		{text: T("Accept"), act: func() {
			_, had := linkedChanged(s.now(t.ed.Text(), t.sceneStarts()), nil)
			say := acceptGuessIn(t.ed, t.sceneStarts(), s.passages, line, g)
			t.afterSourceLink(had)
			t.setStatus(say)
		}},
		{text: T("Adjust…"), act: func() {
			t.goToLine(line)
			a, _ := s.text.offsets(wholeSpan(g.First, g.Last))
			s.sel, s.selOK, t.srcPicked, t.srcMarkOn = wholeSpan(g.First, g.Last), true, true, false
			if t.sourceBeside(true) {
				t.side.base.at = t.srcRowOf(a)
			}
			t.setStatus(T("The guess is selected in the source: select the words this scene adapts, then Link Selection Here"))
		}},
		{text: T("Not This"), act: func() {
			if say := notThisIn(t, s.passages, g); say != "" {
				t.setStatus(say)
			}
		}},
	}
	t.showList(l)
}

// linkUpScript is Link Up the Script…: the guesses in one list, each
// checked; Space (or x) unchecks one, l writes those checked, one undo
// step.
func (t *tuiSession) linkUpScript() {
	s, ok := t.sourceReady()
	if !ok {
		return
	}
	text, starts := t.ed.Text(), t.sceneStarts()
	lines, labels, gs := linkUpRows(t.sceneGuesses(s), text, starts, s.passages)
	if len(lines) == 0 {
		t.setStatus(T("Link Up: no scene without a link reads surely enough like a part of the source"))
		return
	}
	checked := make([]bool, len(lines))
	for k := range checked {
		checked[k] = true
	}
	verb := T("Link Up")
	l := &tuiList{title: T("Link Up the Script"), keys: T("Guesses from the words and the scenes' order: rough. Nothing is written until Link Up; Undo takes it all back at once."), ask: true}
	rowText := func(k int) string {
		box := "[ ] "
		if checked[k] {
			box = "[x] "
		}
		return box + labels[k]
	}
	write := func() {
		var ls []int
		var gw []sceneGuess
		for k := range lines {
			if checked[k] {
				ls, gw = append(ls, lines[k]), append(gw, gs[k])
			}
		}
		t.list = nil
		if len(ls) == 0 {
			return
		}
		_, had := linkedChanged(s.now(t.ed.Text(), starts), nil)
		say := linkUpWriteIn(t.ed, starts, s.passages, ls, gw)
		t.afterSourceLink(had)
		t.setStatus(say)
	}
	for k := range lines {
		l.rows = append(l.rows, tuiRow{text: rowText(k)})
	}
	l.rows = append(l.rows, tuiRow{}, tuiRow{text: verb, act: write})
	l.hints = []tuiKeyHint{{"Space", T("Check")}, {"l", verb}}
	l.more = func(k tuiKey, row int) bool {
		switch {
		case k.ctrl || k.alt:
			return false
		case (k.r == ' ' || k.r == 'x') && row < len(lines):
			checked[row] = !checked[row]
			l.rows[row].text = rowText(row)
			return true
		case k.r == 'l':
			write()
			return true
		}
		return false
	}
	t.showList(l)
}

// updateSourceLinks is Update Source Links.
func (t *tuiSession) updateSourceLinks() {
	if s, ok := t.sourceReady(); ok {
		t.setStatus(updateLinksIn(t.ed, s.passages))
	}
}

// sectionsFromSource is Source Headings as Sections.
func (t *tuiSession) sectionsFromSource() {
	if s, ok := t.sourceReady(); ok {
		t.setStatus(s.sectionsIn(t.ed, t.sceneStarts()))
	}
}

// showLearned is What Accolade Learned…: the lessons in the script's
// adaptation block; x (or Delete) forgets one.
func (t *tuiSession) showLearned() {
	if t.markdown {
		return
	}
	if t.sourceRef().Origin == sourceNone {
		t.setStatus(T("No source: %s", t.sourceWhere()))
		return
	}
	ls := lessonsOf(learnedOf(t.ed.Text()))
	if len(ls) == 0 {
		t.setStatus(T("Accolade has learned nothing from your writing yet"))
		return
	}
	l := &tuiList{title: T("What Accolade learned (%d)", len(ls)), ask: true}
	for _, ls := range ls {
		l.rows = append(l.rows, tuiRow{text: ls.text})
	}
	l.hints = []tuiKeyHint{{"x", T("Forget")}}
	l.more = func(k tuiKey, row int) bool {
		if k.ctrl || k.alt || !(k.r == 'x' || k.name == "Delete") || row >= len(ls) {
			return false
		}
		say := forgetLessonIn(t, ls[row], &t.learn)
		t.list = nil
		t.showLearned()
		if say != "" {
			t.setStatus(say)
		}
		return true
	}
	t.showList(l)
}

// relinkFromHere is Relink From Here…: the links looked at again from
// the locked source to the source as it is now (written where certain),
// then the source locked as it is now, after asking.
func (t *tuiSession) relinkFromHere() {
	s, ok := t.sourceReady()
	if !ok {
		return
	}
	lock, lockSrc := t.sourceLock()
	if lock == nil { // measured from the session's first reading: locking is all
		lockSourceIn(t, false, nil)
		return
	}
	if sameString(lockSrc, s.src) {
		t.setStatus(T("The source is as %s has it: nothing to relink", lock.Name))
		return
	}
	changed, _ := linkedChanged(s.now(t.ed.Text(), t.sceneStarts()), changedPassages(passagesOf(lockSrc), s.passages))
	locks, _ := t.sourceLocks()
	verb := T("Relink From Here")
	askerOf(t).askYesNo(verb, relinkAsk(*lock, len(changed), len(locks)), verb, T("Cancel"), false, func(a answer) {
		if a != answerYes {
			return
		}
		script := t.ed.Text()
		edits, c, _, _ := relinkFixes(script, passagesOf(lockSrc), s.passages)
		if len(edits) > 0 {
			applyLinkEditsIn(t.ed, edits)
			t.setStatus(T("The source changed: %s (Undo takes them back)", c.String()))
		} else if c.check > 0 {
			t.setStatus(T("The source changed: %s", c.String()))
		}
		said := t.status
		lockSourceIn(t, false, func(bool) {
			if said != "" {
				t.setStatus(said + " · " + t.status)
			}
		})
	})
}

// chooseSourceArg is Choose Source…: a story (or a screenplay) to be the
// script's source, kept by Accolade (or put in its bundle), its path
// typed.
func (t *tuiSession) chooseSourceArg(arg string) error {
	if t.markdown {
		return errors.New(T("A Markdown document is a source itself"))
	}
	return t.withPath(arg, cmd("source.choose").labelIn(t.cmdEnv()), func(p string) error {
		md, err := t.readSourceFile(p)
		if err != nil {
			return fmt.Errorf(T("could not use %s as the source: %v"), filepath.Base(p), err)
		}
		name := p
		if slices.Contains(screenplaySourceExts, strings.ToLower(filepath.Ext(p))) {
			name = fountainName(p)
		}
		if t.bundle != nil {
			nb, err := saveBundleSource(t.bundle, []byte(md))
			if err != nil {
				return fmt.Errorf(T("could not write the source into %s: %v"), filepath.Base(t.bundle.Path), err)
			}
			t.bundle = nb
			t.setStatus(T("Source: %s, put in %s", filepath.Base(p), filepath.Base(t.bundle.Path)))
		} else {
			if err := t.keepChosenCopy(name, md); err != nil {
				return err
			}
			t.setStatus(T("Source: %s, kept by Accolade", filepath.Base(name)))
		}
		t.src = sourceState{ref: sourceRef{Origin: -1}} // read again
		t.srcMarkOn, t.srcPicked = false, false
		said := t.status
		t.sourceBeside(false)
		t.setStatus(said)
		return nil
	})
}

// readSourceFile reads a file to be a source: a screenplay (Fountain,
// Final Draft, a PDF, another app's) as the editor has a script's text,
// else a story as Markdown.
func (t *tuiSession) readSourceFile(p string) (string, error) {
	ext := strings.ToLower(filepath.Ext(p))
	var text string
	switch {
	case ext == ".pdf":
		how, _ := t.pdfReadFor(p)
		how.progress = func(n, pages int) { t.tell(T("Read %d of %d pages", n, pages)) }
		o, err := t.readFile(p, how)
		if err != nil {
			return "", err
		}
		text = o.text
	case slices.Contains(screenplaySourceExts, ext):
		oc, err := t.readOutside(p)
		if err != nil {
			return "", err
		}
		text = oc.text
	default:
		md, _, _, err := toMarkdown(p)
		return md, err
	}
	text = withoutIndents(text, t.sceneStarts())
	if !screenplayShaped(text, t.sceneStarts()) {
		t.setStatus(T("%s does not read as a screenplay: its text is the source, as passages", filepath.Base(p)))
	}
	return text, nil
}

// saveSourceAsArg is Save Source As…: the source, wherever it is kept,
// written out as Markdown to the path typed (its name offered).
func (t *tuiSession) saveSourceAsArg(arg string) error {
	r := t.sourceRef()
	if r.Origin == sourceNone {
		return errors.New(T("No source: %s", t.sourceWhere()))
	}
	md, err := t.sourceText(r)
	if err != nil {
		return err
	}
	save := func(p string) {
		if err := writeFileAtomic(p, []byte(md)); err != nil {
			t.setStatus(fmt.Errorf(T("could not save the source: %v"), err).Error())
			return
		}
		t.setStatus(T("Source saved as %s", filepath.Base(p)))
	}
	if arg = strings.TrimSpace(arg); arg != "" {
		save(t.pathOf(arg))
		return nil
	}
	dir := "."
	if t.currentFile != "" {
		dir = filepath.Dir(t.currentFile)
	}
	t.ask(strings.TrimSuffix(cmd("source.saveAs").labelIn(t.cmdEnv()), "…")+":", filepath.Join(dir, t.sourceName(r)), nil, func(p string) {
		if p = strings.TrimSpace(p); p == "" {
			return
		}
		p = t.pathOf(p)
		if _, err := os.Stat(p); err == nil {
			t.confirm(T("%s exists. Replace it?", filepath.Base(p)), func() { save(p) })
			return
		}
		save(p)
	})
	return nil
}

// toggleSourceInside is Keep Source in the Script: the source moved into
// the script's end as a boneyard block, or out of it again.
func (t *tuiSession) toggleSourceInside() {
	in := t.sourceRef().Origin != sourceInside
	err := keepSourceInsideIn(t, in, func(md string) error {
		nb, err := saveBundleSource(t.bundle, []byte(md))
		if err == nil {
			t.bundle = nb
		}
		return err
	})
	switch {
	case err != nil:
		t.setStatus(err.Error())
	case in:
		t.setStatus(T("The source is kept in the script now, at its end"))
	default:
		t.setStatus(T("The source is kept by Accolade now, out of the script"))
	}
}

// showSourceList lists the source's passages (View > Source Pane), each
// wrapped to the width it is shown at: those the cursor's part of the
// script adapts marked (▸; the part around it's, if it has none of its
// own), and under the title where that is; the selection made in it
// marked. Enter on a row goes to the part of the script using its
// words, the deepest first; the keys of linking are the list's own.
func (t *tuiSession) showSourceList() {
	s := &t.src
	title := T(cmd("view.source").label)
	t.srcOffs = nil
	ref := t.sourceRef()
	if ref.Origin == sourceNone {
		t.showList(&tuiList{title: title, rows: tuiWrapRows(noSourceText(), t.listCols())})
		return
	}
	starts := t.sceneStarts()
	if s.readSource(ref, t.sourceText, starts) {
		t.srcMarkOn, t.srcPicked = false, false
	}
	title = ref.describe()
	switch {
	case s.err != nil:
		t.showList(&tuiList{title: title, rows: tuiWrapRows(T("Could not read it: %s", s.err.Error()), t.listCols())})
		return
	case s.screenplay:
		l := &tuiList{title: T("%s · a screenplay", ref.describe())}
		for _, ln := range strings.Split(s.src, "\n") {
			l.rows = append(l.rows, tuiRow{text: ln})
		}
		l.hints = []tuiKeyHint{{"j", T(cmd("source.next").ribbonLabel)}, {"J", T(cmd("source.previous").ribbonLabel)}}
		l.more = func(k tuiKey, _ int) bool {
			if k.ctrl || k.alt || k.r != 'j' && k.r != 'J' {
				return false
			}
			t.stepSourceDifference(map[bool]int{true: -1, false: 1}[k.r == 'J'])
			return true
		}
		t.showList(l)
		return
	}
	s.now(t.ed.Text(), starts)
	l := &tuiList{title: title}
	first := map[int]int{} // a passage's first row
	cols := t.listCols()
	runes := []rune(s.text.text)
	var offs [][2]int
	for p, ps := range s.passages {
		if !ps.linkable() {
			continue
		}
		at := s.text.at[p]
		shown := string(runes[at:min(at+s.text.runes[p], len(runes))])
		if len(l.rows) > 0 {
			l.rows = append(l.rows, tuiRow{})
			offs = append(offs, [2]int{-1, -1})
		}
		first[p] = len(l.rows)
		for _, w := range tuiWrapSpans(shown, cols) {
			text := w.text
			if ps.Kind == prose.Heading {
				text = strings.ToUpper(text)
			}
			row := len(l.rows)
			l.rows = append(l.rows, tuiRow{text: text, act: func() {
				if !t.srcPicked {
					t.srcRowMoved(row) // the row is the source's cursor
				}
				t.goToScriptFromSource()
			}})
			offs = append(offs, [2]int{at + w.from, at + w.to})
		}
	}
	t.srcOffs = offs
	rowsOf := func(p int) []int {
		var out []int
		for r := first[p]; r < len(l.rows) && l.rows[r].act != nil; r++ {
			out = append(out, r)
		}
		return out
	}
	var lit sourceLit
	litKey := -1
	litFor := func() sourceLit {
		if s.tree == nil || len(s.tree.nodes) == 0 {
			return sourceLit{above: -1}
		}
		line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
		if k := s.tree.at(line); k != litKey {
			lit, litKey = s.litFor(k), k
		}
		return lit
	}
	l.here = func() []int {
		lt := litFor()
		sps := lt.strong
		if len(sps) == 0 {
			sps = lt.soft
		}
		var out []int
		for _, p := range passagesIn(sps) {
			if _, ok := first[p]; ok {
				out = append(out, rowsOf(p)...)
			}
		}
		return out
	}
	l.say = func() string { return litFor().where }
	l.marked = t.srcSelected
	l.moved = func(row int, shift bool) {
		if shift && !t.srcMarkOn && !t.srcPicked && row >= 0 {
			// Shift with ↑↓ starts the selection where the row was
			if prev := l.prev; prev >= 0 && prev < len(offs) && offs[prev][0] >= 0 {
				t.srcMarkOn, t.srcMark, t.srcMarkEnd = true, offs[prev][0], offs[prev][1]
			}
		}
		t.srcRowMoved(row)
	}
	env := t.cmdEnv()
	short := func(id string) string { return cmd(id).ribbonLabelIn(env) }
	keys := []struct {
		r  rune
		id string
	}{{'k', "source.link"}, {'a', "source.newScene"}, {'s', "source.show"}, {'o', "source.goScene"}, {'O', "source.openAlone"},
		{'g', "source.linkGuess"}, {'L', "source.linkUp"}, {'h', "source.sections"}, {'l', "source.learned"}}
	l.hints = []tuiKeyHint{{"v", T("Select")}}
	for _, k := range keys[:4] {
		l.hints = append(l.hints, tuiKeyHint{string(k.r), short(k.id)})
	}
	runs := tuiSourceRuns()
	l.more = func(k tuiKey, row int) bool {
		if k.ctrl || k.alt {
			return false
		}
		if k.r == 'v' || k.r == ' ' {
			t.srcSelect(row)
			return true
		}
		for _, key := range keys {
			if key.r == k.r {
				if row >= 0 && !t.srcPicked {
					t.srcRowMoved(row) // the row is the source's cursor
				}
				_ = runs[key.id](t, "")
				return true
			}
		}
		return false
	}
	t.showList(l)
}

// tuiWrapped is a row of text wrapped: its text and the runes of the
// text it comes from, [from, to).
type tuiWrapped struct {
	text     string
	from, to int
}

// tuiWrapSpans is text wrapped at cols as tuiWrapRows does (one line,
// the words kept whole where they fit), each row with where it is in
// text.
func tuiWrapSpans(text string, cols int) []tuiWrapped {
	cols = max(cols, 10)
	var out []tuiWrapped
	r := []rune(text)
	start, end := -1, 0 // the row's first and past its last rune
	line, w := "", 0
	flush := func() {
		if start >= 0 {
			out = append(out, tuiWrapped{text: line, from: start, to: end})
		}
		start, line, w = -1, "", 0
	}
	for i := 0; i < len(r); {
		for i < len(r) && (r[i] == ' ' || r[i] == '\t' || r[i] == '\n') {
			i++
		}
		if i >= len(r) {
			break
		}
		j := i
		for j < len(r) && r[j] != ' ' && r[j] != '\t' && r[j] != '\n' {
			j++
		}
		word := string(r[i:j])
		ww := runewidth.StringWidth(word)
		if w > 0 && w+1+ww > cols {
			flush()
		}
		for ww > cols { // a word longer than the row: cut
			cut := runewidth.Truncate(word, cols, "")
			n := len([]rune(cut))
			if start < 0 {
				start = i
			}
			line, end = line+cut, i+n
			flush()
			i += n
			word = string(r[i:j])
			ww = runewidth.StringWidth(word)
		}
		if start < 0 {
			start = i
		}
		if w > 0 {
			line += " "
			w++
		}
		line += word
		w += ww
		end = j
		i = j
	}
	flush()
	if len(out) == 0 {
		out = []tuiWrapped{{}}
	}
	return out
}

// startScreenplayFromSource is File > Start a Screenplay from This
// Source on a Markdown document in the terminal: a new screenplay with
// this document as its source, its chapters linked as sections.
func (t *tuiSession) startScreenplayFromSource() {
	if !t.markdown {
		return
	}
	md := t.ed.Text()
	name := cmp.Or(t.currentFile, t.suggestedName, "story.md")
	file := ""
	if t.currentFile != "" && t.bundle == nil && !t.hasChanges && !inBrowser {
		file = t.currentFile
	}
	start := func() {
		t.newDoc(false, "")
		langNote := ""
		if lang, sure := readingLanguage(md, ""); sure && sceneConf(lang) != nil && lang != t.language {
			t.setLanguage(lang)
			langNote = T("; the script's language is the story's, %s (Edit > Script Language…)", lang)
		}
		ps := passagesOf(md)
		title := sourceTitle(md, name)
		text := scriptFromSource(title, ps, time.Now())
		t.ed.SetText(text)
		t.ed.SetCursorOffset(len([]rune(text)))
		t.suggestedName = strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)) + ".fountain"
		t.hasChanges = true
		if file != "" {
			t.rememberSource("", file)
		} else if err := t.keepChosenCopy(name, md); err != nil {
			t.setStatus(err.Error())
			return
		}
		t.src = sourceState{ref: sourceRef{Origin: -1}} // read again
		t.srcMarkOn, t.srcPicked = false, false
		t.sourceBeside(false)
		t.setStatus(T("A screenplay from “%s”: its chapters as sections, each linked to its chapter; rename, merge and move them as you like%s", title, langNote))
	}
	if !t.hasChanges || md == t.filledWith {
		start()
		return
	}
	t.confirm(T("You have unsaved changes. Create a new file anyway?"), start)
}
