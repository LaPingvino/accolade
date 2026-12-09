// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Revised pages' dialogs (versions_overlay.go): the question, when a
// file received looks like revised pages only, then the review of where
// each page goes, flagged pages first, and Apply.

// pagesAnswer is the question's answer.
type pagesAnswer int

const (
	pagesCancel  pagesAnswer = iota
	pagesKeep                // Keep as They Are: the pages alone, a version for reference
	pagesPutOver             // Put Them Over…
)

// putPagesOver goes through the files in order: each that looks like
// revised pages is asked about and, put over, reviewed; the base of each
// is the file before it as it now is (the first's: base, named
// baseName). done gets false when one was cancelled. heading tells a
// scene heading.
func (w *MainWindow) putPagesOver(fs []*receivedFile, base, baseName string, heading func(string) bool, done func(ok bool)) {
	var step func(i int, base, baseName string)
	step = func(i int, base, baseName string) {
		if i == len(fs) {
			done(true)
			return
		}
		f := fs[i]
		if !looksRevised(f, base, heading) {
			step(i+1, f.Text, f.Title())
			return
		}
		w.askPagesOver(f, baseName, func(a pagesAnswer) {
			switch a {
			case pagesCancel:
				done(false)
			case pagesKeep:
				step(i+1, base, baseName) // the next is laid over the last whole one
			case pagesPutOver:
				w.reviewPagesOver(f, base, baseName, func(ok bool) {
					if !ok {
						done(false)
						return
					}
					step(i+1, f.Text, f.Title())
				})
			}
		})
	}
	step(0, base, baseName)
}

// askPagesOver asks what revised pages are: to put over the version
// named baseName, or to keep as they are.
func (w *MainWindow) askPagesOver(f *receivedFile, baseName string, then func(pagesAnswer)) {
	var d dialog.Dialog
	answered := false
	answer := func(a pagesAnswer) func() {
		return func() {
			if answered {
				return
			}
			answered = true
			w.offering = nil
			d.Hide()
			then(a)
		}
	}
	msg := wrappedLabel(T("%s looks like revised pages (%s): only the pages that changed. Put them over “%s”, as a binder takes them? The result is a whole version, compared and merged like any. Kept as they are, the pages alone are a version for reference.",
		f.Name, f.pagesSummary(), baseName))
	cancel := widget.NewButton(T("Cancel"), answer(pagesCancel))
	keep := widget.NewButton(T("Keep as They Are"), answer(pagesKeep))
	over := widget.NewButtonWithIcon(T("Put Them Over…"), theme.ConfirmIcon(), answer(pagesPutOver))
	over.Importance = widget.HighImportance
	d = dialog.NewCustomWithoutButtons(T("Revised Pages?"), border(nil, w.dialogButtons(cancel, keep, over), nil, nil, msg), w.fyneWindow)
	d.SetOnClosed(answer(pagesCancel)) // Escape: as Cancel
	w.offering = d
	d.Resize(fitDialog(w.fyneWindow, 560, 260))
	d.Show()
	w.fyneWindow.Canvas().Focus(over)
}

// pagesReview is the review of revised pages put over a version.
type pagesReview struct {
	w        *MainWindow
	po       *pagesOver
	rows     []int // the pages in the list's order
	sel      int   // the page selected (an index in the pages; -1 none)
	list     *widget.List
	summary  *bidiLabel
	what     *bidiLabel
	replace  *bidiLabel
	puts     *bidiLabel
	unmarked *fyne.Container // the selected page's unmarked changes, each with its button
	up       *widget.Button
	down     *widget.Button
	skip     *widget.Button
	apply    *widget.Button
	d        dialog.Dialog
	then     func(bool)
	closed   bool
}

// reviewPagesOver lays f's pages over base (in the background), then
// shows where each goes; Apply makes f the result.
func (w *MainWindow) reviewPagesOver(f *receivedFile, base, baseName string, then func(ok bool)) {
	o := w.mergeOptions(f.Text, true)
	job := w.layoutJob()
	w.setStatus(T("Laying the pages over “%s”…", baseName))
	inBackground(func() *pagesOver { return newPagesOver(f, base, baseName, o, job) }, func(po *pagesOver) {
		w.setStatus("")
		w.showPagesReview(po, then)
	})
}

// showPagesReview shows the review of po.
func (w *MainWindow) showPagesReview(po *pagesOver, then func(bool)) *pagesReview {
	r := &pagesReview{w: w, po: po, sel: -1, then: then}
	r.summary = wrappedLabel("")
	r.what = wrappedLabel("")
	r.replace = wrappedLabel("")
	r.replace.Importance = widget.LowImportance
	r.puts = wrappedLabel("")
	r.puts.Importance = widget.LowImportance
	r.list = widget.NewList(func() int { return len(r.rows) }, func() fyne.CanvasObject {
		why := widget.NewLabel("")
		why.Importance = widget.LowImportance
		why.Truncation = fyne.TextTruncateEllipsis
		title := widget.NewLabel("")
		title.Truncation = fyne.TextTruncateEllipsis
		return container.NewVBox(title, why)
	}, func(id widget.ListItemID, o fyne.CanvasObject) {
		if id >= len(r.rows) {
			return
		}
		k := r.rows[id]
		p := po.rep.Pages[k]
		box := o.(*fyne.Container)
		title, why := box.Objects[0].(*widget.Label), box.Objects[1].(*widget.Label)
		mark := "✓ "
		switch {
		case p.Skipped:
			mark = "– "
		case p.Flagged():
			mark = "⚑ "
		}
		title.SetText(mark + pageTitle(p))
		why.SetText(problemText(p, po.o.Place[k] == -1))
		if p.Flagged() {
			why.Importance = widget.WarningImportance
		} else {
			why.Importance = widget.LowImportance
		}
		why.Refresh()
	})
	r.list.OnSelected = func(id widget.ListItemID) {
		if id < len(r.rows) {
			r.sel = r.rows[id]
			r.showSelected()
		}
	}
	r.up = widget.NewButtonWithIcon(T("Move Up"), theme.MoveUpIcon(), func() { r.move(-1) })
	r.down = widget.NewButtonWithIcon(T("Move Down"), theme.MoveDownIcon(), func() { r.move(1) })
	r.skip = widget.NewButton(T("Skip"), r.toggleSkip)
	cancel := widget.NewButton(T("Cancel"), func() { r.close(false) })
	r.apply = widget.NewButtonWithIcon(T("Apply"), theme.ConfirmIcon(), func() { r.close(true) })
	r.apply.Importance = widget.HighImportance
	intro := wrappedLabel(T("Each page replaces what its text covers in “%s”. Flagged pages come first: look at them, move them to another place their text fits, or skip them. Apply takes every page that is not skipped, flagged ones as they are placed.", po.baseName))
	r.unmarked = container.NewVBox()
	detail := container.NewVBox(r.what, r.replace, r.puts, hbox(r.up, r.down, r.skip), r.unmarked)
	var body fyne.CanvasObject
	if c := w.fyneWindow.Canvas().Size(); c.Width > 0 && c.Width < 600 {
		s := container.NewVSplit(r.list, container.NewVScroll(detail))
		s.Offset = 0.45
		body = s
	} else {
		s := container.NewHSplit(r.list, container.NewVScroll(detail))
		s.Offset = 0.4
		body = s
	}
	top := container.NewVBox(intro, r.summary, widget.NewSeparator())
	r.d = dialog.NewCustomWithoutButtons(T("Put Pages Over “%s”", po.baseName), border(top, w.dialogButtons(cancel, r.apply), nil, nil, body), w.fyneWindow)
	r.d.SetOnClosed(func() { r.close(false) }) // Escape: as Cancel
	w.reviewing = r
	r.d.Resize(fitDialog(w.fyneWindow, 900, 620))
	r.refresh()
	r.d.Show()
	if len(r.rows) > 0 {
		r.list.Select(0)
	}
	return r
}

// refresh shows the pages as they are laid now, the selection kept.
func (r *pagesReview) refresh() {
	r.rows = r.po.order()
	in, flagged, out := r.po.placed()
	parts := []string{TN(in, "%d page goes in", "%d pages go in")}
	if flagged > 0 {
		parts = append(parts, TN(flagged, "%d of them flagged", "%d of them flagged"))
	}
	if out > 0 {
		parts = append(parts, TN(out, "%d left out", "%d left out"))
	}
	r.summary.SetText(strings.Join(parts, " · "))
	if in == 0 {
		r.apply.Disable()
	} else {
		r.apply.Enable()
	}
	r.list.Refresh()
	for i, k := range r.rows {
		if k == r.sel {
			r.list.Select(i)
		}
	}
	r.showSelected()
}

// showSelected shows the selected page's span and its buttons.
func (r *pagesReview) showSelected() {
	if r.sel < 0 || r.sel >= len(r.po.rep.Pages) {
		r.what.SetText("")
		r.replace.SetText("")
		r.puts.SetText("")
		r.up.Disable()
		r.down.Disable()
		r.skip.Disable()
		r.unmarked.Objects = nil
		r.unmarked.Refresh()
		return
	}
	p := r.po.rep.Pages[r.sel]
	skipped := r.po.o.Place[r.sel] == -1
	r.what.SetText(fmt.Sprintf("%s: %s", pageTitle(p), problemText(p, skipped)))
	rep, puts := r.po.spanText(r.sel)
	r.replace.SetText(rep)
	r.puts.SetText(puts)
	enable := func(b *widget.Button, on bool) {
		if on {
			b.Enable()
		} else {
			b.Disable()
		}
	}
	r.unmarked.Objects = nil
	for _, u := range p.Unmarked {
		label := wrappedLabel(T("Changed but not marked: %s", wordDiff(u.Base, u.Text)))
		label.Importance = widget.WarningImportance
		text, keep := T("Keep the Version's"), true
		if u.Kept {
			label.SetText(T("Changed but not marked, the version's kept: %s", wordDiff(u.Base, u.Text)))
			label.Importance = widget.LowImportance
			text, keep = T("Take Theirs"), false
		}
		b := widget.NewButton(text, func() {
			r.po.keepBase(u, keep)
			r.refresh()
		})
		r.unmarked.Add(container.NewVBox(label, b))
	}
	r.unmarked.Refresh()
	enable(r.up, !p.Skipped && p.Choice > 0)
	enable(r.down, !p.Skipped && p.Choice >= 0 && p.Choice+1 < p.Choices)
	r.skip.Enable()
	if skipped {
		r.skip.SetText(T("Take Again"))
	} else {
		r.skip.SetText(T("Skip"))
		enable(r.skip, !p.Skipped)
	}
}

// move takes the selected page to its place before or after.
func (r *pagesReview) move(by int) {
	if r.sel >= 0 && r.po.move(r.sel, by) {
		r.refresh()
	}
}

// toggleSkip leaves the selected page out, or takes it again.
func (r *pagesReview) toggleSkip() {
	if r.sel < 0 {
		return
	}
	r.po.skip(r.sel, r.po.o.Place[r.sel] != -1)
	r.refresh()
}

// close ends the review: with apply, the file becomes the result.
func (r *pagesReview) close(apply bool) {
	if r.closed {
		return
	}
	r.closed = true
	r.w.reviewing = nil
	r.d.Hide()
	if apply {
		r.po.apply()
	}
	r.then(apply)
}
