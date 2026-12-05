// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// recaseScript writes Anna as a name (twice inside a sentence) and has a
// speech, a parenthetical and a note.
const recaseScript = "INT. HOUSE - DAY\n\nThe door opens and Anna comes in. Later, Anna sits.\n\n" +
	"BOB ENTERS AND SEES ANNA. HE WAVES.\n\nSHE LOOKS AT ANNA.\n\nBOB\n(BEAT)\nI KNOW ANNA [[keep THIS]].\n\n" +
	"Look at the frame [[board: Frames/One.png]] now.\n"

// caseAt is the offset of part's first rune in text.
func caseAt(text, part string) int { return len([]rune(text[:strings.Index(text, part)])) }

// The case of a line or a selection: names as the script writes them,
// notes as they are, a cue kept among other lines, one undo step.
func TestRecase(t *testing.T) {
	line := func(part string) [][2]int { a := caseAt(recaseScript, part); return [][2]int{{a, a}} }
	sel := func(part string) [][2]int {
		a := caseAt(recaseScript, part)
		return [][2]int{{a, a + len([]rune(part))}}
	}
	for _, c := range []struct {
		name  string
		spans [][2]int
		c     caseChange
		from  string
		want  string
	}{
		{"sentence: the line, Anna's name", line("ENTERS"), caseSentence, "BOB ENTERS AND SEES ANNA. HE WAVES.", "Bob enters and sees Anna. He waves."},
		{"lower", line("ENTERS"), caseLower, "BOB ENTERS AND SEES ANNA. HE WAVES.", "bob enters and sees anna. he waves."},
		{"title", line("ENTERS"), caseTitle, "BOB ENTERS AND SEES ANNA. HE WAVES.", "Bob Enters and Sees Anna. He Waves."},
		// a selection inside a sentence: no capital at its start
		{"sentence: inside a sentence", sel("SEES ANNA"), caseSentence, "AND SEES ANNA.", "AND sees Anna."},
		{"parenthetical", line("(BEAT)"), caseSentence, "(BEAT)", "(beat)"},
		// the notes as they are, a frame's file too
		{"upper keeps the notes", line("Look at"), caseUpper, "Look at the frame [[board: Frames/One.png]] now.", "LOOK AT THE FRAME [[board: Frames/One.png]] NOW."},
		{"sentence keeps the note", line("I KNOW"), caseSentence, "I KNOW ANNA [[keep THIS]].", "I know Anna [[keep THIS]]."},
		// over several lines the cue keeps its capitals; the line alone changes
		{"a speech lowered", sel("BOB\n(BEAT)\nI KNOW"), caseLower, "BOB\n(BEAT)\nI KNOW", "BOB\n(beat)\ni know"},
		{"the cue alone", line("BOB\n("), caseSentence, "BOB\n(", "Bob\n("},
		{"toggle", sel("SHE LOOKS"), caseToggle, "SHE LOOKS AT", "she looks AT"},
	} {
		e := editor.New(recaseScript)
		if !recase(e, c.spans, c.c, nil, nil) {
			t.Errorf("%s: nothing changed", c.name)
			continue
		}
		want := strings.Replace(recaseScript, c.from, c.want, 1)
		if got := e.Text(); got != want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, want)
		}
		if e.Undo(); e.Text() != recaseScript {
			t.Errorf("%s: one undo does not take it back", c.name)
		}
	}
	// a line lowered by mistake is no evidence against the name: Sentence
	// case after lowercase gives Anna her capital back
	e := editor.New(recaseScript)
	recase(e, line("SHE LOOKS"), caseLower, nil, nil)
	recase(e, line("SHE LOOKS"), caseSentence, nil, nil)
	if want := strings.Replace(recaseScript, "SHE LOOKS AT ANNA.", "She looks at Anna.", 1); e.Text() != want {
		t.Errorf("lowered, then sentence case: %q", e.Text())
	}
	// nothing to change: no undo step
	e = editor.New(recaseScript)
	if recase(e, line("The door"), caseSentence, nil, nil) || e.Buffer().CanUndo() {
		t.Error("a line already in sentence case changed")
	}
}

// Shift+F3's turn: capitals to Sentence case, then lowercase, then
// UPPERCASE.
func TestNextCase(t *testing.T) {
	for text, want := range map[string]caseChange{"HE WAVES. [[a note]]": caseSentence, "He waves.": caseLower, "he waves.": caseUpper} {
		if got := nextCase(text, [][2]int{{0, 0}}); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
}

// vim's gU gu g~ gS with motions, objects and lines, U u ~ in visual
// mode, ~; helix's ` ~ Alt+` Alt+~ on the selections.
func TestModesCase(t *testing.T) {
	const text = "hello world foo\nSECOND LINE\nthird line\n"
	for _, c := range []struct {
		helix      bool
		keys, want string
	}{
		{false, "gUiw", "HELLO world foo\nSECOND LINE\nthird line\n"},
		{false, "wgUe", "hello WORLD foo\nSECOND LINE\nthird line\n"},
		{false, "jguu", "hello world foo\nsecond line\nthird line\n"},
		{false, "gSS", "Hello world foo\nSECOND LINE\nthird line\n"},
		// a paragraph's next line goes on with its sentence
		{false, "jgSS", "hello world foo\nsecond line\nthird line\n"},
		{false, "g~~", "HELLO WORLD FOO\nSECOND LINE\nthird line\n"},
		{false, "2gUU", "HELLO WORLD FOO\nSECOND LINE\nthird line\n"},
		{false, "gUfw", "HELLO World foo\nSECOND LINE\nthird line\n"},
		{false, "~~", "HEllo world foo\nSECOND LINE\nthird line\n"},
		{false, "veU", "HELLO world foo\nSECOND LINE\nthird line\n"},
		{false, "jVu", "hello world foo\nsecond line\nthird line\n"},
		{false, "VjgS", "Hello world foo\nsecond line\nthird line\n"},
		{false, "gUiwjj.", "HELLO world foo\nSECOND LINE\nTHIRD line\n"},
		{true, "~", "HELLO WORLD FOO\nSECOND LINE\nthird line\n"},
		{true, "jx`", "hello world foo\nsecond line\nthird line\n"},
		{true, "ww~", "hello WORLD foo\nSECOND LINE\nthird line\n"},
	} {
		e, v := vimOn(text)
		if c.helix {
			v.helix = func() bool { return true }
			v.setMode(vimNormal)
		}
		vimKeys(e, c.keys)
		if got := e.Text(); got != c.want {
			t.Errorf("%v %q:\n got %q\nwant %q", c.helix, c.keys, got, c.want)
		}
	}
	// helix's Alt+` and Alt+~ (Alt+Shift+`)
	e, v := vimOn(text)
	v.helix = func() bool { return true }
	v.setMode(vimNormal)
	e.Navigate(func(b *buffer.Buffer) { b.SetCursor(0, false) })
	if !v.shortcut(&desktop.CustomShortcut{KeyName: fyne.KeyBackTick, Modifier: fyne.KeyModifierAlt}) || !strings.HasPrefix(e.Text(), "HELLO WORLD FOO\n") {
		t.Errorf("Alt+`: %q", e.Text())
	}
	if !v.shortcut(&desktop.CustomShortcut{KeyName: fyne.KeyBackTick, Modifier: fyne.KeyModifierAlt | fyne.KeyModifierShift}) || !strings.HasPrefix(e.Text(), "Hello world foo\n") {
		t.Errorf("Alt+~: %q", e.Text())
	}
}

// The commands on the window's script: the cursor's line, the script's
// names (read once for a revision), Shift+F3 in turn, one undo step each.
func TestCaseCommands(t *testing.T) {
	w := newTestWindow(t, recaseScript)
	e := w.textEditor
	a := caseAt(recaseScript, "ENTERS")
	e.Navigate(func(b *buffer.Buffer) { b.SetCursor(a, false) })
	cmd("edit.caseSentence").run(w)
	want := strings.Replace(recaseScript, "BOB ENTERS AND SEES ANNA. HE WAVES.", "Bob enters and sees Anna. He waves.", 1)
	if e.Text() != want {
		t.Fatalf("Sentence case: %q", e.Text())
	}
	key := w.caseNames.key
	cmd("edit.caseCycle").run(w) // mixed case: lowercase
	cmd("edit.caseCycle").run(w) // lowercase: UPPERCASE
	if e.Text() != recaseScript {
		t.Errorf("Cycle Case twice: %q", e.Text())
	}
	if w.caseNames.key != key {
		t.Error("the script read again for a lowercase or UPPERCASE line")
	}
	cmd("edit.caseCycle").run(w) // capitals: Sentence case
	if e.Text() != want {
		t.Errorf("Cycle Case a third time: %q", e.Text())
	}
	w.textEditor.Undo()
	if e.Text() != recaseScript {
		t.Errorf("undo: %q", e.Text())
	}
}

// A Markdown document's items and headings start their sentences.
func TestRecaseMarkdown(t *testing.T) {
	const doc = "# THE STORY\nANNA WALKS.\n\n- ONE ITEM\n- ANOTHER ITEM\nGOES ON\n"
	got, _ := recaseEdits(doc, [][2]int{{0, len([]rune(doc))}}, caseSentence, caseRead{})
	e := editor.New(doc)
	e.Edit(func(b *buffer.Buffer) {
		for _, ed := range got {
			b.Replace(ed.from, ed.to, ed.text)
		}
	})
	if want := "# The story\nAnna walks.\n\n- One item\n- Another item\ngoes on\n"; e.Text() != want {
		t.Errorf("got %q, want %q", e.Text(), want)
	}
}
