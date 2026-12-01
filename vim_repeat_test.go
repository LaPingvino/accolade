// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
)

// . repeats the last change: with the screenplay's objects (cic and a
// name renames the next cue too, the extension kept; dad deletes the next
// speech), with a count, and as one undo step; motions, yanks and undo
// are no change.
func TestVimRepeat(t *testing.T) {
	const two = "INT. A - DAY\n\nBOB (V.O.)\nHi.\n\nALICE (O.S.)\nHello.\n\nCARL\nYo.\n\nRain.\n"
	for _, c := range []struct {
		from, keys, want string
	}{
		{"Hi.", "cicDAN<esc>]d.", strings.NewReplacer("BOB (V.O.)", "DAN (V.O.)", "ALICE (O.S.)", "DAN (O.S.)").Replace(two)},
		{"Hi.", "dad.", "INT. A - DAY\n\nCARL\nYo.\n\nRain.\n"},
		{"Hi.", "dad.u", "INT. A - DAY\n\nALICE (O.S.)\nHello.\n\nCARL\nYo.\n\nRain.\n"}, // one undo step
		{"Rain", "x.", "INT. A - DAY\n\nBOB (V.O.)\nHi.\n\nALICE (O.S.)\nHello.\n\nCARL\nYo.\n\nin.\n"},
		{"Rain", "x3.", strings.Replace(two, "Rain.", ".", 1)},
		{"Rain", "x0yy.", strings.Replace(two, "Rain.", "in.", 1)}, // a yank and a motion: no change
		{"Rain", "iWet <esc>w.", strings.Replace(two, "Rain.", "Wet Wet Rain.", 1)},
		{"Rain", "AOK<esc>kk.", strings.Replace(two, "Yo.\n\nRain.", "Yo.OK\n\nRain.OK", 1)},
		{"BOB", "dd.", strings.Replace(two, "BOB (V.O.)\nHi.\n", "", 1)},
		{"BOB", "rX.", strings.Replace(two, "BOB", "XOB", 1)},
		{"BOB", "xu.", strings.Replace(two, "BOB", "OB", 1)},            // after undo, . still repeats the change
		{"Rain", "ru.", strings.Replace(two, "Rain.", "uain.", 1)},      // a change ending in u
		{"Rain", "ct.X<esc>j.", strings.Replace(two, "Rain.", "X.", 1)}, // a change ending in .
	} {
		e, _ := vimOn(two)
		cursorTo(t, e, two, c.from)
		vimKeys(e, c.keys)
		if got := e.Text(); got != c.want {
			t.Errorf("%s at %q:\n got %q\nwant %q", c.keys, c.from, got, c.want)
		}
	}
	// nothing changed yet: . says so and does nothing
	e, v := vimOn(two)
	said := ""
	v.status = func(s string) { said = s }
	vimKeys(e, "j.")
	if e.Text() != two || !strings.Contains(said, "Nothing to repeat") {
		t.Errorf(". before a change: %q, said %q", e.Text(), said)
	}
	// a visual change is not repeated
	e, _ = vimOn(two)
	cursorTo(t, e, two, "Rain")
	vimKeys(e, "vld.")
	if got := e.Text(); got != strings.Replace(two, "Rain", "in", 1) {
		t.Errorf("visual then .: %q", got)
	}
	// in the window, its completion and hooks about
	w := newTestWindow(t, two)
	w.settings.SetString("editor-keys", "vim")
	t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
	w.vim.reset(true)
	cursorTo(t, w.textEditor, two, "Hi.")
	vimKeys(w.textEditor, "cicDAN<esc>]d.]d.")
	if got := w.textEditor.Text(); !strings.Contains(got, "DAN (V.O.)\nHi.") || !strings.Contains(got, "DAN (O.S.)\nHello.") || !strings.Contains(got, "DAN\nYo.") {
		t.Errorf("cic and . in the window: %q", got)
	}
	vimKeys(w.textEditor, "u")
	if got := w.textEditor.Text(); !strings.Contains(got, "CARL\nYo.") || !strings.Contains(got, "DAN (O.S.)") {
		t.Errorf("u after .: %q", got)
	}
}

// f t F T and a character on the line, with a count, ; and , after; as
// d c y's motions, in visual mode, and . after dfa; helix's select.
func TestVimFind(t *testing.T) {
	const text = "a,b,c,d\nx,y\n"
	for _, c := range []struct {
		keys   string
		want   string
		cursor int
	}{
		{"f,", text, 1},
		{"2f,", text, 3},
		{"t,", text, 0},
		{"f,;", text, 3},
		{"f,;,", text, 1},
		{"t,;", text, 2}, // ; after t steps over the comma beside it
		{"$F,", text, 5},
		{"$T,", text, 6},
		{"$T,;", text, 4},
		{"fz", text, 0},       // not on the line: stays
		{"f,f,f,f,", text, 5}, // never past the line's end
		{"df,", "b,c,d\nx,y\n", 0},
		{"dt,", ",b,c,d\nx,y\n", 0},
		{"fddF,", "a,b,cd\nx,y\n", 5},
		{"ct,Z<esc>", "Z,b,c,d\nx,y\n", 0},
		{"df,.", "c,d\nx,y\n", 0},
		{"vf,d", "b,c,d\nx,y\n", 0},
		{"f3", text, 0}, // a digit after f is the character, not a count
	} {
		e, _ := vimOn(text)
		vimKeys(e, c.keys)
		if got := e.Text(); got != c.want || e.CursorOffset() != c.cursor {
			t.Errorf("%s: %q at %d, want %q at %d", c.keys, got, e.CursorOffset(), c.want, c.cursor)
		}
	}
	// helix: f t F T select from the cursor
	for _, c := range []struct{ keys, sel string }{
		{"f,", "a,"},
		{"2f,", "a,b,"},
		{"t,", "a"},
		{"fdF,", ",d"},
		{"fdT,", "d"},
		{"vf,f,", "a,b,"}, // select mode: it grows
	} {
		e, v := vimOn(text)
		v.helix = func() bool { return true }
		v.setMode(vimNormal)
		vimKeys(e, c.keys)
		if got := e.SelectedText(); got != c.sel {
			t.Errorf("helix %s: %q selected, want %q", c.keys, got, c.sel)
		}
	}
}

// iw aw: a word, the spaces between, with a count; ciw and .; helix's
// miw maw.
func TestVimWordObjects(t *testing.T) {
	const text = "INT. A - DAY\n\nRain falls, hard now.\n"
	for _, c := range []struct{ from, keys, want string }{
		{"falls", "diw", "INT. A - DAY\n\nRain , hard now.\n"},
		{"falls", "daw", "INT. A - DAY\n\nRain, hard now.\n"},
		{"alls", "ciwdrips<esc>", "INT. A - DAY\n\nRain drips, hard now.\n"},
		{"now", "daw", "INT. A - DAY\n\nRain falls, hard.\n"}, // no spaces after: the ones before
		{"Rain", "d2aw", "INT. A - DAY\n\n, hard now.\n"},
		{"Rain", "d3iw", "INT. A - DAY\n\n, hard now.\n"}, // Rain, the space, falls
		{" falls", "diw", "INT. A - DAY\n\nRainfalls, hard now.\n"},
		{" falls", "daw", "INT. A - DAY\n\nRain, hard now.\n"},
		{"Rain", "ciwSnow<esc>w.", "INT. A - DAY\n\nSnow Snow, hard now.\n"},
		{"hard", "yiwP", "INT. A - DAY\n\nRain falls, hardhard now.\n"},
	} {
		e, _ := vimOn(text)
		cursorTo(t, e, text, c.from)
		vimKeys(e, c.keys)
		if got := e.Text(); got != c.want {
			t.Errorf("%s at %q: %q, want %q", c.keys, c.from, got, c.want)
		}
	}
	for _, c := range []struct{ keys, sel string }{{"miw", "falls"}, {"maw", " falls"}} {
		e, v := vimOn(text)
		v.helix = func() bool { return true }
		v.setMode(vimNormal)
		cursorTo(t, e, text, "alls")
		vimKeys(e, c.keys)
		if got := e.SelectedText(); got != c.sel {
			t.Errorf("helix %s: %q", c.keys, got)
		}
	}
}
