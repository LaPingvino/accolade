// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/mddoc"
)

// A Markdown document's page setup (pagesetup.go has a screenplay's): the
// paper, and a title page, as its Export, Print and Live Preview use them;
// where the PDF's notes print and how they are numbered.
// Its own keys: a screenplay's paper "" is its script format's, which a
// document has none of.

const (
	mdPaperPref     = "markdown-page-size"  // "" as before: A4 in Word, ODT and PDF, the printer's for a web page
	mdTitlePagePref = "markdown-title-page" // a page with the title (and the author) before the text
	// where the PDF's notes print: "" at the page's foot, "chapter" after
	// each chapter, "end" after the text; numbered again in each chapter
	mdNotesPref           = "markdown-notes"
	mdNotesPerChapterPref = "markdown-notes-per-chapter"
	// a picture without a title has its alt text under it as its caption
	mdAltCaptionsPref = "markdown-alt-captions"
)

// mdPageSetup is a Markdown document's page setup (Lexington's
// mddoc.Setup): its pictures the window's, its library the window's as
// last read (nil: as written), its body markdownBody.
type mdPageSetup = mddoc.Setup

// mdNotesPlaces are the notes' places as kept (mddoc.Setup.NotesAt's
// values), and as Page Setup says them, in the same order.
var (
	mdNotesPlaces = mddoc.NotesPlaces
	mdNotesLabels = []string{TL("At the foot of the page"), TL("After each chapter"), TL("After the text")}
	mdNumberings  = []string{TL("Through the document"), TL("Again in each chapter")}
)

// markdownPageSetup is the document's page setup, with the window's
// library as last read (its citations).
func (w *MainWindow) markdownPageSetup() mdPageSetup {
	p := w.docFile.markdownPageSetup()
	p.Lib = w.library()
	return p
}

// markdownPageSetup is the document's page setup as the settings have
// it, its pictures read as the document's; no library (an export reads
// it: exportMarkdownDoc).
func (w *docFile) markdownPageSetup() mdPageSetup {
	if w.settings == nil {
		return mdPageSetup{Pics: w.pictures()}
	}
	p := mdPageSetup{Paper: w.settings.GetString(mdPaperPref), TitlePage: w.settings.GetBoolean(mdTitlePagePref),
		NotesPerChapter: w.settings.GetBoolean(mdNotesPerChapterPref), AltCaptions: w.settings.GetBoolean(mdAltCaptionsPref),
		Pics: w.pictures()}
	if i := slices.Index(mdNotesPlaces, w.settings.GetString(mdNotesPref)); i > 0 {
		p.NotesAt = mdNotesPlaces[i]
	}
	return p
}

// mdNotesIndex is the choice of mdNotesPlaces (and mdNotesLabels) a
// notes' place is (0, at the page's foot, if none of them).
func mdNotesIndex(at string) int { return max(slices.Index(mdNotesPlaces, at), 0) }

// mdNotesAt is the notes' place chosen as the ith of mdNotesLabels.
func mdNotesAt(i int) string {
	if i <= 0 || i >= len(mdNotesPlaces) {
		return mdNotesPlaces[0]
	}
	return mdNotesPlaces[i]
}

// writePageSetup puts the page setup p in the settings s: the window's Page Setup
// and a terminal's.
func writePageSetup(p mdPageSetup, s *Settings) {
	s.SetString(mdPaperPref, p.Paper)
	s.SetBoolean(mdTitlePagePref, p.TitlePage)
	s.SetString(mdNotesPref, mdNotesAt(mdNotesIndex(p.NotesAt)))
	s.SetBoolean(mdNotesPerChapterPref, p.NotesPerChapter)
	s.SetBoolean(mdAltCaptionsPref, p.AltCaptions)
}

// mdPaperIndex is the choice of mdPapers for a paper ("" the first, the
// default); mdPaperAt the paper a choice is.
func mdPaperIndex(paper string) int {
	for i, l := range mdPapers[1:] {
		if strings.EqualFold(l, paper) {
			return i + 1
		}
	}
	return 0
}

func mdPaperAt(i int) string {
	if i <= 0 || i >= len(mdPapers) {
		return ""
	}
	return chosenPaper(mdPapers[i])
}

// mdPapers are the paper choices, the first the default.
var mdPapers = []string{TL("Default (A4 in Word, ODT and PDF; the printer's when printed)"), TL("Letter"), "A4", "A5"}

// markdownPageSummary is the line saying the document's page setup.
func (w *MainWindow) markdownPageSummary() string {
	p := w.markdownPageSetup()
	paper := T("Default paper")
	if p.Paper != "" {
		paper = paperName(p.Paper)
	}
	s := T("%s · no title page", paper)
	if p.TitlePage {
		s = T("%s · title page", paper)
	}
	switch mdNotesIndex(p.NotesAt) { // the notes only when not at the page's foot, numbered through
	case 1:
		s += T(" · notes after each chapter")
	case 2:
		s += T(" · notes after the text")
	}
	if p.NotesPerChapter {
		s += T(" · notes numbered by chapter")
	}
	return s + "."
}

// markdownTitlePage is the title page's lines for text (named name): its
// title — the front matter's title:, else its first heading, else the
// name — and the front matter's author:, if it has one.
func markdownTitlePage(text, name string) []string {
	return mdPageSetup{}.TitleLines(text, name)
}

// mdPageSetupDlg is Page Setup for a Markdown document.
type mdPageSetupDlg struct {
	w         *MainWindow
	d         *dialog.CustomDialog
	paper     *widget.Select
	titlePage *widget.Check
	notes     *widget.Select
	numbering *widget.Select
	captions  *widget.Check
	ok        *widget.Button
}

// showMarkdownPageSetup opens the document's Page Setup; done runs after OK.
func (w *MainWindow) showMarkdownPageSetup(done func()) *mdPageSetupDlg {
	p := w.newMarkdownPageSetup(done)
	p.d.Show()
	return p
}

func (w *MainWindow) newMarkdownPageSetup(done func()) *mdPageSetupDlg {
	p := &mdPageSetupDlg{w: w}
	p.paper = widget.NewSelect(trAll(mdPapers), nil)
	p.titlePage = widget.NewCheck(T("Title page"), nil)
	s := w.markdownPageSetup()
	p.paper.SetSelected(T(mdPapers[mdPaperIndex(s.Paper)]))
	p.titlePage.SetChecked(s.TitlePage)
	p.notes = widget.NewSelect(trAll(mdNotesLabels), nil)
	p.notes.SetSelected(T(mdNotesLabels[mdNotesIndex(s.NotesAt)]))
	p.numbering = widget.NewSelect(trAll(mdNumberings), nil)
	p.numbering.SetSelected(T(mdNumberings[0]))
	if s.NotesPerChapter {
		p.numbering.SetSelected(T(mdNumberings[1]))
	}
	p.captions = widget.NewCheck(T("Alt text as caption"), nil)
	p.captions.SetChecked(s.AltCaptions)
	intro := wrappedLabel(T("How the document prints: Export (web page, Word, ODT, PDF), Print and Live Preview use these."))
	about := hint(T("The title page has the title — the front matter's title:, else the first heading — and its author: from the front matter, centred, on a page of its own."))
	notesAbout := hint(T("Notes: where the PDF and the pages print the footnotes, and how they are numbered (Word and ODT keep them at the page's foot, numbered through). A chapter starts at a top-level heading; under a single title heading, at the next level's."))
	captionsAbout := hint(T("Pictures: one alone in its paragraph prints as wide as the text at most, its title — ![alt](file \"title\") — under it; with Alt text as caption, a picture without a title has its alt text there."))
	cancel := widget.NewButton(T("Cancel"), func() { p.d.Hide() })
	p.ok = widget.NewButton(T("OK"), func() {
		chosen := mdPageSetup{Paper: mdPaperAt(slices.Index(mdPapers, fromUI(p.paper.Selected))), TitlePage: p.titlePage.Checked,
			NotesAt: mdNotesAt(slices.Index(mdNotesLabels, fromUI(p.notes.Selected))), NotesPerChapter: fromUI(p.numbering.Selected) == mdNumberings[1],
			AltCaptions: p.captions.Checked}
		w.changeSetting(pageSetupPref, func(s *Settings) { writePageSetup(chosen, s) })
		p.d.Hide()
		if w.previewVisible && w.previewPane != nil { // the preview shows it at once
			w.updateLivePreview()
		}
		if done != nil {
			done()
		}
	})
	p.ok.Importance = widget.HighImportance
	body := container.NewVScroll(container.NewVBox(intro, labelled(T("Paper:"), p.paper), p.titlePage, about,
		labelled(T("Notes:"), p.notes), labelled(T("Numbering:"), p.numbering), notesAbout, p.captions, captionsAbout))
	p.d = dialog.NewCustomWithoutButtons(T("Page Setup"), border(nil, w.dialogButtons(cancel, p.ok), nil, nil, body), w.fyneWindow)
	p.d.Resize(fitDialog(w.fyneWindow, 520, 470))
	p.d.SetOnEscape(p.d.Hide)
	return p
}

// withPageSetup puts the page setup's line at the top of the preview, its
// title page in it.
func (p *previewPanel) withPageSetup(w *MainWindow) {
	p.w = w
	p.line = w.newPageSetupLine(func() string { return "" }, nil)
	p.line.markdown = w.editorMarkdown // a source in the middle is a document too
	p.line.refresh()
	p.box = p.layout()
}

// titleSegments is the title page in the preview: the lines centred, a
// rule under them.
func titleSegments(lines []string) []widget.RichTextSegment {
	var segs []widget.RichTextSegment
	for i, l := range lines {
		style := widget.RichTextStyle{Alignment: fyne.TextAlignCenter, ColorName: theme.ColorNameForeground}
		if i == 0 {
			style = widget.RichTextStyleHeading
			style.Alignment = fyne.TextAlignCenter
			style.Inline = false // a line of its own
		}
		segs = append(segs, &widget.TextSegment{Text: l, Style: style})
	}
	if len(segs) > 0 {
		segs = append(segs, &widget.SeparatorSegment{})
	}
	return segs
}
