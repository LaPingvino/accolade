// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/accolade/internal/collab"
)

// accolade --join <link> opens the window on the shared script; --join
// alone asks for the link; Accolade's own link joins as the web link.
func TestStartJoinWindow(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	_, app := newDialogTestWindow(t)
	holdUI(t)
	key, _ := collab.NewKey()
	_ = os.Remove(keptSharedPath(key))
	before := len(app.windows)
	app.startJoin = startJoin{on: true, link: appLink(key)}
	app.openStart([]string{"accolade"})
	if len(app.windows) != before+1 {
		t.Fatalf("%d windows, want %d", len(app.windows), before+1)
	}
	w := app.windows[len(app.windows)-1]
	t.Cleanup(w.stopSharing)
	if w.shared == nil || w.shared.key != key || w.shared.followOnly {
		t.Fatalf("the window did not join: %q", w.statusText())
	}

	// Edit Together offers both links, each with its Copy
	w.shareLinkDialog()
	top := w.fyneWindow.Canvas().Overlays().Top()
	for _, b := range []string{"Copy the link", "Copy the Accolade link"} {
		if buttonIn(top, b) == nil {
			t.Errorf("no %s in Edit Together", b)
		}
	}
	buttonIn(top, "Copy the Accolade link").OnTapped()
	if got := fyne.CurrentApp().Clipboard().Content(); got != appLink(key) {
		t.Errorf("copied %q", got)
	}
	closeOverlays(w)

	app.startJoin = startJoin{on: true}
	app.openStart([]string{"accolade"})
	asked := app.windows[len(app.windows)-1]
	if asked.shared != nil || !overlayHas(asked.fyneWindow, "Join a Shared Script") {
		t.Error("--join alone did not ask for the link")
	}
	closeOverlays(asked)
}

// The terminal joins by Accolade's own link (accolade --tui --join), and
// its Edit Together shows and copies both links.
func TestTUIJoinsAppLink(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	m, _ := newTestTUI(t, "", "standard", 100, 30)
	key, _ := collab.NewKey()
	_ = os.Remove(keptSharedPath(key))
	if err := m.t.joinArg(appLink(key)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { leaveSharing(m.t) })
	if m.t.shared == nil || m.t.shared.key != key {
		t.Fatalf("not joined: %q", m.t.status)
	}
	if err := m.t.joinArg("accolade://open#k=" + key.String()); err == nil {
		t.Error("a broken accolade: link was taken")
	}
	m.t.showShareLink()
	var rows []string
	for _, r := range m.t.list.rows {
		rows = append(rows, r.text)
	}
	all := strings.Join(rows, "")
	if !strings.Contains(all, shareLink(key)) || !strings.Contains(all, appLink(key)) {
		t.Errorf("the links shown: %q", rows)
	}
	if m.t.clip != shareLink(key) {
		t.Errorf("copied %q", m.t.clip)
	}
	for _, r := range m.t.list.rows {
		if r.text == T("Copy the Accolade link") {
			r.act()
		}
	}
	if m.t.clip != appLink(key) {
		t.Errorf("Copy the Accolade link copied %q", m.t.clip)
	}
}

// overlayHas reports whether the dialog on top of w shows text.
func overlayHas(w fyne.Window, text string) bool {
	top := w.Canvas().Overlays().Top()
	return top != nil && hasText(top, text)
}
