// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/cli"
)

const (
	AppID = "eu.kiefte.Accolade"
)

type Application struct {
	fyneApp fyne.App
	windows []*MainWindow
	ctx     context.Context
	// prefs is the Preferences window while it is open: a setting changed
	// on the ribbon shows in it (ribbon_settings.go)
	prefs *PreferencesDialog
	// prefsSection is the Preferences section shown last: shown again
	prefsSection int
	// quick is the ribbon's usage counts and the session's Quick order (quick.go)
	quick *quickStore
	// scheme is the colour scheme last given to Fyne (setColorScheme;
	// schemeSet once there is one)
	scheme    string
	schemeSet bool
	// tomlEditors are the .toml files open in their editors (toml_editor.go)
	tomlEditors []*tomlEditor
	// startJoin is the shared script the command line joins (join_link.go)
	startJoin startJoin
	// trayNames are the scripts the tray's menu names (tray.go)
	trayNames []string
}

func NewApplication() *Application {
	app := &Application{
		fyneApp: app.NewWithID(AppID),
		windows: make([]*MainWindow, 0),
		ctx:     context.Background(),
	}

	// the interface's language: the setting's, else the system's (i18n.go)
	setUILanguage(uiLanguageFor(GetSettings().GetString(uiLanguagePref)))
	app.setupMetadata()
	app.setupLifecycle()

	return app
}

// setupMetadata used to set the name and version here; they now come from
// FyneApp.toml, which the fyne tool embeds when packaging.
func (app *Application) setupMetadata() {}

func (app *Application) setupLifecycle() {
	app.fyneApp.SetIcon(fyne.NewStaticResource("Icon.png", iconPNG))
	app.setTray() // tray.go
}

func (app *Application) Run(args []string) {
	log.Println("Starting Accolade application")

	if inBrowser { // a shared script's link pasted into the page
		onPageKey(func(link string) {
			if len(app.windows) > 0 {
				app.windows[0].join(link)
			}
		})
	}
	app.openStart(args)

	writeBuiltinFormats(filepath.Join(getConfigDir(), "formats-builtin")) // this version's
	if inBrowser {
		watchdog(app)
		app.pauseWhenAway()
	}
	app.fyneApp.Run()
}

// openStart opens the start's windows: the files args names, the shared
// script the command line joins, else an empty window.
func (app *Application) openStart(args []string) {
	if len(args) > 1 {
		app.openFiles(args[1:])
	}
	if j := app.startJoin; j.on { // accolade --join (join_link.go)
		w := app.newWindow()
		if j.link == "" {
			w.joinDialog()
		} else {
			w.join(j.link)
		}
	} else if len(args) <= 1 {
		app.newWindow().welcomeOnce() // the first run: where the fun is (fun.go)
	}
}

func (app *Application) openFiles(filePaths []string) {
	// Find empty windows
	emptyWindows := make([]*MainWindow, 0)
	for _, window := range app.windows {
		if window.IsEmpty() && !window.HasUnsavedChanges() {
			emptyWindows = append(emptyWindows, window)
		}
	}

	// Open files
	for i, filePath := range filePaths {
		var window *MainWindow
		if isTOMLFile(filePath) { // its editor, no script window (toml_open.go)
			var parent fyne.Window
			if len(app.windows) > 0 {
				parent = app.windows[0].fyneWindow
			}
			if err := openTOMLPath(app, parent, filePath); err != nil {
				log.Printf("failed to open %s: %v", filePath, err)
				if parent != nil {
					showErrorDialog(fmt.Errorf(T("failed to open file %s: %v"), filePath, err), parent)
				} else {
					app.newWindow()
					showErrorDialog(fmt.Errorf(T("failed to open file %s: %v"), filePath, err), app.windows[0].fyneWindow)
				}
			}
			continue
		}
		if isJoinArg(filePath, fileExists) { // a shared script's link (join_link.go)
			if i < len(emptyWindows) {
				window = emptyWindows[i]
			} else {
				window = app.newWindow()
			}
			window.join(filePath)
			window.Show()
			continue
		}

		if i < len(emptyWindows) {
			window = emptyWindows[i]
		} else {
			window = app.newWindow()
		}

		err := window.LoadFile(filePath)
		if err != nil {
			showErrorDialog(fmt.Errorf(T("failed to open file %s: %v"), filePath, err), window.fyneWindow)
		}

		window.Show()
	}
}

func (app *Application) newWindow() *MainWindow {
	log.Println("Creating new window")

	window := NewMainWindow(app)
	app.windows = append(app.windows, window)
	if len(app.windows) == 1 {
		if link := pageLink(); strings.Contains(link, "#k=") { // the web version opened with a shared script's link
			window.join(link)
		} else if d, ok := draft(); ok { // the browser kept the script
			window.restore(d)
		}
	}

	app.refreshTray(false) // tray.go

	// Set up window close handler
	window.fyneWindow.SetOnClosed(func() {
		app.onWindowClosed(window)
	})

	window.Show()
	return window
}

// newScriptWindow opens a window with a new script: the sample one, or
// with nothing in it if empty (Ctrl+Shift+N, Ctrl+Shift+Alt+N).
func (app *Application) newScriptWindow(empty bool) *MainWindow {
	w := app.newWindow()
	if empty {
		w.createNewFile(true)
	}
	return w
}

func (app *Application) onWindowClosed(window *MainWindow) {
	window.flushBundleWrites()
	window.dropRenameUndo() // what the last rename parked goes
	window.cancelAutoSave()
	window.stopTimers()
	if app.quick != nil { // the counts as they are now (their save may be pending)
		app.quick.save()
	}

	// Remove window from list
	for i, w := range app.windows {
		if w == window {
			app.windows = append(app.windows[:i], app.windows[i+1:]...)
			break
		}
	}

	// If no windows left (no .toml editor either), quit
	app.refreshTray(false) // tray.go
	if len(app.windows) == 0 && len(app.tomlEditors) == 0 {
		app.fyneApp.Quit()
	}
}

func (app *Application) showPreferences() {
	log.Println("Showing preferences")

	// Get active window as parent
	var parent fyne.Window
	if len(app.windows) > 0 {
		parent = app.windows[0].fyneWindow
	}

	dialog := NewPreferencesDialog(app, parent)
	app.prefs = dialog
	dialog.Show()
}

func (app *Application) showAbout() {
	log.Println("Showing about dialog")

	// Get active window as parent
	var parent fyne.Window
	if len(app.windows) > 0 {
		parent = app.windows[0].fyneWindow
	}

	title := canvas.NewText(T("Accolade"), theme.Color(theme.ColorNameForeground))
	title.TextSize, title.TextStyle, title.Alignment = 28, fyne.TextStyle{Bold: true}, fyne.TextAlignCenter
	centered := func(text string) *widget.Label {
		l := widget.NewLabel(text)
		l.Alignment = fyne.TextAlignCenter // lines broken by hand: a wrapping label measures one line
		return l
	}
	link := func(text, to string) fyne.CanvasObject {
		u, _ := url.Parse(to)
		return container.NewCenter(widget.NewHyperlink(text, u))
	}
	content := container.NewVBox(
		title,
		centered(T("Version %s", appVersion())),
		centered(T("A screenplay editor for Fountain:\nthe script laid out as it prints, with Lexington's exports.")),
		widget.NewSeparator(),
		centered(T("Lexington %s\nFyne %s", moduleVersion(lexingtonModule), moduleVersion("fyne.io/fyne/v2"))),
		link(T("Website"), "https://github.com/LaPingvino/accolade"),
		link(T("Report an issue"), "https://github.com/LaPingvino/accolade/issues"),
		widget.NewSeparator(),
		centered(T("© 2024–2026 Joop Kiefte · MIT or GPL-3.0-or-later\nAccolade began as a fork of Apostrophe.")),
	)
	dialog.NewCustom(T("About Accolade"), T("Close"), content, parent).Show()
}

// applySettingsToWindows re-applies the editor settings in every window
// after the preferences changed.
// awayPause is how long a hidden page keeps its shared scripts' peers.
const awayPause = 2 * time.Minute

// pauseWhenAway lets go of the peers of shared scripts while the page is
// hidden a while, and finds them again when it is back.
func (app *Application) pauseWhenAway() {
	// away/back arrive on their own goroutines, and back fires
	// for focus as well as visibility: a generation keeps a
	// pause queued before the return from landing after it
	var mu sync.Mutex
	var timer *time.Timer
	gen := 0
	onPresence(func() {
		mu.Lock()
		gen++
		g := gen
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(awayPause, func() {
			uiDo(func() {
				mu.Lock()
				stale := g != gen
				mu.Unlock()
				if stale {
					return
				}
				for _, w := range app.windows {
					w.pauseSharing()
				}
			})
		})
		mu.Unlock()
	}, func() {
		mu.Lock()
		gen++
		if timer != nil {
			timer.Stop()
			timer = nil
		}
		mu.Unlock()
		uiDo(func() {
			for _, w := range app.windows {
				w.resumeSharing()
			}
		})
	})
}

// scriptFormatsChanged shows the formats (Lexington's settings changed).
func (app *Application) scriptFormatsChanged() {
	for _, w := range app.windows {
		w.headerBar.showFormats()
		if w.ribbon != nil {
			w.ribbon.showFormats()
		}
		w.applyScriptFormat()
	}
}

func (app *Application) applySettingsToWindows() {
	for _, w := range app.windows {
		w.applyEditorSettings()
		w.menusAgain()
		w.applyFontSettings()
		w.headerBar.showFormats()
	}
}

func (app *Application) setColorScheme(scheme string) {
	s := GetSettings()
	// the variant and the custom theme are part of what is shown: a
	// change to either applies again under the same name
	key := scheme + "|" + s.GetString(themeVariantPref)
	if scheme == customThemeID {
		key += "|" + s.GetString(themeCustomPref)
	}
	if app.schemeSet && key == app.scheme { // a new window: the theme is set already
		return
	}
	app.scheme, app.schemeSet = key, true
	log.Printf("Setting color scheme to: %s", key)
	app.fyneApp.Settings().SetTheme(newAccoladeTheme(scheme, s.GetString(themeVariantPref), loadCustomTheme(s)))
	for _, w := range app.windows { // the marks hold their colours: again in the new ones
		if w.ribbon != nil {
			w.ribbon.build() // its captions (Slate's capitals)
		}
		if w.notes != nil {
			w.notes.list.Refresh()
		}
		if w.textEditor != nil {
			w.updateOpen()
			w.revisions.key = ""
			w.scheduleRevisionMarks()
		}
	}
}

func (app *Application) quit() {
	log.Println("Quitting application")
	llmLocalShared.Stop()                // a local model server Accolade started goes with it (llm_local.go)
	for _, window := range app.windows { // saves under way are done first
		window.flushBundleWrites()
		window.dropRenameUndo() // what the last rename parked goes
	}

	// Check for unsaved changes
	hasUnsaved := false
	unsavedWindows := make([]*MainWindow, 0)

	for _, window := range app.windows {
		if window.HasUnsavedChanges() {
			hasUnsaved = true
			unsavedWindows = append(unsavedWindows, window)
		}
	}

	if hasUnsaved {
		// Show confirmation dialog for first window with unsaved changes
		parent := unsavedWindows[0].fyneWindow

		confirmDialog := dialog.NewConfirm(
			T("Unsaved Changes"),
			T("You have unsaved changes in %d window(s). Are you sure you want to quit?", len(unsavedWindows)),
			func(confirmed bool) {
				if confirmed {
					app.fyneApp.Quit()
				}
			},
			parent,
		)
		confirmDialog.Show()
		return
	}

	app.fyneApp.Quit()
}

func main() {
	// --gui: the window, whatever the terminal (front_end.go)
	args, gui := withoutFlag(os.Args[1:], "--gui", "-gui")
	// --kiosk: the only program on a writing machine (kiosk.go)
	args, kioskMode = withoutFlag(args, "--kiosk", "-kiosk")
	// --join <link>, or a shared script's link where a file would go
	// (join_link.go)
	args, join := joinArgs(args, fileExists)
	file, tui := tuiArgs(args)
	if !tui && len(args) > 0 {
		file = args[0]
	}
	// options (accolade -i script.fountain -o script.pdf) or one of its
	// commands (accolade serve --celtx-render, accolade check): Lexington's
	// command line, without a window
	if !tui && !join.on && cliArgs(args) {
		if wantsVersion(args) {
			app.NewWithID(AppID) // the packaged metadata is read through the app
		}
		os.Exit(runCLI(args, os.Stdout))
	}
	// accolade --tui [file], or no display to open the window on: the
	// script in this terminal (tui_term.go)
	inTerminal, say := startsInTerminal(tui, gui)
	if inTerminal {
		os.Exit(runTUI(file, join, say))
	}
	if say != "" { // the window will not open: the way that will
		fmt.Fprintln(os.Stderr, say)
	}

	// Create application
	app := NewApplication()
	app.startJoin = join

	// Run application
	app.Run(append([]string{os.Args[0]}, args...))
}

// cliArgs reports whether accolade was started for the command line:
// options, or a Lexington command word (a file to open is neither).
func cliArgs(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch a := args[0]; {
	case a == "serve" || a == "check":
		return true
	default:
		return strings.HasPrefix(a, "-") && a != "-"
	}
}

// runCLI is accolade with options: -version (Accolade's own version, and
// the Lexington built in) or Lexington's command line.
func runCLI(args []string, out io.Writer) int {
	if wantsVersion(args) {
		fmt.Fprintln(out, versionLine())
		return 0
	}
	if wantsHelp(args) { // Accolade's own ways in, then Lexington's options
		fmt.Fprint(out, accoladeUsage)
	}
	cli.Version = moduleVersion(lexingtonModule) // the Lexington built in
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return cli.Main(ctx, args)
}

// Helper function to show error dialog
func showError(parent fyne.Window, title, message string) {
	errorDialog := dialog.NewError(fmt.Errorf("%s: %s", title, message), parent)
	errorDialog.Show()
}

// Helper function to show info dialog
func showInfo(parent fyne.Window, title, message string) {
	infoDialog := dialog.NewInformation(title, message, parent)
	infoDialog.Show()
}

// Helper function to check if executable exists
// moduleVersion is the version of a dependency this binary was built with.
func moduleVersion(path string) string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, m := range bi.Deps {
			if m.Path == path {
				if m.Replace != nil { // the fork: its version
					return m.Replace.Version + " (fork)"
				}
				return m.Version
			}
		}
	}
	return "unknown"
}

// Helper function to get debug info
func getDebugInfo() string {
	info := T("Accolade %s\n", appVersion())
	info += T("Fyne: %s\n", moduleVersion("fyne.io/fyne/v2"))
	info += T("Lexington: %s (built in)\n", moduleVersion(lexingtonModule))

	return info
}

// Helper function to get home directory
func getHomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "/tmp"
	}
	return home
}

// getConfigDir is where Accolade keeps its settings: accolade/ in
// $XDG_CONFIG_HOME if set, else in the system's configuration directory
// (~/.config on Linux, ~/Library/Application Support on macOS, %AppData%
// on Windows).
func getConfigDir() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "accolade")
	}
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "accolade")
	}
	return legacyConfigDir()
}

// legacyConfigDir is where earlier versions kept the settings on every
// system.
func legacyConfigDir() string {
	return filepath.Join(getHomeDir(), ".config", "accolade")
}

// Helper function to ensure directory exists
func ensureDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// Helper function to get file extension
func getFileExtension(filename string) string {
	return strings.ToLower(filepath.Ext(filename))
}

// Helper function to check if file is a Fountain file
func isFountainFile(filename string) bool {
	ext := getFileExtension(filename)
	return ext == ".fountain" || ext == ".spmd"
}

// Resource helpers
func getResourcePath(path string) string {
	return filepath.Join("/eu/kiefte/Accolade", path)
}

// wantsHelp reports whether the command line asks for help.
func wantsHelp(args []string) bool {
	for _, a := range args {
		if a == "-help" || a == "--help" || a == "-h" {
			return true
		}
	}
	return false
}

// accoladeUsage is what accolade --help says before Lexington's options.
const accoladeUsage = `Accolade: a screenwriting app (Fountain, Markdown, .accolade bundles).

  accolade [file]          open Accolade's window; in a terminal with no display
                           (over SSH), the terminal's instead
  accolade --tui [file]    write in this terminal: the same files, vim, helix or
                           standard keys, F10 for the menu, : for commands
                           (:help tui tells more)
  accolade --gui [file]    the window, whatever the terminal
  accolade --kiosk [file]  as the only program on a writing machine (a kiosk
                           session): adds a phone as the way in and out
                           (File > Receive from Phone, Send to Phone)
  accolade --join [link]   join a shared script by its link or key (with --tui,
                           in this terminal); alone, it asks for the link.
                           A link where the file would go joins too: the web
                           link (https://…#k=…) or Accolade's (accolade://join#k=…)
  accolade -i in -o out    Lexington's command line, its options below

`
