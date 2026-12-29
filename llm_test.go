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
		{Name: "Built-in Markov", Local: true},
		{Name: "Ollama", BaseURL: "http://localhost:11434/v1", Local: true},
		{Name: "LM Studio", BaseURL: "http://localhost:1234/v1", Local: true},
		{Name: "llama.cpp", BaseURL: "http://localhost:8080/v1", Local: true},
		{Name: "Mistral", BaseURL: "https://api.mistral.ai/v1", NeedsKey: true, KeyURL: "https://console.mistral.ai/api-keys"},
		{Name: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1", NeedsKey: true, KeyURL: "https://openrouter.ai/settings/keys"},
		{Name: "OpenAI", BaseURL: "https://api.openai.com/v1", NeedsKey: true, KeyURL: "https://platform.openai.com/api-keys"},
		{Name: "Groq", BaseURL: "https://api.groq.com/openai/v1", NeedsKey: true, KeyURL: "https://console.groq.com/keys"},
		{Name: "DeepSeek", BaseURL: "https://api.deepseek.com", NeedsKey: true, KeyURL: "https://platform.deepseek.com/api_keys"},
		{Name: "Gemini (OpenAI-compatible, beta)", BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai", NeedsKey: true, KeyURL: "https://aistudio.google.com/apikey"},
		{Name: "Anthropic (OpenAI-compatible, testing)", BaseURL: "https://api.anthropic.com/v1", NeedsKey: true, KeyURL: "https://console.anthropic.com/settings/keys"},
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
	def := llmConfig{Provider: "Built-in Markov", Model: "markov", Ghost: "eager", Capability: "base"}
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

// Viability probe: a dumb/base model mock.
func TestLLMClassifyProbe(t *testing.T) {
	for _, c := range []struct{ exact, cont, want string }{
		{"OK", "she said, quietly.", "instruct"},
		{"Sure! OK", "she said, quietly.", "base"},
		{"The answer is OK.", "and then the lights went out", "base"},
		{"", "", "unusable"},
		{"OK", "Sure, here is the continuation: she said", "base"},
	} {
		if got := llmClassifyProbe(c.exact, c.cont); got != c.want {
			t.Errorf("classify(%q,%q)=%s want %s", c.exact, c.cont, got, c.want)
		}
	}
	if llmCapabilityFor("Ollama|m1|base", "Ollama", "m2") != "" {
		t.Error("capability leaked across models")
	}
	if llmCapabilityFor("Ollama|m1|base", "ollama", "m1") != "base" {
		t.Error("capability not read back")
	}
}

func TestLLMProbeAndCompleteMockDumbModel(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []llmMessage `json:"messages"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		reply := "and then the lights went out."
		if strings.Contains(req.Messages[len(req.Messages)-1].Content, "exactly: OK") {
			reply = "Sure! The answer is OK, friend."
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": reply}}}})
	})
	mux.HandleFunc("/v1/completions", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Prompt string   `json:"prompt"`
			Stop   []string `json:"stop"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if !strings.HasSuffix(req.Prompt, "The door opened and") || len(req.Stop) == 0 {
			t.Errorf("raw prompt/stop: %q %v", req.Prompt, req.Stop)
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"text": " she stepped inside."}}})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	cfg := llmConfig{Enabled: true, Provider: "Custom", BaseURL: srv.URL + "/v1", Model: "dumb-1b"}
	client := &llmClient{cfg: cfg, http: srv.Client()}
	class, err := client.probe(context.Background())
	if err != nil || class != "base" {
		t.Fatalf("probe = %s %v, want base", class, err)
	}
	out, err := client.complete(context.Background(), "INT. HOUSE - DAY\n\nThe door opened and", 20)
	if err != nil || out != " she stepped inside." {
		t.Errorf("complete = %q %v", out, err)
	}
}

func TestMarkovContinuation(t *testing.T) {
	text := strings.Repeat("MAR A\nWe go to the lighthouse at dawn. We go to the harbour at dusk. The lighthouse keeper waits. ", 4)
	got := markovContinuation(text, "We go to the", 8)
	if got == "" || !strings.Contains(got, "lighthouse") && !strings.Contains(got, "harbour") {
		t.Errorf("markov = %q, want the script's own phrase back", got)
	}
	if again := markovContinuation(text, "We go to the", 8); again != got {
		t.Errorf("markov not stable: %q vs %q", got, again)
	}
	if markovContinuation("too short", "too", 8) != "" {
		t.Error("markov suggested from nothing")
	}
	if markovContinuation(text, "Zanzibar quantum", 8) != "" {
		t.Error("markov suggested for unknown words")
	}
}

func TestSpellDictCore(t *testing.T) {
	d := parseSpellDict("en_US", "3\nhello\nworld/ABC\nlighthouse\n")
	doc := docVocabulary("MARA waits by the lighthouse.")
	if !d.check("hello", nil, doc) || !d.check("MARA", nil, doc) || d.check("zzqx", nil, doc) {
		t.Error("spell check wrong")
	}
	got := d.complete("lig", doc, 8)
	if len(got) == 0 || got[0] != "lighthouse" {
		t.Errorf("complete lig = %v", got)
	}
	if got := d.complete("mar", doc, 8); len(got) == 0 || got[0] != "MARA" {
		t.Errorf("complete mar (document first) = %v", got)
	}
	var nilDict *spellDict
	if !nilDict.check("anything", nil, nil) {
		t.Error("no dictionary should accuse nobody")
	}
}

func TestLLMSeedPrompts(t *testing.T) {
	seed := "# The Lighthouse\nA keeper who has not spoken in ten years.\n\n## The Harbour\nTwo brothers, one boat, no fuel.\n"
	got := llmSeedPrompts(seed)
	if len(got) != 2 || got[0].Title != "The Lighthouse" || !strings.Contains(got[1].Text, "Two brothers") {
		t.Errorf("seed prompts = %+v", got)
	}
	if got := llmSeedPrompts("Just one prompt, no headings.\nMore."); len(got) != 1 {
		t.Errorf("headless seed = %+v", got)
	}
	// seed preseeds the chain: a phrase only in the seed completes
	if out := markovContinuation(seed+" "+strings.Repeat("the keeper waits and watches the sea. ", 5), "Two brothers, one", 6); out == "" {
		t.Error("seed phrase did not complete")
	}
}
