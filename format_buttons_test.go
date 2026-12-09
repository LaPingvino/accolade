// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
	isyntax "github.com/LaPingvino/inquire/syntax"
	"github.com/LaPingvino/lexington/syntax"
)

// A format's buttons insert a paragraph of their own, numbered.
func TestInsertButton(t *testing.T) {
	comic := formatButtons("comic")
	page, panel := comic[0], comic[1]
	b := buffer.New("")
	insertButton(b, page)
	insertButton(b, panel)
	b.Insert("Rain.")
	insertButton(b, panel)
	insertButton(b, page)
	insertButton(b, panel)
	want := ".PAGE ONE\n\nPanel 1. Rain.\n\nPanel 2. What the panel shows.\n\n===\n\n.PAGE TWO\n\nPanel 1. What the panel shows."
	if b.Text() != want {
		t.Errorf("got %q\nwant %q", b.Text(), want)
	}
	if got := b.SelectedText(); got != "What the panel shows." {
		t.Errorf("selected %q, want the sample", got)
	}
}

// A button's {:sample} goes in selected to type over (the button shows
// what goes after its marks), the number before it still counted; an
// Insert without one (one's own format, one a script carries) goes in as
// it always did, the cursor after it.
func TestInsertButtonSample(t *testing.T) {
	b := buffer.New("ANNA\nHi.\n")
	b.SetCursor(b.Len(), false)
	insertButton(b, formatButton{Insert: "BEGIN MONTAGE:\n\n{:Shots.}\n\nEND MONTAGE."})
	if want := "ANNA\nHi.\n\nBEGIN MONTAGE:\n\nShots.\n\nEND MONTAGE."; b.Text() != want {
		t.Errorf("got %q", b.Text())
	}
	if got := b.SelectedText(); got != "Shots." {
		t.Errorf("selected %q", got)
	}
	b.Undo()
	if b.Text() != "ANNA\nHi.\n" {
		t.Errorf("one undo left %q", b.Text())
	}
	b = buffer.New("> 1. OPENING <")
	b.SetCursor(b.Len(), false)
	insertButton(b, formatButton{Insert: "> {n}. {:SONG} <"})
	if want := "> 1. OPENING <\n\n> 2. SONG <"; b.Text() != want || b.SelectedText() != "SONG" {
		t.Errorf("numbered: %q, selected %q", b.Text(), b.SelectedText())
	}
	b = buffer.New("")
	insertButton(b, formatButton{Insert: "SUPER: "})
	if b.Text() != "SUPER: " || b.HasSelection() || b.Cursor() != 7 {
		t.Errorf("no sample: %q, cursor %d", b.Text(), b.Cursor())
	}
}

// Series acts as Lexington's example has them; a song counts songs, not
// every transition.
func TestInsertButtonSeries(t *testing.T) {
	series := formatButtons("series")
	p := buttonPlace{buttons: series}
	b := buffer.New("")
	insertButtonAt(b, series[2], p) // Act
	insertButtonAt(b, series[3], p) // End of Act
	insertButtonAt(b, series[2], p)
	if want := "# ACT ONE\n\n>ACT ONE<\n\n>END OF ACT ONE<\n\n===\n\n# ACT TWO\n\n>ACT TWO<"; b.Text() != want {
		t.Errorf("got %q", b.Text())
	}
	musical := formatButtons("musical")
	b = buffer.New("> 1. OPENING <\n\n> BLACKOUT.")
	b.SetCursor(b.Len(), false)
	insertButton(b, musical[1])
	if want := "> 1. OPENING <\n\n> BLACKOUT.\n\n> 2. SONG TITLE <"; b.Text() != want {
		t.Errorf("got %q", b.Text())
	}
}

// Lyrics go on the next line, under the singer.
func TestInsertLyrics(t *testing.T) {
	lyrics := formatButtons("musical")[2]
	b := buffer.New("ANNA")
	b.SetCursor(b.Len(), false)
	insertButton(b, lyrics)
	b.Insert("Who took the biscuit?")
	insertButton(b, lyrics)
	if want := "ANNA\n~Who took the biscuit?\n~A line of the song"; b.Text() != want || b.SelectedText() != "A line of the song" {
		t.Errorf("got %q", b.Text())
	}
}

// End of Act numbers the act the cursor is in, not the next one (the
// tester's steps: an End of Act before any act, then Act, then End of
// Act on its title): ONE before any act too.
func TestEndOfActNumbersItsAct(t *testing.T) {
	series := formatButtons("series")
	act, end := series[2], series[3]
	p := buttonPlace{buttons: series}
	b := buffer.New("")
	insertButtonAt(b, end, p)
	if want := ">END OF ACT ONE<\n\n==="; b.Text() != want {
		t.Errorf("no act yet: %q", b.Text())
	}
	b.SetCursor(b.Len(), false)
	insertButtonAt(b, act, p)
	b.SetCursor(b.LineEnd(6), false) // on >ACT ONE<
	if b.Line(6) != ">ACT ONE<" {
		t.Fatalf("line 6 is %q", b.Line(6))
	}
	insertButtonAt(b, end, p)
	b.SetCursor(b.Len(), false)
	insertButtonAt(b, act, p)
	want := ">END OF ACT ONE<\n\n===\n\n# ACT ONE\n\n>ACT ONE<\n\n>END OF ACT ONE<\n\n===\n\n# ACT TWO\n\n>ACT TWO<"
	if b.Text() != want {
		t.Errorf("got %q\nwant %q", b.Text(), want)
	}
	b.SetCursor(b.Len(), false) // in act two
	insertButtonAt(b, end, p)
	if !strings.HasSuffix(b.Text(), ">ACT TWO<\n\n>END OF ACT TWO<\n\n===") {
		t.Errorf("act two's end: %q", b.Text())
	}
}

// With the cursor on a scene heading (at its start, or anywhere on it),
// Cold Open, Act, End of Act and Tag go in before the scene, not inside
// it under its heading; Intercut, which follows a scene, after it.
func TestInsertButtonBeforeScene(t *testing.T) {
	w := newTestWindow(t, "")
	w.language = "nl"
	w.settings.SetString("script-format", "series")
	defer w.settings.SetString("script-format", "default")
	p := w.buttonPlace()
	series := p.buttons
	heading := "BIN. ATELIER VAN REMBRANDT, SINT ANTHONIESBREESTRAAT - DAG"
	text := heading + "\n\nAmsterdam, 1642."
	for _, at := range []int{0, 5} {
		b := buffer.New(text)
		b.SetCursor(at, false)
		insertButtonAt(b, series[0], p) // Cold Open
		if want := "# KOUDE OPENING\n\n>KOUDE OPENING<\n\n" + text; b.Text() != want {
			t.Errorf("cursor at %d: %q", at, b.Text())
		}
		if line, _ := b.Position(b.Cursor()); line != 2 {
			t.Errorf("the cursor on line %d, not after the title", line)
		}
	}
	b := buffer.New("Title: De Nachtwacht\n\n" + text)
	b.SetCursor(len([]rune("Title: De Nachtwacht\n\n")), false)
	insertButtonAt(b, series[2], p) // Act
	if want := "Title: De Nachtwacht\n\n# BEDRIJF EEN\n\n>BEDRIJF EEN<\n\n" + text; b.Text() != want {
		t.Errorf("act: %q", b.Text())
	}
	b = buffer.New("INT. KITCHEN - DAY\n\nRain.\nEXT. ROOF - DAY") // no blank line before it
	b.SetCursor(b.LineStart(3), false)
	w.language = "en"
	p = w.buttonPlace()
	insertButtonAt(b, series[4], p) // Tag
	if want := "INT. KITCHEN - DAY\n\nRain.\n\n# TAG\n\n>TAG<\n\nEXT. ROOF - DAY"; b.Text() != want {
		t.Errorf("tag: %q", b.Text())
	}
	b = buffer.New("INT. KITCHEN - DAY\n\nRain.")
	insertButtonAt(b, series[5], p) // Intercut: after
	if want := "INT. KITCHEN - DAY\n\n> INTERCUT WITH:\n\nRain."; b.Text() != want {
		t.Errorf("intercut: %q", b.Text())
	}
}

// The titles are in the script's language (not the interface's), their
// numbers in its words; acts written in another language count too. A
// format without a script language's words (a comic) stays as it is.
func TestInsertButtonLanguage(t *testing.T) {
	series := formatButtons("series")
	act, end := series[2], series[3]
	for _, c := range []struct{ lang, act, end, cold, tag string }{
		{"en", "ACT ONE", "END OF ACT ONE", "COLD OPEN", "TAG"},
		{"nl", "BEDRIJF EEN", "EINDE BEDRIJF EEN", "KOUDE OPENING", "EPILOOG"},
		{"de", "AKT EINS", "ENDE AKT EINS", "COLD OPEN", "EPILOG"},
		{"de-CH", "AKT EINS", "ENDE AKT EINS", "COLD OPEN", "EPILOG"},
		{"fr", "ACTE UN", "FIN DE L'ACTE UN", "PRÉ-GÉNÉRIQUE", "ÉPILOGUE"},
		{"es", "ACTO UNO", "FIN DEL ACTO UNO", "APERTURA EN FRÍO", "EPÍLOGO"},
		{"pt-BR", "ATO UM", "FIM DO ATO UM", "ABERTURA A FRIO", "EPÍLOGO"},
		{"eo", "AKTO UNU", "FINO DE AKTO UNU", "MALVARMA MALFERMO", "EPILOGO"},
		{"ru", "ACT ONE", "END OF ACT ONE", "COLD OPEN", "TAG"}, // none here: English
	} {
		p := buttonPlace{lang: c.lang, buttons: series}
		b := buffer.New("")
		for _, fb := range []formatButton{series[0], act, end, series[4]} {
			insertButtonAt(b, fb, p)
		}
		want := "# " + c.cold + "\n\n>" + c.cold + "<\n\n# " + c.act + "\n\n>" + c.act + "<\n\n>" + c.end + "<\n\n===\n\n# " + c.tag + "\n\n>" + c.tag + "<"
		if b.Text() != want {
			t.Errorf("%s: %q\nwant %q", c.lang, b.Text(), want)
		}
	}
	// the Dutch script with an English act in it already: the next is two
	p := buttonPlace{lang: "nl", buttons: series}
	b := buffer.New("# ACT ONE\n\n>ACT ONE<")
	b.SetCursor(b.Len(), false)
	insertButtonAt(b, end, p)
	insertButtonAt(b, act, p)
	if want := "# ACT ONE\n\n>ACT ONE<\n\n>EINDE BEDRIJF EEN<\n\n===\n\n# BEDRIJF TWEE\n\n>BEDRIJF TWEE<"; b.Text() != want {
		t.Errorf("mixed: %q", b.Text())
	}
	if got := numberWordIn("eo", 12); got != "DEK DU" {
		t.Errorf("Esperanto's twelve: %q", got)
	}
	if !numbered(" DEK DU<") || !numbered(" DIX-SEPT<") || numbered("E UN") {
		t.Error("number words of two not read as numbers, or ACTE as ACT and a number")
	}
	comic := formatButtons("comic")
	b = buffer.New("")
	insertButtonAt(b, comic[0], buttonPlace{lang: "nl", buttons: comic})
	if !strings.HasPrefix(b.Text(), ".PAGE ONE") {
		t.Errorf("a comic in Dutch: %q", b.Text())
	}
}

// Main Titles goes in centred, before a scene as an act does; Intercut
// is a transition (forced), each read so.
func TestMainTitlesIntercut(t *testing.T) {
	series := formatButtons("series")
	p := buttonPlace{lang: "en", buttons: series}
	b := buffer.New("")
	insertButtonAt(b, series[1], p)
	b.Insert("\n\nINT. KITCHEN - DAY\n\nANNA\nHello?")
	b.SetCursor(b.Len(), false)
	insertButtonAt(b, series[5], p)
	lines := strings.Split(b.Text(), "\n")
	kinds := syntax.ClassifyIn(lines, sceneStarts("en"), dialectForStarts(sceneStarts("en")))
	for i, want := range map[int]isyntax.Kind{0: syntax.Centered, 2: syntax.SceneHeading, 7: syntax.Transition} {
		if kinds[i] != want {
			t.Errorf("line %d %q reads as %v, want %v", i, lines[i], kinds[i], want)
		}
	}
}

// The series' centred lines print bold and underlined, and the editor
// shows them so; the screenplay's do not.
func TestSeriesTitlesUnderlined(t *testing.T) {
	set := machineLex().formatElements("series")
	if got := strings.ToUpper(set.Get("center").Style); got != "BU" {
		t.Errorf("the series' centred style %q", got)
	}
	if set.Get("center").Align != "C" {
		t.Error("the series' centred lines not centred")
	}
	ts := editorStyles(set)(syntax.Centered)
	if !ts.Bold || !ts.Underline {
		t.Errorf("the editor's %+v", ts)
	}
	if ts := editorStyles(machineLex().formatElements("default"))(syntax.Centered); ts.Underline || ts.Bold {
		t.Errorf("the screenplay's centred %+v", ts)
	}
	if ts := editorStyles(set)(isyntax.Action); ts.Underline {
		t.Error("action underlined")
	}
}

// The command palette finds the format's buttons by name and keywords:
// "cold" Cold Open, "act break" Act and End of Act, each "Insert … (TV
// series)", and running one inserts it.
func TestPaletteFormatBlocks(t *testing.T) {
	w := newTestWindow(t, "")
	w.settings.SetString("script-format", "series")
	defer w.settings.SetString("script-format", "default")
	entries := w.paletteEntries(w.cmdEnv())
	first := func(q string) []string {
		var out []string
		for _, e := range paletteMatches(entries, q) {
			out = append(out, e.label)
		}
		return out[:min(3, len(out))]
	}
	if got := first("cold"); len(got) == 0 || got[0] != "Insert Cold Open (TV series)" {
		t.Errorf("cold: %q", got)
	}
	got := first("act break")
	if len(got) < 2 || !slices.Contains(got[:2], "Insert Act (TV series)") || !slices.Contains(got[:2], "Insert End of Act (TV series)") {
		t.Errorf("act break: %q", got)
	}
	for _, e := range paletteMatches(entries, "insert act") {
		if e.label == "Insert Act (TV series)" {
			w.runByName(e.c, e.action)
			break
		}
	}
	if !strings.Contains(w.textEditor.Text(), ">ACT ONE<") {
		t.Errorf("not inserted: %q", w.textEditor.Text())
	}
	w.settings.SetString("script-format", "default")
	for _, e := range w.paletteEntries(w.cmdEnv()) {
		if strings.Contains(e.label, "(TV series)") {
			t.Errorf("a screenplay's palette has %s", e.label)
		}
	}
}
