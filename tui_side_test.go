// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

// sideScript has two scenes, a to-do and a speaker in each.
const sideScript = "INT. BARN - DAY\n\nRain [[todo: more rain]].\n\nANNA\nWet.\n\nEXT. FIELD - NIGHT\n\nWind.\n\nBEN\nCold.\n"

// paneText is the side pane's part of each screen row: what is right of
// the rule.
func paneText(s tcell.SimulationScreen) []string {
	var out []string
	for _, r := range screenText(s) {
		if _, after, ok := strings.Cut(r, "│"); ok {
			out = append(out, after)
		}
	}
	return out
}

// paneHas reports whether a row of the pane holds want.
func paneHas(s tcell.SimulationScreen, want string) bool {
	for _, r := range paneText(s) {
		if strings.Contains(r, want) {
			return true
		}
	}
	return false
}

// The layout: the script at its format's columns, the pane in the rest
// from the width a pane needs; none narrower, nor without a pane open.
func TestTUISideLayout(t *testing.T) {
	for _, c := range []struct {
		w, page int
		pane    bool
		text    int
	}{
		{80, 61, true, 80}, {93, 61, true, 93}, {94, 61, true, 61}, {120, 61, true, 61}, {200, 61, true, 61},
		{200, 61, false, 61}, // tuiLayoutOf lays it out; the terminal gives the whole width back without a pane (layout)
		{104, 72, true, 104}, {105, 72, true, 72},
	} {
		l := tuiLayoutOf(c.w, 30, c.page, 0, c.pane, true)
		if c.pane && l.textCols != c.text {
			t.Errorf("%d columns, page %d: the script %d wide, want %d", c.w, c.page, l.textCols, c.text)
		}
		if l.need != c.page+1+tuiSideMin {
			t.Errorf("needs %d", l.need)
		}
		if l.paneCols > 0 && (l.paneX != l.textCols+1 || l.paneX+l.paneCols != c.w) {
			t.Errorf("%d: the pane at %d, %d wide", c.w, l.paneX, l.paneCols)
		}
		if l.hints != 28 || l.info != 27 || l.line != 29 || l.body != 26 {
			t.Errorf("rows: %+v", l)
		}
	}
	if l := tuiLayoutOf(100, 30, 61, 0, true, false); l.hints != -1 || l.info != 28 || l.body != 27 {
		t.Errorf("no hint row: %+v", l)
	}
	// on screen: narrow, the outline full screen; wide, beside the script,
	// nothing of the script drawn past its columns
	m, s := newTestTUI(t, sideScript+strings.Repeat("A long line of action that goes on and on past any screenplay's margin. ", 3)+"\n", "standard", 80, 24)
	_ = m.t.runCommand(cmd("view.outline"), "")
	m.draw()
	if m.t.list == nil || m.t.side != nil {
		t.Fatal("narrow: the outline is not full screen")
	}
	tuiType(m, "<Esc>")
	s.SetSize(140, 24)
	m.draw() // a resize is drawn first
	_ = m.t.runCommand(cmd("view.outline"), "")
	m.draw()
	if m.t.list != nil || !paneHas(s, "2. EXT. FIELD - NIGHT") {
		t.Fatalf("wide: no pane:\n%s", strings.Join(screenText(s), "\n"))
	}
	page := m.t.ed.PageColumns
	for _, r := range screenText(s)[1:20] {
		if before, _, ok := strings.Cut(r, "│"); ok && runewidth.StringWidth(before) != page {
			t.Errorf("the script spills past its %d columns: %q", page, before)
		}
	}
	// narrow again: hidden, the keyboard back with the script
	s.SetSize(80, 24)
	m.draw()
	if m.t.side.focus || len(paneText(s)) > 0 {
		t.Error("narrow: the pane still there")
	}
}

// Following the cursor: the current scene marked in the outline, the
// current item among the Revision tab's, the character whose cue it is.
func TestTUISideFollows(t *testing.T) {
	m, s := newTestTUI(t, sideScript, "standard", 140, 30)
	ts := m.t
	at := func(word string) {
		ts.ed.SetCursorOffset(len([]rune(sideScript[:strings.Index(sideScript, word)])))
		m.draw()
	}
	tuiType(m, "<Esc>side outline<Enter><Esc>")
	if ts.side == nil || ts.side.focus {
		t.Fatal(":side outline then Escape: not open beside the script, the keyboard back")
	}
	at("Wind")
	if !paneHas(s, "▸ 2. EXT. FIELD") || paneHas(s, "▸ 1. INT. BARN") {
		t.Errorf("the second scene not marked:\n%s", strings.Join(paneText(s), "\n"))
	}
	at("Rain")
	if !paneHas(s, "▸ 1. INT. BARN") {
		t.Errorf("the first scene not marked:\n%s", strings.Join(paneText(s), "\n"))
	}
	tuiType(m, "<Esc>side revision<Enter><Esc>")
	at("more rain")
	if !paneHas(s, "▸ ") || !paneHas(s, "more rain") {
		t.Errorf("the to-do not marked:\n%s", strings.Join(paneText(s), "\n"))
	}
	tuiType(m, "<Esc>side characters<Enter><Esc>")
	at("BEN")
	if !paneHas(s, "▸ BEN") || paneHas(s, "▸ ANNA") {
		t.Errorf("BEN not marked:\n%s", strings.Join(paneText(s), "\n"))
	}
}

// Focus: F6 to the pane and back, Escape back, Enter acting as the
// full-screen list's (to the scene: the keyboard with it), the row said
// on the status line; keys in the pane do not reach the script.
func TestTUISideFocus(t *testing.T) {
	m, s := newTestTUI(t, sideScript, "standard", 140, 30)
	ts := m.t
	tuiType(m, "<F6>")
	if ts.side == nil || !ts.side.focus || ts.side.kind.id != "outline" {
		t.Fatal("F6 with no pane: the outline, with the keyboard")
	}
	if !strings.Contains(ts.status, "INT. BARN") || !strings.Contains(ts.status, "1/") {
		t.Errorf("the row not said: %q", ts.status)
	}
	text := ts.ed.Text()
	tuiType(m, "<Down>x")
	if ts.ed.Text() != text {
		t.Error("a key in the pane typed into the script")
	}
	if !strings.Contains(ts.status, "2. EXT. FIELD") {
		t.Errorf("Down: %q", ts.status)
	}
	tuiType(m, "<Enter>")
	if line, _ := ts.ed.Buffer().Position(ts.ed.CursorOffset()); line != 7 || ts.side.focus {
		t.Errorf("Enter: line %d, the pane's keyboard %v", line, ts.side.focus)
	}
	tuiType(m, "<F6>")
	if !ts.side.focus {
		t.Fatal("F6: not to the pane")
	}
	tuiType(m, "<F6>")
	if ts.side.focus {
		t.Fatal("F6 again: not back")
	}
	tuiType(m, "<F6><Esc>")
	if ts.side.focus || ts.side == nil {
		t.Fatal("Escape: not back in the script")
	}
	tuiType(m, "y")
	if !strings.Contains(ts.ed.Text(), "\nyEXT.") {
		t.Errorf("typing after Escape: %q", ts.ed.Text())
	}
	// a list acting in the pane stays there; Escape back to the kind's
	ts.ed.SetText(sideScript)
	tuiType(m, "<Esc>side characters<Enter>")
	tuiType(m, "<Enter>")
	if l := ts.side.list(); ts.list != nil || l == ts.side.base || !paneHas(s, "Rename Everywhere") {
		t.Fatalf("a character's commands not in the pane:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Esc>")
	if ts.side.sub != nil || !ts.side.focus {
		t.Error("Escape: not back to the characters")
	}
	// a paste with the pane's keyboard is the script's, not its keys
	text = ts.ed.Text()
	m.pasteHere("dq")
	if ts.side == nil || ts.side.focus || !strings.Contains(ts.ed.Text(), "dq") {
		t.Errorf("a paste in the pane: %v, %q", ts.side, ts.ed.Text())
	}
	tuiType(m, "<F6>q")
	if ts.side != nil {
		t.Error("q: the pane not closed")
	}
}

// Each kind shows in the pane, from :side and from its command.
func TestTUISideKinds(t *testing.T) {
	dir := t.TempDir()
	m, s := newTestTUI(t, sideScript+"\n[[import: Wind? | Wild]]\n", "standard", 150, 40)
	ts := m.t
	path := filepath.Join(dir, "barn.accolade")
	ts.setFilePath(path)
	if err := ts.SaveFile(); err != nil {
		t.Fatal(err)
	}
	if err := ts.saveVersionArg("First"); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"outline": "1. INT. BARN", "cards": "2. EXT. FIELD", "notes": "more rain", "revision": "more rain",
		"characters": "ANNA", "versions": "First", "compare": "First", "source": "No source yet", "chat": "Not editing together", "importNotes": ""}
	for _, k := range sideKinds() {
		tuiType(m, "<Esc>side "+sideName(k.id)+"<Enter>")
		if ts.side == nil || ts.side.kind.id != k.id {
			t.Errorf(":side %s: %q", sideName(k.id), ts.status)
			continue
		}
		if w := want[k.id]; w != "" && !paneHas(s, w) {
			t.Errorf(":side %s shows not %q:\n%s", sideName(k.id), w, strings.Join(paneText(s), "\n"))
		}
		if !paneHas(s, ts.side.base.title) {
			t.Errorf(":side %s: no title %q", sideName(k.id), ts.side.base.title)
		}
		tuiType(m, "<Esc>")
	}
	if err := ts.runCommand(cmd("view.notes"), ""); err != nil || ts.side.kind.id != "notes" || !ts.side.focus {
		t.Errorf("View > Notes: not in the pane (%v)", err)
	}
	tuiType(m, "<Esc>")
	tuiType(m, "<Esc>side nothing<Enter>")
	if !strings.Contains(ts.status, "nothing") {
		t.Errorf(":side nothing: %q", ts.status)
	}
	tuiType(m, "<Esc>side off<Enter>")
	if ts.side != nil || len(paneText(s)) > 0 {
		t.Error(":side off: still there")
	}
}

// Remembered: the pane open comes back in the next session; a kind the
// document has not (Markdown's cards) stays out of sight.
func TestTUISideRemembered(t *testing.T) {
	m, _ := newTestTUI(t, sideScript, "standard", 140, 30)
	tuiType(m, "<Esc>side cards<Enter>")
	if got := m.t.settings.GetString(tuiSidePref); got != "cards" {
		t.Fatalf("kept %q", got)
	}
	ts, err := newTUISession(m.t.settings, "")
	if err != nil {
		t.Fatal(err)
	}
	if ts.side == nil || ts.side.kind.id != "cards" {
		t.Fatal("not opened again")
	}
	if err := ts.newAsked(true, ""); err != nil {
		t.Fatal(err)
	}
	if ts.side != nil || ts.settings.GetString(tuiSidePref) != "cards" {
		t.Error("Markdown: the cards beside it, or forgotten")
	}
}

// Speed: typing makes no list; once it pauses, one.
func TestTUISideTyping(t *testing.T) {
	m, _ := newTestTUI(t, sideScript, "standard", 140, 30)
	ts := m.t
	tuiType(m, "<Esc>side outline<Enter><Esc>")
	ts.ed.SetText(sideScript + "\n")
	ts.side.rev = ts.ed.Buffer().Rev() // as if made for it
	ts.ed.SetCursorOffset(len([]rune(sideScript)) + 1)
	n := ts.side.builds
	tuiType(m, "EXT. ROAD - DAY") // a draw after each key
	if ts.side.builds != n {
		t.Errorf("typing made %d lists", ts.side.builds-n)
	}
	waitFor(t, "the outline made again after the pause", func() bool {
		ts.runJobs()
		return ts.side.builds == n+1
	})
	m.draw()
	if !strings.Contains(strings.Join(ts.side.base.rowsText(), "\n"), "3. EXT. ROAD - DAY") {
		t.Errorf("the new scene not listed: %q", ts.side.base.rowsText())
	}
	time.Sleep(2 * followPause)
	ts.runJobs()
	if ts.side.builds != n+1 {
		t.Errorf("made %d times", ts.side.builds-n)
	}
}

// rowsText is a list's rows' text.
func (l *tuiList) rowsText() []string {
	var out []string
	for _, r := range l.rows {
		out = append(out, r.text)
	}
	return out
}

// The source beside the script: its passages, those the cursor's part
// adapts marked and said where, as the window's pane lights them and
// says; Enter on a passage goes to the scene that uses it.
func TestTUISourceBesideBothFrontEnds(t *testing.T) {
	w, p := sourceWindow(t, sourceScript, sourceStory)
	m, ts := tuiOn(t, w.settings, p)
	m.s.SetSize(150, 40)
	tuiType(m, "<Esc>side source<Enter><Esc>")
	s := m.s.(tcell.SimulationScreen)
	if !paneHas(s, "She opened the door") {
		t.Fatalf("no passages:\n%s", strings.Join(screenText(s), "\n"))
	}
	ws := w.sourcePane()
	for _, line := range []string{"Anna at the door", "ANNA", "EXT. GARDEN - DAY", "Title: The Garden"} {
		n := lineWith(t, w, line)
		w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(n))
		ws.follow()
		ts.ed.SetCursorOffset(ts.ed.Buffer().LineStart(n))
		m.draw()
		say := ts.side.base.say()
		if say != ws.where.Text {
			t.Errorf("%s: the terminal says %q, the window %q", line, say, ws.where.Text)
		}
		lit, soft := litText(ws)
		if len(lit) == 0 {
			lit = soft
		}
		var marked []string
		for _, r := range paneText(s) {
			if strings.HasPrefix(r, "▸ ") {
				marked = append(marked, strings.TrimPrefix(r, "▸ "))
			}
		}
		for _, l := range lit {
			first := strings.Fields(l)
			if len(first) == 0 {
				continue
			}
			if len(marked) == 0 || !strings.HasPrefix(strings.Join(marked, " "), first[0]) {
				t.Errorf("%s: the window lights %q, the terminal marks %q", line, l, marked)
			}
		}
		if len(lit) == 0 && len(marked) > 0 {
			t.Errorf("%s: the terminal marks %q, the window nothing", line, marked)
		}
	}
	// Enter on a passage: the scene that adapts it
	tuiType(m, "<F6>")
	for i, r := range ts.side.base.rows {
		if strings.HasPrefix(r.text, "The next morning") {
			ts.side.base.at = i
		}
	}
	tuiType(m, "<Enter>")
	if line, _ := ts.ed.Buffer().Position(ts.ed.CursorOffset()); line != lineWith(t, w, "EXT. GARDEN - DAY") || !strings.Contains(ts.status, "adapts this") {
		t.Errorf("Enter on a passage: line %d, %q", line, ts.status)
	}
}

// The hint row: the keys that matter where the keyboard is, from the
// registry; shrunk to fit; off in Preferences. F1 lists them all.
func TestTUIKeyHints(t *testing.T) {
	m, s := newTestTUI(t, sideScript, "standard", 140, 24)
	row := func() string { return screenText(s)[22] }
	if r := row(); !strings.Contains(r, "F1 ") || !strings.Contains(r, "F10 ") || !strings.Contains(r, "Esc ") || !strings.Contains(r, "F8 ") {
		t.Errorf("writing: %q", r)
	}
	tuiType(m, "<F6>")
	if r := row(); !strings.Contains(r, "Enter ") || !strings.Contains(r, "Esc "+T("Script")) || !strings.Contains(r, "Alt+↑↓") {
		t.Errorf("the outline focused: %q", r)
	}
	tuiType(m, "<F6>")
	_ = m.t.runCommand(cmd("format.scriptFormat"), "")
	m.draw()
	if r := row(); !strings.Contains(r, "Esc "+T("Close")) {
		t.Errorf("a list: %q", r)
	}
	tuiType(m, "<Esc>")
	tuiType(m, "<Esc>")
	if r := row(); !strings.Contains(r, "Tab "+T("Complete")) {
		t.Errorf("the ex line: %q", r)
	}
	tuiType(m, "<Esc>")
	s.SetSize(30, 24)
	m.draw()
	if r := screenText(s)[22]; len([]rune(r)) > 30 || !strings.HasPrefix(r, "F1 ") {
		t.Errorf("narrow: %q", r)
	}
	if r := screenText(s)[22]; strings.HasSuffix(r, " ") {
		t.Errorf("a hint cut: %q", r)
	}
	m.t.settings.SetBoolean(tuiHintsPref, false)
	s.SetSize(140, 24)
	m.draw()
	if strings.Contains(screenText(s)[22], "F10 ") || strings.Contains(screenText(s)[21], "F10 ") {
		t.Error("off: the hint row still shown")
	}
	m.t.settings.SetBoolean(tuiHintsPref, true)
	tuiType(m, "<F1>")
	if m.t.list == nil || !onScreen(s, "F6  ") || !onScreen(s, "Ctrl+S  ") {
		t.Errorf("F1: no keys:\n%s", strings.Join(screenText(s), "\n"))
	}
}

// Open Alone is no dead end: the info row and hint row say it and the
// way out; Page Down at the part's end goes to the next part, Page Up at
// its top to the one before, in the window as in the terminal.
func TestOpenAlonePagesOnBothFrontEnds(t *testing.T) {
	const script = "INT. KITCHEN - NIGHT\n\nANNA\nHello.\n\nThe kettle boils.\n\nEXT. YARD - DAY\n\nDogs bark.\n\nINT. HALL - DAY\n\nRain.\n"
	w, path := scriptWindow(t, script)
	m, ts := tuiOn(t, w.settings, path)
	scr := m.s.(tcell.SimulationScreen)
	at := func(s string) int { return len([]rune(script[:strings.Index(script, s)])) }
	w.textEditor.SetCursorOffset(at("Hello"))
	ts.ed.SetCursorOffset(at("Hello"))
	runCmd(w, "view.openAlone")
	if err := ts.runCommand(cmd("view.openAlone"), ""); err != nil {
		t.Fatal(err)
	}
	m.draw()
	text := strings.Join(screenText(scr), "\n")
	if !strings.Contains(text, T("Open alone: %s", "Script › Scene 1")) || !strings.Contains(text, ":show-all "+T("Show All")) || !strings.Contains(text, "PgDn ") {
		t.Errorf("Open Alone not said with its way out:\n%s", text)
	}
	page := func(name fyne.KeyName) {
		t.Helper()
		w.textEditor.TypedKey(&fyne.KeyEvent{Name: name})
		tuiType(m, "<"+map[fyne.KeyName]string{fyne.KeyPageDown: "PgDn", fyne.KeyPageUp: "PgUp"}[name]+">")
		if got, want := shownLines(ts.ed), shownLines(w.textEditor); got != want {
			t.Fatalf("%s: the terminal shows %s, the window %s", name, got, want)
		}
		if got, want := ts.ed.CursorOffset(), w.textEditor.CursorOffset(); got != want {
			t.Fatalf("%s: the cursor at %d in the terminal, %d in the window", name, got, want)
		}
	}
	first := shownLines(ts.ed)
	page(fyne.KeyPageDown) // to the part's end first
	if shownLines(ts.ed) != first {
		t.Fatal("Page Down inside the part: another part")
	}
	page(fyne.KeyPageDown) // at its end: the next part
	if shownLines(ts.ed) == first || !strings.Contains(ts.zoomSaid(), "Scene 2") {
		t.Fatalf("Page Down at the end: still %s (%s)", shownLines(ts.ed), ts.zoomSaid())
	}
	page(fyne.KeyPageUp) // at its top: the one before
	if shownLines(ts.ed) != first {
		t.Errorf("Page Up at the top: %s, want %s", shownLines(ts.ed), first)
	}
	// nothing open alone: Page Down pages as ever
	runCmd(w, "view.showAll")
	_ = ts.runCommand(cmd("view.showAll"), "")
	ts.ed.SetCursorOffset(0)
	tuiType(m, "<PgDn><PgDn>")
	if ts.zoom.on {
		t.Error("Page Down opened a part alone")
	}
	_ = os.Remove(path)
}
