// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build js && wasm

package main

import "github.com/LaPingvino/inquire/pdfread"

// ocrEngine is the OCR scanned pages are read with in the web
// version: the built-in one (tompouce, English only; its model
// fetched on the first scan: ocr_builtin_js.go). There is no
// tesseract to prefer in a browser.
func ocrEngine(string) (pdfread.OCR, string, func()) { return builtInOCR() }

// ocrLanguages are the languages scanned pages can be read in: the
// built-in OCR's English, and tesseract does not read them.
func ocrLanguages() ([]string, bool) { return []string{"en"}, false }

// ocrInstalled is the OCR Preferences names: the built-in one,
// English only.
var ocrInstalled = func() (string, []string, bool) { return "", []string{"en"}, false }
