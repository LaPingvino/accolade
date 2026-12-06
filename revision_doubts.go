// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"

	"fyne.io/fyne/v2"
)

// Import notes on the Revision tab (Joop, 2026-12-06): a PDF import's
// readings in doubt (doubts.go) are open items too, to step through
// with Next and Previous (F8) beside the to-dos and the findings, shown
// or not by Show > Import, and settled where they are: Take an
// alternative, Keep the reading. The Import Notes pane stays their list
// (its groups, a group taken through a preview); the Notes pane does
// not list them. Nothing is kept but the notes in the text.

// importItems are the script's import notes as open items, in its
// order: each from its reading (the text right before its note, where
// that is what it read) to the note's end, so that the cursor on the
// word in doubt is on it, and Next puts it there.
func importItems(text string) []openItem {
	notes := importNotesOf(text)
	if len(notes) == 0 {
		return nil
	}
	r := []rune(text)
	out := make([]openItem, 0, len(notes))
	for _, n := range notes {
		if n.Start < 0 || n.End > len(r) || n.Start > n.End {
			continue
		}
		start := n.Start
		if !n.Rows && n.Reading != "" { // its reading before it, a space or two between
			ls := n.Start
			for ls > 0 && r[ls-1] != '\n' {
				ls--
			}
			before := string(r[ls:n.Start])
			trimmed := strings.TrimRight(before, " \t")
			if strings.HasSuffix(trimmed, n.Reading) {
				start = ls + len([]rune(trimmed)) - len([]rune(n.Reading))
			}
		}
		out = append(out, openItem{Kind: openImport, Shape: shapeImport, Start: start, End: n.End, Line: n.Line,
			Raw: string(r[start:n.End]), Text: doubtWords(n), CtxLine: -1, Section: -1})
	}
	return out
}

// doubtWords is what an import note says, as the status bar and the
// readout's tooltip name it: “jews” or “Jews”?
func doubtWords(n importNote) string {
	alts := make([]string, len(n.Alternatives))
	for a, alt := range n.Alternatives {
		alts[a] = "“" + readingText(n.Doubt, alt) + "”"
	}
	return T("“%s” or %s?", readingText(n.Doubt, n.Reading), strings.Join(alts, T(" or ")))
}

// withImports are items with the import notes (or the differences from
// a version) put in among them by place (the unsorted notes still last).
func withImports(items, imports []openItem) []openItem {
	if len(imports) == 0 {
		return items
	}
	out := make([]openItem, 0, len(items)+len(imports))
	k := 0
	for _, it := range items {
		for k < len(imports) && (it.Kind == openUnsorted || imports[k].Start < it.Start) {
			out = append(out, imports[k])
			k++
		}
		out = append(out, it)
	}
	return append(out, imports[k:]...)
}

// importNoteOf is the import note an item is, as the text has it now.
func (w *MainWindow) importNoteOf(it openItem) (importNote, bool) {
	if it.Kind != openImport || w.textEditor == nil {
		return importNote{}, false
	}
	for _, n := range importNotesOf(w.textEditor.Text()) {
		if n.End == it.End {
			return n, true
		}
	}
	return importNote{}, false
}

// currentImportNote is the import note at the cursor; false (said in the
// status bar) if there is none.
func (w *MainWindow) currentImportNote(what string) (importNote, bool) {
	if w.inSource(what) {
		return importNote{}, false
	}
	it, ok := w.currentItem(what)
	if !ok {
		return importNote{}, false
	}
	n, ok := w.importNoteOf(it)
	if !ok {
		w.setStatus(T("%s is for an import note: a reading in doubt that a PDF import or a check of the script noted (Review Import Notes lists them)", what))
	}
	return n, ok
}

// keepReading keeps the reading of the import note at the cursor, the
// note taken out: one undo step.
func (w *MainWindow) keepReading() {
	if n, ok := w.currentImportNote(T("Keep Reading")); ok {
		w.takeImportNote(n, -1)
		w.openChanged()
	}
}

// keepCurrent is the Revision tab's Keep: a finding kept as a revision
// note, an import note's reading kept as read.
func (w *MainWindow) keepCurrent() {
	it, ok := w.currentItem(T("Keep"))
	if !ok {
		return
	}
	switch it.Kind {
	case openImport:
		w.keepReading()
		return
	case openDiff:
		w.keepMine()
		return
	}
	w.keepFinding(it)
}

// takeMenu is Take's menu: the import note at the cursor's alternatives,
// each to take there, or there and on every line like it (previewed).
func (w *MainWindow) takeMenu() *fyne.Menu {
	var items []*fyne.MenuItem
	if ed, src := w.revEditor(); ed != nil && !src {
		items = append(items, w.takeItems(ed.CursorOffset())...)
	}
	if w.onDiff() {
		items = append([]*fyne.MenuItem{fyne.NewMenuItem(T("Take Theirs"), w.takeTheirs)}, items...)
	}
	if len(items) == 0 { // the cursor on none: the list of them (and the palette finds Take)
		items = append(items, fyne.NewMenuItem(T("All Import Notes…"), w.showImportNotes))
	}
	return fyne.NewMenu(T("Take Alternative"), items...)
}

// takeItems are the take items of the import note shown at cur.
func (w *MainWindow) takeItems(cur int) []*fyne.MenuItem {
	items := w.shownOpenItems()
	i := currentOpen(items, cur)
	if i < 0 {
		return nil
	}
	n, ok := w.importNoteOf(items[i])
	if !ok {
		return nil
	}
	var out []*fyne.MenuItem
	for a, alt := range n.Alternatives {
		out = append(out, fyne.NewMenuItem(T("Take “%s”", shortReading(readingText(n.Doubt, alt), 40)), func() {
			w.takeImportNote(n, a)
			w.openChanged()
		}))
		if _, ok := noteRule(n, a); ok {
			out = append(out, fyne.NewMenuItem(T("Take “%s” and All Like It…", shortReading(readingText(n.Doubt, alt), 40)), func() { w.previewNoteRule(n, a) }))
		}
	}
	return out
}

// keepNamed is Keep's name on the ribbon: what it keeps now.
func (w *MainWindow) keepNamed() string {
	if ed, src := w.revEditor(); ed != nil && !src {
		items := w.shownOpenItems()
		if i := currentOpen(items, ed.CursorOffset()); i >= 0 {
			if n, ok := w.importNoteOf(items[i]); ok {
				return T("Keep “%s”", shortReading(readingText(n.Doubt, n.Reading), 40))
			}
			if items[i].Kind == openDiff {
				return T("Keep Mine: %s", firstLine(items[i].Text))
			}
		}
	}
	return T("Keep as Revision Note")
}

// reveal shows the row of the import note that ends at end in the
// Import Notes pane (Next steps there too: one list, two places).
func (p *doubtsPanel) reveal(end int) {
	for i, r := range p.rows {
		if r.note >= 0 && p.groups[r.group].Notes[r.note].End == end {
			p.list.ScrollTo(i)
			return
		}
	}
}

// importsShown tells whether Next steps through the import notes (Show >
// Import): on until turned off.
func (w *MainWindow) importsShown() bool { return !w.openHide[openImport] }

// toggleImports shows or hides the import notes in the stepping.
func (w *MainWindow) toggleImports() {
	w.openHide[openImport] = !w.openHide[openImport]
	w.ribbonRefresh()
}

// onDiff tells whether the cursor is on a difference from a version
// (revision_diffs.go): Take and Keep take or keep it.
func (w *MainWindow) onDiff() bool {
	ed, src := w.revEditor()
	if ed == nil || src || w.diffs == nil {
		return false
	}
	items := w.shownOpenItems()
	i := currentOpen(items, ed.CursorOffset())
	return i >= 0 && items[i].Kind == openDiff
}

// keepLabel is Keep's label on the ribbon: on a difference, Keep Mine
// (over two lines, as narrow as Keep).
func (w *MainWindow) keepLabel() string {
	if w.onDiff() {
		return T("Keep Mine")
	}
	return T("Keep")
}

// takeNamed is Take's name: what it takes now.
func (w *MainWindow) takeNamed() string {
	if w.onDiff() {
		return T("Take Theirs")
	}
	return T("Take Alternative")
}
