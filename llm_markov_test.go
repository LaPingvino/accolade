// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
)

// The rest of the sentence decides, not its first word: "opens the"
// goes to the door even though "the keeper" more often closes.
func TestMarkovConditionsOnRestOfSentence(t *testing.T) {
	text := strings.Repeat("The keeper closes the window at dusk. The keeper closes the gate at dusk. "+
		"After supper the keeper opens the door for Mara. ", 3)
	got := markovContinuation(text, "After supper the keeper opens the", 6)
	if !strings.Contains(got, "door") {
		t.Errorf("got %q, want the door (conditioned on opens)", got)
	}
	// a half-written word completes from what precedes it
	got = markovContinuation(text, "After supper the keeper opens the do", 6)
	if !strings.HasPrefix(got, "or") {
		t.Errorf("partial got %q, want or… (door)", got)
	}
	// case and punctuation of the prefix do not lose the context
	got = markovContinuation(text, "after supper, the keeper opens the", 6)
	if !strings.Contains(got, "door") {
		t.Errorf("punctuated got %q, want the door", got)
	}
}

// Dialogue learns from dialogue, action from action: the same words
// continue differently in each element.
func TestMarkovElementKind(t *testing.T) {
	text := strings.Repeat("INT. BARN - DAY\n\nMara opens the door and waits by the lamp.\n\n"+
		"MARA\nI opens the window when the rain comes in.\n\n", 4)
	if got := markovContinuationIn("", text, "MARA\n", "I opens the", "dialogue", 6); !strings.Contains(got, "window") {
		t.Errorf("dialogue got %q, want window", got)
	}
	if got := markovContinuationIn("", text, "", "Mara opens the", "action", 6); !strings.Contains(got, "door") {
		t.Errorf("action got %q, want door", got)
	}
}

// The writing before the line conditions a new sentence: after the
// lamp is lit, "The" continues as it did there, not as the document's
// commonest sentence start.
func TestMarkovPrecedingContext(t *testing.T) {
	text := strings.Repeat("The rain falls on the roof all night long. "+
		"Mara lit the lamp. The flame steadied and the room warmed. ", 4)
	got := markovContinuationIn("", text, "Mara lit the lamp.\n", "The", "action", 6)
	if !strings.Contains(got, "flame") {
		t.Errorf("got %q, want the flame (conditioned on the lamp)", got)
	}
	// unknown context: no suggestion beats a random first word
	if got := markovContinuation(text, "Zanzibar quantum flux", 6); got != "" {
		t.Errorf("unknown got %q, want nothing", got)
	}
}
