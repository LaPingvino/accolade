// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/layout"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
)

// The editor shows what the page shows (Joop): a format's prefix and
// postfix (BOB:), a line on the row of the one before it (the
// continuité's parenthetical on the name's line, NAME: text), an AV
// script's shot and its sound side by side; the text itself is the same.
// Each speech's rows are Lexington's layout's (layout.Lay), at the same
// columns.
func TestEditorShowsThePage(t *testing.T) {
	const script = "INT. KITCHEN - DAY\n\nPIERRE\n(baissant les yeux)\nNon, pas encore.\n\nANNA\nPourquoi pas?\n"
	colon := sameLineFormat(scriptFormat(rules.ScreenplayPreset), "dialog")
	for _, tc := range []struct {
		name, text string
		set        rules.Set
		want       []string // rows shown (trimmed)
	}{
		{"continuite", script, scriptFormat("continuite").Elements, []string{"PIERRE (baissant les yeux)"}},
		{"radio", script, scriptFormat("radio").Elements, []string{"PIERRE:", "ANNA:"}},
		{"transcript", script, scriptFormat("transcript").Elements, []string{"PIERRE:"}},
		{"name: speech", "INT. KITCHEN - DAY\n\nPIERRE\nNon, pas encore.\n", colon.Elements, []string{"PIERRE: Non, pas encore."}},
		{"default", script, rules.Default, []string{"PIERRE", "(baissant les yeux)"}},
	} {
		w := newTestWindow(t, tc.text)
		w.textEditor.Format, w.textEditor.PageColumns = editorFormat(tc.set)
		w.textEditor.Arrange = editorArrange(tc.set)
		w.textEditor.Refresh()
		rows := shownRows(w)
		for _, want := range tc.want {
			if !containsRow(rows, want) {
				t.Errorf("%s: no row %q in\n%s", tc.name, want, strings.Join(rows, "\n"))
			}
		}
		if w.textEditor.Text() != tc.text {
			t.Errorf("%s: the text changed", tc.name)
		}
		// the speeches' rows where Lexington's layout puts them
		g := w.textEditor.GutterWidth()
		for _, l := range layout.Lay(fountain.Parse(englishScenes, strings.NewReader(tc.text)), tc.set) {
			switch l.Type {
			case lex.TypeSpeaker, lex.TypeParen, lex.TypeDialog:
			default:
				continue
			}
			text := strings.TrimSpace(l.Text())
			col := l.Indent
			switch l.Align {
			case 'C':
				col += (l.Width - len([]rune(text))) / 2
			case 'R':
				col += l.Width - len([]rune(text))
			}
			found := false
			for _, r := range rows {
				rs := []rune(r)
				if len(rs) > g && strings.TrimSpace(string(rs[g:])) == text {
					found = true
					if at := len(rs[g:]) - len(strings.TrimLeft(string(rs[g:]), " ")); at != col {
						t.Errorf("%s: %q at column %d, Lexington's at %d", tc.name, text, at, col)
					}
				}
			}
			if !found {
				t.Errorf("%s: Lexington's row %q not shown in\n%s", tc.name, text, strings.Join(rows, "\n"))
			}
		}
	}
}

// containsRow: a row is want (trimmed).
func containsRow(rows []string, want string) bool {
	for _, r := range rows {
		if strings.TrimSpace(r) == want {
			return true
		}
	}
	return false
}

// An AV script's shot and its sound side by side, on the same rows; the
// cursor goes through the text as it is.
func TestEditorShowsAVColumns(t *testing.T) {
	const script = "INT. FIELD - DAY\n\nWIDE: a field in the sun.\n\nVO\nIt was summer.\n\nMUSIC\nStrings.\n\nNext.\n"
	w := newTestWindow(t, script)
	set := scriptFormat("av").Elements
	w.textEditor.Format, w.textEditor.PageColumns = editorFormat(set)
	w.textEditor.Arrange = editorArrange(set)
	w.textEditor.Refresh()
	rows := shownRows(w)
	both := false
	for _, r := range rows {
		if strings.Contains(r, "WIDE: a field") && strings.Contains(r, "VO:") {
			both = true
		}
	}
	if !both {
		t.Errorf("shot and sound not side by side:\n%s", strings.Join(rows, "\n"))
	}
	// End on the shot's row stays in the shot; the text is as typed
	w.textEditor.SetCursorOffset(strings.Index(script, "WIDE"))
	w.textEditor.Key("End", false)
	if got := w.textEditor.CursorOffset(); got != strings.Index(script, " in the sun.")+len(" in the sun.") {
		t.Errorf("End went to %d", got)
	}
	w.textEditor.TypedRune('!')
	if !strings.Contains(w.textEditor.Text(), "in the sun.!\n\nVO\n") {
		t.Errorf("typed into\n%s", w.textEditor.Text())
	}
}

// TestArrangedEditorScreenshots renders the editor in the formats that
// arrange their lines (SHOT_DIR as TestScreenshots).
func TestArrangedEditorScreenshots(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render screenshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	const script = "INT. FIELD - DAY\n\nWIDE: a field in the sun, the wheat high.\nCLOSE: a hand in the wheat.\n\nVO\n(softly)\nIt was summer, long ago and far away.\n\nMUSIC\nStrings.\n\nAnna stops.\n\nANNA\n(to herself)\nNot yet.\n\nCUT TO:\n"
	for _, key := range []string{"continuite", "radio", "av", rules.ScreenplayPreset} {
		w := newTestWindow(t, script)
		w.fyneWindow.Resize(fyne.NewSize(1000, 650))
		w.setScriptFormat(key)
		w.applyScriptFormat()
		w.fyneWindow.Content().Refresh()
		f, err := os.Create(filepath.Join(dir, "arranged-"+key+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, w.fyneWindow.Canvas().Capture()); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}
