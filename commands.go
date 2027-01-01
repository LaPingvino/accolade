// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"

	lexreport "github.com/LaPingvino/lexington/report"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The command registry: every command the user can give is defined here
// once (its id, label, icon, shortcuts, when it applies and what it does),
// and where it lives too: the menu bar (menuBarLayout), the header bar's
// two rows (topRowLayout, screenplayRowLayout, markdownRowLayout) and the
// editor's context menu (contextLayout). menus.go, header_bar.go and the
// shortcuts read these; the ribbon and a command palette are to read them
// too (LOOP.md), so nothing is defined twice.
//
// Keyboard shortcuts live on the main menu: while the editor has focus,
// Fyne hands shortcuts to the focused widget and only main menu shortcuts
// get a look first. A command's first key is its menu item's; further
// keys (Alt+Enter for full screen, F6 for the panes) are caught before the
// focused widget sees them (keyPreview, window.go).

// cmdEnv is what a command's rules look at: the kind of document, where
// Accolade runs, and the script's state.
type cmdEnv struct {
	markdown bool // a Markdown document, not a screenplay
	browser  bool // the WebAssembly build: one window, no programs run
	kiosk    bool // accolade --kiosk: the only program on a writing machine (kiosk.go)
	pandoc   bool // pandoc is there to import more formats
	source   bool // the screenplay has a source (Adaptation)
	locked   bool // its scene numbers are locked (Production)
	pages    bool // its pages are locked (Production)
	renamed  bool // the last rename can be taken back (relocate.go)
	brought  bool // the script brought Lexington settings of its own (lexington_carried.go)
	issued   bool // the script has an issue (revisions.go)
	// sourceLocked: a source lock is in the drafts store; sourceChanged:
	// linked passages changed since (stages.go)
	sourceLocked, sourceChanged bool
	// rigid: the user works in the Rigid style (versions_style.go)
	rigid bool
	// fontSize: the editor's text size (Larger and Smaller Text)
	fontSize int
	// away: the script is not the middle tab in front (middle.go);
	// midDoc: what is there is a Markdown document of its own (the
	// source, the notes); midTabs: there are middle tabs beside the
	// script's. markdown stays the file's kind: the menus that act on the
	// document (Adaptation, Production, Export) are the script's while it
	// is away
	away, midDoc, midTabs bool
	// midSide: the middle tab in front can go back to the side panes (a
	// pane's; not the stripboard, the pages); strips: the stripboard is
	// in front (the ribbon's Stripboard tab comes forward); board: what
	// its commands can do (stripstab.go)
	midSide, strips bool
	board           stripState
	// a preview is shown (the page view, or a document's Live Preview:
	// the Preview tab); livePreview: the Live Preview; pagesShown: pages
	// are in sight; pdfFile: a PDF to save; refreshable: the pages can be
	// made again; setup: their page setup can be changed (previewtab.go)
	preview, livePreview, pagesShown, pdfFile, refreshable, setup bool
	// ribbon: the ribbon shows; smart: in its Smart order; phone: at a
	// phone's width (quick.go)
	ribbon, smart, phone bool
	// moreOpen: a group's More tab is open (ribbon_more.go)
	moreOpen bool
	// cards: the cards are the middle tab in front (the Cards tab);
	// timeline: as their timeline; grouped: their grid grouped by other
	// than section (cards_tab.go)
	cards, timeline, grouped bool
	// blocks: the script's format has buttons of its own (format_buttons.go)
	blocks bool
	// topEdited: the top row is not the standard one (toprow.go)
	topEdited bool
	// fixup: an imported script not saved yet, its Fix-Up tab there;
	// fixupPDF: read from a PDF (OCR again); titlePage: the cursor in
	// the title page (contextual.go)
	fixup, fixupPDF, titlePage bool
	fixupRules                 bool // the script keeps fix-up rules
	// characters: the Characters pane in sight; character: one chosen
	// in it (characters_tab.go)
	characters, character bool
	// shared: the script shared (the Session tab); others: someone else
	// is here; following: someone followed (session_tab.go)
	shared, others, following bool
	// compare: Compare is the middle tab in front; compareChanged: with
	// changes to go to (compare_tab.go)
	compare, compareChanged bool
	compareVersion          bool // Compare compares a version Step Through in the Script can step through
	// merging: Compare is merging (File > Merge Changes…); mergeTaken:
	// with a change taken
	merging, mergeTaken bool
	// tableRead: the Table Read is the middle tab in front (its tab);
	// tableReadOpen: it is open, there or in its window (tableread_tab.go)
	tableRead, tableReadOpen bool
	// editorKeys: the editor's keys (standard, vim, helix) for the help
	// pages made for the window (helpPage); "" elsewhere
	editorKeys string
	// rev: the Revision tab's (revision_tab.go)
	rev revEnv
	// zoomed: a part of the script is open alone (zoom.go)
	zoomed bool
}

// cmdEnv is the window's.
func (w *MainWindow) cmdEnv() cmdEnv {
	e := cmdEnv{markdown: w.markdown, browser: inBrowser, kiosk: kioskMode, pandoc: hasPandoc()}
	if w.textEditor != nil && !w.markdown {
		text := w.textEditor.Text()
		e.source = w.sourceRef().Origin != sourceNone
		e.locked = sceneLockOf(text).locked
		e.pages = pageLockOf(text) != nil
		e.issued = w.scriptIssued()
		e.blocks = w.formatHasBlocks()
	}
	e.rigid = w.rigid()
	e.away = !w.scriptInMain()
	e.midDoc = w.midDoc() != nil
	e.midTabs = len(w.mid.tabs) > 0
	e.midSide = e.away && middleView(w.mid.shown) == nil
	e.strips = w.stripsShown()
	w.stripsEnv(&e)
	e.renamed = w.canUndoRename()
	e.brought = !w.carried.empty()
	if w.settings != nil {
		e.fontSize = w.settings.GetInt("font-size")
	}
	w.previewEnv(&e)
	w.cardsEnv(&e)
	e.zoomed = w.zoom.on && !w.markdown
	e.ribbon = w.ribbonOn()
	e.smart = e.ribbon && w.ribbonSmart()
	e.phone = w.narrow
	e.moreOpen = e.ribbon && w.ribbon != nil && w.ribbon.more != nil
	e.topEdited = w.topRowEdited()
	w.contextEnv(&e)
	w.charactersEnv(&e)
	w.sessionEnv(&e)
	w.compareEnv(&e)
	w.revisionEnv(&e)
	w.tableReadEnv(&e)
	w.stagesEnv(&e)
	return e
}

// The rules for when a command applies at all.
func screenplayOnly(e cmdEnv) bool { return !e.markdown }
func markdownOnly(e cmdEnv) bool   { return e.markdown }

// The rules for the commands that write in the main editor: a
// screenplay's elements in the script, Markdown's in a Markdown document
// (the file, or the source or notes in the middle).
func scriptEditing(e cmdEnv) bool   { return !e.markdown && !e.away }
func markdownEditing(e cmdEnv) bool { return e.markdown || e.midDoc }
func desktopOnly(e cmdEnv) bool     { return !e.browser }
func withPandoc(e cmdEnv) bool      { return e.pandoc && !e.browser }

// The rules for when a command can be given now.
func withSource(e cmdEnv) bool      { return e.source }
func zoomedNow(e cmdEnv) bool       { return e.zoomed }
func numbersLocked(e cmdEnv) bool   { return e.locked }
func pagesLocked(e cmdEnv) bool     { return e.pages }
func renameToUndo(e cmdEnv) bool    { return e.renamed }
func broughtSettings(e cmdEnv) bool { return e.brought }
func hasIssue(e cmdEnv) bool        { return e.issued }

// command is one thing the user can do.
type command struct {
	id    string
	label string // in menus (and the palette)
	// mdLabel is the label in a Markdown document, if another
	mdLabel string
	// byEditor: mdLabel and mdTip follow what the main editor holds (the
	// source in the middle is Markdown), not the file's kind
	byEditor bool
	// ribbonLabel is its ribbon button's short label, if another: its
	// group says the rest ("Next" in Adaptation > Links); the full label
	// stays its tooltip and screen-reader name, menus and the palette
	// keep the full one
	ribbonLabel string
	// ribbonLabelFor, if set, is its ribbon label as the window has it
	// now ("New in: English": a setting's value)
	ribbonLabelFor func(w *MainWindow) string
	// tip is the header bar's tooltip, without the shortcut (label if
	// ""); mdTip a Markdown document's; tipFor, if set, is the whole tip
	tip, mdTip string
	tipFor     func(cmdEnv) string
	// text is a text button's text (the editing row's), accessible
	// names saying more (tip)
	text string
	icon func() fyne.Resource
	// keys are its shortcuts: the first on its menu item, the rest
	// (keyPreview's) seen before the focused widget; shownKeys are keys
	// the tip shows that something else handles (Undo's Ctrl+Z)
	keys      []fyne.Shortcut
	shownKeys string
	// macKeys, if set, are its keys on a Mac instead (Option+←/→ move by
	// word there: too ingrained to take); pcKeys keep the others' there,
	// for the help pages, which are one for all
	macKeys, pcKeys []fyne.Shortcut
	// webKeys, if set, are its keys in the browser instead: the browser
	// keeps some for itself (browserKeptKeys, keyboard.go: Ctrl+N, Ctrl+T,
	// Ctrl+PgUp …), which never reach the page; an empty, non-nil list is
	// no key there
	webKeys []fyne.Shortcut
	// editing commands act on the script being written in: from a menu
	// (or its shortcut) only while the editor has the focus, from a
	// button with the focus given back to the editor
	editing bool
	run     func(w *MainWindow)
	// sess, if set, is what it does in any session: the window's (run is
	// made from it) or a terminal's (accolade --tui)
	sess func(s session)
	// tui is how it is given in a terminal (tui_marks.go): it runs there,
	// or it is the window's, with the way to it
	tui tuiMark
	// onCards, if set, is what it does while the cards are in front
	// (cards_tab.go): on the current card; key: given by its key (or a
	// menu, the palette), not a ribbon button (the timeline's Alt+Left
	// moves the scene where Promote would)
	onCards func(w *MainWindow, key bool)
	// pick, if set, opens a picker next to anchor (nil from a menu)
	pick func(w *MainWindow, anchor fyne.CanvasObject)
	// tap, if set, is what its button does instead of run
	tap func(w *MainWindow)
	// when it applies: hidden from menus, its button disabled (nil: always)
	when func(cmdEnv) bool
	// enabled: whether it can be given now (nil: always). The commands
	// say why not themselves (a status line), so the menu bar does not
	// grey them; the palette and the ribbon look at it.
	enabled func(cmdEnv) bool
	checked func(w *MainWindow) bool
	// direct, with a submenu: while true, its button runs it instead of
	// showing the menu (Take on a difference: Take Theirs at once)
	direct func(w *MainWindow) bool
	// nameFor, if set, is its ribbon button's tooltip and screen-reader
	// name as the window has it now (Page Setup…'s summary)
	nameFor func(w *MainWindow) string
	// dot, if set, says when its ribbon button shows a dot (Refresh: the
	// pages are stale)
	dot func(w *MainWindow) bool
	// iconFor, if set, is its ribbon button's icon as the window has it now
	// (the ribbon's lock: open in Smart, shut in Fixed)
	iconFor func(w *MainWindow) fyne.Resource
	// submenu, if set, is made when the menu is (Open Recent)
	submenu func(w *MainWindow) *fyne.Menu
	// choices, if set, are the options its argument takes (value and
	// label): what the ':' line completes after its name and the Ex
	// Commands page lists, in the window and the terminal alike, from
	// the same list its submenu or picker offers
	choices func(w *docFile) []pageOpt
	// ex is its name on vim's command line where the label's would not
	// do (:slurp; the ex completion takes it before the label's)
	ex string
	// keywords are other words the palette finds it by, beside its label:
	// what a writer may call it ("beat sheet" for Insert Beats / Structure)
	keywords []string
}

// bareRuns reports whether c does something in the window by itself,
// beside its submenu's items: a run, a picker or a tap.
func (c *command) bareRuns() bool { return c.run != nil || c.pick != nil || c.tap != nil }

// applies reports whether c is there in env: its rule.
func (c *command) applies(e cmdEnv) bool {
	return c.when == nil || c.when(e)
}

// canRun reports whether c applies and can be given now.
func (c *command) canRun(e cmdEnv) bool {
	return c.applies(e) && (c.enabled == nil || c.enabled(e))
}

// labelIn is c's label in env.
func (c *command) labelIn(e cmdEnv) string {
	if c.mdIn(e) && c.mdLabel != "" {
		return T(c.mdLabel)
	}
	return T(c.label)
}

// mdIn reports whether c is labelled as for Markdown in env.
func (c *command) mdIn(e cmdEnv) bool {
	if c.byEditor {
		return markdownEditing(e)
	}
	return e.markdown
}

// ribbonLabelIn is c's label on a ribbon button in env: its short one,
// else its text button's, else its label (without the "…": the tooltip
// says it asks).
func (c *command) ribbonLabelIn(e cmdEnv) string {
	l := T(c.ribbonLabel)
	if l == "" {
		l = T(c.text)
	}
	if l == "" {
		l = c.labelIn(e)
	}
	return strings.TrimSuffix(l, "…")
}

// tipIn is c's tooltip in env, with its shortcut.
func (c *command) tipIn(e cmdEnv) string {
	if c.tipFor != nil {
		return c.tipFor(e)
	}
	tip := T(c.tip)
	if c.mdIn(e) && c.mdTip != "" {
		tip = T(c.mdTip)
	}
	if tip == "" {
		tip = c.labelIn(e)
	}
	return tip + c.keysTip()
}

// keysTip is c's shortcut for a tooltip (" (Ctrl+S)"), "" if none.
func (c *command) keysTip() string {
	if c.shownKeys != "" {
		return keys(c.shownKeys)
	}
	if len(c.keys) == 0 {
		return ""
	}
	if k := keyText(c.keys[0]); k != "" {
		return keys(k)
	}
	return ""
}

// keyText is a Ctrl (Cmd) shortcut as keys takes it: "Shift+P"; "" for
// one without Ctrl.
func keyText(s fyne.Shortcut) string {
	ks, ok := s.(fyne.KeyboardShortcut)
	if !ok || ks.Mod()&fyne.KeyModifierShortcutDefault == 0 {
		return ""
	}
	var b strings.Builder
	if ks.Mod()&fyne.KeyModifierShift != 0 {
		b.WriteString("Shift+")
	}
	if ks.Mod()&fyne.KeyModifierAlt != 0 {
		b.WriteString("Alt+")
	}
	b.WriteString(string(ks.Key()))
	return b.String()
}

// do is c as a menu item or shortcut does it.
func (w *MainWindow) do(c *command) func() {
	if c.onCards != nil {
		return func() {
			if w.cardsShown() {
				w.noteUse(c)
				c.onCards(w, true)
				return
			}
			w.doOutsideCards(c)()
		}
	}
	return w.doOutsideCards(c)
}

// doOutsideCards is do without the cards' way.
func (w *MainWindow) doOutsideCards(c *command) func() {
	if c.pick != nil {
		return func() { w.noteUse(c); c.pick(w, nil) }
	}
	if !c.editing {
		return func() { w.noteUse(c); c.run(w) }
	}
	return func() {
		e := w.mainEditor()
		if e == nil {
			w.setStatus(T("Nothing to write in here: the Script tab of the middle has the script"))
			return
		}
		if f := w.fyneWindow.Canvas().Focused(); f != nil && f != fyne.Focusable(e) {
			return // the focus in the notes or search
		}
		w.noteUse(c)
		c.run(w)
	}
}

// tapped is c as a button does it (anchor: the button).
func (w *MainWindow) tapped(c *command, anchor fyne.CanvasObject) func() {
	if c.onCards != nil {
		other := w.tappedOutsideCards(c, anchor)
		return func() {
			if w.cardsShown() {
				w.noteUse(c)
				c.onCards(w, false)
				return
			}
			other()
		}
	}
	return w.tappedOutsideCards(c, anchor)
}

// tappedOutsideCards is tapped without the cards' way.
func (w *MainWindow) tappedOutsideCards(c *command, anchor fyne.CanvasObject) func() {
	switch {
	case c.pick != nil:
		return func() { w.noteUse(c); c.pick(w, anchor) }
	case c.tap != nil:
		return func() { w.noteUse(c); c.tap(w) }
	case c.editing:
		return func() {
			if w.mainEditor() == nil {
				w.setStatus(T("Nothing to write in here: the Script tab of the middle has the script"))
				return
			}
			w.noteUse(c)
			c.run(w)
			w.focusMain()
		}
	}
	return func() { w.noteUse(c); c.run(w) }
}

// home is a command's place in a menu or row: its id, or a separator
// (a gap on a row); label is this place's own, if not the command's;
// items, if set, are made when the menu is (none if they apply not).
type home struct {
	id    string
	label string
	sep   bool
	items func(w *MainWindow) []*fyne.MenuItem
	// sub, if set, is a submenu of these homes, labelled label (View >
	// Structure); their keys are on its items
	sub   []home
	large bool // on the ribbon: a large button (a common action)
	// compact: on the ribbon an icon alone, beside the other compact ones
	// in one row (B I U: their tooltips and names say the rest)
	compact bool
	// keys: on the ribbon its key shows after its label (a heading's
	// Ctrl+1: given by its key all the time); not on a phone, which has
	// phoneOnly's instead (no keyboard: one picker, not a row of seven)
	keys, phoneOnly bool
	// short: its ribbon label here, if shorter than its ribbon label
	// elsewhere (the big Source's "Choose" beside it, "Choose Source" on
	// the File tab); its name and tooltip stay the full label
	short string
	// split: as a large button, always on two lines, split at its last
	// space (the Revision tab's readout: "Import" over "125/240", as
	// narrow with four-digit counts)
	split bool
	// flex: how readily this home demotes into its group's More when
	// the window is narrow (ribbon_flex.go's importance score)
	flex int
}

func at(id string) home { return home{id: id} }

// flexAt is at with a flex mark: negative keeps it in sight longer
// than its category would (ribbon_flex.go).
func flexAt(id string, flex int) home                { return home{id: id, flex: flex} }
func as(id, label string) home                       { return home{id: id, label: label} }
func sep() home                                      { return home{sep: true} }
func made(f func(*MainWindow) []*fyne.MenuItem) home { return home{items: f} }
func big(id string) home                             { return home{id: id, large: true} }
func tool(id string) home                            { return home{id: id, compact: true} }
func bigAs(id, label string) home                    { return home{id: id, label: label, large: true} }
func keyed(id string) home                           { return home{id: id, keys: true} }
func atShort(id, short string) home                  { return home{id: id, short: short} }

// menuDef is a menu of the menu bar.
type menuDef struct {
	title string
	when  func(cmdEnv) bool
	homes []home
}

// registry is the commands by id and their homes.
type registry struct {
	commands []*command // in the order defined
	byID     map[string]*command
	menuBar  []menuDef
	// the header bar's rows: the top row, and the editing row of a
	// screenplay and of a Markdown document
	topRow, screenplayRow, markdownRow []home
	context                            []home // the editor's right-click menu
	ribbon                             []ribbonTab
	ribbonEnd                          []home // the tab row's end: the palette, ☰
	previewKeys                        []previewKey
}

var (
	regOnce sync.Once
	reg     *registry
)

// commands is the registry, made the first time it is asked for.
func commands() *registry {
	regOnce.Do(func() { inEnglish(func() { reg = newRegistry() }) }) // its strings English: translated where shown (i18n.go)
	return reg
}

// cmd is the command with id; it panics for one not defined (a typo in a
// layout is found by the first test that builds the menu).
func cmd(id string) *command {
	c, ok := commands().byID[id]
	if !ok {
		panic("no command " + id)
	}
	return c
}

// res is a resource as a command's icon.
func res(r fyne.Resource) func() fyne.Resource { return func() fyne.Resource { return r } }

func altKey(k fyne.KeyName) fyne.Shortcut {
	return &desktop.CustomShortcut{KeyName: k, Modifier: fyne.KeyModifierAlt}
}

func plainKey(k fyne.KeyName, mod fyne.KeyModifier) fyne.Shortcut {
	return &desktop.CustomShortcut{KeyName: k, Modifier: mod}
}

// elementCommandID is the id of the command making a line element el.
func elementCommandID(el string) string { return "format.element." + el }

func newRegistry() *registry {
	r := &registry{byID: map[string]*command{}}
	add := func(cs ...*command) {
		for _, c := range cs {
			if _, dup := r.byID[c.id]; dup {
				panic("command defined twice: " + c.id)
			}
			if c.sess != nil && c.run == nil { // a session's command: the window is one
				sess := c.sess
				c.run = func(w *MainWindow) { sess(w) }
			}
			r.byID[c.id] = c
			r.commands = append(r.commands, c)
		}
	}

	// File
	add(
		&command{id: "file.new", label: "New", mdLabel: "New Screenplay", keys: []fyne.Shortcut{shortcut(fyne.KeyN, 0)}, icon: theme.DocumentCreateIcon,
			webKeys: []fyne.Shortcut{shortcut(fyne.KeyN, fyne.KeyModifierAlt)}, // Ctrl+N is the browser's new window
			run:     (*MainWindow).NewFile,
			tipFor: func(e cmdEnv) string {
				n, empty := "N", "Alt+N"
				if e.browser {
					n, empty = "Alt+N", "Shift+Alt+N"
				}
				tip := T("New%s; with Alt, empty%s", keys(n), keys(empty))
				if e.markdown { // a screenplay, not another Markdown document
					tip = T("New screenplay%s; with Alt, empty%s", keys(n), keys(empty))
				}
				if !e.browser {
					tip += T("; with Shift, a new window%s", keys("Shift+N"))
				}
				return tip
			},
			tap: func(w *MainWindow) { // with Alt empty, with Shift in a window of its own
				mods := heldModifiers()
				empty := mods&fyne.KeyModifierAlt != 0
				switch {
				case mods&fyne.KeyModifierShift != 0 && !inBrowser:
					w.app.newScriptWindow(empty)
				case empty:
					w.NewEmptyFile()
				default:
					w.NewFile()
				}
			}},
		&command{id: "file.newEmpty", label: "New Empty", mdLabel: "New Empty Screenplay", icon: theme.FileIcon, keys: []fyne.Shortcut{shortcut(fyne.KeyN, fyne.KeyModifierAlt)},
			webKeys: []fyne.Shortcut{shortcut(fyne.KeyN, fyne.KeyModifierShift|fyne.KeyModifierAlt)}, run: (*MainWindow).NewEmptyFile},
		&command{id: "file.newWindow", label: "New Window", icon: theme.ComputerIcon, keys: []fyne.Shortcut{shortcut(fyne.KeyN, fyne.KeyModifierShift)}, when: desktopOnly, // the browser has one window
			run: func(w *MainWindow) { w.app.newScriptWindow(false) }},
		&command{id: "file.newEmptyWindow", label: "New Empty Window", icon: theme.DesktopIcon, keys: []fyne.Shortcut{shortcut(fyne.KeyN, fyne.KeyModifierShift|fyne.KeyModifierAlt)}, when: desktopOnly,
			run: func(w *MainWindow) { w.app.newScriptWindow(true) }},
		&command{id: "file.newMarkdown", label: "New Markdown Document", icon: theme.FileTextIcon, run: (*MainWindow).NewMarkdownFile},
		&command{id: "file.newFromPrompt", label: "New from a Writing Prompt…", icon: theme.DocumentCreateIcon, run: (*MainWindow).newFromPrompt,
			tip:      "Start a screenplay from a writing prompt — your premise — with AI writing help (off until you turn it on)",
			keywords: []string{"writing prompt", "premise", "outline"}},
		&command{id: "app.llmSettings", label: "AI Writing Help…", icon: theme.SettingsIcon, run: (*MainWindow).showLLMSettings,
			choices: aiSettingsChoices,
			tip:     "Choose an AI provider for suggestions and starting from a writing prompt"},
		&command{id: "file.open", label: openLabel, tip: "Open", keys: []fyne.Shortcut{shortcut(fyne.KeyO, 0)}, icon: theme.FolderOpenIcon, run: (*MainWindow).OpenFile},
		// a bundle as a folder (Name.accolade/, a .textbundle): Open's
		// dialog picks files only
		&command{id: "file.openFolder", label: "Open Bundle Folder…", icon: theme.FolderOpenIcon, when: desktopOnly, run: (*MainWindow).OpenBundleFolder},
		&command{id: "file.recent", label: "Open Recent", icon: theme.HistoryIcon, submenu: func(w *MainWindow) *fyne.Menu { return w.recentMenu().ChildMenu }},
		// a script to try everything on (sample.go)
		&command{id: "file.openSample", label: "Open Sample", icon: theme.DocumentIcon, submenu: (*MainWindow).sampleMenu},
		&command{id: "file.import", label: "Import as Markdown…", icon: theme.UploadIcon, run: (*MainWindow).ImportDocument},
		// a PDF either way, named: Open chooses by what it reads (pdf_open.go)
		// Storyboarder's boards made frames, one way (storyboarder_import.go)
		&command{id: "file.importStoryboarder", label: "Import Storyboarder Boards…", icon: theme.UploadIcon, when: screenplayOnly,
			tip: "Storyboarder's boards (storyboards/ beside the script, or a .storyboarder) as frames: flattened PNGs and [[board:]] notes",
			run: (*MainWindow).importStoryboarder},
		&command{id: "file.importPDFScreenplay", label: "Import PDF as Screenplay…", icon: theme.UploadIcon, run: (*MainWindow).ImportPDFAsScreenplay},
		&command{id: "file.importPDFMarkdown", label: "Import PDF as Markdown…", icon: theme.UploadIcon, run: (*MainWindow).ImportPDFAsMarkdown},
		&command{id: "file.importPandoc", label: "Import with pandoc…", icon: theme.UploadIcon, when: withPandoc, run: (*MainWindow).ImportWithPandoc}, // more formats
		// a Markdown document is a source to start from
		&command{id: "file.startScreenplay", label: startScreenplayLabel, text: "Start a Screenplay", icon: theme.DocumentCreateIcon,
			when: markdownOnly, run: (*MainWindow).startScreenplayFromSource},
		&command{id: "file.save", label: saveLabel, tip: "Save", keys: []fyne.Shortcut{shortcut(fyne.KeyS, 0)}, icon: theme.DocumentSaveIcon,
			run: func(w *MainWindow) { w.reportErr(w.SaveFile)() }},
		&command{id: "file.saveAs", label: "Save As…", icon: theme.DocumentSaveIcon, keys: []fyne.Shortcut{shortcut(fyne.KeyS, fyne.KeyModifierShift)},
			run: func(w *MainWindow) { w.reportErr(w.SaveFileAs)() }},
		&command{id: "file.rename", label: "Rename…", icon: theme.DocumentCreateIcon, run: (*MainWindow).renameScript},
		&command{id: "file.undoRename", label: "Undo Rename", icon: theme.ContentUndoIcon, enabled: renameToUndo, run: (*MainWindow).undoRename},
		&command{id: "file.addSettings", label: "Add to My Settings…", icon: theme.SettingsIcon, when: broughtSettings,
			run: (*MainWindow).addToMySettings},
		// the Versions menu's (versions_commands.go; their ids from before)
		&command{id: "file.saveDraft", label: "Save Version…", icon: res(draftIcon), tip: "Keep the script as it is now, to come back to or compare with",
			keywords: []string{"draft", "save draft", "checkpoint", "snapshot"}, run: (*MainWindow).showSaveDraft},
		&command{id: "file.drafts", label: "Versions…", icon: theme.HistoryIcon, tip: "The versions: who, when, based on what; open, compare, continue from one",
			keywords: []string{"drafts", "history", "stages", "revisions"}, run: (*MainWindow).showVersions},
		// a copy edited outside, its changes taken (merge.go)
		&command{id: "file.mergeChanges", label: "Merge Changes…", tip: "Take changes from a copy edited elsewhere (Highland, Final Draft, a .fountain)",
			icon: res(compareIcon), keywords: []string{"revised pages"}, run: (*MainWindow).mergeChanges},
		&command{id: "file.share", label: "Edit Together…", icon: res(togetherIcon), run: (*MainWindow).shareDialog},
		&command{id: "file.join", label: "Join a Shared Script…", icon: theme.LoginIcon, run: (*MainWindow).joinDialog},
		&command{id: "file.titlePage", label: "Title Page…", icon: theme.DocumentIcon, keys: []fyne.Shortcut{shortcut(fyne.KeyT, fyne.KeyModifierShift)}, when: screenplayOnly,
			webKeys: []fyne.Shortcut{shortcut(fyne.KeyT, fyne.KeyModifierShift|fyne.KeyModifierAlt)}, // Ctrl+Shift+T is the browser's reopen tab
			run:     (*MainWindow).showTitlePageDialog},
		&command{id: "file.export", label: "Export…", tip: "Export to PDF, HTML, FDX…", mdTip: "Export to Word, ODT, HTML, PDF…",
			keys: []fyne.Shortcut{shortcut(fyne.KeyE, 0)}, icon: theme.DownloadIcon, run: (*MainWindow).showExportDialog},
		// the Export dialog with PDF chosen: where a writer looks for it
		&command{id: "file.exportPDF", label: "Export as PDF…", tip: "Export the script as a PDF", mdTip: "Export the document as a PDF",
			icon: theme.DownloadIcon, run: func(w *MainWindow) { w.reportErr(func() error { return w.exExport("pdf") })() }},
		// a copy without Accolade's data, for other apps (clean_fountain.go)
		// the frames as an OpenTimelineIO timeline (otio.go)
		&command{id: "file.exportBoards", label: "Export Storyboard Timeline (OTIO)…", text: "Export Storyboard (OTIO)",
			tip:  "The storyboard frames, timed, with a marker per scene, as an OpenTimelineIO .otio: for Resolve, Premiere and Final Cut through OTIO",
			icon: theme.MediaVideoIcon, when: screenplayOnly, run: (*MainWindow).exportBoardTimeline},
		&command{id: "file.exportClean", label: "Export Clean Fountain…", tip: "A .fountain without Accolade's data, for other apps",
			icon: theme.DocumentIcon, when: screenplayOnly, run: (*MainWindow).showCleanFountain},
		// the structure alone, for an outliner or to read (outline_io.go, treatment.go)
		&command{id: "file.exportOutline", label: "Export Outline (OPML) — for Workflowy, OmniOutliner…", text: "Export Outline (OPML)", ex: "export-outline",
			tip:  "The sections, scenes' headings, synopses and notes as an outline (OPML) for an outliner: Workflowy, OmniOutliner, Dynalist…",
			icon: theme.ListIcon, when: screenplayOnly, run: func(w *MainWindow) { w.reportErr(func() error { return w.exExport("opml") })() }},
		&command{id: "file.exportTreatment", label: "Export Treatment (PDF, Word)…", ex: "export-treatment",
			tip:  "The sections, scenes' headings, synopses and notes as a document to read: PDF or Word",
			icon: theme.DocumentIcon, when: screenplayOnly, run: func(w *MainWindow) { w.reportErr(func() error { return w.exExport("treatment-pdf") })() }},
		pageSetupCommand(), // how it prints (pagesetup.go)
		&command{id: "file.print", label: "Print…", icon: theme.DocumentPrintIcon, keys: []fyne.Shortcut{shortcut(fyne.KeyP, 0)}, run: (*MainWindow).print},
		// a phone as the way in and out (phone_transfer.go): large on kiosk
		// mode's ribbon, else behind Open's and Output's ⋯, and in the tray (tray.go)
		&command{id: "file.receivePhone", label: "Receive from Phone…", ribbonLabel: "Receive", tip: "Receive a script from a phone with Quick Share", icon: theme.DownloadIcon, when: desktopOnly,
			keywords: []string{"quick share", "nearby share", "android"}, run: (*MainWindow).ReceiveFromPhone},
		&command{id: "file.sendPhone", label: "Send to Phone…", ribbonLabel: "Send", tip: "Send the script to a phone with Quick Share", icon: theme.UploadIcon, when: desktopOnly,
			keywords: []string{"quick share", "nearby share", "android"}, run: (*MainWindow).SendToPhone},
		// closing: this window (as its own close button, and :q), or the
		// whole app (Fyne's own Quit item, Ctrl+Q, ends the File menu;
		// Quit the command is the ribbon's and the palette's). The
		// browser has one window and no quitting: desktop only.
		&command{id: "file.close", label: "Close", tip: "Close this window", icon: theme.CancelIcon, when: desktopOnly,
			keys: []fyne.Shortcut{shortcut(fyne.KeyW, 0)}, keywords: []string{"close window", "exit"},
			run: func(w *MainWindow) { w.quitDoc(false) }},
		&command{id: "app.quit", label: "Quit", tip: "Quit Accolade", icon: theme.LogoutIcon, when: desktopOnly,
			keywords: []string{"exit", "close app"},
			run:      func(w *MainWindow) { fyne.CurrentApp().Quit() }},
		// found by its settings' words too: the interface's language, which
		// someone in a language they cannot read looks for in English
		&command{id: "app.preferences", label: "Preferences…", tip: "Preferences", keys: []fyne.Shortcut{shortcut(fyne.KeyComma, 0)}, icon: theme.SettingsIcon,
			keywords: []string{"settings", "options", "interface language", "language", "interface"},
			run:      func(w *MainWindow) { w.app.showPreferences() }},
	)

	// Edit: Ctrl+Z / Ctrl+Y reach the focused text field directly; the
	// menu adds the Ctrl+Shift+Z redo that Fyne does not map itself
	// Cut, Copy, Paste and Select All act on the text field with the focus
	// (the editor, a search field), the editor if none: their keys (shown,
	// not on the menu items) stay the field's own, so a search field's
	// Ctrl+C copies its text. In the browser the clipboard is the page's
	// (navigator.clipboard, glfw-js): Paste from a menu or button asks the
	// browser to read it, which it may ask the user about or refuse (then
	// nothing is pasted); Ctrl+V is the sure way there.
	clip := func(s func(c fyne.Clipboard) fyne.Shortcut) func(w *MainWindow) {
		return func(w *MainWindow) { w.editShortcut(s(w.clipboard())) }
	}
	add(
		&command{id: "edit.undo", label: "Undo", shownKeys: "Z", icon: theme.ContentUndoIcon, sess: session.undo},
		&command{id: "edit.redo", label: "Redo", keys: []fyne.Shortcut{shortcut(fyne.KeyZ, fyne.KeyModifierShift)}, icon: theme.ContentRedoIcon, sess: session.redo},
		&command{id: "edit.find", label: "Find…", keys: []fyne.Shortcut{shortcut(fyne.KeyF, 0)}, icon: theme.SearchIcon, run: (*MainWindow).showFind},
		&command{id: "edit.replace", label: "Replace…", keys: []fyne.Shortcut{shortcut(fyne.KeyH, 0)},
			macKeys: []fyne.Shortcut{plainKey(fyne.KeyF, fyne.KeyModifierSuper|fyne.KeyModifierAlt)}, // Cmd+H hides the app on a Mac; Cmd+Option+F is its Replace
			icon:    theme.SearchReplaceIcon, run: (*MainWindow).showFindReplace},
		// the header bar's search: the bar with its replace row
		&command{id: "edit.findReplace", label: "Find and replace", shownKeys: "F", icon: theme.SearchIcon, run: (*MainWindow).showFindReplace},
		&command{id: "edit.findNext", label: "Find Next", keys: []fyne.Shortcut{shortcut(fyne.KeyG, 0)}, icon: theme.NavigateNextIcon, run: (*MainWindow).findNext},
		&command{id: "edit.findPrevious", label: "Find Previous", keys: []fyne.Shortcut{shortcut(fyne.KeyG, fyne.KeyModifierShift)}, icon: theme.NavigateBackIcon, run: (*MainWindow).findPrevious},
		// the pattern fixer: an imported script's lines set right at once (fixup.go)
		&command{id: "edit.spellList", label: "Spelling…", ex: "spell", icon: theme.CheckButtonCheckedIcon,
			tip: "Unknown words, with suggestions; right-click one in the text for the same",
			run: (*MainWindow).showSpellList},
		&command{id: "edit.spellToggle", label: "Underline Unknown Words", ex: "spell-toggle", icon: theme.CheckButtonIcon,
			tip: "Spell-check underlines on or off (character names exempt)",
			run: (*MainWindow).toggleSpell},
		&command{id: "edit.spellSettings", label: "Spelling Settings…", ex: "spell-settings", icon: theme.SettingsIcon,
			choices: spellSettingsChoices,
			tip:     "Dictionary language, downloading a dictionary, LanguageTool",
			run:     (*MainWindow).showSpellSettings},
		&command{id: "edit.languageTool", label: "Check with LanguageTool", ex: "languagetool", icon: theme.CheckButtonCheckedIcon,
			tip: "Advanced grammar and style check of the selection or document (off until turned on in Spelling Settings; text is sent to the address set there)",
			run: (*MainWindow).checkLanguageTool},
		&command{id: "edit.fixLines", label: "Fix Lines Like This…", ribbonLabel: "Fix Lines",
			tip:  "Every line like the cursor's made a heading, a cue, a transition…, or dropped: previewed, one undo step",
			icon: theme.SearchReplaceIcon, when: scriptEditing, run: (*MainWindow).showPatternFixer},
		// a PDF import's readings in doubt, taken or kept (doubts_pane.go)
		&command{id: "edit.importNotes", label: "Review Import Notes", ribbonLabel: "Import Notes",
			tip:  "The readings in doubt that a PDF import or a check of the script noted, by group: each taken or kept, a group through a preview",
			icon: theme.QuestionIcon, when: screenplayOnly, run: (*MainWindow).showImportNotes},
		&command{id: "edit.cut", label: "Cut", shownKeys: "X", icon: theme.ContentCutIcon, run: clip(func(c fyne.Clipboard) fyne.Shortcut { return &fyne.ShortcutCut{Clipboard: c} })},
		&command{id: "edit.copy", label: "Copy", shownKeys: "C", icon: theme.ContentCopyIcon, run: clip(func(c fyne.Clipboard) fyne.Shortcut { return &fyne.ShortcutCopy{Clipboard: c} })},
		&command{id: "edit.paste", label: "Paste", shownKeys: "V", icon: theme.ContentPasteIcon, run: clip(func(c fyne.Clipboard) fyne.Shortcut { return &fyne.ShortcutPaste{Clipboard: commandClip{c}} })},
		// an outline from an outliner as the script's structure (outline_io.go)
		&command{id: "edit.pasteStructure", label: "Paste as Structure", ex: "paste-structure", tip: "An outline copied from Workflowy, OmniOutliner… (indented lines or OPML) put in as sections and synopses",
			icon: theme.ContentPasteIcon, when: screenplayOnly, run: (*MainWindow).pasteStructure},
		&command{id: "edit.selectAll", label: "Select All", shownKeys: "A", icon: func() fyne.Resource { return selectAllIcon },
			run: func(w *MainWindow) { w.editShortcut(&fyne.ShortcutSelectAll{}) }},
	)

	add(caseCommands()...) // UPPERCASE, lowercase, Sentence case … (case.go)

	// Format: the line's element (Ctrl+1 to Ctrl+8), its direction and
	// language, emphasis; Edit's moving lines
	for i, el := range toolbarElements {
		add(&command{id: elementCommandID(el), label: el, text: elementMarks[el], keys: []fyne.Shortcut{shortcut(fyne.KeyName(rune('1'+i)), 0)},
			editing: true, when: scriptEditing,
			sess: func(s session) { markLineElement(s, el) }})
	}
	emphasis := func(marker string) func(s session) {
		return func(s session) { toggleEmphasis(s.writeEditor(), marker) }
	}
	add(
		&command{id: "format.rtl", label: "Right to Left Line", icon: func() fyne.Resource { return rtlIcon }, editing: true, sess: func(s session) { toggleDirection(s.writeEditor()) }},
		&command{id: "format.language", label: "Script Language…", icon: func() fyne.Resource { return languageIcon }, when: screenplayOnly, choices: languageChoices, run: (*MainWindow).pickLanguage},
		&command{id: "format.documentLanguage", label: "Document Language…", icon: func() fyne.Resource { return languageIcon }, choices: documentLanguageChoices, run: (*MainWindow).pickDocumentLanguage},
		&command{id: "format.color", label: "Scene or Section Color…", text: "Color", tip: "Color of the scene or section", icon: theme.ColorPaletteIcon,
			keys: []fyne.Shortcut{shortcut(fyne.KeyL, fyne.KeyModifierShift)}, when: screenplayOnly, pick: (*MainWindow).pickColorHere},
		&command{id: "format.bold", label: "Bold", keys: []fyne.Shortcut{shortcut(fyne.KeyB, 0)}, icon: func() fyne.Resource { return boldIcon }, editing: true, sess: emphasis("**")},
		&command{id: "format.italic", label: "Italic", keys: []fyne.Shortcut{shortcut(fyne.KeyI, 0)}, icon: func() fyne.Resource { return italicIcon }, editing: true, sess: emphasis("*")},
		// Markdown's _ is italic, not underline
		&command{id: "format.underline", label: "Underline", keys: []fyne.Shortcut{shortcut(fyne.KeyU, 0)}, icon: func() fyne.Resource { return underlineIcon }, editing: true,
			when: scriptEditing, sess: emphasis("_")},
		// the editing row's pickers and its switch
		&command{id: "write.storyboardFrame", label: "Storyboard Frame…", text: "Frame", ribbonLabel: "Frame",
			tip: "A storyboard frame under this line: a picture, kept with the script ([[board: …]])", icon: func() fyne.Resource { return imageIcon },
			when: scriptEditing, run: (*MainWindow).askFrame},
		// frames drawn in Inkscape, Krita, Glaxnimate, Synfig (frames.go)
		&command{id: "write.newFrame", label: "New Storyboard Frame", text: "New Frame",
			tip:  "A blank frame (SVG, the script's shape) under this line, opened in Inkscape (desktop)",
			icon: func() fyne.Resource { return imageIcon }, when: scriptEditing, run: (*MainWindow).newFrame},
		&command{id: "write.editFrame", label: "Edit Frame in…", text: "Edit Frame",
			tip:  "The frame on this line in its program: Inkscape (SVG), Krita (PNG, .kra), Glaxnimate (Lottie), Synfig (.sif); a save shows here (desktop)",
			icon: theme.DocumentCreateIcon, when: scriptEditing, run: (*MainWindow).editFrame},
		// Highland's directives (highland_directives.go)
		&command{id: "write.include", label: "Include File…", ex: "include",
			tip:  "Another file printed where this line is: Highland's {{INCLUDE: file}}, relative to the script's folder",
			icon: theme.FileTextIcon, when: scriptEditing, run: (*MainWindow).askInclude},
		// the markers' keys are Highland's: ⌃M and ⌃⌥M on a Mac, Ctrl+M and
		// Ctrl+Alt+M elsewhere (docs/KEYBOARD.md)
		&command{id: "write.marker", label: "Marker…", ex: "marker",
			keys: []fyne.Shortcut{shortcut(fyne.KeyM, 0)}, macKeys: []fyne.Shortcut{plainKey(fyne.KeyM, fyne.KeyModifierControl)},
			tip: "A place to come back to, not printed: Highland's {{%m: label}}", icon: theme.MailForwardIcon,
			when: scriptEditing, run: (*MainWindow).askMarker},
		&command{id: "write.nextMarker", label: "Next Marker", ex: "next-marker", tip: "To the next {{%m: …}} marker",
			keys: []fyne.Shortcut{shortcut(fyne.KeyM, fyne.KeyModifierAlt)}, macKeys: []fyne.Shortcut{plainKey(fyne.KeyM, fyne.KeyModifierControl|fyne.KeyModifierAlt)},
			when: screenplayOnly, sess: func(s session) { gotoMarker(s, false) }, run: func(w *MainWindow) { gotoMarker(w, false); w.focusMain() }},
		&command{id: "write.previousMarker", label: "Previous Marker", ex: "previous-marker", tip: "To the {{%m: …}} marker before",
			keys: []fyne.Shortcut{shortcut(fyne.KeyM, fyne.KeyModifierShift|fyne.KeyModifierAlt)}, macKeys: []fyne.Shortcut{plainKey(fyne.KeyM, fyne.KeyModifierControl|fyne.KeyModifierShift|fyne.KeyModifierAlt)},
			when: screenplayOnly, sess: func(s session) { gotoMarker(s, true) }, run: func(w *MainWindow) { gotoMarker(w, true); w.focusMain() }},
		// a scene heading with fill-in fields, in the language's form (new_scene.go)
		&command{id: "write.newScene", label: "New Scene…", text: "New Scene", ribbonLabel: "New Scene",
			tip: "A new scene after this one: its heading filled in field by field, in the script language's form", icon: theme.ContentAddIcon,
			when: screenplayOnly, run: func(w *MainWindow) {
				if w.cards != nil && w.cardsShown() && !w.scriptInMain() { // the cards' own: after the current card (cards_tab.go)
					w.newSceneAfterCurrent()
					return
				}
				w.showNewScene()
			}},
		// the scene numbers in the headings, kept in step (scene_numbers.go)
		&command{id: "format.numberScenes", label: "Number Scenes in Headings", icon: res(renumberIcon), when: screenplayOnly,
			tip:     "The scene numbers in the headings, kept in step with the scenes' order: in the heading's words where its form has a number (场景12, 12.), else as #12#",
			checked: func(w *MainWindow) bool { return w.textEditor != nil && w.numbersInHeadings(w.textEditor.Text()) },
			run:     (*MainWindow).toggleNumbersInHeadings},
		&command{id: "write.place", label: "Inside or Outside…", text: "INT./EXT.", tip: "INT./EXT.", icon: theme.HomeIcon, when: scriptEditing, choices: placeChoices, pick: (*MainWindow).pickPlace},
		&command{id: "write.character", label: "Character Name…", text: "Character", tip: "Character", icon: theme.AccountIcon, when: scriptEditing, pick: (*MainWindow).pickCharacter},
		&command{id: "write.elementKind", label: "Elements as a list or as buttons", icon: theme.ViewRestoreIcon, when: scriptEditing,
			run: func(w *MainWindow) {
				w.settings.SetBoolean("element-buttons", !w.settings.GetBoolean("element-buttons"))
				_ = w.settings.Save()
				if w.headerBar != nil {
					w.headerBar.showElementKind()
				}
			}},
	)

	// Markdown's Format menu (markdown_format.go): plain Markdown on the
	// lines or the selection, Ctrl+1 to Ctrl+6 the headings (a
	// screenplay's elements have those keys), Ctrl+0 normal text
	md := func(id, label string, ic fyne.Resource, run func(b *buffer.Buffer)) *command {
		return &command{id: id, label: label, icon: func() fyne.Resource { return ic }, editing: true, when: markdownEditing,
			sess: func(s session) { s.writeEditor().Edit(run) }}
	}
	for level := 0; level <= 6; level++ {
		label, text := T("Normal Text"), T("Normal")
		if level > 0 {
			label, text = T("Heading %s", string(rune('0'+level))), "H"+string(rune('0'+level))
		}
		c := md("md.heading"+string(rune('0'+level)), label, headingIcon, func(b *buffer.Buffer) { setMarkdownHeading(b, level) })
		c.text = text
		c.keys = []fyne.Shortcut{shortcut(fyne.KeyName(rune('0'+level)), 0)}
		add(c)
	}
	strike := md("md.strike", T("Strikethrough"), strikeIcon, nil)
	strike.sess = emphasis("~~")
	code := md("md.code", T("Inline Code"), codeIcon, nil)
	code.sess = emphasis("`")
	link := md("md.link", T("Link…"), linkIcon, nil)
	link.run, link.keys, link.sess = func(w *MainWindow) { w.askLink(false) }, []fyne.Shortcut{shortcut(fyne.KeyL, 0)}, nil
	image := md("md.image", T("Image…"), imageIcon, nil)
	image.run, image.sess = func(w *MainWindow) { w.askLink(true) }, nil
	table := md("md.table", T("Table…"), tableIcon, nil)
	table.run, table.sess = (*MainWindow).askTable, nil
	// a note's mark and its text (markdown_notes.go)
	noteJump := &command{id: "md.noteJump", label: "Go to Note or Reference", text: "Go to Note", ribbonLabel: "To Note", tip: "From a [^1] to its note, from a note back to its mark",
		icon: theme.NavigateNextIcon, when: markdownEditing, sess: func(s session) {
			var said string
			s.writeEditor().Navigate(func(b *buffer.Buffer) { said = jumpNote(b) })
			s.setStatus(said)
		}}
	renumberNotes := md("md.renumberNotes", T("Renumber Notes"), nil, nil)
	renumberNotes.icon, renumberNotes.ribbonLabel = res(renumberIcon), "Renumber"
	renumberNotes.tip = "Number the notes 1, 2, 3… in the order the text refers to them"
	renumberNotes.sess = func(s session) {
		var said string
		s.writeEditor().Edit(func(b *buffer.Buffer) { said = renumberNotesIn(b) })
		s.setStatus(said)
	}
	add(
		// a picker of the headings, for the Markdown row and the ribbon
		&command{id: "md.headings", label: "Heading…", text: "Heading", tip: "Heading level, or normal text", icon: func() fyne.Resource { return headingIcon },
			when: markdownEditing, pick: func(w *MainWindow, anchor fyne.CanvasObject) { w.pickHeading(anchor) }},
		strike, code,
		md("md.codeBlock", T("Code Block"), codeBlockIcon, toggleCodeBlock),
		link, image,
		md("md.bullets", T("Bulleted List"), bulletsIcon, func(b *buffer.Buffer) { toggleMarkdownBlock(b, mdBullets) }),
		md("md.numbers", T("Numbered List"), numbersIcon, func(b *buffer.Buffer) { toggleMarkdownBlock(b, mdNumbers) }),
		md("md.tasks", T("Task List"), tasksIcon, func(b *buffer.Buffer) { toggleMarkdownBlock(b, mdTasks) }),
		md("md.quote", T("Quote"), quoteIcon, func(b *buffer.Buffer) { toggleMarkdownBlock(b, mdQuote) }),
		md("md.rule", T("Horizontal Rule"), ruleIcon, insertRule),
		table,
		md("md.footnote", T("Footnote"), footnoteIcon, insertFootnote),
		noteJump, renumberNotes,
	)

	// Adaptation: the source a screenplay adapts (docs/ADAPTATION.md)
	add(
		&command{id: "source.choose", label: "Choose Source…", icon: theme.FolderOpenIcon, when: screenplayOnly, run: (*MainWindow).chooseSource},
		&command{id: "source.saveAs", label: "Save Source As…", icon: theme.DocumentSaveIcon, when: screenplayOnly, enabled: withSource, run: (*MainWindow).saveSourceAs},
		&command{id: "source.keepInside", label: "Keep Source in the Script", icon: res(keepInsideIcon), when: screenplayOnly, enabled: withSource, run: (*MainWindow).toggleSourceInside,
			checked: func(w *MainWindow) bool { return w.textEditor != nil && w.sourceRef().Origin == sourceInside }},
		// any stretch of the source, to the cursor's part at any level (source_view.go)
		&command{id: "source.link", label: "Link Selection Here", keys: []fyne.Shortcut{shortcut(fyne.KeyK, fyne.KeyModifierAlt)}, icon: func() fyne.Resource { return linkIcon }, when: screenplayOnly, enabled: withSource,
			keywords: []string{"adapt", "link source", "source passage", "link to source"},
			tip:      "The words selected in the source, linked to the cursor's part of the script: a section, a beat or a scene", run: (*MainWindow).linkToSource},
		&command{id: "source.newScene", label: "New Scene from Selection", keys: []fyne.Shortcut{shortcut(fyne.KeyA, fyne.KeyModifierAlt)}, icon: res(adaptIcon), when: screenplayOnly, enabled: withSource,
			keywords: []string{"adapt", "scene from source"},
			tip:      "A scene for the words selected in the source, after the cursor's scene, with the heading the source suggests", run: (*MainWindow).newSceneFromSource},
		&command{id: "source.show", label: "Show in the Source", keys: []fyne.Shortcut{shortcut(fyne.KeyS, fyne.KeyModifierAlt)}, icon: theme.NavigateBackIcon, when: screenplayOnly, enabled: withSource,
			keywords: []string{"where in the source", "source span"},
			tip:      "The stretch of the source the cursor's part adapts, selected in the source pane", run: (*MainWindow).showInSource},
		// the deepest part using the source's words, open alone (zoom.go)
		&command{id: "source.openAlone", label: "Open Alone from the Source", tip: "The deepest part of the script that uses the words at the source's cursor, open alone",
			keys: []fyne.Shortcut{shortcut(fyne.KeyO, fyne.KeyModifierAlt|fyne.KeyModifierShift)}, icon: res(openAloneIcon), when: screenplayOnly, enabled: withSource,
			ex: "open-alone-from-source", keywords: []string{"zoom", "focus", "source"}, run: (*MainWindow).openAloneFromSource},
		&command{id: "source.goScene", label: "Go to the Script from the Source", keys: []fyne.Shortcut{shortcut(fyne.KeyO, fyne.KeyModifierAlt)}, icon: theme.NavigateNextIcon, when: screenplayOnly, enabled: withSource,
			keywords: []string{"go to script", "used in", "passage's scene"},
			tip:      "The part of the script that adapts the words at the source's cursor, the deepest first; again, the next", run: (*MainWindow).goToScriptFromSource},
		// a screenplay as the source (a conversion to fix up): the scenes that differ (screenplay_source.go)
		&command{id: "source.next", label: "Next Difference from the Source", keys: []fyne.Shortcut{shortcut(fyne.KeyJ, fyne.KeyModifierAlt)}, icon: theme.NavigateNextIcon, when: screenplayOnly, enabled: withSource,
			run: func(w *MainWindow) { w.stepDifference(1) }},
		&command{id: "source.previous", label: "Previous Difference from the Source", keys: []fyne.Shortcut{shortcut(fyne.KeyJ, fyne.KeyModifierShift|fyne.KeyModifierAlt)}, icon: theme.NavigateBackIcon, when: screenplayOnly, enabled: withSource,
			run: func(w *MainWindow) { w.stepDifference(-1) }},
		&command{id: "source.linkUp", label: "Link Up the Script…", icon: func() fyne.Resource { return suggestIcon }, when: screenplayOnly, enabled: withSource,
			tip: "The scenes' links as the source's words and their order suggest them, and the parts skipped, in one list to check: nothing is written until Link Up", run: (*MainWindow).linkUpScript},
		&command{id: "source.linkGuess", label: "Link Guess for This Scene…", keys: []fyne.Shortcut{shortcut(fyne.KeyG, fyne.KeyModifierAlt)}, icon: func() fyne.Resource { return linkIcon }, when: screenplayOnly, enabled: withSource,
			tip: "The cursor's scene's guessed link (its ↗ link? tag): Accept, Adjust or Not This", run: (*MainWindow).linkGuessHere},
		&command{id: "source.update", label: "Update Source Links", icon: theme.ViewRefreshIcon, when: screenplayOnly, enabled: withSource, run: (*MainWindow).updateSourceLinks},
		&command{id: "source.sections", label: "Source Headings as Sections", icon: res(tocIcon), when: screenplayOnly, enabled: withSource,
			keywords: []string{"chapters", "chapters as sections", "top down"}, run: (*MainWindow).sectionsFromSourceHere},
		// the common case of a pane's Open in the Middle (middle.go)
		&command{id: "source.middle", label: "Source in the Middle", ribbonLabel: "In the Middle", tip: "The source as a middle tab beside the script, in front; in front already, the script's tab",
			icon: res(swapIcon), when: screenplayOnly, enabled: withSource, run: (*MainWindow).sourceInMiddle,
			checked: func(w *MainWindow) bool { return w.mid.shown == "source" }},
		&command{id: "source.learned", label: "What Accolade Learned…", icon: res(learnedIcon), when: screenplayOnly, enabled: withSource, run: (*MainWindow).showLearned},
	)

	// Production: a shooting script's (docs/PRODUCTION.md; production.go);
	// text is the Production pane's button's, if shorter
	prod := func(id, label string, ic func() fyne.Resource, run func(*MainWindow)) *command {
		return &command{id: id, label: label, icon: ic, when: screenplayOnly, run: run}
	}
	stripboard := prod("production.stripboard", T("Stripboard"), func() fyne.Resource { return stripboardIcon }, (*MainWindow).toggleStripboard)
	stripboard.tip = "The stripboard as a middle tab: the scenes on their shoot days"
	stripboard.checked = func(w *MainWindow) bool { return w.mid.has("strips") }
	unlock := prod("production.unlockNumbers", T("Unlock Scene Numbers…"), res(unlockIcon), (*MainWindow).unlockSceneNumbers)
	unlock.enabled, unlock.text = numbersLocked, "Unlock…"
	renumber := prod("production.renumber", T("Renumber Scenes…"), res(renumberIcon), (*MainWindow).renumberScenes)
	renumber.text = "Renumber"
	unlockPages := prod("production.unlockPages", T("Unlock Pages…"), res(unlockPagesIcon), (*MainWindow).unlockPages)
	unlockPages.enabled = pagesLocked
	withdraw := prod("production.withdraw", T("Withdraw Last Issue…"), theme.ContentUndoIcon, (*MainWindow).withdrawLastIssue)
	withdraw.enabled, withdraw.text = hasIssue, "Withdraw…"
	tag := prod("production.tag", T("Tag Selection…"), res(tagIcon), (*MainWindow).showTagPicker)
	tag.keys = []fyne.Shortcut{shortcut(fyne.KeyB, fyne.KeyModifierShift)}
	showTags := prod("production.showTags", T("Show Tagged Words"), theme.VisibilityIcon, (*MainWindow).toggleBreakdownTags)
	showTags.checked = func(w *MainWindow) bool { return w.settings == nil || !w.settings.GetBoolean(breakdownHiddenPref) }
	nextScene := prod("production.nextScene", T("Next Scene to Break Down"), theme.NavigateNextIcon, (*MainWindow).nextBreakdownScene)
	nextScene.text = "Next Scene"
	add(
		prod("production.lockNumbers", T("Lock Scene Numbers"), res(lockIcon), (*MainWindow).lockSceneNumbers),
		unlock, renumber,
		prod("production.omit", T("Omit Scene"), res(omitIcon), (*MainWindow).omitScene),
		prod("production.restore", T("Restore Scene"), res(restoreIcon), (*MainWindow).restoreScene),
		prod("production.issue", T("Issue Draft…"), res(issueIcon), (*MainWindow).showIssueDraft),
		withdraw,
		prod("production.lockPages", T("Lock Pages"), res(lockPagesIcon), (*MainWindow).lockPages),
		unlockPages,
		// the Revise stage's
		prod("production.revisedPages", T("Revised Pages PDF…"), res(pdfIcon), (*MainWindow).revisedPagesNow),
		prod("production.compare", T("Compare with the Last Issue"), res(compareIcon), (*MainWindow).compareWithLastIssue),
		tag,
		prod("production.untag", T("Untag"), theme.ContentClearIcon, (*MainWindow).untagSelection),
		showTags,
		prod("production.breakdown", T("Break Down…"), theme.ListIcon, (*MainWindow).showBreakdownStage),
		// the Break down stage's
		nextScene,
		prod("production.sceneDone", T("Mark Scene Done"), res(doneIcon), (*MainWindow).markSceneDoneHere),
		prod("production.sheets", T("Breakdown Sheets…"), res(sheetsIcon), func(w *MainWindow) { w.showReportsOf(lexreport.KindSheets) }),
		stripboard,
		prod("production.schedule", T("Schedule…"), theme.CalendarIcon, (*MainWindow).showScheduleStage),
		// the Schedule stage's
		prod("production.addDay", T("Add Day"), res(addDayIcon), (*MainWindow).addShootDay),
		prod("production.oneLiner", T("One-Liner…"), res(oneLinerIcon), func(w *MainWindow) { w.showReportsOf(lexreport.KindOneLiner) }),
		prod("production.dood", T("Day Out of Days…"), theme.GridIcon, func(w *MainWindow) { w.showReportsOf(lexreport.KindDOOD) }),
		prod("production.ics", T("Export Shoot Days (.ics)…"), theme.DownloadIcon, (*MainWindow).exportICS),
		prod("production.reports", T("Reports…"), res(reportsIcon), (*MainWindow).showReports),
	)
	r.byID["production.ics"].text = "Export .ics…"

	// Collaboration: writing together and the drafts
	add(&command{id: "collab.compare", label: "Compare…", icon: res(compareIcon), tip: "Two versions side by side, or one with the script now",
		keywords: []string{"diff", "versions", "drafts"}, run: (*MainWindow).compareDrafts})
	add(versionsCommands()...) // Record as Sent Out…, Changes Since, the Rigid group (versions_commands.go)

	// View
	add(
		// a screenplay's: the PDF as exported; a Markdown document's: the
		// live preview beside the editor, shown or hidden
		&command{id: "view.preview", label: "Preview PDF", mdLabel: "Live Preview", keys: []fyne.Shortcut{shortcut(fyne.KeyP, fyne.KeyModifierShift)}, icon: theme.VisibilityIcon,
			byEditor: true, run: (*MainWindow).preview, checked: func(w *MainWindow) bool { return w.editorMarkdown() && w.previewVisible }},
		&command{id: "view.foldHere", label: "Fold or Unfold Here", keys: []fyne.Shortcut{shortcut(fyne.KeyPeriod, fyne.KeyModifierShift)}, icon: res(foldIcon),
			run: func(w *MainWindow) { w.fold(false, true) }},
		&command{id: "view.foldSections", label: "Fold All (Sections Only)", icon: res(foldSectionsIcon), run: (*MainWindow).foldSections},
		&command{id: "view.headingsOnly", label: "Headings Only", icon: func() fyne.Resource { return headingIcon }, run: (*MainWindow).foldHeadings},
		&command{id: "view.unfoldAll", label: "Unfold All", icon: res(unfoldIcon), run: func(w *MainWindow) { w.foldAll(true) }},
		// Open Alone: a part of the script by itself, a view (zoom.go)
		&command{id: "view.openAlone", label: "Open Alone", tip: "The cursor's scene, beat or section alone in the editor, the rest out of sight until Show All",
			ex: "open-alone", icon: res(openAloneIcon), when: screenplayOnly, keywords: []string{"zoom", "focus", "isolate", "narrow"},
			keys: []fyne.Shortcut{shortcut(fyne.KeyReturn, fyne.KeyModifierAlt), shortcut(fyne.KeyEnter, fyne.KeyModifierAlt)}, run: (*MainWindow).openAloneHere},
		&command{id: "view.zoomIn", label: "Zoom In a Level", ribbonLabel: "Zoom In", tip: "One level deeper at the cursor: an act, a sequence, a scene, its dialogue",
			icon: theme.ZoomInIcon, when: screenplayOnly, keywords: []string{"open alone", "focus"}, run: (*MainWindow).zoomIn},
		&command{id: "view.zoomOut", label: "Zoom Out a Level", ribbonLabel: "Zoom Out", tip: "One level up: the part around the part open alone, at the top the whole script",
			icon: theme.ZoomOutIcon, when: screenplayOnly, enabled: zoomedNow, keywords: []string{"open alone", "breadcrumb"},
			keys: []fyne.Shortcut{shortcut(fyne.KeyReturn, fyne.KeyModifierAlt|fyne.KeyModifierShift), shortcut(fyne.KeyEnter, fyne.KeyModifierAlt|fyne.KeyModifierShift)},
			run:  (*MainWindow).zoomOut},
		&command{id: "view.showAll", label: "Show All", tip: "The whole script again, the cursor where it is", ex: "show-all",
			icon: theme.ViewRestoreIcon, when: screenplayOnly, enabled: zoomedNow, keywords: []string{"open alone", "zoom", "whole script"}, run: (*MainWindow).zoomShowAll},
		&command{id: "view.nextPart", label: "Next Part", tip: "The next part at the level open alone: scene to scene, section to section, speech to speech",
			ex: "next-part", icon: theme.NavigateNextIcon, when: screenplayOnly, enabled: zoomedNow, keywords: []string{"open alone", "page", "next scene"},
			keys: []fyne.Shortcut{shortcut(fyne.KeyPageDown, fyne.KeyModifierAlt)}, run: func(w *MainWindow) { w.zoomPage(1) }},
		&command{id: "view.previousPart", label: "Previous Part", tip: "The part before at the level open alone", ex: "previous-part",
			icon: theme.NavigateBackIcon, when: screenplayOnly, enabled: zoomedNow, keywords: []string{"open alone", "page", "previous scene"},
			keys: []fyne.Shortcut{shortcut(fyne.KeyPageUp, fyne.KeyModifierAlt)}, run: func(w *MainWindow) { w.zoomPage(-1) }},
		&command{id: "view.dialogueOnly", label: "Dialogue Only", tip: "The cursor's scene as its speeches alone (character, parenthetical, dialogue), the action folded away",
			ex: "dialogue-only", icon: res(dialogueIcon), when: screenplayOnly, keywords: []string{"speeches", "zoom", "open alone", "dialog"},
			checked: func(w *MainWindow) bool { return w.zoom.on && w.zoom.dialogue }, run: (*MainWindow).zoomDialogue},
		&command{id: "view.hideTitlePage", label: "Hide Title Page", tip: "The title page out of sight in the editor, kept so for this script (it still prints)",
			ex: "hide-title-page", icon: theme.VisibilityOffIcon, when: screenplayOnly, keywords: []string{"title page", "zoom"},
			checked: (*MainWindow).titleHidden, run: (*MainWindow).toggleTitleHidden},
		// the timeline strip over the editor (timeline_strip.go)
		&command{id: "view.timelineStrip", label: "Timeline Strip", ribbonLabel: "Strip", tip: "A strip of the story over the script: where you are, its rhythm, who has been gone",
			ex: "timeline-strip", icon: res(storyStripIcon), when: screenplayOnly,
			checked: func(w *MainWindow) bool { return w.settings != nil && w.settings.GetBoolean(stripPref) }, run: (*MainWindow).toggleStrip},
		&command{id: "view.statistics", label: "Statistics…", icon: res(statisticsIcon), when: screenplayOnly, run: (*MainWindow).showStatistics},
		// Alt+Enter too, as in many programs
		&command{id: "view.fullscreen", label: "Fullscreen", tip: "Full screen, without distractions", icon: theme.ViewFullScreenIcon,
			keys: []fyne.Shortcut{shortcut(fyne.KeyF, fyne.KeyModifierShift), plainKey(fyne.KeyF11, 0), plainKey(fyne.KeyReturn, fyne.KeyModifierAlt), plainKey(fyne.KeyEnter, fyne.KeyModifierAlt)},
			run:  (*MainWindow).toggleFullscreen},
		&command{id: "view.documentType", label: "Document Type", icon: theme.FileIcon, choices: func(*docFile) []pageOpt {
			return []pageOpt{{"screenplay", TL("Screenplay"), TL("Screenplay")}, {"markdown", TL("Markdown"), TL("Markdown")}}
		}, submenu: func(w *MainWindow) *fyne.Menu { return w.documentTypeMenu().ChildMenu }},
		// the ribbon's ☰: the menus as the menu bar has them (ribbon.go)
		&command{id: "view.menu", label: "Menus…", tip: "All the menus", icon: theme.MenuIcon, pick: (*MainWindow).showMenusAt},
		// F6 and Shift+F6: the next or previous pane (editor, outline,
		// notes, search), whatever has the focus
		&command{id: "view.nextPane", label: "Next Pane", keys: []fyne.Shortcut{plainKey(fyne.KeyF6, 0)}, run: func(w *MainWindow) { w.cyclePane(1) }},
		&command{id: "view.previousPane", label: "Previous Pane", keys: []fyne.Shortcut{plainKey(fyne.KeyF6, fyne.KeyModifierShift)}, run: func(w *MainWindow) { w.cyclePane(-1) }},
		// F10 (and Alt alone, in Ribbon mode) the ribbon's key tips (ribbon.go)
		&command{id: "view.keyTips", label: "Ribbon Key Tips", keys: []fyne.Shortcut{plainKey(fyne.KeyF10, 0)},
			run: func(w *MainWindow) {
				if w.ribbon != nil && w.ribbonOn() {
					w.ribbon.showKeyTips()
				}
			}},
	)

	// the command palette (palette.go): Ctrl+K, F1 (Ctrl+Shift+P is Preview)
	add(&command{id: "app.palette", label: "Command Palette…", tip: "Command palette: find any command", icon: func() fyne.Resource { return paletteIcon },
		keys: []fyne.Shortcut{shortcut(fyne.KeyK, 0), plainKey(fyne.KeyF1, 0)}, run: (*MainWindow).showPalette})
	add(&command{id: "help.about", label: "About Accolade", icon: theme.InfoIcon, run: func(w *MainWindow) { w.app.showAbout() }})
	add(structureCommands()...)   // the structural moves (structure_window.go)
	add(templateCommands()...)    // New from Structure, Insert Structure (structure_templates.go)
	add(formatBlockCommands()...) // the script format's buttons (format_buttons.go)
	add(dockCommands()...)        // the side dock's panes and its own (dock.go)
	add(notesCommands()...)       // Add Note, New Unsorted Note (notes_pane.go)
	add(helpCommands()...)        // help_pane.go
	add(settingCommands()...)     // ribbon_settings.go
	add(tipCommands()...)         // the status bar's tips (tips.go)
	add(kindCommands()...)        // Select All Character Cues … (helix_kinds.go)
	add(previewCommands()...)     // the Preview tab's (previewtab.go)
	add(stripsCommands()...)      // the Stripboard tab's (stripstab.go)
	add(cardsCommands()...)       // the Cards tab's (cards_tab.go)
	add(topRowCommands()...)      // the top row's own (toprow.go)
	add(contextCommands()...)     // the Fix-Up and Title Page tabs' (contextual.go)
	add(charactersCommands()...)  // the Characters tab's (characters_tab.go)
	add(revisionCommands()...)    // the Revision tab's (revision_tab.go)
	add(beatCommands()...)        // its Beats group's: where the beats land (beat_place.go)
	add(sessionCommands()...)     // the Session tab's (session_tab.go)
	add(compareCommands()...)     // the Compare tab's (compare_tab.go)
	add(stageCommands()...)       // the locked stages, the two versions (stages.go)
	add(tableReadCommands()...)   // the Table Read's (tableread_tab.go)
	add(quickCommands()...)       // the ribbon's order and the Quick row (quick.go)
	add(funCommands()...)         // New from a PDF… (fun.go)
	add(reachCommands()...)       // New Character…, New Section, Script Format (reach.go)
	add(pageCommands()...)        // the Page tab's (page_tab.go)
	add(newFormatCommand())       // File > New as: (format_local.go)

	elements := make([]home, len(toolbarElements))
	for i, el := range toolbarElements {
		elements[i] = at(elementCommandID(el))
	}
	headings := make([]home, 0, 7)
	for _, id := range mdHeadingIDs()[1:] {
		headings = append(headings, at(id))
	}
	headings = append(headings, at("md.heading0"))
	r.menuBar = []menuDef{
		{title: "File", homes: []home{
			at("file.new"), at("file.newEmpty"), at("file.newWindow"), at("file.newEmptyWindow"), at("file.newMarkdown"), at("set.newLanguage"), at("set.newFormat"),
			at("file.open"), at("file.openFolder"), at("file.recent"), at("file.openSample"), at("file.newStructure"), at("file.newFromPDF"), at("file.newFromPrompt"), at("app.llmSettings"), at("file.mergeChanges"), at("versions.import"), at("versions.addDocument"), at("file.import"), at("file.importPDFScreenplay"), at("file.importPDFMarkdown"), at("file.importPandoc"), at("file.importStoryboarder"), at("file.startScreenplay"),
			sep(), at("file.save"), at("file.saveAs"), at("file.rename"), at("file.undoRename"), at("file.addSettings"),
			sep(), at("file.export"), at("file.exportPDF"), at("file.exportWriter"), at("file.exportShooting"), at("file.exportClean"), at("file.exportBoards"), at("file.exportOutline"), at("file.exportTreatment"), at("file.pageSetup"), at("file.print"),
			sep(), at("file.receivePhone"), at("file.sendPhone"),
			sep(), at("file.close"),
			// Fyne appends Quit (Ctrl+Q) to the first menu itself.
		}},
		{title: "Edit", homes: []home{
			at("edit.undo"), at("edit.redo"),
			sep(), at("edit.cut"), at("edit.copy"), at("edit.paste"), at("edit.pasteStructure"), at("edit.selectAll"),
			sep(), at("edit.find"), at("edit.replace"), at("edit.findNext"), at("edit.findPrevious"),
			at("edit.fixLines"), at("edit.importNotes"),
			sep(), at("edit.spellList"), at("edit.spellToggle"), at("edit.spellSettings"), at("edit.languageTool"),
			{label: "Change Case", sub: caseMenu()},
			// the script's own: its title page and its language
			sep(), at("file.titlePage"), at("format.language"), at("format.documentLanguage"), at("set.defaultLanguage"),
			sep(), at("app.preferences"),
		}},
		{title: "Format", homes: append(append(elements,
			at("format.rtl"), at("format.color"), at("format.scriptFormat"), at(formatBlocksID),
			sep(), at("format.bold"), at("format.italic"), at("format.underline"), at("md.strike"), at("md.code"),
			sep()), append(headings,
			sep(), at("write.newScene"), at("write.newCharacter"), at("write.section"), at("write.synopsis"), at("write.insertStructure"), at("format.numberScenes"), at("write.storyboardFrame"), at("write.newFrame"), at("write.editFrame"), at("write.include"), at("write.marker"), at("write.nextMarker"), at("write.previousMarker"), at("write.note"), at("write.unsortedNote"), at("md.link"), at("md.image"), at("md.footnote"), at("md.noteJump"), at("md.renumberNotes"),
			sep(), at("md.bullets"), at("md.numbers"), at("md.tasks"), at("md.quote"),
			sep(), at("md.codeBlock"), at("md.rule"), at("md.table"),
		)...)},
		// how the script prints (page_tab.go): the Page tab's
		{title: "Page", when: screenplayOnly, homes: []home{
			at("format.scriptFormat"), at("page.paper"), at("page.breaks"),
			sep(), at("page.titlePage"), at("page.titleTemplate"),
			sep(), at("set.sceneNumbers"), at("set.noSceneNumbers"), at("set.continueds"), at("page.more"),
			sep(), at("page.revisions"), at("page.colors"), at("page.colorStyle"),
			sep(), at("page.nameOnce"), at("page.sideParen"), at("page.paren"), at("page.dualContd"),
			sep(), at("file.pageSetup"),
		}},
		{title: "Adaptation", when: screenplayOnly, homes: []home{
			at("source.choose"), at("source.saveAs"), at("source.keepInside"), as("view.source", "Source Pane"), at("source.middle"),
			sep(), at("source.link"), at("source.newScene"), at("source.show"), at("source.goScene"), at("source.openAlone"),
			sep(), at("source.linkGuess"), at("source.linkUp"), at("source.update"), at("source.sections"),
			sep(), at("source.next"), at("source.previous"),
			sep(), at("source.lock"), at("source.unlock"), at("source.relinkFromHere"),
			sep(), at("source.learned"), at("edit.fixLines"),
		}},
		{title: "Production", when: screenplayOnly, homes: append([]home{
			at("production.lockNumbers"), at("production.unlockNumbers"), at("production.renumber"),
			sep(), at("production.omit"), at("production.restore"),
			sep(), at("production.issue"), at("production.withdraw"), at("production.lockPages"), at("production.unlockPages"),
			sep(), at("production.tag"), at("production.untag"), at("production.showTags"), at("production.breakdown"),
			at("production.stripboard"), at("production.schedule"), at("production.ics"),
			sep(), at("production.reports"),
			sep(), // the board's own, while it is in front (stripstab.go)
		}, stripsMenuHomes()...)},
		// for every document (versions_commands.go)
		{title: "Versions", homes: []home{
			at("file.saveDraft"), at("versions.sentOut"), at("versions.import"), at("versions.addDocument"), at("file.drafts"),
			sep(), at("collab.compare"), at("versions.since"), at("versions.continue"),
			sep(), at("versions.issue"), at("versions.lockPages"),
			sep(), at("versions.style"), at("versions.editHistory"),
		}},
		{title: "Collaboration", homes: []home{
			at("file.share"), at("file.join"), at("view.chat"), at("tableread.followLink"),
		}},
		{title: "View", homes: append(append([]home{
			at("view.preview"), at("view.tableRead"), at("view.foldHere"), at("view.foldSections"),
			at("view.headingsOnly"), at("view.unfoldAll"), {label: "Open Alone", sub: zoomMenu()}, at("view.hideTitlePage"),
			{label: "Structure", sub: structureMenu()}, at("view.timelineStrip"), sep()},
			dockHomes()...), // the side dock's panes together, and its own (dock.go)
			// the way to the ribbon from the menus (Joop: it was nowhere here)
			sep(), at("set.ribbon"), at("view.statistics"), at("view.stages"), at("view.fullscreen"), at("set.typewriter"), at("set.toolbar"), at("view.ribbonLock"), at("view.foldRibbon"), at("set.quickRow"),
			at("view.topRowAdd"), at("view.topRowReset"),
			sep(), at("view.documentType"),
		)},
		{title: "Cards", when: cardsInFront, homes: cardsMenu()},              // while the cards are in front (cards_tab.go)
		{title: "Compare", when: comparing, homes: compareMenu()},             // while Compare is in front (compare_tab.go)
		{title: "Session", when: sharedNow, homes: sessionMenu()},             // while the script is shared (session_tab.go)
		{title: "Table Read", when: tableReadInFront, homes: tableReadMenu()}, // while it is in front (tableread_tab.go)
		{title: "Help", homes: helpMenu()},
	}
	r.topRow = []home{
		at("file.new"), at("file.open"), at("file.save"), sep(),
		at("edit.undo"), at("edit.redo"),
		at("view.outline"), at("view.cards"), at("view.notes"), at("view.source"), at("view.production"), sep(),
		at("edit.findReplace"), at("app.palette"), at("view.preview"), at("file.export"), sep(),
		at("view.fullscreen"), at("app.preferences"),
	}
	// the element list (or buttons) after the switch, the format's own
	// buttons (format_buttons.go) at the end
	r.screenplayRow = []home{
		at("write.elementKind"), {id: "elements"}, at("write.place"), at("write.character"), at("format.color"),
		at("format.bold"), at("format.italic"), at("format.underline"), sep(), {id: "formatButtons"},
	}
	// a story's: the common Markdown, then its next step, a screenplay
	// adapting it
	r.markdownRow = []home{
		at("md.headings"), at("format.bold"), at("format.italic"), at("md.strike"), at("md.code"), at("md.link"),
		sep(), at("md.bullets"), at("md.numbers"), at("md.tasks"), at("md.quote"),
		sep(), at("file.startScreenplay"),
	}
	r.context = []home{
		made((*MainWindow).spellHereItems),
		made((*MainWindow).tagAsLastItems), at("production.tag"), made((*MainWindow).untagHereItems),
		sep(), at("edit.cut"), at("edit.copy"), at("edit.paste"),
		sep(), at("write.note"), at("edit.fixLines"), // a note where the click was (reach.go)
		{label: "Change Case", sub: caseMenu()[:3]}, // a selection's (the line's) capitals
	}
	for id, short := range ribbonLabels {
		cmd := r.byID[id]
		if cmd == nil {
			panic("ribbonLabels: no command " + id)
		}
		cmd.ribbonLabel = short
	}
	for id, words := range commandKeywords { // what a writer types for it (reach.go)
		c := r.byID[id]
		if c == nil {
			panic("commandKeywords: no command " + id)
		}
		c.keywords = append(c.keywords, words...)
	}
	if onMac { // the keys a Mac has instead
		for _, c := range r.commands {
			if c.macKeys != nil {
				c.pcKeys, c.keys = c.keys, c.macKeys
			}
		}
	}
	if inBrowser { // the keys the browser leaves the page instead
		for _, c := range r.commands {
			if c.webKeys != nil {
				c.pcKeys, c.keys = c.keys, c.webKeys
			}
		}
	}
	r.ribbon = ribbonLayout()
	r.ribbonEnd = []home{at("app.palette"), at("view.ribbonLock"), at("view.foldRibbon"), at("view.menu")}
	r.previewKeys = previewKeysOf(r)
	applyTUIMarks(r) // how each is given in a terminal (tui_marks.go)
	return r
}

// menuItems are the menu items of homes in env: separators only between
// items (none doubled, none at an end).
func (w *MainWindow) menuItems(homes []home, env cmdEnv) []*fyne.MenuItem {
	var items []*fyne.MenuItem
	pendingSep := false
	for _, h := range homes {
		var got []*fyne.MenuItem
		switch {
		case h.sep:
			pendingSep = len(items) > 0
			continue
		case h.items != nil:
			got = h.items(w)
		case h.sub != nil:
			if sub := w.menuItems(h.sub, env); len(sub) > 0 {
				item := fyne.NewMenuItem(T(h.label), nil)
				item.ChildMenu = fyne.NewMenu(T(h.label), sub...)
				got = []*fyne.MenuItem{item}
			}
		default:
			c := cmd(h.id)
			if !c.applies(env) {
				continue
			}
			got = []*fyne.MenuItem{w.menuItem(c, h.label, env)}
		}
		if len(got) == 0 {
			continue
		}
		if pendingSep {
			items = append(items, fyne.NewMenuItemSeparator())
			pendingSep = false
		}
		items = append(items, got...)
	}
	return items
}

// menuItem is c as a menu item (label: its home's own, if any).
func (w *MainWindow) menuItem(c *command, label string, env cmdEnv) *fyne.MenuItem {
	if label == "" {
		label = c.labelIn(env)
	} else {
		label = T(label)
	}
	if c.submenu != nil {
		item := fyne.NewMenuItem(label, nil)
		item.ChildMenu = c.submenu(w)
		return item
	}
	item := fyne.NewMenuItem(label, w.do(c))
	if len(c.keys) > 0 {
		item.Shortcut = c.keys[0]
	}
	if c.checked != nil {
		item.Checked = c.checked(w)
	}
	return item
}

// menuBar is the menu bar in env.
func (w *MainWindow) menuBar(env cmdEnv) *fyne.MainMenu {
	var menus []*fyne.Menu
	for _, m := range commands().menuBar {
		if m.when != nil && !m.when(env) {
			continue
		}
		menus = append(menus, fyne.NewMenu(T(m.title), w.menuItems(m.homes, env)...))
	}
	return fyne.NewMainMenu(menus...)
}

// previewKey runs the command whose further key (not its menu item's) is
// name with mod, if one applies; it reports whether one did.
func (w *MainWindow) previewKey(name fyne.KeyName, mod fyne.KeyModifier) bool {
	e := cmdEnv{markdown: w.markdown, browser: inBrowser}
	w.previewEnv(&e) // (F5: Refresh, while a preview is shown)
	w.cardsEnv(&e)
	for _, pk := range commands().previewKeys {
		if pk.key.Key() == name && pk.key.Mod() == mod && pk.c.applies(e) {
			w.do(pk.c)()
			return true
		}
	}
	return false
}

// previewKeysOf are the keys of commands keyPreview sees: all but the
// first of those in the menu bar (the menu item has that), all of the
// others'.
func previewKeysOf(r *registry) []previewKey {
	inMenu := map[string]bool{}
	for _, m := range r.menuBar {
		for _, h := range flatHomes(m.homes) {
			inMenu[h.id] = true
		}
	}
	var out []previewKey
	for _, c := range r.commands {
		ks := c.keys
		if inMenu[c.id] && len(ks) > 0 {
			ks = ks[1:]
		}
		for _, k := range ks {
			if kk, ok := k.(fyne.KeyboardShortcut); ok {
				out = append(out, previewKey{kk, c})
			}
		}
	}
	return out
}

// flatHomes are homes with their submenus' in their place.
func flatHomes(homes []home) []home {
	var out []home
	for _, h := range homes {
		out = append(out, h)
		out = append(out, h.sub...)
	}
	return out
}

// previewKey is a key keyPreview gives a command.
type previewKey struct {
	key fyne.KeyboardShortcut
	c   *command
}

// homesOf are the places c is in the menu bar, as "Format > Bold", and,
// if it is in none, on the ribbon, as "Production > Lock > Lock Pages"
// (for the palette).
func homesOf(id string) []string {
	var out []string
	for _, m := range commands().menuBar {
		for _, h := range m.homes {
			for _, sh := range append([]home{h}, h.sub...) {
				if sh.id != id {
					continue
				}
				label := T(sh.label)
				if label == "" {
					label = T(cmd(id).label)
				}
				if sh.id != h.id {
					label = T(h.label) + " > " + label
				}
				out = append(out, T(m.title)+" > "+label)
			}
		}
	}
	if len(out) > 0 {
		return out
	}
	for _, t := range commands().ribbon {
		for _, g := range t.groups {
			for _, h := range g.homes {
				if h.id == id {
					return []string{T(t.title) + " > " + T(g.title) + " > " + T(cmd(id).label)}
				}
			}
			for _, h := range g.more {
				if h.id == id {
					return []string{T(t.title) + " > " + T(g.title) + " > " + T("More…") + " > " + T(cmd(id).label)}
				}
			}
		}
	}
	return nil
}

// ribbonTab is a tab of the ribbon (ribbon.go): its groups of commands,
// shown when it applies (when; nil: always).
type ribbonTab struct {
	title  string
	when   func(cmdEnv) bool
	groups []ribbonGroup
	// contextual: a view's or a moment's own (Preview, Stripboard,
	// Cards, Fix-Up, Title Page), there while its context is; not
	// counted for Quick, its order its own in Smart (quick.go).
	// forward: it comes to the front as it comes, the tab before chosen
	// again as it goes (ribbon.go: followContext)
	contextual, forward bool
}

// ribbonGroup is a group of a ribbon tab: its title under its buttons;
// when, if set, says when it is there; stage, if not 0, is the Production
// stage (1 + stageLock …) whose actions it is: the group is there only
// while the script is at that stage.
type ribbonGroup struct {
	title   string
	mdTitle string // a Markdown document's title, if another
	when    func(cmdEnv) bool
	stage   int
	homes   []home
	// more: its less common commands, behind its launcher (the small
	// ⋯ button in the group's corner, ribbon.go: groupLauncher), which
	// opens the group's More tab: them and the group's settings, each
	// submenu a group of its own (ribbon_more.go)
	more []home
	// ltr: its buttons keep their order in a right-to-left interface
	// (the Table Read's previous and next: media controls, docs/RTL.md)
	ltr bool
	// quickIDs: a Quick tab group made for the window (quick.go): its
	// commands, with their labels there
	quickIDs    []string
	quickLabels map[string]string
	quickFlow   []quickGroup // a phone's Quick: groups in one two-row flow
}

// menuOnly are the menu bar's commands that stay off the ribbon, and why
// (TestNothingMenuOnly): every other one has a ribbon home, a group's
// launcher at least.
var menuOnly = func() map[string]string {
	m := map[string]string{}
	// the ribbon is for working: help is the Help menu's, on the ribbon's
	// ☰ (Menus…) at the tab row's end and found by name in the palette (F1)
	for _, h := range helpMenu() {
		if h.id != "" && h.id != "app.palette" && h.id != "help.report" { // Report a Problem: Edit > Settings' More too
			m[h.id] = T("Help: the Help menu, under the ribbon's ☰ (Menus…), and the palette (F1)")
		}
	}
	return m
}()

// ribbonLabels are the ribbon's short labels, where the group around a
// button says the rest: "Next" in Adaptation > Links is the next source
// passage. The full label stays the button's tooltip and screen-reader
// name; the menus and the palette keep it. (A label's "…" never shows on
// the ribbon: ribbonLabelIn.)
var ribbonLabels = map[string]string{
	// File (the browser's Open and Save say more in their menu items)
	"file.open": TL("Open"), "file.save": TL("Save"),
	"file.newEmpty": TL("Empty"), "file.newMarkdown": TL("Markdown"), "file.newWindow": TL("Window"), "file.newEmptyWindow": TL("Empty Window"),
	"file.newFromPrompt": TL("Writing Prompt"),                                                                                                                                                                                                   // in New's group: the full label makes the File tab wider than 992 px
	"file.recent":        TL("Recent"), "file.openSample": TL("Sample"), "file.import": TL("Import"), "file.importPDFScreenplay": TL("PDF as Screenplay"), "file.importPDFMarkdown": TL("PDF as Markdown"), "file.importPandoc": TL("W/ pandoc"), // beside Import; Close and Quit need the room (the tab fits 992 px)
	"file.undoRename":  TL("Undo"), // beside Rename; W/ pandoc needs the room
	"file.exportClean": TL("Clean Fountain"), "file.exportWriter": TL("Writer's Version"), "file.exportShooting": TL("Shooting"), "file.pageSetup": TL("Page Setup"),
	"source.choose": TL("Choose Source"), "file.startScreenplay": TL("Start Screenplay"),
	// Write
	"format.rtl": TL("Right to Left"), "md.rule": TL("Rule"), "md.bullets": TL("Bullets"), "md.numbers": TL("Numbered"), "md.tasks": TL("Tasks"),
	"md.code": TL("Code"), "md.strike": TL("Strike"),
	// Edit
	"edit.findNext": TL("Next"), "edit.findPrevious": TL("Previous"),
	"format.language": TL("Language"),
	"edit.caseUpper":  TL("UPPER"), "edit.caseLower": TL("lower"), "edit.caseSentence": TL("Sentence"), // (the group says Case: the tab fits 1000 px)
	// Adaptation
	"source.saveAs": TL("Save As"), "source.keepInside": TL("Keep in Script"),
	"source.newScene": TL("New Scene"), "source.goScene": TL("To the Script"), "source.show": TL("In the Source"), "source.link": TL("Link"),
	"source.next": TL("Next Difference"), "source.previous": TL("Previous Difference"),
	"source.linkUp": TL("Link Up"), "source.update": TL("Update"),
	"source.sections": TL("Headings as Sections"), "source.learned": TL("Learned Notes"),
	// Production
	"production.lockNumbers": TL("Lock Numbers"), "production.unlockNumbers": TL("Unlock"), "production.issue": TL("Issue"),
	"production.revisedPages": TL("Revised PDF"), "production.compare": TL("Compare"), "production.withdraw": TL("Withdraw"),
	"production.sceneDone": TL("Scene Done"), "production.tag": TL("Tag"), "production.showTags": TL("Show Tags"),
	"production.sheets": TL("Sheets"), "production.ics": TL("Export .ics"), "production.omit": TL("Omit"), "production.restore": TL("Restore"),
	// Collaboration
	"file.join": TL("Join"),
	// Versions
	"file.saveDraft": TL("Save Version"), "file.drafts": TL("Versions"), "versions.sentOut": TL("Sent Out"),
	"versions.continue": TL("Continue from Here"), "versions.import": TL("Import Version"), "versions.addDocument": TL("Add Document"), "versions.editHistory": TL("Relations File"), "versions.lockPages": TL("Lock Pages"),
	// View
	"view.preview": TL("Preview"), "view.foldHere": TL("Fold Here"), "view.foldSections": TL("Fold Sections"),
	"view.previousPart": TL("Previous"), "view.nextPart": TL("Next"), "view.dialogueOnly": TL("Dialogue"), "view.hideTitlePage": TL("Title Page"),
	"source.openAlone": TL("Open Alone"),
	"app.palette":      TL("Commands"),
	// the settings (ribbon_settings.go)
	"set.suggest":       TL("Suggest While Writing"),
	"set.revisionMarks": TL("Marks Since"), "set.lettering": TL("Scene Lettering"), "set.continueds": TL("CONTINUEDs"),
	"set.sceneNumbers": TL("Scene Numbers"), "set.draftsSide": TL("Side by Side"), "set.compareLines": TL("Line by Line"),
	// the Page tab (page_tab.go)
	"page.titlePage": TL("Include"), "page.more": TL("MORE/CONT'D"), "page.revisions": TL("Revision Marks"),
	"page.colors": TL("Colours"), "page.nameOnce": TL("Name Once"), "page.sideParen": TL("( ) To Its Side"),
}

// ribbonLayout is the ribbon: the tabs follow the menus (File, Write for
// Format, Edit, Adaptation, Production, Collaboration, View); "elements",
// "formatButtons" and "scriptFormat" are the Write tab's element buttons,
// the script format's own buttons and its list.
func ribbonLayout() []ribbonTab {
	// the exports for another use than the script's own (File > Output's launcher)
	outputMore := []home{at("file.exportPDF"), at("file.exportShooting"), at("file.exportTreatment"), at("file.exportOutline"), at("file.exportBoards"), at("file.sendPhone")}
	noSource := func(e cmdEnv) bool { return !e.markdown && !e.source }
	noMarkdown := func(e cmdEnv) bool { return !e.markdown }
	markdownEnv := func(e cmdEnv) bool { return e.markdown }
	return []ribbonTab{
		// Smart's (quick.go): the most useful commands from every tab
		{title: quickTab, when: func(e cmdEnv) bool { return e.smart }, groups: []ribbonGroup{
			{title: quickTab, homes: []home{{id: quickHome}}}}},
		{title: "File", groups: []ribbonGroup{
			{title: "New", homes: []home{big("file.new"), at("file.newEmpty"), at("file.newMarkdown"), at("file.newFromPrompt"), at("file.newWindow"),
				at("set.newLanguage"), at("set.newFormat")}, // "New in: English", "New as: Screenplay": the language and format they start in
				more: []home{at("file.openSample"), at("file.newStructure"), at("file.newFromPDF"), at("app.llmSettings"), at("file.newEmptyWindow")}}, // the sample to try things on, behind More: the Writing Prompt's room (the tab fits 992 px); (Empty Window: Shift+Alt and New)
			{title: "Open", homes: []home{big("file.open"), at("file.recent"), at("file.import"), at("file.importPandoc")},
				more: []home{at("file.importPDFScreenplay"), at("file.importPDFMarkdown"), at("file.importStoryboarder"), at("file.openFolder"), at("versions.import"), at("file.receivePhone")}},
			// Close and Quit ride in Save's group as icons in a row:
			// labelled, they make the tab wider than 992 px
			{title: "Save", homes: []home{big("file.save"), at("file.saveAs"), at("file.rename"), at("file.undoRename"),
				tool("file.close"), tool("app.quit")}},
			{title: "Output", when: noMarkdown, homes: []home{big("file.export"), big("file.print"), at("file.exportWriter"), at("file.exportClean"), at("file.pageSetup")},
				more: outputMore},
			// a document's, without Clean Fountain: Print small over Page Setup, so the tab fits
			{title: "Output", when: markdownEnv, homes: []home{big("file.export"), at("file.print"), at("file.pageSetup")}, more: outputMore},
			// kiosk mode: a phone as the way in and out (phone_transfer.go)
			{title: "Phone", when: kioskOnly, homes: []home{big("file.receivePhone"), big("file.sendPhone")}},
			// a source to adapt: the Adaptation tab once there is one
			{title: "Adapt", when: noSource, homes: []home{big("source.choose")}},
			{title: "Adapt", homes: []home{big("file.startScreenplay")}},
		}},
		{title: "Write", groups: []ribbonGroup{
			{title: "Element", homes: []home{{id: "elements"}}},
			// a whole new scene first (new_scene.go); the color a tool under the emphasis, for room
			{title: "Scene", homes: []home{at("write.newScene"), at("write.place"), at("write.character")},
				// a note, the markers to come back to, what goes in a scene
				// beside its lines (behind the launcher: the tab fits 1000 px)
				more: []home{at("write.note"), at("write.newCharacter"), at("write.section"), at("write.synopsis"), at("write.marker"), at("write.nextMarker"), at("write.previousMarker"), at("write.unsortedNote"),
					at("write.insertStructure"), at("write.newFrame"), at("write.editFrame"), at("write.include")}},
			// a Markdown document's elements: its headings, given by their keys
			// as a screenplay's elements are (Ctrl+1…6, Ctrl+0)
			{title: "Heading", homes: []home{keyed("md.heading1"), keyed("md.heading2"), keyed("md.heading3"),
				keyed("md.heading4"), keyed("md.heading5"), keyed("md.heading6"), keyed("md.heading0"),
				{id: "md.headings", large: true, phoneOnly: true}}},
			{title: "Emphasis", homes: []home{tool("format.bold"), tool("format.italic"), tool("format.underline"), tool("md.strike"), tool("md.code"),
				sep(), tool("format.rtl"), tool("write.storyboardFrame"), tool("format.color")}}, // a row of their own, under them
			{title: "Insert", homes: []home{big("md.link"), at("md.image"), at("md.footnote"), at("md.table"), at("md.rule"), at("md.codeBlock")}},
			{title: "Notes", homes: []home{at("md.noteJump"), at("md.renumberNotes")}},
			{title: "Lists", homes: []home{at("md.bullets"), at("md.numbers"), at("md.tasks"), at("md.quote")}},
			// the script's format, its title page, the format's own blocks
			// (all of the format's buttons on its More too: a narrow window cuts the group)
			// the script's title page, the format's own blocks (the format
			// itself is the Page tab's: how the script prints)
			{title: "Script", homes: []home{at("file.titlePage"), {id: "formatButtons"}}, more: []home{at(formatBlocksID)}},
		}},
		// how the script prints (page_tab.go): each a toggle or a picker
		// showing what it is, Page Setup… for the rest
		{title: "Page", groups: []ribbonGroup{
			{title: "Format", when: noMarkdown, homes: []home{big("format.scriptFormat"), at("page.paper"), at("page.breaks")}},
			{title: "Title Page", when: noMarkdown, homes: []home{at("page.titlePage"), at("page.titleTemplate"), atShort("file.titlePage", T("Edit"))}},
			{title: "Numbers", when: noMarkdown, homes: []home{at("set.sceneNumbers"), at("set.continueds"), at("page.more")}, more: []home{at("set.noSceneNumbers"), at("set.lettering")}},
			{title: "Marks", when: noMarkdown, homes: []home{at("page.revisions"), at("page.colors"), at("page.colorStyle")}, more: []home{at("set.revisionMarks")}},
			{title: "Translations", when: noMarkdown, homes: []home{at("page.nameOnce"), at("page.sideParen"), at("page.paren")}, more: []home{at("page.dualContd")}},
			// (Print is the File tab's, beside Export)
			{title: "Print", homes: []home{big("view.preview"), big("file.pageSetup")}},
		}},
		{title: "Edit", groups: []ribbonGroup{
			{title: "Undo", homes: []home{at("edit.undo"), at("edit.redo")}},
			{title: "Clipboard", homes: []home{at("edit.cut"), at("edit.copy"), at("edit.paste"), at("edit.selectAll")},
				more: append([]home{at("edit.pasteStructure")}, kindHomes()...)}, // Select All Character Cues … (helix_kinds.go)
			// verb + variants (as File's New, Open, Save): the big verb, the
			// small ones named by what differs
			{title: "Find", homes: []home{big("edit.find"), at("edit.findNext"), at("edit.findPrevious"), at("edit.replace")}},
			{title: "Structure", homes: []home{at("structure.up"), at("structure.down"), at("structure.promote"), at("structure.demote"),
				at("structure.swap"), at("structure.move")},
				// the structural editing's finer moves (View > Structure)
				more: []home{at("structure.expand"), at("structure.shrink"), at("structure.raise"), at("structure.lower"),
					at("structure.slurp"), at("structure.barf"), at("structure.intoNext"), at("structure.intoPrev"), at("structure.transpose")}},
			// capitals gone astray set right (case.go); Title Case, an
			// English heading's, not a screenplay's, under More
			{title: "Case", homes: []home{at("edit.caseUpper"), at("edit.caseLower"), at("edit.caseSentence")},
				more: []home{at("edit.caseTitle"), at("edit.caseCycle")}},
			// an imported script's lines set right, many at once (fixup.go)
			{title: "Fix-Up", homes: []home{big("edit.fixLines")}},
			// unknown words and their suggestions (spell_ui.go) in Script's
			// column (a group of its own makes the tab wider than 992 px);
			// the underlines' switch, the settings and LanguageTool behind More
			{title: "Script", mdTitle: "Document", homes: []home{at("file.titlePage"), at("format.language"), at("edit.spellList")},
				more: []home{at("format.documentLanguage"), at("edit.spellToggle"), at("edit.spellSettings"), at("edit.languageTool"), at("format.numberScenes"), at("set.defaultLanguage")}},
			// the editor's keys (standard, vim, helix), beside the rest of the preferences
			{title: "Settings", homes: []home{at("set.editorKeys"), at("app.preferences")},
				more: []home{at("file.addSettings"), at("help.report")}},
		}},
		// a source's, or a story's next step
		{title: "Adaptation", when: func(e cmdEnv) bool { return e.source || e.markdown }, groups: []ribbonGroup{
			{title: "Source", homes: []home{{id: "view.source", label: "Source Pane", short: "Source", large: true},
				atShort("source.choose", T("Choose")), at("source.saveAs"), at("source.keepInside"), at("source.middle")},
				more: []home{at("source.lock"), at("source.unlock")}},
			// Link is the verb: the selection to the cursor's part, at any
			// level; the other two go between the script and the source
			{title: "Links", homes: []home{big("source.link"), at("source.newScene"), at("source.show"), at("source.goScene"), at("source.openAlone")},
				more: []home{at("source.linkUp"), at("source.update"), at("source.sections"), at("source.linkGuess"), at("source.relinkFromHere"),
					at("source.next"), at("source.previous")}},
			{title: "Learned", homes: []home{big("source.learned")}},
			{title: "Options", homes: []home{at("set.suggest")}},
			{title: "Start", homes: []home{big("file.startScreenplay")}},
		}},
		// the stage's actions first, as the Production pane has them
		revisionTab(), // what is open, stepped through (revision_tab.go)
		{title: "Production", when: screenplayOnly, groups: []ribbonGroup{
			{title: "Lock", stage: 1 + stageLock, homes: []home{big("production.lockNumbers"), at("production.unlockNumbers"), at("production.renumber"),
				big("production.lockPages"), big("production.issue")}},
			{title: "Revise", stage: 1 + stageRevise, homes: []home{big("production.issue"), at("production.withdraw"), at("production.compare"), at("production.revisedPages")}},
			{title: "Break Down", stage: 1 + stageBreakdown, homes: []home{big("production.nextScene"), big("production.tag"),
				at("production.sceneDone"), at("production.untag"), at("production.showTags"), at("production.sheets")}},
			{title: "Schedule", stage: 1 + stageSchedule, homes: []home{big("production.stripboard"), at("production.addDay"), at("production.oneLiner"),
				at("production.dood"), at("production.ics")}},
			{title: "Stages", homes: []home{bigAs("view.production", "Production Pane"), at("production.breakdown"), at("production.schedule")}},
			{title: "Scenes", homes: []home{at("production.omit"), at("production.restore"), at("production.unlockPages")}},
			{title: "Reports", homes: []home{big("production.reports")}},
			{title: "Options", homes: []home{at("set.revisionMarks"), at("set.lettering"), at("set.continueds"), at("set.sceneNumbers"), at("file.pageSetup")}},
		}},
		// for every document; the Rigid group in that style (versions_commands.go)
		{title: "Versions", groups: []ribbonGroup{
			{title: "Versions", homes: []home{big("file.saveDraft"), big("versions.sentOut"), at("versions.import"), at("versions.addDocument"), at("file.drafts"), at("versions.continue")}},
			{title: "Compare", homes: []home{big("collab.compare"), at("versions.since"), at("file.mergeChanges"), at("set.draftsSide")}},
			{title: "Rigid", when: rigidScript, homes: []home{big("versions.issue"), big("versions.lockPages")}},
			// the script's locked stages (stages.go): its versions' story, not a view
			{title: "Options", homes: []home{at("versions.style"), at("versions.editHistory"), at("view.stages")}},
		}},
		{title: "Collaboration", groups: []ribbonGroup{
			{title: "Together", homes: []home{big("file.share"), at("file.join"), at("view.chat"), at("view.changes")}},
			// the script read aloud, a TV following (tableread_tab.go)
			{title: "Table Read", homes: []home{big("view.tableRead"), at("tableread.followLink")}},
		}},
		{title: "View", groups: []ribbonGroup{
			// the side dock's panes (dock.go): all of them homes, the
			// ribbon flexing the least important into More at a narrow
			// window and out again at a wide one (ribbon_flex.go)
			{title: "Panes", homes: dockRibbonHomes(),
				more: []home{at("view.paneMiddle"), at("view.paneSide"), at("view.paneTop"), at("view.paneBottom"), at("view.midNext"), at("view.midPrev")}},
			// what the window shows; its look (the preferences changed while working: ribbon_settings.go)
			// (line numbers and the status bar, set once, under its More: room for Open Alone)
			{title: "Show", homes: []home{big("view.preview"), at("view.statistics"), at("view.timelineStrip")},
				more: []home{at("set.lineNumbers"), at("set.statusBar"), at("view.tip"), at("set.tips")}}, // the status bar's tips (tips.go)
			// the story's shape: its folds (Headings Only, Shift+Tab's second step, under More)
			{title: "Story", homes: []home{at("view.foldHere"), at("view.foldSections"), at("view.unfoldAll")}, more: []home{at("view.headingsOnly")}},
			// a part of the script by itself (zoom.go)
			{title: "Open Alone", homes: []home{big("view.openAlone"), at("view.zoomOut"), at("view.previousPart"), at("view.nextPart"),
				at("view.dialogueOnly"), at("view.hideTitlePage")},
				more: []home{at("view.showAll"), at("view.zoomIn")}},
			// the document's type, chosen once a script, under its More
			{title: "Window", homes: []home{at("view.fullscreen"), tool("set.typewriter"), flexAt("set.ribbon", -2), flexAt("set.theme", -1),
				tool("set.textSmaller"), tool("set.textLarger"), tool("set.font")},
				more: []home{at("view.documentType"), at("set.toolbar"), at("set.quickRow"), at("view.topRowAdd"), at("view.topRowReset")}},
		}},
		fixUpTab(),      // after an import until saved (contextual.go)
		titlePageTab(),  // while the cursor is in the title page
		previewTab(),    // while a preview is shown, last (the others' key tips stay)
		stripsTab(),     // while the stripboard is in front (stripstab.go)
		cardsTab(),      // while the cards are in front (cards_tab.go)
		charactersTab(), // while the Characters pane is in sight (characters_tab.go)
		sessionTab(),    // while the script is shared (session_tab.go)
		compareTab(),    // while Compare is in front (compare_tab.go)
		tableReadTab(),  // while the Table Read is in front (tableread_tab.go)
		moreTab(),       // a group's More tab, while its launcher has it open (ribbon_more.go)
	}
}
