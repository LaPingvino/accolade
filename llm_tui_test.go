// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Local models in the terminal (llm_tui.go): the list with the
// recommended model marked, the argument forms, download
// progress and cancel on the status line, and the AI writing
// help basics — headless, no window.
func TestLocalModelsTUI(t *testing.T) {
	llmLocalTestDir(t)
	s := GetSettings()
	ts, err := newTUISession(s, "")
	if err != nil {
		t.Fatal(err)
	}
	if !cmd("app.llmSettings").inTUI() {
		t.Fatal("AI settings do not run in the terminal")
	}
	// one entry point: no separate Local Models command
	for _, c := range commands().commands {
		if c.id == "app.localModels" {
			t.Fatal("separate Local Models command still registered")
		}
	}
	// recommended: named, sized, licensed, state said
	if err := ts.aiSettingsArg("local recommended"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ts.status, "Recommended for this machine:") ||
		!strings.Contains(ts.status, "licence: Apache-2.0") {
		t.Errorf("recommended status %q", ts.status)
	}
	// the list: every model, one recommended, Enter's step said
	if err := ts.aiSettingsArg("local"); err != nil {
		t.Fatal(err)
	}
	if ts.list == nil || len(ts.list.rows) != len(llmAllLocalModels()) {
		t.Fatalf("local models list = %+v", ts.list)
	}
	recommended := 0
	for _, row := range ts.list.rows {
		if strings.Contains(row.text, "recommended for this machine") {
			recommended++
		}
		if !strings.Contains(row.text, "Enter:") {
			t.Errorf("row does not say Enter's step: %q", row.text)
		}
	}
	if recommended != 1 {
		t.Errorf("%d recommended rows, want 1", recommended)
	}
	ts.list = nil
	// cancel and stop with nothing under way say so plainly
	if err := ts.aiSettingsArg("local cancel"); err != nil || !strings.Contains(ts.status, "No download") {
		t.Errorf("cancel idle: err %v status %q", err, ts.status)
	}
	if err := ts.aiSettingsArg("local stop"); err != nil || !strings.Contains(ts.status, "No local model is running") {
		t.Errorf("stop idle: err %v status %q", err, ts.status)
	}
	if err := ts.aiSettingsArg("local download no-such-model"); err == nil {
		t.Error("unknown model accepted")
	}
	if err := ts.aiSettingsArg("local bogus"); err == nil {
		t.Error("bogus argument accepted")
	}
	// completion choices cover the verbs and the models
	choices := aiSettingsChoices(nil)
	var values []string
	for _, c := range choices {
		values = append(values, c.value)
	}
	for _, want := range []string{"local list", "local recommended", "local cancel", "local stop",
		"local use qwen2.5-0.5b-instruct", "local download qwen2.5-7b-instruct", "markov on"} {
		found := false
		for _, v := range values {
			if v == want {
				found = true
			}
		}
		if !found {
			t.Errorf("completion choices %v lack %q", values, want)
		}
	}
}

// A download in the terminal reports progress and
// :ai-writing-help local cancel stops it, keeping nothing.
func TestLocalModelsTUIDownloadCancel(t *testing.T) {
	llmLocalTestDir(t)
	started := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", "491000000")
		w.Write([]byte("weights"))
		w.(http.Flusher).Flush()
		started <- struct{}{}
		<-r.Context().Done()
	}))
	defer srv.Close()
	oldHF, oldURL := llmLocalHFAPIBase, llmLocalModelURL
	llmLocalHFAPIBase = srv.URL
	llmLocalModelURL = func(llmLocalModel) string { return srv.URL + "/m.gguf" }
	t.Cleanup(func() { llmLocalHFAPIBase, llmLocalModelURL = oldHF, oldURL })

	ts, err := newTUISession(GetSettings(), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := ts.aiSettingsArg("local download qwen2.5-0.5b-instruct"); err != nil {
		t.Fatal(err)
	}
	if !ts.localBusy || ts.localStop == nil {
		t.Fatal("download not marked under way")
	}
	<-started
	// a second download while one is under way is refused
	if err := ts.aiSettingsArg("local download qwen2.5-1.5b-instruct"); err == nil {
		t.Error("second download accepted while busy")
	}
	if err := ts.aiSettingsArg("local cancel"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for ts.localBusy && time.Now().Before(deadline) {
		ts.runJobs()
		time.Sleep(10 * time.Millisecond)
	}
	ts.runJobs()
	if ts.localBusy {
		t.Fatal("download still busy after cancel")
	}
	if !strings.Contains(ts.status, "cancelled") {
		t.Errorf("status after cancel %q", ts.status)
	}
	m, _ := llmLocalModelByID("qwen2.5-0.5b-instruct")
	if llmLocalInstalled(m) {
		t.Error("cancelled download left a model installed")
	}
}

// :ai-writing-help in the terminal: state, on/off, Markov,
// ghost eagerness.
func TestAISettingsTUI(t *testing.T) {
	s := GetSettings()
	oldEnabled, oldMarkov, oldGhost := s.GetBoolean(llmEnabledPref), s.HasKey(llmMarkovPref), s.GetString(llmGhostPref)
	defer func() {
		s.SetBoolean(llmEnabledPref, oldEnabled)
		if !oldMarkov {
			s.SetBoolean(llmMarkovPref, true)
		}
		s.SetString(llmGhostPref, oldGhost)
		_ = s.Save()
	}()
	ts, err := newTUISession(s, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := ts.aiSettingsArg(""); err != nil || !strings.Contains(ts.status, "AI writing help") {
		t.Errorf("state: err %v status %q", err, ts.status)
	}
	for arg, check := range map[string]func() bool{
		"on":           func() bool { return s.GetBoolean(llmEnabledPref) },
		"off":          func() bool { return !s.GetBoolean(llmEnabledPref) },
		"markov off":   func() bool { return !llmConfigFrom(s).Markov },
		"markov on":    func() bool { return llmConfigFrom(s).Markov },
		"ghost subtle": func() bool { return s.GetString(llmGhostPref) == "subtle" },
		"ghost eager":  func() bool { return s.GetString(llmGhostPref) == "eager" },
	} {
		if err := ts.aiSettingsArg(arg); err != nil || !check() {
			t.Errorf("%q: err %v, setting not applied", arg, err)
		}
	}
	if err := ts.aiSettingsArg("bogus"); err == nil {
		t.Error("bogus AI setting accepted")
	}
}
