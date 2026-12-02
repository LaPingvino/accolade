// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"image"
	"strings"

	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/pdfin"
)

// A scan often comes with a text layer of its own, made by the scanner's
// OCR, and a poor one. Read as a screenplay, such a script's cues and
// speeches are lost in the debris and it reads as a novel (Joop: 12 Angry
// Men, Blue Velvet, Casablanca, Lawrence of Arabia did). sniffPDF tells
// it in two steps:
//
//   - the text it already read has a scanner's debris (ocrDebris): stray
//     marks read as ~ | ¬, dots read as • ·, underscores inside words.
//     The text alone cannot tell: a PDF of text once OCRed and printed
//     again (Dr. Strangelove's, Finding Nemo's) has as much, and no scan
//     to read, so
//   - its pages are scans: two of its first pages a page-sized image
//     (scannedPages), read up to the second, so a book's cover is not
//     enough.
//
// Measured on Joop's 662 screenplay PDFs and 187 other PDFs
// (screenplay-testset; Books, Documents, drive): every PDF that turns
// into a scan has scanned pages and a text layer pdfin finds garbled; no
// text PDF does.

// ocrDebrisBar is how much debris, per thousand words, a scanner's text
// layer has over print's: the four scans Joop named have 17.5 to 184,
// a scan with a clean layer (Blade, Misery) under 10.
const ocrDebrisBar = 15

// ocrDebrisMinWords is as few words as tell it.
const ocrDebrisMinWords = 200

// ocrDebris says if the text read of a PDF's first pages has a scanner's
// debris: more than ocrDebrisBar a thousand words.
func ocrDebris(sp lex.Screenplay) bool {
	words, debris := 0, 0
	for _, l := range sp {
		if l.Type == lex.TypeEmpty {
			continue
		}
		for i, tok := range strings.Fields(l.Contents) {
			words++
			// a bullet or a middle dot starts a list's line: inside one,
			// a speck; a line of underscores is a line to sign on
			if strings.ContainsAny(tok, "~|¬") || i > 0 && strings.ContainsAny(tok, "•·") ||
				strings.Contains(tok, "_") && strings.Trim(tok, "_") != "" {
				debris++
			}
		}
	}
	return words >= ocrDebrisMinWords && debris*1000 > ocrDebrisBar*words
}

// scannedPages says if two of the first pages of the PDF at path are
// scans (a page-sized image): pdfin hands such a page to OCR, here a
// stand-in that reads nothing and stops at the second.
func scannedPages(ctx context.Context, path string) bool {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	probe := &scanProbe{stop: cancel}
	pdfin.ReadFileWith(path, pdfin.Options{Context: ctx, MaxPages: sniffPages, OCR: probe, OCRText: true})
	return probe.scans >= 2
}

// scanProbe is an OCR that counts the scans it is given and reads none.
type scanProbe struct {
	scans int
	stop  func()
}

func (p *scanProbe) HOCR(context.Context, image.Image) (string, error) {
	p.scans++
	if p.scans >= 2 {
		p.stop()
	}
	return "", context.Canceled // its text layer, then
}
