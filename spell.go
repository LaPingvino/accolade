// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Spell-check from dictionaries already on the machine — no
// bundled wordlists (their licences vary; the system's are the
// system's). Discovery: hunspell .dic files in the usual places
// (Linux /usr/share/hunspell, macOS ~/Library/Spelling and
// /Library/Spelling, LibreOffice's share), one per language
// (en_US.dic, pt_PT.dic, …). A .dic is a count then word/flags
// lines; flags (affixes) are not expanded in this slice, so a
// correctly affixed form may read as unknown — the personal
// dictionary and the document's own vocabulary (character names
// especially) are exempt, and suggestions come from the same
// lists. Combined with the Markov provider, the dictionary also
// completes half-written words from the start.

type spellDict struct {
	Lang   string
	words  map[string]bool
	sorted []string
}

// spellDictDirs are where hunspell dictionaries live, in order.
// A variable so the tests can point it at their own dictionaries.
var spellDictDirs = func() []string {
	home, _ := os.UserHomeDir()
	return []string{
		"/usr/share/hunspell",
		"/usr/local/share/hunspell",
		filepath.Join(home, "Library", "Spelling"),
		"/Library/Spelling",
		"/usr/lib/libreoffice/share/extensions/dict-en",
	}
}

// spellLanguages lists installed dictionary languages.
func spellLanguages() []string {
	seen := map[string]bool{}
	var langs []string
	for _, dir := range spellDictDirs() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".dic") {
				lang := strings.TrimSuffix(e.Name(), ".dic")
				if !seen[lang] {
					seen[lang] = true
					langs = append(langs, lang)
				}
			}
		}
	}
	sort.Strings(langs)
	return langs
}

// loadSpellDict reads lang's .dic from the first dir holding it.
func loadSpellDict(lang string) (*spellDict, error) {
	for _, dir := range spellDictDirs() {
		b, err := os.ReadFile(filepath.Join(dir, lang+".dic"))
		if err == nil {
			return parseSpellDict(lang, string(b)), nil
		}
	}
	return nil, os.ErrNotExist
}

// The dictionary cache: a .dic is read and parsed once, not on
// every ghost pause. Keyed by language, file, size and mtime, so
// an updated dictionary is picked up and an unchanged one is not
// re-read.
var spellCache = struct {
	sync.Mutex
	byLang map[string]spellCacheEntry
}{byLang: map[string]spellCacheEntry{}}

type spellCacheEntry struct {
	path string
	size int64
	mod  time.Time
	dict *spellDict
}

// cachedSpellDict is loadSpellDict through the cache.
func cachedSpellDict(lang string) (*spellDict, error) {
	for _, dir := range spellDictDirs() {
		path := filepath.Join(dir, lang+".dic")
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		spellCache.Lock()
		if e, ok := spellCache.byLang[lang]; ok && e.path == path &&
			e.size == info.Size() && e.mod.Equal(info.ModTime()) {
			spellCache.Unlock()
			return e.dict, nil
		}
		spellCache.Unlock()
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		d := parseSpellDict(lang, string(b))
		spellCache.Lock()
		spellCache.byLang[lang] = spellCacheEntry{path, info.Size(), info.ModTime(), d}
		spellCache.Unlock()
		return d, nil
	}
	return nil, os.ErrNotExist
}

// pickSpellLanguage chooses a dictionary language for preferred
// tags (the script's, then the interface's): an exact match, else
// the same base language (pt matches pt_PT, pt-PT matches pt_BR
// only when no pt_PT is there), else English, else the first
// installed. Alphabetical-first would hand a Portuguese script an
// Afrikaans dictionary on a multilingual machine.
func pickSpellLanguage(langs, preferred []string) string {
	base := func(tag string) string {
		tag = strings.ReplaceAll(tag, "-", "_")
		if i := strings.IndexByte(tag, '_'); i >= 0 {
			return strings.ToLower(tag[:i])
		}
		return strings.ToLower(tag)
	}
	for _, want := range preferred {
		want = strings.ReplaceAll(strings.TrimSpace(want), "-", "_")
		if want == "" {
			continue
		}
		for _, lang := range langs {
			if strings.EqualFold(lang, want) {
				return lang
			}
		}
		for _, lang := range langs {
			if base(lang) == base(want) {
				return lang
			}
		}
	}
	for _, lang := range langs {
		if base(lang) == "en" {
			return lang
		}
	}
	if len(langs) > 0 {
		return langs[0]
	}
	return ""
}

// spellDictFor is the cached dictionary matching the script and
// interface languages, nil when none is installed.
func spellDictFor() *spellDict {
	lang := pickSpellLanguage(spellLanguages(),
		[]string{GetSettings().GetString("script-language"), uiLanguage()})
	if lang == "" {
		return nil
	}
	d, err := cachedSpellDict(lang)
	if err != nil {
		return nil
	}
	return d
}

// parseSpellDict parses hunspell .dic content: optional count
// line, then word or word/flags per line.
func parseSpellDict(lang, content string) *spellDict {
	d := &spellDict{Lang: lang, words: map[string]bool{}}
	for i, line := range strings.Split(content, "\n") {
		w := strings.TrimSpace(line)
		if w == "" || (i == 0 && isAllDigits(w)) {
			continue
		}
		if j := strings.IndexByte(w, '/'); j >= 0 {
			w = w[:j]
		}
		d.words[w] = true
		d.words[strings.ToLower(w)] = true
	}
	for w := range d.words {
		d.sorted = append(d.sorted, w)
	}
	sort.Strings(d.sorted)
	return d
}

func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// check reports whether word is known: dictionary, personal, or
// the document's own vocabulary (names exempt by construction).
func (d *spellDict) check(word string, personal, docVocab map[string]bool) bool {
	if d == nil {
		return true // no dictionary installed: accuse nobody
	}
	w := strings.Trim(word, ".,;:!?()[]{}\"'“”‘’—-")
	if w == "" || isAllDigits(w) {
		return true
	}
	return d.words[w] || d.words[strings.ToLower(w)] ||
		personal[w] || personal[strings.ToLower(w)] ||
		docVocab[w] || docVocab[strings.ToLower(w)]
}

// complete offers full words for a half-written prefix: document
// vocabulary first (names, the script's own words), then the
// dictionary, alphabetical, at most limit.
func (d *spellDict) complete(prefix string, docVocab map[string]bool, limit int) []string {
	if limit <= 0 {
		limit = 8
	}
	p := strings.ToLower(prefix)
	var out []string
	var doc []string
	for w := range docVocab {
		if strings.HasPrefix(strings.ToLower(w), p) && strings.ToLower(w) != p {
			doc = append(doc, w)
		}
	}
	sort.Strings(doc)
	out = append(out, doc...)
	if d != nil {
		i := sort.SearchStrings(d.sorted, p)
		for ; i < len(d.sorted) && len(out) < limit; i++ {
			w := d.sorted[i]
			if !strings.HasPrefix(w, p) {
				break
			}
			if w != p && !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// docVocabulary is a document's words, for exemption/completion.
func docVocabulary(text string) map[string]bool {
	v := map[string]bool{}
	for _, w := range strings.Fields(text) {
		w = strings.Trim(w, ".,;:!?()[]{}\"'“”‘’—-")
		if w != "" {
			v[w] = true
		}
	}
	return v
}

// personalDictPath is the writer's own dictionary file.
func personalDictPath() string {
	return filepath.Join(getConfigDir(), "personal-dictionary.txt")
}

func loadPersonalDict() map[string]bool {
	b, err := os.ReadFile(personalDictPath())
	if err != nil {
		return map[string]bool{}
	}
	v := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		if w := strings.TrimSpace(line); w != "" {
			v[w] = true
		}
	}
	return v
}

func addPersonalWord(word string) error {
	if err := os.MkdirAll(getConfigDir(), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(personalDictPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(strings.TrimSpace(word) + "\n")
	return err
}
