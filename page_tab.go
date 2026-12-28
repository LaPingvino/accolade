// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
)

// The Page tab (Joop, 2026-12-03: Page Setup was "hard, almost
// impossible to find", and he "found myself hunting to the right spot
// for several settings several times"): everything about how the script
// prints, each a one-click toggle or a picker showing what it is now —
// the script format (from the Write tab: it is how the script prints),
// the paper and the title page; scene numbers, CONTINUEDs, (MORE) and
// (CONT'D); revision marks and colours; a speech and its translation
// under one name, the shared parenthetical; Preview, Page Setup… for the
// rest. The Page menu has the same. They read and write what Page Setup
// does (pageSetup, setPageSetup): a change is the script's where Page
// Setup's is (its title page, the name once), and the preview follows.

// changePage changes the window's page setup with change, as Page Setup's
// OK does.
func (w *MainWindow) changePage(change func(p *pageSetup)) {
	p := w.pageSetup()
	change(&p)
	w.setPageSetup(p)
	w.ribbonRefresh()
}

// pageToggle is a command switching a part of the page setup on and off.
// It runs in a terminal too, with the same page setup (storePageSetup).
func pageToggle(id, label, tip string, ic fyne.Resource, on func(w *docFile, p pageSetup) bool, set func(w *docFile, p *pageSetup, on bool)) *command {
	return &command{id: id, label: label, tip: tip, icon: res(ic), when: screenplayOnly,
		checked: func(w *MainWindow) bool { return w.settings != nil && on(&w.docFile, w.pageSetup()) },
		run: func(w *MainWindow) {
			now := !on(&w.docFile, w.pageSetup())
			w.changePage(func(p *pageSetup) { set(&w.docFile, p, now) })
		},
		tui: tuiMark{run: func(t *tuiSession, _ string) error {
			p := t.pageSetup()
			now := !on(&t.docFile, p)
			set(&t.docFile, &p, now)
			t.setStatus(map[bool]string{true: T("%s: on", T(label)), false: T("%s: off", T(label))}[now])
			return t.storePageSetup(p)
		}}}
}

// pageOpt is a choice of a part of the page setup: its value, its label
// in the list, its word on the ribbon.
type pageOpt struct{ value, label, short string }

// pageChoice is a command choosing a part of the page setup; the ribbon
// shows short's label with the one chosen.
// It runs in a terminal too: the choice its value or label (arg), else a
// list of them.
func pageChoice(id, label, short, tip string, ic fyne.Resource, choices func(w *docFile) []pageOpt,
	get func(w *docFile, p pageSetup) string, set func(p *pageSetup, value string)) *command {
	shown := func(w *docFile) string {
		now := get(w, w.pageSetup())
		for _, c := range choices(w) {
			if c.value == now {
				return T(c.short)
			}
		}
		return T("Some") // (the page breaks' parts: Page Setup's Some:)
	}
	return &command{id: id, label: label, tip: tip, icon: res(ic), when: screenplayOnly, choices: choices,
		ribbonLabelFor: func(w *MainWindow) string { return T(short, shown(&w.docFile)) },
		tui: tuiMark{run: func(t *tuiSession, arg string) error {
			return t.choose(T(label), choices(&t.docFile), get(&t.docFile, t.pageSetup()), arg, func(value string) error {
				p := t.pageSetup()
				set(&p, value)
				t.setStatus(T(short, shown(&t.docFile)))
				return t.storePageSetup(p)
			})
		}},
		submenu: func(w *MainWindow) *fyne.Menu {
			now := get(&w.docFile, w.pageSetup())
			var items []*fyne.MenuItem
			for _, c := range choices(&w.docFile) {
				value := c.value
				it := fyne.NewMenuItem(T(c.label), func() { w.changePage(func(p *pageSetup) { set(p, value) }) })
				it.Checked = value == now
				items = append(items, it)
			}
			return fyne.NewMenu(T(label), items...)
		}}
}

// paperChoices are the paper's choices: the script format's (its
// suggestion, named), Letter, A4, A5.
func paperChoices(w *docFile) []pageOpt {
	format := paperName(machineLex().format("").Page)
	if w.settings != nil {
		format = paperName(w.paperOf(""))
	}
	return paperChoicesNamed(format)
}

// paperChoicesIn are conf's paper choices (the help page's, ex_help.go).
func paperChoicesIn(conf lexConf) []pageOpt {
	return paperChoicesNamed(paperName(conf.format("").Page))
}

func paperChoicesNamed(format string) []pageOpt {
	out := []pageOpt{{"", T("%s (the format's)", format), format}}
	for _, p := range documentPages[1:] {
		out = append(out, pageOpt{chosenPaper(p), p, p})
	}
	return out
}

// pageBreakChoices are the page breaks' choices, Page Setup's (its Some:
// is the (MORE) toggle's and the others').
func pageBreakChoices(*docFile) []pageOpt {
	short := []string{TL("Format's"), TL("All"), TL("None")}
	var out []pageOpt
	for i, c := range paginationChoices[:3] {
		out = append(out, pageOpt{c.value, c.label, short[i]})
	}
	return out
}

// pagination is the page breaks the page setup p prints with: its own,
// else the script format's.
func (w *docFile) pagination(p pageSetup) rules.Pagination {
	if p.pagination != "" {
		if pg, err := rules.ParsePagination(p.pagination); err == nil {
			return pg
		}
	}
	return w.currentScriptFormat().Pagination()
}

// paginationChoice is the page breaks' choice p has: "", "all", "none",
// or "some" for parts of it.
func paginationChoice(p pageSetup) string {
	i, _ := paginationOf(p.pagination)
	return paginationChoices[i].value
}

// titleChoices are the title page templates.
func titleChoices(w *docFile) []pageOpt {
	keys, names := w.lex().titleTemplateNames()
	var out []pageOpt
	for i, k := range keys {
		if k == rules.StandardTitlePage {
			k = ""
		}
		out = append(out, pageOpt{k, names[i], names[i]})
	}
	return out
}

// colorStyleChoices are how scene colours print.
func colorStyleChoices(*docFile) []pageOpt {
	short := []string{TL("Line"), TL("Marker"), TL("Background"), TL("Text")}
	var out []pageOpt
	for i, s := range colorStyles {
		out = append(out, pageOpt{string(s.style), s.label, short[i]})
	}
	return out
}

// parenChoices are dual dialogue's shared parenthetical's choices.
func parenChoices(*docFile) []pageOpt {
	short := []string{TL("Each Column"), TL("Once: Translations"), TL("Once Across")}
	var out []pageOpt
	for i, c := range parenMergeChoices {
		v := string(c.value)
		if c.value == lex.ParenMergeNever {
			v = ""
		}
		out = append(out, pageOpt{v, c.label, short[i]})
	}
	return out
}

// dualContdOpts are the Page tab's dualContdChoices: what comes back after (CONT'D) in a dual
// dialogue broken over a page.
func dualContdOpts(*docFile) []pageOpt {
	short := []string{TL("Name"), TL("Labels"), TL("Labels, ( )")}
	var out []pageOpt
	for i, c := range dualContdChoices {
		v := string(c.value)
		if c.value == lex.DualContdLabels {
			v = ""
		}
		out = append(out, pageOpt{v, c.label, short[i]})
	}
	return out
}

// pageCommands are the Page tab's own (the others are Page Setup's
// elsewhere: Scene Numbers, CONTINUEDs, Revision Marks Since).
func pageCommands() []*command {
	return []*command{
		pageChoice("page.paper", "Paper", TL("Paper: %s"), "The paper the script prints on (PDF, Word, ODT)", theme.FileIcon(), paperChoices,
			func(_ *docFile, p pageSetup) string { return p.paper },
			func(p *pageSetup, v string) { p.paper = v }),
		pageToggle("page.titlePage", "Print the Title Page", "The title page printed first (Fountain's Title:, Author: …)", theme.DocumentIcon(),
			func(_ *docFile, p pageSetup) bool { return p.titlePage }, func(_ *docFile, p *pageSetup, on bool) { p.titlePage = on }),
		pageChoice("page.titleTemplate", "Title Page Template", TL("Look: %s"), "How the title page is laid out: the script's own choice", theme.DocumentIcon(), titleChoices,
			func(w *docFile, p pageSetup) string { return w.validTitleTemplate(p.titleTemplate) },
			func(p *pageSetup, v string) { p.titleTemplate = v }),
		pageToggle("page.more", "Speeches Split with (MORE) and (CONT'D)", "A speech broken over two pages: (MORE) under it, the name again with (CONT'D) over the rest",
			dialogueIcon, func(w *docFile, p pageSetup) bool { return w.pagination(p).More },
			func(w *docFile, p *pageSetup, on bool) {
				pg := w.pagination(*p)
				pg.More = on
				p.pagination = pg.String()
			}),
		pageChoice("page.breaks", "Page Breaks", TL("Breaks: %s"), "How pages break: as the script format says, as screenplay software does, or simply where the page is full", theme.ViewRestoreIcon(), pageBreakChoices,
			func(_ *docFile, p pageSetup) string { return paginationChoice(p) },
			func(p *pageSetup, v string) { p.pagination = v }),
		pageToggle("page.revisions", "Revision Marks in Print", "Revised lines marked * in the margin, the revision in the page's header, once a revision is issued (PDF, FDX)", marksIcon,
			func(_ *docFile, p pageSetup) bool { return p.revisions }, func(_ *docFile, p *pageSetup, on bool) { p.revisions = on }),
		pageToggle("page.colors", "Scene Colours in Print", "Headings and sections in their notes' colours ([[color: …]])", theme.ColorPaletteIcon(),
			func(_ *docFile, p pageSetup) bool { return p.colors }, func(_ *docFile, p *pageSetup, on bool) { p.colors = on }),
		pageChoice("page.colorStyle", "Colour Style", TL("Colour: %s"), "How a scene's colour prints: a line in the margin, a marker, a background, the text", theme.ColorPaletteIcon(), colorStyleChoices,
			func(_ *docFile, p pageSetup) string { return colorStyleOf(p) },
			func(p *pageSetup, v string) { p.colorStyle, p.colors = lex.ColorStyle(v), true }),
		pageToggle("page.nameOnce", "A Translation Under the Same Name", "A speech and its translation side by side (NAME and NAME ^) print the name once: the script's own choice", languageIcon,
			func(_ *docFile, p pageSetup) bool { return p.dualNames }, func(_ *docFile, p *pageSetup, on bool) { p.dualNames = on }),
		pageChoice("page.paren", "Parenthetical in Dual Dialogue", TL("( ): %s"), "A parenthetical both sides of dual dialogue have at the same place: in each column, or once across both", dialogueIcon, parenChoices,
			func(_ *docFile, p pageSetup) string {
				if m := settingsParenMerge(p.parenMerge); m != lex.ParenMergeNever {
					return string(m)
				}
				return ""
			},
			func(p *pageSetup, v string) { p.parenMerge = v }),
		pageToggle("page.sideParen", "Parenthetical Over Its Column", "With the name once: a parenthetical only one side has over its own column, not in the middle", dialogueIcon,
			func(_ *docFile, p pageSetup) bool { return p.sideParen }, func(_ *docFile, p *pageSetup, on bool) { p.sideParen = on }),
		pageChoice("page.dualContd", "After (CONT'D) in a Dual", TL("CONT'D: %s"), "A dual dialogue broken over a page: what comes back over its columns after the name and (CONT'D)", dialogueIcon, dualContdOpts,
			func(_ *docFile, p pageSetup) string { return dualContdValue(p.dualContd) },
			func(p *pageSetup, v string) { p.dualContd = v }),
	}
}

// colorStyleOf is the colour style p prints with (a line in the margin
// for none).
func colorStyleOf(p pageSetup) string {
	if !slices.ContainsFunc(colorStyles, func(s struct {
		label string
		style lex.ColorStyle
	}) bool {
		return s.style == p.colorStyle
	}) {
		return string(lex.ColorLine)
	}
	return string(p.colorStyle)
}
