// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"strings"
	"sync"
	"time"
)

// A local seed file for the Markov fallback: the writer's own
// text, Markdown or Fountain file (a book of writing prompts, a
// source book, their own earlier work) preseeds the chain, so
// suggestions carry that voice from the first line, and its
// sections double as writing prompts. The file stays on this
// machine, is read only when ghost text asks, and is never sent
// anywhere — the Markov fallback has no network at all. No seed
// ships with Accolade: a bundled corpus would need a licence
// clean for every language, so the box starts empty and the
// writer imports their own.

const llmSeedPref = "llm-markov-seed"

// llmSeedText reads the seed file named in the settings, capped
// so a whole library cannot stall a suggestion. "" when none is
// set or it cannot be read (ghost text stays silent about it;
// the settings show the path).
func llmSeedText() string {
	path := strings.TrimSpace(GetSettings().GetString(llmSeedPref))
	if path == "" {
		return ""
	}
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	// cached by path, size and mtime: ghost text asks on every
	// pause, and a whole source book is not re-read for each one;
	// editing the seed file is picked up by its mtime
	seedCache.Lock()
	if seedCache.path == path && seedCache.size == info.Size() &&
		seedCache.mod.Equal(info.ModTime()) {
		text := seedCache.text
		seedCache.Unlock()
		return text
	}
	seedCache.Unlock()
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	const capBytes = 2 << 20
	if len(b) > capBytes {
		b = b[:capBytes]
	}
	text := string(b)
	seedCache.Lock()
	seedCache.path, seedCache.size, seedCache.mod, seedCache.text =
		path, info.Size(), info.ModTime(), text
	seedCache.Unlock()
	return text
}

var seedCache struct {
	sync.Mutex
	path string
	size int64
	mod  time.Time
	text string
}

// llmSeedPrompt is one section of a seed file: its heading and
// the text under it, as a writing prompt.
type llmSeedPrompt struct {
	Title string
	Text  string
}

// llmSeedPrompts extracts a seed file's sections: Markdown
// headings (#, ##) and Fountain sections (#) start one; a file
// without headings is one prompt under its first line. Bounded,
// like everything the model side touches.
func llmSeedPrompts(seed string) []llmSeedPrompt {
	var out []llmSeedPrompt
	var cur *llmSeedPrompt
	flush := func() {
		if cur != nil && strings.TrimSpace(cur.Text) != "" {
			cur.Text = strings.TrimSpace(cur.Text)
			out = append(out, *cur)
		}
		cur = nil
	}
	for _, line := range strings.Split(seed, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			flush()
			cur = &llmSeedPrompt{Title: strings.TrimSpace(strings.TrimLeft(trimmed, "# "))}
			continue
		}
		if cur == nil {
			if trimmed == "" {
				continue
			}
			cur = &llmSeedPrompt{Title: trimmed}
			continue
		}
		if len(cur.Text) < 2000 {
			cur.Text += line + "\n"
		}
		if len(out) >= 50 {
			break
		}
	}
	flush()
	if len(out) > 50 {
		out = out[:50]
	}
	return out
}
