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
				if w.scriptAway(T("New Character")) { // another middle tab in front: it says where the script is
					return
				}
				w.askNewCharacter(nil)
			}},
		{id: "write.section", label: "Add Section", ex: "section", icon: res(tocIcon), editing: true, when: scriptEditing,
			tip:      "A section at the cursor (# Act One), not printed: the outline and the cards group the scenes under it",
			keywords: []string{"new section", "add a section", "act", "sequence"},
			sess:     func(s session) { insertSample(s, "# {:Act One}\n") },
			run:      func(w *MainWindow) { w.writeSample("# {:Act One}\n") }},
		{id: "write.synopsis", label: "Add Synopsis", ex: "synopsis", icon: theme.DocumentCreateIcon, editing: true, when: scriptEditing,
			tip:      "A synopsis at the cursor (= …), not printed: under a heading or a section, the cards show it",
			keywords: []string{"new synopsis", "add a synopsis", "summary"},
			sess:     func(s session) { insertSample(s, "= {:What happens here (type over this).}\n") },
			run:      func(w *MainWindow) { w.writeSample("= {:What happens here (type over this).}\n") }},
		{id: "format.scriptFormat", label: "Script Format", icon: theme.DocumentIcon, when: screenplayOnly,
			tip:      "How the script is laid out: a screenplay, a stage play, a comic …",
			keywords: []string{"stage play", "comic", "radio", "teleplay", "sitcom", "layout"},
			// the Page tab's picker: the format in use on it (format_local.go)
			ribbonLabelFor: (*MainWindow).scriptFormatLabel,
			choices:        func(w *docFile) []pageOpt { return formatChoices(w.lex()) },
			submenu:        (*MainWindow).scriptFormatMenu},
	}
}

// writeSample writes a paragraph at the cursor, its {:sample} selected to
// type over, one undo step.
func (w *MainWindow) writeSample(text string) {
	insertSample(w, text)
	w.fyneWindow.Canvas().Focus(w.textEditor)
}

// insertSample writes text (with {:…} its part to type over) at the
// cursor, one undo step: a section, a synopsis.
func insertSample(s session, text string) {
	s.writeEditor().Edit(func(b *buffer.Buffer) {
		b.Group(func() { insertButton(b, formatButton{Insert: text}) })
	})
}

// scriptFormatMenu is Format > Script Format and the Page tab's picker:
// the formats, the script's ticked, its file-local ones after a line
// (format_local.go).
func (w *MainWindow) scriptFormatMenu() *fyne.Menu {
	return fyne.NewMenu(T("Script Format"), w.formatMenuItems(w.lex(), w.scriptFormatKey(), w.chooseScriptFormat, true)...)
}

// commandKeywords are the words a writer types for a command that its
// label does not have (the palette, reach_test.go).
var commandKeywords = map[string][]string{
	"write.newScene":             {TL("add scene"), TL("add a scene"), TL("scene heading")},
	"write.note":                 {TL("add a note"), "comment"},
	"edit.importNotes":           {TL("readings in doubt"), TL("doubts"), TL("import notes"), TL("pdf import"), TL("check the import")},
	"revision.notesMeantPrinted": {TL("sound cue"), "sfx", TL("printed note"), TL("double brackets")},
	"production.tag":             {"prop", TL("tag a prop"), "wardrobe", "vehicle", TL("breakdown item")},
	"file.export":                {"fdx", TL("final draft"), TL("export fdx"), "word", "docx"},
	"file.open":                  {"fdr", TL("open final draft"), TL("open fdx"), TL("final draft 7"), TL("old final draft"), "celtx", "trelby", TL("fade in")},
	"file.exportPDF":             {"pdf", TL("export pdf")},
	"file.share":                 {"share", TL("share the script"), "collaborate", "invite", TL("write together")},
	"file.openSample":            {"example", "demo", TL("sample script")},
	"file.drafts":                {"revert", "history", TL("earlier version"), "versions", TL("go back to a version")},
	"view.documentType":          {TL("switch to markdown"), "markdown", "screenplay"},
	"source.choose":              {"adapt", TL("adapt a story"), TL("adapt a book"), TL("start adapting")},
	"file.titlePage":             {TL("cover page"), "author", TL("written by")},
	"format.numberScenes":        {TL("number scenes"), TL("scene numbers")},
	// how the script prints (page_tab.go): the words for its settings
	"file.pageSetup":      {"print settings", "header", "footer", "margins", TL("page layout")},
	"format.scriptFormat": {"margins", "layout", TL("page format")},
	"page.paper":          {"a4", "letter", "a5", TL("paper size")},
	"page.titlePage":      {TL("title page"), TL("cover page")},
	"page.breaks":         {"widows", "orphans", TL("keep together")},
	"page.more":           {"more", "cont'd", "contd", TL("continued speech")},
	"set.continueds":      {"continued", TL("scene continued")},
	"set.sceneNumbers":    {TL("print scene numbers"), TL("scene numbers in print")},
	"page.revisions":      {TL("revision marks"), TL("asterisks"), TL("changed lines")},
	"page.colors":         {"colors", "colours", TL("scene colours")},
	"page.colorStyle":     {"colors", "colours", "highlight"},
	"page.nameOnce":       {TL("translation"), TL("dual names"), TL("bilingual")},
	"page.paren":          {TL("dual dialogue"), "parenthetical"},
	"page.sideParen":      {TL("dual dialogue"), "parenthetical"},
	"page.dualContd":      {TL("dual dialogue"), "cont'd", "contd", TL("dual dialogue over a page")},
	"set.newFormat":       {TL("new script format")},
	"file.addSettings":    {TL("copy format"), TL("my formats"), TL("keep the format")},

	// the import note at the cursor's, on the Revision tab (revision_doubts.go)
	"revision.take":        {TL("take alternative"), TL("import note"), TL("other reading")},
	"revision.keepReading": {TL("keep as read"), TL("import note")},
	"revision.show.import": {TL("step through import notes"), TL("next import note")},

	// the differences from a version, on the Revision tab (revision_diffs.go)
	"revision.show.diffs": {TL("differences from a version"), TL("step through changes"), TL("changes since a version")},
	"revision.takeTheirs": {TL("take their version"), TL("use the version's text")},
	"revision.keepMine":   {TL("keep my version"), TL("ignore difference")},
	"compare.stepThrough": {TL("step through changes"), TL("go through the differences")},
}

// offReasons say why a command is greyed, by its enabled rule: on its
// ribbon button's tooltip and in the palette, so a grey control says
// what to do first.
var offReasons = []struct {
	rule func(cmdEnv) bool
	why  string
}{
	{withSource, TL("No source yet: Choose Source… first")},
	{numbersLocked, TL("The scene numbers are not locked: Lock Scene Numbers first")},
	{pagesLocked, TL("The pages are not locked: Lock Pages first")},
	{hasIssue, TL("Nothing issued yet: Issue Draft… first")},
	{characterChosen, TL("Choose a character in the list first")},
	{characterHasScenes, TL("Choose a character in the list first")},
	{renameToUndo, TL("No rename to take back")},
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
		return T("File > Adapt > Choose Source…")
	}
	return T("Adaptation > Choose Source…")
}
