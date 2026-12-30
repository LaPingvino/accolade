// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"regexp"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor"
)

// The document's language: the language the text is written in,
// for spell-check, LanguageTool, ghost suggestions and the
// Markov fallback's word completion. It is the document's own,
// stored in its metadata, and distinct from both the interface
// language (Preferences) and the script/format language
// (Script Language: scene headings and Fountain dialect) — a
// script can keep INT./EXT. and be written in Dutch. "" is
// automatic: the global spelling/LanguageTool settings decide,
// as before.
//
// Stored where the document keeps such things: a bundle's
// info.json (documentLanguage), a plain Fountain file's last
// boneyard line ("/* Document language: nl */", beside the
// script language's line, script_text.go), a Markdown file's
// front matter (lang: nl, read and written there). Set it in
// Script > Document Language…, or :document-language in the
// terminal.

var documentLanguageRe = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)

// normalizeDocumentLanguage is a language code as stored
// (nl, pt-PT, zh-Hant), or "" when it is not one.
func normalizeDocumentLanguage(code string) string {
	code = strings.TrimSpace(code)
	if !documentLanguageRe.MatchString(code) {
		return ""
	}
	parts := strings.Split(code, "-")
	parts[0] = strings.ToLower(parts[0])
	for i, p := range parts[1:] {
		if len(p) == 2 {
			parts[i+1] = strings.ToUpper(p)
		} else if len(p) == 4 {
			parts[i+1] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		}
	}
	return strings.Join(parts, "-")
}

// documentLanguageChoices are :document-language's arguments:
// automatic, and the languages with dictionaries (any BCP 47
// code can be typed, for LanguageTool and ghost suggestions).
func documentLanguageChoices(*docFile) []pageOpt {
	opts := []pageOpt{{"auto", TL("auto"), TL("Automatic: the global spelling settings decide")}}
	for _, c := range spellCatalogue {
		opts = append(opts, pageOpt{c.Code, c.Code, c.Name})
	}
	return opts
}

// setDocumentLanguage sets (or clears, with "" or "auto") the
// document's language and says what it now is. The document is
// changed: its metadata is written on save.
func (w *docFile) setDocumentLanguage(code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" || strings.EqualFold(code, "auto") || strings.EqualFold(code, "none") {
		w.docLanguage = ""
		w.hasChanges = true
		return T("Document language: automatic (the global spelling and LanguageTool settings decide)."), nil
	}
	lang := normalizeDocumentLanguage(code)
	if lang == "" {
		return "", fmt.Errorf(T("Not a language code: %q (nl, pt-PT, eo…; auto for automatic)"), code)
	}
	w.docLanguage = lang
	w.hasChanges = true
	return T("Document language: %s. Spell-check, LanguageTool and ghost suggestions follow it; the interface and script languages are unchanged.", lang), nil
}

// documentLanguageSaid is the state as a status line.
func (w *docFile) documentLanguageSaid() string {
	if w.docLanguage == "" {
		return T("Document language: automatic. :document-language <code> sets it (nl, pt-PT, eo…), auto clears it.")
	}
	return T("Document language: %s (spell-check, LanguageTool, ghost suggestions). :document-language auto clears it.", w.docLanguage)
}

// spellDictForDocument is the dictionary for a document
// language: that language's installed dictionary (exact, else
// its base), nil when none is installed — a document set to
// Dutch is never spell-checked as English. "" is the global
// choice, as before.
func spellDictForDocument(docLang string) *spellDict {
	if docLang == "" {
		return spellDictChosen()
	}
	lang := matchSpellLanguage(spellLanguages(), docLang)
	if lang == "" {
		return nil
	}
	d, err := cachedSpellDict(lang)
	if err != nil {
		return nil
	}
	return d
}

// matchSpellLanguage is the installed dictionary for a language
// tag: exact, else the same base language, else "".
func matchSpellLanguage(langs []string, want string) string {
	want = strings.ReplaceAll(strings.TrimSpace(want), "-", "_")
	base := strings.ToLower(strings.Split(want, "_")[0])
	for _, lang := range langs {
		if strings.EqualFold(strings.ReplaceAll(lang, "-", "_"), want) {
			return lang
		}
	}
	for _, lang := range langs {
		if strings.ToLower(strings.Split(strings.ReplaceAll(lang, "-", "_"), "_")[0]) == base {
			return lang
		}
	}
	return ""
}

// languageToolLanguageFor is the language a LanguageTool check
// sends: the document's, else the global setting's.
func languageToolLanguageFor(docLang string) string {
	if docLang != "" {
		return docLang
	}
	return GetSettings().GetString(ltLangPref)
}

// The metadata lines. Fountain: a boneyard line at the end,
// taken off on read and written back on save, as the script
// language's line is. Markdown: front matter lang:, left in
// the text (other tools read it there too); setting the
// language writes it into the buffer, and on save the buffer's
// lang: (hand-edited or removed) is the truth.

const documentLanguageLinePrefix = "/* Document language: "

func withDocumentLanguageLine(text, lang string) string {
	if lang == "" {
		return text
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + "\n" + documentLanguageLinePrefix + lang + " */\n"
}

// cutDocumentLanguageLine takes the document-language line off
// a Fountain text's end (before or after the script language's
// line, which is cut separately).
func cutDocumentLanguageLine(text string) (string, string) {
	trimmed := strings.TrimRight(text, "\n")
	at := strings.LastIndex(trimmed, "\n"+documentLanguageLinePrefix)
	line := ""
	if at >= 0 {
		line = trimmed[at+1:]
	} else if strings.HasPrefix(trimmed, documentLanguageLinePrefix) {
		at, line = -1, trimmed
	} else {
		return text, ""
	}
	lang, ok := strings.CutSuffix(strings.TrimPrefix(line, documentLanguageLinePrefix), " */")
	if !ok {
		return text, ""
	}
	if lang = normalizeDocumentLanguage(lang); lang == "" {
		return text, ""
	}
	if at < 0 {
		return "", lang
	}
	back := trimmed[:at]
	if !strings.HasSuffix(back, "\n") {
		back += "\n"
	}
	return back, lang
}

// markdownHasFrontMatter tells whether text opens with front
// matter (terminated or not): then its lang:, or its absence,
// is the document language as written (script_text.go).
func markdownHasFrontMatter(text string) bool {
	first, _, _ := strings.Cut(text, "\n")
	return strings.TrimSpace(first) == "---"
}

// syncEditorDocumentLanguage writes lang: into a Markdown
// editor's front matter, so the buffer the writer sees is the
// metadata that will be saved (and a hand edit of lang: there
// is honoured on save). One undo step; a screenplay's metadata
// lives outside its text, so nothing to sync there.
func syncEditorDocumentLanguage(e *editor.ScriptEditor, markdown bool, lang string) {
	if e == nil || !markdown {
		return
	}
	old := e.Text()
	if nw := withMarkdownDocumentLanguage(old, lang); nw != old {
		replaceTextIn(e, old, nw)
	}
}

// markdownDocumentLanguage reads lang: from front matter.
func markdownDocumentLanguage(text string) string {
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" || strings.TrimSpace(line) == "..." {
			break
		}
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "lang:"); ok {
			return normalizeDocumentLanguage(strings.Trim(strings.TrimSpace(v), `"'`))
		}
	}
	return ""
}

// withMarkdownDocumentLanguage writes lang: into front matter,
// making front matter when the document has none and a
// language is set; clearing removes the line, and front matter
// left empty goes too.
func withMarkdownDocumentLanguage(text, lang string) string {
	lines := strings.Split(text, "\n")
	hasFM := len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"
	if !hasFM {
		if lang == "" {
			return text
		}
		return "---\nlang: " + lang + "\n---\n\n" + text
	}
	end := -1
	for i, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" || strings.TrimSpace(line) == "..." {
			end = i + 1
			break
		}
	}
	if end < 0 {
		return text // unterminated front matter: leave it alone
	}
	var body []string
	for _, line := range lines[1:end] {
		if strings.HasPrefix(strings.TrimSpace(line), "lang:") {
			continue
		}
		body = append(body, line)
	}
	if lang != "" {
		body = append([]string{"lang: " + lang}, body...)
	}
	if len(body) == 0 {
		rest := strings.Join(lines[end+1:], "\n")
		return strings.TrimPrefix(rest, "\n")
	}
	return "---\n" + strings.Join(body, "\n") + "\n---\n" + strings.Join(lines[end+1:], "\n")
}

// pickDocumentLanguage is Script > Document Language…: the
// catalogue's languages and Automatic in a list, any code
// typed beside it.
func (w *MainWindow) pickDocumentLanguage() {
	opts := documentLanguageChoices(&w.docFile)
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = o.value + " — " + o.short
	}
	choose := widget.NewSelect(labels, nil)
	fyne.SetAccessibleLabel(choose, T("Document language"))
	for i, o := range opts {
		if o.value == w.docLanguage || w.docLanguage == "" && o.value == "auto" {
			choose.SetSelectedIndex(i)
		}
	}
	custom := widget.NewEntry()
	custom.SetPlaceHolder(T("…or any language code: nl, pt-PT, eo, zh-Hant"))
	fyne.SetAccessibleLabel(custom, T("Document language code"))
	info := wrappedLabel(T("The language this document is written in, for spell-check, LanguageTool and ghost suggestions. It is kept in the document's metadata and changes neither the interface language nor the script language (scene headings). Automatic follows the global spelling settings."))
	var d dialog.Dialog
	save := widget.NewButton(T("Set"), func() {
		code := strings.TrimSpace(custom.Text)
		if code == "" && choose.SelectedIndex() >= 0 {
			code = opts[choose.SelectedIndex()].value
		}
		said, err := w.setDocumentLanguage(code)
		if err != nil {
			info.SetText(err.Error())
			return
		}
		syncEditorDocumentLanguage(w.textEditor, w.markdown, w.docLanguage)
		w.spellRefresh()
		w.llm.changed() // an empty document's prompt localises at once
		w.setStatus(said)
		d.Hide()
	})
	save.Importance = widget.HighImportance
	cancel := widget.NewButton(T("Cancel"), func() { d.Hide() })
	body := container.NewVBox(info, choose, custom)
	d = dialog.NewCustomWithoutButtons(T("Document Language"),
		border(nil, w.dialogButtons(cancel, save), nil, nil, body), w.fyneWindow)
	showDialogSized(w.fyneWindow, d, 520, 420)
}

// documentLanguageArg is :document-language in the terminal.
func (t *tuiSession) documentLanguageArg(arg string) error {
	arg = strings.TrimSpace(arg)
	if arg == "" {
		t.setStatus(t.documentLanguageSaid())
		return nil
	}
	said, err := t.setDocumentLanguage(arg)
	if err != nil {
		return err
	}
	syncEditorDocumentLanguage(t.ed, t.markdown, t.docLanguage)
	t.spellRefresh()
	t.llm.changed() // an empty document's prompt localises at once
	t.setStatus(said)
	return nil
}
