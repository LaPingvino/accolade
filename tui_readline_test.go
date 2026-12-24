// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !js

package main

import "testing"

// The bottom line has readline's keys.
func TestTUILineReadline(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n", "vim", 80, 24)
	ts := m.t
	got := func() string { return string(ts.line.text) }
	tuiType(m, ":one two three")
	tuiType(m, "<C-w>")
	if got() != "one two " {
		t.Fatalf("Ctrl+W: %q", got())
	}
	tuiType(m, "<C-y><C-a>X<C-e>Y")
	if got() != "Xone two threeY" {
		t.Fatalf("Ctrl+Y, Ctrl+A, Ctrl+E: %q", got())
	}
	tuiType(m, "<C-a><A-f><C-k>")
	if got() != "Xone" {
		t.Fatalf("Alt+F, Ctrl+K: %q", got())
	}
	tuiType(m, "<C-b><C-b><C-d>")
	if got() != "Xoe" {
		t.Fatalf("Ctrl+B, Ctrl+D: %q", got())
	}
	tuiType(m, "<C-e><C-u>")
	if got() != "" || ts.line == nil {
		t.Fatalf("Ctrl+U: %q", got())
	}
	tuiType(m, "<C-d>")
	if ts.line != nil {
		t.Error("Ctrl+D on an empty line left it open")
	}
}
