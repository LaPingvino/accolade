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
		wconf := fmt.Sprintf("; x_wconf %d", conf)
		if conf < 0 {
			wconf = ""
		}
		fmt.Fprintf(&b, "<span class='ocrx_word' id='word_1_%d' title='bbox %d 0 %d 32%s'>%s</span> ",
			i+1, x, x+letters*29, wconf, text)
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
		hocrLineOf("SMASH/70", "CUTT/60", "TO:"):                             "SMASH CUT TO:",
		hocrLineOf("He", "cut", "to", "the", "chase."):                       "He cut to the chase.",
		// Agy's review: edits out of document order, and twice on
		// one word, must not corrupt the hOCR
		hocrLineOf("INT.", "ANNA", "(V.O)/80", "--/60", "DAY"): "INT. ANNA (V.O.) - DAY",
		hocrLineOf("INT.", "ROOM", "(4@s)/68", "-/61", "DAY"):  "INT. ROOM (40s) - DAY",
		hocrLineOf("INT.", "KITCHEN", "-/61", "LATER./55/3"):   "INT. KITCHEN - DAY",
		// width alone chooses only a length one time has
		hocrLineOf("INT.", "KITCHEN", "-/61", "NIGHT/55/4"): "INT. KITCHEN - NIGHT",
		hocrLineOf("INT.", "KITCHEN", "-/61", "XXXX/55/4"):  "INT. KITCHEN - XXXX",
		hocrLineOf("INT.", "KITCHEN", "-/61", "DAY/55/10"):  "INT. KITCHEN - CONTINUOUS",
		// l for I, alone and combined with the missing dot
		hocrLineOf("lNT.", "HOUSE", "-/61", "DAY"):    "INT. HOUSE - DAY",
		hocrLineOf("lNT/80", "HOUSE", "--/60", "DAY"): "INT. HOUSE - DAY",
		// multi-dash: every dash a dash, time after the last one,
		// the sub-location left alone
		hocrLineOf("INT.", "HOUSE", "-/61", "DESK", "--/60", "DAY"):     "INT. HOUSE - DESK - DAY",
		hocrLineOf("INT.", "HOUSE", "--/60", "LAWN", "-—-/50", "NIGHT"): "INT. HOUSE - LAWN - NIGHT",
		// fuzzy caps: unlisted transitions stand, a tie stands,
		// no confidence means no speculative correction
		hocrLineOf("PAN/70", "TO:"):                    "PAN TO:",
		hocrLineOf("SPIN/70", "TO:"):                   "SPIN TO:",
		hocrLineOf("TIME/70", "CUT", "TO:"):            "TIME CUT TO:",
		hocrLineOf("SMASH", "GUT/60", "TO:"):           "SMASH GUT TO:",
		hocrLineOf("SMASH", "CUTT/-1", "TO:"):          "SMASH CUTT TO:",
		hocrLineOf("EXT.", "HOUSE", "-/61", "NIGT/-1"): "EXT. HOUSE - NIGT",
		hocrLineOf("EXT.", "HOUSE", "-/61", "NIGT/70"): "EXT. HOUSE - NIGHT",
		// charWidth from confident words only: here the misread
		// word would be the only measure, so width says nothing
		hocrLineOf("INT.", "A", "-/61", "LATER/55/3"): "INT. A - LATER",
		// a left-margin scene number in the same line
		hocrLineOf("1", "INT.", "KITCHEN", "--/60", "DAY", "1"): "1 INT. KITCHEN - DAY 1",
		hocrLineOf("#2#", "lNT.", "KITCHEN", "-/61", "DAY"):     "#2# INT. KITCHEN - DAY",
	} {
		if got := correctWords(t, line); got != want {
			t.Errorf("correct %q:\n got %q\nwant %q", line, got, want)
		}
	}
}
