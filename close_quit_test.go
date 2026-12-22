// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"testing"

	"fyne.io/fyne/v2"
)

// Close in the File menu and on the ribbon's File tab, Quit beside it
// there: Close closes this window (as its own close button, and :q),
// Quit the whole app. The browser has neither.
func TestCloseAndQuitHomes(t *testing.T) {
	w := newTestWindow(t, "INT. BARN - DAY\n\nRain.\n")

	// the File menu's Close, with Ctrl+W
	item := menuItemByLabel(t, w, "Close")
	ks, ok := item.Shortcut.(fyne.KeyboardShortcut)
	if !ok || ks.Key() != fyne.KeyW || ks.Mod() != fyne.KeyModifierShortcutDefault {
		t.Errorf("Close shortcut %v, want Ctrl+W", item.Shortcut)
	}

	// both commands, desktop only
	for _, id := range []string{"file.close", "app.quit"} {
		c := commands().byID[id]
		if c == nil {
			t.Fatalf("no command %s", id)
		}
		if !c.applies(cmdEnv{}) || c.applies(cmdEnv{browser: true}) {
			t.Errorf("%s applies desktop %v, browser %v; want true, false",
				id, c.applies(cmdEnv{}), c.applies(cmdEnv{browser: true}))
		}
	}

	// the ribbon's File tab holds both
	found := map[string]bool{}
	for _, tab := range commands().ribbon {
		if tab.title != "File" {
			continue
		}
		for _, g := range tab.groups {
			for _, h := range g.homes {
				found[h.id] = true
			}
		}
	}
	for _, id := range []string{"file.close", "app.quit"} {
		if !found[id] {
			t.Errorf("the ribbon's File tab has no %s", id)
		}
	}
}

// Running Close closes the window, as :q does.
func TestCloseCommandClosesWindow(t *testing.T) {
	w := newTestWindow(t, "INT. BARN - DAY\n\nRain.\n")
	closed := false
	w.fyneWindow.SetOnClosed(func() { closed = true })
	commands().byID["file.close"].run(w)
	if !closed {
		t.Error("file.close did not close the window")
	}
}
