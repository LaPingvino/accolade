// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/LaPingvino/lexington/textfrag"

	"github.com/LaPingvino/lexington/fountain"

	"github.com/LaPingvino/inquire/cite"
	"github.com/LaPingvino/inquire/mdtext"
	"github.com/LaPingvino/inquire/model"
)

// A screenplay's source (docs/ADAPTATION.md, step 3): the story it is
// adapted from, in Markdown. Where it is kept: source_file.go.
//
// The source is read as passages: its paragraphs, headings, quotes, list
// items, each one thing to adapt. The script links a scene to a passage
// with an ordinary Fountain note,
//
//	[[from: "She opened the door to the…"]]
//
// holding the passage's first words. A link is found again by its text,
// not by a number or a line, so the draft can change around it.
//
// Statuses (step 4) attach to the same things: a passage is known by its
// words (passage.Words), and what the script does with it is the links
// that resolve to it (sourceModel.linked); "adapted" is linked, "cut on
// purpose" a mark keyed by the same first words.

// passage is a piece of the source to adapt.
type passage struct {
	Index    int
	Kind     model.Kind // Para, Heading, Quote, Item, Code, Table, Break
	Level    int        // a heading's
	Markdown string     // as shown
	Plain    string     // its text, without formatting
	Shown    string     // its text as its web page shows it, block by block (passageText; Plain's if the same)
	Words    []string   // Plain's words, normalised (normWords)
}

// linkable: a break (* * *) is no passage to adapt.
func (p passage) linkable() bool { return p.Kind != model.Break && len(p.Words) > 0 }

// passagesOf the source's Markdown (its front matter and notes left out):
// their text and words as their key reads them (source_key.go), their
// Markdown the model's.
func passagesOf(src string) []passage {
	body := markdownBody(src)
	ms := markdownOfKeys(body)
	var out []passage
	add := func(kind model.Kind, level int, text []*keyBlock, md string) {
		plain := strings.TrimSpace(passageText(text, false))
		vis := plain
		if keyShowsOtherwise(text) {
			vis = strings.TrimSpace(passageText(text, true))
		}
		if kind == model.Break {
			md, plain, vis = "* * *", "", ""
		}
		if vis == plain {
			vis = plain // the same string
		}
		out = append(out, passage{Index: len(out), Kind: kind, Level: level, Markdown: md, Plain: plain, Shown: vis, Words: textfrag.Words(plain)})
	}
	for _, b := range keyBlocks(body) {
		switch b.kind {
		case model.List: // each item is a passage
			for i, it := range b.children {
				add(model.Item, 0, it.children, ms.item(b, i))
			}
		case model.Quote:
			add(b.kind, 0, b.children, ms.block(b))
		default:
			add(b.kind, b.level, []*keyBlock{b}, ms.block(b))
		}
	}
	return out
}

// passageMarkdown finds a key block's Markdown: the model's block it is
// in, written again, else its own lines as written.
type passageMarkdown struct {
	src   string
	bs    []*model.Block          // the model's top-level blocks but its footnotes, in their order
	notes map[string]*model.Block // the footnotes, by label
}

func markdownOfKeys(body string) *passageMarkdown {
	m := &passageMarkdown{src: body, notes: map[string]*model.Block{}}
	for _, b := range storyBlocks(mdtext.Parse(body, mdtext.Options{}).Blocks) {
		switch {
		case b.Kind == model.Footnote:
			m.notes[b.Label] = b
		case b.Src.End > b.Src.Start:
			m.bs = append(m.bs, b)
		}
	}
	return m
}

// in is the model's block a key block is in, whole (-1: none such; a
// fenced div's blocks are each a passage of their own, its own lines).
func (m *passageMarkdown) in(k *keyBlock) int {
	if k.from < 0 {
		return -1
	}
	i, _ := slices.BinarySearchFunc(m.bs, k.from, func(b *model.Block, at int) int {
		switch {
		case b.Src.End <= at:
			return -1
		case b.Src.Start > at:
			return 1
		}
		return 0
	})
	end := k.from + len(strings.TrimRight(m.src[k.from:max(k.end, k.from)], " \t\r\n")) // (a code block's last line ends in its line break)
	if i >= len(m.bs) || m.bs[i].Src.Start > k.from || m.bs[i].Src.End < end || m.bs[i].Kind == model.Div {
		return -1
	}
	return i
}

// block is a top-level key block's Markdown.
func (m *passageMarkdown) block(k *keyBlock) string {
	if i := m.in(k); i >= 0 && m.bs[i].Kind == k.kind {
		return m.write([]*model.Block{m.bs[i]})
	}
	return m.raw(k)
}

// item is the Markdown of the ith item of a key list: its list with it
// alone, numbered as it is, its mark "-" or "1." (a dialogue's dash:
// storyPassages).
func (m *passageMarkdown) item(list *keyBlock, i int) string {
	if j := m.in(list); j >= 0 && m.bs[j].Kind == model.List && len(m.bs[j].Children) == len(list.children) {
		b := m.bs[j]
		one := *b
		one.Children = []*model.Block{b.Children[i]}
		one.Start = max(b.Start, 1) + i
		one.Marker, one.Loose = "", false
		return m.write([]*model.Block{&one})
	}
	return m.raw(list.children[i])
}

// write is blocks as portable Markdown, the notes they refer to after
// them.
func (m *passageMarkdown) write(bs []*model.Block) string {
	return strings.TrimSpace(mdtext.WriteWith(m.withNotes(bs), mdtext.WriteOptions{}))
}

// raw is a key block's Markdown as written, its lines whole.
func (m *passageMarkdown) raw(k *keyBlock) string {
	if k.from < 0 || k.end < k.from || k.end > len(m.src) {
		return ""
	}
	from := strings.LastIndexByte(m.src[:k.from], '\n') + 1
	return strings.TrimSpace(m.src[from:k.end])
}

// storyBlocks are a story's Markdown's blocks (markdown.Blocks, not a
// presentation's) as a story has them: a line ". . ." is a line of the
// story, a paragraph's hanging mark (a bibliography's entry,
// cite.EntryMark) not its text; a line break in a code span a space.
func storyBlocks(bs []*model.Block) []*model.Block {
	model.Walk(bs, func(b, _ *model.Block) bool {
		switch {
		case b.Kind == model.Pause:
			*b = model.Block{Kind: model.Para, Inlines: []model.Inline{model.T(". . .")}, Src: b.Src}
		case b.Kind == model.Para && len(b.Inlines) > 0 && b.Inlines[0].Kind == model.Text &&
			strings.HasPrefix(b.Inlines[0].Text, cite.EntryMark):
			b.Inlines[0].Text = strings.TrimPrefix(b.Inlines[0].Text, cite.EntryMark)
			if b.Inlines[0].Text == "" {
				b.Inlines = b.Inlines[1:]
			}
		}
		return true
	})
	model.WalkInlines(bs, func(in *model.Inline) {
		if in.Kind == model.CodeSpan {
			in.Text = strings.ReplaceAll(in.Text, "\n", " ")
		}
	})
	return bs
}

// withNotes are blocks and the footnotes they refer to, after them
// (notes in notes too), as their Markdown has them.
func (m *passageMarkdown) withNotes(bs []*model.Block) []*model.Block {
	if len(m.notes) == 0 {
		return bs
	}
	out := slices.Clip(bs)
	seen := map[string]bool{}
	refs := func(bs []*model.Block) []string {
		var labels []string
		model.WalkInlines(bs, func(in *model.Inline) {
			if in.Kind == model.NoteRef {
				labels = append(labels, in.Text)
			}
		})
		return labels
	}
	queue := refs(bs)
	for len(queue) > 0 {
		l := queue[0]
		queue = queue[1:]
		if n := m.notes[l]; n != nil && !seen[l] {
			seen[l] = true
			out = append(out, n)
			queue = append(queue, refs(n.Children)...)
		}
	}
	return out
}

// textWord is a word of a text as normWords reads it, and where it is
// in the text: runes [Start, End).
type textWord struct {
	Word       string
	Start, End int
}

// wordsAt are text's words (normWords) with their places in it.
func wordsAt(text string) []textWord {
	var out []textWord
	textfrag.ScanWords(text, func(w string, start, end int) { out = append(out, textWord{w, start, end}) })
	return out
}

// sourceLink is a [[from: …]] note in the script, or one directive of
// it (a note with several text= is as many links, at the same place).
type sourceLink struct {
	Start, End int // where the note is in the script (runes)
	Line       int
	Quote      string   // the words, as the pane quotes them
	Words      []string // its first words, normalised
	Ref        linkRef  // what it names
	Key        string   // Ref's rawKey (the new form's; key() for both)
}

// linkWords is the number of first words an old-form link (or cut
// entry) quotes, at least: enough to find a passage again. New links,
// in the Text Fragments form, are as short as find their passage alone (textfrag.go's fragmentFor).
const linkWords = 8

// parseLinks finds the source links in a script: not in a boneyard
// (/* … */) or the notes block at its end.
func parseLinks(text string) []sourceLink {
	_, _, notes := tailsOf(text)
	text = text[:notes]
	var links []sourceLink
	var refs []linkRef // room for each note's
	off := 0           // in runes, of the line
	inBoneyard := false
	for i, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if inBoneyard || strings.HasPrefix(t, "/*") {
			inBoneyard = !strings.Contains(strings.TrimPrefix(t, "/*"), "*/")
		} else {
			for at := 0; ; {
				s := strings.Index(line[at:], "[[")
				if s < 0 {
					break
				}
				s += at
				e := strings.Index(line[s:], "]]")
				if e < 0 {
					break
				}
				e += s + 2
				if refs = appendLinkRefs(refs[:0], line[s+2:e-2]); len(refs) > 0 {
					start := off + utf8.RuneCountInString(line[:s])
					for _, r := range refs {
						l := sourceLink{Start: start, End: start + utf8.RuneCountInString(line[s:e]), Line: i,
							Quote: r.shown(), Words: r.words(), Ref: r}
						if !r.Old {
							l.Key = r.rawKey()
						}
						links = append(links, l)
					}
				}
				at = e
			}
		}
		off += utf8.RuneCountInString(line) + 1
	}
	return links
}

// appendLinkRefs is dst with what a note's inside links to if it is a
// link: the new form's directives (textfrag.go), or the old form's quote.
func appendLinkRefs(dst []linkRef, inside string) []linkRef {
	if !fountain.IsSourceLink(inside) {
		return dst
	}
	if rest := strings.TrimSpace(inside)[5:]; isFragmentRef(rest) {
		return append(dst, fragmentRefs(rest)...)
	}
	if q, ok := linkQuote(inside); ok {
		return append(dst, linkRef{Old: true, Quote: q})
	}
	return dst
}

// linkQuote is the quoted words of a note's inside if it is a link,
// `from: "…"`: from its first quote to its last (a passage may open with
// dialogue, quotes of its own), with a closing ellipsis left out.
func linkQuote(inside string) (string, bool) {
	if !fountain.IsSourceLink(inside) {
		return "", false
	}
	t := strings.TrimSpace(strings.TrimSpace(inside)[5:])
	const quotes = `"“”„«»'‘’`
	if r := []rune(t); len(r) >= 2 && strings.ContainsRune(quotes, r[0]) && strings.ContainsRune(quotes, r[len(r)-1]) {
		t = string(r[1 : len(r)-1])
	}
	t = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(t), ".…"))
	return t, t != ""
}

// matchKind is how a link was found in the source.
type matchKind int

const (
	linkFound     matchKind = iota // its words open exactly one passage
	linkNear                       // one passage opens with nearly its words
	linkAmbiguous                  // more than one passage fits as well
	linkMissing                    // none does
)

// linkMatch is a link found in the source: its passages, from
// Passages[0] to Last, or for an ambiguous link those that fit.
type linkMatch struct {
	Kind     matchKind
	Passages []int
	Last     int // found: the last passage of its range
	// found: the word of its first passage it starts at, and the word of
	// its last it stops before (0: it runs to that passage's end); both 0
	// for whole passages (fragIndex's words: the passages as shown)
	From, To int
}

// srcSpan is a stretch of the source: from word From of passage First to
// before word To of passage Last (To 0: to Last's end). Whole passages
// have From and To 0.
type srcSpan struct{ First, From, Last, To int }

// wholeSpan is passages [i, j], whole.
func wholeSpan(i, j int) srcSpan { return srcSpan{First: i, Last: j} }

// whole reports whether the span is whole passages.
func (sp srcSpan) whole() bool { return sp.From == 0 && sp.To == 0 }

// span is what a found link names.
func (m linkMatch) span() srcSpan { return srcSpan{m.Passages[0], m.From, m.last(), m.To} }

// found reports whether the link has its one passage (or range).
func (m linkMatch) found() bool { return m.Kind == linkFound || m.Kind == linkNear }

// covers reports whether the link found passage p (in its range).
func (m linkMatch) covers(p int) bool { return m.found() && p >= m.Passages[0] && p <= m.last() }

// last is the last passage the link found (its only one if not a range).
func (m linkMatch) last() int { return max(m.Last, m.Passages[0]) }

// matchLink finds a link's passage. The rules:
//
//  1. The words are compared normalised (normWords: case, quotes,
//     punctuation and spacing do not count).
//  2. Exact: the passages that open with all the link's words. One is
//     the link's; more are ambiguous.
//  3. Near, only when none is exact and the link has at least 4 words:
//     the passage whose opening is fewest words away (a word added,
//     dropped or changed counts one), if that is at most a quarter of
//     the link's words (at least 1), and no other passage is as near.
//     A tie is ambiguous; nothing near enough is missing.
func matchLink(words []string, ps []passage) linkMatch {
	return matchIn(words, ps, nil, nil)
}

// matchIn is matchLink; with byFirst (the linkable passages by their
// first word) the exact ones are looked for only among those opening
// with the link's first word, and row is room for prefixDistance.
func matchIn(words []string, ps []passage, byFirst map[string][]int, row *[]int) linkMatch {
	if len(words) == 0 {
		return linkMatch{Kind: linkMissing}
	}
	var exact []int
	opens := func(p passage) bool {
		return p.linkable() && len(p.Words) >= len(words) && slices.Equal(p.Words[:len(words)], words)
	}
	if byFirst != nil {
		for _, i := range byFirst[words[0]] {
			if opens(ps[i]) {
				exact = append(exact, ps[i].Index)
			}
		}
	} else {
		for _, p := range ps {
			if opens(p) {
				exact = append(exact, p.Index)
			}
		}
	}
	switch {
	case len(exact) == 1:
		return linkMatch{Kind: linkFound, Passages: exact, Last: exact[0]}
	case len(exact) > 1:
		return linkMatch{Kind: linkAmbiguous, Passages: exact}
	case len(words) < 4:
		return linkMatch{Kind: linkMissing}
	}
	limit := max(1, len(words)/4)
	best, bestAt := limit+1, []int(nil)
	var scratch []int
	if row == nil {
		row = &scratch
	}
	for _, p := range ps { // a near one may differ in any word, the first too: all of them
		if !p.linkable() {
			continue
		}
		d := prefixDistanceIn(words, p.Words, limit, row)
		switch {
		case d > limit:
		case d < best:
			best, bestAt = d, []int{p.Index}
		case d == best:
			bestAt = append(bestAt, p.Index)
		}
	}
	switch {
	case len(bestAt) == 1:
		return linkMatch{Kind: linkNear, Passages: bestAt, Last: bestAt[0]}
	case len(bestAt) > 1:
		return linkMatch{Kind: linkAmbiguous, Passages: bestAt}
	}
	return linkMatch{Kind: linkMissing}
}

// linkMatcher matches links against one source's passages, and
// remembers what each link's words found: while the passages stay the
// same, a keystroke matches again only the link it changed (a near or
// missing link is compared with every passage, which is what took the
// time).
type linkMatcher struct {
	ps      []passage
	byFirst map[string][]int // the linkable passages, by their first word
	found   map[string]linkMatch
	row     []int
	mu      sync.Mutex // found and row
	fi      *fragIndex // the new form's (textfrag.go), when first needed
	fiOnce  sync.Once
}

// maxRemembered is how many links' matches a matcher keeps; past it, it
// starts again (typing a link makes a new one per letter).
const maxRemembered = 4096

func newLinkMatcher(ps []passage) *linkMatcher {
	lm := &linkMatcher{ps: ps, byFirst: map[string][]int{}, found: map[string]linkMatch{}}
	for i, p := range ps {
		if p.linkable() {
			lm.byFirst[p.Words[0]] = append(lm.byFirst[p.Words[0]], i)
		}
	}
	return lm
}

// match is matchLink(words, the matcher's passages). The match it gives
// is shared: not to be changed.
func (lm *linkMatcher) match(words []string) linkMatch {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	key := strings.Join(words, "\x00") // (the new form's keys have \x01 in them: textfrag.go)
	if mt, ok := lm.found[key]; ok {
		return mt
	}
	mt := matchIn(words, lm.ps, lm.byFirst, &lm.row)
	if len(lm.found) >= maxRemembered {
		clear(lm.found)
	}
	lm.found[key] = mt
	return mt
}

// prefixDistance is how many words a, edited, is from the nearest
// opening of b (b's first len(a) words, give or take): Levenshtein over
// words. Past limit it gives up and says limit+1.
func prefixDistance(a, b []string, limit int) int {
	return prefixDistanceIn(a, b, limit, nil)
}

// prefixDistanceIn is prefixDistance with row as room for its row. Only
// b's first len(a)+limit words can count: an opening longer than that
// is more than limit away.
func prefixDistanceIn(a, b []string, limit int, room *[]int) int {
	if len(b) > len(a)+limit {
		b = b[:len(a)+limit]
	}
	// row[j]: the distance from a[:i] to b[:j]
	var row []int
	if room != nil && cap(*room) >= len(b)+1 {
		row = (*room)[:len(b)+1]
	} else {
		row = make([]int, len(b)+1)
		if room != nil {
			*room = row
		}
	}
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := row[0]
		row[0] = i
		low := row[0]
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur := min(row[j]+1, row[j-1]+1, prev+cost)
			prev, row[j] = row[j], cur
			low = min(low, cur)
		}
		if low > limit {
			return limit + 1
		}
	}
	// an opening of b: any length, the rest of b does not count
	return min(slices.Min(row), limit+1)
}

// curlyQuotes are a quote's straight double quotes made curly, opening
// or closing by what is before them, so the quote can go between
// straight ones.
func curlyQuotes(quote string) string {
	var b strings.Builder
	prev := ' '
	for _, r := range quote {
		if r == '"' {
			if unicode.IsSpace(prev) || strings.ContainsRune("([—–-", prev) {
				r = '“'
			} else {
				r = '”'
			}
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}

// sceneSpan is a stretch of the script: a scene or section, from its
// heading to the next (lines [Line, End)); the first, from line 0, is
// what comes before any heading.
type sceneSpan struct {
	Line, End int
	Heading   string
}

// sceneSpans parts the script at its scene headings and sections.
func sceneSpans(text string, starts []string) []sceneSpan {
	lines := strings.Count(text, "\n") + 1
	spans := []sceneSpan{{Line: 0, End: lines}}
	for _, it := range outlineOf(text, starts) {
		last := &spans[len(spans)-1]
		if it.Line == last.Line { // the script opens with a heading
			last.Heading = it.Text
			continue
		}
		last.End = it.Line
		spans = append(spans, sceneSpan{Line: it.Line, End: lines, Heading: it.Text})
	}
	return spans
}

// spanAt is the span a line is in.
func spanAt(spans []sceneSpan, line int) sceneSpan {
	for _, s := range spans {
		if line >= s.Line && line < s.End {
			return s
		}
	}
	return spans[len(spans)-1]
}

// sourceModel is a script read against its source: the passages, the
// links and what each found.
type sourceModel struct {
	passages []passage
	links    []sourceLink
	matches  []linkMatch // the links'
	spans    []sceneSpan
	guessEnd map[int]int // by span line, the last passage a scene with no link is guessed to adapt (linkup.go)
}

func newSourceModel(ps []passage, script string, starts []string) *sourceModel {
	return newSourceModelWith(newLinkMatcher(ps), script, starts)
}

// newSourceModelWith is newSourceModel with lm's passages, the links
// matched through it (what it found for earlier models is kept).
func newSourceModelWith(lm *linkMatcher, script string, starts []string) *sourceModel {
	ps := lm.ps
	m := &sourceModel{passages: ps, links: parseLinks(script), spans: sceneSpans(script, starts)}
	for _, l := range m.links {
		if l.Ref.Old { // its words read already
			m.matches = append(m.matches, lm.match(l.Words))
		} else {
			m.matches = append(m.matches, lm.matchRef(l.Ref))
		}
	}
	return m
}

// inSpan are the links (their indexes) in the span a line is in.
func (m *sourceModel) inSpan(line int) []int {
	s := spanAt(m.spans, line)
	var out []int
	for i, l := range m.links {
		if l.Line >= s.Line && l.Line < s.End {
			out = append(out, i)
		}
	}
	return out
}

// linked are the spans (their first lines, in order) with a link that
// found passage p.
func (m *sourceModel) linked(p int) []int {
	var lines []int
	for i, l := range m.links {
		if m.matches[i].covers(p) {
			if s := spanAt(m.spans, l.Line).Line; !slices.Contains(lines, s) {
				lines = append(lines, s)
			}
		}
	}
	slices.Sort(lines)
	return lines
}

// warnedWhere is where the links that warn are (ambiguous or not
// found): " (in INT. HOUSE - NIGHT, …)", the first scenes, "" if none.
func (m *sourceModel) warnedWhere() string {
	var at []string
	more := 0
	for i, mt := range m.matches {
		if mt.found() {
			continue
		}
		h := spanAt(m.spans, m.links[i].Line).Heading
		if h == "" {
			h = T("before the first scene")
		}
		switch {
		case slices.Contains(at, h):
		case len(at) < 3:
			at = append(at, h)
		default:
			more++
		}
	}
	if len(at) == 0 {
		return ""
	}
	s := " (in " + strings.Join(at, ", ")
	if more > 0 {
		s += T(" and %d more", more)
	}
	return s + ")"
}

// count is how many links matched so.
func (m *sourceModel) count(kind matchKind) int {
	n := 0
	for _, mt := range m.matches {
		if mt.Kind == kind {
			n++
		}
	}
	return n
}

// insertLink is the script with the note put in at the cursor (runes):
// on an empty line, the note is that line (a blank line kept around it);
// at the end of a line of text, after it on the same line (an inline
// note, which keeps dialogue together); after a heading, section or
// transition, as a line of its own below it. It returns the edit: where,
// what goes there, and the cursor after.
func insertLink(text string, cursor int, note string, starts []string) (at int, insert string, after int) {
	r := []rune(text)
	start, end := lineBounds(r, cursor)
	line := strings.TrimSpace(string(r[start:end]))
	blank := func(i int) bool { // is line-bounded rune offset i on a blank line (or out)?
		if i < 0 || i > len(r) {
			return true
		}
		s, e := lineBounds(r, i)
		return strings.TrimSpace(string(r[s:e])) == ""
	}
	switch {
	case line == "":
		insert = note
		if start > 0 && !blank(start-1) {
			insert = "\n" + insert
		}
		if end < len(r) && !blank(end+1) {
			insert += "\n"
		}
		return start, insert, start + len([]rune(strings.TrimRight(insert, "\n")))
	case strings.HasPrefix(line, "#") || strings.HasPrefix(line, ".") || isSceneHeadingIn(line, starts) ||
		strings.HasSuffix(line, "TO:") || strings.HasPrefix(line, ">") || strings.HasPrefix(line, "="):
		insert = "\n\n" + note
		if end < len(r) && !blank(end+1) {
			insert += "\n"
		}
		return end, insert, end + len([]rune(strings.TrimRight(insert, "\n")))
	}
	insert = " " + note
	return end, insert, end + len([]rune(insert))
}

// sourceHeading is a heading of the source, and the link to its
// chapter: from the heading to the next one at its level or above.
type sourceHeading struct {
	Level int
	Text  string
	Link  string // [[from: …]], to go on the section's heading
	First int    // its chapter's passages, [First, Last] (the heading's own first)
	Last  int
}

// sourceHeadings are the source's headings, as passages.
func sourceHeadings(ps []passage) []sourceHeading {
	var out []sourceHeading
	var lm *linkMatcher
	for i, p := range ps {
		if p.Kind != model.Heading || p.Plain == "" {
			continue
		}
		j := i
		for j+1 < len(ps) && !(ps[j+1].Kind == model.Heading && max(ps[j+1].Level, 1) <= max(p.Level, 1)) {
			j++
		}
		if lm == nil {
			lm = matcherFor(ps)
		}
		note, unique := linkNoteFor(lm, wholeSpan(i, j))
		if !unique { // its words are elsewhere too, alike: no link rather than a wrong one (select it and Link by hand)
			note = ""
		}
		out = append(out, sourceHeading{Level: max(p.Level, 1), Text: p.Plain, Link: note, First: i, Last: j})
	}
	return out
}

// line is the heading as a section of the script, its link on it.
func (h sourceHeading) line() string {
	return strings.TrimSpace(strings.Repeat("#", h.Level) + " " + h.Text + " " + h.Link)
}

// sectionEdit is a piece of text to put in the script, at a rune offset.
type sectionEdit struct {
	At   int
	Text string
}

// sectionsFromSource carries the source's headings over to the script as
// Fountain sections (# Part, ## Chapter 3), at the same levels, without
// those already there (the same words, at any level; each section in the
// script stands for one heading). Never in or before the title page
// (Joop: "It should insert in a meaningful way, mostly past the current
// text or possibly interleaving where that makes more sense"):
//
//   - a heading some scene's link falls under (m: the script's links, nil
//     for none) goes before the first such scene, in the script's order;
//   - one already there stays where it is;
//   - a missing one with neither goes before the next heading placed (in
//     the source's order), after the ones before it;
//   - what is left at the end goes after the script's text (before the
//     notes and other blocks at its end).
//
// The edits are in order, last first, to make one by one.
func sectionsFromSource(text string, starts []string, hs []sourceHeading, m *sourceModel) []sectionEdit {
	lines := strings.Split(text, "\n")
	body := text[:bodyEndByte(text)]
	var sections []outlineItem
	var scenes []outlineItem
	for _, it := range outlineOf(body, starts) {
		if it.Scene {
			scenes = append(scenes, it)
		} else {
			sections = append(sections, it)
		}
	}
	// where each heading is in the script (-1: not there)
	at := make([]int, len(hs))
	used := map[int]bool{} // sections taken
	for i, h := range hs {
		at[i] = -1
		key := strings.Join(textfrag.Words(h.Text), " ")
		for j, s := range sections {
			if !used[j] && strings.Join(textfrag.Words(s.Text), " ") == key {
				used[j], at[i] = true, s.Line
				break
			}
		}
	}
	// each scene's first passage linked, in the script's order
	var sceneAt []int
	if m != nil {
		spans := sceneSpans(text, starts)
		for _, sc := range scenes {
			first := -1
			for k, l := range m.links {
				if mt := m.matches[k]; mt.found() && spanAt(spans, l.Line).Line == sc.Line && (first < 0 || mt.Passages[0] < first) {
					first = mt.Passages[0]
				}
			}
			sceneAt = append(sceneAt, first)
		}
	}
	tp := titlePageEnd(lines)
	// where a missing heading goes: before line pos (-1: not known yet)
	pos := make([]int, len(hs))
	for i, h := range hs {
		pos[i] = -1
		if at[i] >= 0 {
			continue
		}
		for k, sc := range scenes {
			if k < len(sceneAt) && sceneAt[k] >= h.First && sceneAt[k] <= h.Last && sc.Line >= tp {
				pos[i] = sc.Line
				break
			}
		}
	}
	// the rest: before the next one placed, else at the end
	end := len(lines) // the end, as a line: appended
	next := end
	for i := len(hs) - 1; i >= 0; i-- {
		switch {
		case at[i] >= 0:
			next = at[i]
		case pos[i] >= 0:
			pos[i] = min(pos[i], next) // never after a later one placed
			next = pos[i]
		default:
			pos[i] = next
		}
	}
	r := []rune(text)
	lineStart := func(line int) int {
		off := 0
		for i := 0; i < line && off < len(r); off++ {
			if r[off] == '\n' {
				i++
			}
		}
		return off
	}
	section := sourceHeading.line
	var edits []sectionEdit
	bodyAt := len([]rune(strings.TrimRight(string(r[:bodyEnd(text)]), "\n")))
	for i := 0; i < len(hs); {
		if at[i] >= 0 {
			i++
			continue
		}
		j := i // the missing ones going to the same place
		for j < len(hs) && at[j] < 0 && pos[j] == pos[i] {
			j++
		}
		var b strings.Builder
		if pos[i] < end {
			for _, h := range hs[i:j] {
				b.WriteString(section(h) + "\n\n")
			}
			edits = append(edits, sectionEdit{At: lineStart(max(pos[i], tp)), Text: b.String()})
		} else {
			lead := "\n\n"
			if bodyAt == 0 {
				lead = ""
			}
			for k, h := range hs[i:j] {
				if k > 0 {
					lead = "\n\n"
				}
				b.WriteString(lead + section(h))
			}
			edits = append(edits, sectionEdit{At: bodyAt, Text: b.String()})
		}
		i = j
	}
	slices.SortStableFunc(edits, func(a, b sectionEdit) int { return b.At - a.At })
	return edits
}
