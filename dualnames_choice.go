// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"

	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
)

// A speech and its translation printed with the name once (Lexington's
// DualNames, export_dual.go) is the script's own choice, as its title page
// template is (titlepage_choice.go): an imported script's own look is
// kept with it (Joop, 2026-12-03: a PDF that prints its translations under
// one name, as Hope Talks does, is imported with that look). Lexington's
// settings' DualNames is the default, for a script without a choice of its
// own. Page Setup's check box is the script's: changed there, it becomes
// the script's choice and the default for new scripts too.
//
// Where the choice is kept, as the title page template's:
//   - an .accolade: Accolade's key in info.json, "dualNames" ("on" or
//     "off"; bundle.go);
//   - every script with a file: the settings' "dual-names-choices",
//     "on\t/path" (keptFor), which also works in the browser.
//
// Lexington lays its settings over each other with an or (a layer can
// switch DualNames on, not off), so the choice is not a layer: it is the
// configuration the script's jobs print with (layoutJobOf).

const dualNamesChoicesPref = "dual-names-choices"

// The choices: "" none (the default's), on, off.
const (
	dualNamesOn  = "on"
	dualNamesOff = "off"
)

// dualNamesChoice is the choice for on.
func dualNamesChoice(on bool) string {
	if on {
		return dualNamesOn
	}
	return dualNamesOff
}

// scriptDualNames tells whether the script prints a speech and its
// translation with the name once: its choice, else what its
// configuration says (the machine's settings, or what an .accolade
// brought).
func (w *MainWindow) scriptDualNames() bool {
	switch w.dualNames {
	case dualNamesOn:
		return true
	case dualNamesOff:
		return false
	}
	return w.lex().DualNames
}

// chooseDualNames makes on the script's choice, kept for its file at once
// (an .accolade's info.json on its next save, which this asks for).
func (w *MainWindow) chooseDualNames(on bool) {
	w.dualNames = dualNamesChoice(on)
	w.keepFor(dualNamesChoicesPref, w.currentFile, w.dualNames)
	if inBrowser && w.currentFile == "" { // a script not saved yet: the browser keeps it with the script
		w.keepDraft()
	}
	if w.bundle != nil && carriesConf(w.currentFile) && w.bundle.ours.DualNames != w.dualNames {
		w.hasChanges = true
		w.updateTitle()
	}
}

// openDualNames takes the opened script's choice: its .accolade's, else
// the one kept for its file on this machine.
func (w *MainWindow) openDualNames(path string, b *textBundle) {
	w.dualNames = w.keptFor(dualNamesChoicesPref, path)
	if b != nil && b.ours.DualNames != "" {
		w.dualNames = b.ours.DualNames
	}
}

// keptFor is the value kept in the settings' list pref for the file at
// path, "" for none: "value\t/path" entries, the latest first.
func (w *MainWindow) keptFor(pref, path string) string {
	if path == "" || w.settings == nil {
		return ""
	}
	path = absPath(path)
	for _, e := range w.settings.GetStringSlice(pref) {
		if v, p, ok := strings.Cut(e, "\t"); ok && p == path {
			return v
		}
	}
	return ""
}

// keepFor keeps value in the settings' list pref for the file at path
// ("" takes it out).
func (w *MainWindow) keepFor(pref, path, value string) {
	if path == "" || w.settings == nil || w.keptFor(pref, path) == value {
		return
	}
	path = absPath(path)
	var list []string
	if value != "" {
		list = append(list, value+"\t"+path)
	}
	for _, e := range w.settings.GetStringSlice(pref) {
		if _, p, _ := strings.Cut(e, "\t"); p != path && len(list) < maxDocumentTypes {
			list = append(list, e)
		}
	}
	w.settings.SetStringSlice(pref, list)
	_ = w.settings.Save()
}

// hasNamePairs tells whether text has a speech and its translation side
// by side (NAME and NAME ^, or a translation's cue): what Lexington
// prints with the name once (lex.OwnSpeech).
func hasNamePairs(text string, scenes []string) bool {
	s := fountain.ParseIn(langFor(scenes), strings.NewReader(text))
	for i, own := range lex.OwnSpeech(s) {
		if !own && s[i].Type == lex.TypeSpeaker {
			return true
		}
	}
	return false
}
