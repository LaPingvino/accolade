// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build js && wasm

package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"sync"
	"syscall/js"

	"github.com/LaPingvino/inquire/pdfread"
	"github.com/LaPingvino/tompouce"
)

// In the browser the built-in OCR is tompouce too (ocr_tompouce.go),
// but its English model is not in the WebAssembly: 4 MB more on
// every load for a feature most visits never use. It is fetched the
// first time a scan is read, from the tessdata_fast project's own
// repository (which serves it with CORS open), checked against its
// hash (checkEngModel), and kept in the browser's Cache Storage, so
// later visits read scans offline. The desktop app embeds the same
// file (ocr_builtin_other.go).

// engModelURL is where the English model is fetched from: the
// tessdata_fast eng.traineddata, unmodified (LICENSING.md). What
// arrives is checked against engModelSHA256 before it is read with,
// so a changed file there is an error to fix here, never silently
// another model.
const engModelURL = "https://raw.githubusercontent.com/tesseract-ocr/tessdata_fast/main/eng.traineddata"

// engModelCache is the Cache Storage cache the model is kept in,
// beside the service worker's own (web/sw.js, same-origin only).
const engModelCache = "accolade-ocr-v1"

// lazyOCR is the browser's built-in OCR: tompouce over the English
// model, fetched on the first page read. One is shared by the whole
// session (browserOCR), so the model is fetched once however many
// PDFs are opened; a failed fetch is not kept, so the next page
// tries again.
type lazyOCR struct {
	mu  sync.Mutex
	ocr *tompouce.OCR // the model fetched and checked; nil until then
}

var browserOCR = &lazyOCR{}

func init() {
	ocrBrowserCacheSize = browserModelCacheSize
	ocrBrowserCacheClear = clearBrowserModelCache
}

// browserModelCacheSize is how much the browser's kept English
// model takes, and whether one is kept at all. It waits on the
// Cache Storage promises: call it off the UI goroutine.
func browserModelCacheSize() (int64, bool) {
	caches := js.Global().Get("caches")
	if !caches.Truthy() {
		return 0, false
	}
	ctx := context.Background()
	cache, err := awaitJS(ctx, caches.Call("open", engModelCache))
	if err != nil {
		return 0, false
	}
	resp, err := awaitJS(ctx, cache.Call("match", engModelURL))
	if err != nil || !resp.Truthy() {
		return 0, false
	}
	data, err := responseBytes(ctx, resp)
	if err != nil {
		return 0, false
	}
	return int64(len(data)), true
}

// clearBrowserModelCache forgets the kept model, and the reader
// over it: the next scan fetches it anew. Waits on promises, as
// browserModelCacheSize does.
func clearBrowserModelCache() error {
	browserOCR.mu.Lock()
	browserOCR.ocr = nil
	browserOCR.mu.Unlock()
	caches := js.Global().Get("caches")
	if !caches.Truthy() {
		return nil
	}
	_, err := awaitJS(context.Background(), caches.Call("delete", engModelCache))
	return err
}

// builtInOCR is the browser's built-in OCR, its engine string for
// the cache's key (the model named by its hash, as on the desktop),
// and done, which frees nothing: the shared reader stays for the
// session.
func builtInOCR() (pdfread.OCR, string, func()) {
	_, engine := tompouceOCR(nil)
	return browserOCR, engine, func() {}
}

func (l *lazyOCR) HOCR(ctx context.Context, img image.Image) (string, error) {
	return l.HOCRAt(ctx, img, 0)
}

// HOCRAt reads img at dpi, fetching the model first if no page has
// been read yet. It blocks its goroutine on the fetch; imports read
// in their own goroutine, and the Go runtime hands the page back to
// the browser while every goroutine waits, so the fetch completes.
func (l *lazyOCR) HOCRAt(ctx context.Context, img image.Image, dpi float64) (string, error) {
	o, err := l.reader(ctx)
	if err != nil {
		return "", err
	}
	return yieldingOCR{o}.HOCRAt(ctx, img, dpi)
}

// readStructured is HOCRAt's structured twin (ocr_structured.go):
// the model fetched first, then the page read with alternatives
// and the script's lexicon.
func (l *lazyOCR) readStructured(ctx context.Context, img image.Image, dpi float64, lexicon []string) (*tompouce.Page, error) {
	o, err := l.reader(ctx)
	if err != nil {
		return nil, err
	}
	return yieldingOCR{o}.readStructured(ctx, img, dpi, lexicon)
}

// reader is the tompouce reader over the fetched model, fetching
// and checking it the first time.
func (l *lazyOCR) reader(ctx context.Context) (*tompouce.OCR, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ocr != nil {
		return l.ocr, nil
	}
	data, err := fetchEngModel(ctx)
	if err != nil {
		return nil, err
	}
	if err := checkEngModel(data); err != nil {
		return nil, err
	}
	o, _ := tompouceOCR(data)
	l.ocr = o
	return o, nil
}

// fetchEngModel is the English model's bytes: the browser's cache
// if a visit before kept it there (and it still checks against its
// hash), else fetched, and kept in the cache for next time where
// the browser has one (a secure context; without, the model is
// fetched once a session and kept in memory).
func fetchEngModel(ctx context.Context) ([]byte, error) {
	caches := js.Global().Get("caches")
	if caches.Truthy() {
		if data, ok := cachedEngModel(ctx, caches); ok {
			return data, nil
		}
	}
	resp, err := awaitJS(ctx, js.Global().Call("fetch", engModelURL))
	if err != nil {
		return nil, fmt.Errorf(T("fetching the English OCR model: %w"), err)
	}
	if !resp.Get("ok").Bool() {
		return nil, fmt.Errorf(T("fetching the English OCR model: %s"), resp.Get("statusText").String())
	}
	if caches.Truthy() {
		keepEngModel(ctx, caches, resp.Call("clone"))
	}
	return responseBytes(ctx, resp)
}

// cachedEngModel is the model the browser kept, if it is there and
// still the model Accolade reads with.
func cachedEngModel(ctx context.Context, caches js.Value) ([]byte, bool) {
	cache, err := awaitJS(ctx, caches.Call("open", engModelCache))
	if err != nil {
		return nil, false
	}
	resp, err := awaitJS(ctx, cache.Call("match", engModelURL))
	if err != nil || !resp.Truthy() {
		return nil, false
	}
	data, err := responseBytes(ctx, resp)
	if err != nil || checkEngModel(data) != nil {
		return nil, false
	}
	return data, true
}

// keepEngModel puts a fetched response in the browser's cache, best
// effort: a browser that will not keep it (no room, no permission)
// still reads this session's scans.
func keepEngModel(ctx context.Context, caches, resp js.Value) {
	cache, err := awaitJS(ctx, caches.Call("open", engModelCache))
	if err != nil {
		return
	}
	_, _ = awaitJS(ctx, cache.Call("put", engModelURL, resp))
}

// responseBytes is a fetch response's body.
func responseBytes(ctx context.Context, resp js.Value) ([]byte, error) {
	buf, err := awaitJS(ctx, resp.Call("arrayBuffer"))
	if err != nil {
		return nil, fmt.Errorf(T("fetching the English OCR model: %w"), err)
	}
	data := make([]byte, buf.Get("byteLength").Int())
	js.CopyBytesToGo(data, js.Global().Get("Uint8Array").New(buf))
	return data, nil
}

// awaitJS waits for a JavaScript promise, or for ctx to end (the
// promise then settles unwatched; its callbacks free themselves
// when it does).
func awaitJS(ctx context.Context, promise js.Value) (js.Value, error) {
	type result struct {
		v   js.Value
		err error
	}
	done := make(chan result, 1)
	var then, fail js.Func
	then = js.FuncOf(func(_ js.Value, args []js.Value) any {
		then.Release()
		fail.Release()
		done <- result{v: args[0]}
		return nil
	})
	fail = js.FuncOf(func(_ js.Value, args []js.Value) any {
		then.Release()
		fail.Release()
		msg := args[0].Get("message")
		if msg.Truthy() {
			done <- result{err: errors.New(msg.String())}
		} else {
			done <- result{err: errors.New(args[0].String())}
		}
		return nil
	})
	promise.Call("then", then, fail)
	select {
	case r := <-done:
		return r.v, r.err
	case <-ctx.Done():
		return js.Undefined(), ctx.Err()
	}
}
