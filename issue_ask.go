// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/LaPingvino/lexington/versions"
)

// Issue Draft…, Record as Sent Out… and Withdraw Last Issue… asked in
// either front end (ask.go), the issuing itself issueIn's
// (revisions.go) and the withdrawing issue_undo.go's.

// checkDate says what is wrong with a date as typed (2026-11-20).
func checkDate(s string) error {
	if _, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(s), time.Local); err != nil {
		return errors.New(T("the date is written as 2026-11-20"))
	}
	return nil
}

// dateOf is a date as typed (checkDate's).
func dateOf(s string) time.Time {
	t, _ := time.ParseInLocation("2006-01-02", strings.TrimSpace(s), time.Local)
	return t
}

// askIssueIn is Issue Draft…: its date, and whether to lock the pages,
// then the script issued as the next set.
func askIssueIn(f versionsFront) {
	w, e := f.doc(), f.scriptEditor()
	if w.markdown || e == nil {
		return
	}
	chain, err := w.revisionChainNow()
	if err != nil {
		showErrorIn(f, err)
		return
	}
	set := chain.nextSet(time.Now())
	first := chain == nil || len(chain.issues) == 0
	var what string
	switch {
	case first && len(chain.reserved) > 0:
		what = T("Issue the script as it is now as %s: the production draft, kept with the script (%s was withdrawn: its colour stays its own). From now on each change is marked, in the next colour (%s), until it is issued too.", set.Name, strings.Join(chain.reserved, ", "), chain.nextSetAfter(set).Name)
	case first:
		what = T("Issue the script as it is now as the White draft: the production draft, kept with the script. From now on each change is marked, in the next colour (%s), until it is issued too.", w.revisionOrder().Name(1))
	default:
		what = T("Issue the script as it is now as the %s revision: the lines changed since %s are its marks. The changes after it are %s.", set.Name, chain.issues[len(chain.issues)-1].set.Name, chain.nextSetAfter(set).Name)
	}
	if first && !sceneLockOf(e.Text()).locked {
		what += T("\n\nIssuing White locks the scene numbers first (Production > Lock Scene Numbers).")
	}
	locked := pageLockOf(e.Text()) != nil
	if locked {
		what += T("\n\nThe locked pages are locked again with their A-pages, as %s prints them.", set.Name)
	}
	// the first revision: offer to lock the pages as the issue before
	// printed them, so that this one's changed pages are A-pages
	lockLabel, lockOn := "", false
	if first && !locked { // White: the pages locked as it prints them (Blue's changes go onto A-pages)
		lockLabel, lockOn = T("Lock the pages as White prints them"), true
		what += T("\n\nLocked, each page keeps its number from now on: a page that grows goes on to an A-page (12A).")
	}
	if !first && !locked {
		last := chain.issues[len(chain.issues)-1]
		lockLabel, lockOn = T("Lock the pages as %s printed them", last.set.Name), len(chain.issues) == 1
		what += T("\n\nLocked, each page keeps its number: a page that grew goes on to an A-page (12A).")
	}
	fields := []askField{{kind: askNote, note: what}, {label: T("Date"), kind: askText, text: time.Now().Format("2006-01-02"), check: checkDate}}
	if lockLabel != "" {
		fields = append(fields, askField{kind: askCheck, note: lockLabel, on: lockOn})
	}
	fields = append(fields, askField{kind: askNote, note: draftsWhere(w)})
	askerOf(f).askForm(askForm{title: T("Issue %s", set.Name), ok: T("Issue"), fields: fields}, func(fs []askField) {
		day := dateOf(fs[1].text)
		set.Date = day
		lockFrom, lockNow := "", false
		if lockLabel != "" && fs[2].on {
			if first {
				lockNow = true
			} else {
				lockFrom = strings.Join(chain.issues[len(chain.issues)-1].lines, "\n")
			}
		}
		if t, ok := f.(*tuiSession); ok {
			t.tell(T("Issuing %s…", set.Name))
		}
		issueIn(f, set, versions.Version{}, lockFrom, lockNow, func(_ versions.Version, err error) {
			if err != nil {
				showErrorIn(f, fmt.Errorf(T("could not issue %s: %v"), set.Name, err))
				return
			}
			f.setStatus(T("%s issued (%s): changes from now on are marked %s", set.Name, day.Format("2 Jan 2006"), chain.nextSetAfter(set).Name))
		})
	})
}

// askSentOutIn is Record as Sent Out…: its name (the next colour, for a
// screenplay), who it went to, its date; then recordSentOutIn. If a peer
// in a shared session just saved a copy, records that exact snapshot with
// To pre-filled with their name.
func askSentOutIn(f versionsFront) {
	w, e := f.doc(), f.scriptEditor()
	if e == nil {
		return
	}
	if w.pendingHandOff != nil {
		askSentOutForHandOff(f, w.pendingHandOff)
		return
	}
	h, err := versions.Read(w.extrasHome())
	if err != nil {
		showErrorIn(f, err)
		return
	}
	var name, what string
	if w.markdown {
		name = T("Version %d", len(h.MainVersions())+1)
		what = T("Kept as it is now: strict and comparable, never changed. Compare it with the document later, or continue from it.")
	} else {
		chain, err := w.revisionChainNow()
		if err != nil {
			showErrorIn(f, err)
			return
		}
		set := chain.nextSet(time.Now())
		name = set.Name
		what = T("Kept as %s: strict and comparable, never changed. The changes after it are marked against it.", set.Name)
		if !sceneLockOf(e.Text()).locked {
			what += "\n\n" + T("The scene numbers are written into the headings (#12#), so other programs see them too.")
		}
	}
	to := peersHereNames(w)
	if to == "" && w.settings != nil {
		to = w.settings.GetString(sentToPref)
	}
	fields := []askField{
		{kind: askNote, note: what},
		{label: T("Name"), kind: askText, text: name, check: func(s string) error {
			if strings.TrimSpace(s) == "" {
				return errors.New(T("a version has a name"))
			}
			return nil
		}},
		{label: T("To"), kind: askText, text: to, placeholder: T("a producer, an editor, a contest…")},
		{label: T("Date"), kind: askText, text: time.Now().Format("2006-01-02"), check: checkDate},
		{kind: askNote, note: draftsWhere(w)},
	}
	askerOf(f).askForm(askForm{title: T("Record as Sent Out"), ok: T("Record"), fields: fields}, func(fs []askField) {
		recordSentOutIn(f, strings.TrimSpace(fs[1].text), strings.TrimSpace(fs[2].text), dateOf(fs[3].text), func(d versions.Version, err error) {
			if err != nil {
				showErrorIn(f, fmt.Errorf(T("could not record it as sent out: %v"), err))
				return
			}
			f.setStatus(T("“%s” recorded as sent out", d.Name))
		})
	})
}

// recordSentOutIn keeps the script as it is now as a sent-out version
// named name, gone to to on day. A screenplay's is the next revision set
// (issueIn: the scene numbers written into the headings, the revision
// line, the pages locked again if they are locked); a Markdown
// document's is its text as it is. done gets the version.
func recordSentOutIn(f versionsFront, name, to string, day time.Time, done func(versions.Version, error)) {
	w := f.doc()
	if w.settings != nil && to != "" {
		w.settings.SetString(sentToPref, to)
		_ = w.settings.Save()
	}
	finish := func(d versions.Version, err error) {
		if err == nil && w.shared != nil {
			if e := f.scriptEditor(); e != nil {
				w.shared.recordedHash = handOffHash(e.Text())
			}
		}
		f.versionsChanged()
		if done != nil {
			done(d, err)
		}
	}
	if w.markdown {
		like := versions.Version{Name: name, Kind: versions.KindIssue, To: to, Issued: day.Format("2006-01-02")}
		f.addDraftLike(like, false, func(d versions.Version, _ bool, err error) { finish(d, err) })
		return
	}
	chain, err := w.revisionChainNow()
	if err != nil {
		finish(versions.Version{}, err)
		return
	}
	set := chain.nextSet(time.Now())
	set.Date = day
	issueIn(f, set, versions.Version{Name: name, To: to}, "", false, finish)
}

// withdrawLastIn is Withdraw Last Issue…: what it does said, asked, done.
func withdrawLastIn(f versionsFront) {
	if f.isMarkdown() || f.scriptEditor() == nil {
		return
	}
	wd, err := f.doc().planWithdrawalOf(f.scriptEditor().Text())
	if err != nil {
		f.setStatus(T("No issue to withdraw: %s", err.Error()))
		return
	}
	title, words, verb := withdrawSaid(wd)
	askerOf(f).askYesNo(title, words, verb, T("Cancel"), false, func(a answer) {
		if a == answerYes {
			withdrawNowIn(f, wd)
		}
	})
}
