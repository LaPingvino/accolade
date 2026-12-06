// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// placeWords are a language's scene heading words for inside, outside and
// both (INT., EXT., INT./EXT.), as the statistics pair them
// (insideOutside): the halves of its first word with a slash. They end in
// a dot when the language's words have dots.
func placeWords(scenes []string) (in, out, both string, ok bool) {
	dot := ""
	for _, s := range scenes {
		if strings.Contains(s, ".") {
			dot = "."
		}
	}
	for _, s := range scenes {
		if i, o, found := strings.Cut(s, "/"); found {
			clean := func(s string) string { return strings.Trim(s, ". ") }
			return clean(i) + dot, clean(o) + dot, strings.TrimRight(s, ". ") + dot, true
		}
	}
	return "", "", "", false
}

// withPlace is a line made a scene heading starting with word: its own
// heading word (scenes) replaced, or word put before it.
func withPlace(line, word string, scenes []string) string {
	bare := strings.TrimLeft(line, directionMarks)
	marks := line[:len(line)-len(bare)]
	bare = strings.TrimSpace(bare)
	if tag := headingTag(bare, scenes); tag != "" && len(tag) <= len(bare) {
		bare = bare[len(tag):]
	} else {
		bare = strings.TrimPrefix(bare, ".") // forced: the word makes it a heading
	}
	bare = strings.TrimLeft(bare, ". ")
	return marks + word + " " + bare
}

// pickPlace offers inside, outside and both in the script's language, to
// start the cursor's line, a scene heading, with; and the script's
// language itself, to change (placePicks).
func (w *MainWindow) pickPlace(at fyne.CanvasObject) {
	if w.scriptAway(T("Inside or Outside")) { // another middle tab in front (middle.go)
		return
	}
	picks := placePicks(w, w.showNewScene, w.pickLanguage, func() { w.toggleDefaultLanguage(w.language) })
	showMenuAt(w.menuOfPicks(picks), w.fyneWindow.Canvas(), w.menuBelow(at))
}

// menuOfPicks is a picker's rows as a menu.
func (w *MainWindow) menuOfPicks(picks []pickItem) *fyne.Menu {
	var items []*fyne.MenuItem
	for _, p := range picks {
		if p.sep {
			items = append(items, fyne.NewMenuItemSeparator())
			continue
		}
		do := p.do
		if p.writes { // written into the script: the script focused again
			do = func() {
				p.do()
				w.fyneWindow.Canvas().Focus(w.textEditor)
			}
		}
		it := fyne.NewMenuItem(p.label, do)
		it.Checked = p.checked
		items = append(items, it)
	}
	return fyne.NewMenu("", items...)
}

// menuBelow is where a picker's menu opens: under its button, or given
// from a menu, a key, the palette or the ':' line (no button: at nil)
// under the editor's cursor.
func (w *MainWindow) menuBelow(at fyne.CanvasObject) fyne.Position {
	d := fyne.CurrentApp().Driver()
	if at != nil {
		return belowObject(at)
	}
	if e := w.mainEditor(); e != nil {
		return d.AbsolutePositionForObject(e).Add(e.CursorPosition()).Add(fyne.NewPos(0, theme.TextSize()*1.5))
	}
	return fyne.NewPos(w.fyneWindow.Canvas().Size().Width/3, w.fyneWindow.Canvas().Size().Height/3)
}

// setPlace starts the cursor's line with word (setPlaceIn), the
// script focused.
func (w *MainWindow) setPlace(word string) {
	setPlaceIn(w, word)
	w.fyneWindow.Canvas().Focus(w.textEditor)
}
