// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package help

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetInFallback(t *testing.T) {
	// A translated page comes back in its language.
	p, ok := GetIn("index", "nl")
	if !ok || !p.Translated || p.Lang != "nl" {
		t.Fatalf("nl index: %+v ok=%v", p, ok)
	}
	// An untranslated page falls back to English, visibly.
	p, ok = GetIn("production", "nl")
	if !ok || p.Translated || p.Lang != "en" {
		t.Fatalf("nl production should fall back: %+v ok=%v", p, ok)
	}
	// pt-PT piggybacks on pt-BR before English.
	p, _ = GetIn("index", "pt-PT")
	if !p.Translated || p.Lang != "pt-BR" {
		t.Fatalf("pt-PT index should piggyback: %+v", p)
	}
	// English is itself.
	p, _ = GetIn("index", "en")
	if !p.Translated || p.Lang != "en" {
		t.Fatalf("en index: %+v", p)
	}
	if _, ok := GetIn("no-such-page", "nl"); ok {
		t.Error("unknown slug reported found")
	}
}

func TestCoverage(t *testing.T) {
	for _, lang := range SiteLanguages {
		done, total := Coverage(lang)
		t.Logf("help coverage %s: %d/%d", lang, done, total)
		if done > total {
			t.Errorf("%s: %d > %d", lang, done, total)
		}
	}
}

// The online help's languages stay in step with the interface files.
func TestSiteLanguagesMatchInterface(t *testing.T) {
	ents, err := os.ReadDir(filepath.Join("..", "..", "i18n"))
	if err != nil {
		t.Skip(err)
	}
	want := map[string]bool{"en": true}
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".toml") {
			want[strings.TrimSuffix(e.Name(), ".toml")] = true
		}
	}
	for _, l := range SiteLanguages {
		if !want[l] {
			t.Errorf("SiteLanguages has %s, no interface file", l)
		}
		delete(want, l)
	}
	for l := range want {
		t.Errorf("interface language %s missing from SiteLanguages", l)
	}
}

func TestWriteSiteLocales(t *testing.T) {
	dir := t.TempDir()
	if err := WriteSite(dir, "vtest"); err != nil {
		t.Fatal(err)
	}
	nl, err := os.ReadFile(filepath.Join(dir, "nl", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(nl), `lang="nl"`) {
		t.Error("nl help page has no lang=nl")
	}
	prod, _ := os.ReadFile(filepath.Join(dir, "nl", "production.html"))
	if !strings.Contains(string(prod), "not translated yet") {
		t.Error("untranslated page does not say so")
	}
	ar, _ := os.ReadFile(filepath.Join(dir, "ar", "index.html"))
	if !strings.Contains(string(ar), `dir="rtl"`) {
		t.Error("Arabic help is not dir=rtl")
	}
}
