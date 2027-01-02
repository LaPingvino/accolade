// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
)

func TestTrimBookFrontMatter(t *testing.T) {
	prose := strings.Repeat("The preface talks about the film at length here.\n", 30)
	book := "Title: i a a\nContact: SERALD\n\nCONTENTS\n\nPREFACE\n\n" + prose +
		"CAST\n\nFADE IN:\n\nINT. HOUSE - DAY\n\nBOB\nHello.\n"
	got := trimBookFrontMatter(book)
	// Preserved in the boneyard, not dropped; the script follows it.
	if !strings.HasPrefix(got, "/*") || !strings.Contains(got, "PREFACE") ||
		!strings.HasSuffix(got, "*/\n\nFADE IN:\n\nINT. HOUSE - DAY\n\nBOB\nHello.\n") {
		t.Fatalf("front matter not boneyarded before the script: %q", got[:min(len(got), 80)])
	}

	// A sane title page is kept over the trimmed book.
	titled := "Title: Three Comrades\nAuthor: F. Scott Fitzgerald\n\nCONTENTS\n\nPREFACE\n\n" + prose +
		"FADE IN:\n\nINT. HOUSE - DAY\n"
	got = trimBookFrontMatter(titled)
	if !strings.HasPrefix(got, "Title: Three Comrades\nAuthor: F. Scott Fitzgerald\n\n/*") ||
		!strings.HasSuffix(got, "*/\n\nFADE IN:\n\nINT. HOUSE - DAY\n") {
		t.Fatalf("sane title page not kept over boneyard: %q", got[:min(len(got), 80)])
	}

	// A script's own title page and cast list are not book front
	// matter: no markers, short run, untouched.
	script := "Title: Alien\nAuthor: Dan O'Bannon\n\nCAST\n\nRIPLEY\nDALLAS\n\nFADE IN:\n\nINT. SHIP - DAY\n"
	if got := trimBookFrontMatter(script); got != script {
		t.Fatal("ordinary script title page was trimmed")
	}

	// One marker over a short run is not enough either.
	thin := "CONTENTS\n\n" + strings.Repeat("A line of something.\n", 25) + "FADE IN:\n"
	if got := trimBookFrontMatter(thin); got != thin {
		t.Fatal("single marker, short run was trimmed")
	}

	// No FADE IN: the first slugline starts the script.
	noFade := "CONTENTS\n\nCOPYRIGHT\n\n" + prose + "EXT. ROAD - DAY\n\nA car.\n"
	if got := trimBookFrontMatter(noFade); !strings.HasSuffix(got, "*/\n\nEXT. ROAD - DAY\n\nA car.\n") {
		t.Fatalf("slugline start not used: %q", got[:min(len(got), 60)])
	}

	front := "CONTENTS\n\nPREFACE\n\n" + prose
	for name, script := range map[string]string{
		// A transition other than FADE IN opens it.
		"transition": "CUT TO:\n\nINT. HOUSE - DAY\n\nBOB\nHello there.\n",
		// A numbered shooting-script slugline opens it.
		"numbered slugline": "1. INT. HOUSE - DAY\n\nBOB\nHello there.\n\nANN\nHello yourself.\n",
		// No slugline at all: a dialogue cluster opens it.
		"dialogue": "BOB\nHello there, Ann.\n\nANN\nHello yourself, Bob.\n\nBOB\nShall we go?\n",
		// An act heading over a slugline opens it.
		"act": "ACT ONE\n\nEXT. ROAD - DAY\n\nBOB\nHello there.\n",
		// A non-English slugline opens it (Dutch BIN./BUI.).
		"dutch slugline": "BIN. HUIS - DAG\n\nBOB\nHallo daar.\n\nANN\nHallo zelf.\n",
	} {
		if got := trimBookFrontMatter(front + script); !strings.HasSuffix(got, "*/\n\n"+script) {
			t.Errorf("%s: script start not found after boneyard, starts %q", name, got[:min(len(got), 60)])
		}
	}

	// A quoted excerpt in the preface is not the script: book
	// markers resume after it, so the real start wins.
	excerpt := front + "INT. HOUSE - DAY\n\nBOB\nHello there.\n\nANN\nHello yourself.\n\n" +
		"EDITORIAL NOTE\n\n" + prose + "EXT. ROAD - DAY\n\nA car.\n"
	if got := trimBookFrontMatter(excerpt); !strings.HasSuffix(got, "*/\n\nEXT. ROAD - DAY\n\nA car.\n") {
		t.Fatalf("preface excerpt taken as script start: %q", got[:min(len(got), 60)])
	}

	// A cast list after the preface is not dialogue: names over
	// names, then the slugline starts the script.
	cast := front + "CAST\n\nBOB\nANN\n\nINT. HOUSE - DAY\n\nBOB\nHello there.\n"
	if got := trimBookFrontMatter(cast); !strings.HasSuffix(got, "*/\n\nINT. HOUSE - DAY\n\nBOB\nHello there.\n") {
		t.Fatalf("cast list taken as dialogue start: %q", got[:min(len(got), 60)])
	}

	// Fields are parsed from the front matter first: a contents
	// byline and a copyright line give title, author and copyright
	// even when the cover's own fields are OCR garbage.
	fields := "Title: i a a\n\nCONTENTS\n\nThree Comrades, A Screenplay by F Scott Fitzgerald\n\n" +
		"COPYRIGHT\n\nCopyright (c) 1937 by F. Scott Fitzgerald\n\nPREFACE\n\n" + prose +
		"FADE IN:\n\nINT. HOUSE - DAY\n"
	got = trimBookFrontMatter(fields)
	for _, want := range []string{
		"Title: Three Comrades\n", "Author: F Scott Fitzgerald\n",
		"Copyright: (c) 1937 by F. Scott Fitzgerald\n",
	} {
		if !strings.Contains(got[:strings.Index(got, "/*")], want) {
			t.Errorf("field %q not parsed before boneyard: %q", want, got[:min(len(got), 160)])
		}
	}

	// Unicode: Arabic markers and a dialogue opening in a script
	// without capitals; title/author keys in Arabic too.
	arabic := "العنوان: ثلاثة رفاق\nتأليف: سكوت فيتزجيرالد\n\nالمحتويات\n\nالمقدمة\n\n" +
		strings.Repeat("يتحدث التمهيد عن الفيلم مطولا هنا.\n", 30) +
		"بوب\nمرحبا بك يا آن.\n\nآن\nمرحبا بك يا بوب.\n\nبوب\nهل نذهب الآن؟\n"
	got = trimBookFrontMatter(arabic)
	if !strings.HasPrefix(got, "Title: ثلاثة رفاق\nAuthor: سكوت فيتزجيرالد\n\n/*") ||
		!strings.Contains(got, "*/\n\nبوب\nمرحبا بك يا آن.\n") {
		t.Fatalf("arabic front matter not handled: %q", got[:min(len(got), 200)])
	}

	// Accent-folded markers and a CJK title value.
	cjk := "Title: パリ症候群\n\nPREFACIO\n\nINDICE\n\n" + prose +
		"INT. HOUSE - DAY\n\nBOB\nHello there.\n\nANN\nHello yourself.\n"
	got = trimBookFrontMatter(cjk)
	if !strings.HasPrefix(got, "Title: パリ症候群\n\n/*") {
		t.Fatalf("cjk title / folded markers not handled: %q", got[:min(len(got), 120)])
	}

	// A boneyard mark inside the front matter cannot end the
	// boneyard early.
	marked := front + "A note */ here.\n\nFADE IN:\n\nINT. HOUSE - DAY\n"
	got = trimBookFrontMatter(marked)
	if strings.Count(got, "*/") != 1 || !strings.HasSuffix(got, "*/\n\nFADE IN:\n\nINT. HOUSE - DAY\n") {
		t.Fatalf("inner boneyard mark not escaped: %q", got[max(0, len(got)-120):])
	}
}

func TestOpeningTransitionColonIsVital(t *testing.T) {
	for _, tc := range []struct {
		line string
		want bool
	}{
		{"CUT TO:", true},
		{"CUT TO：", true}, // fullwidth colon counts
		{"DISSOLVE TO:", true},
		// The colon is what makes it a transition: prose that
		// merely ends in the word "to" is not one, however
		// foldLine folds it.
		{"AND THEN HE RETURNS TO", false},
		{"HE RETURNS TO", false},
		// Word boundary too: PHOTO: ends in TO: but not " TO:".
		{"PHOTO:", false},
		{"PHOTO", false},
		// Hebrew end " ל:" keeps its colon.
		{"חתוך ל:", true},
		{"חתוך ל", false},
		// Hindi ends are colonless by design (" टू") and the
		// colon form (" टू:") both count.
		{"कट टू", true},
		{"कट टू:", true},
	} {
		if got := isOpeningTransition(tc.line); got != tc.want {
			t.Errorf("isOpeningTransition(%q) = %v, want %v", tc.line, got, tc.want)
		}
	}

	// Integration: a preface prose line ending in "to" must not
	// open the script; the boneyard ends at the real FADE IN:.
	prose := strings.Repeat("The preface talks about the film at length here.\n", 30)
	book := "CONTENTS\n\nPREFACE\n\n" + prose +
		"And so the story returns to\n\nFADE IN:\n\nINT. HOUSE - DAY\n\nBOB\nHello.\n"
	got := trimBookFrontMatter(book)
	if !strings.HasSuffix(got, "*/\n\nFADE IN:\n\nINT. HOUSE - DAY\n\nBOB\nHello.\n") ||
		!strings.Contains(got, "returns to") ||
		strings.Index(got, "returns to") > strings.Index(got, "*/") {
		t.Fatalf("prose ending in 'to' opened the script: %q", got[max(0, len(got)-160):])
	}

	// foldLine's other routes keep stripping the colon:
	// markers and field keys with a trailing colon still match.
	if bookMarker("PREFACE:") == "" || bookMarker("PREFACE：") == "" {
		t.Fatal("bookMarker no longer matches PREFACE: / PREFACE：")
	}
	fields := parseFrontMatterFields([]string{"Title: Three Comrades", "Author: F. Scott Fitzgerald"})
	joined := strings.Join(fields, "\n")
	if !strings.Contains(joined, "Title: Three Comrades") ||
		!strings.Contains(joined, "Author: F. Scott Fitzgerald") {
		t.Fatalf("field keys with colon no longer parse: %q", joined)
	}
}
