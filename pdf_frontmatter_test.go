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
	if !strings.HasPrefix(got, "FADE IN:") {
		t.Fatalf("book front matter not trimmed, starts %q", got[:min(len(got), 60)])
	}
	if strings.Contains(got, "PREFACE") || strings.Contains(got, "SERALD") {
		t.Fatal("front matter survived the trim")
	}

	// A sane title page is kept over the trimmed book.
	titled := "Title: Three Comrades\nAuthor: F. Scott Fitzgerald\n\nCONTENTS\n\nPREFACE\n\n" + prose +
		"FADE IN:\n\nINT. HOUSE - DAY\n"
	got = trimBookFrontMatter(titled)
	if !strings.HasPrefix(got, "Title: Three Comrades\nAuthor: F. Scott Fitzgerald\n\nFADE IN:") {
		t.Fatalf("sane title page not kept: %q", got[:min(len(got), 80)])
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
	if got := trimBookFrontMatter(noFade); !strings.HasPrefix(got, "EXT. ROAD") {
		t.Fatalf("slugline start not used: %q", got[:min(len(got), 60)])
	}
}
