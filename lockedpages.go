// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"unicode/utf8"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/lexington/cli"
	"github.com/LaPingvino/lexington/lex"
)

// Production, step 5 (docs/PRODUCTION.md §11): locked pages.
//
// Production > Lock Pages keeps the pages as the PDF prints them now (the
// export's settings): each page's number and where it starts, anchored by
// words (Lexington's lex.PageLock: the scene it starts in, its first
// words, the words before it), so an edit elsewhere, in any program, does
// not move it. The lock is in the production block, a line per page under
// its "pages:" line, which also holds the layout the pages were locked in
// (paper, CONTINUEDs, script format, pagination):
//
//	/* Production
//	scene numbers: locked, 10A
//	pages: locked, letter, format screenplay, pagination all
//	  1 -:  / int kitchen day anna stands at the window
//	  2 3: and the rain goes on / anna turns
//	*/
//
// The block is the lock's one home, for a bundle too: Undo takes a lock
// back like any edit, the lock survives a flattening to plain Fountain and
// an edit in another program, and the words it holds are a few kilobytes
// for a feature. (PRODUCTION.md §4 had planned pages.json in the bundle.)
//
// A locked script exports and previews in its lock's layout (whatever the
// Export dialog says of paper, format and pagination): text that grew goes
// onto A-pages (12A), a page whose text is gone gives its number to the
// one before (12-13), a page that shrank stays short. Revised pages only
// prints the changed pages with their A-pages. Lock Pages on a locked
// script locks again with the A-pages (Final Draft's Lock A Pages), as
// every Issue does; the first revision's Issue offers to lock the pages
// as the issue before it printed them. Unlock Pages… takes the lock out.
// Print (through HTML) does not keep locked pages; filters (tags, sides)
// leave them out too.

// continuedsPref is the setting of the scenes' CONTINUEDs in the PDF.
const continuedsPref = "export-continueds"

// pageLockOf is the script's page lock, nil for none.
func pageLockOf(text string) *pageLock {
	inside, ok := productionBlock(text)
	if !ok {
		return nil
	}
	return pageLockIn(inside)
}

// pageLockIn is the page lock in a production block's inside (nil none).
func pageLockIn(inside string) *pageLock {
	l := lex.ParsePageLock(inside)
	if l == nil {
		return nil
	}
	pl := &pageLock{lock: l}
	if from, _, ok := lex.PageLockLines(inside); ok {
		_, value, _ := strings.Cut(strings.Split(inside, "\n")[from], ":")
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if f, ok := strings.CutPrefix(part, "format "); ok {
				pl.format = strings.TrimSpace(f)
			}
			if p, ok := strings.CutPrefix(part, "pagination "); ok {
				pl.pagination = strings.TrimSpace(p)
			}
		}
	}
	return pl
}

// pageLock is a script's locked pages, with the format and pagination
// they were locked in (Accolade's; Lexington's lock has paper and
// CONTINUEDs).
type pageLock struct {
	lock               *lex.PageLock
	format, pagination string
}

// text is the lock as the block's lines.
func (l pageLock) text() string {
	head, rest, _ := strings.Cut(l.lock.Text(), "\n")
	if l.format != "" {
		head += T(", format %s", l.format)
	}
	if l.pagination != "" {
		head += T(", pagination %s", l.pagination)
	}
	if rest == "" {
		return head
	}
	return head + "\n" + rest
}

// withPageLock is the block's inside with the lock's lines set (nil:
// taken out), in their place, else at the end; the other lines kept.
func withPageLock(inside string, l *pageLock) string {
	var lines []string
	if inside != "" {
		lines = strings.Split(inside, "\n")
	}
	var add []string
	if l != nil {
		add = strings.Split(l.text(), "\n")
	}
	if from, to, ok := lex.PageLockLines(inside); ok {
		lines = append(append(append([]string(nil), lines[:from]...), add...), lines[to:]...)
	} else {
		lines = append(lines, add...)
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

// applyTo is an export job in the lock's layout, keeping its pages.
func (l pageLock) applyTo(j exportJob) exportJob {
	j.lock = l.lock
	j.continueds = l.lock.Continueds
	if l.format != "" {
		j.format = l.format
	}
	j.pagination = l.pagination
	return j
}

// withLockedPages is the job as it exports content: in its page lock's
// layout, for a PDF or an FDX of the whole script (a PDF's lock made from
// lockFrom first: withIssuedPages).
func withLockedPages(content, to string, j exportJob) exportJob {
	j.mergeOmitted = omittedRunsPrinted(content)
	if j.lock == nil && j.lockFrom != "" && to == "pdf" {
		if l, err := cli.LockPages(j.script(j.lockFrom), j.options("pdf", "")); err == nil {
			j.lock = &l
		}
	}
	if j.lock != nil || (to != "pdf" && to != "fdx") || len(j.tags) > 0 || j.character != "" {
		return j
	}
	if l := pageLockOf(content); l != nil {
		return l.applyTo(j)
	}
	return j
}

// withIssuedPages is a PDF job of text in the pages its revision prints
// against: the block's lock is the last issue's pages, which the next
// revision is written against; the last issue itself, while the script
// is as issued, prints against the issue before's (its A-pages new
// pages, a page whose text went "12-13"): that issue's lock, or its pages
// as they printed when it had none (the first lock, offered at the first
// revision's Issue).
func (w *docFile) withIssuedPages(j exportJob, text string) exportJob {
	cur := pageLockOf(text)
	if cur == nil || j.lock != nil || len(j.tags) > 0 || j.character != "" {
		return j
	}
	chain, err := w.revisionChainNow()
	if err != nil || chain == nil || len(chain.issues) < 2 {
		return j
	}
	last, prev := chain.issues[len(chain.issues)-1], chain.issues[len(chain.issues)-2]
	if !sameLines(last.lines, bodyLines(text)) {
		return j
	}
	if prev.lock != nil {
		return prev.lock.applyTo(j)
	}
	j = cur.applyTo(j)
	j.lock, j.lockFrom = nil, strings.Join(prev.lines, "\n")
	return j
}

// withOfficialPages is the job in the official line's locked pages
// (versions_style.go), in the Rigid style, when the script's production
// block has no lock of its own: the block is a copy of the lock the last
// sent-out version went out with, and the version holds it still (a
// block taken out by hand, a copy without it). The block's own lock,
// when there is one, is newer or the same.
func (w *docFile) withOfficialPages(j exportJob, text string) exportJob {
	if !w.rigid() || pageLockOf(text) != nil || j.lock != nil || j.lockFrom != "" || len(j.tags) > 0 || j.character != "" {
		return j
	}
	chain, err := w.revisionChainNow()
	if err != nil || chain == nil {
		return j
	}
	for i := len(chain.issues) - 1; i >= 0; i-- {
		if l := chain.issues[i].lock; l != nil {
			return l.applyTo(j)
		}
	}
	return j
}

// lockJob is the export the pages are locked by: the export's settings,
// a lock's own layout when there is one.
func (w *docFile) lockJob(text string) exportJob {
	j := w.layoutJob()
	j.mergeOmitted = omittedRunsPrinted(text)
	if l := pageLockOf(text); l != nil {
		j = l.applyTo(j)
	}
	return j
}

// lockedPagesOf locks the pages of body as job prints them: in the
// background, the lock given to done on the UI thread.
func lockedPagesOf(body string, job exportJob, done func(*pageLock, error)) {
	go func() {
		l, err := cli.LockPages(job.script(body), job.options("pdf", ""))
		uiDo(func() {
			if err != nil {
				done(nil, err)
				return
			}
			done(&pageLock{lock: &l, format: job.format, pagination: job.pagination}, nil)
		})
	}()
}

// lockedPagesIn is lockedPagesOf in s's front end: the window's in the
// background, a terminal's at once (it says so first).
func lockedPagesIn(s session, body string, job exportJob, done func(*pageLock, error)) {
	if _, ok := s.(*MainWindow); ok {
		lockedPagesOf(body, job, done)
		return
	}
	l, err := cli.LockPages(job.script(body), job.options("pdf", ""))
	if err != nil {
		done(nil, err)
		return
	}
	done(&pageLock{lock: &l, format: job.format, pagination: job.pagination}, nil)
}

// writePageLock puts a lock into the production block (nil takes it
// out), as one undo step with extra (other lines of the block's inside:
// may be nil), the cursor kept.
func (w *MainWindow) writePageLock(l *pageLock, extra func(inside string) string) {
	writePageLockIn(w.textEditor, l, extra)
}

// writePageLockIn is writePageLock in editor e.
func writePageLockIn(e *editor.ScriptEditor, l *pageLock, extra func(inside string) string) {
	text := e.Text()
	inside, _ := productionBlock(text)
	inside = withPageLock(inside, l)
	if extra != nil {
		inside = extra(inside)
	}
	start, end, block := withProductionBlock(text, inside)
	if strings.TrimSpace(inside) == "" {
		block = ""
		if end == utf8.RuneCountInString(text) {
			block = "\n"
		}
	}
	e.Edit(func(b *buffer.Buffer) {
		c := b.Cursor()
		b.Group(func() {
			b.Replace(start, end, block)
			b.SetCursor(min(c, utf8.RuneCountInString(b.Text())), false)
		})
	})
}

// lockPages locks the pages as the script prints now (again, with its
// A-pages, when locked).
func (w *MainWindow) lockPages() { lockPagesIn(w) }

// lockPagesIn is Lock Pages in any session.
func lockPagesIn(s session) {
	e := s.scriptEditor()
	if s.isMarkdown() || e == nil {
		return
	}
	text := e.Text()
	again := pageLockOf(text) != nil
	job := s.doc().lockJob(text)
	s.setStatus(T("Locking the pages..."))
	if t, ok := s.(*tuiSession); ok {
		t.tell(T("Locking the pages..."))
	}
	lockedPagesIn(s, text, job, func(l *pageLock, err error) {
		if err != nil {
			s.setStatus("")
			showErrorIn(s, err)
			return
		}
		if e.Text() != text {
			s.setStatus(T("The script changed while its pages were laid out: lock them again"))
			return
		}
		writePageLockIn(e, l, nil)
		s.setStatus(lockedStatus(l, again))
	})
}

// lockedStatus says what a lock did.
func lockedStatus(l *pageLock, again bool) string {
	n := len(l.lock.Pages)
	paper := strings.ToUpper(l.lock.Paper[:1]) + l.lock.Paper[1:]
	if l.lock.Paper != "letter" {
		paper = strings.ToUpper(l.lock.Paper)
	}
	if again {
		return T("Pages locked again: %s (their A-pages kept), on %s", TN(n, "%d page", "%d pages"), paper)
	}
	return T("Pages locked: %s on %s. Text that grows goes onto A-pages (12A); the export keeps this layout", TN(n, "%d page", "%d pages"), paper)
}

// unlockPages asks, then takes the page lock out.
func (w *MainWindow) unlockPages() { unlockPagesIn(w) }

// unlockPagesIn is Unlock Pages… in any session.
func unlockPagesIn(s session) {
	e := s.scriptEditor()
	if s.isMarkdown() || e == nil {
		return
	}
	if pageLockOf(e.Text()) == nil {
		s.setStatus(T("The pages are not locked"))
		return
	}
	confirmIn(s, T("Unlock Pages"), T("The pages are numbered as they fall again: A-pages go, and a page's text moves to where it fits.\nUnlock?"), func() {
		writePageLockIn(e, nil, nil)
		s.setStatus(T("Pages unlocked; they are numbered as they fall"))
	})
}
