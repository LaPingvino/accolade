// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
	"golang.org/x/term"

	"github.com/LaPingvino/accolade/internal/collab"
	"github.com/LaPingvino/accolade/internal/editor"
	isyntax "github.com/LaPingvino/inquire/syntax"
	"github.com/LaPingvino/lexington/syntax"
)

// The terminal (tcell): it draws the session — a title row, the text
// laid out by the editor (the script format's columns, its elements
// coloured), an info row and the bottom line — and turns its keys into
// the session's: the bottom line's, the menu's, a list's, else the
// editor's as the window's keys reach it (vim, helix, standard).

// tuiArgs reports whether accolade was started for the terminal
// (--tui, -tui), and the file named after it.
func tuiArgs(args []string) (file string, ok bool) {
	for i, a := range args {
		if a == "--tui" || a == "-tui" {
			rest := append(append([]string(nil), args[:i]...), args[i+1:]...)
			if len(rest) > 0 {
				file = rest[0]
			}
			return file, true
		}
	}
	return "", false
}

// startsInTerminal reports whether accolade starts in this terminal
// (chooseTUI: --tui, or no display to open the window on), and what to
// say (gui: --gui given).
func startsInTerminal(tui, gui bool) (bool, string) {
	return chooseTUI(frontEnv{goos: runtime.GOOS, getenv: os.Getenv, tui: tui, gui: gui,
		terminal:     term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())),
		displayWorks: displayReachable})
}

// displayReachable tells whether the display named by WAYLAND_DISPLAY or
// DISPLAY takes a connection: its socket, or X's TCP port (an SSH
// session's forwarded one), tried for a moment.
func displayReachable() bool {
	if runtime.GOOS == "plan9" { // rio's window, or the screen itself
		_, err := os.Stat("/dev/draw/new")
		return err == nil
	}
	dial := func(network, addr string) bool {
		c, err := net.DialTimeout(network, addr, 2*time.Second)
		if err == nil {
			c.Close()
		}
		return err == nil
	}
	if w := os.Getenv("WAYLAND_DISPLAY"); w != "" {
		if !filepath.IsAbs(w) {
			w = filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), w)
		}
		if dial("unix", w) {
			return true
		}
	}
	d := os.Getenv("DISPLAY")
	host, num, ok := strings.Cut(d, ":")
	if i := strings.LastIndex(d, ":"); i >= 0 {
		host, num, ok = d[:i], d[i+1:], true
	}
	if !ok {
		return false
	}
	num, _, _ = strings.Cut(num, ".")
	n, err := strconv.Atoi(num)
	if err != nil {
		return false
	}
	if host == "" || host == "unix" || strings.HasSuffix(host, "/unix") {
		sock := fmt.Sprintf("/tmp/.X11-unix/X%d", n)
		return dial("unix", sock) || runtime.GOOS == "linux" && dial("unix", "@"+sock)
	}
	return dial("tcp", net.JoinHostPort(host, strconv.Itoa(6000+n)))
}

// runTUI is accolade --tui [file]: the script in this terminal until :q;
// note, if said, said first on the status line (why it started here).
func runTUI(file string, join startJoin, note string) int {
	tuiAlone()
	if join.on { // the shared script in place of a file (join_link.go)
		file = ""
	}
	t, err := newTUISession(GetSettings(), file)
	endProgress() // "Read 17 of 17 pages" ends its line
	if err != nil {
		fmt.Fprintln(os.Stderr, "accolade:", err)
		return 1
	}
	if note != "" {
		t.setStatus(statusOf([]string{note, t.status}))
	}
	s, err := tcell.NewScreen()
	if err == nil {
		err = s.Init()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "accolade:", err)
		return 1
	}
	defer s.Fini()
	s.EnablePaste() // a paste as one text (bracketed paste), not as typed keys
	m := newTUITerm(s, t)
	if join.on { // accolade --tui --join: asked for the link if none was given
		if err := t.joinArg(join.link); err != nil {
			t.setStatus(err.Error())
		}
	}
	t.keepAutoSaving(t.autoSaveInterval) // as Preferences say (tui_prefs.go)
	m.run()
	t.dropRenameUndo() // what the last rename parked goes with the terminal
	return 0
}

// run draws the session and takes the terminal's events until it quits:
// keys, and the work the network and the timers queued (uiRun), each in
// the UI's turn (uiTurn, which the tests share). Quitting, a shared
// script is let go of (its state kept, as a closed window's) and the
// timers stop.
func (m *tuiTerm) run() {
	t := m.t
	uiTurn.Lock()
	defer uiTurn.Unlock()
	for !t.quit {
		t.runJobs()
		if t.quit {
			break
		}
		m.draw()
		uiTurn.Unlock()
		ev := m.s.PollEvent()
		uiTurn.Lock()
		if ev == nil { // the screen is gone
			break
		}
		m.handle(ev)
	}
	keepSharedStateNow(t) // joining with the link again starts from here
	stopSharing(t)
	t.timers.stop()
}

// tuiAlone readies the process for a terminal with no window's app:
// nothing may write over the screen (the settings' log lines, a
// library's, the WebRTC connections' when editing together), and the
// version is said without the window's app.
func tuiAlone() {
	log.SetOutput(io.Discard)
	collab.Quiet()
	appMetadata = func() fyne.AppMetadata { return fyne.AppMetadata{} }
}

// tuiTerm is a session on a screen.
type tuiTerm struct {
	s tcell.Screen
	t *tuiSession
	// top is the text's first row shown; listTop a list's
	top, listTop int
	// keys are the Ctrl keys of the commands that run here
	keys map[rune][]*command
	// chords are every command's Ctrl/Alt chords (Ctrl+Alt+S, Ctrl+1,
	// Ctrl+Shift+.), the window's own too, so they run here or say
	// where they are, never the plain Ctrl key's command instead
	chords map[string][]*command
	// pasting: a bracketed paste is coming in, its text so far in paste
	pasting bool
	paste   []rune
	// lay is the screen's parts as drawn last; clip, while set, is the
	// column drawing stops at (the script's edge, the pane beside it);
	// sideTop the pane's first row shown
	lay     tuiLayout
	clip    int
	sideTop int
}

// tuiLayout is where the screen's parts are: the script's columns, the
// side pane's (none: 0 wide), the rows of the text, the info row, the
// hint row (-1: off) and the bottom line.
type tuiLayout struct {
	textCols, paneX, paneCols int
	body                      int // the text's rows, from row 1
	info, hints, line         int
	// need is how wide the terminal must be for a pane: the format's
	// columns (and the line numbers'), the rule, the pane's least
	need int
}

// tuiLayoutOf lays a w×h screen out: the script at its format's page
// columns (page, gutter: the line numbers') on the left and, if a pane
// is open (pane) and the terminal is wide enough for it, the pane in the
// rest after a rule; the hint row over the bottom line if hints.
func tuiLayoutOf(w, h, page, gutter int, pane, hints bool) tuiLayout {
	l := tuiLayout{textCols: w, info: h - 2, hints: -1, line: h - 1}
	if hints {
		l.info, l.hints = h-3, h-2
	}
	l.body = max(l.info-1, 1)
	left := page + gutter
	l.need = left + 1 + tuiSideMin
	if pane && page > 0 && w >= l.need {
		l.textCols, l.paneX, l.paneCols = left, left+1, w-left-1
	}
	return l
}

// pasteHere puts a paste where typing goes: in the line at the bottom
// (a question, the ex line) or a list's filter, as one line typed there
// (its line breaks as spaces, so a pasted link never answers by itself);
// else into the script, as one text.
func (m *tuiTerm) pasteHere(text string) {
	if m.t.line == nil && m.t.list == nil {
		if sd := m.t.side; sd != nil && sd.focus { // the side pane's keys are its commands: a paste is the script's, and the keyboard with it
			sd.focus, sd.sub = false, nil
		}
		m.t.pasted(text)
		return
	}
	text = strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ").Replace(text))
	for _, r := range text {
		m.key(tuiKey{r: r})
	}
}

// gather adds a pasted key's character to the paste.
func (m *tuiTerm) gather(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyRune:
		m.paste = append(m.paste, ev.Rune())
	case tcell.KeyEnter, tcell.KeyCtrlJ:
		m.paste = append(m.paste, '\n')
	case tcell.KeyTab:
		m.paste = append(m.paste, '\t')
	}
}

func newTUITerm(s tcell.Screen, t *tuiSession) *tuiTerm {
	m := &tuiTerm{s: s, t: t, keys: map[rune][]*command{}, chords: map[string][]*command{}}
	t.told = m.draw
	t.jobsMu.Lock()
	t.wake = func() { _ = s.PostEvent(tcell.NewEventInterrupt(nil)) } // full: a wake is on its way already
	t.jobsMu.Unlock()
	t.copyOut = func(text string) { s.SetClipboard([]byte(text)) }
	for _, c := range commands().commands {
		if k := tuiKeyOf(c); c.inTUI() && k != "" {
			r := rune(strings.ToLower(strings.TrimPrefix(k, "Ctrl+"))[0])
			m.keys[r] = append(m.keys[r], c)
		}
		for _, chord := range tuiChordsOf(c) {
			m.chords[chord] = append(m.chords[chord], c)
		}
	}
	if t.status == "" {
		t.setStatus(tuiHint(t))
	}
	return m
}

// tuiChordsOf are c's shortcuts as the terminal can give them, beyond a
// plain Ctrl and a letter (tuiKeyOf, m.keys): Ctrl+Alt, Ctrl+Shift,
// Ctrl and a digit or punctuation, Alt and a key, and the window's own
// plain Ctrl keys (Ctrl+P, Ctrl+W), as "ctrl+alt+s" and the like. A
// terminal that cannot tell Ctrl+Shift+S from Ctrl+S gives the plain
// key, as it always has; one that reports the shift (the kitty
// protocol) gets Save As. What must never happen is the plain key's
// command for a chord: Ctrl+Alt+S saved the script.
func tuiChordsOf(c *command) []string {
	var out []string
	for _, s := range c.keys {
		ks, ok := s.(fyne.KeyboardShortcut)
		if !ok {
			continue
		}
		mod := ks.Mod()
		ctrl := mod&fyne.KeyModifierShortcutDefault != 0 || mod&fyne.KeyModifierControl != 0
		alt := mod&fyne.KeyModifierAlt != 0
		shift := mod&fyne.KeyModifierShift != 0
		if !ctrl && !alt {
			continue // a plain key (F6, F10): the terminal's own above
		}
		name := strings.ToLower(string(ks.Key()))
		switch name {
		case "period":
			name = "."
		case "comma":
			name = ","
		case "return", "enter":
			name = "enter"
		case "pageup":
			name = "pgup"
		case "pagedown":
			name = "pgdn"
		case "equal":
			name = "="
		case "minus":
			name = "-"
		}
		if len(name) == 1 && !alt && !shift && ctrl && name[0] >= 'a' && name[0] <= 'z' && c.inTUI() {
			continue // m.keys has it (Ctrl+I/M/H are Tab/Enter/Backspace)
		}
		out = append(out, chordName(ctrl, alt, shift, name))
	}
	return out
}

// chordName is a chord as m.chords keys it.
func chordName(ctrl, alt, shift bool, name string) string {
	var mods []string
	if ctrl {
		mods = append(mods, "ctrl")
	}
	if alt {
		mods = append(mods, "alt")
	}
	if shift {
		mods = append(mods, "shift")
	}
	return strings.Join(append(mods, name), "+")
}

// chordOf is k as a chord name ("" for none): its modifiers and its
// letter, digit, punctuation or named key.
func chordOf(k tuiKey) string {
	if !k.ctrl && !k.alt {
		return ""
	}
	name := strings.ToLower(k.name)
	if k.r != 0 {
		name = strings.ToLower(string(k.r))
	}
	if name == "" {
		return ""
	}
	return chordName(k.ctrl, k.alt, k.shift, name)
}

// bodyRows is how many rows the text (or a list) has.
func (m *tuiTerm) bodyRows() int { return m.layout().body }

// layout is the screen's parts now (tuiLayoutOf), and the session told
// whether a side pane fits and how wide it is.
func (m *tuiTerm) layout() tuiLayout {
	t := m.t
	w, h := m.s.Size()
	page := t.ed.PageColumns
	l := tuiLayoutOf(w, h, page, t.ed.GutterWidth(), true, t.keyHintsOn())
	t.sideFits, t.sideWidthNeeded, t.screenCols = l.paneCols > 0, l.need, w
	t.sideCols = 0
	if l.paneCols > 0 {
		t.sideCols = max(l.paneCols-2, 1) // the ▸ column
	}
	if t.side == nil {
		l.textCols, l.paneX, l.paneCols = w, 0, 0
	}
	if !t.sideFits && t.side != nil && t.side.focus { // too narrow now: the keyboard back to the script
		t.side.focus, t.side.sub = false, nil
	}
	return l
}

// handle takes an event.
func (m *tuiTerm) handle(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventResize:
		m.s.Sync()
	case *tcell.EventKey:
		if m.pasting { // a paste's keys, gathered until it ends
			m.gather(ev)
			return
		}
		m.key(tuiKeyFrom(ev))
	case *tcell.EventPaste:
		if ev.Start() {
			m.pasting, m.paste = true, m.paste[:0]
			return
		}
		m.pasting = false
		if len(m.paste) > 0 {
			m.pasteHere(string(m.paste))
			m.draw()
		}
	}
}

// tuiKeyFrom is a tcell key as the session's.
func tuiKeyFrom(ev *tcell.EventKey) tuiKey {
	mod := ev.Modifiers()
	k := tuiKey{ctrl: mod&tcell.ModCtrl != 0, alt: mod&tcell.ModAlt != 0, shift: mod&tcell.ModShift != 0}
	names := map[tcell.Key]string{
		tcell.KeyEnter: "Enter", tcell.KeyTab: "Tab", tcell.KeyBacktab: "Backtab", tcell.KeyBackspace: "Backspace",
		tcell.KeyBackspace2: "Backspace", tcell.KeyDelete: "Delete", tcell.KeyEscape: "Esc", tcell.KeyUp: "Up",
		tcell.KeyDown: "Down", tcell.KeyLeft: "Left", tcell.KeyRight: "Right", tcell.KeyHome: "Home", tcell.KeyEnd: "End",
		tcell.KeyPgUp: "PgUp", tcell.KeyPgDn: "PgDn", tcell.KeyInsert: "Insert",
	}
	switch key := ev.Key(); {
	case key == tcell.KeyRune:
		k.r = ev.Rune()
	case names[key] != "":
		k.name = names[key]
		if (key == tcell.KeyEnter || key == tcell.KeyTab || key == tcell.KeyBackspace || key == tcell.KeyEscape) && !k.alt {
			k.ctrl = false // Ctrl+M is Enter, Ctrl+I Tab, Ctrl+H Backspace
		}
	case key >= tcell.KeyF1 && key <= tcell.KeyF12:
		k.name = fmt.Sprintf("F%d", key-tcell.KeyF1+1)
	case key >= tcell.KeyCtrlA && key <= tcell.KeyCtrlZ:
		k.r, k.ctrl = rune('a'+key-tcell.KeyCtrlA), true
	case key == tcell.KeyCtrlSpace:
		k.r, k.ctrl = ' ', true
	}
	return k
}

// key gives a key to what is open: the bottom line, the menu, a list,
// else the terminal's own keys, else the editor.
func (m *tuiTerm) key(k tuiKey) {
	t := m.t
	t.status = ""
	if k.name == "F1" && t.line == nil { // the keys of where the keyboard is, and the help (tui_hints.go)
		t.showKeys()
		return
	}
	switch {
	case t.line != nil:
		t.lineKey(k)
		return
	case t.menu != nil:
		t.menuKey(k)
		if t.menu != nil {
			t.setStatus(t.menuSaid())
		}
		return
	case t.ribbon != nil: // the ribbon (tui_ribbon.go)
		w, _ := m.s.Size()
		t.ribbonKey(k, w, runewidth.StringWidth)
		switch { // unless a key tip said something
		case t.ribbon != nil && t.status == "":
			t.setStatus(t.ribbonSaid())
		case t.menu != nil && t.status == "": // F9
			t.setStatus(t.menuSaid())
		}
		return
	case t.list != nil:
		t.listKey(k, m.bodyRows()-2)
		if l := t.list; l != nil && t.status == "" { // unless the list said something
			t.setStatus(fmt.Sprintf("%d/%d", l.at+1, len(l.rows)))
		}
		return
	}
	if sd := t.sideShown(); sd != nil && sd.focus { // the side pane has the keyboard (tui_side.go)
		switch {
		case k.name == "F6" || k.name == "F8" || k.name == "F9" || k.name == "F10" || k.ctrl:
			// the terminal's own keys, below
		case k.r == ':' && !k.alt:
			t.askEx("")
			return
		default:
			t.sideKey(k, m.bodyRows()-2)
			return
		}
	}
	switch {
	case k.name == "F6":
		if err := t.switchSide(); err != nil {
			t.setStatus(err.Error())
		}
		return
	case k.name == "F10": // the ribbon with the Ribbon look, else the menu bar
		t.openMenuOrRibbon()
		return
	case k.name == "F9":
		t.openMenu()
		t.setStatus(t.menuSaid())
		return
	case k.name == "F8":
		t.stepOpen(map[bool]int{true: -1, false: 1}[k.shift])
		return
	case k.name == "F11": // Fullscreen is the window's: it says so
		if err := t.runCommand(cmd("view.fullscreen"), ""); err != nil {
			t.setStatus(err.Error())
		}
		return
	case k.name == "F3" && k.shift: // Cycle Case, as in the window
		if err := t.runCommand(cmd("edit.caseCycle"), ""); err != nil {
			t.setStatus(err.Error())
		}
		return
	case k.ctrl && k.r == 'q' && !k.alt:
		t.askQuit()
		return
	case k.alt && tuiAltMoves[[2]string{k.name, map[bool]string{true: "S"}[k.shift]}] != "": // the structural moves' keys
		if err := t.runCommand(cmd(tuiAltMoves[[2]string{k.name, map[bool]string{true: "S"}[k.shift]}]), ""); err != nil {
			t.setStatus(err.Error())
		}
		return
	case k.name == "Esc" && t.editorKeys() == "standard":
		t.askEx("") // the standard keys' way to the command line (vim's and helix's is :)
		return
	case k.ctrl && k.r == 'v' && t.vim != nil && t.vim.blockWanted() && !k.alt && !k.shift:
		// Ctrl+V is blockwise visual, not paste: the editor's, below
	case len(m.chords[chordOf(k)]) > 0:
		// a chord of a command's (Ctrl+Alt+S, Ctrl+1, Ctrl+Shift+.):
		// the one that applies, or the window's, saying where it is —
		// never the plain Ctrl key's command (Ctrl+Alt+S saved)
		env := t.cmdEnv()
		for _, c := range m.chords[chordOf(k)] {
			if c.applies(env) {
				if err := t.runCommand(c, ""); err != nil {
					t.setStatus(err.Error())
				}
				return
			}
		}
		t.setStatus(tuiWayOut(m.chords[chordOf(k)][0], env, t.currentFile))
		return
	case k.ctrl && k.alt:
		// a Ctrl+Alt chord no command has: not the plain Ctrl key's
		// command either
		return
	case k.ctrl && k.r != 0:
		env := t.cmdEnv()
		for _, c := range m.keys[k.r] { // the one of the key that applies (Ctrl+1: an element, or a heading)
			if c.applies(env) {
				if err := t.runCommand(c, ""); err != nil {
					t.setStatus(err.Error())
				}
				return
			}
		}
	}
	m.editorKey(k)
}

// editorKey gives a key to the editor as the window's keys reach it.
func (m *tuiTerm) editorKey(k tuiKey) {
	e := m.t.ed
	if k.ctrl && k.r != 0 { // the editor's own: undo, redo, select all, the clipboard; vim's Ctrl+R
		switch k.r {
		case 'z':
			e.TypedShortcut(&fyne.ShortcutUndo{})
		case 'y':
			e.TypedShortcut(&fyne.ShortcutRedo{})
		case 'a':
			e.TypedShortcut(&fyne.ShortcutSelectAll{})
		case 'v':
			if m.t.vim != nil && m.t.vim.blockWanted() {
				e.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyV, Modifier: fyne.KeyModifierControl})
			} else {
				m.t.clipboard(false, true)
			}
		case 'c', 'x':
			m.t.clipboard(k.r == 'x', false)
		default:
			e.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyName(strings.ToUpper(string(k.r))), Modifier: fyne.KeyModifierControl})
		}
		return
	}
	if k.alt && k.r != 0 { // Alt and a letter: the outline's moves (evil-org), helix's
		mod := fyne.KeyModifierAlt
		if k.r >= 'A' && k.r <= 'Z' {
			mod |= fyne.KeyModifierShift
		}
		e.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyName(strings.ToUpper(string(k.r))), Modifier: mod})
		return
	}
	if k.name == "" {
		if k.r != 0 {
			e.TypedRune(k.r)
		}
		return
	}
	names := map[string]fyne.KeyName{"Enter": fyne.KeyReturn, "Tab": fyne.KeyTab, "Backtab": fyne.KeyTab, "Backspace": fyne.KeyBackspace,
		"Delete": fyne.KeyDelete, "Esc": fyne.KeyEscape, "Up": fyne.KeyUp, "Down": fyne.KeyDown, "Left": fyne.KeyLeft,
		"Right": fyne.KeyRight, "Home": fyne.KeyHome, "End": fyne.KeyEnd, "PgUp": fyne.KeyPageUp, "PgDn": fyne.KeyPageDown}
	name, ok := names[k.name]
	if !ok {
		return
	}
	if k.ctrl && k.name != "Tab" && k.name != "Backtab" { // Ctrl+←/→, Ctrl+Home/End, Ctrl+Backspace: the editor's (wordKey)
		mod := fyne.KeyModifierControl
		if k.shift {
			mod |= fyne.KeyModifierShift
		}
		e.TypedShortcut(&desktop.CustomShortcut{KeyName: name, Modifier: mod})
		return
	}
	shift := k.shift || k.name == "Backtab"
	if shift {
		e.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	}
	e.TypedKey(&fyne.KeyEvent{Name: name})
	if shift {
		e.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	}
}

// The styles: plain, the elements', and what is chosen.
var (
	tuiPlain    = tcell.StyleDefault
	tuiBar      = tcell.StyleDefault.Reverse(true)
	tuiChosen   = tcell.StyleDefault.Reverse(true)
	tuiQuiet    = tcell.StyleDefault.Dim(true)
	tuiSelected = tcell.StyleDefault.Reverse(true)
)

// kindStyle is how an element is drawn: scene headings bold in the
// accent colour, cues bold, parentheticals, transitions and notes quiet.
func kindStyleTUI(k isyntax.Kind, markdown bool) tcell.Style {
	if markdown {
		switch k {
		case syntax.Section:
			return tuiPlain.Bold(true).Foreground(tcell.ColorTeal)
		case syntax.Note:
			return tuiQuiet
		}
		return tuiPlain
	}
	switch k {
	case syntax.SceneHeading:
		return tuiPlain.Bold(true).Foreground(tcell.ColorTeal)
	case syntax.Character:
		return tuiPlain.Bold(true)
	case syntax.Section:
		return tuiPlain.Bold(true).Underline(true)
	case syntax.Parenthetical, syntax.Transition, syntax.TitlePage, syntax.Synopsis, syntax.Note, syntax.PageBreak:
		return tuiQuiet
	case syntax.Lyrics, syntax.Centered:
		return tuiPlain.Italic(true)
	}
	return tuiPlain
}

// put writes s at x, y in style, cut at the screen's width; it returns
// the column after it.
func (m *tuiTerm) put(x, y int, s string, style tcell.Style) int {
	w := m.right()
	for _, r := range s {
		if x >= w {
			break
		}
		m.s.SetContent(x, y, r, nil, style)
		x += max(runewidth.RuneWidth(r), 1)
	}
	return x
}

// right is the column drawing stops at: the clip's, else the screen's
// edge.
func (m *tuiTerm) right() int {
	w, _ := m.s.Size()
	if m.clip > 0 {
		return min(m.clip, w)
	}
	return w
}

// fill writes style over the rest of row y from x.
func (m *tuiTerm) fill(x, y int, style tcell.Style) {
	w := m.right()
	for ; x < w; x++ {
		m.s.SetContent(x, y, ' ', nil, style)
	}
}

// draw draws the session.
func (m *tuiTerm) draw() {
	t, s := m.t, m.s
	s.Clear()
	w, h := s.Size()
	lay := m.layout()
	m.lay = lay
	t.ed.SetColumns(max(lay.textCols, 10))
	t.ed.SetPageRows(lay.body)
	t.followSide()
	// the title row, or the menu bar (the ribbon's tab row is drawn with
	// its groups, over the text: drawRibbon)
	switch {
	case t.ribbon != nil:
	case t.menu != nil:
		x := 0
		for i, d := range t.menu.menus {
			style := tuiBar
			if i == t.menu.at {
				style = tuiPlain.Bold(true)
			}
			x = m.put(x, 0, " "+d.title+" ", style)
		}
		m.fill(x, 0, tuiBar)
	default:
		title := "Accolade · " + m.fileName()
		if t.hasChanges {
			title += " [+]"
		}
		x := m.put(0, 0, title+" ", tuiBar)
		m.fill(x, 0, tuiBar)
	}
	cx, cy := -1, -1
	if t.list != nil {
		cx, cy = m.drawList()
	} else {
		m.clip = lay.textCols
		cx, cy = m.drawText()
		m.clip = 0
		if sd := t.sideShown(); sd != nil && lay.paneCols > 0 {
			if x, y := m.drawSide(sd, lay); sd.focus {
				cx, cy = x, y
			}
		}
	}
	if t.menu != nil {
		cx, cy = m.drawMenu()
	}
	if t.ribbon != nil {
		cx, cy = m.drawRibbon()
	}
	// the info row: the keys' mode, the element, the place; the keys
	// that matter now under it
	x := m.put(0, lay.info, m.info(), tuiBar)
	m.fill(x, lay.info, tuiBar)
	if lay.hints >= 0 {
		m.drawHints(lay.hints)
	}
	// the bottom line: what is asked, or the status
	if l := t.line; l != nil {
		x := m.put(0, h-1, l.prompt, tuiPlain)
		start := x
		m.put(x, h-1, string(l.text), tuiPlain)
		cx, cy = start+runewidth.StringWidth(string(l.text[:l.cur])), h-1
	} else {
		m.put(0, h-1, t.status, tuiPlain)
	}
	if cx >= 0 && cx < w && cy >= 0 {
		s.ShowCursor(cx, cy)
	} else {
		s.HideCursor()
	}
	s.Show()
}

// fileName is the document's file's name, or what it is.
func (m *tuiTerm) fileName() string {
	if f := m.t.currentFile; f != "" {
		return filepath.Base(f)
	}
	if m.t.markdown {
		return T("New Markdown Document")
	}
	return T("New Screenplay")
}

// info is the info row: the keys' mode, the cursor's element, its line
// and column.
func (m *tuiTerm) info() string {
	t := m.t
	var parts []string
	if v := t.vim; v.active() {
		if v.helix != nil && v.helix() && v.mode != vimInsert {
			parts = append(parts, T("-- HELIX NORMAL --"))
		} else {
			parts = append(parts, v.mode.String())
		}
	}
	b := t.ed.Buffer()
	line, col := b.Position(b.Cursor())
	if v := t.ed.View(); !t.markdown && line < len(v.Kinds) {
		if name := kindName(v.Kinds[line]); name != "" {
			parts = append(parts, name)
		}
	}
	parts = append(parts, fmt.Sprintf("%d:%d", line+1, col+1))
	if z := t.zoomSaid(); z != "" { // a part open alone: the way back up (tui_folds.go)
		parts = append(parts, z)
	}
	if here := t.sharingInfo(); here != "" { // editing together: who is here (tui_collab.go)
		parts = append(parts, here)
	}
	return strings.Join(parts, "  ")
}

// kindName is an element's name, as the window's header says it.
func kindName(k isyntax.Kind) string {
	switch k {
	case syntax.SceneHeading:
		return T(elementScene)
	case isyntax.Action:
		return T(elementAction)
	case syntax.Character:
		return T(elementCharacter)
	case syntax.Parenthetical:
		return T(elementParenthetical)
	case syntax.Dialogue:
		return T(elementDialogue)
	case syntax.Transition:
		return T(elementTransition)
	case syntax.Centered:
		return T(elementCentered)
	case syntax.Lyrics:
		return T(elementLyrics)
	case syntax.Section:
		return T("Section")
	case syntax.Synopsis:
		return T("Synopsis")
	case syntax.Note:
		return T("Note")
	case syntax.TitlePage:
		return T("Title Page")
	}
	return ""
}

// drawText draws the text's rows in view, and gives the cursor's place.
func (m *tuiTerm) drawText() (cx, cy int) {
	t := m.t
	v := t.ed.View()
	rows := v.Layout.Rows
	body := m.bodyRows()
	cur := t.ed.CursorOffset()
	cr, cc := v.Layout.RowCol(cur)
	// a wrapped ghost takes extra display rows under the
	// cursor's row: scrolling the cursor into view keeps
	// those rows in view too, where the body has room
	ghostExtra := max(len(v.GhostSegs)-1, 0)
	if t.settings != nil && t.settings.GetBoolean(typewriterPref) {
		// typewriter scrolling: the row in the middle, with room above
		// and below as the window has it (top may go before the first
		// row, or past the last page: blank rows there), so the first
		// and last lines centre too, not only the middle of a script
		m.top = cr - body/2
	} else {
		if cr < m.top {
			m.top = cr
		}
		if cr+ghostExtra >= m.top+body {
			m.top = cr + ghostExtra - body + 1
		}
		if cr < m.top { // a ghost taller than the body: the cursor itself wins
			m.top = cr
		}
		m.top = max(min(m.top, len(rows)-1+ghostExtra), 0)
	}
	spans := t.ed.Buffer().Spans()
	selected := func(off int) bool {
		for _, sp := range spans {
			if off >= sp.Start() && off < sp.End() {
				return true
			}
		}
		return false
	}
	others := map[int]bool{}
	for _, sp := range spans[1:] {
		others[sp.Cursor] = true
	}
	pm := m.peerMarks()
	tags := t.tagSpans(m.s.Colors() >= 8 && os.Getenv("NO_COLOR") == "")
	spellFrom, spellTo := 0, 0 // unknown words: orange underline, visible lines only (spell_lazy.go)
	if len(rows) > 0 {
		spellFrom = rows[max(min(m.top, len(rows)-1), 0)].Line
		spellTo = rows[max(min(m.top+body, len(rows)-1), 0)].Line
	}
	spellSpans := t.spellSpansIn(spellFrom-20, spellTo+20)
	tagged := func(off int, st tcell.Style) tcell.Style {
		for _, sp := range tags {
			if off >= sp.start && off < sp.end {
				st = st.Underline(true)
				if sp.colour != tcell.ColorDefault {
					st = st.Foreground(sp.colour)
				}
				return st
			}
		}
		return st
	}
	w := m.right()
	// the ghost's extra rows (above) push the text below down
	for y := 0; y < body; y++ {
		d := m.top + y // the display row; i its layout row
		if d < 0 {
			continue // typewriter scrolling's room above the first row
		}
		sy := 1 + y
		if ghostExtra > 0 && d > cr && d <= cr+ghostExtra {
			indent := 0
			if cr < len(rows) {
				indent = rows[cr].Indent
			}
			m.put(v.Gutter+indent, sy, v.GhostSegs[d-cr], tuiQuiet.Italic(true))
			continue
		}
		i := d
		if d > cr+ghostExtra {
			i = d - ghostExtra
		}
		if i >= len(rows) {
			break
		}
		r := rows[i]
		first := i == 0 || rows[i-1].Line != r.Line
		if v.Gutter > 0 && first {
			m.put(0, sy, fmt.Sprintf("%*d", max(v.Gutter-1, 1), r.Line+1), tuiQuiet)
		}
		if first && v.Blocks[r.Line] { // a folded block: its summary
			m.put(v.Gutter+r.Indent, sy, t.ed.BlockLabel(r.Line), tuiQuiet.Italic(true))
			continue
		}
		rowStart, rowEnd, endX := -1, -1, 0 // the row's runes and where it ends: the co-writers' names after it
		for _, sg := range r.Segs() {
			style := tuiPlain
			if sg.Line < len(v.Kinds) {
				style = kindStyleTUI(v.Kinds[sg.Line], t.markdown)
			}
			x := m.put(v.Gutter+sg.Col, sy, sg.Pre, style)
			inline := v.Inline[sg.Line]
			for off := sg.Start; off < sg.End && off < len(v.Text); off++ {
				st := style
				if sg.Line < len(v.LineStart) {
					at := off - v.LineStart[sg.Line]
					for _, sp := range inline {
						if at >= sp.Start && at < sp.End {
							switch sp.Kind {
							case isyntax.Strong:
								st = st.Bold(true)
							case isyntax.Emphasis:
								st = st.Italic(true)
							case isyntax.CodeSpan:
								st = st.Foreground(tcell.ColorOlive)
							case isyntax.Link, isyntax.Cite:
								st = st.Underline(true)
							}
						}
					}
				}
				if selected(off) || others[off] {
					st = tuiSelected
				} else {
					st = pm.style(off, tagged(off, st))
					for _, sp := range spellSpans {
						if off >= sp[0] && off < sp[1] {
							st = st.Underline(true)
							if m.s.Colors() >= 8 && os.Getenv("NO_COLOR") == "" {
								st = st.Foreground(tcell.ColorOrange)
							}
							break
						}
					}
				}
				cols := v.Layout.RuneCols(off)
				if cols == 0 && x > 0 { // a mark of the cluster before
					mc, comb, cs, _ := m.s.GetContent(x-1, sy)
					m.s.SetContent(x-1, sy, mc, append(comb, v.Text[off]), cs)
					continue
				}
				if x < w {
					m.s.SetContent(x, sy, v.Text[off], nil, st)
				}
				x += max(cols, 1)
			}
			x = m.put(x, sy, sg.Post, style)
			if r.Last && v.Folded[r.Line] {
				x = m.put(x, sy, " …", tuiQuiet)
			}
			if rowStart < 0 || sg.Start < rowStart {
				rowStart = sg.Start
			}
			rowEnd, endX = max(rowEnd, sg.End), max(endX, x)
		}
		// the ghost text (editor.View.GhostSegs, llm_ghost.go): the
		// suggestion dimmed after the cursor, at its line's end, not
		// text, wrapped onto the rows below when it is longer than
		// the row; the co-writers' names go after its first segment
		ghostEnd := endX
		if i == cr && len(v.GhostSegs) > 0 && cur == rowEnd {
			gx := max(endX, v.Gutter+cc)
			ghostEnd = max(ghostEnd, m.put(gx, sy, v.GhostSegs[0], tuiQuiet.Italic(true)))
		}
		if rowStart >= 0 {
			pm.label(m, ghostEnd, sy, rowStart, rowEnd, r.Last)
		}
	}
	return v.Gutter + cc, 1 + cr - m.top
}

// tuiPeerMarks are the co-writers' places as the text is drawn: each
// one's cursor and selection marked in the text (underlined, in their
// colour where the terminal has colours) and their name, in brackets,
// after the row their cursor is on, so the marks read without colour
// too.
type tuiPeerMarks struct {
	peers  []editor.Peer
	colors []tcell.Color // none: a terminal without colours
}

// peerMarks are the editor's co-writers as drawn.
func (m *tuiTerm) peerMarks() tuiPeerMarks {
	pm := tuiPeerMarks{peers: m.t.ed.Peers()}
	if m.s.Colors() >= 8 && os.Getenv("NO_COLOR") == "" {
		for _, p := range pm.peers {
			r, g, b, _ := p.Color.RGBA()
			pm.colors = append(pm.colors, tcell.NewRGBColor(int32(r>>8), int32(g>>8), int32(b>>8)))
		}
	}
	return pm
}

// style is st for the rune at off: a co-writer's cursor or selection
// marked.
func (pm tuiPeerMarks) style(off int, st tcell.Style) tcell.Style {
	for i, p := range pm.peers {
		from, to := min(p.Cursor, p.From), max(p.Cursor, p.From)
		switch {
		case off == p.Cursor:
			st = st.Underline(true).Bold(true)
			if pm.colors != nil {
				st = st.Background(pm.colors[i]).Foreground(tcell.ColorBlack)
			}
			return st
		case off >= from && off < to:
			st = st.Underline(true)
			if pm.colors != nil {
				st = st.Foreground(pm.colors[i])
			}
		}
	}
	return st
}

// label writes the names of the co-writers whose cursor is in the runes
// start..end (end too on a line's last row: the cursor after its text)
// after the row, from x: an underlined space where the cursor is after
// the text, then [Name].
func (pm tuiPeerMarks) label(m *tuiTerm, x, y, start, end int, last bool) {
	atEnd := false
	var names []int
	for i, p := range pm.peers {
		if p.Cursor >= start && (p.Cursor < end || last && p.Cursor == end) {
			names = append(names, i)
			atEnd = atEnd || p.Cursor == end
		}
	}
	if len(names) == 0 {
		return
	}
	if atEnd {
		st := tuiPlain.Underline(true).Bold(true)
		if pm.colors != nil {
			st = st.Background(pm.colors[names[0]])
		}
		x = m.put(x, y, " ", st)
	}
	for _, i := range names {
		st := tuiQuiet
		if pm.colors != nil {
			st = tuiPlain.Foreground(pm.colors[i])
		}
		x = m.put(x+1, y, "["+pm.peers[i].Name+"]", st)
	}
}

// drawList draws the open list: its title, what its keys do, its rows.
func (m *tuiTerm) drawList() (cx, cy int) {
	l := m.t.list
	x := m.put(0, 1, l.title, tuiPlain.Bold(true))
	m.fill(x, 1, tuiPlain)
	y0 := 2
	if l.keys != "" {
		m.put(0, 2, l.keys, tuiQuiet)
		y0 = 3
	}
	if l.say != nil { // how far it is (Send to Phone's, tui_phone.go), as the side pane's
		if say := l.say(); say != "" {
			m.put(0, y0, say, tuiQuiet)
			y0++
		}
	}
	room := max(m.bodyRows()-(y0-1), 1)
	if l.at < m.listTop {
		m.listTop = l.at
	}
	if l.at >= m.listTop+room {
		m.listTop = l.at - room + 1
	}
	m.listTop = max(min(m.listTop, len(l.rows)-1), 0)
	for k := 0; k < room; k++ {
		i := m.listTop + k
		if i >= len(l.rows) {
			break
		}
		style := tuiPlain
		if l.rows[i].act == nil && i != l.at {
			style = tuiPlain
		}
		if l.marked != nil && l.marked(i) {
			style = tuiPlain.Reverse(true)
		}
		if i == l.at {
			style = tuiChosen
			cx, cy = 0, y0+k
		}
		x := m.put(0, y0+k, l.rows[i].text, style)
		if i == l.at {
			m.fill(x, y0+k, style)
		}
	}
	return cx, cy
}

// drawSide draws the side pane beside the script: a rule, its title, the
// line that follows the cursor (the source's where), its rows, those of
// the cursor's place marked ▸; the chosen row shown while the pane has
// the keyboard, and its place given for the terminal's cursor.
func (m *tuiTerm) drawSide(sd *tuiSide, lay tuiLayout) (cx, cy int) {
	l := sd.list()
	x0 := lay.paneX
	for y := 1; y <= lay.body; y++ {
		m.s.SetContent(lay.textCols, y, '│', nil, tuiQuiet)
	}
	title := tuiPlain.Bold(true)
	if sd.focus {
		title = title.Underline(true)
	}
	m.put(x0, 1, l.title, title)
	y0 := 2
	if l.say != nil {
		if say := l.say(); say != "" {
			m.put(x0, 2, say, tuiQuiet)
			y0 = 3
		}
	}
	room := max(lay.body-(y0-1), 1)
	at := l.at
	here := sd.sideHere()
	if !sd.focus && len(here) > 0 { // in sight: the cursor's rows, the first of them
		at = len(l.rows)
		for r := range here {
			at = min(at, r)
		}
	}
	if at < m.sideTop {
		m.sideTop = at
	}
	if at >= m.sideTop+room {
		m.sideTop = at - room + 1
	}
	m.sideTop = max(min(m.sideTop, len(l.rows)-1), 0)
	cx, cy = -1, -1
	for k := 0; k < room; k++ {
		i := m.sideTop + k
		if i >= len(l.rows) {
			break
		}
		style, mark := tuiPlain, "  "
		if here[i] {
			mark = "▸ "
			if !sd.focus {
				style = tuiPlain.Bold(true)
			}
		}
		x := m.put(x0, y0+k, mark, style)
		if l.marked != nil && l.marked(i) { // selected, to link
			style = style.Reverse(true)
		}
		if i == l.at && sd.focus {
			style = tuiChosen
			cx, cy = x, y0+k
		}
		x = m.put(x, y0+k, l.rows[i].text, style)
		if i == l.at && sd.focus {
			m.fill(x, y0+k, style)
		}
	}
	return cx, cy
}

// drawHints draws the hint row on row y: the keys that matter now
// (tui_hints.go), each key marked, as many as fit.
func (m *tuiTerm) drawHints(y int) {
	w, _ := m.s.Size()
	text, keys := hintsText(m.t.keyHints(), w, runewidth.StringWidth)
	x := 0
	col := 0
	for _, r := range text {
		st := tuiQuiet
		for _, k := range keys {
			if col >= k[0] && col < k[1] {
				st = tuiBar
			}
		}
		m.s.SetContent(x, y, r, nil, st)
		rw := max(runewidth.RuneWidth(r), 1)
		x += rw
		col += rw
	}
}

// drawMenu draws the open menu under its title, and gives the chosen
// row's place.
func (m *tuiTerm) drawMenu() (cx, cy int) {
	mn := m.t.menu
	d := mn.menus[mn.at]
	x0 := 0
	for i := 0; i < mn.at; i++ {
		x0 += runewidth.StringWidth(" " + mn.menus[i].title + " ")
	}
	width := 0
	label := func(r tuiMenuRow) string {
		s := strings.Repeat("  ", r.indent) + r.label
		if r.key != "" {
			s += "  " + r.key
		}
		if r.c != nil && !r.c.inTUI() {
			s += "  (" + T("in the window") + ")"
		}
		return s
	}
	for _, r := range d.rows {
		width = max(width, runewidth.StringWidth(label(r)))
	}
	w, _ := m.s.Size()
	width = min(width+2, w)
	x0 = max(min(x0, w-width), 0)
	room := m.bodyRows()
	top := 0
	if mn.row >= room {
		top = mn.row - room + 1
	}
	for k := 0; k < room && top+k < len(d.rows); k++ {
		i := top + k
		r := d.rows[i]
		style := tuiBar
		switch {
		case i == mn.row:
			style = tuiPlain
			cx, cy = x0, 1+k
		case r.head:
			style = tuiBar.Bold(true)
		case r.c != nil && !r.c.inTUI():
			style = tuiBar.Dim(true)
		}
		text := " " + label(r)
		if r.sep {
			text = strings.Repeat("─", width)
		}
		x := m.put(x0, 1+k, text, style)
		for ; x < x0+width; x++ {
			m.s.SetContent(x, 1+k, ' ', nil, style)
		}
	}
	return cx, cy
}

// drawRibbonTabs draws the ribbon's tab row on the top row: the tabs,
// then Commands and Menus, the chosen tab bold, the row scrolled so
// the item the keyboard is on is in sight; it gives where that item is.
func (m *tuiTerm) drawRibbonTabs(v *tuiRibbonView) (cx int) {
	r := m.t.ribbon
	w, _ := m.s.Size()
	at := r.item
	if !r.onTabs {
		at = v.chosen
	}
	// the items' columns, a bar before the ends
	xs := make([]int, len(v.items))
	x := 0
	for i, it := range v.items {
		if i == v.tabs && i > 0 {
			x += runewidth.StringWidth(tuiRibbonBar) - 1
		}
		xs[i] = x
		x += runewidth.StringWidth(" " + it.shown() + " ")
	}
	off := 0
	if at >= 0 && at < len(xs) {
		end := xs[at] + runewidth.StringWidth(" "+v.items[at].shown()+" ")
		if end > w-1 {
			off = end - (w - 1)
		}
	}
	m.fill(0, 0, tuiBar)
	for i, it := range v.items {
		style := tuiBar
		switch {
		case r.onTabs && i == r.item:
			style = tuiPlain
		case i == v.chosen:
			style = tuiBar.Bold(true)
		}
		if i == v.tabs && i > 0 {
			m.putClipped(xs[i]-off-1, 0, strings.TrimSpace(tuiRibbonBar), tuiBar, w)
		}
		tip := tipAt(it.name, it.tip)
		if tip >= 0 {
			tip++ // after the space before it
		}
		m.putTip(xs[i]-off, 0, " "+it.shown()+" ", tip, style, w)
	}
	if off > 0 {
		m.s.SetContent(0, 0, '‹', nil, tuiBar)
	}
	if x-off > w {
		m.s.SetContent(w-1, 0, '›', nil, tuiBar)
	}
	if at >= 0 && at < len(xs) {
		return xs[at] - off
	}
	return 0
}

// drawRibbon draws the chosen tab's groups under the tab row, over the
// text, and gives where the cursor goes: on the button or tab chosen.
func (m *tuiTerm) drawRibbon() (cx, cy int) {
	t := m.t
	r := t.ribbon
	v := t.ribbonView()
	w, _ := m.s.Size()
	tabX := m.drawRibbonTabs(&v)
	caps, spots, rows := v.layout(w, runewidth.StringWidth)
	rows = min(rows, max(m.bodyRows(), 1))
	for y := 1; y <= rows; y++ {
		m.fill(0, y, tuiBar)
	}
	for gi, g := range v.groups {
		c := caps[gi]
		if c.row >= rows {
			continue
		}
		if gi > 0 {
			bar := strings.TrimSpace(tuiRibbonBar)
			if bx := c.x - 2; bx > 0 {
				m.putClipped(bx, 1+c.row, bar, tuiBar, w)
			}
		}
		m.putClipped(c.x, 1+c.row, g.caption+":", tuiBar.Bold(true), w)
	}
	cx, cy = tabX, 0
	for i, b := range v.buttons {
		s := spots[i]
		if s.row >= rows {
			continue
		}
		style := tuiBar
		if b.c != nil && !b.c.inTUI() {
			style = tuiBar.Dim(true)
		}
		if !r.onTabs && i == r.btn {
			style = tuiPlain
			cx, cy = s.x, 1+s.row
		}
		if i > 0 && v.buttons[i-1].group == b.group && spots[i-1].row == s.row {
			m.putClipped(s.x-runewidth.StringWidth(tuiRibbonDot)+1, 1+s.row, "·", tuiBar, w)
		}
		m.putTip(s.x, 1+s.row, b.shown(), tipAt(b.label, b.tip), style, w)
	}
	return cx, cy
}

// putClipped writes s at x, y in style, the columns before 0 and from
// w on left out.
func (m *tuiTerm) putClipped(x, y int, s string, style tcell.Style, w int) {
	for _, r := range s {
		if x >= 0 && x < w {
			m.s.SetContent(x, y, r, nil, style)
		}
		x += max(runewidth.RuneWidth(r), 1)
	}
}

// putTip writes s as putClipped does, its rune at tip (-1: none)
// underlined: a key tip's letter.
func (m *tuiTerm) putTip(x, y int, s string, tip int, style tcell.Style, w int) {
	for i, r := range []rune(s) {
		st := style
		if i == tip {
			st = st.Underline(true)
		}
		if x >= 0 && x < w {
			m.s.SetContent(x, y, r, nil, st)
		}
		x += max(runewidth.RuneWidth(r), 1)
	}
}
