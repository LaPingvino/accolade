// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"regexp"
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
// lines; the .aff beside it is expanded (parseSpellDictAff:
// suffix/prefix rules with their conditions, cross products
// where both allow), so cats and watched are known from cat/S
// and watch/D. The personal
// dictionary and the document's own vocabulary (character names
// especially) are exempt, and suggestions come from the same
// lists. Combined with the Markov fallback, the dictionary also
// completes half-written words from the start.

type spellDict struct {
	Lang   string
	words  map[string]bool
	sorted []string
	// byLen buckets the lowercase words by rune length, for
	// suggest: a 140,000-word dictionary scanned whole, with a
	// ToLower and two rune counts per word, locked the window
	// up for seconds per unknown word
	byLen map[int][]string
}

// finish sorts and buckets the words, once, at parse time.
func (d *spellDict) finish() *spellDict {
	for w := range d.words {
		d.sorted = append(d.sorted, w)
	}
	sort.Strings(d.sorted)
	d.byLen = map[int][]string{}
	for _, w := range d.sorted {
		if w == strings.ToLower(w) {
			n := len([]rune(w))
			d.byLen[n] = append(d.byLen[n], w)
		}
	}
	return d
}

// spellDictDirs are where hunspell dictionaries live, in order.
// A variable so the tests can point it at their own dictionaries.
var spellDictDirs = func() []string {
	home, _ := os.UserHomeDir()
	return []string{
		filepath.Join(getConfigDir(), "dictionaries"), // downloaded (spell_download.go); in the browser, browser storage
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

// loadSpellDict reads lang's .dic (and .aff beside it) from the
// first dir holding it.
func loadSpellDict(lang string) (*spellDict, error) {
	for _, dir := range spellDictDirs() {
		b, err := os.ReadFile(filepath.Join(dir, lang+".dic"))
		if err == nil {
			aff, _ := os.ReadFile(filepath.Join(dir, lang+".aff"))
			return parseSpellDictAff(lang, string(b), string(aff)), nil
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
		aff, _ := os.ReadFile(filepath.Join(dir, lang+".aff"))
		d := parseSpellDictAff(lang, string(b), string(aff))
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
	return d.finish()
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

// ---- affix expansion, scanning, suggestions (spell UI) ----

type affixRule struct {
	strip, add string
	cond       *regexp.Regexp
}

type affixClass struct {
	cross bool
	rules []affixRule
}

// parseAffix reads hunspell .aff SFX/PFX rules. FLAG long/num are
// honoured in flag splitting; conditions are hunspell's (a regex
// over the word's end for suffixes, its start for prefixes).
func parseAffix(content string) (sfx, pfx map[string]*affixClass, flagMode string) {
	sfx, pfx = map[string]*affixClass{}, map[string]*affixClass{}
	for _, line := range strings.Split(content, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case "FLAG":
			flagMode = f[1]
		case "SFX", "PFX":
			if len(f) < 4 {
				continue
			}
			m := sfx
			if f[0] == "PFX" {
				m = pfx
			}
			if len(f) == 4 { // header: SFX flag Y|N count
				m[f[1]] = &affixClass{cross: f[2] == "Y"}
				continue
			}
			// rule: SFX flag strip add condition [morph...]
			c := m[f[1]]
			if c == nil {
				c = &affixClass{cross: true}
				m[f[1]] = c
			}
			strip, add := f[2], f[3]
			if i := strings.IndexByte(add, '/'); i >= 0 {
				add = add[:i] // continuation flags: not expanded further
			}
			if strip == "0" {
				strip = ""
			}
			if add == "0" {
				add = ""
			}
			cond := f[4]
			var re *regexp.Regexp
			if cond != "." {
				pat := cond
				if f[0] == "SFX" {
					pat = "(?:" + cond + ")$"
				} else {
					pat = "^(?:" + cond + ")"
				}
				re, _ = regexp.Compile(pat)
			}
			c.rules = append(c.rules, affixRule{strip, add, re})
		}
	}
	return sfx, pfx, flagMode
}

func splitFlags(flags, mode string) []string {
	switch mode {
	case "long":
		var out []string
		r := []rune(flags)
		for i := 0; i+1 < len(r); i += 2 {
			out = append(out, string(r[i:i+2]))
		}
		return out
	case "num":
		return strings.Split(flags, ",")
	default:
		var out []string
		for _, r := range flags {
			out = append(out, string(r))
		}
		return out
	}
}

func applyAffix(word string, r affixRule, suffix bool) (string, bool) {
	if r.cond != nil && !r.cond.MatchString(word) {
		return "", false
	}
	if suffix {
		if r.strip != "" && !strings.HasSuffix(word, r.strip) {
			return "", false
		}
		return strings.TrimSuffix(word, r.strip) + r.add, true
	}
	if r.strip != "" && !strings.HasPrefix(word, r.strip) {
		return "", false
	}
	return r.add + strings.TrimPrefix(word, r.strip), true
}

// parseSpellDictAff is parseSpellDict with the .aff expanded:
// each entry's suffix and prefix forms, and their cross product
// where both classes allow it. Capped, so a huge dictionary
// cannot stall the editor.
func parseSpellDictAff(lang, dic, aff string) *spellDict {
	if strings.TrimSpace(aff) == "" {
		return parseSpellDict(lang, dic)
	}
	sfx, pfx, mode := parseAffix(aff)
	d := &spellDict{Lang: lang, words: map[string]bool{}}
	add := func(w string) {
		if len(d.words) < 2_000_000 {
			d.words[w] = true
			d.words[strings.ToLower(w)] = true
		}
	}
	for i, line := range strings.Split(dic, "\n") {
		w := strings.TrimSpace(line)
		if w == "" || (i == 0 && isAllDigits(w)) {
			continue
		}
		word, flags := w, ""
		if j := strings.IndexByte(w, '/'); j >= 0 {
			word, flags = w[:j], w[j+1:]
		}
		add(word)
		var suffixed []string
		for _, fl := range splitFlags(flags, mode) {
			if c := sfx[fl]; c != nil {
				for _, r := range c.rules {
					if form, ok := applyAffix(word, r, true); ok {
						add(form)
						if c.cross {
							suffixed = append(suffixed, form)
						}
					}
				}
			}
		}
		for _, fl := range splitFlags(flags, mode) {
			if c := pfx[fl]; c != nil {
				for _, r := range c.rules {
					if form, ok := applyAffix(word, r, false); ok {
						add(form)
						if c.cross {
							for _, s := range suffixed {
								if both, ok := applyAffix(s, r, false); ok {
									add(both)
								}
							}
						}
					}
				}
			}
		}
	}
	return d.finish()
}

// spellIssue is one unknown word: its line, its rune range in
// that line, and the word as written.
type spellIssue struct {
	Line, Start, End int
	Word             string
}

// spellGroup is one misspelling and how often the scanned part has
// it: the list groups them, so a word misread the same way all
// through (an OCR script's dalias for dallas) is fixed at once,
// not place by place.
type spellGroup struct {
	word  string
	count int
	first spellIssue
}

// spellGroups groups issues by their word (any case), in the order
// first seen.
func spellGroups(issues []spellIssue) []spellGroup {
	var out []spellGroup
	at := map[string]int{}
	for _, is := range issues {
		k := strings.ToLower(is.Word)
		if i, ok := at[k]; ok {
			out[i].count++
			continue
		}
		at[k] = len(out)
		out = append(out, spellGroup{word: is.Word, count: 1, first: is})
	}
	return out
}

// spellWordEdits are the places word stands as a word (any case) in
// the document's own text, each to become with in its own case:
// fixing a grouped misspelling everywhere at once, beyond the part
// scanned so far. Everywhere is bounded, though: the body (before
// the Source/Adaptation/Characters/Notes tail blocks), skipping the
// source links ([[from: …]], whose quotes must keep finding their
// passage), plus the prose metadata that belongs with the text —
// a title page's Title/Logline/Notes values, front matter's
// title/subtitle/description/summary values. Attribution and
// identifiers (Author, Credit, Contact, Copyright, Draft date,
// Picture, Source; lang, author, slug, tags, dates) are not the
// script's words to respell, and neither are the tail blocks.
// titleKey reads a title-page key as its standard key (the dialect's,
// so a localised Title converts too); nil reads keys as written.
func spellWordEdits(text string, markdown bool, titleKey func(string) string, word, with string) []lineEdit {
	rs, want := []rune(text), []rune(strings.ToUpper(word))
	if len(want) == 0 {
		return nil
	}
	var endRunes int
	if markdown {
		endRunes = len([]rune(text[:markdownEndByte(text)]))
	} else {
		endRunes = bodyEnd(text)
	}
	body := rs[:endRunes]
	var from int
	if markdown {
		from = frontMatterRunes(body)
	} else {
		from = titleRunes(body)
	}
	ranges := proseMetadataRanges(text, markdown, titleKey, from)
	ranges = append(ranges, [2]int{from, endRunes})
	skip := leftAlone(body)
	var out []lineEdit
	for _, r := range ranges {
		for i := r[0]; i+len(want) <= r[1]; i++ {
			if end, ok := skip[i]; ok { // a source link's: past it
				i = end - 1
				continue
			}
			if i > 0 && isWordRune(rs[i-1]) {
				continue
			}
			if !sameUpper(rs[i:i+len(want)], want) {
				continue
			}
			j := i + len(want)
			if j < len(rs) && isWordRune(rs[j]) {
				continue
			}
			out = append(out, lineEdit{i, j, casedLike(string(rs[i:j]), with)})
			i = j - 1
		}
	}
	slices.SortFunc(out, func(a, b lineEdit) int { return a.start - b.start })
	return out
}

// proseMetadataRanges are the value stretches (runes) of the prose
// metadata before from: the fields that are authored text belonging
// with the document, never their keys, and never the attribution or
// identifier fields beside them. Continuation lines of a prose field
// count with it.
func proseMetadataRanges(text string, markdown bool, titleKey func(string) string, from int) [][2]int {
	if from <= 0 {
		return nil
	}
	prose := map[string]bool{"title": true, "logline": true, "notes": true}
	if markdown {
		prose = map[string]bool{"title": true, "subtitle": true, "description": true, "summary": true}
	}
	lines := strings.Split(text, "\n")
	end := titlePageEnd(lines)
	if markdown {
		end = 0
		if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
			for end = 1; end < len(lines); end++ {
				if t := strings.TrimSpace(lines[end]); t == "---" || t == "..." {
					break
				}
			}
		}
	}
	var out [][2]int
	current := false // the field being read is prose
	off := 0         // runes before this line
	for i, line := range lines {
		if i >= end || off >= from {
			break
		}
		lineEnd := off + len([]rune(line))
		trimmed := strings.TrimSpace(line)
		indented := strings.HasPrefix(line, "   ") || strings.HasPrefix(line, "\t") ||
			markdown && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t"))
		switch {
		case trimmed == "" || markdown && i == 0:
			// blank, or front matter's opening ---: the field stands
		case indented && !markdown:
			if current {
				out = append(out, [2]int{off, lineEnd})
			}
		default:
			key, _, ok := strings.Cut(trimmed, ":")
			key = strings.Trim(strings.TrimSpace(key), `"'`)
			if !markdown && titleKey != nil {
				key = titleKey(key)
			}
			isKey := ok && key != "" && !strings.ContainsAny(key, "\t#[]{}") &&
				(!markdown && isTitleField(line, lines, i) || markdown && !strings.Contains(key, " "))
			if isKey {
				current = prose[strings.ToLower(key)]
				if current {
					colon := strings.Index(line, ":")
					out = append(out, [2]int{off + len([]rune(line[:colon+1])), lineEnd})
				}
			} else if current && (indented || strings.HasPrefix(trimmed, "- ")) {
				// a prose field's continuation (a block scalar, a list)
				out = append(out, [2]int{off, lineEnd})
			} else {
				current = false
			}
		}
		off = lineEnd + 1
	}
	return out
}

// spellExempt are screenplay words no dictionary owes us.
var spellExempt = map[string]bool{
	"int": true, "ext": true, "est": true, "vo": true, "os": true,
	"contd": true, "cont'd": true, "prelap": true, "intercut": true,
}

// spellScan finds unknown words in text. Character names (and
// their parts), personal and ignored words are exempt; sluglines,
// cues, transitions and the title page are not accused (their
// words are places and names). Markdown code/front matter is
// left to the caller's line filter via markdown=true basics:
// fenced code and front matter skipped.
func spellScan(text string, d *spellDict, personal, exempt map[string]bool, markdown bool) []spellIssue {
	lines := strings.Split(text, "\n")
	return spellScanLines(lines, 0, len(lines), spellLineState{front: markdown && len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"}, d, personal, exempt, markdown)
}

// spellLineState is the markdown fence/front-matter state at a
// line, so a chunk can be scanned on its own (spell_lazy.go).
type spellLineState struct{ fence, front bool }

// spellLineStates gives the state at each chunk start in one
// cheap pass over line prefixes — no words are read.
func spellLineStates(lines []string, chunk int, markdown bool) []spellLineState {
	n := (len(lines) + chunk - 1) / chunk
	states := make([]spellLineState, max(n, 1))
	st := spellLineState{front: markdown && len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"}
	for li, line := range lines {
		if li%chunk == 0 {
			states[li/chunk] = st
		}
		if !markdown {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			st.fence = !st.fence
		}
		if st.front && li > 0 && (trimmed == "---" || trimmed == "...") {
			st.front = false
		}
	}
	return states
}

// spellScanLines scans lines[from:to] only: the lazy scan's unit.
func spellScanLines(lines []string, from, to int, st spellLineState, d *spellDict, personal, exempt map[string]bool, markdown bool) []spellIssue {
	if d == nil {
		return nil
	}
	var issues []spellIssue
	inFence, inFront := st.fence, st.front
	for li := from; li < to && li < len(lines); li++ {
		workYield() // a chunk is long in the browser; the page draws between lines
		line := lines[li]
		trimmed := strings.TrimSpace(line)
		if markdown {
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inFence = !inFence
				continue
			}
			if inFront {
				if li > 0 && (trimmed == "---" || trimmed == "...") {
					inFront = false
				}
				continue
			}
			if inFence {
				continue
			}
		} else {
			if isSceneHeadingIn(trimmed, nil) || isTransition(trimmed) ||
				isCharacterCue(trimmed) || strings.HasPrefix(trimmed, "@") ||
				strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "=") {
				continue
			}
		}
		runes := []rune(line)
		for i := 0; i < len(runes); {
			if !isSpellLetter(runes[i]) {
				i++
				continue
			}
			j := i
			for j < len(runes) && (isSpellLetter(runes[j]) ||
				((runes[j] == '\'' || runes[j] == '’' || runes[j] == '-') && j+1 < len(runes) && isSpellLetter(runes[j+1]))) {
				j++
			}
			word := string(runes[i:j])
			lower := strings.ToLower(word)
			known := d.words[word] || d.words[lower] ||
				personal[word] || personal[lower] ||
				exempt[word] || exempt[lower] || spellExempt[lower] ||
				len([]rune(word)) < 3 || isAllCapsWord(word)
			if !known {
				// hyphenated/apostrophe parts known separately
				known = true
				for _, part := range strings.FieldsFunc(lower, func(r rune) bool {
					return r == '-' || r == '\'' || r == '’'
				}) {
					if len([]rune(part)) >= 3 && !d.words[part] && !personal[part] && !exempt[part] {
						known = false
					}
				}
			}
			if !known {
				issues = append(issues, spellIssue{li, i, j, word})
			}
			i = j
		}
	}
	return issues
}

func isSpellLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
		(r >= 0xC0 && r <= 0x24F) || (r >= 0x370 && r <= 0x52F) ||
		(r >= 0x1E00 && r <= 0x1EFF)
}

func isAllCapsWord(w string) bool {
	has := false
	for _, r := range w {
		if isSpellLetter(r) {
			has = true
			if strings.ToLower(string(r)) == string(r) && strings.ToUpper(string(r)) != string(r) {
				return false
			}
		}
	}
	return has
}

// suggest offers corrections for word: dictionary words within
// edit distance 2 (1 for short words), nearest first, case kept.
func (d *spellDict) suggest(word string, limit int) []string {
	if d == nil || limit <= 0 {
		return nil
	}
	lower := strings.ToLower(word)
	maxDist := 2
	if len([]rune(lower)) <= 4 {
		maxDist = 1
	}
	type cand struct {
		w    string
		dist int
	}
	var cands []cand
	ra := []rune(lower)
	n := len(ra)
	for length := n - maxDist; length <= n+maxDist; length++ {
		for _, w := range d.byLen[length] {
			if dist := boundedEditDistance(ra, w, maxDist); dist <= maxDist && dist > 0 {
				cands = append(cands, cand{w, dist})
			}
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].dist != cands[j].dist {
			return cands[i].dist < cands[j].dist
		}
		return cands[i].w < cands[j].w
	})
	var out []string
	for _, c := range cands {
		w := c.w
		if word != lower && len(word) > 0 {
			r := []rune(w)
			r[0] = []rune(strings.ToUpper(string(r[0])))[0]
			w = string(r)
		}
		out = append(out, w)
		if len(out) >= limit {
			break
		}
	}
	return out
}

// boundedEditDistance is editDistance with a ceiling: it gives
// up (returning more than max) as soon as a whole row is past
// it, and allocates nothing per candidate — suggestions over a
// big dictionary stay instant instead of locking the window.
func boundedEditDistance(ra []rune, b string, max int) int {
	rb := []rune(b)
	if abs(len(ra)-len(rb)) > max {
		return max + 1
	}
	var prev, cur [64]int
	if len(rb) >= len(prev) {
		return editDistance(string(ra), b)
	}
	for j := 0; j <= len(rb); j++ {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		rowMin := cur[0]
		for j := 1; j <= len(rb); j++ {
			cost := 0
			if ra[i-1] != rb[j-1] {
				cost = 1
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			rowMin = min(rowMin, cur[j])
		}
		if rowMin > max {
			return max + 1
		}
		copy(prev[:], cur[:len(rb)+1])
	}
	return prev[len(rb)]
}
