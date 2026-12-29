// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"context"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/LaPingvino/tompouce"
)

// The built-in OCR is tompouce over the embedded English model: the
// model is the tessdata_fast file its hash names (a changed embed
// fails here, not in a reader's scan), the engine string the cache
// keys on names the engine, its version and the model's hash, and a
// page reads.
func TestBuiltInOCR(t *testing.T) {
	if err := checkEngModel(engModel); err != nil {
		t.Errorf("the embedded model: %v", err)
	}
	ocr, engine, done := builtInOCR()
	defer done()
	want := "built-in tompouce " + tompouce.Version + " -l eng model sha256:" + engModelSHA256
	if engine != want {
		t.Errorf("the engine string: %q, want %q", engine, want)
	}
	img := image.NewGray(image.Rect(0, 0, 200, 260))
	for y := range 260 {
		for x := range 200 {
			img.SetGray(x, y, color.Gray{Y: 255})
		}
	}
	h, err := ocr.HOCR(context.Background(), img)
	if err != nil {
		t.Fatalf("reading a blank page: %v", err)
	}
	if !strings.Contains(h, "ocr_page") {
		t.Errorf("a blank page's hOCR: %q", h)
	}
}
