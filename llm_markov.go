// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"sync"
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
		workYield() // training is long on a long script; in the browser it froze the page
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

// markovTable is a trained chain: successors[context][word] =
// count for contexts of 1..5 words (a sequence's start is the
// context "", sentence beginnings), surface the word as first
// written, total the words learned from.
type markovTable struct {
	succ    map[string]map[string]int
	surface map[string]string
	total   int
}

// The last trained table, cached by (seed, text, kind):
// rebuilding the order-5 table on every 400 ms pause made long
// scripts pay for the whole document each time the writer
// stopped typing. One entry is enough — the ghost asks about
// one document at a time — and the table is immutable once
// built, so handing it out under the lock is safe.
var markovTableCache = struct {
	sync.Mutex
	seed, text, kind string
	table            *markovTable
}{}

func markovTableFor(seed, text, kind string) *markovTable {
	markovTableCache.Lock()
	if markovTableCache.table != nil && markovTableCache.seed == seed &&
		markovTableCache.text == text && markovTableCache.kind == kind {
		table := markovTableCache.table
		markovTableCache.Unlock()
		return table
	}
	markovTableCache.Unlock()
	table := markovTrain(seed, text, kind) // outside the lock: it yields, and a second ask must not queue behind it
	markovTableCache.Lock()
	markovTableCache.seed, markovTableCache.text, markovTableCache.kind = seed, text, kind
	markovTableCache.table = table
	markovTableCache.Unlock()
	return table
}

func markovTrain(seed, text, kind string) *markovTable {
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
	const order = 5
	table := &markovTable{
		succ:    map[string]map[string]int{},
		surface: map[string]string{},
		total:   total,
	}
	add := func(ctx, word string) {
		if table.succ[ctx] == nil {
			table.succ[ctx] = map[string]int{}
		}
		table.succ[ctx][word]++
	}
	for _, seq := range seqs {
		workYield()
		for i, tok := range seq {
			if table.surface[tok.key] == "" {
				table.surface[tok.key] = tok.surface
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
	return table
}

// markovRemainder is what completing a half-written word adds:
// surface with its leading/trailing punctuation stripped (the
// writer typed neither), minus the part already written,
// matched rune by rune through case folding — İ folds to two
// runes, so slicing the surface by the partial's rune count
// both garbled and could panic. ok is false when the partial
// cuts inside a rune's folding, and the caller picks another
// word.
func markovRemainder(surface, partial string) (string, bool) {
	core := []rune(strings.Trim(surface, ".,!?;:\"'()[]{}<>«»“”‘’—–-…"))
	folded := ""
	for i, r := range core {
		if folded == partial {
			return string(core[i:]), true
		}
		folded += strings.ToLower(string(r))
		if !strings.HasPrefix(partial, folded) {
			return "", false
		}
	}
	if folded == partial {
		return "", true // the word is whole already; nothing to add
	}
	return "", false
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
	table := markovTableFor(seed, text, kind)
	if table.total < 12 {
		return ""
	}
	succ, surface := table.succ, table.surface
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
	atStart := true
	if len(pw) > 0 {
		atStart = pw[len(pw)-1].end
	} else if toks := markovTokens(context); len(toks) > 0 && partial == "" {
		atStart = toks[len(toks)-1].end
	}
	const order = 5
	var out []string
	score := func(cond []string, partial string) map[string]int {
		scores := map[string]int{}
		weight := 1
		for n := 0; n <= order && n <= len(cond); n++ {
			if n == 0 && !atStart {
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
	excluded := map[string]bool{}
	for len(out) < maxWords {
		scores := score(cond, partial)
		for word := range excluded {
			delete(scores, word)
		}
		word := pick(scores)
		if word == "" {
			break
		}
		if partial != "" {
			// only the rest of the half-written word is new
			rest, ok := markovRemainder(surface[word], partial)
			if !ok {
				excluded[word] = true
				continue
			}
			out = append(out, rest)
			partial, completed = "", true
		} else {
			out = append(out, surface[word])
		}
		cond = append(cond, word)
		atStart = strings.ContainsAny(surface[word], ".!?…")
		if atStart && len(out) >= 3 {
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
