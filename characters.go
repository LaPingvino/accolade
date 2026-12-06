// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"sort"
	"strings"

	"fyne.io/fyne/v2"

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

// pickCharacter shows the characters under the button (characterPicks);
// one picked is put in as a cue.
func (w *MainWindow) pickCharacter(at fyne.CanvasObject) {
	if w.scriptAway(T("Character Name")) { // another middle tab in front (middle.go)
		return
	}
	picks := characterPicks(w, func() { w.askNewCharacter(nil) })
	showMenuAt(w.menuOfPicks(picks), w.fyneWindow.Canvas(), w.menuBelow(at))
}

// askNewCharacter asks for a character's name and writes them into the
// script at the cursor (askNewCharacterIn), the script focused after.
func (w *MainWindow) askNewCharacter(done func(key string)) {
	askNewCharacterIn(w, func(key string) {
		w.fyneWindow.Canvas().Focus(w.textEditor)
		if done != nil {
			done(key)
		}
	})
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

// writeNewCharacter writes name's cue and a sample line at the cursor
// (writeNewCharacterIn), the script focused.
func (w *MainWindow) writeNewCharacter(name string) bool {
	if !writeNewCharacterIn(w, name) {
		return false
	}
	w.fyneWindow.Canvas().Focus(w.textEditor)
	return true
}

// cueText is name as a cue (cueTextIn).
func (w *MainWindow) cueText(name string) string { return cueTextIn(w, name) }

// insertCue puts a character cue in (insertCueIn), the script focused.
func (w *MainWindow) insertCue(name string) {
	insertCueIn(w, name)
	w.fyneWindow.Canvas().Focus(w.textEditor)
}
