// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/LaPingvino/lexington/lex"
)

// Every command of the registry is marked for the terminal (accolade
// --tui): it runs there, or it is the window's. TestTUIMarks keeps every
// command marked, so a new command is decided on, not forgotten.
//
//   - A command with a session's run (command.sess) runs in the terminal
//     as it is: the same code as the window's.
//   - tuiRuns are the terminal's own ways of doing a command: a list in
//     place of a pane, the bottom line in place of a dialog.
//   - tuiWindowOnly are the window's. The terminal's menu keeps them, and
//     giving one says where it is in Accolade's window, and the Lexington
//     command line that does it where one does (a template: {in} is the
//     script's file, {stem} it without its extension).
//
// The help pages and cheat sheets (help.page.*, help.cheat-*) are made
// from the help's catalogue: they all run (shown in the terminal).

// tuiMark is how a command is given in the terminal.
type tuiMark struct {
	// run does it in the terminal session (arg: what the ex line gave
	// after its name, "" from the menu)
	run func(t *tuiSession, arg string) error
	// window: the window's; cli, if set, the Lexington line that does it
	window bool
	cli    string
}

// inTUI reports whether c runs in the terminal.
func (c *command) inTUI() bool { return c.sess != nil || c.tui.run != nil }

// tuiRuns are the commands the terminal gives its own way (a function:
// they give commands of the registry, which is made with them).
func tuiRuns() map[string]func(t *tuiSession, arg string) error {
	return map[string]func(t *tuiSession, arg string) error{
		"file.new":           func(t *tuiSession, _ string) error { return t.newAsked(false, defaultScript(time.Now())) },
		"file.newEmpty":      func(t *tuiSession, _ string) error { return t.newAsked(false, "") },
		"file.newMarkdown":   func(t *tuiSession, _ string) error { return t.newAsked(true, "") },
		"file.open":          func(t *tuiSession, arg string) error { return t.openArg(arg) },
		"file.recent":        func(t *tuiSession, arg string) error { return t.pickList("recent", arg, t.recentList()) },
		"file.save":          func(t *tuiSession, _ string) error { return t.saveAsked() },
		"file.saveAs":        func(t *tuiSession, arg string) error { return t.saveAsArg(arg) },
		"file.saveDraft":     func(t *tuiSession, arg string) error { return t.saveVersionArg(arg) },
		"file.mergeChanges":  func(t *tuiSession, arg string) error { return t.mergeArg(arg) },
		"file.drafts":        func(t *tuiSession, _ string) error { return t.showVersions(false) },
		"collab.compare":     func(t *tuiSession, _ string) error { return t.showVersions(true) },
		"file.export":        func(t *tuiSession, arg string) error { return t.exportArg(arg) },
		"file.exportPDF":     func(t *tuiSession, arg string) error { return t.exportArg(strings.TrimSpace("pdf " + arg)) },
		"file.receivePhone":  func(t *tuiSession, _ string) error { return t.receiveFromPhone() }, // kiosk mode's (tui_phone.go)
		"file.sendPhone":     func(t *tuiSession, _ string) error { return t.sendToPhone() },
		"preview.savePDF":    func(t *tuiSession, arg string) error { return t.exportArg(strings.TrimSpace("pdf " + arg)) },
		"file.exportOutline": func(t *tuiSession, arg string) error { return t.exportArg(strings.TrimSpace("opml " + arg)) },
		"file.exportTreatment": func(t *tuiSession, arg string) error {
			kind, path, _ := strings.Cut(strings.TrimSpace(arg), " ")
			if kind != "docx" && kind != "pdf" {
				kind, path = "pdf", strings.TrimSpace(arg)
			}
			return t.exportArg(strings.TrimSpace("treatment-" + kind + " " + path))
		},
		"file.exportWriter":   func(t *tuiSession, arg string) error { return t.exportVersion(arg, versionWriter) },
		"file.exportShooting": func(t *tuiSession, arg string) error { return t.exportVersion(arg, versionShooting) },
		"file.exportClean":    func(t *tuiSession, arg string) error { return t.exportClean(arg) },
		"file.exportBoards":   func(t *tuiSession, arg string) error { return t.exportBoardsArg(arg) },
		"file.newStructure": func(t *tuiSession, arg string) error {
			return t.pickList("new-from-structure", arg, t.newStructureList())
		},
		"file.pageSetup": func(t *tuiSession, _ string) error { t.askPageSetup(); return nil },
		"edit.find":      func(t *tuiSession, arg string) error { return t.findArg(arg, false) },
		"edit.findNext":  func(t *tuiSession, _ string) error { t.findAgain(false); return nil },
		"edit.findPrevious": func(t *tuiSession, _ string) error {
			t.findAgain(true)
			return nil
		},
		"edit.replace":     func(t *tuiSession, _ string) error { t.askEx("%s/"); return nil },
		"edit.findReplace": func(t *tuiSession, _ string) error { t.askEx("%s/"); return nil },
		"edit.cut":         func(t *tuiSession, _ string) error { t.clipboard(true, false); return nil },
		"edit.copy":        func(t *tuiSession, _ string) error { t.clipboard(false, false); return nil },
		"edit.paste":       func(t *tuiSession, _ string) error { t.clipboard(false, true); return nil },
		"edit.selectAll":   func(t *tuiSession, _ string) error { t.selectAll(); return nil },
		"edit.importNotes": func(t *tuiSession, _ string) error { t.showImportNotes(); return nil },
		"edit.spellList":   func(t *tuiSession, _ string) error { t.showSpellList(); return nil },
		"format.documentLanguage": func(t *tuiSession, arg string) error {
			return t.documentLanguageArg(arg)
		},
		"edit.spellToggle": func(t *tuiSession, _ string) error { t.toggleSpell(); return nil },
		"edit.spellSettings": func(t *tuiSession, arg string) error {
			return t.spellSettingsArg(arg)
		},
		"edit.languageTool": func(t *tuiSession, _ string) error { t.checkLanguageTool(); return nil },
		"app.llmSettings":   func(t *tuiSession, arg string) error { return t.aiSettingsArg(arg) },
		"view.importNotes":  func(t *tuiSession, _ string) error { t.showImportNotes(); return nil },
		"view.outline":      func(t *tuiSession, _ string) error { t.showCards(cmd("view.outline").labelIn(t.cmdEnv())); return nil },
		"view.notes":        func(t *tuiSession, _ string) error { t.showOpenItems(); return nil },
		"revision.where":    func(t *tuiSession, _ string) error { t.showOpenItems(); return nil },
		"revision.next":     func(t *tuiSession, _ string) error { t.stepOpen(1); return nil },
		"revision.previous": func(t *tuiSession, _ string) error {
			t.stepOpen(-1)
			return nil
		},
		"revision.keepReading": func(t *tuiSession, _ string) error { return t.keepImportNote() },
		"revision.take": func(t *tuiSession, arg string) error {
			l, err := t.takesList()
			if err != nil {
				return err
			}
			return t.pickList("take-alternative", arg, l)
		},
		"revision.show.diffs": func(t *tuiSession, _ string) error { return t.showVersions(true) },
		"md.link":             func(t *tuiSession, _ string) error { t.askLink(false); return nil },
		"md.image":            func(t *tuiSession, _ string) error { t.askLink(true); return nil },
		"md.headings":         func(t *tuiSession, _ string) error { t.askEx("heading "); return nil },
		"view.help":           func(t *tuiSession, _ string) error { t.showHelpPage("tui"); return nil },
		"help.cheats":         func(t *tuiSession, arg string) error { return t.pickList("cheat-sheet", arg, t.cheatsList()) },
		"help.about":          func(t *tuiSession, _ string) error { t.setStatus(versionLine()); return nil },
		"app.palette":         func(t *tuiSession, _ string) error { t.askEx(""); return nil },
		"view.menu":           func(t *tuiSession, _ string) error { t.openMenu(); return nil },
		// the ribbon (tui_ribbon.go): its key tips, and the look
		"view.keyTips":    func(t *tuiSession, _ string) error { t.openRibbon(); t.setStatus(t.ribbonSaid()); return nil },
		"set.ribbon":      func(t *tuiSession, _ string) error { return t.flipLook() },
		"set.editorKeys":  func(t *tuiSession, arg string) error { return t.cycleKeys(arg) },
		"set.lineNumbers": func(t *tuiSession, _ string) error { t.toggleLineNumbers(); return nil },
		"set.typewriter":  func(t *tuiSession, _ string) error { t.toggleTypewriter(); return nil },
		// the settings the terminal's exports print with (the window's others
		// are its looks)
		"set.continueds": func(t *tuiSession, _ string) error { return t.flipSetting(cmd("set.continueds"), continuedsPref) },
		"set.sceneNumbers": func(t *tuiSession, _ string) error {
			if t.settings != nil && !t.settings.GetBoolean("fountain-scene-numbers") {
				t.settings.SetBoolean(noSceneNumbersPref, false) // numbering every scene is not leaving them out
			}
			return t.flipSetting(cmd("set.sceneNumbers"), "fountain-scene-numbers")
		},
		"set.noSceneNumbers": func(t *tuiSession, _ string) error {
			if t.settings != nil && !t.settings.GetBoolean(noSceneNumbersPref) {
				t.settings.SetBoolean("fountain-scene-numbers", false)
			}
			return t.flipSetting(cmd("set.noSceneNumbers"), noSceneNumbersPref)
		},
		"set.revisionMarks": func(t *tuiSession, arg string) error {
			return t.chooseSetting(cmd("set.revisionMarks"), revisionMarksPref, [][2]string{{"last", revisionMarkChoices[0]}, {"all", revisionMarkChoices[1]}}, arg)
		},
		"set.lettering": func(t *tuiSession, arg string) error {
			return t.chooseSetting(cmd("set.lettering"), sceneNumberStylePref, [][2]string{{lex.NumberAfter.String(), sceneLetterings[0]}, {lex.NumberBefore.String(), sceneLetterings[1]}}, arg)
		},
		// the imports and samples: a path typed for the file picker
		"file.openFolder": func(t *tuiSession, arg string) error {
			return t.withPath(arg, cmd("file.openFolder").labelIn(t.cmdEnv()), func(p string) error {
				return t.replacing(func() error { return t.open(p) })
			})
		},
		"file.openSample":          func(t *tuiSession, arg string) error { return t.pickList("open-sample", arg, t.samplesList()) },
		"file.import":              func(t *tuiSession, arg string) error { return t.importWith("file.import", arg, readDocument) },
		"file.importPandoc":        func(t *tuiSession, arg string) error { return t.importWith("file.importPandoc", arg, readWithPandoc) },
		"file.importPDFScreenplay": func(t *tuiSession, arg string) error { return t.importPDF("file.importPDFScreenplay", arg, false) },
		"file.newFromPDF":          func(t *tuiSession, arg string) error { return t.importPDF("file.newFromPDF", arg, false) },
		"file.importPDFMarkdown":   func(t *tuiSession, arg string) error { return t.importPDF("file.importPDFMarkdown", arg, true) },
		// writing
		"write.include":         func(t *tuiSession, arg string) error { return t.includeArg(arg) },
		"write.marker":          func(t *tuiSession, arg string) error { return t.markerArg(arg) },
		"write.insertStructure": func(t *tuiSession, arg string) error { return t.pickList("structure", arg, t.structuresList()) },
		"edit.pasteStructure":   func(t *tuiSession, _ string) error { return t.pasteStructure() },
		"set.everySectionBeat":  func(t *tuiSession, _ string) error { t.setStatus(t.flipEverySectionBeat()); return nil },
		"view.documentType":     func(t *tuiSession, arg string) error { return t.documentType(arg) },
		"format.scriptFormat":   func(t *tuiSession, arg string) error { return t.scriptFormatArg(arg) },
		"view.statistics":       func(t *tuiSession, _ string) error { t.showStatistics(); return nil },
		// editing together (tui_collab.go)
		"file.share":            func(t *tuiSession, _ string) error { return t.shareCmd() },
		"file.join":             func(t *tuiSession, arg string) error { return t.joinArg(arg) },
		"session.follow":        func(t *tuiSession, arg string) error { return t.followArg(arg) },
		"session.stopFollowing": func(t *tuiSession, _ string) error { stopFollowing(t); return nil },
		"session.copyLink":      func(t *tuiSession, _ string) error { t.copyLink(); return nil },
		"session.leave":         func(t *tuiSession, _ string) error { t.leaveShared(); return nil },
		"view.chat":             func(t *tuiSession, arg string) error { return t.chatArg(arg) },
		"help.online":           func(t *tuiSession, _ string) error { t.helpOnline(false); return nil },
		"help.report":           func(t *tuiSession, _ string) error { t.helpOnline(true); return nil },
		// the side pane (tui_side.go): the source's list, F6 between it
		// and the script, Side Panes in and out
		"view.source":       func(t *tuiSession, _ string) error { t.showSourceList(); return nil },
		"view.nextPane":     func(t *tuiSession, _ string) error { return t.switchSide() },
		"view.previousPane": func(t *tuiSession, _ string) error { return t.switchSide() },
		"view.dock": func(t *tuiSession, _ string) error {
			if t.side != nil {
				t.closeSide()
				return nil
			}
			return t.switchSide()
		},
	}
}

// tuiExportPDF is the terminal's own way to the pages: the PDF written
// beside the script, to open in a PDF viewer (the preview, Print).
const tuiExportPDF = ":export pdf"

// tuiWindowOnly are the window's commands, with the line that does it
// where one does (the terminal's, or Lexington's). docs/TUI.md lists
// them by why (TestTUIDocWindowOnly).
var tuiWindowOnly = map[string]string{
	// File
	"file.newWindow": "", "file.newEmptyWindow": "",
	"file.close": ":q", "app.quit": ":q",
	"file.print": tuiExportPDF,
	// New from a Writing Prompt's dialog (its ghost prompt, local
	// models and AI settings run in the terminal: llm_ghost.go, llm_tui.go)
	"file.newFromPrompt": "",

	// Edit
	// Format, writing
	"format.color":          "",
	"write.storyboardFrame": "", "write.newFrame": "", "write.editFrame": "", "file.importStoryboarder": "",
	"write.elementKind": "", "write.formatBlocks": "",
	// Adaptation
	"source.middle": "",
	// Production
	"view.production": "",
	// Versions
	"set.draftsSide": "",
	// View
	"view.preview":       tuiExportPDF,
	"view.timelineStrip": "", "view.fullscreen": "", "view.storyboard": "",
	"view.references": "", "view.changes": "", "view.paneTop": "", "view.paneBottom": "",
	"view.paneMiddle": "", "view.paneSide": "", "view.midNext": "", "view.midPrev": "", "view.stages": "",
	"view.ribbonLock": "", "view.foldRibbon": "", "view.topRowAdd": "", "view.topRowReset": "", "view.tip": "",
	// Help

	// Settings
	"set.theme": "", "set.textLarger": "", "set.textSmaller": "", "set.statusBar": "",
	"set.suggest": "",
	"set.font":    "", "set.toolbar": "", "set.tips": "", "set.quickRow": "",

	// the preview's
	"preview.fit": tuiExportPDF, "preview.actual": tuiExportPDF, "preview.zoomIn": tuiExportPDF, "preview.zoomOut": tuiExportPDF, "preview.previousPage": tuiExportPDF,
	"preview.nextPage": tuiExportPDF, "preview.openViewer": tuiExportPDF, "preview.pageSetup": tuiExportPDF,
	"preview.text": tuiExportPDF, "preview.pages": tuiExportPDF, "preview.refresh": tuiExportPDF, "preview.follow": tuiExportPDF, "preview.close": tuiExportPDF,
	// the cards'
	"cards.grid": "", "cards.timeline": "", "cards.lanesCharacters": "", "cards.lanesTags": "", "cards.zoomIn": "",
	"cards.zoomOut": "", "cards.makeOrder": "", "cards.newScene": "", "cards.foldSynopses": "", "cards.open": "",
	"cards.tapSelect": "", "cards.tapJump": "", "cards.tapOpen": "", "cards.close": "", "cards.groupSection": "",
	"cards.groupColor": "", "cards.groupCharacter": "", "cards.groupTag": "",
	// an import's Fix-Up tab, the Title Page tab, the Characters pane
	"chars.close": "",
	// Compare's view, the Table Read
	"compare.previous": "", "compare.next": "", "compare.take": "", "compare.leave": "", "compare.takeScene": "",
	"compare.merge": "", "compare.stepThrough": "", "compare.close": "",
	"tableread.fullscreen": "", "tableread.follow": "", "tableread.followLink": "", "tableread.framesOnly": "",
}

// applyTUIMarks marks the registry's commands for the terminal; a
// mark for no command, or two for one, is a mistake found at once.
func applyTUIMarks(r *registry) {
	mark := func(id string, m tuiMark) {
		c, ok := r.byID[id]
		if !ok {
			panic("tui mark for no command: " + id)
		}
		if c.tui.run != nil || c.tui.window {
			panic("command marked twice for the terminal: " + id)
		}
		c.tui = m
	}
	for id, run := range tuiRuns() {
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiFormRuns() { // through the asker (tui_forms.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiTitleKeyRuns() { // the Title Page tab's Add (tui_forms.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiRenameRuns() { // the file's rename (tui_rename.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiRevisionRuns() { // the Revision tab's items (tui_revision.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiVersionsRuns() { // the Versions menu's (tui_versions.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiProductionRuns() { // Production as text (tui_production.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiStripsRuns() { // the stripboard as a table (tui_strips.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiTableReadRuns() { // the Table Read, scene by scene (tui_tableread.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiFoldRuns() { // folding and Open Alone (tui_folds.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiWritingRuns() { // the writing pickers, Fix Lines, Fix-Up (tui_writing.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiSourceRuns() { // linking from the source (tui_source.go)
		mark(id, tuiMark{run: run})
	}
	for id, run := range tuiStageRuns() { // the Production pane's stages (tui_stages.go)
		mark(id, tuiMark{run: run})
	}
	for id, cli := range tuiWindowOnly {
		mark(id, tuiMark{window: true, cli: cli})
	}
	for _, c := range r.commands {
		if slug, ok := helpSlugOf(c.id); ok && c.tui.run == nil {
			c.tui = tuiMark{run: func(t *tuiSession, _ string) error { t.showHelpPage(slug); return nil }}
		}
	}
}

// helpSlugOf is the help page a help command shows.
func helpSlugOf(id string) (string, bool) {
	if s, ok := strings.CutPrefix(id, "help.page."); ok {
		return s, true
	}
	if s, ok := strings.CutPrefix(id, "help."); ok && strings.HasPrefix(s, "cheat-") {
		return s, true
	}
	return "", false
}

// tuiWayOut is where a command of the window's is, said in the
// terminal: its menu (or ribbon tab) and label in Accolade's window, and
// the Lexington line that does it, if one does.
func tuiWayOut(c *command, env cmdEnv, file string) string {
	say := T("%s is in Accolade's window: %s", strings.TrimSuffix(c.labelIn(env), "…"), commandPlace(c, env))
	if c.tui.cli != "" {
		say += "; " + T("on the command line: %s", cliLine(c.tui.cli, file))
	}
	return say
}

// cliLine is a Lexington line with the script's file in it.
func cliLine(tmpl, file string) string {
	in, stem := "script.fountain", "script"
	if file != "" {
		in, stem = shellQuote(file), shellQuote(strings.TrimSuffix(file, filepath.Ext(file)))
	}
	return strings.NewReplacer("{in}", in, "{stem}", stem).Replace(tmpl)
}

// commandPlace is where c is in the window: its menu's path ("File >
// Export…"), else its ribbon tab and group, else the palette.
func commandPlace(c *command, env cmdEnv) string {
	r := commands()
	var path []string
	var find func(hs []home, at []string) bool
	find = func(hs []home, at []string) bool {
		for _, h := range hs {
			if h.sub != nil && find(h.sub, append(slices.Clone(at), T(h.label))) {
				return true
			}
			if h.id == c.id {
				path = append(slices.Clone(at), c.labelIn(env))
				return true
			}
		}
		return false
	}
	for _, m := range r.menuBar {
		if find(m.homes, []string{T(m.title)}) {
			return strings.Join(path, " > ")
		}
	}
	for _, tab := range r.ribbon {
		for _, g := range tab.groups {
			if containsHome(g.homes, c.id) || containsHome(g.more, c.id) {
				return fmt.Sprintf("%s > %s > %s", T(tab.title), T(g.title), c.labelIn(env))
			}
		}
	}
	return T("Help") + " > " + cmd("app.palette").labelIn(env) + " " + c.labelIn(env)
}
