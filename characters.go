// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"github.com/LaPingvino/lexington/rules"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/editor/syntax"
	"github.com/LaPingvino/lexington/lex"
)

// The character picker (the toolbar's Character button), the quick one
// beside the Characters pane (characters_pane.go): the script's
// characters, who speaks most first, then the character list's who do
// not speak yet; one picked goes in as a character cue, ready for the
// dialogue.

// scriptCharacters are the names that speak in text, most speeches first.
func scriptCharacters(text string, starts []string) []string {
	lines := strings.Split(text, "\n")
	count := map[string]int{}
	for i, k := range syntax.ClassifyIn(lines, starts, dialectForStarts(starts)) {
		if k == syntax.Character {
			if name := cueName(lines[i]); name != "" {
				count[name]++
			}
		}
	}
	names := make([]string, 0, len(count))
	for n := range count {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if count[names[i]] != count[names[j]] {
			return count[names[i]] > count[names[j]]
		}
		return names[i] < names[j]
	})
	return names
}

// cueName is a cue's name: without @, ^, its notes (an import's), and
// extensions such as (V.O.).
func cueName(cue string) string {
	n := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(lex.StripNotes(cue)), "^"))
	n = strings.TrimPrefix(n, "@")
	if i := strings.Index(n, "("); i >= 0 {
		n = n[:i]
	}
	return strings.TrimSpace(n)
}

// pickCharacter shows the characters under the button; one picked is
// put in as a cue.
func (w *MainWindow) pickCharacter(at fyne.CanvasObject) {
	if w.scriptAway(T("Character Name")) { // another middle tab in front (middle.go)
		return
	}
	text := w.textEditor.Text()
	names := scriptCharacters(text, w.sceneStarts())
	// and the character list's, who speak not yet (characters_block.go)
	have := map[string]bool{}
	for _, n := range names {
		have[charKey(n)] = true
	}
	for _, n := range listedNames(text) {
		if k := charKey(n); k != "" && !have[k] {
			have[k] = true
			names = append(names, n)
		}
	}
	var items []*fyne.MenuItem
	for _, n := range names {
		items = append(items, fyne.NewMenuItem(n, func() { w.insertCue(n) }))
	}
	// at the foot of the list, where a writer looks for who is missing
	// (Joop): a new character, written in as a cue with a sample line
	if len(items) > 0 {
		items = append(items, fyne.NewMenuItemSeparator())
	}
	items = append(items, fyne.NewMenuItem(T("New Character…"), func() { w.askNewCharacter(nil) }))
	c := w.fyneWindow.Canvas()
	showMenuAt(fyne.NewMenu("", items...), c, w.menuBelow(at))
}

// askNewCharacter asks for a character's name and writes them into the
// script at the cursor (writeNewCharacter); a name that speaks already
// goes in as a plain cue. done, if any, gets the character's key.
func (w *MainWindow) askNewCharacter(done func(key string)) {
	if w.markdown {
		w.setStatus(T("In a Markdown document a character is whoever the text names: write them in"))
		return
	}
	entry := widget.NewEntry()
	entry.SetPlaceHolder(T("ANNA"))
	note := wrappedLabel(T("Goes in at the cursor as a cue with a sample line of dialogue to type over."))
	dialog.ShowForm(T("New Character"), T("Add"), T("Cancel"), []*widget.FormItem{
		widget.NewFormItem(T("Name"), entry), widget.NewFormItem("", note),
	}, func(ok bool) {
		name := strings.TrimSpace(entry.Text)
		if !ok || name == "" {
			return
		}
		if speaks(w.textEditor.Text(), w.sceneStarts(), name) {
			w.insertCue(strings.ToUpper(name))
		} else {
			w.writeNewCharacter(name)
		}
		if done != nil {
			done(charKey(name))
		}
	}, w.fyneWindow)
	w.fyneWindow.Canvas().Focus(entry)
}

// speaks reports whether name has a cue in the script already.
func speaks(text string, starts []string, name string) bool {
	k := charKey(name)
	for _, n := range scriptCharacters(text, starts) {
		if charKey(n) == k {
			return true
		}
	}
	return false
}

// writeNewCharacter writes name's cue and a sample line of dialogue at the
// cursor as one undo step, the sample selected to type over, so the
// script itself shows how a cue works (Joop: not hidden in the notes).
func (w *MainWindow) writeNewCharacter(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	cue := w.cueText(strings.ToUpper(name))
	sample := T("What %s says (type over this).", name)
	w.textEditor.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			insertButton(b, formatButton{Insert: cue + "\n" + sample + "\n"})
			end := b.Cursor() - 1 // before the closing newline
			b.Select(end-len([]rune(sample)), end)
		})
	})
	w.fyneWindow.Canvas().Focus(w.textEditor)
	w.setStatus(T("%s has a first line now: type over the sample", name))
	return true
}

// cueText is name as a cue: a name in small letters (a script without
// capitals, a listed name) gets Fountain's forced-cue @, unless the
// language's list rule reads it.
func (w *MainWindow) cueText(name string) string {
	if name != strings.ToUpper(name) && !strings.HasPrefix(name, "@") &&
		!(w.dialect().Lang.Has(rules.CueList) && isListed(w.textEditor.Text(), name)) {
		name = "@" + name // a listed name in small letters: Fountain's forced cue (until the language's list rule reads it)
	}
	return name
}

// insertCue puts a character cue in as a paragraph of its own, the cursor
// on the line after it for the dialogue.
func (w *MainWindow) insertCue(name string) {
	name = w.cueText(name)
	w.textEditor.Edit(func(b *buffer.Buffer) {
		b.Group(func() { insertButton(b, formatButton{Insert: name + "\n"}) })
	})
	w.fyneWindow.Canvas().Focus(w.textEditor)
}
