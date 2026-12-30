// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The document language is its own: distinct from the script
// language and the interface, stored in metadata, and followed
// by spell-check, LanguageTool and ghost suggestions.
func TestDocumentLanguageMetadata(t *testing.T) {
	for code, want := range map[string]string{
		"nl": "nl", "pt-pt": "pt-PT", "zh-hant": "zh-Hant", "eo": "eo",
		"": "", "n": "", "dutch": "", "nl!": "", "auto": "auto",
	} {
		if got := normalizeDocumentLanguage(code); code != "auto" && got != want {
			t.Errorf("normalizeDocumentLanguage(%q) = %q, want %q", code, got, want)
		}
	}
	// Fountain boneyard line round-trips, beside the script
	// language's line in either order.
	text := "INT. HOUSE - DAY\n\nJONAH\nHello.\n"
	with := withDocumentLanguageLine(text, "nl")
	if back, lang := cutDocumentLanguageLine(with); lang != "nl" || back != text {
		t.Errorf("fountain line: %q %q", back, lang)
	}
	both := withDocumentLanguageLine(withLanguageLine(text, "eo"), "nl")
	back, lang := cutDocumentLanguageLine(both)
	if lang != "nl" {
		t.Fatalf("both lines: doc %q", lang)
	}
	if back, scriptLang, ok := cutLanguageLine(back); !ok || scriptLang != "eo" || back != text {
		t.Errorf("both lines: script %q %q", scriptLang, back)
	}
	// Markdown front matter: read, written, cleared.
	md := "# Title\n\nBody.\n"
	withMD := withMarkdownDocumentLanguage(md, "pt-PT")
	if !strings.HasPrefix(withMD, "---\nlang: pt-PT\n---\n") || markdownDocumentLanguage(withMD) != "pt-PT" {
		t.Errorf("markdown front matter:\n%s", withMD)
	}
	if back := withMarkdownDocumentLanguage(withMD, ""); back != md {
		t.Errorf("markdown cleared:\n%q want %q", back, md)
	}
	kept := withMarkdownDocumentLanguage("---\ntitle: X\nlang: en\n---\nBody.\n", "nl")
	if markdownDocumentLanguage(kept) != "nl" || !strings.Contains(kept, "title: X") {
		t.Errorf("markdown update:\n%s", kept)
	}
}

// A plain file and a bundle keep the document language in
// their metadata across save and reopen, while the script
// language stays what it was.
func TestDocumentLanguageSavedAndRead(t *testing.T) {
	dir := t.TempDir()
	w := &docFile{settings: GetSettings(), language: "en", docLanguage: "nl"}
	path := filepath.Join(dir, "film.fountain")
	main, _, _ := w.scriptTexts(path, "INT. HOUSE - DAY\n\nJONAH\nHallo.\n")
	if err := os.WriteFile(path, []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := w.readScript(path)
	if err != nil {
		t.Fatal(err)
	}
	if r.docLanguage != "nl" || strings.Contains(r.text, "Document language") {
		t.Errorf("plain read: lang %q text %q", r.docLanguage, r.text)
	}
	// Bundle info.json carries it.
	bundlePath := filepath.Join(dir, "film.accolade")
	s, err := w.bundleSaveOf(bundlePath, []byte("INT. HOUSE - DAY\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := saveBundleText(nil, bundlePath, s); err != nil {
		t.Fatal(err)
	}
	r, err = w.readScript(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	if r.docLanguage != "nl" {
		t.Errorf("bundle read: docLanguage %q", r.docLanguage)
	}
}

// Setting it: validation, auto, and the terminal command.
func TestDocumentLanguageSetting(t *testing.T) {
	w := &docFile{}
	if _, err := w.setDocumentLanguage("dutch"); err == nil {
		t.Error("invalid code accepted")
	}
	if _, err := w.setDocumentLanguage("pt-pt"); err != nil || w.docLanguage != "pt-PT" {
		t.Errorf("set pt-pt: %q %v", w.docLanguage, err)
	}
	if _, err := w.setDocumentLanguage("auto"); err != nil || w.docLanguage != "" {
		t.Errorf("auto: %q %v", w.docLanguage, err)
	}
	ts, err := newTUISession(GetSettings(), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := ts.documentLanguageArg("nl"); err != nil || ts.docLanguage != "nl" {
		t.Errorf("tui set: %q %v", ts.docLanguage, err)
	}
	if err := ts.documentLanguageArg(""); err != nil || !strings.Contains(ts.status, "nl") {
		t.Errorf("tui state: %q %v", ts.status, err)
	}
	if err := ts.documentLanguageArg("auto"); err != nil || ts.docLanguage != "" {
		t.Errorf("tui auto: %q %v", ts.docLanguage, err)
	}
	// Distinct from the script language: setting one leaves
	// the other.
	ts.language = "en"
	if err := ts.documentLanguageArg("nl"); err != nil || ts.language != "en" {
		t.Errorf("script language moved: %q", ts.language)
	}
}

// Consumers follow it: dictionary match (never another
// language's), LanguageTool language, ghost dictionary.
func TestDocumentLanguageConsumers(t *testing.T) {
	if got := matchSpellLanguage([]string{"en", "nl", "pt_PT"}, "nl"); got != "nl" {
		t.Errorf("match nl = %q", got)
	}
	if got := matchSpellLanguage([]string{"en", "pt_PT"}, "pt-BR"); got != "pt_PT" {
		t.Errorf("match pt-BR = %q", got)
	}
	if got := matchSpellLanguage([]string{"en"}, "nl"); got != "" {
		t.Errorf("match nl with only en = %q, want none", got)
	}
	if got := languageToolLanguageFor("nl"); got != "nl" {
		t.Errorf("LanguageTool language = %q", got)
	}
	g := &llmGhost{docLangFn: func() string { return "eo" }}
	if g.documentLanguage() != "eo" {
		t.Error("ghost document language not read")
	}
}

// A new document inherits no document language, and a Markdown
// buffer's front matter is the truth both ways: setting the
// language writes lang: into the buffer, and a hand-edited or
// hand-removed lang: is what save writes (the metadata follows
// the buffer, never overwrites it back).
func TestDocumentLanguageMarkdownSync(t *testing.T) {
	w := &MainWindow{}
	w.docLanguage = "nl"
	w.newDocument()
	if w.docLanguage != "" {
		t.Errorf("new document inherited docLanguage %q", w.docLanguage)
	}
	// Hand-edited lang: wins on save, metadata follows.
	d := &docFile{settings: GetSettings(), markdown: true, docLanguage: "en"}
	main, _, _ := d.scriptTexts("note.md", "---\ntitle: X\nlang: nl\n---\nHallo.\n")
	if markdownDocumentLanguage(main) != "nl" || d.docLanguage != "nl" {
		t.Errorf("hand-edited lang: saved %q, docLanguage %q\n%s", markdownDocumentLanguage(main), d.docLanguage, main)
	}
	// Hand-removed lang: clears it.
	main, _, _ = d.scriptTexts("note.md", "---\ntitle: X\n---\nHallo.\n")
	if strings.Contains(main, "lang:") || d.docLanguage != "" {
		t.Errorf("hand-removed lang: docLanguage %q\n%s", d.docLanguage, main)
	}
	// No front matter yet: a set language is written in.
	d.docLanguage = "eo"
	main, _, _ = d.scriptTexts("note.md", "# Saluton\n")
	if markdownDocumentLanguage(main) != "eo" {
		t.Errorf("no front matter, set language not written:\n%s", main)
	}
	// Setting it in the terminal updates the buffer itself.
	ts, err := newTUISession(GetSettings(), "")
	if err != nil {
		t.Fatal(err)
	}
	ts.markdown = true
	ts.ed.SetText("# Title\n\nBody.\n")
	if err := ts.documentLanguageArg("nl"); err != nil {
		t.Fatal(err)
	}
	if markdownDocumentLanguage(ts.ed.Text()) != "nl" {
		t.Errorf("terminal set did not update buffer:\n%s", ts.ed.Text())
	}
	if err := ts.documentLanguageArg("auto"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ts.ed.Text(), "lang:") {
		t.Errorf("terminal auto left lang: in buffer:\n%s", ts.ed.Text())
	}
}
