// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/LaPingvino/lexington/fix"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// Fix Lines Like This… in either front end (docs/TUI.md): what the
// window's dialog (fixup_dialog.go) and the terminal's list
// (tui_fixup.go) both show, without Fyne. The line the cursor is on is
// the example; the correction it suggests (fix.Propose), or the one
// that changes it as Change It To has it (fix.Learn), is the rule, each
// of its fields editable; the rule is said in plain words, its matches
// counted and what they become listed; Apply makes the change in one
// undo step and keeps the rule in the script's /* Fix-Up */ block.

// fixModel is Fix Lines' state.
type fixModel struct {
	s session
	// example is the cursor's line, exampleLine its line (from 0, -1
	// none); change is Change It To's text, learned what it found
	example     string
	exampleLine int
	// within are the selected lines the rule applies in (opened with
	// a selection: Fix Lines within it); nil: the whole script
	within  [][2]int
	change  string
	learned string
	// rule is the correction in the editor; scriptIndex the script's own
	// it is (from 0), -1 none
	rule        rules.Correction
	scriptIndex int
	// keep: Keep it with the script; sameOn: Keep the page as it was
	keep, sameOn bool
	// what update found: the rule in words, its count (wrong: an error),
	// whether it is valid, its changes and the lines it matched; the
	// format's emphasis no rule takes off; the format offered to keep the
	// page as it was (sameOffer, sameWhat) or said joined (sameNote)
	words, count string
	wrong, valid bool
	changes      []fix.TextChange
	matched      []int
	formatNote   string
	sameOffer    bool
	sameWhat     string
	sameNote     string
}

// newFixModel is Fix Lines on the session's cursor line, the correction
// it suggests proposed.
func newFixModel(s session) *fixModel {
	line, at := cursorLineIn(s.scriptEditor())
	m := &fixModel{s: s, example: strings.TrimSpace(line), exampleLine: at, scriptIndex: -1, sameOn: true}
	if e := s.scriptEditor(); e != nil && e.Buffer().HasSelection() {
		for _, l := range selectedLineSet(e.Buffer()) {
			if n := len(m.within); n > 0 && m.within[n-1][1] == l-1 {
				m.within[n-1][1] = l
			} else {
				m.within = append(m.within, [2]int{l, l})
			}
		}
	}
	m.change = m.example
	if p := s.prefs(); p != nil {
		m.keep = !p.GetBoolean(fixRememberPref) // on unless switched off
	}
	if m.within != nil {
		m.keep = false // a rule for the selection: keeping it would fix the whole script next time
		// the example is the selection's first line with text: the
		// cursor may be at its far end
		e := s.scriptEditor()
		for _, r := range m.within {
			for l := r[0]; l <= r[1]; l++ {
				if line := e.Buffer().Line(l); strings.TrimSpace(line) != "" {
					m.example, m.exampleLine = strings.TrimSpace(line), l
					m.change = m.example
					goto proposed
				}
			}
		}
	}
proposed:
	m.propose()
	return m
}

// cursorLineIn is e's line the cursor is on (the first line with text
// from there on, if it is blank), and its index; -1 for none.
func cursorLineIn(e *editor.ScriptEditor) (string, int) {
	b := e.Buffer()
	line, _ := b.Position(b.Cursor())
	for i := line; i < b.LineCount() && i < line+20; i++ {
		if l := b.Line(i); strings.TrimSpace(l) != "" {
			return l, i
		}
	}
	return b.Line(line), -1
}

// lang is what the fixer reads the script with.
func (m *fixModel) lang() rules.Language { return m.s.doc().fixLanguage() }

// rowsAndLine are the script's rows (its body's, read as the fixer reads
// it) and the row read from line (from 0; nil if none).
func (m *fixModel) rowsAndLine(text string, line int) (lex.Screenplay, *lex.Line) {
	rows := fix.Rows(text, m.lang())
	for i := range rows {
		if rows[i].Source-1 == line && strings.TrimSpace(rows[i].Contents) != "" {
			return rows, &rows[i]
		}
	}
	return rows, nil
}

// propose makes the correction the example suggests the rule.
func (m *fixModel) propose() {
	rows, row := m.rowsAndLine(m.s.scriptEditor().Text(), m.exampleLine)
	if row == nil {
		m.setRule(rules.Correction{Join: "blank", Pattern: "<unfinished>", On: []string{"action"}}, -1)
		return
	}
	m.setRule(fix.Propose(*row, rows), -1)
}

// learn makes the correction that changes the example to after, for
// every line like it, the rule; the example as it is proposes again.
func (m *fixModel) learn(after string) {
	m.change = after
	text := m.s.scriptEditor().Text()
	_, row := m.rowsAndLine(text, m.exampleLine)
	if row == nil {
		return
	}
	after = strings.TrimSpace(after)
	if after == m.example {
		m.learned = ""
		m.propose()
		return
	}
	// the text with the line changed, read again: what the new lines are
	lines := strings.Split(text, "\n")
	var newLines []string
	if after != "" {
		newLines = strings.Split(after, "\n")
	}
	changed := strings.Join(slices.Concat(lines[:m.exampleLine], newLines, lines[m.exampleLine+1:]), "\n")
	rows, _ := m.rowsAndLine(changed, -1)
	var made lex.Screenplay
	for _, r := range rows {
		if l := r.Source - 1; l >= m.exampleLine && l < m.exampleLine+len(newLines) {
			made = append(made, r)
		}
	}
	c, ok := fix.Learn(*row, made, fix.EnvOf(m.lang()))
	m.learned = T("No correction does just that: the nearest is below, to change by hand.")
	if ok {
		m.learned = T("The correction below does just that.")
	}
	m.rule = c
	m.update()
}

// setRule makes c the rule; at is the script's own it is (from 0), -1
// for none.
func (m *fixModel) setRule(c rules.Correction, at int) {
	m.scriptIndex = at
	m.rule = c
	m.update()
}

// update says the rule in plain words, counts its matches and finds
// what they become.
func (m *fixModel) update() {
	c := m.rule
	m.changes, m.matched, m.formatNote = nil, nil, ""
	m.sameOffer, m.sameWhat, m.sameNote = false, "", ""
	m.valid, m.wrong = false, false
	if err := c.Validate(); err != nil {
		m.words = correctionWordsOrNot(c)
		m.count, m.wrong = correctionError(c, err), true
		return
	}
	m.words = correctionWords(c)
	m.valid = true
	_, res, err := fix.CorrectText(m.s.scriptEditor().Text(), m.lang(), c)
	if err != nil {
		m.count, m.wrong = T("The regular expression does not read: %s", err.Error()), true
		return
	}
	m.changes, m.matched = res.Changes, res.Matched
	if m.within != nil {
		m.changes, m.matched = nil, nil
		for _, l := range res.Matched {
			if m.inWithin(l) {
				m.matched = append(m.matched, l)
			}
		}
		for _, ch := range res.Changes {
			if m.inWithin(ch.Line) {
				m.changes = append(m.changes, ch)
			}
		}
	}
	switch {
	case m.within != nil && len(m.matched) == 0:
		m.count = T("No line in the selection matches.")
	case m.within != nil && len(m.changes) == len(m.matched):
		m.count = T("%s in the selection, lit in the script.", matchCount(len(m.matched)))
	case m.within != nil:
		m.count = T("%s in the selection, lit in the script; %d of them change.", matchCount(len(m.matched)), len(m.changes))
	case len(res.Matched) == 0:
		m.count = T("No line matches.")
	case len(res.Changes) == len(res.Matched):
		m.count = T("%s, lit in the script.", matchCount(len(res.Matched)))
	default:
		m.count = T("%s, lit in the script; %d of them change.", matchCount(len(res.Matched)), len(res.Changes))
	}
	d := m.s.doc()
	m.formatNote = fixFormatNoteFor(d, d.currentScriptFormat(), c)
	if e := sameLineElement(c); e != "" && len(res.Changes) > 0 {
		words := T(correctionElementWords[e])
		if joinsLine(d.currentScriptFormat(), e) {
			m.sameNote = T("The script's format prints %s on the line before them: the page looks as it did.", words)
		} else {
			name := sameLineFormat(d.lex().format(d.scriptFormatKey()), e).Name
			m.sameOffer, m.sameWhat = true, T("%s printed on the line before them, in a format of the script's own: %s", upperFirst(words), name)
		}
	}
}

// setKeep is Keep it with the script, remembered for the next time.
func (m *fixModel) setKeep(on bool) {
	m.keep = on
	if p := m.s.prefs(); p != nil {
		p.SetBoolean(fixRememberPref, !on)
	}
}

// inWithin reports whether line is in the selection Fix Lines was
// opened with.
func (m *fixModel) inWithin(line int) bool {
	for _, r := range m.within {
		if line >= r[0] && line <= r[1] {
			return true
		}
	}
	return false
}

// apply makes the rule's change in one undo step, keeps the rule if
// asked and uses the format that keeps the page as it was if asked: what
// it did, said; false if the rule is not one to apply.
func (m *fixModel) apply() (string, bool) {
	c := m.rule
	if c.Validate() != nil {
		return "", false
	}
	var n int
	if m.within == nil {
		n = applyCorrectionsIn(m.s, []rules.Correction{c}, m.keep, m.scriptIndex)
	} else {
		e := m.s.scriptEditor()
		text := e.Text()
		run, err := runCorrection(text, m.lang(), c)
		if err != nil {
			return "", false
		}
		on := make([]bool, len(run.changes))
		for k, ch := range run.changes {
			on[k] = m.inWithin(ch.Line)
			if on[k] {
				n++
			}
		}
		if n > 0 || m.keep {
			writeCorrectedIn(e, text, run.with(on), []rules.Correction{c}, m.keep, m.scriptIndex)
		}
	}
	kept := ""
	if m.keep {
		kept = T("; the correction is kept in the script's Fix-Up block")
	}
	if e := sameLineElement(c); e != "" && m.sameOffer && m.sameOn {
		kept += T("; it prints in %s", useSameLineFormatIn(m.s, e))
	}
	return T("Fix Lines: %s, one undo step%s", TN(n, "%d change", "%d changes"), kept), true
}

// fixListed is a correction Fix Lines lists to load: the script's own
// (index from 0), one of My Corrections (mine: its key), or a ready-made
// one.
type fixListed struct {
	title string
	c     rules.Correction
	index int
	mine  string
}

// fixLists are the corrections there are: the script's own, My
// Corrections, the ready-made ones (one's own of a preset's name is it).
func fixLists(text string) (own, mine, ready []fixListed) {
	for k, c := range scriptCorrections(text) {
		own = append(own, fixListed{title: fmt.Sprintf("%d. %s", k+1, correctionTitle("", c)), c: c, index: k})
	}
	ms := lexSettings.Corrections
	for _, k := range slices.Sorted(maps.Keys(ms)) {
		mine = append(mine, fixListed{title: correctionTitle(k, ms[k]), c: ms[k], index: -1, mine: k})
	}
	presets := rules.CorrectionPresets()
	for _, k := range rules.CorrectionPresetKeys() {
		if _, over := ms[k]; over {
			continue
		}
		ready = append(ready, fixListed{title: correctionTitle(k, presets[k]), c: presets[k], index: -1})
	}
	return own, mine, ready
}

// removeScriptCorrectionIn takes the script's own correction k (from 0)
// out of its Fix-Up block, one undo step.
func removeScriptCorrectionIn(s session, k int) {
	cs := scriptCorrections(s.scriptEditor().Text())
	if k < 0 || k >= len(cs) {
		return
	}
	setScriptCorrectionsIn(s.scriptEditor(), slices.Delete(cs, k, k+1))
}

// applyCorrectionsIn applies corrections to the session's script, one
// after the other, in one undo step, and keeps them in its Fix-Up block
// if keep (a single one in place of the script's own at, from 0, when at
// >= 0); it is how many places changed.
func applyCorrectionsIn(s session, cs []rules.Correction, keep bool, at int) int {
	e := s.scriptEditor()
	text := e.Text()
	out, counts := applyCorrectionsTo(text, s.doc().fixLanguage(), cs)
	n := 0
	for _, c := range counts {
		n += c
	}
	if n == 0 && !keep {
		return 0
	}
	writeCorrectedIn(e, text, out, cs, keep, at)
	return n
}

// writeCorrectedIn puts out in place of text (what corrections made of
// it) in e, in one undo step, and keeps cs in its Fix-Up block if keep
// (as applyCorrectionsIn).
func writeCorrectedIn(e *editor.ScriptEditor, text, out string, cs []rules.Correction, keep bool, at int) {
	start, end, mid := changedSpan(text, out)
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			if out != text {
				b.Replace(start, end, mid)
			}
			if keep { // the block at the end, of the text as it is now
				for _, c := range cs {
					bs, be, block := withScriptCorrection(b.Text(), c, at)
					b.Replace(bs, be, block)
				}
			}
			if out != text { // (only the block written: the cursor stays, out of the block, which stays folded)
				b.SetCursor(min(start, b.Len()), false)
			}
		})
	})
}

// setScriptCorrectionsIn writes e's Fix-Up block anew, in one undo step.
func setScriptCorrectionsIn(e *editor.ScriptEditor, cs []rules.Correction) {
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			bs, be, block := withScriptCorrections(b.Text(), cs)
			if len(cs) == 0 {
				block = ""
			}
			b.Replace(bs, be, block)
		})
	})
}

// savedPlan is what applying cs again does to the session's script: a
// line for each (its words, its changes), and how many in all.
func savedPlan(s session, cs []rules.Correction) ([]string, int) {
	_, counts := applyCorrectionsTo(s.scriptEditor().Text(), s.doc().fixLanguage(), cs)
	var lines []string
	total := 0
	for k, c := range cs {
		lines = append(lines, fmt.Sprintf("%d. %s %s", k+1, correctionWords(c), TN(counts[k], "%d change", "%d changes")))
		total += counts[k]
	}
	return lines, total
}

// applySavedIn applies cs again (the script's corrections), one undo
// step, and says so.
func applySavedIn(s session, cs []rules.Correction) {
	n := applyCorrectionsIn(s, cs, false, -1)
	s.setStatus(T("The script's corrections applied again: %s, one undo step", TN(n, "%d change", "%d changes")))
}

// askApplySavedIn asks before applying the script's corrections again
// through the session's asker: how many places each changes, then one
// undo step for all.
func askApplySavedIn(s session, cs []rules.Correction, then func()) {
	lines, total := savedPlan(s, cs)
	if total == 0 {
		s.setStatus(T("The script's corrections change nothing: it is fixed up already"))
		return
	}
	askerOf(s).askYesNo(T("Apply the Script's Corrections Again"), T("%s\n\nOne undo step takes it all back.", strings.Join(lines, "\n")),
		T("Apply"), T("Cancel"), false, func(a answer) {
			if a != answerYes {
				return
			}
			applySavedIn(s, cs)
			if then != nil {
				then()
			}
		})
}

// carrier is a front end that takes a format carried with the script
// (format_local.go).
type carrier interface {
	setCarried(c *carriedConf, format string)
}

// useSameLineFormatIn makes the script's format, with element printed on
// the line before it, the script's own (a file-local format, kept with
// it as an imported one is), and is its name; one the script already has
// is used again.
func useSameLineFormatIn(s session, element string) string {
	w := s.doc()
	p := sameLineFormat(w.lex().format(w.scriptFormatKey()), element)
	c := &carriedConf{}
	if w.carried != nil {
		c.lex, c.formats = w.carried.lex, maps.Clone(w.carried.formats)
	}
	if c.formats == nil {
		c.formats = map[string][]byte{}
	}
	c.formats[p.Key] = rules.FormatFile(p)
	if cr, ok := s.(carrier); ok {
		cr.setCarried(c, p.Key)
	}
	if w.bundle != nil && carriesConf(w.currentFile) {
		w.hasChanges = true // its info.json names it
	}
	return p.Name
}

// correctionFields are a correction's fields as the asker asks them (the
// terminal's Edit the Correction…; the window has its own widgets): the
// elements as checks, then the lines it matches, then what it does.
func correctionFields(c rules.Correction) []askField {
	es := c.Elements()
	var fs []askField
	fs = append(fs, askField{kind: askNote, note: T("Lines it matches")})
	for _, k := range fixElementKeys {
		fs = append(fs, askField{kind: askCheck, note: T(elementLabels[k]), on: slices.Contains(es, k)})
	}
	choose := func(label string, values, labels []string, v string) askField {
		f := askField{label: label, kind: askChoice, choices: append([]string{"—"}, trAll(labels)...)}
		f.chosen = max(slices.Index(values, strings.ToLower(v))+1, 0)
		return f
	}
	e, _ := rules.CorrectionElement(c.Element)
	fs = append(fs,
		askField{label: T("Pattern"), kind: askText, text: c.Pattern},
		askField{label: T("Regular expression"), kind: askText, text: c.Regexp},
		choose(T("Emphasis"), fixEmphases, fixEmphasisLabels, c.Emphasis),
		askField{kind: askNote, note: T("What it does")},
		askField{label: T("Rewrite as"), kind: askText, text: c.Result, placeholder: T("as it is")},
		choose(T("Remove emphasis"), rules.CorrectionRemoves, fixRemoveLabels, c.RemoveEmphasis),
		askField{label: T("Spaces"), kind: askCheck, note: T("Runs of spaces made one"), on: c.Spaces != ""},
		choose(T("Split off"), rules.CorrectionSplits, fixSplitLabels, c.Split),
		choose(T("Case"), rules.CorrectionCases, fixCaseLabels, c.Case),
		choose(T("Make it"), fixElementKeys, correctionElementNames(fixElementKeys), e),
		askField{label: T("Cue above it"), kind: askText, text: c.Cue, placeholder: T("none")},
		choose(T("Join"), rules.CorrectionJoins, fixJoinLabels, c.Join),
		askField{kind: askCheck, note: T("Take the lines out (page debris)"), on: c.Drop},
	)
	return fs
}

// correctionOfFields is the correction correctionFields' fields say, its
// name and description base's.
func correctionOfFields(fs []askField, base rules.Correction) rules.Correction {
	c := rules.Correction{Name: base.Name, Description: base.Description, Inverts: base.Inverts}
	for i, k := range fixElementKeys {
		if fs[1+i].on {
			c.On = append(c.On, k)
		}
	}
	f := fs[1+len(fixElementKeys):]
	value := func(f askField, values []string) string {
		if f.chosen > 0 && f.chosen <= len(values) {
			return values[f.chosen-1]
		}
		return ""
	}
	c.Pattern, c.Regexp = f[0].text, f[1].text
	c.Emphasis = value(f[2], fixEmphases)
	c.Result = f[4].text
	c.RemoveEmphasis = value(f[5], rules.CorrectionRemoves)
	if f[6].on {
		c.Spaces = "collapse"
	}
	c.Split = value(f[7], rules.CorrectionSplits)
	c.Case = value(f[8], rules.CorrectionCases)
	c.Element = value(f[9], fixElementKeys)
	c.Cue = f[10].text
	c.Join = value(f[11], rules.CorrectionJoins)
	c.Drop = f[12].on
	return c
}

// The choices' values and labels, the window's selects' and the
// asker's.
var (
	fixEmphases       = []string{"underline", "bold", "italic", "any"}
	fixEmphasisLabels = []string{TL("underlined"), TL("in bold"), TL("in italics"), TL("with emphasis")}
	fixRemoveLabels   = []string{TL("Underlining"), TL("Bold"), TL("Italics"), TL("All emphasis")}
	fixSplitLabels    = []string{TL("A parenthetical at its end"), TL("What follows its first colon")}
	fixCaseLabels     = []string{TL("Capitals"), TL("Small letters"), TL("Each word capitalised")}
	fixJoinLabels     = []string{TL("The lines of its paragraph"), TL("The next paragraph, across a blank line"), TL("Words broken by hyphens")}
)

// fixChangeLines are a change as two lines: the lines as they are, and
// what they become.
func fixChangeLines(before, after []string) (string, string) {
	show := func(ls []string) string {
		var p []string
		for _, l := range ls {
			if strings.TrimSpace(l) != "" {
				p = append(p, strings.TrimSpace(l))
			}
		}
		if len(p) == 0 {
			return T("(taken out)")
		}
		s := strings.Join(p, " ⏎ ")
		if r := []rune(s); len(r) > 160 {
			s = string(r[:160]) + "…"
		}
		return s
	}
	return show(before), "→ " + show(after)
}
