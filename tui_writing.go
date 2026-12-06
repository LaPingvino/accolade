// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The writing pickers and Fix-Up in the terminal (docs/TUI.md), through
// the window's code (writing_ask.go, fixup_model.go): Character Name…
// and Inside or Outside… as lists, New Character, New Scene… (and from
// a beat), an unsorted note and a Markdown table asked, Fix Lines Like
// This… as a list of what the window's dialog shows, the Fix-Up tab's
// commands.

// tuiWritingRuns are the commands the terminal gives through the
// pickers' shared code.
func tuiWritingRuns() map[string]func(t *tuiSession, arg string) error {
	return map[string]func(t *tuiSession, arg string) error{
		"write.character": func(t *tuiSession, arg string) error {
			if arg = strings.TrimSpace(arg); arg != "" {
				insertCueIn(t, strings.ToUpper(arg))
				return nil
			}
			t.showPicks(cmd("write.character").labelIn(t.cmdEnv()), characterPicks(t, func() { askNewCharacterIn(t, nil) }))
			return nil
		},
		"write.place": func(t *tuiSession, arg string) error {
			picks := placePicks(t, func() { askNewSceneIn(t) }, func() {
				if err := t.languageArg(""); err != nil {
					t.setStatus(err.Error())
				}
			}, t.toggleDefaultLanguage)
			if arg = strings.TrimSpace(arg); arg != "" { // a word of them: INT., EXT.
				for _, p := range picks {
					if p.writes && strings.EqualFold(strings.Trim(p.label, ". "), strings.Trim(arg, ". ")) {
						p.do()
						return nil
					}
				}
				return fmt.Errorf(T(":%s has no %q (Tab lists them)"), "inside-outside", arg)
			}
			t.showPicks(cmd("write.place").labelIn(t.cmdEnv()), picks)
			return nil
		},
		"write.newScene": func(t *tuiSession, _ string) error { askNewSceneIn(t); return nil },
		"revision.newScene": func(t *tuiSession, _ string) error {
			it, ok := t.itemHere(T("New Scene"))
			if !ok {
				return nil
			}
			if it.Kind != openBeat {
				return errors.New(T("New Scene from a beat: the cursor on a synopsis no scene grew from"))
			}
			t.ed.SetCursorOffset(it.Start)
			askNewSceneIn(t)
			return nil
		},
		"write.newCharacter": func(t *tuiSession, arg string) error {
			if t.markdown {
				return errors.New(T("In a Markdown document a character is whoever the text names: write them in"))
			}
			if name := strings.TrimSpace(arg); name != "" {
				if speaks(t.ed.Text(), t.sceneStarts(), name) {
					insertCueIn(t, strings.ToUpper(name))
				} else {
					writeNewCharacterIn(t, name)
				}
				return nil
			}
			askNewCharacterIn(t, nil)
			return nil
		},
		"write.unsortedNote": func(t *tuiSession, arg string) error {
			if arg = strings.TrimSpace(arg); arg != "" {
				addUnsortedIn(t, arg)
				return nil
			}
			askerOf(t).askText(cmd("write.unsortedNote").labelIn(t.cmdEnv()), T("A note about the whole script"), "", nil, func(note string) { addUnsortedIn(t, note) })
			return nil
		},
		"md.table": func(t *tuiSession, arg string) error {
			if f := strings.Fields(arg); len(f) == 2 { // :table 3 4
				r, err1 := strconv.Atoi(f[0])
				c, err2 := strconv.Atoi(f[1])
				if err1 != nil || err2 != nil || r < 0 || c < 1 || r > 100 || c > 20 {
					return errors.New(T("a table has 0 to 100 rows and 1 to 20 columns"))
				}
				t.ed.Edit(func(b *buffer.Buffer) { insertTable(b, r, c) })
				return nil
			}
			askTableIn(t, nil)
			return nil
		},
		// Fix Lines Like This… and the Fix-Up tab
		"edit.fixLines": func(t *tuiSession, _ string) error {
			if t.markdown {
				return errors.New(T("Fix Lines is a screenplay's: a Markdown document has no elements to set right"))
			}
			t.showFixLines(newFixModel(t), 0)
			return nil
		},
		"fixup.applyRules": func(t *tuiSession, _ string) error {
			cs := scriptCorrections(t.ed.Text())
			if len(cs) == 0 {
				return errors.New(T("The script keeps no corrections yet: Fix Lines Like This… makes one"))
			}
			askApplySavedIn(t, cs, nil)
			return nil
		},
		"fixup.checkText": func(t *tuiSession, _ string) error {
			p, say := t.importedPDF()
			if say != "" {
				return errors.New(say)
			}
			t.setStatus(garbledReport(filepath.Base(p), pdfPagesOf(p)))
			return nil
		},
		"fixup.ocrAgain": func(t *tuiSession, _ string) error { return t.ocrAgain() },
		"fixup.done": func(t *tuiSession, _ string) error {
			t.fixupFrom = ""
			t.setStatus(doneFixingSaid())
			return nil
		},
	}
}

// showPicks lists a picker's rows; Enter takes one.
func (t *tuiSession) showPicks(title string, picks []pickItem) {
	l := &tuiList{title: title}
	for _, p := range picks {
		switch {
		case p.sep:
			l.rows = append(l.rows, tuiRow{})
		case p.checked:
			l.rows = append(l.rows, tuiRow{text: "[x] " + p.label, act: p.do})
		default:
			l.rows = append(l.rows, tuiRow{text: p.label, act: p.do})
		}
	}
	t.showList(l)
}

// setCarried makes c the formats carried with the script, format the
// one it is in (format_local.go), as the window's.
func (t *tuiSession) setCarried(c *carriedConf, format string) {
	t.carried, t.ownFormat = c, format
	t.applyFormat()
}

// showFixLines is Fix Lines Like This… as a list, the cursor on row at:
// the example and Change It To, the correction in words and its fields
// to edit, what it matches and what they become, Keep it with the
// script, Apply; then the corrections there are, each to load.
func (t *tuiSession) showFixLines(m *fixModel, at int) {
	again := func(row int) func() { return func() { t.showFixLines(m, row) } }
	l := &tuiList{title: cmd("edit.fixLines").labelIn(t.cmdEnv()),
		keys: T("Enter: change or take · a: apply · c: copy to My Corrections · d: remove · Escape: close")}
	row := func(text string, act func()) int {
		l.rows = append(l.rows, tuiRow{text: text, act: act})
		return len(l.rows) - 1
	}
	note := func(text string) {
		for _, line := range wrapRows(text, tuiWrap) {
			row("    "+line, nil)
		}
	}
	row(T("Line like this")+": "+m.example, nil)
	var change int
	change = row(T("Change it to")+": "+m.change, func() {
		askerOf(t).askText(T("Change it to"), T("Change it to"), strings.ReplaceAll(m.change, "\n", " ⏎ "), nil, func(s string) {
			m.learn(strings.ReplaceAll(s, " ⏎ ", "\n"))
			t.showFixLines(m, change)
		})
		t.line.esc = again(change)
	})
	if m.learned != "" {
		note(m.learned)
	}
	row("", nil)
	var edit int
	edit = row(T("The correction")+": "+T("Edit…"), func() {
		askerOf(t).askForm(askForm{title: T("The correction"), ok: T("OK"), fields: correctionFields(m.rule)}, func(fs []askField) {
			m.rule = correctionOfFields(fs, m.rule)
			m.update()
			t.showFixLines(m, edit)
		})
	})
	note(m.words)
	note(m.count)
	if m.formatNote != "" {
		note(m.formatNote)
	}
	for k, ch := range m.changes {
		if k == fixPreviewMax {
			row("  "+T("… and %d more", len(m.changes)-fixPreviewMax), nil)
			break
		}
		was, now := fixChangeLines(ch.Before, ch.After)
		row("  "+was, nil)
		row("  "+now, nil)
	}
	check := func(on bool) string { return fieldValue(askField{kind: askCheck, on: on}) + " " }
	var keep, same int
	keep = row(check(m.keep)+T("Keep it with the script"), func() { m.setKeep(!m.keep); t.showFixLines(m, keep) })
	switch {
	case m.sameOffer:
		same = row(check(m.sameOn)+T("Keep the page as it was"), func() { m.sameOn = !m.sameOn; t.showFixLines(m, same) })
		note(m.sameWhat)
	case m.sameNote != "":
		note(m.sameNote)
	}
	apply := func() {
		if len(m.changes) == 0 {
			t.setStatus(cmp.Or(m.count, T("Choose what it does to the lines.")))
			return
		}
		said, ok := m.apply()
		if !ok {
			return
		}
		t.list = nil
		t.setStatus(said)
	}
	applyRow := row("[ "+T("Apply")+" ]", apply)
	if len(m.changes) > 0 {
		l.rows[applyRow].text = "[ " + T("Apply to %d", len(m.changes)) + " ]"
	}
	// the corrections there are, each to load (d removes one's own)
	own, mine, ready := fixLists(t.ed.Text())
	removes := map[int]func(){}
	listed := func(title string, items []fixListed, none string) {
		row("", nil)
		row(title, nil)
		if len(items) == 0 && none != "" {
			note(none)
		}
		for _, o := range items {
			r := row("  "+o.title, func() {
				m.setRule(o.c, o.index)
				t.showFixLines(m, edit)
			})
			switch {
			case o.index >= 0:
				removes[r] = func() { removeScriptCorrectionIn(t, o.index); m.update(); t.showFixLines(m, r) }
			case o.mine != "":
				removes[r] = func() {
					askerOf(t).askYesNo(T("Remove From My Corrections"), T("%s out of your lexington.toml? Scripts that keep it in their Fix-Up block keep their copy.", o.mine),
						T("Remove"), T("Cancel"), false, func(a answer) {
							if a == answerYes {
								if err := removeMyCorrection(o.mine); err != nil {
									t.setStatus(err.Error())
								}
							}
							t.showFixLines(m, r)
						})
				}
			}
		}
	}
	listed(T("This script's (%d)", len(own)), own, T("None yet: a correction applied with Keep it with the script ticked is kept here."))
	if len(own) > 0 {
		row("  "+T("Apply Them All Again…"), func() {
			askApplySavedIn(t, scriptCorrections(t.ed.Text()), func() { t.list = nil })
		})
	}
	listed(T("My Corrections (%d)", len(mine)), mine, T("None yet: Copy to My Corrections… keeps the correction above for every script, in your lexington.toml."))
	listed(T("Ready-made"), ready, "")
	l.more = func(k tuiKey, r int) bool {
		if k.ctrl || k.alt || k.name != "" {
			return false
		}
		switch k.r {
		case 'a':
			apply()
		case 'c':
			if m.rule.Validate() != nil {
				t.setStatus(m.count)
				return true
			}
			name := correctionTitle("", m.rule)
			askerOf(t).askText(T("Copy to My Corrections"), T("Name"), name, nil, func(n string) {
				n = strings.TrimSpace(n)
				key, err := saveMyCorrection(n, m.rule)
				t.showFixLines(m, r)
				if err != nil {
					t.setStatus(err.Error())
					return
				}
				t.setStatus(T("%s is one of My Corrections now (%s in your lexington.toml), for every script", n, key))
			})
			t.line.esc = again(r)
		case 'd':
			if rm := removes[r]; rm != nil {
				rm()
			}
		default:
			return false
		}
		return true
	}
	t.showList(l)
	l.at = max(min(at, len(l.rows)-1), 0)
}

// ocrAgain is Read with OCR Again…: the imported PDF read again, its
// scans (and the pages whose text looks garbled) with OCR in the
// language chosen, asked first if the script changed since the import;
// the corrections it keeps are offered again after it.
func (t *tuiSession) ocrAgain() error {
	p, say := t.importedPDF()
	if say != "" {
		return errors.New(say)
	}
	n := pdfPagesOf(p)
	if n.scanned+n.garbled == 0 {
		t.setStatus(garbledReport(filepath.Base(p), n))
		return nil
	}
	langs, _ := ocrLanguages()
	if len(langs) == 0 {
		return errors.New(T("There is no OCR here to read the scanned pages with"))
	}
	read := func() {
		guess := t.guessOCRLanguage(languageOf(p), langs)
		labels := make([]string, len(langs))
		chosen := 0
		for i, c := range langs {
			labels[i] = ocrLanguageLabel(c)
			if c == guess {
				chosen = i
			}
		}
		askerOf(t).askChoice(T("Read the Scanned Pages"), labels, chosen, func(i int) {
			how := pdfRead{ctx: context.Background(), ocrLang: langs[i], ocrText: n.garbled > 0}
			how.progress = func(k, pages int) { t.tell(T("Read %d of %d pages", k, pages)) }
			r, err := t.readFile(p, how)
			if err != nil {
				t.setStatus(err.Error())
				return
			}
			t.show(r)
		})
	}
	if t.ed.Text() == t.filledWith {
		read()
		return nil
	}
	askerOf(t).askYesNo(T("Read the PDF Again"),
		T("The script as changed since the import is replaced by the PDF read again. The rules kept in its Fix-Up block are offered again after it."),
		T("Read"), T("Cancel"), false, func(a answer) {
			if a == answerYes {
				read()
			}
		})
	return nil
}
