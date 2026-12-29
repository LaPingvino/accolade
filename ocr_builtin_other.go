// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"context"
	_ "embed"

	"github.com/LaPingvino/inquire/pdfread"
)

// engModel is the English tessdata_fast model the built-in OCR
// (tompouce) reads with, embedded so a scan reads with nothing to
// install and nothing to fetch. Apache-2.0, the tesseract-ocr
// project's; LICENSING.md credits it, and engModelSHA256
// (ocr_tompouce.go) is its hash, checked by a test.
//
//go:embed ocrdata/eng.traineddata
var engModel []byte

// builtInOCR is the built-in OCR (tompouce over the embedded English
// model), its engine string for the cache's key, and done, which
// frees it.
func builtInOCR() (pdfread.OCR, string, func()) {
	o, engine := tompouceOCR(engModel)
	return yieldingOCR{o}, engine, func() { o.Close(context.Background()) }
}
