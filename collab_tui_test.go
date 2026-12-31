// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"

	"github.com/LaPingvino/accolade/internal/collab"
)

// Editing together in the terminal (tui_collab.go): a window and a
// terminal on one script, and two terminals. The terminal runs its own
// loop here (tuiTerm.run, as accolade --tui does) on a goroutine of its
// own, so what the peers send arrives with no key pressed: the loop
// wakes, takes it and draws it, in the UI's turn the test gives up while
// it waits (waitFor).

// tuiPump runs m's loop until the test ends (its cleanup quits it).
func tuiPump(t *testing.T, m *tuiTerm) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		m.run()
		close(done)
	}()
	t.Cleanup(func() { tuiQuit(t, m, done) })
}

// tuiQuit quits m's loop and waits (up to 5 s) until it is done.
func tuiQuit(t *testing.T, m *tuiTerm, done chan struct{}) {
	t.Helper()
	m.t.quit = true
	m.t.wake()
	deadline := time.Now().Add(5 * time.Second)
	for {
		select {
		case <-done:
			return
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the terminal's loop did not end")
		}
		uiSleep(5 * time.Millisecond)
	}
}

// tuiOnScreen waits until the terminal's screen holds want, drawn by its
// own loop.
func tuiOnScreen(t *testing.T, s tcell.SimulationScreen, want string) {
	t.Helper()
	waitFor(t, "the terminal shows "+want, func() bool { return onScreen(s, want) })
}

// tuiJoin joins key's script in the terminal from its ex line, as
// another computer: the state the sharer kept is not this one's.
func tuiJoin(t *testing.T, m *tuiTerm, key collab.Key, name string) {
	t.Helper()
	_ = os.Remove(keptSharedPath(key))
	m.t.settings.SetString("your-name", name)
	tuiType(m, "<Esc>join-shared-script "+shareLink(key)+"<Enter>")
	if m.t.shared == nil || m.t.shared.key != key {
		t.Fatalf("not joined: %q", m.t.status)
	}
}

const tuiTogetherScript = "INT. BARN - DAY\n\nRain falls on the roof.\n\nINT. LOFT - NIGHT\n\nAnna lights the lamp.\n"

// A window and a terminal write one script: edits both ways (the
// window's drawn in the terminal with no key pressed), each one's cursor
// and selection in the other's, the window's breakdown tag in the
// terminal's, the window leaving said in the terminal.
func TestTUITogetherWithWindow(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	_, app := newDialogTestWindow(t)
	holdUI(t)
	a := app.newWindow()
	a.textEditor.SetText(tuiTogetherScript)
	key, _ := collab.NewKey()
	a.startSharing(key, false)
	sayAs(a, "Ann")
	tagNow(t, a, "lamp", 0, "Props")
	t.Cleanup(a.stopSharing)

	m, s := newTestTUI(t, "", "standard", 100, 24)
	tuiPump(t, m)
	tuiJoin(t, m, key, "Tom")
	ts := m.t
	connectSessions(t, a.shared.session, ts.shared.session)
	waitFor(t, "the terminal has the script", func() bool { return ts.ed.Text() == tuiTogetherScript })
	tuiOnScreen(t, s, "Rain falls on the roof.")

	// the window's edit, drawn by the terminal's loop
	a.fyneWindow.Canvas().Focus(a.textEditor)
	a.textEditor.SetCursorOffset(len([]rune(tuiTogetherScript)))
	test.Type(a.textEditor, "\nThe roof leaks.\n")
	tuiOnScreen(t, s, "The roof leaks.")

	// the terminal's edit, in the window
	ts.goToLine(2)
	tuiType(m, "<End> Hard.")
	textIs(t, a, "a", ts.ed.Text())
	if !strings.Contains(a.textEditor.Text(), "Rain falls on the roof. Hard.") {
		t.Fatalf("the window has %q", a.textEditor.Text())
	}

	// the terminal's cursor and selection in the window
	ts.goToLine(6)
	tuiType(m, "<S-Right><S-Right><S-Right><S-Right><S-Right>")
	waitFor(t, "Tom on line 6 in the window", func() bool { return a.textEditor.PeerLines()[6] == "Tom" })
	waitFor(t, "Tom's selection in the window", func() bool {
		p := a.textEditor.Peers()
		return len(p) == 1 && p[0].Cursor-p[0].From == 5
	})

	// the window's cursor in the terminal: marked, named, on the info row
	a.textEditor.SetCursorOffset(0)
	a.onCursorChanged()
	waitFor(t, "Ann in the terminal", func() bool {
		p := ts.ed.Peers()
		return len(p) == 1 && p[0].Name == "Ann" && p[0].Cursor == 0
	})
	tuiOnScreen(t, s, "[Ann]")
	tuiOnScreen(t, s, "Ann on line 1")
	if !strings.Contains(screenText(s)[1], "[Ann]") {
		t.Errorf("Ann's name not on her row: %q", screenText(s)[1])
	}
	x := strings.Index(screenText(s)[1], "INT.")
	cell, _, st, _ := s.GetContent(x, 1)
	if _, _, attrs := st.Decompose(); cell != 'I' || attrs&tcell.AttrUnderline == 0 {
		t.Errorf("Ann's cursor not marked: %q %v", cell, attrs)
	}

	// the window's breakdown tag, the terminal's too (kept with its extras)
	waitFor(t, "the lamp tagged in the terminal", func() bool {
		f := ts.breakdownNow()
		return len(f.Tags) == 1 && len(f.Elements) == 1 && f.Elements[0].Name == "lamp"
	})
	if f, err := readBreakdown(ts.extrasHome()); err != nil || len(f.Tags) != 1 {
		t.Errorf("the terminal kept %d tags (%v)", len(f.Tags), err)
	}
	tagNow(t, a, "roof", 0, "Set Dressing")
	waitFor(t, "the roof tagged in the terminal", func() bool { return len(ts.breakdownNow().Tags) == 2 })

	// the window leaves: said on the terminal's status line, gone from the
	// text and the info row
	a.leaveSession()
	tuiOnScreen(t, s, T("%s left the shared script", "Ann"))
	waitFor(t, "Ann's marks gone", func() bool { return len(ts.ed.Peers()) == 0 })
	if onScreen(s, "[Ann]") || onScreen(s, "Ann on line") {
		t.Error("Ann still shown")
	}
}

// Two terminals: one shares from its ex line (Edit Together,
// Share), the link on its clipboard; the other joins with it. Edits both
// ways, each one's cursor in the other; F10 has the Session menu, its
// commands the terminal's (but the Table Read's); the document's type
// shared; quitting one leaves: the other says so.
func TestTwoTerminalsTogether(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	holdUI(t)
	m1, s1 := newTestTUI(t, tuiTogetherScript, "vim", 100, 24)
	m1.t.settings.SetString("your-name", "Uma")
	done1 := make(chan struct{})
	go func() {
		m1.run()
		close(done1)
	}()
	quit1 := false
	t.Cleanup(func() {
		if !quit1 {
			tuiQuit(t, m1, done1)
		}
	})
	tuiType(m1, ":edit-together<Enter>")
	if m1.t.shownList() == nil || m1.t.shared != nil {
		t.Fatal("Edit Together did not ask first")
	}
	tuiType(m1, "<Enter>") // Share
	if m1.t.shared == nil {
		t.Fatalf("not shared: %q", m1.t.status)
	}
	link := m1.t.clip
	key, err := collab.ParseKey(link)
	if err != nil || key != m1.t.shared.key {
		t.Fatalf("the clipboard has %q", link)
	}
	if !onScreen(s1, link[:40]) {
		t.Error("the link is not shown")
	}
	tuiType(m1, "<Esc>")

	m2, s2 := newTestTUI(t, "", "standard", 100, 24)
	tuiPump(t, m2)
	tuiJoin(t, m2, key, "Vic")
	connectSessions(t, m1.t.shared.session, m2.t.shared.session)
	waitFor(t, "the second has the script", func() bool { return m2.t.ed.Text() == tuiTogetherScript })
	tuiOnScreen(t, s2, "Anna lights the lamp.")

	// edits both ways
	m2.t.goToLine(6)
	tuiType(m2, "<End> It flickers.")
	tuiOnScreen(t, s1, "Anna lights the lamp. It flickers.")
	m1.t.goToLine(0)
	tuiType(m1, "OFADE IN:<Esc>")
	tuiOnScreen(t, s2, "FADE IN:")
	if m1.t.ed.Text() != m2.t.ed.Text() {
		t.Fatalf("apart:\n%q\n%q", m1.t.ed.Text(), m2.t.ed.Text())
	}

	// each one's place in the other: marked and named, and listed
	m2.t.goToLine(3)
	tuiType(m2, "<Right>")
	tuiOnScreen(t, s1, "[Vic]")
	tuiOnScreen(t, s1, "Vic on line 4")
	tuiOnScreen(t, s2, "[Uma]")
	if err := m1.t.runCommand(cmd("session.follow"), ""); err != nil { // Session > Follow in F10
		t.Fatal(err)
	}
	if m1.t.shownList() == nil || len(m1.t.shownList().rows) != 1 || !strings.Contains(m1.t.shownList().rows[0].text, "Vic") {
		t.Fatalf("Follow lists %v (%q)", m1.t.shownList(), m1.t.status)
	}
	tuiType(m1, "<Enter>")
	if m1.t.shared.follow == "" || editorCursorLine(m1.t.ed) != 3 {
		t.Errorf("not following Vic: line %d", editorCursorLine(m1.t.ed))
	}
	m2.t.goToLine(7)
	tuiType(m2, "<Right>")
	waitFor(t, "Uma's cursor follows Vic", func() bool { return editorCursorLine(m1.t.ed) == 7 })
	tuiType(m1, ":stop-following<Enter>:follow Vi<Enter>")
	if m1.t.shared.follow == "" {
		t.Errorf(":follow Vi: %q", m1.t.status)
	}

	// F10: the Session menu, its commands run here
	m2.t.openMenu()
	var session *tuiMenuDef
	for i, d := range m2.t.menu.menus {
		if d.title == T("Session") {
			session = &m2.t.menu.menus[i]
		}
	}
	if session == nil {
		t.Fatal("no Session menu while shared")
	}
	for _, r := range session.rows {
		if r.c != nil && !r.c.inTUI() && !strings.HasPrefix(r.c.id, "tableread.") { // the Table Read's follow link is the window's
			t.Errorf("%s is the window's", r.label)
		}
	}
	m2.t.menu = nil

	// the document's type goes to the other too
	tuiType(m1, ":document-type markdown<Enter>")
	waitFor(t, "the second a Markdown document", func() bool { return m2.t.markdown })

	// the first quits: off the second's list at once, said there
	m1.t.quit = true
	m1.t.wake()
	tuiQuit(t, m1, done1)
	quit1 = true
	if m1.t.shared != nil {
		t.Error("quitting left the script shared")
	}
	tuiOnScreen(t, s2, T("%s left the shared script", "Uma"))
	waitFor(t, "Uma gone", func() bool { return len(m2.t.ed.Peers()) == 0 && len(m2.t.shared.session.Here()) == 0 })

	// leaving keeps the script, as it is
	text := m2.t.ed.Text()
	tuiType(m2, "<Esc>leave-shared-script<Enter>")
	if m2.t.shared != nil || m2.t.ed.Text() != text {
		t.Errorf("after Leave: shared %v, %q", m2.t.shared != nil, m2.t.status)
	}
	if _, err := os.Stat(keptSharedPath(key)); err == nil {
		t.Error("the state kept after Leave")
	}
}

// Editing together in a process with no window's app, as accolade --tui
// runs: sharing, joining and a peer's edit drawn, nothing asking Fyne.
func TestTUITogetherWithoutApp(t *testing.T) {
	if os.Getenv("ACCOLADE_TUI_TOGETHER_CHILD") != "" {
		tuiAlone()
		noTrackers(t)
		t.Setenv("XDG_DATA_HOME", t.TempDir())
		holdUI(t)
		m1, _ := newTestTUI(t, tuiTogetherScript, "standard", 100, 24)
		tuiPump(t, m1)
		tuiType(m1, "<Esc>edit-together<Enter><Enter><Esc>")
		if m1.t.shared == nil {
			t.Fatalf("not shared: %q", m1.t.status)
		}
		m2, s2 := newTestTUI(t, "", "standard", 100, 24)
		tuiPump(t, m2)
		tuiJoin(t, m2, m1.t.shared.key, "Vic")
		connectSessions(t, m1.t.shared.session, m2.t.shared.session)
		tuiOnScreen(t, s2, "Anna lights the lamp.")
		m1.t.goToLine(2)
		tuiType(m1, "<End> Hard.")
		tuiOnScreen(t, s2, "Rain falls on the roof. Hard.")
		os.Stdout.WriteString("together:yes\n")
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestTUITogetherWithoutApp$", "-test.v")
	cmd.Env = append(os.Environ(), "ACCOLADE_TUI_TOGETHER_CHILD=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("editing together failed without an app: %v\n%s", err, out)
	}
	if strings.Contains(string(out), "Fyne error") {
		t.Errorf("the terminal asked for Fyne's app:\n%s", out)
	}
	if !strings.Contains(string(out), "together:yes") {
		t.Errorf("not together:\n%s", out)
	}
}

// Chat in the terminal: joining opens it beside the script (the side
// pane), :chat <text> sends to the window, a peer's message shows in
// the pane wrapped and read, Enter on your own message there deletes
// it and keeps the pane's keyboard, :side off and a message is unread
// until :chat opens the pane again; narrow, :chat is the full list.
func TestTUIChat(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	_, app := newDialogTestWindow(t)
	holdUI(t)
	a := app.newWindow()
	a.textEditor.SetText(tuiTogetherScript)
	key, _ := collab.NewKey()
	a.startSharing(key, false)
	t.Cleanup(a.stopSharing)
	m, s := newTestTUI(t, "", "standard", 100, 24)
	tuiPump(t, m)
	tuiJoin(t, m, key, "Tom")
	ts := m.t
	connectSessions(t, a.shared.session, ts.shared.session)
	waitFor(t, "the terminal has the script", func() bool { return ts.ed.Text() == tuiTogetherScript })
	waitFor(t, "the chat pane beside the script", func() bool {
		return ts.side != nil && ts.side.kind.id == "chat" && paneHas(s, "Chat")
	})
	tuiType(m, "<Esc>chat lamp scene first?<Enter>")
	waitFor(t, "the window has the message", func() bool { return len(chatMessages(a)) == 1 })
	waitFor(t, "the pane has it too", func() bool { return paneHas(s, "lamp scene") })
	if err := sendChat(a, "yes, and the loft scene after that, with the lamp lit"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the peer's message in the pane", func() bool { return paneHas(s, "loft") })
	if ts.shared.chatUnread != 0 {
		t.Errorf("unread with the pane in sight %d", ts.shared.chatUnread)
	}
	for _, r := range ts.side.base.rows { // wrapped to the pane, not cut off
		if w := runewidth.StringWidth(r.text); w > ts.sideCols {
			t.Errorf("a chat row %d wide in a %d pane: %q", w, ts.sideCols, r.text)
		}
	}
	// Enter on your own message in the pane deletes it, keyboard stays
	tuiType(m, "<F6>")
	for i, r := range ts.side.base.rows {
		if strings.Contains(r.text, "lamp scene") {
			ts.side.base.at = i
		}
	}
	tuiType(m, "<Enter>")
	waitFor(t, "the window without it", func() bool { return len(chatMessages(a)) == 1 })
	waitFor(t, "the pane without it", func() bool { return !paneHas(s, "lamp scene") })
	if ts.side == nil || !ts.side.focus {
		t.Error("deleting in the pane: the keyboard left it")
	}
	tuiType(m, "<Esc><Esc>side off<Enter>")
	waitFor(t, "the pane away", func() bool { return ts.side == nil })
	if err := sendChat(a, "again"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the terminal is told", func() bool { return strings.Contains(ts.status, "new chat message") })
	if ts.shared.chatUnread != 1 {
		t.Errorf("unread with no pane %d, want 1", ts.shared.chatUnread)
	}
	tuiType(m, "<Esc>chat<Enter>") // wide: beside the script again, not full screen
	waitFor(t, "the pane again", func() bool {
		return ts.list == nil && ts.side != nil && ts.side.kind.id == "chat" && paneHas(s, "again")
	})
	if ts.shared.chatUnread != 0 {
		t.Errorf("unread after :chat %d", ts.shared.chatUnread)
	}
	// narrow: the full list; wide again: the pane back in sight
	s.SetSize(80, 24)
	ts.wake()
	waitFor(t, "too narrow for the pane", func() bool { return !ts.sideFits })
	tuiType(m, "<Esc>chat<Enter>")
	waitFor(t, "the full chat list", func() bool { return ts.list != nil && ts.list.title == T("Chat") })
	tuiType(m, "<Esc>")
	s.SetSize(140, 24)
	ts.wake()
	waitFor(t, "the pane back", func() bool { return ts.sideFits && paneHas(s, "again") })
}
