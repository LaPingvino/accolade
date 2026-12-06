// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor"
)

// Documents beside the script (docs/help/versions.md, history_documents.go):
// a synopsis, a treatment, a source read from a PDF, kept with the
// script as versions of their own in its history. They come in through
// Import as Version… (its "What it is" choice, or Versions > Add a
// Document…, which starts there), always read as prose (Markdown), a
// PDF's scanned pages in the language asked for; a file that can only
// be a document (Word, ODT, Markdown, HTML) or a PDF that reads as prose
// is taken as one by itself, and the dialog says so. The Versions view
// shows each document's versions by its Document choice: opened, its
// text can be edited and saved as its next version; compared, two of
// its versions; a newer file imported as its next version.

// importAnyExtensions are the files Import as Version offers: the
// script's own, and a screenplay's documents (Word, ODT, Markdown…).
func importAnyExtensions(markdown bool) []string {
	out := slices.Clone(importVersionExtensions(markdown))
	for _, e := range importVersionExtensions(true) {
		if !slices.Contains(out, e) {
			out = append(out, e)
		}
	}
	return out
}

// documentOnly tells whether a screenplay's Import as Version can only
// read the file at p as a document: Word, ODT, Markdown, HTML.
func documentOnly(p string) bool {
	ext := strings.ToLower(filepath.Ext(p))
	return ext != ".pdf" && slices.Contains(importVersionExtensions(true), ext) && !slices.Contains(importVersionExtensions(false), ext)
}

// documentIn is the document the plan's files are versions of in h ("":
// the script's), declared there if it is new; line becomes mine for a
// document of my own.
func (p receivedPlan) documentIn(h *history, line *string) string {
	if strings.TrimSpace(p.docName) == "" {
		return ""
	}
	id, _ := h.documentNamed(p.docName)
	h.ensureDocument(id, strings.TrimSpace(p.docName), p.docLang)
	if p.from == meOrigin {
		*line = mainLine
	}
	return id
}

// docImport is Import as Version's choice of what the files are: the
// script's versions, or a document's beside it, by its name.
type docImport struct {
	iv      *versionImport
	on      bool // a document's
	chosen  bool // chosen by hand: never changed by what the files are
	setting bool
	lang    string // the language its PDF's scans were read in
	note    string // why it is a document, when it was taken as one
	as      *widget.RadioGroup
	names   *widget.SelectEntry
	nameRow fyne.CanvasObject
	row     *fyne.Container
	intro   *bidiLabel
	reading map[string]bool // paths being read
	based   string          // the document Based on was filled for
}

func newDocImport(iv *versionImport) *docImport {
	w := iv.w
	di := &docImport{iv: iv, reading: map[string]bool{}}
	mine := T("A version of the script")
	if w.markdown {
		mine = T("A version of this document")
	}
	beside := T("A document beside it: a synopsis, a treatment, a source…")
	di.as = widget.NewRadioGroup([]string{mine, beside}, func(s string) {
		if di.setting || s == "" {
			return
		}
		di.chosen, di.note = true, ""
		di.set(s == beside)
	})
	di.as.Required = true
	di.names = widget.NewSelectEntry(nil)
	di.names.SetPlaceHolder(T("Synopsis"))
	di.names.OnChanged = func(string) { iv.refresh() }
	di.nameRow = labelled(T("Document"), di.names)
	di.intro = wrappedLabel("")
	di.row = container.NewVBox(di.as, di.nameRow)
	di.follow()
	return di
}

// name is the document's name, as typed or chosen (Synopsis if none).
func (di *docImport) name() string {
	return cmp.Or(strings.TrimSpace(di.names.Text), T("Synopsis"))
}

// follow shows the choice as it is: the radio, the name, the intro.
func (di *docImport) follow() {
	iv, w := di.iv, di.iv.w
	di.setting = true
	di.as.SetSelected(di.as.Options[map[bool]int{false: 0, true: 1}[di.on]])
	di.setting = false
	setVisible(di.nameRow, di.on)
	switch {
	case di.on:
		di.intro.SetText(T("Kept beside it as a document of its own, read as prose (Markdown), never as a screenplay. A new name starts a document; a name already there gets a new version, based on its newest. Open, compare and update it later in the Versions view."))
		var opts []string
		for _, id := range iv.h.documentIDs() {
			opts = append(opts, iv.h.docName(id))
		}
		for _, n := range documentNames {
			if !slices.ContainsFunc(opts, func(o string) bool { return strings.EqualFold(o, T(n)) }) {
				opts = append(opts, T(n))
			}
		}
		di.names.SetOptions(opts)
		iv.from.SetPlaceHolder(T("me, or who wrote it"))
	case w.markdown:
		di.intro.SetText(T("A version from someone else, kept as it is: compared with yours, never written into your document."))
		iv.from.SetPlaceHolder(T("a producer, an editor, the production office…"))
	default:
		di.intro.SetText(T("A version from someone else, kept as it is: compared with yours, never written into your script. Several revised PDFs (White, Blue, Pink…) rebuild their history, each based on the one before."))
		iv.from.SetPlaceHolder(T("a producer, an editor, the production office…"))
	}
}

// set makes the files a document's (on) or the script's versions, and
// reads those read so far again, as that.
func (di *docImport) set(on bool) {
	iv := di.iv
	if di.on == on {
		di.follow()
		return
	}
	di.on = on
	iv.rr.markdown = on || iv.w.markdown
	if on && iv.w.settings != nil && iv.from.Text == iv.w.settings.GetString(receivedFromPref) {
		iv.from.SetText("") // a document of my own, unless said
	}
	iv.guessed, di.based = true, "\x00"
	if !on {
		iv.scriptBases()
	}
	di.follow()
	paths := make([]string, 0, len(iv.files)+len(di.reading))
	for _, f := range iv.files {
		paths = append(paths, f.path)
	}
	for p := range di.reading {
		if !slices.Contains(paths, p) {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	iv.files, iv.gen = nil, iv.gen+1
	iv.busy -= len(di.reading) // their reading is dropped
	clear(di.reading)
	if len(paths) > 0 {
		iv.add(paths)
	} else {
		iv.refresh()
	}
}

// preset starts the dialog as a document's, named name ("" as typed).
func (di *docImport) preset(name string) {
	di.chosen = true
	if name != "" {
		di.names.SetText(name)
	}
	di.set(true)
}

// readAs is the list's first line: what the files are read as.
func (di *docImport) readAs() string {
	switch {
	case di.on:
		return T("Read as a document (prose, Markdown):") + "\n"
	case !di.iv.w.markdown:
		return T("Read as a screenplay:") + "\n"
	}
	return ""
}

// followFiles takes a screenplay's files as a document's when one of
// paths can only be one (Word, ODT, Markdown), unless chosen by hand.
func (iv *versionImport) followFiles(paths []string) {
	di := iv.doc
	if di == nil || di.on || di.chosen || iv.w.markdown {
		return
	}
	for _, p := range paths {
		if documentOnly(p) {
			di.note = T("%s can only be a document: it is kept beside the script, read as prose (choose above to change it).", filepath.Base(p))
			di.set(true)
			return
		}
	}
}

// extensions are the files Add a File… and Add a Folder… offer: a
// document's, or any the script's import reads.
func (iv *versionImport) extensions() []string {
	if iv.doc != nil && iv.doc.on {
		return importVersionExtensions(true)
	}
	return importAnyExtensions(iv.w.markdown)
}

// addPDF reads a PDF: a document's asking first what language its scans
// are in; a screenplay's that reads as prose taken as a document's (unless
// chosen by hand).
func (iv *versionImport) addPDF(p string) {
	di := iv.doc
	if iv.rr.markdown {
		guess := cmp.Or(languageOf(p), di.lang)
		if id, ok := iv.h.documentNamed(di.name()); ok && di.on {
			guess = cmp.Or(languageOf(p), di.lang, iv.h.docLanguage(id))
		}
		iv.w.readPDFAsking(p, guess, func(lang string, ocrText bool) {
			di.lang = lang
			rr := iv.rr
			rr.ocrLang, rr.ocrText = lang, ocrText
			iv.readSlow(p, rr)
		}, func() { iv.readSlow(p, iv.rr) })
		return
	}
	if di.chosen {
		iv.readSlow(p, iv.rr)
		return
	}
	iv.busy++
	di.reading[p] = true
	gen := iv.gen
	inBackground(func() string { return fileKindOf(p) }, func(kind string) {
		if gen != iv.gen {
			return // read again as something else (set)
		}
		iv.busy--
		delete(di.reading, p)
		if kind == kindNovel && !di.on && !di.chosen {
			di.note = T("%s reads as prose, not as a screenplay: it is kept as a document beside the script (choose above to change it).", filepath.Base(p))
			di.reading[p] = true // read again with the others, as a document
			iv.busy++
			di.set(true)
			return
		}
		iv.readSlow(p, iv.rr)
	})
}

// followBases fills Based on with the named document's versions, its
// newest chosen (an update); none for a new document.
func (di *docImport) followBases() {
	iv := di.iv
	id, ok := iv.h.documentNamed(di.name())
	if !ok {
		id = ""
	}
	if di.based == id+"\x01"+di.name() {
		return
	}
	di.based = id + "\x01" + di.name()
	iv.bases = nil
	labels := []string{T("(nothing)")}
	if ok {
		ds := slices.Clone(iv.h.orderedOf(id))
		slices.Reverse(ds)
		for _, d := range ds {
			iv.bases = append(iv.bases, d)
			labels = append(labels, draftLabel(d))
		}
	}
	iv.setting = true
	iv.basedOn.SetOptions(labels)
	iv.basedOn.SetSelectedIndex(min(1, len(labels)-1))
	iv.setting = false
}

// done follows a document's import: the Versions view on it, and what
// was kept.
func (di *docImport) done(got []savedDraft) {
	w := di.iv.w
	doc := got[0].Document
	w.showVersionsOf(doc)
	name := doc
	if h, err := w.historyNow(); err == nil {
		name = h.docName(doc)
	}
	w.setStatus(T("“%s”: %s, a document of its own beside it (the Versions view shows it: open, compare, update)", name, TN(len(got), "%d version imported", "%d versions imported")))
}

// readSlow's bookkeeping of the paths being read, so that a change of
// what they are reads them again.
func (di *docImport) start(p string) {
	if di != nil {
		di.reading[p] = true
	}
}

func (di *docImport) end(p string) {
	if di != nil {
		delete(di.reading, p)
	}
}

// addDocument is Versions > Add a Document…: a file chosen, then Import
// as Version's dialog, as a document beside the script.
func (w *MainWindow) addDocument() {
	if w.textEditor == nil {
		return
	}
	w.chooseFile(importVersionExtensions(true), func(p string) {
		w.importVersionsWith([]string{p}, func(iv *versionImport) { iv.doc.preset("") })
	})
}

// importDocumentVersion is the Versions view's Import a New Version… for
// the document doc: a file, as its next version.
func (w *MainWindow) importDocumentVersion(name string) {
	w.chooseFile(importVersionExtensions(true), func(p string) {
		w.importVersionsWith([]string{p}, func(iv *versionImport) { iv.doc.preset(name) })
	})
}

// showVersionsOf is the Versions view on the document doc ("" the
// script's).
func (w *MainWindow) showVersionsOf(doc string) {
	w.afterBundleWrites(func() {
		if w.versions == nil {
			w.versions = newVersionsView(w)
		}
		w.versions.doc = doc
		w.versions.refresh()
		w.openMiddle("versions")
	})
}

// mainDocLabel is how the Versions view and Compare name the window's
// own text among the documents.
func (w *MainWindow) mainDocLabel() string {
	if w.markdown {
		return T("This document")
	}
	return T("Script")
}

// Opening a document's version: its text to edit, saved as its next.

// openDocumentText opens version d of a document beside the script in
// the version tab: its text editable, Save as New Version keeping the
// edits as the document's next version, based on d.
func (w *MainWindow) openDocumentText(h *history, d savedDraft) {
	data, err := w.extrasHome().readExtra(d.Text)
	if err != nil {
		showErrorDialog(fmt.Errorf(T("could not read the version %s: %v"), d.Name, err), w.fyneWindow)
		return
	}
	text, _ := decodeScript(data)
	docName := h.docName(d.Document)
	ed := editor.New(text)
	ed.Markdown, ed.Syntax = true, true
	ed.PageColumns = markdownColumns
	ed.AccessibleName = docName
	family, size := "", 0
	if w.settings != nil {
		family, size = w.settings.GetString("font-family"), w.settings.GetInt("font-size")
	}
	view := container.NewThemeOverride(editor.NewPageScroll(ed, 0), newEditorTheme(family, size))
	head := bidiText(docName + " · " + d.Name)
	head.TextStyle.Bold = true
	about := hint(T("A document beside it, read as prose: a version is never changed; Save as New Version keeps your edits as its next one."))
	save := widget.NewButtonWithIcon(T("Save as New Version"), theme.DocumentSaveIcon(), nil)
	save.Importance = widget.HighImportance
	save.Disable()
	ed.OnChanged = func(now string) {
		if now != text {
			save.Enable()
		} else {
			save.Disable()
		}
	}
	save.OnTapped = func() {
		save.Disable()
		w.saveDocumentVersion(d, ed.Text(), func(nd savedDraft, err error) {
			if err != nil {
				save.Enable()
				showErrorDialog(fmt.Errorf(T("could not save the version: %v"), err), w.fyneWindow)
				return
			}
			w.setStatus(T("“%s” saved as a new version of %s", nd.Name, docName))
			if hh, err := w.historyNow(); err == nil {
				w.openDocumentText(hh, nd) // the new one, to go on from
			}
		})
	}
	compare := widget.NewButtonWithIcon(T("Compare…"), res(compareIcon)(), func() { w.compareDocument(d.Document, d.ID, "") })
	closeButton := widget.NewButtonWithIcon(T("Close"), theme.CancelIcon(), func() {
		if ed.Text() == text {
			w.closeMiddle("version")
			return
		}
		showConfirmDialog(T("Close Without Saving?"), T("Your edits are not kept as a new version yet."), func(ok bool) {
			if ok {
				w.closeMiddle("version")
			}
		}, w.fyneWindow)
	})
	bar := hbox(head, layout.NewSpacer(), save, compare, closeButton)
	w.versionText = &versionTextView{d: d, box: border(container.NewVBox(bar, about), nil, nil, nil, view), ed: ed}
	if w.mid.has("version") {
		w.showMiddle("version")
		w.relayout()
	} else {
		w.openMiddle("version")
	}
}

// saveDocumentVersion keeps text as the next version of base's document,
// based on base; done gets it.
func (w *MainWindow) saveDocumentVersion(base savedDraft, text string, done func(savedDraft, error)) {
	var got savedDraft
	w.writeHistoryFiles(func(r extrasReader) ([]bundleFile, error) {
		h, err := readHistory(r)
		if err != nil {
			return nil, err
		}
		if _, ok := h.byID(base.ID); !ok {
			return nil, fmt.Errorf(T("the drafts store has no %s"), base.ID)
		}
		like := savedDraft{Name: h.docName(base.Document) + " " + time.Now().Format("2006-01-02"), Kind: kindDraft,
			Document: base.Document, Parents: []string{base.ID}}
		d, files := h.stored(r, like, []byte(text), docSnapshotExt, nil, time.Now())
		got = h.addToDocument(d)
		idx, err := h.files()
		if err != nil {
			return nil, err
		}
		return append(files, idx...), nil
	}, func(err error) {
		w.versionsChanged()
		if done != nil {
			done(got, err)
		}
	})
}

// compareDocument compares two versions of the document doc in the
// Compare tab: fromID with toID ("" its newest, or the one before when
// fromID is the newest).
func (w *MainWindow) compareDocument(doc, fromID, toID string) {
	w.afterBundleWrites(func() {
		h, err := readHistory(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		ds := slices.Clone(h.orderedOf(doc))
		if len(ds) == 0 {
			showErrorDialog(errors.New(T("No versions yet: Save Version… keeps one")), w.fyneWindow)
			return
		}
		slices.Reverse(ds) // newest first
		if fromID == "" {
			fromID = ds[min(1, len(ds)-1)].ID
		}
		if toID == "" {
			toID = ds[0].ID
			if toID == fromID && len(ds) > 1 {
				fromID, toID = ds[1].ID, ds[0].ID
			}
		}
		showCompareWithDoc(w, ds, fromID, toID, doc)
	})
}

// newWhat is Compare's choice of what is compared: the script, its
// source (source: there is one), each document beside it.
func (cv *compareView) newWhat(source bool) *widget.Select {
	w := cv.w
	labels := []string{w.mainDocLabel()}
	cv.whatDocs = []string{""}
	if source {
		labels, cv.whatDocs = append(labels, T("Source")), append(cv.whatDocs, "")
	}
	if h, err := w.historyNow(); err == nil {
		for _, id := range h.documentIDs() {
			l := h.docName(id)
			if slices.Contains(labels, l) {
				l += " · " + T("Document")
			}
			labels, cv.whatDocs = append(labels, l), append(cv.whatDocs, id)
		}
	}
	sel := widget.NewSelect(labels, nil)
	sel.SetSelectedIndex(max(0, slices.Index(cv.whatDocs, cv.doc)))
	sel.OnChanged = func(string) { cv.whatChanged() }
	return sel
}

// whatChanged follows Compare's choice: the script's or its source's
// compared here; a document's (or back to the script) in a compare of
// its own.
func (cv *compareView) whatChanged() {
	i := cv.what.SelectedIndex()
	if i < 0 {
		return
	}
	w, doc := cv.w, cv.whatDocs[i]
	switch {
	case doc == cv.doc:
		cv.show()
	case doc != "":
		w.compareDocument(doc, "", "")
	default: // back to the script, or its source
		ds, err := readDrafts(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		from := nowID
		if n := len(ds); n > 0 {
			from = ds[n-1].ID
		}
		if back := showCompare(w, ds, from, nowID); back != nil && i < len(back.what.Options) {
			back.what.SetSelectedIndex(i)
		}
	}
}

// scriptBases fills Based on with the script's versions, newest first:
// what a version of the script is based on.
func (iv *versionImport) scriptBases() {
	iv.bases = nil
	labels := []string{T("(nothing)")}
	ds := slices.Clone(iv.h.ordered())
	slices.Reverse(ds)
	for _, d := range ds {
		iv.bases = append(iv.bases, d)
		labels = append(labels, draftLabel(d))
	}
	iv.setting = true
	iv.basedOn.SetOptions(labels)
	iv.basedOn.SetSelectedIndex(0)
	iv.setting = false
}
