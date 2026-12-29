// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"os/exec"
	"strings"
	"sync"

	"github.com/LaPingvino/inquire/pdfread"
)

// ocrEngine is the OCR scanned pages are read with in lang (Lexington's
// code, "" English): tesseract if it is installed (with lang's data if
// it has it), else the built-in one (tompouce, English only:
// ocr_tompouce.go); engine names it, its version and the language it
// reads (the cache's key: pdfOCR); done frees it.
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
	return builtInOCR()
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
