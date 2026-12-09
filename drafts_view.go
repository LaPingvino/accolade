// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/versions"

	"github.com/LaPingvino/lexington/scriptdiff"
)

// Versions > Save Version… (drafts.go has the store, history.go its
// relations; the Versions view is versions_view.go) and Compare (two
// versions, or one with the script now or a file from outside, by scene
// and element: side by side on a desktop, one under the other on a
// phone). File > Merge Changes… takes a
// copy's changes over, in the same compare (merge.go, merge_view.go).

// showSaveDraft is Versions > Save Version…: a name for the version,
// and the way to record it as sent out instead.
func (w *MainWindow) showSaveDraft() {
	w.afterBundleWrites(func() {
		ds, _ := versions.ReadMain(w.extrasHome())
		entry := widget.NewEntry()
		entry.SetPlaceHolder(T("Version %d", len(ds)+1))
		where := wrappedLabel(draftsWhere(&w.docFile))
		where.Importance = widget.LowImportance
		var d *dialog.FormDialog
		sent := widget.NewButtonWithIcon(T("Record as Sent Out Instead…"), theme.MailSendIcon(), func() {
			d.Hide()
			w.showRecordSentOut()
		})
		sent.Importance = widget.LowImportance
		d = dialog.NewForm(T("Save Version"), T("Save"), T("Cancel"), []*widget.FormItem{
			widget.NewFormItem(T("Name"), entry),
			widget.NewFormItem("", hint(T("A version of your own, to come back to or compare with. Sent it to someone? Record it as sent out: it is kept strict, and the changes after it are marked."))),
			widget.NewFormItem("", sent),
			widget.NewFormItem("", where),
		}, func(ok bool) {
			if !ok {
				return
			}
			name := entry.Text
			if strings.TrimSpace(name) == "" {
				name = entry.PlaceHolder
			}
			w.addDraft(name, false, func(d versions.Version, _ bool, err error) {
				if err != nil {
					showErrorDialog(fmt.Errorf(T("could not save the version: %v"), err), w.fyneWindow)
					return
				}
				w.versionsChanged()
				w.setStatus(T("Version “%s” saved", d.Name))
			})
		}, w.fyneWindow)
		entry.OnSubmitted = func(string) { d.Submit() }
		d.Resize(fitDialog(w.fyneWindow, 500, 300))
		d.Show()
		w.fyneWindow.Canvas().Focus(entry)
	})
}

// draftsWhere says where the drafts are kept.
func draftsWhere(w *docFile) string {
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
	w        *MainWindow
	drafts   []versions.Version // newest first
	from, to *filterSelect      // a filter past a few versions (version_filter.go)
	what     *widget.Select     // Script or Source (if any draft has one), or a document beside it
	whatDocs []string           // the document each of what's options is ("" the script, or its source)
	// doc is the document beside the script compared (versions_documents.go):
	// its versions alone, no "now"; "" the script's
	doc        string
	sideBySide *widget.Check
	byLine     *widget.Check // changes line by line, not word by word
	note       *widget.Label // the change in front, in a phrase (compare_note.go)
	narrow     bool
	summary    *bidiLabel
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
	merge     *versions.MergeState
	fromLabel *widget.Label
	toLabel   *widget.Label
	mergeRow  *fyne.Container // merging: Merge Taken and what it does
	mergeBtn  *widget.Button
	mergeBar  *fyne.Container // merging, in the Menus look: Take, Leave, Take Scene
	choices   map[int]*widget.RadioGroup
	changeIDs []int // merging: the change each of changes is
}

var nowLabel = TL("The script now")

// nowLabelOf is how Compare names the window's text as it is now.
func nowLabelOf(w *MainWindow) string {
	if w.markdown {
		return TL("The document now")
	}
	return nowLabel
}

// showCompare compares draft fromID with toID (nowID: the script now),
// in the Compare middle tab (one at a time: a new compare replaces it).
func showCompare(w *MainWindow, drafts []versions.Version, fromID, toID string) *compareView {
	return showCompareWith(w, drafts, fromID, toID, nil, false)
}

// showCompareWith is showCompare with a copy from outside among the
// versions (outsideID), and merging: its changes since fromID offered.
func showCompareWith(w *MainWindow, drafts []versions.Version, fromID, toID string, oc *outsideCopy, merging bool) *compareView {
	return showCompareIn(w, drafts, fromID, toID, oc, merging, "")
}

// showCompareWithDoc compares two versions of the document doc beside
// the script (versions_documents.go): its versions alone.
func showCompareWithDoc(w *MainWindow, drafts []versions.Version, fromID, toID, doc string) *compareView {
	return showCompareIn(w, drafts, fromID, toID, nil, false, doc)
}

// showCompareIn is showCompareWith for the document doc ("" the script).
func showCompareIn(w *MainWindow, drafts []versions.Version, fromID, toID string, oc *outsideCopy, merging bool, doc string) *compareView {
	cv := &compareView{w: w, drafts: drafts, at: -1, outside: oc, doc: doc}
	if merging {
		cv.merge = &versions.MergeState{}
	}
	cv.narrow = w.narrow
	cv.labels, cv.ids = []string{nowLabelOf(w)}, []string{nowID}
	if doc != "" {
		cv.labels, cv.ids = nil, nil // a document's versions: no "now"
	}
	if oc != nil {
		cv.labels, cv.ids = append(cv.labels, outsideLabel(oc)), append(cv.ids, outsideID)
	}
	hasSource := w.draftSource() != nil
	for _, d := range drafts {
		cv.labels = append(cv.labels, draftLabel(d))
		cv.ids = append(cv.ids, d.ID)
		hasSource = hasSource || d.Source != ""
	}
	cv.from = newFilterSelect(trAll(cv.labels), cv.haystack, func(string) { cv.show() })
	cv.to = newFilterSelect(trAll(cv.labels), cv.haystack, func(string) { cv.show() })
	cv.what = cv.newWhat(hasSource && doc == "")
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
	cv.byLine = widget.NewCheck(T("Line by line"), func(on bool) {
		if on == cv.w.compareByLine() {
			return
		}
		cv.w.changeSetting(compareLinesPref, func(s *Settings) { s.SetBoolean(compareLinesPref, on) })
		cv.show()
	})
	cv.byLine.SetChecked(w.compareByLine())
	cv.summary = wrappedLabel("")
	cv.summary.Importance = widget.LowImportance
	cv.note = widget.NewLabel("")
	cv.note.Wrapping = fyne.TextWrapWord
	cv.note.Hide()
	cv.body = container.NewVBox()
	cv.scroll = container.NewVScroll(cv.body)

	var top fyne.CanvasObject
	fromWord, toWord := T("From:"), T("To:")
	if merging {
		fromWord, toWord = T("Base:"), T("Changes from:")
	}
	cv.fromLabel, cv.toLabel = widget.NewLabel(fromWord), widget.NewLabel(toWord)
	fromRow := border(nil, nil, cv.fromLabel, nil, cv.from)
	toRow := border(nil, nil, cv.toLabel, nil, cv.to)
	file := widget.NewButtonWithIcon(T("File…"), theme.FolderOpenIcon(), cv.chooseOutside)
	fyne.SetAccessibleLabel(file, T("Compare with a file"))
	extras := []fyne.CanvasObject{file}
	if len(cv.what.Options) > 1 && !merging {
		extras = append(extras, labelled(T("Compare:"), cv.what))
	}
	if cv.narrow {
		top = container.NewVBox(append([]fyne.CanvasObject{fromRow, toRow}, append(extras, cv.byLine)...)...)
	} else {
		extras = append(extras, cv.sideBySide, cv.byLine)
		top = container.NewVBox(gridCols(2, fromRow, toRow), hbox(extras...))
	}
	prev := widget.NewButtonWithIcon("", dirIcon(theme.NavigateBackIcon()), func() { cv.step(-1) })
	fyne.SetAccessibleLabel(prev, T("Previous change"))
	next := widget.NewButtonWithIcon(T("Next Change"), dirIcon(theme.NavigateNextIcon()), func() { cv.step(1) })
	closeButton := widget.NewButtonWithIcon(T("Close"), theme.CancelIcon(), func() { w.closeCompare() })
	stepThrough := widget.NewButtonWithIcon(T("Step Through in the Script"), theme.MediaFastForwardIcon(), cv.stepThrough) // (revision_diffs.go)
	if cv.narrow {                                                                                                         // a phone: its icon, its name for a screen reader
		stepThrough.SetText("")
		fyne.SetAccessibleLabel(stepThrough, T("Step Through in the Script"))
	}
	cv.mergeBar = cv.newMergeBar()
	cv.bar = hbox(prev, next, stepThrough, cv.mergeBar, layout.NewSpacer(), closeButton)
	cv.mergeRow = cv.newMergeRow()
	cv.box = border(container.NewVBox(cv.bar, top, cv.summary, cv.note, cv.mergeRow), nil, nil, nil, cv.scroll)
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
	setVisible(cv.byLine, !cv.w.ribbonOn())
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

// haystack is what the selects' option i is found by: a version's
// name, who from, colour and date; the script now and a file their label.
func (cv *compareView) haystack(i int) string {
	if i < 0 || i >= len(cv.ids) {
		return ""
	}
	for _, d := range cv.drafts {
		if d.ID == cv.ids[i] && d.ID != nowID {
			return versionHaystack(d)
		}
	}
	return T(cv.labels[i])
}

func (cv *compareView) labelOf(id string) string {
	for i, x := range cv.ids {
		if x == id {
			return cv.labels[i]
		}
	}
	return nowLabelOf(cv.w)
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
		data, err := w.extrasHome().ReadExtra(ref)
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
	i := cv.what.SelectedIndex()
	source := i > 0 && cv.whatDocs[i] == "" // the script's source, not a document beside it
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
	if source || cv.w.markdown || cv.doc != "" {
		return func(l string) bool { return strings.HasPrefix(l, "#") }
	}
	starts := cv.w.sceneStarts()
	return func(l string) bool { return isSceneHeadingIn(l, starts) || forcedHeading(l) }
}

// maxCompareRows is as many rows of the text as Compare shows (the
// outline's not counted); past them, a note. A script read from a PDF
// against it retyped has some 460 (2026-12-06).
const maxCompareRows = 600

// render shows the rows by scene: a changed scene's heading, its changed
// elements (the unchanged counted), and the unchanged scenes counted
// between. What changed only in form (case, punctuation, spacing, notes:
// a retyped copy's) is the same; a scene whose text is the same but its
// outline changed (a synopsis added) is counted with the same, the
// outline's changes said in the summary.
func (cv *compareView) render(rows []scriptdiff.Row) {
	cv.rows = rows
	cv.body.RemoveAll()
	cv.note.Hide()
	cv.changes, cv.titles, cv.at = nil, nil, -1
	cv.scroll.Offset.Y = 0
	removed, added, changed, outline, form := 0, 0, 0, 0, 0
	for _, r := range rows {
		switch {
		case r.Form:
			form++
		case r.Kind == scriptdiff.Same:
		case r.Outline:
			outline++
		case r.Kind == scriptdiff.Removed:
			removed++
		case r.Kind == scriptdiff.Added:
			added++
		default:
			changed++
		}
	}
	scenes := scriptdiff.Group(rows)
	textChanged := func(s scriptdiff.Scene) bool {
		for _, r := range s.Rows {
			if r.Kind != scriptdiff.Same && !r.Outline {
				return true
			}
		}
		return false
	}
	nChanged := 0
	for _, s := range scenes {
		if textChanged(s) {
			nChanged++
		}
	}
	also := ""
	if outline > 0 {
		also += " " + T("Outline: %s cut, added or changed.", TN(outline, "%d element", "%d elements"))
	}
	if form > 0 {
		also += " " + T("%s the same but for case, punctuation, spacing or notes.", TN(form, "%d element", "%d elements"))
	}
	if removed+added+changed == 0 {
		if also == "" {
			cv.summary.SetText(T("The same, word for word."))
		} else {
			cv.summary.SetText(T("The text is the same.") + also)
		}
		return
	}
	prose := cv.w.markdown || cv.doc != "" // sections, not scenes
	unit := func(n int) string {
		if prose {
			return TN(n, "%d section", "%d sections")
		}
		return TN(n, "%d scene", "%d scenes")
	}
	cv.summary.SetText(T("%s changed: %s cut, %s added, %s changed.", unit(nChanged), TN(removed, "%d element", "%d elements"), TN(added, "%d element", "%d elements"), TN(changed, "%d element", "%d elements")) + also)
	side := cv.sideBySide.Checked && !cv.narrow
	shown, same := 0, 0
	flushSame := func() {
		if same > 0 {
			cv.body.Add(muted(T("⋯ %s the same", unit(same))))
			same = 0
		}
	}
	for _, s := range scenes {
		if !textChanged(s) {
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
			if prose {
				title = T("Before the first heading")
			}
		}
		h := wrappedLabel(title)
		h.TextStyle.Bold = true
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
			phrase, text := changePhrase(r), r.New
			if text == "" {
				text = r.Old
			}
			if r.Kind == scriptdiff.Changed && cv.byLine.Checked {
				r.Words = scriptdiff.LineWords(r.Old, r.New)
			}
			if side && r.Kind == scriptdiff.Removed && i+1 < len(rows) && rows[i+1].Kind == scriptdiff.Added {
				// cut on the left, what came instead on the right
				phrase += "; " + changePhrase(rows[i+1])
				text += " / " + rows[i+1].New
				cv.body.Add(newDiffRowBox(gridCols(2, diffRow(r, false), diffRow(rows[i+1], false)), phrase, text, cv.showNote))
				i++
			} else {
				cv.body.Add(newDiffRowBox(diffRow(r, side), phrase, text, cv.showNote))
			}
			if !r.Outline {
				shown++
			}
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
		return gridCols(2, left, right)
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
		ds, err := versions.ReadMain(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		if len(ds) == 0 {
			w.showVersions()
			return
		}
		showCompare(w, ds, ds[len(ds)-1].ID, nowID)
	})
}
