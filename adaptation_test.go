// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"
	"testing"
)

// The cut: entries are read leniently: on the key's line or below it,
// quoted or bare, as a list, with (n); other sections of the block stay
// as they are when the entries are written again.
func TestCutEntries(t *testing.T) {
	inside := strings.Join([]string{
		"characters: ANNA = Anna, Annie",
		`cut: "The rain kept falling." (2), "She opened the door"`,
		`  - “A list item of its own”`,
		"  and another",
		"",
		"places: the house = INT. HOUSE",
	}, "\n")
	cuts := parseCuts(inside)
	var got []string
	for _, c := range cuts {
		got = append(got, c.String())
	}
	want := []string{`"The rain kept falling." (2)`, `"She opened the door"`, `"A list item of its own"`, `"and another"`}
	if !slices.Equal(got, want) {
		t.Fatalf("cuts %q\nwant %q", got, want)
	}
	// written again: one per line, where the section was, the rest kept
	out := withCuts(inside, cuts[:2])
	wantOut := "characters: ANNA = Anna, Annie\ncut:\n  \"The rain kept falling.\" (2)\n  \"She opened the door\"\nplaces: the house = INT. HOUSE"
	if out != wantOut {
		t.Errorf("written:\n%s\nwant\n%s", out, wantOut)
	}
	if again := parseCuts(out); len(again) != 2 || again[0].Nth != 2 || again[1].Quote != "She opened the door" {
		t.Errorf("read again: %+v", again)
	}
	// no cuts and nothing else: no block
	if out := withCuts("cut:\n  \"x y\"\n", nil); out != "" {
		t.Errorf("empty: %q", out)
	}
	// a block without cut: gets the section at its end
	if out := withCuts("characters: ANNA = Anna", cuts[1:2]); out != "characters: ANNA = Anna\ncut:\n  \"She opened the door\"" {
		t.Errorf("added: %q", out)
	}
}

// The block goes after the script, before the source and notes blocks;
// each block is found whatever the order, and links are not looked for
// in it.
func TestAdaptationBlockPlace(t *testing.T) {
	script := "INT. HOUSE - NIGHT\n\nRain. [[from: \"The rain kept falling.\"]]\n\n/* Source\n# Story\n\nThe rain kept falling.\n*/\n\n/* Notes\nkeep\n*/\n"
	inside := "cut:\n  \"[[from: \\\"x\\\"]] y\""
	start, end, block := withAdaptationBlock(script, inside)
	r := []rune(script)
	with := string(r[:start]) + block + string(r[end:])
	want := "INT. HOUSE - NIGHT\n\nRain. [[from: \"The rain kept falling.\"]]\n\n/* Adaptation\n" + inside + "\n*/\n\n/* Source\n# Story\n\nThe rain kept falling.\n*/\n\n/* Notes\nkeep\n*/\n"
	if with != want {
		t.Fatalf("with the block:\n%s\nwant\n%s", with, want)
	}
	if got, ok := adaptationBlock(with); !ok || got != inside {
		t.Errorf("block %q %v", got, ok)
	}
	if _, _, md, ok := sourceBlock(with); !ok || md != "# Story\n\nThe rain kept falling.\n" {
		t.Errorf("source beside it: %q %v", md, ok)
	}
	if n := notesOf(with); n != "keep" {
		t.Errorf("notes: %q", n)
	}
	if l := parseLinks(with); len(l) != 1 {
		t.Errorf("links: %+v", l)
	}
	if b := bodyEnd(with); string([]rune(with)[:b]) != "INT. HOUSE - NIGHT\n\nRain. [[from: \"The rain kept falling.\"]]" {
		t.Errorf("body: %q", string([]rune(with)[:b]))
	}
	// the other order: the source first
	other := "Rain.\n\n/* Source\nThe rain.\n*/\n\n/* Adaptation\ncut:\n  \"The rain\"\n*/\n"
	if a, ok := adaptationBlock(other); !ok || a != "cut:\n  \"The rain\"" {
		t.Errorf("after the source: %q", a)
	}
	if _, _, md, ok := sourceBlock(other); !ok || md != "The rain.\n" {
		t.Errorf("source before it: %q", md)
	}
	// taken out again: the script as it was
	s2, e2, b2 := withAdaptationBlock(with, "")
	if back := string([]rune(with)[:s2]) + b2 + string([]rune(with)[e2:]); back != script {
		t.Errorf("taken out:\n%q", back)
	}
	// at the very end, without other blocks
	s3, e3, b3 := withAdaptationBlock("Rain.\n", "cut:\n  \"x\"")
	if got := "Rain.\n"[:s3] + b3 + "Rain.\n"[e3:]; got != "Rain.\n\n/* Adaptation\ncut:\n  \"x\"\n*/\n" {
		t.Errorf("at the end: %q", got)
	}
}
