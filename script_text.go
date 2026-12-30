// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"path/filepath"
	"strings"

	"github.com/LaPingvino/lexington/fountain"
)

// The script's text as it is on disk, which is not always the text in
// the editor: a screenplay in another language than the standard one
// (Lexington's configuration: English by default) is written
// in its own words only where its language says so (fountain_dialect.go).
//
//   - film.eo.fountain: the name says the language; the text is as
//     written (Lexington's convention, a dialect of Fountain).
//   - film.fountain: standard Fountain. A script in another language is
//     written with force marks, its language in a last line of the
//     boneyard, "/* Language: eo */", which no app prints; Accolade takes
//     both back when it reads the file. Only a language said (the name,
//     that line, the rename editor, Script Language, Save As) is written
//     so: one assumed from the preferences, for a file that says none,
//     leaves the text as it is.
//   - a bundle: text.eo.fountain as written, the one Accolade reads, and
//     text.fountain as standard Fountain beside it for other apps (an
//     .accolade may leave that out); the language in info.json
//     (bundle.go). If another app changed text.fountain, that change wins
//     when the bundle is opened, and the script before it is kept as a
//     draft.
//
// A Markdown document has no language here.

// languageLinePrefix starts the line keeping a plain file's language
// (Lexington's: fountain.LanguageLine).
const languageLinePrefix = fountain.LanguageLinePrefix

// withLanguageLine is a standard Fountain text with the line saying its
// language after it.
func withLanguageLine(text, lang string) string {
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + "\n" + languageLinePrefix + lang + " */\n"
}

// cutLanguageLine takes the language line off a text: the text before it
// and the language, ok false if it has none (or names no language known
// here).
func cutLanguageLine(text string) (string, string, bool) {
	at, lang := fountain.LanguageLine(text)
	if lang = languageKey(lang); at < 0 || lang == "" {
		return text, "", false
	}
	return text[:at], lang, true
}

// plainFileText is a plain screenplay file's text as the editor has it,
// and its language: as the name says (film.eo.fountain), else the
// language line's, its force marks taken back; else "", the text as it
// is (the preferences' language assumed, which changes nothing written).
func plainFileText(path, text string) (string, string) {
	if l := languageOf(path); l != "" {
		return text, l
	}
	if before, l, ok := cutLanguageLine(text); ok {
		return dialectFountain(before, l), l
	}
	return text, ""
}

// plainFileForm is a plain screenplay file's text for the editor's text
// in language lang, as the file's name says to write it.
func plainFileForm(path, text, lang string) string {
	return machineLex().plainFileForm(path, text, lang)
}

func (c lexConf) plainFileForm(path, text, lang string) string {
	if languageOf(path) != "" || !c.dialect(lang) {
		return text
	}
	return withLanguageLine(c.standardFountain(text, lang), lang)
}

// writesBundle tells whether saving to path writes a bundle (a plain
// .highland stays plain).
func (w *docFile) writesBundle(path string) bool {
	inBundle := bundleKindOf(path) != notBundle || w.bundle != nil && sameFile(path, w.bundle.Path) // a folder opened as one
	return inBundle && (w.bundle != nil || !w.isPlainBundle(path))
}

// scriptTexts are the texts saving to path writes for the editor's
// text: the file's (a bundle's text.fountain), and a bundle's text in
// the language ("" none, for the standard language and Markdown).
func (w *docFile) scriptTexts(path, text string) (main, native string, hasNative bool) {
	switch {
	case w.markdown:
		// the document language in front matter (lang:), as
		// other tools read it; a bundle keeps it in info.json too.
		// The buffer is the truth when it has front matter: a
		// hand-edited (or hand-removed) lang: is what is saved,
		// and the metadata follows it, never the other way round
		// (setting the language updates the buffer itself,
		// document_language.go).
		if markdownHasFrontMatter(text) {
			w.docLanguage = markdownDocumentLanguage(text)
			return text, "", false
		}
		return withMarkdownDocumentLanguage(text, w.docLanguage), "", false
	case w.writesBundle(path):
		if c := w.lex(); c.dialect(w.language) {
			return c.standardFountain(text, w.language), text, true
		}
		return text, "", false
	}
	main = text
	if w.languageSaid { // only assumed: written as it is
		main = w.lex().plainFileForm(path, text, w.language)
	}
	// the document language's own boneyard line, after the
	// script language's (document_language.go)
	return withDocumentLanguageLine(main, w.docLanguage), "", false
}

// keepsFountainCopy tells whether a bundle at path keeps text.fountain
// beside its language's text: always, but an .accolade as chosen.
func (w *docFile) keepsFountainCopy(path string) bool {
	return !w.noFountainCopy || !strings.EqualFold(filepath.Ext(strings.TrimRight(path, `/\`)), typeAccolade.ext)
}
