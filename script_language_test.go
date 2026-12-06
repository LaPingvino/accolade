// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
)

func TestChangedLine(t *testing.T) {
	for _, c := range []struct {
		line, from, to string
		how            languageChange
		want           string
	}{
		{"INT. KITCHEN - DAY", "en", "nl", translateHeadings, "BIN. KITCHEN - DAY"},
		{"I/E CAR - DAY", "en", "nl", translateHeadings, "BIN./BUI. CAR - DAY"},
		{"EKST. ĜARDENO - NOKTO", "eo", "en", translateHeadings, "EXT. ĜARDENO - NOKTO"},
		{"INT. КУХНЯ", "en", "ru", translateHeadings, "ИНТ. КУХНЯ"},
		{"EST. CITY - DAY", "en", "de", translateHeadings, "ETABL. CITY - DAY"},
		{"EST. CITY - DAY", "en", "nl", translateHeadings, "BUI. CITY - DAY"},  // no word for it: outside
		{"EST. CITY - DAY", "en", "ja", translateHeadings, ".EST. CITY - DAY"}, // no words at all: dotted
		{"EST. GIARDINO", "it", "en", translateHeadings, "EXT. GIARDINO"},
		{"EN. KUIRO - TAGO", "eo", "en", fountainForm, ".EN. KUIRO - TAGO"},
		{".EN. KUIRO - TAGO", "en", "eo", fountainForm, "EN. KUIRO - TAGO"},
		{"INT. KITCHEN", "en", "de", fountainForm, "INT. KITCHEN"}, // German knows it
		{"EN. KUIRO", "eo", "en", markLanguage, "EN. KUIRO"},
		{"...and so on", "en", "eo", fountainForm, "...and so on"},
		{"He goes in.", "en", "nl", translateHeadings, "He goes in."},
	} {
		var words map[string]string
		if c.how == translateHeadings {
			words = map[string]string{}
			for _, p := range machineLex().ProposedWords(c.line, c.from, c.to) {
				words[p.Word] = p.Proposed
			}
		}
		if got, _, _ := machineLex().changedLine(c.line, c.from, c.to, c.how, words); got != c.want {
			t.Errorf("%q %s->%s (%d): got %q, want %q", c.line, c.from, c.to, c.how, got, c.want)
		}
	}
}

func TestProposedWords(t *testing.T) {
	text := "Title: X\n\nINT. ROOM - DAY\n\nHe waits.\n\nEXT. ROAD - NIGHT\n\nINT. HALL\n\nEST. CITY - DAY\n"
	props := machineLex().ProposedWords(text, "en", "nl")
	want := []rules.WordProposal{{Word: "INT", Count: 2, Proposed: "BIN."}, {Word: "EXT", Count: 1, Proposed: "BUI."}, {Word: "EST", Count: 1, Proposed: "BUI."}}
	if len(props) != len(want) {
		t.Fatalf("got %v, want %v", props, want)
	}
	for i := range want {
		if props[i] != want[i] {
			t.Errorf("%d: got %v, want %v", i, props[i], want[i])
		}
	}
	// the writer's choice: EST. typed as OPEN., INT. cleared
	words := map[string]string{"INT": "", "EXT": "BUI.", "EST": "OPEN."}
	// something uncommon typed: it goes in with a dot, a heading anyway
	if got, _, _ := machineLex().changedLine("EXT. GARDEN", "en", "nl", translateHeadings, map[string]string{"EXT": "TUIN."}); got != ".TUIN. GARDEN" {
		t.Errorf("uncommon word: got %q", got)
	}
	for line, want := range map[string]string{
		"INT. ROOM - DAY": ".INT. ROOM - DAY", // kept, dotted: no heading in Dutch
		"EST. CITY - DAY": "OPEN. CITY - DAY",
		"EXT. ROAD":       "BUI. ROAD",
	} {
		if got, _, _ := machineLex().changedLine(line, "en", "nl", translateHeadings, words); got != want {
			t.Errorf("%q: got %q, want %q", line, got, want)
		}
	}
	if changed, kept, _ := machineLex().headingChanges(text, "en", "nl", translateHeadings, words); changed != 4 || kept != 2 {
		t.Errorf("got %d changed, %d kept; want 4, 2", changed, kept)
	}
}

func TestWithLanguageName(t *testing.T) {
	for _, c := range []struct{ path, lang, want string }{
		{"/s/scene.eo.fountain", "nl", "/s/scene.nl.fountain"},
		{"/s/scene.fountain", "eo", "/s/scene.eo.fountain"},
		{"/s/scene.eo.fountain", "en", "/s/scene.fountain"},
		{"/s/scene.fountain", "en", "/s/scene.fountain"},
		{"/s/my.script.fountain", "nl", "/s/my.script.nl.fountain"},
		{"scene", "eo", "scene.eo"},
	} {
		if got := withLanguageName(c.path, c.lang); got != c.want {
			t.Errorf("%s %s: got %s, want %s", c.path, c.lang, got, c.want)
		}
	}
}

func TestLanguageLabels(t *testing.T) {
	for l := range rules.DefaultConf().Languages { // Lexington's own: tests add others
		if languageLabel(l) == l {
			t.Errorf("%s has no name", l)
		}
	}
	if got := languageLabel("tok"); got != "toki pona (tok)" {
		t.Errorf("tok: %q", got)
	}
}

func TestSceneStartsKeepTheDot(t *testing.T) {
	starts := sceneStarts("eo")
	if isSceneHeadingIn("En la domo li dormas.", starts) {
		t.Error("En la domo... is a heading in Esperanto")
	}
	if !isSceneHeadingIn("EN. KUIRO - TAGO", starts) {
		t.Error("EN. KUIRO is no heading in Esperanto")
	}
}

func TestActionLinesKeepAction(t *testing.T) {
	text := "EXT./INT. CAR - DAY\n\nEne de la aŭto li dormas.\n\nINT. ROOM\n\nEk al la laboro!\nEne de tio, nenio.\n"
	out, headings, _, actions := machineLex().changedLines(strings.Split(text, "\n"), "en", "eo", translateHeadings,
		map[string]string{"EXT./INT": "EKST./EN.", "INT": "EN."})
	// (ENE and EK start a heading only with their dot, since Lexington
	// 1.67.3: these lines need no "!")
	want := "EKST./EN. CAR - DAY\n\nEne de la aŭto li dormas.\n\nEN. ROOM\n\nEk al la laboro!\nEne de tio, nenio.\n"
	if got := strings.Join(out, "\n"); got != want || headings != 2 || actions != 0 {
		t.Errorf("got %d headings, %d actions:\n%s\nwant:\n%s", headings, actions, got, want)
	}
	// back to English: nothing to take off either
	// marking changes nothing: the text is read as written
	if marked, _, _, n := machineLex().changedLines(out, "eo", "en", markLanguage, nil); strings.Join(marked, "\n") != strings.Join(out, "\n") || n != 0 {
		t.Errorf("marking changed %d lines", n)
	}
	back, _, _, actions := machineLex().changedLines(out, "eo", "en", fountainForm, nil)
	if got := strings.Join(back, "\n"); !strings.Contains(got, "\n\nEne de la aŭto") || !strings.Contains(got, "\n\nEk al la laboro!") || actions != 0 {
		t.Errorf("back, %d actions:\n%s", actions, got)
	}
	// read back through the parser, in each language, the action lines
	// are action and the headings headings: no "!" was needed because
	// none is read as a heading, not because the lines went unchecked
	readsAs := func(text, lang string) map[string]string {
		types := map[string]string{}
		for _, l := range fountain.ParseLinesIn(lexSettings.Language(lang), strings.NewReader(text)) {
			if l.Type != lex.TypeEmpty {
				types[strings.TrimSpace(l.Contents)] = l.Type
			}
		}
		return types
	}
	for _, c := range []struct{ text, lang string }{{strings.Join(out, "\n"), "eo"}, {strings.Join(back, "\n"), "en"}} {
		types := readsAs(c.text, c.lang)
		for _, line := range []string{"Ene de la aŭto li dormas.", "Ek al la laboro!", "Ene de tio, nenio."} {
			if types[line] != lex.TypeAction {
				t.Errorf("%s: %q reads as %q, not action:\n%s", c.lang, line, types[line], c.text)
			}
		}
		headings := 0
		for _, typ := range types {
			if typ == lex.TypeScene {
				headings++
			}
		}
		if headings != 2 {
			t.Errorf("%s: %d headings read back, want 2:\n%s", c.lang, headings, c.text)
		}
	}
	// a ! that is there for another reason stays
	if got := machineLex().ActionLine("!SHOUTING IN CAPS", "eo", "en"); got != "!SHOUTING IN CAPS" {
		t.Errorf("other !: %q", got)
	}
}
