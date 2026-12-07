// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"errors"
	"strings"
	"testing"
)

// The terminal's asking (tui_ask.go), typed in a test terminal.

// A text: its default typed in, its check said and the line kept open,
// Enter taking it once it is right; Escape gives nothing.
func TestTUIAskText(t *testing.T) {
	m, s := newTestTUI(t, "INT. BARN - DAY\n", "standard", 80, 24)
	a := askerOf(m.t)
	got, calls := "", 0
	check := func(v string) error {
		if strings.TrimSpace(v) == "" {
			return errors.New("a name, please")
		}
		return nil
	}
	a.askText("Rename ANNA", "New name", "ANNA", check, func(v string) { got = v; calls++ })
	m.draw()
	if !onScreen(s, "New name: ANNA") {
		t.Fatalf("no prompt with its default:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<C-u><Enter>")
	if calls != 0 || m.t.line == nil || !onScreen(s, "a name, please") {
		t.Fatalf("an empty name taken (%d) or not said: %q", calls, m.t.status)
	}
	tuiType(m, "HANNA<Enter>")
	if calls != 1 || got != "HANNA" || m.t.line != nil {
		t.Errorf("got %q (%d calls)", got, calls)
	}
	a.askText("", "Name", "x", nil, func(string) { calls++ })
	tuiType(m, "<Esc>")
	if calls != 1 {
		t.Error("Escape gave an answer")
	}
}

// A choice: typing narrows it, Backspace widens, Escape clears and then
// closes without an answer; Enter takes the one chosen.
func TestTUIAskChoice(t *testing.T) {
	m, s := newTestTUI(t, "INT. BARN - DAY\n", "standard", 80, 30)
	names := []string{"English", "Esperanto", "Deutsch", "Nederlands", "Français", "Español", "Italiano", "Português"}
	got := -1
	askerOf(m.t).askChoice("Script Language", names, 0, func(i int) { got = i })
	m.draw()
	if !onScreen(s, "* English") || !onScreen(s, "Português") {
		t.Fatalf("not all listed:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "esp")
	if onScreen(s, "Deutsch") || !onScreen(s, "Esperanto") || !onScreen(s, "Español") || !onScreen(s, "Narrowed to: esp") {
		t.Fatalf("not narrowed:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "e<Backspace>a")
	if onScreen(s, "Esperanto") || !onScreen(s, "Español") {
		t.Fatalf("esa:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Esc>")
	if m.t.shownList() == nil || !onScreen(s, "Deutsch") {
		t.Fatal("Escape did not clear the filter first")
	}
	tuiType(m, "<Esc>")
	if m.t.shownList() != nil || got != -1 {
		t.Fatalf("Escape again: list %v, got %d", m.t.shownList() != nil, got)
	}
	askerOf(m.t).askChoice("Script Language", names, 0, func(i int) { got = i })
	tuiType(m, "ned<Enter>")
	if got != 3 {
		t.Errorf("chose %d, not Nederlands", got)
	}
}

// Yes, no or cancel: by Enter, by a letter, Escape cancelling (with no
// Cancel, Escape is No).
func TestTUIAskYesNo(t *testing.T) {
	m, s := newTestTUI(t, "INT. BARN - DAY\n", "standard", 80, 24)
	var got []answer
	ask := func(cancel bool) {
		askerOf(m.t).askYesNo("Unlock", "Remove the numbers too?", "Remove", "Keep", cancel, func(a answer) { got = append(got, a) })
		m.draw()
	}
	ask(true)
	if !onScreen(s, "Unlock: Remove the numbers too?") || !onScreen(s, "Cancel") {
		t.Fatalf("question:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "k")
	ask(true)
	tuiType(m, "<Enter>")
	ask(true)
	tuiType(m, "<Esc>")
	ask(false)
	tuiType(m, "<Esc>")
	ask(true)
	tuiType(m, "<Down><Down><Enter>")
	// two answers with one first letter: neither by it
	askerOf(m.t).askYesNo("", "Which?", "Keep", "Kill", true, func(a answer) { got = append(got, a) })
	tuiType(m, "k")
	if m.t.shownList() == nil {
		t.Error("k took one of two answers starting with it")
	}
	tuiType(m, "<Esc>")
	want := []answer{answerNo, answerYes, answerNo, answerCancel}
	if len(got) != len(want) {
		t.Fatalf("answers %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("answer %d: %v, want %v", i, got[i], want[i])
		}
	}
}

// A form: each field changed in its own way, Ctrl+S or OK taking it, a
// wrong field keeping it open with the cursor on it.
func TestTUIAskForm(t *testing.T) {
	m, s := newTestTUI(t, "INT. BARN - DAY\n", "standard", 80, 30)
	var got []askField
	f := askForm{title: "Rename ANNA", ok: "Rename", fields: []askField{
		{label: "New name", kind: askText, text: "ANNA", check: func(v string) error {
			if v == "" {
				return errors.New("no name")
			}
			return nil
		}},
		{note: "ANNA stands in 3 places."},
		{label: "Also in", kind: askCheck, note: "the notes (2 places)", hint: "Their lines too"},
		{label: "Type", kind: askChoice, choices: []string{"Fountain", "Accolade"}, chosen: 0},
	}}
	askerOf(m.t).askForm(f, func(fs []askField) { got = fs })
	m.draw()
	for _, want := range []string{"Rename ANNA", "New name: ANNA", "ANNA stands in 3 places.", "Also in: [ ] the notes (2 places)", "Their lines too", "Type: Fountain", "[ Rename ]", "[ Cancel ]"} {
		if !onScreen(s, want) {
			t.Fatalf("no %q:\n%s", want, strings.Join(screenText(s), "\n"))
		}
	}
	// the name emptied: OK keeps it open, on the name
	tuiType(m, "<Enter><C-u><Enter>")
	if m.t.shownList() == nil || !onScreen(s, "New name: ") {
		t.Fatal("the form did not come back after the text")
	}
	tuiType(m, "<C-s>")
	if got != nil || m.t.shownList() == nil || m.t.shownList().at != 0 || !strings.Contains(m.t.status, "no name") {
		t.Fatalf("taken with no name: %v, at %d, %q", got, m.t.shownList().at, m.t.status)
	}
	tuiType(m, "<Enter>HANNA<Enter>")
	tuiType(m, "<Down><Down> ")
	if !onScreen(s, "Also in: [x] the notes") {
		t.Fatalf("Space did not check:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Down><Down><Enter>acc<Enter>")
	if !onScreen(s, "Type: Accolade") {
		t.Fatalf("the choice:\n%s", strings.Join(screenText(s), "\n"))
	}
	// Escape in a field's own asking goes back to the form
	tuiType(m, "<Enter><Esc>")
	if m.t.shownList() == nil || !onScreen(s, "Type: Accolade") {
		t.Fatal("Escape in the choice left the form")
	}
	tuiType(m, "<Down><Enter>")
	if got == nil || got[0].text != "HANNA" || !got[2].on || got[3].chosen != 1 || m.t.shownList() != nil {
		t.Fatalf("got %+v", got)
	}
	// Cancel gives nothing
	got = nil
	askerOf(m.t).askForm(f, func(fs []askField) { got = fs })
	tuiType(m, "<Esc>")
	if got != nil || m.t.shownList() != nil {
		t.Error("Escape took the form")
	}
}
