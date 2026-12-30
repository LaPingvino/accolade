// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"strings"
	"time"
)

// A writing prompt in the document's language (Joop,
// 2026-12-30): the built-in parts are translated with the
// interface, so a document in another language than the
// interface got its prompt in the interface's language. When a
// model is chosen and the document's language is set and
// differs, the model is asked for the same line in that
// language — generated to fit it, not word-for-word — and its
// line replaces the built-in one when it arrives. The built-in
// line shows at once and stands if the model is slow, silent
// or unusable: rerolling never waits on a model. What is sent
// is the prompt line alone, never document text (the document
// is empty, or new).

// llmPromptLocaliseWanted reports whether a writing prompt
// should be asked of the model in docLang: AI writing help on
// with a ready instruct model, a document language set, and
// that language not the interface's own (the built-in parts
// already speak that one).
func llmPromptLocaliseWanted(cfg llmConfig, docLang string) bool {
	if !cfg.Enabled || !cfg.llmReady() {
		return false
	}
	if cfg.Capability == "base" || cfg.Capability == "unusable" {
		return false // it does not follow instructions
	}
	lang := primaryLang(docLang)
	return lang != "" && lang != primaryLang(uiLanguage())
}

// primaryLang is a language tag's primary part, lower case.
func primaryLang(tag string) string {
	return strings.ToLower(strings.Split(strings.TrimSpace(tag), "-")[0])
}

// llmPromptLocaliseTimeout bounds the ask: a prompt that takes
// longer is not waited for, the built-in line stands.
const llmPromptLocaliseTimeout = 30 * time.Second

// llmLocaliseWritingPrompt asks the model for line in lang,
// fitted to the language rather than translated word for word,
// and cleans its answer to one prompt line. "" with no error
// is an answer not usable as a prompt.
func llmLocaliseWritingPrompt(ctx context.Context, cfg llmConfig, line, lang string,
	ask func(ctx context.Context, cfg llmConfig, msgs []llmMessage, maxTokens int) (string, error)) (string, error) {
	if ask == nil {
		ask = func(ctx context.Context, cfg llmConfig, msgs []llmMessage, maxTokens int) (string, error) {
			return newLLMClient(cfg).chat(ctx, msgs, maxTokens)
		}
	}
	msgs := []llmMessage{
		{Role: "system", Content: "You write one-line writing prompts: a single sentence that gives a writer a story to start. " +
			"Output only the prompt line, in the language asked for, no quotes around it, no explanation."},
		{Role: "user", Content: "Write this writing prompt in the language with BCP 47 tag \"" + lang +
			"\", fitted to that language and its storytelling rather than translated word for word — " +
			"names and places may change to ones that belong there. Keep it one sentence:\n\n" + line},
	}
	out, err := ask(ctx, cfg, msgs, 160)
	if err != nil {
		return "", err
	}
	return llmCleanPromptLine(out, line), nil
}

// llmCleanPromptLine is a model's answer as a prompt line: its
// first non-empty line, quotes and list marks off, a sane
// length, and not the line it was given back unchanged.
func llmCleanPromptLine(out, was string) string {
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(l, "- "), "* "))
		l = strings.Trim(l, "\"'“”«»")
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		if r := []rune(l); len(r) > 320 {
			return ""
		}
		if strings.EqualFold(l, strings.TrimSpace(was)) {
			return ""
		}
		return l
	}
	return ""
}
