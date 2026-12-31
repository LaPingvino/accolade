// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/LaPingvino/accolade/internal/structure"
)

// foundIn are d's tags as found in text, as found(w) gives a window's.
func foundIn(d *docFile, text string) []string {
	_, bt, ps := d.breakdownFound(text)
	var out []string
	for _, p := range ps {
		if p.Lost {
			out = append(out, p.Element.Name+"@lost")
			continue
		}
		line, col := bt.LineCol(p.Start)
		out = append(out, p.Element.Name+"@"+string(bt.Runes[p.Start:p.End])+"@"+itoa(line)+":"+itoa(col))
	}
	return out
}

// tuiOn is a terminal session on the file at path with the settings
// given (a window's: where its extras are kept), in a test terminal.
func tuiOn(t *testing.T, settings *Settings, path string) (*tuiTerm, *tuiSession) {
	t.Helper()
	settings.SetString("editor-keys", "standard")
	ts, err := newTUISession(settings, path)
	if err != nil {
		t.Fatal(err)
	}
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(100, 40)
	t.Cleanup(s.Fini)
	m := newTUITerm(s, ts)
	m.draw()
	return m, ts
}

// Rename Everywhere in the window and in the terminal: the same text, the
// breakdown's tags following alike, Undo taking both back.
func TestCharacterRenameBothFrontEnds(t *testing.T) {
	w, path := scriptWindow(t, charsScript)
	tagNow(t, w, "BEN", 0, "Cast")
	tagNow(t, w, "the window", 0, "Props")
	before, text := found(w), w.textEditor.Text()
	// the window: its dialog, the name typed, Rename
	w.showPane("characters", false)
	w.charactersPane().askRename("BEN")
	if w.asked == nil || w.asked.entries[0] == nil || w.asked.entries[0].Text != "BEN" {
		t.Fatalf("the window's dialog: %+v", w.asked)
	}
	w.asked.entries[0].SetText("Hale")
	w.asked.ok()
	wantText, wantTags := w.textEditor.Text(), found(w)
	if !strings.Contains(wantText, "HALE (O.S.)") || strings.Join(wantTags, " ") == strings.Join(before, " ") {
		t.Fatalf("the window did not rename:\n%s\n%q", wantText, wantTags)
	}
	w.undo()
	if w.textEditor.Text() != text || strings.Join(found(w), " ") != strings.Join(before, " ") {
		t.Fatal("the window's Undo")
	}

	// the terminal, on the same file: the cursor on a cue of BEN's, the
	// command from the palette's ex line, the form typed in
	m, ts := tuiOn(t, w.settings, path)
	if got := foundIn(&ts.docFile, ts.ed.Text()); strings.Join(got, " ") != strings.Join(before, " ") {
		t.Fatalf("the terminal finds %q, the window %q", got, before)
	}
	ts.ed.SetCursorOffset(strings.Index(ts.ed.Text(), "BEN (O.S.)"))
	tuiType(m, "<Esc>rename-character<Enter>")
	if ts.shownList() == nil || ts.shownList().title != "Rename BEN" {
		t.Fatalf("no form: %+v (%s)", ts.shownList(), ts.status)
	}
	tuiType(m, "<Enter><C-u>Hale<Enter><C-s>")
	if got := ts.ed.Text(); got != wantText {
		t.Errorf("the terminal's text:\n%s\nthe window's:\n%s", got, wantText)
	}
	if got := foundIn(&ts.docFile, ts.ed.Text()); strings.Join(got, " ") != strings.Join(wantTags, " ") {
		t.Errorf("the terminal's tags %q, the window's %q", got, wantTags)
	}
	if !strings.Contains(ts.status, "renamed") {
		t.Errorf("status %q", ts.status)
	}
	ts.undo()
	if ts.ed.Text() != text {
		t.Fatal("the terminal's Undo left the text renamed")
	}
	if got := foundIn(&ts.docFile, ts.ed.Text()); strings.Join(got, " ") != strings.Join(before, " ") {
		t.Errorf("after Undo the terminal's tags %q, want %q", got, before)
	}
	ts.redo()
	if got := foundIn(&ts.docFile, ts.ed.Text()); ts.ed.Text() != wantText || strings.Join(got, " ") != strings.Join(wantTags, " ") {
		t.Errorf("after Redo %q", got)
	}
}

// The characters in the terminal: the list, a character's commands, the
// one asked for when the cursor is on no cue; Merge, Alias and Not a
// Character as the window's pane does them.
func TestTUICharacters(t *testing.T) {
	m, s := newTestTUI(t, charsScript, "standard", 100, 40)
	ts := m.t
	if !cmd("chars.rename").inTUI() || !cmd("view.characters").inTUI() {
		t.Fatal("the character commands are the window's")
	}
	tuiType(m, "<Esc>characters<Enter>")
	if !onScreen(s, "BEN · ") || !onScreen(s, "ANNA · ") {
		t.Fatalf("no characters:\n%s", strings.Join(screenText(s), "\n"))
	}
	// BEN's commands: Next Cue
	for ts.shownList() != nil && !strings.HasPrefix(ts.shownList().rows[ts.shownList().at].text, "BEN") {
		tuiType(m, "<Down>")
	}
	tuiType(m, "<Enter>")
	if !onScreen(s, "Rename Everywhere") || !onScreen(s, "Next Cue") {
		t.Fatalf("BEN's commands:\n%s", strings.Join(screenText(s), "\n"))
	}
	for !strings.HasPrefix(ts.shownList().rows[ts.shownList().at].text, "Next Cue") {
		tuiType(m, "<Down>")
	}
	tuiType(m, "<Enter>")
	a, b := ts.ed.Buffer().Selection()
	if got := string([]rune(ts.ed.Text())[min(a, b):max(a, b)]); got != "BEN" || !strings.Contains(ts.status, "BEN: cue 1 of 2") {
		t.Errorf("next cue: %q, %q", got, ts.status)
	}
	// the cursor on no cue: the character asked for, narrowed by typing
	ts.ed.SetCursorOffset(0)
	tuiType(m, "<Esc>merge-character<Enter>")
	if ts.shownList() == nil || !onScreen(s, "Which character?") {
		t.Fatalf("not asked which:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "mcc<Enter>")
	if !onScreen(s, "Merge McCLANE Into") {
		t.Fatalf("no merge form:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Enter>ben<Enter><C-s>")
	if got := ts.ed.Text(); strings.Contains(got, "McCLANE") || !strings.Contains(got, "BEN\nYippee") {
		t.Errorf("merged:\n%s", got)
	}
	// an alias and not a character, by name
	if err := ts.runCommand(cmd("chars.alias"), "BEN"); err != nil {
		t.Fatal(err)
	}
	tuiType(m, "<Enter>Benjamin<Enter><C-s>")
	if !strings.Contains(ts.ed.Text(), "BEN = Benjamin") {
		t.Errorf("alias: %q", ts.ed.Text())
	}
	if err := ts.runCommand(cmd("chars.not"), "ANNA"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ts.ed.Text(), "not characters: Monday, ANNA") || !strings.Contains(ts.status, "not a character now") {
		t.Errorf("not a character: %q", ts.status)
	}
	// a rename into a name taken: the merge asked, Back to the form,
	// then merged everywhere (action and dialogue too)
	before := ts.ed.Text()
	ts.ed.SetCursorOffset(strings.Index(before, "BEN (O.S.)"))
	tuiType(m, "<Esc>rename-character<Enter><Enter><C-u>ANNA<Enter><C-s>")
	if ts.ed.Text() != before || !onScreen(s, "Merge Everywhere") {
		t.Fatalf("no merge asked: %q\n%s", ts.status, strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "b") // Back: the rename form again, ANNA still typed
	if !onScreen(s, "Rename BEN") {
		t.Fatalf("not back at the form:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<C-s>m")
	if strings.Contains(ts.ed.Text(), "BEN") || !strings.Contains(ts.status, "merged into ANNA everywhere") {
		t.Errorf("merged into ANNA: %q\n%s", ts.status, ts.ed.Text())
	}
	ts.undo()
	if ts.ed.Text() != before {
		t.Errorf("Undo left it merged:\n%s", ts.ed.Text())
	}
}

// numbersScript is a script to number: three scenes, the second typed
// with its own number.
const numbersScript = "INT. HALL - DAY\n\nAnna waits.\n\nEXT. YARD - NIGHT #7#\n\nRain.\n\nINT. KITCHEN - DAY\n\nTea.\n"

// The scene numbers in the terminal as in the window: Lock, Omit,
// Restore, Number Scenes in Headings, Unlock (asked, Keep or Remove) and
// Renumber (its form), the same text in both.
func TestTUISceneNumbersBothFrontEnds(t *testing.T) {
	w := newTestWindow(t, numbersScript)
	m, s := newTestTUI(t, numbersScript, "standard", 100, 40)
	ts := m.t
	same := func(step string) {
		t.Helper()
		if got, want := ts.ed.Text(), w.textEditor.Text(); got != want {
			t.Fatalf("%s: the terminal\n%s\nthe window\n%s", step, got, want)
		}
	}
	run := func(id string) {
		t.Helper()
		if !cmd(id).inTUI() {
			t.Fatalf("%s is the window's", id)
		}
		if err := ts.runCommand(cmd(id), ""); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		m.draw()
	}
	w.lockSceneNumbers()
	run("production.lockNumbers")
	same("lock")
	if !strings.Contains(ts.ed.Text(), "EXT. YARD - NIGHT #7#") || !strings.Contains(ts.status, "locked") {
		t.Fatalf("not locked: %q\n%s", ts.status, ts.ed.Text())
	}
	at := func(e interface{ SetCursorOffset(int) }, text, word string) {
		e.SetCursorOffset(strings.Index(text, word))
	}
	at(w.textEditor, w.textEditor.Text(), "Tea.")
	at(ts.ed, ts.ed.Text(), "Tea.")
	w.omitScene()
	run("production.omit")
	same("omit")
	if !strings.Contains(ts.ed.Text(), "OMITTED") {
		t.Fatalf("not omitted:\n%s", ts.ed.Text())
	}
	at(w.textEditor, w.textEditor.Text(), "OMITTED")
	at(ts.ed, ts.ed.Text(), "OMITTED")
	w.restoreScene()
	run("production.restore")
	same("restore")
	// Unlock: asked, Remove the numbers the lock gave (the 7 typed stays)
	w.unlockNow(true)
	run("production.unlockNumbers")
	if ts.shownList() == nil || !onScreen(s, "Keep the numbers: every number stays as it is.") {
		t.Fatalf("Unlock asks nothing (%q):\n%s", ts.status, ts.ed.Text())
	}
	tuiType(m, "r")
	same("unlock")
	if !strings.Contains(ts.ed.Text(), "#7#") || strings.Contains(ts.ed.Text(), "#1#") {
		t.Fatalf("the typed number went, or the lock's stayed:\n%s", ts.ed.Text())
	}
	// Renumber: Clean 1…n, from the form as it opens
	w.lockSceneNumbers()
	run("production.lockNumbers")
	w.renumberNow()
	run("production.renumber")
	if !onScreen(s, "OMITTED: Drop them, close the gaps") {
		t.Fatalf("the renumber form:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<C-s>")
	same("renumber")
	if !strings.Contains(ts.ed.Text(), "#3#") {
		t.Fatalf("not renumbered 1…n: %q\n%s", ts.status, ts.ed.Text())
	}
	// by the ex line, as the help says: :renumber with its choices,
	// :unlock remove, :lock, :swap
	tuiType(m, "<Esc>renumber keep 3<Enter>")
	if !strings.Contains(ts.status, "renumbered") {
		t.Errorf(":renumber keep 3: %q", ts.status)
	}
	tuiType(m, "<Esc>unlock remove<Enter>")
	if sceneLockOf(ts.ed.Text()).locked {
		t.Errorf(":unlock remove: %q", ts.status)
	}
	tuiType(m, "<Esc>lock<Enter>")
	if !sceneLockOf(ts.ed.Text()).locked {
		t.Errorf(":lock: %q", ts.status)
	}
	before := ts.ed.Text()
	tuiType(m, "<Esc>swap 1 with 3<Enter>")
	if ts.ed.Text() == before || !strings.HasPrefix(ts.ed.Text(), "INT. KITCHEN") {
		t.Errorf(":swap 1 with 3 (%s):\n%s", ts.status, ts.ed.Text())
	}
	w.textEditor.SetText(ts.ed.Text())
	// Number Scenes in Headings, for a script in a language whose
	// headings take them; here on and off as #n#
	w.toggleNumbersInHeadings()
	run("format.numberScenes")
	same("number scenes")
}

// Script Language… in the terminal as in the window: the language
// chosen from the list (typed to narrow it), Keep Words, the same text
// and language in both; the default for new scripts as asked.
func TestTUIScriptLanguageBothFrontEnds(t *testing.T) {
	const text = "INT. HALL - DAY\n\nAnna waits.\n\nEN. KUIRO - TAGO\n\nAction.\n"
	w := newTestWindow(t, text)
	m, s := newTestTUI(t, text, "standard", 100, 40)
	ts := m.t
	w.changeLanguage("eo", fountainForm, nil)
	if err := ts.runCommand(cmd("format.language"), ""); err != nil {
		t.Fatal(err)
	}
	m.draw()
	if !onScreen(s, "The script is in English") {
		t.Fatalf("no list:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "esperanto<Enter>")
	if !onScreen(s, "Keep words:") {
		t.Fatalf("no form:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Enter>keep<Enter>")
	for !strings.HasPrefix(ts.shownList().rows[ts.shownList().at].text, "[ ]") {
		tuiType(m, "<Down>")
	}
	tuiType(m, " <C-s>")
	if ts.language != "eo" || w.language != "eo" {
		t.Fatalf("languages: terminal %q, window %q (%s)", ts.language, w.language, ts.status)
	}
	if got, want := ts.ed.Text(), w.textEditor.Text(); got != want {
		t.Errorf("the terminal\n%s\nthe window\n%s", got, want)
	}
	if ts.suggestedName != w.suggestedName || !strings.Contains(ts.suggestedName, ".eo.") {
		t.Errorf("names: terminal %q, window %q", ts.suggestedName, w.suggestedName)
	}
	if ts.preferredLanguage() != "eo" {
		t.Errorf("default %q", ts.preferredLanguage())
	}
	// by its name, only marked
	if err := ts.runCommand(cmd("format.language"), "English"); err != nil || ts.language != "en" {
		t.Errorf("back to English: %v, %q", err, ts.language)
	}
}

// Title Page… in the terminal as in the window: the script's fields
// read into the form, one changed, the same title page written; the
// Title Page tab's Add and To the Script.
func TestTUITitlePageBothFrontEnds(t *testing.T) {
	const text = "Title: OLD NAME\nAuthor: Ann Writer\nContact:\n    Ann Writer\n    c/o Agency\n    Main Street 1\nCopyright: 2026\n\nINT. HALL - DAY\n\nAnna waits.\n"
	w := newTestWindow(t, text)
	m, s := newTestTUI(t, text, "standard", 100, 40)
	ts := m.t
	d := NewTitlePageDialog(w)
	d.titleEntry.SetText("NEW NAME")
	d.insertTitlePage()
	if err := ts.runCommand(cmd("file.titlePage"), ""); err != nil {
		t.Fatal(err)
	}
	m.draw()
	if !onScreen(s, "Title: OLD NAME") || !onScreen(s, "Author: Ann Writer") {
		t.Fatalf("the form:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Enter><C-u>NEW NAME<Enter><C-s>")
	if got, want := ts.ed.Text(), w.textEditor.Text(); got != want {
		t.Fatalf("the terminal\n%s\nthe window\n%s", got, want)
	}
	if !strings.Contains(ts.ed.Text(), "    c/o Agency\n    Main Street 1") {
		t.Errorf("the address's lines:\n%s", ts.ed.Text())
	}
	if !strings.Contains(ts.ed.Text(), "Copyright: 2026") {
		t.Errorf("a field the form does not edit went:\n%s", ts.ed.Text())
	}
	ts.ed.SetCursorOffset(0)
	if err := ts.runCommand(cmd("titlepage.add.notes"), ""); err != nil || !strings.Contains(ts.status, "added to the title page") {
		t.Errorf("Add Notes: %v, %q", err, ts.status)
	}
	_ = ts.runCommand(cmd("titlepage.toScript"), "")
	if line, _ := ts.ed.Buffer().Position(ts.ed.CursorOffset()); ts.ed.Buffer().Line(line) != "INT. HALL - DAY" {
		t.Errorf("To the Script: on %q", ts.ed.Buffer().Line(line))
	}
}

// Preferences in the terminal: the form over the settings, the editor
// keys taking at once; auto-save saving a script with a file and changes.
func TestTUIPreferencesAndAutoSave(t *testing.T) {
	m, s := newTestTUI(t, "INT. HALL - DAY\n", "standard", 100, 40)
	ts := m.t
	if err := ts.runCommand(cmd("app.preferences"), ""); err != nil {
		t.Fatal(err)
	}
	m.draw()
	if !onScreen(s, "Editor keys: standard") || !onScreen(s, "Auto-save documents") {
		t.Fatalf("the form:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Enter>vim<Enter>")
	for !strings.Contains(ts.shownList().rows[ts.shownList().at].text, "Auto-save interval") {
		tuiType(m, "<Down>")
	}
	tuiType(m, "<Enter><C-u>0<Enter><C-s>")
	if ts.shownList() == nil || !strings.Contains(ts.status, "How long between two saves") {
		t.Fatalf("a 0 s interval taken: %q", ts.status)
	}
	tuiType(m, "<Enter><C-u>45<Enter><C-s>")
	if ts.editorKeys() != "vim" || ts.settings.GetInt("auto-save-interval") != 45 || ts.status != "Preferences saved" {
		t.Errorf("keys %q, interval %d, %q", ts.editorKeys(), ts.settings.GetInt("auto-save-interval"), ts.status)
	}
	// auto-save, on: a script with a file and changes is saved
	path := filepath.Join(t.TempDir(), "hall.fountain")
	ts.settings.SetBoolean("auto-save", true)
	ts.setFilePath(path)
	ts.ed.SetText("INT. HALL - DAY\n\nNew.\n")
	ts.hasChanges = true
	ts.keepAutoSaving(func() time.Duration { return time.Millisecond })
	deadline := time.Now().Add(5 * time.Second)
	for ts.hasChanges && time.Now().Before(deadline) {
		ts.runJobs()
		time.Sleep(5 * time.Millisecond)
	}
	ts.quit = true
	if got, _ := os.ReadFile(path); string(got) != "INT. HALL - DAY\n\nNew.\n" || !strings.Contains(ts.status, "Auto-saved") {
		t.Errorf("not auto-saved: %q, %q", got, ts.status)
	}
}

// The structural moves in the terminal as in the window: Alt+Down moves
// the scene, the breakdown's tags going with it, Undo bringing both back;
// :move by scene numbers.
func TestTUIStructureMovesBothFrontEnds(t *testing.T) {
	w, path := scriptWindow(t, charsScript)
	tagNow(t, w, "the window", 0, "Props")
	before, text := found(w), w.textEditor.Text()
	w.textEditor.SetCursorOffset(strings.Index(text, "INT. ANNA'S FLAT"))
	w.structDo(structure.MoveDown)
	wantText, wantTags := w.textEditor.Text(), found(w)
	if wantText == text || strings.Join(wantTags, " ") == strings.Join(before, " ") {
		t.Fatalf("the window did not move:\n%s", wantText)
	}
	w.undo()
	if w.textEditor.Text() != text {
		t.Fatal("the window's Undo")
	}
	m, ts := tuiOn(t, w.settings, path)
	ts.ed.SetCursorOffset(strings.Index(text, "INT. ANNA'S FLAT"))
	tuiType(m, "<A-Down>")
	if got := ts.ed.Text(); got != wantText {
		t.Fatalf("the terminal\n%s\nthe window\n%s (%s)", got, wantText, ts.status)
	}
	if got := foundIn(&ts.docFile, ts.ed.Text()); strings.Join(got, " ") != strings.Join(wantTags, " ") {
		t.Errorf("tags: the terminal %q, the window %q", got, wantTags)
	}
	ts.undo()
	if got := foundIn(&ts.docFile, ts.ed.Text()); ts.ed.Text() != text || strings.Join(got, " ") != strings.Join(before, " ") {
		t.Errorf("after Undo %q", got)
	}
	tuiType(m, "<Esc>move 1 after 2<Enter>")
	if ts.ed.Text() != wantText {
		t.Errorf(":move 1 after 2 (%s):\n%s", ts.status, ts.ed.Text())
	}
}

// The cards in the terminal: scenes and sections with their synopses
// and beats; Alt+Down moves the chosen scene, the list following it.
func TestTUICards(t *testing.T) {
	const text = "# Act One\n\nINT. HALL - DAY\n\n= Anna waits.\n\nAnna waits.\n\n= the bell\n\nEXT. YARD - NIGHT\n\nRain.\n"
	m, s := newTestTUI(t, text, "standard", 100, 40)
	ts := m.t
	if err := ts.runCommand(cmd("view.cards"), ""); err != nil {
		t.Fatal(err)
	}
	m.draw()
	for _, want := range []string{"Act One", "1. INT. HALL - DAY", "= Anna waits.", "· the bell", "2. EXT. YARD - NIGHT"} {
		if !onScreen(s, want) {
			t.Fatalf("no %q:\n%s", want, strings.Join(screenText(s), "\n"))
		}
	}
	for !strings.Contains(ts.shownList().rows[ts.shownList().at].text, "INT. HALL") {
		tuiType(m, "<Down>")
	}
	tuiType(m, "<A-Down>")
	if !strings.Contains(ts.ed.Text(), "Rain.\n\nINT. HALL") || ts.shownList() == nil || !strings.Contains(ts.shownList().rows[ts.shownList().at].text, "2. INT. HALL") {
		t.Errorf("not moved, or the list not on it (%q):\n%s", ts.status, ts.ed.Text())
	}
}

// New as: in the terminal: the format picked is the next new script's.
func TestTUINewFormat(t *testing.T) {
	m, _ := newTestTUI(t, "INT. HALL - DAY\n", "standard", 100, 40)
	ts := m.t
	if err := ts.runCommand(cmd("set.newFormat"), ""); err != nil {
		t.Fatal(err)
	}
	_ = ts.runCommand(cmd("set.newFormat"), "stageplay")
	ts.list = nil
	if ts.newFormat != "stageplay" {
		t.Fatalf("picked %q (%s)", ts.newFormat, ts.status)
	}
	before := ts.scriptFormatKey()
	_ = ts.runCommand(cmd("file.newEmpty"), "")
	if ts.scriptFormatKey() != "stageplay" || before == "stageplay" {
		t.Errorf("new script's format %q (before %q)", ts.scriptFormatKey(), before)
	}
}
