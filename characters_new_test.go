// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// New Character… (a user found no way to add one): the character goes
// into the script itself at the cursor, a cue and a sample line selected
// to type over (Joop: in the document, not hidden in the notes), shows in
// the pane and opens; a name that speaks already just opens.
func TestCharactersNew(t *testing.T) {
	w := charsWindow(t, charsScript)
	p := w.charactersPane()
	if !p.foot.Visible() {
		t.Error("New Character… is not under the list")
	}
	w.textEditor.Edit(func(b *buffer.Buffer) { b.SetCursor(0, false) })
	p.addNew("  Clara ")
	text := w.textEditor.Text()
	sample := "What Clara says (type over this)."
	if !strings.Contains(text, "CLARA\n"+sample+"\n") {
		t.Fatalf("no cue block for Clara:\n%s", text)
	}
	if strings.Contains(text[strings.LastIndex(text, "/* Characters")+1:], "Clara") {
		t.Error("Clara went into the character list, not the script")
	}
	if got := w.textEditor.SelectedText(); got != sample {
		t.Errorf("selected %q, want the sample", got)
	}
	if p.open != charKey("Clara") {
		t.Errorf("opened %q, want Clara", p.open)
	}
	if p.foot.Visible() {
		t.Error("the list's foot shows over an opened character")
	}
	before := w.textEditor.Text()
	p.closeDetail()
	p.addNew("ANNA") // speaks already
	if w.textEditor.Text() != before || p.open != charKey("ANNA") {
		t.Errorf("ANNA: changed %v, opened %q", w.textEditor.Text() != before, p.open)
	}
	p.closeDetail()
	p.addNew("   ")
	if w.textEditor.Text() != before {
		t.Error("an empty name changed the script")
	}
}

// The Character button's list (Ribbon > Write > Scene) ends with New
// Character…, also when nobody speaks yet; it writes the cue block.
func TestCharacterMenuNew(t *testing.T) {
	w, _ := scriptWindow(t, "INT. ROOM - DAY\n\nRain.\n")
	if speaks(w.textEditor.Text(), w.sceneStarts(), "Clara") {
		t.Fatal("Clara speaks in an empty script")
	}
	w.writeNewCharacter("Clara")
	if !strings.Contains(w.textEditor.Text(), "CLARA\nWhat Clara says (type over this).\n") {
		t.Errorf("no cue block:\n%s", w.textEditor.Text())
	}
	if !speaks(w.textEditor.Text(), w.sceneStarts(), "clara") {
		t.Error("Clara does not speak after New Character…")
	}
}
