// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build js && wasm

package main

import "github.com/LaPingvino/inquire/pdfread"

// ocrEngine is the OCR scanned pages are read with in the web
// version: the built-in one (tompouce, English only; its model
// fetched on the first scan: ocr_builtin_js.go). A browser has no
// installed model data to discover, as the desktop app does
// (ocr_other.go).
func ocrEngine(string) (pdfread.OCR, string, func()) { return builtInOCR() }

// ocrLanguages are the languages scanned pages can be read in: the
// built-in OCR's English.
func ocrLanguages() []string { return []string{"en"} }

// ocrInstalled is the languages Preferences names: English only.
var ocrInstalled = ocrLanguages
