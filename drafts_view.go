// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/scriptdiff"
)

// Collaboration > Save Draft… and Collaboration > Drafts… (drafts.go has the store): the
// list of drafts, Compare (two drafts, or one with the script now or a
// file from outside, by scene and element: side by side on a desktop, one
// under the other on a phone) and Restore. File > Merge Changes… takes a
// copy's changes over, in the same compare (merge.go, merge_view.go).

// showSaveDraft is Collaboration > Save Draft…: a name for the draft.
func (w *MainWindow) showSaveDraft() {
	w.afterBundleWrites(func() {
		ds, _ := readDrafts(w.extrasHome())
		entry := widget.NewEntry()
		entry.SetPlaceHolder(T("Draft %d", len(ds)+1))
		where := widget.NewLabel(draftsWhere(w))
		where.Wrapping = fyne.TextWrapWord
		where.Importance = widget.LowImportance
		var d *dialog.FormDialog
		d = dialog.NewForm(T("Save Draft"), T("Save"), T("Cancel"), []*widget.FormItem{
			widget.NewFormItem(T("Name"), entry),
			widget.NewFormItem("", where),
		}, func(ok bool) {
			if !ok {
				return
			}
			w.addDraft(entry.Text, false, func(d savedDraft, _ bool, err error) {
				if err != nil {
					dialog.ShowError(fmt.Errorf(T("could not save the draft: %v"), err), w.fyneWindow)
					return
				}
				w.setStatus(T("Draft “%s” saved", d.Name))
			})
		}, w.fyneWindow)
		entry.OnSubmitted = func(string) { d.Submit() }
		d.Resize(fitDialog(w.fyneWindow, 460, 220))
		d.Show()
		w.fyneWindow.Canvas().Focus(entry)
	})
}

// draftsWhere says where the drafts are kept.
func draftsWhere(w *MainWindow) string {
	h := w.extrasHome()
	switch h.kind {
	case extrasNone:
		if w.currentFile == "" {
			return T("Kept by Accolade until the script is saved.")
		}
		return T("Kept by Accolade for this file (saved as .accolade, they go inside it).")
	case extrasKept:
		return T("Kept by Accolade for this file (saved as .accolade, they go inside it).")
	}
	return T("Kept %s.", h.describe())
}

// draftsDialog is Collaboration > Drafts….
type draftsDialog struct {
	w        *MainWindow
	drafts   []savedDraft // newest first
	list     *ringList
	selected int
	dialog   *dialog.CustomDialog
	compare  *widget.Button
	restore  *widget.Button
}

// showDrafts is Collaboration > Drafts….
func (w *MainWindow) showDrafts() {
	w.afterBundleWrites(func() {
		dd, err := newDraftsDialog(w)
		if err != nil {
			dialog.ShowError(err, w.fyneWindow)
			return
		}
		dd.dialog.Show()
	})
}

func newDraftsDialog(w *MainWindow) (*draftsDialog, error) {
	ds, err := readDrafts(w.extrasHome())
	if err != nil {
		return nil, err
	}
	slices.Reverse(ds)
	dd := &draftsDialog{w: w, drafts: ds, selected: -1}
	size := fitDialog(w.fyneWindow, 640+dialogMargin, 520+dialogMargin).SubtractWidthHeight(dialogMargin, dialogMargin)
	narrow := size.Width < 600

	where := widget.NewLabel(draftsWhere(w))
	where.Wrapping = fyne.TextWrapWord
	where.Importance = widget.LowImportance
	dd.list = newRingList(func() int { return len(dd.drafts) },
		func() fyne.CanvasObject {
			name := widget.NewLabel("")
			name.TextStyle.Bold = true
			name.Truncation = fyne.TextTruncateEllipsis
			info := widget.NewLabel("")
			info.Truncation = fyne.TextTruncateEllipsis
			return container.NewVBox(name, info)
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			box := o.(*fyne.Container)
			d := dd.drafts[id]
			box.Objects[0].(*widget.Label).SetText(d.Name)
			box.Objects[1].(*widget.Label).SetText(dd.describe(d))
		})
	dd.list.OnSelected = func(id widget.ListItemID) {
		dd.selected = id
		dd.compare.Enable()
		dd.restore.Enable()
	}
	dd.list.OnUnselected = func(widget.ListItemID) {
		dd.selected = -1
		dd.compare.Disable()
		dd.restore.Disable()
	}
	dd.compare = widget.NewButtonWithIcon(T("Compare"), theme.ViewRestoreIcon(), func() {
		if dd.selected >= 0 {
			dd.dialog.Hide() // the compare is a middle tab
			showCompare(w, dd.drafts, dd.drafts[dd.selected].ID, "")
		}
	})
	dd.restore = widget.NewButtonWithIcon(T("Restore…"), theme.HistoryIcon(), dd.askRestore)
	dd.compare.Disable()
	dd.restore.Disable()
	saveDraft := widget.NewButtonWithIcon(T("Save Draft…"), theme.DocumentSaveIcon(), func() {
		dd.dialog.Hide()
		w.showSaveDraft()
	})
	closeButton := widget.NewButtonWithIcon(T("Close"), theme.CancelIcon(), func() { dd.dialog.Hide() })
	closeButton.Importance = widget.HighImportance

	var body fyne.CanvasObject = dd.list.view()
	if len(ds) == 0 {
		none := widget.NewLabel(T("No drafts yet. Save Draft… keeps the script as it is now, under a name, to come back to or compare with later."))
		none.Wrapping = fyne.TextWrapWord
		body = container.NewVBox(none)
	}
	var buttons fyne.CanvasObject
	if narrow {
		buttons = container.NewGridWithColumns(2, dd.compare, dd.restore, saveDraft, closeButton)
	} else {
		buttons = container.NewHBox(dd.compare, dd.restore, saveDraft, layout.NewSpacer(), closeButton)
	}
	content := container.NewBorder(where, container.NewVBox(widget.NewSeparator(), buttons), nil, nil, body)
	dd.dialog = dialog.NewCustomWithoutButtons(T("Drafts"), content, w.fyneWindow)
	dd.dialog.SetOnEscape(func() { dd.dialog.Hide() })
	dd.dialog.Resize(size.AddWidthHeight(dialogMargin, dialogMargin))
	if len(ds) > 0 {
		dd.list.Select(0)
	}
	return dd, nil
}

// describe is a draft's second line: when, and what it shares.
func (dd *draftsDialog) describe(d savedDraft) string {
	s := d.Date.Local().Format("2 Jan 2006, 15:04")
	if d.Kind == kindIssue {
		s += T(" · issued")
		if d.Colour != "" {
			s += " (" + d.Colour + ")"
		}
	}
	for _, o := range dd.drafts { // the same text as an older one
		if o.ID != d.ID && o.Text == d.Text && o.Date.Before(d.Date) && !strings.HasPrefix(d.Text, draftsDir+d.ID+"/") {
			s += T(" · same text as “%s”", o.Name)
			break
		}
	}
	if d.Source != "" && strings.HasPrefix(d.Source, draftsDir+d.ID+"/") {
		s += T(" · source changed")
	}
	return s
}

// askRestore asks, then restores the selected draft.
func (dd *draftsDialog) askRestore() {
	if dd.selected < 0 {
		return
	}
	d := dd.drafts[dd.selected]
	w := dd.w
	dialog.ShowConfirm(T("Restore “%s”?", d.Name),
		T("The script becomes this draft's text again (Undo takes it back). The script as it is now is kept as a draft first, so nothing is lost."),
		func(ok bool) {
			if !ok {
				return
			}
			w.restoreDraft(d, func(err error) {
				if err != nil {
					dialog.ShowError(err, w.fyneWindow)
					return
				}
				dd.dialog.Hide()
				w.setStatus(T("Restored “%s”, kept as a new draft", d.Name))
			})
		}, w.fyneWindow)
}

// The compare view.

// nowID stands for the script as it is now among the drafts to compare.
const nowID = ""

// compareView is Compare: two versions, by scene and element, as a
// middle tab (middle.go) with the ribbon's Compare tab while it is in
// front (compare_tab.go); in the Menus look a bar of its own has the
// tab's Previous, Next and Close. Merging (merge_view.go), From is the
// base and To the copy whose changes are offered, each to Take or Leave,
// into the script now.
type compareView struct {
	w          *MainWindow
	drafts     []savedDraft // newest first
	from, to   *widget.Select
	what       *widget.Select // Script or Source, if any draft has one
	sideBySide *widget.Check
	narrow     bool
	summary    *widget.Label
	body       *fyne.Container
	scroll     *container.Scroll
	bar        *fyne.Container // the Menus look's Previous, Next, Close
	box        fyne.CanvasObject
	labels     []string // the selects' options: drafts, then the script now
	ids        []string
	gen        int
	rows       []scriptdiff.Row // as shown last (tests)
	// changes are the changed scenes' headings in the body, in order;
	// at is the one gone to last (-1: none yet)
	changes []fyne.CanvasObject
	titles  []string
	at      int
	// outside is a copy from outside (Merge Changes…, File…), one of the
	// versions to compare; merge, while merging
	outside   *outsideCopy
	merge     *mergeState
	fromLabel *widget.Label
	toLabel   *widget.Label
	mergeRow  *fyne.Container // merging: Merge Taken and what it does
	mergeBtn  *widget.Button
	mergeBar  *fyne.Container // merging, in the Menus look: Take, Leave, Take Scene
	choices   map[int]*widget.RadioGroup
	changeIDs []int // merging: the change each of changes is
}

var nowLabel = TL("The script now")

// showCompare compares draft fromID with toID (nowID: the script now),
// in the Compare middle tab (one at a time: a new compare replaces it).
func showCompare(w *MainWindow, drafts []savedDraft, fromID, toID string) *compareView {
	return showCompareWith(w, drafts, fromID, toID, nil, false)
}

// showCompareWith is showCompare with a copy from outside among the
// versions (outsideID), and merging: its changes since fromID offered.
func showCompareWith(w *MainWindow, drafts []savedDraft, fromID, toID string, oc *outsideCopy, merging bool) *compareView {
	cv := &compareView{w: w, drafts: drafts, at: -1, outside: oc}
	if merging {
		cv.merge = &mergeState{}
	}
	cv.narrow = w.narrow
	cv.labels, cv.ids = []string{nowLabel}, []string{nowID}
	if oc != nil {
		cv.labels, cv.ids = append(cv.labels, outsideLabel(oc)), append(cv.ids, outsideID)
	}
	hasSource := w.draftSource() != nil
	for _, d := range drafts {
		cv.labels = append(cv.labels, draftLabel(d))
		cv.ids = append(cv.ids, d.ID)
		hasSource = hasSource || d.Source != ""
	}
	cv.from = widget.NewSelect(trAll(cv.labels), func(string) { cv.show() })
	cv.to = widget.NewSelect(trAll(cv.labels), func(string) { cv.show() })
	cv.what = widget.NewSelect(trAll([]string{T("Script"), T("Source")}), func(string) { cv.show() })
	cv.what.SetSelected(T("Script"))
	cv.sideBySide = widget.NewCheck(T("Side by side"), func(on bool) {
		if on == cv.w.draftsSideBySide() {
			return
		}
		cv.w.settings.SetBoolean(draftsSidePref, on)
		_ = cv.w.settings.Save()
		cv.w.ribbonRefresh() // Collaboration > Drafts > Side by Side, the Compare tab's
		cv.show()
	})
	cv.sideBySide.SetChecked(w.draftsSideBySide())
	cv.summary = widget.NewLabel("")
	cv.summary.Wrapping = fyne.TextWrapWord
	cv.summary.Importance = widget.LowImportance
	cv.body = container.NewVBox()
	cv.scroll = container.NewVScroll(cv.body)

	var top fyne.CanvasObject
	fromWord, toWord := T("From:"), T("To:")
	if merging {
		fromWord, toWord = T("Base:"), T("Changes from:")
	}
	cv.fromLabel, cv.toLabel = widget.NewLabel(fromWord), widget.NewLabel(toWord)
	fromRow := container.NewBorder(nil, nil, cv.fromLabel, nil, cv.from)
	toRow := container.NewBorder(nil, nil, cv.toLabel, nil, cv.to)
	file := widget.NewButtonWithIcon(T("File…"), theme.FolderOpenIcon(), cv.chooseOutside)
	fyne.SetAccessibleLabel(file, T("Compare with a file"))
	extras := []fyne.CanvasObject{file}
	if hasSource && !merging {
		extras = append(extras, labelled(T("Compare:"), cv.what))
	}
	if cv.narrow {
		top = container.NewVBox(append([]fyne.CanvasObject{fromRow, toRow}, extras...)...)
	} else {
		extras = append(extras, cv.sideBySide)
		top = container.NewVBox(container.NewGridWithColumns(2, fromRow, toRow), container.NewHBox(extras...))
	}
	prev := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() { cv.step(-1) })
	fyne.SetAccessibleLabel(prev, T("Previous change"))
	next := widget.NewButtonWithIcon(T("Next Change"), theme.NavigateNextIcon(), func() { cv.step(1) })
	closeButton := widget.NewButtonWithIcon(T("Close"), theme.CancelIcon(), func() { w.closeCompare() })
	cv.mergeBar = cv.newMergeBar()
	cv.bar = container.NewHBox(prev, next, cv.mergeBar, layout.NewSpacer(), closeButton)
	cv.mergeRow = cv.newMergeRow()
	cv.box = container.NewBorder(container.NewVBox(cv.bar, top, cv.summary, cv.mergeRow), nil, nil, nil, cv.scroll)
	cv.follow()
	cv.from.SetSelected(T(cv.labelOf(fromID)))
	cv.to.SetSelected(T(cv.labelOf(toID)))
	w.compare = cv
	if w.mid.has("compare") {
		w.showMiddle("compare")
		w.relayout() // this one's box, if it was in front already
	} else {
		w.openMiddle("compare")
	}
	return cv
}

// follow shows the Menus look's bar and Side by side, or leaves them to
// the ribbon's tab.
func (cv *compareView) follow() {
	setVisible(cv.bar, !cv.w.ribbonOn())
	setVisible(cv.sideBySide, !cv.w.ribbonOn())
	setVisible(cv.mergeBar, cv.merge != nil)
	setVisible(cv.mergeRow, cv.merge != nil)
}

// closeCompare closes the Compare middle tab.
func (w *MainWindow) closeCompare() {
	if w.mid.has("compare") {
		w.closeMiddle("compare")
	}
	w.compare = nil
}

// step goes to the next changed scene (by 1) or the one before (-1).
func (cv *compareView) step(by int) {
	n := len(cv.changes)
	if n == 0 {
		cv.w.setStatus(T("No changes to go to"))
		return
	}
	switch {
	case cv.at < 0 && by < 0:
		cv.at = n - 1
	case cv.at < 0:
		cv.at = 0
	default:
		cv.at = (cv.at + by + n) % n
	}
	o := cv.changes[cv.at]
	cv.scroll.Offset.Y = max(0, min(o.Position().Y, cv.body.MinSize().Height-cv.scroll.Size().Height))
	cv.scroll.Refresh()
	cv.w.setStatus(T("Change %d of %d: %s", cv.at+1, n, cv.titles[cv.at]))
}

func (cv *compareView) labelOf(id string) string {
	for i, x := range cv.ids {
		if x == id {
			return cv.labels[i]
		}
	}
	return nowLabel
}

func (cv *compareView) idOf(label string) string {
	for i, l := range cv.labels {
		if l == label {
			return cv.ids[i]
		}
	}
	return nowID
}

// version is a version's text: the script's or its source's.
func (cv *compareView) version(id string, source bool) (string, error) {
	w := cv.w
	if id == nowID {
		if source {
			return string(w.draftSource()), nil
		}
		return w.textEditor.Text(), nil
	}
	if id == outsideID && cv.outside != nil {
		if source {
			return "", nil
		}
		return cv.outside.text, nil
	}
	for _, d := range cv.drafts {
		if d.ID != id {
			continue
		}
		ref := d.Text
		if source {
			if ref = d.Source; ref == "" {
				return "", nil
			}
		}
		data, err := w.extrasHome().readExtra(ref)
		if err != nil {
			return "", err
		}
		text, _ := decodeScript(data)
		return text, nil
	}
	return "", errors.New(T("no such draft"))
}

// show compares the two chosen, in the background, and shows it.
func (cv *compareView) show() {
	if fromUI(cv.from.Selected) == "" || fromUI(cv.to.Selected) == "" {
		return
	}
	if cv.merge != nil {
		cv.showMerged()
		return
	}
	source := fromUI(cv.what.Selected) == "Source"
	a, err := cv.version(cv.idOf(fromUI(cv.from.Selected)), source)
	if err == nil {
		var b string
		b, err = cv.version(cv.idOf(fromUI(cv.to.Selected)), source)
		if err == nil {
			cv.gen++
			gen := cv.gen
			heading := cv.headingTest(source)
			cv.summary.SetText(T("Comparing..."))
			inBackground(func() []scriptdiff.Row {
				return scriptdiff.Diff(scriptdiff.Split(a, heading), scriptdiff.Split(b, heading))
			}, func(rows []scriptdiff.Row) {
				if gen == cv.gen {
					cv.render(rows)
				}
			})
			return
		}
	}
	cv.summary.SetText(T("Could not read it: %s", err.Error()))
	cv.body.RemoveAll()
}

// headingTest tells a scene heading's line (a Markdown heading's for a
// source or a Markdown document).
func (cv *compareView) headingTest(source bool) func(string) bool {
	if source || cv.w.markdown {
		return func(l string) bool { return strings.HasPrefix(l, "#") }
	}
	starts := cv.w.sceneStarts()
	return func(l string) bool { return isSceneHeadingIn(l, starts) }
}

// maxCompareRows is as many rows as Compare shows; past them, a note.
const maxCompareRows = 400

// render shows the rows by scene: a changed scene's heading, its changed
// elements (the unchanged counted), and the unchanged scenes counted
// between.
func (cv *compareView) render(rows []scriptdiff.Row) {
	cv.rows = rows
	cv.body.RemoveAll()
	cv.changes, cv.titles, cv.at = nil, nil, -1
	cv.scroll.Offset.Y = 0
	removed, added, changed := scriptdiff.Count(rows)
	scenes := scriptdiff.Group(rows)
	nChanged := 0
	for _, s := range scenes {
		if s.Changed {
			nChanged++
		}
	}
	if removed+added+changed == 0 {
		cv.summary.SetText(T("The same, word for word."))
		return
	}
	cv.summary.SetText(T("%s changed: %s cut, %s added, %s changed.", TN(nChanged, "%d scene", "%d scenes"), TN(removed, "%d element", "%d elements"), TN(added, "%d element", "%d elements"), TN(changed, "%d element", "%d elements")))
	side := cv.sideBySide.Checked && !cv.narrow
	shown, same := 0, 0
	flushSame := func() {
		if same > 0 {
			cv.body.Add(muted(T("⋯ %s the same", TN(same, "%d scene", "%d scenes"))))
			same = 0
		}
	}
	for _, s := range scenes {
		if !s.Changed {
			same++
			continue
		}
		flushSame()
		if shown >= maxCompareRows {
			cv.body.Add(muted(T("⋯ more changes: compare fewer drafts apart to see them all")))
			break
		}
		title := s.Heading
		rows := s.Rows
		if len(rows) > 0 && rows[0].Heading && rows[0].Kind != scriptdiff.Same && rows[0].Kind != scriptdiff.Changed {
			// a scene cut or added whole: said in its title
			title += map[scriptdiff.Kind]string{scriptdiff.Removed: "  (cut)", scriptdiff.Added: "  (new)"}[rows[0].Kind]
			rows = rows[1:]
		}
		if title == "" {
			title = T("Before the first scene")
		}
		h := widget.NewLabel(title)
		h.TextStyle.Bold = true
		h.Wrapping = fyne.TextWrapWord
		mark := container.NewVBox(widget.NewSeparator(), h)
		cv.changes, cv.titles = append(cv.changes, mark), append(cv.titles, title)
		cv.body.Add(mark)
		run := 0
		for i := 0; i < len(rows); i++ {
			r := rows[i]
			if r.Kind == scriptdiff.Same {
				if !r.Heading {
					run++
				}
				continue
			}
			if run > 0 {
				cv.body.Add(muted(T("⋯ %s the same", TN(run, "%d element", "%d elements"))))
				run = 0
			}
			if side && r.Kind == scriptdiff.Removed && i+1 < len(rows) && rows[i+1].Kind == scriptdiff.Added {
				// cut on the left, what came instead on the right
				cv.body.Add(container.NewGridWithColumns(2, diffRow(r, false), diffRow(rows[i+1], false)))
				i++
			} else {
				cv.body.Add(diffRow(r, side))
			}
			shown++
		}
		if run > 0 {
			cv.body.Add(muted(T("⋯ %s the same", TN(run, "%d element", "%d elements"))))
		}
	}
	flushSame()
	cv.body.Refresh()
}

// diffRow is one compared element: side by side (the old left, the new
// right) or one under the other.
func diffRow(r scriptdiff.Row, side bool) fyne.CanvasObject {
	cut := widget.RichTextStyle{ColorName: theme.ColorNameError, Inline: true, TextStyle: fyne.TextStyle{Strikethrough: true}}
	add := widget.RichTextStyle{ColorName: theme.ColorNameSuccess, Inline: true, TextStyle: fyne.TextStyle{Underline: true}}
	plain := widget.RichTextStyle{Inline: true}
	text := func(segs ...widget.RichTextSegment) *widget.RichText {
		rt := widget.NewRichText(segs...)
		rt.Wrapping = fyne.TextWrapWord
		return rt
	}
	seg := func(s string, st widget.RichTextStyle) widget.RichTextSegment {
		return &widget.TextSegment{Text: s, Style: st}
	}
	var old, new []widget.RichTextSegment
	switch r.Kind {
	case scriptdiff.Removed:
		old = []widget.RichTextSegment{seg(r.Old, cut)}
	case scriptdiff.Added:
		new = []widget.RichTextSegment{seg(r.New, add)}
	case scriptdiff.Changed:
		for _, wd := range r.Words {
			switch wd.Kind {
			case scriptdiff.Same:
				old = append(old, seg(wd.Text, plain))
				new = append(new, seg(wd.Text, plain))
			case scriptdiff.Removed:
				old = append(old, seg(wd.Text, cut))
			case scriptdiff.Added:
				new = append(new, seg(wd.Text, add))
			}
		}
	}
	if side {
		left, right := fyne.CanvasObject(layout.NewSpacer()), fyne.CanvasObject(layout.NewSpacer())
		if old != nil {
			left = text(old...)
		}
		if new != nil {
			right = text(new...)
		}
		return container.NewGridWithColumns(2, left, right)
	}
	if r.Kind == scriptdiff.Changed { // the words in one text, cut then added
		var all []widget.RichTextSegment
		for _, wd := range r.Words {
			switch wd.Kind {
			case scriptdiff.Same:
				all = append(all, seg(wd.Text, plain))
			case scriptdiff.Removed:
				all = append(all, seg(wd.Text, cut))
			case scriptdiff.Added:
				all = append(all, seg(wd.Text, add))
			}
		}
		return text(all...)
	}
	return text(append(old, new...)...)
}

func muted(s string) *widget.Label {
	l := widget.NewLabel(s)
	l.Importance = widget.LowImportance
	return l
}

// compareDrafts is Collaboration > Compare…: the newest draft with the
// script now, in Drafts' compare (the Drafts window, saying there are
// none yet, without one).
func (w *MainWindow) compareDrafts() {
	w.afterBundleWrites(func() {
		ds, err := readDrafts(w.extrasHome())
		if err != nil {
			dialog.ShowError(err, w.fyneWindow)
			return
		}
		if len(ds) == 0 {
			w.showDrafts()
			return
		}
		showCompare(w, ds, ds[len(ds)-1].ID, nowID)
	})
}
