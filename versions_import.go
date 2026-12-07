// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/LaPingvino/accolade/internal/overlay"
	"github.com/LaPingvino/accolade/internal/scriptdiff"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/pdfin"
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
// revision marks) are kept beside each one (savedDraft.Marks). Its line
// becomes the official one if none is yet, or if chosen.
//
// A received version is compared like any (Compare…), and its changes
// taken into the script with Merge into Now… in the Versions view.

// receivedFromPref is who the last versions imported came from.
const receivedFromPref = "received-from"

// receivedFile is a file from someone else as read for Import as Version.
type receivedFile struct {
	path, name string
	text       string
	sets       []lex.RevisionSet // the sets it names, oldest first
	marks      []importedMark    // its marked lines, by line of text
	date       time.Time         // its latest set's, else the file's
	dated      bool              // date is its set's, not the file's
	// colour: the set it is (its latest), "" none; guessed: the
	// order's first, given to a series' first that names none (White)
	colour  string
	guessed bool
	// pages: a PDF's pages as printed (versions_overlay.go); overlaid:
	// its text is its revised pages put over the version named so
	pages    []overlay.Page
	overlaid string
	// pagesOnly: a PDF with no title page, each of its pages headed
	// with a revision set (revised pages, as production sends them)
	pagesOnly bool
}

// title is how the import names the version: its set, else the file's
// name without its extension.
func (f *receivedFile) title() string {
	if f.colour != "" {
		return f.colour
	}
	return strings.TrimSuffix(f.name, filepath.Ext(f.name))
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
	f := &receivedFile{path: path, name: filepath.Base(path)}
	ext := strings.ToLower(filepath.Ext(path))
	var err error
	switch {
	case rr.markdown && ext == ".pdf":
		f.text, _, err = importProsePDF(ctx, path, rr.ocrLang, rr.ocrText, nil)
	case rr.markdown && slices.Contains([]string{".docx", ".odt", ".html", ".htm", ".xhtml"}, ext):
		f.text, _, _, err = toMarkdownSaving(path, func(string, []byte) (string, error) { return "", errNoPictures })
	case rr.outside == nil && (rr.markdown || ext != ".pdf" && ext != ".fdx" && !isFDRFile(path)):
		err = errors.New(T("not a file this document reads"))
	case rr.markdown:
		var oc *outsideCopy
		if oc, err = rr.outside(path); err == nil {
			f.text = oc.text
		}
	case ext == ".pdf":
		err = rr.readPDF(ctx, f)
	case ext == ".fdx" || isFDRFile(path):
		err = rr.readFinalDraft(f)
	default:
		var oc *outsideCopy
		if oc, err = rr.outside(path); err == nil {
			f.text = oc.text
		}
	}
	if err != nil {
		return nil, fmt.Errorf(T("could not read %s: %v"), f.name, err)
	}
	if strings.TrimSpace(f.text) == "" {
		return nil, fmt.Errorf(T("%s has no text Accolade can read"), f.name)
	}
	for i, s := range f.sets { // a day, as written on the page: midnight here
		if !s.Date.IsZero() {
			f.sets[i].Date = time.Date(s.Date.Year(), s.Date.Month(), s.Date.Day(), 0, 0, 0, 0, time.Local)
		}
	}
	if n := len(f.sets); n > 0 {
		f.colour, f.date = f.sets[n-1].Name, f.sets[n-1].Date
		f.dated = !f.date.IsZero()
	}
	if f.date.IsZero() {
		if st, err := os.Stat(path); err == nil {
			f.date = st.ModTime()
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
		opts.OCR = ocr
	}
	sp, sets, printed, err := pdfin.ReadPages(file, st.Size(), opts)
	if err != nil {
		return err
	}
	write := func(s lex.Screenplay) (string, error) {
		t, err := writeFountain(s, langFor(scenes))
		return withoutIndents(t, rr.starts), err
	}
	if f.text, err = write(sp); err != nil {
		return err
	}
	if len(sets) > 0 {
		if f.pages, err = overlay.PagesOf(sp, printed, write); err != nil {
			return err
		}
		f.pagesOnly = len(printed) > 0 && !slices.ContainsFunc(printed, func(p pdfin.PrintedPage) bool { return p.Title || p.Set.Name == "" })
	}
	f.sets = sets
	if len(sets) > 0 {
		f.marks = marksOnText(sp, f.text)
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
	f.text, f.sets, f.marks = withoutIndents(text, rr.starts), sets, marks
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
		ia, ib := seq.Index(a.colour), seq.Index(b.colour)
		switch {
		case a.colour == "" && b.colour != "":
			return true
		case a.colour != "" && b.colour == "":
			return false
		case ia >= 0 && ib >= 0 && ia != ib:
			return ia < ib
		case a.dated && b.dated && !a.date.Equal(b.date):
			return a.date.Before(b.date)
		}
		return a.name < b.name
	})
	for i := 1; i < len(fs); i++ {
		prev, f := fs[i-1], fs[i]
		if !prev.dated || !f.dated || !f.date.Before(prev.date) || f.date.Day() > 12 {
			continue
		}
		if swapped := time.Date(f.date.Year(), time.Month(f.date.Day()), int(f.date.Month()), 0, 0, 0, 0, time.Local); !swapped.Before(prev.date) {
			f.date = swapped
			f.sets[len(f.sets)-1].Date = swapped
		}
	}
	if len(fs) > 1 && fs[0].colour == "" && fs[1].colour != "" && seq.Index(fs[1].sets[0].Name) == 1 {
		fs[0].colour, fs[0].guessed = seq.Name(0), true
	}
}

// receivedPlan is what Import as Version does with the files read.
type receivedPlan struct {
	from string // who they came from
	// base is the version the first is based on ("" none)
	base string
	// official: their line becomes the official one
	official bool
	files    []*receivedFile // in order
	ext      string          // the snapshots' extension (draftExt)
	// docName: the files are versions of the document beside the script
	// of that name (versions_documents.go), read in docLang; "" the script's
	docName, docLang string
}

// receivedLine is the line of versions from from: the one named so, else
// a new one named after them.
func (h *history) receivedLine(from string) string {
	for _, l := range h.Lines {
		if l.Name != "" && strings.EqualFold(l.Name, from) {
			return l.ID
		}
	}
	base := draftSlug(from)
	if base == "draft" || base == mainLine {
		base = "theirs"
	}
	id := base
	for i := 2; slices.ContainsFunc(h.Lines, func(l historyLine) bool { return l.ID == id }) ||
		slices.ContainsFunc(h.Versions, func(d savedDraft) bool { return d.Line == id }); i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}
	return id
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

// importReceived is what to write for the plan in the store r has: the
// versions (oldest first) and their files, history.toml with them. (A
// PDF of revised pages only is put over the version it revises before,
// or kept as it is: versions_overlay.go.)
func importReceived(r extrasReader, p receivedPlan, now time.Time) ([]savedDraft, []bundleFile, error) {
	h, err := readHistory(r)
	if err != nil {
		return nil, nil, err
	}
	if len(p.files) == 0 {
		return nil, nil, errors.New(T("no file to import"))
	}
	if p.base != "" {
		if _, ok := h.byID(p.base); !ok {
			return nil, nil, fmt.Errorf(T("version “%s” is not in the history"), p.base)
		}
	}
	line := h.receivedLine(p.from)
	doc := p.documentIn(h, &line)
	var out []savedDraft
	var files []bundleFile
	prev := p.base
	for i, f := range p.files {
		like := savedDraft{Name: f.title(), Kind: kindDraft, From: p.from, Line: line, Document: doc}
		date := f.date
		if !f.dated && i+1 < len(p.files) && p.files[i+1].dated && p.files[i+1].date.Before(date) {
			date = p.files[i+1].date // the file's time, not when it went out: not after the next
		}
		if f.colour != "" {
			like.Kind, like.Colour = kindIssue, f.colour
			if f.dated {
				like.Issued = f.date.Format("2006-01-02")
			}
		}
		if prev != "" {
			like.Parents = []string{prev}
		} else {
			like.Parents = []string{}
		}
		d, fs := h.stored(r, like, []byte(f.text), p.ext, nil, now)
		if !date.IsZero() {
			d.Date = date.UTC().Truncate(time.Second)
		}
		if len(f.marks) > 0 {
			set := importedMarkSet{From: f.name, Draft: d.ID, Marks: f.marks}
			for _, s := range f.sets {
				set.Sets = append(set.Sets, importedSet{Name: s.Name, Date: s.Date})
			}
			data, err := json.MarshalIndent(set, "", "  ")
			if err != nil {
				return nil, nil, err
			}
			d.Marks = draftsDir + d.ID + "/marks.json"
			fs = append(fs, bundleFile{d.Marks, append(data, '\n')})
		}
		if doc != "" {
			d = h.addToDocument(d)
		} else {
			d = h.addReceived(d, p.official)
		}
		for i, l := range h.Lines {
			if l.ID == line && l.Name == "" && line != mainLine {
				h.Lines[i].Name = p.from
			}
		}
		files = append(files, fs...)
		out = append(out, d)
		prev = d.ID
	}
	idx, err := h.files()
	if err != nil {
		return nil, nil, err
	}
	return out, append(files, idx...), nil
}

// guessBase is the version text resembles most (as Merge Changes… finds
// a copy's base), "" if there is none; the script now counts as the
// version it continues from (the head).
func (w *MainWindow) guessBase(h *history, text string) string {
	now := ""
	if w.textEditor != nil {
		now = w.textEditor.Text()
	}
	return w.guessBaseText(h, now, text)
}

// guessBaseText is guessBase with the script's text now given (hasNow
// true when nowText is non-empty).
func (w *docFile) guessBaseText(h *history, nowText, text string) string {
	o := w.mergeOptions(text, false)
	best, bestSame, bestOther := "", -1, 0
	try := func(id, t string) {
		same, other := scriptdiff.Resemblance(t, text, o)
		if same > bestSame || (same == bestSame && other < bestOther) {
			best, bestSame, bestOther = id, same, other
		}
	}
	seen := map[string]bool{}
	ds := slices.Clone(h.ordered())
	slices.Reverse(ds) // newest first: one of the same likeness wins
	for _, d := range ds {
		if d.Received || seen[d.Text] {
			continue // theirs: what they sent is based on ours
		}
		seen[d.Text] = true
		data, err := w.extrasHome().readExtra(d.Text)
		if err != nil {
			continue
		}
		t, _ := decodeScript(data)
		try(d.ID, t)
	}
	if h.Head != "" && nowText != "" {
		if same, other := scriptdiff.Resemblance(nowText, text, o); same > bestSame || (same == bestSame && other < bestOther) {
			best = h.Head // the script now: what it continues from
		}
	}
	return best
}
