// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/LaPingvino/inquire/pdfread"
	"github.com/LaPingvino/tompouce"
	"golang.org/x/text/language"
)

// The desktop OCR is tompouce alone: it reads the traineddata model
// data installed on this computer (tompouce's discovery: the usual
// tessdata folders, TESSDATA_PREFIX among them), so a language reads
// when its model data is installed, with no Tesseract program to
// install or run. English is built in besides (ocr_builtin_other.go),
// so it reads with nothing installed at all.

// ocrModelDirs are the folders model data is looked for in; nil is
// tompouce's own list (tompouce.DefaultModelDirs). A test's own.
var ocrModelDirs []string

// ocrEngine is the OCR scanned pages are read with in lang
// (Lexington's code, "" English): tompouce over the installed model
// for lang (its fallback or script model where it has no model of
// its own), else, for English, the built-in model; a language with
// no model here has no OCR (nil), never English read in its place.
// engine names the engine, its version, the language and the model
// it actually loaded, by hash (the cache's key: pdfOCR); done
// frees it.
func ocrEngine(lang string) (ocr pdfread.OCR, engine string, done func()) {
	if lang == "" {
		lang = "en"
	}
	o, err := tompouce.ForLanguage(lang, ocrModelDirs)
	if err != nil {
		if isEnglish(lang) {
			return builtInOCR()
		}
		return nil, "", func() {}
	}
	return yieldingOCR{o}, tompouceEngine(o), func() { o.Close(context.Background()) }
}

// isEnglish: lang names English, in any tag form ("en", "eng",
// "en-US", "en_GB"): the built-in model's language.
func isEnglish(lang string) bool {
	base, _, _ := strings.Cut(strings.ReplaceAll(lang, "_", "-"), "-")
	return strings.EqualFold(base, "en") || strings.EqualFold(base, "eng")
}

// ocrLanguages are the languages scanned pages can be read in:
// every language whose model data is installed here, and English,
// which is built in. Data that is no language to pick (osd, equ, a
// script model, a vertical or historical variant) is not listed; a
// script model still reads, through tompouce's fallback, a language
// with no model of its own.
func ocrLanguages() []string {
	langs := []string{"en"}
	for _, m := range ocrCatalog().Models {
		if tag := modelTag(m.Code); tag != "" && !slices.Contains(langs, tag) {
			langs = append(langs, tag)
		}
	}
	slices.Sort(langs)
	return langs
}

// ocrInstalled is the languages Preferences names: ocrLanguages, a
// test's own where it sets it.
var ocrInstalled = ocrLanguages

// modelTag is the language tag of a traineddata code: "fas" fa,
// "heb" he, "chi_sim" zh-Hans, "srp_latn" sr-Latn, "deu_latf"
// de-Latf; "" for data that is no language to pick.
func modelTag(code string) string {
	switch code {
	case "chi_sim":
		return "zh-Hans"
	case "chi_tra":
		return "zh-Hant"
	case "osd", "equ":
		return ""
	}
	if strings.Contains(code, "/") || strings.HasSuffix(code, "_vert") || strings.HasSuffix(code, "_old") {
		return ""
	}
	base, script, _ := strings.Cut(code, "_")
	b, err := language.ParseBase(base)
	if err != nil {
		return ""
	}
	tag := b.String()
	if script != "" {
		s, err := language.ParseScript(script)
		if err != nil {
			return ""
		}
		tag += "-" + s.String()
	}
	// canonical: he, not the deprecated iw
	return language.Make(tag).String()
}

// Discovering the models reads every model file to check it, which
// with a hundred languages installed is a lot to do each time the
// languages are asked for: the catalog is kept, and looked for
// anew only when the folders' model files change (a language
// installed while Accolade runs is offered then, as before).
var ocrCatalogKept struct {
	sync.Mutex
	fingerprint string
	catalog     *tompouce.ModelCatalog
}

func ocrCatalog() *tompouce.ModelCatalog {
	dirs := ocrModelDirs
	if dirs == nil {
		dirs = tompouce.DefaultModelDirs()
	}
	fingerprint := modelDirsFingerprint(dirs)
	ocrCatalogKept.Lock()
	defer ocrCatalogKept.Unlock()
	if ocrCatalogKept.catalog == nil || ocrCatalogKept.fingerprint != fingerprint {
		ocrCatalogKept.catalog = tompouce.DiscoverModels(dirs)
		ocrCatalogKept.fingerprint = fingerprint
	}
	return ocrCatalogKept.catalog
}

// modelDirsFingerprint names dirs and each model file in them, by
// size and when it changed: what discovering them afresh hangs on.
func modelDirsFingerprint(dirs []string) string {
	var b strings.Builder
	for _, dir := range dirs {
		for _, sub := range []string{"", "script"} {
			entries, err := os.ReadDir(filepath.Join(dir, sub))
			if err != nil {
				continue
			}
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".traineddata") {
					continue
				}
				size, changed := int64(-1), int64(0)
				if info, err := e.Info(); err == nil {
					size, changed = info.Size(), info.ModTime().UnixNano()
				}
				fmt.Fprintf(&b, "%s/%s/%s %d %d\n", dir, sub, e.Name(), size, changed)
			}
		}
	}
	return b.String()
}
