// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"reflect"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// Every common task is found where a writer looks for it first (Joop,
// after a friend pressed Character to add one and found only "No
// characters speak yet"): the words they type in the palette, the menu
// bar's menus, the ribbon, a right-click. reach_test.go asks, for each
// task, the likely places and checks each leads there. What lives here:
// the commands that had no command of their own (New Character…, a
// section and a synopsis, the script format as a menu), the other words
// the palette finds commands by, and why a greyed button is grey.

// reachCommands are the tasks that were only a widget or a typed mark.
func reachCommands() []*command {
	return []*command{
		{id: "write.newCharacter", label: "New Character…", ex: "new-character", icon: theme.ContentAddIcon, when: screenplayOnly,
			tip:      "A character written in at the cursor: their cue and a sample line to type over",
			keywords: []string{"add character", "add a character", "cast"},
			run: func(w *MainWindow) {
				if p := w.charsPane; p != nil && w.cmdEnv().characters { // the pane opens them once read
					p.askNew()
					return
				}
				if w.scriptAway("New Character") { // another middle tab in front: it says where the script is
					return
				}
				w.askNewCharacter(nil)
			}},
		{id: "write.section", label: "Add Section", ex: "section", icon: res(tocIcon), editing: true, when: scriptEditing,
			tip:      "A section at the cursor (# Act One), not printed: the outline and the cards group the scenes under it",
			keywords: []string{"new section", "add a section", "act", "sequence"},
			run:      func(w *MainWindow) { w.writeSample("# {:Act One}\n") }},
		{id: "write.synopsis", label: "Add Synopsis", ex: "synopsis", icon: theme.DocumentCreateIcon, editing: true, when: scriptEditing,
			tip:      "A synopsis at the cursor (= …), not printed: under a heading or a section, the cards show it",
			keywords: []string{"new synopsis", "add a synopsis", "summary"},
			run:      func(w *MainWindow) { w.writeSample("= {:What happens here (type over this).}\n") }},
		{id: "format.scriptFormat", label: "Script Format", icon: theme.DocumentIcon, when: screenplayOnly,
			tip:      "How the script is laid out: a screenplay, a stage play, a comic …",
			keywords: []string{"stage play", "comic", "radio", "teleplay", "sitcom", "layout"},
			submenu:  (*MainWindow).scriptFormatMenu},
	}
}

// writeSample writes a paragraph at the cursor, its {:sample} selected to
// type over, one undo step.
func (w *MainWindow) writeSample(text string) {
	w.textEditor.Edit(func(b *buffer.Buffer) {
		b.Group(func() { insertButton(b, formatButton{Insert: text}) })
	})
	w.fyneWindow.Canvas().Focus(w.textEditor)
}

// scriptFormatMenu is Format > Script Format: the formats, the script's
// ticked; choosing one is the format list's choice on the ribbon.
func (w *MainWindow) scriptFormatMenu() *fyne.Menu {
	var items []*fyne.MenuItem
	cur := w.scriptFormatKey()
	for _, p := range w.lex().formats() {
		key := p.Key
		it := fyne.NewMenuItem(p.Name, func() {
			w.setScriptFormat(key)
			_ = w.settings.Save()
			if w.app != nil {
				w.app.applySettingsToWindows()
			}
		})
		it.Checked = key == cur
		items = append(items, it)
	}
	return fyne.NewMenu("Script Format", items...)
}

// commandKeywords are the words a writer types for a command that its
// label does not have (the palette, reach_test.go).
var commandKeywords = map[string][]string{
	"write.newScene":      {"add scene", "add a scene", "scene heading"},
	"write.note":          {"add a note", "comment"},
	"production.tag":      {"prop", "tag a prop", "wardrobe", "vehicle", "breakdown item"},
	"file.export":         {"pdf", "export pdf", "fdx", "final draft", "export fdx", "word", "docx"},
	"file.share":          {"share", "share the script", "collaborate", "invite", "write together"},
	"file.openSample":     {"example", "demo", "sample script"},
	"file.drafts":         {"revert", "history", "earlier version", "versions", "go back to a version"},
	"view.documentType":   {"switch to markdown", "markdown", "screenplay"},
	"source.choose":       {"adapt", "adapt a story", "adapt a book", "start adapting"},
	"file.titlePage":      {"cover page", "author", "written by"},
	"format.numberScenes": {"number scenes", "scene numbers"},
}

// offReasons say why a command is greyed, by its enabled rule: on its
// ribbon button's tooltip and in the palette, so a grey control says
// what to do first.
var offReasons = []struct {
	rule func(cmdEnv) bool
	why  string
}{
	{withSource, "No source yet: Choose Source… first"},
	{numbersLocked, "The scene numbers are not locked: Lock Scene Numbers first"},
	{pagesLocked, "The pages are not locked: Lock Pages first"},
	{hasIssue, "Nothing issued yet: Issue Draft… first"},
	{characterChosen, "Choose a character in the list first"},
	{characterHasScenes, "Choose a character in the list first"},
	{renameToUndo, "No rename to take back"},
}

// offWhy is why c cannot be given now ("" if it can, or no reason is
// known).
func (c *command) offWhy(e cmdEnv) string {
	if c.enabled == nil || !c.applies(e) || c.enabled(e) {
		return ""
	}
	p := reflect.ValueOf(c.enabled).Pointer()
	for _, r := range offReasons {
		if reflect.ValueOf(r.rule).Pointer() == p {
			return r.why
		}
	}
	return ""
}

// sourceWhere is where Choose Source… is now: on the ribbon's File tab
// without a source (its Adaptation tab comes with one), else the
// Adaptation menu.
func (w *MainWindow) sourceWhere() string {
	if w.ribbonShown() {
		return "File > Adapt > Choose Source…"
	}
	return "Adaptation > Choose Source…"
}
