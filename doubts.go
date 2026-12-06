// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/LaPingvino/lexington/fix"
	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
)

// Import notes (Joop, 2026-12-05): a PDF shows how a script looked, not
// always what it was, and where Lexington's reader chose one reading of
// a line among others it could not rule out ("jews" from small capitals,
// or "Jews"; ANNA AND BEN over two columns, one speaker or two), it says
// so in a note on the line (pdfin.Options.ImportNotes, on for a script
// imported from a PDF):
//
//	FURHMANN [[import name-variant: a name a letter off FUHRMANN … — "FURHMANN" → "FUHRMANN"]]
//
// The editor draws each as a chip, the Import Notes pane (doubts_pane.go)
// lists them by group (lex.Doubt.Group: like ones together), each with
// its line, the reading and the alternatives. Taking an alternative puts
// it in the reading's place (fountain.ApplyDoubt) and Keep takes the note
// out (DropDoubt): each an ordinary edit, one undo step, which the
// revision marks see as they see typing. A group is taken together only
// through a preview listing each of its notes with a box to tick; never
// all of them implicitly. Nothing is kept but the notes in the text.
//
// This file is the part without Fyne: the notes read from a text, the
// words they are shown in, the text with some taken.

// importNote is one import note of the script: the doubt as Lexington
// reads it (its At and End in bytes, of the text it was read from), and
// in runes where its note is and its line.
type importNote struct {
	lex.Doubt
	Start, End int    // the note, brackets and all, in runes
	Line       int    // its line, from 0
	Context    string // its line without its notes (a rows doubt's: its first row's)
}

// doubtMemo is the last text's notes (the pane, the chips and the status
// all ask for the same text after a pause).
var doubtMemo struct {
	sync.Mutex
	text  string
	notes []importNote
	ok    bool
}

// importNotesOf are the import notes in text, in its order.
func importNotesOf(text string) []importNote {
	doubtMemo.Lock()
	defer doubtMemo.Unlock()
	if doubtMemo.ok && sameString(doubtMemo.text, text) {
		return doubtMemo.notes
	}
	var out []importNote
	if strings.Contains(text, "[[import ") {
		lines := strings.Split(text, "\n")
		rc := runeCounter{text: text}
		for _, d := range fountain.Doubts(text) {
			n := importNote{Doubt: d, Line: d.Line - 1}
			n.Start = rc.runes(d.At)
			n.End = rc.runes(d.End)
			if n.Line >= 0 && n.Line < len(lines) {
				n.Context = strings.TrimSpace(lex.StripNotes(lines[n.Line]))
			}
			out = append(out, n)
		}
	}
	doubtMemo.text, doubtMemo.notes, doubtMemo.ok = text, out, true
	return out
}

// doubtGroup is a group of like notes (lex.Doubt.Group), in the order
// the first of each comes in the script.
type doubtGroup struct {
	Key   string
	Notes []importNote
}

// doubtGroupsOf are the notes by group.
func doubtGroupsOf(notes []importNote) []doubtGroup {
	var out []doubtGroup
	at := map[string]int{}
	for _, n := range notes {
		k := n.Group()
		i, ok := at[k]
		if !ok {
			i = len(out)
			at[k] = i
			out = append(out, doubtGroup{Key: k})
		}
		out[i].Notes = append(out[i].Notes, n)
	}
	return out
}

// doubtKinds are the kinds' names, as the pane says them.
var doubtKinds = map[string]string{
	lex.DoubtProperNoun:   TL("Proper noun"),
	lex.DoubtSentenceCase: TL("Sentence case"),
	lex.DoubtParenCase:    TL("Parenthetical case"),
	lex.DoubtLabels:       TL("Labels over two columns"),
	lex.DoubtHeading:      TL("Heading or name"),
	lex.DoubtTwoSpeakers:  TL("Two speakers"),
	lex.DoubtOpenerBoth:   TL("Parenthetical for both sides"),
	lex.DoubtParenOpen:    TL("Parenthetical not closed"),
	lex.DoubtWrapJoin:     TL("Heading wrapped over two lines"),
	lex.DoubtPageJoin:     TL("Paragraph over a page break"),
	lex.DoubtNameVariant:  TL("Name variant"),
	lex.DoubtBrackets:     TL("Printed double brackets"),
	lex.DoubtNoteText:     TL("A note meant printed?"),
	lex.DoubtLoose:        TL("Old, looser reading"),
}

// doubtReasons say why a kind's reading is in doubt and what Take and
// Keep do, where Lexington's reason (in English) is not enough for the
// writer to choose; the others say Lexington's.
var doubtReasons = map[string]string{
	lex.DoubtBrackets: TL("The page prints this in double brackets: it is read as printed text. Take makes it a note, which is not printed"),
	lex.DoubtNoteText: TL("A note that reads as a sound or music cue, which may be meant printed. Take prints it; Keep leaves it a note"),
	lex.DoubtLoose:    TL("Lexington before 1.19 read this line as %s, the Fountain spec reads it as %s. Take reads it as before; Keep as the spec does"),
}

// doubtReason is why a note's reading is in doubt, as the pane says it.
func doubtReason(d lex.Doubt) string {
	r, ok := doubtReasons[d.Kind]
	if !ok {
		return d.Reason
	}
	if was, is := fountain.LooseTypes(d); was != "" || is != "" {
		return T(r, elementName(was), elementName(is))
	}
	return T(r)
}

// lexElementNames name the elements a loose reading's lines are read as.
var lexElementNames = map[string]string{
	string(lex.TypeScene): elementScene, string(lex.TypeAction): elementAction, string(lex.TypeSpeaker): elementCharacter,
	string(lex.TypeDialog): elementDialogue, string(lex.TypeParen): elementParenthetical, string(lex.TypeTrans): elementTransition,
	string(lex.TypeCenter): elementCentered, string(lex.TypeLyrics): elementLyrics, string(lex.TypeSection): TL("Section"),
	string(lex.TypeSynopsis): TL("Synopsis"), string(lex.TypeEmpty): TL("Blank line"), string(lex.TypeNote): TL("Note"),
	string(lex.TypeBoneyard): TL("Boneyard"), string(lex.TypeNewPage): TL("Page Break"),
}

// elementName is an element's name ("Transition"), its key if it has
// none.
func elementName(typ string) string {
	if n, ok := lexElementNames[typ]; ok {
		return T(n)
	}
	return typ
}

// doubtScopes are the scopes' names (lex.Doubt.Scope).
var doubtScopes = map[string]string{
	"dual-columns": TL("dual columns"),
	"speeches":     TL("speeches"),
}

// doubtKindName is a kind's name ("Proper noun"), else its key as it is
// (a kind a later Lexington adds).
func doubtKindName(kind string) string {
	if n, ok := doubtKinds[kind]; ok {
		return T(n)
	}
	return kind
}

// doubtGroupTitle is a group's title: its kind and what sets it apart
// ("Parenthetical case — dual columns", "Proper noun — jews").
func doubtGroupTitle(key string) string {
	kind, rest, _ := strings.Cut(key, "/")
	if rest == "" {
		return doubtKindName(kind)
	}
	if s, ok := doubtScopes[rest]; ok {
		rest = T(s)
	} else if was, is, ok := strings.Cut(rest, ">"); ok && kind == lex.DoubtLoose {
		rest = elementName(was) + " → " + elementName(is) // as before, by the spec
	}
	return doubtKindName(kind) + " — " + rest
}

// readingText is a reading or an alternative as the writer reads it: a
// text doubt's as it is, a rows doubt's rows on one line, "⏎" between.
// Double brackets say whether they print (the backslash that makes them
// printed text left out); an old, looser reading's lines say what they
// are read as.
func readingText(d lex.Doubt, s string) string {
	if !d.Rows {
		switch d.Kind {
		case lex.DoubtBrackets, lex.DoubtNoteText:
			if t, printed := strings.CutPrefix(s, `\`); printed {
				return T("%s (printed)", t)
			}
			return T("%s (a note)", s)
		case lex.DoubtLoose:
			was, is := fountain.LooseTypes(d)
			if s != d.Reading {
				is = was
			}
			return strings.ReplaceAll(s, "\n", "⏎ ") + " · " + elementName(is)
		}
		return s
	}
	var parts []string
	for _, r := range lex.DoubtRows(s) {
		if t := strings.TrimSpace(r.Contents); t != "" {
			parts = append(parts, t)
		}
	}
	if len(parts) == 0 {
		return T("(taken out)")
	}
	return strings.Join(parts, " ⏎ ")
}

// shortReading is s cut to n runes at most, "…" after.
func shortReading(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

// noteRule is the correction that takes n's alternative alt for every
// line like it (fix.FromDoubt): a name variant's cues of that name, a
// proper noun's word wherever it stands, a parenthetical as written; ok
// false for a kind whose choice holds for its own place only.
func noteRule(n importNote, alt int) (rules.Correction, bool) { return fix.FromDoubt(n.Doubt, alt) }

// errNoteMoved: the note is no longer where the list read it (an edit
// since): read the list again.
var errNoteMoved = errors.New("the note changed since it was listed")

// findNote is the note in text that n was read as (the same place, kind,
// reading and alternatives), if it is still there.
func findNote(text string, n importNote) (importNote, bool) {
	for _, m := range importNotesOf(text) {
		if m.At == n.At && m.Kind == n.Kind && m.Reading == n.Reading && slices.Equal(m.Alternatives, n.Alternatives) {
			return m, true
		}
	}
	return importNote{}, false
}

// takeNote is text with n's alternative alt taken (alt < 0: the note
// dropped, its reading kept).
func takeNote(text string, lang rules.Language, n importNote, alt int) (string, error) {
	m, ok := findNote(text, n)
	if !ok {
		return "", errNoteMoved
	}
	if alt < 0 {
		return fountain.DropDoubt(text, m.Doubt)
	}
	return fountain.ApplyDoubt(text, lang, m.Doubt, alt)
}

// takeNotes is text with the notes picked taken, each its alternative
// (by its place, Doubt.At, as the notes were read from this text), and
// only those: the others keep their lines and their notes.
func takeNotes(text string, lang rules.Language, picked []importNote, alts []int) (string, error) {
	take := map[int]int{}
	for i, n := range picked {
		m, ok := findNote(text, n)
		if !ok {
			return "", errNoteMoved
		}
		take[m.At] = alts[i]
	}
	return fountain.ApplyDoubts(text, lang, take)
}

// keepNotes is text with the notes picked taken out, their readings
// kept (each by its place, as the notes were read from this text), the
// last first so that the places before it stay; one not where it was:
// none taken out.
func keepNotes(text string, picked []importNote) (string, error) {
	var ds []lex.Doubt
	for _, n := range picked {
		m, ok := findNote(text, n)
		if !ok {
			return "", errNoteMoved
		}
		ds = append(ds, m.Doubt)
	}
	slices.SortFunc(ds, func(a, b lex.Doubt) int { return b.At - a.At })
	out := text
	for _, d := range ds {
		var err error
		if out, err = fountain.DropDoubt(out, d); err != nil {
			return "", err
		}
	}
	return out, nil
}

// noteStale tells whether n's alternative alt can no longer be taken in
// text: the note moved, or its reading changed (fountain.ErrStale).
func noteStale(text string, lang rules.Language, n importNote, alt int) bool {
	_, err := takeNote(text, lang, n, alt)
	return err != nil
}

// noteError is what to say of a note that cannot be taken.
func noteError(err error) string {
	if errors.Is(err, fountain.ErrStale) || errors.Is(err, errNoteMoved) {
		return T("The text changed where the note is since it was read: look at it in the script")
	}
	return err.Error()
}
