// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalesResolve(t *testing.T) {
	locales, tags, err := loadLocales(filepath.Join("..", "i18n"))
	if err != nil {
		t.Fatal(err)
	}
	en := locales["en"]
	for _, tag := range tags {
		strs := resolved(locales, tag)
		for k := range en.Strings {
			if strs[k] == "" {
				t.Errorf("%s: %s resolves empty", tag, k)
			}
			// %s verbs survive translation.
			if strings.Count(strs[k], "%s") != strings.Count(en.Strings[k], "%s") {
				t.Errorf("%s: %s has %d %%s, English %d", tag, k,
					strings.Count(strs[k], "%s"), strings.Count(en.Strings[k], "%s"))
			}
		}
	}
	// pt-PT piggybacks on pt-BR: a string it does not carry is pt-BR's.
	if locales["pt-PT"].Meta.Fallback != "pt-BR" {
		t.Error("pt-PT should piggyback on pt-BR")
	}
	pt := resolved(locales, "pt-PT")
	for k, v := range locales["pt-BR"].Strings {
		if _, own := locales["pt-PT"].Strings[k]; !own && pt[k] != v {
			t.Errorf("pt-PT %s = %q, want pt-BR's %q", k, pt[k], v)
		}
	}
	for _, tag := range []string{"ar", "he", "fa"} {
		if locales[tag].Meta.Dir != "rtl" {
			t.Errorf("%s should be rtl", tag)
		}
	}
}

func TestRenderEveryLocale(t *testing.T) {
	out := t.TempDir()
	if err := run("..", out, "vtest"); err != nil {
		t.Fatal(err)
	}
	locales, tags, _ := loadLocales(filepath.Join("..", "i18n"))
	_ = locales
	for _, tag := range tags {
		dir := out
		if tag != "en" {
			dir = filepath.Join(out, tag)
		}
		for _, page := range []string{"index.html", filepath.Join("fountain", "index.html")} {
			b, err := os.ReadFile(filepath.Join(dir, page))
			if err != nil {
				t.Errorf("%s %s: %v", tag, page, err)
				continue
			}
			if strings.Contains(string(b), "{{") {
				t.Errorf("%s %s: unrendered placeholder", tag, page)
			}
			if !strings.Contains(string(b), `lang="`+tag+`"`) {
				t.Errorf("%s %s: no lang attribute", tag, page)
			}
			if !strings.Contains(string(b), "langswitch") {
				t.Errorf("%s %s: no language switcher", tag, page)
			}
			// A language is named as itself in the switcher: its
			// machine-drafted status belongs in the translate
			// section, never in the language's name.
			if strings.Contains(string(b), "· draft</a>") {
				t.Errorf("%s %s: switcher marks a language draft", tag, page)
			}
		}
	}
	ar, _ := os.ReadFile(filepath.Join(out, "ar", "index.html"))
	if !strings.Contains(string(ar), `dir="rtl"`) {
		t.Error("Arabic landing is not dir=rtl")
	}
	if _, err := os.Stat(filepath.Join(out, "i18n", "en.txt")); err != nil {
		t.Error("no plain-text translator list:", err)
	}
}
