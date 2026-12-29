// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// The adaptation context (llm_adapt.go): the linked passage and the
// notes, bounded, and only sent when the writer turned it on.
func TestLLMAdaptationPrep(t *testing.T) {
	passages := []passage{
		{Plain: "Mara opened the door to the garden."},
		{Plain: "The rain had stopped."},
		{Plain: "Jon was waiting by the gate."},
	}
	prep := llmAdaptationPrep(passages, []srcSpan{{First: 0, Last: 1}}, "characters: MARA = Mara, Miss Kovač")
	for _, want := range []string{"Adaptation context", "Mara opened the door", "The rain had stopped.",
		"Adaptation notes", "MARA = Mara"} {
		if !strings.Contains(prep, want) {
			t.Errorf("prep misses %q:\n%s", want, prep)
		}
	}
	if strings.Contains(prep, "Jon was waiting") {
		t.Errorf("unlinked passage sent:\n%s", prep)
	}
	if got := llmAdaptationPrep(nil, nil, ""); got != "" {
		t.Errorf("empty prep %q", got)
	}
	// bounded: a long passage and long notes are cut, and say so
	long := []passage{{Plain: strings.Repeat("word ", 1000)}}
	prep = llmAdaptationPrep(long, []srcSpan{{First: 0, Last: 0}}, strings.Repeat("note ", 1000))
	if n := utf8.RuneCountInString(prep); n > adaptPassageRunes+adaptNotesRunes+400 {
		t.Errorf("prep is %d runes, over its bounds", n)
	}
	if !strings.Contains(prep, "…") {
		t.Errorf("a cut prep does not say so:\n%s", prep)
	}
}

// The notes as kept in the document: a screenplay's Adaptation and
// Characters blocks, a Markdown document's Characters comment.
func TestLLMAdaptNotes(t *testing.T) {
	script := "INT. KITCHEN - DAY\n\nMARA\nI never said.\n\n/* Adaptation\ncharacters: MARA = Mara\nplaces: the house = INT. KOVAČ HOUSE\n*/\n"
	if notes := llmAdaptNotes(script, false); !strings.Contains(notes, "MARA = Mara") ||
		!strings.Contains(notes, "KOVAČ HOUSE") {
		t.Errorf("script notes %q", notes)
	}
	doc := "# The Harbour\n\nMara walked.\n\n<!-- Characters\nMARA: dry, short sentences, never explains herself.\n-->\n"
	if notes := llmAdaptNotes(doc, true); !strings.Contains(notes, "dry, short sentences") {
		t.Errorf("markdown notes %q", notes)
	}
	if notes := llmAdaptNotes("# Title\n\nJust prose.\n", true); notes != "" {
		t.Errorf("notes from nothing %q", notes)
	}
}

// Ghost text sends the adaptation context only when it is turned
// on, and the ask tells the model to follow the source.
func TestLLMGhostAdaptationContext(t *testing.T) {
	holdUI(t)
	for _, on := range []bool{false, true} {
		g, _, fake := newGhost(t, ghostScript, llmConfig{Enabled: true, Ghost: "eager", Model: "m", Adaptation: on})
		g.adaptFn = func(text string, cursor int) string {
			return llmAdaptationPrep([]passage{{Plain: "Mara never said that, and Jon knew it."}},
				[]srcSpan{{First: 0, Last: 0}}, "MARA: dry, short sentences.")
		}
		g.changed()
		fake.fire(0)
		waitFor(t, "the suggestion", g.visible)
		fake.mu.Lock()
		msgs := fake.msgs
		fake.mu.Unlock()
		sent := strings.Contains(msgs[1].Content, "Mara never said that, and Jon knew it.")
		if sent != on {
			t.Errorf("adaptation on=%v: passage sent=%v\n%s", on, sent, msgs[1].Content)
		}
		if on && !strings.Contains(msgs[0].Content, "adaptation context") {
			t.Errorf("system does not mention the adaptation context:\n%s", msgs[0].Content)
		}
	}
}

// New from Prompt in a Markdown document asks for Markdown and
// cleans the answer as Markdown.
func TestLLMMarkdownPrompt(t *testing.T) {
	for _, template := range llmMarkdownTemplates {
		msgs := llmMarkdownPromptMessages(template, "A keeper finds a child ashore.", "", "")
		if !strings.Contains(msgs[0].Content, "Markdown text only") ||
			!strings.Contains(msgs[1].Content, "Kind of piece: "+template) {
			t.Errorf("%s: messages %+v", template, msgs)
		}
	}
	doc := "# The Harbour\n\n## Outline\n\n- Mara finds the child.\n"
	if got := llmCleanMarkdown("Here is your outline:\n\n```markdown\n" + doc + "```\n\nLet me know if you want more."); got != doc {
		t.Errorf("cleaned %q, want %q", got, doc)
	}
	if got := llmCleanMarkdown("  \n"); got != "" {
		t.Errorf("cleaned nothing to %q", got)
	}
	if got := llmPromptTemplates(true); len(got) != len(llmMarkdownTemplates) {
		t.Errorf("markdown templates %v", got)
	}
}
