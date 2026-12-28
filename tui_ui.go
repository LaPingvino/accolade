// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/LaPingvino/lexington/versions"
	"github.com/LaPingvino/lexington/writer"

	"github.com/LaPingvino/accolade/docs/help"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/lexington/scriptdiff"
)

// What the terminal shows over the text, and how its keys work: the
// bottom line (the ex line, a prompt, the search), the menu bar (F10)
// and the lists (scenes, notes, import notes, versions, a help page).
// All plain text in one column, read top to bottom: the terminal's
// cursor is where the writing goes, on the chosen row of a list or menu,
// or on the bottom line, and the status line says what happened. The
// terminal's drawing and its key events are tui_term.go's.

// tuiKey is a key as the terminal gives it: a named key ("Enter",
// "Esc", "Up", "F10" …) or a character, with its modifiers.
type tuiKey struct {
	name             string
	r                rune
	ctrl, alt, shift bool
}

// tuiLine is the bottom line, asking for a line of text.
type tuiLine struct {
	prompt string // what it shows before the text: ":", "/", a label
	text   []rune
	cur    int
	ex     bool     // the ex line: completes from its table, has its history
	names  []string // a prompt's names to complete (helix s: @cue …)
	done   func(text string)
	esc    func() // what Escape does after closing it, if anything (tui_ask.go)
	// Tab's completion and the history, as the window's ex line has them
	exInput
}

// tuiMenu is the menu bar open (F10): the menu and its row chosen.
type tuiMenu struct {
	at, row int
	menus   []tuiMenuDef
}

// tuiMenuDef is a menu as the terminal shows it.
type tuiMenuDef struct {
	title string
	rows  []tuiMenuRow
}

// tuiMenuRow is a row of a menu: a command, a submenu's title (its
// commands follow, indented), or a separator.
type tuiMenuRow struct {
	label  string
	key    string
	c      *command
	head   bool // a submenu's title: not chosen
	sep    bool
	indent int
}

// tuiList is a list over the text: rows to choose and act on, or a page
// to read (no acts).
type tuiList struct {
	title string
	rows  []tuiRow
	at    int
	// keys says what the keys do (shown under the title); more are the
	// list's own keys beyond Enter (Take, Keep, Compare …)
	keys string
	more func(k tuiKey, row int) bool
	// esc, if set, is what Escape does after closing it (tui_ask.go)
	esc func()
	// tableRead: the Table Read's scene (tui_tableread.go)
	tableRead bool
	// hints are the list's own keys for the hint row (tui_hints.go);
	// filters: typing narrows it (a choice); ask: a question's list
	// (tui_ask.go), shown full screen even from the side pane
	hints        []tuiKeyHint
	filters, ask bool
	// here, if set, are the rows of where the cursor is in the script
	// (the side pane follows it, tui_side.go); say, a line under the
	// title that follows it too
	here func() []int
	say  func() string
	// marked, if set, tells the rows selected (the source's, to link);
	// moved is told the row chosen after ↑↓ and the like (shift: with
	// Shift), prev the row before it
	marked func(row int) bool
	moved  func(row int, shift bool)
	prev   int
}

// tuiRow is a row of a list; act is what Enter does with it.
type tuiRow struct {
	text string
	act  func()
}

// ask opens the bottom line with label, then gives done what was typed
// (Escape gives nothing). names complete with Tab.
func (t *tuiSession) ask(label, text string, names []string, done func(string)) {
	t.line = &tuiLine{prompt: label, text: []rune(text), cur: len([]rune(text)), names: names, done: done, exInput: exInput{chosen: -1}}
}

// askEx opens the ex line with text typed.
func (t *tuiSession) askEx(text string) {
	t.ask(":", text, nil, func(cmd string) {
		visual := t.exVisual
		t.exVisual = [2]int{-1, -1}
		runExIn(t, cmd, visual)
	})
	t.line.ex = true
	t.line.stem = text
}

// askSearch opens the search line (/, ? backwards).
func (t *tuiSession) askSearch(back bool) {
	label := "/"
	if back {
		label = "?"
	}
	t.ask(label, "", nil, func(p string) {
		if p != "" {
			t.search.pattern = p
		}
		t.search.back = back
		t.findAgain(false)
	})
}

// findArg finds arg (:find word), or asks.
func (t *tuiSession) findArg(arg string, back bool) error {
	if arg == "" {
		t.askSearch(back)
		return nil
	}
	t.search.pattern, t.search.back = arg, back
	t.findAgain(false)
	return nil
}

// findAgain finds the last search again (reverse: the other way), round
// the ends, any case as Find does.
func (t *tuiSession) findAgain(reverse bool) {
	p := t.search.pattern
	if p == "" {
		t.askSearch(reverse)
		return
	}
	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(p))
	if err != nil {
		t.setStatus(err.Error())
		return
	}
	text := t.ed.Text()
	b2r := byteToRune(text)
	var starts [][2]int
	for _, m := range re.FindAllStringIndex(text, -1) {
		starts = append(starts, [2]int{b2r(m[0]), b2r(m[1])})
	}
	if len(starts) == 0 {
		t.setStatus(T("pattern not found: %s", p))
		return
	}
	back := t.search.back != reverse
	cur := t.ed.CursorOffset()
	k := -1
	if back {
		for i := len(starts) - 1; i >= 0; i-- {
			if starts[i][0] < cur {
				k = i
				break
			}
		}
		if k < 0 {
			k = len(starts) - 1
		}
	} else {
		for i, s := range starts {
			if s[0] > cur {
				k = i
				break
			}
		}
		if k < 0 {
			k = 0
		}
	}
	m := starts[k]
	t.ed.Navigate(func(b *buffer.Buffer) { b.SetCursor(m[0], false) })
	line, _ := t.ed.Buffer().Position(m[0])
	t.setStatus(T("%d of %d", k+1, len(starts)) + " · " + strings.TrimSpace(strings.Split(text, "\n")[line]))
}

// clipboard cuts or copies the selection into the terminal's clipboard,
// or pastes it, as the editor's own Cut, Copy and Paste do.
func (t *tuiSession) clipboard(cut, paste bool) {
	switch {
	case paste:
		t.ed.TypedShortcut(&fyne.ShortcutPaste{Clipboard: commandClip{t}})
	case cut:
		t.ed.TypedShortcut(&fyne.ShortcutCut{Clipboard: t})
	default:
		t.ed.TypedShortcut(&fyne.ShortcutCopy{Clipboard: t})
	}
}

// Content and SetContent are the terminal's clipboard, as the editor's
// shortcuts take one (fyne.Clipboard).
func (t *tuiSession) Content() string { return t.clip }
func (t *tuiSession) SetContent(content string) {
	t.clip = content
	if t.copyOut != nil { // and on the system's (OSC 52), as Copy in the window puts it there
		t.copyOut(content)
	}
}

// pasted is a paste the terminal brought (bracketed paste): inserted as
// one text, as Paste inserts the clipboard, not typed key by key through
// completion and Enter's formatting.
func (t *tuiSession) pasted(text string) {
	t.ed.TypedShortcut(&fyne.ShortcutPaste{Clipboard: pasteClip(text)})
}

// pasteClip is a paste's text as a clipboard, for the editor's Paste.
type pasteClip string

func (p pasteClip) Content() string   { return string(p) }
func (p pasteClip) SetContent(string) {}
func (p pasteClip) fromCommand()      {} // a paste, not the Ctrl+V key (vim.go)

// selectAll selects the whole text.
func (t *tuiSession) selectAll() {
	t.ed.Navigate(func(b *buffer.Buffer) { b.Select(0, b.Len()) })
}

// newAsked starts a new document, asking first if there are changes.
func (t *tuiSession) newAsked(markdown bool, text string) error {
	if !t.hasChanges {
		t.newDoc(markdown, text)
		return nil
	}
	t.confirm(T("You have unsaved changes. Create a new file anyway?"), func() { t.newDoc(markdown, text) })
	return nil
}

// confirm asks a yes-or-no question on the bottom line.
func (t *tuiSession) confirm(question string, yes func()) {
	t.ask(question+" ("+T("Yes")+"/"+T("No")+")", "", nil, func(a string) {
		a = strings.ToLower(strings.TrimSpace(a))
		if a != "" && (strings.HasPrefix(strings.ToLower(T("Yes")), a) || a == "y") {
			yes()
		}
	})
}

// openArg opens the file arg names, or asks for it (:e completes paths).
func (t *tuiSession) openArg(arg string) error {
	if arg == "" {
		t.askEx("edit ")
		return nil
	}
	path := t.pathOf(arg)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf(T("No file %s"), path)
	}
	if t.hasChanges {
		t.confirm(T("You have unsaved changes. Create a new file anyway?"), func() {
			if err := t.open(path); err != nil {
				t.setStatus(err.Error())
			}
		})
		return nil
	}
	return t.open(path)
}

// saveAsked saves, asking for a name if the document has none.
func (t *tuiSession) saveAsked() error {
	if t.currentFile == "" {
		return t.saveAsArg("")
	}
	if err := t.SaveFile(); err != nil {
		return err
	}
	saySaved(t)
	t.setStatus(T("Written: %s", filepath.Base(t.currentFile)))
	return nil
}

// saveAsArg saves to the file arg names, or asks for it (an import's
// name suggested).
func (t *tuiSession) saveAsArg(arg string) error {
	if arg == "" {
		t.askEx("write " + t.suggestedName)
		return nil
	}
	return t.saveTo(t.pathOf(arg))
}

// saveTo saves to path; the file stays the one it was if that fails
// (a bundle cannot become a plain file here). A script not saved yet
// takes its kept extras (an import's versions and tags) with it.
func (t *tuiSession) saveTo(path string) error {
	old, lang, said, extras := t.currentFile, t.language, t.languageSaid, t.unsavedExtras
	t.setFilePath(path)
	if old == "" && extras != "" {
		t.rememberExtras(path, extras) // found for its name now; a bundle carries them in
		t.unsavedExtras = ""
	}
	if err := t.saveAsked(); err != nil {
		t.currentFile, t.language, t.languageSaid = old, lang, said
		if old == "" && extras != "" {
			t.rememberExtras(path, "")
			t.unsavedExtras = extras
		}
		t.applyFormat()
		return err
	}
	if old == "" && extras != "" && t.bundle != nil { // carried into the bundle: the kept copy goes
		t.rememberExtras(path, "")
		if isKeptExtras(extras) {
			os.RemoveAll(extras)
		}
	}
	t.suggestedName = ""
	return nil
}

// saveVersionArg keeps the script as a version named arg, or asks the
// name (Save Version…).
func (t *tuiSession) saveVersionArg(arg string) error {
	if arg == "" {
		t.ask(cmd("file.saveDraft").labelIn(t.cmdEnv())+" "+T("Name")+":", "", nil, func(name string) {
			if strings.TrimSpace(name) != "" {
				if err := t.saveVersionArg(name); err != nil {
					t.setStatus(err.Error())
				}
			}
		})
		return nil
	}
	d, _, err := t.keepVersion(versions.Version{Name: arg, Kind: versions.KindDraft}, []byte(t.ed.Text()), versions.Ext(t.markdown), nil, time.Now(), false, false)
	if err != nil {
		return err
	}
	t.setStatus(T("Kept %s.", draftLabel(d)))
	return nil
}

// exportArg exports as the format arg names (its id, then a path if
// given: :export pdf ~/out/film.pdf), through the window's export code
// with the page setup's settings: a script's (exportFile), a Markdown
// document's (exportMarkdownDoc); beside the file unless a path is
// given, and said where. No format: a list of them.
func (t *tuiSession) exportArg(arg string) error { return t.exportVersion(arg, versionShooting) }

// exportVersion is exportArg for a script's version: the writer's
// (Export Writer's Version) or the script now with production's layers.
func (t *tuiSession) exportVersion(arg, version string) error {
	id, path, _ := strings.Cut(strings.TrimSpace(arg), " ")
	id = strings.ToLower(id)
	if id == "" {
		t.showExports(version)
		return nil
	}
	ext := ""
	for _, f := range markdownExports() {
		if t.markdown && f.id == id {
			ext = f.ext
		}
	}
	for _, f := range exportFormatList() {
		if !t.markdown && f.id == id {
			ext = f.ext
		}
	}
	if ext != "" && strings.TrimSpace(path) == "" && t.currentFile == "" { // no file to write beside: where, asked
		t.askPath(cmd("file.export"), ext, func(p string) error { return t.exportVersion(id+" "+p, version) })
		return nil
	}
	text := t.ed.Text()
	var out string
	if t.markdown {
		i := slices.IndexFunc(markdownExports(), func(f mdExportFormat) bool { return f.id == id })
		if i < 0 {
			return fmt.Errorf(T("No export format %q (Tab lists them)"), id)
		}
		f := markdownExports()[i]
		out = t.exportPath(path, f.ext)
		page := t.markdownPageSetup()
		if err := exportMarkdownDoc(text, markdownTitle(text, t.scriptName()), out, f, page, page.TitlePageOf(text, t.scriptName()), t.citeInputsFor(text)); err != nil {
			return fmt.Errorf(T("export failed: %v"), err)
		}
	} else {
		i := slices.IndexFunc(exportFormatList(), func(f exportFormat) bool { return f.id == id })
		if i < 0 {
			return fmt.Errorf(T("No export format %q (Tab lists them)"), id)
		}
		f := exportFormatList()[i]
		if version == versionWriter {
			text, _ = t.writerVersion(text)
		}
		out = t.exportPath(path, f.ext)
		var mode writer.Mode
		if hasModes(f) {
			mode = rememberedMode(t.settings, f.id)
		}
		if err := exportFile(text, out, f.id, t.exportJobOf(t.pageSetup(), f.id, version, text, nil, mode)); err != nil {
			return fmt.Errorf(T("export failed: %v"), err)
		}
	}
	saySaved(t)
	t.setStatus(T("Exported to %s", out))
	return nil
}

// exportPath is where an export with extension ext goes: path if given
// (a folder: the script's name in it), else beside the script (an
// unsaved one's in the working folder, by the name Save suggests); never
// the script itself.
func (t *tuiSession) exportPath(path, ext string) string {
	name := cmp.Or(t.scriptName(), t.untitledName())
	stem := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	dir := "."
	if t.currentFile != "" {
		dir = filepath.Dir(t.currentFile)
	}
	out := filepath.Join(dir, stem+"."+ext)
	if path = strings.TrimSpace(path); path != "" {
		out = t.pathOf(path)
		if st, err := os.Stat(out); err == nil && st.IsDir() {
			out = filepath.Join(out, stem+"."+ext)
		}
	}
	if t.currentFile != "" && sameFile(out, t.currentFile) {
		out = strings.TrimSuffix(out, filepath.Ext(out)) + "-export." + ext
	}
	return out
}

// askPath asks on the bottom line where c writes (an unsaved script's
// name offered, with ext), then does do with it.
func (t *tuiSession) askPath(c *command, ext string, do func(path string) error) {
	name := cmp.Or(t.suggestedName, t.untitledName())
	name = strings.TrimSuffix(name, filepath.Ext(name)) + "." + ext
	t.ask(strings.TrimSuffix(c.labelIn(t.cmdEnv()), "…")+":", name, nil, func(p string) {
		if strings.TrimSpace(p) == "" {
			return
		}
		if err := do(p); err != nil {
			t.setStatus(err.Error())
		}
	})
}

// showExports lists the export formats; Enter exports to one beside the
// script.
func (t *tuiSession) showExports(version string) {
	l := &tuiList{title: cmd("file.export").labelIn(t.cmdEnv())}
	add := func(id, label string) {
		l.rows = append(l.rows, tuiRow{text: id + "  " + label, act: func() {
			if err := t.exportVersion(id, version); err != nil {
				t.setStatus(err.Error())
			}
		}})
	}
	if t.markdown {
		for _, f := range markdownExports() {
			add(f.id, T(f.label))
		}
	} else {
		for _, f := range exportFormatList() {
			add(f.id, f.label)
		}
	}
	t.showList(l)
}

// exportClean writes the clean copy (Export Clean Fountain…): what was
// chosen last taken out, beside the script or at path.
func (t *tuiSession) exportClean(path string) error {
	if strings.TrimSpace(path) == "" && t.currentFile == "" { // no file to write beside: where, asked
		t.askPath(cmd("file.exportClean"), "fountain", t.exportClean)
		return nil
	}
	out := t.exportPath(path, "fountain")
	if strings.TrimSpace(path) == "" {
		out = filepath.Join(filepath.Dir(out), t.cleanFileName())
	}
	if t.currentFile != "" && sameFile(out, t.currentFile) {
		return errors.New(T("that is the script itself: the clean copy needs a name of its own"))
	}
	if err := writeFileAtomic(out, []byte(t.cleanText(t.ed.Text(), cleanOptions(t.settings)))); err != nil {
		return err
	}
	saySaved(t)
	t.setStatus(T("Exported to %s", out))
	return nil
}

// askLink asks a link's (an image's) address and writes it.
func (t *tuiSession) askLink(image bool) {
	label := T("Address")
	if image {
		label = T("Image address or file")
	}
	t.ask(label+":", "", nil, func(url string) {
		if url = strings.TrimSpace(url); url != "" {
			t.ed.Edit(func(b *buffer.Buffer) { insertMarkdownLink(b, url, image) })
		}
	})
}

// cycleKeys sets the editor keys (arg: standard, vim or helix; none:
// the next of them), kept in the preferences as the window's.
func (t *tuiSession) cycleKeys(arg string) error {
	order := []string{"standard", "vim", "helix"}
	keys := strings.ToLower(strings.TrimSpace(arg))
	if keys == "" {
		i := 0
		for k, o := range order {
			if o == t.editorKeys() {
				i = k
			}
		}
		keys = order[(i+1)%len(order)]
	}
	for _, c := range editorKeysChoices { // its label too, as Tab lists it
		if strings.EqualFold(arg, c[1]) || strings.EqualFold(arg, T(c[1])) {
			keys = c[0]
		}
	}
	known := false
	for _, o := range order {
		known = known || o == keys
	}
	if !known {
		return fmt.Errorf(T(":%s has no %q (Tab lists them)"), "editor-keys", arg)
	}
	if t.settings != nil {
		t.settings.SetString("editor-keys", keys)
		t.settings.SetBoolean("vim-mode", false)
		_ = t.settings.Save()
	}
	t.vim.reset(keys != "standard")
	t.setStatus(editorKeysStatus(keys))
	return nil
}

// toggleLineNumbers shows or hides the line numbers.
func (t *tuiSession) toggleLineNumbers() {
	on := t.ed.GutterWidth() == 0
	t.ed.SetLineNumbers(on)
	if t.settings != nil {
		t.settings.SetBoolean("show-line-numbers", on)
		_ = t.settings.Save()
	}
}

// toggleTypewriter turns typewriter scrolling on or off: the cursor's
// row kept in the middle of the text (drawText), as the window's.
func (t *tuiSession) toggleTypewriter() {
	if t.settings == nil {
		return
	}
	on := !t.settings.GetBoolean(typewriterPref)
	t.settings.SetBoolean(typewriterPref, on)
	_ = t.settings.Save()
	if on {
		t.setStatus(T("Typewriter scrolling on: the line you write stays in the middle"))
	} else {
		t.setStatus(T("Typewriter scrolling off"))
	}
}

// runExCommand runs a command of the ex line that is not a line
// command: the terminal's own, the registry's that run here, else it
// says where it is in the window.
func (t *tuiSession) runExCommand(name, arg string) error {
	c, err := exCommandFor(name, arg)
	if err != nil {
		return err
	}
	if run, ok := tuiExRuns[c.name]; ok {
		return run(t, arg)
	}
	rc := commands().byID[c.id]
	if rc == nil || c.line() {
		return errors.New(T("%s is in Accolade's window: %s", ":"+c.name, T("Help")+" > "+cmd("help.page.ex").labelIn(t.cmdEnv())))
	}
	env := t.cmdEnv()
	if !rc.applies(env) {
		return fmt.Errorf(T(":%s is not for this document (%s)"), c.name, strings.TrimSuffix(rc.label, "…"))
	}
	return t.runCommand(rc, arg)
}

// tuiExRuns are the window's own ex commands (ex_window.go) the terminal
// gives itself.
var tuiExRuns = map[string]func(t *tuiSession, arg string) error{
	"edit": (*tuiSession).openArg,
	"help": func(t *tuiSession, arg string) error {
		if arg == "" {
			arg = "ex"
		}
		if _, ok := help.Get(arg); ok {
			t.showHelpPage(arg)
			return nil
		}
		if c, _ := exCommands().lookup(strings.TrimPrefix(arg, ":")); c != nil {
			t.showHelpPage("ex")
			t.setStatus(":" + c.name + " — " + T(c.desc))
			return nil
		}
		return fmt.Errorf(T("No help for %q"), arg)
	},
	"scene": func(t *tuiSession, arg string) error {
		line, err := sceneLine(t.outline(), arg)
		if err == nil {
			t.goToLine(line)
		}
		return err
	},
	"element": func(t *tuiSession, arg string) error {
		var choices []exChoice
		for _, el := range toolbarElements {
			choices = append(choices, exChoice{text: exElementName(el), label: el})
		}
		m := exFilter(choices, arg)
		if len(m) == 0 {
			return fmt.Errorf(T("No element %q (Tab lists them)"), arg)
		}
		if t.markdown {
			return errors.New(T("Elements are a screenplay's, in the script"))
		}
		markLineElement(t, m[0].label)
		return nil
	},
	"heading": func(t *tuiSession, arg string) error {
		n, err := strconv.Atoi(arg)
		if err != nil || n < 0 || n > 6 {
			return errors.New(T(":heading takes a level, 0 to 6"))
		}
		if !t.markdown {
			return errors.New(T("Headings are a Markdown document's"))
		}
		cmd("md.heading" + arg).sess(t)
		return nil
	},
	"draft":            (*tuiSession).saveVersionArg,
	"side":             (*tuiSession).sideArg,
	"next-heading":     func(t *tuiSession, _ string) error { return t.headingStep(1) },
	"previous-heading": func(t *tuiSession, _ string) error { return t.headingStep(-1) },
}

// runCommand gives a registry command in the terminal, or says where it
// is in the window.
func (t *tuiSession) runCommand(c *command, arg string) error {
	if k, ok := sideKindFor(c.id); ok && arg == "" && c.applies(t.cmdEnv()) && t.showInSide(k) { // beside the script, on a wide terminal
		return nil
	}
	switch {
	case c.tui.run != nil:
		return c.tui.run(t, arg)
	case c.sess != nil:
		c.sess(t)
		return nil
	}
	return errors.New(tuiWayOut(c, t.cmdEnv(), t.currentFile))
}

// outline is the document's sections and scenes (a Markdown document's
// headings).
func (t *tuiSession) outline() []outlineItem {
	if t.markdown {
		return markdownOutline(t.ed.Text())
	}
	return outlineOf(t.ed.Text(), t.sceneStarts())
}

// goToLine puts the cursor at a line's start.
func (t *tuiSession) goToLine(line int) {
	t.ed.Navigate(func(b *buffer.Buffer) { b.SetCursor(b.LineStart(min(max(line, 0), b.LineCount()-1)), false) })
}

// headingStep goes to the next (1) or previous (-1) heading.
func (t *tuiSession) headingStep(dir int) error {
	line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	items := t.outline()
	if dir > 0 {
		for _, it := range items {
			if it.Line > line {
				t.goToLine(it.Line)
				return nil
			}
		}
	} else {
		for i := len(items) - 1; i >= 0; i-- {
			if items[i].Line < line {
				t.goToLine(items[i].Line)
				return nil
			}
		}
	}
	return errors.New(T("No heading there"))
}

// The lists.

// showList opens a list, its first row chosen.
func (t *tuiSession) showList(l *tuiList) {
	if len(l.rows) == 0 {
		l.rows = []tuiRow{{text: T("(empty)")}}
	}
	if !l.ask && t.sideTook(l) { // the side pane's (tui_side.go)
		return
	}
	t.list = l
}

// shownList is the list the keys go to: the one over the text, else the
// side pane's while it has the keyboard; nil if none.
func (t *tuiSession) shownList() *tuiList {
	if t.list != nil {
		return t.list
	}
	if sd := t.sideShown(); sd != nil && sd.focus {
		return sd.list()
	}
	return nil
}

// showOpenItems lists what is open in the script: to-dos, notes, cuts,
// beats, revision notes, import notes; Enter goes to one.
func (t *tuiSession) showOpenItems() {
	l := &tuiList{title: cmd("view.notes").labelIn(t.cmdEnv())}
	items := t.openItems()
	l.here = func() []int {
		if i := t.currentIn(t.ed, items, t.ed.CursorOffset()); i >= 0 {
			return []int{i}
		}
		return nil
	}
	for _, it := range items {
		start := it.Start
		l.rows = append(l.rows, tuiRow{text: fmt.Sprintf("%s · %d: %s", it.Kind, it.Line+1, firstLine(itemWords(it))),
			act: func() { t.ed.Navigate(func(b *buffer.Buffer) { b.SetCursor(min(start, b.Len()), false) }) }})
	}
	t.showList(l)
}

// openItems are the items F8 steps through, of the kinds shown: the open
// items and findings, the import notes and the differences from a
// version, by place (the window's Revision tab's).
func (t *tuiSession) openItems() []openItem { return t.shownOf(t.scriptItems(t.ed.Text())) }

// stepOpen goes to the next (1) or previous (-1) open item (F8, Shift+F8)
// and says what it is, as the Revision tab's Next and Previous.
func (t *tuiSession) stepOpen(dir int) {
	items := t.openItems()
	if len(items) == 0 {
		t.setStatus(T("Nothing open of the kinds shown: no to-dos, cuts, notes, beats without a scene, revision notes, findings, import notes or changes"))
		return
	}
	cur := t.ed.CursorOffset()
	k, round := stepFrom(items, t.currentIn(t.ed, items, cur), cur, dir)
	it := items[k]
	t.ed.Navigate(func(b *buffer.Buffer) { b.SetCursor(max(0, min(it.Start, b.Len())), false) })
	t.stepped = &steppedAt{ed: t.ed, cur: t.ed.CursorOffset(), it: it}
	say := T("%s %d of %d: %s", it.Kind, k+1, len(items), firstLine(itemWords(it)))
	if round {
		say = T("Round again · %s", say)
	}
	t.setStatus(say)
}

// importNoteHere is the import note at the cursor, if one is.
func (t *tuiSession) importNoteHere() (importNote, bool) {
	cur := t.ed.CursorOffset()
	items := importItems(t.ed.Text())
	i := currentOpen(items, cur)
	if i < 0 {
		return importNote{}, false
	}
	for _, n := range importNotesOf(t.ed.Text()) {
		if n.End == items[i].End {
			return n, true
		}
	}
	return importNote{}, false
}

// noImportNote says that what is for an import note, and there is none
// at the cursor.
func noImportNote(what string) error {
	return errors.New(T("%s is for an import note: a reading in doubt that a PDF import or a check of the script noted (Review Import Notes lists them)", what))
}

// takeImport takes alternative alt of note n (-1: keeps its reading,
// the note taken out): one undo step.
func (t *tuiSession) takeImport(n importNote, alt int) error {
	text := t.ed.Text()
	nw, err := takeNote(text, t.lex().Language(t.language), n, alt)
	if err != nil {
		return err
	}
	replaceTextIn(t.ed, text, nw)
	return nil
}

// keepImportNote keeps the reading of the import note at the cursor.
func (t *tuiSession) keepImportNote() error {
	n, ok := t.importNoteHere()
	if !ok {
		return noImportNote(T("Keep Reading"))
	}
	return t.takeImport(n, -1)
}

// showTakes lists the alternatives of the import note at the cursor.
func (t *tuiSession) takesList() (*tuiList, error) {
	n, ok := t.importNoteHere()
	if !ok {
		return nil, noImportNote(cmd("revision.take").labelIn(t.cmdEnv()))
	}
	l := &tuiList{title: doubtWords(n)}
	for a, alt := range n.Alternatives {
		l.rows = append(l.rows, tuiRow{text: T("Take “%s”", shortReading(readingText(n.Doubt, alt), 60)), act: func() {
			if err := t.takeImport(n, a); err != nil {
				t.setStatus(err.Error())
			}
		}})
	}
	l.rows = append(l.rows, tuiRow{text: T("Keep Reading"), act: func() {
		if err := t.takeImport(n, -1); err != nil {
			t.setStatus(err.Error())
		}
	}})
	return l, nil
}

// showImportNotes lists the import notes: Enter goes to one, 1–9 take
// its alternative, k keeps its reading.
func (t *tuiSession) showImportNotes() {
	l := &tuiList{title: cmd("view.importNotes").labelIn(t.cmdEnv()), keys: T("Enter: go to it · 1–9: take that alternative · k: keep the reading"),
		hints: []tuiKeyHint{{key: "1–9", label: cmd("revision.take").labelIn(t.cmdEnv())}, {key: "k", label: cmd("revision.keepReading").labelIn(t.cmdEnv())}}}
	notes := importNotesOf(t.ed.Text())
	l.here = func() []int {
		line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
		for i, n := range notes {
			if n.Line == line {
				return []int{i}
			}
		}
		return nil
	}
	for _, n := range notes {
		start := n.Start
		l.rows = append(l.rows, tuiRow{text: fmt.Sprintf("%d: %s — %s", n.Line+1, doubtWords(n), doubtReason(n.Doubt)),
			act: func() { t.ed.Navigate(func(b *buffer.Buffer) { b.SetCursor(min(start, b.Len()), false) }) }})
	}
	l.more = func(k tuiKey, row int) bool {
		if row < 0 || row >= len(notes) {
			return false
		}
		alt := -2
		switch {
		case k.r >= '1' && k.r <= '9':
			alt = int(k.r - '1')
		case k.r == 'k':
			alt = -1
		}
		if alt == -2 || alt >= len(notes[row].Alternatives) {
			return false
		}
		if err := t.takeImport(notes[row], alt); err != nil {
			t.setStatus(err.Error())
		}
		t.showImportNotes() // read again: the note is gone
		if t.list != nil {
			t.list.at = min(row, len(t.list.rows)-1)
		}
		return true
	}
	t.showList(l)
}

// showVersions lists the versions, newest first: Enter compares one
// with the script now (a word diff), s keeps a new one, d steps through
// its differences with F8.
func (t *tuiSession) showVersions(compare bool) error {
	ds, err := t.versions()
	if err != nil {
		return err
	}
	title := cmd("file.drafts").labelIn(t.cmdEnv())
	if compare {
		title = cmd("collab.compare").labelIn(t.cmdEnv())
	}
	l := &tuiList{title: strings.TrimSuffix(title, "…"),
		keys:  T("Enter: compare with the script now · d: step through its differences with F8 · s: save a version"),
		hints: []tuiKeyHint{{key: "d", label: cmd("versions.since").labelIn(t.cmdEnv())}, {key: "s", label: cmd("file.saveDraft").labelIn(t.cmdEnv())}}}
	for _, d := range ds {
		l.rows = append(l.rows, tuiRow{text: draftLabel(d), act: func() {
			if err := t.compareWith(d); err != nil {
				t.setStatus(err.Error())
			}
		}})
	}
	if len(ds) == 0 {
		l.rows = []tuiRow{{text: T("No versions yet: s saves one")}}
	}
	l.more = func(k tuiKey, row int) bool {
		switch k.r {
		case 's':
			t.list = nil
			_ = t.saveVersionArg("")
			return true
		case 'd':
			if row >= 0 && row < len(ds) {
				if err := t.stepVersion(ds[row]); err != nil {
					t.setStatus(err.Error())
				}
				t.list = nil
				return true
			}
		}
		return false
	}
	t.showList(l)
	return nil
}

// stepVersion makes F8 step through the differences from d too.
func (t *tuiSession) stepVersion(d versions.Version) error {
	theirs, err := t.versionText(d)
	if err != nil {
		return err
	}
	t.diffs = &diffStep{key: t.storeKey(), id: d.ID, label: draftLabel(d), theirs: theirs, kept: map[string]bool{}}
	t.openHide[openDiff] = false
	n := 0
	for _, it := range t.openItems() {
		if it.Kind == openDiff {
			n++
		}
	}
	t.setStatus(T("Differences from %s: %s; F8 steps through them", draftLabel(d), TN(n, "%d change", "%d changes")))
	return nil
}

// compareWith shows the differences between version d and the script
// now, by scene: each change said in a phrase (Compare's), then its
// words, the cut in [- -] and the added in {+ +}.
func (t *tuiSession) compareWith(d versions.Version) error {
	theirs, err := t.versionText(d)
	if err != nil {
		return err
	}
	heading := t.diffHeading()
	now := t.ed.Text()
	rows := scriptdiff.Diff(scriptdiff.Split(theirs[:diffBody(theirs, t.markdown)], heading), scriptdiff.Split(now[:diffBody(now, t.markdown)], heading))
	removed, added, changed := scriptdiff.Count(rows)
	scenes := scriptdiff.Group(rows)
	nChanged := 0
	for _, sc := range scenes {
		if sc.Changed {
			nChanged++
		}
	}
	unit := TN(nChanged, "%d scene", "%d scenes")
	if t.markdown {
		unit = TN(nChanged, "%d section", "%d sections")
	}
	l := &tuiList{title: draftLabel(d) + " → " + T(nowLabel),
		keys: T("%s changed: %s cut, %s added, %s changed.", unit, TN(removed, "%d element", "%d elements"), TN(added, "%d element", "%d elements"), TN(changed, "%d element", "%d elements"))}
	for _, sc := range scenes {
		if !sc.Changed {
			continue
		}
		if sc.Heading != "" {
			l.rows = append(l.rows, tuiRow{text: sc.Heading})
		}
		for _, r := range sc.Rows {
			if r.Kind == scriptdiff.Same {
				continue
			}
			l.rows = append(l.rows, tuiRow{text: "  " + changePhrase(r)})
			if r.Kind == scriptdiff.Changed && t.settings != nil && t.settings.GetBoolean(compareLinesPref) { // Line by Line
				r.Words = scriptdiff.LineWords(r.Old, r.New)
			}
			for _, ln := range strings.Split(wordDiffText(r), "\n") {
				l.rows = append(l.rows, tuiRow{text: "    " + ln})
			}
		}
	}
	if len(l.rows) == 0 {
		l.rows = []tuiRow{{text: T("The same, word for word.")}}
	}
	t.showList(l)
	return nil
}

// wordDiffText is a row's change as text: the words cut in [- -], the
// added in {+ +}, the same as they are.
func wordDiffText(r scriptdiff.Row) string {
	switch r.Kind {
	case scriptdiff.Removed:
		return "[-" + r.Old + "-]"
	case scriptdiff.Added:
		return "{+" + r.New + "+}"
	}
	var b strings.Builder
	for i, w := range r.Words {
		if i > 0 {
			b.WriteString(" ")
		}
		switch w.Kind {
		case scriptdiff.Removed:
			b.WriteString("[-" + w.Text + "-]")
		case scriptdiff.Added:
			b.WriteString("{+" + w.Text + "+}")
		default:
			b.WriteString(w.Text)
		}
	}
	return b.String()
}

// showRecent lists the files opened last that still exist (Open
// Recent's); Enter opens one, the last row clears the list.
func (t *tuiSession) recentList() *tuiList {
	l := &tuiList{title: cmd("file.recent").labelIn(t.cmdEnv())}
	for _, p := range t.recentFiles() {
		l.rows = append(l.rows, tuiRow{text: p, act: func() {
			if err := t.openArg(p); err != nil {
				t.setStatus(err.Error())
			}
		}})
	}
	if len(l.rows) == 0 {
		l.rows = append(l.rows, tuiRow{text: T("No recent scripts")})
	} else {
		l.rows = append(l.rows, tuiRow{text: T("Clear List"), act: func() { t.clearRecent(); t.list = nil }})
	}
	return l
}

// showCheats lists the cheat sheets; Enter shows one.
func (t *tuiSession) cheatsList() *tuiList {
	l := &tuiList{title: cmd("help.cheats").labelIn(t.cmdEnv())}
	for _, p := range help.CheatsFor(t.markdown) {
		slug := p.Slug
		l.rows = append(l.rows, tuiRow{text: T(p.Title), act: func() { t.showHelpPage(slug) }})
	}
	return l
}

// showHelpPage shows a help page to read; its links to other pages are
// rows Enter follows.
func (t *tuiSession) showHelpPage(slug string) {
	p, ok := help.Get(slug)
	if !ok {
		t.setStatus(fmt.Sprintf(T("No help for %q"), slug))
		return
	}
	l := &tuiList{title: T(p.Title), keys: T("Up and Down read on · Enter follows a link · Escape closes")}
	for _, ln := range strings.Split(p.Markdown, "\n") {
		row := tuiRow{text: ln}
		for _, link := range help.Links(ln) {
			if target := help.Resolve(slug, link); target.Slug != "" {
				to := target.Slug
				row.act = func() { t.showHelpPage(to) }
				break
			}
		}
		l.rows = append(l.rows, row)
	}
	t.showList(l)
}

// The menu bar.

// openMenu opens the menu bar at its first menu.
func (t *tuiSession) openMenu() {
	t.menu = &tuiMenu{menus: t.menuBar()}
	t.menu.row = t.menu.firstRow(0)
	t.line, t.list = nil, nil
}

// askQuit quits, asking first if there are unsaved changes: Ctrl+Q and
// the menu's Quit.
func (t *tuiSession) askQuit() {
	if !t.hasChanges {
		t.quit = true
		return
	}
	t.confirm(T("You have unsaved changes in %d window(s). Are you sure you want to quit?", 1), func() { t.quit = true })
}

// tuiQuitCommand is Quit, Ctrl+Q: the window's first menu has it from Fyne, which
// appends it there itself (commands.go), so the terminal appends it to its
// own first menu the same way.
var tuiQuitCommand = func() *command {
	c := &command{id: "app.quit", label: TL("Quit"),
		keys: []fyne.Shortcut{&desktop.CustomShortcut{KeyName: fyne.KeyQ, Modifier: fyne.KeyModifierShortcutDefault}}}
	c.tui.run = func(t *tuiSession, _ string) error { t.askQuit(); return nil }
	return c
}()

// menuBar is the menu bar as the terminal shows it now: the registry's
// menus (menuBarLayout), the commands that apply, each marked as the
// window's where it is; nothing made by hand.
func (t *tuiSession) menuBar() []tuiMenuDef {
	env := t.cmdEnv()
	var out []tuiMenuDef
	for _, m := range commands().menuBar {
		if m.when != nil && !m.when(env) {
			continue
		}
		d := tuiMenuDef{title: T(m.title)}
		d.rows = t.menuRows(m.homes, env, 0)
		// no separator first, last, or two together
		var rows []tuiMenuRow
		for _, r := range d.rows {
			if r.sep && (len(rows) == 0 || rows[len(rows)-1].sep) {
				continue
			}
			rows = append(rows, r)
		}
		for len(rows) > 0 && rows[len(rows)-1].sep {
			rows = rows[:len(rows)-1]
		}
		d.rows = rows
		if len(out) == 0 && len(d.rows) > 0 { // the first menu ends with Quit, as Fyne's does in the window
			d.rows = append(d.rows, tuiMenuRow{sep: true}, tuiMenuRow{label: T(tuiQuitCommand.label), key: tuiKeyOf(tuiQuitCommand), c: tuiQuitCommand})
		}
		if len(d.rows) > 0 {
			out = append(out, d)
		}
	}
	return out
}

// menuRows are a menu's homes as rows.
func (t *tuiSession) menuRows(homes []home, env cmdEnv, indent int) []tuiMenuRow {
	var rows []tuiMenuRow
	for _, h := range homes {
		switch {
		case h.sep:
			rows = append(rows, tuiMenuRow{sep: true})
		case h.sub != nil:
			sub := t.menuRows(h.sub, env, indent+1)
			if len(sub) > 0 {
				rows = append(rows, tuiMenuRow{label: T(h.label), head: true, indent: indent})
				rows = append(rows, sub...)
			}
		case h.id != "":
			c := commands().byID[h.id]
			if c == nil || !c.applies(env) {
				continue
			}
			label := c.labelIn(env)
			if h.label != "" {
				label = T(h.label)
			}
			row := tuiMenuRow{label: label, c: c, indent: indent}
			if c.inTUI() {
				row.key = tuiKeyOf(c)
			}
			rows = append(rows, row)
		}
	}
	return rows
}

// firstRow is the first row of menu m that can be chosen.
func (m *tuiMenu) firstRow(at int) int {
	for i, r := range m.menus[at].rows {
		if r.c != nil {
			return i
		}
	}
	return 0
}

// menuKey is a key while the menu bar is open.
func (t *tuiSession) menuKey(k tuiKey) {
	m := t.menu
	rows := m.menus[m.at].rows
	step := func(d int) {
		for i := 1; i <= len(rows); i++ {
			j := (m.row + d*i + len(rows)*i) % len(rows)
			if rows[j].c != nil {
				m.row = j
				return
			}
		}
	}
	switch k.name {
	case "Esc", "F10":
		t.menu = nil
	case "Left", "Right":
		d := 1
		if k.name == "Left" {
			d = -1
		}
		m.at = (m.at + d + len(m.menus)) % len(m.menus)
		m.row = m.firstRow(m.at)
	case "Up":
		step(-1)
	case "Down":
		step(1)
	case "Home":
		m.row = m.firstRow(m.at)
	case "Enter":
		c := rows[m.row].c
		t.menu = nil
		if c == nil {
			return
		}
		if err := t.runCommand(c, ""); err != nil {
			t.setStatus(err.Error())
		}
	case "":
		// a letter: the next row starting with it (the menu titles' too,
		// with Alt)
		r := strings.ToLower(string(k.r))
		if k.alt {
			for i, d := range m.menus {
				if strings.HasPrefix(strings.ToLower(d.title), r) {
					m.at, m.row = i, m.firstRow(i)
					return
				}
			}
			return
		}
		for i := 1; i <= len(rows); i++ {
			j := (m.row + i) % len(rows)
			if rows[j].c != nil && strings.HasPrefix(strings.ToLower(strings.TrimSpace(rows[j].label)), r) {
				m.row = j
				return
			}
		}
	}
}

// menuSaid is what the chosen menu row is, for the status line: its
// menu, label, key, and where it is if it is the window's.
func (t *tuiSession) menuSaid() string {
	m := t.menu
	d := m.menus[m.at]
	r := d.rows[m.row]
	if r.c == nil {
		return d.title
	}
	say := fmt.Sprintf("%s > %s", d.title, strings.TrimSpace(r.label))
	if r.key != "" {
		say += " (" + r.key + ")"
	}
	if !r.c.inTUI() {
		say += " · " + T("in the window")
	}
	return say + fmt.Sprintf(" · %d/%d", m.row+1, len(d.rows))
}

// listKey is a key while a list is open.
func (t *tuiSession) listKey(k tuiKey, page int) {
	l := t.list
	n := len(l.rows)
	defer l.movedFrom(l.at, k)
	if k.alt && l.more != nil && l.more(k, l.at) { // a list's own Alt keys first (the cards' moves)
		return
	}
	switch k.name {
	case "Esc":
		t.list = nil
		if l.esc != nil {
			l.esc()
		}
	case "Up":
		l.at = max(l.at-1, 0)
	case "Down":
		l.at = min(l.at+1, n-1)
	case "PgUp":
		l.at = max(l.at-page, 0)
	case "PgDn":
		l.at = min(l.at+page, n-1)
	case "Home":
		l.at = 0
	case "End":
		l.at = n - 1
	case "Enter":
		if act := l.rows[l.at].act; act != nil {
			t.list = nil
			act()
		}
		return
	default:
		if l.more != nil && l.more(k, l.at) {
			return
		}
		if k.r == 'q' {
			t.list = nil
		}
	}
}

// movedFrom tells the list's moved the row chosen now, if a key moved it
// from row was.
func (l *tuiList) movedFrom(was int, k tuiKey) {
	if l.moved == nil || l.at == was {
		return
	}
	l.prev = was
	l.moved(l.at, k.shift)
}

// lineKey is a key while the bottom line asks. Besides the arrows it has
// readline's keys (Joop: the terminal lacked them): Ctrl+A/E start and
// end, Ctrl+B/F and Alt+B/F (or Ctrl+←/→) a character or a word, Ctrl+D
// the character on, Ctrl+H the one before, Ctrl+W and Alt+Backspace the
// word before, Alt+D the word on, Ctrl+K to the end, Ctrl+U to the
// start, Ctrl+Y what those last cut, Ctrl+T the two characters swapped,
// Ctrl+P/N the history.
func (t *tuiSession) lineKey(k tuiKey) {
	l := t.line
	if t.readlineKey(l, k) {
		return
	}
	switch k.name {
	case "Esc":
		t.line = nil
		t.exVisual = [2]int{-1, -1}
		if l.esc != nil {
			l.esc()
		}
	case "Enter":
		text := string(l.text)
		t.line = nil
		l.done(text)
	case "Left":
		l.cur = max(l.cur-1, 0)
	case "Right":
		l.cur = min(l.cur+1, len(l.text))
	case "Home":
		l.cur = 0
	case "End":
		l.cur = len(l.text)
	case "Backspace":
		if l.cur > 0 {
			l.text = append(l.text[:l.cur-1], l.text[l.cur:]...)
			l.cur--
		} else if len(l.text) == 0 {
			t.line = nil // vim: Backspace on an empty line leaves it
			return
		}
		l.edited()
	case "Delete":
		if l.cur < len(l.text) {
			l.text = append(l.text[:l.cur], l.text[l.cur+1:]...)
		}
		l.edited()
	case "Tab", "Backtab":
		t.completeLine(k.name == "Backtab")
	case "Up", "Down":
		if l.ex {
			t.lineHistory(k.name == "Up")
		}
	case "":
		if k.ctrl || k.alt || k.r == 0 {
			return
		}
		l.text = append(l.text[:l.cur], append([]rune{k.r}, l.text[l.cur:]...)...)
		l.cur++
		l.edited()
	}
}

// readlineKey runs readline's keys on the line (lineKey); false: not one.
func (t *tuiSession) readlineKey(l *tuiLine, k tuiKey) bool {
	word := func(from, step int) int { // the next word's edge from from, going step
		i := from
		if step < 0 {
			for i > 0 && unicode.IsSpace(l.text[i-1]) {
				i--
			}
			for i > 0 && !unicode.IsSpace(l.text[i-1]) {
				i--
			}
			return i
		}
		for i < len(l.text) && unicode.IsSpace(l.text[i]) {
			i++
		}
		for i < len(l.text) && !unicode.IsSpace(l.text[i]) {
			i++
		}
		return i
	}
	cut := func(from, to int) { // the text from..to, kept for Ctrl+Y
		if from >= to {
			return
		}
		t.lineKill = append([]rune(nil), l.text[from:to]...)
		l.text = append(l.text[:from:from], l.text[to:]...)
		l.cur = from
		l.edited()
	}
	switch {
	case k.ctrl && k.name == "Left", k.alt && k.name == "Left", k.alt && k.name == "" && k.r == 'b':
		l.cur = word(l.cur, -1)
	case k.ctrl && k.name == "Right", k.alt && k.name == "Right", k.alt && k.name == "" && k.r == 'f':
		l.cur = word(l.cur, 1)
	case k.alt && k.name == "Backspace", k.ctrl && k.name == "" && k.r == 'w':
		cut(word(l.cur, -1), l.cur)
	case k.alt && k.name == "" && k.r == 'd':
		cut(l.cur, word(l.cur, 1))
	case !k.ctrl || k.name != "":
		return false
	case k.r == 'a':
		l.cur = 0
	case k.r == 'e':
		l.cur = len(l.text)
	case k.r == 'b':
		l.cur = max(l.cur-1, 0)
	case k.r == 'f':
		l.cur = min(l.cur+1, len(l.text))
	case k.r == 'd':
		if len(l.text) == 0 { // as a shell: Ctrl+D on an empty line leaves it
			t.lineKey(tuiKey{name: "Esc"})
			return true
		}
		if l.cur < len(l.text) {
			l.text = append(l.text[:l.cur], l.text[l.cur+1:]...)
			l.edited()
		}
	case k.r == 'k':
		cut(l.cur, len(l.text))
	case k.r == 'u':
		cut(0, l.cur)
	case k.r == 'y':
		if len(t.lineKill) > 0 {
			l.text = append(l.text[:l.cur:l.cur], append(append([]rune(nil), t.lineKill...), l.text[l.cur:]...)...)
			l.cur += len(t.lineKill)
			l.edited()
		}
	case k.r == 't':
		if l.cur > 0 && len(l.text) > 1 {
			i := min(l.cur, len(l.text)-1)
			l.text[i-1], l.text[i] = l.text[i], l.text[i-1]
			l.cur = i + 1
			l.edited()
		}
	case k.r == 'p', k.r == 'n':
		if l.ex {
			t.lineHistory(k.r == 'p')
		}
	default:
		return false
	}
	return true
}

// edited: what was typed changed; Tab completes it afresh.
func (l *tuiLine) edited() { l.retype(string(l.text), exCompletion{}) }

// set writes text in the line, the cursor at its end.
func (l *tuiLine) set(text string) { l.text, l.cur = []rune(text), len([]rune(text)) }

// completeLine writes the next choice that completes the line (back:
// the one before), as the window's ex line does with Tab (exInput); a
// choice taken completes afresh at the next Tab.
func (t *tuiSession) completeLine(back bool) {
	l := t.line
	if l.chosen < 0 && !l.moved {
		switch {
		case l.ex:
			l.retype(string(l.text), exCommands().complete(t.exCtx(), string(l.text)))
		case len(l.names) > 0:
			l.retype(string(l.text), promptCompletion(l.names, string(l.text)))
		default:
			return
		}
	}
	text, took, ok := l.step(map[bool]int{true: -1, false: 1}[back])
	if !ok {
		t.setStatus(T("Nothing completes it"))
		return
	}
	c, n := l.comp.choices[l.chosen], len(l.comp.choices)
	l.set(text)
	say := fmt.Sprintf("%d/%d %s", l.chosen+1, n, c.label)
	if c.desc != "" {
		say += " — " + c.desc
	}
	t.setStatus(say)
	if took { // what it takes next completes afresh
		l.edited()
	}
}

// lineHistory goes up or down through the ex commands given before.
func (t *tuiSession) lineHistory(up bool) {
	l := t.line
	l.set(l.recall(t.exState.history, up))
}

// exCtx is what the ex line completes from in the terminal.
func (t *tuiSession) exCtx() exCtx {
	ctx := exCtx{env: t.cmdEnv(), files: true, headings: t.outline(), dir: "."}
	if t.currentFile != "" {
		ctx.dir = filepath.Dir(t.currentFile)
	} else if wd, err := os.Getwd(); err == nil {
		ctx.dir = wd
	}
	ctx.refs = exRefChoicesIn(t)
	ctx.categories = tagCategoryNamesIn(t)
	ctx.items = t.exItems
	return ctx
}

// exItems are a command's options in the terminal: its choices (the
// same list its submenu or picker offers), a list command's rows, who
// is here to follow, the characters. What Tab lists after its name.
func (t *tuiSession) exItems(id string) []exChoice {
	if id == "session.follow" && t.shared != nil { // who is here (tui_collab.go)
		var out []exChoice
		for _, p := range t.shared.session.Here() {
			out = append(out, exChoice{text: p.Name, label: p.Name})
		}
		return out
	}
	if rc := commands().byID[id]; rc != nil && rc.choices != nil {
		var out []exChoice
		for _, o := range rc.choices(&t.docFile) {
			text := o.value
			if text == "" {
				text = T(o.label)
			}
			out = append(out, exChoice{text: text, label: T(o.label), desc: T(o.short)})
		}
		return out
	}
	if l := t.listFor(id); l != nil {
		var out []exChoice
		for _, r := range l.rows {
			if r.act != nil && r.text != "" {
				out = append(out, exChoice{text: r.text, label: r.text})
			}
		}
		return out
	}
	if id == "versions.since" {
		labels, _, _, err := sinceOptions(t)
		if err != nil {
			return nil
		}
		var out []exChoice
		for _, l := range labels {
			out = append(out, exChoice{text: l, label: l})
		}
		return out
	}
	if id == "chars.scenes" {
		var out []exChoice
		for _, c := range charactersOf(t).chars {
			out = append(out, exChoice{text: c.Name, label: c.Name})
		}
		return out
	}
	return nil
}

// listFor is the list a list command shows in the terminal, by command
// id (nil: not one, or nothing to list now).
func (t *tuiSession) listFor(id string) *tuiList {
	switch id {
	case "file.recent":
		return t.recentList()
	case "file.openSample":
		return t.samplesList()
	case "file.newStructure":
		return t.newStructureList()
	case "write.insertStructure":
		return t.structuresList()
	case "help.cheats":
		return t.cheatsList()
	case "revision.beats":
		return t.beatsList()
	case "revision.take":
		l, _ := t.takesList()
		return l
	}
	return nil
}

// pickList shows l, or with arg runs the row arg names (its text, or
// the best it begins or matches, as Tab completes it).
func (t *tuiSession) pickList(name, arg string, l *tuiList) error {
	if strings.TrimSpace(arg) == "" {
		t.showList(l)
		return nil
	}
	var choices []exChoice
	rows := map[string]*tuiRow{}
	for i := range l.rows {
		if l.rows[i].act != nil && l.rows[i].text != "" {
			choices = append(choices, exChoice{text: l.rows[i].text, label: l.rows[i].text})
			rows[l.rows[i].text] = &l.rows[i]
		}
	}
	if r := rowNamed(choices, arg); r != "" {
		rows[r].act()
		return nil
	}
	m := exFilter(choices, arg)
	if len(m) == 0 {
		return fmt.Errorf(T(":%s has no %q (Tab lists them)"), name, arg)
	}
	rows[m[0].text].act()
	return nil
}

// rowNamed is the row arg names before a fuzzy match would choose: the
// row itself, or a file's name (with or without its extension), then a
// file name it begins (:recent list is list.fountain, not Clear List).
func rowNamed(choices []exChoice, arg string) string {
	arg = strings.TrimSpace(arg)
	base := func(text string) string {
		if i := strings.Index(text, "  "); i > 0 && strings.Trim(text[:i], "0123456789") == "" {
			text = text[i+2:] // the window's menu numbers its first nine: "1  list.fountain"
		}
		return filepath.Base(filepath.FromSlash(text))
	}
	for _, c := range choices {
		b := base(c.text)
		if strings.EqualFold(c.text, arg) || strings.EqualFold(b, arg) || strings.EqualFold(strings.TrimSuffix(b, filepath.Ext(b)), arg) {
			return c.text
		}
	}
	for _, c := range choices {
		if strings.HasPrefix(strings.ToLower(c.text), strings.ToLower(arg)) || strings.HasPrefix(strings.ToLower(base(c.text)), strings.ToLower(arg)) {
			return c.text
		}
	}
	return ""
}

// tuiKeyOf is c's key as the terminal gives it ("Ctrl+S"): a Ctrl and a
// letter alone; "" for none.
func tuiKeyOf(c *command) string {
	if len(c.keys) == 0 {
		return ""
	}
	ks, ok := c.keys[0].(fyne.KeyboardShortcut)
	if !ok || ks.Mod() != fyne.KeyModifierShortcutDefault {
		return ""
	}
	k := string(ks.Key())
	if len(k) != 1 || k[0] < 'A' || k[0] > 'Z' || strings.Contains("IMH", k) { // Tab, Enter and Backspace in a terminal
		return ""
	}
	return "Ctrl+" + k
}
