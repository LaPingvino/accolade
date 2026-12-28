// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package help

import (
	"embed"
	"sort"
	"strings"
)

// Translated help pages live in i18n/<tag>/<slug>.md, one file a page,
// English (the .md files beside this one) the source of truth. A page
// not yet translated falls back along the language's chain to English,
// and says so (Page.Translated false), so a reader is never silently
// shown English as if it were their language. The same files feed the
// app's Help tab and the online help, so the two cannot drift.
// Machine-drafted translations wait for a native speaker's check, like
// the interface languages (i18n/README.md at the repo root).

//go:embed all:i18n
var translated embed.FS

// helpFallback is a language that piggybacks on another before
// English, as in the interface and on the site.
var helpFallback = map[string]string{"pt-PT": "pt-BR"}

// HelpLanguages are the languages with any translated help page,
// English first.
func HelpLanguages() []string {
	ents, _ := translated.ReadDir("i18n")
	out := []string{"en"}
	for _, e := range ents {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out[1:])
	return out
}

// chain is lang, its piggyback, then English.
func chain(lang string) []string {
	out := []string{lang}
	for {
		fb, ok := helpFallback[out[len(out)-1]]
		if !ok {
			break
		}
		out = append(out, fb)
	}
	if out[len(out)-1] != "en" {
		out = append(out, "en")
	}
	return out
}

// GetIn is the page with slug in lang, falling back to English.
// Page.Lang names the language actually shown; Page.Translated is
// false when that is English but lang is not.
func GetIn(slug, lang string) (Page, bool) {
	if lang == "" {
		lang = "en"
	}
	for _, l := range chain(lang) {
		if l == "en" {
			p, ok := Get(slug)
			if ok {
				p.Lang = "en"
				p.Translated = lang == "en"
			}
			return p, ok
		}
		b, err := translated.ReadFile("i18n/" + l + "/" + slug + ".md")
		if err == nil {
			md := string(b)
			return Page{Slug: slug, Title: titleOf(md, slug),
				Cheat: strings.HasPrefix(slug, "cheat-"), Markdown: md,
				Lang: l, Translated: true}, true
		}
	}
	return Page{}, false
}

// PagesIn and CheatsIn are Pages and Cheats in lang.
func PagesIn(lang string) []Page {
	out := make([]Page, len(pageSlugs))
	for i, s := range pageSlugs {
		out[i], _ = GetIn(s, lang)
	}
	return out
}

func CheatsIn(lang string) []Page {
	out := make([]Page, len(cheatSlugs))
	for i, s := range cheatSlugs {
		out[i], _ = GetIn(s, lang)
	}
	return out
}

// Coverage counts lang's translated pages of all pages and sheets.
func Coverage(lang string) (done, total int) {
	for _, s := range append(append([]string{}, pageSlugs...), cheatSlugs...) {
		total++
		if p, ok := GetIn(s, lang); ok && p.Translated && lang != "en" {
			done++
		}
	}
	if lang == "en" {
		done = total
	}
	return done, total
}

// RTL reports whether lang is written right to left.
func RTL(lang string) bool {
	switch lang {
	case "ar", "he", "fa", "ur":
		return true
	}
	return false
}

// SiteLanguages are Accolade's interface languages (i18n/*.toml at the
// repo root), English first: the online help is written for each, with
// untranslated pages falling back to English and saying so. A test
// keeps this list in step with the interface files.
var SiteLanguages = []string{"en", "ar", "de", "eo", "es", "fr", "he", "hi",
	"id", "it", "ja", "ko", "nl", "pt-BR", "pt-PT", "ru", "tet", "tok", "zh-Hans"}

// LanguageName is a language's name in itself, for switchers.
var LanguageName = map[string]string{
	"en": "English", "ar": "العربية", "de": "Deutsch", "eo": "Esperanto",
	"es": "Español", "fr": "Français", "he": "עברית", "hi": "हिन्दी",
	"id": "Bahasa Indonesia", "it": "Italiano", "ja": "日本語", "ko": "한국어",
	"nl": "Nederlands", "pt-BR": "Português (Brasil)",
	"pt-PT": "Português (Portugal)", "ru": "Русский", "tet": "Tetun",
	"tok": "toki pona", "zh-Hans": "简体中文",
}
