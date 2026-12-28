// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"html"
	"image"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/LaPingvino/inquire/pdfread"
)

// screenplayOCR wraps an OCR reading a screenplay: hOCR in, the same
// hOCR out with the readings screenplay grammar settles corrected.
//
// Tesseract's hOCR gives each word's box and confidence (x_wconf) but
// no list of alternatives — those exist only behind its C API's choice
// iterator, which the CLI integration (pdfread.Tesseract) cannot reach.
// What we have is still strong in known context: a slugline's time is
// one of a closed set, its dash is a dash however many strokes OCR saw,
// a transition ends in TO:, an extension is (V.O.) and kin. A word is
// corrected only where the context is that strong and the evidence
// agrees: low confidence, a small edit from a grammar word, or a box
// whose width fits another grammar word far better than the reading
// (DAY read as LATER still sits in a three-letter box). Free action and
// dialogue are never corrected into grammar words. The cache keeps the
// OCR's own output; this sits outside it, so cached pages are
// corrected too, and a better grammar later re-reads them.
type screenplayOCR struct {
	ocr     pdfread.OCR
	scenes  []string // scene heading words ("INT", "EXT"); nil: English
	english bool     // the closed sets below are English's
}

func (s screenplayOCR) HOCR(ctx context.Context, img image.Image) (string, error) {
	return s.HOCRAt(ctx, img, 0)
}

func (s screenplayOCR) HOCRAt(ctx context.Context, img image.Image, dpi float64) (string, error) {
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

// hocrWordAt is one word of hOCR: where its text sits in the document
// (for rewriting), its box, and Tesseract's confidence in it (0-100,
// -1 when the OCR gave none, as the built-in one may not).
type hocrWordAt struct {
	start, end int // of the word's text in the hOCR
	x0, x1     float64
	conf       int
	text       string
}

var (
	hocrLineTag = regexp.MustCompile(`class=['"]ocr_(?:line|caption|header|textfloat)['"]`)
	hocrWordTag = regexp.MustCompile(`(?s)class=['"]ocrx_word['"][^>]*title=['"]bbox (\d+) \d+ (\d+) \d+(?:; x_wconf (\d+))?[^'"]*['"][^>]*>(.*?)</span>`)
	hocrAnyTag  = regexp.MustCompile(`<[^>]*>`)
)

// correct rewrites the words of h that screenplay grammar settles.
func (s screenplayOCR) correct(h string) string {
	lines := hocrLinesOf(h)
	type edit struct {
		start, end int
		text       string
	}
	var edits []edit
	for _, line := range lines {
		for _, e := range s.correctLine(line) {
			edits = append(edits, edit{e.start, e.end, e.text})
		}
	}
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
		lines[n-1] = append(lines[n-1], hocrWordAt{m[8], m[9], x0, x1, conf, text})
	}
	return lines
}

// correctLine is the corrections of one line: its words rewritten where
// grammar settles them (start/end/text of the replacement).
func (s screenplayOCR) correctLine(ws []hocrWordAt) []hocrWordAt {
	if len(ws) == 0 {
		return nil
	}
	var out []hocrWordAt
	fix := func(w hocrWordAt, text string) {
		if text != "" && text != w.text {
			w.text = text
			out = append(out, w)
		}
	}
	// an age in parentheses, wherever it stands: (4@s) is (40s) — @ is
	// not a digit anyone prints there, and the pattern is closed
	for _, w := range ws {
		if m := ageOCR.FindStringSubmatch(w.text); m != nil && w.conf < 95 {
			fix(w, "("+m[1]+"0s)")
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
	}
	// a character extension, wherever the cue stands
	for _, w := range ws {
		if ext, ok := ocrExtensions[strings.ToUpper(w.text)]; ok && w.conf < 95 {
			fix(w, ext)
		}
	}
	return out
}

var ageOCR = regexp.MustCompile(`^\((\d)@s\)$`)

// ocrExtensions maps a misread extension to the extension: closed,
// parenthesised, dotted — nothing else looks like that.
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
func (s screenplayOCR) isSlugline(ws []hocrWordAt) bool {
	scenes := s.scenes
	if len(scenes) == 0 {
		scenes = englishScenes
	}
	first := strings.TrimSuffix(strings.ToUpper(ws[0].text), ".")
	first = strings.NewReplacer("1", "I", "l", "I", "|", "I").Replace(first)
	for _, sc := range scenes {
		if first == strings.TrimSuffix(strings.ToUpper(sc), ".") {
			return true
		}
	}
	return false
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

func (s screenplayOCR) fixSlugline(ws []hocrWordAt, fix func(hocrWordAt, string)) {
	// INT without its dot, 1NT. and kin: the heading word itself
	if s.english && ws[0].conf < 95 {
		first := strings.ToUpper(ws[0].text)
		for _, sc := range []string{"INT.", "EXT.", "EST."} {
			if editDistance(first, sc) == 1 {
				fix(ws[0], sc)
				break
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
	// not a grammar word: the nearest one, if the edit is small or
	// the box fits it and confidence is low
	best, dist := nearest(word, sluglineTimes)
	switch {
	case dist <= 2 && w.conf < 95:
		fix(w, best)
	case cw > 0 && w.conf >= 0 && w.conf < 80:
		if fit, ok := bestFittingTime(w, cw); ok {
			fix(w, fit)
		}
	}
}

// fixSluglineDash: the dash before the time is one dash, however many
// strokes OCR counted (—-, -—-, –).
func (s screenplayOCR) fixSluglineDash(ws []hocrWordAt, fix func(hocrWordAt, string)) {
	if dash := sluglineDash(ws); dash >= 0 {
		fix(ws[dash], "-")
	}
}

// sluglineDash is the index of the slugline's dash word: a word of
// dash strokes alone, not the first word, with a word after it.
func sluglineDash(ws []hocrWordAt) int {
	for i := 1; i+1 < len(ws); i++ {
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
		if n := len([]rune(w.text)); n >= 3 && isAllLetters(strings.ToUpper(w.text)) && w.x1 > w.x0 {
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
	best, bestOff := "", 1e9
	for _, t := range sluglineTimes {
		off := letters - float64(len(t))
		if off < 0 {
			off = -off
		}
		if off < bestOff {
			best, bestOff = t, off
		}
	}
	// within half a letter, and the reading's own length is not
	return best, bestOff < 0.5 && math.Abs(letters-float64(len([]rune(w.text)))) > 1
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
		if contains(transitionWords, word) || w.conf >= 95 {
			continue
		}
		if best, dist := nearest(word, transitionWords); dist <= 2 {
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

// nearest is the set's word closest to s, and its edit distance.
func nearest(s string, set []string) (string, int) {
	best, dist := "", 1<<30
	for _, v := range set {
		if d := editDistance(s, v); d < dist {
			best, dist = v, d
		}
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
