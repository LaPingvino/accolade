// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/cite"
	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/editor/syntax"
	"github.com/LaPingvino/accolade/internal/images"
	"github.com/LaPingvino/accolade/internal/prose"
)

// Markdown mode (docs/ADAPTATION.md, step 1): a .md file opens with
// Markdown's colours, an outline of its headings and a preview of it as
// prose. The screenplay's own tools (elements, completion, the title page,
// the export formats, cards and colours) are left out; search, vim, notes,
// autosave and editing together are the same.

// markdownColumns is how wide the editor's column is for prose.
const markdownColumns = 72

// kindOfName tells from a file's name whether it is Markdown; known is
// false when its name does not say (no extension, an unknown one).
func kindOfName(name string) (markdown, known bool) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown":
		return true, true
	case ".fountain", ".spmd", ".txt", ".fdx", ".pdf", ".highland", ".accolade", ".opml":
		return false, true
	}
	if _, ok := otherFormat(name); ok {
		return false, true
	}
	if _, ok := lexSettings.ExtensionLanguage(name); ok {
		return false, true
	}
	return false, false
}

// baseOpenExtensions are the files Open offers (the browser's file picker
// too). A bundle folder is a folder: Open goes into it and opens its text
// (bundleOf), or Open Bundle Folder… opens it; a .textbundle that is a
// zip is a file like a .textpack. An outline (.opml, from Workflowy,
// OmniOutliner…) opens as a script's sections and synopses (outline_io.go).
var baseOpenExtensions = append([]string{".fountain", ".spmd", ".txt", ".md", ".markdown", ".highland", ".accolade", ".textpack", ".textbundle", ".fdx", ".pdf"},
	append(otherFormatExts(), ".opml", ".toml")...)

// openExtensions are baseOpenExtensions and the languages' own
// ([Extensions]: .hekaya).
func openExtensions() []string {
	out := slices.Clone(baseOpenExtensions)
	for _, t := range langTypes() {
		out = append(out, t.ext)
	}
	return out
}

func isMarkdownFile(name string) bool {
	md, _ := kindOfName(name)
	return md
}

// modeFromName makes the window's mode the one a file's name says, if it
// says one.
func (w *MainWindow) modeFromName(name string) {
	if md, ok := kindOfName(name); ok {
		w.setMarkdown(md)
	}
}

// untitledName is what a document without a name is saved as.
func (w *MainWindow) untitledName() string {
	if w != nil && w.markdown {
		return "untitled.md"
	}
	return "untitled.fountain"
}

// setMarkdown switches the window between a screenplay and a Markdown
// document: the editor's colours and layout, the toolbar, the menu, the
// outline and the status bar.
func (w *MainWindow) setMarkdown(on bool) {
	// the views follow at the end (state.go)
	defer w.scriptChange()()
	if w.markdown == on {
		return
	}
	w.leaveDocs() // another kind of document: the script back in the main editor (document.go)
	w.markdown = on
	w.textEditor.Markdown = on
	if on {
		w.hideLooseNotice() // a document, no screenplay
	}
	w.applyScriptFormat() // the screenplay's columns, or none
	if w.headerBar != nil {
		w.headerBar.setMarkdown(on)
	}
	w.middlePrune() // the cards are a screenplay's scenes (middle.go)
	if !on {
		w.previewVisible = false // a screenplay's preview is a PDF
	}
	w.refreshMenu()
	text := w.textEditor.Text()
	w.dock.edited(text)
	if w.help != nil {
		w.help.fillPicker() // the cheat sheets in the mode's order
	}
	w.relayout()
	w.shareMeta("markdown", strconv.FormatBool(on))
}

// NewMarkdownFile starts a Markdown document, asking first if the one
// open has unsaved changes.
func (w *MainWindow) NewMarkdownFile() {
	w.hideOpenedAs()
	create := func() {
		defer w.scriptChange()()
		w.newDocument()
		w.cancelAutoSave()
		w.forgetUnsavedSource()
		w.setMarkdown(true)
		w.format = fileFormat{}
		w.textEditor.SetText(T("# Untitled\n\n"))
		w.textEditor.SetCursorOffset(len([]rune(w.textEditor.Text())))
		w.currentFile, w.suggestedName, w.suggestedForm = "", "", notBundle
		w.plainBundle = ""
		w.setBundle(nil)
		w.setCarried(nil, "")
		w.hasChanges = false
	}
	if !w.hasChanges {
		create()
		return
	}
	dialog.ShowConfirm(T("Unsaved Changes"), T("You have unsaved changes. Create a new file anyway?"),
		func(ok bool) {
			if ok {
				create()
			}
		}, w.fyneWindow)
}

// outlineItems are the outline of the window's document: a screenplay's
// sections and scenes, or a Markdown document's headings.
func (w *MainWindow) outlineItems(text string) []outlineItem {
	if w.markdown {
		return markdownOutline(text)
	}
	return outlineOf(text, w.sceneStarts())
}

// markdownOutline is a Markdown text's headings, as sections.
func markdownOutline(text string) []outlineItem {
	var items []outlineItem
	for _, h := range syntax.MarkdownHeadings(strings.Split(text, "\n")) {
		items = append(items, outlineItem{Line: h.Line, Text: h.Text, Level: h.Level})
	}
	return items
}

// markdownStats is markdownStats(text) for the status bar, counted once
// for a text (the bar asks on each cursor move and edit, several times a
// key) and not on every key: counting a novel's words classifies all its
// lines, a fifth of a key's cost (docs/COLLAB.md, step 8). Once the text
// of the one counted (of: its document, or the script's editor) has
// changed, the last count stands and stale is true: the bar counts
// again once typing pauses (countPending). Another one, or none counted
// yet, is counted at once.
func (w *MainWindow) markdownStats(of any, text string) (out string, stale bool) {
	c := &w.mdCounted
	switch {
	case c.ok && c.of == of && sameString(c.text, text):
	case c.ok && c.of == of && !w.countNow:
		return c.out, true
	default:
		c.of, c.text, c.out, c.ok = of, text, markdownStats(text), true
	}
	return c.out, false
}

// countPending counts the status bar's words again once typing pauses
// (followPause, as the source pane follows it).
func (w *MainWindow) countPending() {
	w.debounce(&w.countTimer, followPause, func() {
		w.countNow = true
		w.updateStatusBar()
		w.countNow = false
	})
}

// countsNow brings the status bar's counts up to the text at once, a
// count put off by typing with them: the file is being saved or exported.
func (w *MainWindow) countsNow() {
	if w.countTimer == nil {
		return
	}
	cancel(&w.countTimer)
	w.countNow = true
	w.updateStatusBar()
	w.countNow = false
}

// markdownStats is the status bar's text for a Markdown document: its
// words (the front matter, code and comments left out) and its pages, at
// a manuscript's 250 words a page.
func markdownStats(text string) string {
	lines := strings.Split(text, "\n")
	words := 0
	for i, k := range syntax.ClassifyMarkdown(lines) {
		switch k {
		case syntax.Action, syntax.MdHeading, syntax.MdQuote, syntax.MdListItem:
			words += countWordsIn(lines[i])
		}
	}
	s := TN(words, "%d word", "%d words")
	if words > 0 {
		s += " · ~" + TN((words+249)/250, "%d page", "%d pages")
	}
	return s
}

// markdownNames are Markdown's kinds of line in the status bar.
var markdownNames = map[syntax.Kind]string{
	syntax.Action: TL("Text"), syntax.Empty: TL("Empty"), syntax.MdHeading: TL("Heading"),
	syntax.MdQuote: TL("Quote"), syntax.MdListItem: TL("List"), syntax.MdCode: TL("Code"),
	syntax.MdCodeFence: TL("Code"), syntax.MdRule: TL("Break"), syntax.MdFrontMatter: TL("Front Matter"),
	syntax.MdComment: TL("Comment"),
}

// listMarker is a list item's or quote's mark, with the spaces around it:
// "- ", "  2. ", "> ".
var listMarker = regexp.MustCompile(`^(\s*)(?:([-+*]|\d{1,9}[.)])|>)(\s+|$)`)

// continueList handles Enter at the end of a list item or quote: the next
// line starts with its mark (a number one up); on an item with nothing in
// it, the mark goes and the list ends. It reports false for other lines.
func continueList(e *editor.ScriptEditor) bool {
	if e.SelectedText() != "" {
		return false
	}
	text := []rune(e.Text())
	cursor := e.CursorOffset()
	start, end := lineBounds(text, cursor)
	line := string(text[start:end])
	m := listMarker.FindStringSubmatch(line)
	if cursor != end || m == nil {
		return false
	}
	if strings.TrimSpace(line[len(m[0]):]) == "" { // an empty item: the list ends
		e.Edit(func(b *buffer.Buffer) { b.Replace(start, end, "") })
		return true
	}
	next := m[0]
	if n, err := strconv.Atoi(strings.TrimRight(m[2], ".)")); err == nil && m[2] != "" {
		next = m[1] + strconv.Itoa(n+1) + m[2][len(m[2])-1:] + m[3]
	}
	e.Edit(func(b *buffer.Buffer) { b.Insert("\n" + next) })
	return true
}

// markdownBody is the part of a Markdown document that is shown and
// printed: without the front matter, the character list and the notes
// block.
func markdownBody(text string) string {
	text = text[:markdownEndByte(text)]
	lines := strings.Split(text, "\n")
	kinds := syntax.ClassifyMarkdown(lines)
	i := 0
	for i < len(kinds) && kinds[i] == syntax.MdFrontMatter {
		i++
	}
	return strings.Join(lines[i:], "\n")
}

// previewPanel shows a Markdown document as formatted prose beside the
// editor (View > Live Preview), following the text as it is written; or,
// with Pages, the document's PDF as Accolade writes it, in a page view.
type previewPanel struct {
	text  *widget.RichText
	box   fyne.CanvasObject
	width fyne.CanvasObject
	w     *MainWindow    // the window whose page setup it shows (withPageSetup); nil: none
	line  *pageSetupLine // its line, at the top
	mode  *widget.RadioGroup
	pages *mdPages // the Pages' view, made when first shown
	last  string   // the text shown
	of    docKey   // the document it is of (state.go)
}

// previewPagesPref keeps whether the Live Preview shows the pages.
const previewPagesPref = "markdown-preview-pages"

const (
	previewText  = "Text"
	previewPages = "Pages"
)

func newPreviewPanel() *previewPanel {
	p := &previewPanel{text: widget.NewRichText()}
	p.text.Wrapping = fyne.TextWrapWord
	fyne.SetAccessibleLabel(p.text, T("Live Preview"))
	width := canvas.NewRectangle(color.Transparent) // a nil colour crashes the painter
	width.SetMinSize(fyne.NewSize(320, 0))
	p.width = width
	p.box = p.layout()
	return p
}

// showsPages tells whether the preview shows the PDF's pages.
func (p *previewPanel) showsPages() bool {
	return p.mode != nil && fromUI(p.mode.Selected) == previewPages
}

// layout is the pane: its heading (Text or Pages beside it), the page
// setup's line, the text or the pages.
func (p *previewPanel) layout() fyne.CanvasObject {
	var top fyne.CanvasObject = widget.NewLabelWithStyle(T("Live Preview"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	if p.w != nil {
		if p.mode == nil {
			p.mode = widget.NewRadioGroup(trAll([]string{previewText, previewPages}), nil)
			p.mode.Horizontal = true
			p.mode.Required = true
			p.mode.Selected = T(previewText)
			if p.w.settings != nil && p.w.settings.GetBoolean(previewPagesPref) {
				p.mode.Selected = T(previewPages)
			}
			p.mode.OnChanged = func(string) { p.modeChanged() }
		}
		top = container.NewBorder(nil, nil, nil, p.mode, top)
	}
	if p.line != nil {
		top = container.NewVBox(top, p.line.box)
	}
	if p.w != nil && p.w.ribbonOn() { // the Preview tab has it
		top = nil
	}
	var body fyne.CanvasObject = container.NewVScroll(p.text)
	if p.showsPages() {
		if p.pages == nil {
			p.pages = newMDPages(p.w)
		}
		body = p.pages.view
	}
	return container.NewStack(p.width, container.NewBorder(top, nil, nil, nil, body))
}

// modeChanged shows the text or the pages, as chosen (and keeps it).
func (p *previewPanel) modeChanged() {
	if p.w == nil {
		return
	}
	if p.w.settings != nil {
		p.w.settings.SetBoolean(previewPagesPref, p.showsPages())
		_ = p.w.settings.Save()
	}
	if !p.showsPages() && p.pages != nil {
		p.pages.stop()
	}
	p.box = p.layout()
	p.update(p.last)
	p.w.relayout()
	p.w.ribbonRefresh()
}

// update shows text; a table as lines, not in a scroller of its own that
// would catch a drag meant for the preview's (source_rows.go). The pages
// are made again a moment after the typing stops.
func (p *previewPanel) update(text string) {
	p.last = text
	if p.showsPages() && p.pages != nil {
		p.line.refresh()
		p.pages.view.setStale(true)
		if p.w.followEdits() || p.pages.view.d == nil {
			p.pages.update(text)
		}
		return
	}
	var pics *images.Loader
	var lib *cite.Library
	if p.w != nil {
		pics, lib = p.w.pictures(), p.w.library()
	}
	// the citations in Accolade's style, the references as paragraphs
	// (Fyne's rich text has no hanging indent)
	body := strings.ReplaceAll(citedBody(text, lib), cite.EntryMark, "")
	p.text.Segments, _ = markdownSegments(body, -1, pics)
	if p.w != nil { // with its title page
		p.text.Segments = append(titleSegments(p.w.markdownPageSetup().titlePageOf(text, p.w.scriptName())), p.text.Segments...)
		p.line.refresh()
	}
	p.text.Refresh()
}

// preview shows the document as it will look: a screenplay as a PDF, a
// Markdown document in the preview beside the editor (or hides it).
func (w *MainWindow) preview() {
	w.mid.pagesBack = false
	if w.mid.has("pages") { // a phone's: their tab to the front, the pages made again
		w.showMiddle("pages")
		w.previewPDF()
		return
	}
	if w.main() == nil { // a view in front (the cards): the script's preview, with its tab
		w.mid.keepPreview = false
		w.showMiddle("")
	}
	if !w.editorMarkdown() { // the main editor's: the source in the middle is Markdown
		w.previewPDF()
		return
	}
	if w.previewPane == nil {
		w.previewPane = newPreviewPanel()
		w.previewPane.withPageSetup(w)
	}
	w.previewVisible = !w.previewVisible
	if w.previewVisible {
		w.updateLivePreview()
	}
	w.relayout()
	w.refreshMenu()   // Live Preview checked, or not, in the menu and on the ribbon
	w.ribbonRefresh() // the Preview tab
}

// markdownHTML is a Markdown document as a web page, for printing.
func markdownHTML(text, title string) ([]byte, error) {
	return markdownHTMLWith(text, title, mdPageSetup{}, nil)
}

// markdownHTMLWith is the web page with the page setup p, titlePage its
// title page's lines.
func markdownHTMLWith(text, title string, p mdPageSetup, titlePage []string) ([]byte, error) {
	var body bytes.Buffer
	if err := prose.MarkdownHTML([]byte(citedBody(text, p.lib)), &body); err != nil {
		return nil, err
	}
	// the bibliography's entries, with a hanging indent
	html := strings.ReplaceAll(body.String(), "<p>"+cite.EntryMark, `<p class="csl-entry">`)
	var out bytes.Buffer
	fmt.Fprintf(&out, `<!doctype html><html><head><meta charset="utf-8"><title>%s</title>`+
		`<style>body{font:12pt/1.5 Georgia,serif;max-width:40em;margin:2em auto;padding:0 1em}`+
		`img{max-width:100%%}pre,code{font-family:monospace}blockquote{margin-left:1.5em;font-style:italic}`+
		`.csl-entry{padding-left:2em;text-indent:-2em}%s</style></head><body>`,
		strings.NewReplacer("&", "&amp;", "<", "&lt;").Replace(title), p.pageCSS())
	out.WriteString(titlePageHTML(titlePage))
	out.WriteString(strings.ReplaceAll(html, cite.EntryMark, ""))
	out.WriteString("</body></html>\n")
	return out.Bytes(), nil
}

// printMarkdown prints a Markdown document as a web page, through the
// browser, as printScript does a screenplay.
func (w *MainWindow) printMarkdown() {
	dir, err := os.MkdirTemp("", "accolade-print-")
	if err == nil {
		var page []byte
		name := strings.TrimSuffix(w.scriptName(), filepath.Ext(w.scriptName()))
		text, p := w.textEditor.Text(), w.markdownPageSetup()
		if page, err = markdownHTMLWith(text, name, p, p.titlePageOf(text, w.scriptName())); err == nil {
			page = inlinePictures(page, p.pics)
			out := filepath.Join(dir, "document.html")
			if err = os.WriteFile(out, page, 0o644); err == nil {
				w.setStatus(T("Print: choose a printer, or Save as PDF"))
				printFile(out)
				return
			}
		}
	}
	dialog.ShowError(fmt.Errorf(T("could not prepare the document to print: %v"), err), w.fyneWindow)
}
