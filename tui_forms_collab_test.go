// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"strings"
	"testing"

	"github.com/LaPingvino/accolade/internal/collab"
)

// A shared script's rename and move from the terminal reach the window:
// the text as the terminal's, the window's tag gone with its scene.
func TestTUIRenameAndMoveTogether(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	_, app := newDialogTestWindow(t)
	holdUI(t)
	a := app.newWindow()
	a.textEditor.SetText(tuiTogetherScript + "\nANNA\nWho is there?\n")
	key, _ := collab.NewKey()
	a.startSharing(key, false)
	sayAs(a, "Ann")
	tagNow(t, a, "lamp", 0, "Props")
	t.Cleanup(a.stopSharing)

	m, _ := newTestTUI(t, "", "standard", 100, 24)
	tuiPump(t, m)
	tuiJoin(t, m, key, "Tom")
	ts := m.t
	connectSessions(t, a.shared.session, ts.shared.session)
	waitFor(t, "the terminal has the script", func() bool { return strings.Contains(ts.ed.Text(), "Who is there?") })

	if err := ts.runCommand(cmd("chars.rename"), "ANNA"); err != nil {
		t.Fatal(err)
	}
	tuiType(m, "<Enter><C-u>Hanna<Enter><C-s>")
	textIs(t, a, "a", ts.ed.Text())
	if !strings.Contains(a.textEditor.Text(), "HANNA\nWho is there?") {
		t.Fatalf("the rename did not reach the window:\n%s", a.textEditor.Text())
	}
	ts.ed.SetCursorOffset(strings.Index(ts.ed.Text(), "INT. LOFT"))
	tuiType(m, "<A-Up>")
	textIs(t, a, "a", ts.ed.Text())
	if !strings.HasPrefix(a.textEditor.Text(), "INT. LOFT") {
		t.Fatalf("the move did not reach the window:\n%s", a.textEditor.Text())
	}
	waitFor(t, "the window's tag with its scene", func() bool {
		f := found(a)
		return len(f) == 1 && strings.Contains(f[0], "lamp@") && strings.HasSuffix(f[0], "002:017")
	})
}
