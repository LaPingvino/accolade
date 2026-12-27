// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LaPingvino/quickshare"
)

// tuiWaitJobs runs the terminal's queued work (uiRun) until ok, as its
// loop would between keys; the test fails after a few seconds.
func tuiWaitJobs(t *testing.T, m *tuiTerm, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		m.t.runJobs()
		if ok() {
			m.draw()
			return
		}
	}
	t.Fatalf("waited for %s; status %q", what, m.t.status)
}

// phoneKiosk is kiosk mode, with the phone's documents folder in a test
// home, for one test.
func phoneKiosk(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	was := kioskMode
	kioskMode = true
	t.Cleanup(func() { kioskMode = was })
}

// Send to Phone in a terminal: in kiosk mode or not; the phones found are
// listed, Enter on one sends the script as it is on screen, the PIN and
// the end said.
func TestTUISendToPhone(t *testing.T) {
	m, s := newTestTUI(t, "INT. BARN - DAY\n\nRain.\n", "standard", 80, 24)
	if !cmd("file.sendPhone").applies(m.t.cmdEnv()) {
		t.Error("no Send to Phone outside kiosk mode")
	}
	phoneKiosk(t)
	if !cmd("file.sendPhone").applies(m.t.cmdEnv()) {
		t.Fatal("no Send to Phone in kiosk mode")
	}
	oldD, oldS := phoneDiscover, phoneSend
	t.Cleanup(func() { phoneDiscover, phoneSend = oldD, oldS })
	looked := 0
	phoneDiscover = func(ctx context.Context, _ time.Duration) ([]quickshare.Device, error) {
		if looked++; looked == 1 {
			return []quickshare.Device{{Name: "Pixel"}}, nil
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	sent := make(chan string, 1)
	phoneSend = func(_ context.Context, snd *quickshare.Sender, dev quickshare.Device, path string) error {
		b, _ := os.ReadFile(path)
		sent <- filepath.Base(path) + ":" + string(b)
		snd.PIN("4821")
		snd.Progress(5, 10)
		return nil
	}
	m.t.ed.SetText(m.t.ed.Text() + "Unsaved.\n")
	if err := m.t.runCommand(cmd("file.sendPhone"), ""); err != nil {
		t.Fatal(err)
	}
	m.draw()
	if !onScreen(s, "Send to Phone") || !onScreen(s, "Looking for phones") {
		t.Fatalf("no list looking:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiWaitJobs(t, m, "the phone found", func() bool { return onScreenRow(m, "Pixel") })
	tuiType(m, "<Enter>")
	tuiWaitJobs(t, m, "the sending's end", func() bool { return strings.Contains(m.t.status, "Sent") })
	if got := <-sent; got != "Script.fountain:INT. BARN - DAY\n\nRain.\nUnsaved.\n" {
		t.Errorf("sent %q", got)
	}
	if m.t.status != "Sent Script.fountain to Pixel" || m.t.list != nil {
		t.Errorf("status %q, list %v", m.t.status, m.t.list != nil)
	}
}

// Escape stops looking: the search's context ends.
func TestTUISendToPhoneEscape(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n", "standard", 80, 24)
	phoneKiosk(t)
	old := phoneDiscover
	t.Cleanup(func() { phoneDiscover = old })
	looking, stopped := make(chan struct{}), make(chan struct{})
	phoneDiscover = func(ctx context.Context, _ time.Duration) ([]quickshare.Device, error) {
		close(looking)
		<-ctx.Done()
		close(stopped)
		return nil, ctx.Err()
	}
	if err := m.t.runCommand(cmd("file.sendPhone"), ""); err != nil {
		t.Fatal(err)
	}
	<-looking // the search under way
	tuiType(m, "<Esc>")
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("still looking after Escape")
	}
	if m.t.list != nil {
		t.Error("the list stayed")
	}
}

// Receive from Phone in a terminal: an offer asks Accept or Decline with
// its PIN; accepted, the file is saved in the phone's folder and opened.
func TestTUIReceiveFromPhone(t *testing.T) {
	m, s := newTestTUI(t, "INT. BARN - DAY\n", "standard", 80, 24)
	phoneKiosk(t)
	old := phoneServe
	t.Cleanup(func() { phoneServe = old })
	accepted := make(chan bool, 1)
	phoneServe = func(ctx context.Context, r *quickshare.Receiver) error {
		ok := r.Accept(&quickshare.Offer{From: "Pixel", PIN: "4821", Files: []quickshare.File{{Name: "film.fountain", Size: 22}}})
		accepted <- ok
		if ok {
			p := filepath.Join(r.Dir, "film.fountain")
			if err := os.WriteFile(p, []byte("EXT. FIELD - NIGHT\n\nWind.\n"), 0o644); err != nil {
				return err
			}
			r.Done(&quickshare.Received{From: "Pixel", Files: []quickshare.File{{Name: "film.fountain", Path: p}}})
		}
		<-ctx.Done()
		return nil
	}
	if err := m.t.runCommand(cmd("file.receivePhone"), ""); err != nil {
		t.Fatal(err)
	}
	m.draw()
	if !onScreen(s, "Visible to phones as") || !onScreen(s, "Stop") {
		t.Fatalf("no list visible:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiWaitJobs(t, m, "the offer asked", func() bool { return onScreenRow(m, "Accept") })
	if !onScreen(s, "Accept from Pixel?") || !onScreen(s, "PIN 4821") {
		t.Fatalf("the offer not asked with its PIN:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "a")
	if !<-accepted {
		t.Fatal("Accept not taken")
	}
	tuiWaitJobs(t, m, "the script opened", func() bool { return strings.Contains(m.t.ed.Text(), "EXT. FIELD") })
	if !strings.Contains(m.t.status, "film.fountain") { // "Received from Pixel: film.fountain", or what opening it said after
		t.Errorf("status %q", m.t.status)
	}
	if m.t.list != nil {
		t.Error("the list stayed after the transfer")
	}
}

// onScreenRow: the list shown has a row with text.
func onScreenRow(m *tuiTerm, text string) bool {
	l := m.t.list
	if l == nil {
		return false
	}
	for _, r := range l.rows {
		if r.text == text {
			return true
		}
	}
	return false
}
