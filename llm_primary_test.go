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
