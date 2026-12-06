// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"errors"
	"fmt"
	"image/color"
	"slices"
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
)

// The Versions view (Versions > Versions…, docs/help/versions.md): a
// middle tab listing the script's versions (history.go), newest first,
// each with who, when, its colour, what it is based on and the official
// line's ★. From it a version is opened (read only), compared with now
// or another, continued from, its relations edited (Details…), a
// received one's changes merged into the script (Merge into Now…), the
// newest sent-out version withdrawn, and versions from someone else
// imported (Import as Version…, versions_import.go). It keeps nothing of its own: every
// change is written to history.toml.

// versionsView is the Versions middle tab.
type versionsView struct {
	w                                             *MainWindow
	h                                             *history
	err                                           error
	official                                      string
	rows                                          []savedDraft // newest first
	selected                                      int
	list                                          *ringList
	box                                           *fyne.Container
	listBox                                       *fyne.Container
	problem                                       *bidiLabel
	where                                         *bidiLabel
	open, compare, continueBtn, details, withdraw *widget.Button
	merge                                         *widget.Button // a received version's Merge into Now…
	save, sent, imp                               *widget.Button
	// doc is the document whose versions are shown ("" the script's; a
	// document beside it: versions_documents.go), docPick the choice of
	// it (docIDs its options' documents), shown while there are any
	doc     string
	docIDs  []string
	docPick *widget.Select
	docRow  fyne.CanvasObject
	// filter narrows the list past versionFilterMin versions
	// (version_filter.go); rows stay all of them, selected an index
	// into rows
	filter *versionsFilter
}

// showVersions is Versions > Versions…: the view, as a middle tab.
func (w *MainWindow) showVersions() {
	w.afterBundleWrites(func() {
		if w.versions == nil {
			w.versions = newVersionsView(w)
		}
		w.versions.refresh()
		w.openMiddle("versions")
		if f := w.versions.filter.field; !f.Hidden { // a long list: type to find one
			w.fyneWindow.Canvas().Focus(f)
		}
	})
}

// versionsChanged reads the versions again where they are shown: the
// view, the margin's marks, the menus.
func (w *MainWindow) versionsChanged() {
	w.revisionGen++
	if w.versions != nil {
		w.versions.refresh()
	}
	w.updateRevisionMarks()
	w.refreshMenu()
}

func newVersionsView(w *MainWindow) *versionsView {
	vv := &versionsView{w: w, selected: -1}
	vv.list = newRingList(func() int { return len(vv.filter.shown) },
		func() fyne.CanvasObject {
			swatch := canvas.NewRectangle(color.Transparent)
			swatch.SetMinSize(fyne.NewSize(theme.Padding()*2, 1))
			name := bidiText("")
			name.TextStyle.Bold = true
			info := bidiText("")
			info.SizeName = theme.SizeNameCaptionText
			return border(nil, nil, swatch, nil, container.NewVBox(name, info))
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			if id >= len(vv.filter.shown) {
				return
			}
			d := vv.rows[vv.filter.shown[id]]
			c := o.(*fyne.Container)
			var swatch *canvas.Rectangle
			var texts *fyne.Container
			for _, x := range c.Objects {
				switch x := x.(type) {
				case *canvas.Rectangle:
					swatch = x
				case *fyne.Container:
					texts = x
				}
			}
			swatch.FillColor = color.Transparent
			if d.Colour != "" {
				swatch.FillColor = revisionInk(d.Colour)
			}
			swatch.Refresh()
			texts.Objects[0].(*bidiLabel).SetText(vv.title(d))
			texts.Objects[1].(*bidiLabel).SetText(vv.describe(d))
		})
	vv.newFilter()
	vv.list.OnSelected = func(id widget.ListItemID) {
		vv.selected = -1
		if id < len(vv.filter.shown) {
			vv.selected = vv.filter.shown[id]
		}
		vv.follow()
	}
	vv.list.OnUnselected = func(widget.ListItemID) { vv.selected = -1; vv.follow() }

	vv.open = widget.NewButtonWithIcon(T("Open"), theme.FileTextIcon(), func() {
		if d, ok := vv.chosen(); ok && d.Document != "" {
			w.openDocumentText(vv.h, d)
		} else if ok {
			w.openVersionText(d)
		}
	})
	vv.compare = widget.NewButtonWithIcon(T("Compare with Now"), res(compareIcon)(), func() {
		if d, ok := vv.chosen(); ok && d.Document != "" {
			w.compareDocument(d.Document, d.ID, "")
		} else if ok {
			showCompare(w, vv.rows, d.ID, nowID)
		}
	})
	vv.continueBtn = widget.NewButtonWithIcon(T("Continue from Here…"), theme.HistoryIcon(), func() {
		if d, ok := vv.chosen(); ok {
			w.askContinueFrom(d)
		}
	})
	vv.details = widget.NewButtonWithIcon(T("Details…"), theme.DocumentCreateIcon(), func() {
		if d, ok := vv.chosen(); ok {
			w.versionDetails(vv.h, d)
		}
	})
	vv.withdraw = widget.NewButtonWithIcon(T("Withdraw…"), theme.ContentUndoIcon(), w.withdrawLastIssue)
	vv.merge = widget.NewButtonWithIcon(T("Merge into Now…"), res(compareIcon)(), func() {
		if d, ok := vv.chosen(); ok {
			w.mergeVersionIntoNow(vv.rows, d)
		}
	})
	save := widget.NewButtonWithIcon(T("Save Version…"), res(draftIcon)(), w.showSaveDraft)
	sent := widget.NewButtonWithIcon(T("Record as Sent Out…"), theme.MailSendIcon(), func() {
		d, ok := vv.chosen()
		if vv.doc == "" || !ok {
			w.showRecordSentOut()
			return
		}
		// a document's version chosen: it as it went out (versions_documents.go)
		data, err := w.extrasHome().readExtra(d.Text)
		if err != nil {
			showErrorDialog(fmt.Errorf(T("could not read the version %s: %v"), d.Name, err), w.fyneWindow)
			return
		}
		text, _ := decodeScript(data)
		w.askDocumentSentOut(d, text, nil)
	})
	imp := widget.NewButtonWithIcon(T("Import as Version…"), theme.UploadIcon(), func() {
		if vv.doc != "" && vv.h != nil {
			w.importDocumentVersion(vv.h.docName(vv.doc))
			return
		}
		w.importAsVersion()
	})
	addDoc := widget.NewButtonWithIcon(T("Add a Document…"), theme.FileApplicationIcon(), w.addDocument)
	vv.save, vv.sent, vv.imp = save, sent, imp
	vv.docPick = widget.NewSelect(nil, func(string) {
		if i := vv.docPick.SelectedIndex(); i >= 0 && i < len(vv.docIDs) && vv.docIDs[i] != vv.doc {
			vv.doc = vv.docIDs[i]
			vv.refresh()
		}
	})
	vv.docRow = labelled(T("Document"), vv.docPick)
	edit := widget.NewButtonWithIcon(T("Edit Relations File…"), theme.DocumentIcon(), w.editHistoryFile)
	closeButton := widget.NewButtonWithIcon(T("Close"), theme.CancelIcon(), func() { w.closeMiddle("versions") })

	vv.where = wrappedLabel("")
	vv.where.Importance = widget.LowImportance
	vv.problem = wrappedLabel("")
	vv.problem.Importance = widget.DangerImportance
	vv.listBox = container.NewStack()
	var actions, more fyne.CanvasObject
	if w.narrow { // the short labels: two buttons a row fit a phone
		for b, short := range map[*widget.Button]string{vv.compare: T("Compare"), vv.continueBtn: T("Continue…"), sent: T("Sent Out…"), imp: T("Import…"), vv.merge: T("Merge…")} {
			fyne.SetAccessibleLabel(b, b.Text)
			b.SetText(short)
		}
		actions = gridCols(2, vv.open, vv.compare, vv.continueBtn, vv.details, vv.merge, vv.withdraw)
		more = gridCols(2, save, sent, imp, addDoc, edit, closeButton)
	} else {
		actions = hbox(vv.open, vv.compare, vv.continueBtn, vv.details, vv.merge, vv.withdraw)
		more = hbox(save, sent, imp, addDoc, layout.NewSpacer(), edit, closeButton)
	}
	vv.box = border(container.NewVBox(vv.docRow, vv.where, vv.problem, vv.filterBox()),
		container.NewVBox(widget.NewSeparator(), actions, more), nil, nil, vv.listBox)
	return vv
}

// refresh reads the history again and shows it.
func (vv *versionsView) refresh() {
	w := vv.w
	vv.h, vv.err = readHistory(w.extrasHome())
	vv.where.SetText(draftsWhere(w))
	vv.rows, vv.official, vv.selected = nil, "", -1 // the newest chosen again
	vv.filter.shown = vv.filter.shown[:0]           // rows of another document may come: none shown until applyFilter
	if vv.err != nil {
		vv.problem.SetText(T("The versions cannot be read: %v. Edit Relations File… shows the file to set it right; nothing is written over it until then.", vv.err))
		vv.problem.Show()
	} else {
		vv.problem.Hide()
		vv.official, _ = vv.h.officialLine()
	}
	vv.followDocs()
	if vv.err == nil {
		vv.rows = slices.Clone(vv.h.orderedOf(vv.doc))
		slices.Reverse(vv.rows)
	}
	if len(vv.rows) == 0 && vv.err == nil {
		empty := T("No versions yet. Save Version… keeps the script as it is now, to come back to or compare with; Record as Sent Out… keeps what went to someone, strict and comparable.")
		if w.markdown {
			empty = T("No versions yet. Save Version… keeps the document as it is now, to come back to or compare with; Record as Sent Out… keeps what went to someone, strict and comparable.")
		}
		none := wrappedLabel(empty)
		vv.listBox.Objects = []fyne.CanvasObject{container.NewVBox(none)}
	} else {
		vv.listBox.Objects = []fyne.CanvasObject{vv.list.view()}
	}
	vv.listBox.Refresh()
	vv.applyFilter(false) // the filter typed is kept: Details… and the like refresh
}

// follow enables the buttons the chosen version allows.
func (vv *versionsView) follow() {
	d, ok := vv.chosen()
	for _, b := range []*widget.Button{vv.open, vv.compare, vv.continueBtn, vv.details} {
		if ok {
			b.Enable()
		} else {
			b.Disable()
		}
	}
	vv.merge.Hide()
	if ok && d.Received && vv.doc == "" {
		vv.merge.Show()
	}
	// a document beside the script: its versions opened to edit,
	// compared with each other, a newer file imported as its next
	beside := vv.doc != ""
	setVisible(vv.continueBtn, !beside)
	setVisible(vv.save, !beside)

	if beside {
		vv.compare.SetText(T("Compare…"))
		vv.imp.SetText(T("Import a New Version…"))
	} else {
		vv.compare.SetText(T("Compare with Now"))
		vv.imp.SetText(T("Import as Version…"))
	}
	if vv.w.narrow { // the short labels (newVersionsView)
		vv.compare.SetText(T("Compare"))
		vv.imp.SetText(T("Import…"))
	}
	vv.withdraw.Disable()
	vv.withdraw.Hide()
	if ok && !beside && !vv.w.markdown && sentOut(d) && d.Withdrawn == "" && d.Line == vv.official {
		vv.withdraw.Show()
		if vv.newestIssue() == d.ID {
			vv.withdraw.Enable()
		}
	}
}

// newestIssue is the official line's newest sent-out version not
// withdrawn: the one Withdraw… takes.
func (vv *versionsView) newestIssue() string {
	for _, d := range vv.rows {
		if sentOut(d) && d.Withdrawn == "" && d.Line == vv.official {
			return d.ID
		}
	}
	return ""
}

func (vv *versionsView) chosen() (savedDraft, bool) {
	if vv.selected < 0 || vv.selected >= len(vv.rows) {
		return savedDraft{}, false
	}
	return vv.rows[vv.selected], true
}

// title is a version's first line: its name, ★ on the official line.
func (vv *versionsView) title(d savedDraft) string {
	s := d.Name
	if vv.official != "" && d.Line == vv.official && sentOut(d) && !vv.w.markdown && d.Document == "" { // a revision set
		s += " ★"
	}
	return s
}

// describe is a version's second line: what it is, when, who, what it
// is based on.
func (vv *versionsView) describe(d savedDraft) string {
	parts := []string{versionKindWord(d, vv.w.rigid() && !vv.w.markdown)}
	day := d.Date.Local().Format("2 Jan 2006, 15:04")
	if d.Issued != "" {
		if t, err := time.ParseInLocation("2006-01-02", d.Issued, time.Local); err == nil {
			day = t.Format("2 Jan 2006")
		}
	}
	parts = append(parts, day)
	if d.From != "" && d.From != meOrigin {
		parts = append(parts, T("from %s", d.From))
	}
	if d.To != "" {
		parts = append(parts, T("to %s", d.To))
	}
	if len(d.Parents) > 0 {
		var names []string
		for _, p := range d.Parents {
			if o, ok := vv.h.byID(p); ok {
				names = append(names, o.Name)
			}
		}
		parts = append(parts, T("based on %s", strings.Join(names, " + ")))
	}
	if len(vv.h.Lines) > 1 {
		parts = append(parts, T("line: %s", vv.h.lineName(d.Line)))
	}
	if vv.h.Head == d.ID && vv.w.markdown {
		parts = append(parts, T("the document continues from here"))
	} else if vv.h.Head == d.ID {
		parts = append(parts, T("the script continues from here"))
	}
	return strings.Join(parts, " · ")
}

// versionKindWord is a version's kind, as the style says it.
func versionKindWord(d savedDraft, rigid bool) string {
	switch historyKind(d) {
	case tomlSent:
		if rigid {
			return T("issued")
		}
		return T("sent out")
	case tomlReceived:
		return T("received")
	case tomlWithdrawn:
		return T("withdrawn %s", d.Withdrawn)
	case tomlSource:
		return T("source lock")
	}
	return T("saved")
}

// Opening a version: read only, as a middle tab.

// versionTextView is a version opened: its text, read only.
type versionTextView struct {
	d   savedDraft
	box fyne.CanvasObject
	ed  *editor.ScriptEditor // a document's, to edit (versions_documents.go); nil the script's
	// base is a document's text as last kept (its edits are what differs);
	// letGo: its edits may go without asking
	base  string
	letGo bool
}

// openVersionText opens version d's text, read only, in a middle tab
// (one at a time: another replaces it).
func (w *MainWindow) openVersionText(d savedDraft) {
	data, err := w.extrasHome().readExtra(d.Text)
	if err != nil {
		showErrorDialog(fmt.Errorf(T("could not read the version %s: %v"), d.Name, err), w.fyneWindow)
		return
	}
	text, _ := decodeScript(data)
	body := widget.NewLabel(text)
	body.TextStyle.Monospace = true
	body.Selectable = true
	head := bidiText(T("%s (read only: a version is never changed)", d.Name))
	head.TextStyle.Bold = true
	compare := widget.NewButtonWithIcon(T("Compare with Now"), res(compareIcon)(), func() {
		ds, _ := readDrafts(w.extrasHome())
		slices.Reverse(ds)
		showCompare(w, ds, d.ID, nowID)
	})
	cont := widget.NewButtonWithIcon(T("Continue from Here…"), theme.HistoryIcon(), func() { w.askContinueFrom(d) })
	closeButton := widget.NewButtonWithIcon(T("Close"), theme.CancelIcon(), func() { w.closeMiddle("version") })
	bar := hbox(head, layout.NewSpacer(), compare, cont, closeButton)
	w.versionText = &versionTextView{d: d, box: border(bar, nil, nil, nil, container.NewScroll(body))}
	if w.mid.has("version") {
		w.showMiddle("version")
		w.relayout()
	} else {
		w.openMiddle("version")
	}
}

// Continue from Here.

// askContinueFrom asks, then continues from version d.
func (w *MainWindow) askContinueFrom(d savedDraft) {
	what := T("The script becomes this version's text again, and the next version is based on it. The script as it is now is saved as a version first, so nothing is lost; Undo takes the text back.")
	done := T("Continuing from “%s”: the script as it was is saved as a version", d.Name)
	if w.markdown {
		what = T("The document becomes this version's text again, and the next version is based on it. The document as it is now is saved as a version first, so nothing is lost; Undo takes the text back.")
		done = T("Continuing from “%s”: the document as it was is saved as a version", d.Name)
	}
	showConfirmDialog(T("Continue from “%s”?", d.Name), what,
		func(ok bool) {
			if !ok {
				return
			}
			w.continueFrom(d, func(err error) {
				if err != nil {
					showErrorDialog(err, w.fyneWindow)
					return
				}
				w.setStatus(done)
			})
		}, w.fyneWindow)
}

// continueFrom makes version d's text the script's, the script as it
// was saved as a version first (unless one holds it already), the text
// replaced in one undo step, and d made the head: the next version is
// based on it.
func (w *MainWindow) continueFrom(d savedDraft, done func(error)) {
	finish := func(err error) {
		w.versionsChanged()
		if done != nil {
			done(err)
		}
	}
	data, err := w.extrasHome().readExtra(d.Text)
	if err != nil {
		finish(fmt.Errorf(T("could not read the version %s: %v"), d.Name, err))
		return
	}
	text, _ := decodeScript(data)
	w.addDraft(T("Before continuing from %s", d.Name), true, func(_ savedDraft, _ bool, err error) {
		if err != nil {
			finish(err)
			return
		}
		before := ""
		if h, err := readHistory(w.extrasHome()); err == nil {
			before = h.Head
		}
		e := w.textEditor
		mark := e.UndoSteps()
		e.Replace(0, utf8.RuneCountInString(e.Text()), text)
		step := &headStep{store: w.storeKey(), before: before, after: d.ID, pending: true}
		if e.UndoSteps() > mark {
			e.TagLastStep(step) // Undo takes the head back with the text
		}
		w.writeHistory(func(h *history) error {
			if _, ok := h.byID(d.ID); !ok {
				return fmt.Errorf(T("the drafts store has no %s"), d.ID)
			}
			h.Head = d.ID
			return nil
		}, func(err error) {
			step.pending = false
			finish(err)
		})
	})
}

// headStep tags Continue from Here's undo step: Undo puts the history's
// head back where it was, Redo on the version continued from, so the
// next version is based on what the text is.
type headStep struct {
	store         string // the store it was made in (storeKey)
	before, after string // the head before and after
	pending       bool   // the head is being written
}

// headStepTaken follows a Continue from Here step being undone (redo
// false) or redone: the head with the text. false keeps the step (its
// write is still under way).
func (w *MainWindow) headStepTaken(st *headStep, redo bool) bool {
	if st.pending {
		w.setStatus(T("The versions are still being written: try again in a moment"))
		return false
	}
	if st.store != w.storeKey() {
		return true
	}
	head := st.before
	if redo {
		head = st.after
	}
	st.pending = true
	w.writeHistory(func(h *history) error {
		if _, ok := h.byID(head); !ok && head != "" {
			return nil // gone since: the head stays
		}
		h.Head = head
		return nil
	}, func(err error) {
		st.pending = false
		if err != nil {
			showErrorDialog(fmt.Errorf(T("could not change the version: %v"), err), w.fyneWindow)
		}
		w.versionsChanged()
	})
	return true
}

// chooseContinue is Versions > Continue from Here… from a menu: which
// version, then the same.
func (w *MainWindow) chooseContinue() {
	w.chooseVersion(T("Continue from Here"), T("Continue"), w.askContinueFrom)
}

// chooseVersion asks for one of the versions, newest first.
func (w *MainWindow) chooseVersion(title, verb string, then func(savedDraft)) {
	w.afterBundleWrites(func() {
		h, err := readHistory(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		ds := slices.Clone(h.ordered())
		slices.Reverse(ds)
		if len(ds) == 0 {
			w.setStatus(T("No versions yet: Save Version… keeps one"))
			return
		}
		labels := make([]string, len(ds))
		for i, d := range ds {
			labels[i] = draftLabel(d)
		}
		pick := newFilterSelect(labels, func(i int) string { return versionHaystack(ds[i]) }, nil)
		pick.SetSelectedIndex(0)
		dialog.ShowForm(title, verb, T("Cancel"), []*widget.FormItem{widget.NewFormItem(T("Version"), pick)}, func(ok bool) {
			if ok && pick.SelectedIndex() >= 0 {
				then(ds[pick.SelectedIndex()])
			}
		}, w.fyneWindow)
	})
}

// Writing the relations.

// writeHistory changes the store's history.toml as edit says, checked
// first (an error leaves it as it was); done (may be nil) gets the
// error, on the UI goroutine.
func (w *MainWindow) writeHistory(edit func(h *history) error, done func(error)) {
	w.writeHistoryFiles(func(r extrasReader) ([]bundleFile, error) { return writeHistoryWith(r, edit) }, done)
}

// writeHistoryFiles writes the files made from the store as it is: in a
// bundle in the background, else where the plain script's extras are.
func (w *MainWindow) writeHistoryFiles(filesOf func(r extrasReader) ([]bundleFile, error), done func(error)) {
	finish := func(err error) {
		if done != nil {
			done(err)
		}
	}
	if w.bundle != nil {
		w.queueBundle(bundleJob{
			run: func(b *textBundle) (*textBundle, error) {
				if b == nil {
					return nil, errors.New(T("the script's bundle is gone"))
				}
				files, err := filesOf(b)
				if err != nil {
					return b, err
				}
				return saveBundleFiles(b, files, false)
			},
			done: finish,
		})
		return
	}
	home, err := w.ensureExtrasHome()
	if err != nil {
		finish(err)
		return
	}
	files, err := filesOf(home.dir)
	if err == nil {
		err = home.dir.write(files)
	}
	finish(err)
}

// versionDetails is a version's Details…: its name, colour, who, when,
// what it is based on, its line and whether that line is official. Its
// text is never changed.
func (w *MainWindow) versionDetails(h *history, d savedDraft) {
	if h == nil {
		return
	}
	name := widget.NewEntry()
	name.SetText(d.Name)
	colour := widget.NewEntry()
	colour.SetText(d.Colour)
	from := widget.NewEntry()
	if d.From != meOrigin {
		from.SetText(d.From)
	}
	from.SetPlaceHolder(T("me"))
	to := widget.NewEntry()
	to.SetText(d.To)
	date := widget.NewEntry()
	date.SetText(cmp.Or(d.Issued, d.Date.Local().Format("2006-01-02")))
	none := T("(nothing)")
	var others []savedDraft
	labels := []string{none}
	for _, o := range h.orderedOf(d.Document) {
		if o.ID != d.ID {
			others = append(others, o)
			labels = append(labels, draftLabel(o))
		}
	}
	basedOn := widget.NewSelect(labels, nil)
	basedOn.SetSelectedIndex(0)
	if len(d.Parents) > 0 {
		if i := slices.IndexFunc(others, func(o savedDraft) bool { return o.ID == d.Parents[0] }); i >= 0 {
			basedOn.SetSelectedIndex(i + 1)
		}
	}
	var lineIDs []string
	for _, l := range h.Lines {
		lineIDs = append(lineIDs, l.ID)
	}
	line := widget.NewSelectEntry(lineIDs)
	line.SetText(cmp.Or(d.Line, mainLine))
	official, _ := h.officialLine()
	officialCheck := widget.NewCheck(T("Its line is the official line (its sent-out versions are the revision sets)"), nil)
	officialCheck.SetChecked(official != "" && official == d.Line)
	items := []*widget.FormItem{
		widget.NewFormItem(T("Name"), name),
	}
	if sentOut(d) || d.Received || d.Colour != "" {
		items = append(items, widget.NewFormItem(T("Colour"), colour))
	}
	items = append(items,
		widget.NewFormItem(T("From"), from),
		widget.NewFormItem(T("To"), to),
		widget.NewFormItem(T("Date"), date),
		widget.NewFormItem(T("Based on"), basedOn))
	if len(d.Parents) > 1 {
		var more []string
		for _, p := range d.Parents[1:] {
			if o, ok := h.byID(p); ok {
				more = append(more, o.Name)
			}
		}
		items = append(items, widget.NewFormItem("", hint(T("and on %s (a merge): kept", strings.Join(more, ", ")))))
	}
	items = append(items, widget.NewFormItem(T("Line"), line))
	if !w.markdown && d.Document == "" { // a document's versions are never revision sets
		items = append(items, widget.NewFormItem("", officialCheck))
	}
	items = append(items, widget.NewFormItem("", hint(T("A version's text is never changed: these say only what it is and what it is compared with."))))
	fd := dialog.NewForm(T("Version “%s”", d.Name), T("Save"), T("Cancel"), items, func(ok bool) {
		if !ok {
			return
		}
		day, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(date.Text), time.Local)
		if err != nil {
			showErrorDialog(errors.New(T("the date is written as 2026-11-20")), w.fyneWindow)
			return
		}
		lineID := strings.TrimSpace(line.Text)
		if lineID == "" {
			lineID = mainLine
		}
		var parent string
		if i := basedOn.SelectedIndex(); i > 0 {
			parent = others[i-1].ID
		}
		w.writeHistory(func(h *history) error {
			i := slices.IndexFunc(h.Versions, func(v savedDraft) bool { return v.ID == d.ID })
			if i < 0 {
				return fmt.Errorf(T("the drafts store has no %s"), d.ID)
			}
			v := &h.Versions[i]
			v.Name = cmp.Or(strings.TrimSpace(name.Text), v.Name)
			v.Colour = strings.TrimSpace(colour.Text)
			v.From = cmp.Or(strings.TrimSpace(from.Text), meOrigin)
			v.To = strings.TrimSpace(to.Text)
			if v.Issued != "" || sentOut(*v) {
				v.Issued = day.Format("2006-01-02")
			} else if day.Format("2006-01-02") != v.Date.Local().Format("2006-01-02") {
				local := v.Date.Local()
				v.Date = time.Date(day.Year(), day.Month(), day.Day(), local.Hour(), local.Minute(), local.Second(), 0, time.Local).UTC()
			}
			ps := slices.Clone(v.Parents)
			switch {
			case parent == "" && len(ps) > 0:
				ps = ps[1:]
			case parent != "" && len(ps) > 0:
				ps[0] = parent
			case parent != "":
				ps = []string{parent}
			}
			v.Parents = slices.Compact(ps)
			v.Line = lineID
			h.ensureLine(lineID)
			if !w.markdown && d.Document == "" {
				switch {
				case officialCheck.Checked:
					h.Official = lineID
				case h.Official == lineID || h.Official == "" && official == d.Line:
					h.Official = ""
				}
			}
			return nil
		}, func(err error) {
			if err != nil {
				showErrorDialog(fmt.Errorf(T("could not change the version: %v"), err), w.fyneWindow)
			}
			w.versionsChanged()
		})
	}, w.fyneWindow)
	fd.Resize(fitDialog(w.fyneWindow, 560, 520))
	fd.Show()
}

// editHistoryFile is Versions > Edit Relations File…: history.toml as
// text, checked before it is saved (a mistake is said, nothing written).
func (w *MainWindow) editHistoryFile() {
	w.afterBundleWrites(func() {
		home := w.extrasHome()
		data, err := home.readExtra(historyName)
		if err != nil { // none yet: as it would be written
			h, herr := readHistory(home)
			if herr != nil {
				showErrorDialog(herr, w.fyneWindow)
				return
			}
			if len(h.Versions) == 0 {
				w.setStatus(T("No versions yet: Save Version… keeps one"))
				return
			}
			data = h.encode()
		}
		entry := widget.NewMultiLineEntry()
		entry.TextStyle.Monospace = true
		entry.SetText(string(data))
		problem := wrappedLabel("")
		problem.Importance = widget.DangerImportance
		problem.Hide()
		about := hint(T("What each version is and what it is based on. The snapshots are never changed: editing this changes only what is compared with what."))
		var d dialog.Dialog
		save := widget.NewButtonWithIcon(T("Save"), theme.DocumentSaveIcon(), nil)
		save.Importance = widget.HighImportance
		cancel := widget.NewButtonWithIcon(T("Cancel"), theme.CancelIcon(), func() { d.Hide() })
		save.OnTapped = func() {
			text := []byte(entry.Text)
			h, err := parseHistory(text)
			if err == nil {
				err = h.check(text, home)
			}
			if err != nil {
				problem.SetText(err.Error())
				problem.Show()
				return
			}
			w.writeHistoryFiles(func(r extrasReader) ([]bundleFile, error) {
				h, err := parseHistory(text)
				if err == nil {
					err = h.check(text, r)
				}
				if err != nil {
					return nil, err
				}
				proj, err := h.projection() // drafts.json follows, for an older Accolade
				if err != nil {
					return nil, err
				}
				return []bundleFile{{historyName, text}, proj}, nil
			}, func(err error) {
				if err != nil {
					problem.SetText(err.Error())
					problem.Show()
					return
				}
				d.Hide()
				w.versionsChanged()
				w.setStatus(T("history.toml saved"))
			})
		}
		content := border(container.NewVBox(about, problem), hbox(layout.NewSpacer(), cancel, save), nil, nil, entry)
		d = dialog.NewCustomWithoutButtons(T("Edit Relations File"), content, w.fyneWindow)
		d.Resize(fitDialog(w.fyneWindow, 760, 620))
		d.Show()
		w.fyneWindow.Canvas().Focus(entry)
	})
}

// followDocs shows the choice of document while there are documents
// beside the script, the one shown chosen (the script's again if it is
// gone).
func (vv *versionsView) followDocs() {
	w := vv.w
	vv.docIDs = []string{""}
	labels := []string{w.mainDocLabel()}
	if vv.h != nil {
		for _, id := range vv.h.documentIDs() {
			vv.docIDs = append(vv.docIDs, id)
			labels = append(labels, vv.h.docName(id))
		}
	}
	if !slices.Contains(vv.docIDs, vv.doc) {
		vv.doc = ""
	}
	vv.docPick.SetOptions(labels)
	vv.docPick.SetSelectedIndex(slices.Index(vv.docIDs, vv.doc))
	setVisible(vv.docRow, len(vv.docIDs) > 1)
}
