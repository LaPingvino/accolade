// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

// Command gen renders Accolade's landing page and Fountain cheat sheet
// in every language of site/i18n: one JSON file a language (meta +
// strings), English the source and the fallback. A language may
// piggyback on another (meta.fallback, as pt-PT on pt-BR) and carry
// only the strings that differ; anything missing falls back along the
// chain to English. Adding a language is adding one file.
//
// Usage: gen -site site -out dist/web -version v1.2.3
// English lands at the root, other languages under <tag>/, each with
// its fountain/ cheat sheet. The plain-text list translators fill in
// is written to i18n/en.txt.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/LaPingvino/accolade/docs/help"
)

type locale struct {
	Tag     string            `json:"-"`
	Meta    meta              `json:"meta"`
	Strings map[string]string `json:"strings"`
}

type meta struct {
	Name     string `json:"name"`
	English  string `json:"english"`
	Dir      string `json:"dir"`
	Draft    bool   `json:"draft"`
	Fallback string `json:"fallback"`
}

func loadLocales(dir string) (map[string]*locale, []string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	out := map[string]*locale{}
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, nil, err
		}
		var l locale
		if err := json.Unmarshal(b, &l); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		l.Tag = strings.TrimSuffix(e.Name(), ".json")
		if l.Meta.Dir == "" {
			l.Meta.Dir = "ltr"
		}
		out[l.Tag] = &l
	}
	if _, ok := out["en"]; !ok {
		return nil, nil, fmt.Errorf("no en.json: English is the source")
	}
	// Every key must be an English key, so a typo cannot silently
	// ship an untranslated string.
	for tag, l := range out {
		for k := range l.Strings {
			if _, ok := out["en"].Strings[k]; !ok {
				return nil, nil, fmt.Errorf("%s: unknown key %q (not in en.json)", tag, k)
			}
		}
		if l.Meta.Fallback != "" {
			if _, ok := out[l.Meta.Fallback]; !ok {
				return nil, nil, fmt.Errorf("%s: fallback %q has no file", tag, l.Meta.Fallback)
			}
		}
	}
	tags := make([]string, 0, len(out))
	for t := range out {
		tags = append(tags, t)
	}
	sort.Slice(tags, func(i, j int) bool {
		if tags[i] == "en" {
			return true
		}
		if tags[j] == "en" {
			return false
		}
		return tags[i] < tags[j]
	})
	return out, tags, nil
}

// resolved is a locale's strings with its fallback chain applied,
// English last.
func resolved(locales map[string]*locale, tag string) map[string]string {
	out := map[string]string{}
	var chain []string
	for t := tag; ; {
		chain = append(chain, t)
		fb := locales[t].Meta.Fallback
		if fb == "" || fb == t {
			break
		}
		t = fb
	}
	if chain[len(chain)-1] != "en" {
		chain = append(chain, "en")
	}
	for i := len(chain) - 1; i >= 0; i-- {
		for k, v := range locales[chain[i]].Strings {
			out[k] = v
		}
	}
	return out
}

var placeholderRE = regexp.MustCompile(`\{\{([a-zA-Z0-9_.]+)\}\}`)

// render substitutes {{key}} placeholders; special keys (lang, dir,
// root, switcher, hreflang, jsstrings, sheet, version) come from
// special, the rest from strings, HTML-escaped.
func render(tmpl string, strings_ map[string]string, special map[string]string) (string, error) {
	var missing []string
	out := placeholderRE.ReplaceAllStringFunc(tmpl, func(m string) string {
		key := placeholderRE.FindStringSubmatch(m)[1]
		if v, ok := special[key]; ok {
			return v
		}
		if v, ok := strings_[key]; ok {
			return html.EscapeString(v)
		}
		missing = append(missing, key)
		return m
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("no string for %s", strings.Join(missing, ", "))
	}
	return out, nil
}

const siteBase = "https://lapingvino.github.io/accolade/"

// switcher is the language menu: a details element, no JavaScript.
// hrefFor names another language's page relative to this one. A
// language is named as itself, full stop: that its translation is
// machine-drafted (Meta.Draft) is said in the translate section and
// the i18n README, never in the language's name.
func switcher(locales map[string]*locale, tags []string, current string, hrefFor func(tag string) string) string {
	var b strings.Builder
	cur := locales[current]
	fmt.Fprintf(&b, `<details class="langswitch"><summary aria-label="%s">🌐 <span class="langname">%s</span></summary><div class="menu">`,
		html.EscapeString(cur.Meta.Name), html.EscapeString(cur.Meta.Name))
	for _, t := range tags {
		l := locales[t]
		curAttr := ""
		if t == current {
			curAttr = ` aria-current="true"`
		}
		fmt.Fprintf(&b, `<a href="%s" hreflang="%s" lang="%s"%s>%s</a>`,
			hrefFor(t), t, t, curAttr, html.EscapeString(l.Meta.Name))
	}
	b.WriteString(`</div></details>`)
	return b.String()
}

func hreflang(tags []string, path string) string {
	var b strings.Builder
	for _, t := range tags {
		href := siteBase + path
		if t != "en" {
			href = siteBase + t + "/" + path
		}
		fmt.Fprintf(&b, "<link rel=\"alternate\" hreflang=\"%s\" href=\"%s\">\n", t, href)
	}
	fmt.Fprintf(&b, "<link rel=\"alternate\" hreflang=\"x-default\" href=\"%s%s\">", siteBase, path)
	return b.String()
}

// plainTextList is what a translator fills in and sends to the bug
// tracker: no code, partial is fine.
func plainTextList(en *locale) string {
	keys := make([]string, 0, len(en.Strings))
	for k := range en.Strings {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("Accolade website translation\n" +
		"============================\n\n" +
		"Language (name in itself / English name):\n" +
		"Tag (e.g. nl, pt-BR), if you know it:\n" +
		"Direction (ltr or rtl):\n" +
		"Piggyback on another language instead of repeating it? Which:\n\n" +
		"Fill in as many lines as you like; the rest falls back to English.\n" +
		"Keep %s where it appears, and product names (Accolade, Fountain,\n" +
		"Final Draft, Plan 9, ReactOS, GitHub, Vim, Helix) as they are.\n" +
		"Send the filled list to https://github.com/LaPingvino/accolade/issues/new\n\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "%s\n  en: %s\n  you: \n\n", k, en.Strings[k])
	}
	return b.String()
}

func main() {
	site := flag.String("site", "site", "the site folder (templates and i18n/)")
	out := flag.String("out", "dist/web", "where the rendered site goes")
	version := flag.String("version", "dev", "Accolade's version, for the cheat sheet footer")
	flag.Parse()
	if err := run(*site, *out, *version); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run(siteDir, outDir, version string) error {
	locales, tags, err := loadLocales(filepath.Join(siteDir, "i18n"))
	if err != nil {
		return err
	}
	landing, err := os.ReadFile(filepath.Join(siteDir, "index.html"))
	if err != nil {
		return err
	}
	fountain, err := os.ReadFile(filepath.Join(siteDir, "fountain.html"))
	if err != nil {
		return err
	}
	sheet, err := help.FountainSheetBody()
	if err != nil {
		return err
	}
	for _, tag := range tags {
		l := locales[tag]
		strs := resolved(locales, tag)
		root, dir := "", outDir
		if tag != "en" {
			root, dir = "../", filepath.Join(outDir, tag)
		}
		js, _ := json.Marshal(strs)
		page, err := render(string(landing), strs, map[string]string{
			"lang": tag, "dir": l.Meta.Dir, "root": root,
			"hreflang":  hreflang(tags, ""),
			"jsstrings": string(js),
			"switcher": switcher(locales, tags, tag, func(t string) string {
				if t == "en" {
					return root + "./"
				}
				return root + t + "/"
			}),
		})
		if err != nil {
			return fmt.Errorf("%s landing: %w", tag, err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "fountain"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(page), 0o644); err != nil {
			return err
		}
		froot := "../" // from <tag>/fountain/ or fountain/ to the language root
		fstrs := map[string]string{}
		for k, v := range strs {
			fstrs[k] = v
		}
		fstrs["fountain.footer"] = fmt.Sprintf(strs["fountain.footer"], version)
		page, err = render(string(fountain), fstrs, map[string]string{
			"lang": tag, "dir": l.Meta.Dir, "root": root + froot,
			"langroot": froot,
			"hreflang": hreflang(tags, "fountain/"),
			"sheet":    sheet,
			"version":  html.EscapeString(version),
			"switcher": switcher(locales, tags, tag, func(t string) string {
				if t == "en" {
					return root + "../fountain/"
				}
				return root + "../" + t + "/fountain/"
			}),
		})
		if err != nil {
			return fmt.Errorf("%s fountain: %w", tag, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "fountain", "index.html"), []byte(page), 0o644); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Join(outDir, "i18n"), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, "i18n", "en.txt"),
		[]byte(plainTextList(locales["en"])), 0o644)
}
