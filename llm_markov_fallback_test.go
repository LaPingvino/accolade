// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// Markov is a fallback layer, not a provider: picking it on the web
// used to save-error with "choose a provider first" because the
// settings dialog demanded an address Markov does not have.

func TestMarkovNotAProvider(t *testing.T) {
	for _, p := range llmPresets {
		if strings.EqualFold(p.Name, llmMarkovProvider) {
			t.Errorf("Markov is still a provider preset: %+v", p)
		}
	}
	if len(llmPresets) == 0 || llmPresets[0].Name != llmNoProvider {
		t.Errorf("first preset = %+v, want the explicit no-provider choice", llmPresets)
	}
}

func TestMarkovMigrationFromProviderSetting(t *testing.T) {
	s := &Settings{data: map[string]interface{}{}}
	s.SetBoolean(llmEnabledPref, true)
	s.SetString(llmProviderPref, "Built-in Markov")
	s.SetString(llmModelPref, "markov")
	cfg := llmConfigFrom(s)
	if !cfg.Markov || cfg.Provider != llmNoProvider || cfg.BaseURL != "" || cfg.Model != "" {
		t.Errorf("migrated config = %+v, want Markov fallback on, no provider", cfg)
	}
	if !cfg.ready() || cfg.llmReady() {
		t.Errorf("migrated ready=%v llmReady=%v, want fallback ready, no LLM", cfg.ready(), cfg.llmReady())
	}
	// and it can be turned off again, explicitly
	s.SetBoolean(llmMarkovPref, false)
	if cfg = llmConfigFrom(s); cfg.Markov || cfg.ready() {
		t.Errorf("fallback off config = %+v, want not ready", cfg)
	}
}

func TestMarkovFallbackDefaultsOn(t *testing.T) {
	cfg := llmConfigFrom(nil)
	if !cfg.Markov || cfg.Provider != llmNoProvider || cfg.Ghost != "eager" {
		t.Errorf("default config = %+v, want Markov fallback, no provider, eager", cfg)
	}
	if cfg.ready() {
		t.Error("default config ready while AI writing help is off")
	}
	cfg.Enabled = true
	if !cfg.ready() {
		t.Error("enabled fallback-only config is not ready: the web save error is back")
	}
	if line := llmPrivacyLine(cfg); !strings.Contains(line, "stays on this machine") {
		t.Errorf("fallback privacy line = %q", line)
	}
}

func TestNewFromPromptNeedsProviderPlainly(t *testing.T) {
	ok, why := llmUIConfigured(llmConfig{Enabled: true, Markov: true, Provider: llmNoProvider})
	if ok {
		t.Fatal("New from Prompt ready with only the Markov fallback")
	}
	if !strings.Contains(why, "needs a model provider") || !strings.Contains(why, "Markov") {
		t.Errorf("why = %q, want plain needs-provider wording naming the fallback", why)
	}
	if strings.Contains(why, "Choose a provider first") {
		t.Errorf("why = %q, the old dead-end wording", why)
	}
}

const markovDoc = "INT. HARBOUR - DAWN\n\nThe keeper waits and watches the sea. The keeper waits and watches the sea.\n\nMARA\nThe keeper waits and"

func TestGhostMarkovFallbackNoProvider(t *testing.T) {
	holdUI(t)
	g, e, fake := newGhost(t, markovDoc,
		llmConfig{Enabled: true, Ghost: "eager", Markov: true, Provider: llmNoProvider})
	g.changed()
	fake.fire(0)
	waitFor(t, "the Markov suggestion", g.visible)
	if !strings.Contains(e.Ghost, "watches") {
		t.Errorf("ghost %q, want the document's own phrase", e.Ghost)
	}
	if calls, _ := fake.count(); calls != 0 {
		t.Errorf("a provider was asked %d times with none chosen", calls)
	}
}

func TestGhostMarkovThenLLMReplaces(t *testing.T) {
	holdUI(t)
	g, e, fake := newGhost(t, markovDoc,
		llmConfig{Enabled: true, Ghost: "eager", Markov: true, Provider: "Ollama",
			BaseURL: "http://localhost:11434/v1", Model: "m"})
	fake.reply = " watches the harbour lights."
	g.changed()
	fake.fire(0)
	waitFor(t, "the LLM suggestion", func() bool {
		return strings.Contains(e.Ghost, "harbour lights")
	})
}

func TestGhostLLMFailureKeepsMarkov(t *testing.T) {
	holdUI(t)
	g, e, fake := newGhost(t, markovDoc,
		llmConfig{Enabled: true, Ghost: "eager", Markov: true, Provider: "Ollama",
			BaseURL: "http://localhost:11434/v1", Model: "m"})
	g.chat = func(ctx context.Context, cfg llmConfig, msgs []llmMessage, maxTokens int) (string, error) {
		return "", errors.New("server down")
	}
	g.changed()
	fake.fire(0)
	waitFor(t, "the Markov suggestion", g.visible)
	// give the failed LLM answer its turn to (not) clear the ghost
	waitFor(t, "the failure to land", func() bool {
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.cancel == nil
	})
	if !strings.Contains(e.Ghost, "watches") {
		t.Errorf("ghost %q after LLM failure, want the Markov suggestion kept", e.Ghost)
	}
}

func TestGhostMarkovOffNoProviderAsksNothing(t *testing.T) {
	holdUI(t)
	g, _, fake := newGhost(t, markovDoc,
		llmConfig{Enabled: true, Ghost: "eager", Markov: false, Provider: llmNoProvider})
	g.changed()
	if _, n := fake.count(); n != 0 {
		t.Errorf("%d askings scheduled with fallback off and no provider, want 0", n)
	}
}
