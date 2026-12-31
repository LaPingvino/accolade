// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// The findability audit (Joop, 2026-12-03: Page Setup was "hard, almost
// impossible to find", and he was "hunting to the right spot for several
// settings several times"; [[check-likely-buttons]]): for every setting,
// the places someone would look for it first, each of which must lead
// there. One table, the test's and the report's (AUDIT_TABLE=file writes
// it as Markdown).

// findRoute is a place someone looks for a setting.
type findRoute struct {
	where string
	ok    func(t *testing.T, w *MainWindow) bool
}

// findSetting is a setting and the places it is looked for.
type findSetting struct {
	setting string
	routes  []findRoute
}

// groupHas tells whether the ribbon's tab has id in its group (or the
// group's More).
func groupHas(tab, group, id string) bool {
	for _, t := range commands().ribbon {
		if t.title != tab {
			continue
		}
		for _, g := range t.groups {
			if g.title == group && (containsHome(g.homes, id) || containsHome(g.more, id)) {
				return true
			}
		}
	}
	return false
}

// onRibbon: the ribbon's tab > group has the command, and it applies to
// a screenplay as production (a contextual tab's: while it is there).
func onRibbon(tab, group, id string) findRoute {
	return findRoute{"ribbon " + tab + " > " + group, func(t *testing.T, w *MainWindow) bool {
		if tb, ok := tabOf(tab); ok && tb.contextual {
			return groupHas(tab, group, id)
		}
		return groupHas(tab, group, id) && cmd(id).applies(w.cmdEnv())
	}}
}

// inMenu: the menu bar's menu has the command (a submenu's too), shown.
func inMenu(menu, id string) findRoute {
	return findRoute{"menu " + menu, func(t *testing.T, w *MainWindow) bool {
		for _, m := range commands().menuBar {
			if m.title == menu && (m.when == nil || m.when(w.cmdEnv())) && slices.ContainsFunc(flatHomes(m.homes), func(h home) bool { return h.id == id }) {
				return cmd(id).applies(w.cmdEnv())
			}
		}
		return false
	}}
}

// inPalette: the palette offers the command among its first three for
// what someone types.
func inPalette(query, id string) findRoute {
	return findRoute{fmt.Sprintf("palette %q", query), func(t *testing.T, w *MainWindow) bool {
		m := paletteMatches(w.paletteEntries(w.cmdEnv()), query)
		for i := 0; i < len(m) && i < 3; i++ {
			if m[i].c.id == id {
				return true
			}
		}
		return false
	}}
}

// inPrefs: Preferences' search finds the row.
func inPrefs(query, key string) findRoute {
	return findRoute{fmt.Sprintf("Preferences search %q", query), func(t *testing.T, w *MainWindow) bool {
		pd := NewPreferencesDialog(w.app, w.fyneWindow)
		defer pd.close()
		for _, rows := range pd.found(query) {
			for _, r := range rows {
				if r.key == key {
					return true
				}
			}
		}
		return false
	}}
}

// inPageSetup: Page Setup, for format, shows the control.
func inPageSetup(format string, control func(p *pageSetupDlg) fyne.CanvasObject) findRoute {
	return findRoute{"Page Setup (" + pageFormatLabel(format) + ")", func(t *testing.T, w *MainWindow) bool {
		p := w.newPageSetup(format, nil)
		defer p.d.Hide()
		return holds(p.box, control(p))
	}}
}

// holds tells whether o is inside c.
func holds(c fyne.CanvasObject, o fyne.CanvasObject) bool {
	if c == o {
		return true
	}
	if ct, ok := c.(*fyne.Container); ok {
		for _, k := range ct.Objects {
			if holds(k, o) {
				return true
			}
		}
	}
	return false
}

// pageSetupButton tells whether c (as laid out: a dialog's too) has a
// Page Setup… button that opens Page Setup.
func pageSetupButton(w *MainWindow, c fyne.CanvasObject) bool {
	var found *widget.Button
	for _, o := range test.LaidOutObjects(c) {
		if b, ok := o.(*widget.Button); ok && b.Text == T("Page Setup…") {
			found = b
		}
	}
	if found == nil {
		return false
	}
	before := len(w.fyneWindow.Canvas().Overlays().List())
	found.OnTapped()
	top := w.fyneWindow.Canvas().Overlays().Top()
	opened := len(w.fyneWindow.Canvas().Overlays().List()) > before && top != nil
	if opened {
		top.Hide()
	}
	return opened
}

// findTable is the audit: every setting about how the script prints, and
// the others a writer changes while working, with the places they are
// looked for.
func findTable() []findSetting {
	tp := func(p *pageSetupDlg) fyne.CanvasObject { return p.includeTitlePageCheck }
	return []findSetting{
		{"Script format (this script's)", []findRoute{onRibbon("Page", "Format", "format.scriptFormat"), inMenu("Page", "format.scriptFormat"),
			inMenu("Format", "format.scriptFormat"), onRibbon("Fix-Up", "Format", "format.scriptFormat"),
			{"header bar's picker (Menus look)", func(t *testing.T, w *MainWindow) bool { return w.headerBar.format != nil }},
			inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.scriptFormat.button }),
			inPageSetup("fdx", func(p *pageSetupDlg) fyne.CanvasObject { return p.scriptFormat.button }),
			inPalette("stage play", "format.scriptFormat"), inPalette("script format", "format.scriptFormat")}},
		{"Format for new scripts", []findRoute{onRibbon("File", "New", "set.newFormat"), inMenu("File", "set.newFormat"),
			{"File > New from Structure's last item", func(t *testing.T, w *MainWindow) bool {
				m := cmd("file.newStructure").submenu(w)
				return m.Items[len(m.Items)-1].ChildMenu != nil
			}},
			inPrefs("script format", "script-format"), inPalette("new script format", "set.newFormat")}},
		{"Copy a file-local format to My Formats", []findRoute{
			{"the format lists (Page tab, Format and Page menus, header, Fix-Up tab)", func(t *testing.T, w *MainWindow) bool {
				return strings.Contains(fmt.Sprint(itemLabels(w.scriptFormatMenu().Items)), T("Copy to My Formats…"))
			}},
			inMenu("File", "file.addSettings"), inPalette("my formats", "file.addSettings")}},
		{"Paper", []findRoute{onRibbon("Page", "Format", "page.paper"), inMenu("Page", "page.paper"),
			inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.paperSelect }), inPrefs("paper", pageSetupPref), inPalette("a4", "page.paper")}},
		{"Print the title page", []findRoute{onRibbon("Page", "Title Page", "page.titlePage"), inMenu("Page", "page.titlePage"),
			inPageSetup("pdf", tp), inPrefs("title page", pageSetupPref), inPalette("print title page", "page.titlePage")}},
		{"Title page template (the script's)", []findRoute{onRibbon("Page", "Title Page", "page.titleTemplate"), inMenu("Page", "page.titleTemplate"),
			{"Title Page tab > Template (the cursor in the title page)", func(t *testing.T, w *MainWindow) bool { return groupHas("Title Page", "Template", titleTemplateHome) }},
			inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.titleTemplateSelect }), inPalette("title page template", "page.titleTemplate")}},
		{"Scene numbers in print", []findRoute{onRibbon("Page", "Numbers", "set.sceneNumbers"), onRibbon("Production", "Options", "set.sceneNumbers"),
			inMenu("Page", "set.sceneNumbers"), inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.sceneNumbersSelect }),
			inPrefs("scene numbers", pageSetupPref), inPalette("print scene numbers", "set.sceneNumbers")}},
		{"CONTINUED where a scene breaks", []findRoute{onRibbon("Page", "Numbers", "set.continueds"), onRibbon("Production", "Options", "set.continueds"),
			inMenu("Page", "set.continueds"), inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.continuedsCheck }),
			inPrefs("continued", pageSetupPref), inPalette("continued", "set.continueds")}},
		{"(MORE) and (CONT'D)", []findRoute{onRibbon("Page", "Numbers", "page.more"), inMenu("Page", "page.more"),
			inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.paginationMore }),
			inPrefs("cont'd", pageSetupPref), inPalette("cont'd", "page.more")}},
		{"Page breaks", []findRoute{onRibbon("Page", "Format", "page.breaks"), inMenu("Page", "page.breaks"),
			inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.paginationSelect }),
			inPrefs("page breaks", pageSetupPref), inPalette("widows", "page.breaks")}},
		{"Revision marks in print", []findRoute{onRibbon("Page", "Marks", "page.revisions"), inMenu("Page", "page.revisions"),
			{"Page Setup (PDF, FDX, FDR), once a revision is issued", func(t *testing.T, w *MainWindow) bool { return pageSetupApplies("pdf", true).revisions }},
			inPrefs("revision marks", pageSetupPref), inPalette("revision marks", "page.revisions")}},
		{"Revision marks since (the editor's)", []findRoute{onRibbon("Production", "Options", "set.revisionMarks"), onRibbon("Page", "Marks", "set.revisionMarks"),
			inPrefs("revision marks", revisionMarksPref), inPalette("revision marks since", "set.revisionMarks")}},
		{"Scene colours in print", []findRoute{onRibbon("Page", "Marks", "page.colors"), inMenu("Page", "page.colors"),
			inPageSetup("html", func(p *pageSetupDlg) fyne.CanvasObject { return p.colorsCheck }), inPrefs("colors", pageSetupPref), inPalette("colors", "page.colors")}},
		{"Colour style", []findRoute{onRibbon("Page", "Marks", "page.colorStyle"), inMenu("Page", "page.colorStyle"),
			inPageSetup("html", func(p *pageSetupDlg) fyne.CanvasObject { return p.colorStyleSelect }), inPalette("colour style", "page.colorStyle")}},
		{"A translation under the same name (the script's)", []findRoute{onRibbon("Page", "Translations", "page.nameOnce"), inMenu("Page", "page.nameOnce"),
			inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.dualNamesCheck }), inPrefs("translation", pageSetupPref),
			inPalette("translation", "page.nameOnce")}},
		{"Dual dialogue's shared parenthetical", []findRoute{onRibbon("Page", "Translations", "page.paren"), inMenu("Page", "page.paren"),
			inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.parenMergeSelect }), inPrefs("dual dialogue", pageSetupPref),
			inPalette("dual dialogue", "page.paren")}},
		{"After (CONT'D) in a dual dialogue over a page", []findRoute{onRibbon("Page", "Translations", "page.dualContd"), inMenu("Page", "page.dualContd"),
			inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.dualContdSelect }), inPrefs("dual dialogue", pageSetupPref),
			inPalette("dual dialogue over a page", "page.dualContd"), inPalette("cont'd dual", "page.dualContd")}},
		{"Header and footer, FDX template (Page Setup's own)", []findRoute{inPageSetup("pdf", func(p *pageSetupDlg) fyne.CanvasObject { return p.headerBox }),
			inPageSetup("fdx", func(p *pageSetupDlg) fyne.CanvasObject { return p.templateEntry }),
			inPrefs("header", pageSetupPref), inPalette("header", "file.pageSetup")}},
		{"Page Setup itself", []findRoute{onRibbon("Page", "Print", "file.pageSetup"), onRibbon("File", "Output", "file.pageSetup"),
			onRibbon("Production", "Options", "file.pageSetup"), onRibbon("Preview", "Setup", "preview.pageSetup"),
			inMenu("File", "file.pageSetup"), inMenu("Page", "file.pageSetup"),
			{"Export dialog's Page Setup…", func(t *testing.T, w *MainWindow) bool {
				ed := NewExportDialog(w)
				return ed.pageLine != nil && pageSetupButton(w, ed.pageLine.box)
			}},
			{"Print dialog's Page Setup…", func(t *testing.T, w *MainWindow) bool {
				d := w.showPrint()
				defer d.Hide()
				return pageSetupButton(w, w.fyneWindow.Canvas().Overlays().Top())
			}},
			{"the preview pane's Page Setup…", func(t *testing.T, w *MainWindow) bool { return pageSetupButton(w, w.previewLine().box) }},
			inPrefs("page setup", pageSetupPref), inPalette("page setup", "file.pageSetup"), inPalette("margins", "file.pageSetup")}},
		{"Preview", []findRoute{onRibbon("Page", "Print", "view.preview"), onRibbon("View", "Show", "view.preview"), inMenu("View", "view.preview"),
			{"the top row", func(t *testing.T, w *MainWindow) bool { return containsHome(commands().topRow, "view.preview") }},
			inPalette("preview", "view.preview")}},
		{"Language of new scripts", []findRoute{onRibbon("File", "New", "set.newLanguage"), inMenu("File", "set.newLanguage"),
			inPrefs("language", "script-language"), inPalette("language for new scripts", "set.newLanguage")}},
		{"Interface language", []findRoute{inPrefs("interface language", uiLanguagePref), inPalette("interface language", "app.preferences")}},
		{"Editor keys (vim, helix)", []findRoute{onRibbon("Edit", "Settings", "set.editorKeys"), inPrefs("vim", "editor-keys"), inPalette("editor keys", "set.editorKeys")}},
		{"Theme, light or dark", []findRoute{onRibbon("View", "Window", "set.theme"), inPrefs("dark", themeVariantPref), inPalette("theme", "set.theme")}},
		{"Font and text size", []findRoute{onRibbon("View", "Window", "set.font"), onRibbon("View", "Window", "set.textLarger"), inPrefs("font", "font-family"), inPalette("larger text", "set.textLarger")}},
		{"Ribbon or menus", []findRoute{onRibbon("View", "Window", "set.ribbon"), inMenu("View", "set.ribbon"), inPrefs("ribbon", lookPref), inPalette("ribbon", "set.ribbon")}},
		{"Line numbers, status bar, toolbar", []findRoute{onRibbon("View", "Show", "set.lineNumbers"), onRibbon("View", "Show", "set.statusBar"), inMenu("View", "set.toolbar"),
			inPrefs("line numbers", "show-line-numbers"), inPalette("line numbers", "set.lineNumbers")}},
		{"Production: breakdown and schedule", []findRoute{onRibbon("Production", "Break Down", "production.tag"), inMenu("Production", "production.breakdown"),
			inPalette("break down", "production.breakdown"), inPalette("stripboard", "production.stripboard")}},
		{"Import someone's version", []findRoute{onRibbon("Versions", "Versions", "versions.import"), inMenu("Versions", "versions.import"), inMenu("File", "versions.import"),
			inPalette("import as version", "versions.import"), inPalette("revised pdf", "versions.import")}},
		{"Put revised pages over a version", []findRoute{inMenu("Versions", "versions.import"), inMenu("File", "versions.import"),
			onRibbon("Versions", "Versions", "versions.import"), inMenu("File", "file.mergeChanges"),
			inPalette("revised pages", "versions.import"), inPalette("put pages over", "versions.import"), inPalette("blue pages", "versions.import")}},
		{"Merge a PDF someone sent back", []findRoute{inMenu("File", "file.mergeChanges"), onRibbon("Versions", "Compare", "file.mergeChanges"),
			inPalette("merge changes", "file.mergeChanges")}},
		{"Versions style", []findRoute{onRibbon("Versions", "Options", "versions.style"), inMenu("Versions", "versions.style"), inPrefs("versions style", revisionStylePref)}},
		{"Suggest from the source", []findRoute{onRibbon("Adaptation", "Options", "set.suggest"), inPrefs("suggest", suggestPref), inPalette("suggest", "set.suggest")}},
		{"Heading pattern (a format's, Edit Format… > Elements > scene)", []findRoute{inPrefs("heading pattern", "script-format"), inPrefs("scene heading", "script-format")}},
		{"OCR languages (every installed model, and English)", []findRoute{inPrefs("ocr", ocrEngineRow), inPrefs("tesseract", ocrEngineRow)}},
		{"Step through the differences from a version", []findRoute{onRibbon("Revision", "Show", "revision.show.diffs"),
			onRibbon("Compare", "Changes", "compare.stepThrough"), inPalette("differences from", "revision.show.diffs"),
			inPalette("step through changes", "revision.show.diffs"), inPalette("changes since a version", "revision.show.diffs")}},
		{"Notes meant printed (a sound cue in [[…]])", []findRoute{onRibbon("Revision", "All at Once", "revision.notesMeantPrinted"),
			onRibbon("Fix-Up", "Fix", "revision.notesMeantPrinted"), inPalette("sfx", "revision.notesMeantPrinted"),
			inPalette("notes meant printed", "revision.notesMeantPrinted"), inPalette("sound cue", "revision.notesMeantPrinted")}},
		{"Hide the title page (the view)", []findRoute{onRibbon("View", "Open Alone", "view.hideTitlePage"), inMenu("View", "view.hideTitlePage"), inPalette("hide title page", "view.hideTitlePage")}},
	}
}

// Every place someone would look for a setting leads to it: the Page
// tab, the menus (the Menus look has no ribbon), Page Setup for each
// format, Preferences' search, the palette. The script is an import with
// a layout of its own (Joop's case: scan, copy the format over, start a
// new script in it).
func TestFindability(t *testing.T) {
	w, _ := importWithLook(t)
	var table strings.Builder
	table.WriteString("| Setting | Where one looks | |\n|---|---|---|\n")
	for _, s := range findTable() {
		for i, r := range s.routes {
			ok := r.ok(t, w)
			if !ok {
				t.Errorf("%s: not at %s", s.setting, r.where)
			}
			name := ""
			if i == 0 {
				name = s.setting
			}
			fmt.Fprintf(&table, "| %s | %s | %s |\n", name, r.where, map[bool]string{true: "✓", false: "✗"}[ok])
		}
	}
	if p := os.Getenv("AUDIT_TABLE"); p != "" {
		_ = os.WriteFile(p, []byte(table.String()), 0o644)
	}
}
