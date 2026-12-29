// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/LaPingvino/tompouce"
)

// The built-in OCR (tompouce) is read through its structured API,
// not its hOCR rendering: Read with Alternatives and a Lexicon
// gives each word's box, confidence, alternative readings and
// character confidences, and the screenplay correction
// (ocr_screenplay.go) settles readings from that evidence — a
// slugline time the decoder itself ranked second is stronger
// evidence than an edit distance. hOCR is rendered from the
// structured page only at the border Lexington reads, and
// Tesseract, which offers no alternatives through its CLI, keeps
// the hOCR path.
//
// The cache keeps the structured evidence itself (the Page as
// JSON), keyed by the decode options it was read with —
// alternatives count and the lexicon's hash — so a page read with
// a grown lexicon is not served a reading made without it, and a
// later correction re-reads the evidence, not the scan.

// ocrAlternatives is how many alternative readings each word is
// read with: enough for the grammar's closed sets to appear in,
// small enough that beam decoding stays the auto-dictionary's
// width.
const ocrAlternatives = 5

// structuredOCR is an OCR read as a structured page with a
// lexicon: the built-in tompouce reader, desktop and browser.
type structuredOCR interface {
	readStructured(ctx context.Context, img image.Image, dpi float64, lexicon []string) (*tompouce.Page, error)
}

// structuredPageOCR is a cached structured reader: ok is false
// when the OCR behind it has no structured API (Tesseract), and
// the caller falls back to hOCR.
type structuredPageOCR interface {
	readPage(ctx context.Context, img image.Image, dpi float64, lexicon []string) (page *tompouce.Page, ok bool, err error)
}

// decodeOptions names how a structured page was decoded, for the
// cache key: the alternatives asked for and the lexicon read
// with, by its hash (the lexicon grows as a script's names are
// harvested; its order is settled before hashing).
func decodeOptions(lexicon []string) string {
	words := slices.Clone(lexicon)
	slices.Sort(words)
	words = slices.Compact(words)
	sum := sha256.Sum256([]byte(strings.Join(words, "\n")))
	return fmt.Sprintf("structured alt=%d lex=%s", ocrAlternatives, hex.EncodeToString(sum[:8]))
}

// ocrEvidence is a structured page as the cache keeps it: the
// Page itself, versioned so a changed shape reads pages anew
// instead of misreading old evidence.
type ocrEvidence struct {
	Version int
	Page    *tompouce.Page
}

const ocrEvidenceVersion = 1

func marshalEvidence(page *tompouce.Page) (string, error) {
	b, err := json.Marshal(ocrEvidence{Version: ocrEvidenceVersion, Page: page})
	return string(b), err
}

func unmarshalEvidence(s string) (*tompouce.Page, bool) {
	var ev ocrEvidence
	if json.Unmarshal([]byte(s), &ev) != nil || ev.Version != ocrEvidenceVersion || ev.Page == nil {
		return nil, false
	}
	return ev.Page, true
}
