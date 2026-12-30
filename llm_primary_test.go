// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// The primary flow's one button, from the facts.
func TestLLMPrimaryState(t *testing.T) {
	for _, c := range []struct {
		supported, installed, running bool
		want                          llmPrimaryAction
	}{
		{false, false, false, llmPrimaryUnavailable},
		{false, true, true, llmPrimaryUnavailable},
		{true, false, false, llmPrimaryDownloadUse},
		{true, true, false, llmPrimaryUse},
		{true, true, true, llmPrimaryStop},
	} {
		if got := llmPrimaryStateOf(c.supported, c.installed, c.running); got != c.want {
			t.Errorf("state(%v,%v,%v) = %v, want %v", c.supported, c.installed, c.running, got, c.want)
		}
	}
	if m, _ := llmRecommendedModel(); m.ID == "" || m.Licence == "" {
		t.Errorf("recommended model incomplete: %+v", m)
	}
}

// A download that stalls gives up plainly instead of locking up.
func TestLLMDownloadStall(t *testing.T) {
	old := llmDownloadStall
	llmDownloadStall = 200 * time.Millisecond
	defer func() { llmDownloadStall = old }()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		<-r.Context().Done() // sends nothing more, ever
	}))
	defer srv.Close()
	start := time.Now()
	_, err := llmDownloadFile(context.Background(), srv.URL, filepath.Join(t.TempDir(), "m.gguf"), "", nil)
	if err == nil || !strings.Contains(err.Error(), "stalled") {
		t.Fatalf("stalled download error = %v", err)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("stall took %v to give up", took)
	}
}

// fitDialog never underfits when the window has room, and never
// overflows a phone.
func TestFitDialogSizes(t *testing.T) {
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(1280, 900))
	if got := fitDialog(win, 620, 780); got.Width != 620 || got.Height != 780 {
		t.Errorf("desktop fit = %v, want 620x780", got)
	}
	if got := fitDialog(win, 200, 200); got.Width < 360 || got.Height < 480 {
		t.Errorf("small ask underfits: %v", got)
	}
	win.Resize(fyne.NewSize(390, 760)) // a phone
	got := fitDialog(win, 620, 780)
	if got.Width > 390-dialogMargin || got.Height > 760-dialogMargin {
		t.Errorf("phone fit overflows: %v", got)
	}
	if got.Width < 300 {
		t.Errorf("phone fit too narrow: %v", got)
	}
}

// The AI settings dialog at desktop and phone widths: shown at
// the size asked, primary card present, advanced collapsed.
func TestLLMSettingsDialogLayout(t *testing.T) {
	w := newTestWindow(t, "INT. HARBOUR - DAWN\n")
	for _, size := range []fyne.Size{fyne.NewSize(1280, 900), fyne.NewSize(390, 760)} {
		w.fyneWindow.Resize(size)
		s := w.newLLMSettingsDialog()
		showDialogSized(w.fyneWindow, s.d, 620, 780)
		want := fitDialog(w.fyneWindow, 620, 780)
		if got := w.fyneWindow.Canvas().Overlays().Top().Size(); got.Width < want.Width-1 || got.Height < want.Height-1 {
			t.Errorf("window %v: dialog %v underfits %v", size, got, want)
		}
		if s.localButton == nil || s.localStatus == nil {
			t.Fatal("primary card missing")
		}
		if !inBrowser && llmLocalSupported && s.localButton.Text == "" {
			t.Error("primary button unlabelled")
		}
		s.close(false)
	}
}

// Suggestions from a big dictionary are fast: the length buckets
// keep a 140,000-word list from locking the window up.
func TestSpellSuggestBigDictionary(t *testing.T) {
	var b strings.Builder
	b.WriteString("140000\n")
	for i := 0; i < 140000; i++ {
		fmt.Fprintf(&b, "word%d\n", i)
	}
	b.WriteString("watches\nkeeper\n")
	d := parseSpellDict("en", b.String())
	start := time.Now()
	for i := 0; i < 20; i++ {
		if got := d.suggest("wathces", 5); len(got) == 0 || got[0] != "watches" {
			t.Fatalf("suggest = %v", got)
		}
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("20 suggestions from 140k words took %v", took)
	}
}

// Writing prompts: reroll never repeats, seed sections join in,
// and Start writing's text keeps the prompt as a note.
func TestWritingPrompt(t *testing.T) {
	last := ""
	for i := 0; i < 50; i++ {
		got := randomWritingPrompt(nil, last)
		if got == "" || got == last {
			t.Fatalf("reroll %d = %q after %q", i, got, last)
		}
		last = got
	}
	seed := []llmSeedPrompt{{Title: "Mine", Text: "My own seed line.\nMore."}}
	seenSeed := false
	for i := 0; i < 50 && !seenSeed; i++ {
		seenSeed = randomWritingPrompt(seed, "") == "My own seed line."
	}
	if !seenSeed {
		t.Error("seed sections never offered")
	}
	if got := writingPromptStartText("A keeper.", false); !strings.Contains(got, "= A keeper.") {
		t.Errorf("screenplay start = %q", got)
	}
	if got := writingPromptStartText("A keeper.", true); !strings.Contains(got, "<!-- Writing prompt: A keeper. -->") {
		t.Errorf("markdown start = %q", got)
	}
}

// The empty document's writing prompt ghost: shown with AI off,
// Escape rerolls, typing replaces it, clearing regenerates, and
// Tab starts the document with it.
func TestWritingPromptGhost(t *testing.T) {
	g, e, _ := newGhost(t, "", llmConfig{Enabled: false, Ghost: "eager"})
	g.changed()
	if e.Ghost == "" || !g.promptShown {
		t.Fatalf("empty document ghost = %q promptShown=%v", e.Ghost, g.promptShown)
	}
	first := e.Ghost
	if !g.dismiss() || e.Ghost == "" || e.Ghost == first {
		t.Errorf("Escape reroll: %q -> %q", first, e.Ghost)
	}
	// typing replaces it (the ghost is not text)
	e.SetText("INT. ")
	e.SetCursorOffset(5)
	g.changed()
	if g.promptShown {
		t.Error("prompt ghost still shown over typed text")
	}
	// clearing regenerates a new line
	e.SetText("")
	e.SetCursorOffset(0)
	g.changed()
	if e.Ghost == "" || !g.promptShown {
		t.Fatalf("cleared document ghost = %q", e.Ghost)
	}
	line := e.Ghost
	if !g.accept() {
		t.Fatal("Tab did not accept the writing prompt")
	}
	if !strings.Contains(e.Text(), "= "+line) {
		t.Errorf("accepted document = %q, want the prompt as a synopsis note", e.Text())
	}
	// ghost off means no prompt either
	g2, e2, _ := newGhost(t, "", llmConfig{Enabled: false, Ghost: "off"})
	g2.changed()
	if e2.Ghost != "" {
		t.Errorf("ghost off still shows %q", e2.Ghost)
	}
}

// A download's progress as read: percent and bytes, in a plain
// unit, and the bar and its Cancel actually shown when a setup
// starts (on device they were nowhere to be seen).
func TestLLMProgressTextAndVisibility(t *testing.T) {
	for _, c := range []struct {
		done, total int64
		want        string
	}{
		{0, 491_400_032, "Downloading Qwen: 0% (0 bytes of 491 MB)…"},
		{210_000_000, 491_400_032, "Downloading Qwen: 42% (210 MB of 491 MB)…"},
		{491_400_032, 491_400_032, "Downloading Qwen: 100% (491 MB of 491 MB)…"},
		{1_500_000_000, 4_700_000_000, "Downloading Qwen: 31% (1.50 GB of 4.70 GB)…"},
		{12_000_000, 0, "Downloading Qwen: 12 MB so far…"},
	} {
		if got := llmProgressText("Downloading Qwen", c.done, c.total); got != c.want {
			t.Errorf("progress %d/%d = %q, want %q", c.done, c.total, got, c.want)
		}
	}
	if inBrowser || !llmLocalSupported {
		return
	}
	w := newTestWindow(t, "INT. HARBOUR - DAWN\n")
	s := w.newLLMSettingsDialog()
	showDialogSized(w.fyneWindow, s.d, 620, 780)
	if s.localProgress.Visible() || s.localCancel.Visible() {
		t.Error("progress or cancel shown before a download starts")
	}
	// the other catalogue models are in this same card, one
	// entry point: pick, Download, Use, Delete
	if s.localSelect == nil || len(s.localSelect.Options) != len(llmAllLocalModels()) ||
		s.localDownload == nil || s.localUse == nil || s.localDelete == nil {
		t.Error("other local models not in the settings card")
	}
	s.showLocalProgress(true)
	s.localProgress.SetValue(0.42)
	if !s.localProgress.Visible() || !s.localCancel.Visible() {
		t.Error("progress bar or cancel not visible during a download")
	}
	if s.localCancel.Text != "Cancel download" {
		t.Errorf("cancel button %q", s.localCancel.Text)
	}
	if got := s.localProgress.TextFormatter(); got != "42%" {
		t.Errorf("progress bar text %q, want 42%%", got)
	}
	if s.localProgress.MinSize().Height <= 0 || s.localCancel.MinSize().Height <= 0 {
		t.Error("progress or cancel laid out at no height")
	}
	s.showLocalProgress(false)
	if s.localProgress.Visible() || s.localCancel.Visible() {
		t.Error("progress or cancel still shown after the download")
	}
	s.close(false)
}

// Closing the settings dialog after Use — while a setup is in
// flight, after it finished, twice, by Hide as the window's
// close does — must not crash, must cancel the setup once, and
// must tell onDone once. The old Local Models dialog closed
// unguarded from its own OnClosed and crashed here (Joop,
// 2026-12-30).
func TestLLMSettingsCloseAfterUse(t *testing.T) {
	if inBrowser || !llmLocalSupported {
		return
	}
	w := newTestWindow(t, "INT. HARBOUR - DAWN\n")
	for _, how := range []string{"cancel", "hide", "twice"} {
		s := w.newLLMSettingsDialog()
		done := 0
		s.onDone = func(bool) { done++ }
		showDialogSized(w.fyneWindow, s.d, 620, 780)
		// Use pressed: a setup in flight, cancellable
		cancels := 0
		s.localBusy = true
		s.localStop = func() { cancels++ }
		s.showLocalProgress(true)
		switch how {
		case "cancel":
			s.close(false)
		case "hide":
			s.d.Hide() // Escape / the window's close
		case "twice":
			s.close(false)
			s.d.Hide()
			s.close(false)
		}
		if !s.closed {
			t.Errorf("%s: dialog not closed", how)
		}
		if cancels != 1 {
			t.Errorf("%s: setup cancelled %d times, want once", how, cancels)
		}
		if done != 1 {
			t.Errorf("%s: onDone told %d times, want once", how, done)
		}
		// the setup finishing after the close touches nothing
		s.localBusy = false
		s.showLocalProgress(false)
		s.refreshPrimary()
	}
}
