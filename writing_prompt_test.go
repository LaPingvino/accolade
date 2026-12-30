// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"math/rand/v2"
	"strings"
	"testing"
	"unicode"
)

// Writing prompts composed from parts (writing_prompt.go): the
// pools are wide and without repeats, every template's slots are
// known and filled, rerolling one part keeps the rest, a seed
// file's slot sections and templates join in, and no reroll
// gives the same line twice running.

func seedPromptRand(t *testing.T, seed int64) {
	t.Helper()
	old := writingPromptIntN
	writingPromptIntN = rand.New(rand.NewPCG(uint64(seed), 0)).IntN
	t.Cleanup(func() { writingPromptIntN = old })
}

func TestWritingPromptPools(t *testing.T) {
	for _, pool := range []struct {
		name string
		frag []string
		min  int
	}{
		{"characters", writingPromptCharacters, 36},
		{"settings", writingPromptSettings, 28},
		{"complications", writingPromptComplications, 32},
		{"objects", writingPromptObjects, 28},
		{"tones", writingPromptTones, 14},
		{"templates", writingPromptTemplates, 12},
		{"whole lines", writingPromptLines, 36},
	} {
		if len(pool.frag) < pool.min {
			t.Errorf("%s pool %d fragments, want at least %d", pool.name, len(pool.frag), pool.min)
		}
		seen := map[string]bool{}
		for _, f := range pool.frag {
			if strings.TrimSpace(f) == "" {
				t.Errorf("%s pool has an empty fragment", pool.name)
			}
			if seen[f] {
				t.Errorf("%s pool repeats %q", pool.name, f)
			}
			seen[f] = true
		}
	}
	// every template uses at least two known slots, and every
	// slot is used by some template
	slots := []string{"character", "character2", "setting", "complication", "object", "tone"}
	used := map[string]bool{}
	for _, tmpl := range writingPromptTemplates {
		n := 0
		for _, slot := range slots {
			p := writingPromptParts{template: tmpl}
			if p.uses(slot) {
				n++
				used[slot] = true
			}
		}
		if n < 2 {
			t.Errorf("template %q uses %d slots, want at least 2", tmpl, n)
		}
		if strings.Count(tmpl, "{") != strings.Count(tmpl, "}") {
			t.Errorf("template %q has unbalanced slots", tmpl)
		}
	}
	for _, slot := range slots {
		if !used[slot] {
			t.Errorf("no template uses {%s}", slot)
		}
	}
}

func TestWritingPromptComposed(t *testing.T) {
	seedPromptRand(t, 42)
	seen := map[string]bool{}
	composed := 0
	last := ""
	for i := 0; i < 600; i++ {
		parts, line, ok := randomWritingPromptParts(nil, last)
		if line == "" || line == last {
			t.Fatalf("draw %d = %q after %q", i, line, last)
		}
		if strings.ContainsAny(line, "{}") {
			t.Fatalf("draw %d left a slot unfilled: %q", i, line)
		}
		if r := []rune(line)[0]; !unicode.IsUpper(r) {
			t.Fatalf("draw %d does not start capitalised: %q", i, line)
		}
		if ok {
			composed++
			if parts.line() != line {
				t.Fatalf("parts line %q, drawn %q", parts.line(), line)
			}
			if parts.character == parts.character2 {
				t.Fatalf("draw %d: same character twice %q", i, parts.character)
			}
		}
		seen[line] = true
		last = line
	}
	if composed < 300 {
		t.Errorf("only %d of 600 prompts composed, want most", composed)
	}
	// composed draws are nearly all distinct; the whole-line
	// quarter comes from 40 lines and repeats by design
	if len(seen) < 450 {
		t.Errorf("600 draws gave %d distinct lines, want 450+", len(seen))
	}
}

func TestWritingPromptRerollPart(t *testing.T) {
	seedPromptRand(t, 7)
	// a template using every slot, so every part can reroll
	parts := writingPromptParts{
		template:     "{Tone}: {character} and {character2} {setting}, but {complication}, and {object} changes everything.",
		character:    writingPromptCharacters[0],
		character2:   writingPromptCharacters[1],
		setting:      writingPromptSettings[0],
		complication: writingPromptComplications[0],
		object:       writingPromptObjects[0],
		tone:         writingPromptTones[0],
	}
	get := func(p writingPromptParts, slot string) string {
		switch slot {
		case "character":
			return p.character
		case "setting":
			return p.setting
		case "complication":
			return p.complication
		case "object":
			return p.object
		case "tone":
			return p.tone
		}
		return ""
	}
	for _, slot := range []string{"character", "setting", "complication", "object", "tone"} {
		for i := 0; i < 25; i++ {
			before := parts
			line := parts.rerollPart(nil, slot)
			if get(parts, slot) == get(before, slot) {
				t.Fatalf("reroll %s kept %q", slot, get(parts, slot))
			}
			for _, other := range []string{"character", "setting", "complication", "object", "tone"} {
				if other != slot && get(parts, other) != get(before, other) {
					t.Fatalf("reroll %s also changed %s", slot, other)
				}
			}
			if parts.template != before.template || line != parts.line() || line == before.line() {
				t.Fatalf("reroll %s: line %q", slot, line)
			}
		}
	}
}

func TestWritingPromptSeedSlots(t *testing.T) {
	seedPromptRand(t, 99)
	seed := []llmSeedPrompt{
		{Title: "Characters", Text: "- a beekeeper from my own village\n- a cartographer of imaginary islands\n"},
		{Title: "Settings", Text: "in a harbour I know well\n"},
		{Title: "Twists", Text: "the tide comes in twice a day, then three times\n"},
		{Title: "Objects", Text: "a tin of buttons from a coat nobody wears\n"},
		{Title: "Tones", Text: "a story told over coffee\n"},
		{Title: "Mine", Text: "My own whole prompt line.\nMore."},
		{Title: "Shapes", Text: "{Character} {setting} must choose between {object} and the truth, because {complication}.\n"},
	}
	pools := writingPromptPools(seed)
	if len(pools.whole) != 1 || pools.whole[0] != "My own whole prompt line." {
		t.Errorf("seed whole lines %q", pools.whole)
	}
	// the writer's fragments are in their pools, weighted
	count := func(pool []string, frag string) int {
		n := 0
		for _, f := range pool {
			if f == frag {
				n++
			}
		}
		return n
	}
	if n := count(pools.characters, "a beekeeper from my own village"); n != writingPromptSeedWeight {
		t.Errorf("seed character weighted %d, want %d", n, writingPromptSeedWeight)
	}
	if n := count(pools.complications, "the tide comes in twice a day, then three times"); n == 0 {
		t.Error("seed twist not in complications")
	}
	// and they actually come up, whole line and template too
	var sawSeedChar, sawWhole, sawTemplate bool
	last := ""
	for i := 0; i < 400 && !(sawSeedChar && sawWhole && sawTemplate); i++ {
		parts, line, ok := randomWritingPromptParts(seed, last)
		last = line
		if strings.Contains(line, "{}") || strings.Contains(line, "{") {
			t.Fatalf("seed draw left a slot: %q", line)
		}
		if ok && (parts.character == "a beekeeper from my own village" ||
			parts.character == "a cartographer of imaginary islands") {
			sawSeedChar = true
		}
		if line == "My own whole prompt line." {
			sawWhole = true
		}
		if ok && strings.Contains(parts.template, "must choose between") {
			sawTemplate = true
		}
	}
	if !sawSeedChar || !sawWhole || !sawTemplate {
		t.Errorf("seed draws: character %v whole %v template %v", sawSeedChar, sawWhole, sawTemplate)
	}
	// rerolling a part can land on the writer's own fragment
	parts := writingPromptParts{
		template: "{Character} {setting}.", character: writingPromptCharacters[0],
		setting: writingPromptSettings[0],
	}
	saw := false
	for i := 0; i < 200 && !saw; i++ {
		parts.rerollPart(seed, "character")
		saw = strings.Contains(parts.character, "my own village") ||
			strings.Contains(parts.character, "imaginary islands")
	}
	if !saw {
		t.Error("part reroll never landed on a seed character")
	}
}

// The landing page claims more than 9 million built-in writing
// prompts, before any bring-your-own-AI help: the whole lines
// plus every template's slot combinations (character2 is never
// character again). If the pools shrink, this fails before the
// claim does.
func TestWritingPromptCountClaim(t *testing.T) {
	pools := map[string]int{
		"character":    len(writingPromptCharacters),
		"setting":      len(writingPromptSettings),
		"complication": len(writingPromptComplications),
		"object":       len(writingPromptObjects),
		"tone":         len(writingPromptTones),
	}
	total := len(writingPromptLines)
	for _, tmpl := range writingPromptTemplates {
		n := 1
		for slot, size := range pools {
			if strings.Contains(tmpl, "{"+slot+"}") ||
				strings.Contains(tmpl, "{"+strings.ToUpper(slot[:1])+slot[1:]+"}") {
				n *= size
			}
		}
		if strings.Contains(tmpl, "{character2}") || strings.Contains(tmpl, "{Character2}") {
			n *= pools["character"] - 1
		}
		total += n
	}
	if total <= 9_000_000 {
		t.Errorf("built-in writing prompts %d, landing page claims more than 9 million", total)
	}
	t.Logf("built-in writing prompts: %d", total)
}
