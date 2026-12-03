// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// The buttons a user would press for each versions task all lead there
// (check-likely-buttons): the Versions menu, the Versions tab, the
// palette's words, in a screenplay and a Markdown document, as Writer
// and as Production.
func TestVersionsLikelyButtons(t *testing.T) {
	tasks := []struct {
		id      string
		label   string
		words   []string // what a user may type in the palette
		mdToo   bool
		flexOne bool // Flexible's alone
	}{
		{"file.saveDraft", "Save Version…", []string{"save version", "save draft", "checkpoint"}, true, false},
		{"versions.sentOut", "Record as Sent Out…", []string{"sent out", "send", "deliver"}, true, false},
		{"file.drafts", "Versions…", []string{"versions", "drafts", "history"}, true, false},
		{"collab.compare", "Compare…", []string{"compare", "diff"}, true, false},
		{"versions.continue", "Continue from Here…", []string{"continue", "restore", "go back", "revert"}, true, false},
		{"versions.since", "Changes Since", []string{"changes since", "track changes"}, false, true},
	}
	for _, md := range []bool{false, true} {
		for _, role := range []string{roleWriter, roleProduction} {
			for _, style := range []string{styleFlexible, styleRigid} {
				name := map[bool]string{false: "screenplay", true: "markdown"}[md] + "/" + role + "/" + style
				t.Run(name, func(t *testing.T) {
					w := newTestWindow(t, "INT. BARN - DAY\n\nRain.\n")
					workAsFor(t, w, role)
					w.settings.SetString(revisionStylePref, style)
					t.Cleanup(func() { w.settings.SetString(revisionStylePref, styleRigid) })
					w.setDocumentType(md)
					r := ribbonOnFor(t, w)
					r.selectTab("Versions")
					if r.selected != "Versions" {
						t.Fatalf("no Versions tab: %s", r.selected)
					}
					env := w.cmdEnv()
					entries := w.paletteEntries(env)
					for _, task := range tasks {
						want := (!md || task.mdToo) && (!task.flexOne || (style == styleFlexible && !md))
						c := commands().byID[task.id]
						if c.applies(env) != want {
							t.Errorf("%s applies: %v", task.id, !want)
							continue
						}
						if !want {
							continue
						}
						if buttonOf(r, task.id) == nil {
							t.Errorf("%s: not on the Versions tab", task.label)
						}
						if !inMenuDef("Versions", task.id) {
							t.Errorf("%s: not in the Versions menu", task.label)
						}
						for _, q := range task.words {
							m := paletteMatches(entries, q)
							if !slices.ContainsFunc(m[:min(4, len(m))], func(e paletteEntry) bool { return e.c.id == task.id }) {
								t.Errorf("the palette's %q does not find %s", q, task.label)
							}
						}
					}
					// the Rigid group: Final Draft's words, for a writer too
					rigid := style == styleRigid && !md
					for _, id := range []string{"versions.issue", "versions.lockPages"} {
						if (buttonOf(r, id) != nil) != rigid {
							t.Errorf("%s on the tab: %v, Rigid %v", id, buttonOf(r, id) != nil, rigid)
						}
					}
					if rigid {
						for _, q := range []string{"blue pages", "issue revision"} {
							m := paletteMatches(entries, q)
							if len(m) == 0 || !slices.ContainsFunc(m[:min(4, len(m))], func(e paletteEntry) bool { return e.c.id == "versions.issue" && !e.away }) {
								t.Errorf("the palette's %q does not find Issue Revision…", q)
							}
						}
					}
					// the other style one click away, on the tab
					if !md && buttonOf(r, "versions.style") == nil {
						t.Error("no Style on the Versions tab")
					}
				})
			}
		}
	}
}

// inMenuDef tells whether the menu bar's menu title has command id.
func inMenuDef(title, id string) bool {
	for _, m := range commands().menuBar {
		if m.title == title {
			var in func(hs []home) bool // in its submenus too (View > Open Alone)
			in = func(hs []home) bool {
				return slices.ContainsFunc(hs, func(h home) bool { return h.id == id || in(h.sub) })
			}
			return in(m.homes)
		}
	}
	return false
}

// Save Version's dialog offers Record as Sent Out instead: the button
// one presses for "I sent it" while saving leads there.
func TestSaveVersionOffersSentOut(t *testing.T) {
	w := draftsWindow(t)
	w.showSaveDraft()
	if !dialogShows(w, "Record it as sent out") {
		t.Fatal("Save Version does not say what sent out is")
	}
	var b *widget.Button
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *widget.Button:
			if x.Text == "Record as Sent Out Instead…" {
				b = x
			}
		case *fyne.Container:
			for _, c := range x.Objects {
				walk(c)
			}
		case fyne.Widget:
			for _, c := range test.WidgetRenderer(x).Objects() {
				walk(c)
			}
		}
	}
	walk(w.fyneWindow.Canvas().Overlays().Top())
	if b == nil {
		t.Fatal("no Record as Sent Out Instead…")
	}
	test.Tap(b)
	if !dialogShows(w, "Record as Sent Out") {
		t.Error("it does not lead to Record as Sent Out")
	}
}

// Record as Sent Out: a screenplay's is the next revision set, its scene
// numbers written into the headings, who it went to kept; a Markdown
// document's its text, sent.
func TestRecordSentOut(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	w.settings.SetString(revisionStylePref, styleFlexible)
	t.Cleanup(func() { w.settings.SetString(revisionStylePref, styleRigid) })
	var got savedDraft
	called := false
	w.recordSentOut("First to Anna", "Anna (producer)", time.Date(2026, 11, 2, 0, 0, 0, 0, time.Local), func(d savedDraft, err error) {
		if err != nil {
			t.Fatal(err)
		}
		got, called = d, true
	})
	waitFor(t, "recorded", func() bool { return called })
	if got.Name != "First to Anna" || got.To != "Anna (producer)" || got.Colour != "White" || got.Issued != "2026-11-02" || historyKind(got) != tomlSent {
		t.Errorf("recorded %+v", got)
	}
	if !strings.Contains(w.textEditor.Text(), "INT. HOUSE - DAY #1#") {
		t.Errorf("the scene numbers are not in the headings:\n%s", w.textEditor.Text())
	}
	if w.settings.GetString(sentToPref) != "Anna (producer)" {
		t.Error("who it went to is not offered next time")
	}
	// Flexible: the changes since it, in the next colour
	replaceText(t, w, "It never stops.", "It never ever stops.")
	if m := marked(w); len(m) != 1 || m["It never ever stops."] != "Blue" {
		t.Errorf("since White: %v", m)
	}

	md := newTestWindow(t, "# Chapter\n\nIt rains.\n")
	md.setDocumentType(true)
	called = false
	md.recordSentOut("To my editor", "Sam", time.Now(), func(d savedDraft, err error) {
		if err != nil {
			t.Fatal(err)
		}
		got, called = d, true
	})
	waitFor(t, "recorded", func() bool { return called })
	if got.Name != "To my editor" || got.To != "Sam" || historyKind(got) != tomlSent || got.Colour != "" {
		t.Errorf("Markdown's %+v", got)
	}
	if md.textEditor.Text() != "# Chapter\n\nIt rains.\n" {
		t.Error("recording changed a Markdown document")
	}
}

// Flexible's Changes Since: my last sent-out version by default, any
// version when chosen, in the margin and the export alike; Rigid shows
// the official line's sets.
func TestFlexibleChangesSince(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	w.settings.SetString(revisionStylePref, styleFlexible)
	t.Cleanup(func() { w.settings.SetString(revisionStylePref, styleRigid) })
	issueNow(t, w, "White", time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	replaceText(t, w, "Mud everywhere.", "Mud everywhere, and a dog.")
	mine, _ := saveDraftNow(t, w, "Mine")
	w.versionsChanged()
	replaceText(t, w, "Dry at last.", "Dry at long last.")
	if m := marked(w); len(m) != 2 {
		t.Errorf("since White: %v", m)
	}
	if w.sinceName() != "White" {
		t.Errorf("Changes Since shows %q", w.sinceName())
	}
	w.setSince(mine.ID)
	if m := marked(w); len(m) != 1 || m["Dry at long last."] != "Blue" {
		t.Errorf("since Mine: %v", m)
	}
	if w.sinceName() != "Mine" {
		t.Errorf("Changes Since shows %q", w.sinceName())
	}
	_, marks := w.exportRevisions(w.textEditor.Text(), false)
	n := 0
	for _, m := range marks {
		if m != "" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("the export marks %d lines since Mine", n)
	}
	// its menu: the default, then each version
	menu := w.sinceMenu()
	if menu.Items[0].Checked || !slices.ContainsFunc(menu.Items, func(it *fyne.MenuItem) bool { return it.Label == draftLabel(mine) && it.Checked }) {
		t.Error("the menu does not check Mine")
	}
	w.setSince("")
	if m := marked(w); len(m) != 2 {
		t.Errorf("back to the default: %v", m)
	}
}

// Switching the style while the Versions tab is in front brings the
// Rigid group, or takes it away, at once.
func TestVersionsTabFollowsStyle(t *testing.T) {
	w := newTestWindow(t, "INT. BARN - DAY\n\nRain.\n")
	w.settings.SetString(revisionStylePref, styleRigid)
	t.Cleanup(func() { w.settings.SetString(revisionStylePref, styleRigid) })
	r := ribbonOnFor(t, w)
	r.selectTab("Versions")
	if buttonOf(r, "versions.issue") == nil {
		t.Fatal("Rigid: no Issue Revision…")
	}
	w.setStyle(styleFlexible)
	w.ribbonRefresh()
	if buttonOf(r, "versions.issue") != nil || buttonOf(r, "versions.since") == nil {
		t.Error("Flexible chosen on the tab: the Rigid group stays, or no Changes Since")
	}
}

// As Writer: Record as Sent Out, Issue Revision… and Lock Pages work
// without the Production role, and the version recorded is the one
// given back.
func TestVersionsAsWriter(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	workAsFor(t, w, roleWriter)
	var got savedDraft
	called := false
	w.recordSentOut("White", "", time.Date(2026, 11, 2, 0, 0, 0, 0, time.Local), func(d savedDraft, err error) {
		if err != nil {
			t.Fatal(err)
		}
		got, called = d, true
	})
	waitFor(t, "recorded", func() bool { return called })
	if got.Colour != "White" || !strings.Contains(w.textEditor.Text(), "#1#") || w.writerView() != true {
		t.Errorf("as Writer: %+v, role writer %v", got, w.writerView())
	}
	runCmd(w, "versions.lockPages")
	waitFor(t, "locked", func() bool { return pageLockOf(w.textEditor.Text()) != nil })
	replaceText(t, w, "Mud everywhere.", "Mud everywhere, and a dog.")
	runCmd(w, "versions.issue") // the dialog: the route a writer takes
	if !dialogShows(w, "Issue Blue") {
		t.Error("Issue Revision… does not offer Blue")
	}
	issueLocking(t, w, "Blue", 20)
	if c, err := w.revisionChainNow(); err != nil || len(c.issues) != 2 {
		t.Errorf("the chain as Writer: %v", err)
	}
	if !w.writerView() {
		t.Error("the role flipped")
	}
}
