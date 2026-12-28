// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"
	"testing"
)

// hocrLineOf builds one hOCR line of words at a monospace character
// width: each word is text/conf, its box as wide as its letters
// (unless the word carries an explicit letter count: text/conf/letters,
// a reading in a box of another length).
func hocrLineOf(words ...string) string {
	var b strings.Builder
	b.WriteString("<span class='ocr_line' title='bbox 0 0 2000 40'>")
	x := 0
	for i, spec := range words {
		parts := strings.Split(spec, "/")
		text, conf := parts[0], 96
		letters := len([]rune(text))
		if len(parts) > 1 {
			fmt.Sscanf(parts[1], "%d", &conf)
		}
		if len(parts) > 2 {
			fmt.Sscanf(parts[2], "%d", &letters)
		}
		fmt.Fprintf(&b, "<span class='ocrx_word' id='word_1_%d' title='bbox %d 0 %d 32; x_wconf %d'>%s</span> ",
			i+1, x, x+letters*29, conf, text)
		x += letters*29 + 37
	}
	b.WriteString("</span>")
	return b.String()
}

func correctWords(t *testing.T, line string) string {
	t.Helper()
	s := screenplayOCR{english: true}
	h := s.correct(line)
	var words []string
	for _, m := range hocrWordTag.FindAllStringSubmatch(h, -1) {
		words = append(words, m[4])
	}
	return strings.Join(words, " ")
}

// A slugline's dash is one dash however many strokes OCR counted, and
// its time comes from the closed set: a small edit at low confidence,
// or a box that fits another time's length far better than the
// reading's (DAY in a three-letter box read as LATER).
func TestOCRScreenplaySlugline(t *testing.T) {
	for line, want := range map[string]string{
		hocrLineOf("INT.", "OFFICE", "KITCHEN", "—-/61", "DAY"):              "INT. OFFICE KITCHEN - DAY",
		hocrLineOf("INT.", "OFFICE", "-—-/50", "CONTINUOUS"):                 "INT. OFFICE - CONTINUOUS",
		hocrLineOf("INT.", "KITCHEN", "-/61", "LATER/55/3"):                  "INT. KITCHEN - DAY",
		hocrLineOf("INT.", "KITCHEN", "-/61", "LATER"):                       "INT. KITCHEN - LATER",
		hocrLineOf("INT.", "KITCHEN", "-/61", "LATER/96/3"):                  "INT. KITCHEN - LATER",
		hocrLineOf("EXT.", "HOUSE", "-/61", "N1GHT/70"):                      "EXT. HOUSE - NIGHT",
		hocrLineOf("1NT./80", "HOUSE", "-/61", "DAY"):                        "INT. HOUSE - DAY",
		hocrLineOf("INT.", "KITCHEN", "-/61", "LATER", "#3#"):                "INT. KITCHEN - LATER #3#",
		hocrLineOf("INT.", "KITCHEN", "-/61", "MOMENTS", "LATER"):            "INT. KITCHEN - MOMENTS LATER",
		hocrLineOf("She", "said", "it", "was", "—", "later", "that", "day."): "She said it was — later that day.",
		hocrLineOf("ANNA", "(V.O)/80"):                                       "ANNA (V.O.)",
		hocrLineOf("BRAM", "(4@s)/68", "wheels", "past."):                    "BRAM (40s) wheels past.",
		hocrLineOf("SMASH", "CUT", "TO:"):                                    "SMASH CUT TO:",
		hocrLineOf("SMASH/70", "GUT/60", "TO:"):                              "SMASH CUT TO:",
		hocrLineOf("He", "cut", "to", "the", "chase."):                       "He cut to the chase.",
	} {
		if got := correctWords(t, line); got != want {
			t.Errorf("correct %q:\n got %q\nwant %q", line, got, want)
		}
	}
}
