// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Production is a tab like the others (the production model's step 3):
// for every screenplay, with no switch to find first, whatever the
// style; never in a Markdown document. The menu bar, the ribbon, the
// side panel, the header, the right-click's tagging, its key and the
// palette all have it.
func TestProductionAlwaysThere(t *testing.T) {
	for _, style := range []string{styleFlexible, styleRigid} {
		t.Run(style, func(t *testing.T) {
			w := newTestWindow(t, "INT. BARN - DAY\n\nRain and a lamp.\n")
			w.settings.SetString(revisionStylePref, style)
			t.Cleanup(func() { w.settings.SetString(revisionStylePref, styleRigid) })
			w.refreshMenu()
			if !slices.Contains(menuTitles(w.fyneWindow.MainMenu()), "Production") {
				t.Errorf("no Production menu: %v", menuTitles(w.fyneWindow.MainMenu()))
			}
			if !slices.Contains(labelsOf(w.fyneWindow.MainMenu(), "View"), "Production") {
				t.Error("View > Production (the pane) is not there")
			}
			w.showPane("production", false)
			if !w.paneShown("production") {
				t.Error("the Production pane does not open")
			}
			w.hidePane("production")
			found := false
			for _, it := range w.headerBar.top.items {
				found = found || it.obj == w.headerBar.button("view.production") && !it.off
			}
			if !found {
				t.Error("the header's Production button is off")
			}
			menu := dumpContextMenu(w)
			if !strings.Contains(menu, "Tag Selection…") {
				t.Errorf("the right-click has no Tag Selection…:\n%s", menu)
			}
			if !slices.ContainsFunc(w.paletteEntries(w.cmdEnv()), func(e paletteEntry) bool { return e.c.id == "production.stripboard" }) {
				t.Error("the palette has no Stripboard")
			}
			r := ribbonOnFor(t, w)
			if !slices.ContainsFunc(r.shownTabs(), func(tb *ribbonTabButton) bool { return tb.title == "Production" }) {
				t.Error("no Production tab on the ribbon")
			}
			r.selectTab("Production")
			if buttonOf(r, "production.reports") == nil || buttonOf(r, "view.production") == nil {
				t.Error("the Production tab has no Reports… or no Production Pane")
			}
			w.setDocumentType(true)
			if slices.ContainsFunc(r.shownTabs(), func(tb *ribbonTabButton) bool { return tb.title == "Production" }) {
				t.Error("a Markdown document has a Production tab")
			}
			w.setDocumentType(false)
		})
	}
	// the switch is gone: no command, menu item or ex name names it
	for _, id := range []string{"file.startProduction", "file.backToWriting", "view.role"} {
		if commands().byID[id] != nil {
			t.Errorf("%s is still a command", id)
		}
	}
}

// Settings from before 0.24 (a role, a script's own role, a top
// row or a Quick row naming the switch's commands) still load: the
// style comes from the role once, the role's settings go, and the gone
// commands are left out where they were named.
func TestOldRoleSettingsOpen(t *testing.T) {
	oldStyle := defaultStyle
	defaultStyle = styleFlexible
	t.Cleanup(func() { defaultStyle = oldStyle })
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	os.MkdirAll(filepath.Join(dir, "accolade"), 0o755)
	script := filepath.Join(dir, "film.fountain")
	os.WriteFile(script, []byte("INT. BARN - DAY\n\nRain.\n"), 0o644)
	path, _ := json.Marshal("writer:" + script) // a Windows path's backslashes escaped
	settings := `{"role": "production", "script-roles": [` + string(path) + `],
		"top-row-desktop": ["+file.startProduction", "+view.role", "-file.backToWriting"]}`
	os.WriteFile(filepath.Join(dir, "accolade", "settings.json"), []byte(settings), 0o644)
	s := NewSettings()
	if s.GetString(revisionStylePref) != styleRigid {
		t.Errorf("a Production user's style: %q", s.GetString(revisionStylePref))
	}
	for _, k := range []string{oldRolePref, oldScriptRolesPref} {
		if _, ok := s.data[k]; ok {
			t.Errorf("%s kept", k)
		}
	}
	if !s.dirty {
		t.Error("the settings were not marked to be saved without the role")
	}
	w := newTestWindow(t, "INT. BARN - DAY\n\nRain.\n")
	old := w.settings.GetStringSlice(topRowPref(false))
	t.Cleanup(func() { w.settings.SetStringSlice(topRowPref(false), old) })
	w.settings.SetStringSlice(topRowPref(false), []string{"+file.startProduction", "+view.role", "-file.backToWriting"})
	w.headerBar.rebuildTop()
	if err := w.LoadFile(script); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(menuTitles(w.fyneWindow.MainMenu()), "Production") {
		t.Error("a script kept as Writer's has no Production menu")
	}
	// its key is there, as before
	if !strings.Contains(dumpShortcuts(w.fyneWindow.MainMenu()), "Primary+Shift+B = Tag Selection…") {
		t.Error("Ctrl+Shift+B (Tag Selection…) is not a key of the script's")
	}
}
