// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"testing"
)

// ownSpeechSample has a speech and its translation side by side (BIZIMA
// and BIZIMA ^: one speech), a dual dialogue of two (ANNA and BEN ^: two
// speeches) and a cue marked (TRANSLATION) (none of its own).
const ownSpeechSample = "INT. CAFÉ - DAY\n\n" +
	"BIZIMA\n(in Esperanto)\nBonvenon al la kafejo.\n\n" + // lines 2-4
	"BIZIMA ^\n(in English)\nWelcome to the café.\n\n" + // lines 6-8
	"ANNA\nTea?\n\n" + // 10-11
	"BEN ^\nCoffee.\n\n" + // 13-14
	"ANNA\nGood.\n\n" + // 16-17
	"ANNA (TRANSLATION)\nBone.\n" // 19-20

// Lexington 1.72's lex.OwnSpeech: a same-name pair of dual dialogue is
// one speech in the counts, the Characters tab's, Details' and the
// sides' order, and in the Table Read; a pair of two names is two, and
// a (TRANSLATION) cue counts as none.
func TestOwnSpeechCounts(t *testing.T) {
	m := screenplayChars(ownSpeechSample, nil)
	speeches := map[string]int{}
	cues := map[string]int{}
	words := map[string]int{}
	for _, c := range m.chars {
		speeches[c.Key], cues[c.Key], words[c.Key] = c.Speeches, len(c.Cues), c.Words
	}
	if speeches["BIZIMA"] != 1 || speeches["ANNA"] != 2 || speeches["BEN"] != 1 {
		t.Errorf("characters' speeches %v, want BIZIMA 1, ANNA 2, BEN 1", speeches)
	}
	// the translation's cue is the character's still (a rename renames it)
	if cues["BIZIMA"] != 2 || cues["ANNA"] != 3 {
		t.Errorf("characters' cues %v, want BIZIMA 2, ANNA 3", cues)
	}
	if words["BIZIMA"] != 4 || words["ANNA"] != 2 {
		t.Errorf("characters' words %v, want BIZIMA 4 (the speech, not its translation), ANNA 2", words)
	}

	d := detailsOf(ownSpeechSample, sceneHeaders("en"), nil)
	roles := map[string]int{}
	for _, r := range d.Roles {
		roles[r.Name] = r.Speeches
	}
	if roles["BIZIMA"] != 1 || roles["ANNA"] != 2 || roles["BEN"] != 1 {
		t.Errorf("Details' speeches %v, want BIZIMA 1, ANNA 2, BEN 1", roles)
	}
	if got := scriptSpeakers(ownSpeechSample, nil); !slices.Equal(got, []string{"ANNA", "BEN", "BIZIMA"}) {
		t.Errorf("the speakers by speeches: %v", got)
	}
}

func TestOwnSpeechTableRead(t *testing.T) {
	if got := translationCues(ownSpeechSample, nil); len(got) != 2 || !got[6] || !got[19] {
		t.Fatalf("the translations' cues: %v, want lines 6 (BIZIMA ^) and 19 (TRANSLATION)", got)
	}
	s := readTable(ownSpeechSample, nil, nil, nil)
	if len(s.Scenes) != 1 {
		t.Fatalf("scenes %+v", s.Scenes)
	}
	var cues []int
	for _, l := range s.Scenes[0].Lines {
		if l.Kind == trCue {
			cues = append(cues, l.Line)
		}
		if l.Line == 8 && (l.Kind != trSpeech || l.Speaker != "BIZIMA") {
			t.Errorf("the translation is read as %+v, want BIZIMA's speech", l)
		}
	}
	// one cue for the speech and its translation; ANNA and BEN two
	if !slices.Equal(cues, []int{2, 10, 13, 16}) {
		t.Errorf("cues on lines %v, want 2, 10, 13, 16", cues)
	}
	if !slices.Equal(s.Cast, []string{"BIZIMA", "ANNA", "BEN"}) {
		t.Errorf("cast %v", s.Cast)
	}
	// the translation's rows are not read twice in the estimate
	without := readTable("INT. CAFÉ - DAY\n\nBIZIMA\n(in Esperanto)\nBonvenon al la kafejo.\n\n"+
		"ANNA\nTea?\n\nBEN ^\nCoffee.\n\nANNA\nGood.\n", nil, nil, nil)
	if s.Scenes[0].Rows != without.Scenes[0].Rows {
		t.Errorf("rows %d, without the translations %d", s.Scenes[0].Rows, without.Scenes[0].Rows)
	}
}
