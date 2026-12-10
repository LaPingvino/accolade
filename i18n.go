// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/BurntSushi/toml"
	"github.com/jeandeaual/go-locale"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/inquire/formats"
	"github.com/LaPingvino/lexington/msgs"
)

// The interface's languages. English is the source: every string the
// interface shows is written in English in the code, through T (a
// message, with fmt's verbs for what is filled in) or TN (one with a
// count), and the English is the key a language's file translates:
//
//	w.setStatus(T("Saved %s", name))
//	TN(n, "%d scene", "%d scenes")
//
// The command registry's labels and tips stay English where they are
// defined and are translated where they are shown (labelIn, tipIn,
// ribbonLabelIn: commands.go). Each language is a file in i18n/
// (i18n/README.md); a language falls back to the one its file names,
// then to English, string by string. TestI18nStrings (i18n_test.go)
// fails on an interface string that is not given to T, and on a
// translation whose verbs differ from its English.

//go:embed i18n/*.toml
var i18nFiles embed.FS

// uiLanguagePref is the setting: a language's tag (i18n/<tag>.toml), or
// "" for the system's.
const uiLanguagePref = "interface-language"

// uiLang is one language's file.
type uiLang struct {
	tag      string
	name     string // in itself ("Português (Brasil)")
	english  string // its English name
	fallback string // the language it falls back to before English, if any
	messages map[string]uiMessage
}

// uiMessage is one translation: text, or a plural's forms by CLDR
// category (zero, one, two, few, many, other).
type uiMessage struct {
	text  string
	forms map[string]string
}

var i18n struct {
	sync.RWMutex
	langs   map[string]*uiLang
	current string            // the language shown, "en" for English
	chain   []*uiLang         // current, then its fallbacks (not English)
	back    map[string]string // a shown string to its English (fromUI)
	listed  map[string]string // the same, from options shown (trAll): asked first
}

// systemLanguages are the system's languages, most wanted first ("pt_BR",
// "en-US"); the tests' are English (TestMain).
var systemLanguages = func() []string {
	systemLocales.Do(func() {
		systemLocales.l, _ = locale.GetLocales()
	})
	return systemLocales.l
}

// systemLocales are the system's, read once: before fyneLanguage sets
// $LANGUAGE for Fyne (Preferences' "The system's (…)" is the system's).
var systemLocales struct {
	sync.Once
	l []string
}

// loadUILanguages reads the embedded language files.
func loadUILanguages() map[string]*uiLang {
	out := map[string]*uiLang{}
	files, _ := fs.Glob(i18nFiles, "i18n/*.toml")
	for _, f := range files {
		l, err := parseUILang(f)
		if err != nil {
			fyne.LogError("interface language "+f, err)
			continue
		}
		out[l.tag] = l
	}
	return out
}

func parseUILang(file string) (*uiLang, error) {
	data, err := i18nFiles.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Meta struct {
			Name     string `toml:"name"`
			English  string `toml:"english"`
			Fallback string `toml:"fallback"`
		} `toml:"meta"`
		Messages map[string]any `toml:"messages"`
	}
	if _, err := toml.Decode(string(data), &raw); err != nil {
		return nil, err
	}
	l := &uiLang{
		tag:      strings.TrimSuffix(path.Base(file), ".toml"),
		name:     raw.Meta.Name,
		english:  raw.Meta.English,
		fallback: raw.Meta.Fallback,
		messages: map[string]uiMessage{},
	}
	for k, v := range raw.Messages {
		switch v := v.(type) {
		case string:
			if v != "" {
				l.messages[k] = uiMessage{text: v}
			}
		case map[string]any:
			m := uiMessage{forms: map[string]string{}}
			for cat, f := range v {
				if s, ok := f.(string); ok && s != "" {
					m.forms[cat] = s
				}
			}
			if len(m.forms) > 0 {
				l.messages[k] = m
			}
		}
	}
	return l, nil
}

func uiLangs() map[string]*uiLang {
	i18n.Lock()
	defer i18n.Unlock()
	if i18n.langs == nil {
		i18n.langs = loadUILanguages()
	}
	return i18n.langs
}

// uiLanguages are the interface's languages, English first, then by tag.
func uiLanguages() []*uiLang {
	all := uiLangs()
	out := []*uiLang{{tag: "en", name: "English", english: "English"}}
	tags := make([]string, 0, len(all))
	for t := range all {
		tags = append(tags, t)
	}
	slices.Sort(tags)
	for _, t := range tags {
		out = append(out, all[t])
	}
	return out
}

// matchUILanguage is the interface language for a system locale or tag
// ("pt_BR.UTF-8", "pt-BR", "eo"): the language itself, else its base
// language's, else "" for none.
func matchUILanguage(loc string) string {
	loc, _, _ = strings.Cut(loc, ".")
	loc, _, _ = strings.Cut(loc, "@")
	loc = strings.ReplaceAll(loc, "_", "-")
	if loc == "" || loc == "C" || loc == "POSIX" {
		return ""
	}
	all := uiLangs()
	base, region, _ := strings.Cut(loc, "-")
	base = strings.ToLower(base)
	if base == "en" {
		return "en"
	}
	if region != "" {
		for t := range all {
			if strings.EqualFold(t, base+"-"+region) {
				return t
			}
		}
		// a script tag (zh-Hans-CN, hi-Latn): the language's file with it
		for t := range all {
			if strings.HasPrefix(strings.ToLower(loc), strings.ToLower(t)+"-") {
				return t
			}
		}
	}
	if _, ok := all[base]; ok {
		return base
	}
	// the base language in a region of its own: pt is Portugal's (pt-PT),
	// zh Simplified's; the first by tag otherwise
	pref := map[string]string{"pt": "pt-PT", "zh": "zh-Hans"}
	if t, ok := pref[base]; ok {
		if _, ok := all[t]; ok {
			return t
		}
	}
	tags := []string{}
	for t := range all {
		if strings.HasPrefix(t, base+"-") {
			tags = append(tags, t)
		}
	}
	if len(tags) > 0 {
		slices.Sort(tags)
		return tags[0]
	}
	return ""
}

// systemUILanguage is the system's language as the interface has one,
// English if none.
func systemUILanguage() string {
	for _, l := range systemLanguages() {
		if t := matchUILanguage(l); t != "" {
			return t
		}
	}
	return "en"
}

// uiLanguageFor is the language a setting asks for: its own, or the
// system's for "" (or one Accolade has not).
func uiLanguageFor(setting string) string {
	if setting != "" {
		if t := matchUILanguage(setting); t != "" {
			return t
		}
	}
	return systemUILanguage()
}

// setUILanguage makes tag ("en", "pt-BR") the interface's language:
// what is made from now on is in it (Preferences says what shows it at
// once). Fyne's own words (OK, Cancel, the file dialogs') follow.
func setUILanguage(tag string) {
	all := uiLangs()
	i18n.Lock()
	i18n.current = "en"
	i18n.chain = nil
	i18n.back = map[string]string{}
	i18n.listed = map[string]string{}
	seen := map[string]bool{}
	for t := tag; t != "" && t != "en" && !seen[t]; {
		seen[t] = true
		l, ok := all[t]
		if !ok {
			break
		}
		if i18n.current == "en" {
			i18n.current = t
		}
		i18n.chain = append(i18n.chain, l)
		t = l.fallback
	}
	// the way back from what is shown to its English: the first language
	// in the chain to have a string wins, as T has it
	for k := len(i18n.chain) - 1; k >= 0; k-- {
		for en, m := range i18n.chain[k].messages {
			if m.text != "" {
				i18n.back[m.text] = en
			}
		}
	}
	current := i18n.current
	i18n.Unlock()
	interfaceRTL.Store(rtlLanguage(current))
	fyneLanguage(current)
}

// interfaceRTL is whether the interface's language reads right to left:
// set with the language, read by every layout (rtl).
var interfaceRTL atomic.Bool

// rtl reports whether the interface's language reads right to left
// (Arabic, Hebrew): the one switch the interface mirrors by (rtl.go).
// English and every left-to-right language leave everything as it was.
func rtl() bool { return interfaceRTL.Load() }

// rtlLanguage tells whether a language's tag ("ar", "he-IL") is one of a
// right-to-left script's.
func rtlLanguage(tag string) bool {
	base, _, _ := strings.Cut(tag, "-")
	switch base {
	case "ar", "he", "fa", "ur", "yi", "ps", "sd", "ug", "dv", "ckb":
		return true
	}
	return false
}

// uiLanguage is the interface's language now ("en" for English).
func uiLanguage() string {
	i18n.RLock()
	defer i18n.RUnlock()
	if i18n.current == "" {
		return "en"
	}
	return i18n.current
}

// lookup is the translation of en in the current language, if any.
func lookup(en string) (uiMessage, bool) {
	i18n.RLock()
	defer i18n.RUnlock()
	for _, l := range i18n.chain {
		if m, ok := l.messages[en]; ok {
			return m, true
		}
	}
	return uiMessage{}, false
}

// T is an interface string in the interface's language: format, an
// English message (its own key), with fmt's verbs filled in by a. A
// translation may take the arguments in another order (%[2]s).
func T(format string, a ...any) string {
	s := format
	m, found := lookup(format)
	if len(a) == 0 && !found {
		if c, ok := composedOf(format); ok {
			return remade(c) // made in English (inEnglish): made again
		}
	}
	if found {
		if m.text != "" {
			s = m.text
		} else if f := m.forms["other"]; f != "" {
			s = f
		}
	}
	if len(a) == 0 || s != format && !strings.Contains(s, "%") {
		return s // a translation may say it without the arguments
	}
	if i18nEnglish.on.Load() {
		out := fmt.Sprintf(s, a...)
		i18nEnglish.mu.Lock()
		i18nEnglish.composed[out] = composed{format, slices.Clone(a)}
		i18nEnglish.mu.Unlock()
		return out
	}
	return fmt.Sprintf(s, a...)
}

// remade is a string inEnglish made, made again in the interface's
// language: its format and its arguments translated (a command's label
// in another's: Select All %s of Character Cues). Only these: elsewhere
// an argument is the script's (a character named Blue stays Blue).
func remade(c composed) string {
	a := slices.Clone(c.args)
	for i, x := range a {
		if str, ok := x.(string); ok {
			if cc, ok := composedOf(str); ok {
				a[i] = remade(cc)
			} else if _, ok := lookup(str); ok {
				a[i] = T(str)
			}
		}
	}
	return T(c.format, a...)
}

// composed is a string T made from a format and its arguments.
type composed struct {
	format string
	args   []any
}

// i18nEnglish: while on (inEnglish), T makes English and keeps what it
// made from what, so that the string is made again in the language T is
// asked for it in.
var i18nEnglish struct {
	sync.Mutex              // one inEnglish at a time
	on         atomic.Bool  // T makes English now
	mu         sync.RWMutex // composed's
	composed   map[string]composed
}

func composedOf(s string) (composed, bool) {
	i18nEnglish.mu.RLock()
	defer i18nEnglish.mu.RUnlock()
	c, ok := i18nEnglish.composed[s]
	return c, ok
}

// inEnglish runs f with the interface in English: the command registry
// is made so (commands), its labels the English that T translates where
// they are shown, and its labels made from others ("Select All %s") made
// again then.
func inEnglish(f func()) {
	i18nEnglish.Lock()
	defer i18nEnglish.Unlock()
	i18nEnglish.mu.Lock()
	if i18nEnglish.composed == nil {
		i18nEnglish.composed = map[string]composed{}
	}
	i18nEnglish.mu.Unlock()
	i18n.Lock()
	chain, current := i18n.chain, i18n.current
	i18n.chain, i18n.current = nil, "en"
	i18n.Unlock()
	i18nEnglish.on.Store(true)
	defer func() {
		i18nEnglish.on.Store(false)
		i18n.Lock()
		i18n.chain, i18n.current = chain, current
		i18n.Unlock()
	}()
	f()
}

// TN is a message with a count: one and other are its English forms
// ("%d scene", "%d scenes"), other the key; a are its arguments, n
// alone if none. A translation has the forms its language's plural
// rules ask for (pluralCategory).
func TN(n int, one, other string, a ...any) string {
	if len(a) == 0 {
		a = []any{n}
	}
	s := other
	if n == 1 {
		s = one
	}
	if m, ok := lookup(other); ok {
		if m.forms != nil {
			cat := pluralCategory(uiLanguage(), n)
			if f := m.forms[cat]; f != "" {
				s = f
			} else if f := m.forms["other"]; f != "" {
				s = f
			}
		} else if m.text != "" {
			s = m.text
		}
	}
	if !strings.Contains(s, "%") {
		return s // a form without the number ("one" in Arabic: مشهد واحد)
	}
	return fmt.Sprintf(s, a...)
}

// trAll is T of each of a list's strings (a Select's options).
func trAll(list []string) []string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = T(s)
	}
	// the way back from these options first (fromUI): two English words
	// may share a translation, the one shown here is this list's
	i18n.Lock()
	if i18n.listed == nil {
		i18n.listed = map[string]string{}
	}
	for i, s := range list {
		if out[i] != s {
			i18n.listed[out[i]] = s
		}
	}
	i18n.Unlock()
	return out
}

// fromUI is the English of a string the interface shows (a Select's
// option, as T made it), or s itself.
func fromUI(s string) string {
	i18n.RLock()
	defer i18n.RUnlock()
	if en, ok := i18n.listed[s]; ok {
		return en
	}
	if en, ok := i18n.back[s]; ok {
		return en
	}
	return s
}

// pluralCategory is n's CLDR plural category in a language: "one",
// "other", and for some "zero", "two", "few", "many".
func pluralCategory(tag string, n int) string {
	base, _, _ := strings.Cut(tag, "-")
	if n < 0 {
		n = -n
	}
	switch base {
	case "zh", "ja", "ko", "id", "tok", "tet":
		return "other"
	case "fr", "hi":
		if n <= 1 {
			return "one"
		}
		return "other"
	case "pt":
		if tag == "pt-PT" {
			if n == 1 {
				return "one"
			}
			return "other"
		}
		if n <= 1 {
			return "one"
		}
		return "other"
	case "ru":
		switch {
		case n%10 == 1 && n%100 != 11:
			return "one"
		case n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14):
			return "few"
		}
		return "many"
	case "ar":
		switch {
		case n == 0:
			return "zero"
		case n == 1:
			return "one"
		case n == 2:
			return "two"
		case n%100 >= 3 && n%100 <= 10:
			return "few"
		case n%100 >= 11:
			return "many"
		}
		return "other"
	case "he":
		switch n {
		case 1:
			return "one"
		case 2:
			return "two"
		}
		return "other"
	}
	if n == 1 {
		return "one"
	}
	return "other"
}

// fyneWords are Fyne's own strings (its dialogs' buttons, the file
// dialog), by the keys Fyne looks them up by, in English: Accolade's
// files translate them as they do its own.
var fyneWords = map[string]string{
	"Advanced": "Advanced", "All files": "All files", "Cancel": "Cancel",
	"Confirm": "Confirm", "Copy": "Copy", "Create Folder": "Create Folder",
	"Cut": "Cut", "Enter filename": "Enter filename", "Error": "Error",
	"Everything": "Everything", "Favourites": "Favourites", "File": "File",
	"File name": "File name", "Files of type": "Files of type",
	"Folder": "Folder", "New Folder": "New Folder", "No": "No", "OK": "OK",
	"Open": "Open", "Paste": "Paste", "Quit": "Quit", "Redo": "Redo",
	"Save": "Save", "Select all": "Select all",
	"Show Hidden Files": "Show Hidden Files", "Undo": "Undo", "Yes": "Yes",
	"checking…": "checking…", "file.name": "Name", "file.parent": "Parent",
	"monday": "Monday", "tuesday": "Tuesday", "wednesday": "Wednesday",
	"thursday": "Thursday", "friday": "Friday", "saturday": "Saturday",
	"sunday":       "Sunday",
	"monday.short": "Mon", "tuesday.short": "Tue", "wednesday.short": "Wed",
	"thursday.short": "Thu", "friday.short": "Fri", "saturday.short": "Sat",
	"sunday.short": "Sun",
	"(Select one)": "(Select one)", "(Parent)": "(Parent)",
	"example": "Example", "label.description": "Description",
}

var fyneLoaded = map[string]bool{}

// fyneMu: one fyneLanguage at a time (fyneLoaded, $LANGUAGE)
var fyneMu sync.Mutex

// fyneLanguage hands Fyne the language's words for its own strings and
// asks it for the language: on Linux and the BSDs Fyne reads it from
// $LANGUAGE (on other systems it keeps the system's).
func fyneLanguage(tag string) {
	systemLanguages() // the system's read before $LANGUAGE is set
	fyneMu.Lock()
	defer fyneMu.Unlock()
	if tag == "" || tag == "en" {
		// Fyne's own words in English too, whatever the system's language:
		// an English interface on a Portuguese system otherwise had Fyne
		// look its words up in Portuguese ("(Select one)" not found in pt)
		if os.Getenv("LANGUAGE") != "en" || !fyneLoaded["en"] {
			fyneLoaded["en"] = true
			os.Setenv("LANGUAGE", "en")
			_ = lang.AddTranslationsForLocale([]byte("{}"), fyne.Locale("en"))
		}
		return
	}
	fyneLoaded["en"] = true // asked for another once: English is asked for again
	if !fyneLoaded[tag] {
		fyneLoaded[tag] = true
		words := map[string]string{}
		for key, en := range fyneWords {
			if s := T(en); s != en {
				words[key] = s
			}
		}
		if len(words) > 0 {
			if data, err := json.Marshal(words); err == nil {
				_ = lang.AddTranslationsForLocale(data, fyne.Locale(tag))
				// Fyne also looks a word up in the language without its
				// region (pt for pt-BR), where its own file may lack it
				// ("(Select one)" in Portuguese): ours there too
				if base, _, ok := strings.Cut(tag, "-"); ok {
					_ = lang.AddTranslationsForLocale(data, fyne.Locale(base))
				}
			}
		}
	}
	os.Setenv("LANGUAGE", strings.ReplaceAll(tag, "-", "_"))
	_ = lang.AddTranslationsForLocale([]byte("{}"), fyne.Locale(tag)) // Fyne looks again
}

// the editor's own words (its screen-reader name) in the interface's
// language; Lexington's messages that Accolade shows (its versions and
// Markdown documents: msgs) too, and its documents name Accolade as
// their maker
func init() {
	editor.Translate = func(s string) string { return T(s) }
	msgs.Translate, msgs.TranslateN = T, TN
	formats.SetGenerator("Accolade")
}

// TL marks an interface string that is translated where it is shown,
// not where it is written (a table's label, shown through T): it is s.
// TestI18nStrings takes it into the strings to translate.
func TL(s string) string { return s }

// fmtPrefix is a message's text before its first argument ("Auto-saved
// " of "Auto-saved %s"): what a message made from it starts with.
func fmtPrefix(format string) string {
	if i := strings.Index(format, "%"); i >= 0 {
		return format[:i]
	}
	return format
}

// TIn is T in the language tag, whatever the interface's is now (what
// Preferences says about a language chosen, in that language).
func TIn(tag, format string, a ...any) string {
	all := uiLangs()
	s := format
	seen := map[string]bool{}
	for t := tag; t != "" && t != "en" && !seen[t]; {
		seen[t] = true
		l, ok := all[t]
		if !ok {
			break
		}
		if m, ok := l.messages[format]; ok && m.text != "" {
			s = m.text
			break
		}
		t = l.fallback
	}
	if len(a) == 0 || s != format && !strings.Contains(s, "%") {
		return s
	}
	return fmt.Sprintf(s, a...)
}

// uiLanguageName is a language's name for a picker: in itself, its
// English after it.
func uiLanguageName(l *uiLang) string {
	name := l.name
	if l.english != "" && l.english != l.name {
		name += " — " + l.english
	}
	return name
}

// TC is T for an English word that means two things ("Cut": Edit > Cut,
// and a cut in the script): its key is s@context ("Cut@note"), a
// language's own; without it, T(s).
func TC(context, s string, a ...any) string {
	key := s + "@" + context
	if m, ok := lookup(key); ok && m.text != "" {
		if len(a) == 0 || !strings.Contains(m.text, "%") {
			return m.text
		}
		return fmt.Sprintf(m.text, a...)
	}
	return T(s, a...)
}
