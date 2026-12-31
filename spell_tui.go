// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// Spell-check in the terminal, the window's equal: unknown words
// underlined orange in the text (tui_term.go drawText), :spell
// the list with suggestions (Enter goes to the word, 1-3 take a
// suggestion, a adds to the dictionary, i ignores), :spell-toggle,
// :spell-settings with arguments for language, dictionary
// download and LanguageTool (custom URL included), and
// :languagetool for the explicit check. Headless-safe: nothing
// here needs a window, and a missing dictionary accuses nobody.

// spellEnsure sets the lazy scan up (spell_lazy.go), the
// cursor's neighbourhood scanned now.
func (t *tuiSession) spellEnsure() bool {
	line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	return t.spellEnsureRange(max(line-80, 0), line+80)
}

// spellEnsureRange is spellEnsure with lines [from, to] as the
// viewport scanned synchronously.
func (t *tuiSession) spellEnsureRange(from, to int) bool {
	text := t.ed.Text()
	return t.spell.spellEnsure(text, t.ed.Buffer().Rev(), t.markdown, t.docLanguage, func() {
		t.uiRun(func() {}) // wake the terminal to redraw with new underlines
	}, from, to)
}

// spellIssues are the unknown words found so far.
func (t *tuiSession) spellIssues() []spellIssue {
	if !t.spellEnsure() {
		return nil
	}
	return t.spell.spellKnown()
}

// spellSpans are the issues on lines [from, to] as rune offsets,
// for drawing: that range is scanned now (bounded), the rest
// fills in behind it.
func (t *tuiSession) spellSpansIn(from, to int) [][2]int {
	if !t.spellEnsureRange(from, to) {
		return nil
	}
	t.spell.spellScanRange(from, to) // already set up: this range now
	issues, starts := t.spell.spellKnownIn(from, to)
	var spans [][2]int
	for _, is := range issues {
		if is.Line < len(starts) {
			spans = append(spans, [2]int{starts[is.Line] + is.Start, starts[is.Line] + is.End})
		}
	}
	return spans
}

func (t *tuiSession) spellSpans() [][2]int {
	line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	return t.spellSpansIn(max(line-80, 0), line+80)
}

func (t *tuiSession) spellRefresh() {
	t.spell.spellInvalidate()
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
	t.spell.spellPatchReplace(is, with, t.ed.Buffer().Rev(), len(t.ed.Text()))
	// recorded in the open revision set when revisions are on,
	// as in the window; Undo rejects it
	t.setStatus(t.correctionSaid(T("Fixed %q → %q", is.Word, with)))
}

// spellReplaceAll is the window's, in the terminal: a grouped
// misspelling fixed everywhere at once, one undo step.
func (t *tuiSession) spellReplaceAll(word, with string) {
	edits := spellWordEdits(t.ed.Text(), t.markdown, t.dialect().TitleKey, word, with)
	if len(edits) == 0 {
		return
	}
	t.shareEditsFirst(edits) // a shared script gets the small edits, not one diff
	t.ed.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			for i := len(edits) - 1; i >= 0; i-- {
				replaceLeast(b, edits[i].start, edits[i].end, edits[i].text)
			}
		})
	})
	t.spellRefresh()
	t.setStatus(t.correctionSaid(T("Fixed %q → %q in %s (one undo step)", word, with, TN(len(edits), "%d place", "%d places"))))
}

// showSpellList is :spell — the unknown words a page at a time
// (lazy: further chunks scan only for the More row); Enter goes
// to the word, 1-3 take a suggestion, a adds, i ignores. Add,
// ignore and suggestions patch the cache in place — no rescan.
func (t *tuiSession) showSpellList() { t.showSpellListPage(0) }

func (t *tuiSession) showSpellListPage(skip int) {
	if !t.spellEnsure() {
		t.setStatus(T("No dictionary is installed yet: :spell-settings download en (or your language)"))
		return
	}
	issues, more := t.spell.spellPage(skip, 8)
	if len(issues) == 0 && skip > 0 {
		t.showSpellListPage(max(skip-spellPageSize, 0))
		return
	}
	if len(issues) == 0 && !more {
		t.setStatus(T("Spelling: no unknown words"))
		return
	}
	groups := spellGroups(issues)
	var rows []tuiRow
	for _, g := range groups {
		g := g
		is := g.first
		sugs := t.spell.spellSuggest(g.word, 3)
		text := fmt.Sprintf("%s (line %d)", g.word, is.Line+1)
		if g.count > 1 {
			text = fmt.Sprintf("%s ×%d (line %d)", g.word, g.count, is.Line+1)
		}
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
	if len(issues) == 0 && more {
		rows = append(rows, tuiRow{text: T("None in the part scanned so far.")})
	}
	if more {
		label := T("More unknown words…")
		if len(issues) == 0 {
			label = T("Scan further…")
		}
		rows = append(rows, tuiRow{text: label, act: func() {
			t.list = nil
			t.showSpellListPage(skip + len(issues))
		}})
	}
	if skip > 0 {
		rows = append(rows, tuiRow{text: T("Previous page"), act: func() {
			t.list = nil
			t.showSpellListPage(max(skip-spellPageSize, 0))
		}})
	}
	title := T("Spelling")
	if len(issues) == 0 && more {
		title = T("Spelling (more below)")
	} else if skip > 0 || more {
		title = T("Spelling %d–%d%s", skip+1, skip+len(issues),
			map[bool]string{true: T(" (more below)"), false: ""}[more])
	}
	t.showList(&tuiList{
		title: title,
		rows:  rows,
		keys:  T("Enter: go to it · 1-3: fix it everywhere · a: add to dictionary · i: ignore"),
		more: func(k tuiKey, row int) bool {
			if row < 0 || row >= len(groups) {
				return false
			}
			g := groups[row]
			reopen := func() { t.list = nil; t.showSpellListPage(skip) }
			switch {
			case k.r >= '1' && k.r <= '3':
				sugs := t.spell.spellSuggest(g.word, 3)
				if int(k.r-'1') < len(sugs) {
					t.spellReplaceAll(g.word, sugs[k.r-'1'])
					reopen()
					return true
				}
			case k.r == 'a':
				if err := addPersonalWord(g.word); err != nil {
					t.setStatus(T("Could not add %q to your dictionary: %v", g.word, err))
				} else {
					t.setStatus(T("Added %q to your dictionary", g.word))
				}
				t.spell.spellRemoveWord(g.word) // in place: no rescan
				reopen()
				return true
			case k.r == 'i':
				t.spell.spellIgnoreWord(g.word) // in place: no rescan
				reopen()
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
