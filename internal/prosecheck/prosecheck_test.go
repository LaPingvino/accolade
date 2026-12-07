// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package prosecheck

import (
	"strings"
	"testing"
)

func TestDoubledWordsAndValidDoubles(t *testing.T) {
	t.Parallel()
	// Dutch "je je" is valid, not flagged
	nl := "Ik denk dat je je jas op de stoel in de kamer hebt laten liggen vandaag.\n"
	for _, f := range Find(nl, len(nl), nil) {
		if f.Check == CheckDouble {
			t.Errorf("valid Dutch double flagged: %+v", f)
		}
	}
	// English "the the" is flagged
	en := "The rain fell on the the roof while he waited in the house for his friend.\n"
	found := Find(en, len(en), nil)
	if len(found) == 0 || found[0].Check != CheckDouble || found[0].Word1 != "the" {
		t.Fatalf("expected double 'the', got %+v", found)
	}
}

func TestNotEnglishNoFilterOrPassive(t *testing.T) {
	t.Parallel()
	eo := "La hundo estis vidita kaj estis prenita kaj estis batita, kaj li sentis, vidis kaj aŭdis ĉion en la ĝardeno de la domo hieraŭ vespere kun la amikoj.\n"
	for _, f := range Find(eo, len(eo), nil) {
		if f.Check == CheckFilter || f.Check == CheckPassive {
			t.Errorf("English check fired on Esperanto: %+v", f)
		}
	}
}

func TestHindiDandaSentenceBoundary(t *testing.T) {
	t.Parallel()
	hi := strings.Repeat("वह बगीचे में बैठी रही और शाम को देखती रही। ", 12) + "\n"
	for _, f := range Find(hi, len(hi), nil) {
		if f.Check == CheckSentence {
			t.Errorf("long sentence across dandas: %+v", f)
		}
	}
}

func TestEnglishFilterAndPassive(t *testing.T) {
	t.Parallel()
	en := "She felt the wind and saw the door and noticed the light. The door was opened, the lamp was taken, and the letter was written by the clerk in the hall.\n"
	got := map[string]bool{}
	for _, f := range Find(en, len(en), nil) {
		got[f.Check] = true
	}
	if !got[CheckFilter] || !got[CheckPassive] {
		t.Errorf("expected filter and passive findings, got %v", got)
	}
}
