// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Agy's re-review of 9f435e8: the five corners, pinned.

// A terminal session whose timers have no run yet (headless, tests)
// must not panic handing a ghost answer back: uiDo is the fallback,
// as uiTimers.after already had it.
func TestTimersRunInTurnNilRun(t *testing.T) {
	holdUI(t)
	var ts uiTimers // run nil
	ran := false
	go ts.runInTurn(func() { ran = true }) // as a request's goroutine hands back
	waitFor(t, "the function to run", func() bool { return ran })
	// and with a run set, that run is used
	used := false
	ts.run = func(f func()) { used = true; f() }
	ts.runInTurn(func() {})
	if !used {
		t.Error("runInTurn ignored the timers' run")
	}
}

// The spell dictionary is cached (not re-parsed on every ghost
// pause), picked by script/interface language rather than
// alphabetically, and a half-written word is completed by runes.
func TestSpellCacheAndLanguagePick(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("af_ZA.dic", "2\nhallo\nwêreld\n")
	write("en_US.dic", "2\nhello\nlighthouse\n")
	write("pt_PT.dic", "2\nolá\nfarol\n")
	old := spellDictDirs
	spellDictDirs = func() []string { return []string{dir} }
	t.Cleanup(func() { spellDictDirs = old })

	langs := spellLanguages()
	for _, c := range []struct {
		preferred []string
		want      string
	}{
		{[]string{"pt", "en"}, "pt_PT"},
		{[]string{"pt-PT"}, "pt_PT"},
		{[]string{"en", "pt"}, "en_US"},
		{[]string{"de"}, "en_US"}, // no German: English, not af_ZA
		{nil, "en_US"},
	} {
		if got := pickSpellLanguage(langs, c.preferred); got != c.want {
			t.Errorf("pickSpellLanguage(%v, %v) = %q, want %q", langs, c.preferred, got, c.want)
		}
	}

	// cached: same size and mtime, changed content — the cached
	// parse stands; a touched mtime re-reads
	d1, err := cachedSpellDict("en_US")
	if err != nil || !d1.check("lighthouse", nil, nil) {
		t.Fatalf("cachedSpellDict: %v %v", d1, err)
	}
	path := filepath.Join(dir, "en_US.dic")
	info, _ := os.Stat(path)
	write("en_US.dic", "2\nhello\nlightxouse\n") // same size
	os.Chtimes(path, info.ModTime(), info.ModTime())
	d2, _ := cachedSpellDict("en_US")
	if d2 != d1 {
		t.Error("dictionary re-parsed despite unchanged size and mtime")
	}
	later := info.ModTime().Add(time.Second)
	os.Chtimes(path, later, later)
	d3, _ := cachedSpellDict("en_US")
	if d3 == d1 || !d3.check("lightxouse", nil, nil) {
		t.Error("touched dictionary not re-read")
	}
}

// A half-written word whose completion differs in byte length
// after lowercasing completes by runes, not bytes.
func TestMarkovWordCompletionRunes(t *testing.T) {
	// document vocabulary alone, no dictionary needed: "İstanbul"
	// lowercases to a longer byte string than the typed prefix
	got := markovWordCompletion("We sail to İstanbul tomorrow. İstanbul waits.", "We sail to İs")
	if got != "tanbul" {
		t.Errorf("markovWordCompletion = %q, want %q", got, "tanbul")
	}
}

// With adaptation on, a base model's raw prompt ends at the
// unfinished line: the prep comes before the screenplay, so the
// model continues the writing, not the notes.
func TestLLMGhostBaseAdaptationOrder(t *testing.T) {
	holdUI(t)
	g, _, fake := newGhost(t, ghostScript,
		llmConfig{Enabled: true, Ghost: "eager", Model: "m", Capability: "base", Adaptation: true})
	g.adaptFn = func(text string, cursor int) string {
		return llmAdaptationPrep([]passage{{Plain: "Mara never said that, and Jon knew it."}},
			[]srcSpan{{First: 0, Last: 0}}, "MARA: dry, short sentences.")
	}
	var prompt string
	done := make(chan struct{})
	g.complete = func(ctx context.Context, cfg llmConfig, p string, maxTokens int) (string, error) {
		prompt = p
		close(done)
		return " that.", nil
	}
	g.changed()
	fake.fire(0)
	<-done
	if !strings.HasSuffix(prompt, "I never said") {
		t.Errorf("raw prompt does not end at the unfinished line:\n%s", prompt)
	}
	if strings.Index(prompt, "Adaptation context") > strings.Index(prompt, "Screenplay so far") {
		t.Errorf("adaptation prep not before the screenplay:\n%s", prompt)
	}
	waitFor(t, "the suggestion", g.visible)
}

// The Markov fallback trains on the raw document, all of it — a
// phrase from far above the forty-line context window still
// completes, and the meta-prompt's labels do not.
func TestLLMGhostMarkovTrainsOnRawDocument(t *testing.T) {
	holdUI(t)
	var b strings.Builder
	b.WriteString("INT. HARBOUR - DAWN\n\n")
	b.WriteString(strings.Repeat("The keeper waits and watches the sea. ", 3) + "\n\n")
	for i := 0; i < 60; i++ {
		b.WriteString("Action fills the page with ordinary harbour business.\n\n")
	}
	b.WriteString("MARA\nThe keeper waits and")
	text := b.String()
	g, e, fake := newGhost(t, text,
		llmConfig{Enabled: true, Ghost: "eager", Markov: true, Provider: llmNoProvider})
	g.changed()
	fake.fire(0)
	waitFor(t, "the suggestion", g.visible)
	if !strings.Contains(e.Ghost, "watches") {
		t.Errorf("ghost %q, want the document's own phrase from its start", e.Ghost)
	}
}

// The seed file is cached by mtime; editing it is picked up.
func TestLLMSeedTextCache(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	path := filepath.Join(dir, "seed.txt")
	if err := os.WriteFile(path, []byte("first seed text"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := GetSettings()
	old := s.GetString(llmSeedPref)
	s.SetString(llmSeedPref, path)
	t.Cleanup(func() { s.SetString(llmSeedPref, old) })
	if got := llmSeedText(); got != "first seed text" {
		t.Fatalf("seed = %q", got)
	}
	info, _ := os.Stat(path)
	// same size, same mtime: cached
	os.WriteFile(path, []byte("other seed text"), 0o644)
	os.Chtimes(path, info.ModTime(), info.ModTime())
	if got := llmSeedText(); got != "first seed text" {
		t.Errorf("seed re-read despite unchanged mtime: %q", got)
	}
	later := info.ModTime().Add(time.Second)
	os.Chtimes(path, later, later)
	if got := llmSeedText(); got != "other seed text" {
		t.Errorf("edited seed not picked up: %q", got)
	}
}

// addPersonalWord makes the config directory it writes into.
func TestAddPersonalWordMakesConfigDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "not", "there", "yet")
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := addPersonalWord("lighthouse"); err != nil {
		t.Fatalf("addPersonalWord: %v", err)
	}
	if !loadPersonalDict()["lighthouse"] {
		t.Error("personal word not stored")
	}
}

// The catalogue's download sizes are the files' real sizes.
func TestLLMLocalModelSizes(t *testing.T) {
	for id, want := range map[string]int64{
		"qwen2.5-0.5b-instruct": 491_000_000,
		"qwen2.5-1.5b-instruct": 1_120_000_000,
	} {
		m, ok := llmLocalModelByID(id)
		if !ok || m.DownloadBytes != want {
			t.Errorf("%s download %d, want %d", id, m.DownloadBytes, want)
		}
	}
}
