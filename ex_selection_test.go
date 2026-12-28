// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// After '<,'> (a visual or multiple selection's ':'), completion
// offers the commands that apply to the selection, not only the line
// commands: the case commands, emphasis, Fix Lines, an element, a tag.
func TestExCompleteAfterRange(t *testing.T) {
	ctx := exCtx{env: cmdEnv{}}
	names := func(line string) []string {
		var out []string
		for _, c := range exCommands().complete(ctx, line).choices {
			out = append(out, strings.TrimSpace(c.text))
		}
		return out
	}
	for _, want := range []string{
		"uppercase", "lowercase", "sentence-case", "title-case", "cycle-case",
		"bold", "italic", "underline", "fix-lines-like-this", "element", "tag",
		"global", "join", // the line commands, as before
	} {
		if got := names("'<,'>" + want[:3]); !slices.Contains(got, want) {
			t.Errorf("'<,'>%s completes %v, want %q among them", want[:3], got, want)
		}
	}
	// and not the commands a selection means nothing to
	for _, not := range []string{"write", "quit", "export"} {
		if got := names("'<,'>" + not); slices.Contains(got, not) {
			t.Errorf("'<,'>%s completes %v", not, got)
		}
	}
}

// Emphasis and direction act on every selection there is, and on the
// selected lines, not only the primary selection and the cursor's line.
func TestEmphasisAndDirectionSelections(t *testing.T) {
	e := editor.New("one two\nthree four\n")
	e.Navigate(func(b *buffer.Buffer) {
		b.SetSpans([]buffer.Span{{Anchor: 0, Cursor: 3}, {Anchor: 8, Cursor: 13}})
	})
	toggleEmphasis(e, "**")
	if got, want := e.Text(), "**one** two\n**three** four\n"; got != want {
		t.Errorf("bold at both selections: %q, want %q", got, want)
	}
	toggleEmphasis(e, "**") // and off again, at both
	if got, want := e.Text(), "one two\nthree four\n"; got != want {
		t.Errorf("unbold at both selections: %q, want %q", got, want)
	}
	e = editor.New("one\ntwo\nthree\n")
	e.Navigate(func(b *buffer.Buffer) { b.Select(0, 7) }) // lines one and two
	toggleDirection(e)
	if !strings.Contains(e.Text(), "one") || e.Text() == "one\ntwo\nthree\n" {
		t.Errorf("direction: %q", e.Text())
	}
	lines := strings.Split(e.Text(), "\n")
	if lines[2] != "three" || lines[0] == "one" || lines[1] == "two" {
		t.Errorf("direction on the selected lines only: %q", e.Text())
	}
}

// Fix Lines opened with a selection applies its rule within the
// selected lines only; without one, to the whole script as before.
func TestFixLinesWithinSelection(t *testing.T) {
	w := fixWindow(t, "Scene 4")
	// select the Scene 4 block alone (its heading and Rain.)
	text := w.textEditor.Text()
	from := strings.Index(text, "Scene 4")
	to := strings.Index(text, "13.")
	w.textEditor.Navigate(func(b *buffer.Buffer) { b.Select(from, to) })
	m := newFixModel(w)
	m.keep = false
	if _, ok := m.apply(); !ok {
		t.Fatal("apply refused")
	}
	got := w.textEditor.Text()
	if !strings.Contains(got, "EXT. YARD #4#") {
		t.Errorf("the selected Scene 4 not fixed: %q", got)
	}
	if !strings.Contains(got, "Scene 3 - int. kitchen, morning") || !strings.Contains(got, "Scene 5 - on the roof & elsewhere") {
		t.Errorf("lines outside the selection were fixed too: %q", got)
	}
}
