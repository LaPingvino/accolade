// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A new user works Flexible; a user from before the styles gets the one
// their role says, once, and keeps a style they chose.
func TestStyleOfNewAndOldUsers(t *testing.T) {
	oldRole, oldStyle := defaultRole, defaultStyle
	defaultRole, defaultStyle = roleWriter, styleFlexible
	t.Cleanup(func() { defaultRole, defaultStyle = oldRole, oldStyle })
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if s := NewSettings(); s.GetString(revisionStylePref) != styleFlexible {
		t.Errorf("a new user: %q", s.GetString(revisionStylePref))
	}
	os.MkdirAll(filepath.Join(dir, "accolade"), 0o755)
	write := func(json string) *Settings {
		os.WriteFile(filepath.Join(dir, "accolade", "settings.json"), []byte(json), 0o644)
		return NewSettings()
	}
	if s := write(`{"role": "production"}`); s.GetString(revisionStylePref) != styleRigid || !s.dirty {
		t.Errorf("Production before the styles: %q (kept: %v)", s.GetString(revisionStylePref), s.dirty)
	}
	if s := write(`{"role": "writer"}`); s.GetString(revisionStylePref) != styleFlexible {
		t.Errorf("Writer before the styles: %q", s.GetString(revisionStylePref))
	}
	// before the role too: the role from what the settings show, then the style from it
	if s := write(`{"scene-number-style": "A11"}`); s.GetString(revisionStylePref) != styleRigid {
		t.Errorf("a producer from before the role: %q", s.GetString(revisionStylePref))
	}
	if s := write(`{"role": "production", "revision-style": "flexible"}`); s.GetString(revisionStylePref) != styleFlexible {
		t.Error("a chosen style was not kept")
	}
}

// Preferences' Versions & Production section has the style, each with
// its line; choosing it there sets it.
func TestStylePreferences(t *testing.T) {
	w, app := newDialogTestWindow(t)
	w.settings.SetString(revisionStylePref, styleFlexible)
	t.Cleanup(func() { w.settings.SetString(revisionStylePref, styleRigid) })
	pd := NewPreferencesDialog(app, w.fyneWindow)
	app.prefs = pd
	t.Cleanup(func() { app.prefs = nil })
	w.app = app
	r := pd.row(revisionStylePref)
	if r == nil {
		t.Fatal("no style row")
	}
	if pd.styleSelect.Selected != "Flexible" {
		t.Errorf("shows %q", pd.styleSelect.Selected)
	}
	shown := strings.Join(labelsIn(r.hintObj), "\n")
	for _, l := range styleLines {
		if !strings.Contains(shown, l) {
			t.Errorf("the row does not say %q: %q", l, shown)
		}
	}
	pd.styleSelect.SetSelected("Rigid")
	pd.saveSettings()
	if !w.rigid() {
		t.Error("Rigid chosen in Preferences, not saved")
	}
	// set elsewhere (the Versions tab): Preferences follows
	w.setStyle(styleFlexible)
	if pd.styleSelect.Selected != "Flexible" {
		t.Errorf("Preferences did not follow: %q", pd.styleSelect.Selected)
	}
}

// Rigid: the pages print as the official line's last version locked
// them, even when the script's block lost its copy of the lock; Flexible
// prints the block's lock alone.
func TestRigidPagesFromOfficialLine(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, pagesScript())
	issueLocking(t, w, "White", 1)
	if pageLockOf(w.textEditor.Text()) == nil {
		t.Fatal("White locked no pages")
	}
	w.writePageLock(nil, nil) // the block's copy gone (by hand, another app)
	if pageLockOf(w.textEditor.Text()) != nil {
		t.Fatal("the block still has the lock")
	}
	w.revisionGen++
	if j := w.outputJob(w.pageSetup(), "pdf", w.textEditor.Text(), nil); j.lock == nil {
		t.Error("Rigid: the official line's lock not used")
	}
	w.settings.SetString(revisionStylePref, styleFlexible)
	t.Cleanup(func() { w.settings.SetString(revisionStylePref, styleRigid) })
	if j := w.outputJob(w.pageSetup(), "pdf", w.textEditor.Text(), nil); j.lock != nil {
		t.Error("Flexible: a lock the block does not have")
	}
}
