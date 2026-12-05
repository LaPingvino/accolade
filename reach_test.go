// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The palette, asked in the words a writer types for a common task,
// offers the command that does it among its first three: as a writer
// (production's commands found by name) and as production.
func TestReachPalette(t *testing.T) {
	w, _ := scriptWindow(t, "INT. ROOM - DAY\n\nRain.\n")
	for _, c := range []struct{ query, id string }{
		{"add character", "write.newCharacter"}, {"new character", "write.newCharacter"},
		{"add scene", "write.newScene"}, {"new scene", "write.newScene"},
		{"add note", "write.note"}, {"comment", "write.note"},
		{"section", "write.section"}, {"add section", "write.section"}, {"synopsis", "write.synopsis"},
		{"tag", "production.tag"}, {"prop", "production.tag"}, {"tag a prop", "production.tag"},
		{"export pdf", "file.exportPDF"}, {"pdf", "file.exportPDF"}, {"fdx", "file.export"}, {"final draft", "file.export"},
		{"fdr", "file.open"}, {"open final draft", "file.open"}, {"final draft 7", "file.open"},
		{"share", "file.share"}, {"collaborate", "file.share"},
		{"stage play", "format.scriptFormat"}, {"comic", "format.scriptFormat"},
		{"lock scenes", "production.lockNumbers"}, {"scene numbers", "production.lockNumbers"},
		{"number scenes", "format.numberScenes"},
		{"title page", "file.titlePage"}, {"replace", "edit.replace"},
		{"switch to markdown", "view.documentType"}, {"example", "file.openSample"}, {"sample", "file.openSample"},
		{"undo", "edit.undo"}, {"revert", "file.drafts"}, {"history", "file.drafts"},
		{"import notes", "edit.importNotes"}, {"doubts", "edit.importNotes"}, {"readings in doubt", "edit.importNotes"},
	} {
		for _, writer := range []bool{true, false} {
			env := w.cmdEnv()
			env.writer = writer
			m := paletteMatches(w.paletteEntries(env), c.query)
			found := false
			var got []string
			for i := 0; i < len(m) && i < 3; i++ {
				got = append(got, m[i].label)
				found = found || m[i].c.id == c.id
			}
			if !found {
				t.Errorf("writer %v: %q offers %q, not %s", writer, c.query, got, c.id)
			}
		}
	}
}

// The menu bar's Format menu has New Character…, Add Section, Add
// Synopsis and Script Format; the ribbon's Write > Scene has them behind
// its launcher, the Characters tab New Character….
func TestReachHomes(t *testing.T) {
	w, _ := scriptWindow(t, "INT. ROOM - DAY\n\nRain.\n")
	var format []string
	for _, m := range w.buildMainMenu().Items {
		if m.Label == "Format" {
			for _, it := range m.Items {
				format = append(format, it.Label)
			}
		}
	}
	for _, want := range []string{"New Character…", "Add Section", "Add Synopsis", "Script Format"} {
		if !strings.Contains(strings.Join(format, "|"), want) {
			t.Errorf("Format has no %s: %q", want, format)
		}
	}
	for _, tab := range commands().ribbon {
		for _, g := range tab.groups {
			switch {
			case tab.title == "Write" && g.title == "Scene":
				for _, id := range []string{"write.newCharacter", "write.section", "write.synopsis"} {
					if !containsHome(g.more, id) && !containsHome(g.homes, id) {
						t.Errorf("Write > Scene has no %s", id)
					}
				}
			case tab.title == "Characters" && g.title == "Character":
				if !containsHome(g.homes, "write.newCharacter") {
					t.Error("the Characters tab has no New Character…")
				}
			}
		}
	}
}

// A right-click in the script offers Add Note, and in a Markdown
// document the clipboard and Add Note (it showed nothing there).
func TestReachRightClick(t *testing.T) {
	labels := func(w *MainWindow) string {
		var out []string
		for _, it := range w.menuItems(commands().context, w.cmdEnv()) {
			out = append(out, it.Label)
		}
		return strings.Join(out, "|")
	}
	w, _ := scriptWindow(t, "INT. ROOM - DAY\n\nRain.\n")
	if got := labels(w); !strings.Contains(got, "Add Note") {
		t.Errorf("the script's right-click: %s", got)
	}
	md := mdWindow(t, "# Story\n\nOnce|.\n", -1, -1)
	got := labels(md)
	if !strings.Contains(got, "Add Note") || !strings.Contains(got, "Copy") || strings.Contains(got, "Tag") {
		t.Errorf("a document's right-click: %s", got)
	}
}

// Add Section and Add Synopsis write their mark with a sample selected
// to type over, one undo step.
func TestReachSectionSynopsis(t *testing.T) {
	const script = "INT. ROOM - DAY\n\nRain.\n"
	for _, c := range []struct{ id, line, sel string }{
		{"write.section", "# Act One", "Act One"},
		{"write.synopsis", "= What happens here (type over this).", "What happens here (type over this)."},
	} {
		w := newTestWindow(t, script)
		w.textEditor.Edit(func(b *buffer.Buffer) { b.SetCursor(0, false) })
		cmd(c.id).run(w)
		if got := w.textEditor.Text(); !strings.Contains(got, "\n"+c.line+"\n") {
			t.Errorf("%s: %q", c.id, got)
		}
		if got := w.textEditor.SelectedText(); got != c.sel {
			t.Errorf("%s: selected %q, want %q", c.id, got, c.sel)
		}
		w.textEditor.Undo()
		if got := w.textEditor.Text(); got != script {
			t.Errorf("%s: one undo left %q", c.id, got)
		}
	}
}

// Format > Script Format lists the formats, the script's ticked; one
// chosen is the script's format.
func TestReachScriptFormatMenu(t *testing.T) {
	w, _ := scriptWindow(t, "INT. ROOM - DAY\n\nRain.\n")
	old := w.scriptFormatKey()
	t.Cleanup(func() { w.setScriptFormat(old); _ = w.settings.Save() })
	var play *fyne.MenuItem
	ticked := 0
	for _, it := range w.scriptFormatMenu().Items {
		if it.Checked {
			ticked++
		}
		if strings.HasPrefix(it.Label, "Stage play") && play == nil {
			play = it
		}
	}
	if ticked != 1 || play == nil {
		t.Fatalf("ticked %d, stage play %v", ticked, play != nil)
	}
	play.Action()
	if w.lex().format(w.scriptFormatKey()).Name != play.Label {
		t.Errorf("format %q after choosing %q", w.scriptFormatKey(), play.Label)
	}
}

// A greyed command says what to do first: on its ribbon button and in
// the palette; Choose Source… is named where it is.
func TestReachOffReasons(t *testing.T) {
	w, _ := scriptWindow(t, "INT. ROOM - DAY\n\nRain.\n")
	env := w.cmdEnv()
	if got := cmd("source.link").offWhy(env); !strings.Contains(got, "Choose Source") {
		t.Errorf("Link Selection Here without a source: %q", got)
	}
	for _, e := range w.paletteEntries(env) {
		if e.c.id == "source.link" && (!e.off || !strings.Contains(e.home, "Choose Source")) {
			t.Errorf("the palette's Link: off %v, %q", e.off, e.home)
		}
	}
	if cmd("source.choose").offWhy(env) != "" {
		t.Error("Choose Source… has a reason to be off")
	}
	if got := w.sourceWhere(); got != "Adaptation > Choose Source…" {
		t.Errorf("in Menus: %q", got)
	}
	r := ribbonOnFor(t, w)
	if got := w.sourceWhere(); got != "File > Adapt > Choose Source…" {
		t.Errorf("on the ribbon: %q", got)
	}
	r.selectTab("Production")
	bs := r.byID["production.unlockNumbers"]
	if len(bs) == 0 {
		t.Fatal("no Unlock on the Production tab")
	}
	b := bs[0]
	if !b.disabled || !strings.Contains(b.AccessibilityLabel(), "Lock Scene Numbers first") {
		t.Errorf("Unlock: disabled %v, %q", b.disabled, b.AccessibilityLabel())
	}
	b.press() // a tap on a phone, no tooltip: the status line says it
	if got := w.statusLabel.Text; !strings.Contains(got, "Lock Scene Numbers first") {
		t.Errorf("a grey Unlock tapped: status %q", got)
	}
}

// At a phone's width the Write tab's Scene group still opens on New
// Character…, Add Section, Add Synopsis and Add Note (its launcher).
func TestReachPhone(t *testing.T) {
	w, _ := scriptWindow(t, "INT. ROOM - DAY\n\nRain.\n")
	r := ribbonOnFor(t, w)
	toPhone(t, w)
	r.selectTab("Write")
	l := launcherOf(r, "More Scene")
	if l == nil {
		t.Fatal("no Scene launcher on a phone")
	}
	l.press()
	for _, id := range []string{"write.newCharacter", "write.section", "write.synopsis", "write.note"} {
		if bs := r.byID[id]; len(bs) == 0 || bs[0].disabled {
			t.Errorf("%s not on the phone's More Scene tab", id)
		}
	}
}

// New Character… is a script's command (a Markdown document's characters
// are whoever it names).
func TestReachNewCharacterCommand(t *testing.T) {
	w, _ := scriptWindow(t, "INT. ROOM - DAY\n\nRain.\n")
	if !cmd("write.newCharacter").applies(w.cmdEnv()) {
		t.Fatal("New Character… does not apply in a script")
	}
	md := mdWindow(t, "# Story\n", 0, 0)
	if cmd("write.newCharacter").applies(md.cmdEnv()) {
		t.Error("New Character… in a Markdown document")
	}
}

// The right-click's Add Note, pressed, writes a note in the script and in
// a Markdown document.
func TestReachRightClickNote(t *testing.T) {
	press := func(w *MainWindow) {
		t.Helper()
		c := w.fyneWindow.Canvas()
		c.Focus(w.textEditor)
		w.textEditor.OnSecondaryTapped(fyne.NewPos(10, 10))
		top := c.Overlays().Top()
		if top == nil {
			t.Fatal("no menu on a right-click")
		}
		items := w.menuItems(commands().context, w.cmdEnv())
		c.Overlays().Remove(top) // as a menu item does: the menu dismissed, then its action
		for _, it := range items {
			if it.Label == "Add Note" {
				it.Action()
				return
			}
		}
		t.Fatal("no Add Note")
	}
	w, _ := scriptWindow(t, "INT. ROOM - DAY\n\nRain.\n")
	press(w)
	if !strings.Contains(w.textEditor.Text(), "[[") {
		t.Errorf("the script's right-click Add Note wrote nothing: %q", w.textEditor.Text())
	}
	md := mdWindow(t, "# Story\n\nOnce|.\n", -1, -1)
	press(md)
	if !strings.Contains(md.textEditor.Text(), "<!--") {
		t.Errorf("a document's right-click Add Note wrote nothing: %q", md.textEditor.Text())
	}
}

// Start Production (Joop: like Start a Screenplay from Markdown): a
// writer's way to the production tools on the File tab, and Back to
// Writing its counterpart.
func TestStartProduction(t *testing.T) {
	w, _ := scriptWindow(t, "INT. ROOM - DAY\n\nRain.\n")
	old := w.settings.GetString(rolePref)
	t.Cleanup(func() { w.settings.SetString(rolePref, old); _ = w.settings.Save() })
	w.workAs(roleWriter)
	if w.role() != roleWriter {
		t.Fatalf("role %q", w.role())
	}
	w.startProduction()
	if w.role() != roleProduction {
		t.Errorf("after Start Production: %q", w.role())
	}
	w.backToWriting()
	if w.role() != roleWriter {
		t.Errorf("after Back to Writing: %q", w.role())
	}
	if !writerRole.in(cmdEnv{writer: true}) || writerRole.in(cmdEnv{}) || productionRole.in(cmdEnv{writer: true}) {
		t.Error("the roles' commands are not where they belong")
	}
}

// The palette's search survives labels with multi-byte runes before the
// match (typing "helix" crashed it: a byte index used on runes).
func TestFuzzyScoreRunes(t *testing.T) {
	for _, s := range []string{"Editor Keys › Helix", "Write with Vim or Helix keys…", "… › … › helix", "héllo helix"} {
		if fuzzyScore("helix", s) == 0 {
			t.Errorf("%q: no match", s)
		}
	}
	if fuzzyScore("helix", "Write with Vim or Helix keys…") < 4000 {
		t.Error("a word start is not scored as one")
	}
}
