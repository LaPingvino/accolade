// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/LaPingvino/inquire/pdfread"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"github.com/LaPingvino/lexington/mddoc"
)

// File > Import (docs/ADAPTATION.md, step 2): a story, an article, a book
// into a new Markdown document, to adapt. Word (.docx and 97–2003 .doc),
// OpenDocument, RTF, EPUB, FictionBook and web pages are read by
// Accolade itself (InQuire's format registry, through Lexington's
// mddoc), PDFs by Lexington's pdfin, in the browser too; with pandoc on
// the computer, File > Import with pandoc reads what only pandoc reads
// (LaTeX, Org, reStructuredText ...).

// importExtensions are the files Import reads itself.
var importExtensions = slices.Concat(mddoc.Reads, []string{".pdf", ".txt", ".md", ".markdown"})

// pandocFormats are the files Import with pandoc offers, and pandoc's
// names for them: what Accolade does not read itself (InQuire reads a
// LaTeX file only if it is Beamer slides).
var pandocFormats = map[string]string{
	".tex": "latex", ".latex": "latex", ".org": "org", ".rst": "rst", ".textile": "textile",
	".dbk": "docbook", ".typ": "typst",
}

// pandocExtensions are pandocFormats' extensions, in order.
func pandocExtensions() []string {
	var exts []string
	for e := range pandocFormats {
		exts = append(exts, e)
	}
	slices.Sort(exts)
	return exts
}

// hasPandoc: pandoc is there to import and export with (never in the
// browser).
func hasPandoc() bool { return !inBrowser && pandocPath() != "" }

// toMarkdown reads a document (not a PDF: importProsePDF) as Markdown;
// dropped counts the images and objects left out, from says what it was.
func toMarkdown(path string) (md string, dropped int, from string, err error) {
	return toMarkdownSaving(path, nil)
}

// toMarkdownSaving is toMarkdown keeping the document's pictures: save
// (nil: none saved, the Markdown names files not there) puts each where
// the Markdown links it from. A web page's pictures beside it are
// copied too; one on the web stays a link, never fetched.
func toMarkdownSaving(path string, save func(name string, data []byte) (string, error)) (md string, dropped int, from string, err error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".docx":
		from = T("a Word document")
	case ".doc":
		from = T("a Word 97–2003 document")
	case ".odt":
		from = T("an OpenDocument text")
	case ".rtf":
		from = T("an RTF document")
	case ".epub":
		from = T("an EPUB book")
	case ".fb2":
		from = T("a FictionBook")
	case ".html", ".htm", ".xhtml":
		from = T("a web page")
	case ".txt", ".md", ".markdown":
		data, err := os.ReadFile(path)
		if err != nil {
			return "", 0, "", err
		}
		text, _ := decodeScript(data)
		return text, 0, T("a text file"), nil
	default:
		return "", 0, "", errors.New(T("Accolade does not read %s files itself", filepath.Ext(path)))
	}
	md, dropped, err = mddoc.ReadFile(path, save) // InQuire's formats, through Lexington's mddoc
	if err != nil {
		return "", 0, "", err
	}
	return md, dropped, from, nil
}

// importedPictures saves an imported document's pictures: in a folder
// named after it beside the file it came from (Name.assets/, as Typora
// keeps them), linked by that folder's name — the document, saved in
// that folder, finds them; until then they are read from there. In the
// browser, with no folder, each is kept in the text as a data: URI.
func importedPictures(path string) func(name string, data []byte) (string, error) {
	if inBrowser {
		return func(_ string, data []byte) (string, error) {
			return "data:" + mimeOf(data) + ";base64," + base64.StdEncoding.EncodeToString(data), nil
		}
	}
	return mddoc.PicturesBeside(path, writeFileAtomic)
}

// pandocToMarkdown reads a document with pandoc as Markdown (GitHub's,
// without raw HTML: pandoc's anchors and spans would be clutter).
func pandocToMarkdown(path string) (string, error) {
	format, ok := pandocFormats[strings.ToLower(filepath.Ext(path))]
	if !ok {
		return "", fmt.Errorf(T("pandoc is not asked to read %s files"), filepath.Ext(path))
	}
	dir, err := os.MkdirTemp("", "accolade-pandoc-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "imported.md")
	if err := runPandoc("-f", format, "-t", "gfm-raw_html", "--wrap=none", "-o", out, path); err != nil {
		return "", err
	}
	b, err := os.ReadFile(out)
	return string(b), err
}

// importProsePDF reads a PDF as prose, as Markdown; scanned pages are read
// with OCR in ocrLang, and the scans whose text looks garbled too if
// ocrText. skipped are the pages that could not be read.
func importProsePDF(ctx context.Context, path, ocrLang string, ocrText bool, progress func(done, pages int)) (md string, skipped []string, err error) {
	opts := pdfread.Options{Context: ctx, Progress: progress, Skipped: func(page int, err error) {
		skipped = append(skipped, T("page %d: %v", page, err))
	}}
	if ocr, done := pdfOCR(ocrLang); ocr != nil {
		defer done()
		opts.OCR, opts.OCRText = ocr, ocrText
	}
	p, err := pdfread.ReadProseFile(path, opts)
	if err != nil {
		return "", skipped, err
	}
	return p.Markdown(), skipped, nil
}

// chooseFile lets the user pick a file with one of exts: the browser's
// file picker, or Fyne's file dialog.
func (w *MainWindow) chooseFile(exts []string, then func(path string)) {
	chooseFileIn(w.fyneWindow, exts, then)
}

// chooseFileIn is chooseFile over any window (Preferences' too): the
// browser's own file picker there, Fyne's open dialog on the desktop. A
// test stands in for the person choosing.
var chooseFileIn = func(win fyne.Window, exts []string, then func(path string)) {
	if inBrowser {
		pickFile(exts, then)
		return
	}
	d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil || r == nil {
			return
		}
		r.Close()
		then(r.URI().Path())
	}, win)
	setPickFilters(d, exts, "", "")
	showPicker(d, win)
}

// ImportDocument is File > Import: a document into a new Markdown one.
func (w *MainWindow) ImportDocument() {
	w.chooseFile(importExtensions, func(p string) { w.withTarget(func(t *MainWindow) { t.importDocument(p) }) })
}

// ImportWithPandoc is File > Import with pandoc.
func (w *MainWindow) ImportWithPandoc() {
	w.chooseFile(pandocExtensions(), func(p string) {
		w.withTarget(func(t *MainWindow) {
			t.setStatus(T("Importing %s with pandoc...", filepath.Base(p)))
			t.importInBackground(p, readWithPandoc)
		})
	})
}

// importDocument reads a document into this window as a new Markdown
// document, in the background (background.go).
func (w *MainWindow) importDocument(path string) {
	if isPDF(path) {
		w.importProsePDFAsync(path)
		return
	}
	w.setStatus(T("Reading %s…", filepath.Base(path)))
	w.importInBackground(path, readDocument) // converting a novel took seconds in the browser
}

// importInBackground reads path with read in the background, then shows
// it (showOpened), unless another import began since.
func (w *MainWindow) importInBackground(path string, read func(string) (opened, error)) {
	type result struct {
		r   opened
		err error
	}
	w.importGen++
	gen := w.importGen
	inBackground(func() result {
		r, err := read(path)
		return result{r, err}
	}, func(res result) {
		if gen != w.importGen {
			return // another import since
		}
		if res.err != nil {
			showErrorDialog(res.err, w.fyneWindow)
			return
		}
		w.showOpened(res.r)
	})
}

// importProsePDFAsync reads a PDF as prose in the background, asking
// first what language scanned pages are in.
func (w *MainWindow) importProsePDFAsync(path string) {
	w.readPDFAsking(path, languageOf(path), func(lang string, ocrText bool) {
		w.readPDFOpened(path, pdfRead{markdown: true, ocrLang: lang, ocrText: ocrText})
	}, func() { w.readPDFOpened(path, pdfRead{markdown: true}) })
}
