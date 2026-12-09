// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	isyntax "github.com/LaPingvino/inquire/syntax"
	"github.com/LaPingvino/lexington/syntax"
)

// vimObjScript: speeches (one with an extension and a parenthetical, a
// pair side by side), a note, a beat in a scene and a section marked a
// beat, an end block that is no scene's.
const vimObjScript = "Title: X\n\n# One\n\nINT. A - DAY\n\nAlpha walks in. [[check the door]]\n\n" +
	"BOB (V.O.)\n(quietly)\nHello there.\nAgain.\n\nALICE\nHi.\n\n= Bob leaves angry\n\n" +
	"INT. B - DAY\n\nBRICK\nScrew retirement.\n\nSTEEL ^\nScrew it.\n\nBeta.\n\nBOB\nBye.\n\n" +
	"# Two [[beat]]\n\n= the turn\n\n/* Notes\nkeep\n*/\n"

func cut(s, part string) string { return strings.Replace(s, part, "", 1) }

// The objects ad id ac ic aB iB an in aa ia with d c y p, in vim's keys.
func TestVimSceneObjects(t *testing.T) {
	bob := "BOB (V.O.)\n(quietly)\nHello there.\nAgain.\n\n"
	pair := "BRICK\nScrew retirement.\n\nSTEEL ^\nScrew it.\n\n"
	for _, c := range []struct {
		from, keys, want string
	}{
		{"Hello", "dad", cut(vimObjScript, bob)},
		{"BOB (V.O.)", "dad", cut(vimObjScript, bob)},
		{"(quietly)", "did", cut(vimObjScript, "Hello there.\nAgain.\n")},
		{"Hello", "2dad", cut(vimObjScript, bob+"ALICE\nHi.\n\n")},
		{"Hi.", "2dad", cut(vimObjScript, "ALICE\nHi.\n\n")}, // a beat after: one alone
		{"Again", "cicROBERT<esc>", strings.Replace(vimObjScript, "BOB (V.O.)", "ROBERT (V.O.)", 1)},
		{"Again", "dac", strings.Replace(vimObjScript, "BOB (V.O.)", "", 1)},
		// a pair side by side is one speech to ad; id takes a half's lines
		{"Screw it", "dad", cut(vimObjScript, pair)},
		{"BRICK", "dad", cut(vimObjScript, pair)},
		{"Screw it", "did", cut(vimObjScript, "Screw it.\n")},
		{"Screw it", "cicIRON<esc>", strings.Replace(vimObjScript, "STEEL ^", "IRON ^", 1)},
		{"check", "dan", strings.Replace(vimObjScript, " [[check the door]]", " ", 1)},
		{"check", "cinlock it<esc>", strings.Replace(vimObjScript, "check the door", "lock it", 1)},
		{"Alpha", "dan", strings.Replace(vimObjScript, " [[check the door]]", " ", 1)}, // the next on the line
		{"Alpha", "daa", cut(vimObjScript, "Alpha walks in. [[check the door]]\n\n")},
		{"Alpha", "dia", cut(vimObjScript, "Alpha walks in. [[check the door]]\n")},
		{"= Bob", "daB", cut(vimObjScript, "= Bob leaves angry\n\n")},
		{"= the turn", "daB", cut(vimObjScript, "# Two [[beat]]\n\n= the turn\n\n")}, // a section a beat: all of it
		{"# Two", "diB", cut(vimObjScript, "= the turn\n")},
		// a speech yanked as one goes after the cursor's block, never inside it
		{"ALICE", "yadjp", strings.Replace(vimObjScript, "ALICE\nHi.\n\n", "ALICE\nHi.\n\nALICE\nHi.\n\n", 1)},
		{"Hello", "dadjjp", strings.Replace(cut(vimObjScript, bob), "ALICE\nHi.\n\n", "ALICE\nHi.\n\n"+bob, 1)},
		{"Beta", "yaaP", strings.Replace(vimObjScript, "Beta.\n\n", "Beta.\n\nBeta.\n\n", 1)},
		// not there: nothing changes
		{"Title", "dad", vimObjScript},
		{"Beta", "dac", vimObjScript},
		{"Beta", "daB", vimObjScript},
		{"Beta", "din", vimObjScript},
	} {
		e, _ := vimAt(t, vimObjScript, c.from)
		vimKeys(e, c.keys)
		if e.Text() != c.want {
			t.Errorf("%s %q:\n%q\nwant\n%q", c.from, c.keys, e.Text(), c.want)
		}
	}
	// v: line-wise for a speech, by characters for a cue
	e, _ := vimAt(t, vimObjScript, "Hi.")
	vimKeys(e, "vad")
	if got := e.SelectedText(); got != "ALICE\nHi.\n" {
		t.Errorf("vad: %q", got)
	}
	e, _ = vimAt(t, vimObjScript, "Hello")
	vimKeys(e, "vic")
	if got := e.SelectedText(); got != "BOB" {
		t.Errorf("vic: %q", got)
	}
	vimKeys(e, "<esc>vac")
	if got := e.SelectedText(); got != "BOB (V.O.)" {
		t.Errorf("vac: %q", got)
	}
	// m: a speech selected for Alt+j / Alt+k; a section beat to :move
	e, v := vimAt(t, vimObjScript, "Hi.")
	vimKeys(e, "mad")
	if v.mode != vimVisualLine || e.SelectedText() != "ALICE\nHi.\n" {
		t.Errorf("mad: %v %q", v.mode, e.SelectedText())
	}
	var typed string
	e, v = vimAt(t, vimObjScript, "= the turn")
	v.exWith = func(_ [2]int, s string) { typed = s }
	vimKeys(e, "maB")
	if typed != "move " {
		t.Errorf("maB on a section beat: %q", typed)
	}
}

// The motions ]d [d ]B [B ]n [n, with counts.
func TestVimSceneMotions(t *testing.T) {
	for _, c := range []struct{ from, keys, to string }{
		{"Alpha", "]d", "BOB (V.O.)"},
		{"Alpha", "2]d", "ALICE"},
		{"Hi.", "[d", "ALICE"},
		{"ALICE", "[d", "BOB (V.O.)"},
		{"BRICK", "]d", "STEEL ^"}, // each of a pair
		{"Alpha", "]B", "= Bob"},
		{"Alpha", "2]B", "# Two"},
		{"Beta", "[B", "= Bob"},
		{"Title", "]n", "[[check"},
		{"Beta", "[n", "[[check"},
		{"Beta", "]n", "[[beat]]"},         // a heading's note is a note too
		{"= the turn", "]n", "= the turn"}, // none after: stays
	} {
		e, _ := vimAt(t, vimObjScript, c.from)
		vimKeys(e, c.keys)
		at := e.CursorOffset()
		if got := string([]rune(e.Text())[at:]); !strings.HasPrefix(got, c.to) {
			t.Errorf("%s %q: at %.20q, want %q", c.from, c.keys, got, c.to)
		}
	}
	e, _ := vimAt(t, vimObjScript, "Alpha")
	vimKeys(e, "V]dd")
	if strings.Contains(e.Text(), "Alpha") || strings.Contains(e.Text(), "BOB (V.O.)") || !strings.Contains(e.Text(), "(quietly)") {
		t.Errorf("V]dd: %q", e.Text())
	}
}

// A speech at the script's very end, with no blank line or block after.
func TestVimSpeechAtEnd(t *testing.T) {
	const text = "INT. A - DAY\n\nRain.\n\nCARL\nBye."
	e, _ := vimAt(t, text, "Bye")
	vimKeys(e, "dad")
	if e.Text() != "INT. A - DAY\n\nRain.\n" {
		t.Errorf("dad at the end: %q", e.Text())
	}
	e, _ = vimAt(t, text, "Rain")
	vimKeys(e, "]d")
	if l := strings.Split(e.Text(), "\n")[vimCursorLine(e)]; l != "CARL" {
		t.Errorf("]d to the last speech: %q", l)
	}
	e, _ = vimAt(t, text, "CARL")
	vimKeys(e, "did")
	if e.Text() != "INT. A - DAY\n\nRain.\n\nCARL" { // the last line: with the line break before it, as dd
		t.Errorf("did at the end: %q", e.Text())
	}
}

// helix: m + an object selects it, the motions select the unit, M every
// speech of the cue's character; d then deletes them all.
func TestHelixSceneObjects(t *testing.T) {
	e := helixOn(vimObjScript)
	cursorTo(t, e, vimObjScript, "Hi.")
	vimKeys(e, "mad")
	if got := e.SelectedText(); got != "ALICE\nHi.\n\n" {
		t.Errorf("mad: %q", got)
	}
	vimKeys(e, "mic")
	if got := e.SelectedText(); got != "ALICE" {
		t.Errorf("mic: %q", got)
	}
	e = helixOn(vimObjScript)
	cursorTo(t, e, vimObjScript, "Alpha")
	vimKeys(e, "]d")
	if got := e.SelectedText(); got != "BOB (V.O.)\n(quietly)\nHello there.\nAgain.\n" {
		t.Errorf("]d: %q", got)
	}
	vimKeys(e, "]B")
	if got := e.SelectedText(); got != "= Bob leaves angry\n" {
		t.Errorf("]B: %q", got)
	}
	vimKeys(e, "[n")
	if got := e.SelectedText(); got != "[[check the door]]" {
		t.Errorf("[n: %q", got)
	}
	vimKeys(e, "man")
	if got := e.SelectedText(); got != "[[check the door]]" {
		t.Errorf("man: %q", got)
	}
	e = helixOn(vimObjScript)
	cursorTo(t, e, vimObjScript, "Hello")
	vimKeys(e, "M")
	if n := len(e.Buffer().Spans()); n != 2 {
		t.Fatalf("M: %d selections, want BOB's 2", n)
	}
	vimKeys(e, "d")
	want := cut(cut(vimObjScript, "BOB (V.O.)\n(quietly)\nHello there.\nAgain.\n\n"), "BOB\nBye.\n\n")
	if e.Text() != want {
		t.Errorf("M d:\n%q\nwant\n%q", e.Text(), want)
	}
	e = helixOn(vimObjScript)
	cursorTo(t, e, vimObjScript, "Beta")
	vimKeys(e, "M")
	if n := len(e.Buffer().Spans()); n != 1 || e.Text() != vimObjScript {
		t.Errorf("M outside a speech: %d selections", n)
	}
}

// In an Esperanto script, read the window's way: its scene headings and
// cues, in vim's keys and helix's.
func TestVimObjectsEsperanto(t *testing.T) {
	const text = "EN. KUIREJO - TAGO\n\nĈiu iras.\n\nĴOZEFO (DAŬR.)\nSaluton.\n\n= Ĵozefo foriras\n\nEKST. KAMPO - NOKTO\n\nĴOZEFO\nĜis!\n"
	w := newTestWindow(t, "")
	w.setLanguage("eo")
	w.textEditor.SetText(text)
	w.settings.SetString("editor-keys", "vim")
	t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
	w.vim.reset(true)
	e := w.textEditor
	cursorTo(t, e, text, "Saluton")
	vimKeys(e, "cicPETRO<esc>")
	if !strings.Contains(e.Text(), "PETRO (DAŬR.)\nSaluton.") {
		t.Errorf("cic in Esperanto: %q", e.Text())
	}
	cursorTo(t, e, e.Text(), "Ĉiu")
	vimKeys(e, "]B")
	if l := strings.Split(e.Text(), "\n")[vimCursorLine(e)]; l != "= Ĵozefo foriras" {
		t.Errorf("]B in Esperanto: on %q", l)
	}
	cursorTo(t, e, e.Text(), "Ĝis")
	vimKeys(e, "das") // the scene, by the language's headings
	if strings.Contains(e.Text(), "EKST.") || !strings.Contains(e.Text(), "EN. KUIREJO") {
		t.Errorf("das in Esperanto: %q", e.Text())
	}
	vimKeys(e, "u")
	cursorTo(t, e, e.Text(), "Saluton")
	vimKeys(e, "dad")
	if strings.Contains(e.Text(), "Saluton") || !strings.Contains(e.Text(), "Ĝis!") {
		t.Errorf("dad in Esperanto: %q", e.Text())
	}
	w.settings.SetString("editor-keys", "helix")
	w.vim.reset(true)
	cursorTo(t, e, e.Text(), "Ĝis")
	vimKeys(e, "M")
	if n := len(e.Buffer().Spans()); n != 1 || e.SelectedText() != "ĴOZEFO\nĜis!\n" {
		t.Errorf("M in Esperanto: %d, %q", n, e.SelectedText())
	}
}

// helix: each object selected by m, a pair, and the motions back.
func TestHelixSceneObjectsEach(t *testing.T) {
	for _, c := range []struct{ from, keys, sel string }{
		{"Hello", "mid", "Hello there.\nAgain.\n"},
		{"Hello", "mac", "BOB (V.O.)"},
		{"check", "min", "check the door"},
		{"= Bob", "maB", "= Bob leaves angry\n\n"},
		{"= Bob", "miB", "= Bob leaves angry\n"},
		{"Alpha", "maa", "Alpha walks in. [[check the door]]\n\n"},
		{"Alpha", "mia", "Alpha walks in. [[check the door]]\n"},
		{"Screw it", "mad", "BRICK\nScrew retirement.\n\nSTEEL ^\nScrew it.\n\n"}, // the pair
		{"Screw it", "mic", "STEEL"},
		{"Beta", "[d", "STEEL ^\nScrew it.\n"},
		{"Beta", "[B", "= Bob leaves angry\n"},
		{"Beta", "]n", "[[beat]]"},
	} {
		e := helixOn(vimObjScript)
		cursorTo(t, e, vimObjScript, c.from)
		vimKeys(e, c.keys)
		if got := e.SelectedText(); got != c.sel {
			t.Errorf("%s %q: %q, want %q", c.from, c.keys, got, c.sel)
		}
	}
	// M on a half of a pair: that character's speeches, the half alone
	text := strings.Replace(vimObjScript, "BOB\nBye.", "STEEL\nBye.", 1)
	e := helixOn(text)
	cursorTo(t, e, text, "Screw it")
	vimKeys(e, "M")
	if n := len(e.Buffer().Spans()); n != 2 {
		t.Fatalf("M on a half: %d selections", n)
	}
	vimKeys(e, "d")
	if strings.Contains(e.Text(), "STEEL") || !strings.Contains(e.Text(), "BRICK\nScrew retirement.") {
		t.Errorf("M d on a half: %q", e.Text())
	}
}

// With Every Section Is a Beat on, a section with no scene in it is a
// beat without its [[beat]]; off, it is none.
func TestVimBeatsEverySection(t *testing.T) {
	const text = "Rain first.\n\n# Plan\n\n# Act\n\nINT. A - DAY\n\nRain.\n"
	for _, every := range []bool{true, false} {
		w := newTestWindow(t, text)
		w.everySectionBeat = every
		w.settings.SetString("editor-keys", "vim")
		t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
		w.vim.reset(true)
		e := w.textEditor
		vimKeys(e, "]B")
		if l := strings.Split(e.Text(), "\n")[vimCursorLine(e)]; (l == "# Plan") != every {
			t.Errorf("every section %v: ]B on %q", every, l)
		}
		cursorTo(t, e, text, "# Plan")
		vimKeys(e, "daB")
		if got := e.Text(); (got == strings.Replace(text, "# Plan\n\n", "", 1)) != every || !every && got != text {
			t.Errorf("every section %v: daB: %q", every, got)
		}
	}
}

// mad selects the speech for Alt+j, which moves it by the engine.
func TestVimSpeechMovedAfterMad(t *testing.T) {
	const text = "INT. A - DAY\n\nBOB\nHi.\n\nALICE\nYo.\n"
	w := newTestWindow(t, text)
	w.settings.SetString("editor-keys", "vim")
	t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
	w.vim.reset(true)
	e := w.textEditor
	cursorTo(t, e, text, "Hi.")
	vimKeys(e, "mad")
	e.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyJ, Modifier: fyne.KeyModifierAlt})
	if want := "INT. A - DAY\n\nALICE\nYo.\n\nBOB\nHi.\n"; e.Text() != want {
		t.Errorf("mad Alt+j: %q, want %q", e.Text(), want)
	}
}

// cic empties a cue to its extension, " (OFF)", which alone reads as
// action: the line (and the dialogue under it) jumped to the margin until
// the name's first letter came (the vim tester's report). The line stays
// a cue while the name is typed, in vim's cic and helix's mic c; Esc
// lets go.
func TestCicKeepsTheCue(t *testing.T) {
	const text = "INT. A - DAY\n\nSCHUTTER (OFF)\nHalt!\n\nRain.\n"
	w := newTestWindow(t, text)
	t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
	e := w.textEditor
	kindsOf := func(what string) (cue, dialogue isyntax.Kind) {
		t.Helper()
		e.Refresh()
		ks, ok := e.TypingKinds()
		if !ok {
			t.Fatalf("%s: no kinds laid out", what)
		}
		return ks[2], ks[3]
	}
	for _, mode := range []string{"vim", "helix"} {
		w.settings.SetString("editor-keys", mode)
		w.vim.reset(true)
		e.SetText(text)
		cursorTo(t, e, text, "Halt")
		keys := "cic"
		if mode == "helix" {
			keys = "micc"
		}
		vimKeys(e, keys)
		if l := strings.Split(e.Text(), "\n")[2]; l != " (OFF)" {
			t.Fatalf("%s: %s left %q", mode, keys, l)
		}
		if c, d := kindsOf(mode); c != syntax.Character || d != syntax.Dialogue {
			t.Errorf("%s: the emptied cue reads as %v, its dialogue as %v", mode, c, d)
		}
		vimKeys(e, "WACHTER<esc>")
		if !strings.Contains(e.Text(), "WACHTER (OFF)\nHalt!") {
			t.Errorf("%s: %q", mode, e.Text())
		}
		if c, _ := kindsOf(mode + ", named"); c != syntax.Character {
			t.Errorf("%s: the renamed cue reads as %v", mode, c)
		}
	}
	w.settings.SetString("editor-keys", "standard")
	// without a hold: an extension alone after a blank line is action
	e.SetText(text)
	cursorTo(t, e, text, "SCHUTTER")
	e.Replace(len([]rune("INT. A - DAY\n\n")), len([]rune("INT. A - DAY\n\nSCHUTTER")), "")
	if c, _ := kindsOf("standard"); c == syntax.Character {
		t.Error("a held cue without cic")
	}
}
