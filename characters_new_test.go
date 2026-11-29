// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
)

// New Character… (a user found no way to add one): the name goes into the
// character list at the script's end, the character shows in the pane
// before they speak and opens; a name already there just opens.
func TestCharactersNew(t *testing.T) {
	w := charsWindow(t, charsScript)
	p := w.charactersPane()
	p.addNew("  Clara ")
	text := w.textEditor.Text()
	if !strings.Contains(text, "/* Characters") || !strings.Contains(text[strings.LastIndex(text, "/* Characters"):], "Clara") {
		t.Fatalf("Clara is not in the character list:\n%s", text)
	}
	if p.open != charKey("Clara") {
		t.Errorf("opened %q, want Clara", p.open)
	}
	if _, ok := p.charOf(charKey("CLARA")); !ok {
		t.Error("Clara is not in the pane")
	}
	before := w.textEditor.Text()
	p.closeDetail()
	p.addNew("ANNA") // speaks already
	if w.textEditor.Text() != before {
		t.Error("an existing character was added again")
	}
	if p.open != charKey("ANNA") {
		t.Errorf("opened %q, want ANNA", p.open)
	}
	p.closeDetail()
	p.addNew("   ")
	if w.textEditor.Text() != before {
		t.Error("an empty name changed the script")
	}
}
