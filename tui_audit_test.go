// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"fmt"
	"strings"
	"testing"
)

// The TUI audit (Joop, 2026-12-28): fold did not show properly folded,
// typewriter view did nothing, and TUI commands generally. Arrow keys
// after unfold work in these scripted tests in every key mode; that
// symptom may have been Joop's keyboard, as he said himself.

const auditScript = "# Act One\n\nINT. KITCHEN - NIGHT\n\nANNA\nHello.\n\nThe kettle boils.\n\nBEN\nHi.\n\nEXT. YARD - DAY\n\nDogs bark.\n\n# Act Two\n\nINT. HALL - DAY\n\nRain.\n"

// Fold All (Sections Only) and zM fold the cursor's section too: the
// cursor goes to its heading, out of the fold, instead of the layout
// opening the section again for holding the cursor inside it.
func TestTUIFoldAllFoldsCursorSection(t *testing.T) {
	for _, keys := range []string{"standard", "vim", "helix"} {
		m, s := newTestTUI(t, auditScript, keys, 80, 24)
		ts := m.t
		ts.ed.SetCursorOffset(strings.Index(auditScript, "Hello"))
		if err := ts.runCommand(cmd("view.foldSections"), ""); err != nil {
			t.Fatal(err)
		}
		m.draw()
		if got := shownLines(ts.ed); got != "0… 15 16… 21" {
			t.Errorf("[%s] foldSections shows %s, want both sections folded", keys, got)
		}
		if !onScreen(s, "# Act One …") {
			t.Errorf("[%s] no folded Act One on screen:\n%s", keys, strings.Join(screenText(s), "\n"))
		}
		if line, _ := ts.ed.Buffer().Position(ts.ed.CursorOffset()); line != 0 {
			t.Errorf("[%s] cursor on line %d, want the section heading", keys, line)
		}
		// unfold, and the arrow keys move (every key mode)
		if err := ts.runCommand(cmd("view.unfoldAll"), ""); err != nil {
			t.Fatal(err)
		}
		m.draw()
		before := ts.ed.CursorOffset()
		tuiType(m, "<Down>")
		if ts.ed.CursorOffset() == before {
			t.Errorf("[%s] Down after unfold did not move the cursor", keys)
		}
		tuiType(m, "<Up>")
		if ts.ed.CursorOffset() != before {
			t.Errorf("[%s] Up after unfold: cursor %d, want back at %d", keys, ts.ed.CursorOffset(), before)
		}
	}
	// vim's zM likewise
	m, _ := newTestTUI(t, auditScript, "vim", 80, 24)
	m.t.ed.SetCursorOffset(strings.Index(auditScript, "Hello"))
	tuiType(m, "zM")
	if got := shownLines(m.t.ed); strings.Contains(got, " 4") || strings.Contains(got, " 5") {
		t.Errorf("zM shows the cursor's scene open: %s", got)
	}
	tuiType(m, "zR")
	before := m.t.ed.CursorOffset()
	tuiType(m, "<Down>")
	if m.t.ed.CursorOffset() == before {
		t.Error("Down after zR did not move")
	}
}

// Typewriter scrolling centres the first and last lines too, with room
// above and below, as the window does; it is not only the middle of a
// script where it does something.
func TestTUITypewriterCentresEdges(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "INT. ROOM %d - DAY\n\nAction %d.\n\nANNA\nLine %d.\n\n", i, i, i)
	}
	script := b.String()
	m, s := newTestTUI(t, script, "standard", 80, 24)
	ts := m.t
	if err := ts.runExCommand("typewriter-scrolling", ""); err != nil {
		t.Fatal(err)
	}
	body := m.bodyRows()
	for _, off := range []int{0, len([]rune(script)) - 2} {
		ts.ed.SetCursorOffset(off)
		m.draw()
		_, cy := m.drawText()
		if cy != 1+body/2 {
			t.Errorf("cursor at %d drawn on row %d, want the middle row %d", off, cy, 1+body/2)
		}
	}
	ts.ed.SetCursorOffset(0)
	m.draw()
	rows := screenText(s)
	if !strings.Contains(rows[1+body/2], "INT. ROOM 0") {
		t.Errorf("first line not in the middle:\n%s", strings.Join(rows, "\n"))
	}
}

// Vim and helix keys fold and jump as the window's evil-org keys do:
// Tab and Shift+Tab cycle folds, gh/gl go to the section around and
// the first heading inside, and :go-parent-section / :go-first-inside
// run in the terminal.
func TestTUIOrgKeys(t *testing.T) {
	for _, keys := range []string{"vim", "helix"} {
		m, _ := newTestTUI(t, auditScript, keys, 80, 24)
		ts := m.t
		ts.ed.SetCursorOffset(0)
		tuiType(m, "<Tab>")
		if got := shownLines(ts.ed); !strings.HasPrefix(got, "0…") {
			t.Errorf("[%s] Tab at a heading did not fold: %s", keys, got)
		}
		tuiType(m, "<Backtab><Backtab><Backtab><Backtab>") // all, overview, headings, all
		if got := shownLines(ts.ed); strings.Contains(got, "…") {
			t.Errorf("[%s] Shift+Tab cycle did not come back to everything: %s", keys, got)
		}
		ts.ed.SetCursorOffset(strings.Index(auditScript, "Hello"))
		tuiType(m, "gh")
		if line, _ := ts.ed.Buffer().Position(ts.ed.CursorOffset()); line != 0 {
			t.Errorf("[%s] gh went to line %d, want Act One (0)", keys, line)
		}
		tuiType(m, "gl")
		if line, _ := ts.ed.Buffer().Position(ts.ed.CursorOffset()); line != 2 {
			t.Errorf("[%s] gl went to line %d, want the first scene (2)", keys, line)
		}
		if err := ts.runExCommand("go-parent-section", ""); err != nil {
			t.Errorf("[%s] :go-parent-section: %v", keys, err)
		}
		if err := ts.runExCommand("go-first-inside", ""); err != nil {
			t.Errorf("[%s] :go-first-inside: %v", keys, err)
		}
	}
}

// :omit and :restore honour their range in the terminal, as in the
// window; they acted on the cursor's scene whatever was typed.
func TestTUIOmitRestoreRange(t *testing.T) {
	script := "INT. A - DAY #1#\n\nOne.\n\nINT. B - DAY #2#\n\nTwo.\n\nINT. C - DAY #3#\n\nThree.\n"
	m, _ := newTestTUI(t, script, "standard", 80, 24)
	ts := m.t
	ts.ed.SetCursorOffset(0) // in scene 1, omit 2..3
	if err := ts.runExCommand("omit", "2..3"); err != nil {
		t.Fatal(err)
	}
	text := ts.ed.Text()
	if strings.Count(text, "OMITTED") != 2 || !strings.Contains(text, "INT. A - DAY") {
		t.Errorf(":omit 2..3 gave:\n%s", text)
	}
	if err := ts.runExCommand("restore", "2..3"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ts.ed.Text(), "OMITTED") {
		t.Errorf(":restore 2..3 gave:\n%s", ts.ed.Text())
	}
}

// A Ctrl+Alt chord never does the plain Ctrl key's command: Ctrl+Alt+S
// is not Save, Ctrl+1 is an element, and a window-only chord says
// where it is.
func TestTUIChords(t *testing.T) {
	m, _ := newTestTUI(t, auditScript, "standard", 80, 24)
	ts := m.t
	ts.ed.SetCursorOffset(strings.Index(auditScript, "Hello"))
	// Ctrl+Alt+S: Show in the Source, which needs a source; above all
	// not Save (no file is written, no save question opens)
	m.key(tuiKey{r: 's', ctrl: true, alt: true})
	m.draw()
	if ts.line != nil || ts.list != nil {
		t.Errorf("Ctrl+Alt+S opened %v/%v, as Save would", ts.line, ts.list)
	}
	// Ctrl+Alt+Q: no command has it; not quit, not anything plain
	m.key(tuiKey{r: 'q', ctrl: true, alt: true})
	if ts.quit {
		t.Error("Ctrl+Alt+Q quit")
	}
	// Ctrl+2: the Action element, as in the window
	ts.ed.SetCursorOffset(strings.Index(auditScript, "Hello"))
	m.key(tuiKey{r: '2', ctrl: true})
	m.draw()
	// Ctrl+Shift+. (where the terminal reports the shift): Fold Here
	ts.ed.SetCursorOffset(strings.Index(auditScript, "Hello"))
	m.key(tuiKey{r: '.', ctrl: true, shift: true})
	m.draw()
	if got := shownLines(ts.ed); !strings.Contains(got, "2…") {
		t.Errorf("Ctrl+Shift+. did not fold here: %s", got)
	}
	// F11: Fullscreen is the window's, and says so
	m.key(tuiKey{name: "F11"})
	if !strings.Contains(ts.status, "window") {
		t.Errorf("F11 status %q, want the way out said", ts.status)
	}
}
