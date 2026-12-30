// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/mddoc"
	"github.com/LaPingvino/lexington/production"
	"github.com/LaPingvino/lexington/rules"
	"github.com/LaPingvino/lexington/versions"
)

// Opening a file is one path for Accolade's window and a terminal
// (accolade --tui) alike: readFile reads what the file is — a script or
// a bundle, a Markdown document, or an import (Final Draft, Celtx, the
// other programs' formats, an outline, a PDF) — and gives it as opened,
// changing nothing; each front end then shows it (the window's
// showOpened, the terminal's show), and keepOpened keeps what came with
// it (its revisions, its locked pages, its breakdown tags) where the
// script's versions are, through the same code for both.

// opened is a file as read for a document, before a front end shows it.
type opened struct {
	// scriptRead is the document: its text and how its file stores it (an
	// import's: the text, its language, format and layout)
	scriptRead
	// imported: the text was converted from source, which it is not
	// saved to (Save asks, offering suggested); from says what it was
	imported          bool
	source, from      string
	suggested         string
	sets              []lex.RevisionSet    // a Final Draft file's revisions, oldest first
	marks             []versions.Mark      // and the marks on its text
	tags              production.Breakdown // breakdown tags it came with (Celtx's, Final Draft's, Beat's)
	tagsFrom, tagsWhy string               // whose tags; why Beat's could not be read
	// said is what the status line says of it, a sentence each
	said []string
	// a PDF's: its readings in doubt noted (import notes), a speech and
	// its translation under one name (dual names), pages not read
	notes, dualNames bool
	skipped          []string
	// a document's: the objects left out, the folder its pictures are in
	dropped int
	dir     string
}

// pdfRead is how a PDF is read: as prose (a novel's, into Markdown) or
// as a screenplay, its scanned pages with OCR in ocrLang ("" none, the
// garbled ones too with ocrText), with progress told (nil none).
type pdfRead struct {
	ctx      context.Context
	progress func(done, pages int)
	markdown bool
	ocrLang  string
	ocrText  bool
}

// pdfReadFor is how a PDF is read without asking (a terminal): as the
// kind it reads as, its scanned pages with OCR in the language guessed
// (the file name's, else the preferences'), the garbled ones too then;
// text of its own that only looks garbled is kept, never read with OCR
// on its own (said: garbled).
func (w *docFile) pdfReadFor(path string) (r pdfRead, garbled string) {
	r = pdfRead{ctx: context.Background(), markdown: fileKindOf(path) == kindNovel}
	n := pdfPagesOf(path)
	langs, _ := ocrLanguages()
	switch {
	case n.scanned > 0 && len(langs) > 0:
		r.ocrLang = w.guessOCRLanguage(cmp.Or(languageOf(path), fileLanguageTag(path)), langs)
		r.ocrText = n.garbled > 0
	case n.garbled > 0:
		garbled = garbledReport(filepath.Base(path), n)
	}
	return r, garbled
}

// isPDF tells whether path is a PDF, by its name.
func isPDF(path string) bool { return strings.EqualFold(filepath.Ext(path), ".pdf") }

// readFile reads the file at path as a document, changing nothing; a
// PDF as pdf says (pdfRead, pdfReadFor). An import is read in the
// script's language now.
func (w *docFile) readFile(path string, pdf pdfRead) (opened, error) {
	ext := strings.ToLower(filepath.Ext(path))
	f, other := otherFormat(path)
	switch {
	case isPDF(path) && pdf.markdown:
		return w.readProsePDF(path, pdf)
	case isPDF(path):
		return w.readPDFScript(path, pdf)
	case ext == ".fdx" || isFDRFile(path):
		return w.readFinalDraft(path)
	case other && f.Key == "celtx":
		return w.readCeltxFile(path, f.Name)
	case other:
		text, err := readOtherFormat(path, w.lex().Language(w.language))
		if err != nil {
			return opened{}, fmt.Errorf(T("could not import %s: %v"), filepath.Base(path), err)
		}
		return w.importedAs(path, text, f.Name), nil
	case isOutlineFile(path): // OPML, by its name or its content (outline_io.go)
		data, err := os.ReadFile(path)
		if err != nil {
			return opened{}, err
		}
		text, err := scriptOfOutline(data, w.lex().starts(w.language), true)
		if err != nil {
			return opened{}, err
		}
		r := w.importedAs(path, text, T("an outline (OPML)"))
		r.said = []string{T("Opened an outline (OPML) as sections and synopses: its items nested as # and ##, their notes their synopses, the leaves beats. Save keeps it as a script")}
		return r, nil
	}
	s, err := w.readScript(path)
	if err != nil {
		return opened{}, err
	}
	r := opened{scriptRead: s}
	switch {
	case s.before != "":
		r.said = append(r.said, T("text.fountain was changed in another app: that change is the script now; the script before it is kept as a draft (Collaboration > Compare… shows the change)"))
	case s.carried.broughtStatus() != "":
		r.said = append(r.said, s.carried.broughtStatus())
	case s.ownFormat != "" && !layered(s.carried).hasFormat(s.ownFormat):
		r.said = append(r.said, T("This script's format, %s, is not here: it is shown as a screenplay", s.ownFormat))
	}
	if !s.markdown && strings.Contains(s.text, production.BeatMarker) { // Beat's tags (breakdown_io.go)
		conf := layered(s.carried)
		var err error
		r.tags, _, err = production.BeatBreakdown(s.text, breakdownScript(s.text, conf.starts(w.languageFor(conf, s.lang))))
		if err != nil {
			r.tagsWhy = err.Error() // untranslated, as before
		}
		r.tagsFrom = "Beat"
	}
	return r, nil
}

// importedAs is text imported from path (from: what it was), a
// screenplay in the script's language now, saved as a .fountain of
// path's name.
func (w *docFile) importedAs(path, text, from string) opened {
	return opened{scriptRead: scriptRead{text: text, lang: w.language}, imported: true, source: path, from: from,
		suggested: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) + ".fountain"}
}

// readFinalDraft reads a Final Draft document (an FDX, or Final Draft
// 5–7's .fdr or .fdt, as its FDX): the text, its revisions, its tags and
// its layout, a format of its own (format_local.go).
func (w *docFile) readFinalDraft(path string) (opened, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return opened{}, fmt.Errorf(T("failed to read file: %v"), err)
	}
	read, from := importFDXTagged, T("Final Draft")
	if isFDRFile(path) {
		read, from = importFDRTagged, T("Final Draft 5–7")
	}
	text, sets, marks, tags, err := read(bytes.NewReader(data), w.lex().Language(w.language))
	if err != nil {
		return opened{}, fmt.Errorf(T("could not import %s: %v"), filepath.Base(path), err)
	}
	r := w.importedAs(path, text, from)
	r.sets, r.marks, r.tags, r.tagsFrom = sets, marks, tags, from
	if p, err := importedFormat(data, path, isFDRFile(path)); err == nil && p.Elements != nil {
		var say string
		r.carried, r.ownFormat, say = importedLayout(p)
		r.said = append(r.said, say)
	}
	return r, nil
}

// importedLayout is an imported Final Draft file's layout as the
// script's format: a file-local one ("From CSI.fdr") unless it is the
// same as a standard format, which is then the script's; and the
// sentence saying which.
func importedLayout(p rules.Preset) (*carriedConf, string, string) {
	near, dist := nearestStandard(p.Elements)
	if dist < sameAsStandard {
		return nil, near.Key, T("Its layout is the standard %s.", T(near.Name))
	}
	c := &carriedConf{formats: map[string][]byte{p.Key: rules.FormatFile(p)}}
	return c, p.Key, T("It prints in its own layout, %s (nearest standard: %s): Page > Format switches.", p.Name, T(near.Name))
}

// readCeltxFile reads a Celtx project's first script, its breakdown
// tags kept by their words, laid out in its kind's format (a stage
// play's, an audio play's).
func (w *docFile) readCeltxFile(path, name string) (opened, error) {
	text, tags, format, err := readCeltx(path, w.lex().Language(w.language))
	if err != nil {
		return opened{}, fmt.Errorf(T("could not import %s: %v"), filepath.Base(path), err)
	}
	r := w.importedAs(path, text, name)
	r.tags, r.tagsFrom = tags, "Celtx"
	if format != "" && w.lex().hasFormat(format) { // the script's own choice: the settings' stays for the others
		r.ownFormat = format
		r.said = append(r.said, T("Its layout is the standard %s.", T(w.lex().format(format).Name)))
	}
	return r, nil
}

// readPDFScript reads a screenplay's PDF, its scene headings in the OCR
// language chosen, else the file name's, else whichever they are in:
// the language its headings are in is the script's.
func (w *docFile) readPDFScript(path string, pdf pdfRead) (opened, error) {
	lang := cmp.Or(pdf.ocrLang, languageOf(path))
	scenes := sceneHeaders(lang)
	if lang == "" {
		scenes = allSceneHeaders()
	}
	text, skipped, err := importPDF(cmp.Or(pdf.ctx, context.Background()), path, scenes, pdf.ocrLang, pdf.ocrText, true, pdf.progress) // its doubts noted
	if err != nil {
		return opened{}, err
	}
	named := lang != "" // the file name says it (script.ru.pdf): that first
	if !named {
		preferred := ""
		if w.settings != nil {
			preferred = w.settings.GetString("script-language")
		}
		lang = headingsLanguage(text, preferred)
	}
	r := w.importedAs(path, text, T("a PDF: check the result, a PDF only shows how the script looked"))
	r.lang, r.skipped, r.notes = lang, skipped, true
	if !named && lang != "en" { // saved, it keeps the language its headings are in
		r.suggested = strings.TrimSuffix(r.suggested, ".fountain") + "." + lang + ".fountain"
	}
	// a speech and its translation under one name, as the PDF has them:
	// the script's own look (dualnames_choice.go)
	if conf := w.lex(); hasNamePairs(text, conf.headers(w.languageFor(conf, lang))) {
		r.dualNames = true
		r.said = append(r.said, T("A speech and its translation print under one name, as in the PDF (Page Setup)."))
	}
	return r, nil
}

// readProsePDF reads a PDF as prose: a new Markdown document.
func (w *docFile) readProsePDF(path string, pdf pdfRead) (opened, error) {
	md, skipped, err := importProsePDF(cmp.Or(pdf.ctx, context.Background()), path, pdf.ocrLang, pdf.ocrText, pdf.progress)
	if err != nil {
		return opened{}, err
	}
	r := w.importedDocument(path, md, T("a PDF: check the result, a PDF only shows how the text looked"), 0)
	r.skipped = skipped
	return r, nil
}

// readDocument reads a document (DOCX, ODT, HTML, EPUB, text …) as a
// new Markdown document, its pictures saved beside it (File > Import…).
func readDocument(path string) (opened, error) {
	md, dropped, from, err := toMarkdownSaving(path, importedPictures(path))
	if err != nil {
		return opened{}, fmt.Errorf(T("could not import %s: %v"), filepath.Base(path), err)
	}
	return (&docFile{}).importedDocument(path, md, from, dropped), nil
}

// readWithPandoc reads a document through pandoc as a new Markdown
// document (File > Import with pandoc…).
func readWithPandoc(path string) (opened, error) {
	md, err := pandocToMarkdown(path)
	if err != nil {
		return opened{}, fmt.Errorf(T("could not import %s: %v"), filepath.Base(path), err)
	}
	return (&docFile{}).importedDocument(path, md, "pandoc", 0), nil
}

// importedDocument is a document imported from path as Markdown, saved
// as a .md of its name, its pictures beside it.
func (w *docFile) importedDocument(path, md, from string, dropped int) opened {
	r := opened{scriptRead: scriptRead{text: md, markdown: true, lang: languageOf(path)}, imported: true, source: path, from: from,
		suggested: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) + ".md", dropped: dropped, dir: filepath.Dir(path)}
	say := T("Imported from %s. To adapt it: Start a Screenplay, on the toolbar", from)
	if dropped > 0 {
		say += T("; %s left out, marked <!-- image left out --> in the text", TN(dropped, "%d object", "%d objects"))
	}
	if lost := mddoc.LeftOut(path); lost != "" { // a .doc's pictures leave no mark to count
		say += T("; not read from this kind of file: %s", lost)
	}
	r.said = []string{say}
	return r
}

// keepOpened keeps what came with a document just shown (its file's
// state taken in, text in place of its editor's): a bundle's text before
// another app changed it (with the source, src, it had), an import's
// revisions (an issue received, its marks, the production block's
// line: the text given back has it) or its locked pages (a version
// received), its breakdown tags. It gives back the text and what the
// status line says of it.
// warn: a .highland is told Highland may drop Accolade's files (its
// bundle marked so, saveBundleFiles).
func (w *docFile) keepOpened(text string, r opened, src []byte, warn bool) (string, []string, error) {
	said := r.said
	now := time.Now()
	ext := versions.Ext(w.markdown)
	if r.imported {
		lock := pageLockOf(text) != nil
		switch {
		case lock:
			said = append([]string{T("Imported from %s, its locked pages kept: where Accolade prints a page longer, it goes on to an A-page", r.from)}, said...)
		case !r.markdown: // a document says its own (importedDocument)
			said = append([]string{T("Imported from %s", r.from)}, said...)
		}
		name := filepath.Base(r.source)
		switch {
		case len(r.sets) > 0:
			last := r.sets[len(r.sets)-1]
			inside, _ := productionBlock(text)
			start, end, block := withProductionBlock(text, withBlockLine(inside, revisionLineKey, revisionLine(last, "imported from "+name)))
			rs := []rune(text)
			text = string(rs[:start]) + block + string(rs[end:])
			like := versions.Version{Name: last.Name + " (imported)", Kind: versions.KindIssue, Colour: last.Name, Received: true, From: name}
			if !last.Date.IsZero() {
				like.Issued = last.Date.Format("2006-01-02")
			}
			d, ok, err := w.keepVersion(like, []byte(text), ext, nil, now, false, false)
			if err == nil && ok {
				imp := versions.RevisionsFile{Version: 1, Imported: &versions.MarkSet{From: name, Draft: d.ID, Marks: r.marks}}
				for _, s := range r.sets {
					imp.Imported.Sets = append(imp.Imported.Sets, versions.MarkedSet{Name: s.Name, Date: s.Date})
				}
				err = w.writeExtraJSON(versions.RevisionsName, imp)
			}
			if err != nil {
				return text, said, fmt.Errorf(T("could not keep the script's revisions: %v"), err)
			}
			next := (&revisionChain{issues: []issue{{set: last}}, order: revisionOrderOf(w.lex().TOMLConf)}).nextSet(now).Name
			said = append(said, T("Imported from Final Draft with its revisions (%s, up to %s): changes from now on are %s", TN(len(r.sets), "%d set", "%d sets"), last.Name, next))
		case lock: // its lock, a version received (revisions.go)
			like := versions.Version{Name: T("%s (locked pages)", name), Kind: versions.KindDraft, Received: true, From: name}
			if _, _, err := w.keepVersion(like, []byte(text), ext, nil, now, false, false); err != nil {
				return text, said, fmt.Errorf(T("could not keep the script's locked pages as a version: %v"), err)
			}
		}
	} else if r.before != "" { // another app changed text.fountain: the text before kept first
		like := versions.Version{Name: T("Before the change to text.fountain made in another app"), Kind: versions.KindDraft}
		if _, _, err := w.keepVersion(like, []byte(r.before), ext, src, now, true, warn); err != nil {
			return text, said, err
		}
	}
	if len(r.tags.Tags) > 0 {
		n, err := w.mergeBreakdown(r.tags)
		if err != nil {
			return text, said, fmt.Errorf(T("could not keep the breakdown: %v"), err)
		}
		switch {
		case n == 0:
		case r.tagsFrom == "Beat":
			said = append(said, T("Read %s from Beat's data: the breakdown keeps them by their words", TN(n, "%d tag", "%d tags")))
		default:
			said = append(said, T("Imported from %s with its breakdown: %s, kept by their words", r.tagsFrom, TN(n, "%d tag", "%d tags")))
		}
	} else if r.tagsWhy != "" {
		if f, err := readBreakdown(w.extrasHome()); err == nil && len(f.Tags) == 0 { // said once: not when they were read before
			said = append(said, r.tagsWhy)
		}
	}
	return text, said, nil
}

// mergeBreakdown adds o's tags to the script's breakdown, written where
// its extras are; how many were added. A breakdown that cannot be read
// is never written over.
func (w *docFile) mergeBreakdown(o production.Breakdown) (int, error) {
	f, err := readBreakdown(w.extrasHome())
	if err != nil {
		return 0, err
	}
	n := f.Merge(o)
	if n == 0 {
		return 0, nil
	}
	f.Version = 1
	return n, w.writeExtraJSON(breakdownName, f)
}

// writeExtraJSON writes one of the extras as JSON where the script's are
// (writeExtras).
func (w *docFile) writeExtraJSON(rel string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return w.writeExtras([]lb.File{{Name: rel, Data: append(data, '\n')}})
}

// recentPath is what Open Recent opens it again by: its file, an
// import's (Open imports it again); "" for a document converted on
// File > Import, which Open would not read so.
func (r opened) recentPath() string {
	if r.imported && r.markdown && !isPDF(r.source) {
		return ""
	}
	return cmp.Or(r.source, r.path)
}

// statusOf is a status line of sentences.
func statusOf(said []string) string {
	out := ""
	for _, s := range said {
		if s != "" {
			out = sentence(out) + s
		}
	}
	return out
}

// takeOpened makes r the document's file state (what readScript read,
// or an import's: no file, its name suggested), its language set as
// languageFor takes it.
func (w *docFile) takeOpened(r opened) {
	w.currentFile, w.plainBundle, w.bundle = "", "", nil
	w.carried, w.ownFormat = r.carried, r.ownFormat
	w.format, w.markdown = r.format, r.markdown
	w.noFountainCopy, w.everySectionBeat = r.noFountainCopy, r.everySectionBeat
	w.docLanguage = r.docLanguage
	w.suggestedName = r.suggested
	w.titleChoice, w.titleKept, w.dualNames = "", "", ""
	if !r.imported {
		w.currentFile, w.plainBundle, w.bundle = r.path, r.plain, r.bundle
		w.openTitleChoice(r.path, r.bundle)
		w.openDualNames(r.path, r.bundle)
	}
	if r.dualNames {
		w.dualNames = dualNamesChoice(true)
	}
	w.language = w.languageFor(w.lex(), r.lang)
	w.languageSaid = r.lang != "" && !r.imported
	w.hasChanges = r.imported || r.before != ""
	w.fixupFrom = "" // an import's Fix-Up, until saved (contextual.go)
	if r.imported && !r.markdown {
		w.fixupFrom = r.source
	}
}
