// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/lexington/rules"
)

// Up and down follow the text, not the screen (Joop: "up/down should
// follow the Fountain structure, not the screen layout"): in a format
// that arranges its rows (an AV script's sound beside its shot, NAME:
// speech, the continuité's parenthetical on the name's line, a radio
// script's NAME:) Down walks every line in the text's order, a wrapped
// line's rows one by one, and Up walks back; the cursor is always drawn
// in its own line's stretch.

const avScript = "INT. FIELD - DAY\n\nWIDE: a field in the sun, the wheat high and gold as far as the eye can see.\nCLOSE: a hand in the wheat.\n\nVO\n(softly)\nIt was summer, long ago and far away, and nobody knew what was coming.\n\nMUSIC\nStrings.\n\nAnna stops.\n\nANNA\n(to herself)\nNot yet.\n\nCUT TO:\n"

// arranged is a headless editor (the terminal's) in a format.
func arranged(text string, set rules.Set) *editor.ScriptEditor {
	e := editor.NewHeadless(text, 90)
	e.Format, e.PageColumns = editorFormat(set)
	e.Arrange = editorArrange(set)
	e.Refresh()
	return e
}

func verticalFormats() []struct {
	name, text string
	set        rules.Set
} {
	colon := sameLineFormat(scriptFormat(rules.ScreenplayPreset), "dialog")
	return []struct {
		name, text string
		set        rules.Set
	}{
		{"av", avScript, scriptFormat("av").Elements},
		{"continuite", avScript, scriptFormat("continuite").Elements},
		{"radio", avScript, scriptFormat("radio").Elements},
		{"name: speech", "INT. KITCHEN - DAY\n\nPIERRE\nNon, pas encore, et pas demain non plus, ni jamais sans doute.\n\nANNA\nPourquoi pas?\n", colon.Elements},
		{"screenplay", avScript, scriptFormat(rules.ScreenplayPreset).Elements},
	}
}

// drawnInOwnLine: the cursor is drawn in a stretch of its own line that
// holds it.
func drawnInOwnLine(t *testing.T, name string, e *editor.ScriptEditor) {
	t.Helper()
	cur := e.CursorOffset()
	l := e.View().Layout
	_, sg := l.SegOf(cur)
	line := strings.Count(string([]rune(e.Text())[:cur]), "\n")
	if cur < sg.Start || cur > sg.End || sg.Line != line {
		t.Errorf("%s: cursor %d (line %d) drawn in the stretch [%d,%d) of line %d", name, cur, line, sg.Start, sg.End, sg.Line)
	}
}

func TestVerticalFollowsTheText(t *testing.T) {
	for _, tc := range verticalFormats() {
		e := arranged(tc.text, tc.set)
		stretches := len(e.View().Layout.Stretches())
		lines := strings.Count(tc.text, "\n") + 1
		e.SetCursorOffset(0)
		seen := map[int]bool{0: true}
		prev, prevLine, steps := 0, 0, 0
		for i := 0; i < 1000; i++ {
			e.Key("Down", false)
			cur := e.CursorOffset()
			drawnInOwnLine(t, tc.name+" down", e)
			if cur == prev {
				break
			}
			if cur < prev {
				t.Fatalf("%s: Down went back from %d to %d", tc.name, prev, cur)
			}
			line := strings.Count(string([]rune(tc.text)[:cur]), "\n")
			if line > prevLine+1 {
				t.Errorf("%s: Down skipped from line %d to %d", tc.name, prevLine, line)
			}
			seen[line] = true
			prev, prevLine = cur, line
			steps++
		}
		if prev != len([]rune(tc.text)) {
			t.Errorf("%s: Down stopped at %d, not the end", tc.name, prev)
		}
		if len(seen) != lines {
			t.Errorf("%s: Down visited %d of %d lines", tc.name, len(seen), lines)
		}
		if steps != stretches-1 {
			t.Errorf("%s: Down took %d steps through %d stretches", tc.name, steps, stretches)
		}
		// and Up all the way back
		seen = map[int]bool{prevLine: true}
		for i := 0; i < 1000; i++ {
			e.Key("Up", false)
			cur := e.CursorOffset()
			drawnInOwnLine(t, tc.name+" up", e)
			if cur == prev {
				break
			}
			if cur > prev {
				t.Fatalf("%s: Up went on from %d to %d", tc.name, prev, cur)
			}
			line := strings.Count(string([]rune(tc.text)[:cur]), "\n")
			if line < prevLine-1 {
				t.Errorf("%s: Up skipped from line %d to %d", tc.name, prevLine, line)
			}
			seen[line] = true
			prev, prevLine = cur, line
		}
		if prev != 0 || len(seen) != lines {
			t.Errorf("%s: Up ended at %d, visited %d of %d lines", tc.name, prev, len(seen), lines)
		}
	}
}

// In an AV script, Down from the shot goes to the shot's next line, not
// to the sound drawn below it; the sound's lines come after the shot's.
func TestVerticalAVColumns(t *testing.T) {
	e := arranged(avScript, scriptFormat("av").Elements)
	r := []rune(avScript)
	at := func(s string) int { return len([]rune(avScript[:strings.Index(avScript, s)])) }
	lineOf := func(off int) int { return strings.Count(string(r[:off]), "\n") }
	// the shot and the sound side by side, as the page has them
	l := e.View().Layout
	shotRow, _ := l.RowCol(at("WIDE"))
	soundRow, _ := l.RowCol(at("VO"))
	if shotRow != soundRow {
		t.Fatalf("shot on row %d, sound on row %d: not side by side", shotRow, soundRow)
	}
	e.SetCursorOffset(at("CLOSE") + 3)
	e.Key("Down", false)
	if got := lineOf(e.CursorOffset()); got != lineOf(at("CLOSE"))+1 {
		t.Errorf("Down from CLOSE went to line %d", got)
	}
	e.Key("Down", false)
	if got := lineOf(e.CursorOffset()); got != lineOf(at("VO")) {
		t.Errorf("Down past the shot went to line %d, not the sound's", got)
	}
	// Up from the sound's cue goes back into the shot
	e.Key("Up", false)
	e.Key("Up", false)
	if got := lineOf(e.CursorOffset()); got != lineOf(at("CLOSE")) {
		t.Errorf("Up from the sound went to line %d, not the shot's", got)
	}
	// selection over the columns: from the shot into the sound, in the text's order
	e.SetCursorOffset(at("CLOSE"))
	for range 4 {
		e.Key("Down", true)
	}
	s, end := e.Buffer().Selection()
	if s != at("CLOSE") || !strings.Contains(string(r[s:end]), "VO\n(softly)") {
		t.Errorf("Shift+Down over the columns selected %q", string(r[s:end]))
	}
	// Page Down and Page Up step through the text's lines, back to where they started
	e.SetPageRows(4)
	e.SetCursorOffset(at("WIDE"))
	e.Key(fyne.KeyPageDown, false)
	pd := e.CursorOffset()
	if pd <= at("WIDE") || lineOf(pd) > lineOf(at("(softly)")) {
		t.Errorf("Page Down went to line %d", lineOf(pd))
	}
	e.Key(fyne.KeyPageUp, false)
	if got := lineOf(e.CursorOffset()); got != lineOf(at("WIDE")) {
		t.Errorf("Page Up went to line %d", got)
	}
}

// vim's j and k (and counts), helix's j and k, go the same way.
func TestVerticalVimHelixAV(t *testing.T) {
	set := scriptFormat("av").Elements
	at := func(s string) int { return len([]rune(avScript[:strings.Index(avScript, s)])) }
	lineOf := func(off int) int { return strings.Count(string([]rune(avScript)[:off]), "\n") }
	for _, helix := range []bool{false, true} {
		e, v := vimOn(avScript)
		if helix {
			v.helix = func() bool { return true }
			v.setMode(vimNormal)
		}
		e.SetColumns(90)
		e.Format, e.PageColumns = editorFormat(set)
		e.Arrange = editorArrange(set)
		e.Refresh()
		e.Navigate(func(b *buffer.Buffer) { b.SetCursor(at("CLOSE"), false) })
		vimKeys(e, "j")
		if got := lineOf(e.CursorOffset()); got != lineOf(at("CLOSE"))+1 {
			t.Errorf("helix %v: j from CLOSE went to line %d", helix, got)
		}
		vimKeys(e, "k")
		if got := lineOf(e.CursorOffset()); got != lineOf(at("CLOSE")) {
			t.Errorf("helix %v: k went to line %d", helix, got)
		}
		if !helix {
			vimKeys(e, "3j")
			if got := lineOf(e.CursorOffset()); got != lineOf(at("(softly)")) {
				t.Errorf("3j from CLOSE went to line %d", got)
			}
			vimKeys(e, "2k")
			if got := lineOf(e.CursorOffset()); got != lineOf(at("CLOSE"))+1 {
				t.Errorf("2k went to line %d", got)
			}
			// visual j selects from the shot into the sound beside it
			e.Navigate(func(b *buffer.Buffer) { b.SetCursor(at("CLOSE"), false) })
			vimKeys(e, "vjj")
			if got := e.SelectedText(); !strings.HasPrefix(got, "CLOSE") || !strings.HasSuffix(got, "\n\nV") {
				t.Errorf("vjj selected %q", got)
			}
			vimKeys(e, "<esc>")
		}
	}
}

// Lines folded away or hidden stay out of the way when they sit on a
// shown line's row (the sound beside a shot, a speech on its cue's row):
// Down and Up pass them by, open no fold, and still reach the rest.
func TestVerticalPassesFoldedArranged(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		set        rules.Set
		from, to   int // the lines folded away
	}{
		{"av", avScript, scriptFormat("av").Elements, 3, 9},
		{"name: speech", "INT. KITCHEN - DAY\n\nPIERRE\nNon, pas encore.\n\nANNA\nPourquoi pas?\n",
			sameLineFormat(scriptFormat(rules.ScreenplayPreset), "dialog").Elements, 3, 5},
	} {
		for _, hide := range []bool{false, true} {
			e := arranged(tc.text, tc.set)
			opened := false
			if hide {
				e.Hidden = func() [][2]int { return [][2]int{{tc.from, tc.to}} }
			} else {
				e.Folds = func() []editor.Fold { return []editor.Fold{{From: tc.from, To: tc.to}} }
				e.OnUnfold = func(int) { opened = true }
			}
			e.Refresh()
			r := []rune(tc.text)
			lines := strings.Count(tc.text, "\n") + 1
			lineOf := func(off int) int { return strings.Count(string(r[:off]), "\n") }
			seen := map[int]bool{}
			for _, key := range []fyne.KeyName{fyne.KeyDown, fyne.KeyUp} {
				prev := e.CursorOffset()
				for i := 0; i < 200; i++ {
					seen[lineOf(prev)] = true
					e.Key(key, false)
					cur := e.CursorOffset()
					if l := lineOf(cur); l >= tc.from && l < tc.to {
						t.Errorf("%s hidden %v: %s went into line %d, folded away", tc.name, hide, key, l)
					}
					if cur == prev {
						break
					}
					prev = cur
				}
				if want := map[fyne.KeyName]int{fyne.KeyDown: len(r), fyne.KeyUp: 0}[key]; prev != want {
					t.Errorf("%s hidden %v: %s stopped at %d", tc.name, hide, key, prev)
				}
			}
			if opened {
				t.Errorf("%s: a fold opened", tc.name)
			}
			if len(seen) != lines-(tc.to-tc.from) {
				t.Errorf("%s hidden %v: visited %d lines of %d shown", tc.name, hide, len(seen), lines-(tc.to-tc.from))
			}
		}
	}
}

// Page Down hands over to OnPageEdge (Open Alone's next part) on the
// last line in the text's order, not on the last screen row: in an AV
// script the shot's rows may go on below the sound beside it, the sound
// being the part's last line. Page Up likewise on the first line.
func TestVerticalPageEdgeInTextOrder(t *testing.T) {
	const part = "INT. FIELD - DAY\n\nWIDE: a field in the sun, the wheat high and gold as far as the eye can see, and further still, past the river.\n\nVO\nYes.\n"
	text := part + "\nINT. HOUSE - NIGHT\n\nDark.\n"
	shown := strings.Count(part, "\n") // the lines of the part open alone
	for _, hide := range []bool{false, true} {
		src, last := strings.TrimSuffix(part, "\n"), len([]rune(part))-1 // last: the end of "Yes."
		if hide {
			src = text
		}
		e := arranged(src, scriptFormat("av").Elements)
		if hide {
			e.Hidden = func() [][2]int { return [][2]int{{shown, strings.Count(text, "\n") + 1}} }
			e.Refresh()
		}
		var edges []int
		e.OnPageEdge = func(dir int) bool { edges = append(edges, dir); return true }
		l := e.View().Layout
		lastRow := len(l.Rows) - 1
		if r, _ := l.RowCol(last); r == lastRow {
			t.Fatalf("hidden %v: the sound is on the last row: no case", hide)
		}
		// on the shot's last row, Page Down pages on through the text
		e.SetCursorOffset(l.Rows[lastRow].Start)
		e.Key(fyne.KeyPageDown, false)
		if len(edges) != 0 || e.CursorOffset() <= l.Rows[lastRow].Start {
			t.Errorf("hidden %v: Page Down on the shot's last row: edges %v, cursor %d", hide, edges, e.CursorOffset())
		}
		// on the last line, it goes to the next part
		e.SetCursorOffset(last)
		e.Key(fyne.KeyPageDown, false)
		if len(edges) != 1 || edges[0] != 1 {
			t.Errorf("hidden %v: Page Down on the last line: edges %v", hide, edges)
		}
		e.SetCursorOffset(0)
		e.Key(fyne.KeyPageUp, false)
		if len(edges) != 2 || edges[1] != -1 {
			t.Errorf("hidden %v: Page Up on the first line: edges %v", hide, edges)
		}
		// selecting never hands over
		e.SetCursorOffset(last)
		e.Key(fyne.KeyPageDown, true)
		if len(edges) != 2 {
			t.Errorf("hidden %v: Shift+Page Down handed over: %v", hide, edges)
		}
	}
}
