// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"context"
	"github.com/LaPingvino/inquire/pdfread"
	"os/exec"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/LaPingvino/lexington/ocrwasm"
)

// ocrEngine is the OCR scanned pages are read with in lang (Lexington's
// code, "" English): tesseract if it is installed (with lang's data if
// it has it), else the built-in one (slower, English only); engine names
// it, its version and the language it reads (the cache's key: pdfOCR);
// done frees it.
func ocrEngine(lang string) (ocr pdfread.OCR, engine string, done func()) {
	if t, ok := pdfread.InstalledTesseract(); ok {
		if lang != "" && lang != "en" {
			t.UseLanguage(lang)
		}
		used := t.Language // the language's data it has, else English
		if used == "" {
			used = "eng"
		}
		return t, "tesseract " + tesseractVersion(t.Path) + " -l " + used, func() {}
	}
	o := ocrwasm.New()
	return o, "built-in, Lexington " + lexingtonVersion(), func() { o.Close(context.Background()) }
}

// tesseractVersion is the installed tesseract's version line: another
// tesseract reads a page anew.
var tesseractVersion = func() func(path string) string {
	var mu sync.Mutex
	known := map[string]string{}
	return func(path string) string {
		mu.Lock()
		defer mu.Unlock()
		if v, ok := known[path]; ok {
			return v
		}
		out, _ := exec.Command(path, "--version").CombinedOutput()
		v, _, _ := strings.Cut(string(out), "\n")
		known[path] = strings.TrimSpace(v)
		return known[path]
	}
}()

// lexingtonVersion is the version of the Lexington built in, whose
// built-in OCR reads the pages.
func lexingtonVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, m := range bi.Deps {
			if m.Path == "github.com/LaPingvino/lexington" {
				if m.Replace != nil {
					return m.Replace.Version
				}
				return m.Version
			}
		}
	}
	return ""
}

// ocrLanguages are the languages scanned pages can be read in, and whether
// tesseract reads them (the built-in OCR only reads English).
func ocrLanguages() ([]string, bool) {
	if t, ok := pdfread.InstalledTesseract(); ok {
		return t.Languages(), true
	}
	return []string{"en"}, false
}

// ocrInstalled is the OCR Preferences names: tesseract's version line and
// the languages it reads, if it is installed (else the built-in one,
// English only).
var ocrInstalled = func() (version string, langs []string, tesseract bool) {
	if t, ok := pdfread.InstalledTesseract(); ok {
		return tesseractVersion(t.Path), t.Languages(), true
	}
	return "", []string{"en"}, false
}
