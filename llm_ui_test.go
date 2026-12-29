// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
)

// The pure helpers of llm_ui.go: the ask New from Prompt makes, and the
// cleaning of what comes back. The dialogs themselves need a window and
// a provider, and are exercised by hand.

func TestLLMPromptMessages(t *testing.T) {
	msgs := llmPromptMessages("Feature film", "  A keeper finds a child ashore.  ", "folk horror", "MARA, the keeper")
	if len(msgs) != 2 {
		t.Fatalf("got %d messages, want a system and a user one", len(msgs))
	}
	if msgs[0].Role != "system" || msgs[1].Role != "user" {
		t.Fatalf("roles are %q and %q, want system and user", msgs[0].Role, msgs[1].Role)
	}
	for _, want := range []string{
		"Fountain screenplay text only", "no code fences", "no preamble",
		"title page", "# Act One", "# Act Two", "# Act Three",
		"synopsis is a line starting \"= \"", "first scene is written in full",
		"language of the premise",
	} {
		if !strings.Contains(msgs[0].Content, want) {
			t.Errorf("system message lacks %q:\n%s", want, msgs[0].Content)
		}
	}
	for _, want := range []string{
		"Kind of script: Feature film", "Genre: folk horror",
		"Characters: MARA, the keeper", "Premise:\nA keeper finds a child ashore.",
	} {
		if !strings.Contains(msgs[1].Content, want) {
			t.Errorf("user message lacks %q:\n%s", want, msgs[1].Content)
		}
	}
	if strings.Contains(msgs[1].Content, "  A keeper") {
		t.Errorf("the premise was not trimmed:\n%s", msgs[1].Content)
	}
}

func TestLLMPromptMessagesShapes(t *testing.T) {
	for template, wants := range map[string][]string{
		"Short film":   {"short film", "# Beginning", "# Middle", "# End"},
		"TV teaser":    {"teaser", "# Teaser", "cold open", "cliffhanger"},
		"Stage play":   {"stage play", "## Scene 1", "stage directions", "a stage can hold"},
		"Feature film": {"three acts", "inciting incident", "climax"},
		"":             {"three acts"}, // an unknown shape is asked as a feature
		"opera":        {"three acts"},
	} {
		system := llmPromptMessages(template, "A premise.", "", "")[0].Content
		for _, want := range wants {
			if !strings.Contains(system, want) {
				t.Errorf("%q: system message lacks %q", template, want)
			}
		}
	}
}

func TestLLMPromptMessagesUnspecified(t *testing.T) {
	user := llmPromptMessages("Short film", "A premise.", " ", "")[1].Content
	if !strings.Contains(user, "choose the genre the premise asks for") {
		t.Errorf("an empty genre is not said to be the model's to choose:\n%s", user)
	}
	if !strings.Contains(user, "invent the few people the story needs") {
		t.Errorf("empty characters are not said to be the model's to invent:\n%s", user)
	}
}

func TestLLMCleanFountain(t *testing.T) {
	script := "Title: The Keeper\nCredit: Written by\nAuthor: Your Name\n\n# Act One\n\n= Mara finds the child.\n\nINT. LIGHTHOUSE - NIGHT\n\nMARA stares.\n"
	for name, in := range map[string]string{
		"as it is":             script,
		"fenced":               "```fountain\n" + script + "```\n",
		"fenced with preamble": "Here is your outline and first scene:\n\n```\n" + script + "```\n\nLet me know if you want more!\n",
		"unclosed fence":       "```fountain\n" + script,
		"plain preamble":       "Sure! Here is a starting point.\n\n" + script,
		"label preamble":       "Fountain outline:\n" + script,
		"sign-off":             script + "\nI hope this helps you get started.\n",
		"crlf":                 strings.ReplaceAll(script, "\n", "\r\n"),
		"blank edges":          "\n\n" + script + "\n\n",
	} {
		if got := llmCleanFountain(in); got != script {
			t.Errorf("%s:\ngot  %q\nwant %q", name, got, script)
		}
	}
}

func TestLLMCleanFountainKeepsTheScript(t *testing.T) {
	// a script that starts straight into action, or with a section, is
	// its own first line: the preamble stripper must not eat it
	for _, in := range []string{
		"A lighthouse at dawn. Gulls cry over black water.\n\nMARA\nWho is there?\n",
		"# Act One\n\n= It begins.\n",
		".A BARE STAGE - NIGHT\n\nA single chair.\n",
		"This is a house that has forgotten its people.\n\nINT. HOUSE - DAY\n",
	} {
		if got := llmCleanFountain(in); got != in {
			t.Errorf("got %q, want the script kept as %q", got, in)
		}
	}
}

func TestLLMCleanFountainFencesAndBold(t *testing.T) {
	in := "```\n# Act One\n\n= It begins.\n```\n\n```\n**INT. HOUSE - DAY**\n\nQuiet.\n```\n"
	want := "# Act One\n\n= It begins.\n\nINT. HOUSE - DAY\n\nQuiet.\n"
	if got := llmCleanFountain(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// bold that is not Fountain under it stays
	if got := llmCleanFountain("**Mara** enters, dripping.\n"); got != "**Mara** enters, dripping.\n" {
		t.Errorf("bold action was changed: %q", got)
	}
}

func TestLLMCleanFountainEmpty(t *testing.T) {
	for _, in := range []string{"", "  \n\n", "```\n```\n", "Here is your script:\n"} {
		if got := llmCleanFountain(in); got != "" {
			t.Errorf("%q cleaned to %q, want empty", in, got)
		}
	}
}

func TestLLMGhostIndex(t *testing.T) {
	for value, want := range map[string]int{
		"off": 0, "eager": 1, "subtle": 2,
		"Eager": 1, " subtle ": 2, "": 1, "sometimes": 1,
	} {
		if got := llmGhostIndex(value); got != want {
			t.Errorf("llmGhostIndex(%q) = %d, want %d", value, got, want)
		}
	}
	if len(llmGhostOptions) != len(llmGhostValues) {
		t.Errorf("%d ghost options for %d values", len(llmGhostOptions), len(llmGhostValues))
	}
}

func TestLLMProviderLabel(t *testing.T) {
	if got := llmProviderLabel(llmPreset{Name: "Ollama", Local: true}); !strings.Contains(got, "Ollama") || !strings.Contains(got, "stays on this machine") {
		t.Errorf("a local provider is not labelled as staying: %q", got)
	}
	if got := llmProviderLabel(llmPreset{Name: "OpenAI"}); got != "OpenAI" {
		t.Errorf("an online provider's label is %q, want its name", got)
	}
}
