// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"image/png"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func trayItem(t *testing.T, m *fyne.Menu, label string) *fyne.MenuItem {
	t.Helper()
	for _, i := range m.Items {
		if i.Label == label {
			return i
		}
	}
	t.Fatalf("no %q in the tray's menu", label)
	return nil
}

// The tray's phone commands: Send is off without a script, sends the one
// there is, and asks which of several; a dialog open in the window is not
// covered with another.
func TestTrayMenu(t *testing.T) {
	a := test.NewTempApp(t)
	app := &Application{fyneApp: a}
	if !trayItem(t, app.createSystemTrayMenu(), "Send to Phone…").Disabled {
		t.Error("Send to Phone without a script")
	}

	w := NewMainWindow(app)
	t.Cleanup(w.fyneWindow.Close)
	app.windows = append(app.windows, w)
	w.currentFile = "/scripts/one.fountain"
	send := trayItem(t, app.createSystemTrayMenu(), "Send to Phone…")
	if send.Disabled || send.Action == nil || send.ChildMenu != nil {
		t.Error("one script: Send to Phone does not send it")
	}
	overlays := w.fyneWindow.Canvas().Overlays()
	trayItem(t, app.createSystemTrayMenu(), "Receive from Phone…").Action()
	if n := len(overlays.List()); n != 1 {
		t.Fatalf("Receive from Phone: %d dialogs, want 1", n)
	}
	send.Action()
	if n := len(overlays.List()); n != 1 {
		t.Errorf("Send to Phone over a dialog: %d dialogs, want 1", n)
	}

	w2 := NewMainWindow(app)
	t.Cleanup(w2.fyneWindow.Close)
	app.windows = append(app.windows, w2)
	send = trayItem(t, app.createSystemTrayMenu(), "Send to Phone…")
	if send.ChildMenu == nil || len(send.ChildMenu.Items) != 2 {
		t.Fatal("two scripts: no choice between them")
	}
	if got := send.ChildMenu.Items[0].Label; got != "one.fountain" {
		t.Errorf("the first script is called %q", got)
	}
	app.windows = app.windows[:1] // closed with the menu still showing it
	send.ChildMenu.Items[1].Action()
	if w2.fyneWindow.Canvas().Overlays().Top() != nil {
		t.Error("a closed window's script sent")
	}
}

// The icon is Accolade's, small, its corners see-through.
func TestTrayIcon(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(trayIcon().Content()))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != trayIconSize || img.Bounds().Dy() != trayIconSize {
		t.Errorf("size %v", img.Bounds())
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Error("the corner is not see-through")
	}
	if _, _, _, a := img.At(trayIconSize/2, 1).RGBA(); a != 0xffff {
		t.Error("the edge is see-through")
	}
}

// Kiosk mode has nothing to show a tray.
func TestTrayNotInKiosk(t *testing.T) {
	was := kioskMode
	t.Cleanup(func() { kioskMode = was })
	kioskMode = false
	if !trayWanted() {
		t.Error("no tray on a desktop")
	}
	kioskMode = true
	if trayWanted() {
		t.Error("a tray in kiosk mode")
	}
}
