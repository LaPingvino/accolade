// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The review of the block-visual work (0.40.0): each case as vim 9 does
// it, where vim has it.

// vimType types keys into a vimOn editor: characters, <C-v> (Ctrl+V)
// and <esc>.
func vimType(e *editor.ScriptEditor, keys string) {
	for len(keys) > 0 {
		switch {
		case strings.HasPrefix(keys, "<C-v>"):
			ctrlV(e)
			keys = keys[5:]
		case strings.HasPrefix(keys, "<esc>"):
			e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
			keys = keys[5:]
		default:
			r := []rune(keys)[0]
			e.TypedRune(r)
			keys = keys[len(string(r)):]
		}
	}
}

// memClip is a clipboard in memory.
type memClip struct{ text string }

func (c *memClip) Content() string     { return c.text }
func (c *memClip) SetContent(s string) { c.text = s }

// Ctrl+V's own Paste (the window's driver sends the key as a bare
// fyne.ShortcutPaste) is block visual in vim's normal mode; Paste from
// the menu, the ribbon, the context menu, Shift+Insert and the
// terminal's paste paste.
func TestVimPasteCommandPastes(t *testing.T) {
	w := newTestWindow(t, "one\ntwo\n")
	w.settings.SetString("editor-keys", "vim")
	t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
	w.applyEditorSettings()
	w.fyneWindow.Canvas().Focus(w.textEditor)
	w.clipboard().SetContent("XY")
	v := w.mainVim()
	runCmd(w, "edit.paste")
	if got := w.textEditor.Text(); got != "XYone\ntwo\n" || v.mode != vimNormal {
		t.Errorf("Paste from the menu: %q, mode %v", got, v.mode)
	}
	w.textEditor.TypedShortcut(&fyne.ShortcutPaste{Clipboard: w.clipboard(), Secondary: true}) // Shift+Insert
	if got := w.textEditor.Text(); !strings.HasPrefix(got, "XYXY") || v.mode != vimNormal {
		t.Errorf("Shift+Insert: %q, mode %v", got, v.mode)
	}
	was := onMac // elsewhere the bare Paste is the Ctrl+V key's: block visual
	onMac = false
	t.Cleanup(func() { onMac = was })
	w.textEditor.TypedShortcut(&fyne.ShortcutPaste{Clipboard: w.clipboard()}) // the key Ctrl+V
	if v.mode != vimVisualBlock || strings.Count(w.textEditor.Text(), "XY") != 2 {
		t.Errorf("Ctrl+V: mode %v, %q", v.mode, w.textEditor.Text())
	}
	runCmd(w, "edit.paste") // in block visual, Paste pastes and leaves it
	if v.mode != vimNormal || strings.Count(w.textEditor.Text(), "XY") != 3 {
		t.Errorf("Paste in block visual: mode %v, %q", v.mode, w.textEditor.Text())
	}
	onMac = true // on a Mac the bare Paste is Cmd+V's: it pastes
	w.textEditor.TypedShortcut(&fyne.ShortcutPaste{Clipboard: w.clipboard()})
	onMac = was
	if v.mode != vimNormal || strings.Count(w.textEditor.Text(), "XY") != 4 {
		t.Errorf("Cmd+V on a Mac: mode %v, %q", v.mode, w.textEditor.Text())
	}
	ctrlShiftV := &desktop.CustomShortcut{KeyName: fyne.KeyV, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift}
	w.textEditor.TypedShortcut(ctrlShiftV) // Ctrl+Shift+V pastes in normal mode
	if v.mode != vimNormal || strings.Count(w.textEditor.Text(), "XY") != 5 {
		t.Errorf("Ctrl+Shift+V: mode %v, %q", v.mode, w.textEditor.Text())
	}
	vimType(w.textEditor, "v")
	w.textEditor.TypedShortcut(ctrlShiftV) // and in visual mode, over the selection, leaving it
	if got := w.textEditor.Text(); v.mode != vimNormal || got != "XYXYoXYXYXYXYe\ntwo\n" {
		t.Errorf("Ctrl+Shift+V in visual: mode %v, %q", v.mode, w.textEditor.Text())
	}

	for _, keys := range []string{"vim", "helix"} {
		m, _ := newTestTUI(t, "one\n", keys, 80, 24)
		m.t.clip = "AB"
		m.t.clipboard(false, true) // the terminal's Paste (its menu, :paste)
		if got := m.t.ed.Text(); got != "ABone\n" || m.t.vim.mode == vimVisualBlock {
			t.Errorf("%s: terminal Paste: %q, mode %v", keys, got, m.t.vim.mode)
		}
		m.t.pasted("CD") // bracketed paste
		if got := m.t.ed.Text(); !strings.Contains(got, "CD") || m.t.vim.mode == vimVisualBlock {
			t.Errorf("%s: bracketed paste: %q, mode %v", keys, got, m.t.vim.mode)
		}
	}
	m, _ := newTestTUI(t, "one\n", "vim", 80, 24)
	tuiType(m, "<C-v>")
	if m.t.vim.mode != vimVisualBlock {
		t.Errorf("terminal Ctrl+V: mode %v", m.t.vim.mode)
	}
	m, _ = newTestTUI(t, "one\n", "helix", 80, 24) // helix's Ctrl+V pastes
	m.t.clip = "EF"
	tuiType(m, "<C-v>")
	if got := m.t.ed.Text(); !strings.Contains(got, "EF") || m.t.vim.mode == vimVisualBlock {
		t.Errorf("helix Ctrl+V: %q, mode %v", got, m.t.vim.mode)
	}
}

// After ':' from visual and the line put away, the selection is gone
// and the cursor at its start, as vim's; gv brings it back. A
// selection made in normal mode (Shift+keys, the mouse) is left as it
// is; helix keeps its selection after ':'.
func TestVimExCancelDropsSelection(t *testing.T) {
	for _, c := range []struct{ keys, want string }{
		{"vllll:iX<esc>", "Xhello world"},
		{"vllll:x", "ello world"},
		{"vllll:gvd", " world"},
		{"vllll:aX<esc>", "hXello world"},
	} {
		e, _ := vimOn("hello world")
		vimType(e, c.keys)
		if got := e.Text(); got != c.want {
			t.Errorf("%q: %q, want %q", c.keys, got, c.want)
		}
	}
	e, _ := vimOn("hello world")
	e.Select(0, 5) // Shift+Ctrl+Right, in normal mode: ':' acts on it
	vimType(e, ":")
	if got := e.SelectedText(); got != "hello" {
		t.Errorf("a selection made in normal mode, after ':': %q", got)
	}
	e, v := vimOn("hello world")
	v.helix = func() bool { return true }
	vimType(e, "x:")
	if got := e.SelectedText(); got != "hello world" {
		t.Errorf("helix: after ':' the selection %q", got)
	}
}

// The block's edits as vim 9 makes them.
func TestVimBlockAsVim(t *testing.T) {
	for _, c := range []struct{ text, keys, want string }{
		{"abcd\ne\nfghi", "ll<C-v>jjU", "abCd\ne\nfgHi"},
		{"abcd\ne\nfghi", "ll<C-v>jjd", "abd\ne\nfgi"},
		{"abcd\nefgh", "<C-v>jly0p", "aabbcd\neeffgh"},
		{"ab\n\n", "<C-v>lyjp", "ab\nab\n"}, // vim's file "ab", "": its lines "ab", "ab"
		{"one\ntwo", "yiwjVpggP", "two\none\none"},
		{"one\ntwo", "yyjVp", "one\none"},
		{"one\ntwo\n", "yyjVp", "one\none\n"},
		{"one\ntwo\nthree\n", "VJ", "one two\nthree\n"},
		{"one\ntwo\n", "jVJ", "one\ntwo\n"}, // the last line: nothing to join
		{"one\ntwo", "jVJ", "one\ntwo"},
	} {
		e, _ := vimOn(c.text)
		vimType(e, c.keys)
		if got := e.Text(); got != c.want {
			t.Errorf("%q on %q: %q, want %q", c.keys, c.text, got, c.want)
		}
	}
}

// Emphasis and Cut/Copy over a block: a short line's empty span is no
// part of it; a cut takes every row.
func TestBlockEmphasisAndCut(t *testing.T) {
	e, _ := vimOn("abcd\ne\nfghi\n")
	vimType(e, "ll<C-v>jj")
	toggleEmphasis(e, "**")
	if got, want := e.Text(), "ab**c**d\ne\nfg**h**i\n"; got != want {
		t.Errorf("bold over a block: %q, want %q", got, want)
	}
	// a caret alone still types the pair
	e = editor.New("ab")
	e.SetCursorOffset(1)
	toggleEmphasis(e, "*")
	if got := e.Text(); got != "a**b" {
		t.Errorf("a caret: %q", got)
	}

	e, _ = vimOn("abcd\nefgh\n")
	vimType(e, "l<C-v>jl")
	clip := &memClip{}
	e.TypedShortcut(&fyne.ShortcutCopy{Clipboard: clip})
	if clip.text != "bc\nfg" {
		t.Errorf("copy of a block: %q", clip.text)
	}
	e.TypedShortcut(&fyne.ShortcutCut{Clipboard: clip})
	if got := e.Text(); got != "ad\neh\n" || clip.text != "bc\nfg" {
		t.Errorf("cut of a block: %q, clipboard %q", got, clip.text)
	}
}

// :tag over several selections leaves an empty one (a block's short
// line) alone; a caret alone still tags its word.
func TestTagLeavesEmptySpans(t *testing.T) {
	const script = "INT. BARN - DAY\n\nBEN carries a lamp.\n\nA cat.\n"
	m, _ := newTestTUI(t, script, "standard", 100, 40)
	ts := m.t
	lamp := strings.Index(script, "lamp")
	cat := strings.Index(script, "cat")
	ts.ed.Navigate(func(b *buffer.Buffer) {
		b.SetSpans([]buffer.Span{{Anchor: lamp, Cursor: lamp + 4}, {Anchor: cat, Cursor: cat}})
	})
	tagSelectionIn(ts, "Props", "")
	var names []string
	for _, el := range ts.breakdownNow().Elements {
		names = append(names, el.Name)
	}
	if strings.Join(names, ",") != "lamp" {
		t.Errorf("tagged %v, want lamp alone", names)
	}
}

// :element over several lines: every line, one undo; a blank line in
// them keeps blank (no sample).
func TestElementOverSelectedLines(t *testing.T) {
	w := newTestWindow(t, "one\ntwo\nthree\n")
	w.textEditor.Select(0, 7)
	markLineElement(w, elementCentered)
	if got, want := w.textEditor.Text(), "> one <\n> two <\nthree\n"; got != want {
		t.Errorf(":element over two lines: %q, want %q", got, want)
	}
	w.textEditor.Undo()
	if got := w.textEditor.Text(); got != "one\ntwo\nthree\n" {
		t.Errorf("one undo: %q", got)
	}
	w.textEditor.SetText("one\n\nthree\n")
	w.textEditor.Select(0, 11)
	markLineElement(w, elementCentered)
	if got, want := w.textEditor.Text(), "> one <\n\n> three <\n"; got != want {
		t.Errorf(":element over a blank line: %q, want %q", got, want)
	}
}

// Right to Left Line without a selection keeps the cursor's place in
// the text.
func TestDirectionKeepsCursor(t *testing.T) {
	e := editor.New("hello world\nnext\n")
	e.SetCursorOffset(3)
	toggleDirection(e)
	if got := e.CursorOffset(); got != 4 || e.Buffer().HasSelection() {
		t.Errorf("cursor at %d after the mark, want 4", got)
	}
	toggleDirection(e)
	if got := e.CursorOffset(); got != 3 {
		t.Errorf("cursor at %d after the mark went, want 3", got)
	}
	e.SetCursorOffset(0) // at the line's start: after the mark, where typing goes
	toggleDirection(e)
	if got := e.CursorOffset(); got != 1 {
		t.Errorf("cursor at %d from the line's start, want 1", got)
	}
}

// A command with choices and its own picker opens that picker without
// an argument (:script-language, :inside-outside), as before they had
// choices; a terminal's list command takes the row its argument names
// by file name before a fuzzy match.
func TestExChoicesOptional(t *testing.T) {
	for _, name := range []string{"script-language", "inside-outside"} {
		if _, err := exCommandFor(name, ""); err != nil {
			t.Errorf(":%s without an argument: %v", name, err)
		}
	}
	m, _ := newTestTUI(t, "x\n", "standard", 80, 24)
	var opened string
	l := &tuiList{rows: []tuiRow{
		{text: "/some/where/list.fountain", act: func() { opened = "list" }},
		{text: "/some/where/other.fountain", act: func() { opened = "other" }},
		{text: "Clear List", act: func() { opened = "clear" }},
	}}
	if err := m.t.pickList("recent", "list", l); err != nil || opened != "list" {
		t.Errorf(":recent list ran %q (%v)", opened, err)
	}
	opened = ""
	if err := m.t.pickList("recent", "clear", l); err != nil || opened != "clear" {
		t.Errorf(":recent clear ran %q (%v)", opened, err)
	}
	// Tab offers the same first; the window's menu labels, numbered
	labels := []exChoice{{text: "1  list.fountain"}, {text: "2  other.fountain"}, {text: "Clear List"}}
	for arg, want := range map[string]string{"list": "1  list.fountain", "li": "1  list.fountain", "oth": "2  other.fountain", "clear": "Clear List"} {
		if m := exFilter(labels, arg); len(m) == 0 || m[0].text != want {
			t.Errorf("the window's :recent %s: %v, want %q first", arg, m, want)
		}
	}
	paths := []exChoice{{text: "/some/where/list.fountain"}, {text: "Clear List"}}
	if m := exFilter(paths, "li"); len(m) == 0 || m[0].text != "/some/where/list.fountain" {
		t.Errorf("the terminal's :recent li<Tab>: %v", m)
	}
}

// The same in a window, through its command line: Escape puts it away
// and the selection is gone; a command that changed the text (:bold,
// :cut from a block) leaves no selection or carets to type over.
func TestVimExLineInWindow(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	w.settings.SetString("editor-keys", "vim")
	t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
	w.applyEditorSettings()
	c := w.fyneWindow.Canvas()
	for _, k := range []struct{ text, keys, line, want string }{
		{"hello world\n", "vllll", "", "Xhello world\n"},
		{"hello world\n", "vllll", "bold", "**Xhello** world\n"},
		{"abcd\nefgh\n", "l<C-v>jl", "cut", "aXd\neh\n"},
	} {
		w.textEditor.SetText(k.text)
		w.textEditor.SetCursorOffset(0)
		c.Focus(w.textEditor)
		vimType(w.textEditor, k.keys+":")
		if c.Focused() != w.exEntry {
			t.Fatalf("':' focused %T", c.Focused())
		}
		if k.line == "" {
			w.exEntry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
		} else {
			test.Type(w.exEntry, k.line)
			w.exEntry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		}
		c.Focus(w.textEditor)
		vimType(w.textEditor, "iX<esc>")
		if got := w.textEditor.Text(); got != k.want {
			t.Errorf("%s:%s then iX: %q, want %q", k.keys, k.line, got, k.want)
		}
	}
}

// In the window, :script-language and :inside-outside without an
// argument open their pickers; :paper (a submenu alone) still wants its
// item there, Enter listing them.
func TestExChoicesPickerInWindow(t *testing.T) {
	for _, name := range []string{"script-language", "inside-outside"} {
		w := newTestWindow(t, "INT. BARN - DAY\n\nRain.\n")
		if err := w.runExCommand(name, ""); err != nil {
			t.Errorf(":%s: %v", name, err)
		}
		if w.fyneWindow.Canvas().Overlays().Top() == nil {
			t.Errorf(":%s opened nothing", name)
		}
	}
	if !exWantsMore("paper") || exWantsMore("script-language") {
		t.Errorf("Enter wants more: :paper %v, :script-language %v", exWantsMore("paper"), exWantsMore("script-language"))
	}
}

// d, c, y and x in normal mode act on a selection already there (Shift
// and the keys, the mouse), as on a visual one (Joop, 2026-12-28); a
// search's match is not such a selection: d w after a find is the word.
func TestVimOperatorsOnSelection(t *testing.T) {
	for _, c := range []struct{ keys, want, reg string }{
		{"d", " world", "hello"},
		{"x", " world", "hello"},
		{"cHi<esc>", "Hi world", "hello"},
		{"y", "hello world", "hello"},
	} {
		e, v := vimOn("hello world")
		e.Select(0, 5) // Shift+Ctrl+Right from the start
		vimType(e, c.keys)
		if got := e.Text(); got != c.want || v.reg != c.reg {
			t.Errorf("%q on a selection: %q, register %q; want %q, %q", c.keys, got, v.reg, c.want, c.reg)
		}
		if e.Buffer().HasSelection() {
			t.Errorf("%q: a selection left", c.keys)
		}
	}
	e, _ := vimOn("hello world")
	e.SelectFound(6, 11) // a search found "world"
	e.Navigate(func(b *buffer.Buffer) { b.SetCursor(0, false) })
	e.SelectFound(0, 5) // and "hello"
	vimType(e, "dw")    // the cursor at the match's end: the space after it
	if got := e.Text(); got != "helloworld" {
		t.Errorf("d w after a find: %q, want %q", got, "helloworld")
	}
	e, _ = vimOn("hello world")
	e.Select(0, 5)
	vimType(e, "lx") // a motion drops the selection, as before: x takes one character
	if got := e.Text(); got != "hello orld" {
		t.Errorf("x after a motion: %q, want %q", got, "hello orld")
	}
}
