// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"strings"
)

// Spell-check in the terminal, the window's equal: unknown words
// underlined orange in the text (tui_term.go drawText), :spell
// the list with suggestions (Enter goes to the word, 1-3 take a
// suggestion, a adds to the dictionary, i ignores), :spell-toggle,
// :spell-settings with arguments for language, dictionary
// download and LanguageTool (custom URL included), and
// :languagetool for the explicit check. Headless-safe: nothing
// here needs a window, and a missing dictionary accuses nobody.

func (t *tuiSession) spellIssues() []spellIssue {
	return spellIssuesFor(t.ed.Text(), t.markdown, &t.spell, t.docLanguage)
}

// spellSpans are the issues as rune offsets, for drawing.
func (t *tuiSession) spellSpans() [][2]int {
	issues := t.spellIssues()
	if len(issues) == 0 {
		return nil
	}
	lines := strings.Split(t.ed.Text(), "\n")
	starts := make([]int, len(lines))
	off := 0
	for i, l := range lines {
		starts[i] = off
		off += len([]rune(l)) + 1
	}
	var spans [][2]int
	for _, is := range issues {
		if is.Line < len(starts) {
			spans = append(spans, [2]int{starts[is.Line] + is.Start, starts[is.Line] + is.End})
		}
	}
	return spans
}

func (t *tuiSession) spellRefresh() {
	t.spell.key = 0
	t.spell.version++
}

func (t *tuiSession) toggleSpell() {
	s := GetSettings()
	s.SetBoolean(spellEnabledPref, !spellEnabled())
	_ = s.Save()
	t.spellRefresh()
	if spellEnabled() && spellDictForDocument(t.docLanguage) == nil {
		t.setStatus(T("Spelling is on, but no dictionary is installed yet: :spell-settings download en"))
	} else if spellEnabled() {
		t.setStatus(T("Spelling is on"))
	} else {
		t.setStatus(T("Spelling is off"))
	}
}

func (t *tuiSession) spellReplace(is spellIssue, with string) {
	lines := strings.Split(t.ed.Text(), "\n")
	if is.Line >= len(lines) {
		return
	}
	off := 0
	for i := 0; i < is.Line; i++ {
		off += len([]rune(lines[i])) + 1
	}
	t.ed.Replace(off+is.Start, off+is.End, with)
	t.spellRefresh()
	// recorded in the open revision set when revisions are on,
	// as in the window; Undo rejects it
	t.setStatus(t.correctionSaid(T("Fixed %q → %q", is.Word, with)))
}

// showSpellList is :spell — the unknown words; Enter goes to the
// word, 1-3 take a suggestion, a adds, i ignores.
func (t *tuiSession) showSpellList() {
	d := spellDictForDocument(t.docLanguage)
	if d == nil {
		t.setStatus(T("No dictionary is installed yet: :spell-settings download en (or your language)"))
		return
	}
	issues := t.spellIssues()
	if len(issues) == 0 {
		t.setStatus(T("Spelling: no unknown words"))
		return
	}
	var rows []tuiRow
	for _, is := range issues {
		is := is
		sugs := d.suggest(is.Word, 3)
		text := fmt.Sprintf("%s (line %d)", is.Word, is.Line+1)
		if len(sugs) > 0 {
			text += " → " + strings.Join(sugs, ", ")
		}
		rows = append(rows, tuiRow{text: text, act: func() {
			lines := strings.Split(t.ed.Text(), "\n")
			off := 0
			for i := 0; i < is.Line && i < len(lines); i++ {
				off += len([]rune(lines[i])) + 1
			}
			t.ed.Select(off+is.Start, off+is.End)
		}})
	}
	t.showList(&tuiList{
		title: T("Spelling"),
		rows:  rows,
		keys:  T("Enter: go to it · 1-3: take a suggestion · a: add to dictionary · i: ignore"),
		more: func(k tuiKey, row int) bool {
			if row < 0 || row >= len(issues) {
				return false
			}
			is := issues[row]
			switch {
			case k.r >= '1' && k.r <= '3':
				sugs := d.suggest(is.Word, 3)
				if int(k.r-'1') < len(sugs) {
					t.spellReplace(is, sugs[k.r-'1'])
					t.list = nil
					t.showSpellList()
					return true
				}
			case k.r == 'a':
				if err := addPersonalWord(is.Word); err != nil {
					t.setStatus(T("Could not add %q to your dictionary: %v", is.Word, err))
				} else {
					t.setStatus(T("Added %q to your dictionary", is.Word))
				}
				t.spellRefresh()
				t.list = nil
				t.showSpellList()
				return true
			case k.r == 'i':
				if t.spell.ignored == nil {
					t.spell.ignored = map[string]bool{}
				}
				t.spell.ignored[strings.ToLower(is.Word)] = true
				t.spellRefresh()
				t.list = nil
				t.showSpellList()
				return true
			}
			return false
		},
	})
}

// spellSettingsChoices are :spell-settings' arguments, completed
// on the ex line in window and terminal alike.
func spellSettingsChoices(*docFile) []pageOpt {
	opts := []pageOpt{
		{"on", TL("on"), TL("Underline unknown words")},
		{"off", TL("off"), TL("No spell underlines")},
		{"language", TL("language <code>"), TL("Dictionary language (auto for automatic)")},
		{"download", TL("download <code>"), TL("Download a dictionary (en, nl, pt-PT, de, fr, es, eo…)")},
		{"languagetool", TL("languagetool on|off"), TL("Allow LanguageTool checks")},
		{"languagetool-url", TL("languagetool-url <address>"), TL("LanguageTool address (your own server, or empty for the public one)")},
		{"languagetool-language", TL("languagetool-language <code>"), TL("LanguageTool language (auto, en-US, nl…)")},
	}
	for _, c := range spellCatalogue {
		opts = append(opts, pageOpt{"download " + c.Code,
			TL("download") + " " + c.Code, c.Name + " — " + c.Licence})
	}
	return opts
}

// spellSettingsArg is :spell-settings in the terminal (and its
// argument form generally): no argument says the state and the
// ways to change it, on the status line.
func (t *tuiSession) spellSettingsArg(arg string) error {
	s := GetSettings()
	arg = strings.TrimSpace(arg)
	switch {
	case arg == "":
		lang := s.GetString(spellLangPref)
		if lang == "" {
			lang = T("automatic")
		}
		lt := T("off")
		if s.GetBoolean(ltEnabledPref) {
			lt = T("on")
		}
		base := s.GetString(ltBasePref)
		if base == "" {
			base = ltPublicBase
		}
		t.setStatus(T("Spelling %s, language %s, dictionaries %s; LanguageTool %s at %s. :spell-settings on|off|language <code>|download <code>|languagetool on|off|languagetool-url <address>",
			spellOnOff(spellEnabled()), lang, strings.Join(spellLanguages(), ", "), lt, base))
		return nil
	case arg == "on" || arg == "off":
		s.SetBoolean(spellEnabledPref, arg == "on")
	case strings.HasPrefix(arg, "language "):
		code := strings.TrimSpace(strings.TrimPrefix(arg, "language "))
		if code == "auto" {
			code = ""
		}
		s.SetString(spellLangPref, code)
	case strings.HasPrefix(arg, "download "):
		code := strings.TrimSpace(strings.TrimPrefix(arg, "download "))
		for _, c := range spellCatalogue {
			if strings.EqualFold(c.Code, code) {
				t.setStatus(T("Downloading the %s dictionary (%s)…", c.Name, c.Licence))
				go func() {
					err := spellDownload(context.Background(), c)
					t.uiRun(func() {
						if err != nil {
							t.setStatus(T("Download failed: %v", err))
							return
						}
						s.SetString(spellLangPref, c.Code)
						s.SetBoolean(spellEnabledPref, true)
						_ = s.Save()
						t.spellRefresh()
						t.setStatus(T("The %s dictionary is in. Unknown words are underlined now.", c.Name))
					})
				}()
				return nil
			}
		}
		return fmt.Errorf(T("No downloadable dictionary %q: try en, nl, pt-PT, de, fr, es, eo"), code)
	case arg == "languagetool on" || arg == "languagetool off":
		s.SetBoolean(ltEnabledPref, strings.HasSuffix(arg, " on"))
		if s.GetBoolean(ltEnabledPref) {
			base := s.GetString(ltBasePref)
			if base == "" {
				base = ltPublicBase
			}
			t.setStatus(T("LanguageTool on: :languagetool sends the selection or document (up to 20KB) to %s", base))
			_ = s.Save()
			return nil
		}
	case strings.HasPrefix(arg, "languagetool-url "):
		s.SetString(ltBasePref, strings.TrimSpace(strings.TrimPrefix(arg, "languagetool-url ")))
	case strings.HasPrefix(arg, "languagetool-language "):
		s.SetString(ltLangPref, strings.TrimSpace(strings.TrimPrefix(arg, "languagetool-language ")))
	default:
		return fmt.Errorf(T("Unknown spelling setting %q: on, off, language, download, languagetool, languagetool-url"), arg)
	}
	_ = s.Save()
	t.spellRefresh()
	t.setStatus(T("Spelling settings saved"))
	return nil
}

func spellOnOff(on bool) string {
	if on {
		return T("on")
	}
	return T("off")
}

// checkLanguageTool is :languagetool — the selection or document,
// sent once, explicitly; matches as a list, Enter applies the
// first replacement.
func (t *tuiSession) checkLanguageTool() {
	s := GetSettings()
	if !s.GetBoolean(ltEnabledPref) {
		t.setStatus(T("LanguageTool is off: :spell-settings languagetool on (text goes to the address set there)"))
		return
	}
	text := t.ed.SelectedText()
	base := 0
	if strings.TrimSpace(text) == "" {
		text = t.ed.Text()
	} else {
		base, _ = t.ed.Buffer().Selection()
	}
	if len(text) > ltMaxBytes {
		t.setStatus(T("That is more text than one LanguageTool check takes (20KB). Select a scene or a passage and check that."))
		return
	}
	t.setStatus(T("Asking LanguageTool…"))
	go func() {
		matches, err := languageToolCheck(context.Background(),
			s.GetString(ltBasePref), languageToolLanguageFor(t.docLanguage), text)
		t.uiRun(func() {
			if err != nil {
				t.setStatus(err.Error())
				return
			}
			if len(matches) == 0 {
				t.setStatus(T("LanguageTool found nothing to flag in that text."))
				return
			}
			var rows []tuiRow
			for _, m := range matches {
				m := m
				text := m.Message
				if len(m.Replacements) > 0 {
					text += " → " + strings.Join(m.Replacements, ", ")
				}
				rows = append(rows, tuiRow{text: text, act: func() {
					if len(m.Replacements) > 0 {
						t.ed.Replace(base+m.Offset, base+m.Offset+m.Length, m.Replacements[0])
						t.list = nil
						t.spellRefresh()
						t.setStatus(t.correctionSaid(T("Applied %q. Run the check again for the rest — offsets move as text changes.", m.Replacements[0])))
					}
				}})
			}
			t.showList(&tuiList{title: T("LanguageTool"), rows: rows,
				keys: T("Enter: apply the first suggestion")})
		})
	}()
}
