// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The writing pickers in either front end (docs/TUI.md): Character
// Name…, Inside or Outside…, New Character, New Scene… (and from a
// beat), a new unsorted note, a Markdown table. What they offer and what
// a choice writes is one function for both; the window draws its menus
// and its New Scene form, the terminal its lists and the asker's forms.

// pickItem is a row of a picker: a label and what it does; sep a line
// between groups; checked a setting that is on; writes, it writes into
// the script (the window focuses it after).
type pickItem struct {
	label           string
	sep             bool
	checked, writes bool
	do              func()
}

// characterNamesIn are the names Character Name… offers: who speaks,
// the most first, then the character list's who do not speak yet.
func characterNamesIn(s session) []string {
	text := s.scriptEditor().Text()
	names := scriptCharacters(text, s.sceneStarts())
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
	return names
}

// characterPicks are Character Name…'s rows: each name put in as a cue,
// and at the foot, where a writer looks for who is missing (Joop), a new
// character (newChar).
func characterPicks(s session, newChar func()) []pickItem {
	var out []pickItem
	for _, n := range characterNamesIn(s) {
		out = append(out, pickItem{label: n, writes: true, do: func() { insertCueIn(s, n) }})
	}
	if len(out) > 0 {
		out = append(out, pickItem{sep: true})
	}
	return append(out, pickItem{label: T("New Character…"), do: newChar})
}

// placePicks are Inside or Outside…'s rows: a whole heading (newScene),
// inside, outside and both in the script's language to start the
// cursor's line with, and the script's language (language) and whether
// it is new scripts' (toggleDefault).
func placePicks(s session, newScene, language, toggleDefault func()) []pickItem {
	d := s.doc()
	out := []pickItem{{label: T("New Scene…"), do: newScene}, {sep: true}}
	if in, outside, both, ok := placeWords(d.sceneHeaders()); ok {
		for _, word := range []string{in, outside, both} {
			out = append(out, pickItem{label: word, writes: true, do: func() { setPlaceIn(s, word) }})
		}
		out = append(out, pickItem{sep: true})
	}
	return append(out,
		pickItem{label: T("Script language: %s…", languageLabel(d.language)), do: language},
		pickItem{label: T(useByDefault), checked: d.language == d.preferredLanguage(), do: toggleDefault})
}

// setPlaceIn starts the cursor's line with word, the cursor at its end.
func setPlaceIn(s session, word string) {
	scenes := s.doc().sceneHeaders()
	s.scriptEditor().Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			line, _ := b.Position(b.Cursor())
			start, end := b.LineStart(line), b.LineEnd(line)
			to := withPlace(b.Slice(start, end), word, scenes)
			b.Replace(start, end, to)
			b.SetCursor(start+len([]rune(to)), false)
		})
	})
}

// cueTextIn is name as a cue: a name in small letters (a script without
// capitals, a listed name) gets Fountain's forced-cue @, unless the
// language's list rule reads it.
func cueTextIn(s session, name string) string {
	if name != strings.ToUpper(name) && !strings.HasPrefix(name, "@") &&
		!(s.dialect().Lang.Has(rules.CueList) && isListed(s.scriptEditor().Text(), name)) {
		name = "@" + name // a listed name in small letters: Fountain's forced cue (until the language's list rule reads it)
	}
	return name
}

// insertCueIn puts a character cue in as a paragraph of its own, the
// cursor on the line after it for the dialogue.
func insertCueIn(s session, name string) {
	name = cueTextIn(s, name)
	s.scriptEditor().Edit(func(b *buffer.Buffer) {
		b.Group(func() { insertButton(b, formatButton{Insert: name + "\n"}) })
	})
}

// writeNewCharacterIn writes name's cue and a sample line of dialogue at
// the cursor as one undo step, the sample selected to type over, so the
// script itself shows how a cue works (Joop: not hidden in the notes).
func writeNewCharacterIn(s session, name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	cue := cueTextIn(s, strings.ToUpper(name))
	sample := T("What %s says (type over this).", name)
	s.scriptEditor().Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			insertButton(b, formatButton{Insert: cue + "\n" + sample + "\n"})
			end := b.Cursor() - 1 // before the closing newline
			b.Select(end-len([]rune(sample)), end)
		})
	})
	s.setStatus(T("%s has a first line now: type over the sample", name))
	return true
}

// askNewCharacterIn asks for a character's name and writes them in at
// the cursor (writeNewCharacterIn); a name that speaks already goes in
// as a plain cue. done, if any, gets the character's key once written.
func askNewCharacterIn(s session, done func(key string)) {
	if s.isMarkdown() {
		s.setStatus(T("In a Markdown document a character is whoever the text names: write them in"))
		return
	}
	askerOf(s).askForm(askForm{title: T("New Character"), ok: T("Add"), fields: []askField{
		{label: T("Name"), kind: askText, placeholder: T("ANNA")},
		{kind: askNote, note: T("Goes in at the cursor as a cue with a sample line of dialogue to type over.")},
	}}, func(fs []askField) {
		name := strings.TrimSpace(fs[0].text)
		if name == "" {
			return
		}
		if speaks(s.scriptEditor().Text(), s.sceneStarts(), name) {
			insertCueIn(s, strings.ToUpper(name))
		} else {
			writeNewCharacterIn(s, name)
		}
		if done != nil {
			done(charKey(name))
		}
	})
}

// askTableIn asks for a Markdown table's rows and columns, then writes
// it at the cursor; then, if set, follows.
func askTableIn(s session, then func()) {
	number := func(lo, hi int) func(string) error {
		return func(v string) error {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || n < lo || n > hi {
				return errors.New(T("a number from %d to %d", lo, hi))
			}
			return nil
		}
	}
	askerOf(s).askForm(askForm{title: T("Table"), ok: T("Insert"), fields: []askField{
		{label: T("Rows"), kind: askText, text: "3", check: number(0, 100)},
		{label: T("Columns"), kind: askText, text: "3", check: number(1, 20)},
	}}, func(fs []askField) {
		r, _ := strconv.Atoi(strings.TrimSpace(fs[0].text))
		c, _ := strconv.Atoi(strings.TrimSpace(fs[1].text))
		s.writeEditor().Edit(func(b *buffer.Buffer) { insertTable(b, r, c) })
		if then != nil {
			then()
		}
	})
}

// addUnsortedIn keeps note among the script's unsorted notes, at its
// end (New Unsorted Note).
func addUnsortedIn(s session, note string) {
	note = strings.TrimSpace(note)
	if note == "" {
		return
	}
	e := s.scriptEditor()
	applyTextEditIn(e, newUnsorted(e.Text(), note, s.doc().notesMarks()), e.CursorOffset())
	s.setStatus(T("Unsorted note kept at the script's end"))
}

// newSceneDraftIn is New Scene…'s draft for the session's script at its
// cursor, and where the scene goes.
func newSceneDraftIn(s session) (sceneDraft, int) {
	w, e := s.doc(), s.scriptEditor()
	text := e.Text()
	starts := w.sceneStarts()
	l := w.lex().Language(w.language)
	at := newSceneAt(text, e.CursorOffset(), starts)
	lock := sceneLockOf(text)
	d := sceneDraft{l: l, form: l.HeadingForm(), values: map[string]string{}, locked: w.lettersNewScenes(text),
		suggested: suggestedNumber(text, starts, at, lock), inWords: w.numbersInHeadings(text), words: wordsDialect(starts)}
	for _, h := range sceneHeads(text[:bodyEndByte(text)], starts) {
		if _, n := lex.SceneNumber(h.text); n != "" {
			d.hash = true
			break
		}
	}
	if io := l.IOWords(d.form); len(io) > 0 {
		d.values[rules.SlotIO] = io[0]
	}
	if len(l.Times) > 0 {
		d.values[rules.SlotTime] = l.Times[0]
	}
	return d, at
}

// insertSceneIn puts a scene with heading in at at: one undo step, the
// cursor on its first action line, the scenes after it kept in step in
// the same step.
func insertSceneIn(s session, at int, heading string) {
	w, e := s.doc(), s.scriptEditor()
	text := e.Text()
	at = min(at, len([]rune(text)))
	ins, cur := newSceneText(text, at, heading)
	if onLooseSynopsis(text, at, e.CursorOffset()) {
		ins, cur = onSynopsisText(text, at, heading)
	}
	w.holdingStep(func() {
		e.Edit(func(b *buffer.Buffer) {
			b.Group(func() {
				b.Replace(at, at, ins)
				b.SetCursor(at+cur, false)
			})
		})
	})
	said := T("New scene: %s", heading)
	s.setStatus(said)
	keepInStepSayingIn(s, said) // the scenes after it, in the same undo step
}

// newSceneForm is New Scene…'s form as the asker asks it (the window
// draws its own, with the places as buttons): a field for each slot of
// the form the script's language writes a heading by, the heading it
// makes said under them as it is filled in. fieldsOf reads the draft
// back from the fields.
func newSceneForm(s session, d *sceneDraft) (askForm, func([]askField)) {
	w := s.doc()
	src := slotSourceOf(s.scriptEditor().Text(), d.l, w.sceneStarts())
	var fields []askField
	type slotField struct {
		slot  string
		field int
		words []string // a choice's words ("" none), nil a text
	}
	var slots []slotField
	seen := map[string]bool{}
	number := func() {
		if d.inWords && !d.locked { // the scene's place gives it: none to type
			fields = append(fields, askField{label: T("Number"), kind: askNote,
				note: T("%s: kept in step with the scenes' order (Format › Number Scenes in Headings).", d.suggested)})
			return
		}
		hint := T("Optional")
		switch {
		case d.locked:
			hint = T("%s (the locked numbers' next)", d.suggested)
		case d.suggested != "":
			hint = T("Optional: %s is next", d.suggested)
		}
		slots = append(slots, slotField{slot: rules.SlotNumber, field: len(fields)})
		fields = append(fields, askField{label: T("Number"), kind: askText, placeholder: hint, hint: hint})
	}
	choice := func(slot, label string, words []string) {
		chosen := max(slices.Index(words, d.values[slot]), 0)
		slots = append(slots, slotField{slot: slot, field: len(fields), words: words})
		fields = append(fields, askField{label: label, kind: askChoice, choices: trAll(words), chosen: chosen})
	}
	for _, slot := range rules.PatternSlots(d.form) {
		if seen[slot] {
			continue
		}
		seen[slot] = true
		switch slot {
		case rules.SlotIO:
			words := src.choices(rules.SlotIO, d.form)
			if !strings.HasPrefix(d.form, "{"+rules.SlotIO+"}") { // not the word that makes it a heading: may be left out
				words = append(words, noneChoice)
			}
			choice(rules.SlotIO, T("Inside/Outside"), words)
		case rules.SlotPlace:
			hint := ""
			if ps := src.places; len(ps) > 0 {
				hint = T("The script's: %s", strings.Join(ps[:min(len(ps), 6)], ", "))
			}
			slots = append(slots, slotField{slot: rules.SlotPlace, field: len(fields)})
			fields = append(fields, askField{label: T("Place"), kind: askText, placeholder: samplePlaceFor(w.language), hint: hint})
		case rules.SlotTime:
			if len(d.l.Times) > 0 {
				choice(rules.SlotTime, T("Time"), append(slices.Clone(d.l.Times), noneChoice))
				break
			}
			opts := src.timeWords() // free: the script's times offered
			hint := ""
			if len(opts) > 0 {
				d.values[rules.SlotTime] = opts[0]
				hint = T("The script's: %s", strings.Join(opts[:min(len(opts), 6)], ", "))
			}
			slots = append(slots, slotField{slot: rules.SlotTime, field: len(fields)})
			fields = append(fields, askField{label: T("Time"), kind: askText, text: d.values[rules.SlotTime], hint: hint})
		case rules.SlotNumber:
			number()
		case rules.SlotAny:
			slots = append(slots, slotField{slot: rules.SlotAny, field: len(fields)})
			fields = append(fields, askField{label: T("Free text"), kind: askText, placeholder: samplePlaceFor(w.language)})
		}
	}
	if !seen[rules.SlotNumber] { // Fountain's #12#, optional unless locked
		number()
	}
	read := func(fs []askField) {
		for _, sf := range slots {
			f := fs[sf.field]
			if sf.words != nil {
				v := ""
				if f.chosen >= 0 && f.chosen < len(sf.words) {
					v = noneIs(sf.words[f.chosen])
				}
				d.values[sf.slot] = v
				continue
			}
			d.values[sf.slot] = f.text
		}
	}
	heading := len(fields)
	fields = append(fields,
		askField{kind: askNote, note: T("Written as %s (%s; Lexington Settings > Languages > NewHeading changes it).", d.form, languageLabel(w.language))},
		askField{kind: askNote})
	live := func(fs []askField) {
		read(fs)
		say := T("Reads as a scene heading in %s.", languageLabel(w.language))
		if !d.reads() {
			say = T("Not a scene heading in %s yet: fill in more of it.", languageLabel(w.language))
		}
		fs[heading+1].note = T("Heading") + ": " + d.heading() + " · " + say
	}
	return askForm{title: T("New Scene"), ok: T("Insert"), fields: fields, live: live}, read
}

// askNewSceneIn asks New Scene… through the session's asker and puts
// the scene in after the cursor's; a heading that does not read as one
// is asked again, said why.
func askNewSceneIn(s session) {
	if s.isMarkdown() || s.scriptEditor() == nil {
		return
	}
	d, at := newSceneDraftIn(s)
	f, read := newSceneForm(s, &d)
	var ask func(f askForm)
	ask = func(f askForm) {
		askerOf(s).askForm(f, func(fs []askField) {
			read(fs)
			if !d.reads() {
				s.setStatus(T("Not a scene heading in %s yet: fill in more of it.", languageLabel(s.doc().language)))
				f.fields = fs
				ask(f)
				return
			}
			insertSceneIn(s, at, d.heading())
		})
	}
	ask(f)
}
