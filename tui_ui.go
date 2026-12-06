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

	"fyne.io/fyne/v2"
	"github.com/LaPingvino/lexington/writer"

	"github.com/LaPingvino/accolade/docs/help"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/scriptdiff"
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
	// Tab's completion: the choices of stem, the one written in (-1 none);
	// back: how far up the history
	stem   string
	comp   exCompletion
	chosen int
	back   int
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
}

// tuiRow is a row of a list; act is what Enter does with it.
type tuiRow struct {
	text string
	act  func()
}

// ask opens the bottom line with label, then gives done what was typed
// (Escape gives nothing). names complete with Tab.
func (t *tuiSession) ask(label, text string, names []string, done func(string)) {
	t.line = &tuiLine{prompt: label, text: []rune(text), cur: len([]rune(text)), names: names, done: done, chosen: -1}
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
		t.ed.TypedShortcut(&fyne.ShortcutPaste{Clipboard: t})
	case cut:
		t.ed.TypedShortcut(&fyne.ShortcutCut{Clipboard: t})
	default:
		t.ed.TypedShortcut(&fyne.ShortcutCopy{Clipboard: t})
	}
}

// Content and SetContent are the terminal's clipboard, as the editor's
// shortcuts take one (fyne.Clipboard).
func (t *tuiSession) Content() string           { return t.clip }
func (t *tuiSession) SetContent(content string) { t.clip = content }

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

// pathOf is a path typed: ~ the home, relative to the file's folder.
func (t *tuiSession) pathOf(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, p[2:])
		}
	}
	if !filepath.IsAbs(p) && t.currentFile != "" {
		p = filepath.Join(filepath.Dir(t.currentFile), p)
	}
	return p
}

// saveAsked saves, asking for a name if the document has none.
func (t *tuiSession) saveAsked() error {
	if t.currentFile == "" {
		return t.saveAsArg("")
	}
	if err := t.SaveFile(); err != nil {
		return err
	}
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
	d, _, err := t.keepVersion(savedDraft{Name: arg, Kind: kindDraft}, []byte(t.ed.Text()), draftExt(t.markdown), nil, time.Now(), false)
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
		if err := exportMarkdownDoc(text, markdownTitle(text, t.scriptName()), out, f, page, page.titlePageOf(text, t.scriptName()), t.citeInputsFor(text)); err != nil {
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

// runExCommand runs a command of the ex line that is not a line
// command: the terminal's own, the registry's that run here, else it
// says where it is in the window.
func (t *tuiSession) runExCommand(name, arg string) error {
	c, amb := exCommands().lookup(name)
	if c == nil {
		if len(amb) > 0 {
			if len(amb) > 6 {
				amb = append(amb[:6], "…")
			}
			return fmt.Errorf(T("E464: :%s is more than one command: %s (Tab lists them)"), name, strings.Join(amb, ", "))
		}
		return fmt.Errorf(T("E492: not an editor command: %s (:help lists them)"), name)
	}
	if c.argReq && arg == "" {
		return fmt.Errorf(T(":%s wants %s (Tab lists them)"), c.name, c.usage)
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
		items := t.outline()
		num, _, _ := strings.Cut(arg, " ") // "2" or "2 EXT. FIELD": the second scene
		n := 0
		for _, it := range items {
			if it.Scene {
				n++
			}
			if strings.EqualFold(it.Text, arg) || it.Scene && strconv.Itoa(n) == num {
				t.goToLine(it.Line)
				return nil
			}
		}
		var choices []exChoice
		for i, it := range items {
			choices = append(choices, exChoice{text: it.Text, label: strconv.Itoa(i)})
		}
		m := exFilter(choices, arg)
		if len(m) == 0 {
			return fmt.Errorf(T("No scene or section like %q"), arg)
		}
		i, _ := strconv.Atoi(m[0].label)
		t.goToLine(items[i].Line)
		return nil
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
	"next-heading":     func(t *tuiSession, _ string) error { return t.headingStep(1) },
	"previous-heading": func(t *tuiSession, _ string) error { return t.headingStep(-1) },
}

// runCommand gives a registry command in the terminal, or says where it
// is in the window.
func (t *tuiSession) runCommand(c *command, arg string) error {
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
	t.list = l
	if len(l.rows) == 0 {
		l.rows = []tuiRow{{text: T("(empty)")}}
	}
}

// showScenes lists the sections and scenes; Enter goes to one.
func (t *tuiSession) showScenes() {
	l := &tuiList{title: cmd("view.outline").labelIn(t.cmdEnv())}
	cur, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	scene := 0
	for _, it := range t.outline() {
		text := strings.Repeat("  ", max(it.Level-1, 0)) + it.Text
		if it.Scene {
			scene++
			text = strconv.Itoa(scene) + ". " + text
		}
		line := it.Line
		if line <= cur {
			l.at = len(l.rows)
		}
		l.rows = append(l.rows, tuiRow{text: text, act: func() { t.goToLine(line) }})
	}
	t.showList(l)
}

// showOpenItems lists what is open in the script: to-dos, notes, cuts,
// beats, revision notes, import notes; Enter goes to one.
func (t *tuiSession) showOpenItems() {
	l := &tuiList{title: cmd("view.notes").labelIn(t.cmdEnv())}
	for _, it := range t.openItems() {
		start := it.Start
		l.rows = append(l.rows, tuiRow{text: fmt.Sprintf("%s · %d: %s", it.Kind, it.Line+1, firstLine(itemWords(it))),
			act: func() { t.ed.Navigate(func(b *buffer.Buffer) { b.SetCursor(min(start, b.Len()), false) }) }})
	}
	t.showList(l)
}

// openItems are the items F8 steps through: the open items, the import
// notes and the differences from a version, by place.
func (t *tuiSession) openItems() []openItem {
	text := t.ed.Text()
	items := withImports(openItemsOf(text, t.sceneStarts(), t.markdown, t.everySectionBeat), importItems(text))
	if d := t.diffs; d != nil {
		if d.text != text {
			d.text = text
			d.stops = compareForSteps(text, d.theirs, nil, t.diffHeading(), t.markdown, false).stops
		}
		items = withImports(items, d.stops)
	}
	return items
}

// diffHeading tells a heading's line as Compare does.
func (t *tuiSession) diffHeading() func(string) bool {
	if t.markdown {
		return func(l string) bool { return strings.HasPrefix(l, "#") }
	}
	starts := t.sceneStarts()
	return func(l string) bool { return isSceneHeadingIn(l, starts) || forcedHeading(l) }
}

// stepOpen goes to the next (1) or previous (-1) open item (F8, Shift+F8)
// and says what it is, as the Revision tab's Next and Previous.
func (t *tuiSession) stepOpen(dir int) {
	items := t.openItems()
	if len(items) == 0 {
		t.setStatus(T("Nothing open of the kinds shown: no to-dos, cuts, notes, beats without a scene, revision notes, findings, import notes or changes"))
		return
	}
	cur := t.ed.CursorOffset()
	k, round := -1, false
	i := currentOpen(items, cur)
	if s := t.stepped; s != nil && s.cur == cur {
		for j, it := range items {
			if sameItem(it, s.it) {
				i = j
			}
		}
	}
	switch {
	case i >= 0:
		k = i + dir
		round = k < 0 || k >= len(items)
		k = (k + len(items)) % len(items)
	case dir > 0:
		for j, it := range items {
			if it.Start > cur {
				k = j
				break
			}
		}
		if k < 0 {
			k, round = 0, true
		}
	default:
		for j := len(items) - 1; j >= 0; j-- {
			if items[j].Start < cur {
				k = j
				break
			}
		}
		if k < 0 {
			k, round = len(items)-1, true
		}
	}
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
func (t *tuiSession) showTakes() error {
	n, ok := t.importNoteHere()
	if !ok {
		return noImportNote(cmd("revision.take").labelIn(t.cmdEnv()))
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
	t.showList(l)
	return nil
}

// showImportNotes lists the import notes: Enter goes to one, 1–9 take
// its alternative, k keeps its reading.
func (t *tuiSession) showImportNotes() {
	l := &tuiList{title: cmd("view.importNotes").labelIn(t.cmdEnv()), keys: T("Enter: go to it · 1–9: take that alternative · k: keep the reading")}
	notes := importNotesOf(t.ed.Text())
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
		keys: T("Enter: compare with the script now · d: step through its differences with F8 · s: save a version")}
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
func (t *tuiSession) stepVersion(d savedDraft) error {
	theirs, err := t.versionText(d)
	if err != nil {
		return err
	}
	t.diffs = &tuiDiffs{label: draftLabel(d), theirs: theirs}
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
func (t *tuiSession) compareWith(d savedDraft) error {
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

// showRecent lists the files opened last; Enter opens one.
func (t *tuiSession) showRecent() {
	l := &tuiList{title: cmd("file.recent").labelIn(t.cmdEnv())}
	if t.settings != nil {
		for _, p := range t.settings.GetStringSlice("recent-files") {
			l.rows = append(l.rows, tuiRow{text: p, act: func() {
				if err := t.openArg(p); err != nil {
					t.setStatus(err.Error())
				}
			}})
		}
	}
	t.showList(l)
}

// showCheats lists the cheat sheets; Enter shows one.
func (t *tuiSession) showCheats() {
	l := &tuiList{title: cmd("help.cheats").labelIn(t.cmdEnv())}
	for _, p := range help.CheatsFor(t.markdown) {
		slug := p.Slug
		l.rows = append(l.rows, tuiRow{text: T(p.Title), act: func() { t.showHelpPage(slug) }})
	}
	t.showList(l)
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
	switch k.name {
	case "Esc":
		t.list = nil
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
	default:
		if l.more != nil && l.more(k, l.at) {
			return
		}
		if k.r == 'q' {
			t.list = nil
		}
	}
}

// lineKey is a key while the bottom line asks.
func (t *tuiSession) lineKey(k tuiKey) {
	l := t.line
	switch k.name {
	case "Esc":
		t.line = nil
		t.exVisual = [2]int{-1, -1}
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
		if k.ctrl && k.r == 'u' {
			l.text, l.cur = l.text[l.cur:], 0
			l.edited()
			return
		}
		if k.ctrl || k.alt || k.r == 0 {
			return
		}
		l.text = append(l.text[:l.cur], append([]rune{k.r}, l.text[l.cur:]...)...)
		l.cur++
		l.edited()
	}
}

// edited: what was typed changed; Tab completes it afresh.
func (l *tuiLine) edited() {
	l.stem, l.comp, l.chosen = string(l.text), exCompletion{}, -1
}

// completeLine writes the next choice that completes the line (back:
// the one before), as the window's ex line does with Tab.
func (t *tuiSession) completeLine(back bool) {
	l := t.line
	if l.chosen < 0 {
		l.stem = string(l.text)
		switch {
		case l.ex:
			l.comp = exCommands().complete(t.exCtx(), l.stem)
		case len(l.names) > 0:
			l.comp = promptCompletion(l.names, l.stem)
		default:
			return
		}
	}
	n := len(l.comp.choices)
	if n == 0 {
		t.setStatus(T("Nothing completes it"))
		return
	}
	switch {
	case l.chosen < 0 && back:
		l.chosen = n - 1
	case l.chosen < 0:
		l.chosen = 0
	case back:
		l.chosen = (l.chosen - 1 + n) % n
	default:
		l.chosen = (l.chosen + 1) % n
	}
	c := l.comp.choices[l.chosen]
	text := l.stem[:min(l.comp.start, len(l.stem))] + c.text
	l.text, l.cur = []rune(text), len([]rune(text))
	say := fmt.Sprintf("%d/%d %s", l.chosen+1, n, c.label)
	if c.desc != "" {
		say += " — " + c.desc
	}
	t.setStatus(say)
	if n == 1 { // the only one: taken, what it takes next completes afresh
		l.edited()
	}
}

// lineHistory goes up or down through the ex commands given before.
func (t *tuiSession) lineHistory(up bool) {
	l := t.line
	h := t.exState.history
	if up {
		l.back = min(l.back+1, len(h))
	} else {
		l.back = max(l.back-1, 0)
	}
	text := ""
	if l.back > 0 {
		text = h[len(h)-l.back]
	}
	l.text, l.cur = []rune(text), len([]rune(text))
	l.stem, l.comp, l.chosen = text, exCompletion{}, -1
}

// exCtx is what the ex line completes from in the terminal.
func (t *tuiSession) exCtx() exCtx {
	ctx := exCtx{env: t.cmdEnv(), files: true, headings: t.outline(), dir: "."}
	if t.currentFile != "" {
		ctx.dir = filepath.Dir(t.currentFile)
	} else if wd, err := os.Getwd(); err == nil {
		ctx.dir = wd
	}
	ctx.items = func(string) []string { return nil }
	return ctx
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
