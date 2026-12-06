// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2/theme"

	"github.com/LaPingvino/lexington/rules"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The contextual ribbon tabs (LOOP.md, CONTEXTUAL RIBBON TABS), each
// like the Preview tab (previewtab.go): there only while its context is.
//
//   - Fix-Up, after a script is imported from a PDF or Final Draft, until
//     it is saved or Done Fixing: Fix Lines Like This…, the rules the
//     script keeps applied again, and for a PDF reading it again with OCR
//     and the garbled-text check. It comes to the front as the import
//     comes (that is the work then). A Word document imports as a
//     Markdown document (File > Import as Markdown…), where the fixer,
//     a screenplay's, does not apply: it has no Fix-Up tab.
//   - Title Page, while the cursor is in the title page: a key to add
//     (Title, Credit, Author, Source, Draft date, Contact, Notes,
//     Copyright), in the script's language's words where Lexington has
//     them (العنوان in Arabic), the Title Page… dialog, and To the Script.
//     It does not come to the front by itself (a new script's cursor
//     starts in its title page): it is there, beside the others.

// contextEnv fills in what the contextual tabs' rules look at.
func (w *MainWindow) contextEnv(e *cmdEnv) {
	if w.textEditor != nil {
		w.fixupEnv(e, w.textEditor.Text())
	}
	e.titlePage = w.inTitlePage && !w.markdown && !e.away
}

// fixupEnv fills in the Fix-Up tab's: an import being fixed up, from a
// PDF, with corrections kept (text: the script's).
func (w *docFile) fixupEnv(e *cmdEnv, text string) {
	e.fixup = w.fixupFrom != "" && !w.markdown
	e.fixupPDF = e.fixup && strings.EqualFold(filepath.Ext(w.fixupFrom), ".pdf")
	if e.fixup {
		e.fixupRules = len(scriptCorrections(text)) > 0
	}
}

// The rules of the contextual tabs' commands.
func fixingUp(e cmdEnv) bool     { return e.fixup }
func fixingUpPDF(e cmdEnv) bool  { return e.fixupPDF }
func keptFixRules(e cmdEnv) bool { return e.fixupRules }
func inTitlePage(e cmdEnv) bool  { return e.titlePage }

// startFixUp: an import is in the window, from path (its Fix-Up tab).
func (w *MainWindow) startFixUp(path string) {
	w.fixupFrom = path
	w.ribbonRefresh()
}

// endFixUp: saved, or done fixing (the tab goes).
func (w *MainWindow) endFixUp() {
	if w.fixupFrom == "" {
		return
	}
	w.fixupFrom = ""
	w.ribbonRefresh()
}

// doneFixing is Done Fixing: the Fix-Up tab goes (its commands stay in
// Edit > Fix Lines Like This…).
func (w *MainWindow) doneFixing() {
	w.endFixUp()
	w.setStatus(doneFixingSaid())
}

// doneFixingSaid is what Done Fixing says.
func doneFixingSaid() string {
	return T("Done fixing up: Fix Lines Like This… stays in the Edit menu and on the Edit tab")
}

// applyKeptRules applies the corrections the script keeps again, asking
// first.
func (w *MainWindow) applyKeptRules() {
	cs := scriptCorrections(w.textEditor.Text())
	if len(cs) == 0 {
		w.setStatus(T("The script keeps no corrections yet: Fix Lines Like This… makes one"))
		return
	}
	w.askApplySaved(cs, nil)
}

// pdfOfImport is the PDF the script was imported from, if it is still
// there ("" and a status if not).
func (w *MainWindow) pdfOfImport() string {
	p, say := w.importedPDF()
	if say != "" {
		w.setStatus(say)
	}
	return p
}

// importedPDF is the PDF the script was imported from, if it is still
// there; else "" and why not.
func (w *docFile) importedPDF() (string, string) {
	p := w.fixupFrom
	if p == "" || !strings.EqualFold(filepath.Ext(p), ".pdf") {
		return "", T("This script was not imported from a PDF")
	}
	if _, err := os.Stat(p); err != nil {
		return "", T("%s is not there any more: it cannot be read again", filepath.Base(p))
	}
	return p, ""
}

// checkGarbled says how the imported PDF's pages read: scanned (no text
// of their own), with text that looks garbled (a poor OCR's), or clean.
func (w *MainWindow) checkGarbled() {
	p := w.pdfOfImport()
	if p == "" {
		return
	}
	w.setStatus(garbledReport(filepath.Base(p), pdfPagesOf(p)))
}

// garbledReport is the garbled-text check's words for n.
func garbledReport(name string, n pdfPages) string {
	if n.pages == 0 {
		return T("%s: its pages could not be read", name)
	}
	if n.scanned+n.garbled == 0 {
		return T("%s: all %s have clean text of their own — nothing for OCR to read again", name, TN(n.pages, "%d page", "%d pages"))
	}
	var parts []string
	if n.scanned > 0 {
		parts = append(parts, T("%s (no text: read with OCR)", TN(n.scanned, "%d scanned page", "%d scanned pages")))
	}
	if n.garbled > 0 {
		parts = append(parts, T("%s whose text looks garbled", TN(n.garbled, "%d page", "%d pages")))
	}
	return T("%s: of %s, %s — Read with OCR Again… reads them with OCR", name, TN(n.pages, "%d page", "%d pages"), strings.Join(parts, ", "))
}

// ocrAgain reads the imported PDF again with OCR, its scans and the pages
// whose text looks garbled, asking the language first; the fixes made
// since are replaced (asked first), the kept rules offered again.
func (w *MainWindow) ocrAgain() {
	p := w.pdfOfImport()
	if p == "" {
		return
	}
	n := pdfPagesOf(p)
	langs, tesseract := ocrLanguages()
	if n.scanned+n.garbled == 0 {
		w.setStatus(garbledReport(filepath.Base(p), n))
		return
	}
	if len(langs) == 0 {
		w.setStatus(T("There is no OCR here to read the scanned pages with"))
		return
	}
	read := func() {
		w.askOCRLanguage(n, w.guessOCRLanguage(languageOf(p), langs), langs, tesseract,
			func(lang string, ocrText bool) {
				w.readPDFOpened(p, pdfRead{ocrLang: lang, ocrText: ocrText || n.garbled > 0})
			},
			func() { w.readPDFOpened(p, pdfRead{}) })
	}
	if w.textEditor.Text() == w.filledWith {
		read()
		return
	}
	showConfirmDialog(T("Read the PDF Again"),
		T("The script as changed since the import is replaced by the PDF read again. The rules kept in its Fix-Up block are offered again after it."),
		func(ok bool) {
			if ok {
				read()
			}
		}, w.fyneWindow)
}

// fixUpTab is the Fix-Up tab's layout.
func fixUpTab() ribbonTab {
	return ribbonTab{title: "Fix-Up", contextual: true, forward: true, when: fixingUp, groups: []ribbonGroup{
		{title: "Fix", homes: []home{big("edit.fixLines"), at("fixup.applyRules"), at("revision.notesMeantPrinted")}},
		// its readings in doubt, by group (doubts_pane.go)
		{title: "PDF", when: fixingUpPDF, homes: []home{big("edit.importNotes"), big("fixup.ocrAgain"), at("fixup.checkText")}},
		// an import's own layout (a Final Draft file's), or the standard
		// nearest to it (format_local.go): where one looks right after
		{title: "Format", homes: []home{at("format.scriptFormat")}},
		{title: "Done", homes: []home{big("file.save"), big("fixup.done")}},
	}}
}

// The title page.

// titleKeys are the keys the Title Page tab adds, the standard ones.
var titleKeys = []string{TL("Title"), TL("Credit"), TL("Author"), TL("Source"), TL("Draft date"), TL("Contact"), TL("Notes"), TL("Copyright")}

// titleKeyMore: the key's value is lines of its own under it.
func titleKeyMore(std string) bool { return std == "Contact" || std == "Notes" }

// titleKeyIn is std's key in language l: std itself if l writes it as it
// is (hi: English first, not a mix of its scripts' words), else its own,
// the shortest, else std.
func titleKeyIn(l rules.Language, std string) string {
	if l.TitleKeys[std] == std {
		return std
	}
	var own []string
	for k, v := range l.TitleKeys {
		if v == std {
			own = append(own, k)
		}
	}
	if len(own) == 0 {
		return std
	}
	slices.SortFunc(own, func(a, b string) int {
		if d := len([]rune(a)) - len([]rune(b)); d != 0 {
			return d
		}
		return strings.Compare(a, b)
	})
	return own[0]
}

// titleKeyHere is std's key in the script's language.
func (w *MainWindow) titleKeyHere(std string) string {
	if w.settings == nil {
		return std
	}
	return titleKeyIn(w.lex().Language(w.language), std)
}

// titleKeyIs reports whether key is std (its own word or the language's).
func titleKeyIs(l rules.Language, key, std string) bool {
	key = strings.TrimSpace(key)
	return strings.EqualFold(key, std) || l.TitleKeys[key] == std
}

// titlePageLines is how many lines the title page takes in text: its
// fields to the first blank line (one just added, its value not typed yet,
// counted in), 0 if the script has none.
func titlePageLines(text string) int {
	head := text
	if i := strings.Index(text, "\n\n"); i >= 0 {
		head = text[:i]
	}
	lines := strings.Split(head, "\n")
	if len(lines) == 0 || !isTitleField(lines[0], lines, 0) {
		return 0
	}
	return len(lines)
}

// followTitlePage sees whether the cursor is in the title page (the
// Title Page tab), the ribbon made again only when that changes.
func (w *MainWindow) followTitlePage(line int) {
	in := w.currentElement == "Title Page"
	if !in && !w.markdown && w.textEditor != nil && line < 60 {
		in = line < titlePageLines(w.textEditor.Text())
	}
	if in != w.inTitlePage {
		w.inTitlePage = in
		w.ribbonFollow()
	}
}

// addTitleKey adds std's key to the title page, in the script's
// language, after the field the cursor is on; the cursor after it to
// type its value. One there already: the cursor goes to it.
func (w *MainWindow) addTitleKey(std string) {
	if w.scriptAway(T("Title Page")) {
		return
	}
	addTitleKeyIn(w, std)
	w.focusMain()
}

// addTitleKeyIn is addTitleKey in any session.
func addTitleKeyIn(s session, std string) {
	w, e := s.doc(), s.scriptEditor()
	l := w.lex().Language(w.language)
	key := std
	if w.settings != nil {
		key = titleKeyIn(l, std)
	}
	text := e.Text()
	lines := strings.Split(text, "\n")
	end := max(titlePageLines(text), titlePageEnd(lines))
	offset := func(line int) int { // the rune offset of line's start
		n := 0
		for _, s := range lines[:line] {
			n += len([]rune(s)) + 1
		}
		return n
	}
	for i := 0; i < end && i < len(lines); i++ {
		if k, _, ok := strings.Cut(lines[i], ":"); ok && !strings.HasPrefix(lines[i], " ") && !strings.HasPrefix(lines[i], "\t") && titleKeyIs(l, k, std) {
			e.SetCursorOffset(offset(i) + len([]rune(lines[i])))
			s.setStatus(T("The title page has %s already: the cursor is on it", key))
			return
		}
	}
	line, _ := e.Buffer().Position(e.CursorOffset())
	at := min(line, end)
	if at < len(lines) && strings.TrimSpace(lines[at]) != "" {
		at++
		for at < len(lines) && at < end && (strings.HasPrefix(lines[at], "\t") || strings.HasPrefix(lines[at], "   ")) {
			at++ // the field's lines under it
		}
	}
	ins := key + ": "
	if titleKeyMore(std) {
		ins = key + ":\n    "
	}
	var pos int
	put := ins + "\n"
	switch {
	case end == 0: // no title page yet: one, a blank line before the script
		pos, put = 0, ins+"\n\n"
	case at >= len(lines): // the script is its title page alone
		pos, put = len([]rune(text)), "\n"+ins
		if strings.HasSuffix(text, "\n") {
			pos, put = pos-1, "\n"+ins
		}
	default:
		pos = offset(at)
	}
	cursor := pos + len([]rune(ins))
	if strings.HasPrefix(put, "\n") {
		cursor++
	}
	e.Edit(func(b *buffer.Buffer) { b.Replace(pos, pos, put) })
	e.SetCursorOffset(cursor)
	s.setStatus(T("%s added to the title page: type its value", key))
}

// toScript puts the cursor on the script's first line after the title
// page.
func (w *MainWindow) toScript() {
	if w.scriptAway(T("To the Script")) {
		return
	}
	toScriptIn(w.textEditor)
	w.focusMain()
}

// toScriptIn puts e's cursor on the script's first line after the title
// page.
func toScriptIn(e *editor.ScriptEditor) {
	text := e.Text()
	lines := strings.Split(text, "\n")
	end := max(titlePageLines(text), titlePageEnd(lines))
	i := end
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	n := 0
	for _, s := range lines[:min(i, len(lines))] {
		n += len([]rune(s)) + 1
	}
	e.SetCursorOffset(min(n, len([]rune(text))))
}

// titlePageTab is the Title Page tab's layout.
func titlePageTab() ribbonTab {
	var keys []home
	for _, k := range titleKeys {
		keys = append(keys, at(titleKeyID(k)))
	}
	keys = append(keys, at(titleTemplateKeysHome))
	return ribbonTab{title: "Title Page", contextual: true, when: inTitlePage, groups: []ribbonGroup{
		{title: "Template", homes: []home{at(titleTemplateHome), at("view.preview")}},
		{title: "Add", homes: keys},
		{title: "Page", homes: []home{big("file.titlePage"), at("titlepage.toScript")}},
	}}
}

// titleKeyID is the id of the command adding std's key.
func titleKeyID(std string) string {
	return "titlepage.add." + strings.ReplaceAll(strings.ToLower(std), " ", "")
}

// contextCommands are the Fix-Up and Title Page tabs' commands.
func contextCommands() []*command {
	cs := []*command{
		{id: "fixup.applyRules", label: "Apply the Script's Corrections Again…", ribbonLabel: "Its Corrections", icon: res(theme.MediaReplayIcon()),
			tip:  "The corrections the script keeps in its Fix-Up block applied again: how many places each changes first, one undo step",
			when: fixingUp, enabled: keptFixRules, run: (*MainWindow).applyKeptRules},
		{id: "fixup.ocrAgain", label: "Read with OCR Again…", ribbonLabel: "OCR Again", icon: res(theme.ViewRefreshIcon()),
			tip:  "The PDF read again, its scans and its garbled pages with OCR (the language asked first)",
			when: fixingUpPDF, run: (*MainWindow).ocrAgain},
		{id: "fixup.checkText", label: "Check for Garbled Text", ribbonLabel: "Check Text", icon: res(theme.QuestionIcon()),
			tip: "How the PDF's pages read: scanned, garbled (a poor OCR's text) or clean", when: fixingUpPDF, run: (*MainWindow).checkGarbled},
		{id: "fixup.done", label: "Done Fixing", ribbonLabel: "Done", icon: res(theme.ConfirmIcon()),
			tip: "The Fix-Up tab goes (Saving does it too); Fix Lines Like This… stays in Edit", when: fixingUp, run: (*MainWindow).doneFixing},
		{id: "titlepage.toScript", label: "To the Script", icon: res(theme.MoveDownIcon()),
			tip: "The cursor to the script's first line, after the title page", when: inTitlePage, run: (*MainWindow).toScript},
	}
	for _, k := range titleKeys {
		std := k
		label := T("Add %s%s", strings.ToUpper(std[:1]), std[1:])
		if std == "Draft date" {
			label = T("Add Draft Date")
		}
		cs = append(cs, &command{id: titleKeyID(std), label: label, ribbonLabel: std, icon: res(theme.ContentAddIcon()),
			tip:            T("The %s key added to the title page, in the script's language", std),
			ribbonLabelFor: func(w *MainWindow) string { return w.titleKeyHere(std) },
			nameFor:        func(w *MainWindow) string { return T("Add %s to the title page", w.titleKeyHere(std)) },
			when:           inTitlePage, run: func(w *MainWindow) { w.addTitleKey(std) }})
	}
	return cs
}
