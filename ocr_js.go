// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build js && wasm

package main

import "github.com/LaPingvino/inquire/pdfread"

// ocrEngine: none in the web version (OCR is a WebAssembly program
// itself, several megabytes); scanned pages are left out, the desktop app
// reads them.
func ocrEngine(string) (pdfread.OCR, string, func()) { return nil, "", nil }

// ocrLanguages: none, as there is no OCR.
func ocrLanguages() ([]string, bool) { return nil, false }

// ocrInstalled: the browser has no OCR.
var ocrInstalled = func() (string, []string, bool) { return "", nil, false }
