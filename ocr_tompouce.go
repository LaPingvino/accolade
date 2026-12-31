// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"sync/atomic"
	"time"

	"github.com/LaPingvino/inquire/pace"
	"github.com/LaPingvino/tompouce"
)

// The built-in OCR is tompouce (github.com/LaPingvino/tompouce, a
// pure-Go trace of Tesseract's LSTM engine). On the desktop it reads
// the traineddata model data installed on the computer, discovered
// where such data lives, and English from the tessdata_fast model
// embedded in the app where none is installed (ocr_other.go,
// ocr_builtin_other.go); in the browser that English model is
// fetched on the first scan and kept in the browser's cache
// (ocr_builtin_js.go), and English is all it reads. No Tesseract
// program is run, on either.

// engModelSHA256 is the English model's sha256: the tessdata_fast
// eng.traineddata, byte for byte (LICENSING.md). The browser checks
// what it fetched against it, and it names the model in the OCR
// cache's key (ocr_cache.go), so a changed model reads pages anew.
const engModelSHA256 = "7d4322bd2a7749724879683fc3912cb542f19906c83bcc1a52132556427170b2"

// The browser keeps its fetched English model in Cache Storage
// (ocr_builtin_js.go); Preferences shows and clears it through
// these, which only the browser sets. Nil on the desktop, where
// the model is embedded or installed and the page cache is a folder.
var (
	ocrBrowserCacheSize  func() (int64, bool)
	ocrBrowserCacheClear func() error
)

// tompouceOCR is the built-in reader over the English model in data
// (nil in the browser until the model is fetched: the engine string
// names the model by its hash either way), and the engine string the
// OCR cache keys on: the engine, its version, its language and the
// model's hash, from tompouce's own Info.
func tompouceOCR(data []byte) (*tompouce.OCR, string) {
	o := &tompouce.OCR{Language: "en", TrainingData: data, ModelCode: "eng"}
	return o, tompouceEngine(o)
}

// tompouceEngine is the engine string the OCR cache keys on for a
// tompouce reader: the engine, its version, the language asked for,
// the model it actually loaded (an installed model's code, a
// fallback's or a script model's where that is what reads) and that
// model's hash, from tompouce's own Info — so another model, or the
// same model read as another language, reads a page anew. The
// browser's reader, whose model is not fetched yet, is named by the
// hash it will be checked against.
func tompouceEngine(o *tompouce.OCR) string {
	info := o.Info()
	hash := info.ModelHash
	if hash == "" {
		hash = engModelSHA256
	}
	return fmt.Sprintf("built-in %s %s %s -l %s model sha256:%s", info.Name, info.Version, info.Language, o.ModelCode, hash)
}

// yieldingOCR is tompouce read with a Yield: after each line it hands
// the browser its page back for one event-loop turn (browserTurn, not
// a timer — a background tab clamps timers and the read crawled), so
// a page's seconds of OCR neither freeze the page nor stall when the
// tab is not looked at. Off the browser pace is off and it reads
// straight through.
type yieldingOCR struct{ o *tompouce.OCR }

func (y yieldingOCR) HOCR(ctx context.Context, img image.Image) (string, error) {
	return y.HOCRAt(ctx, img, 0)
}

func (y yieldingOCR) HOCRAt(ctx context.Context, img image.Image, dpi float64) (string, error) {
	page, err := y.readStructured(ctx, img, dpi, nil)
	if err != nil {
		return "", err
	}
	return page.HOCR(), nil
}

// readStructured is the page read through tompouce's structured
// API: alternatives per word and the script's lexicon biasing the
// decoder (ocr_structured.go), yielding per line as HOCRAt does.
func (y yieldingOCR) readStructured(ctx context.Context, img image.Image, dpi float64, lexicon []string) (*tompouce.Page, error) {
	return y.o.Read(ctx, img, &tompouce.Options{
		DPI: dpi, Yield: ocrYield,
		Alternatives: ocrAlternatives, Lexicon: lexicon,
	})
}

var ocrYieldLast atomic.Int64 // when ocrYield last turned (UnixNano)

// ocrYield is tompouce's per-line Yield: a turn about every pace.Work
// of reading, cheap between.
func ocrYield() {
	if !pace.On.Load() {
		return
	}
	now := time.Now().UnixNano()
	if last := ocrYieldLast.Load(); last != 0 && now-last < int64(pace.Work) {
		return
	}
	ocrYieldLast.Store(now)
	browserTurn()
}

// checkEngModel is whether data is the English model Accolade reads
// with, by its hash: what the browser fetched is checked before it
// is read with, so a changed or damaged download is an error, never
// silently another model.
func checkEngModel(data []byte) error {
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != engModelSHA256 {
		return fmt.Errorf(T("the English OCR model fetched is not the one Accolade reads with (sha256 %s, %d bytes)"), got, len(data))
	}
	return nil
}

// builtInOCRNote is the line under the language question and in
// Preferences: which languages are listed, and what would read
// more (on the desktop, a language's model data installed; in the
// browser, where the English model comes from).
func builtInOCRNote() string {
	if inBrowser {
		return T("The built-in OCR (tompouce) reads English only. Its English model is fetched the first time a scan is read and kept in the browser after that.")
	}
	return T("Only the languages whose model data is installed on this computer are listed, besides English, which is built in: install a language's traineddata to read others. The Tesseract program itself is not needed.")
}
