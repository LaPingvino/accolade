// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/writer"
)

// Page Setup (LOOP.md, Joop 2026-11-21: "split out the export settings
// from Export, Print and Preview, as the latter two use these settings,
// but you can only set them while also exporting"): what the printed
// page looks like, in one dialog of its own (File > Page Setup…), and
// read from one place by everything that prints: Export, Print, Preview
// PDF, and the page counts (reports, the schedule, locked pages). Export
// keeps what is its own (the format, the folder, the file name, the part
// of the script); it, Print and Preview each show a line saying the page
// setup, with Page Setup… beside it. The settings keys are the ones the
// Export dialog had, so nothing moves.

// The settings keys Page Setup adds: the export had these only while it
// was open.
const (
	revisedOnlyPref = "export-revised-only" // revised pages only (PDF)
	templatePref    = "export-template"     // FDX's and LaTeX's template, "" Lexington's
	framesPref      = "export-storyboard-frames"
	headerPref      = "page-header" // Highland's {{HEADER: …}} for a script without one
	footerPref      = "page-footer"
	// titleTemplatePref is the title page template (Lexington's
	// [TitlePages], or a preset: standard, bold, poster); "" standard
	titleTemplatePref = "title-page-template"
)

// pageSetup is what the printed page looks like, as the settings have
// it (the script format is the script's own: scriptFormatKey).
type pageSetup struct {
	paper        string // "page-size": "" the script format's, else letter, a4, a5
	titlePage    bool
	numberScenes bool // the scenes that have no number
	// noSceneNumbers: no scene numbers printed at all, the script's own
	// and a locked script's too (Joop: there was no way to turn them off)
	noSceneNumbers bool
	continueds     bool // (CONTINUED) where a scene breaks over pages
	colors         bool // headings and sections in their notes' colors
	colorStyle     lex.ColorStyle
	colorBlock     bool // a marker, background or text color over the whole block
	colorTint      bool // a line's block tinted
	colorPatterns  bool // a line's bar patterned
	pagination     string
	revisions      bool // the revision marks, once issued
	revisedOnly    bool
	pageColours    bool // the changed pages on their colour's paper
	template       string
	frames         bool // the storyboard frames under their lines (PDF; storyboard.go)
	// header and footer, as Highland writes them ("Title | %p."), for a
	// script without its own {{HEADER}} or {{FOOTER}} (highland_directives.go)
	header, footer string
	// titleTemplate is the title page's template ("" Fountain's, the
	// standard one): titlepage_template.go
	titleTemplate string
	// dualNames and parenMerge: a speech and its translation side by side
	// (PDF), Lexington's settings, not these (export_dual.go); the window's
	// dualNames is its script's (dualnames_choice.go)
	dualNames  bool
	parenMerge string
	// sideParen: with the name once, a lone opening parenthetical over its
	// own column, not in the middle (Lexington's SideParen)
	sideParen bool
	// dualContd: what comes back over a dual dialogue's columns after
	// NAME (CONT'D) when it breaks over a page ("" the name and labels;
	// Lexington's DualContd)
	dualContd string
}

// noSceneNumbersPref: print no scene numbers (pageSetup.noSceneNumbers).
const noSceneNumbersPref = "print-no-scene-numbers"

// sceneNumberChoices are Page Setup's ways with the scene numbers: as
// the script has them, every scene numbered, none.
var sceneNumberChoices = []pageOpt{{value: "", label: TL("As written")}, {value: "all", label: TL("Number every scene")}, {value: "none", label: TL("None")}}

// sceneNumbers is the page setup's way with them, as sceneNumberChoices.
func (p pageSetup) sceneNumbers() string {
	switch {
	case p.noSceneNumbers:
		return "none"
	case p.numberScenes:
		return "all"
	}
	return ""
}

// setSceneNumbers sets it, a sceneNumberChoices value.
func (p *pageSetup) setSceneNumbers(v string) {
	p.numberScenes, p.noSceneNumbers = v == "all", v == "none"
}

// pageSetupOf is the page setup the settings s have.
func pageSetupOf(s *Settings) pageSetup {
	return pageSetup{
		paper:          s.GetString("page-size"),
		titlePage:      s.GetBoolean("include-title-page"),
		numberScenes:   s.GetBoolean("fountain-scene-numbers"),
		noSceneNumbers: s.GetBoolean(noSceneNumbersPref),
		continueds:     s.GetBoolean(continuedsPref),
		colors:         s.GetBoolean("export-colors"),
		colorStyle:     lex.ColorStyle(s.GetString("export-color-style")),
		colorBlock:     s.GetBoolean("export-color-block"),
		colorTint:      s.GetBoolean("export-color-tint"),
		colorPatterns:  s.GetBoolean("export-color-patterns"),
		pagination:     keptPagination(s.GetString("export-pagination")),
		revisions:      s.GetBoolean("export-revisions"),
		revisedOnly:    s.GetBoolean(revisedOnlyPref),
		pageColours:    s.GetBoolean("export-page-colours"),
		template:       s.GetString(templatePref),
		frames:         s.GetBoolean(framesPref),
		header:         s.GetString(headerPref),
		footer:         s.GetString(footerPref),
		titleTemplate:  s.GetString(titleTemplatePref),
		dualNames:      lexSettings.DualNames,
		parenMerge:     lexSettings.ParenMerge,
		sideParen:      lexSettings.SideParen,
		dualContd:      dualContdValue(lexSettings.DualContd),
	}
}

// writeTo puts the page setup in the settings s.
func (p pageSetup) writeTo(s *Settings) {
	s.SetString("page-size", p.paper)
	s.SetBoolean("include-title-page", p.titlePage)
	s.SetBoolean("fountain-scene-numbers", p.numberScenes && !p.noSceneNumbers)
	s.SetBoolean(noSceneNumbersPref, p.noSceneNumbers)
	s.SetBoolean(continuedsPref, p.continueds)
	s.SetBoolean("export-colors", p.colors)
	s.SetString("export-color-style", string(p.colorStyle))
	s.SetBoolean("export-color-block", p.colorBlock)
	s.SetBoolean("export-color-tint", p.colorTint)
	s.SetBoolean("export-color-patterns", p.colorPatterns)
	s.SetString("export-pagination", p.pagination)
	s.SetBoolean("export-revisions", p.revisions)
	s.SetBoolean(revisedOnlyPref, p.revisedOnly)
	s.SetBoolean("export-page-colours", p.pageColours)
	s.SetString(templatePref, strings.TrimSpace(p.template))
	s.SetBoolean(framesPref, p.frames)
	s.SetString(headerPref, strings.TrimSpace(p.header))
	s.SetString(footerPref, strings.TrimSpace(p.footer))
	s.SetString(titleTemplatePref, strings.TrimSpace(p.titleTemplate))
}

// pageSetupPref is the key changeSetting is given for a page setup's
// change (every key above at once): Preferences shows its line again.
const pageSetupPref = "page-setup"

// pageSetup is the window's page setup: the settings', with the script's
// own title page template (titlepage_choice.go) and its name once for a
// speech and its translation (dualnames_choice.go).
func (w *docFile) pageSetup() pageSetup {
	p := pageSetupOf(w.settings)
	p.titleTemplate = w.scriptTitleTemplate()
	p.dualNames = w.scriptDualNames()
	return p
}

// setPageSetup saves p and shows it everywhere: the ribbon's Scene
// Numbers and CONTINUEDs, Preferences, the other windows, the preview's
// pages (all of it inside changeSetting, which compares the page setup
// before with after: Accolade 0.20.0 took the name once in before it, and
// the preview never followed).
//
// The title page template is the script's (titlepage_choice.go): a new
// one chosen here becomes the script's, and the settings' default for
// new scripts unless only the script has that template. The name once
// likewise (dualnames_choice.go): changed, the script's and Lexington's
// settings' default.
func (w *MainWindow) setPageSetup(p pageSetup) {
	w.changeSetting(pageSetupPref, func(*Settings) {
		if err := w.storePageSetup(p); err != nil {
			showErrorDialog(err, w.fyneWindow)
		}
	})
	w.updateTitle() // a bundle's choices: changed
}

// storePageSetup keeps p: the script's own title page template and name
// once, Lexington's dual dialogue settings, the rest in the settings
// (writeTo). The window's Page Setup and Page tab, and a terminal's.
func (w *docFile) storePageSetup(p pageSetup) error {
	if key := strings.TrimSpace(p.titleTemplate); key != w.titleTemplate() { // (one not here shows as the standard one)
		w.chooseTitleTemplate(key)
		if _, mine := machineLex().TitlePage(key); !mine {
			p.titleTemplate = w.defaultTitleTemplate()
		}
	} else {
		p.titleTemplate = w.defaultTitleTemplate()
	}
	dualNames := lexSettings.DualNames // (the default as it is, unless changed)
	if p.dualNames != w.scriptDualNames() {
		w.chooseDualNames(p.dualNames)
		dualNames = p.dualNames
	}
	err := setDualDialogue(dualNames, p.parenMerge, p.sideParen, p.dualContd)
	if w.settings != nil {
		p.writeTo(w.settings)
		_ = w.settings.Save()
	}
	return err
}

// layoutJob is an export laid out as the page setup says, without what
// only an output has (revisions, a template, the part of the script):
// what the page counts and locks go by (reports, the schedule, locked
// pages), and what Print and Preview start from.
func (w *docFile) layoutJob() exportJob { return w.layoutJobOf(w.pageSetup()) }

func (w *docFile) layoutJobOf(p pageSetup) exportJob {
	conf := w.lex()
	conf.DualNames = p.dualNames // the script's (not a layer: Lexington's can only switch it on)
	return exportJob{
		format:         w.scriptFormatKey(),
		conf:           conf,
		page:           p.paper,
		omitTitlePage:  !p.titlePage,
		numberScenes:   p.numberScenes,
		noSceneNumbers: p.noSceneNumbers,
		colors:         p.colors,
		colorStyle:     p.colorStyle,
		colorBlock:     p.colorBlock,
		colorTint:      p.colorTint,
		colorPatterns:  p.colorPatterns,
		pagination:     p.pagination,
		scenes:         w.sceneHeaders(),
		language:       w.language,
		continueds:     p.continueds,
		header:         p.header,
		footer:         p.footer,
		includeFrom:    w.currentFile,
		titleTemplate:  w.validTitleTemplate(p.titleTemplate),
	}
}

// outputJob is the export of text as format (an export format's id;
// "html" for Print) with the page setup p: Export, Print and Preview
// PDF all make theirs here. part sets the part of the script (Export's
// filters) before the pages are matched to an issue's; nil for all of it.
func (w *docFile) outputJob(p pageSetup, format, text string, part func(*exportJob)) exportJob {
	return w.layersJob(p, format, text, part, true)
}

// writerJob is outputJob for the writer's version (stages_export.go):
// none of production's layers, which are the script's now, not the
// writer's draft's: no revision marks, locked pages, breakdown, nor
// scene numbers made for scenes without.
func (w *docFile) writerJob(p pageSetup, format, text string, part func(*exportJob)) exportJob {
	p.revisions, p.revisedOnly, p.numberScenes = false, false, false // (noSceneNumbers stays: the writer may not want them either)
	return w.layersJob(p, format, text, part, false)
}

// exportJobOf is an export of text as format with the page setup p, of
// the part of it part sets (nil all): the writer's version (version)
// laid out without production's layers (revision marks, locked pages,
// the breakdown, scene numbers), which belong to the script now; in mode
// (clean, or roundtrip: the zero mode, as every other job's).
func (w *docFile) exportJobOf(p pageSetup, format, version, text string, part func(*exportJob), mode writer.Mode) exportJob {
	var j exportJob
	if version == versionWriter {
		j = w.writerJob(p, format, text, part)
	} else {
		w.followNumbersIn(text, false) // the tags and strips with the scenes' numbers now
		j = w.outputJob(p, format, text, part)
	}
	if mode.Clean() {
		j.mode = mode
	}
	return j
}

// layersJob is outputJob, with production's layers or without.
func (w *docFile) layersJob(p pageSetup, format, text string, part func(*exportJob), layers bool) exportJob {
	j := w.layoutJobOf(p)
	j.page = w.paperOf(p.paper)
	a := pageSetupApplies(format, w.scriptIssued())
	if a.template {
		j.template = strings.TrimSpace(p.template)
	}
	if part != nil {
		part(&j)
	}
	switch {
	case !layers:
	case format == "pdf" && a.revisions && p.revisions:
		j = w.withRevisions(j, text, p.revisedOnly, p.pageColours)
	case (format == "fdx" || format == "fdr") && a.revisions && p.revisions:
		j = w.withAllRevisions(j, text)
	}
	if (format == "fdx" || format == "celtx") && layers { // the scenes' lengths, and the breakdown's tags
		j = w.withBreakdown(j, text, format)
	}
	if format == "pdf" && layers { // in the pages its revision prints against
		j = w.withIssuedPages(j, text)
	}
	if (format == "pdf" || format == "fdx") && layers { // Rigid: the official line's pages, the block's gone
		j = w.withOfficialPages(j, text)
	}
	if format == "pdf" && p.frames {
		j.pictures = w.framePictures(text)
	}
	if p.titlePage {
		j.titlePictures = w.titlePictures(text, j)
	}
	return j
}

// paperOf is the paper's name for Lexington: the setting's, or the
// script format's for "".
func (w *docFile) paperOf(paper string) string {
	if paper == "" {
		return w.lex().format(w.scriptFormatKey()).Page
	}
	return strings.ToLower(paper)
}

// pageApplies is what of the page setup a format uses.
type pageApplies struct {
	scriptFormat bool // the script format's layout
	paper        bool
	template     bool
	script       bool // title page, scene numbers, colours, page breaks: what Lexington lays out
	continueds   bool
	revisions    bool // the marks (PDF, FDX), once issued
	revisedPages bool // revised pages only, the pages' colours (PDF)
}

// none reports whether nothing of the page setup applies.
func (a pageApplies) none() bool { return a == pageApplies{} }

// pageSetupApplies is what format (an export format's id or label,
// "print" for Print) uses of the page setup; issued: the script has an
// issue, so its revisions print.
func pageSetupApplies(format string, issued bool) pageApplies {
	if format == printFormat {
		format = "html"
	}
	f := exportFormatByLabel(format)
	var a pageApplies
	if !f.lexington {
		return a // the text as it is
	}
	a.script = true
	switch f.id {
	case "pdf", "html", "docx", "odt", "latex", "htmlpdf", "latexpdf", "fdx", "fdr":
		a.scriptFormat = true // (Final Draft's element settings: Lexington's FDXWriter.Elements, FDRWriter.Elements)
	}
	switch f.id {
	case "pdf", "docx", "odt":
		a.paper = true
	}
	switch f.id {
	case "fdx", "latex", "latexpdf":
		a.template = true
	}
	a.continueds = f.id == "pdf"
	a.revisions = issued && (f.id == "pdf" || f.id == "fdx" || f.id == "fdr")
	a.revisedPages = issued && f.id == "pdf"
	return a
}

// printFormat is Print's place among the formats Page Setup shows the
// settings of: the HTML the browser prints.
const printFormat = "print"

// pageFormats are the formats Page Setup can show the settings of: Print
// first, then the export formats (ids).
func pageFormats() []string {
	ids := []string{printFormat}
	for _, f := range exportFormatList() {
		ids = append(ids, f.id)
	}
	return ids
}

// pageFormatLabel is a format's name in Page Setup's list.
func pageFormatLabel(id string) string {
	if id == printFormat {
		return T("Print (File > Print…)")
	}
	return exportFormatByLabel(id).label
}

// pageFormatID is the format a label of Page Setup's list names.
func pageFormatID(label string) string {
	if label == pageFormatLabel(printFormat) {
		return printFormat
	}
	return exportFormatByLabel(label).id
}

// pageSummary is the page setup p in a line, as format uses it: Export,
// Print and Preview show it beside Page Setup….
func (w *MainWindow) pageSummary(p pageSetup, format string) string {
	a := pageSetupApplies(format, w.scriptIssued())
	if a.none() {
		return T("The script's text as it is: no page setup.")
	}
	var parts []string
	if a.scriptFormat {
		parts = append(parts, w.lex().format(w.scriptFormatKey()).Name)
	}
	if a.paper {
		if p.paper == "" {
			parts = append(parts, T("%s (the format's)", paperName(w.paperOf(""))))
		} else {
			parts = append(parts, paperName(p.paper))
		}
	}
	if a.script {
		if p.titlePage {
			if k := w.validTitleTemplate(p.titleTemplate); k != "" {
				parts = append(parts, T("title page: %s", strings.ToLower(w.lex().TitlePageName(k))))
			} else {
				parts = append(parts, T("title page"))
			}
		} else {
			parts = append(parts, T("no title page"))
		}
		if p.noSceneNumbers {
			parts = append(parts, T("no scene numbers"))
		} else if p.numberScenes {
			parts = append(parts, T("scenes numbered"))
		}
		if p.colors {
			parts = append(parts, "colours: "+strings.ToLower(colorStyleLabel(string(p.colorStyle))))
		}
		if p.pagination != "" {
			parts = append(parts, T("page breaks: %s", strings.ToLower(strings.TrimSuffix(paginationLabel(p.pagination), ":"))))
		}
		if h, f := w.pageTexts(p); h != "" || f != "" {
			parts = append(parts, T("header and footer"))
		}
	}
	if a.continueds && p.continueds {
		parts = append(parts, T("CONTINUEDs"))
	}
	if a.continueds && p.frames {
		parts = append(parts, T("storyboard frames"))
	}
	if a.continueds && p.dualNames {
		parts = append(parts, T("translations under one name"))
	}
	if a.revisions && p.revisions {
		r := T("revision marks")
		if a.revisedPages && p.revisedOnly {
			r += T(", revised pages only")
		}
		if a.revisedPages && p.pageColours {
			r += T(", on their colour's paper")
		}
		parts = append(parts, r)
	}
	if a.template && strings.TrimSpace(p.template) != "" {
		parts = append(parts, "template "+filepath.Base(strings.TrimSpace(p.template)))
	}
	if w.textEditor != nil && pageLockOf(w.textEditor.Text()) != nil && (format == "pdf" || format == "fdx") {
		parts = append(parts, T("pages locked"))
	}
	s := []rune(strings.Join(parts, " · "))
	return strings.ToUpper(string(s[:1])) + string(s[1:]) + "."
}

// paperName is a paper's name as people write it.
func paperName(p string) string {
	switch strings.ToLower(p) {
	case "a4":
		return "A4"
	case "a5":
		return "A5"
	case "letter", "":
		return T("Letter")
	}
	return p
}

// pageSetupLine is the line Export, Print, Preview and Preferences show:
// the page setup as format (given by the caller, as it is then) uses it,
// and Page Setup… opening it for that format; changed runs after a change
// in it. refresh shows the line again.
type pageSetupLine struct {
	w       *MainWindow
	box     fyne.CanvasObject
	summary *bidiLabel
	button  *widget.Button
	format  func() string
	changed func()
	setup   func() pageSetup // the page setup shown, if not the window's (Export's revised pages)
	// markdown tells whether the line is a Markdown document's (the
	// window's mode; the Live Preview's: the main editor's document)
	markdown func() bool
}

func (w *MainWindow) newPageSetupLine(format func() string, changed func()) *pageSetupLine {
	l := &pageSetupLine{w: w, format: format, changed: changed, markdown: func() bool { return w.markdown }}
	l.summary = wrappedLabel("")
	l.button = widget.NewButtonWithIcon(T("Page Setup…"), theme.DocumentIcon(), func() {
		done := func() {
			l.refresh()
			if l.changed != nil {
				l.changed()
			}
		}
		if l.markdown() {
			w.showMarkdownPageSetup(done)
		} else {
			w.showPageSetup(l.format(), done)
		}
	})
	l.box = border(nil, nil, nil, container.NewVBox(l.button), l.summary)
	if c := w.fyneWindow.Canvas().Size(); c.Width > 0 && c.Width < 600 { // a phone: the button under the line
		l.box = container.NewVBox(l.summary, hbox(l.button))
	}
	l.refresh()
	return l
}

func (l *pageSetupLine) refresh() {
	if l.markdown() {
		l.summary.SetText(l.w.markdownPageSummary())
		return
	}
	p := l.w.pageSetup()
	if l.setup != nil {
		p = l.setup()
	}
	l.summary.SetText(l.w.pageSummary(p, l.format()))
}

// The dialog.

// pageSetupDlg is File > Page Setup…: the page setup, the settings shown
// those the format chosen at its top uses (the caller's: Export's
// format, Print, Preview's PDF).
type pageSetupDlg struct {
	w    *MainWindow
	d    *dialog.CustomDialog
	done func() // after OK

	formatSelect *widget.Select // whose settings show
	box          *fyne.Container
	scroll       *container.Scroll
	note         *bidiLabel // what the format does with none, or a lock

	scriptFormat  *formatPicker // (format_local.go)
	paperSelect   *widget.Select
	templateEntry *widget.Entry

	includeTitlePageCheck *widget.Check
	titleTemplateSelect   *widget.Select // the title page's template
	sceneNumbersSelect    *widget.Select
	continuedsCheck       *widget.Check
	framesCheck           *widget.Check
	colorsCheck           *widget.Check
	colorStyleSelect      *widget.Select
	colorOptions          *fyne.Container
	colorBlockCheck       *widget.Check // with marker, background or text
	colorTintCheck        *widget.Check // with the line
	colorPatternsCheck    *widget.Check // with the line

	paginationSelect                                 *widget.Select
	paginationKeep, paginationWidows, paginationMore *widget.Check
	paginationBox                                    fyne.CanvasObject

	revisionsCheck, revisedOnlyCheck, pageColoursCheck *widget.Check

	// a speech and its translation side by side (export_dual.go)
	dualNamesCheck   *widget.Check
	parenMergeSelect *widget.Select
	sideParenCheck   *widget.Check
	dualContdSelect  *widget.Select
	dualBox          fyne.CanvasObject

	// the header and footer (Highland's {{HEADER: …}}, {{FOOTER: …}}): the
	// script's own when it has them (headerOwn), else the settings'
	headerEntry, footerEntry *widget.Entry
	headerOwn, footerOwn     bool
	headerBox                fyne.CanvasObject
	pageTextNote             *bidiLabel
}

// showPageSetup opens Page Setup with format's settings (an export
// format's id, printFormat; "" the export's); done runs after OK.
func (w *MainWindow) showPageSetup(format string, done func()) *pageSetupDlg {
	if w.markdown {
		w.showMarkdownPageSetup(done)
		return nil
	}
	p := w.newPageSetup(format, done)
	p.d.Show()
	return p
}

// newPageSetup is the dialog, not shown.
func (w *MainWindow) newPageSetup(format string, done func()) *pageSetupDlg {
	if format == "" {
		format = exportFormatByLabel(w.settings.GetString("export-format")).id
	}
	p := &pageSetupDlg{w: w, done: done}
	var labels []string
	for _, id := range pageFormats() {
		labels = append(labels, pageFormatLabel(id))
	}
	p.formatSelect = widget.NewSelect(trAll(labels), func(string) { p.show() })
	p.note = wrappedLabel("")
	p.note.Importance = widget.LowImportance

	p.scriptFormat = w.newFormatPicker(w.lex, w.scriptFormatKey(), false, func(string) { p.enable() })
	p.paperSelect = widget.NewSelect(trAll(documentPages), nil)
	p.templateEntry = widget.NewEntry()
	p.templateEntry.SetPlaceHolder(T("Lexington's own"))
	fyne.SetAccessibleLabel(p.templateEntry, T("Template"))

	p.includeTitlePageCheck = widget.NewCheck(T("Title page"), func(bool) { p.enable() })
	p.titleTemplateSelect = w.newTitleTemplateSelect(nil)
	var numberLabels []string
	for _, o := range sceneNumberChoices {
		numberLabels = append(numberLabels, T(o.label))
	}
	p.sceneNumbersSelect = widget.NewSelect(numberLabels, nil)
	p.continuedsCheck = widget.NewCheck(T("CONTINUED where a scene breaks"), nil)
	p.framesCheck = widget.NewCheck(T("Print storyboard frames ([[board: …]]) under their lines"), nil)
	p.colorsCheck = widget.NewCheck(T("Colours: headings in their notes' colours"), func(bool) { p.enable() })
	var styles []string
	for _, s := range colorStyles {
		styles = append(styles, s.label)
	}
	p.colorStyleSelect = widget.NewSelect(trAll(styles), func(string) { p.enable() })
	p.colorBlockCheck = widget.NewCheck(T("Whole block, not only the heading"), nil)
	p.colorTintCheck = widget.NewCheck(T("Tint the block"), nil)
	p.colorPatternsCheck = widget.NewCheck(T("Patterns on the line (colour blindness)"), nil)
	p.colorOptions = container.NewVBox(labelled(T("Style:"), p.colorStyleSelect),
		p.colorBlockCheck, p.colorTintCheck, p.colorPatternsCheck)
	p.paginationBox = p.paginationWidgets()
	p.revisionsCheck = widget.NewCheck(T("Revision marks (* and the page's header)"), func(bool) { p.enable() })
	p.revisedOnlyCheck = widget.NewCheck(T("Only the pages with a change"), nil)
	p.pageColoursCheck = widget.NewCheck(T("Changed pages on their colour's paper"), nil)

	p.headerEntry, p.footerEntry = widget.NewEntry(), widget.NewEntry()
	p.headerEntry.SetPlaceHolder(T("The page number, top right"))
	p.footerEntry.SetPlaceHolder(T("None"))
	fyne.SetAccessibleLabel(p.headerEntry, T("Header"))
	fyne.SetAccessibleLabel(p.footerEntry, T("Footer"))
	p.headerBox = p.pageTextWidgets()
	p.dualBox = p.dualWidgets()
	p.load(w.pageSetup())
	p.box = container.NewVBox()
	p.formatSelect.SetSelected(T(pageFormatLabel(format)))

	intro := wrappedLabel(T("How the script prints: Export, Print and Preview PDF all use these."))
	top := container.NewVBox(intro, labelled(T("Settings for:"), p.formatSelect), widget.NewSeparator())
	cancel := widget.NewButton(T("Cancel"), func() { p.d.Hide() })
	defaults := widget.NewButton(T("Defaults"), p.defaults)
	ok := widget.NewButton(T("OK"), p.ok)
	ok.Importance = widget.HighImportance
	p.scroll = container.NewVScroll(container.NewVBox(top, p.box, p.note))
	p.d = dialog.NewCustomWithoutButtons(T("Page Setup"), border(nil, w.dialogButtons(cancel, defaults, ok), nil, nil, p.scroll), w.fyneWindow)
	p.d.Resize(fitDialog(w.fyneWindow, 600, 640))
	p.d.SetOnEscape(p.d.Hide)
	return p
}

// format is the format whose settings show.
func (p *pageSetupDlg) format() string { return pageFormatID(fromUI(p.formatSelect.Selected)) }

// show shows the settings the format uses, and only those (as the Export
// dialog did).
func (p *pageSetupDlg) show() {
	if p.box == nil {
		return
	}
	a := pageSetupApplies(p.format(), p.w.scriptIssued())
	var objs []fyne.CanvasObject
	if a.scriptFormat {
		objs = append(objs, labelled(T("Script format:"), p.scriptFormat.button))
	}
	if a.paper {
		objs = append(objs, labelled(T("Paper:"), p.paperSelect))
	}
	if a.script {
		objs = append(objs, p.includeTitlePageCheck, labelled(T("Title page:"), p.titleTemplateSelect), labelled(T("Scene numbers:"), p.sceneNumbersSelect))
	}
	if a.continueds { // (the PDF's)
		objs = append(objs, p.continuedsCheck, p.framesCheck, p.dualBox)
	}
	if a.script {
		objs = append(objs, p.colorsCheck, p.colorOptions, p.paginationBox, p.headerBox)
	}
	if a.revisions {
		objs = append(objs, p.revisionsCheck)
	}
	if a.revisedPages {
		objs = append(objs, p.revisedOnlyCheck, p.pageColoursCheck)
	}
	if a.template {
		objs = append(objs, labelled(T("Template:"), p.templateEntry))
	}
	p.box.Objects = objs
	note := ""
	switch {
	case a.none():
		note = T("The script's text as it is: no page setup applies to it.")
	case (p.format() == "pdf" || p.format() == "fdx") && pageLockOf(p.w.textEditor.Text()) != nil:
		note = T("The pages are locked (Production > Lock Pages): the whole script prints in the lock's format, page breaks and CONTINUEDs; the rest is as set here.")
	}
	p.note.SetText(note)
	setVisible(p.note, note != "")
	p.enable()
	p.box.Refresh()
}

// enable lets what goes with another setting be chosen with it.
func (p *pageSetupDlg) enable() {
	if p.revisedOnlyCheck == nil || p.paginationMore == nil {
		return
	}
	on := func(o fyne.Disableable, yes bool) {
		if yes {
			o.Enable()
		} else {
			o.Disable()
		}
	}
	colors := p.colorsCheck.Checked
	style := p.chosenColorStyle()
	on(p.colorStyleSelect, colors)
	on(p.colorBlockCheck, colors && (style == lex.ColorMarker || style == lex.ColorBackground || style == lex.ColorText))
	on(p.colorTintCheck, colors && style == lex.ColorLine)
	on(p.colorPatternsCheck, colors && style == lex.ColorLine)
	some := fromUI(p.paginationSelect.Selected) == paginationChoices[3].label
	for _, o := range []fyne.Disableable{p.paginationKeep, p.paginationWidows, p.paginationMore} {
		on(o, some)
	}
	on(p.titleTemplateSelect, p.includeTitlePageCheck.Checked)
	on(p.revisedOnlyCheck, p.revisionsCheck.Checked)
	on(p.pageColoursCheck, p.revisionsCheck.Checked)
}

// load shows the page setup s.
func (p *pageSetupDlg) load(s pageSetup) {
	p.paperSelect.SetSelected(T(documentPageLabel(s.paper)))
	p.includeTitlePageCheck.SetChecked(s.titlePage)
	p.w.selectTitleTemplate(p.titleTemplateSelect, s.titleTemplate)
	for _, o := range sceneNumberChoices {
		if o.value == s.sceneNumbers() {
			p.sceneNumbersSelect.SetSelected(T(o.label))
		}
	}
	p.continuedsCheck.SetChecked(s.continueds)
	p.colorsCheck.SetChecked(s.colors)
	p.colorStyleSelect.SetSelected(T(colorStyleLabel(string(s.colorStyle))))
	p.colorBlockCheck.SetChecked(s.colorBlock)
	p.colorTintCheck.SetChecked(s.colorTint)
	p.colorPatternsCheck.SetChecked(s.colorPatterns)
	p.setPagination(s.pagination)
	p.revisionsCheck.SetChecked(s.revisions)
	p.revisedOnlyCheck.SetChecked(s.revisedOnly)
	p.pageColoursCheck.SetChecked(s.pageColours)
	p.templateEntry.SetText(s.template)
	p.framesCheck.SetChecked(s.frames)
	p.dualNamesCheck.SetChecked(s.dualNames)
	p.parenMergeSelect.SetSelected(T(parenMergeLabel(s.parenMerge)))
	p.sideParenCheck.SetChecked(s.sideParen)
	p.dualContdSelect.SetSelected(T(dualContdLabel(s.dualContd)))
	p.loadPageTexts(s)
	p.enable()
}

// chosenSceneNumbers is the scene numbers' choice, a sceneNumberChoices value.
func (p *pageSetupDlg) chosenSceneNumbers() string {
	for _, o := range sceneNumberChoices {
		if T(o.label) == p.sceneNumbersSelect.Selected {
			return o.value
		}
	}
	return ""
}

// chosen is the page setup as the dialog shows it.
func (p *pageSetupDlg) chosen() pageSetup {
	return pageSetup{
		paper:          chosenPaper(fromUI(p.paperSelect.Selected)),
		titlePage:      p.includeTitlePageCheck.Checked,
		numberScenes:   p.chosenSceneNumbers() == "all",
		noSceneNumbers: p.chosenSceneNumbers() == "none",
		continueds:     p.continuedsCheck.Checked,
		colors:         p.colorsCheck.Checked,
		colorStyle:     p.chosenColorStyle(),
		colorBlock:     p.colorBlockCheck.Checked,
		colorTint:      p.colorTintCheck.Checked,
		colorPatterns:  p.colorPatternsCheck.Checked,
		pagination:     p.chosenPagination(),
		revisions:      p.revisionsCheck.Checked,
		revisedOnly:    p.revisedOnlyCheck.Checked,
		pageColours:    p.pageColoursCheck.Checked,
		template:       strings.TrimSpace(p.templateEntry.Text),
		frames:         p.framesCheck.Checked,
		header:         p.settingText(p.headerEntry, p.headerOwn, headerPref),
		footer:         p.settingText(p.footerEntry, p.footerOwn, footerPref),
		titleTemplate:  p.w.chosenTitleTemplate(p.titleTemplateSelect),
		dualNames:      p.dualNamesCheck.Checked,
		parenMerge:     p.chosenParenMerge(),
		sideParen:      p.sideParenCheck.Checked,
		dualContd:      p.chosenDualContd(),
	}
}

// defaults shows the page setup as it starts (saved with OK).
func (p *pageSetupDlg) defaults() { p.load(defaultPageSetup()) }

// defaultPageSetup is the page setup as it starts: Page Setup's Defaults,
// the window's and a terminal's.
func defaultPageSetup() pageSetup {
	s := &Settings{data: map[string]interface{}{}}
	s.loadDefaults()
	d := pageSetupOf(s)
	d.dualNames, d.parenMerge, d.sideParen, d.dualContd = false, "", false, "" // (Lexington's settings: off by default)
	return d
}

// ok saves the page setup and the script format, if another.
func (p *pageSetupDlg) ok() {
	w := p.w
	if key := p.scriptFormat.key; key != w.scriptFormatKey() {
		w.chooseScriptFormat(key)
	}
	w.setPageSetup(p.chosen())
	p.savePageTexts()
	p.d.Hide()
	if p.done != nil {
		p.done()
	}
}

// documentPages are the paper choices for PDF, DOCX and ODT; the first
// is the script format's suggestion (A5 for a musical), else Letter.
var documentPages = []string{TL("Script format's"), TL("Letter"), "A4", "A5"}

// documentPageLabel is the choice for a "page-size" setting.
func documentPageLabel(name string) string {
	for _, l := range documentPages[1:] {
		if strings.EqualFold(l, name) {
			return l
		}
	}
	return documentPages[0]
}

// chosenPaper is the "page-size" setting for a choice ("" for the script
// format's).
func chosenPaper(choice string) string {
	if choice == documentPages[0] || choice == "" {
		return ""
	}
	return strings.ToLower(choice)
}

// colorStyles are how colors can show (Lexington's color styles).
var colorStyles = []struct {
	label string
	style lex.ColorStyle
}{
	{TL("Line in the margin"), lex.ColorLine},
	{TL("Marker"), lex.ColorMarker},
	{TL("Background"), lex.ColorBackground},
	{TL("Text color"), lex.ColorText},
}

// colorStyleLabel is the choice for an "export-color-style" setting (a
// line in the margin for one it does not know).
func colorStyleLabel(name string) string {
	for _, s := range colorStyles {
		if string(s.style) == name {
			return s.label
		}
	}
	return colorStyles[0].label
}

// chosenColorStyle is the color style chosen.
func (p *pageSetupDlg) chosenColorStyle() lex.ColorStyle {
	for _, s := range colorStyles {
		if s.label == fromUI(p.colorStyleSelect.Selected) {
			return s.style
		}
	}
	return lex.ColorLine
}

// The page setup's own commands.

// pageSetupCommand is File > Page Setup….
func pageSetupCommand() *command {
	return &command{id: "file.pageSetup", label: "Page Setup…", tip: "How the script prints: paper, title page, numbers, colours…",
		mdTip: "How the document prints: paper, title page", icon: theme.DocumentIcon,
		run: func(w *MainWindow) { w.showPageSetup("", nil) }}
}

// Print and Preview PDF: each says the page setup it prints with, Page
// Setup… beside it.

// showPrint is File > Print…: the page setup's line, then the browser's
// print dialog (printScript, printMarkdown).
func (w *MainWindow) showPrint() *dialog.CustomDialog {
	run := w.printScript
	if w.markdown {
		run = w.printMarkdown
	}
	line := w.newPageSetupLine(func() string { return printFormat }, nil)
	about := wrappedLabel(T("The browser's print dialog opens: choose a printer there, or Save as PDF."))
	var d *dialog.CustomDialog
	cancel := widget.NewButton(T("Cancel"), func() { d.Hide() })
	print := widget.NewButtonWithIcon(T("Print"), theme.DocumentPrintIcon(), func() {
		d.Hide()
		run()
	})
	print.Importance = widget.HighImportance
	d = dialog.NewCustomWithoutButtons(T("Print"), border(nil, w.dialogButtons(cancel, print), nil, nil,
		container.NewVBox(about, line.box)), w.fyneWindow)
	d.Resize(fitDialog(w.fyneWindow, 540, 240))
	d.SetOnEscape(d.Hide)
	d.Show()
	w.fyneWindow.Canvas().Focus(print) // Space prints
	return d
}

// previewSetup is Preview PDF's page setup line, over its pages (a
// change in Page Setup makes them again).
type previewSetup struct {
	line *pageSetupLine
}
