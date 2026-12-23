// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Preferences… in the terminal: a form over the settings that a terminal
// session reads (the editor keys, Enter's formatting, auto-save, the
// language and numbering of new scripts, the interface language, your
// name). Each is the window's Preferences row of the same key, by its
// label; the window's looks (theme, font, toolbar) stay the window's.

// tuiPref is a setting the terminal's Preferences asks.
type tuiPref struct {
	key, label, hint string
	field            func(s *Settings) askField
	take             func(s *Settings, f askField)
}

// checkPref is an on/off setting.
func checkPref(key, label, hint string) tuiPref {
	return tuiPref{key: key, label: label, hint: hint,
		field: func(s *Settings) askField { return askField{kind: askCheck, note: T(label), on: s.GetBoolean(key)} },
		take:  func(s *Settings, f askField) { s.SetBoolean(key, f.on) }}
}

// choicePref is a setting of values, each shown as its label.
func choicePref(key, label, hint string, values, labels []string) tuiPref {
	return tuiPref{key: key, label: label, hint: hint,
		field: func(s *Settings) askField {
			at := 0
			for i, v := range values {
				if v == s.GetString(key) {
					at = i
				}
			}
			return askField{label: T(label), kind: askChoice, choices: labels, chosen: at}
		},
		take: func(s *Settings, f askField) {
			if f.chosen >= 0 && f.chosen < len(values) {
				s.SetString(key, values[f.chosen])
			}
		}}
}

// tuiPrefs are the settings the terminal's Preferences asks, in order.
func tuiPrefs() []tuiPref {
	sys, sysName := systemUILanguage(), "English"
	for _, l := range uiLanguages() {
		if l.tag == sys {
			sysName = l.name
		}
	}
	ui := []string{""}
	uiNames := []string{T("The system's (%s)", sysName)}
	for _, l := range uiLanguages() {
		ui, uiNames = append(ui, l.tag), append(uiNames, uiLanguageName(l))
	}
	langs := scriptLanguages()
	langNames := make([]string, len(langs))
	for i, l := range langs {
		langNames[i] = languageLabel(l)
	}
	return []tuiPref{
		choicePref("editor-keys", "Editor keys", "Standard, or vim's and helix's modes (Escape for normal mode)",
			[]string{"standard", "vim", "helix"}, []string{"standard", "vim", "helix"}),
		checkPref("auto-indent", "Format the line on Enter", "Capitals for scene headings and transitions"),
		checkPref("auto-close-brackets", "Close brackets as you type", "Typing ( or [ puts in its closing one"),
		checkPref("auto-save", "Auto-save documents", "Saves by itself while you write, once there is a file"),
		{key: "auto-save-interval", label: "Auto-save interval (seconds):", hint: "How long between two saves",
			field: func(s *Settings) askField {
				return askField{label: T("Auto-save interval (seconds):"), kind: askText, text: strconv.Itoa(s.GetInt("auto-save-interval")),
					check: func(v string) error {
						if n, err := strconv.Atoi(strings.TrimSpace(v)); err != nil || n <= 0 {
							return fmt.Errorf("%s", T("How long between two saves"))
						}
						return nil
					}}
			},
			take: func(s *Settings, f askField) {
				if n, err := strconv.Atoi(strings.TrimSpace(f.text)); err == nil && n > 0 {
					s.SetInt("auto-save-interval", n)
				}
			}},
		choicePref("script-language", "Language of new scripts", "Its scene headings (INT./EXT., EN./EKST.…); a file named scene.eo.fountain says its own", langs, langNames),
		choicePref(sceneNumberStylePref, "A new scene's number:", "A scene written between 10 and 11, once the numbers are locked",
			[]string{"10A", "A11"}, trAll(sceneLetterings)),
		choicePref(revisionMarksPref, "Revision marks since:", "The changed lines once issued: in the margin, and as * in the PDF",
			[]string{"last", "all"}, trAll(revisionMarkChoices)),
		choicePref(lookPref, "Look:", TL("F10 opens the menu bar, or the ribbon's tabs (F9 the menu bar either way)"),
			[]string{"menus", "ribbon"}, trAll(lookChoices)),
		checkPref(tuiHintsPref, TL("Show the keys row"), TL("The few keys that matter where you are, over the bottom line (F1 lists them all)")),
		choicePref(uiLanguagePref, "Interface Language", "Accolade's menus, buttons and messages", ui, uiNames),
		{key: "your-name", label: "Your name:", hint: "What the others see by your changes when you share a script.",
			field: func(s *Settings) askField {
				return askField{label: T("Your name:"), kind: askText, text: s.GetString("your-name")}
			},
			take: func(s *Settings, f askField) { s.SetString("your-name", strings.TrimSpace(f.text)) }},
	}
}

// askPreferences asks the terminal's Preferences as a form and keeps
// them, the editor keys and the interface language taking at once.
func (t *tuiSession) askPreferences() {
	s := t.settings
	if s == nil {
		return
	}
	prefs := tuiPrefs()
	var fields []askField
	for _, p := range prefs {
		f := p.field(s)
		f.hint = T(p.hint)
		fields = append(fields, f)
	}
	fields = append(fields, askField{kind: askNote, note: T("The theme, the font and the toolbar are the window's: Preferences there.")})
	askerOf(t).askForm(askForm{title: T("Preferences"), ok: T("Save"), fields: fields}, func(fs []askField) {
		keys, ui := t.editorKeys(), s.GetString(uiLanguagePref)
		for i, p := range prefs {
			p.take(s, fs[i])
		}
		if s.GetString("editor-keys") != keys {
			s.SetBoolean("vim-mode", false) // the older setting
			t.vim.reset(s.GetString("editor-keys") != "standard")
		}
		if err := s.Save(); err != nil {
			t.setStatus(err.Error())
			return
		}
		if s.GetString(uiLanguagePref) != ui {
			setUILanguage(uiLanguageFor(s.GetString(uiLanguagePref)))
		}
		t.setStatus(T("Preferences saved"))
	})
}

// keepAutoSaving saves the document now and then while auto-save is on
// (Preferences), as the window does: every interval, if it has a file and
// changes; the save runs in the terminal's loop (uiRun).
func (t *tuiSession) keepAutoSaving(every func() time.Duration) {
	var tick func()
	tick = func() {
		t.uiRun(func() {
			if !t.quit {
				t.autoSaveNow()
				time.AfterFunc(every(), tick)
			}
		})
	}
	time.AfterFunc(every(), tick)
}

// autoSaveInterval is how long between two auto-saves.
func (t *tuiSession) autoSaveInterval() time.Duration {
	if t.settings != nil {
		if secs := t.settings.GetInt("auto-save-interval"); secs > 0 {
			return time.Duration(secs) * time.Second
		}
	}
	return defaultAutoSaveInterval
}

// autoSaveNow saves the document if auto-save is on and it has changes
// and a file, saying so.
func (t *tuiSession) autoSaveNow() {
	if t.settings == nil || !t.settings.GetBoolean("auto-save") || !t.hasChanges || t.currentFile == "" {
		return
	}
	if err := t.SaveFile(); err != nil {
		t.setStatus(T("Auto-save failed: %s", err.Error()))
		return
	}
	t.setStatus(T("Auto-saved %s", time.Now().Format("15:04")))
}
