// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"github.com/LaPingvino/inquire/pdfread"
	"hash"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// OCR reads a scanned page in seconds; a PDF read again (as Markdown
// after as a screenplay, or opened a second time) reads the same pages.
// cachedOCR keeps what OCR read of each page, its hOCR, by the page's
// image (its pixels, as OCR is given them), the resolution it was read
// at, and the OCR (the engine and its language): in memory for the
// session, and on disk in the user's cache folder (ocrCacheDir). What is
// kept is OCR's own output, not what Lexington makes of it, so a reading
// as prose or as a screenplay, and a later Lexington's, both use it.
type cachedOCR struct {
	ocr    pdfread.OCR
	engine string // the engine, its version and language: part of the key
}

// ocrEngineFor is the OCR of a language (ocrEngine; a test's counts).
var ocrEngineFor = ocrEngine

// pdfOCR reads scanned pages in lang (Lexington's code, "" English), a
// page read before from the cache; nil if there is no OCR. done frees it.
func pdfOCR(lang string) (pdfread.OCR, func()) {
	ocr, engine, done := ocrEngineFor(lang)
	if ocr == nil {
		return nil, nil
	}
	return cachedOCR{ocr: ocr, engine: engine}, done
}

// ocrCacheDir is the folder OCR's pages are kept in ("": none on disk).
var ocrCacheDir = func() string {
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "accolade", "ocr")
}

// ocrCacheLimit is as much as the cache folder holds; the pages used
// longest ago go first.
const ocrCacheLimit = 200 << 20

// ocrMemLimit is as much as the session keeps in memory.
const ocrMemLimit = 32 << 20

var ocrMem = struct {
	sync.Mutex
	m    map[string]string
	size int
}{m: map[string]string{}}

func (c cachedOCR) HOCR(ctx context.Context, img image.Image) (string, error) {
	return c.HOCRAt(ctx, img, 0)
}

// HOCRAt reads img at dpi if the OCR can be told it (tesseract), else as
// it reads it; a page read before comes from the cache.
func (c cachedOCR) HOCRAt(ctx context.Context, img image.Image, dpi float64) (string, error) {
	r, at := c.ocr.(pdfread.ResolutionOCR)
	scanDPI := dpi // the cleaning scales by it even if the OCR cannot be told
	if !at || dpi <= 0 {
		dpi = 0
	}
	key := ocrKey(c.engine, img, dpi)
	if h, ok := ocrCached(key); ok {
		return h, nil
	}
	// every backend reads the cleaned page (ocr_prep.go): spots
	// removed, skew straightened, dirty paper binarised by its
	// own paper level. The key above is the page as it came, so
	// the same scan read again hits the cache; the key's version
	// names the cleaning.
	clean := preprocessScan(img, scanDPI)
	var h string
	var err error
	if dpi > 0 {
		h, err = r.HOCRAt(ctx, clean, dpi)
	} else {
		h, err = c.ocr.HOCR(ctx, clean)
	}
	if err != nil || ctx.Err() != nil {
		return h, err
	}
	ocrKeep(key, h)
	return h, nil
}

// ocrKey is a page's key: the OCR, the resolution, the image's size and
// pixels.
func ocrKey(engine string, img image.Image, dpi float64) string {
	h := sha256.New()
	fmt.Fprintf(h, "accolade-ocr 2\n%s\n%.3f\n%v\n", engine, dpi, img.Bounds())
	hashPixels(h, img)
	return hex.EncodeToString(h.Sum(nil))
}

// hashPixels writes img's pixels to h: a row at a time for the kinds of
// image a PDF's scans come as, else pixel by pixel.
func hashPixels(h hash.Hash, img image.Image) {
	b := img.Bounds()
	rows := func(pix []byte, bpp int, offset func(x, y int) int) {
		fmt.Fprintf(h, "%T\n", img)
		for y := b.Min.Y; y < b.Max.Y; y++ {
			i := offset(b.Min.X, y)
			h.Write(pix[i : i+b.Dx()*bpp])
		}
	}
	switch m := img.(type) {
	case *image.Gray:
		rows(m.Pix, 1, m.PixOffset)
	case *image.RGBA:
		rows(m.Pix, 4, m.PixOffset)
	case *image.NRGBA:
		rows(m.Pix, 4, m.PixOffset)
	default:
		var px [8]byte
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl, a := img.At(x, y).RGBA()
				binary.LittleEndian.PutUint16(px[0:], uint16(r))
				binary.LittleEndian.PutUint16(px[2:], uint16(g))
				binary.LittleEndian.PutUint16(px[4:], uint16(bl))
				binary.LittleEndian.PutUint16(px[6:], uint16(a))
				h.Write(px[:])
			}
		}
	}
}

// ocrCached is a page OCR read before: from memory, else from the cache
// folder (marked used now, so it is kept longer).
func ocrCached(key string) (string, bool) {
	ocrMem.Lock()
	h, ok := ocrMem.m[key]
	ocrMem.Unlock()
	if ok {
		return h, true
	}
	dir := ocrCacheDir()
	if dir == "" {
		return "", false
	}
	p := filepath.Join(dir, key+".hocr")
	b, err := os.ReadFile(p)
	if err != nil {
		return "", false
	}
	now := time.Now()
	os.Chtimes(p, now, now)
	keepInMemory(key, string(b))
	return string(b), true
}

// ocrKeep keeps a page OCR read, in memory and in the cache folder
// (written under another name and moved into place, so a page is there
// whole or not at all). A folder that cannot be written keeps nothing.
func ocrKeep(key, h string) {
	keepInMemory(key, h)
	dir := ocrCacheDir()
	if dir == "" || os.MkdirAll(dir, 0o755) != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".page-*.tmp")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name()) // nothing once moved
	_, err = tmp.WriteString(h)
	if cerr := tmp.Close(); err != nil || cerr != nil {
		return
	}
	if os.Rename(tmp.Name(), filepath.Join(dir, key+".hocr")) == nil {
		pruneOCRCache(dir, ocrCacheLimit)
	}
}

func keepInMemory(key, h string) {
	ocrMem.Lock()
	defer ocrMem.Unlock()
	if ocrMem.size+len(h) > ocrMemLimit { // the disk has them
		clear(ocrMem.m)
		ocrMem.size = 0
	}
	if _, ok := ocrMem.m[key]; !ok {
		ocrMem.m[key] = h
		ocrMem.size += len(h)
	}
}

// pruneOCRCache lets the cache folder hold no more than limit: the pages
// used longest ago go.
func pruneOCRCache(dir string, limit int64) {
	type page struct {
		path string
		size int64
		used time.Time
	}
	var pages []page
	var all int64
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".hocr" {
			return nil
		}
		if info, err := d.Info(); err == nil {
			pages = append(pages, page{p, info.Size(), info.ModTime()})
			all += info.Size()
		}
		return nil
	})
	if all <= limit {
		return
	}
	slices.SortFunc(pages, func(a, b page) int { return a.used.Compare(b.used) })
	for _, p := range pages {
		if all <= limit {
			break
		}
		if os.Remove(p.path) == nil {
			all -= p.size
		}
	}
}
