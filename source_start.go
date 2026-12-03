// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/editor/syntax"
	"github.com/LaPingvino/accolade/internal/prose"
)

// Starting a screenplay from a source (docs/ADAPTATION.md): a story open
// as Markdown (opened, imported, or written here) becomes the source of a
// new script, which starts with a title page naming the story, the
// story's chapters as its sections, each linked to its chapter (an act
// to rename, merge, split and fill in from the top down). A script with a
// source but nothing written yet is offered the same in the pane.

// startScreenplayLabel is the File menu's item, and the Markdown
// toolbar's button says the same.
const startScreenplayLabel = "Start a Screenplay from This Source"

// sourceTitle is a story's title: its front matter's title:, else its
// first top heading, else its file's name.
func sourceTitle(md, name string) string {
	lines := strings.Split(md, "\n")
	kinds := syntax.ClassifyMarkdown(lines)
	for i := 0; i < len(kinds) && kinds[i] == syntax.MdFrontMatter; i++ {
		if k, v, ok := strings.Cut(lines[i], ":"); ok && strings.EqualFold(strings.TrimSpace(k), "title") {
			if v = strings.Trim(strings.TrimSpace(v), `"'`); v != "" {
				return v
			}
		}
	}
	for _, p := range passagesOf(md) {
		if p.Kind == prose.Heading && p.Level == 1 && p.Plain != "" {
			return p.Plain
		}
	}
	return strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
}

// scriptFromSource is what a script started from a source holds: a title
// page naming the story, then the story's headings as sections (its title
// too, if it is a heading: what comes under it before the first chapter
// has its place there).
func scriptFromSource(title string, ps []passage, now time.Time) string {
	lines := []string{
		"Title: " + title,
		"Credit: Written by",
		"Author: Your Name",
		"Source: Based on “" + title + "”",
		"Draft date: " + now.Format("January 2, 2006"),
		"",
	}
	for _, h := range sourceHeadings(ps) {
		lines = append(lines, h.line(), "")
	}
	return strings.Join(lines, "\n")
}

// unwritten reports whether a script has nothing written in it yet: no
// scene, no section, no link (a title page may be there).
func unwritten(text string, starts []string) bool {
	body := text[:bodyEndByte(text)]
	return len(outlineOf(body, starts)) == 0 && len(parseLinks(body)) == 0
}

// startScreenplayFromSource is File > Start a Screenplay from This
// Source, on a Markdown document: a new script with it as its source.
// On the desktop the document stays open, in its own window, and a saved
// one is the source itself, so that it can go on being written; one not
// saved (an import) is kept by Accolade, as the browser keeps any.
func (w *MainWindow) startScreenplayFromSource() {
	if !w.markdown {
		return
	}
	md := w.textEditor.Text()
	name := cmp.Or(w.currentFile, w.suggestedName, "story.md")
	file := ""
	if w.currentFile != "" && w.bundle == nil && !w.hasChanges && !inBrowser {
		file = w.currentFile
	}
	t := w
	if replaceable := w.currentFile == "" && (!w.hasChanges || md == w.filledWith); !replaceable && !inBrowser && w.app != nil {
		t = w.app.newWindow()
	}
	t.newScriptFromSource(md, name, file)
}

// newScriptFromSource makes the window's document a new script with the
// source md (named name; file, if it is to be the source itself).
func (w *MainWindow) newScriptFromSource(md, name, file string) {
	w.cancelAutoSave()
	w.createNewFile(true)
	langNote := ""
	if lang, sure := readingLanguage(md, ""); sure && sceneConf(lang) != nil && lang != w.language {
		w.setLanguage(lang) // the story's language: its scene headings
		langNote = T("; the script's language is the story's, %s (Edit > Script Language…)", lang)
	}
	ps := passagesOf(md)
	title := sourceTitle(md, name)
	w.textEditor.SetText(scriptFromSource(title, ps, time.Now()))
	w.textEditor.SetCursorOffset(len([]rune(w.textEditor.Text())))
	w.suggestedName = strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)) + ".fountain"
	w.hasChanges = true
	if file != "" {
		w.rememberSource("", file)
	} else if err := w.useSourceText(name, md); err != nil {
		w.setStatus(err.Error())
	}
	w.updateTitle()
	w.updateStatusBar()
	w.showSource()
	w.setStatus(T("A screenplay from “%s”: its chapters as sections, each linked to its chapter; rename, merge and move them as you like%s", title, langNote))
}

// seedScript puts the source's headings in an unwritten script as its
// sections, each linked to its chapter, after its title page: one undo
// step.
func (s *sourcePane) seedScript() {
	e := s.w.textEditor
	text := e.Text()
	if !unwritten(text, s.w.sceneStarts()) {
		return
	}
	var b strings.Builder
	for _, h := range sourceHeadings(s.passages) {
		b.WriteString(h.line() + "\n\n")
	}
	if b.Len() == 0 {
		s.w.setStatus(T("The source has no chapters: select a stretch of it and Link it to a section or a scene"))
		return
	}
	end := len([]rune(strings.TrimRight(string([]rune(text)[:bodyEnd(text)]), "\n")))
	lead := ""
	if end > 0 {
		lead = "\n\n"
	}
	e.Edit(func(buf *buffer.Buffer) {
		buf.Group(func() {
			buf.Replace(end, end, lead+strings.TrimRight(b.String(), "\n"))
			buf.SetCursor(end+len([]rune(lead)), false)
		})
	})
	s.follow()
}

// offerStart asks, once per source, whether a script with nothing
// written yet starts from the source. One with scenes gets its guesses
// beside it instead (linkup.go): no question.
func (s *sourcePane) offerStart(m *sourceModel) {
	if s.seedAsked || s.prompt.box.Visible() || !slices.ContainsFunc(s.passages, passage.linkable) || len(m.links) > 0 {
		return
	}
	if len(m.spans) == 1 && m.spans[0].Heading == "" { // no scene, no section
		s.seedAsked = true
		s.prompt.ask(T("Nothing written yet. Start from the source: its chapters as sections, each linked to its chapter?"),
			T("Start from the Source"), s.seedScript)
	}
}
