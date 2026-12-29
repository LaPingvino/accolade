// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/mddoc"
	"github.com/LaPingvino/lexington/overlay"
	"github.com/LaPingvino/lexington/pdfin"
	"github.com/LaPingvino/lexington/versions"
)

// Import as Version (docs/help/versions.md, the production map's §5.6):
// a file from someone else, in any format Accolade reads (a PDF, Final
// Draft's FDX or FDR, Fountain, a Highland or Fade In file; for a
// Markdown document Word, ODT, HTML or a PDF too), becomes a version
// "from their side": received, on a line of its own (theirs), based on
// the version of ours it resembles most, never changing the script's
// text. Several files at once (a folder of revised PDFs, White, Blue,
// Pink) rebuild a history: put in the order of their sets (the dates and
// colours Lexington reads from the pages' headers and the title page,
// pdfin.ReadRevisions), each based on the one before; their sets are
// their colours, and the marks they came with (a PDF's *, an FDX's
// revision marks) are kept beside each one (versions.Version.Marks). Its line
// becomes the official one if none is yet, or if chosen.
//
// A received version is compared like any (Compare…), and its changes
// taken into the script with Merge into Now… in the Versions view.

// receivedFromPref is who the last versions imported came from.
const receivedFromPref = "received-from"

// receivedFile is a file from someone else as read for Import as Version.
type receivedFile struct {
	// Received is what the version keeps of it: its name, text, sets and
	// marks, its date (Dated: its set's, not the file's), the set it is
	versions.Received
	path string
	// guessed: its colour is the order's first, given to a series' first
	// that names none (White)
	guessed bool
	// pages: a PDF's pages as printed (versions_overlay.go); overlaid:
	// its text is its revised pages put over the version named so
	pages    []overlay.Page
	overlaid string
	// pagesOnly: a PDF with no title page, each of its pages headed
	// with a revision set (revised pages, as production sends them)
	pagesOnly bool
}

// receivedPlan is what Import as Version does with the files read:
// Lexington's plan (versions.Plan), the files as Accolade read them.
type receivedPlan struct {
	versions.Plan
	files []*receivedFile // in order
}

// plan is the plan with its files, as versions.ImportReceived takes it.
func (p receivedPlan) plan() versions.Plan {
	q := p.Plan
	q.Files = nil
	for _, f := range p.files {
		q.Files = append(q.Files, &f.Received)
	}
	return q
}

// importVersionExtensions are the files Import as Version reads: a
// screenplay's as Open reads them (a PDF too), a Markdown document's as
// File > Import does.
func importVersionExtensions(markdown bool) []string {
	if markdown {
		return slices.Concat(importExtensions, []string{".fountain", ".textbundle", ".textpack"})
	}
	return slices.DeleteFunc(openExtensions(), func(e string) bool {
		return slices.Contains([]string{".opml", ".toml", ".md", ".markdown"}, strings.ToLower(e))
	})
}

// receivedReader is what reading a received file needs of the window,
// taken on the UI goroutine (the reading itself is in the background).
type receivedReader struct {
	markdown bool
	scenes   []string // the scene headings' words (a PDF's)
	order    lex.RevisionSequence
	// outside reads any other file as Merge Changes… reads it
	outside func(path string) (*outsideCopy, error)
	starts  []string // the script's scene starts (withoutIndents)
	// noOCR: a scan's pages are not read (a file looked at, not imported)
	noOCR bool
	// ocrLang, ocrText: a document's scanned pages read in that language,
	// its garbled ones too (asked first: versions_documents.go)
	ocrLang string
	ocrText bool
}

// receivedReaderOf is the document's.
func (w *docFile) receivedReaderOf() receivedReader {
	rr := receivedReader{markdown: w.markdown, order: w.revisionOrder()}
	if !w.markdown {
		rr.scenes, rr.starts = w.sceneHeaders(), w.sceneStarts()
	}
	return rr
}

// errNoPictures: a received document's pictures are not kept (its
// version is its text).
var errNoPictures = errors.New("pictures are not kept in a version")

// read reads the file at path: its text, and for a screenplay the sets
// it names and its marks. A PDF is read with its revisions (OCR for a
// scan, in English); an FDX or FDR with its revision marks and locked
// pages (in the text's production block); any other file as Merge
// Changes… reads it (outside, on the UI goroutine: fast).
func (rr receivedReader) read(ctx context.Context, path string) (*receivedFile, error) {
	f := &receivedFile{path: path, Received: versions.Received{Name: filepath.Base(path)}}
	ext := strings.ToLower(filepath.Ext(path))
	var err error
	switch {
	case rr.markdown && ext == ".pdf":
		f.Text, _, err = importProsePDF(ctx, path, rr.ocrLang, rr.ocrText, nil)
	case rr.markdown && slices.Contains(mddoc.Reads, ext):
		f.Text, _, _, err = toMarkdownSaving(path, func(string, []byte) (string, error) { return "", errNoPictures })
	case rr.outside == nil && (rr.markdown || ext != ".pdf" && ext != ".fdx" && !isFDRFile(path)):
		err = errors.New(T("not a file this document reads"))
	case rr.markdown:
		var oc *outsideCopy
		if oc, err = rr.outside(path); err == nil {
			f.Text = oc.text
		}
	case ext == ".pdf":
		err = rr.readPDF(ctx, f)
	case ext == ".fdx" || isFDRFile(path):
		err = rr.readFinalDraft(f)
	default:
		var oc *outsideCopy
		if oc, err = rr.outside(path); err == nil {
			f.Text = oc.text
		}
	}
	if err != nil {
		return nil, fmt.Errorf(T("could not read %s: %v"), f.Name, err)
	}
	if strings.TrimSpace(f.Text) == "" {
		return nil, fmt.Errorf(T("%s has no text Accolade can read"), f.Name)
	}
	for i, s := range f.Sets { // a day, as written on the page: midnight here
		if !s.Date.IsZero() {
			f.Sets[i].Date = time.Date(s.Date.Year(), s.Date.Month(), s.Date.Day(), 0, 0, 0, 0, time.Local)
		}
	}
	if n := len(f.Sets); n > 0 {
		f.Colour, f.Date = f.Sets[n-1].Name, f.Sets[n-1].Date
		f.Dated = !f.Date.IsZero()
	}
	if f.Date.IsZero() {
		if st, err := os.Stat(path); err == nil {
			f.Date = st.ModTime()
		}
	}
	return f, nil
}

// readPDF reads a screenplay's PDF with its revision sets and marks.
func (rr receivedReader) readPDF(ctx context.Context, f *receivedFile) error {
	file, err := os.Open(f.path)
	if err != nil {
		return err
	}
	defer file.Close()
	st, err := file.Stat()
	if err != nil {
		return err
	}
	scenes := rr.scenes
	if len(scenes) == 0 {
		scenes = englishScenes
	}
	opts := pdfin.Options{Context: ctx, Scenes: scenes, Extensions: langFor(scenes).Extensions,
		ParenMerge: settingsParenMerge(lexSettings.ParenMerge), RevisionOrder: rr.order.Key}
	if _, ok := lex.RevisionSequenceIn(opts.RevisionOrder, nil); !ok {
		opts.RevisionOrder = "" // an order of the script's own: the pages' names as they are
	}
	if ocr, done := pdfOCR(""); ocr != nil && !rr.noOCR {
		defer done()
		opts.OCR = &screenplayOCR{ocr: ocr, scenes: scenes, english: slices.Equal(scenes, englishScenes)}
	}
	sp, sets, printed, err := pdfin.ReadPages(file, st.Size(), opts)
	if err != nil {
		return err
	}
	write := func(s lex.Screenplay) (string, error) {
		t, err := writeFountain(s, langFor(scenes))
		return withoutIndents(t, rr.starts), err
	}
	if f.Text, err = write(sp); err != nil {
		return err
	}
	if len(sets) > 0 {
		if f.pages, err = overlay.PagesOf(sp, printed, write); err != nil {
			return err
		}
		f.pagesOnly = len(printed) > 0 && !slices.ContainsFunc(printed, func(p pdfin.PrintedPage) bool { return p.Title || p.Set.Name == "" })
	}
	f.Sets = sets
	if len(sets) > 0 {
		f.Marks = marksOnText(sp, f.Text)
	}
	return nil
}

// readFinalDraft reads an FDX or an FDR with its revisions and locks.
func (rr receivedReader) readFinalDraft(f *receivedFile) error {
	file, err := os.Open(f.path)
	if err != nil {
		return err
	}
	defer file.Close()
	read := importFDXTagged
	if isFDRFile(f.path) {
		read = importFDRTagged
	}
	scenes := rr.scenes
	if len(scenes) == 0 {
		scenes = englishScenes
	}
	text, sets, marks, _, err := read(file, langFor(scenes))
	if err != nil {
		return err
	}
	f.Text, f.Sets, f.Marks = withoutIndents(text, rr.starts), sets, marks
	return nil
}

// orderReceived puts the files in the order they went out: a file of
// no set first (the original), then by the revision order of their sets
// (White, Blue, Pink…), the sets the order does not know by their dates,
// else by name. A set's date read month first (10/12/26) that would
// come before the set it follows, where day first would not, is read day
// first (a script printed outside the US). A series' first that names no
// set, before a second that is the order's second set (Blue), is the
// order's first (White): guessed, and said so.
func orderReceived(fs []*receivedFile, seq lex.RevisionSequence) {
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		ia, ib := seq.Index(a.Colour), seq.Index(b.Colour)
		switch {
		case a.Colour == "" && b.Colour != "":
			return true
		case a.Colour != "" && b.Colour == "":
			return false
		case ia >= 0 && ib >= 0 && ia != ib:
			return ia < ib
		case a.Dated && b.Dated && !a.Date.Equal(b.Date):
			return a.Date.Before(b.Date)
		}
		return a.Name < b.Name
	})
	for i := 1; i < len(fs); i++ {
		prev, f := fs[i-1], fs[i]
		if !prev.Dated || !f.Dated || !f.Date.Before(prev.Date) || f.Date.Day() > 12 {
			continue
		}
		if swapped := time.Date(f.Date.Year(), time.Month(f.Date.Day()), int(f.Date.Month()), 0, 0, 0, 0, time.Local); !swapped.Before(prev.Date) {
			f.Date = swapped
			f.Sets[len(f.Sets)-1].Date = swapped
		}
	}
	if len(fs) > 1 && fs[0].Colour == "" && fs[1].Colour != "" && seq.Index(fs[1].Sets[0].Name) == 1 {
		fs[0].Colour, fs[0].guessed = seq.Name(0), true
	}
}

// scenesIn counts the scene headings of text.
func scenesIn(text string, heading func(string) bool) int {
	n := 0
	for _, l := range strings.Split(text, "\n") {
		if heading(strings.TrimSpace(l)) {
			n++
		}
	}
	return n
}

// guessBase is the version text resembles most (as Merge Changes… finds
// a copy's base), "" if there is none; the script now counts as the
// version it continues from (the head).
func (w *MainWindow) guessBase(h *versions.History, text string) string {
	now := ""
	if w.textEditor != nil {
		now = w.textEditor.Text()
	}
	return w.guessBaseText(h, now, text)
}

// guessBaseText is guessBase with the script's text now given
// (versions.History.GuessBase, the versions read as the editor reads a
// script).
func (w *docFile) guessBaseText(h *versions.History, nowText, text string) string {
	home := w.extrasHome()
	return h.GuessBase(func(d versions.Version) (string, bool) {
		data, err := home.ReadExtra(d.Text)
		if err != nil {
			return "", false
		}
		t, _ := decodeScript(data)
		return t, true
	}, nowText, text, w.mergeOptions(text, false))
}
