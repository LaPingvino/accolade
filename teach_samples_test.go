// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// An element key on an empty line writes the element's shape with a
// sample selected to type over (Joop: the interface teaches by what it
// writes), one undo step; a line with text is made the element as before.
func TestElementSampleOnEmptyLine(t *testing.T) {
	const script = "INT. BARN - DAY\n\nRain.\n\n"
	for _, c := range []struct{ el, line, sel string }{
		{elementScene, "INT. PLACE - DAY", "PLACE - DAY"},
		{elementParenthetical, "(quietly)", "quietly"},
		{elementTransition, "> CUT TO:", "CUT TO:"},
		{elementCentered, "> THE END <", "THE END"},
		{elementLyrics, "~A line of the song", "A line of the song"},
	} {
		w := newTestWindow(t, script)
		w.textEditor.SetCursorOffset(len([]rune(script)))
		markLineElement(w, c.el)
		if got := w.textEditor.Text(); got != script+c.line {
			t.Errorf("%s: %q, want the line %q", c.el, got, c.line)
		}
		if got := w.textEditor.SelectedText(); got != c.sel {
			t.Errorf("%s: selected %q, want %q", c.el, got, c.sel)
		}
		w.textEditor.Undo()
		if got := w.textEditor.Text(); got != script {
			t.Errorf("%s: one undo left %q", c.el, got)
		}
	}
	// a line with words: made the element, no sample
	w := newTestWindow(t, script+"the end")
	w.textEditor.SetCursorOffset(len([]rune(script)) + 3)
	markLineElement(w, elementCentered)
	if got := w.textEditor.Text(); got != script+"> the end <" || w.textEditor.SelectedText() != "" {
		t.Errorf("a line with text: %q, selected %q", got, w.textEditor.SelectedText())
	}
}

// Typing over the heading sample gives a heading, and Enter after it the
// flow's blank line and action, as a heading typed out.
func TestElementSampleTypedOver(t *testing.T) {
	const script = "INT. BARN - DAY\n\nRain.\n\n"
	w := flowWindow(t, script)
	markLineElement(w, elementScene)
	typeKeys(t, w, "KITCHEN - NIGHT\nShe waits.")
	want := script + "INT. KITCHEN - NIGHT\n\nShe waits."
	if got := w.textEditor.Text(); got != want {
		t.Errorf("typed over: %q, want %q", got, want)
	}
}

// In vim's normal mode typing does not replace a selection: no sample.
func TestElementSampleNotInVimNormal(t *testing.T) {
	const script = "Rain.\n\n"
	w := newTestWindow(t, script)
	w.textEditor.Edit(func(b *buffer.Buffer) { b.SetCursor(b.Len(), false) })
	if w.vim == nil {
		t.Skip("no vim")
	}
	on := w.vim.on
	w.vim.on = func() bool { return true }
	defer func() { w.vim.on = on }()
	w.vim.mode = vimNormal
	markLineElement(w, elementParenthetical)
	if got := w.textEditor.Text(); strings.Contains(got, "quietly") {
		t.Errorf("a sample in normal mode: %q", got)
	}
}

// The outline with nothing to list says what puts something there, in
// the text's own terms; the filter's empty list says it is the filter.
func TestOutlineEmptyState(t *testing.T) {
	w := newTestWindow(t, "Title: X\n\nJust some action.\n")
	o := w.outlinePane()
	o.refresh()
	if !o.empty.Visible() || !strings.Contains(o.empty.Text, "INT. PLACE - DAY") || !strings.Contains(o.empty.Text, "# Act One") {
		t.Errorf("empty script: shown %v, %q", o.empty.Visible(), o.empty.Text)
	}
	w.textEditor.SetText("INT. BARN - DAY\n\nRain.\n")
	o.refresh()
	if o.empty.Visible() {
		t.Errorf("a scene, still the hint %q", o.empty.Text)
	}
	o.filter.SetText("zzz")
	if !o.empty.Visible() || !strings.Contains(o.empty.Text, "filter") {
		t.Errorf("filtered out: shown %v, %q", o.empty.Visible(), o.empty.Text)
	}
}

// The cards with no scene say how one comes: New scene, or a heading typed.
func TestCardsEmptyHint(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	w.textEditor.SetText("# ACT ONE\n\n= Where it starts.\n")
	w.toggleCards()
	if h := w.cards.hint.Text; !strings.Contains(h, "No scenes yet") || !strings.Contains(h, "INT. PLACE - DAY") {
		t.Errorf("no scenes: hint %q", h)
	}
	w.textEditor.SetText("INT. BARN - DAY\n\nRain.\n")
	w.cards.update(w.textEditor.Text())
	if h := w.cards.hint.Text; strings.Contains(h, "No scenes yet") {
		t.Errorf("a scene: hint %q", h)
	}
}
