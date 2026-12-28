// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"slices"
	"strings"
	"testing"
)

// The terminal's ':' line completes a command's options as the
// window's does: a submenu command's items (editor-keys above all),
// the scenes a production command names, the breakdown categories.
func TestTUIExCompleteOptions(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n\nRain.\n\nEXT. FIELD - NIGHT\n\nWind.\n", "standard", 80, 24)
	ctx := m.t.exCtx()
	got := func(line string) []string { return names(exCommands().complete(ctx, line).choices) }
	for line, want := range map[string][]string{
		"editor-keys ":          {"standard", "vim", "helix"},
		"editor-keys v":         {"vim"},
		"document-type ":        {"markdown", "screenplay"},
		"revision-marks-since ": nil, // labels, checked below
		"omit ":                 {"1", "2"},
		"move 1 ":               {"after", "before"},
		"tag ":                  nil,
	} {
		g := got(line)
		if want == nil {
			if len(g) == 0 {
				t.Errorf("%q completes nothing", line)
			}
			continue
		}
		for _, w := range want {
			if !slices.Contains(g, w) {
				t.Errorf("%q: %v, want %q among them", line, g, w)
			}
		}
	}
	// every option completed is one the command takes: editor-keys'
	// run with each, in the terminal
	for _, keys := range []string{"standard", "vim", "helix"} {
		if err := m.t.cycleKeys(keys); err != nil || m.t.editorKeys() != keys {
			t.Errorf("cycleKeys(%q): %v, keys %q", keys, err, m.t.editorKeys())
		}
	}
}

// The Ex Commands page lists a command's options, so they can be read
// without Tab: the choice commands' options by name, and what a
// dynamic argument is (scenes, categories, files…).
func TestExHelpOptions(t *testing.T) {
	page := exHelpPage()
	for _, want := range []string{
		"editor-keys", "`standard`", "`vim`", "`helix`",
		"`markdown`", "`screenplay`",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the ex page has no %s", want)
		}
	}
	// every choice command's options are on the page
	for _, c := range exCommands().cmds {
		rc := commands().byID[c.id]
		if rc == nil || rc.choices == nil {
			continue
		}
		for _, o := range rc.choices(&docFile{}) {
			if o.label != "" && !strings.Contains(page, o.label) && !strings.Contains(page, T(o.label)) {
				t.Errorf(":%s: option %q not on the ex page", c.name, o.label)
			}
		}
	}
}

// Every ex command that takes an argument completes something after
// its name in the terminal (the audit behind the editor-keys fix:
// submenu items, scene refs and categories were missing there), or is
// exempt for a stated reason. A new command with an argument is
// decided on here, not forgotten.
func TestTUIExCompleteAudit(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n\nANNA\nRain.\n\nEXT. FIELD - NIGHT\n\nWind.\n", "standard", 80, 24)
	ctx := m.t.exCtx()
	exempt := map[string]string{
		"substitute":       "a /pattern/ is typed, not chosen",
		"global":           "a /pattern/ is typed, not chosen",
		"vglobal":          "a /pattern/ is typed, not chosen",
		"t":                "a line address is typed (:t. doubles the line)",
		"copy":             "a line address is typed",
		"recent":           "no recent files in a fresh home; the list is the files themselves",
		"take-alternative": "no import note at the cursor in this script",
		"where-beats-land": "no structure in this script, so no beats to land",
		"follow":           "nobody else is here in this session",
	}
	for _, c := range exCommands().cmds {
		if c.arg == argNone || exempt[c.name] != "" {
			continue
		}
		if rc := commands().byID[c.id]; rc != nil && !c.line() && !rc.inTUI() {
			continue // the window's: its submenu completes there
		}
		if got := exCommands().complete(ctx, c.name+" ").choices; len(got) == 0 {
			t.Errorf(":%s (%v) completes nothing in the terminal", c.name, c.arg)
		}
	}
}
