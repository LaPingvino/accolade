// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/lex"
)

// harbourScript is an invented script whose PDF Lexington reads with
// readings in doubt: two names a letter off the ones used most
// (FURHMANN, MARIKSA), and one name over two columns of dual dialogue
// that may be two speakers (ANNA AND BEN). (An action line among the
// speeches: Lexington reads a scene of speeches alone, short ones, with
// its cues as action, "!FUHRMANN", 1.74 too.)
const harbourScript = `Title: Harbour Lights

INT. HARBOUR OFFICE - NIGHT

FUHRMANN sits at the desk. The lamp hums.

FUHRMANN
We sail at dawn.

MARISKA
(quietly)
Not with this wind.

FUHRMANN
(in German)
Dann warten wir.

The wind rattles the shutters.

MARISKA
The harbour master said no.

FUHRMANN
Then we wait.

FURHMANN
Or we go now.

MARISKA
You always say that.

FUHRMANN
I mean it this time.

MARIKSA
Fine.

FUHRMANN
Good.

EXT. PIER - NIGHT

ANNA AND BEN
(quietly)
Hello there, all of you.

ANNA AND BEN ^
(leise)
Hallo, ihr alle.
`

// harbourPDF is the script printed by Lexington (once for the tests),
// and read back with its import notes.
var harbourPDF struct {
	sync.Once
	path, noted, plain string // the PDF (gone with the first test), its texts
	err                error
}

func importedHarbour(t *testing.T) (noted, plain string) {
	t.Helper()
	h := &harbourPDF
	h.Do(func() {
		h.path = filepath.Join(t.TempDir(), "harbour.pdf") // read here, once: the texts are kept
		w := newTestWindow(t, harbourScript)
		if h.err = exportAs(harbourScript, h.path, "pdf", w.writerJob(w.pageSetup(), "pdf", harbourScript, nil)); h.err != nil {
			return
		}
		if h.noted, _, h.err = importPDF(context.Background(), h.path, nil, "", false, true, nil); h.err != nil {
			return
		}
		h.plain, _, h.err = importPDF(context.Background(), h.path, nil, "", false, false, nil)
	})
	if h.err != nil {
		t.Fatal(h.err)
	}
	return h.noted, h.plain
}

// A PDF imported as a script has its readings in doubt as notes, in
// three groups; without them it reads the same.
func TestImportNotesFromPDF(t *testing.T) {
	noted, plain := importedHarbour(t)
	notes := importNotesOf(noted)
	if len(importNotesOf(plain)) != 0 {
		t.Fatalf("notes without ImportNotes:\n%s", plain)
	}
	if got := lex.StripNotes(noted); strings.Join(strings.Fields(got), " ") != strings.Join(strings.Fields(plain), " ") {
		t.Errorf("with the notes taken out, the script is not as read without them:\n%s\n---\n%s", got, plain)
	}
	var keys []string
	for _, g := range doubtGroupsOf(notes) {
		keys = append(keys, g.Key+"×"+string(rune('0'+len(g.Notes))))
	}
	if got := strings.Join(keys, " "); got != "name-variant/FURHMANN×1 name-variant/MARIKSA×1 two-speakers/ANNA AND BEN×2" {
		t.Fatalf("groups %s\n%s", got, noted)
	}
	if got := doubtGroupTitle("two-speakers/ANNA AND BEN"); got != "Two speakers — ANNA AND BEN" {
		t.Errorf("title %q", got)
	}
	if got := doubtGroupTitle("paren-case/dual-columns"); got != "Parenthetical case — dual columns" {
		t.Errorf("title %q", got)
	}
	// each is on its line, in runes
	text := []rune(noted)
	for _, n := range notes {
		if s := string(text[n.Start:n.End]); !strings.HasPrefix(s, "[[import ") || !strings.HasSuffix(s, "]]") {
			t.Errorf("note at %d–%d is %q", n.Start, n.End, s)
		}
	}
	// what Accolade reads of the script is the same with the notes: the
	// names, the outline, the counts
	if a, b := characterNames(noted), characterNames(plain); !maps.Equal(a, b) {
		t.Errorf("names with the notes %v, without %v", a, b)
	}
	if a, b := len(outlineOf(noted, nil)), len(outlineOf(plain, nil)); a != b {
		t.Errorf("outline: %d items with the notes, %d without", a, b)
	}
	if a, b := computeStats(noted, 0, nil), computeStats(plain, 0, nil); a.Scenes != b.Scenes || a.Pages != b.Pages {
		t.Errorf("stats with the notes %+v, without %+v", a, b)
	}
	if a, b := hasNamePairs(noted, nil), hasNamePairs(plain, nil); a != b {
		t.Errorf("name pairs with the notes %v, without %v", a, b)
	}
	if a, b := headingsLanguage(noted, ""), headingsLanguage(plain, ""); a != b {
		t.Errorf("headings' language with the notes %q, without %q", a, b)
	}
	if a, b := scriptCharacters(noted, nil), scriptCharacters(plain, nil); strings.Join(a, "|") != strings.Join(b, "|") {
		t.Errorf("characters with the notes %v, without %v", a, b)
	}
	// a note is no plain note: the Notes pane leaves it to Import Notes
	for _, it := range openItemsOf(noted, nil, false, false) {
		if strings.Contains(it.Raw, "[[import") {
			t.Errorf("an import note in the Notes pane: %+v", it)
		}
	}
}

// doubtsWindow is a saved window with the imported script.
func doubtsWindow(t *testing.T) *MainWindow {
	t.Helper()
	noted, _ := importedHarbour(t)
	w, _ := scriptWindow(t, noted)
	return w
}

// paneRows are the pane's rows as it shows them: a head's title, a
// note's line and reading.
func paneRows(p *doubtsPanel) []string {
	var out []string
	for _, r := range p.rows {
		g := p.groups[r.group]
		if r.note < 0 {
			out = append(out, "# "+doubtGroupTitle(g.Key))
			continue
		}
		n := g.Notes[r.note]
		out = append(out, n.Reading+" → "+strings.Join(n.Alternatives, "|"))
	}
	return out
}

// The pane lists the notes by group; a note's alternative is taken in one
// undo step, Keep takes the note out with its reading kept.
func TestImportNotesPane(t *testing.T) {
	w := doubtsWindow(t)
	w.showImportNotes()
	p := w.doubtsPane()
	if !w.paneOn("importNotes") {
		t.Fatal("Review Import Notes did not bring the pane in")
	}
	want := []string{"# Name variant — FURHMANN", "FURHMANN → FUHRMANN", "# Name variant — MARIKSA", "MARIKSA → MARISKA",
		"# Two speakers — ANNA AND BEN", "ANNA AND BEN → ANNA", "ANNA AND BEN → BEN"}
	if got := paneRows(p); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("rows:\n%s", strings.Join(got, "\n"))
	}
	// a head folds its notes
	p.list.Select(4)
	if got := len(p.rows); got != 5 {
		t.Errorf("folded: %d rows", got)
	}
	p.list.Select(4)

	steps := w.textEditor.UndoSteps()
	w.takeImportNote(p.groups[1].Notes[0], 0) // MARIKSA → MARISKA
	text := w.textEditor.Text()
	if strings.Contains(text, "MARIKSA") || strings.Count(text, "[[import") != 3 {
		t.Fatalf("taken:\n%s", text)
	}
	if w.textEditor.UndoSteps() != steps+1 {
		t.Errorf("undo steps %d, was %d", w.textEditor.UndoSteps(), steps)
	}
	if got := paneRows(p); len(got) != 5 {
		t.Errorf("the pane after: %v", got)
	}
	w.takeImportNote(p.groups[0].Notes[0], -1) // Keep FURHMANN
	text = w.textEditor.Text()
	if !strings.Contains(text, "\nFURHMANN\nOr we go now.") || strings.Contains(text, "name-variant") {
		t.Fatalf("kept:\n%s", text)
	}
	w.textEditor.Undo()
	w.textEditor.Undo()
	if got := w.textEditor.Text(); strings.Count(got, "[[import") != 4 {
		t.Errorf("two undos left %d notes", strings.Count(got, "[[import"))
	}
}

// A group is taken through its preview: a note unticked keeps its line
// and its note; the others are taken, in one undo step.
func TestImportNotesGroupPreview(t *testing.T) {
	w := doubtsWindow(t)
	w.showImportNotes()
	p := w.doubtsPane()
	g := p.groups[2]
	w.previewDoubtGroup(g)
	pv := w.doubtAsked
	if pv == nil || len(pv.notes) != 2 || !pv.on[0] || !pv.on[1] {
		t.Fatalf("preview %+v", pv)
	}
	if pv.take.Text != "Take 2 notes" {
		t.Errorf("button %q", pv.take.Text)
	}
	// untick the second (BEN): only ANNA is taken
	pv.on[1] = false
	pv.counted()
	if pv.take.Text != "Take 1 note" {
		t.Errorf("button %q", pv.take.Text)
	}
	steps := w.textEditor.UndoSteps()
	test.Tap(pv.take)
	text := w.textEditor.Text()
	if w.doubtAsked != nil {
		t.Error("the preview stayed open")
	}
	lines := strings.Split(text, "\n")
	first, second := editorLineWith(t, w, "Hello there"), editorLineWith(t, w, "Hallo, ihr")
	if l := lines[first-2]; l != "ANNA" {
		t.Errorf("the ticked one: %q", l)
	}
	if l := lines[second-2]; !strings.HasPrefix(l, "ANNA AND BEN [[import two-speakers:") || !strings.HasSuffix(l, "]] ^") {
		t.Errorf("the unticked one: %q", l)
	}
	if w.textEditor.UndoSteps() != steps+1 {
		t.Errorf("undo steps %d, was %d", w.textEditor.UndoSteps(), steps)
	}
	if ns := importNotesOf(text); len(ns) != 3 {
		t.Errorf("%d notes left", len(ns))
	}
}

// Taking a note is an edit as typed: the revision marks see it, in the
// open set's colour, after an issue.
func TestImportNotesRevisionMarks(t *testing.T) {
	w := doubtsWindow(t)
	issueNow(t, w, "White", time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	if got := marked(w); len(got) != 0 {
		t.Fatalf("marks right after White: %v", got)
	}
	n := importNotesOf(w.textEditor.Text())[1] // MARIKSA
	w.takeImportNote(n, 0)
	got := marked(w)
	if len(got) != 1 || got["MARISKA"] != "Blue" {
		t.Errorf("marks after taking one: %v", got)
	}
	w.textEditor.Undo()
	if got := marked(w); len(got) != 0 {
		t.Errorf("marks after Undo: %v", got)
	}
	// Keep takes the note out, the print as it was: no mark
	w.takeImportNote(importNotesOf(w.textEditor.Text())[0], -1) // FURHMANN kept
	if strings.Contains(w.textEditor.Text(), "name-variant/FURHMANN") || strings.Contains(w.textEditor.Text(), `"FURHMANN" →`) {
		t.Fatal("not kept")
	}
	if got := marked(w); len(got) != 0 {
		t.Errorf("marks after Keep: %v", got)
	}
}

// A note whose reading was changed by hand is not taken: the text stays
// as it is, the status says why; its preview cannot tick it.
func TestImportNotesStale(t *testing.T) {
	w := doubtsWindow(t)
	w.showImportNotes()
	p := w.doubtsPane()
	n := p.groups[1].Notes[0] // MARIKSA, as listed
	replaceText(t, w, "MARIKSA [[", "MARIKA [[")
	before := w.textEditor.Text()
	w.takeImportNote(n, 0)
	if w.textEditor.Text() != before {
		t.Fatal("a stale note was taken")
	}
	if s := w.statusLabel.Text; !strings.Contains(s, "changed where the note is") {
		t.Errorf("status %q", s)
	}
	// the same in a group's preview: changed, it cannot be ticked
	replaceText(t, w, "ANNA AND BEN [[import two-speakers", "ANNA OR BEN [[import two-speakers")
	w.previewDoubtGroup(p.groups[2])
	pv := w.doubtAsked
	if pv == nil || !pv.off[0] || pv.on[0] || pv.off[1] || !pv.on[1] {
		t.Fatalf("preview stale %v on %v", pv.off, pv.on)
	}
	test.Tap(pv.take)
	text := w.textEditor.Text()
	if !strings.Contains(text, "ANNA OR BEN [[import") || strings.Contains(text, "\"ANNA AND BEN\" → \"BEN\"") {
		t.Errorf("after the preview:\n%s", text)
	}
}

// The editor draws an import note as a chip, in the warning colour; a
// tap offers its alternatives, Keep and the pane.
func TestImportNotesChips(t *testing.T) {
	w := doubtsWindow(t)
	text := w.textEditor.Text()
	var mine []string
	for _, c := range w.editorChips(text) {
		if n, ok := w.importNoteAt(c); ok {
			if !c.Warn || !c.Tap {
				t.Errorf("chip %+v", c)
			}
			mine = append(mine, n.Reading+": "+c.Label)
		}
	}
	want := "FURHMANN: ⚑ or FUHRMANN?|MARIKSA: ⚑ or MARISKA?|ANNA AND BEN: ⚑ or ANNA?|ANNA AND BEN: ⚑ or BEN?"
	if got := strings.Join(mine, "|"); got != want {
		t.Errorf("chips %s", got)
	}
	// the same slice for the same text
	a, b := w.editorChips(text), w.editorChips(text)
	if !sameChips(a, b) {
		t.Error("the chips made again for the same text")
	}
	// a tap's menu: Take, Keep, All Import Notes…
	n := importNotesOf(text)[0]
	w.doubtChipMenu(n, fyne.NewPos(0, 0), fyne.NewSize(8, 16), "")
	labels := strings.Split(strings.TrimSuffix(dumpPopUp(w.fyneWindow.Canvas()), "\n"), "\n")
	if got := strings.Join(labels, "|"); got != "Take “FUHRMANN”|Take “FUHRMANN” and All Like It…|Keep “FURHMANN”|---|All Import Notes…" {
		t.Errorf("menu %q", got)
	}
}

// After an import with notes, the notice row says so, with the way to
// the pane.
func TestImportNotesNotice(t *testing.T) {
	w := doubtsWindow(t)
	w.offerImportNotes(w.textEditor.Text())
	if !w.notice.box.Visible() || !strings.Contains(w.notice.text.Text, "4 readings") || w.notice.primary.Text != "Review Import Notes" {
		t.Fatalf("notice %v %q %q", w.notice.box.Visible(), w.notice.text.Text, w.notice.primary.Text)
	}
	test.Tap(w.notice.primary)
	if w.notice.box.Visible() || !w.paneOn("importNotes") {
		t.Error("Review Import Notes did not show the pane")
	}
	// no notes, no notice
	w2 := newTestWindow(t, "INT. ROOM - DAY\n\nA line.\n")
	w2.offerImportNotes(w2.textEditor.Text())
	if w2.notice.box.Visible() {
		t.Error("a notice without notes")
	}
}

// TestImportNotesScreenshots renders the pane, a chip's menu, the group
// preview and the notice (SHOT_DIR).
func TestImportNotesScreenshots(t *testing.T) {
	if os.Getenv("SHOT_DIR") == "" {
		t.Skip("set SHOT_DIR to render screenshots")
	}
	w := doubtsWindow(t)
	keepDockSettings(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1200, 760))
	snap := func(name string) {
		t.Helper()
		w.fyneWindow.Content().Refresh()
		capture(t, w.fyneWindow.Canvas(), "import-notes-"+name+".png")
	}
	w.offerImportNotes(w.textEditor.Text())
	w.goToLine(editorLineWith(t, w, "FURHMANN"))
	snap("1-notice")
	w.showImportNotes()
	w.goToLine(editorLineWith(t, w, "MARIKSA"))
	snap("2-pane")
	n := importNotesOf(w.textEditor.Text())[1]
	w.doubtChipMenu(n, fyne.NewPos(120, 200), fyne.NewSize(8, 18), "")
	snap("3-chip-menu")
	for c := w.fyneWindow.Canvas(); c.Overlays().Top() != nil; {
		c.Overlays().Remove(c.Overlays().Top())
	}
	w.previewDoubtGroup(w.doubtsPane().groups[2])
	w.doubtAsked.on[1] = false
	w.doubtAsked.list.Refresh()
	w.doubtAsked.counted()
	snap("4-group-preview")
	test.Tap(w.doubtAsked.take)
	snap("5-after")
	for _, n := range importNotesOf(w.textEditor.Text()) {
		if n.Reading == "MARIKSA" {
			w.previewNoteRule(n, 0)
		}
	}
	snap("6-all-like-it")
}

// A writer's own note that starts like one ("[[import the old scene]]")
// is a plain note: the Notes pane's, not Import Notes'.
func TestImportNotesOwnNote(t *testing.T) {
	text := "INT. ROOM - DAY\n\nA line. [[import the old scene here]]\n"
	if n := importNotesOf(text); len(n) != 0 {
		t.Errorf("import notes %v", n)
	}
	items := openItemsOf(text, nil, false, false)
	if len(items) != 1 || items[0].Kind != openNote {
		t.Errorf("Notes pane items %+v", items)
	}
}

// A script imported with notes opens without the loose reading's
// question: its notes are no old reading.
func TestImportNotesReopened(t *testing.T) {
	w := doubtsWindow(t)
	if w.notice.box.Visible() {
		t.Errorf("a notice on opening: %q", w.notice.text.Text)
	}
}

// rowsScript has two rows notes of one group (as Lexington's own tests
// write them): a centred line with no speech under it, read as a
// heading, that may be a name and its parenthetical.
func rowsScript(t *testing.T) string {
	t.Helper()
	d := lex.Doubt{Kind: lex.DoubtHeading, Reason: "a centred line with no speech under it", Rows: true,
		Reading:      lex.RowsText(lex.Screenplay{{Type: lex.TypeCenter, Contents: "INTERMISSION"}, {Type: lex.TypeCenter, Contents: "(Over music)"}}),
		Alternatives: []string{lex.RowsText(lex.Screenplay{{Type: lex.TypeSpeaker, Contents: "INTERMISSION"}, {Type: lex.TypeParen, Contents: "(Over music)"}})}}
	note := " [[" + d.Note() + "]]"
	return "INT. HALL - NIGHT\n\nThe lights go down.\n\n> INTERMISSION" + note + " <\n> (Over music) <\n\nThe lights come up.\n\n" +
		"EXT. YARD - DAY\n\nA dog.\n\n> INTERMISSION" + note + " <\n> (Over music) <\n\nThe dog sleeps.\n"
}

// A rows note (its reading rows, not text): listed, a chip of its kind,
// taken as the rows it offers; changed since, its group's Take says so
// and changes nothing.
func TestImportNotesRows(t *testing.T) {
	w, _ := scriptWindow(t, rowsScript(t))
	ns := importNotesOf(w.textEditor.Text())
	if len(ns) != 2 || !ns[0].Rows || ns[0].Group() != "heading" {
		t.Fatalf("notes %+v", ns)
	}
	w.showImportNotes()
	if got := paneRows(w.doubtsPane()); len(got) != 3 || got[0] != "# Heading or name" {
		t.Errorf("rows %v", got)
	}
	var labels []string
	for _, c := range w.doubtChips(w.textEditor.Text()) {
		labels = append(labels, c.Label)
	}
	if strings.Join(labels, "|") != "⚑ Heading or name?|⚑ Heading or name?" {
		t.Errorf("chips %v", labels)
	}
	w.takeImportNote(ns[0], 0)
	text := w.textEditor.Text()
	if !strings.Contains(text, "INTERMISSION\n(Over music)") || len(importNotesOf(text)) != 1 {
		t.Fatalf("taken:\n%s", text)
	}
	// the other changed by hand: the preview's Take cannot take it
	replaceText(t, w, "> (Over music) <", "> (Over drums) <")
	before := w.textEditor.Text()
	w.previewDoubtGroup(w.doubtsPane().groups[0])
	pv := w.doubtAsked
	if pv == nil || len(pv.notes) != 1 {
		t.Fatalf("preview %+v", pv)
	}
	test.Tap(pv.take)
	if w.textEditor.Text() != before || w.doubtAsked == nil || !strings.Contains(pv.say.Text, "changed where the note is") {
		t.Errorf("a stale rows note: text changed %v, preview open %v, says %q", w.textEditor.Text() != before, w.doubtAsked != nil, pv.say.Text)
	}
}

// ruleScript has a word read from small capitals in lower case, noted
// twice and once not, and a name a letter off one used often, noted on
// its cue: choices that make rules for every line like them.
func ruleScript() string {
	jews := lex.Doubt{Kind: lex.DoubtProperNoun, Reason: "small capitals hide the case; the script writes Jews elsewhere",
		Reading: "jews", Alternatives: []string{"Jews"}}
	note := " [[" + jews.Note() + "]]"
	return "INT. HARBOUR - NIGHT\n\nThe jews" + note + " of the town wait on the quay.\n\n" +
		"MARISKA\nThe jews" + note + " of Riga came by boat.\n\n" +
		"The jews walk home. Jewsbury watches.\n"
}

// "…and All Like It": the note's choice a rule, its lines previewed each
// with a box; one unticked keeps its line and note, the others change
// and their notes go; the rule is kept in the Fix-Up block; one undo
// step.
func TestImportNotesRule(t *testing.T) {
	w, _ := scriptWindow(t, ruleScript())
	n := importNotesOf(w.textEditor.Text())[0]
	if _, ok := noteRule(n, 0); !ok {
		t.Fatal("a proper noun gives no rule")
	}
	w.showImportNotes()
	w.previewNoteRule(n, 0)
	rp := w.ruleAsked
	if rp == nil || len(rp.run.changes) != 3 || rp.take.Text != "Take 3 lines" {
		t.Fatalf("preview %+v", rp)
	}
	if words := correctionWords(rp.rule); !strings.Contains(words, "“jews”") || !strings.Contains(words, "“Jews”") {
		t.Errorf("the rule in words: %q", words)
	}
	rp.on[1] = false // MARISKA's line stays
	rp.counted()
	steps := w.textEditor.UndoSteps()
	test.Tap(rp.take)
	text := w.textEditor.Text()
	for _, want := range []string{"The Jews of the town wait", "The jews [[import proper-noun:", "The Jews walk home. Jewsbury watches."} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
	if got := len(importNotesOf(text)); got != 1 {
		t.Errorf("%d notes left, want the unticked one's", got)
	}
	if cs := scriptCorrections(text); len(cs) != 0 { // a line left out: the rule is not kept
		t.Errorf("Fix-Up block with a line left out: %+v", cs)
	}
	if w.textEditor.UndoSteps() != steps+1 {
		t.Errorf("undo steps %d, was %d", w.textEditor.UndoSteps(), steps)
	}
	w.textEditor.Undo()
	if w.textEditor.Text() != ruleScript() {
		t.Errorf("Undo left\n%s", w.textEditor.Text())
	}
	// every line ticked: the rule kept in the Fix-Up block, an edit as
	// typed (after an issue, the lines it changed are marked)
	issueNow(t, w, "White", time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	w.previewNoteRule(importNotesOf(w.textEditor.Text())[0], 0)
	if !strings.Contains(w.ruleAsked.intro.Text, "with some left out, only these changes are made") {
		t.Error("the preview does not say when the rule is kept")
	}
	test.Tap(w.ruleAsked.take)
	if cs := scriptCorrections(w.textEditor.Text()); len(cs) != 1 || cs[0].Word != "jews" || cs[0].Result != "Jews" {
		t.Errorf("Fix-Up block with every line ticked: %+v", cs)
	}
	got := marked(w)
	if len(got) != 3 || got["The Jews walk home. Jewsbury watches."] != "Blue" {
		t.Errorf("marks after the rule: %v", got)
	}
}

// Where a note's kind gives a rule, the pane, the chip's menu and the
// group's preview offer "…and All Like It"; where it does not (two
// speakers), none does. A name variant's rule takes its cue.
func TestImportNotesRuleOffered(t *testing.T) {
	w := doubtsWindow(t)
	w.showImportNotes()
	p := w.doubtsPane()
	likes := 0
	for id := range p.rows {
		row := p.list.CreateItem().(*fyne.Container)
		p.showRow(id, row)
		box := row.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container)
		for _, r := range box.Objects[3].(*fyne.Container).Objects {
			for _, o := range r.(*flowBox).box.Objects {
				if b, ok := o.(*widget.Button); ok && b.Text == "…and All Like It" {
					likes++
				}
			}
		}
	}
	if likes != 2 { // FURHMANN and MARIKSA, not ANNA AND BEN's
		t.Errorf("%d rows offer a rule, want 2", likes)
	}
	n := importNotesOf(w.textEditor.Text())[0] // FURHMANN
	w.doubtChipMenu(n, fyne.NewPos(0, 0), fyne.NewSize(8, 16), "")
	if got := dumpPopUp(w.fyneWindow.Canvas()); !strings.Contains(got, "Take “FUHRMANN” and All Like It…") {
		t.Errorf("chip menu:\n%s", got)
	}
	w.previewDoubtGroup(p.groups[0])
	pv := w.doubtAsked
	pv.d.Hide()
	w.previewDoubtGroup(p.groups[2]) // two speakers: no rule
	pv = w.doubtAsked
	pv.d.Hide()
	// the name variant's rule: its cue, its note gone
	w.previewNoteRule(n, 0)
	rp := w.ruleAsked
	if rp == nil || len(rp.run.changes) != 1 {
		t.Fatalf("name variant's rule %+v", rp)
	}
	what, change := widget.NewLabel(""), wrappedLabel("")
	rp.fill(0, what, change, widget.NewSelect(nil, nil))
	if !strings.HasSuffix(what.Text, " · FURHMANN") || change.Text != "→ FUHRMANN" {
		t.Errorf("the line's row: %q %q", what.Text, change.Text)
	}
	test.Tap(rp.take)
	text := w.textEditor.Text()
	if strings.Contains(text, "\nFURHMANN\n") || len(importNotesOf(text)) != 3 || len(scriptCorrections(text)) != 1 {
		t.Errorf("after the rule, %d notes:\n%s", len(importNotesOf(text)), text)
	}
}

// caseScript has a note of each case kind (Lexington writes them so): a
// sentence start, a parenthetical in capitals with two alternatives, a
// proper noun twice on a line.
func caseScript() string {
	sentence := lex.Doubt{Kind: lex.DoubtSentenceCase, Reason: "small capitals hide the case; typed in lower case at a sentence's start",
		Reading: "grandpa", Alternatives: []string{"Grandpa"}}
	paren := lex.Doubt{Kind: lex.DoubtParenCase, Scope: "speeches", Reason: "read as typed; parentheticals are in lower case, names and I kept",
		Reading: "(GETTING UP AND PREPARING TO LEAVE)", Alternatives: []string{"(getting up and preparing to leave)", "(Getting up and preparing to leave)"}}
	proper := lex.Doubt{Kind: lex.DoubtProperNoun, Reason: "small capitals hide the case; the script writes Esperanto elsewhere",
		Reading: "esperanto", Alternatives: []string{"Esperanto"}}
	note := func(d lex.Doubt) string { return " [[" + d.Note() + "]]" }
	return "INT. STATION - DAY\n\nDOMINIK\nYes. grandpa" + note(sentence) + ", I see her.\n\n" +
		"MARC\n(GETTING UP AND PREPARING TO LEAVE)" + note(paren) + "\nWe speak Esperanto.\n\n" +
		"Films of esperanto" + note(proper) + "-meetings and talks in esperanto" + note(proper) + ", etc.\n"
}

// promisedText is text as note n promises it with its alternative alt:
// the alternative in place of its reading, the note gone (as
// fountain.ApplyDoubt takes it out), the rest as it was.
func promisedText(t *testing.T, text string, n importNote, alt int) string {
	t.Helper()
	before, after := text[:n.Doubt.At], text[n.Doubt.End:] // (bytes: the note's own End is in runes)
	if b, ok := strings.CutSuffix(before, " "); ok {
		before = b
	} else {
		after = strings.TrimPrefix(after, " ")
	}
	if !strings.HasSuffix(before, n.Reading) {
		t.Fatalf("line %d: the note does not follow its reading %q", n.Line+1, n.Reading)
	}
	return before[:len(before)-len(n.Reading)] + n.Alternatives[alt] + after
}

// sweepCaseNotes takes every alternative of every case note (sentence
// start, parenthetical, proper noun) in text the ways the pane does:
// the note's own button (as its chip's menu), the group's preview, and
// "…and All Like It"; each gives exactly what the note promised (Joop,
// 0.23.0: a case correction "only made the And uppercase").
func sweepCaseNotes(t *testing.T, text string) {
	t.Helper()
	w, _ := scriptWindow(t, text)
	text = w.textEditor.Text()
	lang := w.fixLanguage()
	swept := 0
	for _, n := range importNotesOf(text) {
		switch n.Kind {
		case lex.DoubtSentenceCase, lex.DoubtParenCase, lex.DoubtProperNoun:
		default:
			continue
		}
		for a, alt := range n.Alternatives {
			swept++
			want := promisedText(t, text, n, a)
			if got, err := takeNote(text, lang, n, a); err != nil || got != want {
				t.Errorf("line %d, %q → %q taken: %v\n%s", n.Line+1, n.Reading, alt, err, firstDiff(got, want))
			}
			if got, err := takeNotes(text, lang, []importNote{n}, []int{a}); err != nil || got != want {
				t.Errorf("line %d, %q → %q in its group: %v\n%s", n.Line+1, n.Reading, alt, err, firstDiff(got, want))
			}
			c, ok := noteRule(n, a)
			if !ok {
				continue
			}
			// the rule: its line as with every note like it on the line taken
			var same []importNote
			var alts []int
			for _, m := range importNotesOf(text) {
				if m.Line == n.Line && m.Kind == n.Kind && m.Reading == n.Reading {
					same, alts = append(same, m), append(alts, slices.Index(m.Alternatives, alt))
				}
			}
			all, err := takeNotes(text, lang, same, alts)
			if err != nil {
				t.Fatal(err)
			}
			run, err := runCorrection(text, lang, c)
			if err != nil {
				t.Errorf("line %d, the rule %q → %q: %v", n.Line+1, n.Reading, alt, err)
				continue
			}
			got, wantLine := strings.Split(run.all, "\n"), strings.Split(all, "\n")[n.Line]
			if n.Line >= len(got) || got[n.Line] != wantLine {
				t.Errorf("line %d, the rule %q → %q:\n%s", n.Line+1, n.Reading, alt, firstDiff(run.all, all))
			}
		}
	}
	if swept == 0 {
		t.Error("no case note swept")
	}
	t.Logf("%d case-note alternatives swept", swept)
}

// firstDiff is the first line where got and want differ.
func firstDiff(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range max(len(g), len(w)) {
		var a, b string
		if i < len(g) {
			a = g[i]
		}
		if i < len(w) {
			b = w[i]
		}
		if a != b {
			return fmt.Sprintf("line %d:\n got %q\nwant %q", i+1, a, b)
		}
	}
	return "(the same)"
}

// Every case note's every alternative is taken as promised.
func TestImportNotesCaseSweep(t *testing.T) {
	sweepCaseNotes(t, caseScript())
}

// The same on a real PDF (CASE_NOTES_PDF, a private file: never in the
// repository), read with its notes as Accolade reads it; and no lower
// case alternative of a parenthetical in capitals capitalises a little
// word ("(getting up And preparing to leave)": Lexington 1.75 keeps
// every word of every cue as a name, a misread cue's AND too).
func TestImportNotesCaseSweepReal(t *testing.T) {
	pdf := os.Getenv("CASE_NOTES_PDF")
	if pdf == "" {
		t.Skip("set CASE_NOTES_PDF to a PDF to read with its import notes")
	}
	noted, _, err := importPDF(context.Background(), pdf, nil, "", false, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	sweepCaseNotes(t, noted)
	little := map[string]bool{"and": true, "or": true, "but": true, "the": true, "a": true, "an": true, "of": true, "to": true, "in": true, "on": true, "at": true, "his": true, "her": true}
	for _, n := range importNotesOf(noted) {
		if n.Kind != lex.DoubtParenCase || strings.ContainsFunc(n.Reading, unicode.IsLower) {
			continue
		}
		for _, alt := range n.Alternatives {
			if !strings.ContainsFunc(alt, unicode.IsLower) {
				continue
			}
			for _, word := range strings.FieldsFunc(alt, func(r rune) bool { return !unicode.IsLetter(r) }) {
				if little[strings.ToLower(word)] && word != strings.ToLower(word) {
					t.Errorf("line %d: %q offered for %q: %q capitalised", n.Line+1, alt, n.Reading, word)
				}
			}
		}
	}
}

// bigText is a theme with its text sizes times scale: a large font.
type bigText struct {
	fyne.Theme
	scale float32
}

func (b bigText) Size(n fyne.ThemeSizeName) float32 {
	s := b.Theme.Size(n)
	switch n {
	case theme.SizeNameText, theme.SizeNameCaptionText, theme.SizeNameSubHeadingText, theme.SizeNameHeadingText:
		return s * b.scale
	}
	return s
}

// rowsFit checks that every button drawn in the pane's list (in) is
// inside the list's width, and every row's content inside its height.
func rowsFit(t *testing.T, list fyne.CanvasObject, what string) {
	t.Helper()
	left, width := absPos(list).X, list.Size().Width
	buttons := 0
	var visit func(o fyne.CanvasObject)
	visit = func(o fyne.CanvasObject) {
		if !o.Visible() {
			return
		}
		if b, ok := o.(*widget.Button); ok && b.Size().Width > 0 {
			buttons++
			if x := absPos(b).X; x < left-0.5 || x+b.Size().Width > left+width+0.5 {
				t.Errorf("%s: %q at %.0f..%.0f, the list %.0f..%.0f", what, b.Text, x, x+b.Size().Width, left, left+width)
			}
			if b.MinSize().Width > width+0.5 {
				t.Errorf("%s: %q wider than the list (%.0f, %.0f)", what, b.Text, b.MinSize().Width, width)
			}
			return
		}
		if c, ok := o.(*fyne.Container); ok && len(c.Objects) == 2 {
			if _, ok := c.Objects[0].(*themedFill); ok && c.Size().Height > 0 && c.MinSize().Height > c.Size().Height+0.5 {
				t.Errorf("%s: a row needs %.0f high, has %.0f", what, c.MinSize().Height, c.Size().Height)
			}
		}
		switch c := o.(type) {
		case *fyne.Container:
			for _, k := range c.Objects {
				visit(k)
			}
		case fyne.Widget:
			for _, k := range test.WidgetRenderer(c).Objects() {
				visit(k)
			}
		}
	}
	visit(list)
	if buttons == 0 {
		t.Errorf("%s: no button drawn", what)
	}
}

// The pane's rows lay out at any width (Joop, 0.23.0: Keep went out of
// the row): a note's alternatives, Keep and its rules wrap onto as many
// lines as they need, a reading too long for a button is cut to it, in
// the narrowest pane and a wide one, in German, with a large font; a
// row's height follows the pane's width when it is dragged.
func TestImportNotesRowsFit(t *testing.T) {
	w, _ := scriptWindow(t, caseScript())
	keepDockSettings(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1200, 760))
	w.showImportNotes()
	p := w.doubtsPane()
	settings := fyne.CurrentApp().Settings()
	was := settings.Theme()
	t.Cleanup(func() { settings.SetTheme(was); setUILanguage("en") })
	for _, lang := range []string{"en", "de"} {
		for _, scale := range []float32{1, 1.6} {
			setUILanguage(lang)
			settings.SetTheme(bigText{was, scale})
			for _, off := range []float64{0, 0.28, 0.6} {
				w.sideSplit.SetOffset(off)
				p.read()
				w.fyneWindow.Content().Refresh()
				rowsFit(t, p.list, fmt.Sprintf("%s, text ×%.1f, pane %.0f wide", lang, scale, p.list.Size().Width))
			}
		}
	}
	// dragged narrower with nothing read again: the rows follow
	setUILanguage("en")
	settings.SetTheme(was)
	w.sideSplit.SetOffset(0.6)
	p.read()
	w.sideSplit.SetOffset(0)
	rowsFit(t, p.list, "dragged narrow")
}

// The Notes pane's buttons under a finding (Keep, Dismiss) and a note
// (Save, Restore … and its bin) wrap as the Import Notes pane's rows do:
// in the narrowest pane, in German, with a large font, all in sight.
func TestNotesButtonsFit(t *testing.T) {
	w, _ := scriptWindow(t, dismissScript)
	keepDockSettings(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1200, 760))
	w.showNotes()
	p := w.notesPane()
	p.read()
	finding := slices.IndexFunc(p.all, func(it openItem) bool { return it.Kind == openCheck })
	if finding < 0 {
		t.Fatal("no finding listed")
	}
	settings := fyne.CurrentApp().Settings()
	was := settings.Theme()
	t.Cleanup(func() { settings.SetTheme(was); setUILanguage("en") })
	for _, lang := range []string{"en", "de"} {
		for _, scale := range []float32{1, 1.6} {
			setUILanguage(lang)
			settings.SetTheme(bigText{was, scale})
			w.sideSplit.SetOffset(0)
			p.pick(finding, false)
			w.fyneWindow.Content().Refresh()
			if !p.keep.Visible() {
				t.Fatal("no Keep under a finding")
			}
			rowsFit(t, p.detail, fmt.Sprintf("a finding, %s, text ×%.1f, pane %.0f wide", lang, scale, p.detail.Size().Width))
		}
	}
}

// Keep All on a group's head keeps every reading of that group, and only
// that group, as read: their notes out, the lines as they were, no
// revision mark, one undo step.
func TestImportNotesKeepAll(t *testing.T) {
	w := doubtsWindow(t)
	issueNow(t, w, "White", time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	w.showImportNotes()
	p := w.doubtsPane()
	var keepAll *widget.Button
	for id, r := range p.rows {
		if r.note >= 0 || len(p.groups[r.group].Notes) < 2 { // the two speakers', the group of two
			continue
		}
		row := p.list.CreateItem().(*fyne.Container)
		p.showRow(id, row)
		collect(row, func(b *widget.Button) {
			if b.Text == "Keep All" {
				keepAll = b
			}
		})
	}
	if keepAll == nil {
		t.Fatalf("no Keep All on the two speakers' head; rows %v", paneRows(p))
	}
	before := w.textEditor.Text()
	steps := w.textEditor.UndoSteps()
	test.Tap(keepAll)
	text := w.textEditor.Text()
	if strings.Contains(text, "two-speakers") || !strings.Contains(text, "\nANNA AND BEN\n(quietly)") {
		t.Fatalf("kept:\n%s", text)
	}
	if n := len(importNotesOf(text)); n != 2 { // FURHMANN's and MARIKSA's stay
		t.Errorf("%d notes left, want the other groups' 2", n)
	}
	if got := marked(w); len(got) != 0 {
		t.Errorf("marks after Keep All: %v", got)
	}
	if w.textEditor.UndoSteps() != steps+1 {
		t.Errorf("undo steps %d, was %d", w.textEditor.UndoSteps(), steps)
	}
	if got := paneRows(p); len(got) != 4 {
		t.Errorf("the pane after: %v", got)
	}
	w.textEditor.Undo()
	if w.textEditor.Text() != before {
		t.Error("Undo did not bring the notes back")
	}
	// a group of one has its note's Keep, no Keep All
	for id, r := range p.rows {
		if r.note < 0 && len(p.groups[r.group].Notes) == 1 {
			row := p.list.CreateItem().(*fyne.Container)
			p.showRow(id, row)
			collect(row, func(b *widget.Button) {
				if b.Text == "Keep All" {
					t.Errorf("Keep All on %s, a group of one", p.groups[r.group].Key)
				}
			})
		}
	}
}

// Printed double brackets (a PDF's) and notes that may be meant printed
// (Find Notes Meant Printed) are named in the pane, their chips and
// their readings say whether they print, and finding them twice notes
// them once.
func TestBracketNotes(t *testing.T) {
	printed := `\[[SFX: a door slams]]`
	d := lex.Doubt{Kind: lex.DoubtBrackets, Reason: "printed in double brackets, as a note is written",
		Reading: printed, Alternatives: []string{printed[1:]}}
	text := "INT. HALL - NIGHT\n\nDark. " + printed + " [[" + d.Note() + "]]\n\nANNA\nWho's there? [[Music swells]] [[TODO fix]]\n"
	w, _ := scriptWindow(t, text)
	notes := importNotesOf(text)
	if len(notes) != 1 || notes[0].Kind != lex.DoubtBrackets {
		t.Fatalf("notes %+v", notes)
	}
	n := notes[0]
	if got := doubtKindName(n.Kind); got != "Printed double brackets" {
		t.Errorf("kind %q", got)
	}
	if got := readingText(n.Doubt, n.Reading); got != "[[SFX: a door slams]] (printed)" {
		t.Errorf("reading %q", got)
	}
	if got := readingText(n.Doubt, n.Alternatives[0]); got != "[[SFX: a door slams]] (a note)" {
		t.Errorf("alternative %q", got)
	}
	if chips := w.doubtChips(text); len(chips) != 1 || chips[0].Label != "⚑ a note?" || !strings.Contains(chips[0].Tip, "Take makes it a note") {
		t.Errorf("chips %+v", chips)
	}
	w.findNotesMeantPrinted()
	once := w.textEditor.Text()
	notes = importNotesOf(once)
	if len(notes) != 2 || notes[1].Kind != lex.DoubtNoteText || !w.paneOn("importNotes") {
		t.Fatalf("%d notes, pane %v:\n%s", len(notes), w.paneOn("importNotes"), once)
	}
	if got := doubtWords(notes[1]); got != "“[[Music swells]] (a note)” or “[[Music swells]] (printed)”?" {
		t.Errorf("Revision tab's words %q", got)
	}
	w.findNotesMeantPrinted()
	if w.textEditor.Text() != once {
		t.Errorf("found twice:\n%s", w.textEditor.Text())
	}
	w.takeImportNote(notes[1], 0)
	if got := w.textEditor.Text(); !strings.Contains(got, `Who's there? \[[Music swells]] [[TODO fix]]`) || len(importNotesOf(got)) != 1 {
		t.Errorf("taken:\n%s", got)
	}
}
