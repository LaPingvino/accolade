// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fyne.io/fyne/v2/driver/desktop"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
)

// PreferencesDialog is the Preferences window. It shows only settings
// that do something: each one is read by the window, the editor or the
// Export dialog.
type PreferencesDialog struct {
	app *Application
	win fyne.Window // a window of its own, not an overlay on the editor
	// in the web version (one window): a dialog in the page instead
	dlg dialog.Dialog
	// host is where its messages show: its window, or the page's
	host     fyne.Window
	tabs     *container.AppTabs
	settings *Settings

	// General
	uiLangSelect          *widget.Select // the interface's language (i18n.go): uiLangTags[i] for option i
	uiLangTags            []string       // "" first: the system's
	uiLangChanged         string         // the language chosen when it was changed, until said
	roleSelect            *widget.Select // Writer or Production (role.go)
	productionCard        *widget.Card   // the Script tab's production settings: Production's only
	themeSelect           *widget.Select
	variantSelect         *widget.Select // light or dark (theme-variant)
	themeModes            *widget.Label  // what the chosen theme has: light and dark, or one
	lookSelect            *widget.Select // the header's rows or the ribbon
	toolbarVisibleCheck   *widget.Check
	statusbarVisibleCheck *widget.Check
	tipsCheck             *widget.Check // the status bar's tips (tips.go)
	quickRowCheck         *widget.Check // the ribbon's Quick row (quick.go)
	autoSaveCheck         *widget.Check
	autoSaveInterval      *widget.Entry

	// Editor
	fontSelect             *widget.Select // the fonts the ribbon offers (fontOptions)
	fontValue              string         // the font setting fontSelect shows
	fontSizeEntry          *widget.Entry
	lineNumbersCheck       *widget.Check
	autoIndentCheck        *widget.Check
	autoCloseBracketsCheck *widget.Check
	keysSelect             *widget.Select

	// Script and export
	languageSelect      *widget.Select
	scriptFormatSelect  *widget.Select
	scriptFormatDesc    *widget.Label
	removeFormatButton  *widget.Button
	exportFormatSelect  *widget.Select
	exportDirEntry      *widget.Entry
	libraryEntry        *widget.Entry // the main library for citations (citations.go)
	yourNameEntry       *widget.Entry
	pageSummary         *widget.Label // the page setup (Page Setup… sets it: pagesetup.go)
	sceneLettersSelect  *widget.Select
	revisionMarksSelect *widget.Select // the current revision's marks, or all issues'
	revisionHeaderEntry *widget.Entry  // a changed page's header
	revisionDateSelect  *widget.Select // its date's layout
	suggestCheck        *widget.Check
	frameEditors        map[string]*widget.Entry // the storyboard frames' programs, by kind (frames.go)
	framesFold          *widget.Accordion        // folded: set once, the Script page stays short
}

func NewPreferencesDialog(app *Application, parent fyne.Window) *PreferencesDialog {
	pd := &PreferencesDialog{
		app:      app,
		settings: GetSettings(),
	}

	pd.createWidgets()
	pd.loadCurrentSettings()
	content := pd.createContent()

	if inBrowser && parent != nil {
		pd.dlg = dialog.NewCustomWithoutButtons(T("Preferences"), content, parent)
		pd.dlg.Resize(fitDialog(parent, 640, 540))
		pd.host = parent
		return pd
	}
	pd.win = app.fyneApp.NewWindow(T("Preferences"))
	pd.win.SetOnClosed(func() {
		if app.prefs == pd {
			app.prefs = nil
		}
	})
	pd.win.SetContent(content)
	pd.keys()
	pd.win.Resize(fyne.NewSize(640, 540))
	pd.win.CenterOnScreen()
	pd.host = pd.win
	return pd
}

func (pd *PreferencesDialog) createWidgets() {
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
	pd.uiLangSelect = widget.NewSelect(langNames, nil)
	pd.roleSelect = widget.NewSelect(trAll(roleLabels), func(string) { pd.showRole() })
	pd.themeSelect = widget.NewSelect(trAll(themeLabels()), func(string) { pd.showThemeModes() })
	pd.variantSelect = widget.NewSelect(trAll(choiceLabels(themeVariantChoices)), nil)
	pd.themeModes = hint("")
	pd.lookSelect = widget.NewSelect(trAll(lookChoices), nil)
	pd.toolbarVisibleCheck = widget.NewCheck(T("Show toolbar"), nil)
	pd.statusbarVisibleCheck = widget.NewCheck(T("Show status bar"), nil)
	pd.tipsCheck = widget.NewCheck(T("Tips in the status bar, now and then"), nil)
	pd.quickRowCheck = widget.NewCheck(T("Quick row under the ribbon (the Fixed order)"), nil)
	pd.autoSaveCheck = widget.NewCheck(T("Auto-save documents"), nil)
	pd.autoSaveInterval = widget.NewEntry()
	pd.autoSaveInterval.SetPlaceHolder("30")

	pd.fontSelect = widget.NewSelect(nil, func(label string) {
		label = fromUI(label)

		for _, c := range fontOptions(pd.fontValue) {
			if c[1] == label {
				pd.fontValue = c[0]
			}
		}
	})
	pd.fontSizeEntry = widget.NewEntry()
	pd.fontSizeEntry.SetPlaceHolder("12")
	pd.lineNumbersCheck = widget.NewCheck(T("Show line numbers"), nil)
	pd.autoIndentCheck = widget.NewCheck(T("Format the line on Enter (capitals for scene headings and transitions)"), nil)
	pd.autoCloseBracketsCheck = widget.NewCheck(T("Close brackets as you type them: ( and ["), nil)
	pd.keysSelect = widget.NewSelect(trAll([]string{"standard", "vim", "helix"}), nil)

	pd.languageSelect = widget.NewSelect(nil, nil)
	pd.offerLanguages()
	pd.scriptFormatDesc = widget.NewLabel("")
	pd.scriptFormatDesc.Wrapping = fyne.TextWrapWord
	pd.scriptFormatSelect = newScriptFormatSelect(machineLex, pd.scriptFormatDesc, func(string) { pd.showFormatButtons() })
	fyne.SetAccessibleLabel(pd.scriptFormatSelect, T("Script format"))
	pd.exportFormatSelect = widget.NewSelect(trAll(exportFormats), nil)
	pd.yourNameEntry = widget.NewEntry()
	pd.yourNameEntry.SetPlaceHolder(os.Getenv("USER"))
	pd.exportDirEntry = widget.NewEntry()
	pd.exportDirEntry.SetPlaceHolder(T("Choose export directory..."))
	pd.libraryEntry = widget.NewEntry()
	pd.libraryEntry.SetPlaceHolder(T("~/Zotero/library.json"))
	pd.pageSummary = widget.NewLabel("")
	pd.pageSummary.Wrapping = fyne.TextWrapWord
	pd.sceneLettersSelect = widget.NewSelect(trAll(sceneLetterings), nil)
	pd.revisionMarksSelect = widget.NewSelect(trAll(revisionMarkChoices), nil)
	pd.revisionHeaderEntry = widget.NewEntry()
	pd.revisionHeaderEntry.SetPlaceHolder(lex.DefaultRevisionHeader)
	fyne.SetAccessibleLabel(pd.revisionHeaderEntry, T("Revised page header"))
	var dates []string
	for _, d := range revisionDates {
		dates = append(dates, d.label)
	}
	pd.revisionDateSelect = widget.NewSelect(trAll(dates), nil)
	pd.suggestCheck = widget.NewCheck(T("Suggest from the source while writing: lines, action, headings (Tab takes them)"), nil)
}

func (pd *PreferencesDialog) createContent() *fyne.Container {
	tabs := container.NewAppTabs(
		container.NewTabItem(T("General"), container.NewVScroll(pd.createGeneralTab())),
		container.NewTabItem(T("Editor"), container.NewVScroll(pd.createEditorTab())),
		container.NewTabItem(T("Script"), container.NewVScroll(pd.createScriptTab())),
	)
	pd.tabs = tabs

	// below the tabs, which scroll: the buttons never cover a setting
	buttons := container.NewHBox(
		widget.NewButton(T("Reset to Defaults"), pd.resetToDefaults),
		layout.NewSpacer(),
		widget.NewButton(T("Cancel"), pd.cancel),
		widget.NewButton(T("Apply"), pd.apply),
		widget.NewButton(T("OK"), pd.ok),
	)
	return container.NewBorder(nil, buttons, nil, nil, tabs)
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
	return container.NewBorder(nil, nil, widget.NewLabel(label), trailing, o)
}

// hint is a quiet line of explanation under a setting.
func hint(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	l.Importance = widget.LowImportance
	return l
}

// quickRowRow is the Quick row's checkbox with its hint: the desktop's
// (a phone has the Quick tab; hidden there).
func (pd *PreferencesDialog) quickRowRow() fyne.CanvasObject {
	box := container.NewVBox(pd.quickRowCheck,
		hint(T("The Quick tab's commands as a row of small buttons under the ribbon, like Office's Quick Access toolbar, while the ribbon's lock is shut (Fixed). Also View > Quick Row, or a ribbon button's right-click menu.")))
	if fyne.CurrentDevice().IsMobile() {
		box.Hide()
	}
	return box
}

func (pd *PreferencesDialog) createGeneralTab() fyne.CanvasObject {
	return container.NewVBox(
		widget.NewCard(T("Interface Language"), "", container.NewVBox(
			labelled(T("Language:"), pd.uiLangSelect),
			hint(T("The language of Accolade's menus, buttons and messages; a script's own language is under Script. Shown from Accolade's next start. A language marked draft was translated by machine and waits for a native speaker's check.")),
		)),
		widget.NewCard(T("Working As"), "", container.NewVBox(
			labelled(T("I am working as:"), pd.roleSelect),
			hint(T("Writer puts production away: the Production menu, its pane and ribbon tab, and its settings here. A script locked or issued for production stays as it is, and prints as it is. View > Working As switches, for every script or only one.")),
		)),
		widget.NewCard(T("Appearance"), "", container.NewVBox(
			labelled(T("Theme:"), pd.themeSelect),
			labelled(T("Light or dark:"), pd.variantSelect),
			pd.themeModes,
			container.NewHBox(widget.NewButtonWithIcon(T("Customize Colours…"), theme.ColorPaletteIcon(), pd.customizeTheme)),
			labelled(T("Look:"), pd.lookSelect),
			hint(T("Menus: the menu bar and the toolbar's two rows. Ribbon: tabs of large buttons in their place, the menus under ☰ at the tab row's end (a Mac keeps its menu bar); F10, or Alt pressed alone, shows their keys.")),
			pd.toolbarVisibleCheck,
			pd.statusbarVisibleCheck,
			pd.tipsCheck,
			pd.quickRowRow(),
		)),
		widget.NewCard(T("Saving"), "", container.NewVBox(
			pd.autoSaveCheck,
			labelled(T("Auto-save interval (seconds):"), pd.autoSaveInterval),
		)),
		widget.NewCard(T("Writing Together"), "", container.NewVBox(
			labelled(T("Your name:"), pd.yourNameEntry),
			hint(T("What the others see by your changes when you share a script.")),
		)),
	)
}

func (pd *PreferencesDialog) createEditorTab() fyne.CanvasObject {
	return container.NewVBox(
		widget.NewCard(T("Font"), "", container.NewVBox(
			labelledWith(T("Font:"), pd.fontSelect, widget.NewButton(T("Choose File…"), func() {
				chooseFileIn(pd.host, fontExtensions, pd.showFont)
			})),
			labelled(T("Size:"), pd.fontSizeEntry),
		)),
		widget.NewCard(T("Writing"), "", container.NewVBox(
			pd.lineNumbersCheck,
			pd.autoIndentCheck,
			pd.autoCloseBracketsCheck,
			labelled(T("Keys (vim, helix: Escape for normal mode):"), pd.keysSelect),
		)),
		pd.citationsCard(),
	)
}

// citationsCard is the main library a Markdown document cites from when
// it names none (citations.go); none in the browser, whose files have no
// path to keep.
func (pd *PreferencesDialog) citationsCard() fyne.CanvasObject {
	card := widget.NewCard(T("Citations"), T("Markdown: [@key] and @key cite from a library"), container.NewVBox(
		labelledWith(T("Main library:"), pd.libraryEntry, widget.NewButton(T("Choose File…"), func() {
			chooseFileIn(pd.host, []string{".json", ".bib"}, func(p string) { pd.libraryEntry.SetText(p) })
		})),
		hint(T("CSL-JSON (Zotero's Better BibTeX: Better CSL JSON, kept up to date) or BibTeX/BibLaTeX. A document's front matter (bibliography: refs.bib) comes first, then a .bib or .json beside the document or in its bundle, then this. A re-exported file is read again.")),
	))
	if inBrowser {
		card.Hide()
	}
	return card
}

// frameEditorsCard is the programs the storyboard frames open in (Edit
// Frame in…): a command line each, empty for the one found (on PATH, or
// as a Flatpak), which its placeholder shows; none in the browser.
func (pd *PreferencesDialog) frameEditorsCard() fyne.CanvasObject {
	if pd.frameEditors == nil {
		pd.frameEditors = map[string]*widget.Entry{}
	}
	rows := container.NewVBox()
	for _, kind := range frameToolOrder {
		t := frameTools[kind]
		e := widget.NewEntry()
		e.SetText(pd.settings.GetString(t.pref))
		if inBrowser {
			pd.frameEditors[kind] = e
			continue
		}
		if _, how := foundTool(kind); how != "" {
			e.SetPlaceHolder(t.name + ": " + how)
		} else {
			e.SetPlaceHolder(T("%s (not found)", t.name))
		}
		pd.frameEditors[kind] = e
		rows.Add(labelled(frameKindLabel[kind]+":", e))
	}
	rows.Add(hint(T("A command line; {file} is where the frame's file goes (else at the end). Empty: the program found on PATH or as a Flatpak.")))
	pd.framesFold = widget.NewAccordion(widget.NewAccordionItem(T("Programs: Inkscape, Krita, Glaxnimate, Synfig"), rows))
	card := widget.NewCard(T("Storyboard Frames"), T("The programs Edit Frame in… opens a frame in"), pd.framesFold)
	if inBrowser {
		card.Hide()
	}
	return card
}

// frameKindLabel is a frame kind as Preferences names it.
var frameKindLabel = map[string]string{"svg": "SVG", "raster": TL("PNG, .kra"), "lottie": TL("Lottie (.json)"), "sif": TL("Synfig (.sif)")}

func (pd *PreferencesDialog) createScriptTab() fyne.CanvasObject {
	browse := widget.NewButton(T("Browse..."), func() {
		dialog.ShowFolderOpen(func(folder fyne.ListableURI, err error) {
			if err == nil && folder != nil {
				pd.exportDirEntry.SetText(folder.Path())
			}
		}, pd.host)
	})
	return container.NewVBox(
		widget.NewCard(T("Script Format"), T("How the editor and the exports lay the script out"),
			container.NewVBox(pd.scriptFormatSelect, pd.scriptFormatDesc,
				container.NewHBox(widget.NewButton(T("Edit Format…"), pd.editFormat),
					widget.NewButton(T("New Format from This…"), pd.newFormat), pd.formatRemoveButton()),
				container.NewHBox(widget.NewButton(T("Edit Lexington Settings…"), pd.editLexington), pd.addSettingsButton())),
		),
		widget.NewCard(T("Language"), T("Of a new script: its scene headings (INT./EXT., EN./EKST., BIN./BUI., ...). A file named like scene.eo.fountain says its own."),
			labelled(T("Language:"), pd.languageSelect),
		),
		widget.NewCard(T("Export"), T("The Export dialog starts with these"), container.NewVBox(
			labelled(T("Format:"), pd.exportFormatSelect),
			labelledWith(T("Directory:"), pd.exportDirEntry, browse),
		)),
		widget.NewCard(T("Page Setup"), T("How Export, Print and Preview PDF lay the page out"), container.NewBorder(nil, nil, nil,
			container.NewVBox(widget.NewButtonWithIcon(T("Page Setup…"), theme.DocumentIcon(), pd.openPageSetup)), pd.pageSummary)),
		pd.frameEditorsCard(),
		widget.NewCard(T("Adapting"), T("A script made from a story beside it (View > Source)"), container.NewVBox(
			pd.suggestCheck,
		)),
		pd.newProductionCard(container.NewVBox(
			labelled(T("A new scene's number:"), pd.sceneLettersSelect),
			hint(T("A scene written between 10 and 11: a letter after the scene before (10A) or before the scene after (A11). For scripts locked from now on; a locked script keeps its own.")),
			labelled(T("Revision marks since:"), pd.revisionMarksSelect),
			hint(T("Once issued (Production > Issue Draft…): the changed lines, in the editor's margin and as * in the PDF. Since the last issue: the current revision's, in its colour; all issues: each line in the colour of the last set it changed in.")),
			labelled(T("Revised page header:"), pd.revisionHeaderEntry),
			labelled(T("Its date:"), pd.revisionDateSelect),
			hint(T("{set} is the revision's colour, {date} its date: \"{set} Revision – {date}\" prints \"Blue Revision – 20/11/26\". \"-\" prints none.")),
		)),
	)
}

// newProductionCard is the Production card, shown as the role chosen says.
func (pd *PreferencesDialog) newProductionCard(content fyne.CanvasObject) *widget.Card {
	pd.productionCard = widget.NewCard(T("Production"), T("Once the scene numbers are locked (Production > Lock Scene Numbers)"), content)
	pd.showRole()
	return pd.productionCard
}

// showRole shows the Production card for Production, not for Writer.
func (pd *PreferencesDialog) showRole() {
	if pd.productionCard != nil {
		setVisible(pd.productionCard, fromUI(pd.roleSelect.Selected) != roleLabels[0])
	}
}

func (pd *PreferencesDialog) loadCurrentSettings() { pd.loadFrom(pd.settings) }

// loadFrom shows the settings of s in the window.
func (pd *PreferencesDialog) loadFrom(s *Settings) {
	pd.uiLangSelect.SetSelectedIndex(max(slices.Index(pd.uiLangTags, s.GetString(uiLanguagePref)), 0))
	pd.roleSelect.SetSelected(T(roleLabel(s.GetString(rolePref))))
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
	pd.revisionDateSelect.SetSelected(T(revisionDates[0].label))
	for _, d := range revisionDates {
		if d.layout == s.GetString(revisionDatePref) {
			pd.revisionDateSelect.SetSelected(T(d.label))
		}
	}
}

func (pd *PreferencesDialog) saveSettings() {
	s := pd.settings
	if i := pd.uiLangSelect.SelectedIndex(); i >= 0 && i < len(pd.uiLangTags) && pd.uiLangTags[i] != s.GetString(uiLanguagePref) {
		s.SetString(uiLanguagePref, pd.uiLangTags[i])
		if uiLanguageFor(pd.uiLangTags[i]) != uiLanguage() {
			pd.uiLangChanged = uiLanguageFor(pd.uiLangTags[i])
		}
	}
	for kind, e := range pd.frameEditors {
		s.SetString(frameTools[kind].pref, strings.TrimSpace(e.Text))
	}
	if fromUI(pd.roleSelect.Selected) != "" {
		s.SetString(rolePref, roleOfLabel(fromUI(pd.roleSelect.Selected)))
	}
	if fromUI(pd.variantSelect.Selected) != "" {
		s.SetString(themeVariantPref, choiceID(themeVariantChoices, fromUI(pd.variantSelect.Selected)))
	}
	if fromUI(pd.themeSelect.Selected) != "" {
		s.SetString("theme", themeIDOf(fromUI(pd.themeSelect.Selected)))
		pd.app.setColorScheme(themeIDOf(fromUI(pd.themeSelect.Selected)))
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
	if interval, err := strconv.Atoi(pd.autoSaveInterval.Text); err == nil && interval > 0 {
		s.SetInt("auto-save-interval", interval)
	}

	s.SetString("font-family", pd.fontValue)
	if size, err := strconv.Atoi(pd.fontSizeEntry.Text); err == nil && size > 0 {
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
	if l := fromUI(pd.languageSelect.Selected); l != "" {
		if l != s.GetString("script-language") && pd.app != nil {
			for _, w := range pd.app.windows {
				w.newLanguage = l // New's next, as New in: (window.go)
			}
		}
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

	s.Save()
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
		dialog.ShowConfirm(T("Remove"), what, func(ok bool) {
			if !ok {
				return
			}
			if err := removeFormat(key); err != nil {
				dialog.ShowError(err, pd.host)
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
				dialog.ShowError(err, pd.host)
				return
			}
			pd.formatsChanged(key)
			pd.editFormat()
		}, pd.host)
}

// formatsChanged shows the formats again, key chosen.
func (pd *PreferencesDialog) formatsChanged(key string) {
	pd.scriptFormatSelect.SetOptions(trAll(scriptFormatNames()))
	machineLex().selectFormat(pd.scriptFormatSelect, key)
	pd.showFormatButtons()
	pd.app.scriptFormatsChanged()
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
	format, lang := machineLex().selectedFormat(pd.scriptFormatSelect), fromUI(pd.languageSelect.Selected)
	pd.scriptFormatSelect.SetOptions(trAll(scriptFormatNames()))
	machineLex().selectFormat(pd.scriptFormatSelect, format)
	pd.offerLanguages()
	selectOption(pd.languageSelect, lang, scriptLanguages())
	pd.showFormatButtons()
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

func (pd *PreferencesDialog) resetToDefaults() {
	dialog.ShowConfirm(
		T("Reset Settings"),
		T("Are you sure you want to reset all settings to their defaults? This cannot be undone."),
		func(confirmed bool) {
			if confirmed {
				// the defaults shown: saved with OK or Apply, not before,
				// and the recent files and contact details are not
				// preferences, so they stay
				defaults := &Settings{data: map[string]interface{}{}}
				defaults.loadDefaults()
				if fromUI(pd.roleSelect.Selected) == roleLabels[0] {
					// production's settings are out of sight: kept as
					// they are, as a writer's locked script prints them
					for _, k := range productionPrefs {
						defaults.data[k] = pd.settings.get(k)
					}
				}
				pd.loadFrom(defaults)
			}
		},
		pd.host,
	)
}

func (pd *PreferencesDialog) apply() {
	pd.saveSettings()
	pd.app.applySettingsToWindows()
	msg := T("Your preferences have been saved.")
	if l := pd.languageSaid(); l != "" {
		msg += "\n\n" + l
	}
	dialog.ShowInformation(T("Settings Applied"), msg, pd.host)
}

// languageSaid is what Preferences says of an interface language just
// chosen ("" if none): that it shows from the next start, in it too.
func (pd *PreferencesDialog) languageSaid() string {
	tag := pd.uiLangChanged
	if tag == "" {
		return ""
	}
	pd.uiLangChanged = ""
	name := "English"
	for _, l := range uiLanguages() {
		if l.tag == tag {
			name = l.name
		}
	}
	now := T("Accolade will be in %s from its next start.", name)
	if then := TIn(tag, "Accolade will be in %s from its next start.", name); then != now {
		now += "\n" + then
	}
	return now
}

func (pd *PreferencesDialog) ok() {
	pd.saveSettings()
	pd.app.applySettingsToWindows()
	said, host := pd.languageSaid(), pd.host
	pd.close()
	if said != "" && pd.app != nil && len(pd.app.windows) > 0 {
		host = pd.app.windows[0].fyneWindow
	}
	if said != "" && host != nil {
		dialog.ShowInformation(T("Interface Language"), said, host)
	}
}

func (pd *PreferencesDialog) cancel() { pd.close() }

func (pd *PreferencesDialog) close() {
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

// keys are the window's keys, whatever has the focus: Escape cancels,
// Ctrl+PageUp and Ctrl+PageDown go to the page before or after.
func (pd *PreferencesDialog) keys() {
	c, ok := pd.win.Canvas().(desktop.KeyPreviewCanvas)
	if !ok {
		return
	}
	c.SetOnKeyPreview(func(key fyne.KeyName, mod fyne.KeyModifier) bool {
		switch {
		case key == fyne.KeyEscape && mod == 0:
			pd.cancel()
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

// turnPage shows the page step pages on (wrapping around).
func (pd *PreferencesDialog) turnPage(step int) {
	n := len(pd.tabs.Items)
	pd.tabs.SelectIndex(((pd.tabs.SelectedIndex()+step)%n + n) % n)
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
