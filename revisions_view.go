// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/lex"
)

// Production > Issue Draft… (revisions.go has the marks).

// showIssueDraft asks for the issue's date and issues the script as the
// next set.
func (w *MainWindow) showIssueDraft() {
	if w.markdown || w.textEditor == nil {
		return
	}
	w.afterBundleWrites(func() {
		chain, err := w.revisionChainNow()
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		set := chain.nextSet(time.Now())
		first := chain == nil || len(chain.issues) == 0
		date := widget.NewEntry()
		date.SetText(time.Now().Format("2006-01-02"))
		fyne.SetAccessibleLabel(date, T("Date"))
		var what string
		switch {
		case first && len(chain.reserved) > 0:
			what = T("Issue the script as it is now as %s: the production draft, kept with the script (%s was withdrawn: its colour stays its own). From now on each change is marked, in the next colour (%s), until it is issued too.", set.Name, strings.Join(chain.reserved, ", "), chain.nextSetAfter(set).Name)
		case first:
			what = T("Issue the script as it is now as the White draft: the production draft, kept with the script. From now on each change is marked, in the next colour (%s), until it is issued too.", w.revisionOrder().Name(1))
		default:
			what = T("Issue the script as it is now as the %s revision: the lines changed since %s are its marks. The changes after it are %s.", set.Name, chain.issues[len(chain.issues)-1].set.Name, chain.nextSetAfter(set).Name)
		}
		if first && !sceneLockOf(w.textEditor.Text()).locked {
			what += T("\n\nIssuing White locks the scene numbers first (Production > Lock Scene Numbers).")
		}
		locked := pageLockOf(w.textEditor.Text()) != nil
		if locked {
			what += T("\n\nThe locked pages are locked again with their A-pages, as %s prints them.", set.Name)
		}
		// the first revision: offer to lock the pages as the issue before
		// printed them, so that this one's changed pages are A-pages
		var lockCheck *widget.Check
		if first && !locked { // White: the pages locked as it prints them (Blue's changes go onto A-pages)
			lockCheck = widget.NewCheck(T("Lock the pages as White prints them"), nil)
			lockCheck.SetChecked(true)
			what += T("\n\nLocked, each page keeps its number from now on: a page that grows goes on to an A-page (12A).")
		}
		if !first && !locked {
			last := chain.issues[len(chain.issues)-1]
			lockCheck = widget.NewCheck(T("Lock the pages as %s printed them", last.set.Name), nil)
			lockCheck.SetChecked(len(chain.issues) == 1)
			what += T("\n\nLocked, each page keeps its number: a page that grew goes on to an A-page (12A).")
		}
		text := wrappedLabel(what)
		where := wrappedLabel(draftsWhere(w))
		where.Importance = widget.LowImportance
		items := []*widget.FormItem{
			widget.NewFormItem("", text),
			widget.NewFormItem(T("Date"), date),
		}
		if lockCheck != nil {
			items = append(items, widget.NewFormItem("", lockCheck))
		}
		items = append(items, widget.NewFormItem("", where))
		var d *dialog.FormDialog
		d = dialog.NewForm(T("Issue %s", set.Name), T("Issue"), T("Cancel"), items, func(ok bool) {
			if !ok {
				return
			}
			day, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(date.Text), time.Local)
			if err != nil {
				showErrorDialog(errors.New(T("the date is written as 2026-11-20")), w.fyneWindow)
				return
			}
			set.Date = day
			lockFrom, lockNow := "", false
			if lockCheck != nil && lockCheck.Checked {
				if first {
					lockNow = true
				} else {
					lockFrom = strings.Join(chain.issues[len(chain.issues)-1].lines, "\n")
				}
			}
			w.issueDraft(set, lockFrom, lockNow, func(err error) {
				if err != nil {
					showErrorDialog(fmt.Errorf(T("could not issue %s: %v"), set.Name, err), w.fyneWindow)
					return
				}
				w.setStatus(T("%s issued (%s): changes from now on are marked %s", set.Name, day.Format("2 Jan 2006"), chain.nextSetAfter(set).Name))
			})
		}, w.fyneWindow)
		date.Validator = func(s string) error {
			_, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(s), time.Local)
			return err
		}
		d.Resize(fitDialog(w.fyneWindow, 480, 300))
		d.Show()
	})
}

// nextSetAfter is the set after s.
func (c *revisionChain) nextSetAfter(s lex.RevisionSet) lex.RevisionSet {
	q := c.seq()
	n := q.Index(s.Name)
	if n < 0 {
		n = q.Index(lex.RevisionColor(s.Name))
	}
	taken := c.taken()
	for taken[lex.RevisionKey(q.Name(n+1))] { // a withdrawn issue's colour stays its
		n++
	}
	return lex.RevisionSet{Name: q.Name(n + 1)}
}
