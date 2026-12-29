// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"html"
	"image"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/LaPingvino/inquire/pdfread"
	"github.com/LaPingvino/tompouce"
)

// screenplayOCR wraps an OCR reading a screenplay: the readings
// screenplay grammar settles, corrected.
//
// The built-in reader is read structured (ocr_structured.go): each
// word's box, confidence, alternative readings and character
// confidences, decoded with a lexicon — the screenplay's closed
// vocabulary, and the character names and locations harvested from
// the pages read so far. Tesseract's hOCR gives box and confidence
// (x_wconf) but no alternatives — those exist only behind its C
// API's choice iterator, which the CLI integration cannot reach —
// so its pages are corrected from hOCR as before. Either way the
// evidence is strong in known context: a slugline's time is one of
// a closed set, its dash is a dash however many strokes OCR saw, a
// transition ends in TO:, an extension is (V.O.) and kin. A word is
// corrected only where the context is that strong and the evidence
// agrees: an alternative reading that is the grammar word, low
// confidence, a small edit from a grammar word, or a box whose
// width fits another grammar word far better than the reading
// (DAY read as LATER still sits in a three-letter box). Free action
// and dialogue are never corrected into grammar words. The cache
// keeps the OCR's own output; this sits outside it, so cached
// pages are corrected too, and a better grammar later re-reads
// them. One screenplayOCR reads one script: its harvested lexicon
// is that script's.
type screenplayOCR struct {
	ocr     pdfread.OCR
	scenes  []string // scene heading words ("INT", "EXT"); nil: English
	english bool     // the closed sets below are English's

	mu      sync.Mutex
	seen    map[string]int // harvested words and their sightings
	lexicon []string       // harvested words seen twice, for decoding
	names   map[string]bool
}

func (s *screenplayOCR) HOCR(ctx context.Context, img image.Image) (string, error) {
	return s.HOCRAt(ctx, img, 0)
}

func (s *screenplayOCR) HOCRAt(ctx context.Context, img image.Image, dpi float64) (string, error) {
	if r, ok := s.ocr.(structuredPageOCR); ok {
		page, structured, err := r.readPage(ctx, img, dpi, s.decodeLexicon())
		if err != nil {
			return "", err
		}
		if structured {
			s.correctPage(page)
			s.harvest(page)
			return page.HOCR(), nil
		}
	}
	var h string
	var err error
	if r, ok := s.ocr.(pdfread.ResolutionOCR); ok && dpi > 0 {
		h, err = r.HOCRAt(ctx, img, dpi)
	} else {
		h, err = s.ocr.HOCR(ctx, img)
	}
	if err != nil {
		return h, err
	}
	return s.correct(h), nil
}

// decodeLexicon is the vocabulary the next page is decoded with:
// the screenplay's closed sets (slugline times, transitions,
// extensions, scene words) and the names and locations harvested
// from the pages before it. English's sets only for English; a
// harvested name is a name in any language.
func (s *screenplayOCR) decodeLexicon() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	words := slices.Clone(s.lexicon)
	if s.english {
		words = append(words, sluglineTimes...)
		words = append(words, transitionWords...)
		words = append(words, "INT", "EXT", "EST", "REVISED", "CONT'D")
	}
	slices.Sort(words)
	return slices.Compact(words)
}

// harvest learns the script's names and locations from a page
// just read: character cues (a short all-caps line at cue indent)
// and slugline locations. A word seen twice joins the lexicon the
// following pages are decoded with — once could be a misreading
// the lexicon would then teach the decoder.
func (s *screenplayOCR) harvest(page *tompouce.Page) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seen == nil {
		s.seen, s.names = map[string]int{}, map[string]bool{}
	}
	width := float64(page.Bounds.Dx())
	for _, line := range page.Lines() {
		words := line.Words
		if len(words) == 0 {
			continue
		}
		ws := make([]hocrWordAt, len(words))
		for i, w := range words {
			ws[i] = hocrWordAt{text: w.Text, conf: int(w.Confidence * 100)}
		}
		switch {
		case s.isSlugline(ws):
			at := s.sluglineStart(ws)
			for _, w := range words[at+1:] {
				if isDashWord(w.Text) {
					break
				}
				s.sighting(w.Text, w.Confidence)
			}
		case len(words) <= 3 && width > 0 && float64(line.Box.Min.X-page.Bounds.Min.X) > 0.32*width:
			for _, w := range words {
				s.sighting(w.Text, w.Confidence)
			}
		}
	}
}

// sighting counts one harvested word, if it is shaped like a name
// or location: all caps, letters and apostrophes, read surely.
func (s *screenplayOCR) sighting(text string, conf float64) {
	word := strings.Trim(text, ".,:;()[]\"'‘’“”")
	if conf < 0.7 || len([]rune(word)) < 3 || word != strings.ToUpper(word) {
		return
	}
	for _, r := range word {
		if !(r >= 'A' && r <= 'Z' || r == '\'' || r == '-') {
			return
		}
	}
	if s.english && (contains(sluglineTimes, word) || contains(transitionWords, word)) {
		return
	}
	s.seen[word]++
	if s.seen[word] == 2 && len(s.lexicon) < 200 {
		s.lexicon = append(s.lexicon, word)
		s.names[word] = true
	}
}

// correctPage rewrites a structured page's words where grammar
// settles them, from the full evidence: alternatives and
// character confidences ride along in hocrWordAt.
func (s *screenplayOCR) correctPage(page *tompouce.Page) {
	var flat []*tompouce.Word
	var lines [][]hocrWordAt
	for ri := range page.Regions {
		for li := range page.Regions[ri].Lines {
			line := &page.Regions[ri].Lines[li]
			var ws []hocrWordAt
			for wi := range line.Words {
				w := &line.Words[wi]
				if strings.TrimSpace(w.Text) == "" {
					continue
				}
				at := hocrWordAt{
					start: len(flat), end: len(flat),
					x0: float64(w.Box.Min.X), x1: float64(w.Box.Max.X),
					conf: int(w.Confidence*100 + 0.5), text: w.Text,
					minChar: -1,
				}
				for _, alt := range w.Alternatives {
					at.alts = append(at.alts, wordAlt{alt.Text, int(alt.Confidence*100 + 0.5)})
				}
				for _, c := range w.Chars {
					if cc := int(c.Confidence*100 + 0.5); at.minChar < 0 || cc < at.minChar {
						at.minChar = cc
					}
				}
				flat = append(flat, w)
				ws = append(ws, at)
			}
			if len(ws) > 0 {
				lines = append(lines, ws)
			}
		}
	}
	byStart := map[int]string{}
	for _, line := range lines {
		for _, e := range s.correctLine(line) {
			byStart[e.start] = e.text
		}
	}
	for i, text := range byStart {
		flat[i].Text = text
	}
}

// hocrWordAt is one word of hOCR: where its text sits in the document
// (for rewriting), its box, and Tesseract's confidence in it (0-100,
// -1 when the OCR gave none, as the built-in one may not).
type hocrWordAt struct {
	start, end int // of the word's text in the hOCR (structured: its index)
	x0, x1     float64
	conf       int
	text       string
	alts       []wordAlt // alternative readings, structured OCR only
	minChar    int       // least character confidence, -1 unknown
}

// wordAlt is an alternative reading of a word and its confidence.
type wordAlt struct {
	text string
	conf int
}

// altIn is the word's alternative reading that stands in set, if
// the decoder itself ranked one there: the image evidence for a
// grammar word, not an edit distance's guess. The reading must be
// unsure and the alternative a near neighbour of it, so a stray
// alternative never rewrites a sure word.
func (w hocrWordAt) altIn(set []string) (string, bool) {
	if w.conf >= 95 {
		return "", false
	}
	primary := strings.ToUpper(strings.Trim(w.text, ".,:;"))
	for _, alt := range w.alts {
		word := strings.ToUpper(strings.Trim(alt.text, ".,:;"))
		if contains(set, word) && editDistance(primary, word) <= 2 {
			return word, true
		}
	}
	return "", false
}

var (
	hocrLineTag = regexp.MustCompile(`class=['"]ocr_(?:line|caption|header|textfloat)['"]`)
	hocrWordTag = regexp.MustCompile(`(?s)class=['"]ocrx_word['"][^>]*title=['"]bbox (\d+) \d+ (\d+) \d+(?:; x_wconf (\d+))?[^'"]*['"][^>]*>(.*?)</span>`)
	hocrAnyTag  = regexp.MustCompile(`<[^>]*>`)
)

// correct rewrites the words of h that screenplay grammar settles.
func (s *screenplayOCR) correct(h string) string {
	lines := hocrLinesOf(h)
	type edit struct {
		start, end int
		text       string
	}
	// one edit per word (the last word on it wins: a width-settled
	// time over its digit-settled form), in document order — the
	// passes of correctLine append in pass order, not document order,
	// and applying those back-to-front would slice at stale offsets
	byStart := map[int]edit{}
	for _, line := range lines {
		for _, e := range s.correctLine(line) {
			byStart[e.start] = edit{e.start, e.end, e.text}
		}
	}
	edits := make([]edit, 0, len(byStart))
	for _, e := range byStart {
		edits = append(edits, e)
	}
	slices.SortFunc(edits, func(a, b edit) int { return a.start - b.start })
	// back to front, so offsets hold
	for i := len(edits) - 1; i >= 0; i-- {
		e := edits[i]
		h = h[:e.start] + html.EscapeString(e.text) + h[e.end:]
	}
	return h
}

// hocrLinesOf groups hOCR's words by the line tag before them, as
// pdfread.HOCRLines does.
func hocrLinesOf(h string) [][]hocrWordAt {
	lineAt := hocrLineTag.FindAllStringIndex(h, -1)
	var lines [][]hocrWordAt
	for _, m := range hocrWordTag.FindAllStringSubmatchIndex(h, -1) {
		n := 0
		for n < len(lineAt) && lineAt[n][0] < m[0] {
			n++
		}
		for len(lines) < n {
			lines = append(lines, nil)
		}
		if n == 0 {
			lines = append(lines, nil)
			n = 1
		}
		text := strings.TrimSpace(html.UnescapeString(hocrAnyTag.ReplaceAllString(h[m[8]:m[9]], "")))
		if text == "" {
			continue
		}
		conf := -1
		if m[6] >= 0 {
			conf, _ = strconv.Atoi(h[m[6]:m[7]])
		}
		x0, _ := strconv.ParseFloat(h[m[2]:m[3]], 64)
		x1, _ := strconv.ParseFloat(h[m[4]:m[5]], 64)
		lines[n-1] = append(lines[n-1], hocrWordAt{start: m[8], end: m[9], x0: x0, x1: x1, conf: conf, text: text, minChar: -1})
	}
	return lines
}

// correctLine is the corrections of one line: its words rewritten where
// grammar settles them (start/end/text of the replacement).
func (s *screenplayOCR) correctLine(ws []hocrWordAt) []hocrWordAt {
	if len(ws) == 0 {
		return nil
	}
	var out []hocrWordAt
	settled := map[int]bool{} // word starts grammar already settled
	fix := func(w hocrWordAt, text string) {
		if text != w.text {
			w.text = text
			out = append(out, w)
			settled[w.start] = true
		}
	}
	// an age in parentheses, wherever it stands: (4@s) is (40s) — @ is
	// not a digit anyone prints there, and the pattern is closed
	for _, w := range ws {
		if m := ageOCR.FindStringSubmatch(w.text); m != nil && w.conf < 95 {
			fix(w, "("+m[1]+"0s)")
		} else if w.conf < 95 {
			for _, alt := range w.alts {
				if ageSettled.MatchString(alt.text) {
					fix(w, alt.text)
					break
				}
			}
		}
	}
	if !s.english {
		// the dash of a slugline is a dash in any language
		if s.isSlugline(ws) {
			s.fixSluglineDash(ws, fix)
		}
		return out
	}
	switch {
	case s.isSlugline(ws):
		s.fixSlugline(ws, fix)
	case isOCRTransition(ws):
		fixTransition(ws, fix)
	case isRevisedHeader(ws):
		fixRevisedHeader(ws, fix)
	}
	// junk the spots left: a word of symbols alone, read unsurely,
	// is not a word anyone typed (a dash of a slugline or a
	// transition's colon is grammar, settled above, and stands)
	for _, w := range ws {
		unsure := w.conf >= 0 && w.conf < 60 || w.minChar >= 0 && w.minChar < 40
		// a word grammar settled above (a revised header's =
		// become -) is not junk, however unsurely it was read
		if !settled[w.start] && unsure && isJunkWord(w.text) {
			fix(w, "")
		}
	}
	// a character extension, wherever the cue stands
	for _, w := range ws {
		if ext, ok := ocrExtensions[strings.ToUpper(w.text)]; ok && w.conf < 95 {
			fix(w, ext)
		} else if w.conf < 95 {
			for _, alt := range w.alts {
				if ext, ok := ocrExtensions[strings.ToUpper(alt.text)]; ok {
					fix(w, ext)
					break
				}
				if contains(extensionSet, strings.ToUpper(alt.text)) {
					fix(w, strings.ToUpper(alt.text))
					break
				}
			}
		}
	}
	// a harvested name or location, read as its near neighbour
	// with the name itself among the alternatives: the script's
	// own vocabulary settles it (caps words only — a name in
	// dialogue is a cue's business, and a lowercase word is prose).
	// Pages read concurrently: harvest writes names under s.mu,
	// so the read holds it too.
	s.mu.Lock()
	if len(s.names) > 0 {
		for _, w := range ws {
			word := strings.Trim(w.text, ".,:;")
			// a one- or two-letter word (a sentence's A or I) is
			// two edits from a three-letter name without being
			// that name misread
			if w.conf >= 95 || len([]rune(word)) < 3 || word != strings.ToUpper(word) || s.names[word] {
				continue
			}
			for _, alt := range w.alts {
				name := strings.ToUpper(strings.Trim(alt.text, ".,:;"))
				if s.names[name] && editDistance(word, name) <= 2 {
					fix(w, strings.Replace(w.text, word, name, 1))
					break
				}
			}
		}
	}
	s.mu.Unlock()
	return out
}

// isJunkWord: symbols alone, no letter or digit in it, and not a
// dash (a dash is screenplay grammar wherever it stands).
func isJunkWord(text string) bool {
	if text == "" || len([]rune(text)) > 2 || isDashWord(text) {
		return false
	}
	for _, r := range text {
		if r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r > 127 && r != '‘' && r != '’' && r != '“' && r != '”' && r != '°' {
			return false
		}
	}
	return true
}

// A revised page's header is a closed shape too: REVISED - "TITLE"
// - 6/27/78, however the scan mangles REVISED (BEVISED, ‘REVISED)
// and its dashes (=, ~). The title and date are the document's to
// settle by voting (normaliseRevisedHeaders); here the shape is.
var revisedDate = regexp.MustCompile(`^\d{1,2}/\d{1,2}/\d{2,4}$`)

func isRevisedHeader(ws []hocrWordAt) bool {
	if len(ws) < 4 || len(ws) > 7 {
		return false
	}
	first := strings.Trim(strings.ToUpper(ws[0].text), "‘'“\"!¡>~.,")
	if _, dist := nearest(first, []string{"REVISED"}); dist > 2 {
		return false
	}
	for _, w := range ws[1:] {
		if revisedDate.MatchString(strings.Trim(w.text, ".,xX")) {
			return true
		}
	}
	return false
}

func fixRevisedHeader(ws []hocrWordAt, fix func(hocrWordAt, string)) {
	fix(ws[0], "REVISED") // shape settled by isRevisedHeader, alternatives or not
	for _, w := range ws[1:] {
		if isDashWord(w.text) || w.text == "=" || w.text == "~" {
			fix(w, "-")
		}
	}
}

var ageOCR = regexp.MustCompile(`^\((\d)@s\)$`)

// ageSettled is an age as printed: an alternative reading of
// exactly this shape settles a mangled one.
var ageSettled = regexp.MustCompile(`^\(\d0s\)$`)

// ocrExtensions maps a misread extension to the extension: closed,
// parenthesised, dotted — nothing else looks like that.
var extensionSet = []string{"(V.O.)", "(O.S.)", "(O.C.)", "(CONT'D)"}

var ocrExtensions = map[string]string{
	"(V.O)": "(V.O.)", "(V.0.)": "(V.O.)", "(VO.)": "(V.O.)", "(V,O.)": "(V.O.)",
	"(O.S)": "(O.S.)", "(0.S.)": "(O.S.)", "(OS.)": "(O.S.)", "(O,5.)": "(O.S.)",
	"(O.C)": "(O.C.)", "(0.C.)": "(O.C.)", "(OC.)": "(O.C.)",
	"(CONT'D)": "(CONT'D)", "(CONT’D)": "(CONT'D)", "(CONTD)": "(CONT'D)",
	"(CONT.D)": "(CONT'D)", "(C0NT'D)": "(CONT'D)",
}

// isSlugline tells whether a line starts a scene heading: its first
// word is a scene word (INT., EXT., EST., I/E, in the script's
// language), allowing the confusions OCR makes of them (1NT., lNT.,
// INT without its dot).
func (s *screenplayOCR) isSlugline(ws []hocrWordAt) bool {
	return s.sluglineStart(ws) >= 0
}

// sluglineStart is the index of the scene word: 0, or 1 behind a
// left-margin scene number standing in the same line ("1 INT.
// KITCHEN - DAY 1"); -1 when the line starts no scene heading.
func (s *screenplayOCR) sluglineStart(ws []hocrWordAt) int {
	if len(ws) > 0 && s.isSceneWord(ws[0].text) {
		return 0
	}
	if len(ws) > 1 && isSceneNumber(ws[0].text) && s.isSceneWord(ws[1].text) {
		return 1
	}
	return -1
}

// sceneWordOf is a word as a scene word, or "": the confusions OCR
// makes of INT./EXT./EST. settled (1NT., lNT, INT, with a comma for
// the dot, TNT. with T for I, a stray quote or bang the scan's spots
// left before it: ‘INT.), then the word itself. English only; other
// languages' scene words settle their 1/l confusions and dots.
func sceneWordOf(text string, scenes []string, english bool) string {
	// the confusions first, while l is still l: uppercasing first
	// would turn lNT into LNT and the l→I rule could never fire
	first := strings.NewReplacer("1", "I", "l", "I", "|", "I").Replace(text)
	first = strings.Trim(strings.ToUpper(first), "‘'“\"!¡>~.,")
	for _, sc := range scenes {
		if first == strings.TrimSuffix(strings.ToUpper(sc), ".") {
			return first
		}
	}
	if english {
		// T for I, and E misread in EXT/EST: closed shapes, a
		// line starting TNT. or EKT. is a slugline or nothing
		switch first {
		case "TNT":
			return "INT"
		case "EKT", "FXT":
			return "EXT"
		case "FST":
			return "EST"
		}
	}
	return ""
}

func (s *screenplayOCR) isSceneWord(text string) bool {
	scenes := s.scenes
	if len(scenes) == 0 {
		scenes = englishScenes
	}
	return sceneWordOf(text, scenes, s.english) != ""
}

// isSceneNumber: "1", "12", "#1#", "1." — a margin's number, not a word.
func isSceneNumber(text string) bool {
	t := strings.Trim(text, "#.")
	if t == "" {
		return false
	}
	for _, r := range t {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// sluglineTimes is the closed set a slugline's time comes from
// (single words; SAME TIME and MOMENTS LATER are two, and their second
// word is in the set).
var sluglineTimes = []string{
	"DAY", "NIGHT", "LATER", "CONTINUOUS", "MORNING", "EVENING",
	"AFTERNOON", "DUSK", "DAWN", "SUNSET", "SUNRISE", "MIDNIGHT",
	"NOON", "TWILIGHT", "MAGIC", "SAME", "MOMENTS", "FLASHBACK",
	"PRESENT", "EARLIER", "AFTER", "BEFORE",
}

func (s *screenplayOCR) fixSlugline(ws []hocrWordAt, fix func(hocrWordAt, string)) {
	// INT without its dot, 1NT., lNT and kin: the heading word
	// itself, confusions combined (no dot and l for I at once)
	if s.english {
		if at := s.sluglineStart(ws); at >= 0 {
			if sc := sceneWordOf(ws[at].text, []string{"INT", "EXT", "EST"}, true); sc != "" {
				fix(ws[at], sc+".")
			}
		}
	}
	s.fixSluglineDash(ws, fix)
	// the time: the word after the dash (skipping a scene number's
	// #3# at the end is the dash search's business, below)
	dash := sluglineDash(ws)
	if dash < 0 || dash+1 >= len(ws) {
		return
	}
	w := ws[dash+1]
	word := strings.ToUpper(strings.Trim(w.text, ".,"))
	// the digit confusions: N1GHT, M0RNING
	word = strings.NewReplacer("1", "I", "0", "O").Replace(word)
	if !isAllLetters(word) {
		return
	}
	cw := charWidth(ws)
	if contains(sluglineTimes, word) {
		fix(w, word) // N1GHT settled as NIGHT by the digit confusions
		// a grammar word, but does its box fit it? DAY read as LATER
		// sits in a three-letter box; a confident reading stands
		if w.conf >= 0 && w.conf < 80 && cw > 0 {
			if best, fit := bestFittingTime(w, cw); fit && best != word {
				fix(w, best)
			}
		}
		return
	}
	// not a grammar word: an alternative that is one settles it;
	// else the nearest one, if the edit is small or the box fits
	// it and confidence is low
	if alt, ok := w.altIn(sluglineTimes); ok {
		fix(w, alt)
		return
	}
	best, dist := nearest(word, sluglineTimes)
	switch {
	case fuzzyOK(word, best, dist, w.conf):
		fix(w, best)
	case cw > 0 && w.conf >= 0 && w.conf < 80:
		if fit, ok := bestFittingTime(w, cw); ok {
			fix(w, fit)
		}
	}
}

// fixSluglineDash: every dash of the slugline is one dash, however
// many strokes OCR counted (—-, -—-, –): "INT. HOUSE - DESK -- DAY"
// has two, and both are dashes.
func (s *screenplayOCR) fixSluglineDash(ws []hocrWordAt, fix func(hocrWordAt, string)) {
	for i := 1; i+1 < len(ws); i++ {
		if isDashWord(ws[i].text) {
			fix(ws[i], "-")
		}
	}
}

// sluglineDash is the index of the slugline's last dash word, the one
// before the time: a word of dash strokes alone, not the first word,
// with a word after it. The first dash of a multi-dash slugline
// stands before a sub-location, and the time corrector must not run
// on that (DESK is not DUSK).
func sluglineDash(ws []hocrWordAt) int {
	for i := len(ws) - 2; i >= 1; i-- {
		if isDashWord(ws[i].text) {
			return i
		}
	}
	return -1
}

func isDashWord(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch r {
		case '-', '—', '–', '−', '―', '~':
		default:
			return false
		}
	}
	return true
}

// charWidth is the line's character width in box units, from its
// confident letter words: screenplays are monospaced, so a word's box
// says how many letters stand in it.
func charWidth(ws []hocrWordAt) float64 {
	var widths []float64
	for _, w := range ws {
		if n := len([]rune(w.text)); n >= 3 && isAllLetters(strings.ToUpper(w.text)) && w.x1 > w.x0 && (w.conf < 0 || w.conf >= 80) {
			widths = append(widths, (w.x1-w.x0)/float64(n))
		}
	}
	if len(widths) == 0 {
		return 0
	}
	// the median, against one word's box being off
	for i := range widths {
		for j := i + 1; j < len(widths); j++ {
			if widths[j] < widths[i] {
				widths[i], widths[j] = widths[j], widths[i]
			}
		}
	}
	return widths[len(widths)/2]
}

// bestFittingTime is the slugline time whose length fits w's box,
// when exactly one length is close: the box holds that many letters,
// whatever OCR read in it.
func bestFittingTime(w hocrWordAt, cw float64) (string, bool) {
	letters := (w.x1 - w.x0) / cw
	best, close := "", 0
	for _, t := range sluglineTimes {
		if math.Abs(letters-float64(len(t))) < 0.5 {
			best, close = t, close+1
		}
	}
	// exactly one time is that length (only DAY and CONTINUOUS are
	// alone at theirs), and the reading's own length is not it:
	// a four-letter box holds DUSK, DAWN, NOON or SAME, and width
	// alone cannot choose among them
	return best, close == 1 && math.Abs(letters-float64(len([]rune(w.text)))) > 1
}

// transitions: a line of its own, uppercase, ending TO: (or FADE
// IN:/OUT.): its words come from a closed set too.
var transitionWords = []string{
	"CUT", "SMASH", "MATCH", "DISSOLVE", "FADE", "WIPE", "IRIS",
	"JUMP", "QUICK", "HARD", "TO", "IN", "OUT", "BLACK", "WHITE",
	"BACK", "INTERCUT", "PRELAP", "FLASH", "FREEZE",
}

func isOCRTransition(ws []hocrWordAt) bool {
	if len(ws) > 5 {
		return false
	}
	last := strings.ToUpper(ws[len(ws)-1].text)
	if last != "TO:" && last != "IN:" && last != "OUT." && last != "OUT:" {
		return false
	}
	for _, w := range ws {
		if w.text != strings.ToUpper(w.text) {
			return false
		}
	}
	return true
}

func fixTransition(ws []hocrWordAt, fix func(hocrWordAt, string)) {
	for _, w := range ws {
		word := strings.TrimSuffix(strings.ToUpper(w.text), ":")
		word = strings.TrimSuffix(word, ".")
		if contains(transitionWords, word) {
			continue
		}
		if alt, ok := w.altIn(transitionWords); ok {
			suffix := ""
			if strings.HasSuffix(w.text, ":") {
				suffix = ":"
			} else if strings.HasSuffix(w.text, ".") {
				suffix = "."
			}
			fix(w, alt+suffix)
			continue
		}
		if best, dist := nearest(word, transitionWords); fuzzyOK(word, best, dist, w.conf) {
			suffix := ""
			if strings.HasSuffix(w.text, ":") {
				suffix = ":"
			} else if strings.HasSuffix(w.text, ".") {
				suffix = "."
			}
			fix(w, best+suffix)
		}
	}
}

// fuzzyOK tells whether a fuzzy correction may fire: a known
// confidence below sure, an edit small for the word's length (one
// for three to five letters, two only from six), and never into a
// two-letter word — every two-letter word is within two edits of TO
// and IN, and PAN TO: is a transition we simply do not list. With
// no confidence at all (the built-in OCR) there is no evidence a
// reading is wrong, so no speculative correction.
func fuzzyOK(word, best string, dist, conf int) bool {
	if conf < 0 || conf >= 95 || len(word) < 3 || len(best) < 3 {
		return false
	}
	if len(word) <= 5 {
		return dist <= 1
	}
	return dist <= 2
}

func contains(set []string, s string) bool {
	for _, v := range set {
		if v == s {
			return true
		}
	}
	return false
}

func isAllLetters(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

// nearest is the set's word closest to s, and its edit distance;
// a tie is no winner (distance huge), as width alone cannot choose
// between DUSK and DAWN either.
func nearest(s string, set []string) (string, int) {
	best, dist, ties := "", 1<<30, 0
	for _, v := range set {
		switch d := editDistance(s, v); {
		case d < dist:
			best, dist, ties = v, d, 1
		case d == dist:
			ties++
		}
	}
	if ties > 1 {
		return best, 1 << 30
	}
	return best, dist
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := []int{i}
		for j := 1; j <= len(rb); j++ {
			cost := 0
			if ra[i-1] != rb[j-1] {
				cost = 1
			}
			cur = append(cur, min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost))
		}
		prev = cur
	}
	return prev[len(rb)]
}

// normaliseRevisedHeaders settles a revised script's repeated page
// header by voting: REVISED - "ALIEN" - 6/27/78 stands on dozens of
// pages and OCR mangles the title differently each time (ALTEN,
// ADTEN, ALZEN); the majority reading is the title, and a minority
// reading within two edits of it is the same header misread. Dates
// differ by revision and are left alone. Document-level, so it runs
// on the imported text, for every backend.
var revisedHeaderLine = regexp.MustCompile(`(?m)^(REVISED - )["“]([^"”]{2,40})["”]( - \d{1,2}/\d{1,2}/\d{2,4}.*)$`)

func normaliseRevisedHeaders(text string) string {
	votes := map[string]int{}
	for _, m := range revisedHeaderLine.FindAllStringSubmatch(text, -1) {
		votes[m[2]]++
	}
	if len(votes) < 2 {
		return text
	}
	title, most := "", 0
	for t, n := range votes {
		if n > most {
			title, most = t, n
		}
	}
	if most < 2 {
		return text // no reading repeats: nothing to vote with
	}
	return revisedHeaderLine.ReplaceAllStringFunc(text, func(line string) string {
		m := revisedHeaderLine.FindStringSubmatch(line)
		if m[2] != title && editDistance(m[2], title) <= 2 {
			return m[1] + `"` + title + `"` + m[3]
		}
		return line
	})
}
