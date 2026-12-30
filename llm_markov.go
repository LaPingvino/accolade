// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"hash/fnv"
	"strings"
)

// The stupid built-in: a word Markov chain trained on the
// document itself, the fallback layer under the suggestions
// (never a provider to choose: llm.go llmNoProvider).
// Zero download, zero network, private by construction — and
// honestly labelled: it knows the script's own phrases and
// nothing else, so its suggestions are the script talking to
// itself. For a writer who wants ghost text with no model at
// all, that beats nothing: names, places and turns of phrase
// come back in the right voice. It cannot do New from a Writing Prompt:
// completion-only, in the extreme.

// llmMarkovProvider is the old provider name, kept only so the
// settings migration can recognise it (llmConfigFrom).
const llmMarkovProvider = "Built-in Markov"

// markovContinuation continues prefix from a chain trained on
// text (the document). Order-2 word states, falling back to
// order-1; the choice among successors is weighted by frequency
// and seeded by the prefix, so the same place suggests the same
// thing until the text changes. "" when the chain knows nothing
// here — no suggestion beats a random one.
func markovContinuation(text, prefix string, maxWords int) string {
	if maxWords <= 0 {
		maxWords = 12
	}
	words := strings.Fields(text)
	if len(words) < 20 {
		return ""
	}
	type state [2]string
	next2 := map[state][]string{}
	next1 := map[string][]string{}
	for i, w := range words {
		if i+1 < len(words) {
			next1[w] = append(next1[w], words[i+1])
		}
		if i+2 < len(words) {
			k := state{words[i], words[i+1]}
			next2[k] = append(next2[k], words[i+2])
		}
	}
	pw := strings.Fields(prefix)
	if len(pw) == 0 {
		return ""
	}
	// seed: stable for this prefix and document size
	h := fnv.New64a()
	h.Write([]byte(prefix))
	seed := h.Sum64() + uint64(len(words))
	rand := func(n int) int {
		seed = seed*6364136223846793005 + 1442695040888963407
		return int((seed >> 33) % uint64(n))
	}
	pick := func(opts []string) string {
		if len(opts) == 0 {
			return ""
		}
		return opts[rand(len(opts))]
	}
	var out []string
	cur := pw
	for len(out) < maxWords {
		var w string
		if len(cur) >= 2 {
			w = pick(next2[state{cur[len(cur)-2], cur[len(cur)-1]}])
		}
		if w == "" {
			w = pick(next1[cur[len(cur)-1]])
		}
		if w == "" {
			break
		}
		out = append(out, w)
		cur = append(cur, w)
		if strings.ContainsAny(w, ".!?") && len(out) >= 3 {
			break // a thought's end
		}
	}
	if len(out) == 0 {
		return ""
	}
	s := strings.Join(out, " ")
	if !strings.HasSuffix(prefix, " ") {
		s = " " + s
	}
	return s
}

// markovWordCompletion completes a half-written last word from
// the document vocabulary and an installed spell dictionary
// (spell.go), when the chain itself knows nothing here.
func markovWordCompletion(contextText, prefix string) string {
	return markovWordCompletionIn(contextText, prefix, "")
}

// markovWordCompletionIn is markovWordCompletion with the
// document's language's dictionary ("" the global choice).
func markovWordCompletionIn(contextText, prefix, docLang string) string {
	if strings.HasSuffix(prefix, " ") {
		return ""
	}
	fields := strings.Fields(prefix)
	if len(fields) == 0 {
		return ""
	}
	last := fields[len(fields)-1]
	if len([]rune(last)) < 2 {
		return ""
	}
	dict := spellDictForDocument(docLang) // cached, the document's language
	for _, w := range dict.complete(last, docVocabulary(contextText), 8) {
		if strings.HasPrefix(strings.ToLower(w), strings.ToLower(last)) {
			// by runes, not bytes: lowercasing can change a
			// word's byte length (İ, ß), and the half-written
			// word's runes are what the writer already has
			wr, n := []rune(w), len([]rune(last))
			if n < len(wr) {
				return string(wr[n:])
			}
		}
	}
	return ""
}
