// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// ctrlV types Ctrl+V as the window and the terminal deliver it.
func ctrlV(e interface{ TypedShortcut(fyne.Shortcut) }) {
	e.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyV, Modifier: fyne.KeyModifierControl})
}

// v, V and Ctrl+V switch between the visual kinds; the same key again
// leaves visual mode, as vim's do. A count before V takes that many
// lines.
func TestVimVisualSwitch(t *testing.T) {
	const text = "hello world foo\nsecond line\nthird line\nfourth\n"
	for _, c := range []struct {
		keys string
		mode vimMode
		sel  string
	}{
		{"vV", vimVisualLine, "hello world foo"},
		{"Vv", vimVisual, "h"},
		{"vv", vimNormal, ""},
		{"VV", vimNormal, ""},
		{"2V", vimVisualLine, "hello world foo\nsecond line"},
		{"Vjv", vimVisual, "hello world foo\ns"},
		{"vjV", vimVisualLine, "hello world foo\nsecond line"},
	} {
		e, v := vimOn(text)
		vimKeys(e, c.keys)
		if v.mode != c.mode || e.SelectedText() != c.sel {
			t.Errorf("%q: mode %v selected %q, want %v %q", c.keys, v.mode, e.SelectedText(), c.mode, c.sel)
		}
	}
}

// Ctrl+V is blockwise visual: motions extend the rectangle, d x y c and
// the case keys act on the block, I and A type on every line of it.
func TestVimVisualBlock(t *testing.T) {
	const text = "abcd\nefgh\nijkl\nmnop\n"
	// the block b c / f g selected, then deleted
	for _, c := range []struct {
		keys string // <C-v> is Ctrl+V
		want string
		sel  string
	}{
		{"l<C-v>jl d", "ad\neh\nijkl\nmnop\n", ""},
		{"l<C-v>jly", text, ""},
		{"l<C-v>jlU", "aBCd\neFGh\nijkl\nmnop\n", ""},
		{"l<C-v>jl<esc>", text, ""},
		{"l<C-v><C-v>", text, ""},
		{"lvl<C-v>j", text, "fg"}, // v, then Ctrl+V: the block, primary span
	} {
		e, v := vimOn(text)
		for len(c.keys) > 0 {
			if len(c.keys) >= 5 && c.keys[:5] == "<C-v>" {
				ctrlV(e)
				c.keys = c.keys[5:]
				continue
			}
			if len(c.keys) >= 5 && c.keys[:5] == "<esc>" {
				e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
				c.keys = c.keys[5:]
				continue
			}
			r := []rune(c.keys)[0]
			if r != ' ' {
				e.TypedRune(r)
			}
			c.keys = c.keys[len(string(r)):]
		}
		if e.Text() != c.want || c.sel != "" && e.SelectedText() != c.sel {
			t.Errorf("block: %q selected %q (mode %v), want %q %q", e.Text(), e.SelectedText(), v.mode, c.want, c.sel)
		}
	}
	// yank the block, put it after the cursor on the third line
	e, _ := vimOn(text)
	vimKeys(e, "l")
	ctrlV(e)
	vimKeys(e, "jlyjjp")
	if got, want := e.Text(), "abcd\nefgh\nijbckl\nmnfgop\n"; got != want {
		t.Errorf("block yank/put: %q, want %q", got, want)
	}
	// I types at the block's left on every line; A at its right
	e, _ = vimOn(text)
	vimKeys(e, "l")
	ctrlV(e)
	vimKeys(e, "jjIX<esc>")
	if got, want := e.Text(), "aXbcd\neXfgh\niXjkl\nmnop\n"; got != want {
		t.Errorf("block I: %q, want %q", got, want)
	}
	e, _ = vimOn(text)
	vimKeys(e, "l")
	ctrlV(e)
	vimKeys(e, "jlAX<esc>")
	if got, want := e.Text(), "abcXd\nefgXh\nijkl\nmnop\n"; got != want {
		t.Errorf("block A: %q, want %q", got, want)
	}
	// c changes the block on every line
	e, _ = vimOn(text)
	vimKeys(e, "l")
	ctrlV(e)
	vimKeys(e, "jl cX<esc>")
	_ = e
	e, _ = vimOn(text)
	vimKeys(e, "l")
	ctrlV(e)
	vimKeys(e, "jlcX<esc>")
	if got, want := e.Text(), "aXd\neXh\nijkl\nmnop\n"; got != want {
		t.Errorf("block c: %q, want %q", got, want)
	}
}

// p and P in visual mode put the register over the selection (p leaves
// what was selected in the register, P keeps the register), J joins the
// selected lines, o swaps the selection's ends, gv selects it again.
func TestVimVisualPutJoinSwapReselect(t *testing.T) {
	const text = "hello world foo\nsecond line\nthird line\nfourth\n"
	for _, c := range []struct{ keys, want string }{
		{"yiwjvep", "hello world foo\nhello line\nthird line\nfourth\n"},
		{"yyVjp", "hello world foo\nthird line\nfourth\n"},
		{"VjJ", "hello world foo second line\nthird line\nfourth\n"},
		{"VjjJ", "hello world foo second line third line\nfourth\n"},
	} {
		e, _ := vimOn(text)
		vimKeys(e, c.keys)
		if e.Text() != c.want {
			t.Errorf("%q: %q, want %q", c.keys, e.Text(), c.want)
		}
	}
	// p swaps the register with what it replaced; P does not
	e, v := vimOn(text)
	vimKeys(e, "yiwjvep")
	if v.reg != "second" {
		t.Errorf("visual p register %q, want %q", v.reg, "second")
	}
	e, v = vimOn(text)
	vimKeys(e, "yiwjveP")
	if v.reg != "hello" {
		t.Errorf("visual P register %q, want %q", v.reg, "hello")
	}
	// o: the cursor goes to the selection's other end, and extends from there
	e, _ = vimOn(text)
	vimKeys(e, "Vjjoj")
	if got := e.SelectedText(); got != "second line\nthird line" {
		t.Errorf("Vjjoj selected %q, want the last two lines", got)
	}
	// gv: the last visual selection again
	e, v = vimOn(text)
	vimKeys(e, "Vj<esc>gv")
	if v.mode != vimVisualLine || e.SelectedText() != "hello world foo\nsecond line" {
		t.Errorf("gv: mode %v selected %q", v.mode, e.SelectedText())
	}
	e, v = vimOn(text)
	vimKeys(e, "vey<esc>gv")
	if v.mode != vimVisual || e.SelectedText() != "hello" {
		t.Errorf("gv after yank: mode %v selected %q", v.mode, e.SelectedText())
	}
}

// ":" from visual mode gives the ex line the selected lines as '<,'>
// and keeps the selection, so a command that acts on the selection
// (:title-case, an element, a tag) is applied to it, as in helix keys.
func TestVimVisualExKeepsSelection(t *testing.T) {
	const text = "hello world foo\nsecond line\nthird line\nfourth\n"
	for _, c := range []struct {
		keys  string
		lines [2]int
		sel   string
	}{
		{"Vj:", [2]int{0, 1}, "hello world foo\nsecond line"},
		{"vj:", [2]int{0, 1}, "hello world foo\ns"},
		{"VG:", [2]int{0, 3}, "hello world foo\nsecond line\nthird line\nfourth\n"},
		{"jV:", [2]int{1, 1}, "second line"},
	} {
		e, v := vimOn(text)
		lines := [2]int{-9, -9}
		v.ex = func(visual [2]int) { lines = visual }
		vimKeys(e, c.keys)
		if lines != c.lines || e.SelectedText() != c.sel {
			t.Errorf("%q: ex lines %v selected %q, want %v %q", c.keys, lines, e.SelectedText(), c.lines, c.sel)
		}
	}
}
