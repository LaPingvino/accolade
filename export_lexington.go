// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/LaPingvino/lexington/production"

	"github.com/LaPingvino/inquire/canvas"
	"github.com/LaPingvino/lexington/cli"
	"github.com/LaPingvino/lexington/fdr"
	"github.com/LaPingvino/lexington/fdx"
	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/pdfin"
	"github.com/LaPingvino/lexington/rules"
	"github.com/LaPingvino/lexington/versions"
	"github.com/LaPingvino/lexington/writer"
)

// PDF and HTML export go through the lexington library, which parses
// the script the same way the lexington command line tool does.

var englishScenes = rules.DefaultConf().Scenes("en")

func parseForExport(content string) lex.Screenplay {
	return fountain.Parse(englishScenes, strings.NewReader(content))
}

// writeFountain is a screenplay written as Fountain read in lang (the
// script's language): with the force marks its rules need, and only those
// (Lexington's FountainWriter.Language). An action line "En la ĉambro…"
// keeps its "!" in Esperanto, where it would read as a scene heading.
func writeFountain(sp lex.Screenplay, lang rules.Language) (string, error) {
	var buf bytes.Buffer
	if err := (&fountain.FountainWriter{SceneConfig: lang.Scenes, Language: &lang}).Write(&buf, sp); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// exportJob is how to export: the script format (a Lexington preset's
// key: its rules), the paper ("letter", "a4", "a5"; "" for the format's
// suggestion or Letter), a template for the formats that take one, and
// what to do with the script.
type exportJob struct {
	record         *canvas.Drawing // a PDF's pages as drawn, filled by the export (the page view)
	format         string
	page           string
	template       string
	omitTitlePage  bool           // leave the title page out
	numberScenes   bool           // number the scenes that have no number
	noSceneNumbers bool           // print no scene numbers at all
	scenes         []string       // the script language's scene headings (nil: English)
	language       string         // the script's language: its direction for a line with none of its own ("": English)
	colors         bool           // headings and sections in their notes' colors
	colorStyle     lex.ColorStyle // how they show ("": Lexington's, a line in the margin)
	colorBlock     bool           // a marker, background or text color over the whole block, not the heading
	colorTint      bool           // a line's block lightly tinted
	colorPatterns  bool           // a line's bar in its color's pattern (for color blindness)
	pagination     string         // page breaks: Lexington's -pagination ("": the format's)

	// the filters, which compose: the scenes and sections with one of the
	// tags (lex.FilterTags), then a character's sides (lex.Sides, in mode
	// sides, a cue's last cueWords words or all of it with 0)
	tags      []string
	character string
	sides     lex.SidesMode
	cueWords  int

	// revisions: the sets and each line of the content's mark (revisions.go;
	// nil: none), for PDF and FDX
	revisions *lex.Revisions
	marks     []string

	// locked pages (lockedpages.go; nil: none) and the scenes' CONTINUEDs,
	// for PDF (and the lock for FDX)
	lock       *lex.PageLock
	continueds bool
	lockFrom   string // a text whose pages are the lock (the PDF's; withIssuedPages)

	// the breakdown (breakdown_io.go; nil: none) and the tags by line,
	// and the scenes' lengths, for FDX
	breakdown *lex.TagSet
	lineTags  map[int][]lex.LineTag
	// lines: the rows carry their lines (lex.Line.Source): a preview's,
	// for the pages' lines (pagefollow.go)
	lines        bool
	sceneLengths bool

	// mergeOmitted prints a run of OMITTED headings as one, "12-14
	// OMITTED" (the production block's setting, omitted_runs.go): every
	// format but FDX and Fountain, the pages and their lock alike
	mergeOmitted bool

	// pictures are the storyboard frames' files, by their notes' names,
	// for a PDF that prints them (nil: none printed; storyboard.go)
	pictures map[string][]byte
	// titleTemplate is the title page's template ("" the standard one),
	// titlePictures the files its pictures name (titlepage_template.go)
	titleTemplate string
	titlePictures map[string][]byte

	// Highland's header and footer for a script without its own (Page
	// Setup's), and the file its {{INCLUDE}}s are relative to (the
	// script's; "" none): highland_directives.go
	header, footer, includeFrom string

	// conf is the script's Lexington configuration (MainWindow.lex), its
	// formats among the element sets; unset: the machine's files
	conf lexConf

	// mode is how another program's format gets what it has no place
	// for (export_mode.go): roundtrip, the zero value and Save As's, or
	// clean, the Export dialog's choice
	mode writer.Mode
}

// fontLanguage is the language the computer's fonts are asked in for
// what the PDF's font lacks (pdf.PDFWriter.Language), for a script in
// lang: as Lexington takes it from the export's SceneIn (English, the
// default, is none: the computer's own).
func fontLanguage(lang string) string {
	if lang == "en" {
		return ""
	}
	return lang
}

// options are Lexington's options for the job, writing as to to output.
func (j exportJob) options(to, output string) cli.Options {
	o := cli.Options{
		ConfigFile:   lexingtonConfig(),
		FormatDir:    formatDirs(),
		Elements:     j.format,
		Page:         j.page,
		To:           to,
		Output:       output,
		TemplatePath: j.template,
		Colors:       j.colors,
		Tags:         j.tags,
		Pagination:   j.pagination,
		Revisions:    j.revisions,
		Record:       j.record,
		Lock:         j.lock,
		Continueds:   j.continueds,
		Breakdown:    j.breakdown,
		LineTags:     j.lineTags,
		SceneLengths: j.sceneLengths,
		MergeOmitted: j.mergeOmitted,
		SceneIn:      j.language,               // the HTML's direction for a line with none of its own
		SceneOut:     cmp.Or(j.language, "en"), // Fountain rewritten: the force marks its language needs
		Header:       j.header,
		Footer:       j.footer,
		IncludeFrom:  j.includeFrom,
		TitlePage:    j.titleTemplate,
		// (never read by Lexington from beside the script: Accolade's
		// pictures come from where it keeps them, the browser's too)
		TitlePictures: j.titlePictures,
		Mode:          j.mode,
	}
	if o.TitlePictures == nil {
		o.TitlePictures = map[string][]byte{}
	}
	if o.IncludeFrom == "" || inBrowser {
		o.IncludeFrom = noIncludeFolder // (nothing found there: a line in print says so)
	}
	if j.lock == nil { // (frames print in a free layout: a locked one keeps its pages)
		o.Pictures = j.pictures
	}
	// always the job's configuration, never the settings file read again
	// behind it: the script's own choices (the name once) are in it, and
	// the browser has no file of Lexington's own to read
	jc := j.conf
	if jc.Languages == nil { // a job made without one: the machine's
		jc = machineLex()
	}
	conf := jc.TOMLConf
	conf.Elements = maps.Clone(conf.Elements)
	if conf.Elements == nil {
		conf.Elements = map[string]rules.Set{}
	}
	for _, p := range jc.formats() {
		conf.Elements[p.Key] = p.Elements
	}
	o.Conf, o.FormatDir = &conf, ""
	if o.Page == "" {
		o.Page = jc.format(j.format).Page
	}
	if j.colors { // (a style alone would switch colors on)
		o.ColorStyle = string(j.colorStyle)
		// only what goes with the style: Lexington refuses the rest
		switch j.colorStyle {
		case lex.ColorMarker, lex.ColorBackground, lex.ColorText:
			if j.colorBlock {
				o.ColorScope = "block"
			}
		case lex.ColorLine, "":
			o.ColorTint, o.ColorPatterns = j.colorTint, j.colorPatterns
		}
	}
	if j.character != "" {
		o.Character, o.Sides, o.CueWords = j.character, string(j.sides), j.cueWords
	}
	return o
}

// lang is the job's language with all its rules: the script's own (its
// window's configuration), else by its scene words.
func (j exportJob) lang() rules.Language {
	if j.language != "" && j.conf.Knows(j.language) {
		return j.conf.Language(j.language)
	}
	return langFor(j.scenes)
}

// script is the content parsed and prepared for the job.
func (j exportJob) script(content string) lex.Screenplay {
	lang := j.lang()
	var s lex.Screenplay
	if j.revisions != nil || j.lineTags != nil || j.lines {
		s = fountain.ParseLinesIn(lang, strings.NewReader(content))
		for i := range s {
			if n := s[i].Source - 1; n >= 0 && n < len(j.marks) {
				s[i].Revision = j.marks[n]
			}
		}
	} else {
		s = fountain.ParseIn(lang, strings.NewReader(content))
	}
	if j.omitTitlePage {
		s = withoutTitlePage(s)
	}
	// a locked script's numbers are always shown: a scene written last
	// may not have its number yet (production.go)
	if j.noSceneNumbers { // none, whatever the script or its lock has
		for i := range s {
			if s[i].Type == lex.TypeScene {
				s[i].Contents = lex.WithSceneNumber(s[i].Contents, "")
			}
		}
	} else if l := sceneLockOf(content); l.locked {
		s = lex.NumberScenes(s, lex.NumberOptions{Locked: true, Style: l.style})
	} else if j.numberScenes {
		s = lex.NumberScenes(s, lex.NumberOptions{})
	}
	return s
}

// withoutTitlePage is the screenplay without its title page (up to and
// including the page break after it).
func withoutTitlePage(s lex.Screenplay) lex.Screenplay {
	if len(s) == 0 || s[0].Type != lex.TypeTitlePage {
		return s
	}
	for i, l := range s {
		if l.Type == lex.TypeNewPage {
			return s[i+1:]
		}
	}
	return nil
}

// exportAs writes the script as Lexington's format to (its -to), with
// Lexington's command line's options: what "accolade -to ..." makes.
func exportAs(content, outputPath, to string, job exportJob) error {
	job = withLockedPages(content, to, job)
	return writeViaTemp(outputPath, func(tmp string) (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf(T("%s export failed: %v"), to, r)
			}
		}()
		return cli.Write(context.Background(), job.script(content), job.options(to, tmp))
	})
}

// lexingtonConfig is Lexington's settings file in Accolade's settings
// folder: its element sets and scene headings, as for the lexington
// command (Lexington's defaults and presets without it).
func lexingtonConfig() string { return filepath.Join(getConfigDir(), "lexington.toml") }

// importFDX converts a Final Draft document to Fountain text, written
// to be read in lang (the script's language).
func importFDX(r io.Reader, lang rules.Language) (string, error) {
	text, _, _, err := importFDXRevised(r, lang)
	return text, err
}

// importFDXRevised is importFDX with the document's revisions: the sets
// its text uses (oldest first) and the marked lines of the text
// (revisions.go keeps them). Its locked pages go into the text's
// production block (lockedpages.go).
func importFDXRevised(r io.Reader, lang rules.Language) (text string, sets []lex.RevisionSet, marks []versions.Mark, err error) {
	text, sets, marks, _, err = importFDXTagged(r, lang)
	return text, sets, marks, err
}

// importFDXTagged is importFDXRevised with the document's breakdown tags
// as Accolade's (breakdown_io.go).
func importFDXTagged(r io.Reader, lang rules.Language) (text string, sets []lex.RevisionSet, marks []versions.Mark, tags production.Breakdown, err error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", nil, nil, tags, err
	}
	screenplay, sets, err := fdx.ParseRevisions(bytes.NewReader(data))
	if err != nil {
		return "", nil, nil, tags, err
	}
	if text, err = writeFountain(screenplay, lang); err != nil {
		return "", nil, nil, tags, err
	}
	if len(sets) > 0 {
		marks = marksOnText(screenplay, text)
	}
	tags, _ = production.FDXBreakdown(data, text, breakdownScript(text, englishScenes))
	if lock, err := fdx.ParseLockedPages(bytes.NewReader(data)); err == nil && lock != nil {
		start, end, block := withProductionBlock(text, withPageLock("", &pageLock{lock: lock}))
		runes := []rune(text)
		text = string(runes[:start]) + block + string(runes[end:])
	}
	return text, sets, marks, tags, nil
}

// importFDRTagged reads a Final Draft 5–7 script or template (.fdr,
// .fdt) as importFDXTagged reads an FDX: Lexington's fdr package makes
// Final Draft's FDX of it (its revision sets and marks, scene numbers,
// dual dialogue, script notes, the title page and locked pages), which
// is read the same way.
func importFDRTagged(r io.Reader, lang rules.Language) (text string, sets []lex.RevisionSet, marks []versions.Mark, tags production.Breakdown, err error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", nil, nil, tags, err
	}
	f, err := fdr.Decode(data)
	if err != nil {
		return "", nil, nil, tags, err
	}
	return importFDXTagged(bytes.NewReader(f.FDX()), lang)
}

// isFDRFile tells whether a file is Final Draft 5–7's (.fdr, .fdt), by
// its name.
func isFDRFile(path string) bool {
	f, ok := cli.InputFor(path)
	return ok && f.Key == "fdr"
}

// marksOnText are a screenplay's revised rows as lines of the Fountain
// written from it: each row found in the next lines that hold its text.
func marksOnText(s lex.Screenplay, text string) []versions.Mark {
	lines := strings.Split(text, "\n")
	var out []versions.Mark
	at := 0
	for _, row := range s {
		key := strings.ToUpper(strings.TrimSpace(lex.StripNotes(row.Contents)))
		if key == "" || row.Type == lex.TypeBoneyard {
			continue
		}
		for k := at; k < len(lines) && k < at+40; k++ {
			if strings.Contains(strings.ToUpper(lines[k]), key) {
				if row.Revision != "" {
					out = append(out, versions.Mark{Line: k, Set: row.Revision, Text: strings.TrimSpace(lines[k])})
				}
				at = k + 1
				break
			}
		}
	}
	return out
}

// importPDF reads a screenplay from a PDF as Fountain text. Scanned
// pages are read with OCR in ocrLang (Lexington's code, "" English):
// the built-in one (tompouce), over that language's installed model
// data, English built in (ocr_other.go);
// with ocrText, the scans whose own text layer looks garbled too. With
// notes, the readings Lexington is in doubt about are notes on their lines
// (pdfin.Options.ImportNotes), for the writer to settle (doubts.go).
// progress (may be nil) is told the pages read; skipped are the pages that
// could not be read.
func importPDF(ctx context.Context, path string, scenes []string, ocrLang string, ocrText, notes bool, progress func(done, pages int)) (text string, skipped []string, err error) {
	if scenes == nil {
		scenes = englishScenes
	}
	// a cue's extensions in the headings' language (English's are known
	// anyway): V.O. in English, OFF in German, HORS CHAMP in French …
	opts := pdfin.Options{Context: ctx, Progress: progress, Scenes: scenes, Extensions: langFor(scenes).Extensions, Skipped: func(page int, err error) {
		skipped = append(skipped, T("page %d: %v", page, err))
	}}
	// a parenthetical across both columns of dual dialogue: to both sides
	// as Lexington's settings print it (Page Setup's, export_dual.go)
	opts.ParenMerge = settingsParenMerge(lexSettings.ParenMerge)
	opts.ImportNotes = notes
	if ocr, done := pdfOCR(ocrLang); ocr != nil {
		defer done()
		opts.OCR, opts.OCRText = &screenplayOCR{ocr: ocr, scenes: scenes, english: ocrLang == "" || ocrLang == "en"}, ocrText
	}
	screenplay, err := pdfin.ReadFileWith(path, opts)
	if err != nil {
		return "", skipped, err
	}
	text, err = writeFountain(screenplay, langFor(scenes))
	if err == nil {
		text = trimBookFrontMatter(normaliseRevisedHeaders(text))
	}
	return text, skipped, err
}

// writeViaTemp lets write produce the file under a temporary name next to
// outputPath and moves it into place only if writing succeeded.
func writeViaTemp(outputPath string, write func(tmp string) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(outputPath), "."+filepath.Base(outputPath)+".*.tmp")
	if err != nil {
		return err
	}
	tmp.Close()
	defer os.Remove(tmp.Name()) // no-op once renamed

	if err := write(tmp.Name()); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0644); err != nil {
		return err
	}
	return renameBeside(tmp.Name(), outputPath)
}
