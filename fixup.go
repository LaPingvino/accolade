// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/LaPingvino/lexington/fix"
	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/rules"
)

// Fix Lines (Joop, 2026-12-03: "a sturdier correction model, and build
// the list on top, like the other format etc things"). An imported
// script comes out of a PDF, a scan or another program with its own
// conventions ("Scene 6 - int. day -" headings, names glued to their
// parentheticals, a template's underlining); a correction sets one of
// them right everywhere at once. It is Lexington's (rules.Correction,
// package fix): an explicit rule, what lines it matches and what it does
// to them, shown in plain words and editable field by field, so the
// command line's -fix does the same. Ready-made ones (Lexington's
// presets), one's own (My Corrections, in lexington.toml) and the
// script's own (its /* Fix-Up */ block, to apply again after a
// re-import) are listed together; fix-by-example makes one from a line
// changed by hand (fix.Learn). Nothing changes without the writer's
// Apply, previewed first, in one undo step.
//
// This file is the part without Fyne: the script's corrections, the
// words they are shown in. fixup_dialog.go is the dialog.

// fixUpMarks are the /* Fix-Up */ block's.
var fixUpMarks = endMarks(fountain.EndFixUp)

// fixUpInside is what the script's Fix-Up block holds.
func fixUpInside(text string) (string, bool) {
	b := tailSetOf(text).fix
	return b.inside, b.ok
}

// scriptCorrections are the corrections the script keeps, in their order
// (a block that does not read: none, as if it had none).
func scriptCorrections(text string) []rules.Correction {
	inside, ok := fixUpInside(text)
	if !ok {
		return nil
	}
	_, cs, err := rules.ScriptCorrections(inside)
	if err != nil {
		return nil
	}
	return cs
}

// withScriptCorrections is where the Fix-Up block goes in text (runes)
// and the block holding cs (TOML; none: an empty block).
func withScriptCorrections(text string, cs []rules.Correction) (start, end int, block string) {
	inside, _ := rules.ScriptCorrectionsBlock(cs)
	return withTailBlock(text, tailSetOf(text).fix, fixUpMarks, inside)
}

// withScriptCorrection is withScriptCorrections with c kept: in place of
// the script's correction at (from 0), or added (-1; one the same already
// there is not added again).
func withScriptCorrection(text string, c rules.Correction, at int) (start, end int, block string) {
	cs := scriptCorrections(text)
	switch {
	case at >= 0 && at < len(cs):
		cs[at] = c
	case !slices.ContainsFunc(cs, func(k rules.Correction) bool { return sameCorrection(k, c) }):
		cs = append(cs, c)
	}
	return withScriptCorrections(text, cs)
}

// sameCorrection: a and b do the same to the same lines.
func sameCorrection(a, b rules.Correction) bool {
	a.Name, a.Description, b.Name, b.Description = "", "", "", ""
	return a.Words() == b.Words()
}

// fixLanguage is what the fixer reads the script with: its language's
// rules, its scene words.
func (w *MainWindow) fixLanguage() rules.Language { return langFor(w.sceneHeaders()) }

// changedSpan is where two texts differ, in runes: [start, end) of old
// becomes mid.
func changedSpan(old, nw string) (start, end int, mid string) {
	o, n := []rune(old), []rune(nw)
	p := 0
	for p < len(o) && p < len(n) && o[p] == n[p] {
		p++
	}
	s := 0
	for s < len(o)-p && s < len(n)-p && o[len(o)-1-s] == n[len(n)-1-s] {
		s++
	}
	return p, len(o) - s, string(n[p : len(n)-s])
}

// lineRanges are the lines' places in text, in runes, [start, end).
func lineRanges(lines []string, want []int) [][2]int {
	starts := make([]int, len(lines)+1)
	for i, l := range lines {
		starts[i+1] = starts[i] + utf8.RuneCountInString(l) + 1
	}
	out := make([][2]int, 0, len(want))
	for _, i := range want {
		if i >= 0 && i < len(lines) {
			out = append(out, [2]int{starts[i], starts[i] + utf8.RuneCountInString(lines[i])})
		}
	}
	return out
}

// applyCorrectionsTo is text with the corrections applied one after the
// other, and how many places each changed.
func applyCorrectionsTo(text string, lang rules.Language, cs []rules.Correction) (string, []int) {
	counts := make([]int, len(cs))
	for k, c := range cs {
		out, res, err := fix.CorrectText(text, lang, c)
		if err != nil {
			continue
		}
		counts[k], text = len(res.Changes), out
	}
	return text, counts
}

// correctionRun is what a correction does to a text, to take all of or
// some: the text, the text with all of it, and each change (its lines
// before and after, in order, none overlapping another).
type correctionRun struct {
	text, all string
	changes   []fix.TextChange
}

// runCorrection is what c does to text.
func runCorrection(text string, lang rules.Language, c rules.Correction) (correctionRun, error) {
	out, res, err := fix.CorrectText(text, lang, c)
	return correctionRun{text: text, all: out, changes: res.Changes}, err
}

// with is the text with only the changes on says made (on[k] for the
// change k); the others' lines are kept as they are.
func (r correctionRun) with(on []bool) string {
	if !slices.Contains(on, false) {
		return r.all
	}
	_, end := fountain.EndBlocks(r.text)
	lines := strings.Split(r.text[:end], "\n")
	var out []string
	at := 0
	for k, ch := range r.changes {
		out = append(out, lines[at:ch.Line]...)
		if on[k] {
			out = append(out, ch.After...)
		} else {
			out = append(out, ch.Before...)
		}
		at = ch.Line + len(ch.Before)
	}
	out = append(out, lines[at:]...)
	return strings.Join(out, "\n") + r.text[end:]
}

// --- in the interface's words ---

// The words of Lexington's corrections, for the interface's languages:
// the formats of their plain words (rules.PhraseFormats), the elements
// they name, the presets' names and descriptions. A test checks that
// these are all of Lexington's.
var correctionPhrases = []string{
	TL("On %s"), TL("On every line"), TL("matching /%s/"), TL("like “%s”"), TL("take the line out"),
	TL("rewrite it as “%s”"), TL("make runs of spaces one space"),
	TL("reading exactly “%s”"), TL("with the word “%s”"), TL("write the word as “%s”"),
	TL("write the word in capitals"), TL("write the word in small letters"), TL("capitalise the word"),
	TL("put a parenthetical at its end on a line of its own"), TL("put what follows its first colon on a line of its own"),
	TL("write it in capitals"), TL("write it in small letters"), TL("capitalise each word"),
	TL("make it a character cue, the lines under it its speech"), TL("put the cue “%s” above it, the line its speech"),
	TL("join the lines of its paragraph into one"),
	TL("join the next paragraph to it across the blank line where it goes on in small letters, while it still matches"),
	TL("join words broken by a hyphen"),
	TL("underlined"), TL("in bold"), TL("in italics"), TL("with emphasis"),
	TL("take its underlining off"), TL("take its bold off"), TL("take its italics off"), TL("take its emphasis off"),
	TL("make it a scene heading"), TL("make it action"), TL("make it dialogue"), TL("make it a parenthetical"),
	TL("make it a transition"), TL("make it a centred line"), TL("make it lyrics"), TL("make it a section"), TL("make it a synopsis"),
}

// correctionElementWords are the elements as a correction's On names
// them, many.
var correctionElementWords = map[string]string{
	"scene": TL("scene headings"), "action": TL("action"), "speaker": TL("character cues"), "dialog": TL("dialogue"),
	"paren": TL("parentheticals"), "trans": TL("transitions"), "center": TL("centred lines"), "lyrics": TL("lyrics"),
	"section": TL("sections"), "synopse": TL("synopses"),
}

// correctionPresetNames are the presets' names.
var correctionPresetNames = []string{
	TL("Collapse runs of spaces"), TL("Drop (MORE) and (CONT'D)"), TL("Drop page numbers"), TL("Scene headings in capitals"),
	TL("Join across blank lines"), TL("Join words broken by hyphens"), TL("Long parentheticals as action"),
	TL("Parentheticals off the cue's line"),
	TL("Remove emphasis"), TL("Remove underlining"), TL("Split glued cues"), TL("Split NAME: speech"),
}

// correctionPartWords are what each part of a pattern matches
// (rules.CorrectionParts).
var correctionPartWords = []string{
	TL("a number (12, 12A)"), TL("INT, EXT, INT./EXT., I/E (with or without the point)"), TL("words in capitals"),
	TL("a name in capitals, one to four words (DR. BECKER)"), TL("one to four capitalised words (Mrs. Schultz)"),
	TL("text that does not end a sentence"), TL("two spaces or more"), TL("any text"),
}

// correctionWords is a correction in plain words, in the interface's
// language: "On character cues, like “<NAME>(<text>)”: put a
// parenthetical at its end on a line of its own."
func correctionWords(c rules.Correction) string {
	ps := c.Phrases()
	for i, p := range ps {
		if p.Format == "On %s" {
			var ws []string
			for _, e := range c.Elements() {
				ws = append(ws, T(correctionElementWords[e]))
			}
			ps[i].Args = []string{strings.Join(ws, ", ")}
		}
	}
	return rules.JoinPhrases(ps, func(s string) string { return T(s) })
}

// correctionTitle is a correction's name in the interface's language,
// its key if it has none.
func correctionTitle(key string, c rules.Correction) string { return T(c.Title(key)) }

// elementLabels are the elements a correction looks at and makes, as
// the Format menu names them, by Lexington's names.
var elementLabels = map[string]string{
	"scene": elementScene, "action": elementAction, "speaker": elementCharacter, "dialog": elementDialogue,
	"paren": elementParenthetical, "trans": elementTransition, "center": elementCentered, "lyrics": elementLyrics,
	"section": TL("Section"), "synopse": TL("Synopsis"),
}

// --- the same-line formats ---

// A correction that takes a same-line element apart (a parenthetical off
// the name's line, a speech off NAME:) is the inverse of a format that
// Joins it (Joop: "Fix Lines splits for Fountain, and the format joins
// on output"). Fix Lines offers the format that puts it back, so that the
// page still looks as it did: the script's own format with that element
// joined, a file-local one (format_local.go).

// sameLineElement is the element (Lexington's name) a correction takes
// off the line before it, "" for none: its Inverts, else that of a
// ready-made correction that splits the same way (the one definition:
// a correction proposed from a line, or learnt from an example, says
// none of its own).
func sameLineElement(c rules.Correction) string {
	if c.Split == "" || c.Drop {
		return ""
	}
	if e, ok := rules.CorrectionElement(c.Inverts); ok {
		return e
	}
	element := func(x rules.Correction) string { e, _ := rules.CorrectionElement(x.Element); return e }
	presets := rules.CorrectionPresets()
	for _, k := range slices.Sorted(maps.Keys(presets)) {
		p := presets[k]
		if p.Inverts != "" && p.Split == c.Split && element(p) == element(c) {
			if e, ok := rules.CorrectionElement(p.Inverts); ok {
				return e
			}
		}
	}
	return ""
}

// joinsLine tells whether the set prints element on the line before it.
func joinsLine(set rules.Set, element string) bool {
	f, ok := set[element]
	return ok && f.Join != "" && !f.Hide
}

// sameLineFormat is p with element printed on the line of the one
// before it (rules.Format.Join after: NAME (softly), NAME: text), under a
// key of its own made from p's: what the script's lines looked like
// before a correction split them.
func sameLineFormat(p rules.Preset, element string) rules.Preset {
	set := maps.Clone(p.Elements)
	if set == nil {
		set = maps.Clone(rules.Default)
	}
	f := set.Get(element)
	f.Join, f.To = rules.JoinAfter, ""
	if element == rules.KeyDialog.String() && !strings.HasSuffix(strings.TrimSpace(set.Get(rules.KeySpeaker.String()).Postfix), ":") {
		f.Separator = ": " // NAME: text (a format that writes NAME: has its colon)
	}
	set[element] = f
	words := T(correctionElementWords[element])
	return rules.Preset{
		Key:         formatKey(p.Key + "-" + element + "-joined"),
		Name:        T("%s, %s on the line before", T(p.Name), words),
		Description: T("%s, with %s printed on the line before them, as the script had them before a correction put them on lines of their own.", T(p.Name), words),
		Elements:    set,
		Page:        p.Page,
	}
}

// useSameLineFormat makes the script's format, with element printed on
// the line before it, the script's own (a file-local format, kept with
// it as an imported one is: useImportedFormat), and is its name; one the
// script already has is used again.
func (w *MainWindow) useSameLineFormat(element string) string {
	conf := w.lex()
	p := sameLineFormat(conf.format(w.scriptFormatKey()), element)
	c := &carriedConf{}
	if w.carried != nil {
		c.lex, c.formats = w.carried.lex, maps.Clone(w.carried.formats)
	}
	if c.formats == nil {
		c.formats = map[string][]byte{}
	}
	c.formats[p.Key] = rules.FormatFile(p)
	w.setCarried(c, p.Key)
	if w.bundle != nil && carriesConf(w.currentFile) {
		w.hasChanges = true // its info.json names it
		w.updateTitle()
	}
	return p.Name
}
