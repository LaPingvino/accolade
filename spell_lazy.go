// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// Lazy spell-check (Joop, 2026-12-30: ":spell has a tendency to
// hang the system… it was simply a long spell run on the whole
// document. As it can only show one page full anyway, that
// probably demands a lazy loading approach" — yay Haskell).
//
// The scan is chunked by lines. What is on screen is scanned at
// once, synchronously and bounded; the rest is scanned in the
// background, chunk by chunk, and merged in. The list shows a
// page at a time and scans further only when asked for more;
// suggestions are computed for shown rows only and cached per
// word. The cache is keyed by the buffer's revision, never by
// hashing the text (that ran on every frame). Adding, ignoring
// or taking a suggestion patches the cache in place — no rescan
// (Joop: hang pressing a to add in :spell).

const (
	spellChunkLines = 120 // lines per scan chunk
	spellPageSize   = 50  // list rows shown at a time
)

// spellBackgroundNotify: a finished background chunk asks the
// owner to redraw. The tests turn it off (like
// llmAutoLookupModels): under Fyne's test driver the redraw runs
// inline on the scan goroutine, racing the editor still being
// constructed — 127 MB of races on CI where hunspell is
// installed (Agy, 0.43.2). The scan itself still runs; the
// tests read the cache directly.
var spellBackgroundNotify = true

// spellScanCache is one window's/terminal's scan state.
type spellScanCache struct {
	mu      sync.Mutex
	ignored map[string]bool
	version int // bumped to force a fresh setup (settings, language)

	// identity of the setup below; a change re-setups
	rev          uint64
	textLen      int
	lang         string
	markdown     bool
	setupVersion int
	ready        bool

	lines      []string
	lineStarts []int // rune offset of each line
	dict       *spellDict
	personal   map[string]bool
	exempt     map[string]bool
	states     []spellLineState
	chunks     [][]spellIssue
	scanned    []bool
	complete   bool
	scanning   bool
	gen        int
	notify     func() // owner's redraw, called via its UI turn
	suggest    map[string]spellSuggestEntry
}

// spellSuggestEntry is a cached suggestion list and the limit
// it was computed at, so a short list (few candidates) is not
// mistaken for a truncated one.
type spellSuggestEntry struct {
	words []string
	limit int
}

// spellEnsure makes the cache describe text at rev, setting up
// (split, exemptions, chunk table) when the identity changed.
// The viewport's lines [from, to] scan synchronously, before
// the background scan starts: a document of one chunk is then
// complete without a goroutine ever spawning, and the first
// underlines never wait on one. It reports whether a
// dictionary is there at all.
func (c *spellScanCache) spellEnsure(text string, rev uint64, markdown bool, docLang string, notify func(), from, to int) bool {
	if !spellEnabled() {
		return false
	}
	d := spellDictForDocument(docLang)
	if d == nil {
		return false
	}
	c.mu.Lock()
	if notify != nil {
		c.notify = notify
	}
	if c.ready && c.rev == rev && c.textLen == len(text) &&
		c.lang == d.Lang && c.markdown == markdown && c.setupVersion == c.version {
		c.mu.Unlock()
		return true
	}
	c.rev, c.textLen, c.lang, c.markdown = rev, len(text), d.Lang, markdown
	c.setupVersion = c.version
	c.dict = d
	c.lines = strings.Split(text, "\n")
	c.lineStarts = make([]int, len(c.lines))
	off := 0
	for i, l := range c.lines {
		c.lineStarts[i] = off
		off += len([]rune(l)) + 1
	}
	c.exempt = map[string]bool{}
	for name := range characterNamesLines(c.lines) {
		for _, part := range strings.Fields(name) {
			c.exempt[strings.ToLower(part)] = true
		}
	}
	for word := range c.ignored {
		c.exempt[word] = true
	}
	c.personal = loadPersonalDictCached()
	c.states = spellLineStates(c.lines, spellChunkLines, markdown)
	n := (len(c.lines) + spellChunkLines - 1) / spellChunkLines
	c.chunks = make([][]spellIssue, n)
	c.scanned = make([]bool, n)
	c.complete = n == 0
	c.ready = true
	c.gen++
	gen := c.gen
	c.mu.Unlock()
	c.spellScanRange(from, to) // the viewport, now, on this goroutine
	c.spellStartBackground(gen)
	return true
}

// spellScanChunk scans chunk i if not scanned yet (synchronous,
// bounded by the chunk). Safe from any goroutine.
func (c *spellScanCache) spellScanChunk(i int) {
	c.mu.Lock()
	if !c.ready || i < 0 || i >= len(c.chunks) || c.scanned[i] {
		c.mu.Unlock()
		return
	}
	gen, lines, st := c.gen, c.lines, c.states[i]
	d, personal, exempt, markdown := c.dict, c.personal, c.exempt, c.markdown
	c.mu.Unlock()
	from := i * spellChunkLines
	issues := spellScanLines(lines, from, min(from+spellChunkLines, len(lines)), st, d, personal, exempt, markdown)
	c.mu.Lock()
	if c.gen == gen && !c.scanned[i] {
		// a word added/ignored while this chunk scanned stays out
		kept := issues[:0]
		for _, is := range issues {
			if !c.exempt[strings.ToLower(is.Word)] && !c.personal[is.Word] && !c.personal[strings.ToLower(is.Word)] {
				kept = append(kept, is)
			}
		}
		c.chunks[i], c.scanned[i] = kept, true
		c.complete = true
		for _, s := range c.scanned {
			if !s {
				c.complete = false
				break
			}
		}
	}
	c.mu.Unlock()
}

// spellScanRange scans the chunks covering lines [from, to] now:
// the viewport's underlines, bounded.
func (c *spellScanCache) spellScanRange(from, to int) {
	if to < from {
		from, to = to, from
	}
	for i := max(from, 0) / spellChunkLines; i <= max(to, 0)/spellChunkLines; i++ {
		c.spellScanChunk(i)
	}
}

// spellStartBackground scans the remaining chunks off the UI
// goroutine, merging each in and asking for a redraw.
func (c *spellScanCache) spellStartBackground(gen int) {
	c.mu.Lock()
	if c.scanning || c.complete {
		c.mu.Unlock()
		return
	}
	c.scanning = true
	c.mu.Unlock()
	go func() {
		defer func() {
			c.mu.Lock()
			c.scanning = false
			again := c.ready && !c.complete && c.gen != gen
			next := c.gen
			c.mu.Unlock()
			if again { // the text moved on mid-scan: scan the new one
				c.spellStartBackground(next)
			}
		}()
		for i := 0; ; i++ {
			c.mu.Lock()
			if c.gen != gen || i >= len(c.chunks) {
				c.mu.Unlock()
				return
			}
			done := c.scanned[i]
			notify := c.notify
			c.mu.Unlock()
			if !done {
				c.spellScanChunk(i)
				workYield()
				if notify != nil && spellBackgroundNotify {
					notify()
				}
			}
		}
	}()
}

// spellKnown is every issue found so far, in document order.
func (c *spellScanCache) spellKnown() []spellIssue {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []spellIssue
	for i, chunk := range c.chunks {
		if c.scanned[i] {
			out = append(out, chunk...)
		}
	}
	return out
}

// spellKnownIn is the issues found so far on lines [from, to],
// with the line starts for offset spans.
func (c *spellScanCache) spellKnownIn(from, to int) ([]spellIssue, []int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []spellIssue
	for i, chunk := range c.chunks {
		if !c.scanned[i] {
			continue
		}
		for _, is := range chunk {
			if is.Line >= from && is.Line <= to {
				out = append(out, is)
			}
		}
	}
	return out, slices.Clone(c.lineStarts)
}

func (c *spellScanCache) spellComplete() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ready && c.complete
}

// spellPage returns up to spellPageSize issues starting after
// the first `skip` known ones, scanning further chunks (bounded
// by maxChunks) until the page fills or the document ends. It
// also reports whether more may exist beyond the page.
func (c *spellScanCache) spellPage(skip, maxChunks int) (page []spellIssue, more bool) {
	for scanned := 0; ; {
		known := c.spellKnown()
		if len(known) >= skip+spellPageSize {
			return known[skip : skip+spellPageSize], true
		}
		if c.spellComplete() || scanned >= maxChunks {
			if skip >= len(known) {
				return nil, !c.spellComplete()
			}
			return known[skip:], !c.spellComplete()
		}
		// scan the first unscanned chunk, then look again
		c.mu.Lock()
		next := -1
		for i, s := range c.scanned {
			if !s {
				next = i
				break
			}
		}
		c.mu.Unlock()
		if next < 0 {
			return known[min(skip, len(known)):], false
		}
		c.spellScanChunk(next)
		scanned++
	}
}

// spellSuggest is d.suggest through the per-word cache: shown
// rows only, each word once.
func (c *spellScanCache) spellSuggest(word string, limit int) []string {
	if limit < 1 {
		limit = 1
	}
	want := max(limit, 5) // at least the context menu's five
	c.mu.Lock()
	if c.suggest == nil {
		c.suggest = map[string]spellSuggestEntry{}
	}
	if got, ok := c.suggest[word]; ok && got.limit >= want {
		c.mu.Unlock()
		return got.words[:min(limit, len(got.words))]
	}
	d := c.dict
	c.mu.Unlock()
	if d == nil {
		return nil
	}
	// cache at least the context menu's five, so the list's
	// three never truncates it
	got := d.suggest(word, want)
	c.mu.Lock()
	c.suggest[word] = spellSuggestEntry{words: got, limit: want}
	c.mu.Unlock()
	return got[:min(limit, len(got))]
}

// spellRemoveWord drops every issue of word (added to the
// dictionary, or ignored) and exempts it from here on. No rescan.
func (c *spellScanCache) spellRemoveWord(word string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.spellRemoveWordLocked(word)
}

// spellIgnoreWord remembers word as ignored (across re-setups)
// and drops its issues, all under the lock: spellEnsure reads
// ignored under the same lock, and no caller touches the map.
func (c *spellScanCache) spellIgnoreWord(word string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ignored == nil {
		c.ignored = map[string]bool{}
	}
	c.ignored[strings.ToLower(word)] = true
	c.spellRemoveWordLocked(word)
}

func (c *spellScanCache) spellRemoveWordLocked(word string) {
	lower := strings.ToLower(word)
	// exempt is immutable per generation: background chunks read
	// it unlocked, so clone on write instead of mutating the map
	// they hold (concurrent map read/write is fatal in Go)
	exempt := maps.Clone(c.exempt)
	if exempt == nil {
		exempt = map[string]bool{}
	}
	exempt[lower] = true
	c.exempt = exempt
	for i, chunk := range c.chunks {
		kept := chunk[:0]
		for _, is := range chunk {
			if strings.ToLower(is.Word) != lower {
				kept = append(kept, is)
			}
		}
		c.chunks[i] = kept
	}
}

// spellPatchReplace records a taken suggestion in place: the
// issue goes, later issues on the line shift by the length
// change, and the cache identity follows the new revision, so
// the next draw does not re-setup or rescan.
func (c *spellScanCache) spellPatchReplace(is spellIssue, with string, rev uint64, textLen int) {
	delta := len([]rune(with)) - (is.End - is.Start)
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.ready || is.Line >= len(c.lines) {
		c.ready = false
		return
	}
	line := []rune(c.lines[is.Line])
	if is.Start < 0 || is.End > len(line) {
		c.ready = false
		return
	}
	lines := slices.Clone(c.lines) // a background chunk may hold the old slice
	lines[is.Line] = string(line[:is.Start]) + with + string(line[is.End:])
	c.lines = lines
	for i := is.Line + 1; i < len(c.lineStarts); i++ {
		c.lineStarts[i] += delta
	}
	if ci := is.Line / spellChunkLines; ci < len(c.chunks) {
		kept := c.chunks[ci][:0]
		for _, other := range c.chunks[ci] {
			if other.Line == is.Line && other.Start == is.Start && other.End == is.End {
				continue
			}
			if other.Line == is.Line && other.Start > is.Start {
				other.Start += delta
				other.End += delta
			}
			kept = append(kept, other)
		}
		c.chunks[ci] = kept
	}
	c.rev, c.textLen = rev, textLen
}

// spellInvalidate forces a fresh setup on next use (settings or
// language changed, dictionary downloaded).
func (c *spellScanCache) spellInvalidate() {
	c.mu.Lock()
	c.version++
	c.ready = false
	c.suggest = nil
	c.mu.Unlock()
}

// The personal dictionary, cached by file stamp: read once, not
// on every scan.
var personalDictCache = struct {
	sync.Mutex
	size  int64
	mod   time.Time
	words map[string]bool
}{size: -1}

func loadPersonalDictCached() map[string]bool {
	info, err := os.Stat(personalDictPath())
	personalDictCache.Lock()
	defer personalDictCache.Unlock()
	if err != nil {
		if personalDictCache.words == nil {
			personalDictCache.words = map[string]bool{}
		}
		return personalDictCache.words
	}
	if personalDictCache.words != nil && personalDictCache.size == info.Size() &&
		personalDictCache.mod.Equal(info.ModTime()) {
		return personalDictCache.words
	}
	words := loadPersonalDict()
	personalDictCache.size, personalDictCache.mod, personalDictCache.words =
		info.Size(), info.ModTime(), words
	return words
}

// spellWaitComplete is the tests': wait for the background scan.
func (c *spellScanCache) spellWaitComplete(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if c.spellComplete() {
			return true
		}
		time.Sleep(time.Millisecond)
	}
	return c.spellComplete()
}
