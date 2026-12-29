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
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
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

// A typewritten screenplay scan has tight leading: lines closer
// than their glyphs are tall. tompouce v0.3.0 fused such lines into
// one band and read garble, and on a real 112-page scan its greedy
// decoder panicked (index out of range [-1]: a line beginning with
// the repeated space symbol) on most pages. The built-in reader
// reads a tight-leading page as its lines.
func TestBuiltInOCRTightLeading(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 2544, 3296))
	for y := range 3296 {
		for x := range 2544 {
			img.SetGray(x, y, color.Gray{Y: 255})
		}
	}
	f, err := opentype.Parse(gomono.TTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 50, DPI: 72})
	if err != nil {
		t.Fatal(err)
	}
	lines := []string{
		"FADE IN",
		"",
		"INT. KITCHEN - DAY                     1",
		"A biscuit tin on the counter.",
		"ANNA (30s) eyes it.",
		"INT. OPEN-PLAN OFFICE - CONTINUOUS     2",
		"BRAM (40s) wheels his chair past,",
		"a biscuit in his mouth.",
		"ANNA",
		"You didn't.",
		"BRAM",
		"I did.",
	}
	d := &font.Drawer{Dst: img, Src: image.Black, Face: face}
	for i := range 4 {
		for j, line := range lines {
			d.Dot = fixed.P(380, 340+(i*len(lines)+j)*58) // tight leading
			d.DrawString(line)
		}
	}
	ocr, _, done := builtInOCR()
	defer done()
	h, err := ocr.(interface {
		HOCRAt(context.Context, image.Image, float64) (string, error)
	}).HOCRAt(context.Background(), img, 300)
	if err != nil {
		t.Fatalf("reading a tight-leading page: %v", err)
	}
	for _, want := range []string{"KITCHEN", "biscuit", "counter", "OFFICE", "CONTINUOUS", "wheels"} {
		if !strings.Contains(h, want) {
			t.Errorf("tight-leading page read without %q", want)
		}
	}
}
