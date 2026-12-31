// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"strings"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The Characters pane's questions (Rename Everywhere…, Merge Into…, Add
// Alias…, Not a Character) and what their answers do, for any session:
// the window's pane asks through its dialogs, the terminal through its
// own (ask.go), and both rename by renameCharacterIn.

// charactersOf reads s's characters as the pane lists them.
func charactersOf(s session) *charModel {
	d, text := s.doc(), s.scriptEditor().Text()
	if d.markdown {
		l, _ := readingLanguage(text, d.language)
		return markdownChars(text, l)
	}
	return screenplayChars(text, d.sceneStarts())
}

// charOf is the character with key.
func (m *charModel) charOf(key string) (charInfo, bool) {
	if m == nil {
		return charInfo{}, false
	}
	if i := m.find(key); i >= 0 {
		return m.chars[i], true
	}
	return charInfo{}, false
}

// spellings are the ways the character is written in the script: its
// name as listed and its cues (a rename takes them in any case).
func (m *charModel) spellings(c charInfo) []string {
	out := []string{c.Name}
	for _, s := range c.Cues {
		out = append(out, s.name)
	}
	if c.Entry >= 0 && c.Entry < len(m.list.entries) {
		out = append(out, m.list.entries[c.Entry].Name)
	}
	return out
}

// renameCharacterAs renames or merges the character key of m (scope) to
// name in s, in the blocks also asked for besides the body, saying what
// it did; it reports whether it did.
func renameCharacterAs(s session, m *charModel, key, name string, scope renameScope, also renameAlso) bool {
	c, ok := m.charOf(key)
	if !ok || strings.TrimSpace(name) == "" {
		return false
	}
	if s.isMarkdown() {
		scope = renameEverywhere
	}
	if o, ok := m.charOf(charKey(name)); ok && scope == renameEverywhere && o.Key != key && !also.merge {
		s.setStatus(T("%s is a character already: Merge Into… makes one of the two", o.Name))
		return false
	}
	var n int
	if w, ok := s.(*MainWindow); ok {
		n = w.renameCharacter(key, name, scope, m.spellings(c), also)
	} else {
		n = renameCharacterIn(s, key, name, scope, m.spellings(c), also)
	}
	if n < 0 {
		s.setStatus(T("%s is already written that way where the name stands", c.Name))
		return false
	}
	if also.merge {
		s.setStatus(T("%s merged into %s everywhere: %s (one undo step)", c.Name, strings.TrimSpace(name), TN(n, "%d place", "%d places")))
		return true
	}
	if n == 0 && scope == renameEverywhere {
		// only the list's entry changed (a character with no lines yet)
		s.setStatus(T("%s renamed %s in the character list (one undo step)", c.Name, strings.TrimSpace(name)))
		return true
	}
	s.setStatus(renameStatus(n, c.Name, strings.TrimSpace(name), scope == renameCues))
	return true
}

// similarCharacters are the other characters whose names read like
// this one's misread (DALIAS beside DALLAS): an edit or two apart,
// for the rename dialog to say so while there is still a choice.
func similarCharacters(m *charModel, key string) []string {
	var out []string
	for _, o := range m.chars {
		if o.Key == key || o.Not {
			continue
		}
		if len([]rune(key)) >= 4 && len([]rune(o.Key)) >= 4 && editDistance(key, o.Key) <= 2 {
			out = append(out, o.Name)
		}
	}
	return out
}

// askRenameCharacter asks for the character's new name and renames it
// everywhere: in the body; in the notes and the source too if asked (each
// with how many places the name stands in it, off at first). A new name
// another character has already is said as it is typed, and Rename then
// asks to merge the two everywhere (cues, action and dialogue: an OCR
// misreading set right at once) instead of refusing where only the
// status line hears it. done gets its key after.
func askRenameCharacter(s session, m *charModel, key string, done func(newKey string)) {
	askRenameCharacterAs(s, m, key, "", done)
}

// askRenameCharacterAs is askRenameCharacter with the new name already
// typed (preset, coming back from the merge question).
func askRenameCharacterAs(s session, m *charModel, key, preset string, done func(newKey string)) {
	c, ok := m.charOf(key)
	if !ok {
		return
	}
	if preset == "" {
		preset = c.Name
	}
	d := s.doc()
	places := renamePlacesIn(s.scriptEditor().Text(), d.markdown, d.sceneStarts(), key, c.Name, renameEverywhere, m.spellings(c))
	n := len(places.body)
	what := T("%s stands in %s (cues, action, dialogue, headings): each is renamed in its own case, in one undo step. "+
		"The title page and the source links are left as they are.", c.Name, TN(n, "%d place", "%d places"))
	if m.markdown {
		what = T("%s stands in %s: each is renamed in its own case, in one undo step.", c.Name, TN(n, "%d place", "%d places"))
	}
	fields := []askField{{label: T("New name"), kind: askText, text: preset, check: func(s string) error {
		if strings.TrimSpace(s) == "" {
			return errors.New(T("the new name is empty"))
		}
		return nil
	}}, {kind: askNote, note: what}}
	notes, source := -1, -1
	label := T("Also in")
	if k := len(places.notes); k > 0 {
		notes = len(fields)
		fields = append(fields, askField{label: label, kind: askCheck, note: T("the notes (%s)", TN(k, "%d place", "%d places"))})
		label = ""
	}
	if k := len(places.source); k > 0 {
		source = len(fields)
		fields = append(fields, askField{label: label, kind: askCheck, note: T("the source (%s)", TN(k, "%d place", "%d places")),
			hint: T("Its links and cut entries follow")})
	}
	live := func(fs []askField) {
		note := what
		if o, ok := m.charOf(charKey(fs[0].text)); ok && o.Key != key {
			note += "\n\n" + T("%s is already a character: Rename asks to merge %s into %s everywhere (cues, action and dialogue), their list entries and notes together.",
				o.Name, c.Name, o.Name)
		} else if sim := similarCharacters(m, key); len(sim) > 0 {
			note += "\n\n" + T("Names like it already in the script: %s. If one of those is this character misread, rename to it and the merge is offered.",
				strings.Join(sim, ", "))
		}
		fs[1].note = note
	}
	askerOf(s).askForm(askForm{title: T("Rename %s", c.Name), ok: T("Rename"), fields: fields, live: live}, func(fs []askField) {
		also := renameAlso{notes: notes >= 0 && fs[notes].on, source: source >= 0 && fs[source].on}
		name := fs[0].text
		if o, ok := m.charOf(charKey(name)); ok && o.Key != key {
			askerOf(s).askYesNo(T("Merge %s into %s?", c.Name, o.Name),
				T("%s is already a character. Merge %s into %s everywhere: %s in the body (cues, action, dialogue, headings) take the other name, their list entries and notes go together, in one undo step.",
					o.Name, c.Name, o.Name, TN(n, "%d place", "%d places")),
				T("Merge Everywhere"), T("Back"), false, func(an answer) {
					if an != answerYes {
						askRenameCharacterAs(s, m, key, name, done)
						return
					}
					also.merge = true
					if renameCharacterAs(s, m, key, name, renameEverywhere, also) && done != nil {
						done(charKey(name))
					}
				})
			return
		}
		if renameCharacterAs(s, m, key, name, renameEverywhere, also) && done != nil {
			done(charKey(name))
		}
	})
}

// askMergeCharacter asks which character this one is, and merges it into
// them; done gets the key merged into.
func askMergeCharacter(s session, m *charModel, key string, done func(newKey string)) {
	c, ok := m.charOf(key)
	if !ok {
		return
	}
	var names []string
	for _, o := range m.chars {
		if o.Key != key && !o.Not {
			names = append(names, o.Name)
		}
	}
	if len(names) == 0 {
		s.setStatus(T("No other character to merge %s into", c.Name))
		return
	}
	note := T("%s's cues take the other name, and their notes go together. Action and dialogue stay as written.", c.Name)
	askerOf(s).askForm(askForm{title: T("Merge %s Into…", c.Name), ok: T("Merge"), fields: []askField{
		{label: T("Into"), kind: askChoice, choices: names, chosen: 0}, {kind: askNote, note: note},
	}}, func(fs []askField) {
		if i := fs[0].chosen; i >= 0 && renameCharacterAs(s, m, key, names[i], renameCues, renameAlso{}) && done != nil {
			done(charKey(names[i]))
		}
	})
}

// askAliasCharacter asks for another name of the character: the learned
// notes' (characters: CUE = name), which the source's reading and the
// reports take as theirs.
func askAliasCharacter(s session, m *charModel, key string, done func()) {
	c, ok := m.charOf(key)
	if !ok {
		return
	}
	note := T("Another name the story or a cue has for %s: kept in the learned notes, read by the source pane and the reports.", c.Name)
	askerOf(s).askForm(askForm{title: T("Add an Alias of %s", c.Name), ok: T("Add"), fields: []askField{
		{label: T("Also called"), kind: askText, placeholder: T("Annie, Miss Kovač"), check: func(s string) error {
			if strings.TrimSpace(s) == "" {
				return errors.New(T("no other name given"))
			}
			return nil
		}}, {kind: askNote, note: note},
	}}, func(fs []askField) {
		if addCharacterAlias(s, m, key, fs[0].text) && done != nil {
			done()
		}
	})
}

// addCharacterAlias makes each name (parted by commas) another name of
// the character, as one undo step.
func addCharacterAlias(s session, m *charModel, key, names string) bool {
	c, ok := m.charOf(key)
	if !ok {
		return false
	}
	l := learnedOf(s.scriptEditor().Text())
	cue := c.Name
	for _, a := range l.Aliases {
		if charKey(a.Cue) == key {
			cue = a.Cue
		}
	}
	added := 0
	for _, n := range strings.Split(names, ",") {
		if n = strings.TrimSpace(n); n != "" && charKey(n) != key {
			l.addAlias(cue, n)
			added++
		}
	}
	if added > 0 && writeLearnedIn(s, l) {
		s.setStatus(T("%s: %s added", c.Name, nOf(added, "alias", "aliases")))
		return true
	}
	return false
}

// setNotCharacter puts the name on the learned notes' not characters list
// (on: left out of the characters and the source's reading) or takes it
// off.
func setNotCharacter(s session, m *charModel, key string, on bool) bool {
	c, ok := m.charOf(key)
	if !ok {
		return false
	}
	l := learnedOf(s.scriptEditor().Text())
	if on {
		l.addNot(c.Name)
	} else {
		l.dropNot(c.Name)
	}
	if !writeLearnedIn(s, l) {
		return false
	}
	if on {
		s.setStatus(T("%s is not a character now (the learned notes' not characters)", c.Name))
	} else {
		s.setStatus(T("%s is a character again", c.Name))
	}
	return true
}

// askRemoveCharacterEntry asks, and takes the character's entry out of
// the list: their note and fields go, their cues and lines stay. The
// way back from Add to the List (and from a note typed for a cue that
// turns out not to be a character), one undo step.
func askRemoveCharacterEntry(s session, m *charModel, key string, done func()) {
	c, ok := m.charOf(key)
	if !ok || c.Entry < 0 {
		return
	}
	askerOf(s).askYesNo(T("Remove %s from the List?", c.Name),
		T("Their note and fields go with the entry. Their cues and lines stay as written, and one Undo puts the entry back."),
		T("Remove"), T("Keep"), false, func(an answer) {
			if an == answerYes && removeCharacterEntry(s, m, key) && done != nil {
				done()
			}
		})
}

// removeCharacterEntry takes the character's entry out of the list as
// one undo step; it reports whether there was one.
func removeCharacterEntry(s session, m *charModel, key string) bool {
	c, ok := m.charOf(key)
	if !ok || c.Entry < 0 {
		return false
	}
	e := s.scriptEditor()
	text := e.Text()
	k := s.doc().charBlock()
	list := k.list(text)
	i := list.find(key)
	if i < 0 {
		return false
	}
	entries := append([]charEntry(nil), list.entries[:i]...)
	entries = append(entries, list.entries[i+1:]...)
	inside, _ := k.inside(text)
	nu := list.inside(entries)
	if nu == inside {
		return false
	}
	start, end, block := k.with(text, nu)
	e.Edit(func(b *buffer.Buffer) { replaceLeast(b, start, end, block) })
	s.setStatus(T("%s is out of the character list (one undo step)", c.Name))
	return true
}

// writeLearnedIn writes the learned notes l into s's script as one undo
// step (the window's writeLearned, which minds its suggestions too).
func writeLearnedIn(s session, l learned) bool {
	if w, ok := s.(*MainWindow); ok {
		return w.writeLearned(l, false)
	}
	e := s.scriptEditor()
	start, end, block, ok := learnedEdit(e.Text(), l)
	if !ok {
		return false
	}
	e.Edit(func(b *buffer.Buffer) { replaceBlockKeepingCursor(b, start, end, block) })
	return true
}

// learnedEdit is where the learned notes l go in text, and the block
// they are written as (ok: they change it).
func learnedEdit(text string, l learned) (start, end int, block string, ok bool) {
	inside, _ := adaptationBlock(text)
	nu := withLearned(inside, l)
	if nu == inside {
		return 0, 0, "", false
	}
	start, end, block = withAdaptationBlock(text, nu)
	return start, end, block, true
}

// replaceBlockKeepingCursor writes block over start..end, a cursor past
// its start put at it.
func replaceBlockKeepingCursor(b *buffer.Buffer, start, end int, block string) {
	cursor := b.Cursor()
	b.Replace(start, end, block)
	if cursor > start {
		cursor = min(cursor, start)
	}
	b.SetCursor(cursor, false)
}

// stepToCharacter selects the character's next cue (step 1) or the one
// before (-1) in s's script, from the cursor, saying which it is; a
// Markdown document's places it is named. It reports whether there was
// one.
func stepToCharacter(s session, m *charModel, c charInfo, step int) bool {
	places := c.places()
	if len(places) == 0 {
		s.setStatus(T("%s has no lines yet", c.Name))
		return false
	}
	e := s.scriptEditor()
	cur := e.CursorOffset()
	if a, b := e.Buffer().Selection(); a != b {
		cur = min(a, b)
	}
	at := -1
	if step > 0 {
		at = nextPlace(places, cur)
	} else {
		for _, pl := range places {
			if pl < cur {
				at = pl
			}
		}
		if at < 0 {
			at = places[len(places)-1]
		}
	}
	n := len([]rune(c.Name))
	for _, sp := range c.Cues {
		if sp.start == at {
			n = sp.end - sp.start
		}
	}
	idx := 0
	for k, pl := range places {
		if pl == at {
			idx = k + 1
		}
	}
	e.Navigate(func(b *buffer.Buffer) {
		end := min(at+n, b.Len())
		b.SetCursor(end, false)
		b.SetCursor(at, true)
	})
	what := "cue"
	if m.markdown {
		what = "mention"
	}
	s.setStatus(T("%s: %s %d of %d", c.Name, what, idx, len(places)))
	return true
}
