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

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/mddoc"
)

// Export for a Markdown document (docs/ADAPTATION.md, step 2): a web
// page, Word, OpenDocument, a PDF and the Markdown as written, made by
// Accolade itself (InQuire's prose, goldmark), EPUB, RTF, FictionBook and
// LaTeX by InQuire's format registry, in the browser too; a PDF
// of what Accolade's cannot print yet (CJK: letters its fonts have not
// got) through a browser (headless Chromium on the computer, else the
// print dialog's Save as PDF); with pandoc on the computer, what only pandoc writes too. A
// screenplay's Export is the other dialog (export_dialog.go), unchanged.

// mdExportFormat is a format a Markdown document is exported to.
type mdExportFormat struct {
	id, label, ext string
	pandoc         string // pandoc's -t for it, "" if Accolade writes it
}

var builtinMarkdownExports = []mdExportFormat{
	{id: "html", label: TL("Web page (HTML)"), ext: "html"},
	{id: "docx", label: TL("Word (DOCX)"), ext: "docx"},
	{id: "odt", label: TL("OpenDocument (ODT)"), ext: "odt"},
	{id: "pdf", label: "PDF", ext: "pdf"},
	{id: "md", label: TL("Markdown (as written)"), ext: "md"},
	{id: "txt", label: TL("Plain text"), ext: "txt"},
	// InQuire's format registry (Lexington's mddoc), no pandoc
	{id: "epub", label: TL("E-book (EPUB)"), ext: "epub"},
	{id: "rtf", label: TL("Rich Text (RTF)"), ext: "rtf"},
	{id: "fb2", label: TL("FictionBook (FB2)"), ext: "fb2"},
	{id: "latex", label: TL("LaTeX"), ext: "tex"},
}

// pandocMarkdownExports are what only pandoc writes.
var pandocMarkdownExports = []mdExportFormat{
	{id: "pandoc-org", label: TL("Org mode (pandoc)"), ext: "org", pandoc: "org"},
	{id: "pandoc-rst", label: TL("reStructuredText (pandoc)"), ext: "rst", pandoc: "rst"},
	{id: "pandoc-asciidoc", label: TL("AsciiDoc (pandoc)"), ext: "adoc", pandoc: "asciidoc"},
}

// pandocExportsNow are the formats once exported with pandoc that
// Accolade writes itself now, by their old ids (a setting may name one).
var pandocExportsNow = map[string]string{
	"pandoc-epub": "epub", "pandoc-rtf": "rtf", "pandoc-latex": "latex", "pandoc-docx": "docx", "pandoc-odt": "odt",
}

// markdownExports are the formats offered: Accolade's own, and pandoc's
// when pandoc is there.
func markdownExports() []mdExportFormat {
	list := append([]mdExportFormat(nil), builtinMarkdownExports...)
	if hasPandoc() {
		list = append(list, pandocMarkdownExports...)
	}
	return list
}

func markdownExportByLabel(label string) mdExportFormat {
	if id, ok := pandocExportsNow[label]; ok {
		label = id
	}
	list := markdownExports()
	for _, f := range list {
		if f.label == label || f.id == label {
			return f
		}
	}
	return list[0]
}

// pdfByPrinting: a PDF is made in the print dialog (no Chromium on the
// computer, or the browser version), not written by the export.
func pdfByPrinting() bool { return inBrowser || localBrowser() == "" }

// markdownTitle is a document's title: its first heading, else name.
func markdownTitle(text, name string) string { return mddoc.Title(markdownBody(text), name) }

// exportMarkdown writes the Markdown document text as format id to out;
// the front matter and the notes are left out (as in the preview), except
// in the Markdown as written.
func exportMarkdown(text, title, out, id string) error {
	return exportMarkdownWith(text, title, out, id, mdPageSetup{}, nil)
}

// exportMarkdownWith is exportMarkdown with the page setup p (the web
// page, Word, ODT and the PDF use it), titlePage its title page's lines.
func exportMarkdownWith(text, title, out, id string, p mdPageSetup, titlePage []string) error {
	f := markdownExportByLabel(id)
	if f.id != id {
		return fmt.Errorf(T("unknown export format %q"), id)
	}
	body := markdownBody(text)
	switch id {
	case "pdf":
		// Accolade's own (md_pdf.go); a browser's for what it cannot print
		missing := markdownPDFMissing(text, p.Lib)
		if missing == "" {
			break
		}
		browser := localBrowser()
		if browser == "" {
			return errors.New(T("the PDF cannot print the document as written (%s), and no Chromium browser (Chrome, Chromium, Edge, Brave) is installed to make it: use Print and Save as PDF", missing))
		}
		return withPage(text, title, p, titlePage, func(page string) error {
			return writeViaTemp(out, func(tmp string) error { return browserPDF(browser, page, tmp) })
		})
	}
	if slices.Contains(mddoc.Formats, id) { // Lexington's mddoc
		data, err := p.Write(id, text, title, titlePage, proseFonts())
		if err != nil {
			return err
		}
		return writeFileAtomic(out, data)
	}
	// pandoc's: from the Markdown as GitHub writes it, with footnotes
	dir, err := os.MkdirTemp("", "accolade-pandoc-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	src := filepath.Join(dir, "document.md")
	if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
		return err
	}
	if err := mddoc.PandocFiles(dir, p.Cite); err != nil { // the library it cites from (citations.go)
		return err
	}
	return writeViaTemp(out, func(tmp string) error {
		return runPandoc(mddoc.PandocArgs(f.pandoc, title, src, tmp, dir, p.Cite)...)
	})
}

// withPage writes the document as a web page to a temporary file for do.
func withPage(text, title string, p mdPageSetup, titlePage []string, do func(page string) error) error {
	dir, err := os.MkdirTemp("", "accolade-page-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	page, err := markdownHTMLWith(text, title, p, titlePage)
	if err != nil {
		return err
	}
	page = inlinePictures(page, p.Pics) // (from a temporary folder)
	path := filepath.Join(dir, "document.html")
	if err := os.WriteFile(path, page, 0o644); err != nil {
		return err
	}
	return do(path)
}

// markdownExportDialog is File > Export for a Markdown document.
type markdownExportDialog struct {
	w        *MainWindow
	dialog   *dialog.CustomDialog
	format   *widget.Select
	dir      *widget.Entry
	name     *widget.Entry
	dirRow   fyne.CanvasObject
	note     *bidiLabel
	status   *widget.Label
	export   *widget.Button
	settings *Settings
	pageLine *pageSetupLine // the document's page setup
}

func newMarkdownExportDialog(w *MainWindow) *markdownExportDialog {
	w.countsNow()
	ed := &markdownExportDialog{w: w, settings: GetSettings()}
	var labels []string
	for _, f := range markdownExports() {
		labels = append(labels, f.label)
	}
	ed.dir = widget.NewEntry()
	ed.dir.SetText(cmp.Or(ed.settings.GetString("export-directory"), defaultExportDir()))
	ed.name = widget.NewEntry()
	ed.note = wrappedLabel("")
	ed.status = widget.NewLabel("")
	ed.status.Wrapping = fyne.TextWrapWord
	ed.format = widget.NewSelect(trAll(labels), func(string) { ed.formatChanged() })
	browse := widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
		dialog.ShowFolderOpen(func(u fyne.ListableURI, err error) {
			if err == nil && u != nil {
				ed.dir.SetText(u.Path())
			}
		}, w.fyneWindow)
	})
	fyne.SetAccessibleLabel(browse, T("Choose the folder"))
	ed.dirRow = labelledWith(T("Directory:"), ed.dir, browse)
	ed.export = widget.NewButtonWithIcon(T("Export"), theme.DocumentSaveIcon(), ed.run)
	ed.export.Importance = widget.HighImportance
	cancel := widget.NewButtonWithIcon(T("Cancel"), theme.CancelIcon(), func() { ed.dialog.Hide() })
	ed.pageLine = w.newPageSetupLine(func() string { return "" }, nil)
	form := container.NewVBox(
		labelled(T("Format:"), ed.format),
		ed.dirRow,
		labelled(T("Filename:"), ed.name),
		ed.note,
		ed.pageLine.box,
		ed.status,
	)
	if inBrowser { // the file is downloaded
		ed.dirRow.Hide()
	}
	if !inBrowser && !hasPandoc() {
		hint := wrappedLabel(T("With pandoc installed, Org mode, reStructuredText and AsciiDoc are offered too."))
		hint.Importance = widget.LowImportance
		form.Add(hint)
	}
	content := border(nil, container.NewVBox(widget.NewSeparator(), hbox(layout.NewSpacer(), cancel, ed.export)),
		nil, nil, container.NewPadded(form))
	ed.dialog = dialog.NewCustomWithoutButtons(T("Export Document"), content, w.fyneWindow)
	ed.dialog.SetOnEscape(func() { ed.dialog.Hide() })
	ed.dialog.Resize(fitDialog(w.fyneWindow, 560, 440))
	ed.format.SetSelected(T(markdownExportByLabel(ed.settings.GetString("markdown-export-format")).label))
	return ed
}

func defaultExportDir() string {
	if inBrowser {
		return "/files"
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, "Documents")
	}
	return "."
}

func (ed *markdownExportDialog) Show() { ed.dialog.Show() }

// formatChanged names the file for the format and says what it makes.
func (ed *markdownExportDialog) formatChanged() {
	f := markdownExportByLabel(fromUI(ed.format.Selected))
	base := strings.TrimSuffix(ed.w.scriptName(), filepath.Ext(ed.w.scriptName()))
	ed.name.SetText(base + "." + f.ext)
	notes := map[string]string{
		"html":  T("A web page, as the preview shows the document."),
		"docx":  T("Headings, quotes and lists in Word's own styles, footnotes as footnotes: restyle them in Word or LibreOffice."),
		"odt":   T("Headings, quotes and lists in LibreOffice's own styles, footnotes as footnotes."),
		"md":    T("The document as it is, a copy of the .md file."),
		"txt":   T("The text without Markdown's marks: headings, paragraphs and lists, footnotes at the end."),
		"epub":  T("An e-book for any reader: chapters by the headings, pictures and notes in it, titled from the front matter."),
		"rtf":   T("Rich Text for any word processor: headings, emphasis, lists, quotes, tables and footnotes."),
		"fb2":   T("A FictionBook e-book: sections by the headings, notes and pictures in it."),
		"latex": T("A LaTeX article to typeset: headings, emphasis, lists, quotes, tables and footnotes."),
	}
	note := notes[f.id]
	if f.pandoc != "" {
		note = T("Written by pandoc, from the document's Markdown.")
	}
	enable := func(o fyne.Disableable, on bool) {
		if on {
			o.Enable()
		} else {
			o.Disable()
		}
	}
	text := ed.w.textEditor.Text()
	printing := f.id == "pdf" && mdPDFByPrinting(text, ed.w.library())
	if f.id == "pdf" {
		note = T("Written by Accolade: headings, emphasis, lists, quotes, code, tables and footnotes, on the page setup's paper; Live Preview's Pages shows it.")
		if missing := markdownPDFMissing(text, ed.w.library()); missing != "" {
			note = T("Made by Chromium from the web page, without a dialog (Accolade's PDF cannot print %s yet).", missing)
		}
		if printing {
			note = T("Opens the print dialog with the document as a web page: choose Save as PDF there.")
			if !inBrowser {
				note += T(" (Install Chrome, Chromium, Edge or Brave to have Export write the PDF itself.)")
			}
		}
	}
	enable(ed.dir, !printing)
	enable(ed.name, !printing)
	ed.note.SetText(note)
	ed.status.SetText("")
}

// exportMarkdownDoc exports a Markdown document as f to out, with its
// page setup and title page: pandoc's citations through pandoc, else
// Accolade's from the library (read now if page has none yet). Export…
// and a terminal's :export alike.
func exportMarkdownDoc(text, title, out string, f mdExportFormat, page mdPageSetup, titlePage []string, cites citeInputs) error {
	switch {
	case f.pandoc != "":
		c, err := cites.CiteExport(text)
		if err != nil {
			return err
		}
		page.Cite = c
	case page.Lib == nil && f.id != "md": // Accolade's own: cites from the library, read now if the window has not yet
		page.Lib = cites.Library(text)
	}
	return exportMarkdownWith(text, title, out, f.id, page, titlePage)
}

// run exports, asking first before a file is replaced.
func (ed *markdownExportDialog) run() {
	f := markdownExportByLabel(fromUI(ed.format.Selected))
	ed.settings.SetString("markdown-export-format", f.id)
	if f.id == "pdf" && mdPDFByPrinting(ed.w.textEditor.Text(), ed.w.library()) {
		_ = ed.settings.Save()
		ed.dialog.Hide()
		ed.w.printMarkdown()
		return
	}
	dir := strings.TrimSpace(ed.dir.Text)
	if inBrowser {
		dir = "/files"
		_ = os.MkdirAll(dir, 0o755)
	}
	name := strings.TrimSpace(ed.name.Text)
	if dir == "" || name == "" {
		showErrorDialog(errors.New(T("choose a directory and a file name")), ed.w.fyneWindow)
		return
	}
	if _, err := os.Stat(dir); err != nil {
		showErrorDialog(fmt.Errorf(T("the directory %s does not exist"), dir), ed.w.fyneWindow)
		return
	}
	out := filepath.Join(dir, name)
	if ed.w.currentFile != "" && sameFile(out, ed.w.currentFile) {
		showErrorDialog(fmt.Errorf(T("%s is the document itself: choose another name or directory"), name), ed.w.fyneWindow)
		return
	}
	ed.settings.SetString("export-directory", dir)
	_ = ed.settings.Save()
	start := func() {
		text, title := ed.w.textEditor.Text(), markdownTitle(ed.w.textEditor.Text(), ed.w.scriptName())
		page := ed.w.markdownPageSetup()
		titlePage := page.TitlePageOf(text, ed.w.scriptName())
		ed.export.Disable()
		ed.status.SetText(T("Exporting..."))
		cites := ed.w.citeInputsFor(text) // where the library may be: read in the background
		inBackground(func() error { return exportMarkdownDoc(text, title, out, f, page, titlePage, cites) }, func(err error) {
			ed.export.Enable()
			if err != nil {
				ed.status.SetText(T("Export failed"))
				showErrorDialog(fmt.Errorf(T("export failed: %v"), err), ed.w.fyneWindow)
				return
			}
			ed.dialog.Hide()
			if inBrowser {
				offerDownload(out)
			}
			saySaved(ed.w)
			ed.w.setStatus(T("Exported to %s", out))
		})
	}
	if _, err := os.Stat(out); err == nil && !inBrowser {
		showConfirmDialog(T("Replace File"), T("%s exists. Replace it?", name), func(ok bool) {
			if ok {
				start()
			}
		}, ed.w.fyneWindow)
		return
	}
	start()
}
