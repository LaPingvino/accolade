// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/tooltip"
	"github.com/LaPingvino/inquire/pace"
	isyntax "github.com/LaPingvino/inquire/syntax"
	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/syntax"
	"github.com/LaPingvino/lexington/versions"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/rules"
)

type MainWindow struct {
	// docFile is the document's file and the keys' state: what a
	// terminal's session has too (doc_file.go)
	docFile
	// opened: a file was opened in this window this session, outside
	// restore's own load of the kept draft's file: restore leaves an
	// opened file alone (restore, below). restoring: restore itself is
	// loading that file, which is not an opening.
	opened     bool
	restoring  bool
	fyneWindow fyne.Window
	app        *Application
	// inTitlePage: the cursor is in the title page (the Title Page tab):
	// contextual.go
	inTitlePage bool

	// Core components
	textEditor *editor.ScriptEditor
	editorView *container.ThemeOverride // the editor with its font settings
	headerBar  *HeaderBar
	tooltips   *tooltip.Layer
	// noteTipShown is the note's text shown over its mark in the editor
	// ("" none: markdown_notes.go)
	noteTipShown string
	chips        chipCache            // the script's links as chips, as found last (link_chips.go)
	frames       frameCache           // and its storyboard frames (storyboard.go)
	hlChips      highlandCache        // and its includes and markers (highland_directives.go)
	importChips  doubtChipCache       // and its import notes (doubts_pane.go)
	caseNames    caseCache            // the script read for a case change (case.go)
	spell        spellScanCache       // the spelling scan as last made (spell_ui.go)
	chipsMerged  chipMerge            // all of them, as the editor draws them (editorChips)
	includeShown *dialog.CustomDialog // an included file shown (showInclude), for the tests
	sbBoards     *sbProject           // Storyboarder's boards beside the script, as read last (storyboarder.go)
	frameWatch   frameWatcher         // its frames' files, watched for saves (frames.go)
	searchBar    *SearchBar

	// UI layout
	mainContainer    *container.Split
	sidePanel        *container.Split
	toolbarContainer *fyne.Container
	// frame is the window's content around the script: the toolbar (or
	// ribbon) on top, the status bar at the foot (relayout)
	frame *fyne.Container
	// Status bar
	statusBar *fyne.Container
	// bottom is the status bar with the notice row above it (a script
	// that relied on Lexington's old reading, an import's notes in doubt)
	bottom   *fyne.Container
	notice   *noticeRow // a question about the script (loose_reading.go)
	openedAs *openedAsBar
	dropLine *fyne.Container // "Got a screenplay as a PDF? Drop it here" (fun.go)
	// headerArea is the header bar (the toolbar) with its separator
	headerArea *fyne.Container
	// the sidebar beside the editor: the outline (View > Outline) or the
	// notes (View > Notes)
	// vim is the editor's vim mode (vim.go), on with the setting
	vim *vim
	// keysApplied: the editor keys the vim state was last reset for
	// (applyEditorSettings), "" before the first
	keysApplied string
	// the ex command line (ex_window.go)
	exBar         *fyne.Container
	exEntry       *exLine
	exLabel       *widget.Label
	exPrompt      func(string) // the line is a prompt's (helix s), not a command
	exPromptNames []string     // what the prompt completes (helix s: @cue …)
	exVisual      [2]int
	exPop         *exPop // the ':' line's completion list (ex_window.go)
	// cites is a Markdown document's library, citePop the @ list over the
	// editor (citations.go, cite_complete.go)
	cites      *citeState
	citePop    *citePop
	references *referencesPanel // View > References (references_pane.go)
	compl      *complList       // the script's completion list (complete_list.go)
	// the middle tabs: the script, the cards' full view, the panes put
	// there (middle.go)
	mid middle
	// epoch counts the script's changes (scriptChange); changing is the
	// depth of the transitions under way (state.go)
	epoch    uint64
	changing int
	// what the page view, the status bar, the title and the commands
	// were last made for (state.go)
	pagesWant, statusOf, titleOf, commandsOf docKey
	// pagesComing is the Preview being made whose pages will be shown
	// (its previewGen; 0 none)
	pagesComing int64
	// pagesPreview: the page view shows the script's Preview (not
	// Export's preview or a report's PDF, which are not followed)
	pagesPreview bool
	// the window's documents (document.go): the script as one, the
	// source and the notes once opened
	script, srcDoc *document
	// passageSeen are the source's passages' lines as found last, for the
	// main cursor (source_passage_lines.go)
	passageSeen linesSeen
	cardsDock   *cardsPane      // the Cards pane (cards_pane.go)
	boardPane   *storyboardPane // the Storyboard pane (storyboard_pane.go)
	// the Characters pane (characters_pane.go)
	charsPane *charactersPane
	// asked is the dialog the window's asker opened last (ask_window.go)
	asked *windowAsked
	// structPick is the open Swap… or Move… (structure_picker.go)
	structPick *structPicker
	// relinking is how many looks at the links are being worked out (relink.go)
	relinking int
	// linkGuesses are the links the relinking did not write, by their
	// rawKey: a guess to check, or a warning (relink.go)
	linkGuesses map[string]linkGuess
	// the others' changes to a shared script (changes.go)
	changes      []change
	changesPanel *changesPanel
	chat         *chatPanel    // the chat pane (collab_chat.go)
	chatTimer    *uiTimer      // chat refreshes, coalesced (collab_chat.go)
	spellRedraw  coalescedCall // background spell chunks' redraw, coalesced (spell_ui.go)
	cards        *cardsView
	compare      *compareView // Compare, a middle tab (drafts_view.go)
	// versions: the Versions view, a middle tab; versionText a version
	// opened (versions_view.go); since: Flexible's Changes Since
	// (versions_commands.go)
	versions    *versionsView
	importing   *versionImport // the Import as Version dialog open, nil none (versions_import_view.go)
	offering    dialog.Dialog  // Add as a Version offered for a file opened, nil none (versions_offer.go)
	reviewing   *pagesReview   // revised pages being put over a version, nil none (versions_overlay_view.go)
	versionText *versionTextView
	scriptFolds *folds // the script editor's (editor_folds.go)
	// the Table Read (tableread_view.go), its reading again as typing pauses
	tableRead      *tableReadView
	tableReadTimer *uiTimer
	// joinAsFollower: the session joined next is joined with the follow
	// link, as a follow-only viewer (tableread_follow.go)
	joinAsFollower bool
	// mdCounted is the Markdown text the status bar counted last (markdown.go)
	mdCounted struct {
		of        any // the document counted, or the script's editor
		text, out string
		ok        bool
	}
	countTimer *uiTimer // the status bar's counts, after typing (markdown.go)
	countNow   bool     // count the status bar's words now, not after a pause
	// newLanguage is the language picked on File > New in: since the
	// script's language was last set: New's, before the script's
	newLanguage string
	// newFormat is the format picked on File > New as: (format_local.go):
	// New's, here only ("" the settings')
	newFormat string
	// menuFormat is the format the menus' Format Blocks were made for;
	// blocks whether it has buttons (cmdEnv's, read once a format)
	menuFormat string
	blocks     *bool
	// adoptAsked is the Add to My Settings dialog shown last (for tests)
	adoptAsked *adoptDialog
	// bundleQ are the writes into the bundle, in the background
	// (bundle_queue.go); bundleGen counts the bundles the window had
	bundleQ      bundleQueue
	bundleGen    int
	saveFailures int            // background saves that failed (bundle_queue.go)
	srcPending   *pendingSource // a source being written into the bundle (source_file.go)
	// imported is closed when the PDF import under way is in
	imported chan struct{}
	// the side dock and its panes (dock.go), each made at its first need
	dock       *dock
	outline    *outlinePanel
	notes      *notesPanel
	doubts     *doubtsPanel  // the import notes (doubts_pane.go)
	doubtAsked *doubtPreview // a group's preview, while it is open
	ruleAsked  *rulePreview  // a note's rule's preview, while it is open
	source     *sourcePane
	production *productionPane
	help       *helpPane
	// printed: the script's pages as its PDF prints them, counted
	// (printed_pages.go)
	printed    printedState
	narrow     bool             // a phone's width: the panes under the script (relayout)
	paneSplit  *container.Split // the script over the panes, while narrow
	sideSplit  *container.Split // the panes beside the script, while wide
	paneTaller *tooltip.Button  // makes them taller, or half again
	// sheetDown: a phone's sheet of panes folded down to its tab row (the
	// stripboard in front: the board the room); sheetBefore: the split as
	// it was, back as the board goes (middle.go: sheetFollow)
	sheetDown      bool
	sheetBefore    float64
	freshPages     *freshPages       // a bundle's screenplay source pages, being written (screenplay_pages.go)
	flattenAsked   *flattenAsk       // the question last asked (saveas.go)
	renameAsked    *renameAsk        // the rename editor last opened (rename.go)
	cleanAsked     *cleanFountainDlg // Export Clean Fountain… last opened (clean_fountain.go)
	fixAsked       *fixupDlg         // Fix Lines Like This… while open (fixup_dialog.go)
	saveAsAsked    *saveAsAsk        // the Save As chooser last opened (saveas_dialog.go)
	highlandWarned map[string]bool   // the files the Highland warning was given for
	previewPane    *previewPanel     // a Markdown document's preview
	previewSetup   *previewSetup     // Preview PDF's page setup (pagesetup.go)
	previewVisible bool
	pages          *pageView // the page view: a PDF's pages (pageview.go)
	pagesVisible   bool
	previewDir     string       // the folder of the PDF the page view shows
	previewGen     atomic.Int64 // Preview PDF's latest making: an older one's pages are dropped (read beside the making, off the UI's turn)

	isFullscreen bool
	// menuShortcuts are the menu's shortcuts in full screen, without the
	// menu bar: on the canvas, and for the editor (menuShortcut)
	menuShortcuts map[string]menuShortcut

	// the ribbon, once the look is Ribbon (ribbon.go), its refresh when
	// typing pauses, and the command palette while open (palette.go)
	ribbon      *ribbonBar
	ribbonTimer *uiTimer
	// the timeline strip over the editor and its pause, the pages'
	// measure for it and the timeline, the story read for them, the
	// cards' look of a script not saved yet (timeline_strip.go, cards_tab.go)
	strip                    *storyStrip
	stripTimer, measureTimer *uiTimer
	story                    storyCache
	// ribbonOrder is the ribbon's order in this window, as its lock set it:
	// "smart", "fixed", or "" (Smart on a phone, Fixed on the desktop: quick.go)
	ribbonOrder string
	quickTimer  *uiTimer    // the usage counts' save
	ownQuick    *quickStore // the counts of a window with no app (a test's)
	palette     *palette

	// Find/Replace
	findVisible bool

	// Auto-save (autosave.go)
	autoSaveTimer *uiTimer
	timers        uiTimers   // the window's (background.go)
	followTimer   *uiTimer   // the source pane's follow, after typing
	flashTimer    *uiTimer   // a scene's flash taken away (flashScene)
	suggest       *suggester // suggestions from the source while writing (suggest.go)
	complete      *completer // Tab's completions of names and headings (complete.go)
	llm           *llmGhost  // AI ghost-text suggestions (llm_ghost.go)
	seenRev       uint64     // the text's revision the cursor was last seen in
	importGen     int        // the import under way (a later one wins)
	bundleSrc     struct {   // the bundle's source, decoded (sourceText)
		raw  []byte
		text string
		ok   bool
	}
	draftTimer       *uiTimer     // the browser keeping the script, after typing
	sceneNumberTimer *uiTimer     // a locked script's new scenes numbered, after typing (production.go)
	revisionTimer    *uiTimer     // the revision marks updated, after typing (revisions.go)
	menuGone         bool         // the ribbon replaces the in-window menu bar (ribbon.go)
	revisionRun      int          // the marks being computed
	breakdownTimer   *uiTimer     // the tags found again, after typing (breakdown_view.go)
	renumbering      *renumberDlg // Renumber Scenes… as last opened (renumber_dialog.go)
	breakdownRun     int          // the tags being found
	stripboard       *stripboardView
	lastReports      *reportsDialog // the reports last shown (tests)
	lastPicker       *tagPicker     // the tag picker last shown (tests)
	sourceGen        int            // the Choose Source under way
	autoSaveDelay    time.Duration  // overrides the setting; for tests

	statusLabel *widget.Label
	statusHint  string   // the "Tab: …" hint shown, "" none (status_hint.go)
	tabChip     *tabChip // before it: a tap is Tab
	statsLabel  *widget.Label
	tipLabel    *widget.Label // a tip after the status (tips.go)
	tips        *tipper
	statusAt    time.Time // when the status was said
	// openLabel is the status bar's count of what is open, openTimer its
	// pause; noteMarks the margin's marks of the notes (notes_marks.go)
	openLabel *linkLabel
	openTimer *uiTimer
	noteMarks map[int]color.Color
	beats     beatLayout // where the beats land, as last laid out (beat_place.go)

	// Lexington integration
	lexParser *LexingtonParser

	// Current cursor position for element detection
	currentElement string
}

func NewMainWindow(app *Application) *MainWindow {
	window := &MainWindow{
		fyneWindow:   app.fyneApp.NewWindow(T("Accolade")),
		app:          app,
		isFullscreen: false,
		findVisible:  false,
		lexParser:    NewLexingtonParser(),
	}

	window.settings = GetSettings()                  // shared with the preferences dialog
	window.storeFollowed = func(tags, strips bool) { // shared with the peers, shown again
		if tags {
			window.saveBreakdown()
		}
		if strips {
			window.writeSchedule()
		}
	}
	if inBrowser {
		window.keepUnsaved = window.keepDraft // a reload keeps an unsaved script's extras and choices with it
	}
	// the theme before the window is built: setting it later themes the
	// whole of every window again
	app.setColorScheme(window.settings.GetString("theme"))
	window.dock = newDock(window)
	window.mid.w = window
	window.setupUI()
	window.setupShortcuts()
	window.setupCallbacks()
	window.updateTitle()
	window.updateCurrentElement()
	window.updateStatusBar()
	window.startTips() // the status bar's tips (tips.go)

	return window
}

func (w *MainWindow) setupUI() {
	// Set window properties
	w.fyneWindow.SetTitle(T("Accolade"))
	w.fyneWindow.Resize(fyne.NewSize(1000, 600))
	w.fyneWindow.CenterOnScreen()

	// Create main text editor with Courier Prime font
	w.textEditor = newScriptEditor(w)
	w.textEditor.OnCursorChanged = w.onCursorChanged
	w.textEditor.OnHover = w.noteHover

	// the first text is New's in the preferences' language (its sample,
	// or the template in its words), put in before OnChanged is attached:
	// the window starts unchanged
	w.setLanguage("")
	w.textEditor.SetText(w.newScriptText(w.language))
	w.filledWith = w.textEditor.Text()

	// Apply Courier Prime font for screenplay formatting
	// the editor scrolls to keep the cursor in view; the theme override
	// carries the font settings
	w.editorView = container.NewThemeOverride(editor.NewPageScroll(w.textEditor, 0), newEditorTheme("", 0))

	// Create header bar with toolbar
	w.tooltips = tooltip.NewLayer()
	w.headerBar = NewHeaderBar(w)

	// Create search bar (initially hidden)
	w.searchBar = NewSearchBar(w)

	// Create toolbar container
	// the toolbar (the header bar) can be hidden, the search bar stays
	w.headerArea = container.NewVBox(w.headerBar.container, widget.NewSeparator())
	w.toolbarContainer = container.NewVBox(
		w.headerArea,
		w.searchBar.container,
	)

	// Create status bar with element indicator
	// Status bar: messages on the left (saved, auto-saved), the element
	// under the cursor and the script's statistics on the right
	small := func(text string) *widget.Label {
		l := widget.NewLabel(text)
		l.SizeName = theme.SizeNameCaptionText
		l.Importance = widget.LowImportance
		return l
	}
	w.statusLabel = small("")
	w.statusLabel.Wrapping = fyne.TextWrapWord // a phone's width: on more lines, not wider than the screen
	w.tabChip = newTabChip(w.takeHint)
	w.tabChip.Hide()
	w.statsLabel = small("")
	w.statsLabel.Alignment = alignEnd()
	w.statsLabel.Truncation = fyne.TextTruncateEllipsis // a narrow window shows what fits
	w.openLabel = newLinkLabel(w.showNotes)             // what is open: the Notes pane (notes_marks.go)
	w.openLabel.Importance = widget.WarningImportance
	w.openLabel.Hide()
	w.tipLabel = small("") // a tip now and then (tips.go)
	w.tipLabel.TextStyle.Italic = true
	w.tipLabel.Truncation = fyne.TextTruncateEllipsis
	w.tipLabel.Hide()
	w.statusBar = container.NewVBox(
		widget.NewSeparator(),
		container.New(rtlLayout(&statusRow{}), w.tabChip, w.statusLabel, w.statsLabel, w.openLabel, w.tipLabel),
	)
	w.bottom = container.NewVBox(w.newNoticeRow(), w.newOpenedAsBar(), w.newDropLine(), w.statusBar)

	w.relayout()

	// Apply initial settings
	w.applySettings()
}

func (w *MainWindow) setupShortcuts() {
	// Text editor shortcuts
	w.textEditor.OnChanged = w.onTextChanged
	w.setLanguage("")                      // the preferences' until a file says otherwise
	w.fyneWindow.SetOnDropped(w.onDropped) // drop a script or a PDF to open it

	// Lines are formatted when completed with Enter (editor.go)

	// Keyboard shortcuts are attached to the main menu items (see menus.go);
	// in Ribbon mode, with no menu bar, to the window (refreshMenu)
	w.refreshMenu()
	// the keys not on a menu item (keyPreview)
	if c, ok := w.fyneWindow.Canvas().(desktop.KeyPreviewCanvas); ok {
		c.SetOnKeyPreview(w.keyPreview)
	}
	focusFollowers.Store(w.fyneWindow.Canvas(), true) // its Tab scrolls to the focus (keyPreview)
	// Alt let go alone: the ribbon's key tips (ribbon.go), seen where the
	// keyboard is: an editor (attachVim), the ribbon, or nothing focused
	if c, ok := w.fyneWindow.Canvas().(desktop.Canvas); ok {
		c.SetOnKeyUp(func(k *fyne.KeyEvent) { w.altUp(k.Name) })
	}
}

// keyPreview sees each key before the focused widget: the commands'
// keys that are not on a menu item (Alt+Enter for full screen, F6 and
// Shift+F6 for the panes; commands.go); it reports whether it took the key.
func (w *MainWindow) keyPreview(key fyne.KeyName, mod fyne.KeyModifier) bool {
	keyArrived()
	logKey("pressed %s", (&desktop.CustomShortcut{KeyName: key, Modifier: mod}).ShortcutName())
	if t, ok := w.fyneWindow.Canvas().Focused().(*dockTab); ok && key == fyne.KeyF10 && mod == fyne.KeyModifierShift {
		t.showMenu(fyne.Position{}) // a dock tab's menu (dock.go)
		return true
	}
	w.altKey(key)           // Alt alone shows the ribbon's key tips
	if key == fyne.KeyTab { // the focus moves: a dialog's scroll follows it (keyboard.go)
		w.tabScrolls()
	}
	return w.previewKey(key, mod) || w.menuChord(key, mod)
}

// menuChord runs the command of a chord (Ctrl+W, Ctrl+Shift+F) where the
// ribbon replaces the menu bar, before the focused widget sees it. The
// menu bar's own keys go through Fyne's menu; without one they went to
// the focused widget first and on to the canvas only if it had none, so a
// widget that took shortcuts and kept them lost every chord (Joop, on the
// kiosk: no chord did anything, Alt's key tips did). A dialog keeps its
// keys, and a text field its copy, paste, undo and select all.
func (w *MainWindow) menuChord(key fyne.KeyName, mod fyne.KeyModifier) bool {
	if w.menuShortcuts == nil || mod&(fyne.KeyModifierControl|fyne.KeyModifierAlt|fyne.KeyModifierSuper) == 0 {
		return false
	}
	c := w.fyneWindow.Canvas()
	if c.Overlays().Top() != nil {
		return false
	}
	if textChord(key, mod) && c.Focused() != w.textEditor {
		return false
	}
	sc := &desktop.CustomShortcut{KeyName: key, Modifier: mod}
	m, ok := w.menuShortcuts[sc.ShortcutName()]
	if !ok {
		return false
	}
	logKey("ran %s", sc.ShortcutName())
	m.action()
	return true
}

// textChord: a chord a text field answers itself (copy, cut, paste, undo,
// redo, select all, and their Insert and Delete forms).
func textChord(key fyne.KeyName, mod fyne.KeyModifier) bool {
	switch mod {
	case fyne.KeyModifierShortcutDefault:
		switch key {
		case fyne.KeyC, fyne.KeyX, fyne.KeyV, fyne.KeyZ, fyne.KeyY, fyne.KeyA, fyne.KeyInsert:
			return true
		}
	case fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift:
		return key == fyne.KeyZ
	case fyne.KeyModifierShift:
		return key == fyne.KeyInsert || key == fyne.KeyDelete
	}
	return false
}

func (w *MainWindow) setupCallbacks() {
	// Window close callback
	var askClose func()
	askClose = func() {
		w.dock.keepSizes()  // the dock's width and split, for next time
		if w.bundleBusy() { // a save under way finishes first, then asks as ever
			w.setStatus(T("Saving..."))
			w.afterBundleWrites(askClose)
			return
		}
		if w.hasChanges || w.unsavedDocs() {
			showConfirmDialog(
				T("Unsaved Changes"),
				T("You have unsaved changes. Are you sure you want to close?"),
				func(confirmed bool) {
					if confirmed {
						w.fyneWindow.Close()
					}
				},
				w.fyneWindow,
			)
		} else {
			w.fyneWindow.Close()
		}
	}
	w.fyneWindow.SetCloseIntercept(askClose)
}

// TODO: Implement file drop handling when needed
// Fyne's drag and drop API may differ from GTK

func (w *MainWindow) applySettings() {
	// (the theme: NewMainWindow, before the window is built)

	// Apply editor settings
	w.applyEditorSettings()

	// Apply window settings

	// Apply font settings
	w.applyFontSettings()

	w.updateRevisionMarks() // since the last issue or all (revisions.go)
}

func (w *MainWindow) applyEditorSettings() {
	// the script editor always wraps at the window width (screenplays are
	// laid out in columns)
	w.textEditor.SetLineNumbers(w.settings.GetBoolean("show-line-numbers"))
	w.textEditor.SetTypewriter(w.settings.GetBoolean(typewriterPref))
	for _, d := range w.openDocs() {
		d.ed.SetTypewriter(w.textEditor.Typewriter())
	}
	setVisible(w.headerArea, w.settings.GetBoolean("toolbar-visible"))
	w.applyLook() // the header's rows or the ribbon
	// other editor keys (Preferences, the ribbon, the palette): the
	// keys' state starts again, in normal mode for vim and helix, and the
	// status line says which keys now
	if keys := w.editorKeys(); w.vim != nil && keys != w.keysApplied {
		first := w.keysApplied == ""
		w.keysApplied = keys
		w.vim.reset(keys != "standard")
		for _, d := range w.openDocs() { // the documents' editors too (document.go)
			d.vim.reset(keys != "standard")
		}
		if !first {
			w.setStatus(editorKeysStatus(keys))
		}
	}
	setVisible(w.statusBar, w.settings.GetBoolean("statusbar-visible"))
	// auto-indent (formatting the line on Enter) is read when Enter is pressed (editor.go)
	w.applyScriptFormat()
}

// setCarried makes c what the script brought and format its own format
// ("" the settings'), as a document is opened or made.
func (w *MainWindow) setCarried(c *carriedConf, format string) {
	if c == w.carried && format == w.ownFormat {
		return
	}
	w.carried, w.ownFormat = c, format
	if w.textEditor == nil {
		return
	}
	w.applyScriptFormat()
	if w.headerBar != nil && w.headerBar.format != nil {
		w.headerBar.showFormats()
	}
	w.ribbonRefresh()
}

// applyScriptFormat lays the editor out in the script format's columns.
func (w *MainWindow) applyScriptFormat() {
	w.textEditor.Format, w.textEditor.PageColumns = editorFormat(w.currentScriptFormat())
	if w.markdown { // prose: a column of text, no screenplay layout
		w.textEditor.Format, w.textEditor.PageColumns = nil, markdownColumns
	}
	w.textEditor.ElementStyle = editorStyles(w.currentScriptFormat())
	w.textEditor.Arrange = editorArrange(w.currentScriptFormat())
	if w.markdown {
		w.textEditor.ElementStyle = nil
	}
	w.textEditor.Refresh()
	w.shareMeta("format", w.scriptFormatKey())
	w.blocks = nil                                       // read again (formatHasBlocks)
	if key := w.scriptFormatKey(); key != w.menuFormat { // Format > Format Blocks: this format's
		made := w.menuFormat != ""
		w.menuFormat = key
		if made && w.fyneWindow != nil {
			w.refreshMenu()
		}
	}
}

func setVisible(o fyne.CanvasObject, visible bool) {
	if o == nil {
		return
	}
	if visible {
		o.Show()
	} else {
		o.Hide()
	}
}

func (w *MainWindow) applyFontSettings() {
	w.editorView.Theme = newEditorTheme(w.settings.GetString("font-family"), w.settings.GetInt("font-size"))
	w.editorView.Refresh()
	w.applyDocFonts(newEditorTheme(w.settings.GetString("font-family"), w.settings.GetInt("font-size")))
}

// LoadFile opens the file at path in the window (readFile, open_file.go):
// a script, a bundle, a Markdown document, or an import, unsaved; a PDF
// read in the background (openPDF).
func (w *MainWindow) LoadFile(filePath string) error {
	w.hideOpenedAs() // another file: a PDF's shows it again
	if isPDF(filePath) {
		w.openPDF(filePath)
		if !w.restoring {
			w.opened = true
		}
		return nil
	}
	// all read before anything changes: a file that cannot be read
	// leaves the window as it was
	r, err := w.readFile(filePath, pdfRead{})
	if err != nil {
		return err
	}
	w.showOpened(r)
	if !w.restoring {
		w.opened = true
	}
	return nil
}

// showOpened puts a document read (readFile) in the window: a script as
// its file has it, an import as a new script (or Markdown document) not
// saved yet, Save asking where (its name suggested), with what came with
// it kept (keepOpened).
func (w *MainWindow) showOpened(r opened) {
	// the views follow at the end (state.go)
	defer w.scriptChange()()
	text := r.text
	if r.imported && !r.markdown {
		// a re-import keeps the fix-up rules, offered again (fixup_dialog.go)
		var fix []rules.Correction
		text, fix = w.carryFixRules(w.textEditor.Text(), r.source, text)
		if len(fix) > 0 {
			defer w.offerFixRules(fix)
		}
	}
	w.newDocument() // read: a shared script stays with the peers
	w.forgetUnsavedSource()
	w.forgetUnsavedExtras()
	w.setBundle(r.bundle)
	// what an .accolade brought, for this script only (lexington_carried.go),
	// else its own formats, kept for it on this machine (format_local.go);
	// an import's layout
	w.setCarried(r.carried, r.ownFormat)
	// as chosen for it (View > Document Type), else as its extension says
	w.setMarkdown(r.markdown)
	w.takeOpened(r)
	w.setLanguage(r.lang) // none: the preferences', assumed
	w.suggestedForm = notBundle
	w.unsavedDir = r.dir // an imported document's pictures are beside it (importedPictures)
	if r.imported {
		w.looseUnsaved, w.cardsUnsaved, w.hideTitleUnsaved = "", "", false
	}
	var src []byte
	warn := false
	if r.before != "" { // the draft kept of the text before: with the source it had, in a .highland said once
		src = w.draftSource()
		warn = w.warnsHighland(r.path, []lb.File{{Name: versions.IndexName, Data: nil}})
	}
	text, said, err := w.keepOpened(text, r, src, warn)
	if warn && err == nil {
		w.highlandWarning(r.path)
	}
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
	}
	w.textEditor.SetText(text)
	if r.imported && r.markdown { // a document: from its start (a script's cursor stays where SetText puts it)
		w.textEditor.SetCursorOffset(0)
	}
	w.cancelAutoSave()                          // opened, not typed: nothing to save yet
	w.hasChanges = r.imported || r.before != "" // a bundle's: both texts the same again on the next save
	w.rememberRecent(r.recentPath())            // Open Recent opens (imports) it again
	if r.imported {
		w.hideNotice() // written by Lexington: read as written
		w.filledWith = w.textEditor.Text()
		if !r.markdown {
			w.startFixUp(r.source) // its Fix-Up tab, until saved (contextual.go)
		}
	}
	w.versionsChanged()
	w.breakdownGen++ // its tags read again (breakdown_view.go)
	w.updateBreakdown()
	w.menusAgain()
	if say := statusOf(said); say != "" { // (newDocument cleared it: what the opening started says its own)
		w.setStatus(say)
	}
	if !r.imported {
		w.checkLooseReading() // read otherwise than Lexington before 1.19 did? (loose_reading.go)
	}
	if r.notes {
		w.offerImportNotes(text) // its readings in doubt, noted (doubts_pane.go)
	}
	if r.dualNames {
		w.chooseDualNames(true)
		w.pagesAgain()
	}
	w.updateTitle()
}

// bundleScriptText is a screenplay bundle's text for the editor, given
// its text.fountain as stored (content) and read (text): the language's
// text, unless another app changed text.fountain since Accolade wrote it
// — then that, its force marks taken back, and before is the language's
// text it replaces.
func bundleScriptText(b *textBundle, content []byte, text string) (now, before string) {
	conf := b.lex()
	if b.native == "" {
		return conf.dialectFountain(text, b.lang), ""
	}
	native, _ := decodeScript(b.nativeText)
	if b.noText {
		return native, ""
	}
	theirs := conf.dialectFountain(text, b.lang)
	changed := theirs != native
	if h := b.ours.FountainHash; h != "" {
		changed = h != fountainHash(content) && changed
	}
	if !changed {
		return native, ""
	}
	return theirs, native
}

// importPDFAsync reads a screenplay's PDF in the background (a scanned
// one needs OCR, seconds a page), showing how far it is. Before scanned
// pages are read, it asks what language they are in, showing the one it
// guesses (the file name's: script.ru.pdf).
func (w *MainWindow) importPDFAsync(filePath string) {
	w.readPDFAsking(filePath, languageOf(filePath), func(chosen string, ocrText bool) {
		w.readPDFOpened(filePath, pdfRead{ocrLang: chosen, ocrText: ocrText})
	}, func() { w.readPDFOpened(filePath, pdfRead{}) })
}

// readPDFOpened reads a PDF in the background as how says (readFile),
// then shows it.
func (w *MainWindow) readPDFOpened(filePath string, how pdfRead) {
	what := T("the screenplay")
	if how.markdown {
		what = T("the text")
	}
	// what the reading looks at, taken now: the window goes on meanwhile
	d := &docFile{settings: w.settings, language: w.language, carried: w.carried}
	readInBackground(w, filePath, what, func(ctx context.Context, progress func(done, pages int)) (opened, []string, error) {
		how.ctx, how.progress = ctx, progress
		r, err := d.readFile(filePath, how)
		return r, r.skipped, err
	}, w.showOpened)
}

// readInBackground reads a PDF with read in the background, showing
// how far it is with a Cancel button (a long scanned one takes minutes),
// then gives done what it read and tells which pages were left out.
// what is what is put together at the end ("the screenplay").
func readInBackground[R any](w *MainWindow, filePath, what string,
	read func(ctx context.Context, progress func(done, pages int)) (R, []string, error), done func(R)) {
	bar := widget.NewProgressBar()
	label := wrappedLabel(T("Reading %s...", filepath.Base(filePath)))
	ctx, cancel := context.WithCancel(context.Background())
	cancelBtn := widget.NewButton(T("Cancel"), cancel)
	d := dialog.NewCustomWithoutButtons(T("Importing PDF"), container.NewVBox(label, bar, container.NewCenter(cancelBtn)), w.fyneWindow)
	d.SetOnEscape(cancel)
	showDialogWide(w.fyneWindow, d, 520)
	finished := make(chan struct{})
	w.imported = finished
	go func() {
		defer close(finished)
		defer cancel()
		pacer := &progressPacer{last: time.Now()}
		res, skipped, err := read(ctx, func(n, pages int) {
			uiDo(func() {
				bar.SetValue(float64(n) / float64(max(pages, 1)))
				label.SetText(T("Read %d of %d pages", n, pages))
				if n == pages {
					label.SetText(T("Read all pages; putting %s together...", what))
				}
			})
			pacer.yield()
		})
		uiDo(func() {
			d.Hide()
			if ctx.Err() != nil && errors.Is(err, context.Canceled) {
				return // cancelled: nothing to show
			}
			if err != nil {
				showErrorDialog(fmt.Errorf(T("could not import %s: %v"), filepath.Base(filePath), err), w.fyneWindow)
				return
			}
			done(res)
			if len(skipped) > 0 {
				showInfoDialog(T("Some pages were left out"),
					T("These pages could not be read:\n%s", skippedSummary(skipped)), w.fyneWindow)
			}
		})
	}()
}

// progressPacer gives the browser its page back between pages of a
// PDF read, so the progress bar is seen to move. A page read by OCR
// keeps the browser's one thread for seconds (tompouce has no yield
// of its own yet); a millisecond's sleep after it does not let the
// page draw, because the UI goroutine is still draining its queue
// when the reader wakes and takes the thread again — the bar sat at
// 0% for a whole 112-page scan that way. So after a slow page the
// reader sleeps long enough for the queued update to draw and the
// page to take input (Cancel included); after a fast page (a text
// layer) it only yields as pace does, so a long text PDF is not
// slowed page by page. The update is queued before the sleep, or
// there is nothing new to draw.
type progressPacer struct {
	last   time.Time
	now    func() time.Time
	sleep  func(time.Duration)
	hidden func() bool // the tab is in the background (pageHidden)
	turn   func()      // one unclamped event-loop turn (browserTurn)
}

// yield is called after a page's progress is queued for the UI.
func (p *progressPacer) yield() {
	now := time.Now
	if p.now != nil {
		now = p.now
	}
	t := now()
	slow := t.Sub(p.last) >= 200*time.Millisecond
	p.last = t
	if !pace.On.Load() {
		return
	}
	hidden := pageHidden
	if p.hidden != nil {
		hidden = p.hidden
	}
	if hidden() {
		// Background tab: timers are clamped (a 50 ms sleep wakes a
		// second later, a minute later under intensive throttling)
		// and nothing repaints, so sleeping only stalls the read —
		// it sat at 52% that way. One MessageChannel turn instead:
		// queued UI work runs, the read keeps its speed, and the bar
		// shows where it got to when the tab is looked at again.
		turn := browserTurn
		if p.turn != nil {
			turn = p.turn
		}
		turn()
		p.last = now()
		return
	}
	if !slow {
		pace.YieldNow()
		return
	}
	sleep := time.Sleep
	if p.sleep != nil {
		sleep = p.sleep
	}
	sleep(50 * time.Millisecond)
	p.last = now() // the sleep is not the next page's work
}

// skippedSummary is the pages left out of a PDF read, for the dialog
// that tells of them: the first few by name, and how many more there
// were — a scan that failed on a hundred pages does not list them all.
func skippedSummary(skipped []string) string {
	const shown = 5
	if len(skipped) <= shown {
		return strings.Join(skipped, "\n")
	}
	return strings.Join(skipped[:shown], "\n") + "\n" +
		T("… and %d more pages", len(skipped)-shown)
}

func (w *MainWindow) SaveFile() error {
	w.relinkAfterEdit(w.srcDoc)           // the source edited: its links looked at again (relink.go)
	if err := w.storeDocs(); err != nil { // the source in the main editor, with the script (document.go)
		return err
	}
	if w.currentFile == "" {
		return w.SaveFileAs()
	}
	if err := w.saveToFile(w.currentFile); err != nil {
		return err
	}
	saySaved(w)
	if inBrowser { // kept in the browser, and a copy to download
		p := w.currentFile
		w.afterBundleWrites(func() { offerDownload(p) })
	}
	return nil
}

func (w *MainWindow) SaveFileAs() error {
	// the type first, then where (saveas_dialog.go); the browser asks
	// the name there, for the download
	w.showSaveAs()
	return nil
}

func (w *MainWindow) saveToFile(filePath string) error {
	w.countsNow()
	data, nativeData, utf8Instead := w.encodeFor(filePath, w.textEditor.Text())
	if err := w.writeScript(filePath, data, nativeData); err != nil {
		return fmt.Errorf(T("failed to write file: %v"), err)
	}
	w.keepLinkBase(filePath) // the source its links were looked at against, for its next opening (relink.go)
	if utf8Instead {
		w.format.Windows1252 = false
		w.setStatus(T("Saved as UTF-8: Windows-1252 cannot hold every character now in the script"))
	}

	w.cancelAutoSave()
	w.hasChanges = false
	w.endFixUp() // saved: the Fix-Up tab goes (contextual.go)
	w.updateTitle()
	return nil
}

// writeScript writes the script's text to filePath: into the bundle it
// came from or a new one for a bundle's name (bundle.go), else as a plain
// file (a bundle saved under a plain name leaves the bundle, its source
// kept by Accolade).
func (w *MainWindow) writeScript(filePath string, data, native []byte) error {
	if w.writesBundle(filePath) {
		form := w.bundleForm // as Save As or Rename chose it, else as the file is
		if inBrowser && (form == bundleFolder || form == notBundle && bundleKindOf(filePath) == bundleFolder) {
			return errors.New(T("a bundle folder cannot be saved in the browser: use .accolade or .textpack"))
		}
		gen := w.bundleGen
		save, err := w.bundleSaveOf(filePath, data, native)
		if err != nil {
			return err
		}
		save.form = form
		extra := save.extra
		var source []byte
		if w.bundle == nil { // and its source (relocate.go)
			source = w.carrySource
		}
		warn := w.warnsHighland(filePath, extra) || (source != nil && w.warnsHighland(filePath, []lb.File{{Name: bundleSourceName, Data: source}}))
		w.plainBundle = ""
		save.extra, save.source, save.highlandWarned = extra, source, warn
		// in the background (bundle_queue.go): an error makes the script
		// unsaved again
		w.queueBundle(bundleJob{
			run: func(b *textBundle) (*textBundle, error) {
				return saveBundleText(b, filePath, save)
			},
			done: func(err error) {
				if err == nil && warn {
					w.highlandWarning(filePath)
				}
				if err != nil && w.bundleGen == gen {
					w.saveFailed(filePath, err)
				} else if err != nil {
					w.setStatus(T("Could not save %s: %s", filepath.Base(filePath), err.Error()))
				}
			},
		})
		return nil
	}
	if err := writeFileAtomic(filePath, data); err != nil {
		return err
	}
	if b := w.bundle; b != nil {
		entry, src := w.bundleSource()
		w.setBundle(nil)
		if err := w.leftBundle(b, filePath, entry, src); err != nil {
			return err
		}
	}
	if bundleKindOf(filePath) != notBundle {
		w.plainBundle = filePath
	}
	return nil
}

func (w *MainWindow) OpenFile() {
	if inBrowser {
		pickFile(openExtensions(), w.openOrOffer)
		return
	}
	fileDialog := dialog.NewFileOpen(func(closer fyne.URIReadCloser, err error) {
		if err != nil || closer == nil {
			return
		}

		filePath := closer.URI().Path()
		defer closer.Close()
		w.openOrOffer(filePath) // a version of the script here offered as one (versions_offer.go)
	}, w.fyneWindow)

	// what Accolade opens: scripts, Markdown, Final Draft, PDF, by kind
	// a scan opens as a screenplay (openPDF): its entry is in that group
	setPickFilters(fileDialog, openExtensions(), w.preferredKind(), kindScreenplay)
	showPicker(fileDialog, w.fyneWindow)
}

// OpenBundleFolder opens a bundle in its folder form: an .accolade or
// .highland unzipped, a .textbundle, or any folder holding a text.fountain
// or text.md (docs/FORMAT.md). Open… opens one too, by its text file.
func (w *MainWindow) OpenBundleFolder() {
	d := dialog.NewFolderOpen(func(u fyne.ListableURI, err error) {
		if err != nil || u == nil {
			return
		}
		w.openPath(u.Path())
	}, w.fyneWindow)
	if w.currentFile != "" {
		if l, err := storage.ListerForURI(storage.NewFileURI(filepath.Dir(w.currentFile))); err == nil {
			d.SetLocation(l)
		}
	}
	d.Show()
}

// openPath opens a file (a script, a Final Draft document, a PDF): in
// this window if it holds only what it was filled with (the sample
// script, an import not edited since), else in a new one, so that
// nothing unsaved is replaced.
func (w *MainWindow) openPath(path string) {
	if isTOMLFile(path) { // its editor (toml_open.go); the script stays
		w.openTOMLFrom(path)
		return
	}
	w.withTarget(func(target *MainWindow) {
		if err := target.LoadFile(path); err != nil {
			showErrorDialog(fmt.Errorf(T("failed to open %s: %v"), filepath.Base(path), err), target.fyneWindow)
		}
	})
}

// withTarget gives the window something new goes in: this one if it
// holds nothing of its own (no file, no edits beyond what it was filled
// with), else a new window; in the browser, which has one window, this
// one after asking.
func (w *MainWindow) withTarget(then func(*MainWindow)) {
	switch w.targetFor(inBrowser) {
	case targetHere:
		then(w)
	case targetAsk:
		title, msg := w.replaceQuestion()
		showConfirmDialog(title, msg,
			func(ok bool) {
				if ok {
					then(w)
				}
			}, w.fyneWindow)
	default:
		then(w.app.newWindow())
	}
}

// Where something new goes (withTarget).
const (
	targetHere = iota // this window
	targetAsk         // this window, after asking (the browser's one)
	targetNew         // a new window
)

// targetFor is where something new goes, in the browser or not.
func (w *MainWindow) targetFor(browser bool) int {
	// a shared script is never replaceable: it is the peers' too
	untouched := !w.hasChanges || w.currentFile == "" && w.textEditor.Text() == w.filledWith
	switch {
	case w.currentFile == "" && untouched && w.shared == nil || w.app == nil:
		return targetHere
	case browser && untouched && w.shared == nil:
		// a file open as it was saved (a sample just opened): nothing to
		// lose, and the browser has one window; asking about "changes not
		// saved" was wrong
		return targetHere
	case browser:
		return targetAsk
	}
	return targetNew
}

// replaceQuestion is what the browser asks before something else takes
// the window's script's place.
func (w *MainWindow) replaceQuestion() (title, msg string) {
	if w.shared != nil {
		return T("Leave the Shared Script?"), T("You edit this script together with others. Open the other one here instead? The shared script stays with them, as it is; its link brings you back to it.")
	}
	return T("Replace the Script?"), T("The script here has changes not saved. Replace it? (Save first to keep it.)")
}

// onDropped opens the files dropped on the window, as Highland does;
// one that resembles the script here is offered as a version of it
// (versions_offer.go).
func (w *MainWindow) onDropped(_ fyne.Position, uris []fyne.URI) {
	for _, u := range uris {
		if u.Scheme() == "file" {
			w.openOrOffer(u.Path())
		}
	}
}

func (w *MainWindow) NewFile() { w.newFile(false) }

// NewEmptyFile starts a script with nothing in it, not even the sample
// (Ctrl+Alt+N, or Alt and the New button).
func (w *MainWindow) NewEmptyFile() { w.newFile(true) }

// newFile starts a new script, the sample one or an empty one, asking
// first if the script has unsaved changes.
func (w *MainWindow) newFile(empty bool) {
	w.hideOpenedAs()
	if w.hasChanges {
		showConfirmDialog(
			T("Unsaved Changes"),
			T("You have unsaved changes. Create a new file anyway?"),
			func(confirmed bool) {
				if confirmed {
					w.createNewFile(empty)
				}
			},
			w.fyneWindow,
		)
	} else {
		w.createNewFile(empty)
	}
}

// editorKeys is how the editor's keys work: "standard", "vim" or
// "helix" (an older "vim-mode" setting is vim).
func (w *docFile) editorKeys() string {
	if w == nil || w.settings == nil {
		return "standard"
	}
	switch k := w.settings.GetString("editor-keys"); k {
	case "vim", "helix":
		return k
	}
	if w.settings.GetBoolean("vim-mode") {
		return "vim"
	}
	return "standard"
}

// setLanguage makes the script's language lang ("" for the one in the
// preferences): its scene headings in the editor and exports.
func (w *MainWindow) setLanguage(lang string) {
	conf := w.lex()
	lang = w.languageFor(conf, lang)
	w.language, w.newLanguage = lang, ""
	if w.headerBar != nil && w.headerBar.place != nil {
		// the place button in the language: BIN./BUI. in Dutch
		if _, _, both, ok := placeWords(conf.headers(lang)); ok {
			w.headerBar.place.SetText(both)
		}
	}
	w.ribbonRefresh() // its place button too
	if w.textEditor != nil {
		w.textEditor.SceneStarts = conf.starts(lang)
		w.textEditor.Dialect = fountain.NewDialect(conf.Language(lang))
		w.textEditor.LanguageRTL = conf.RTL(lang) // for a line with no direction of its own
		w.textEditor.Refresh()
	}
	w.shareMeta("language", lang)
}

// preferredLanguage is the preferences' language for new scripts, as
// setLanguage takes it.
func (w *docFile) preferredLanguage() string {
	if w.settings == nil || !w.lex().knows(w.settings.GetString("script-language")) {
		return "en"
	}
	return w.settings.GetString("script-language")
}

// sceneStarts are what scene headings start with in the script's
// language (English without a window).
func (w *MainWindow) sceneStarts() []string {
	if w == nil {
		return nil
	}
	return w.lex().starts(w.language)
}

// newScriptTemplate is what a new script starts with: a title page and
// a scene to write over.
func newScriptTemplate() string { return defaultScript(time.Now()) }

func (w *MainWindow) createNewFile(empty bool) {
	// the views follow at the end (state.go)
	defer w.scriptChange()()
	w.newDocument()
	w.forgetUnsavedSource()
	w.setMarkdown(false)
	w.format = fileFormat{} // a new script is UTF-8
	w.everySectionBeat = false
	w.docLanguage = ""
	// the language picked last: New in:'s, else the script's (Script
	// Language), else the preferences'
	w.setLanguage(w.newFileLanguage())
	text := w.newScriptText(w.language) // its own sample, or the template in it (new_template.go)
	if empty {
		text = ""
	}
	w.textEditor.SetText(text)
	w.currentFile, w.plainBundle = "", ""
	// saved, a script in another language than the preferences' says so
	w.suggestedName, w.suggestedForm = "", notBundle
	w.languageSaid = w.language != w.preferredLanguage() || w.language != w.lex().standard()
	if w.languageSaid {
		w.nameLanguage(w.language)
	}
	w.looseUnsaved, w.cardsUnsaved, w.hideTitleUnsaved = "", "", false
	w.hideNotice()
	w.setBundle(nil)
	w.setCarried(nil, w.newFormat) // New as:'s, else the settings' (format_local.go)
	w.hasChanges = false
	w.menusAgain()
}

// menusAgain makes the menus and the ribbon again, and lays the window
// out, for what the document or the settings now have.
func (w *MainWindow) menusAgain() {
	defer w.mainDocChanged() // the views in sight follow at the end (state.go)
	if w.fyneWindow == nil {
		return
	}
	w.refreshMenu()
	w.relayout()
	if w.textEditor != nil {
		w.textEditor.RedrawMarks() // the marks the document has (the tags', the revisions')
	}
}

// statusRow lays out the status bar: the Tab chip of a hint, if shown;
// the message as wide as it is, or wrapped if it is wider than the bar
// (a phone's); the statistics in what is left, cut to fit. A long
// message never makes the window wider.
type statusRow struct{ width float32 } // the width laid out last

// statsMin is how wide the statistics are at least to be shown.
const statsMin = 60

func (*statusRow) natural(l *widget.Label) float32 {
	if l.Text == "" {
		return 0
	}
	return fyne.MeasureText(l.Text, theme.CaptionTextSize(), l.TextStyle).Width + 2*theme.InnerPadding() + 1
}

// fit gives the message its width in a bar so wide, and its height for it.
func (r *statusRow) fit(msg *widget.Label, width float32) float32 {
	mw := min(r.natural(msg), width)
	msg.Resize(fyne.NewSize(mw, msg.Size().Height))
	msg.Resize(fyne.NewSize(mw, msg.MinSize().Height))
	return mw
}

// chipWidth is how wide the chip is, 0 hidden.
func chipWidth(chip fyne.CanvasObject) float32 {
	if !chip.Visible() {
		return 0
	}
	return chip.MinSize().Width
}

func (r *statusRow) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	chip, msg, stats, open := objs[0], objs[1].(*widget.Label), objs[2], objs[3]
	if ow := chipWidth(open); ow > 0 { // what is open, at the end: the stats in what is left
		open.Resize(open.MinSize())
		open.Move(fyne.NewPos(size.Width-ow, 0))
		size.Width -= ow
	}
	r.width = size.Width
	cw := chipWidth(chip)
	chip.Move(fyne.NewPos(0, 0))
	chip.Resize(chip.MinSize())
	mw := r.fit(msg, max(size.Width-cw, 0))
	msg.Move(fyne.NewPos(cw, 0))
	mw += cw
	if tip := objs[4].(*widget.Label); tip.Visible() { // a tip: in what the statistics leave
		if msg.Text != "" {
			mw += theme.Padding()
		}
		room := size.Width - mw - r.natural(objs[2].(*widget.Label))
		tw := min(r.natural(tip), room)
		if room < 2*statsMin {
			tw = 0 // no room: none
		}
		tip.Move(fyne.NewPos(mw, 0))
		tip.Resize(fyne.NewSize(tw, tip.MinSize().Height))
		mw += tw
	}
	if left := size.Width - mw; left >= statsMin || msg.Text == "" {
		stats.Show()
		stats.Move(fyne.NewPos(mw, 0))
		stats.Resize(fyne.NewSize(left, stats.MinSize().Height))
	} else {
		stats.Hide() // the message first
	}
}

func (r *statusRow) MinSize(objs []fyne.CanvasObject) fyne.Size {
	chip, msg, stats, open := objs[0], objs[1].(*widget.Label), objs[2], objs[3]
	h := stats.MinSize().Height
	if cw := chipWidth(chip); cw > 0 {
		h = max(h, chip.MinSize().Height)
	}
	if chipWidth(open) > 0 {
		h = max(h, open.MinSize().Height)
	}
	if msg.Text != "" {
		if r.width > 0 {
			r.fit(msg, max(r.width-chipWidth(chip), 0))
		}
		h = max(h, msg.Size().Height)
	}
	return fyne.NewSize(statsMin, h)
}

// UI operations
func (w *MainWindow) Show() {
	w.fyneWindow.Show()
}

func (w *MainWindow) IsEmpty() bool {
	return strings.TrimSpace(w.textEditor.Text()) == ""
}

func (w *MainWindow) HasUnsavedChanges() bool {
	return w.hasChanges
}

// kept is the script in a window as the web version keeps it, for after
// a reload (browser_js.go).
type kept struct {
	Text     string `json:"text"`
	Language string `json:"language,omitempty"`
	File     string `json:"file,omitempty"` // in the browser's memory (kept too)
	Name     string `json:"name,omitempty"` // an import's name to save it as
	Markdown bool   `json:"markdown,omitempty"`
	Source   string `json:"source,omitempty"` // the source of a script not saved yet (its kept copy)
	Extras   string `json:"extras,omitempty"` // its drafts (their kept copy: extras.go)
	// a script not saved yet: its own choices, which no file keeps for it
	// (the name once, dualnames_choice.go; the title page template)
	DualNames string `json:"dualNames,omitempty"`
	TitlePage string `json:"titlePage,omitempty"`
}

// keepDraft keeps the window's script in the browser, if it is the
// writer's own (keepsOwnDraft): a joined one is kept as the session's
// state only (keepSharedState), so joining never overwrites the script
// kept before.
func (w *MainWindow) keepDraft() {
	if keepsOwnDraft(w.shared) {
		keepDraft(w.draft())
	}
}

// draft is the window's script as the web version keeps it.
func (w *MainWindow) draft() kept {
	d := kept{Text: w.textEditor.Text(), Language: w.language, File: w.currentFile, Name: w.suggestedName, Markdown: w.markdown}
	if w.currentFile == "" {
		d.Source, d.Extras = w.unsavedSource, w.unsavedExtras
		d.DualNames, d.TitlePage = w.dualNames, w.titleChoice
	}
	return d
}

// restore puts a kept script back: its file again, if it still has it,
// with the changes not saved. A file opened in this session comes
// first: the kept draft is not painted over it (an .fdr reads
// synchronously and is in the editor before restore runs; a PDF reads
// in the background and only ever landed after it).
func (w *MainWindow) restore(d kept) {
	if w.opened {
		return
	}
	// the views follow at the end (state.go)
	defer w.scriptChange()()
	w.newDocument()
	if d.File != "" {
		w.restoring = true
		err := w.LoadFile(d.File)
		w.restoring = false
		if err == nil {
			if d.Text != w.textEditor.Text() {
				w.textEditor.SetText(d.Text)
				w.checkLooseReading()
			}
			w.setStatus(T("Your script, as this browser kept it"))
			return
		}
	}
	w.setLanguage(d.Language)
	w.setMarkdown(d.Markdown)
	w.dualNames, w.titleChoice = d.DualNames, d.TitlePage
	w.textEditor.SetText(d.Text)
	w.checkLooseReading() // (asked again after a reload: a script not saved keeps no answer)
	w.suggestedName = d.Name
	w.unsavedSource = ""
	if _, err := os.Stat(d.Source); d.Source != "" && err == nil {
		w.unsavedSource = d.Source
	}
	w.unsavedExtras = ""
	if _, err := os.Stat(d.Extras); d.Extras != "" && err == nil {
		w.unsavedExtras = d.Extras
	}
	w.updateTitle()
	w.setStatus(T("Your script not saved yet, as this browser kept it"))
}

// draftPause is how long typing pauses before the browser keeps the
// script (browser_js.go's keepDraft).
const draftPause = time.Second

func (w *MainWindow) onTextChanged(text string) {
	w.hasChanges = true
	if w.llm != nil {
		w.llm.changed() // AI ghost text follows the writing (llm_ghost.go)
	}
	if inBrowser && keepsOwnDraft(w.shared) { // kept when typing pauses: the whole script is written each time
		w.debounce(&w.draftTimer, draftPause, func() {
			w.keepDraft()
		})
	}
	w.shareEdit(text)
	w.updateTitle()
	own := w.docWriting() // a document in the main editor wrote this: it says its own status (mainChanged)
	if !own {
		w.updateStatusBar()
		w.updateCurrentElement()
	}
	w.scheduleSceneNumbers()
	w.scheduleRevisionMarks()
	w.scheduleDiffs() // the differences stepped through (revision_diffs.go)
	w.scheduleBreakdown()
	w.scheduleOpen()    // what is open: the status bar's count, the margin's marks (notes_marks.go)
	w.dock.edited(text) // the panes in the dock (dock.go)
	if w.cardsShown() {
		w.cards.update(text)
	}
	w.stripEdited() // the timeline strip, once typing pauses
	if w.stripsShown() {
		w.stripboard.update()
	}
	w.followSource()
	w.tableReadEdited()  // the Table Read reads it again (tableread_view.go)
	w.docsFollowScript() // the notes or source kept in it, open as documents (document.go)
	if w.scriptInMain() {
		if w.previewVisible && w.previewPane != nil {
			w.updateLivePreview()
		}
		if w.searchBar != nil && w.searchBar.IsVisible() {
			w.searchBar.updateSearch() // the matches move with the text
		}
	}

	w.followText(text) // the preview's pages (pagefollow.go)
	w.citeFollow(true) // the @ list (cite_complete.go)
	w.ribbonFollow()   // a lock or a source block changes what it can give
	w.scheduleAutoSave()
}

func (w *MainWindow) updateTitle() {
	w.refreshDropLine()
	w.titleOf = w.frontKey()
	title := T("Accolade")
	// the script's stage after its name, as refreshStage found it last
	// (stages.go: not on every keystroke)
	stage := ""
	if w.stages.shown != stageNone && !w.markdown {
		stage = " · " + w.stages.shown.String()
	}

	if w.currentFile != "" {
		filename := filepath.Base(w.currentFile) + stage
		if w.hasChanges {
			title = T("• %s - Accolade", filename)
		} else {
			title = T("%s - Accolade", filename)
		}
	} else if w.suggestedName != "" {
		title = T("• %s (not saved yet)%s - Accolade", w.suggestedName, stage)
	} else if w.hasChanges {
		title = T("• Untitled%s - Accolade", stage)
	} else if stage != "" {
		title = T("Untitled%s - Accolade", stage)
	}
	if d := w.midDoc(); d != nil { // the document in the main editor first (middle.go)
		mark := ""
		if d.dirty() {
			mark = "• "
		}
		title = mark + d.title() + " — " + title
	}

	if w.midDoc() == nil && w.unsavedDocs() && !strings.HasPrefix(title, "• ") { // a document behind another tab, not written yet
		title = "• " + title
	}
	w.fyneWindow.SetTitle(title)
	if w.app != nil {
		w.app.refreshTray(false) // tray.go
	}
	if w.headerBar != nil {
		name := strings.TrimSuffix(title, " - Accolade")
		if name == "Accolade" {
			name = T("Untitled")
		}
		if stage != "" && w.narrow { // the stage first: a phone's bar cuts the name short
			mark, rest := "", strings.Replace(name, stage, "", 1)
			if r, ok := strings.CutPrefix(rest, "• "); ok {
				mark, rest = "• ", r
			}
			name = mark + w.stages.shown.String() + " · " + rest
		}
		w.headerBar.SetTitle(name)
		if w.ribbon != nil {
			w.ribbon.title.SetText(name)
		}
	}
}

func (w *MainWindow) updateStatusBar() {
	if w.statsLabel == nil {
		return // called while the window is being built
	}
	w.statusOf = w.frontKey()
	var text string
	// stale: the counts stand from before typing, counted after a pause
	stale := false
	if d := w.main(); d != nil && d.kind != docScript { // the document in the main editor (middle.go)
		text, stale = w.markdownStats(d, d.Text())
		text += " · " + d.kind.String() + ", " + d.where()
		if w.shared != nil && d.sharedAs() == "" {
			text += T(" · yours only, not shared")
		}
	} else if w.markdown {
		text, stale = w.markdownStats(w.textEditor, w.textEditor.Text())
	} else {
		script := w.textEditor.Text()
		st := computeStats(script, w.textEditor.CursorOffset(), w.sceneStarts())
		if _, ok := w.printedFor(script); !ok {
			w.followPrinted() // (the tests': counted at once)
		}
		if st.Pages > 0 { // the PDF's (printed_pages.go)
			st.Pages, st.Printed = w.pagesShown(script, countsOf(script, w.sceneStarts()))
		}
		text = st.String()
	}
	if w.currentElement != "" && w.currentElement != "empty" {
		text = T(w.currentElement) + " · " + text
	}
	if s := w.sharingStatus(); s != "" {
		text = s + " · " + text
	}
	w.statsLabel.SetText(text)
	if stale {
		w.countPending() // after the label: under the tests it runs at once
	} else {
		cancel(&w.countTimer)
	}
}

func (w *MainWindow) onCursorChanged() {
	if w.docWriting() { // a document kept in the script wrote there, the cursor kept (document.go)
		w.followSource()
		return
	}
	flowCursorMoved(w)
	if w.llm != nil {
		w.llm.changed()
	}
	if w.noteTipShown != "" && !w.markdown { // a chip's tip (a long press's) goes with a move
		w.showEditorTip("", fyne.Position{}, fyne.Size{})
	}
	w.updateCurrentElement()
	w.breakdownFollowCursor()
	w.scheduleSceneNumbers() // the heading just left
	w.updateStatusBar()      // the scene under the cursor
	w.followSource()         // the scene's passages
	if w.cardsDock != nil && w.paneInSight("cards") {
		w.cardsDock.follow() // the scene's card
	}
	w.stripCursor() // the timeline strip's lit scene
	if w.ribbon != nil && w.ribbon.selected == "Revision" {
		w.ribbonFollow() // the item at the cursor (revision_tab.go)
	}
	w.sayHere(false) // the line the others see this side on (session_tab.go)
	if w.cards != nil && w.cardsShown() {
		w.cards.follow() // the current card
	}
	// what Tab would complete or take from the source, or nothing once
	// it no longer applies
	w.showSuggestionHint()
	w.citeFollow(false) // the @ list goes with the cursor (cite_complete.go)
	w.citeTipAtCursor() // a phone's tap on a citation: its entry
}

func (w *MainWindow) updateCurrentElement() {
	e := w.mainEditor()
	if e == nil { // a view in the middle (middle.go)
		w.currentElement = ""
		return
	}
	text := e.Text()
	if text == "" {
		w.currentElement = "empty"
		return
	}

	line, _ := e.Buffer().Position(e.CursorOffset())
	if w.editorMarkdown() {
		kinds, ok := e.MarkdownKinds() // as the editor laid them out
		if !ok {
			kinds = isyntax.ClassifyMarkdown(strings.Split(text, "\n"))
		}
		w.currentElement = markdownNames[kinds[min(line, len(kinds)-1)]]
		return
	}
	kinds, ok := w.textEditor.TypingKinds() // as the editor laid them out
	if !ok || !slices.Equal(w.textEditor.SceneStarts, w.sceneStarts()) || w.textEditor.Dialect != w.dialect() {
		kinds = syntax.ClassifyTypingIn(strings.Split(text, "\n"), w.sceneStarts(), w.dialect(), line)
	}
	w.currentElement = elementNames[kinds[min(line, len(kinds)-1)]]
	if cueHere(w) { // Tab made it a cue (keyflow.go)
		w.currentElement = elementNames[syntax.Character]
	}
	w.followTitlePage(line) // the Title Page tab (contextual.go)
	if w.headerBar != nil {
		w.headerBar.showElement(w.currentElement)
		if w.ribbon != nil {
			w.ribbon.showElement(w.currentElement)
		}
	}
}

// elementNames are the elements' names in the status bar.
var elementNames = map[isyntax.Kind]string{
	isyntax.Action: TL("Action"), isyntax.Empty: TL("Empty"), syntax.TitlePage: TL("Title Page"),
	syntax.SceneHeading: TL("Scene Heading"), syntax.Character: TL("Character"),
	syntax.Parenthetical: TL("Parenthetical"), syntax.Dialogue: TL("Dialogue"),
	syntax.Transition: TL("Transition"), syntax.Centered: TL("Centered"), syntax.Section: TL("Section"),
	syntax.Synopsis: TL("Synopsis"), syntax.Note: TL("Note"), syntax.PageBreak: TL("Page Break"),
	syntax.Lyrics: TL("Lyrics"),
}

// previewPDF prints the script as the PDF export does, with the page
// setup, and shows its pages in the page view, with the page setup
// they are made with: a change in it makes them again.
func (w *MainWindow) previewPDF() {
	w.makePreviewPDF()
}

func (w *MainWindow) makePreviewPDF() {
	dir, err := previewTemp()
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	name := w.pdfName()
	out := filepath.Join(dir, name)
	content := w.textEditor.Text()
	job := w.outputJob(w.pageSetup(), "pdf", content, nil)
	job.lines = true // the pages' lines, to follow the edits
	line := w.previewLine()
	w.setStatus(T("Preparing the PDF..."))
	gen := w.previewGen.Add(1)
	w.pagesWant, w.pagesComing = w.scriptKey(), gen // the pages describe the script (state.go)
	previewsMaking.Add(1)
	go func() {
		defer previewsMaking.Add(-1)
		d, err := drawScript(content, out, job)
		scripts := unshapedScripts(content, job.lang())
		uiDo(func() { // the UI's turn: in the tests this runs beside them
			if gen != w.previewGen.Load() { // made again since
				os.RemoveAll(dir)
				return
			}
			w.pagesComing = 0
			if err != nil {
				os.RemoveAll(dir)
				w.setStatus("")
				w.showPDFError(err)
				return
			}
			w.setStatus(T("PDF preview shown"))
			v := w.showPages(d, T("Preview: %s", name), out, name, line.box)
			w.pagesPreview = true
			v.remake = func() {
				line.refresh()
				w.makePreviewPDF()
			}
			note, acts := w.shapingNote(scripts, content, job)
			v.setNote(note, acts...)
			v.setupLine = line
			v.followLook()
			newPageFollow(w, v, content, d)
			if text := w.textEditor.Text(); text != content { // typed meanwhile
				v.follow.edited(text)
			}
			w.ribbonRefresh() // its Setup, Refresh
			pagesShown(v)
		})
	}()
}

// printFile prints an HTML file: in the browser's print dialog (the web
// version), or opened in the system's browser to print from there.
// previewsMaking counts Preview PDFs being made in the background; tests
// wait for none before the next test starts.
var previewsMaking atomic.Int32

var printFile = func(path string) { openFile(path) }

// printScript prints the script as Lexington's HTML lays it out, through
// the browser: its fonts have every script, and its print dialog saves a
// PDF too.
func (w *MainWindow) printScript() {
	dir, err := os.MkdirTemp("", "accolade-print-")
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	out := filepath.Join(dir, "script.html")
	content := w.textEditor.Text()
	job := w.outputJob(w.pageSetup(), "html", content, nil)
	w.setStatus(T("Preparing to print..."))
	inBackground(func() error { return exportAs(content, out, "html", job) }, func(err error) {
		if err != nil {
			showErrorDialog(fmt.Errorf(T("could not prepare the script to print: %v"), err), w.fyneWindow)
			return
		}
		w.setStatus(T("Print: choose a printer, or Save as PDF"))
		noteOutput()
		printFile(out)
	})
}

// openFile opens a file in the system's viewer for that kind of file.
var openFile = func(path string) { systemOpen(path) }

// systemOpen opens a file in the system's viewer for its kind, a folder
// in its file manager (Fyne's OpenURL: xdg-open, open, or Windows'
// handler for file:// addresses).
func systemOpen(path string) {
	fyne.CurrentApp().OpenURL(fileAddress(path))
}

// fileAddress is the file:// address of an absolute path: the path escaped as an
// address's (a space, #, % in a name), a Windows drive's as /C:/….
func fileAddress(path string) *url.URL {
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p // C:/Users/… (a network share's //server/… already has it)
	}
	return &url.URL{Scheme: "file", Path: p}
}

// openFolder opens a folder in the system's file manager (none in the
// browser, which has no folders to show: never offered there).
var openFolder = func(dir string) { systemOpen(dir) }

// setContent shows content in the window, with the tooltip layer over it.
func (w *MainWindow) setContent(content fyne.CanvasObject) {
	w.fyneWindow.SetContent(container.New(&windowLayout{w: w}, content, w.exPopup().layer, w.citePopup().layer, w.complPop().layer, w.tooltips))
}

// relayout puts the window together: the toolbar and the status bar,
// the outline and notes on the left if shown, the editor.
func (w *MainWindow) relayout() {
	for _, v := range []*pageView{w.pages, w.mdPagesView()} { // their bars: the Menus look's
		if v != nil {
			v.followLook()
		}
	}
	if w.cards != nil {
		w.cards.followLook()
	}
	var center fyne.CanvasObject = w.scriptView() // with the timeline strip over it, if on
	if !w.scriptInMain() {
		// another middle tab in front: w.mid.center below puts it there
	} else if w.pagesVisible && w.pages != nil && !w.mid.has("pages") { // (a phone's are a tab of their own)
		split := hsplit(center, w.pages, 0.5)
		center = split
	} else if w.previewVisible && w.previewPane != nil && w.narrow {
		// a phone: the Live Preview under the text, still in sight while
		// writing (beside it, the two asked for more than the width: a
		// 380 phone's window grew to 429)
		split := container.NewVSplit(center, narrowFit(w.previewPane.box))
		split.Offset = 0.5
		center = split
	} else if w.previewVisible && w.previewPane != nil {
		split := hsplit(center, w.previewPane.box, 0.55)
		center = split
	}
	center = w.mid.center(center) // the tab in front, under the middle's tabs
	side := w.dock.object()       // dock.go
	var left fyne.CanvasObject
	if side != nil && w.narrow {
		// a phone: the panes under the script, both in sight, the split
		// where it was (a pane beside the script left it no room); the
		// sheet's row has a button making it taller (dock.go)
		offset := paneHalf
		if w.paneSplit != nil {
			offset = w.paneSplit.Offset
		}
		if w.sheetDown { // its row alone (dock.slot hides the pane)
			offset = 1
		}
		w.paneSplit = container.NewVSplit(center, narrowFit(side))
		w.paneSplit.Offset = offset
		w.showPaneSize()
		center = w.paneSplit
	} else if side != nil {
		// beside the script, in a split the writer can drag (Joop: the
		// side panes could not change size); the width stays across
		// relayouts and sessions (dock.keepSizes)
		offset := w.settings.GetFloat(dockWidthPref)
		if offset <= 0.05 || offset >= 0.9 {
			offset = sidePaneDefault
		}
		// (on the right, the start, in a right-to-left interface)
		w.sideSplit = hsplit(side, center, offset)
		center = w.sideSplit
	} else {
		w.sideSplit = nil
	}
	// the objects in the order they are seen, which is the order Tab and
	// screen readers go through them (NewBorder puts the centre first:
	// Tab went from the editor to the toolbar, the side panel came last)
	objects := []fyne.CanvasObject{w.toolbarContainer}
	if left != nil {
		objects = append(objects, left)
	}
	objects = append(objects, center, w.bottom)
	w.frame = container.New(layout.NewBorderLayout(w.toolbarContainer, w.bottom, left, nil), objects...)
	var content fyne.CanvasObject = w.frame
	if w.isFullscreen {
		// the way back, in sight (not only Ctrl+Shift+F)
		leave := widget.NewButtonWithIcon(T("Leave full screen"), theme.ViewRestoreIcon(), w.toggleFullscreen)
		leave.Importance = widget.LowImportance
		// a row of its own above the content, not floating over it: floating
		// it sat on the top-right buttons of the views (Cards' and the
		// Stripboard's "Back to the Script")
		content = border(hbox(layout.NewSpacer(), leave), nil, nil, nil, content)
	}
	w.setContent(content)
	w.docsOnStage()
}

// relayoutTop lays the window out again round the top (the ribbon grew
// or shrank a row: the phone's Quick tab), the script below getting the
// height left.
func (w *MainWindow) relayoutTop() {
	if w.frame != nil {
		w.toolbarContainer.Refresh()
		w.frame.Refresh()
	}
}

// sidePaneDefault is the side dock's share of a wide window at first.
const sidePaneDefault = 0.28

// The script's share of a narrow window over the panes: half, or a
// little with the panes made taller.
const (
	paneHalf = 0.5
	paneTall = 0.15
)

// showPaneSize shows what the panes' size button does next.
func (w *MainWindow) showPaneSize() {
	if w.sheetDown {
		w.paneTaller.Icon, w.paneTaller.Tip = theme.MoveUpIcon(), T("Show the panes")
	} else if w.paneSplit.Offset > paneTall+0.05 {
		w.paneTaller.Icon, w.paneTaller.Tip = theme.MoveUpIcon(), T("Make the panes taller")
	} else {
		w.paneTaller.Icon, w.paneTaller.Tip = theme.MoveDownIcon(), T("Make the panes half the height again")
	}
	w.paneTaller.Refresh()
}

// raiseSheet unfolds a phone's sheet of panes folded down, to the height
// it had (half the window if none): reporting whether it was down. The
// caller lays the window out again.
func (w *MainWindow) raiseSheet() bool {
	if !w.sheetDown {
		return false
	}
	w.sheetDown = false
	if w.paneSplit != nil {
		w.paneSplit.Offset = w.sheetBefore
		if w.sheetBefore <= 0.05 || w.sheetBefore >= 0.95 {
			w.paneSplit.Offset = paneHalf
		}
	}
	return true
}

// sheetFollow folds a phone's sheet of panes down as the stripboard comes
// to the front of the middle (from, to: the tab in front before and now),
// the board the room; as it goes, the sheet comes back as it was.
func (w *MainWindow) sheetFollow(from, to string) {
	switch {
	case to == "strips" && from != "strips":
		w.sheetBefore = paneHalf
		if w.paneSplit != nil {
			w.sheetBefore = w.paneSplit.Offset
		}
		w.sheetDown = true
	case from == "strips" && to != "strips":
		w.raiseSheet()
	}
}

// narrowWidth is the window's width under which the panes go under the
// script rather than beside it.
const narrowWidth = 600

// onWindowWidth lays the window out again when it turns narrow or wide.
func (w *MainWindow) onWindowWidth(width float32) {
	if w.ribbon != nil {
		defer w.ribbon.widthChanged(width) // the format's own buttons: as many as fit
	}
	if narrow := width < narrowWidth; narrow != w.narrow {
		w.narrow = narrow
		if r := w.ribbon; narrow && r != nil && w.ribbonOrder == "" && !r.picked && !r.inContext() {
			r.selected = "" // a phone's ribbon: the order's first tab in front (Quick in Smart: quick.go)
		}
		c := w.fyneWindow.Canvas()
		focused := c.Focused() // a new content drops the focus
		w.pagesTabFollow(true) // the pages a tab of their own on a phone, beside the script on a desktop
		w.relayout()
		w.productionFollow() // its buttons go where the room is
		w.updateTitle()      // the stage before the name on a phone (stages.go)
		w.rebuildTopRow()    // a phone's top row, or the desktop's (toprow.go)
		w.ribbonRefresh()    // one row of tabs, one of buttons, on a phone
		if w.stripsShown() {
			w.stripboard.update() // strips of two lines on a phone
		}
		if focused != nil {
			c.Focus(focused)
		}
	}
}

// windowLayout stacks the window's content and the tooltips, and tells
// onWindowWidth the width.
type windowLayout struct {
	w     *MainWindow
	width float32
}

func (l *windowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return layout.NewStackLayout().MinSize(objects)
}

func (l *windowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	layout.NewStackLayout().Layout(objects, size)
	if size.Width != l.width {
		l.width = size.Width
		l.w.onWindowWidth(size.Width)
	}
}

// narrowFit lays a pane out to the width it is given, below its least
// (the panes' widths are for beside the script; under it, the window's
// width is all there is).
func narrowFit(o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(fitWidth{}, o)
}

type fitWidth struct{}

func (fitWidth) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objects[0].MinSize().Height)
}

func (fitWidth) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Move(fyne.Position{})
	objects[0].Resize(size)
}

// Find/Replace operations
func (w *MainWindow) showFindReplace() {
	w.findVisible = true
	w.searchBar.SetReplaceMode(true)
	w.searchBar.Show()
}

func (w *MainWindow) showFind() {
	w.findVisible = true
	w.searchBar.SetReplaceMode(false)
	w.searchBar.Show()
}

func (w *MainWindow) hideFindReplace() {
	w.findVisible = false
	w.searchBar.Hide()
}

func (w *MainWindow) findNext() {
	w.searchBar.findNext()
}

func (w *MainWindow) findPrevious() {
	w.searchBar.findPrevious()
}

func (w *MainWindow) replaceOne() {
	w.searchBar.replaceOne()
}

func (w *MainWindow) replaceAll() {
	w.searchBar.replaceAll()
}

// toggleFullscreen switches the distraction-free full screen: the script
// (and the outline and notes, if open), without the menu bar, toolbar
// and status bar; a button in the corner leaves it, as Ctrl+Shift+F
// does. The menu's shortcuts keep working.
func (w *MainWindow) toggleFullscreen() {
	w.isFullscreen = !w.isFullscreen
	w.fyneWindow.SetFullScreen(w.isFullscreen)
	browserFullscreen(w.isFullscreen, func() { // the browser left it (Escape)
		if w.isFullscreen {
			w.toggleFullscreen()
		}
	})
	if w.isFullscreen {
		setVisible(w.headerArea, false)
		setVisible(w.statusBar, false)
		w.fyneWindow.SetMainMenu(nil)
	} else {
		w.applyEditorSettings() // the toolbar and status bar as set
	}
	w.refreshMenu()
	w.relayout()
	w.focusMain()
}

// refreshMenu builds the menu again (the recent files changed): in the
// menu bar, or in full screen and where the ribbon replaces the menu bar
// (menuless) only its shortcuts.
func (w *MainWindow) refreshMenu() {
	c := w.fyneWindow.Canvas()
	for _, sc := range w.menuShortcuts {
		c.RemoveShortcut(sc.shortcut)
	}
	w.menuShortcuts = nil
	w.ribbonRefresh() // what the commands can give changed too
	w.menuGone = w.menuless()
	if !w.isFullscreen && !w.menuGone {
		w.fyneWindow.SetMainMenu(w.buildMainMenu())
		return
	}
	w.fyneWindow.SetMainMenu(nil) // the ribbon's place (or full screen): its keys only
	w.menuShortcuts = map[string]menuShortcut{}
	var add func(items []*fyne.MenuItem)
	add = func(items []*fyne.MenuItem) {
		for _, item := range items {
			if item.ChildMenu != nil {
				add(item.ChildMenu.Items)
			}
			if item.Shortcut == nil || item.Action == nil {
				continue
			}
			action := item.Action
			c.AddShortcut(item.Shortcut, func(s fyne.Shortcut) { logKey("window shortcut %s", s.ShortcutName()); action() })
			w.menuShortcuts[item.Shortcut.ShortcutName()] = menuShortcut{item.Shortcut, action}
		}
	}
	for _, m := range w.buildMainMenu().Items {
		add(m.Items)
	}
}

// menuShortcut is a menu item's shortcut and action.
type menuShortcut struct {
	shortcut fyne.Shortcut
	action   func()
}

// menuShortcut runs the menu item with shortcut s in full screen (the
// editor gets shortcuts before the canvas does); it reports whether it did.
func (w *MainWindow) menuShortcut(s fyne.Shortcut) bool {
	if sc, ok := w.menuShortcuts[s.ShortcutName()]; ok {
		sc.action()
		return true
	}
	return false
}

// Export functionality
func (w *MainWindow) showExportDialog() {
	if w.markdown { // a document's formats, not a screenplay's
		newMarkdownExportDialog(w).Show()
		return
	}
	dialog := NewExportDialog(w)
	dialog.Show()
}

// Title page functionality
func (w *MainWindow) showTitlePageDialog() {
	dialog := NewTitlePageDialog(w)
	dialog.Show()
}

// Helper functions
func countWords(text string) int {
	if text == "" {
		return 0
	}
	words := strings.Fields(text)
	return len(words)
}

func isCharacterName(line string) bool {
	// Character names are typically ALL CAPS and don't start with common scene indicators
	if line == strings.ToUpper(line) && !strings.HasPrefix(line, "INT.") && !strings.HasPrefix(line, "EXT.") {
		// Additional checks to avoid false positives
		if !strings.Contains(line, " TO ") && !strings.HasSuffix(line, ":") {
			return len(strings.TrimSpace(line)) > 0 && len(strings.TrimSpace(line)) < 50
		}
	}
	return false
}

// defaultScript is the English template, its draft date now: a title
// page to fill in and the first lines of a script (newScriptTemplate).
func defaultScript(now time.Time) string {
	return strings.Join([]string{
		"Title: UNTITLED SCREENPLAY",
		"Credit: Written by",
		"Author: Your Name",
		"Draft date: " + now.Format("January 2, 2006"),
		"Contact:",
		"    Your Name",
		"    Your Address",
		"    Your Phone",
		"    Your Email",
		"",
		"FADE IN:",
		"",
		"INT. LIVING ROOM - DAY",
		"",
		"A simple room with basic furniture. Light streams through the windows.",
		"",
		"JOHN sits at a desk, typing on a laptop. He looks frustrated.",
		"",
		"JOHN",
		"(sighing)",
		"This screenplay isn't writing itself.",
		"",
		"He takes a sip of coffee and continues typing.",
		"",
		"> FADE OUT.",
		"",
	}, "\n")
}

// panes are the parts of the window that take the keyboard, in order:
// the editor, each dock slot's pane in front, and the search bar when shown.
func (w *MainWindow) panes() []fyne.Focusable {
	panes := []fyne.Focusable{w.mainFocus()} // the middle's editor, view or tab (middle.go)
	// each slot's pane in front, the top's first (dock.go)
	panes = append(panes, w.dock.focusTargets()...)
	if w.searchBar != nil && w.searchBar.IsVisible() {
		panes = append(panes, w.searchBar.searchEntry)
	}
	return panes
}

// cyclePane moves the focus to the pane step panes on from the one that
// has it (from anywhere else: the editor's neighbour).
func (w *MainWindow) cyclePane(step int) {
	panes := w.panes()
	at := 0
	for i, p := range panes {
		if w.fyneWindow.Canvas().Focused() == p {
			at = i
		}
	}
	n := len(panes)
	w.fyneWindow.Canvas().Focus(panes[((at+step)%n+n)%n])
}

// isPlainBundle tells whether p is the bundle-named file of plain text
// the window has (a .highland that is no zip).
func (w *docFile) isPlainBundle(p string) bool {
	return w.plainBundle != "" && sameFile(p, w.plainBundle)
}

// dialogMargin is the room a dialog leaves around it on a phone, and
// takes for its own padding inside.
const dialogMargin = 32

// fitDialogWidth is a dialog's width: as wanted, but no bigger than
// the window (a phone's), less a margin, and never so small its
// fields are clipped sideways when the window has room: at least
// 360, or the window less the margin when that is smaller.
func fitDialogWidth(win fyne.Window, width float32) float32 {
	if win != nil {
		if c := win.Canvas().Size(); c.Width > 0 {
			width = min(max(width, min(360, c.Width-dialogMargin)), c.Width-dialogMargin)
		}
	}
	return max(width, 100)
}

// fitDialog is a dialog's size: fitDialogWidth, and as tall as
// wanted likewise (at least 480 when the window has room).
func fitDialog(win fyne.Window, width, height float32) fyne.Size {
	width = fitDialogWidth(win, width)
	if win != nil {
		if c := win.Canvas().Size(); c.Height > 0 {
			height = min(max(height, min(480, c.Height-dialogMargin)), c.Height-dialogMargin)
		}
	}
	return fyne.NewSize(width, max(height, 100))
}

// showDialogSized shows d at fitDialog's size. The resize is given
// again after Show: a dialog whose body scrolls has a small minimum
// size, and Show alone shrinks it to that — the settings window
// underfitting its content, clipped, on a desktop with room to spare.
func showDialogSized(win fyne.Window, d dialog.Dialog, width, height float32) {
	d.Resize(fitDialog(win, width, height))
	d.Show()
	d.Resize(fitDialog(win, width, height))
}

// showDialogWide shows d fitDialogWidth wide and as tall as its
// content asks. A form or a question left to itself is sized to its
// fields' and labels' minimums — a link field 80 wide, a name field
// 115 — so every dialog with text to write or read is shown wide:
// 560 for a link or a form, 520 for a name or a question.
func showDialogWide(win fyne.Window, d dialog.Dialog, width float32) {
	d.Resize(fyne.NewSize(fitDialogWidth(win, width), 0))
	d.Show()
	d.Resize(fyne.NewSize(fitDialogWidth(win, width), 0))
}
