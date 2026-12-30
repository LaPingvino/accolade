// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"github.com/gdamore/tcell/v2"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// newTestTUI is a terminal session in a test terminal (tcell's
// simulation screen, cols×rows), with text in it, keys as given
// ("standard", "vim", "helix"); its settings in the test's home.
func newTestTUI(t *testing.T, text, keys string, cols, rows int) (*tuiTerm, tcell.SimulationScreen) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows: os.UserHomeDir reads USERPROFILE
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	settings := NewSettings()
	settings.SetString("editor-keys", keys)
	ts, err := newTUISession(settings, "")
	if err != nil {
		t.Fatal(err)
	}
	ts.ed.SetText(text)
	ts.ed.SetCursorOffset(0)
	ts.hasChanges = false
	ts.vim.reset(keys != "standard")
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(cols, rows)
	t.Cleanup(s.Fini)
	m := newTUITerm(s, ts)
	m.draw()
	return m, s
}

// tuiType types keys in the terminal: characters, and <name> for a
// named key (<Esc>, <Enter>, <F10>, <Down>, <C-s> for Ctrl+S, <S-F8>).
func tuiType(m *tuiTerm, keys string) {
	for len(keys) > 0 {
		if keys[0] == '<' {
			if end := strings.IndexByte(keys, '>'); end > 1 {
				name := keys[1:end]
				keys = keys[end+1:]
				k := tuiKey{name: name}
				switch {
				case strings.HasPrefix(name, "C-"):
					k = tuiKey{r: rune(name[2]), ctrl: true}
				case strings.HasPrefix(name, "S-"):
					k = tuiKey{name: name[2:], shift: true}
				case strings.HasPrefix(name, "A-") && len(name) > 3: // a named key: <A-Down>
					k = tuiKey{name: name[2:], alt: true}
				case strings.HasPrefix(name, "A-"):
					k = tuiKey{r: rune(name[2]), alt: true}
				}
				m.key(k)
				m.draw()
				continue
			}
		}
		r := []rune(keys)[0]
		m.key(tuiKey{r: r})
		m.draw()
		keys = keys[len(string(r)):]
	}
}

// keyEvent is a named key's event.
func keyEvent(name string) *fyne.KeyEvent { return &fyne.KeyEvent{Name: fyne.KeyName(name)} }

// screenText is the test terminal's rows as text.
func screenText(s tcell.SimulationScreen) []string {
	cells, w, h := s.GetContents()
	rows := make([]string, h)
	for y := 0; y < h; y++ {
		var b strings.Builder
		for x := 0; x < w; x++ {
			c := cells[y*w+x]
			if len(c.Runes) > 0 && c.Runes[0] != 0 {
				b.WriteString(string(c.Runes))
			} else {
				b.WriteByte(' ')
			}
		}
		rows[y] = strings.TrimRight(b.String(), " ")
	}
	return rows
}

// onScreen reports whether some row of the screen holds s.
func onScreen(s tcell.SimulationScreen, want string) bool {
	for _, r := range screenText(s) {
		if strings.Contains(r, want) {
			return true
		}
	}
	return false
}

// The session interface: the same keys, ex commands and undo give the
// same text in the window and in the terminal.
func TestSessionInterfaceBothFrontEnds(t *testing.T) {
	const text = "INT. BARN - DAY\n\nRain falls.\n"
	w := newTestWindow(t, text)
	m, _ := newTestTUI(t, text, "standard", 80, 24)
	for _, c := range []struct {
		name string
		s    session
	}{{"window", w}, {"terminal", m.t}} {
		s := c.s
		e := s.scriptEditor()
		e.SetText(text)
		e.SetCursorOffset(0)
		runExIn(s, "%s/Rain/Snow/", [2]int{-1, -1})
		if got := e.Text(); got != "INT. BARN - DAY\n\nSnow falls.\n" {
			t.Errorf("%s: :s gave %q", c.name, got)
		}
		s.undo()
		if got := e.Text(); got != text {
			t.Errorf("%s: undo gave %q", c.name, got)
		}
		// the Final Draft flow: Tab on an empty line makes a cue, typed in
		// capitals; Enter goes to its dialogue
		e.Navigate(func(b *buffer.Buffer) { b.SetCursor(b.Len(), false) })
		e.TypedKey(keyEvent("Return"))
		e.TypedKey(keyEvent("Tab"))
		for _, r := range "anna" {
			e.TypedRune(r)
		}
		e.TypedKey(keyEvent("Return"))
		for _, r := range "Hello." {
			e.TypedRune(r)
		}
		if got := e.Text(); !strings.HasSuffix(got, "\nANNA\nHello.") {
			t.Errorf("%s: the flow gave %q", c.name, got)
		}
		// a command of the session's: an element, the case
		cmd("format.element.Transition").sess(s)
		if got := e.Text(); !strings.HasSuffix(got, "\nANNA\n> HELLO.") {
			t.Errorf("%s: element: %q", c.name, got)
		}
		s.undo()
		// MarkStep: a step of no edit, undone without changing the text
		before := e.Text()
		e.MarkStep("mark")
		s.undo()
		if e.Text() != before {
			t.Errorf("%s: a marked step changed the text", c.name)
		}
		if s.cmdEnv().markdown || s.isMarkdown() {
			t.Errorf("%s: a screenplay reads as Markdown", c.name)
		}
		if len(s.sceneStarts()) == 0 || s.dialect() == nil {
			t.Errorf("%s: no language", c.name)
		}
	}
}

// Vim's keys through the terminal: normal mode, insert, an operator, the
// ex line, undo; what the screen shows follows.
func TestTUIVimKeys(t *testing.T) {
	m, s := newTestTUI(t, "INT. BARN - DAY\n\nRain falls on the roof.\n", "vim", 60, 20)
	tuiType(m, "jjdw")
	if got := m.t.ed.Text(); got != "INT. BARN - DAY\n\nfalls on the roof.\n" {
		t.Fatalf("dw: %q", got)
	}
	tuiType(m, "iSnow <Esc>")
	if got := m.t.ed.Text(); got != "INT. BARN - DAY\n\nSnow falls on the roof.\n" {
		t.Fatalf("insert: %q", got)
	}
	if !onScreen(s, "Snow falls on the roof.") || !onScreen(s, "-- NORMAL --") {
		t.Errorf("the screen does not show the text and the mode:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, ":s/roof/barn/<Enter>")
	if got := m.t.ed.Text(); !strings.Contains(got, "on the barn.") {
		t.Errorf(":s: %q", got)
	}
	tuiType(m, "u")
	if got := m.t.ed.Text(); !strings.Contains(got, "on the roof.") {
		t.Errorf("u: %q", got)
	}
	// :w with a name writes the file; :q leaves
	dir := t.TempDir()
	path := filepath.Join(dir, "barn.fountain")
	tuiType(m, ":w "+path+"<Enter>")
	if data, err := os.ReadFile(path); err != nil || !strings.Contains(string(data), "Snow falls") {
		t.Fatalf(":w: %v %q", err, data)
	}
	tuiType(m, ":q<Enter>")
	if !m.t.quit {
		t.Error(":q did not quit")
	}
}

// Helix's keys and the standard keys through the terminal.
func TestTUIHelixAndStandardKeys(t *testing.T) {
	m, _ := newTestTUI(t, "one two three\n", "helix", 60, 20)
	tuiType(m, "wd")
	if got := m.t.ed.Text(); got != "two three\n" { // w selects "one ", d deletes it
		t.Errorf("helix wd: %q", got)
	}
	m, _ = newTestTUI(t, "one two\n", "standard", 60, 20)
	tuiType(m, "<End>!<S-Left><S-Left>")
	if got := m.t.ed.Text(); got != "one two!\n" {
		t.Errorf("typing: %q", got)
	}
	if got := m.t.ed.SelectedText(); got != "o!" {
		t.Errorf("Shift+Left selected %q", got)
	}
	tuiType(m, "<C-x>")
	if got := m.t.ed.Text(); got != "one tw\n" || m.t.clip != "o!" {
		t.Errorf("Ctrl+X: %q, clipboard %q", got, m.t.clip)
	}
	tuiType(m, "<C-v><C-z><C-z>")
	if got := m.t.ed.Text(); got != "one two!\n" {
		t.Errorf("paste and undo: %q", got)
	}
	// Escape opens the command line with the standard keys; :editor-keys
	// switches them, as the window's setting
	tuiType(m, "<Esc>editor-keys Vim<Enter>")
	if m.t.editorKeys() != "vim" || !m.t.vim.active() || m.t.vim.mode != vimNormal {
		t.Errorf(":editor-keys Vim: keys %q, mode %v", m.t.editorKeys(), m.t.vim.mode)
	}
}

// F10 opens the menu bar the registry makes; a command that runs here
// runs, one of the window's says where it is.
func TestTUIMenu(t *testing.T) {
	m, s := newTestTUI(t, "INT. BARN - DAY\n\nRain.\n", "standard", 100, 40)
	tuiType(m, "<F10>")
	if m.t.menu == nil || !onScreen(s, T("File")) || !onScreen(s, T("Edit")) {
		t.Fatalf("F10: no menu bar:\n%s", strings.Join(screenText(s), "\n"))
	}
	// File > Print… is the window's: its way out, with the PDF to print
	m.t.menu.at = 0
	for i, r := range m.t.menu.menus[0].rows {
		if r.c != nil && r.c.id == "file.print" {
			m.t.menu.row = i
		}
	}
	tuiType(m, "<Enter>")
	if st := m.t.status; !strings.Contains(st, "Print") || !strings.Contains(st, ":export pdf") {
		t.Errorf("File > Print: %q", st)
	}
	// Format > Transition runs here
	m.t.ed.SetCursorOffset(len([]rune("INT. BARN - DAY\n\n")))
	tuiType(m, "<F10>")
	for i, d := range m.t.menu.menus {
		for j, r := range d.rows {
			if r.c != nil && r.c.id == "format.element.Transition" {
				m.t.menu.at, m.t.menu.row = i, j
			}
		}
	}
	tuiType(m, "<Enter>")
	if got := m.t.ed.Text(); !strings.Contains(got, "> Rain.") && !strings.Contains(got, "RAIN.") {
		t.Errorf("Format > Transition: %q", got)
	}
	// Escape closes it; the status says which row is chosen
	tuiType(m, "<F10><Down>")
	if !strings.Contains(m.t.status, ">") {
		t.Errorf("the chosen row is not said: %q", m.t.status)
	}
	tuiType(m, "<Esc>")
	if m.t.menu != nil {
		t.Error("Escape left the menu open")
	}
}

// The menu bar is the registry's: its menus in order, each row a command
// of that menu that applies.
func TestTUIMenuFromRegistry(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n", "standard", 80, 24)
	env := m.t.cmdEnv()
	var titles []string
	for _, d := range commands().menuBar {
		if d.when == nil || d.when(env) {
			titles = append(titles, T(d.title))
		}
	}
	got := m.t.menuBar()
	if len(got) == 0 || len(got) > len(titles) {
		t.Fatalf("%d menus, the registry has %d", len(got), len(titles))
	}
	k := 0
	for _, d := range got {
		for k < len(titles) && titles[k] != d.title {
			k++
		}
		if k == len(titles) {
			t.Fatalf("menu %q is not the registry's, or out of order", d.title)
		}
		for _, r := range d.rows {
			if r.c != nil && !r.c.applies(env) {
				t.Errorf("%s > %s does not apply to a screenplay", d.title, r.label)
			}
		}
	}
}

// Every command is marked for the terminal: it runs there, or it is the
// window's with a way out; never both, never neither.
func TestTUIMarks(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n\nRain.\n", "standard", 80, 24)
	env := m.t.cmdEnv()
	in := 0
	defer func() { t.Logf("%d of %d commands run in the terminal", in, len(commands().commands)) }()
	for _, c := range commands().commands {
		runs := c.inTUI()
		if runs {
			in++
		}
		switch {
		case runs && c.tui.window:
			t.Errorf("%s runs in the terminal and is marked the window's", c.id)
		case !runs && !c.tui.window:
			t.Errorf("%s is not marked for the terminal (tui_marks.go): it runs there, or it is the window's", c.id)
		case c.tui.window:
			way := tuiWayOut(c, env, "film.fountain")
			if !strings.Contains(way, "Accolade's window") {
				t.Errorf("%s: no way out: %q", c.id, way)
			}
			if strings.Contains(c.tui.cli, "{in}") && !strings.Contains(way, "film.fountain") {
				t.Errorf("%s: the Lexington line has no file: %q", c.id, way)
			}
		}
	}
}

// docs/TUI.md's list of the window's commands is tuiWindowOnly, both
// ways, each with its way out where it has one, and its counts are the
// registry's: the page cannot go stale unnoticed.
func TestTUIDocWindowOnly(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("docs", "TUI.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	_, sect, ok := strings.Cut(doc, "<!-- window-only: begin -->")
	sect, _, ok2 := strings.Cut(sect, "<!-- window-only: end -->")
	if !ok || !ok2 {
		t.Fatal("docs/TUI.md: no window-only markers")
	}
	ids := regexp.MustCompile("`([a-z]+\\.[A-Za-z.]+)`")
	named := map[string]string{} // id: its paragraph
	for _, para := range strings.Split(sect, "\n\n") {
		for _, m := range ids.FindAllStringSubmatch(para, -1) {
			if _, twice := named[m[1]]; twice {
				t.Errorf("docs/TUI.md names %s twice", m[1])
			}
			named[m[1]] = para
		}
	}
	for id, cli := range tuiWindowOnly {
		para, ok := named[id]
		switch {
		case !ok:
			t.Errorf("%s is the window's (tuiWindowOnly) but not in docs/TUI.md's list", id)
		case cli != "" && !strings.Contains(para, cli):
			t.Errorf("docs/TUI.md: %s's way out %q is not said with it", id, cli)
		}
	}
	for id := range named {
		if _, ok := tuiWindowOnly[id]; !ok {
			t.Errorf("docs/TUI.md lists %s as the window's, but tuiWindowOnly has it not", id)
		}
	}
	in, all := 0, len(commands().commands)
	for _, c := range commands().commands {
		if c.inTUI() {
			in++
		}
	}
	flat := strings.Join(strings.Fields(doc), " ")
	for _, want := range []string{
		fmt.Sprintf("Of the registry's %d commands, %d run in the terminal and %d are the window's", all, in, all-in),
		fmt.Sprintf("## What stays the window's (%d)", all-in),
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("docs/TUI.md does not say %q", want)
		}
	}
}

// Every command that runs in the terminal runs there: none panics (each
// on a fresh session, closing what it opens).
func TestTUICommandsRun(t *testing.T) {
	for _, c := range commands().commands {
		if !c.inTUI() || c.id == "file.saveAs" {
			continue
		}
		m, _ := newTestTUI(t, "INT. BARN - DAY\n\nRain [[todo: more rain]].\n", "standard", 80, 24)
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s panicked: %v", c.id, r)
				}
			}()
			if c.applies(m.t.cmdEnv()) {
				_ = m.t.runCommand(c, "")
				m.draw()
			}
		}()
	}
}

// The lists: scenes (Enter goes there), notes, F8 through the open items.
func TestTUILists(t *testing.T) {
	text := "INT. BARN - DAY\n\nRain [[todo: more rain]].\n\nEXT. FIELD - NIGHT\n\nWind.\n"
	m, s := newTestTUI(t, text, "standard", 80, 24)
	_ = m.t.runCommand(cmd("view.outline"), "")
	m.draw()
	if m.t.shownList() == nil || !onScreen(s, "2. EXT. FIELD - NIGHT") {
		t.Fatalf("no scenes:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Down><Enter>")
	if line, _ := m.t.ed.Buffer().Position(m.t.ed.CursorOffset()); line != 4 || m.t.shownList() != nil {
		t.Errorf("Enter on the second scene: line %d", line)
	}
	m.t.ed.SetCursorOffset(0)
	tuiType(m, "<F8>")
	if st := m.t.status; !strings.Contains(st, "more rain") {
		t.Errorf("F8: %q", st)
	}
	_ = m.t.runCommand(cmd("view.notes"), "")
	m.draw()
	if !onScreen(s, "more rain") {
		t.Errorf("the notes list has not the to-do:\n%s", strings.Join(screenText(s), "\n"))
	}
}

// Versions: Save Version, the list, Compare as a word diff, F8 through
// the differences; kept where the window keeps them.
func TestTUIVersions(t *testing.T) {
	m, s := newTestTUI(t, "INT. BARN - DAY\n\nRain falls.\n", "standard", 100, 30)
	path := filepath.Join(t.TempDir(), "barn.accolade")
	m.t.setFilePath(path)
	if err := m.t.SaveFile(); err != nil {
		t.Fatal(err)
	}
	if err := m.t.saveVersionArg("First"); err != nil {
		t.Fatal(err)
	}
	m.t.ed.SetText("INT. BARN - DAY\n\nSnow falls.\n")
	if err := m.t.SaveFile(); err != nil {
		t.Fatal(err)
	}
	_ = m.t.runCommand(cmd("file.drafts"), "")
	m.draw()
	if !onScreen(s, "First") {
		t.Fatalf("the version is not listed:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Enter>")
	if !onScreen(s, "[-Rain-]") || !onScreen(s, "{+Snow+}") {
		t.Errorf("Compare shows no word diff:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Esc>")
	_ = m.t.runCommand(cmd("file.drafts"), "")
	tuiType(m, "d")
	m.t.ed.SetCursorOffset(0)
	tuiType(m, "<F8>")
	if !strings.Contains(m.t.status, T("Change")) && !strings.Contains(m.t.status, TC("difference", "Change")) {
		t.Errorf("F8 does not stop at the difference: %q", m.t.status)
	}
	// the window reads the version and the text the terminal wrote
	w := newTestWindow(t, "")
	if err := w.LoadFile(path); err != nil {
		t.Fatal(err)
	}
	if got := w.textEditor.Text(); got != "INT. BARN - DAY\n\nSnow falls.\n" {
		t.Errorf("the window reads %q", got)
	}
	if ds := draftsOf(t, w); len(ds) != 1 || ds[0].Name != "First" {
		t.Errorf("the window's versions: %v", ds)
	}
}

// The files the terminal saves are the window's, byte for byte: a
// .fountain, a .md, an .accolade with its versions.
func TestTUISavesAsTheWindow(t *testing.T) {
	for _, c := range []struct{ name, text string }{
		{"film.fountain", "Title: Barn\n\nINT. BARN - DAY\n\nRain.\n"},
		{"notes.md", "# Notes\n\n- one\n- two\n"},
		{"film.accolade", "INT. BARN - DAY\n\nRain.\n"},
	} {
		dir := t.TempDir()
		src := filepath.Join(dir, "src-"+c.name)
		if err := os.WriteFile(src, []byte(c.text), 0o644); err != nil && !strings.HasSuffix(c.name, ".accolade") {
			t.Fatal(err)
		}
		gui, tui := filepath.Join(dir, "gui-"+c.name), filepath.Join(dir, "tui-"+c.name)
		w := newTestWindow(t, "")
		if strings.HasSuffix(c.name, ".md") {
			w.setMarkdown(true)
		}
		w.textEditor.SetText(c.text)
		w.currentFile = gui
		if err := w.SaveFile(); err != nil {
			t.Fatal(err)
		}
		w.flushBundleWrites()
		m, _ := newTestTUI(t, "", "standard", 80, 24)
		m.t.newDoc(strings.HasSuffix(c.name, ".md"), c.text)
		m.t.setFilePath(tui)
		if err := m.t.SaveFile(); err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(c.name, ".accolade") {
			gb, gt, err1 := readBundle(gui)
			tb, tt, err2 := readBundle(tui)
			if err1 != nil || err2 != nil {
				t.Fatalf("%s: %v %v", c.name, err1, err2)
			}
			if string(gb.Info) != string(tb.Info) || gb.lang != tb.lang || gb.textName != tb.textName || string(gt) != string(tt) {
				t.Errorf("%s: the bundles differ: %s / %s", c.name, gb.Info, tb.Info)
			}
			// and the terminal opens the window's
			m2, _ := newTestTUI(t, "", "standard", 80, 24)
			if err := m2.t.open(gui); err != nil || m2.t.ed.Text() != c.text {
				t.Errorf("%s: the terminal reads the window's as %q (%v)", c.name, m2.t.ed.Text(), err)
			}
			continue
		}
		g, _ := os.ReadFile(gui)
		u, _ := os.ReadFile(tui)
		if string(g) != string(u) {
			t.Errorf("%s: the window wrote %q, the terminal %q", c.name, g, u)
		}
	}
}

// The terminal asks for no Fyne app: run with none (a process of its
// own), it types, saves and quits, and nothing is written over the
// screen.
func TestTUIWithoutApp(t *testing.T) {
	if os.Getenv("ACCOLADE_TUI_CHILD") != "" {
		path := os.Getenv("ACCOLADE_TUI_CHILD")
		settings := NewSettings()
		ts, err := newTUISession(settings, "")
		if err != nil {
			panic(err)
		}
		s := tcell.NewSimulationScreen("UTF-8")
		if err := s.Init(); err != nil {
			panic(err)
		}
		s.SetSize(80, 24)
		m := newTUITerm(s, ts)
		m.draw()
		tuiType(m, "INT. BARN - DAY<Enter>Rain.<F10><Esc><F8>")
		tuiType(m, "<Esc>:w "+path+"<Enter><Esc>:q<Enter>")
		os.Stdout.WriteString("quit:" + map[bool]string{true: "yes", false: "no"}[ts.quit] + "\n")
		return
	}
	path := filepath.Join(t.TempDir(), "child.fountain")
	cmd := exec.Command(os.Args[0], "-test.run=^TestTUIWithoutApp$")
	cmd.Env = append(os.Environ(), "ACCOLADE_TUI_CHILD="+path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the terminal failed without an app: %v\n%s", err, out)
	}
	if strings.Contains(string(out), "Fyne error") {
		t.Errorf("the terminal asked for Fyne's app:\n%s", out)
	}
	if !strings.Contains(string(out), "quit:yes") {
		t.Errorf("the terminal did not quit:\n%s", out)
	}
	if data, err := os.ReadFile(path); err != nil || !strings.Contains(string(data), "INT. BARN - DAY") {
		t.Errorf("not saved: %v %q", err, data)
	}
}

// accolade --help names --tui; --tui is the terminal's, a file after it.
func TestTUIArgsAndHelp(t *testing.T) {
	if f, ok := tuiArgs([]string{"--tui", "film.fountain"}); !ok || f != "film.fountain" {
		t.Errorf("--tui film.fountain: %q %v", f, ok)
	}
	if _, ok := tuiArgs([]string{"film.fountain"}); ok {
		t.Error("a file alone is not the terminal's")
	}
	if !wantsHelp([]string{"--help"}) || !strings.Contains(accoladeUsage, "--tui") {
		t.Error("accolade --help does not mention --tui")
	}
}

// Every key the vim and helix help names, typed through the terminal
// after each primer the help's test uses: none panics (the terminal has
// no folds, Open Alone or tips to hand them to).
func TestTUIEveryModeKey(t *testing.T) {
	const text = "Title: Barn\n\n# Act One\n\nINT. BARN - DAY\n\nRain [[todo: more]].\n\nANNA\n(quietly)\nHello.\n\n= a beat\n\nEXT. FIELD - NIGHT\n\nWind.\n"
	for _, mode := range []string{"vim", "helix"} {
		for _, d := range documented(mode) {
			for _, primer := range []string{"", "jj", "jjjjjjjj", "yy"} {
				m, _ := newTestTUI(t, text, mode, 80, 24)
				func() {
					defer func() {
						if r := recover(); r != nil {
							t.Errorf("%s: %q after %q panicked: %v", mode, d, primer, r)
						}
					}()
					tuiType(m, primer)
					for _, r := range d {
						m.key(tuiKey{r: r})
					}
					m.t.line, m.t.list, m.t.menu = nil, nil, nil
					m.draw()
				}()
			}
		}
	}
}

// :w with another name a bundle cannot be saved as leaves the file as it
// was; Ctrl keys give the command of theirs that applies.
func TestTUIWriteAndCtrlKeys(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n\nRain.\n", "standard", 80, 24)
	path := filepath.Join(t.TempDir(), "barn.accolade")
	if err := m.t.saveTo(path); err != nil {
		t.Fatal(err)
	}
	runExIn(m.t, "w "+filepath.Join(filepath.Dir(path), "plain.fountain"), [2]int{-1, -1})
	if m.t.currentFile != path {
		t.Errorf("a refused :w name left the file %q", m.t.currentFile)
	}
	if err := m.t.SaveFile(); err != nil {
		t.Errorf(":w after it: %v", err)
	}
	// Ctrl+L is a Markdown link: nothing asked in a screenplay
	tuiType(m, "<C-l>")
	if m.t.line != nil {
		t.Error("Ctrl+L asked for a link in a screenplay")
	}
}

// Progress told on stderr before the screen is up ends its line before
// what follows: "Read 17 of 17 pages" and an error ran together.
func TestTUIProgressEndsItsLine(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	s := &tuiSession{}
	s.tell("Read 17 of 17 pages")
	endProgress()
	endProgress() // once only
	os.Stderr = old
	w.Close()
	out, _ := io.ReadAll(r)
	if !strings.HasSuffix(string(out), "pages\n") || strings.Count(string(out), "\n") != 1 {
		t.Errorf("stderr %q: the progress line not ended once", out)
	}
}

// A paste the terminal brackets comes in as one text, where the cursor
// is, not as typed keys (no completion, no Enter's formatting); and Copy
// reaches the system's clipboard (OSC 52) as Copy in the window does.
func TestTUIPasteAndCopy(t *testing.T) {
	m, _ := newTestTUI(t, "", "standard", 80, 24)
	paste := "INT. BARN - DAY\n\nANNA\nRain.\n"
	m.handle(tcell.NewEventPaste(true))
	for _, r := range paste {
		if r == '\n' {
			m.handle(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
		} else {
			m.handle(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
		}
	}
	m.handle(tcell.NewEventPaste(false))
	if got := m.t.ed.Text(); got != paste {
		t.Errorf("pasted %q, want %q", got, paste)
	}
	var out string
	m.t.copyOut = func(text string) { out = text }
	m.t.selectAll()
	tuiType(m, "<C-c>")
	if out != paste {
		t.Errorf("Copy put %q on the system's clipboard, want %q", out, paste)
	}
}

// A paste while a question waits at the bottom (Join's link, the ex line)
// goes into that line, as one line, not into the script.
func TestTUIPasteIntoTheLine(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n", "standard", 80, 24)
	tuiType(m, "<Esc>") // the ex line
	if m.t.line == nil {
		t.Fatal("no line at the bottom")
	}
	link := "accolade://join/abc123\n"
	m.handle(tcell.NewEventPaste(true))
	for _, r := range link {
		if r == '\n' {
			m.handle(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
		} else {
			m.handle(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
		}
	}
	m.handle(tcell.NewEventPaste(false))
	if m.t.line == nil || string(m.t.line.text) != "accolade://join/abc123" {
		t.Fatalf("the line holds %v, want the link (and still open)", m.t.line)
	}
	if got := m.t.ed.Text(); got != "INT. BARN - DAY\n" {
		t.Errorf("the script changed: %q", got)
	}
}

// Quit is in the keys row while writing and ends the first menu, as Fyne's
// Quit does in the window; choosing it with unsaved changes asks first.
func TestTUIQuitShown(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n", "standard", 120, 24)
	// the command line's q, which a terminal never takes (Ctrl+Q closes COSMIC's terminal)
	if !slices.ContainsFunc(m.t.keyHints(), func(h tuiKeyHint) bool { return h.key == "Esc q" }) {
		t.Errorf("no Esc q in the standard keys row: %v", m.t.keyHints())
	}
	vm, _ := newTestTUI(t, "INT. BARN - DAY\n", "vim", 120, 24)
	if !slices.ContainsFunc(vm.t.keyHints(), func(h tuiKeyHint) bool { return h.key == ":q" }) {
		t.Errorf("no :q in vim's keys row: %v", vm.t.keyHints())
	}
	bar := m.t.menuBar()
	last := bar[0].rows[len(bar[0].rows)-1]
	if last.c != tuiQuitCommand || last.key != "Ctrl+Q" {
		t.Fatalf("the first menu ends with %+v, want Quit (Ctrl+Q)", last)
	}
	m.t.hasChanges = true
	if err := m.t.runCommand(tuiQuitCommand, ""); err != nil || m.t.quit {
		t.Errorf("Quit with changes: err %v, quit %v (should ask first)", err, m.t.quit)
	}
}

// :w ~/… writes in the home folder, as in vim (it made a folder named ~
// part of the path), for a script without a file yet too (a joined one).
func TestTUIWriteTilde(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n\nRain.\n", "vim", 100, 24)
	home, err := os.UserHomeDir() // newTestTUI's temporary home
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, "Documents"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"film.fountain", "film.accolade"} {
		tuiType(m, "<Esc>:w ~/Documents/"+name+"<Enter>")
		if _, err := os.Stat(filepath.Join(home, "Documents", name)); err != nil {
			t.Errorf(":w ~/Documents/%s: %v (status %q)", name, err, m.t.status)
		}
	}
}

// Scrolling the cursor into view keeps a wrapped ghost's
// continuation rows in view too, not only the cursor's row.
func TestTUIGhostScrollsIntoView(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "INT. ROOM %d - DAY\n\nAction %d.\n\n", i, i)
	}
	script := b.String()
	m, s := newTestTUI(t, script, "standard", 40, 12)
	ts := m.t
	ts.ed.SetCursorOffset(len([]rune(script)) - 2)
	ts.ed.SetGhost(" and then the ferry came back before winter, against every promise made")
	m.draw()
	if !onScreen(s, "against every") {
		t.Errorf("ghost continuation not scrolled into view:\n%s", strings.Join(screenText(s), "\n"))
	}
}
