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

// A half-written word whose written form carries punctuation
// completes to the word's rest, not a slice through the quote;
// case folding that changes rune counts (İ) neither garbles
// nor panics (Agy, 642b955).
func TestMarkovHalfWordPunctuationAndFolding(t *testing.T) {
	text := strings.Repeat(`She opens the "door" and waits by the lamp in silence. `+
		`He opens the "door" and waits by the window in silence. `, 4)
	got := markovContinuation(text, "She opens the do", 6)
	if !strings.HasPrefix(got, "or") || strings.HasPrefix(got, "oor") {
		t.Errorf("quoted partial got %q, want or… (door)", got)
	}
	if rest, ok := markovRemainder(`"door"`, "do"); !ok || rest != "or" {
		t.Errorf("remainder = %q, %v; want or, true", rest, ok)
	}
	if rest, ok := markovRemainder("İstanbul", "i"); !ok || rest != "stanbul" {
		t.Errorf("İ remainder = %q, %v; want stanbul, true", rest, ok)
	}
	if _, ok := markovRemainder("İstanbul", "i̇s"); ok {
		t.Error("partial longer in runes than the folding should not match")
	}
	if _, ok := markovRemainder("door", "doorway"); ok {
		t.Error("partial longer than the word should not match")
	}
}

// Sentence starters stay out mid-sentence, even after the
// first suggested word; after a sentence ends they may come.
func TestMarkovSentenceStartersGated(t *testing.T) {
	// dawn ends its line with no full stop: the next sentence's
	// starter must not follow it mid-thought, even though it is
	// not the first suggested word
	text := strings.Repeat("The keeper waits by the lamp in the quiet house\n"+
		"Mara opens the door and smiles at dawn\n", 6)
	got := markovContinuation(text, "Mara opens the door and smiles", 8)
	if !strings.Contains(got, "dawn") {
		t.Fatalf("got %q, want dawn", got)
	}
	if strings.Contains(got, "keeper") {
		t.Errorf("starter leaked after dawn: %q", got)
	}
	// after a full stop in the prefix, a starter is welcome
	text = strings.Repeat("The keeper waits. The keeper watches. "+
		"Mara opens the door and smiles at dawn. ", 4)
	got = markovContinuation(text, "It rained hard. ", 8)
	if !strings.Contains(got, "keeper") {
		t.Errorf("after sentence end got %q, want a keeper sentence", got)
	}
}

// The trained table is cached by (seed, text, kind): the same
// document reuses it, a changed one retrains.
func TestMarkovTableCached(t *testing.T) {
	text := strings.Repeat("The keeper opens the door and waits by the lamp. ", 4)
	a := markovTableFor("", text, "")
	b := markovTableFor("", text, "")
	if a != b {
		t.Error("same document retrained")
	}
	if c := markovTableFor("", text+" The rain falls.", ""); c == a {
		t.Error("changed document reused the table")
	}
	if d := markovTableFor("", text, "dialogue"); d == a {
		t.Error("different kind reused the table")
	}
}
