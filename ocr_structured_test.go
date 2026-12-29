// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"image"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/LaPingvino/inquire/pdfread"
	"github.com/LaPingvino/tompouce"
)

// structuredPageOf builds a one-region page of lines, each word
// text/conf with optional alternatives text/conf|alt|alt.
func structuredPageOf(lines ...[]string) *tompouce.Page {
	page := &tompouce.Page{Bounds: image.Rect(0, 0, 2550, 3300), Language: "en"}
	region := tompouce.Region{Box: page.Bounds}
	y := 300
	for _, spec := range lines {
		line := tompouce.Line{Box: image.Rect(380, y, 2200, y+40)}
		x := 380
		for _, wspec := range spec {
			parts := strings.Split(wspec, "|")
			text, conf := parts[0], 0.96
			if i := strings.LastIndex(text, "/"); i >= 0 {
				text = text[:i] // "/60": read unsurely
				conf = 0.6
			}
			w := tompouce.Word{
				Text: text, Confidence: conf,
				Box: image.Rect(x, y, x+len([]rune(text))*29, y+32),
			}
			for _, alt := range parts[1:] {
				w.Alternatives = append(w.Alternatives, tompouce.Alternative{Text: alt, Confidence: 0.4})
			}
			line.Words = append(line.Words, w)
			x += len([]rune(text))*29 + 37
		}
		region.Lines = append(region.Lines, line)
		y += 100
	}
	page.Regions = []tompouce.Region{region}
	return page
}

func structuredWords(page *tompouce.Page) string {
	var lines []string
	for _, line := range page.Lines() {
		var words []string
		for _, w := range line.Words {
			words = append(words, w.Text)
		}
		lines = append(lines, strings.Join(words, " "))
	}
	return strings.Join(lines, "\n")
}

// Alternatives settle what edit distance alone must not: a slugline
// time and a transition word the decoder ranked second, a
// harvested name read as its neighbour. A sure word and a word
// whose alternative is no grammar word stand.
func TestOCRStructuredAlternatives(t *testing.T) {
	s := &screenplayOCR{english: true, seen: map[string]int{}, names: map[string]bool{"RIPLEY": true, "ASH": true, "IAN": true}}
	page := structuredPageOf(
		[]string{"INT.", "BRIDGE", "-/60", "DAWNX/60|DAWN"},
		[]string{"SMASH/70", "GUT/60|CUT", "TO:"},
		[]string{"RIPIEY/60|RIPLEY"},
		[]string{"INT.", "GALLEY", "-/60", "NIGHT|DAY"},
		[]string{"She", "said", "later/60|DAY", "that", "day."},
		// a one-letter sentence start is two edits from a
		// three-letter name; it is not that name misread
		[]string{"A/60|ASH", "door", "opens."},
		[]string{"I/60|IAN", "know."},
		[]string{"ASHH/60|ASH"},
	)
	s.correctPage(page)
	want := "INT. BRIDGE - DAWN\nSMASH CUT TO:\nRIPLEY\nINT. GALLEY - NIGHT\nShe said later that day.\nA door opens.\nI know.\nASH"
	if got := structuredWords(page); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Names and locations are harvested from cues and sluglines, join
// the decode lexicon on their second sighting, and the closed
// screenplay vocabulary is always there.
func TestOCRHarvestLexicon(t *testing.T) {
	s := &screenplayOCR{english: true}
	cue := structuredPageOf([]string{"RIPLEY"})
	cue.Regions[0].Lines[0].Box = image.Rect(1100, 300, 1400, 340)
	cue.Regions[0].Lines[0].Words[0].Box = image.Rect(1100, 300, 1400, 332)
	slug := structuredPageOf([]string{"INT.", "HYPERSLEEP", "VAULT", "-", "DAY"})
	s.harvest(cue)
	s.harvest(slug)
	if lex := s.decodeLexicon(); contains(lex, "RIPLEY") || contains(lex, "HYPERSLEEP") {
		t.Errorf("one sighting taught the lexicon: %v", lex)
	}
	s.harvest(cue)
	s.harvest(slug)
	lex := s.decodeLexicon()
	for _, want := range []string{"RIPLEY", "HYPERSLEEP", "VAULT", "DAY", "CONTINUOUS", "DISSOLVE", "INT"} {
		if !contains(lex, want) {
			t.Errorf("lexicon without %q: %v", want, lex)
		}
	}
	if contains(lex, "BRIDGE") {
		t.Errorf("unseen word in lexicon: %v", lex)
	}
}

// countingStructuredOCR reads structured, counting reads and
// remembering the lexicon of the last.
type countingStructuredOCR struct {
	calls   *atomic.Int32
	lexicon *[]string
}

func (o countingStructuredOCR) HOCR(ctx context.Context, img image.Image) (string, error) {
	page, err := o.readStructured(ctx, img, 0, nil)
	if err != nil {
		return "", err
	}
	return page.HOCR(), nil
}

func (o countingStructuredOCR) readStructured(ctx context.Context, img image.Image, dpi float64, lexicon []string) (*tompouce.Page, error) {
	o.calls.Add(1)
	*o.lexicon = lexicon
	return structuredPageOf([]string{"HELLO/80|HALLO"}), nil
}

// Structured evidence is cached under its decode options: the same
// page and lexicon read once, a grown lexicon reads anew, and the
// evidence (alternatives included) survives the cache folder.
func TestOCRStructuredCache(t *testing.T) {
	var calls atomic.Int32
	var lexicon []string
	engine, dir := ocrEngineFor, ocrCacheDir
	cache := t.TempDir()
	ocrEngineFor = func(lang string) (pdfread.OCR, string, func()) {
		return countingStructuredOCR{&calls, &lexicon}, "structured -l " + lang, func() {}
	}
	ocrCacheDir = func() string { return cache }
	forgetOCRMemory()
	t.Cleanup(func() { ocrEngineFor, ocrCacheDir = engine, dir; forgetOCRMemory() })

	ocr, done := pdfOCR("en")
	defer done()
	s := &screenplayOCR{ocr: ocr, english: true}
	img := image.NewGray(image.Rect(0, 0, 200, 260))
	ctx := context.Background()
	h, err := s.HOCRAt(ctx, img, 300)
	if err != nil || !strings.Contains(h, "HELLO") {
		t.Fatalf("first read: %v %q", err, h)
	}
	if _, err := s.HOCRAt(ctx, img, 300); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("same page, same lexicon: read %d times", n)
	}
	s.seen, s.names = map[string]int{}, map[string]bool{}
	s.sighting("RIPLEY", 0.9)
	s.sighting("RIPLEY", 0.9)
	if _, err := s.HOCRAt(ctx, img, 300); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 2 {
		t.Errorf("grown lexicon: read %d times, want 2", n)
	}
	if !contains(lexicon, "RIPLEY") || !contains(lexicon, "DAY") {
		t.Errorf("decode lexicon: %v", lexicon)
	}
	forgetOCRMemory() // another session: evidence from the folder
	if _, err := s.HOCRAt(ctx, img, 300); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 2 {
		t.Errorf("evidence not kept on disk: read %d times", n)
	}
	// prose reads the same evidence rendered, no lexicon of its own:
	// a different decode, so one more read, then cached
	if _, err := ocr.(pdfread.ResolutionOCR).HOCRAt(ctx, img, 300); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 3 {
		t.Errorf("prose decode: read %d times, want 3", n)
	}
}

// Pages read concurrently share one screenplayOCR: harvesting
// writes the names map while another page's correction reads it.
// Run with -race; unlocked, the detector reports the map access.
func TestOCRHarvestCorrectConcurrent(t *testing.T) {
	s := &screenplayOCR{english: true, seen: map[string]int{},
		names: map[string]bool{"RIPLEY": true}}
	cue := func(name string) *tompouce.Page {
		page := structuredPageOf([]string{name})
		page.Regions[0].Lines[0].Box = image.Rect(1100, 300, 1400, 340)
		page.Regions[0].Lines[0].Words[0].Box = image.Rect(1100, 300, 1400, 332)
		return page
	}
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(2)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				// a fresh name each round: the second sighting
				// writes the names map correction reads
				name := string([]byte{'A' + byte(g), 'A' + byte(i/26), 'A' + byte(i%26), 'X'})
				s.harvest(cue(name))
				s.harvest(cue(name))
			}
		}(g)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				s.correctPage(structuredPageOf([]string{"RIPIEY/60|RIPLEY"}))
				s.decodeLexicon()
			}
		}()
	}
	wg.Wait()
}
