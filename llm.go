// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// An optional language model, off unless the writer turns it on: a
// local server (Ollama, LM Studio, llama.cpp) or a hosted one
// (OpenRouter, OpenAI, a custom address), all spoken to in the
// OpenAI-compatible shape — POST {base}/chat/completions, GET
// {base}/models. Nothing here sends anything by itself; the callers
// (ghost text, a chat) decide when, and llmPrivacyLine says where
// the text would go so the settings can show it before it does.
//
// API keys are kept apart from the settings, one per provider, in
// llm-keys.json in the configuration folder (llmKeyGet and friends
// below): a 0600 file in a 0700 folder, written atomically. The OS
// keyring is deliberately not used — it would be a new dependency
// for every platform Accolade builds for — so the file's permissions
// are the protection, and a key is never logged or put in an error.
// In the web version getConfigDir is browser storage, so there the
// key lives in the browser's storage for this site: the settings UI
// must warn about that where the key is typed.

const (
	llmEnabledPref    = "llm-enabled"
	llmProviderPref   = "llm-provider"
	llmBaseURLPref    = "llm-base-url"
	llmModelPref      = "llm-model"
	llmGhostPref      = "llm-ghost"
	llmAdaptPref      = "llm-adaptation-context"
	llmCapabilityPref = "llm-capability" // provider|model|class, from the viability probe
	llmMarkovPref     = "llm-markov-fallback"
)

// llmNoProvider is the provider list's explicit none: ghost text
// then comes from the Markov fallback alone, and New from a Writing Prompt
// says plainly that it needs a provider. Markov is a fallback
// layer under the suggestions, never a provider to choose — as a
// provider it had no address, and the settings dialog quite
// reasonably refused to save it ("choose a provider first").
const llmNoProvider = "None"

// llmPreset is a model server Accolade knows by name: where it
// usually listens, whether that is on this machine, and whether it
// wants an API key. Custom has no address: the writer's own.
type llmPreset struct {
	Name, BaseURL   string
	Local, NeedsKey bool
	KeyURL          string // where the writer gets a key, "" if none needed
}

var llmPresets = []llmPreset{
	{Name: llmNoProvider, Local: true}, // fallback only; nothing is sent anywhere
	{Name: "Accolade local", Local: true},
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

// llmConfig is the model as the settings have it: on or off, which
// provider and address, which model, and how ghost text behaves
// (Ghost, "eager" unless set otherwise — its other values are the
// ghost caller's to define).
type llmConfig struct {
	Enabled bool
	// Markov is the built-in fallback (llm_markov.go): suggestions
	// from the document and seed file, shown first and replaced by
	// the provider's answer when one is configured and arrives.
	// On unless turned off; it needs no provider, address or key,
	// on the web as on the desktop.
	Markov   bool
	Provider string
	BaseURL  string
	Model    string
	Ghost    string
	// Adaptation sends the linked source passage and the adaptation
	// and character notes with ghost suggestions (llm_adapt.go)
	Adaptation bool
	// Capability is the viability probe's class for this provider
	// and model: "instruct", "base" (completion-only: useful for
	// ghost text through raw completion, not for instructions) or
	// "unusable"; "" is unprobed, treated as instruct
	Capability string
}

// llmConfigFrom reads the model settings, with the defaults a writer
// who never opened them gets: off, the Markov fallback on, no
// provider chosen, ghost "eager". A provider with no address of its
// own takes its preset's; Custom (or an unknown name) keeps the
// empty address until the writer fills one in. The old
// "Built-in Markov" provider setting migrates to fallback-on with
// no provider. A nil Settings reads as all defaults.
func llmConfigFrom(s *Settings) llmConfig {
	c := llmConfig{Provider: llmNoProvider, Markov: true, Ghost: "eager"} // fallback on, no provider; still off until enabled
	if s != nil {
		c.Enabled = s.GetBoolean(llmEnabledPref)
		c.Adaptation = s.GetBoolean(llmAdaptPref)
		if s.HasKey(llmMarkovPref) {
			c.Markov = s.GetBoolean(llmMarkovPref)
		}
		if v := strings.TrimSpace(s.GetString(llmProviderPref)); v != "" {
			c.Provider = v
		}
		c.BaseURL = strings.TrimSpace(s.GetString(llmBaseURLPref))
		c.Model = strings.TrimSpace(s.GetString(llmModelPref))
		if v := strings.TrimSpace(s.GetString(llmGhostPref)); v != "" {
			c.Ghost = v
		}
		c.Capability = llmCapabilityFor(s.GetString(llmCapabilityPref), c.Provider, c.Model)
	}
	if strings.EqualFold(c.Provider, llmMarkovProvider) {
		// migration: Markov was a provider before 0.42.0's
		// follow-up; it is the fallback now, with no provider
		c.Markov = true
		if s != nil && s.HasKey(llmMarkovPref) {
			c.Markov = s.GetBoolean(llmMarkovPref)
		}
		c.Provider = llmNoProvider
		c.BaseURL, c.Capability = "", ""
		if strings.EqualFold(c.Model, "markov") {
			c.Model = ""
		}
	}
	if strings.EqualFold(c.Provider, llmNoProvider) {
		c.Provider = llmNoProvider
		c.BaseURL, c.Model, c.Capability = "", "", ""
	} else if c.BaseURL == "" {
		for _, p := range llmPresets {
			if strings.EqualFold(p.Name, c.Provider) {
				c.BaseURL = p.BaseURL
				break
			}
		}
	}
	return c
}

// llmReady reports whether a provider model can be asked: one is
// chosen, with an address and a model. Whether a needed key is
// stored is the caller's check (llmKeyGet) — it touches no file.
func (c llmConfig) llmReady() bool {
	if strings.EqualFold(c.Provider, llmNoProvider) ||
		strings.EqualFold(c.Provider, llmMarkovProvider) {
		return false
	}
	return strings.TrimSpace(c.BaseURL) != "" && strings.TrimSpace(c.Model) != ""
}

// ready reports whether suggestions can be made at all: turned on,
// and either the Markov fallback or a ready provider (or both —
// the fallback speaks first, the provider replaces it).
func (c llmConfig) ready() bool {
	return c.Enabled && (c.Markov || c.llmReady())
}

// llmIsLocal reports whether base is an address on this machine:
// localhost, 127.0.0.1 or ::1, with or without a scheme. Anything
// unparseable or empty is not local — the privacy line must never
// promise "stays here" about an address it could not read.
func llmIsLocal(base string) bool {
	host := llmHost(base)
	switch strings.ToLower(strings.TrimSuffix(host, ".")) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

// llmHost is base's host name (no port, no userinfo), or "" if base
// has none that can be read.
func llmHost(base string) string {
	u := llmParseBase(base)
	if u == nil {
		return ""
	}
	return u.Hostname()
}

// llmParseBase parses a base address, tolerating a missing scheme
// ("localhost:11434/v1" reads as a scheme to url.Parse, so it is
// parsed again as a bare host). Nil if it cannot be read as one.
func llmParseBase(base string) *url.URL {
	base = strings.TrimSpace(base)
	if base == "" {
		return nil
	}
	if u, err := url.Parse(base); err == nil && u.Host != "" {
		return u
	}
	if u, err := url.Parse("//" + base); err == nil && u.Host != "" {
		return u
	}
	return nil
}

// llmPrivacyLine says, for the settings, where text sent to this
// model would go: it stays on this machine, or it is sent to the
// named host. No address yet says so instead of naming nobody.
func llmPrivacyLine(cfg llmConfig) string {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		if cfg.Markov {
			return T("No provider is chosen: suggestions come from the built-in Markov fallback, trained on your document and seed file. It stays on this machine and no text is sent anywhere.")
		}
		return T("No model server is set yet, so no text is sent anywhere.")
	}
	if llmIsLocal(cfg.BaseURL) {
		return T("Text you send to the model stays on this machine.")
	}
	host := ""
	if u := llmParseBase(cfg.BaseURL); u != nil {
		host = u.Host // with its port: a custom server is told apart by it
	}
	if host == "" {
		host = strings.TrimSpace(cfg.BaseURL)
	}
	return T("Text you send to the model is sent to %s.", host)
}

// llmMessage is one turn of a chat: "system", "user" or "assistant".
type llmMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// llmClient asks one configured model server. The key is read once,
// when the client is made, from the provider's stored key; a client
// is cheap, so a changed key or address means a new one.
type llmClient struct {
	cfg  llmConfig
	key  string
	http *http.Client
}

func newLLMClient(cfg llmConfig) *llmClient {
	// No client timeout: the caller's context is the deadline (a
	// local model may think for a while; ghost text will not wait).
	return &llmClient{cfg: cfg, key: llmKeyGet(cfg.Provider), http: &http.Client{}}
}

// chat sends msgs to the model and returns its reply. maxTokens
// caps the reply; zero or less leaves the cap to the server.
func (c *llmClient) chat(ctx context.Context, msgs []llmMessage, maxTokens int) (string, error) {
	if strings.TrimSpace(c.cfg.Model) == "" {
		return "", errors.New(T("No model is chosen yet."))
	}
	if len(msgs) == 0 {
		return "", errors.New(T("There is nothing to ask the model."))
	}
	payload := struct {
		Model       string       `json:"model"`
		Messages    []llmMessage `json:"messages"`
		MaxTokens   int          `json:"max_tokens,omitempty"`
		Temperature float64      `json:"temperature"`
	}{Model: c.cfg.Model, Messages: msgs, Temperature: 0.7}
	if maxTokens > 0 {
		payload.MaxTokens = maxTokens
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	data, err := c.do(ctx, http.MethodPost, "/chat/completions", body)
	if err != nil {
		return "", err
	}
	var reply struct {
		Choices []struct {
			Message llmMessage `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		return "", fmt.Errorf(T("The model server answered in a shape Accolade could not read: %s"), c.redact(err.Error()))
	}
	if len(reply.Choices) == 0 {
		return "", errors.New(T("The model server answered without a reply."))
	}
	return reply.Choices[0].Message.Content, nil
}

// models lists the models the server offers, by name.
func (c *llmClient) models(ctx context.Context) ([]string, error) {
	data, err := c.do(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return nil, err
	}
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf(T("The model server answered in a shape Accolade could not read: %s"), c.redact(err.Error()))
	}
	names := []string{}
	for _, m := range list.Data {
		if m.ID != "" {
			names = append(names, m.ID)
		}
	}
	slices.Sort(names)
	return names, nil
}

// test asks the server for its models: reachable, and the key (if
// any) accepted, is all it proves. It gives up after fifteen
// seconds whatever the caller's context allows, so a settings
// button never waits on a dead address for long.
func (c *llmClient) test(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	_, err := c.models(ctx)
	return err
}

// llmCapabilityFor reads a stored probe result
// ("provider|model|class") for this provider and model; a result
// for another model says nothing about this one.
func llmCapabilityFor(stored, provider, model string) string {
	parts := strings.Split(stored, "|")
	if len(parts) != 3 || !strings.EqualFold(parts[0], provider) || parts[1] != model {
		return ""
	}
	return parts[2]
}

// llmCapabilityStore is the stored form of a probe result.
func llmCapabilityStore(provider, model, class string) string {
	return provider + "|" + model + "|" + class
}

// probe asks whether the model follows instructions, with two
// tiny completion-shaped requests (no script text): an exact
// reply, and a continue-only line. Some models useful for
// completion do not follow commands at all — a base model — and
// assuming they do makes ghost text preamble and New from a Writing Prompt
// nonsense. Classes: "instruct" (both), "base" (continues
// plausibly, ignores the exact instruction: ghost text then uses
// raw completion), "unusable" (neither: warn plainly).
func (c *llmClient) probe(ctx context.Context) (string, error) {
	if strings.TrimSpace(c.cfg.Model) == "" {
		return "", errors.New(T("No model is chosen yet."))
	}
	exact, err := c.chat(ctx, []llmMessage{
		{Role: "system", Content: "Reply with exactly what the user asks, nothing else."},
		{Role: "user", Content: "Reply with exactly: OK"},
	}, 8)
	if err != nil {
		return "", err
	}
	cont, err := c.chat(ctx, []llmMessage{
		{Role: "system", Content: "Output only the continuation of the unfinished line: no preamble, no quotes, no line breaks."},
		{Role: "user", Content: "Continue this unfinished line. Output only the words that come next:\nThe door opened and"},
	}, 24)
	if err != nil {
		return "", err
	}
	return llmClassifyProbe(exact, cont), nil
}

// llmClassifyProbe is probe's judgement, apart for tests.
func llmClassifyProbe(exact, cont string) string {
	exactOK := strings.TrimSpace(exact) == "OK"
	cont = strings.TrimSpace(cont)
	preamble := false
	for _, p := range []string{"sure", "here", "certainly", "of course", "the continuation", "continuation:"} {
		if strings.HasPrefix(strings.ToLower(cont), p) {
			preamble = true
		}
	}
	contOK := cont != "" && !preamble && !strings.Contains(cont, "\n")
	switch {
	case exactOK && contOK:
		return "instruct"
	case cont != "":
		// it continues text but does not reliably take instructions
		return "base"
	default:
		return "unusable"
	}
}

// complete is raw completion (POST {base}/completions), for base
// models that continue text without following instructions: the
// prompt ends mid-line and stop ends the reply at the line's end.
func (c *llmClient) complete(ctx context.Context, prompt string, maxTokens int) (string, error) {
	if strings.TrimSpace(c.cfg.Model) == "" {
		return "", errors.New(T("No model is chosen yet."))
	}
	payload := struct {
		Model       string   `json:"model"`
		Prompt      string   `json:"prompt"`
		MaxTokens   int      `json:"max_tokens,omitempty"`
		Temperature float64  `json:"temperature"`
		Stop        []string `json:"stop,omitempty"`
	}{Model: c.cfg.Model, Prompt: prompt, Temperature: 0.7, Stop: []string{"\n"}}
	if maxTokens > 0 {
		payload.MaxTokens = maxTokens
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	data, err := c.do(ctx, http.MethodPost, "/completions", body)
	if err != nil {
		return "", err
	}
	var reply struct {
		Choices []struct {
			Text string `json:"text"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &reply); err != nil || len(reply.Choices) == 0 {
		return "", errors.New(T("The model server answered without a completion."))
	}
	return reply.Choices[0].Text, nil
}

// do is one request to {base}+path, with the key as a Bearer token
// if there is one. Errors are readable and carry neither the key
// nor anything from the address beyond its host: a server that
// echoes the key back in its error message has it struck out.
func (c *llmClient) do(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	base := strings.TrimRight(strings.TrimSpace(c.cfg.BaseURL), "/")
	if base == "" {
		return nil, errors.New(T("No model server address is set yet."))
	}
	u := llmParseBase(base)
	if u == nil || u.Scheme != "http" && u.Scheme != "https" {
		// the address itself is not repeated: it may carry a password
		return nil, errors.New(T("The model server address is not an http or https address."))
	}
	if ctx == nil {
		ctx = context.Background()
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, reader)
	if err != nil {
		return nil, errors.New(T("The model server address could not be used."))
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	client := c.http
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		// The transport's error names the whole address, userinfo
		// and all; the host and the reason are enough.
		var urlErr *url.Error
		if errors.As(err, &urlErr) && urlErr.Err != nil {
			err = urlErr.Err
		}
		return nil, fmt.Errorf(T("Could not reach the model server at %s: %s"), u.Host, c.redact(err.Error()))
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		if msg := llmErrorMessage(snippet); msg != "" {
			return nil, fmt.Errorf(T("The model server answered %s: %s"), resp.Status, c.redact(msg))
		}
		return nil, fmt.Errorf(T("The model server answered %s."), resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf(T("Reading the model server's answer failed: %s"), c.redact(err.Error()))
	}
	return data, nil
}

// llmErrorMessage digs the server's own words out of an error body:
// OpenAI's {"error":{"message":…}}, or a plain {"error":"…"}. The
// message is kept short; it is shown to the writer as it stands
// (the caller strikes the key out of it).
func llmErrorMessage(body []byte) string {
	var shaped struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &shaped) != nil || len(shaped.Error) == 0 {
		return ""
	}
	var text string
	if json.Unmarshal(shaped.Error, &text) != nil {
		var inner struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(shaped.Error, &inner) != nil {
			return ""
		}
		text = inner.Message
	}
	text = strings.TrimSpace(text)
	if runes := []rune(text); len(runes) > 300 {
		text = string(runes[:300]) + "…"
	}
	return text
}

// redact strikes the key out of text bound for an error or the
// screen. A server should never echo it; if one does, it goes no
// further.
func (c *llmClient) redact(s string) string {
	if c.key == "" {
		return s
	}
	return strings.ReplaceAll(s, c.key, "…")
}

// The keys file: a JSON object of provider name to key. Its path is
// a variable so tests can point it at a folder of their own; the
// real one sits beside the settings.
var llmKeysPath = func() string {
	return filepath.Join(getConfigDir(), "llm-keys.json")
}

// llmKeysMu holds the file still across a read-change-write.
var llmKeysMu sync.Mutex

// llmKeyGet is provider's stored key, or "" if there is none (or
// the file cannot be read — a key that cannot be read is no key,
// and the server's answer will say so).
func llmKeyGet(provider string) string {
	provider = strings.TrimSpace(provider)
	if provider == "" {
		return ""
	}
	llmKeysMu.Lock()
	defer llmKeysMu.Unlock()
	keys, err := llmKeysRead()
	if err != nil {
		return ""
	}
	return keys[provider]
}

// llmKeySet stores key for provider, replacing any earlier one. An
// empty key removes the stored one, as llmKeyDelete does.
func llmKeySet(provider, key string) error {
	provider = strings.TrimSpace(provider)
	if provider == "" {
		return errors.New(T("A key needs a provider to belong to."))
	}
	key = strings.TrimSpace(key)
	llmKeysMu.Lock()
	defer llmKeysMu.Unlock()
	keys, err := llmKeysRead()
	if err != nil {
		return err
	}
	if key == "" {
		delete(keys, provider)
	} else {
		keys[provider] = key
	}
	return llmKeysWrite(keys)
}

// llmKeyDelete removes provider's stored key; none stored is fine.
func llmKeyDelete(provider string) error {
	provider = strings.TrimSpace(provider)
	if provider == "" {
		return errors.New(T("A key needs a provider to belong to."))
	}
	llmKeysMu.Lock()
	defer llmKeysMu.Unlock()
	keys, err := llmKeysRead()
	if err != nil {
		return err
	}
	if _, ok := keys[provider]; !ok {
		return nil
	}
	delete(keys, provider)
	return llmKeysWrite(keys)
}

// llmKeysRead is the keys file as a map; no file yet is an empty
// map. A file that is there but unreadable as JSON is an error, so
// storing a key never silently throws the others away — the error
// names the file, never its contents.
func llmKeysRead() (map[string]string, error) {
	data, err := os.ReadFile(llmKeysPath())
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf(T("The stored model keys could not be read: %s"), err)
	}
	keys := map[string]string{}
	if err := json.Unmarshal(data, &keys); err != nil {
		return nil, fmt.Errorf(T("The stored model keys in %s could not be read; fix or remove that file."), llmKeysPath())
	}
	return keys, nil
}

// llmKeysWrite puts the keys away whole or not at all
// (writeFileAtomic), in a 0700 folder as a 0600 file. The file is
// made 0600 before its contents arrive — writeFileAtomic keeps an
// existing file's permissions, and a new file's would be 0644 — so
// there is no moment when a key sits in a readable-by-others file.
// In the browser the folder is browser storage and permissions
// mean nothing there, so they are not insisted on.
func llmKeysWrite(keys map[string]string) error {
	path := llmKeysPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if !inBrowser {
		if err := os.Chmod(dir, 0o700); err != nil {
			return err
		}
	}
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
		f.Close()
	} else if !errors.Is(err, os.ErrExist) {
		return err
	} else if !inBrowser {
		// there already, perhaps from a looser time: tighten first
		if err := os.Chmod(path, 0o600); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(keys, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(data, '\n'))
}
