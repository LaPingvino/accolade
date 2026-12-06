// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/color"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
)

// The import notes in the window (doubts.go): the Import Notes pane, a
// list by group as the Notes pane lists notes by scene (a card each, its
// kind's colour at its edge); the group preview that takes some of a
// group together, a box to tick for each, as Fix Lines previews what it
// changes; the editor's chips, as the source links' (link_chips.go); and
// the notice after an import, the loose reading's row (loose_reading.go).

// doubtRow is a row of the pane's list: a group's head (note -1) or one
// of its notes.
type doubtRow struct {
	group, note int
}

type doubtsPanel struct {
	w      *MainWindow
	groups []doubtGroup
	folded map[string]bool // the groups folded, by key
	rows   []doubtRow
	count  *widget.Label
	list   *widget.List
	empty  *bidiLabel
	timer  *uiTimer
	box    fyne.CanvasObject
}

func (w *MainWindow) doubtsPane() *doubtsPanel {
	if w.doubts == nil {
		w.doubts = newDoubtsPanel(w)
	}
	return w.doubts
}

func newDoubtsPanel(w *MainWindow) *doubtsPanel {
	p := &doubtsPanel{w: w, folded: map[string]bool{}}
	p.count = widget.NewLabel("")
	p.count.SizeName = theme.SizeNameCaptionText
	p.count.Wrapping = fyne.TextWrapWord
	p.list = widget.NewList(
		func() int { return len(p.rows) },
		func() fyne.CanvasObject {
			bar := canvas.NewRectangle(color.Transparent)
			bar.SetMinSize(fyne.NewSize(3, 1))
			what := widget.NewLabel("")
			what.SizeName = theme.SizeNameCaptionText
			what.Importance = widget.LowImportance
			what.Truncation = fyne.TextTruncateEllipsis
			text := wrappedLabel("")
			why := wrappedLabel("")
			why.SizeName = theme.SizeNameCaptionText
			why.Importance = widget.LowImportance
			return container.NewStack(newThemedFill(colorNameRaised),
				border(nil, nil, bar, nil, container.NewVBox(what, text, why, container.NewVBox())))
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			if id < len(p.rows) {
				p.showRow(id, o.(*fyne.Container))
			}
		},
	)
	p.list.OnSelected = func(id widget.ListItemID) {
		p.list.UnselectAll()
		if id >= len(p.rows) {
			return
		}
		r := p.rows[id]
		if r.note < 0 { // a head: its notes folded in or out
			k := p.groups[r.group].Key
			p.folded[k] = !p.folded[k]
			p.show()
			return
		}
		n := p.groups[r.group].Notes[r.note]
		p.w.goToOffset(n.Start)
	}
	fyne.SetAccessibleLabel(p.list, T("Import notes"))
	p.empty = wrappedLabel(T("No import notes. A PDF imported as a screenplay notes here the readings Lexington was in doubt about, and a check of the script (Find Notes Meant Printed, the old reading's Check Each Place) the places it found, to take or keep one by one."))
	p.empty.Importance = widget.LowImportance
	p.empty.SizeName = theme.SizeNameCaptionText
	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(280, 0))
	body := border(p.count, nil, nil, nil, container.NewStack(p.list, container.NewVBox(p.empty)))
	p.box = watchWidth(p.list.Refresh, width, body) // a row's height follows the pane's width
	return p
}

// read reads the script's notes again and shows them.
func (p *doubtsPanel) read() {
	cancel(&p.timer)
	if p.w.textEditor == nil {
		return
	}
	p.groups = doubtGroupsOf(importNotesOf(p.w.textEditor.Text()))
	p.show()
}

// edited follows the script once typing pauses.
func (p *doubtsPanel) edited() {
	p.w.debounce(&p.timer, 300*time.Millisecond, func() {
		if p.w.paneOn("importNotes") {
			p.read()
		}
	})
}

// show lists the groups, each head with its notes unless folded.
func (p *doubtsPanel) show() {
	p.rows = p.rows[:0]
	n := 0
	for g, gr := range p.groups {
		p.rows = append(p.rows, doubtRow{g, -1})
		n += len(gr.Notes)
		if p.folded[gr.Key] {
			continue
		}
		for k := range gr.Notes {
			p.rows = append(p.rows, doubtRow{g, k})
		}
	}
	if n == 0 {
		p.count.SetText("")
		p.list.Hide()
		p.empty.Show()
	} else {
		p.count.SetText(T("%s in %s: tap a group's head to fold it, a note to see it in the script", TN(n, "%d import note", "%d import notes"), TN(len(p.groups), "%d group", "%d groups")))
		p.empty.Hide()
		p.list.Show()
	}
	p.list.Refresh()
}

// doubtColor is an import note's edge: the warning's (a reading to look
// at), as its chip's.
func doubtColor() color.Color { return theme.Color(theme.ColorNameWarning) }

// showRow fills a row: a group's head (its title and count, the reason,
// Take Group…), or a note (its line, its context, an alternative to take
// or Keep).
func (p *doubtsPanel) showRow(id int, row *fyne.Container) {
	r := p.rows[id]
	card, inner := row.Objects[0].(*themedFill), row.Objects[1].(*fyne.Container)
	box, bar := inner.Objects[0].(*fyne.Container), inner.Objects[1].(*canvas.Rectangle)
	what, text, why, buttons := box.Objects[0].(*widget.Label), box.Objects[1].(*bidiLabel), box.Objects[2].(*bidiLabel), box.Objects[3].(*fyne.Container)
	g := p.groups[r.group]
	var bs, likes []fyne.CanvasObject // the buttons' rows: what to take, and its rules
	type fitted struct {
		b    *widget.Button
		text string
	}
	var fits []fitted // the alternatives' buttons, their readings cut to the row's width
	if r.note < 0 {
		card.Hide()
		bar.FillColor = color.Transparent
		what.Hide()
		fold := "▾ "
		if p.folded[g.Key] {
			fold = "▸ "
		}
		text.TextStyle = fyne.TextStyle{Bold: true}
		text.SetText(fold + T("%s (%d)", doubtGroupTitle(g.Key), len(g.Notes)))
		why.SetText(doubtReason(g.Notes[0].Doubt))
		why.Show()
		if len(g.Notes) > 1 {
			some := widget.NewButtonWithIcon(T("Take Group…"), theme.ConfirmIcon(), func() { p.w.previewDoubtGroup(g) })
			some.Importance = widget.LowImportance
			fyne.SetAccessibleLabel(some, T("Take this group's notes together: a preview with a box to tick for each"))
			all := widget.NewButton(TC("import note", "Keep All"), func() { p.w.keepDoubtGroup(g) })
			all.Importance = widget.LowImportance
			fyne.SetAccessibleLabel(all, T("Keep every reading of this group as it was read, its notes taken out, one undo step"))
			bs = append(bs, some, all)
		}
	} else {
		card.Show()
		n := g.Notes[r.note]
		bar.FillColor = doubtColor()
		what.Show()
		what.TextStyle.Bold = themeTraits().caps
		what.SetText(capsLabel(T("%s · line %d", doubtKindName(n.Kind), n.Line+1)))
		text.TextStyle = fyne.TextStyle{}
		context := n.Context
		if n.Rows {
			context = readingText(n.Doubt, n.Reading)
		}
		text.SetText(shortNote(context))
		if reading := readingText(n.Doubt, n.Reading); reading != context { // a word in its line: which one
			why.SetText(T("Read as “%s”", shortReading(reading, 60)))
			why.Show()
		} else {
			why.Hide()
		}
		for a, alt := range n.Alternatives {
			b := widget.NewButton("", func() { p.w.takeImportNote(n, a) })
			fits = append(fits, fitted{b, "→ " + shortReading(readingText(n.Doubt, alt), 60)})
			if a == 0 {
				b.Importance = widget.HighImportance
			}
			fyne.SetAccessibleLabel(b, T("Take “%s”", readingText(n.Doubt, alt)))
			bs = append(bs, b)
			if _, ok := noteRule(n, a); ok { // its choice a rule for every line like it
				like := widget.NewButton(T("…and All Like It"), func() { p.w.previewNoteRule(n, a) })
				like.Importance = widget.LowImportance
				fyne.SetAccessibleLabel(like, T("Take “%s” for every line like it: a rule kept in the script, previewed", readingText(n.Doubt, alt)))
				likes = append(likes, like)
			}
		}
		keep := widget.NewButton(TC("import note", "Keep"), func() { p.w.takeImportNote(n, -1) })
		fyne.SetAccessibleLabel(keep, T("Keep “%s” as it was read, the note taken out", readingText(n.Doubt, n.Reading)))
		bs = append(bs, keep)
	}
	buttons.Objects = nil
	for _, row := range [][]fyne.CanvasObject{bs, likes} { // the rules under the choices; each row wraps
		if len(row) > 0 {
			buttons.Objects = append(buttons.Objects, newFlowBox(row...))
		}
	}
	if len(bs) == 0 {
		buttons.Hide()
	} else {
		buttons.Show()
	}
	for _, f := range fits {
		f.b.SetText(f.text)
	}
	buttons.Refresh()
	bar.Refresh()
	what.Refresh()
	text.Refresh()
	why.Refresh()
	box.Refresh()
	// laid out at the list's width, its height measured so (its labels
	// and its buttons wrap at that width; a reading too long for a
	// button is cut to it)
	width := p.list.Size().Width - 2*theme.InnerPadding() // (a list item's inset)
	if width <= 0 {
		width = row.Size().Width
	}
	if width > 0 {
		row.Resize(fyne.NewSize(width, row.MinSize().Height))
		if len(fits) > 0 {
			for _, f := range fits {
				fitButton(f.b, f.text, buttons.Size().Width)
			}
			buttons.Refresh()
			row.Resize(fyne.NewSize(width, row.MinSize().Height))
		}
	}
	p.list.SetItemHeight(id, row.MinSize().Height)
}

// showImportNotes brings the pane in, read again (Review Import Notes).
func (w *MainWindow) showImportNotes() {
	if w.scriptAway(T("Review Import Notes")) {
		return
	}
	w.hideNotice()
	w.showPane("importNotes", true)
	w.doubtsPane().read()
}

// takeImportNote takes the alternative alt of the note n (-1: keeps its
// reading, the note taken out): one undo step, an edit as typed.
func (w *MainWindow) takeImportNote(n importNote, alt int) {
	text := w.textEditor.Text()
	out, err := takeNote(text, w.fixLanguage(), n, alt)
	if err != nil {
		w.setStatus(noteError(err))
		return
	}
	w.replaceText(text, out)
	if alt < 0 {
		w.setStatus(T("Kept “%s” as it was read; its note is taken out (Undo brings it back)", shortReading(readingText(n.Doubt, n.Reading), 40)))
	} else {
		w.setStatus(T("“%s” in place of “%s” (Undo takes it back)", shortReading(readingText(n.Doubt, n.Alternatives[alt]), 40), shortReading(readingText(n.Doubt, n.Reading), 40)))
	}
	w.importNotesEdited()
}

// keepDoubtGroup keeps the reading of every note of g as the text has
// them now (a group is kept only when asked: its Keep All), each note
// taken out, the lines as they are, in one undo step. A note changed
// since it was listed keeps none: the status says so.
func (w *MainWindow) keepDoubtGroup(g doubtGroup) {
	text := w.textEditor.Text()
	var keep []importNote
	for _, n := range importNotesOf(text) { // as the text is now
		if n.Group() == g.Key {
			keep = append(keep, n)
		}
	}
	if len(keep) == 0 {
		w.setStatus(T("That group has no import notes left"))
		return
	}
	out, err := keepNotes(text, keep)
	if err != nil {
		w.setStatus(noteError(err))
		return
	}
	w.replaceText(text, out)
	w.setStatus(T("Kept %s of %s as they were read, one undo step; their notes are taken out (Undo brings them back)", TN(len(keep), "%d reading", "%d readings"), doubtGroupTitle(g.Key)))
	w.importNotesEdited()
}

// tickPreview is a dialog of changes to make, a box to tick for each
// (all ticked at first but those that cannot be made): Take makes the
// ticked ones, and only those, in one undo step. A group's notes
// (doubtPreview) and a rule's lines (rulePreview) are previewed so.
type tickPreview struct {
	w     *MainWindow
	d     *dialog.CustomDialog
	on    []bool
	off   []bool // cannot be ticked: changed since it was read
	list  *widget.List
	intro *bidiLabel // what it does, over the list
	say   *bidiLabel
	take  *widget.Button
	// fill shows item i: its line and what it becomes, and pick when it
	// has a choice (hidden by default); lit is where it is in the script;
	// taking is the Take button's text for n ticked
	fill   func(i int, what *widget.Label, change *bidiLabel, pick *widget.Select)
	lit    func(i int) [2]int
	taking func(n int) string
}

// newTickPreview is the dialog for n items: title, intro over the list,
// apply the Take button's, more buttons before it.
func (w *MainWindow) newTickPreview(title, intro string, n int, apply func(), more ...*widget.Button) *tickPreview {
	tp := &tickPreview{w: w, on: make([]bool, n), off: make([]bool, n)}
	tp.list = widget.NewList(
		func() int { return len(tp.on) },
		func() fyne.CanvasObject {
			check := widget.NewCheck("", nil)
			what := widget.NewLabel("")
			what.SizeName = theme.SizeNameCaptionText
			what.Importance = widget.LowImportance
			what.Truncation = fyne.TextTruncateEllipsis
			change := wrappedLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			pick := widget.NewSelect(nil, nil)
			return border(nil, widget.NewSeparator(), check, nil, container.NewVBox(what, change, pick))
		},
		func(id widget.ListItemID, o fyne.CanvasObject) { tp.showItem(id, o.(*fyne.Container)) },
	)
	tp.say = wrappedLabel("")
	all := widget.NewButton(T("Tick All"), func() { tp.setAll(true) })
	none := widget.NewButton(T("Untick All"), func() { tp.setAll(false) })
	tp.intro = wrappedLabel(intro)
	top := container.NewVBox(tp.intro, hbox(all, none, layout.NewSpacer()), widget.NewSeparator())
	cancelB := widget.NewButton(T("Cancel"), func() { tp.d.Hide() })
	tp.take = widget.NewButton("", apply)
	tp.take.Importance = widget.HighImportance
	body := border(top, container.NewVBox(widget.NewSeparator(), tp.say, w.dialogButtons(cancelB, append(more, tp.take)...)), nil, nil, tp.list)
	tp.d = dialog.NewCustomWithoutButtons(title, body, w.fyneWindow)
	return tp
}

// show ticks what can be taken and shows the dialog; closed is told when
// it closes.
func (tp *tickPreview) show(closed func()) {
	for i := range tp.on {
		tp.on[i] = !tp.off[i]
	}
	tp.d.SetOnClosed(func() {
		tp.w.textEditor.SetHighlights(nil)
		closed()
	})
	tp.counted()
	tp.d.Resize(fitDialog(tp.w.fyneWindow, 620, 640)) // (laid out once fill is there)
	tp.d.Show()
}

// showItem fills an item's row: its box, and what fill shows.
func (tp *tickPreview) showItem(id int, row *fyne.Container) {
	if id >= len(tp.on) {
		return
	}
	var check *widget.Check
	var mid *fyne.Container
	for _, o := range row.Objects {
		switch o := o.(type) {
		case *widget.Check:
			check = o
		case *fyne.Container:
			mid = o
		}
	}
	what, change, pick := mid.Objects[0].(*widget.Label), mid.Objects[1].(*bidiLabel), mid.Objects[2].(*widget.Select)
	check.OnChanged = nil
	check.SetChecked(tp.on[id])
	check.OnChanged = func(on bool) { tp.on[id] = on; tp.counted() }
	if tp.off[id] {
		check.Disable()
	} else {
		check.Enable()
	}
	pick.Hide()
	tp.fill(id, what, change, pick)
	fyne.SetAccessibleLabel(check, T("Take it: %s", what.Text))
	mid.Refresh()
	tp.list.SetItemHeight(id, row.MinSize().Height)
}

// setAll ticks (or unticks) every item that can be taken.
func (tp *tickPreview) setAll(on bool) {
	for i := range tp.on {
		tp.on[i] = on && !tp.off[i]
	}
	tp.list.Refresh()
	tp.counted()
}

// counted says how many are ticked, on the Take button, and lights them
// in the script.
func (tp *tickPreview) counted() {
	n := 0
	var lit [][2]int
	for i, on := range tp.on {
		if on {
			n++
			lit = append(lit, tp.lit(i))
		}
	}
	tp.take.SetText(tp.taking(n))
	if n == 0 {
		tp.take.Disable()
	} else {
		tp.take.Enable()
	}
	tp.w.textEditor.SetHighlights(lit)
}

// refused says why Take could not be done, the dialog left open.
func (tp *tickPreview) refused(why string) {
	tp.say.SetText(why)
	tp.say.Importance = widget.DangerImportance
	tp.say.Refresh()
}

// doubtPreview is a group's preview: its notes, each with its box and
// the alternative to take.
type doubtPreview struct {
	*tickPreview
	notes []importNote
	alt   []int
}

// previewDoubtGroup shows a group's notes, each with a box ticked to
// take its alternative; Take makes the change for those ticked, and only
// those, in one undo step. A note whose reading changed since cannot be
// ticked. "…and All Like It", where the group's kind makes a rule of its
// choice, goes on to that rule's preview (previewNoteRule).
func (w *MainWindow) previewDoubtGroup(g doubtGroup) {
	text := w.textEditor.Text()
	lang := w.fixLanguage()
	pv := &doubtPreview{}
	var off []bool
	for _, n := range importNotesOf(text) { // as the text is now
		if n.Group() != g.Key {
			continue
		}
		stale := false
		if !n.Rows { // (a rows note's whole script is read to check it: Take says)
			stale = noteStale(text, lang, n, 0)
		}
		pv.notes = append(pv.notes, n)
		pv.alt = append(pv.alt, 0)
		off = append(off, stale)
	}
	if len(pv.notes) == 0 {
		w.setStatus(T("That group has no import notes left"))
		return
	}
	var more []*widget.Button
	if _, ok := noteRule(pv.notes[0], 0); ok {
		like := widget.NewButton(T("…and All Like It"), func() {
			pv.d.Hide()
			w.previewNoteRule(pv.notes[0], pv.alt[0])
		})
		fyne.SetAccessibleLabel(like, T("Take it for every line like it: a rule kept in the script, previewed"))
		more = append(more, like)
	}
	intro := T("%s: %s. Tick the notes whose alternative to take; the others keep their lines and their notes.", doubtGroupTitle(g.Key), doubtReason(g.Notes[0].Doubt))
	pv.tickPreview = w.newTickPreview(T("Take Group: %s", doubtGroupTitle(g.Key)), intro, len(pv.notes), pv.apply, more...)
	pv.off = off
	pv.fill = pv.fillItem
	pv.lit = func(i int) [2]int {
		m := pv.notes[i]
		from := m.Start - utf8.RuneCountInString(m.Reading)
		if m.Rows || from < 0 {
			from = m.Start
		}
		return [2]int{from, m.End}
	}
	pv.taking = func(n int) string { return T("Take %s", TN(n, "%d note", "%d notes")) }
	w.doubtAsked = pv
	pv.show(func() {
		if w.doubtAsked == pv {
			w.doubtAsked = nil
		}
	})
}

// fillItem shows a note: its line and context, what it becomes, and its
// alternatives when it has more than one.
func (pv *doubtPreview) fillItem(id int, what *widget.Label, change *bidiLabel, pick *widget.Select) {
	n := pv.notes[id]
	label := T("line %d", n.Line+1)
	if !n.Rows && n.Context != "" {
		label += " · " + n.Context
	}
	if pv.off[id] {
		label = T("line %d · changed since it was read: cannot be taken", n.Line+1)
	}
	what.SetText(label)
	change.SetText(readingText(n.Doubt, n.Reading) + " → " + readingText(n.Doubt, n.Alternatives[pv.alt[id]]))
	if len(n.Alternatives) > 1 {
		opts := make([]string, len(n.Alternatives))
		for a, alt := range n.Alternatives {
			opts[a] = readingText(n.Doubt, alt)
		}
		pick.OnChanged = nil
		pick.Options = opts
		pick.SetSelectedIndex(pv.alt[id])
		pick.OnChanged = func(string) {
			pv.alt[id] = pick.SelectedIndex()
			pv.list.RefreshItem(id)
		}
		pick.Show()
	}
}

// apply takes the ticked notes, and only those, in one undo step.
func (pv *doubtPreview) apply() {
	w := pv.w
	var picked []importNote
	var alts []int
	for i, on := range pv.on {
		if on {
			picked = append(picked, pv.notes[i])
			alts = append(alts, pv.alt[i])
		}
	}
	if len(picked) == 0 {
		return
	}
	text := w.textEditor.Text()
	out, err := takeNotes(text, w.fixLanguage(), picked, alts)
	if err != nil {
		pv.refused(noteError(err) + " (" + err.Error() + ")")
		return
	}
	pv.d.Hide()
	w.replaceText(text, out)
	w.setStatus(T("Took %s of %s, one undo step; the others are as they were", TN(len(picked), "%d import note", "%d import notes"), doubtGroupTitle(picked[0].Group())))
	w.importNotesEdited()
}

// importNotesEdited reads the pane again after a change it made.
func (w *MainWindow) importNotesEdited() {
	if w.doubts != nil && w.paneOn("importNotes") {
		w.doubts.read()
	}
}

// rulePreview is a note's choice made a rule (fix.FromDoubt) for every
// line like it: the rule in plain words and the lines it changes, each
// with its box. Take makes the ticked changes, in one undo step; the
// notes they settle go with them (Lexington takes them out). With every
// line ticked it keeps the rule in the script's Fix-Up block too, to
// apply again after a re-import; with some left out it does not (Joop: a
// mass fix never applies indiscriminately, so a rule kept never changes
// a line the writer left out).
type rulePreview struct {
	*tickPreview
	rule rules.Correction
	run  correctionRun
}

// previewNoteRule shows the rule taking n's alternative alt makes, and
// what it changes.
func (w *MainWindow) previewNoteRule(n importNote, alt int) {
	c, ok := noteRule(n, alt)
	if !ok {
		return
	}
	run, err := runCorrection(w.textEditor.Text(), w.fixLanguage(), c)
	if err != nil {
		w.setStatus(correctionError(c, err))
		return
	}
	if len(run.changes) == 0 {
		w.setStatus(T("No line is like it any more: nothing to change"))
		return
	}
	rp := &rulePreview{rule: c, run: run}
	reading, to := readingText(n.Doubt, n.Reading), readingText(n.Doubt, n.Alternatives[alt])
	intro := T("%s. %s. With every line ticked, the rule is kept in the script and applies again after a re-import; with some left out, only these changes are made.",
		strings.TrimSuffix(correctionWords(c), "."), TN(len(run.changes), "%d line changes", "%d lines change"))
	rp.tickPreview = w.newTickPreview(T("“%s” for “%s”, and All Like It", to, reading), intro, len(run.changes), rp.apply)
	lines := strings.Split(run.text, "\n")
	rp.fill = func(i int, what *widget.Label, change *bidiLabel, _ *widget.Select) {
		ch := run.changes[i]
		what.SetText(T("line %d · %s", ch.Line+1, shortReading(printedText(ch.Before), 120)))
		change.SetText("→ " + shortReading(printedText(ch.After), 160))
	}
	rp.lit = func(i int) [2]int {
		r := lineRanges(lines, []int{run.changes[i].Line})
		if len(r) == 0 {
			return [2]int{}
		}
		return r[0]
	}
	rp.taking = func(n int) string { return T("Take %s", TN(n, "%d line", "%d lines")) }
	w.ruleAsked = rp
	rp.show(func() {
		if w.ruleAsked == rp {
			w.ruleAsked = nil
		}
	})
}

// printedText is lines as a preview shows them: without their notes, on
// one line ("⏎" between).
func printedText(ls []string) string {
	var p []string
	for _, l := range ls {
		if t := printedLine(l); t != "" {
			p = append(p, t)
		}
	}
	if len(p) == 0 {
		return T("(taken out)")
	}
	return strings.Join(p, " ⏎ ")
}

// apply keeps the rule and makes the ticked changes, in one undo step.
func (rp *rulePreview) apply() {
	w := rp.w
	text := w.textEditor.Text()
	if text != rp.run.text {
		rp.refused(T("The script changed since this was previewed: close it and try again"))
		return
	}
	n := 0
	for _, on := range rp.on {
		if on {
			n++
		}
	}
	if n == 0 {
		return
	}
	rp.d.Hide()
	// a rule kept applies again (Apply Them All Again, a re-import): only
	// when the writer left no line out, so that it never changes one later
	if all := n == len(rp.on); all {
		w.writeCorrected(text, rp.run.all, []rules.Correction{rp.rule}, true, -1)
		w.setStatus(T("%s: %s, one undo step; the rule is kept in the script's Fix-Up block", correctionTitle("", rp.rule), TN(n, "%d line", "%d lines")))
	} else {
		w.writeCorrected(text, rp.run.with(rp.on), nil, false, -1)
		w.setStatus(T("%s: %s of %d, one undo step; with lines left out, the rule is not kept", correctionTitle("", rp.rule), TN(n, "%d line", "%d lines"), len(rp.on)))
	}
	w.importNotesEdited()
}

// The chips.

// doubtChipCache is the import notes' chips as made last, for a text.
type doubtChipCache struct {
	text  string
	chips []editor.Chip
	ok    bool
}

// doubtChips are the script's import notes as chips: "⚑ or FUHRMANN?",
// in the warning colour, a tap offering what to do (doubtChipMenu).
func (w *MainWindow) doubtChips(text string) []editor.Chip {
	if w.markdown {
		return nil
	}
	c := &w.importChips
	if c.ok && sameString(c.text, text) {
		return c.chips
	}
	var out []editor.Chip
	for _, n := range importNotesOf(text) {
		label := "⚑ " + T("or %s?", shortReading(readingText(n.Doubt, n.Alternatives[0]), 24))
		switch {
		case n.Rows:
			label = "⚑ " + T("%s?", doubtKindName(n.Kind))
		case n.Kind == lex.DoubtBrackets:
			label = "⚑ " + T("a note?")
		case n.Kind == lex.DoubtNoteText:
			label = "⚑ " + T("printed?")
		case n.Kind == lex.DoubtLoose:
			label = "⚑ " + T("as before?")
		}
		alts := make([]string, len(n.Alternatives))
		for a, alt := range n.Alternatives {
			alts[a] = "“" + readingText(n.Doubt, alt) + "”"
		}
		tip := T("Import note · %s: %s\nRead as “%s”; or %s.\nTap it to take an alternative or keep it as read.",
			doubtGroupTitle(n.Group()), doubtReason(n.Doubt), readingText(n.Doubt, n.Reading), strings.Join(alts, T(" or ")))
		out = append(out, editor.Chip{Start: n.Start, End: n.End, Label: label, Tip: tip, Warn: true, Tap: true})
	}
	c.text, c.chips, c.ok = text, out, true
	return out
}

// importNoteAt is the import note a chip is, if it is one.
func (w *MainWindow) importNoteAt(c editor.Chip) (importNote, bool) {
	for _, n := range importNotesOf(w.textEditor.Text()) {
		if n.Start == c.Start && n.End == c.End {
			return n, true
		}
	}
	return importNote{}, false
}

// doubtChipMenu is a tap on an import note's chip: its alternatives to
// take, Keep, and the pane with them all.
func (w *MainWindow) doubtChipMenu(n importNote, at fyne.Position, cell fyne.Size, tip string) {
	var items []*fyne.MenuItem
	for a, alt := range n.Alternatives {
		items = append(items, fyne.NewMenuItem(T("Take “%s”", shortReading(readingText(n.Doubt, alt), 40)), func() { w.takeImportNote(n, a) }))
		if _, ok := noteRule(n, a); ok {
			items = append(items, fyne.NewMenuItem(T("Take “%s” and All Like It…", shortReading(readingText(n.Doubt, alt), 40)), func() { w.previewNoteRule(n, a) }))
		}
	}
	items = append(items,
		fyne.NewMenuItem(T("Keep “%s”", shortReading(readingText(n.Doubt, n.Reading), 40)), func() { w.takeImportNote(n, -1) }),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(T("All Import Notes…"), w.showImportNotes))
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(w.textEditor).Add(at).AddXY(0, cell.Height)
	showMenuAt(fyne.NewMenu("", items...), w.fyneWindow.Canvas(), pos)
	w.showEditorTip(tip, at, cell)
}

// noteFoundDoubts writes doubts found in the script and not noted in it
// (fountain.LoosePlaces, NotesMeantPrinted) into it as import notes, one
// undo step, a place noted already passed over; the Import Notes pane
// shows them and the Revision tab's Next steps through them. It says how
// many it noted.
func (w *MainWindow) noteFoundDoubts(ds []lex.Doubt) int {
	old := w.textEditor.Text()
	var put []lex.Doubt
	for _, d := range ds {
		if d.At <= len(old) && !strings.HasPrefix(old[d.At:], " [[import "+d.Kind) {
			put = append(put, d)
		}
	}
	if len(put) == 0 {
		return 0
	}
	w.replaceText(old, fountain.NoteDoubts(old, put))
	if !w.importsShown() {
		w.toggleImports()
	}
	w.showImportNotes()
	return len(put)
}

// findNotesMeantPrinted notes each note that reads as a sound or music
// cue (fountain.NotesMeantPrinted), to print it or leave it a note.
func (w *MainWindow) findNotesMeantPrinted() {
	if w.scriptAway(T("Find Notes Meant Printed")) {
		return
	}
	n := w.noteFoundDoubts(fountain.NotesMeantPrinted(w.textEditor.Text()))
	if n == 0 {
		w.setStatus(T("No note reads as a sound or music cue: nothing that may be meant printed"))
		return
	}
	w.setStatus(T("%s noted: Take prints one, Keep leaves it a note (Undo takes the notes out)", TN(n, "%d note that may be meant printed", "%d notes that may be meant printed")))
}

// The notice.

// offerImportNotes says, after an import, how many readings are in
// doubt, with the way to them.
func (w *MainWindow) offerImportNotes(text string) {
	n := len(importNotesOf(text))
	if n == 0 {
		return
	}
	w.showNotice(T("Lexington was in doubt about %s of this PDF, each noted where it is: take an alternative or keep the reading, one by one or a group at a time.", TN(n, "%d reading", "%d readings")),
		noticeAnswer{T("Review Import Notes"), theme.ConfirmIcon(), w.showImportNotes},
		noticeAnswer{T("Later"), nil, w.hideNotice})
}
