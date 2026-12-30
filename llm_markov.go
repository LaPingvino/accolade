// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import "strings"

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

// markovToken is a word as matched (key: lower case, punctuation
// stripped) and as written (surface, for the suggestion), and whether
// it ends a sentence.
type markovToken struct {
	key, surface string
	end          bool
}

func markovTokens(text string) []markovToken {
	var out []markovToken
	for _, w := range strings.Fields(text) {
		key := strings.ToLower(strings.Trim(w, ".,!?;:\"'()[]{}<>«»“”‘’—–-…"))
		if key == "" {
			continue
		}
		out = append(out, markovToken{key, w, strings.ContainsAny(w, ".!?…")})
	}
	return out
}

// markovSequences is text as word sequences to learn from: a line at a
// time, split at sentence ends, and only lines of the element being
// continued — dialogue learns from dialogue, action from action, so a
// slugline or a cue never supplies the next word of a sentence, and a
// sentence never continues into the next element. kind "" (or a
// Markdown kind) learns from prose lines.
func markovSequences(text, kind string) [][]markovToken {
	var out [][]markovToken
	lines := strings.Split(text, "\n")
	head := 0 // the block's first line, for dialogue
	for i, ln := range lines {
		trimmed := strings.TrimSpace(ln)
		if trimmed == "" {
			head = i + 1
			continue
		}
		lineKind := "action"
		switch {
		case isSceneHeading(trimmed), isTransition(trimmed),
			strings.HasPrefix(trimmed, "#"), strings.HasPrefix(trimmed, "="),
			strings.HasPrefix(trimmed, ">"), strings.HasPrefix(trimmed, "~"),
			strings.HasPrefix(trimmed, "[["), strings.HasPrefix(trimmed, "/*"):
			lineKind = "other"
			if kind == "markdown heading" && strings.HasPrefix(trimmed, "#") {
				lineKind = kind
				trimmed = strings.TrimSpace(strings.TrimLeft(trimmed, "# "))
			}
		case head < i && (isCharacterCue(strings.TrimSpace(lines[head])) || strings.HasPrefix(strings.TrimSpace(lines[head]), "@")):
			lineKind = "dialogue"
			if strings.HasPrefix(trimmed, "(") {
				lineKind = "parenthetical"
			}
		case isCharacterCue(trimmed) || strings.HasPrefix(trimmed, "@"):
			lineKind = "other" // a cue itself
		}
		if kind == "dialogue" || kind == "action" || kind == "parenthetical" {
			if lineKind != kind {
				continue
			}
		} else if lineKind == "other" && kind != "markdown heading" {
			continue
		}
		var seq []markovToken
		for _, tok := range markovTokens(trimmed) {
			seq = append(seq, tok)
			if tok.end {
				out = append(out, seq)
				seq = nil
			}
		}
		if len(seq) > 0 {
			out = append(out, seq)
		}
	}
	return out
}

// markovContinuation continues prefix from a chain trained on text.
func markovContinuation(text, prefix string, maxWords int) string {
	return markovContinuationIn("", text, "", prefix, "", maxWords)
}

// markovContinuationIn continues prefix, conditioned on everything
// before it: context is the writing before the unfinished line (the
// previous lines, the speaker's cue, the sentence before), kind the
// element being continued, seed extra text to learn from (the seed
// file). The longest stretch of preceding words the document knows —
// up to five, backing off to fewer — decides the next word, scored by
// how often it followed that stretch, longer stretches counting far
// more; the best-scoring word wins, stably. A half-written last word
// is completed from what follows the words before it, not from the
// dictionary at large. "" when the document knows nothing here — no
// suggestion beats a random one.
func markovContinuationIn(seed, text, context, prefix, kind string, maxWords int) string {
	if maxWords <= 0 {
		maxWords = 12
	}
	seqs := append(markovSequences(seed, ""), markovSequences(text, kind)...)
	total := 0
	for _, seq := range seqs {
		total += len(seq)
	}
	if total < 60 {
		// too little of this element to learn from: the document's
		// prose at large (still sentence by sentence, no sluglines
		// or cues) beats nothing
		seqs = append(markovSequences(seed, ""), markovSequences(text, "")...)
		total = 0
		for _, seq := range seqs {
			total += len(seq)
		}
	}
	if total < 12 {
		return ""
	}
	// successors[context][word] = count, for contexts of 1..5 words;
	// a sequence's start is the context "" (sentence beginnings)
	const order = 5
	succ := map[string]map[string]int{}
	surface := map[string]string{}
	add := func(ctx, word string) {
		if succ[ctx] == nil {
			succ[ctx] = map[string]int{}
		}
		succ[ctx][word]++
	}
	for _, seq := range seqs {
		for i, tok := range seq {
			if surface[tok.key] == "" {
				surface[tok.key] = tok.surface
			}
			if i == 0 {
				add("", tok.key)
			}
			for n := 1; n <= order && n <= i; n++ {
				var keys []string
				for _, t := range seq[i-n : i] {
					keys = append(keys, t.key)
				}
				add(strings.Join(keys, " "), tok.key)
			}
		}
	}
	// the words conditioning the continuation: context's last words,
	// then the prefix's whole words; a half-written last word is
	// completed, not conditioned on
	partial := ""
	completed := false
	pw := markovTokens(prefix)
	if !strings.HasSuffix(prefix, " ") && len(pw) > 0 {
		partial = pw[len(pw)-1].key
		pw = pw[:len(pw)-1]
	}
	var cond []string
	for _, t := range markovTokens(context) {
		cond = append(cond, t.key)
	}
	if len(cond) > 12 {
		cond = cond[len(cond)-12:]
	}
	for _, t := range pw {
		cond = append(cond, t.key)
	}
	if len(cond) == 0 && partial == "" {
		return ""
	}
	// score the successors of every suffix of cond, longest first
	// and weighted far above shorter: the rest of the sentence, not
	// its first word, decides
	// sentence beginnings count only at a sentence's beginning:
	// otherwise a common first word would outvote the sentence
	atStart := len(pw) == 0
	if toks := markovTokens(context); len(pw) == 0 && len(toks) > 0 {
		atStart = toks[len(toks)-1].end
	}
	var out []string
	score := func(cond []string, partial string) map[string]int {
		scores := map[string]int{}
		weight := 1
		for n := 0; n <= order && n <= len(cond); n++ {
			if n == 0 && !atStart && len(out) == 0 {
				weight *= 16
				continue
			}
			ctx := strings.Join(cond[len(cond)-n:], " ")
			for word, count := range succ[ctx] {
				if partial != "" && !strings.HasPrefix(word, partial) {
					continue
				}
				scores[word] += count * weight
			}
			weight *= 16
		}
		return scores
	}
	pick := func(scores map[string]int) string {
		best, bestScore := "", 0
		for word, sc := range scores {
			if sc > bestScore || sc == bestScore && word < best {
				best, bestScore = word, sc
			}
		}
		return best
	}
	for len(out) < maxWords {
		word := pick(score(cond, partial))
		if word == "" {
			break
		}
		if partial != "" {
			// only the rest of the half-written word is new
			out = append(out, string([]rune(surface[word])[len([]rune(partial)):]))
			partial, completed = "", true
		} else {
			out = append(out, surface[word])
		}
		cond = append(cond, word)
		if strings.ContainsAny(surface[word], ".!?…") && len(out) >= 3 {
			break // a thought's end
		}
	}
	if len(out) == 0 {
		return ""
	}
	s := strings.Join(out, " ")
	if !strings.HasSuffix(prefix, " ") && !completed {
		s = " " + s // after a whole word; a completed word joins on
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
