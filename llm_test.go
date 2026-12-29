// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLLMPresetsAndLocal(t *testing.T) {
	want := []llmPreset{
		{Name: "Accolade local", Local: true},
		{Name: "Ollama", BaseURL: "http://localhost:11434/v1", Local: true},
		{Name: "LM Studio", BaseURL: "http://localhost:1234/v1", Local: true},
		{Name: "llama.cpp", BaseURL: "http://localhost:8080/v1", Local: true},
		{Name: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1", NeedsKey: true},
		{Name: "OpenAI", BaseURL: "https://api.openai.com/v1", NeedsKey: true},
		{Name: "Custom"},
	}
	if len(llmPresets) != len(want) {
		t.Fatalf("llmPresets = %v", llmPresets)
	}
	for i, p := range want {
		if llmPresets[i] != p {
			t.Errorf("llmPresets[%d] = %+v, want %+v", i, llmPresets[i], p)
		}
		if p.BaseURL != "" && llmIsLocal(p.BaseURL) != p.Local {
			t.Errorf("%s: llmIsLocal(%q) = %v, preset says Local=%v", p.Name, p.BaseURL, llmIsLocal(p.BaseURL), p.Local)
		}
	}
	for base, local := range map[string]bool{
		"http://localhost:11434/v1":     true,
		"http://127.0.0.1:8080/v1":      true,
		"http://[::1]:8080/v1":          true,
		"https://LOCALHOST/v1":          true,
		"localhost:11434/v1":            true,
		"https://openrouter.ai/api/v1":  false,
		"http://192.168.1.20:11434/v1":  false,
		"https://localhost.example.com": false,
		"":                              false,
		"not an address":                false,
	} {
		if got := llmIsLocal(base); got != local {
			t.Errorf("llmIsLocal(%q) = %v, want %v", base, got, local)
		}
	}
}

func TestLLMConfigDefaults(t *testing.T) {
	def := llmConfig{Provider: "Ollama", BaseURL: "http://localhost:11434/v1", Ghost: "eager"}
	if got := llmConfigFrom(nil); got != def {
		t.Errorf("llmConfigFrom(nil) = %+v, want %+v", got, def)
	}
	if got := llmConfigFrom(&Settings{data: map[string]interface{}{}}); got != def {
		t.Errorf("llmConfigFrom(empty) = %+v, want %+v", got, def)
	}
	if def.ready() {
		t.Error("the default config is ready, but it is off and has no model")
	}

	s := &Settings{data: map[string]interface{}{}}
	s.SetBoolean(llmEnabledPref, true)
	s.SetString(llmProviderPref, "OpenRouter")
	s.SetString(llmModelPref, "some/model")
	got := llmConfigFrom(s)
	// no address of its own: the preset's
	if got.BaseURL != "https://openrouter.ai/api/v1" || !got.ready() || got.Ghost != "eager" {
		t.Errorf("stored OpenRouter config = %+v", got)
	}

	s.SetString(llmProviderPref, "Custom")
	s.SetString(llmBaseURLPref, "")
	s.SetString(llmGhostPref, "off")
	got = llmConfigFrom(s)
	if got.BaseURL != "" || got.ready() || got.Ghost != "off" {
		t.Errorf("custom config without an address = %+v", got)
	}
	s.SetString(llmBaseURLPref, " http://127.0.0.1:9999/v1 ")
	if got = llmConfigFrom(s); got.BaseURL != "http://127.0.0.1:9999/v1" || !got.ready() {
		t.Errorf("custom config with an address = %+v", got)
	}
}

func TestLLMPrivacyLine(t *testing.T) {
	if line := llmPrivacyLine(llmConfig{BaseURL: "http://localhost:11434/v1"}); !strings.Contains(line, "stays on this machine") {
		t.Errorf("local privacy line = %q", line)
	}
	if line := llmPrivacyLine(llmConfig{BaseURL: "https://openrouter.ai/api/v1"}); !strings.Contains(line, "sent to openrouter.ai") {
		t.Errorf("hosted privacy line = %q", line)
	}
	if line := llmPrivacyLine(llmConfig{}); strings.Contains(line, "sent to .") || line == "" {
		t.Errorf("no-address privacy line = %q", line)
	}
}

// llmMock is a model server that remembers what it was asked.
type llmMock struct {
	server *httptest.Server
	auth   string
	path   string
	body   []byte
}

func newLLMMock(t *testing.T, handle func(w http.ResponseWriter, r *http.Request, body []byte)) *llmMock {
	t.Helper()
	m := &llmMock{}
	m.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.auth = r.Header.Get("Authorization")
		m.path = r.URL.Path
		m.body, _ = io.ReadAll(r.Body)
		handle(w, r, m.body)
	}))
	t.Cleanup(m.server.Close)
	return m
}

func TestLLMChat(t *testing.T) {
	m := newLLMMock(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"INT. KITCHEN - DAY"}}]}`)
	})
	cfg := llmConfig{Enabled: true, Provider: "Custom", BaseURL: m.server.URL + "/v1/", Model: "test-model"}
	c := &llmClient{cfg: cfg, key: "sk-test-key", http: m.server.Client()}
	reply, err := c.chat(context.Background(), []llmMessage{
		{Role: "system", Content: "Write screenplays."},
		{Role: "user", Content: "A kitchen."},
	}, 128)
	if err != nil {
		t.Fatal(err)
	}
	if reply != "INT. KITCHEN - DAY" {
		t.Errorf("reply = %q", reply)
	}
	if m.path != "/v1/chat/completions" {
		t.Errorf("path = %q (the base's trailing slash must not double)", m.path)
	}
	if m.auth != "Bearer sk-test-key" {
		t.Errorf("Authorization = %q", m.auth)
	}
	var sent struct {
		Model       string       `json:"model"`
		Messages    []llmMessage `json:"messages"`
		MaxTokens   int          `json:"max_tokens"`
		Temperature float64      `json:"temperature"`
	}
	if err := json.Unmarshal(m.body, &sent); err != nil {
		t.Fatal(err)
	}
	if sent.Model != "test-model" || sent.MaxTokens != 128 || sent.Temperature != 0.7 ||
		len(sent.Messages) != 2 || sent.Messages[1] != (llmMessage{Role: "user", Content: "A kitchen."}) {
		t.Errorf("sent = %+v", sent)
	}
}

func TestLLMChatNoKeyNoAuth(t *testing.T) {
	m := newLLMMock(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"hi"}}]}`)
	})
	c := &llmClient{cfg: llmConfig{BaseURL: m.server.URL, Model: "m"}, http: m.server.Client()}
	if _, err := c.chat(context.Background(), []llmMessage{{Role: "user", Content: "hi"}}, 0); err != nil {
		t.Fatal(err)
	}
	if m.auth != "" {
		t.Errorf("Authorization sent without a key: %q", m.auth)
	}
	if strings.Contains(string(m.body), "max_tokens") {
		t.Errorf("max_tokens sent though none was asked for: %s", m.body)
	}
	// no model, no messages, no address: said plainly, nothing sent
	if _, err := (&llmClient{cfg: llmConfig{BaseURL: m.server.URL}}).chat(context.Background(), []llmMessage{{Role: "user"}}, 1); err == nil {
		t.Error("chat without a model did not fail")
	}
	if _, err := c.chat(context.Background(), nil, 1); err == nil {
		t.Error("chat without messages did not fail")
	}
	if _, err := (&llmClient{cfg: llmConfig{Model: "m"}}).models(context.Background()); err == nil {
		t.Error("models without an address did not fail")
	}
}

func TestLLMModelsAndTest(t *testing.T) {
	m := newLLMMock(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		io.WriteString(w, `{"data":[{"id":"zeta"},{"id":"alpha"},{"id":""}]}`)
	})
	c := &llmClient{cfg: llmConfig{BaseURL: m.server.URL + "/v1", Model: "alpha"}, key: "k", http: m.server.Client()}
	names, err := c.models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names[0] != "alpha" || names[1] != "zeta" {
		t.Errorf("models = %v, want sorted [alpha zeta]", names)
	}
	if m.path != "/v1/models" || m.auth != "Bearer k" {
		t.Errorf("path = %q, Authorization = %q", m.path, m.auth)
	}
	if err := c.test(context.Background()); err != nil {
		t.Errorf("test against a working server: %v", err)
	}
}

func TestLLMErrorReadableNoKeyLeak(t *testing.T) {
	const key = "sk-secret-never-shown"
	m := newLLMMock(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		w.WriteHeader(http.StatusUnauthorized)
		// a server that echoes the key back: it must not travel on
		io.WriteString(w, `{"error":{"message":"bad key `+key+`"}}`)
	})
	c := &llmClient{cfg: llmConfig{BaseURL: m.server.URL, Model: "m"}, key: key, http: m.server.Client()}
	_, err := c.chat(context.Background(), []llmMessage{{Role: "user", Content: "hi"}}, 1)
	if err == nil {
		t.Fatal("a 401 chat did not fail")
	}
	if strings.Contains(err.Error(), key) {
		t.Errorf("the error leaks the key: %v", err)
	}
	if !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "bad key") {
		t.Errorf("the error is not readable: %v", err)
	}
	if err := c.test(context.Background()); err == nil || strings.Contains(err.Error(), key) {
		t.Errorf("test error = %v", err)
	}
	// an answer with no choices is an error, not an empty reply
	empty := newLLMMock(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		io.WriteString(w, `{"choices":[]}`)
	})
	c = &llmClient{cfg: llmConfig{BaseURL: empty.server.URL, Model: "m"}, http: empty.server.Client()}
	if _, err := c.chat(context.Background(), []llmMessage{{Role: "user", Content: "hi"}}, 1); err == nil {
		t.Error("a reply without choices did not fail")
	}
}

func TestLLMKeyFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if got, want := llmKeysPath(), filepath.Join(dir, "accolade", "llm-keys.json"); got != want {
		t.Fatalf("llmKeysPath() = %q, want %q", got, want)
	}
	if got := llmKeyGet("OpenRouter"); got != "" {
		t.Errorf("key before any was stored = %q", got)
	}
	if err := llmKeySet("OpenRouter", "sk-or-1"); err != nil {
		t.Fatal(err)
	}
	if err := llmKeySet("OpenAI", "sk-oa-1"); err != nil {
		t.Fatal(err)
	}
	if got := llmKeyGet("OpenRouter"); got != "sk-or-1" {
		t.Errorf("stored key = %q", got)
	}
	// a client made for the provider picks its key up
	if c := newLLMClient(llmConfig{Provider: "OpenAI"}); c.key != "sk-oa-1" || c.http == nil {
		t.Errorf("newLLMClient key = %q", c.key)
	}
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(filepath.Join(dir, "accolade")); err != nil || info.Mode().Perm() != 0o700 {
			t.Errorf("keys folder mode = %v, %v; want 0700", info.Mode().Perm(), err)
		}
		if info, err := os.Stat(llmKeysPath()); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("keys file mode = %v, %v; want 0600", info.Mode().Perm(), err)
		}
	}
	// replacing one provider's key leaves the other's alone
	if err := llmKeySet("OpenRouter", "sk-or-2"); err != nil {
		t.Fatal(err)
	}
	if llmKeyGet("OpenRouter") != "sk-or-2" || llmKeyGet("OpenAI") != "sk-oa-1" {
		t.Errorf("after replace: OpenRouter=%q OpenAI=%q", llmKeyGet("OpenRouter"), llmKeyGet("OpenAI"))
	}
	if err := llmKeyDelete("OpenRouter"); err != nil {
		t.Fatal(err)
	}
	if llmKeyGet("OpenRouter") != "" || llmKeyGet("OpenAI") != "sk-oa-1" {
		t.Errorf("after delete: OpenRouter=%q OpenAI=%q", llmKeyGet("OpenRouter"), llmKeyGet("OpenAI"))
	}
	if err := llmKeyDelete("OpenRouter"); err != nil {
		t.Errorf("deleting a key that is not there: %v", err)
	}
	// an empty key removes, an empty provider is refused
	if err := llmKeySet("OpenAI", "  "); err != nil || llmKeyGet("OpenAI") != "" {
		t.Errorf("empty key: err=%v stored=%q", err, llmKeyGet("OpenAI"))
	}
	if err := llmKeySet("", "sk-x"); err == nil {
		t.Error("a key without a provider was stored")
	}
}
