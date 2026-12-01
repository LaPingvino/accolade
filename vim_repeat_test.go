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
		{"BOB", "xu.", strings.Replace(two, "BOB", "OB", 1)}, // after undo, . still repeats the change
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
