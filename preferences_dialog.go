// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
)

// PreferencesDialog is the Preferences window. It shows only settings
// that do something: each one is read by the window, the editor or the
// Export dialog.
//
// Its shape (Joop, 2026-11-30: "looks a bit messy … make it less
// confusing"): the sections in a sidebar at the start (mirrored in a
// right-to-left interface, as the side panes are), each one calm page of
// settings in one pattern: the setting's name, a line saying what it
// does, its control at the end, aligned the same; a setting that only
// applies in some situations says when. A search field over it filters
// every section's settings (the palette's matching). A change applies at
// once; the interface's language too, the window rebuilt in it where it
// stands (language_live.go).
type PreferencesDialog struct {
	app *Application
	win fyne.Window // a window of its own, not an overlay on the editor
	// in the web version (one window): a dialog in the page instead
	dlg dialog.Dialog
	// host is where its messages show: its window, or the page's
	host     fyne.Window
	parent   fyne.Window
	settings *Settings

	sections []*prefSection
	current  int // the section shown; -1 while searching
	shown    int // the section shown before the search (back when it is emptied)
	// the sections: buttons in the sidebar, or on a narrow screen a list
	// over the page
	sideButtons []*widget.Button
	sectionPick *widget.Select
	narrow      bool
	search      *widget.Entry
	page        *container.Scroll
	// loading: the fields are being filled from the settings, not changed
	// by the writer (nothing is saved for it)
	loading bool
	// pending is a typed field's change, saved once the typing pauses
	pending *time.Timer
	// seen are the settings as the fields showed them when loaded or saved
	// last: what a change is told from
	seen map[string]any

	// Language
	uiLangSelect   *widget.Select // the interface's language (i18n.go): uiLangTags[i] for option i
	uiLangTags     []string       // "" first: the system's
	uiLangChanged  string         // the language chosen, until it is switched to
	languageSelect *widget.Select

	// Production
	roleSelect          *widget.Select // Writer or Production (role.go)
	styleSelect         *widget.Select // Flexible or Rigid (versions_style.go)
	sceneLettersSelect  *widget.Select
	revisionMarksSelect *widget.Select // the current revision's marks, or all issues'
	revisionHeaderEntry *widget.Entry  // a changed page's header
	revisionDateSelect  *widget.Select // its date's layout
	// Revision Order: Lexington's settings' RevisionOrder, not Accolade's
	// settings (preferences_more.go)
	revisionOrderSelect *widget.Select
	revisionOrderKeys   []string   // the order of option i
	revisionOrderLine   *bidiLabel // the chosen order's colours

	// Look & Keys
	themeSelect           *widget.Select
	variantSelect         *widget.Select // light or dark (theme-variant)
	themeModes            *bidiLabel     // what the chosen theme has: light and dark, or one
	lookSelect            *widget.Select // the header's rows or the ribbon
	toolbarVisibleCheck   *widget.Check
	statusbarVisibleCheck *widget.Check
	tipsCheck             *widget.Check  // the status bar's tips (tips.go)
	quickRowCheck         *widget.Check  // the ribbon's Quick row (quick.go)
	fontSelect            *widget.Select // the fonts the ribbon offers (fontOptions)
	fontValue             string         // the font setting fontSelect shows
	fontSizeEntry         *widget.Entry
	keysSelect            *widget.Select

	// Writing
	lineNumbersCheck       *widget.Check
	autoIndentCheck        *widget.Check
	autoCloseBracketsCheck *widget.Check
	suggestCheck           *widget.Check

	// Script & Pages
	scriptFormatSelect *widget.Select
	scriptFormatDesc   *bidiLabel
	removeFormatButton *widget.Button
	pageSummary        *bidiLabel // the page setup (Page Setup… sets it: pagesetup.go)
	exportFormatSelect *widget.Select
	exportDirEntry     *widget.Entry

	// Files & Sharing
	autoSaveCheck    *widget.Check
	autoSaveInterval *widget.Entry
	yourNameEntry    *widget.Entry
	libraryEntry     *widget.Entry            // the main library for citations (citations.go)
	frameEditors     map[string]*widget.Entry // the storyboard frames' programs, by kind (frames.go)

	// Scanned PDFs (preferences_more.go)
	ocrEngineLabel   *bidiLabel // tesseract's version, or the built-in OCR
	ocrLanguagesLine *bidiLabel // the languages it reads
	ocrCacheButton   *widget.Button
}

// prefSection is one page of Preferences.
type prefSection struct {
	id    string
	title string // English: shown through T
	icon  fyne.Resource
	rows  []*prefRow
}

// prefRow is one setting as Preferences shows it.
type prefRow struct {
	key   string   // the setting's (the tests find it by it)
	label string   // its name, English (shown through T)
	hint  string   // what it does, in a line, English
	words []string // other words the search finds it by, English
	// when it applies, if only in some situations, English ("" always)
	when    string
	control fyne.CanvasObject
	focus   fyne.Focusable // what takes the keyboard in it (the search's Enter)
	natural bool           // the control at its own width (a checkbox, a button), else the column's
	// hintObj is a hint kept up to date in hint's place (the theme's
	// modes); below goes under the row: its buttons, a summary
	hintObj fyne.CanvasObject
	below   fyne.CanvasObject
	box     fyne.CanvasObject
	off     bool // not in this version (the browser's): shown, said why, not to be changed
}

func NewPreferencesDialog(app *Application, parent fyne.Window) *PreferencesDialog {
	pd := &PreferencesDialog{
		app:      app,
		settings: GetSettings(),
		parent:   parent,
	}
	if app != nil && app.prefsSection > 0 {
		pd.current = app.prefsSection
	}
	content := pd.build()

	if inBrowser && parent != nil {
		pd.dlg = dialog.NewCustomWithoutButtons(T("Preferences"), content, parent)
		pd.dlg.Resize(fitDialog(parent, prefsWidth, prefsHeight))
		pd.host = parent
		return pd
	}
	pd.win = app.fyneApp.NewWindow(T("Preferences"))
	pd.win.SetOnClosed(func() {
		pd.flush()
		if app.prefs == pd {
			app.prefs = nil
		}
	})
	pd.win.SetContent(content)
	pd.keys()
	pd.win.Resize(fyne.NewSize(prefsWidth, prefsHeight))
	pd.win.CenterOnScreen()
	pd.host = pd.win
	return pd
}

// The window's size at first: the sidebar and a page of settings.
const (
	prefsWidth  = 780
	prefsHeight = 580
)

// build makes the fields, fills them from the settings, and lays the
// window's content out.
func (pd *PreferencesDialog) build() fyne.CanvasObject {
	pd.narrow = fyne.CurrentDevice().IsMobile()
	if inBrowser && pd.parent != nil && fitDialog(pd.parent, prefsWidth, prefsHeight).Width < 600 {
		pd.narrow = true
	}
	pd.createWidgets()
	pd.loadCurrentSettings()
	return pd.createContent()
}

func (pd *PreferencesDialog) createWidgets() {
	changed := func() { pd.changed() }
	onSelect := func(string) { pd.changed() }
	onCheck := func(bool) { pd.changed() }
	check := func() *widget.Check { return widget.NewCheck("", onCheck) }
	entry := func(place string) *widget.Entry {
		e := widget.NewEntry()
		e.SetPlaceHolder(place)
		e.OnChanged = func(string) { pd.typed() }
		e.OnSubmitted = func(string) { pd.changed() }
		return e
	}

	pd.uiLangTags = []string{""}
	sys := systemUILanguage()
	sysName := "English"
	for _, l := range uiLanguages() {
		if l.tag == sys {
			sysName = l.name
		}
	}
	langNames := []string{T("The system's (%s)", sysName)}
	for _, l := range uiLanguages() {
		pd.uiLangTags = append(pd.uiLangTags, l.tag)
		langNames = append(langNames, uiLanguageName(l))
	}
	pd.uiLangSelect = widget.NewSelect(langNames, onSelect)
	pd.languageSelect = widget.NewSelect(nil, onSelect)
	pd.offerLanguages()

	pd.roleSelect = widget.NewSelect(trAll(roleLabels), onSelect)
	pd.styleSelect = widget.NewSelect(trAll(styleLabels), onSelect)
	pd.sceneLettersSelect = widget.NewSelect(trAll(sceneLetterings), onSelect)
	pd.revisionMarksSelect = widget.NewSelect(trAll(revisionMarkChoices), onSelect)
	pd.revisionHeaderEntry = entry(lex.DefaultRevisionHeader)
	var dates []string
	for _, d := range revisionDates {
		dates = append(dates, d.label)
	}
	pd.revisionDateSelect = widget.NewSelect(trAll(dates), onSelect)
	pd.revisionOrderSelect = widget.NewSelect(nil, func(string) { pd.revisionOrderChosen() })
	pd.revisionOrderLine = hint("")
	pd.newOCRWidgets()

	pd.themeSelect = widget.NewSelect(trAll(themeLabels()), func(string) { pd.showThemeModes(); pd.changed() })
	pd.variantSelect = widget.NewSelect(trAll(choiceLabels(themeVariantChoices)), onSelect)
	pd.themeModes = hint("")
	pd.lookSelect = widget.NewSelect(trAll(lookChoices), onSelect)
	pd.toolbarVisibleCheck = check()
	pd.statusbarVisibleCheck = check()
	pd.tipsCheck = check()
	pd.quickRowCheck = check()
	pd.fontSelect = widget.NewSelect(nil, func(label string) {
		label = fromUI(label)
		for _, c := range fontOptions(pd.fontValue) {
			if c[1] == label {
				pd.fontValue = c[0]
			}
		}
		pd.changed()
	})
	pd.fontSizeEntry = entry("12")
	pd.keysSelect = widget.NewSelect(trAll([]string{"standard", "vim", "helix"}), onSelect)

	pd.lineNumbersCheck = check()
	pd.autoIndentCheck = check()
	pd.autoCloseBracketsCheck = check()
	pd.suggestCheck = check()

	pd.scriptFormatDesc = hint("")
	pd.scriptFormatSelect = newScriptFormatSelect(machineLex, pd.scriptFormatDesc, func(string) { pd.showFormatButtons(); changed() })
	pd.pageSummary = hint("")
	pd.exportFormatSelect = widget.NewSelect(trAll(exportFormats), onSelect)
	pd.exportDirEntry = entry(T("Choose export directory..."))

	pd.autoSaveCheck = check()
	pd.autoSaveInterval = entry("30")
	pd.yourNameEntry = entry(os.Getenv("USER"))
	pd.libraryEntry = entry(T("~/Zotero/library.json"))
	pd.frameEditors = map[string]*widget.Entry{}
	for _, kind := range frameToolOrder {
		t := frameTools[kind]
		e := entry("")
		if !inBrowser {
			if _, how := foundTool(kind); how != "" {
				e.SetPlaceHolder(t.name + ": " + how)
			} else {
				e.SetPlaceHolder(T("%s (not found)", t.name))
			}
		}
		pd.frameEditors[kind] = e
	}
}

// makeSections are Preferences' pages and their settings, in order.
func (pd *PreferencesDialog) makeSections() []*prefSection {
	browse := widget.NewButton(T("Browse..."), func() {
		dialog.ShowFolderOpen(func(folder fyne.ListableURI, err error) {
			if err == nil && folder != nil {
				pd.exportDirEntry.SetText(folder.Path())
				pd.changed()
			}
		}, pd.host)
	})
	fontFile := widget.NewButton(T("Choose File…"), func() {
		chooseFileIn(pd.host, fontExtensions, func(p string) { pd.showFont(p); pd.changed() })
	})
	libraryFile := widget.NewButton(T("Choose File…"), func() {
		chooseFileIn(pd.host, []string{".json", ".bib"}, func(p string) { pd.libraryEntry.SetText(p); pd.changed() })
	})
	pageSetup := widget.NewButtonWithIcon(T("Page Setup…"), theme.DocumentIcon(), pd.openPageSetup)
	colours := widget.NewButtonWithIcon(T("Customize Colours…"), theme.ColorPaletteIcon(), pd.customizeTheme)
	formatButtons := container.NewVBox(
		hbox(widget.NewButton(T("Edit Format…"), pd.editFormat),
			widget.NewButton(T("New Format from This…"), pd.newFormat), pd.formatRemoveButton()),
		hbox(widget.NewButton(T("Edit Lexington Settings…"), pd.editLexington), pd.addSettingsButton()))

	// the storyboard frames' programs: an entry each, under the row
	frames := container.NewVBox()
	for _, kind := range frameToolOrder {
		frames.Add(labelled(T(frameKindLabel[kind])+":", pd.frameEditors[kind]))
	}
	frames.Add(hint(T("A command line; {file} is where the frame's file goes (else at the end). Empty: the program found on PATH or as a Flatpak.")))

	desktopOnly := "" // what only the desktop app has, said in the browser
	if inBrowser {
		desktopOnly = TL("In the desktop app, not in the browser")
	}
	production := TL("Applies in the Production role")

	return []*prefSection{
		{id: "writing", title: TL("Writing"), icon: theme.DocumentCreateIcon(), rows: []*prefRow{
			{key: "show-line-numbers", label: TL("Show line numbers"), hint: TL("A number before each line, in the margin"),
				control: pd.lineNumbersCheck, natural: true},
			{key: "auto-indent", label: TL("Format the line on Enter"), hint: TL("Capitals for scene headings and transitions"),
				words: []string{"indent", "capitals", "auto"}, control: pd.autoIndentCheck, natural: true},
			{key: "auto-close-brackets", label: TL("Close brackets as you type"), hint: TL("Typing ( or [ puts in its closing one"),
				words: []string{"parenthesis", "auto"}, control: pd.autoCloseBracketsCheck, natural: true},
			{key: suggestPref, label: TL("Suggest from the source"), hint: TL("Lines, action and headings while you write; Tab takes them"),
				when: TL("When the script adapts a story (View > Source)"), words: []string{"adapting", "adaptation", "complete"},
				control: pd.suggestCheck, natural: true},
		}},
		{id: "script", title: TL("Script & Pages"), icon: theme.FileTextIcon(), rows: []*prefRow{
			{key: "script-format", label: TL("Script format"), hint: TL("How the editor and the exports lay the script out"),
				words:   []string{"screenplay", "stage play", "lexington", "format"},
				control: pd.scriptFormatSelect, below: container.NewVBox(pd.scriptFormatDesc, formatButtons)},
			{key: pageSetupPref, label: TL("Page Setup"), hint: TL("How Export, Print and Preview PDF lay the page out"),
				// (the Page tab's words too: someone looking here finds the button)
				words: []string{"paper", "margins", "a4", "letter", "pdf", "print", "title page", "scene numbers", "continued", "more", "cont'd",
					TL("page breaks"), "colours", "colors", "revision marks", "header", "footer", "dual dialogue", "translation", "template"}, control: pageSetup, focus: pageSetup, natural: true, below: pd.pageSummary},
			{key: "export-format", label: TL("Export format"), hint: TL("The Export dialog starts with these"),
				control: pd.exportFormatSelect},
			{key: "export-directory", label: TL("Export directory"), hint: TL("The Export dialog starts with these"),
				words: []string{"folder"}, control: border(nil, nil, nil, browse, pd.exportDirEntry), focus: pd.exportDirEntry},
		}},
		{id: "production", title: TL("Versions & Production"), icon: productionIcon, rows: []*prefRow{
			{key: revisionStylePref, label: TL("Versions style:"), hintObj: container.NewVBox(hint(T(styleLines[0])), hint(T(styleLines[1]))),
				words: []string{"versions", "flexible", "rigid", "final draft", "revisions", "lock pages", "track changes", "sent out"}, control: pd.styleSelect},
			{key: rolePref, label: TL("I am working as:"), hint: TL("Writer puts production away: its menu, pane, ribbon tab and settings"),
				words: []string{"role", "writer", "production"}, control: pd.roleSelect},
			{key: sceneNumberStylePref, label: TL("A new scene's number:"), hint: TL("A scene written between 10 and 11, once the numbers are locked"),
				when: production, words: []string{"scene numbers", "lock", "10A"}, control: pd.sceneLettersSelect},
			{key: revisionMarksPref, label: TL("Revision marks since:"), hint: TL("The changed lines once issued: in the margin, and as * in the PDF"),
				when: production, words: []string{"revisions", "issue", "asterisk"}, control: pd.revisionMarksSelect},
			{key: revisionHeaderPref, label: TL("Revised page header:"), hint: TL("{set} is the revision's colour, {date} its date; \"-\" prints none"),
				when: production, words: []string{"revisions", "colour", "color"}, control: pd.revisionHeaderEntry},
			{key: revisionDatePref, label: TL("Its date:"), hint: TL("How the revised page header writes the date"),
				when: production, words: []string{"revisions", "date"}, control: pd.revisionDateSelect},
			{key: revisionOrderRow, label: TL("Revision Order"), hintObj: pd.revisionOrderLine,
				when: production, words: []string{"revisions", "colours", "colors", "wga", "bbc", "issue"}, control: pd.revisionOrderSelect},
		}},
		{id: "look", title: TL("Look & Keys"), icon: theme.ColorPaletteIcon(), rows: []*prefRow{
			{key: "theme", label: TL("Theme:"), hint: TL("The colours of the window, the panes and the page"),
				words: []string{"colours", "colors", "appearance"}, control: container.NewVBox(pd.themeSelect, colours), focus: pd.themeSelect},
			{key: themeVariantPref, label: TL("Light or dark:"), hintObj: pd.themeModes, words: []string{"dark mode", "light", "night"},
				control: pd.variantSelect},
			{key: lookPref, label: TL("Look:"), hint: TL("The menu bar and toolbar, or tabs of large buttons (F10 shows their keys)"),
				words: []string{"ribbon", "menus", "toolbar"}, control: pd.lookSelect},
			{key: "toolbar-visible", label: TL("Show toolbar"), hint: TL("The rows of buttons over the script"),
				control: pd.toolbarVisibleCheck, natural: true},
			{key: "statusbar-visible", label: TL("Show status bar"), hint: TL("Messages, the element and the counts under the script"),
				control: pd.statusbarVisibleCheck, natural: true},
			{key: tipsPref, label: TL("Tips"), hint: TL("Tips in the status bar, now and then"),
				control: pd.tipsCheck, natural: true},
			{key: quickRowPref, label: TL("Quick row"), hint: TL("The Quick tab's commands as small buttons under the ribbon"),
				when: TL("On the desktop, with the Ribbon look"), words: []string{"quick access", "ribbon", "fixed"},
				control: pd.quickRowCheck, natural: true},
			{key: "font-family", label: TL("Font:"), hint: TL("The script's font in the editor; a font file of your own too"),
				words: []string{"typeface", "courier"}, control: container.NewVBox(pd.fontSelect, fontFile), focus: pd.fontSelect},
			{key: "font-size", label: TL("Font size"), hint: TL("The editor's text, in points"),
				words: []string{"zoom", "bigger", "smaller"}, control: pd.fontSizeEntry},
			{key: "editor-keys", label: TL("Editor keys"), hint: TL("Standard, or vim's and helix's modes (Escape for normal mode)"),
				words: []string{"vim", "helix", "keyboard", "modal"}, control: pd.keysSelect},
		}},
		{id: "language", title: TL("Language"), icon: globeIcon, rows: []*prefRow{
			{key: uiLanguagePref, label: TL("Interface Language"), hint: TL("Accolade's menus, buttons and messages; a draft one was machine-translated"),
				words: []string{"interface", "language", "translation", "locale"}, control: pd.uiLangSelect},
			{key: "script-language", label: TL("Language of new scripts"), hint: TL("Its scene headings (INT./EXT., EN./EKST.…); a file named scene.eo.fountain says its own"),
				words: []string{"script language", "scene headings"}, control: pd.languageSelect},
		}},
		{id: "files", title: TL("Files & Sharing"), icon: theme.FolderIcon(), rows: []*prefRow{
			{key: "auto-save", label: TL("Auto-save documents"), hint: TL("Saves by itself while you write, once there is a file"),
				words: []string{"autosave", "save"}, control: pd.autoSaveCheck, natural: true},
			{key: "auto-save-interval", label: TL("Auto-save interval (seconds):"), hint: TL("How long between two saves"),
				words: []string{"autosave", "save"}, control: pd.autoSaveInterval},
			{key: "your-name", label: TL("Your name:"), hint: TL("What the others see by your changes when you share a script."),
				words: []string{"collaboration", "share", "writing together", "author"}, control: pd.yourNameEntry},
			{key: citeLibraryPref, label: TL("Main library:"), hint: TL("What [@key] cites from when a Markdown document names no library"),
				when: desktopOnly, off: inBrowser, words: []string{"citations", "bibliography", "zotero", "bibtex", "csl"},
				control: border(nil, nil, nil, libraryFile, pd.libraryEntry), focus: pd.libraryEntry},
			{key: "frame-editors", label: TL("Storyboard Frames"), hint: TL("The programs Edit Frame in… opens a frame in"),
				when: desktopOnly, off: inBrowser, words: []string{"inkscape", "krita", "glaxnimate", "synfig", "storyboard"},
				control: layout.NewSpacer(), natural: true, below: frames, focus: pd.frameEditors[frameToolOrder[0]]},
		}},
		{id: "ocr", title: TL("Scanned PDFs"), icon: theme.FileImageIcon(), rows: []*prefRow{
			{key: ocrEngineRow, label: TL("Text recognition (OCR)"),
				hint: TL("Reads a scanned PDF's pages; for each scan it asks the language, offering the file name's (script.he.pdf) or that of new scripts first"),
				when: desktopOnly, off: inBrowser, words: []string{"ocr", "tesseract", "scan", "language"},
				control: pd.ocrEngineLabel, natural: true, below: pd.ocrLanguagesLine},
			{key: ocrCacheRow, label: TL("Pages read with OCR"), hint: TL("Kept so a scan reads quickly the next time: up to 200 MB, the oldest go first"),
				when: desktopOnly, off: inBrowser, words: []string{"ocr", "cache", "clear", "scan"},
				control: pd.ocrCacheButton, focus: pd.ocrCacheButton, natural: true, below: ocrCacheFolder()},
		}},
	}
}

func (pd *PreferencesDialog) createContent() fyne.CanvasObject {
	pd.sections = pd.makeSections()
	for _, s := range pd.sections {
		for _, r := range s.rows {
			r.box = pd.rowBox(r)
		}
	}
	pd.current = min(max(pd.current, 0), len(pd.sections)-1)
	pd.shown = pd.current

	pd.search = widget.NewEntry()
	pd.search.SetPlaceHolder(T("Search settings"))
	pd.search.ActionItem = widget.NewIcon(theme.SearchIcon())
	fyne.SetAccessibleLabel(pd.search, T("Search settings"))
	pd.search.OnChanged = func(string) { pd.filter() }
	pd.search.OnSubmitted = func(string) { pd.focusFirstFound() }

	pd.page = container.NewVScroll(layout.NewSpacer())

	var titles []string
	pd.sideButtons = nil
	for i, s := range pd.sections {
		titles = append(titles, T(s.title))
		b := widget.NewButtonWithIcon(T(s.title), s.icon, func() { pd.showSection(i) })
		b.Alignment = widget.ButtonAlignLeading
		b.IconPlacement = widget.ButtonIconLeadingText
		if rtl() {
			b.Alignment = widget.ButtonAlignTrailing
			b.IconPlacement = widget.ButtonIconTrailingText
		}
		pd.sideButtons = append(pd.sideButtons, b)
	}
	var body fyne.CanvasObject
	top := fyne.CanvasObject(pd.search)
	if pd.narrow {
		// a phone, a narrow page: the sections as a list over the page
		pd.sectionPick = widget.NewSelect(titles, func(string) {
			if i := pd.sectionPick.SelectedIndex(); i >= 0 && i != pd.current {
				pd.showSection(i)
			}
		})
		fyne.SetAccessibleLabel(pd.sectionPick, T("Preferences"))
		top = container.NewVBox(pd.search, pd.sectionPick)
		body = pd.page
	} else {
		var side []fyne.CanvasObject
		for _, b := range pd.sideButtons {
			side = append(side, b)
		}
		sidebar := border(nil, nil, nil, widget.NewSeparator(), container.NewVBox(side...))
		body = border(nil, nil, sidebar, nil, pd.page)
	}
	pd.showSection(pd.current)

	// below the page, which scrolls: the buttons never cover a setting
	buttons := hbox(
		widget.NewButton(T("Reset to Defaults"), pd.resetToDefaults),
		layout.NewSpacer(),
		widget.NewButton(T("Close"), pd.close),
	)
	return border(container.NewVBox(top, widget.NewSeparator()), container.NewVBox(widget.NewSeparator(), buttons), nil, nil, body)
}

// rowBox is a setting's row: its name, the line on what it does and when
// it applies at the start, its control at the end; what goes under it
// under them.
func (pd *PreferencesDialog) rowBox(r *prefRow) fyne.CanvasObject {
	name := strings.TrimRight(T(r.label), ":：: ")
	title := wrappedLabelWithStyle(name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	texts := []fyne.CanvasObject{title}
	switch {
	case r.hintObj != nil:
		texts = append(texts, r.hintObj)
	case r.hint != "":
		texts = append(texts, hint(T(r.hint)))
	}
	if r.when != "" {
		when := hint(T(r.when))
		when.TextStyle.Italic = true
		texts = append(texts, when)
	}
	if r.focus == nil {
		if f, ok := r.control.(fyne.Focusable); ok {
			r.focus = f
		}
	}
	if o, ok := r.focus.(fyne.CanvasObject); ok {
		fyne.SetAccessibleLabel(o, name)
	}
	if r.off {
		disableAll(r.control)
		disableAll(r.below)
	}
	row := container.New(rtlLayout(&prefRowLayout{natural: r.natural}),
		container.New(layout.NewCustomPaddedVBoxLayout(-theme.InnerPadding()), texts...), r.control) // the line close under the name
	if r.below == nil {
		return row
	}
	return container.NewVBox(row, r.below)
}

// disableAll disables the fields and buttons in o.
func disableAll(o fyne.CanvasObject) {
	switch v := o.(type) {
	case fyne.Disableable:
		v.Disable()
	case *fyne.Container:
		for _, c := range v.Objects {
			disableAll(c)
		}
	}
}

// prefRowLayout lays a setting's row out: the texts at the start, the
// control at the end (the column's width, or its own); on a narrow page
// the control under the texts.
type prefRowLayout struct {
	natural bool
	width   float32 // as laid out last
}

// prefControlWidth is the controls' column, at most.
const prefControlWidth = 250

func (l *prefRowLayout) stacked() bool { return l.width > 0 && l.width < 460 }

func (l *prefRowLayout) controlWidth(c fyne.Size, width float32) float32 {
	if l.natural {
		return c.Width
	}
	return max(c.Width, min(prefControlWidth, width*0.45))
}

func (l *prefRowLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	t, c := objs[0].MinSize(), objs[1].MinSize()
	if l.stacked() {
		return fyne.NewSize(max(t.Width, c.Width), t.Height+theme.Padding()+c.Height)
	}
	return fyne.NewSize(max(t.Width, c.Width), max(t.Height, c.Height))
}

func (l *prefRowLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	l.width = size.Width
	text, control := objs[0], objs[1]
	c := control.MinSize()
	if l.stacked() {
		text.Resize(fyne.NewSize(size.Width, text.MinSize().Height))
		text.Move(fyne.NewPos(0, 0))
		h := text.MinSize().Height
		text.Resize(fyne.NewSize(size.Width, h))
		cw := min(size.Width, l.controlWidth(c, size.Width))
		control.Resize(fyne.NewSize(cw, c.Height))
		control.Move(fyne.NewPos(0, h+theme.Padding()))
		return
	}
	cw := l.controlWidth(c, size.Width)
	tw := max(size.Width-cw-2*theme.Padding(), 0)
	text.Resize(fyne.NewSize(tw, text.MinSize().Height))
	text.Resize(fyne.NewSize(tw, text.MinSize().Height)) // its height at its width now
	text.Move(fyne.NewPos(0, 0))
	control.Resize(fyne.NewSize(cw, c.Height))
	control.Move(fyne.NewPos(size.Width-cw, 0))
}

// sectionPage is a section's page: its title, its settings.
func (pd *PreferencesDialog) sectionPage(s *prefSection) fyne.CanvasObject {
	return container.NewPadded(container.NewVBox(pd.pageHead(T(s.title)), pd.rowsBox(s.rows)))
}

func (pd *PreferencesDialog) pageHead(title string) fyne.CanvasObject {
	head := wrappedLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	head.SizeName = theme.SizeNameSubHeadingText
	return head
}

// rowsBox is rows one under another, a line between two.
func (pd *PreferencesDialog) rowsBox(rows []*prefRow) fyne.CanvasObject {
	box := container.NewVBox()
	for i, r := range rows {
		if i > 0 {
			box.Add(widget.NewSeparator())
		}
		box.Add(r.box)
	}
	return box
}

// showSection shows section i's page.
func (pd *PreferencesDialog) showSection(i int) {
	if i < 0 || i >= len(pd.sections) {
		return
	}
	pd.current, pd.shown = i, i
	if pd.app != nil {
		pd.app.prefsSection = i
	}
	if pd.search != nil && pd.search.Text != "" {
		on := pd.search.OnChanged
		pd.search.OnChanged = nil
		pd.search.SetText("")
		pd.search.OnChanged = on
	}
	pd.markSection()
	if pd.sections[i].id == "ocr" {
		pd.showOCRCache() // read since, or cleared
	}
	pd.setPage(pd.sectionPage(pd.sections[i]))
}

// markSection marks the section shown in the sidebar (none while
// searching).
func (pd *PreferencesDialog) markSection() {
	for k, b := range pd.sideButtons {
		imp := widget.LowImportance
		if k == pd.current {
			imp = widget.MediumImportance
		}
		if b.Importance != imp {
			b.Importance = imp
			b.Refresh()
		}
	}
	if p := pd.sectionPick; p != nil && pd.current >= 0 && p.SelectedIndex() != pd.current {
		p.SetSelectedIndex(pd.current)
	}
}

func (pd *PreferencesDialog) setPage(o fyne.CanvasObject) {
	pd.page.Content = o
	pd.page.Refresh()
	pd.page.ScrollToTop()
}

// sectionByID is the index of the section with id (-1 none).
func (pd *PreferencesDialog) sectionByID(id string) int {
	return slices.IndexFunc(pd.sections, func(s *prefSection) bool { return s.id == id })
}

// row is the setting key's row (nil if none).
func (pd *PreferencesDialog) row(key string) *prefRow {
	for _, s := range pd.sections {
		for _, r := range s.rows {
			if r.key == key {
				return r
			}
		}
	}
	return nil
}

// matches reports whether the row is found by query: its name (as shown
// and in English) or one of its words, as the palette matches (fuzzy); its
// line, its when and its section's title by the query in them.
func (r *prefRow) matches(query string, section *prefSection) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	for _, s := range []string{T(r.label), r.label} {
		if fuzzyScore(q, strings.TrimRight(s, ":：")) >= prefFuzzyEnough {
			return true
		}
	}
	for _, w := range r.words {
		if fuzzyScore(q, w) >= prefFuzzyEnough {
			return true
		}
	}
	for _, s := range []string{r.hint, r.when, section.title} {
		if s != "" && (strings.Contains(strings.ToLower(T(s)), q) || strings.Contains(strings.ToLower(s), q)) {
			return true
		}
	}
	return false
}

// prefFuzzyEnough is the palette's score a name must reach: its letters in
// order and mostly at words' starts, not scattered over it.
const prefFuzzyEnough = 150

// found are the rows the search finds, by section.
func (pd *PreferencesDialog) found(query string) [][]*prefRow {
	out := make([][]*prefRow, len(pd.sections))
	for i, s := range pd.sections {
		for _, r := range s.rows {
			if r.matches(query, s) {
				out[i] = append(out[i], r)
			}
		}
	}
	return out
}

// filter shows the settings the search finds, every section's, under
// their sections' titles; the section shown before once it is empty.
func (pd *PreferencesDialog) filter() {
	q := strings.TrimSpace(pd.search.Text)
	if q == "" {
		pd.showSection(pd.shown)
		return
	}
	pd.current = -1
	pd.markSection()
	box := container.NewVBox()
	for i, rows := range pd.found(q) {
		if len(rows) == 0 {
			continue
		}
		box.Add(pd.pageHead(T(pd.sections[i].title)))
		box.Add(pd.rowsBox(rows))
	}
	if len(box.Objects) == 0 {
		box.Add(hint(T("No setting matches.")))
	}
	pd.setPage(container.NewPadded(box))
}

// focusFirstFound puts the keyboard in the first setting found (Enter in
// the search).
func (pd *PreferencesDialog) focusFirstFound() {
	if pd.win == nil {
		return
	}
	for _, rows := range pd.found(pd.search.Text) {
		for _, r := range rows {
			if r.focus != nil && !r.off {
				pd.win.Canvas().Focus(r.focus)
				return
			}
		}
	}
}

// lookChoices are the header's looks, as Preferences names them.
var lookChoices = []string{TL("Menus"), TL("Ribbon")}

func labelled(label string, o fyne.CanvasObject) fyne.CanvasObject {
	return labelledWith(label, o, nil)
}

// labelledWith is a field with its label before it and trailing (a button)
// after it; screen readers call the field by the label.
func labelledWith(label string, o, trailing fyne.CanvasObject) fyne.CanvasObject {
	fyne.SetAccessibleLabel(o, strings.TrimSuffix(strings.TrimSpace(label), ":"))
	return border(nil, nil, bidiText(label), trailing, o)
}

// hint is a quiet line of explanation under a setting.
func hint(text string) *bidiLabel {
	l := wrappedLabel(text)
	l.Importance = widget.LowImportance
	return l
}

// frameKindLabel is a frame kind as Preferences names it.
var frameKindLabel = map[string]string{"svg": "SVG", "raster": TL("PNG, .kra"), "lottie": TL("Lottie (.json)"), "sif": TL("Synfig (.sif)")}

func (pd *PreferencesDialog) loadCurrentSettings() { pd.loadFrom(pd.settings) }

// loadFrom shows the settings of s in the window (nothing saved for it).
func (pd *PreferencesDialog) loadFrom(s *Settings) {
	pd.loading = true
	defer func() { pd.loading = false }()
	pd.uiLangSelect.SetSelectedIndex(max(slices.Index(pd.uiLangTags, s.GetString(uiLanguagePref)), 0))
	pd.roleSelect.SetSelected(T(roleLabel(s.GetString(rolePref))))
	pd.styleSelect.SetSelected(T(styleLabel(s.GetString(revisionStylePref))))
	pd.themeSelect.SetSelected(T(themeLabel(s.GetString("theme"))))
	pd.variantSelect.SetSelected(T(choiceLabel(themeVariantChoices, s.GetString(themeVariantPref))))
	pd.lookSelect.SetSelected(T(lookChoices[0]))
	if s.GetString(lookPref) == "ribbon" {
		pd.lookSelect.SetSelected(T(lookChoices[1]))
	}
	pd.toolbarVisibleCheck.SetChecked(s.GetBoolean("toolbar-visible"))
	pd.statusbarVisibleCheck.SetChecked(s.GetBoolean("statusbar-visible"))
	pd.tipsCheck.SetChecked(s.GetBoolean(tipsPref))
	pd.quickRowCheck.SetChecked(s.GetBoolean(quickRowPref))
	pd.autoSaveCheck.SetChecked(s.GetBoolean("auto-save"))
	pd.autoSaveInterval.SetText(strconv.Itoa(s.GetInt("auto-save-interval")))

	pd.showFont(s.GetString("font-family"))
	pd.fontSizeEntry.SetText(strconv.Itoa(s.GetInt("font-size")))
	pd.lineNumbersCheck.SetChecked(s.GetBoolean("show-line-numbers"))
	for kind, e := range pd.frameEditors {
		e.SetText(s.GetString(frameTools[kind].pref))
	}
	pd.autoIndentCheck.SetChecked(s.GetBoolean("auto-indent"))
	pd.autoCloseBracketsCheck.SetChecked(s.GetBoolean("auto-close-brackets"))
	pd.keysSelect.SetSelected(T((&MainWindow{settings: s}).editorKeys()))

	machineLex().selectFormat(pd.scriptFormatSelect, s.GetString("script-format"))
	selectOption(pd.languageSelect, s.GetString("script-language"), scriptLanguages())
	pd.exportFormatSelect.SetSelected(T(exportFormatLabel(s.GetString("export-format"))))
	pd.exportDirEntry.SetText(s.GetString("export-directory"))
	pd.libraryEntry.SetText(s.GetString(citeLibraryPref))
	pd.yourNameEntry.SetText(s.GetString("your-name"))
	pd.showPageSetup()
	pd.suggestCheck.SetChecked(s.GetBoolean(suggestPref))
	pd.sceneLettersSelect.SetSelected(T(sceneLettering(lex.ParseNumberStyle(s.GetString(sceneNumberStylePref)))))
	pd.revisionMarksSelect.SetSelected(T(revisionMarkChoices[0]))
	if s.GetString(revisionMarksPref) == "all" {
		pd.revisionMarksSelect.SetSelected(T(revisionMarkChoices[1]))
	}
	pd.revisionHeaderEntry.SetText(s.GetString(revisionHeaderPref))
	pd.offerRevisionOrders()
	pd.revisionDateSelect.SetSelected(T(revisionDates[0].label))
	for _, d := range revisionDates {
		if d.layout == s.GetString(revisionDatePref) {
			pd.revisionDateSelect.SetSelected(T(d.label))
		}
	}
	pd.seen = pd.fields()
}

// writeFields writes every field's setting, as it shows, into s.
func (pd *PreferencesDialog) writeFields(s *Settings) {
	if i := pd.uiLangSelect.SelectedIndex(); i >= 0 && i < len(pd.uiLangTags) {
		s.SetString(uiLanguagePref, pd.uiLangTags[i])
	}
	for kind, e := range pd.frameEditors {
		s.SetString(frameTools[kind].pref, strings.TrimSpace(e.Text))
	}
	if fromUI(pd.styleSelect.Selected) != "" {
		s.SetString(revisionStylePref, styleOfLabel(fromUI(pd.styleSelect.Selected)))
	}
	if fromUI(pd.roleSelect.Selected) != "" {
		s.SetString(rolePref, roleOfLabel(fromUI(pd.roleSelect.Selected)))
	}
	if fromUI(pd.variantSelect.Selected) != "" {
		s.SetString(themeVariantPref, choiceID(themeVariantChoices, fromUI(pd.variantSelect.Selected)))
	}
	if fromUI(pd.themeSelect.Selected) != "" {
		s.SetString("theme", themeIDOf(fromUI(pd.themeSelect.Selected)))
	}
	s.SetString(lookPref, "menus")
	if fromUI(pd.lookSelect.Selected) == lookChoices[1] {
		s.SetString(lookPref, "ribbon")
	}
	s.SetBoolean("toolbar-visible", pd.toolbarVisibleCheck.Checked)
	s.SetBoolean("statusbar-visible", pd.statusbarVisibleCheck.Checked)
	s.SetBoolean(tipsPref, pd.tipsCheck.Checked)
	s.SetBoolean(quickRowPref, pd.quickRowCheck.Checked)
	s.SetBoolean("auto-save", pd.autoSaveCheck.Checked)
	if interval, err := strconv.Atoi(strings.TrimSpace(pd.autoSaveInterval.Text)); err == nil && interval > 0 {
		s.SetInt("auto-save-interval", interval)
	}

	s.SetString("font-family", pd.fontValue)
	if size, err := strconv.Atoi(strings.TrimSpace(pd.fontSizeEntry.Text)); err == nil && size > 0 {
		s.SetInt("font-size", size)
	}
	s.SetBoolean("show-line-numbers", pd.lineNumbersCheck.Checked)
	s.SetBoolean("auto-indent", pd.autoIndentCheck.Checked)
	s.SetBoolean("auto-close-brackets", pd.autoCloseBracketsCheck.Checked)
	if fromUI(pd.keysSelect.Selected) != "" {
		s.SetString("editor-keys", fromUI(pd.keysSelect.Selected))
		s.SetBoolean("vim-mode", false) // the older setting
	}

	s.SetString("script-format", machineLex().selectedFormat(pd.scriptFormatSelect))
	if l := fromUI(pd.languageSelect.Selected); l != "" && l != moreVariants {
		s.SetString("script-language", l)
	}
	s.SetString("export-format", exportFormatLabel(fromUI(pd.exportFormatSelect.Selected)))
	s.SetString("export-directory", pd.exportDirEntry.Text)
	s.SetString(citeLibraryPref, strings.TrimSpace(pd.libraryEntry.Text))
	s.SetString("your-name", strings.TrimSpace(pd.yourNameEntry.Text))
	s.SetBoolean(suggestPref, pd.suggestCheck.Checked)
	s.SetString(sceneNumberStylePref, letteringStyle(fromUI(pd.sceneLettersSelect.Selected)).String())
	marks := "last"
	if fromUI(pd.revisionMarksSelect.Selected) == revisionMarkChoices[1] {
		marks = "all"
	}
	s.SetString(revisionMarksPref, marks)
	s.SetString(revisionHeaderPref, strings.TrimSpace(pd.revisionHeaderEntry.Text))
	for _, d := range revisionDates {
		if d.label == fromUI(pd.revisionDateSelect.Selected) {
			s.SetString(revisionDatePref, d.layout)
		}
	}
}

// saveSettings saves every field's setting as it shows.
func (pd *PreferencesDialog) saveSettings() {
	before := pd.sideValues()
	pd.writeFields(pd.settings)
	pd.seen = pd.fields()
	pd.written(before)
}

// saveChanged saves the settings whose fields changed since they were
// shown or saved last, and only those: one changed on the ribbon since
// keeps its value.
func (pd *PreferencesDialog) saveChanged() {
	before := pd.sideValues()
	now := pd.fields()
	for k, v := range now {
		if !reflect.DeepEqual(v, pd.seen[k]) {
			pd.settings.set(k, v)
		}
	}
	pd.seen = now
	pd.written(before)
}

// fields are the settings as the fields show them.
func (pd *PreferencesDialog) fields() map[string]any {
	s := &Settings{data: map[string]any{}}
	pd.writeFields(s)
	return s.data
}

// sideValues are the settings that do more than be read, before a save.
func (pd *PreferencesDialog) sideValues() [2]string {
	return [2]string{pd.settings.GetString(uiLanguagePref), pd.settings.GetString("script-language")}
}

// written does what the settings saved do beyond being read, and saves
// them: the theme given to Fyne, a script language for New, the
// interface's language to switch to (commit).
func (pd *PreferencesDialog) written(before [2]string) {
	s := pd.settings
	if l := s.GetString(uiLanguagePref); l != before[0] && uiLanguageFor(l) != uiLanguage() {
		pd.uiLangChanged = uiLanguageFor(l)
	}
	if l := s.GetString("script-language"); l != before[1] && pd.app != nil {
		for _, w := range pd.app.windows {
			w.newLanguage = l // New's next, as New in: (window.go)
		}
	}
	if pd.app != nil {
		pd.app.setColorScheme(s.GetString("theme"))
	}
	s.Save()
}

// changed is a field changed by the writer: saved and applied at once.
func (pd *PreferencesDialog) changed() {
	if pd.loading {
		return
	}
	pd.commit()
}

// typed is a text field typed in: saved and applied once the typing
// pauses (a font size of 1 on the way to 14 is not shown), or on Enter.
func (pd *PreferencesDialog) typed() {
	if pd.loading {
		return
	}
	if pd.pending != nil {
		pd.pending.Stop()
	}
	pd.pending = time.AfterFunc(prefsTypingPause, func() { uiDo(pd.flush) })
}

// prefsTypingPause is how long a typed field waits before it applies.
const prefsTypingPause = 700 * time.Millisecond

// flush applies a typed change still waiting.
func (pd *PreferencesDialog) flush() {
	if pd.pending == nil {
		return
	}
	pd.pending.Stop()
	pd.pending = nil
	pd.commit()
}

// commit saves the fields and applies them to every window; a language
// chosen, the windows and Preferences are rebuilt in it.
func (pd *PreferencesDialog) commit() { pd.commitWith(pd.saveChanged) }

// commitWith saves as save does, then applies.
func (pd *PreferencesDialog) commitWith(save func()) {
	if pd.pending != nil {
		pd.pending.Stop()
		pd.pending = nil
	}
	var windows []*MainWindow
	if pd.app != nil {
		windows = pd.app.windows
	}
	before := make([]any, len(windows))
	for i, w := range windows {
		before[i] = w.printedLayout()
	}
	save()
	if pd.app == nil {
		return
	}
	pd.app.applySettingsToWindows()
	for i, w := range windows {
		if !reflect.DeepEqual(before[i], w.printedLayout()) {
			w.pagesAgain() // a preview's pages follow a change in how the page prints
		}
	}
	pd.showPageSetup()
	if tag := pd.uiLangChanged; tag != "" {
		pd.uiLangChanged = ""
		pd.app.switchLanguage(tag)
	}
}

// formatRemoveButton removes one's own format, or one's changes to a
// built-in one.
func (pd *PreferencesDialog) formatRemoveButton() *widget.Button {
	pd.removeFormatButton = widget.NewButton(T("Remove"), func() {
		key := machineLex().selectedFormat(pd.scriptFormatSelect)
		what := T("Remove the format %s?", scriptFormat(key).Name)
		if builtinFormat(key) {
			what = T("Forget your changes to %s, and use the built-in one?", scriptFormat(key).Name)
		}
		showConfirmDialog(T("Remove"), what, func(ok bool) {
			if !ok {
				return
			}
			if err := removeFormat(key); err != nil {
				showErrorDialog(err, pd.host)
				return
			}
			if !builtinFormat(key) {
				key = rules.ScreenplayPreset
			}
			pd.formatsChanged(key)
		}, pd.host)
	})
	pd.showFormatButtons()
	return pd.removeFormatButton
}

// showFormatButtons: Remove for one's own formats and changed built-in ones.
func (pd *PreferencesDialog) showFormatButtons() {
	b := pd.removeFormatButton
	if b == nil {
		return
	}
	key := machineLex().selectedFormat(pd.scriptFormatSelect)
	b.SetText(T("Remove"))
	if builtinFormat(key) {
		b.SetText(T("Use the Built-in"))
	}
	if userFormat(key) {
		b.Enable()
	} else {
		b.Disable()
	}
}

// editFormat edits the chosen format's file in the format editor (a
// built-in one: a changed copy goes into one's own folder).
func (pd *PreferencesDialog) editFormat() {
	key := machineLex().selectedFormat(pd.scriptFormatSelect)
	path := formatFile(key)
	if path == "" || !userFormat(key) {
		path = filepath.Join(userFormatDir(), key+".toml")
	}
	openTOMLFile(pd.app, pd.host, path, formatText(key))
}

// newFormat makes a format of one's own from the chosen one.
func (pd *PreferencesDialog) newFormat() {
	from := machineLex().selectedFormat(pd.scriptFormatSelect)
	name := widget.NewEntry()
	name.SetPlaceHolder(T("My %s", scriptFormat(from).Name))
	dialog.ShowForm(T("New Format from %s", scriptFormat(from).Name), T("Make"), T("Cancel"),
		[]*widget.FormItem{widget.NewFormItem(T("Name"), name)}, func(ok bool) {
			if !ok {
				return
			}
			key, err := newFormat(strings.TrimSpace(name.Text), from)
			if err != nil {
				showErrorDialog(err, pd.host)
				return
			}
			pd.formatsChanged(key)
			pd.editFormat()
		}, pd.host)
}

// formatsChanged shows the formats again, key chosen (and so the
// format: a change applies at once).
func (pd *PreferencesDialog) formatsChanged(key string) {
	pd.loading = true
	pd.scriptFormatSelect.SetOptions(trAll(scriptFormatNames()))
	pd.loading = false
	machineLex().selectFormat(pd.scriptFormatSelect, key)
	pd.showFormatButtons()
	if pd.app != nil {
		pd.app.scriptFormatsChanged()
	}
}

// showFont shows the font setting f in the font list: a built-in choice
// (anything unknown is the screenplay font, as newEditorTheme reads it) or
// a font file by its name.
func (pd *PreferencesDialog) showFont(f string) {
	f = strings.TrimSpace(f)
	if !isFontFile(f) && !strings.EqualFold(f, "system") {
		f = fontChoices[0][0]
	} else if strings.EqualFold(f, "system") {
		f = "system"
	}
	loading := pd.loading
	pd.loading = true
	defer func() { pd.loading = loading }()
	pd.fontValue = f
	var labels []string
	selected := ""
	for _, c := range fontOptions(f) {
		labels = append(labels, c[1])
		if c[0] == f {
			selected = c[1]
		}
	}
	pd.fontSelect.SetOptions(trAll(labels))
	pd.fontSelect.SetSelected(T(selected))
	pd.fontValue = f
}

// addSettingsButton is Add to My Settings for an open script that brought
// settings of its own (an .accolade's, lexington_carried.go); hidden if
// none did.
func (pd *PreferencesDialog) addSettingsButton() *widget.Button {
	var from *MainWindow
	if pd.app != nil {
		for _, w := range pd.app.windows {
			if !w.carried.empty() {
				from = w
				break
			}
		}
	}
	b := widget.NewButton(T("Add the Script's Settings…"), func() {
		if from != nil {
			from.addToMySettings()
		}
	})
	if from == nil {
		b.Hide()
	}
	return b
}

// editLexington edits Lexington's settings: formats and languages of
// one's own show here and in the windows after saving.
func (pd *PreferencesDialog) editLexington() {
	openTOMLFile(pd.app, pd.host, lexingtonConfig(), lexingtonSettingsText())
}

// settingsFilesChanged shows the formats and languages again after the
// settings or a format file was saved.
func (pd *PreferencesDialog) settingsFilesChanged() {
	pd.loading = true
	defer func() { pd.loading = false }()
	format, lang := machineLex().selectedFormat(pd.scriptFormatSelect), fromUI(pd.languageSelect.Selected)
	pd.scriptFormatSelect.SetOptions(trAll(scriptFormatNames()))
	machineLex().selectFormat(pd.scriptFormatSelect, format)
	pd.offerLanguages()
	selectOption(pd.languageSelect, lang, scriptLanguages())
	pd.showFormatButtons()
	pd.offerRevisionOrders()
}

// pageWindow is the window whose page setup Preferences shows: the
// first (nil without one).
func (pd *PreferencesDialog) pageWindow() *MainWindow {
	if pd.app == nil || len(pd.app.windows) == 0 {
		return nil
	}
	return pd.app.windows[0]
}

// showPageSetup shows the page setup's line.
func (pd *PreferencesDialog) showPageSetup() {
	w := pd.pageWindow()
	if w == nil {
		pd.pageSummary.SetText("")
		return
	}
	if w.markdown {
		pd.pageSummary.SetText(w.markdownPageSummary())
		return
	}
	pd.pageSummary.SetText(w.pageSummary(w.pageSetup(), exportFormatByLabel(pd.settings.GetString("export-format")).id))
}

// openPageSetup opens Page Setup, in the script's window.
func (pd *PreferencesDialog) openPageSetup() {
	if w := pd.pageWindow(); w != nil {
		w.showPageSetup("", pd.showPageSetup)
		w.fyneWindow.RequestFocus()
	}
}

// resetToDefaults puts every setting back to its default, once confirmed,
// and applies them. The recent files and contact details are not
// preferences: they stay.
func (pd *PreferencesDialog) resetToDefaults() {
	showConfirmDialog(
		T("Reset Settings"),
		T("Are you sure you want to reset all settings to their defaults? This cannot be undone."),
		func(confirmed bool) {
			if confirmed {
				pd.reset()
			}
		},
		pd.host,
	)
}

// reset is the confirmed Reset to Defaults.
func (pd *PreferencesDialog) reset() {
	defaults := &Settings{data: map[string]interface{}{}}
	defaults.loadDefaults()
	if fromUI(pd.roleSelect.Selected) == roleLabels[0] {
		// a writer's: production's settings stay as they are, as a
		// writer's locked script prints with them
		for _, k := range productionPrefs {
			defaults.data[k] = pd.settings.get(k)
		}
	}
	pd.loadFrom(defaults)
	pd.commitWith(pd.saveSettings) // every setting, not only those changed
}

func (pd *PreferencesDialog) close() {
	pd.flush()
	if pd.app != nil && pd.app.prefs == pd {
		pd.app.prefs = nil
	}
	if pd.dlg != nil {
		pd.dlg.Hide()
		return
	}
	pd.win.Close()
}

func (pd *PreferencesDialog) Show() {
	if pd.dlg != nil {
		pd.dlg.Show()
		return
	}
	pd.win.Show()
}

// keys are the window's keys, whatever has the focus: Escape empties the
// search, else closes; Ctrl+PageUp and Ctrl+PageDown go to the section
// before or after.
func (pd *PreferencesDialog) keys() {
	c, ok := pd.win.Canvas().(desktop.KeyPreviewCanvas)
	if !ok {
		return
	}
	c.SetOnKeyPreview(func(key fyne.KeyName, mod fyne.KeyModifier) bool {
		switch {
		case key == fyne.KeyEscape && mod == 0:
			pd.escape()
		case key == fyne.KeyPageDown && mod == fyne.KeyModifierControl:
			pd.turnPage(1)
		case key == fyne.KeyPageUp && mod == fyne.KeyModifierControl:
			pd.turnPage(-1)
		default:
			return false
		}
		return true
	})
}

// escape empties the search, or closes Preferences.
func (pd *PreferencesDialog) escape() {
	if pd.search.Text != "" {
		pd.search.SetText("")
		return
	}
	pd.close()
}

// turnPage shows the section step sections on (wrapping around).
func (pd *PreferencesDialog) turnPage(step int) {
	n := len(pd.sections)
	from := pd.current
	if from < 0 {
		from = pd.shown
	}
	pd.showSection(((from+step)%n + n) % n)
}

// sceneLetterings are the Preferences' choices for a new scene's number
// in a locked script (lex.NumberStyle), named by what they make.
var sceneLetterings = []string{
	TL("10A, 10B (after 10)"),
	TL("A11, B11 (before 11)"),
}

func sceneLettering(s lex.NumberStyle) string {
	if s == lex.NumberBefore {
		return sceneLetterings[1]
	}
	return sceneLetterings[0]
}

func letteringStyle(choice string) lex.NumberStyle {
	if choice == sceneLetterings[1] {
		return lex.NumberBefore
	}
	return lex.NumberAfter
}

// offerLanguages gives the language for new scripts its options: the
// languages, their variants behind More variants… (language_variants.go).
func (pd *PreferencesDialog) offerLanguages() {
	all := scriptLanguages()
	shown, _ := shownLanguages(all, "")
	offerVariants(pd.languageSelect, shown, all)
}
