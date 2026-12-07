// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"

	"github.com/LaPingvino/accolade/internal/prose"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
)

// File > Page Setup… in the terminal: every setting of the window's Page
// Setup (pagesetup.go), as a list of its sections — the script format,
// then the paper, the title page and scenes, colours, page breaks, the
// header and footer, dual dialogue, revision marks (once issued) — each
// a form (ask.go) whose Save keeps it at once through storePageSetup, as
// the window's OK does, so the next :export pdf prints with it as the
// window's PDF would. A form starts from the page setup as it is and
// changes only its own fields. A Markdown document's Page Setup is one
// form (md_pagesetup.go).

// tuiPageSection is a section of the terminal's Page Setup: its title,
// its fields for the page setup p, and how they change p.
type tuiPageSection struct {
	title  string
	fields func(t *tuiSession, p pageSetup) []askField
	take   func(t *tuiSession, p *pageSetup, fs []askField)
}

// optField is a choice of opts (the Page tab's), value chosen.
func optField(label string, opts []pageOpt, value string) askField {
	f := askField{label: label, kind: askChoice}
	for i, o := range opts {
		f.choices = append(f.choices, T(o.label))
		if o.value == value {
			f.chosen = i
		}
	}
	return f
}

// optValue is the value chosen in a field made by optField.
func optValue(opts []pageOpt, f askField) string {
	if f.chosen < 0 || f.chosen >= len(opts) {
		return opts[0].value
	}
	return opts[f.chosen].value
}

// onOff is an on/off field, saying note.
func onOff(note string, on bool) askField { return askField{kind: askCheck, note: note, on: on} }

// hinted is f with hint said under it.
func hinted(f askField, hint string) askField {
	f.hint = hint
	return f
}

// tuiPageSections are the terminal's Page Setup's sections, in order:
// the revision marks only once the script is issued, as the window shows
// them.
func (t *tuiSession) tuiPageSections() []tuiPageSection {
	pdf := T("The PDF's")
	s := []tuiPageSection{
		{title: TL("Paper"),
			fields: func(t *tuiSession, p pageSetup) []askField {
				tmpl := askField{label: T("Template:"), kind: askText, text: p.template, placeholder: T("Lexington's own")}
				return []askField{hinted(optField(T("Paper:"), paperChoices(&t.docFile), p.paper), T("PDF, Word and ODT")),
					hinted(tmpl, T("Final Draft's and LaTeX's: a template file; empty, Lexington's own"))}
			},
			take: func(t *tuiSession, p *pageSetup, fs []askField) {
				p.paper = optValue(paperChoices(&t.docFile), fs[0])
				p.template = strings.TrimSpace(fs[1].text)
			}},
		{title: TL("Title page and scenes"),
			fields: func(t *tuiSession, p pageSetup) []askField {
				return []askField{onOff(T("Title page"), p.titlePage),
					hinted(optField(T("Title page:"), titleChoices(&t.docFile), t.validTitleTemplate(p.titleTemplate)), T("With %s", T("Title page"))),
					onOff(T("Number the scenes not numbered"), p.numberScenes),
					hinted(onOff(T("CONTINUED where a scene breaks"), p.continueds), pdf),
					hinted(onOff(T("Print storyboard frames ([[board: …]]) under their lines"), p.frames), pdf)}
			},
			take: func(t *tuiSession, p *pageSetup, fs []askField) {
				p.titlePage = fs[0].on
				p.titleTemplate = optValue(titleChoices(&t.docFile), fs[1])
				p.numberScenes, p.continueds, p.frames = fs[2].on, fs[3].on, fs[4].on
			}},
		{title: TL("Colours"),
			fields: func(t *tuiSession, p pageSetup) []askField {
				marker, line := T("With Marker, Background or Text color"), T("With Line in the margin")
				return []askField{onOff(T("Colours: headings in their notes' colours"), p.colors),
					optField(T("Style:"), colorStyleChoices(&t.docFile), colorStyleOf(p)),
					hinted(onOff(T("Whole block, not only the heading"), p.colorBlock), marker),
					hinted(onOff(T("Tint the block"), p.colorTint), line),
					hinted(onOff(T("Patterns on the line (colour blindness)"), p.colorPatterns), line)}
			},
			take: func(t *tuiSession, p *pageSetup, fs []askField) {
				p.colors = fs[0].on
				p.colorStyle = lex.ColorStyle(optValue(colorStyleChoices(&t.docFile), fs[1]))
				p.colorBlock, p.colorTint, p.colorPatterns = fs[2].on, fs[3].on, fs[4].on
			}},
		{title: TL("Page breaks:"),
			fields: func(t *tuiSession, p pageSetup) []askField {
				choice, pg := paginationOf(p.pagination)
				breaks := askField{label: T("Page breaks:"), kind: askChoice, chosen: choice}
				for _, c := range paginationChoices {
					breaks.choices = append(breaks.choices, T(c.label))
				}
				some := T("With %s", strings.TrimSuffix(T(paginationChoices[3].label), ":"))
				return []askField{breaks,
					hinted(onOff(T("Headings and names with what follows"), pg.Keep), some),
					hinted(onOff(T("Two lines each side of a break"), pg.Widows), some),
					hinted(onOff(T("Speeches split with (MORE), (CONT'D)"), pg.More), some)}
			},
			take: func(t *tuiSession, p *pageSetup, fs []askField) {
				p.pagination = paginationValue(fs[0].chosen, rules.Pagination{Keep: fs[1].on, Widows: fs[2].on, More: fs[3].on})
			}},
		{title: TL("Header and footer"),
			fields: func(t *tuiSession, p pageSetup) []askField {
				h, f := pageTextsIn(t.ed.Text(), p)
				_, _, _, hOwn := scriptPageText(t.ed.Text(), false)
				_, _, _, fOwn := scriptPageText(t.ed.Text(), true)
				var own []string
				if hOwn {
					own = append(own, "{{HEADER}}")
				}
				if fOwn {
					own = append(own, "{{FOOTER}}")
				}
				note := T(pageTextHelp)
				if len(own) > 0 {
					note = T("The script's own %s (it wins over the setting): changed here, it is changed in the script. %s", strings.Join(own, " and "), note)
				}
				return []askField{{label: T("Header:"), kind: askText, text: h, placeholder: T("The page number, top right")},
					{label: T("Footer:"), kind: askText, text: f, placeholder: T("None")},
					{kind: askNote, note: note}}
			},
			take: func(t *tuiSession, p *pageSetup, fs []askField) {
				_, _, _, hOwn := scriptPageText(t.ed.Text(), false)
				_, _, _, fOwn := scriptPageText(t.ed.Text(), true)
				if !hOwn { // the script's own wins: it is changed, the setting stays
					p.header = strings.TrimSpace(fs[0].text)
				}
				if !fOwn {
					p.footer = strings.TrimSpace(fs[1].text)
				}
				editPageTexts(t.ed, fs[0].text, fs[1].text, hOwn, fOwn)
			}},
		{title: TL("Dual dialogue"),
			fields: func(t *tuiSession, p pageSetup) []askField {
				return []askField{hinted(onOff(T("A speech and its translation (NAME and NAME ^): the name once"), p.dualNames), pdf),
					onOff(T("With the name once: a parenthetical only one side has over its own column, not in the middle"), p.sideParen),
					optField(T("Dual dialogue's shared parenthetical:"), parenChoices(&t.docFile), parenMergeAt(p.parenMerge)),
					optField(T("After (CONT'D) in a dual:"), dualContdOpts(&t.docFile), dualContdValue(p.dualContd))}
			},
			take: func(t *tuiSession, p *pageSetup, fs []askField) {
				p.dualNames, p.sideParen = fs[0].on, fs[1].on
				p.parenMerge = optValue(parenChoices(&t.docFile), fs[2])
				p.dualContd = optValue(dualContdOpts(&t.docFile), fs[3])
			}},
	}
	if t.scriptIssued() {
		s = append(s, tuiPageSection{title: TL("Revision marks"),
			fields: func(t *tuiSession, p pageSetup) []askField {
				return []askField{hinted(onOff(T("Revision marks (* and the page's header)"), p.revisions), T("PDF, Final Draft")),
					hinted(onOff(T("Only the pages with a change"), p.revisedOnly), pdf),
					hinted(onOff(T("Changed pages on their colour's paper"), p.pageColours), pdf)}
			},
			take: func(t *tuiSession, p *pageSetup, fs []askField) {
				p.revisions, p.revisedOnly, p.pageColours = fs[0].on, fs[1].on, fs[2].on
			}})
	}
	return s
}

// parenMergeAt is a ParenMerge setting as the Page tab's choices have
// it: "" for never, the default.
func parenMergeAt(value string) string {
	if m := settingsParenMerge(value); m != lex.ParenMergeNever {
		return string(m)
	}
	return ""
}

// sectionSummary is what a section's fields say, in a line: the choices
// and texts, the checks that are on.
func sectionSummary(fs []askField) string {
	var parts []string
	for _, f := range fs {
		switch {
		case f.kind == askChoice, f.kind == askText && strings.TrimSpace(f.text) != "":
			parts = append(parts, fieldValue(f))
		case f.kind == askCheck && f.on:
			parts = append(parts, f.note)
		}
	}
	if len(parts) == 0 {
		return T("None")
	}
	return cutName(strings.Join(parts, " · "), tuiWrap)
}

// askPageSetup is File > Page Setup… in the terminal: a Markdown
// document's form, or a script's sections.
func (t *tuiSession) askPageSetup() {
	if t.markdown {
		t.askMarkdownPageSetup()
		return
	}
	t.showPageSections(0)
}

// showPageSections lists Page Setup's sections, the cursor on row at.
func (t *tuiSession) showPageSections(at int) {
	title := cmd("file.pageSetup").labelIn(t.cmdEnv())
	l := &tuiList{title: strings.TrimSuffix(title, "…"), keys: T("Enter: change · Escape: done")}
	again := func(row int) func() { return func() { t.showPageSections(row) } }
	l.rows = append(l.rows, tuiRow{text: T("How the script prints: Export, Print and Preview PDF all use these.")})
	if pageLockOf(t.ed.Text()) != nil {
		for _, line := range wrapRows(T("The pages are locked (Production > Lock Pages): the whole script prints in the lock's format, page breaks and CONTINUEDs; the rest is as set here."), tuiWrap) {
			l.rows = append(l.rows, tuiRow{text: line})
		}
	}
	first := len(l.rows)
	l.rows = append(l.rows, tuiRow{text: strings.TrimSuffix(T("Script format:"), ":") + ": " + T(t.lex().format(t.scriptFormatKey()).Name),
		act: func() { _ = t.scriptFormatThen("", again(first)) }})
	p := t.pageSetup()
	for _, s := range t.tuiPageSections() {
		row := len(l.rows)
		l.rows = append(l.rows, tuiRow{text: strings.TrimSuffix(T(s.title), ":") + ": " + sectionSummary(s.fields(t, p)),
			act: func() { t.askPageSection(s, again(row)) }})
	}
	row := len(l.rows)
	l.rows = append(l.rows, tuiRow{text: "[ " + T("Defaults") + " ]", act: func() {
		askerOf(t).askYesNo(T("Defaults"), T("Every page setting back as it starts? (The script format, and the script's own header and footer, stay.)"),
			T("Defaults"), T("Cancel"), false, func(a answer) {
				if a == answerYes {
					d, now := defaultPageSetup(), t.pageSetup()
					// the script's own header or footer wins: its setting stays, as the window's Defaults leaves it
					if _, _, _, own := scriptPageText(t.ed.Text(), false); own {
						d.header = now.header
					}
					if _, _, _, own := scriptPageText(t.ed.Text(), true); own {
						d.footer = now.footer
					}
					t.keepPageSetup(d)
				}
				t.showPageSections(row)
			})
	}})
	t.showList(l)
	l.at = max(at, first)
	if at >= len(l.rows) {
		l.at = first
	}
}

// askPageSection asks a section as a form; its Save keeps the page setup
// with the section changed, then back shows the sections again (Escape
// too).
func (t *tuiSession) askPageSection(s tuiPageSection, back func()) {
	p := t.pageSetup()
	title := strings.TrimSuffix(T("Page Setup"), "…") + " · " + strings.TrimSuffix(T(s.title), ":")
	askerOf(t).askForm(askForm{title: title, ok: T("Save"), fields: s.fields(t, p), back: back}, func(fs []askField) {
		p := t.pageSetup()
		s.take(t, &p, fs)
		t.keepPageSetup(p)
		back()
	})
}

// keepPageSetup keeps p as the window's Page Setup's OK does, and says so.
func (t *tuiSession) keepPageSetup(p pageSetup) {
	if err := t.storePageSetup(p); err != nil {
		t.setStatus(err.Error())
		return
	}
	t.setStatus(T("Page setup saved"))
}

// askMarkdownPageSetup is a Markdown document's Page Setup, one form: the
// paper, the title page, the notes' place and numbering, the pictures'
// captions (the window's, md_pagesetup.go).
func (t *tuiSession) askMarkdownPageSetup() {
	s := t.markdownPageSetup()
	numbering := 0
	if s.notesPerChapter {
		numbering = 1
	}
	fields := []askField{
		{label: T("Paper:"), kind: askChoice, choices: trAll(mdPapers), chosen: mdPaperIndex(s.paper)},
		hinted(onOff(T("Title page"), s.titlePage), T("The title page has the title — the front matter's title:, else the first heading — and its author: from the front matter, centred, on a page of its own.")),
		{label: T("Notes:"), kind: askChoice, choices: trAll(mdNotesLabels), chosen: int(s.notesAt)},
		hinted(askField{label: T("Numbering:"), kind: askChoice, choices: trAll(mdNumberings), chosen: numbering},
			T("Notes: where the PDF and the pages print the footnotes, and how they are numbered (Word and ODT keep them at the page's foot, numbered through). A chapter starts at a top-level heading; under a single title heading, at the next level's.")),
		hinted(onOff(T("Alt text as caption"), s.altCaptions), T("Pictures: one alone in its paragraph prints as wide as the text at most, its title — ![alt](file \"title\") — under it; with Alt text as caption, a picture without a title has its alt text there.")),
	}
	askerOf(t).askForm(askForm{title: strings.TrimSuffix(T("Page Setup"), "…"), ok: T("Save"), fields: fields}, func(fs []askField) {
		chosen := mdPageSetup{paper: mdPaperAt(fs[0].chosen), titlePage: fs[1].on,
			notesAt: prose.NotesPlace(max(fs[2].chosen, 0)), notesPerChapter: fs[3].chosen == 1, altCaptions: fs[4].on}
		if t.settings == nil {
			return
		}
		chosen.writeTo(t.settings)
		if err := t.settings.Save(); err != nil {
			t.setStatus(err.Error())
			return
		}
		t.setStatus(T("Page setup saved"))
	})
}
