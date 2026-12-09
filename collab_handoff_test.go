// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LaPingvino/accolade/internal/collab"
	"github.com/LaPingvino/lexington/versions"
)

const handOffScript = "INT. CAFE - DAY\n\nAna opens her notebook.\n"

// When a peer explicitly saves a copy of the shared script, the sharer
// gets a quiet notice offering to record that exact version locally as
// sent out to them — even if the sharer types more before accepting.
// Saving again with identical text does not re-prompt.
func TestCollabHandOffWindowToWindow(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	_, app := newDialogTestWindow(t)
	holdUI(t)

	dir := t.TempDir()
	a := app.newWindow()
	a.settings.SetString("your-name", "Joop")
	a.currentFile = filepath.Join(dir, "joop.fountain")
	a.textEditor.SetText(handOffScript)
	key, _ := collab.NewKey()
	a.startSharing(key, false)
	t.Cleanup(a.stopSharing)

	b := app.newWindow()
	_ = os.Remove(ownMarkPath(key)) // separate computer joining
	b.startSharing(key, true)
	t.Cleanup(b.stopSharing)
	connect(t, a, b)

	waitFor(t, "Ana has the script", func() bool { return b.textEditor.Text() == handOffScript })

	// Ana explicitly saves her copy.
	b.settings.SetString("your-name", "Ana")
	b.currentFile = filepath.Join(dir, "ana.fountain")
	if err := b.SaveFile(); err != nil {
		t.Fatalf("Ana SaveFile: %v", err)
	}

	waitFor(t, "Joop gets hand-off notice for Ana", func() bool {
		return a.notice != nil && a.notice.box.Visible() && strings.Contains(a.notice.text.Text, "Ana")
	})
	if !strings.Contains(a.notice.primary.Text, "White") {
		t.Fatalf("primary button = %q, want White", a.notice.primary.Text)
	}

	// Joop keeps writing before accepting the hand-off notice.
	laterText := handOffScript + "\nJoop adds another beat.\n"
	a.textEditor.SetText(laterText)
	a.shareEdit(laterText)

	// Accepting records the exact snapshot Ana saved, not Joop's later edit.
	a.notice.primary.OnTapped()
	waitFor(t, "notice hidden and version recorded", func() bool {
		if a.notice.box.Visible() {
			return false
		}
		h, err := versions.Read(a.extrasHome())
		return err == nil && h != nil && len(h.Versions) == 1
	})

	h, err := versions.Read(a.extrasHome())
	if err != nil {
		t.Fatalf("versions.Read: %v", err)
	}
	v := h.Versions[0]
	if v.Kind != versions.KindIssue || v.To != "Ana" || v.Name != "White" {
		t.Fatalf("recorded version = %+v, want kind=issue To=Ana Name=White", v)
	}
	raw, err := a.extrasHome().ReadExtra(v.Text)
	if err != nil {
		t.Fatalf("ReadExtra: %v", err)
	}
	if string(raw) != handOffScript {
		t.Fatalf("recorded text = %q, want exact snapshot Ana saved %q", string(raw), handOffScript)
	}
	if a.textEditor.Text() != laterText {
		t.Fatalf("live editor text mutated: got %q, want %q", a.textEditor.Text(), laterText)
	}

	// Ana saving again with no text change must not re-show the notice.
	b.shared.lastSavedHash = "" // simulate another client trigger with same text
	saySaved(b)
	uiSleep(80 * time.Millisecond)
	if a.notice.box.Visible() {
		t.Fatal("duplicate save of identical text re-showed hand-off notice")
	}
}

// Auto-save never triggers a hand-off, and a fresh joiner without their
// own local file is not prompted when the host saves.
func TestCollabHandOffAutoSaveAndFreshJoiner(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	_, app := newDialogTestWindow(t)
	holdUI(t)

	dir := t.TempDir()
	a := app.newWindow()
	a.settings.SetString("your-name", "Joop")
	a.currentFile = filepath.Join(dir, "joop.fountain")
	a.textEditor.SetText(handOffScript)
	key, _ := collab.NewKey()
	a.startSharing(key, false)
	t.Cleanup(a.stopSharing)

	b := app.newWindow()
	_ = os.Remove(ownMarkPath(key)) // separate computer joining: b.shared.own == false
	b.startSharing(key, true)
	t.Cleanup(b.stopSharing)
	connect(t, a, b)

	waitFor(t, "Ana synced", func() bool { return b.textEditor.Text() == handOffScript })

	// Host saves: fresh joiner (no local file of her own) must not be prompted.
	a.settings.SetString("your-name", "Joop")
	if err := a.SaveFile(); err != nil {
		t.Fatalf("Joop SaveFile: %v", err)
	}
	uiSleep(80 * time.Millisecond)
	if b.notice != nil && b.notice.box.Visible() {
		t.Fatalf("fresh joiner got unexpected hand-off notice: %q", b.notice.text.Text)
	}

	// Ana gets a local file, enables auto-save, edits, and auto-save runs:
	// host must NOT get a hand-off notice from background auto-save.
	b.settings.SetString("your-name", "Ana")
	b.currentFile = filepath.Join(dir, "ana.fountain")
	b.settings.SetBoolean("auto-save", true)
	edited := handOffScript + "\nAna types a draft line.\n"
	b.textEditor.SetText(edited)
	b.shareEdit(edited)
	b.hasChanges = true
	b.autoSaveNow()
	if _, err := os.Stat(b.currentFile); err != nil {
		t.Fatalf("auto-save did not write file: %v", err)
	}
	uiSleep(80 * time.Millisecond)
	if a.notice != nil && a.notice.box.Visible() {
		t.Fatalf("auto-save unexpectedly triggered hand-off notice: %q", a.notice.text.Text)
	}
}

// Markdown documents use "document" wording and "Version 1", and record
// cleanly without scene-number locking.
func TestCollabHandOffMarkdown(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	_, app := newDialogTestWindow(t)
	holdUI(t)

	dir := t.TempDir()
	a := app.newWindow()
	a.settings.SetString("your-name", "Joop")
	a.setMarkdown(true)
	mdText := "# Chapter One\n\nIt was a quiet morning.\n"
	a.currentFile = filepath.Join(dir, "book.md")
	a.textEditor.SetText(mdText)
	key, _ := collab.NewKey()
	a.startSharing(key, false)
	t.Cleanup(a.stopSharing)

	b := app.newWindow()
	_ = os.Remove(ownMarkPath(key))
	b.startSharing(key, true)
	t.Cleanup(b.stopSharing)
	connect(t, a, b)

	waitFor(t, "Ana has markdown", func() bool { return b.textEditor.Text() == mdText })

	b.settings.SetString("your-name", "Ana")
	b.currentFile = filepath.Join(dir, "ana.md")
	if err := b.SaveFile(); err != nil {
		t.Fatalf("Ana SaveFile: %v", err)
	}
	waitFor(t, "Joop gets markdown notice", func() bool {
		return a.notice != nil && a.notice.box.Visible() && strings.Contains(a.notice.text.Text, "document")
	})
	if !strings.Contains(a.notice.primary.Text, "Version 1") {
		t.Fatalf("primary button = %q, want Version 1", a.notice.primary.Text)
	}
	a.notice.primary.OnTapped()
	waitFor(t, "markdown sent-out version stored", func() bool {
		h, err := versions.Read(a.extrasHome())
		return err == nil && h != nil && len(h.Versions) == 1 && h.Versions[0].To == "Ana" && h.Versions[0].Kind == versions.KindIssue
	})
}

// Terminal and window hand-off both ways: TUI :w notifies the window;
// window Save notifies the TUI (once the TUI has a local file), and
// :record-as-sent-out pre-fills To and records the exact snapshot.
func TestCollabHandOffWithTUI(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	_, app := newDialogTestWindow(t)
	holdUI(t)

	dir := t.TempDir()
	a := app.newWindow()
	a.settings.SetString("your-name", "Joop")
	a.currentFile = filepath.Join(dir, "joop.fountain")
	a.textEditor.SetText(handOffScript)
	key, _ := collab.NewKey()
	a.startSharing(key, false)

	m, _ := newTestTUI(t, "", "standard", 100, 30)
	tuiPump(t, m)
	_ = os.Remove(ownMarkPath(key))
	tuiJoin(t, m, key, "Ana")
	connectSessions(t, a.shared.session, m.t.shared.session)
	t.Cleanup(a.stopSharing)

	waitFor(t, "TUI has script", func() bool { return m.t.ed.Text() == handOffScript })

	// TUI peer saves with :w -> Window gets hand-off notice for Ana.
	anaPath := filepath.Join(dir, "ana.fountain")
	m.t.settings.SetString("your-name", "Ana")
	tuiType(m, "<Esc>w "+anaPath+"<Enter>")
	waitFor(t, "Window gets notice from TUI :w", func() bool {
		return a.notice != nil && a.notice.box.Visible() && strings.Contains(a.notice.text.Text, "Ana")
	})
	// Dismiss notice on window.
	a.notice.secondary.OnTapped()

	// Now Ana has her own local file; Joop edits and saves -> TUI gets
	// status hint and pending hand-off for Joop.
	updated := handOffScript + "\nJoop revised a line.\n"
	a.textEditor.SetText(updated)
	a.shareEdit(updated)
	waitFor(t, "TUI has updated text", func() bool { return m.t.ed.Text() == updated })

	a.settings.SetString("your-name", "Joop")
	if err := a.SaveFile(); err != nil {
		t.Fatalf("Joop SaveFile: %v", err)
	}
	waitFor(t, "TUI gets hand-off status hint for Joop", func() bool {
		return m.t.pendingHandOff != nil && m.t.pendingHandOff.who == "Joop" &&
			strings.Contains(m.t.status, ":record-as-sent-out")
	})

	// Running :record-as-sent-out in TUI opens the form pre-filled with To=Joop.
	tuiType(m, "<Esc>record-as-sent-out<Enter>")
	waitFor(t, "TUI shows Record as Sent Out form pre-filled with Joop", func() bool {
		if m.t.list == nil || !strings.Contains(m.t.list.title, "Record as Sent Out") {
			return false
		}
		for _, r := range m.t.list.rows {
			if strings.Contains(r.text, "To: Joop") {
				return true
			}
		}
		return false
	})
	// Submit the form with Ctrl+S.
	tuiType(m, "<C-s>")
	waitFor(t, "TUI recorded version", func() bool {
		h, err := versions.Read(m.t.extrasHome())
		return err == nil && h != nil && len(h.Versions) == 1 && h.Versions[0].Kind == versions.KindIssue && h.Versions[0].To == "Joop"
	})

	// Manual peersHereNames returns connected peer's name.
	waitFor(t, "peersHereNames sees Ana", func() bool { return peersHereNames(&a.docFile) == "Ana" })
}

// Start-of-session checkpoint ("shared session (start)") and end-of-session
// fallback offers (on Leave and when the last peer leaves), skipped if the
// final text was already recorded via a peer save or start checkpoint.
func TestCollabHandOffStartAndEndFallbacks(t *testing.T) {
	noTrackers(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	_, app := newDialogTestWindow(t)
	holdUI(t)

	dir := t.TempDir()
	a := app.newWindow()
	a.settings.SetString("your-name", "Joop")
	a.currentFile = filepath.Join(dir, "joop.fountain")
	a.textEditor.SetText(handOffScript)

	// 1. Start-of-session checkpoint records "shared session (start)".
	var startHash string
	done := make(chan error, 1)
	recordShareStartIn(a, func(hash string, err error) {
		startHash = hash
		done <- err
	})
	if err := <-done; err != nil {
		t.Fatalf("recordShareStartIn: %v", err)
	}
	h, err := versions.Read(a.extrasHome())
	if err != nil || len(h.Versions) != 1 || h.Versions[0].Kind != versions.KindIssue || !strings.Contains(h.Versions[0].To, "start") {
		t.Fatalf("start checkpoint = %+v, err=%v", h, err)
	}

	key, _ := collab.NewKey()
	a.startSharing(key, false)
	t.Cleanup(a.stopSharing)
	a.shared.recordedHash = startHash

	b := app.newWindow()
	_ = os.Remove(ownMarkPath(key))
	b.settings.SetString("your-name", "Ana")
	b.startSharing(key, true)
	t.Cleanup(b.stopSharing)
	connect(t, a, b)
	waitFor(t, "Ana synced and seen", func() bool {
		return b.textEditor.Text() == handOffScript && everSeenNames(a.shared) == "Ana"
	})

	// Leaving without any edits since the start checkpoint must NOT double-prompt.
	if ho := prepareSessionEndHandOff(a, handOffSessionEnd); ho != nil {
		t.Fatalf("unexpected end hand-off when text unchanged since start checkpoint: %+v", ho)
	}

	// Now edits happen during the session and Ana never explicitly saves.
	// When Joop clicks Leave, the fallback end-of-session notice appears
	// (surviving w.shared = nil) and records the final version sent out to Ana.
	edited := handOffScript + "\nAna and Joop rewrote the ending.\n"
	a.textEditor.SetText(edited)
	a.shareEdit(edited)
	a.leaveSession()

	if a.shared != nil {
		t.Fatal("leaveSession did not clear w.shared")
	}
	if a.notice == nil || !a.notice.box.Visible() || !strings.Contains(a.notice.text.Text, "Ana") {
		t.Fatalf("expected end-of-session notice for Ana, got visible=%v text=%q", a.notice != nil && a.notice.box.Visible(), a.notice.text.Text)
	}
	a.notice.primary.OnTapped()
	waitFor(t, "end-of-session version recorded", func() bool {
		h, err := versions.Read(a.extrasHome())
		return err == nil && h != nil && len(h.Versions) == 2 && h.Versions[1].To == "Ana" && h.Versions[1].Kind == versions.KindIssue
	})
}
