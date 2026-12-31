// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"github.com/LaPingvino/inquire/pdfread"
	"image"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// countingOCR reads every page as one line, counting the pages it read.
type countingOCR struct{ calls *atomic.Int32 }

const fakeHOCR = `<div class='ocr_page' title='bbox 0 0 200 260'><span class='ocr_line' title='bbox 20 40 180 60; x_size 20'>` +
	`<span class='ocrx_word' title='bbox 20 40 180 60'>HELLO</span></span></div>`

func (o countingOCR) HOCR(ctx context.Context, img image.Image) (string, error) {
	o.calls.Add(1)
	return fakeHOCR, nil
}

func (o countingOCR) HOCRAt(ctx context.Context, img image.Image, dpi float64) (string, error) {
	return o.HOCR(ctx, img)
}

// useCountingOCR has pdfOCR read with a counting OCR (its language in
// its name, as the built-in one's is), the cache in a folder of the test's,
// empty, the session's memory too.
func useCountingOCR(t *testing.T) *atomic.Int32 {
	var calls atomic.Int32
	engine, dir := ocrEngineFor, ocrCacheDir
	cache := t.TempDir()
	ocrEngineFor = func(lang string) (pdfread.OCR, string, func()) {
		return countingOCR{&calls}, "counting -l " + lang, func() {}
	}
	ocrCacheDir = func() string { return cache }
	forgetOCRMemory()
	t.Cleanup(func() { ocrEngineFor, ocrCacheDir = engine, dir; forgetOCRMemory() })
	return &calls
}

func forgetOCRMemory() {
	ocrMem.Lock()
	clear(ocrMem.m)
	ocrMem.size = 0
	ocrMem.Unlock()
}

// A scan read again — as Markdown after as a screenplay, or opened again
// after Accolade was closed — is not read with OCR again: each page once
// (Joop: switching the import redid the whole OCR). A changed scan, or
// another language, is read anew.
func TestOCRCache(t *testing.T) {
	calls := useCountingOCR(t)
	path := filepath.Join(t.TempDir(), "scan.pdf")
	os.WriteFile(path, imagePDF(3, 0), 0o644)
	ctx := context.Background()

	if _, _, err := importPDF(ctx, path, nil, "en", false, false, nil); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 3 {
		t.Fatalf("3 pages read with OCR %d times", n)
	}
	if _, _, err := importProsePDF(ctx, path, "en", false, nil); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 3 {
		t.Errorf("read as Markdown after as a screenplay: OCR read %d pages again", n-3)
	}
	forgetOCRMemory() // another session: from the cache folder
	if _, _, err := importPDF(ctx, path, nil, "en", false, false, nil); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 3 {
		t.Errorf("opened again in another session: OCR read %d pages again", n-3)
	}

	os.WriteFile(path, imagePDF(3, 7), 0o644) // other pixels
	if _, _, err := importProsePDF(ctx, path, "en", false, nil); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 6 {
		t.Errorf("a changed scan: %d pages read with OCR, want 3", n-3)
	}
	if _, _, err := importProsePDF(ctx, path, "de", false, nil); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 9 {
		t.Errorf("another language: %d pages read with OCR, want 3", n-6)
	}
}

// The cache folder holds no more than its limit, the pages used longest
// ago dropped first, and no file half written.
func TestOCRCacheLimit(t *testing.T) {
	dir := t.TempDir()
	old := time.Now().Add(-time.Hour)
	for i, name := range []string{"a", "b", "c"} {
		p := filepath.Join(dir, name+".hocr")
		os.WriteFile(p, make([]byte, 100), 0o644)
		when := old.Add(time.Duration(i) * time.Minute)
		os.Chtimes(p, when, when)
	}
	pruneOCRCache(dir, 250)
	for name, kept := range map[string]bool{"a": false, "b": true, "c": true} {
		if _, err := os.Stat(filepath.Join(dir, name+".hocr")); (err == nil) != kept {
			t.Errorf("%s kept: %v, want %v", name, err == nil, kept)
		}
	}

	calls := useCountingOCR(t)
	ocr, _ := pdfOCR("en")
	img := image.NewGray(image.Rect(0, 0, 10, 10))
	ocr.HOCR(context.Background(), img)
	entries, _ := os.ReadDir(ocrCacheDir())
	if len(entries) != 1 || filepath.Ext(entries[0].Name()) != ".hocr" || calls.Load() != 1 {
		t.Errorf("the cache folder holds %v after one page", entries)
	}
}
