// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"context"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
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
// keys on names the engine, its version, the language and the
// model's hash, and a page reads.
func TestBuiltInOCR(t *testing.T) {
	if err := checkEngModel(engModel); err != nil {
		t.Errorf("the embedded model: %v", err)
	}
	ocr, engine, done := builtInOCR()
	defer done()
	want := "built-in tompouce " + tompouce.Version + " en -l eng model sha256:" + engModelSHA256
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
	// the cache's key carries the model hash: the same page under
	// another model is read anew, not served this model's reading
	other := strings.Replace(engine, engModelSHA256, strings.Repeat("0", 64), 1)
	if ocrKey(engine, img, 0, "") == ocrKey(other, img, 0, "") {
		t.Error("the cache key does not tell two models apart")
	}
}

// Desktop OCR discovers the model data installed here and reads it
// with tompouce, no Tesseract program: the languages offered are
// the installed models' (fas is fa) and built-in English, data
// that is no language (osd, a script model) is not offered, a
// language with no model has no OCR (never English in its place),
// and English reads from the built-in model where none is
// installed. The model files here are the embedded English one
// under other names: what is checked is the wiring, not Persian.
func TestOCRInstalledModels(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"fas.traineddata", "osd.traineddata", "script/Latin.traineddata"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), engModel, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	was := ocrModelDirs
	ocrModelDirs = []string{dir}
	t.Cleanup(func() { ocrModelDirs = was })

	if langs := ocrLanguages(); !slices.Equal(langs, []string{"en", "fa"}) {
		t.Errorf("the languages offered: %v, want [en fa]", langs)
	}
	ocr, engine, done := ocrEngine("fa")
	if ocr == nil {
		t.Fatal("fa, whose model is installed, has no OCR")
	}
	defer done()
	want := "built-in tompouce " + tompouce.Version + " fa -l fas model sha256:" + engModelSHA256
	if engine != want {
		t.Errorf("the engine string: %q, want %q", engine, want)
	}
	if ocr, _, _ := ocrEngine("he"); ocr != nil {
		t.Error("he, with no model installed, is read anyway (English in its place?)")
	}
	// English with no English model installed: the built-in one
	ocr, engine, done = ocrEngine("en")
	if ocr == nil || !strings.HasSuffix(engine, "model sha256:"+engModelSHA256) {
		t.Errorf("English without an installed model: %v, %q", ocr != nil, engine)
	}
	done()
	// and with nothing installed at all, English still, fa no longer
	ocrModelDirs = []string{t.TempDir()}
	if langs := ocrLanguages(); !slices.Equal(langs, []string{"en"}) {
		t.Errorf("with nothing installed: %v, want [en]", langs)
	}
	if ocr, _, done := ocrEngine(""); ocr == nil {
		t.Error("English with nothing installed has no OCR")
	} else {
		done()
	}
	// English in tag form reads built-in too (en-US/en-GB missed the
	// fallback when no system tessdata is installed)
	for _, lang := range []string{"en-US", "en-GB", "en_GB", "eng"} {
		if ocr, _, done := ocrEngine(lang); ocr == nil {
			t.Errorf("%s with nothing installed has no OCR", lang)
		} else {
			done()
		}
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
