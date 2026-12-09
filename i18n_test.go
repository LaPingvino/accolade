// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// The interface's strings (i18n.go): every one goes through the table.
//
// TestI18nStrings reads the package's code (not its tests) and fails on
// a string literal that looks like interface text and is neither given
// to T, TN or TL, nor one of the registry's labels and tips, nor on the
// allowlist (i18n/allow.txt: strings that look like interface text and
// are not, such as key names, file kinds, a sample script's lines). A
// new message is written T("…"), a new table's label TL("…").
//
// It fails, too, on a translation whose verbs (%s, %d, %[2]s) are not
// its English's, and on a language file that does not read.
//
// I18N_CATALOG=file writes the strings to translate to file, one
// English string per line as a Go string, with the file it is in
// (a translator's list); I18N_ALLOW=write writes the allowlist anew
// from what fails now (its entries looked at by hand after).

// i18nKey is a string to translate: its English, and for a plural its
// one form.
type i18nKey struct {
	text, one string
	plural    bool
	file      string
	// formatted: given arguments somewhere (its verbs are filled in);
	// a string T is given alone is shown as it is, % and all
	formatted bool
}

// uiLike reports whether a literal looks like interface text: words with
// a space between, or a capitalised word ("Save"), or an ellipsis.
func uiLike(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	letters := 0
	word, longest := 0, 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
			word++
			longest = max(longest, word)
		} else {
			word = 0
		}
	}
	if letters < 2 || longest < 2 {
		return false
	}
	if strings.ContainsAny(s, " \n") || strings.Contains(s, "…") {
		return true
	}
	rs := []rune(s)
	return unicode.IsUpper(rs[0]) && slices.ContainsFunc(rs[1:], unicode.IsLower)
}

// registryStrings are the command registry's labels, tips and texts and
// its places' titles: written plain, translated where shown (labelIn,
// tipIn, the menus, the ribbon).
func registryStrings() []string {
	r := commands()
	var out []string
	add := func(s ...string) {
		for _, x := range s {
			if x != "" {
				out = append(out, x)
			}
		}
	}
	for _, c := range r.commands {
		add(c.label, c.mdLabel, c.ribbonLabel, c.tip, c.mdTip, c.text)
		add(c.keywords...)
	}
	var homes func(hs []home)
	homes = func(hs []home) {
		for _, h := range hs {
			add(h.label, h.short)
			homes(h.sub)
		}
	}
	for _, m := range r.menuBar {
		add(m.title)
		homes(m.homes)
	}
	homes(r.topRow)
	homes(r.screenplayRow)
	homes(r.markdownRow)
	homes(r.context)
	homes(r.ribbonEnd)
	for _, t := range r.ribbon {
		add(t.title)
		for _, g := range t.groups {
			add(g.title, g.mdTitle)
			homes(g.homes)
			homes(g.more)
		}
	}
	return out
}

// i18nLexington are Lexington's packages whose messages Accolade shows,
// translated through msgs (i18n.go): their keys are Accolade's too.
var i18nLexington = []string{"github.com/LaPingvino/lexington/versions", "github.com/LaPingvino/lexington/mddoc"}

// i18nScan reads the package's code: the strings given to T, TN and TL,
// and every other literal that looks like interface text, by file; and
// the keys of i18nLexington's (their other literals are not Accolade's).
func i18nScan(t *testing.T) (keys map[string]i18nKey, others map[string][]string) {
	t.Helper()
	files, _ := filepath.Glob("*.go")
	own := len(files)
	for _, p := range i18nLexington {
		pkg, err := build.Import(p, ".", build.FindOnly)
		if err != nil {
			t.Fatal(err)
		}
		more, _ := filepath.Glob(filepath.Join(pkg.Dir, "*.go"))
		files = append(files, more...)
	}
	fset := token.NewFileSet()
	keys = map[string]i18nKey{}
	others = map[string][]string{}
	for fi, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		lexington := fi >= own
		af, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		taken := map[*ast.BasicLit]bool{}
		ast.Inspect(af, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ImportSpec:
				return false
			case *ast.Field:
				if x.Tag != nil {
					taken[x.Tag] = true
				}
			case *ast.CallExpr:
				id, ok := x.Fun.(*ast.Ident)
				if !ok {
					return true
				}
				// lit is argument i as a string constant: a literal, or
				// literals joined by + (the literals then taken)
				lit := func(i int) (string, *ast.BasicLit) {
					if i >= len(x.Args) {
						return "", nil
					}
					var parts []*ast.BasicLit
					var walk func(e ast.Expr) bool
					walk = func(e ast.Expr) bool {
						switch e := e.(type) {
						case *ast.BasicLit:
							parts = append(parts, e)
							return e.Kind == token.STRING
						case *ast.BinaryExpr:
							return e.Op == token.ADD && walk(e.X) && walk(e.Y)
						case *ast.ParenExpr:
							return walk(e.X)
						}
						return false
					}
					if !walk(x.Args[i]) {
						return "", nil
					}
					var b strings.Builder
					for _, l := range parts {
						s, _ := strconv.Unquote(l.Value)
						b.WriteString(s)
						taken[l] = true
					}
					return b.String(), parts[0]
				}
				switch id.Name {
				case "T", "TL":
					if s, l := lit(0); l != nil {
						taken[l] = true
						k, ok := keys[s]
						if !ok {
							k = i18nKey{text: s, file: f}
						}
						k.formatted = k.formatted || len(x.Args) > 1
						keys[s] = k
					}
				case "sayAt": // dock.go: a message for each side, given to T
					for i := range 2 {
						if s, l := lit(i); l != nil {
							keys[s] = i18nKey{text: s, file: f, formatted: true}
						}
					}
				case "TC":
					ctx, l0 := lit(0)
					if s, l := lit(1); l != nil && l0 != nil {
						taken[l0] = true
						keys[s+"@"+ctx] = i18nKey{text: s + "@" + ctx, file: f, formatted: len(x.Args) > 2}
					}
				case "TIn":
					if s, l := lit(1); l != nil {
						keys[s] = i18nKey{text: s, file: f}
					}
				case "TN", "nCount", "addCount":
					// TN(n, one, other); nCount and block_folds' addCount
					// hand theirs on to TN
					one, l1 := lit(1)
					other, l2 := lit(2)
					if l1 != nil && l2 != nil {
						taken[l1], taken[l2] = true, true
						keys[other] = i18nKey{text: other, one: one, plural: true, file: f, formatted: true}
					}
				}
			case *ast.BasicLit:
				if x.Kind != token.STRING || taken[x] {
					return true
				}
				s, err := strconv.Unquote(x.Value)
				if err == nil && uiLike(s) && !lexington {
					others[f] = append(others[f], s)
				}
			}
			return true
		})
	}
	for _, s := range registryStrings() {
		if _, ok := keys[s]; !ok {
			keys[s] = i18nKey{text: s, file: "(the command registry)"}
		}
	}
	for _, s := range fyneWords {
		if _, ok := keys[s]; !ok {
			keys[s] = i18nKey{text: s, file: "(Fyne's own)"}
		}
	}
	return keys, others
}

// i18nAllowed reads i18n/allow.txt: by file, the literals allowed ("*":
// all of the file's).
func i18nAllowed(t *testing.T) map[string]map[string]bool {
	t.Helper()
	out := map[string]map[string]bool{}
	f, err := os.Open("i18n/allow.txt")
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		file, rest, ok := strings.Cut(line, " ")
		if !ok {
			t.Fatalf("i18n/allow.txt: %q is not a file and a string", line)
		}
		if out[file] == nil {
			out[file] = map[string]bool{}
		}
		if rest == "*" {
			out[file]["*"] = true
			continue
		}
		s, err := strconv.Unquote(rest)
		if err != nil {
			t.Fatalf("i18n/allow.txt: %q: %v", line, err)
		}
		out[file][s] = true
	}
	return out
}

func TestI18nStrings(t *testing.T) {
	keys, others := i18nScan(t)
	allowed := i18nAllowed(t)

	if p := os.Getenv("I18N_CATALOG"); p != "" {
		writeI18nCatalog(t, p, keys)
	}

	var bad []string
	byFile := map[string][]string{}
	for f, lits := range others {
		for _, s := range lits {
			if _, ok := keys[s]; ok || allowed[f]["*"] || allowed[f][s] {
				if ok && os.Getenv("I18N_LOOSE") != "" && !allowed[f]["*"] {
					t.Logf("loose: %s: %q", f, s) // a key, not given to T here: shown so?
				}
				continue
			}
			bad = append(bad, fmt.Sprintf("%s: %q", f, s))
			byFile[f] = append(byFile[f], s)
		}
	}
	if os.Getenv("I18N_ALLOW") == "write" {
		writeI18nAllow(t, allowed, byFile)
		return
	}
	slices.Sort(bad)
	bad = slices.Compact(bad)
	if len(bad) > 0 {
		t.Errorf("%d strings look like interface text and are not given to T (or TN, TL), nor on i18n/allow.txt:\n%s", len(bad), strings.Join(bad, "\n"))
	}
	// the allowlist's entries are all still there
	for f, m := range allowed {
		for s := range m {
			if s == "*" {
				continue
			}
			if !slices.Contains(others[f], s) {
				t.Errorf("i18n/allow.txt: %s %q is not in %s any more", f, s, f)
			}
		}
	}
}

// writeI18nAllow writes i18n/allow.txt: its entries now, with the ones
// failing added.
func writeI18nAllow(t *testing.T, allowed map[string]map[string]bool, add map[string][]string) {
	var head []string
	if data, err := os.ReadFile("i18n/allow.txt"); err == nil {
		for _, l := range strings.Split(string(data), "\n") {
			if !strings.HasPrefix(l, "#") {
				break
			}
			head = append(head, l)
		}
	}
	all := map[string]map[string]bool{}
	for f, m := range allowed {
		all[f] = map[string]bool{}
		for s := range m {
			all[f][s] = true
		}
	}
	for f, ss := range add {
		if all[f] == nil {
			all[f] = map[string]bool{}
		}
		for _, s := range ss {
			all[f][s] = true
		}
	}
	var lines []string
	for f, m := range all {
		for s := range m {
			if s == "*" {
				lines = append(lines, f+" *")
			} else {
				lines = append(lines, f+" "+strconv.Quote(s))
			}
		}
	}
	slices.Sort(lines)
	out := strings.Join(head, "\n")
	if out != "" {
		out += "\n"
	}
	if err := os.WriteFile("i18n/allow.txt", []byte(out+strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// writeI18nCatalog writes the strings to translate, sorted by file.
func writeI18nCatalog(t *testing.T, path string, keys map[string]i18nKey) {
	var ks []i18nKey
	for _, k := range keys {
		ks = append(ks, k)
	}
	slices.SortFunc(ks, func(a, b i18nKey) int {
		if c := strings.Compare(a.file, b.file); c != 0 {
			return c
		}
		return strings.Compare(a.text, b.text)
	})
	var b strings.Builder
	for _, k := range ks {
		if k.plural {
			fmt.Fprintf(&b, "%s\tplural\t%s\t%s\n", k.file, strconv.Quote(k.one), strconv.Quote(k.text))
		} else {
			fmt.Fprintf(&b, "%s\ttext\t%s\n", k.file, strconv.Quote(k.text))
		}
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// verbRe is one of fmt's verbs, with its argument index if it has one.
var verbRe = regexp.MustCompile(`%(\[(\d+)\])?[-+# 0]*(\*|\d+)?(\.(\*|\d+))?([a-zA-Z%])`)

// fmtArgs are the arguments a format uses: by argument (1 on), its verb.
func fmtArgs(s string) map[int]byte {
	out := map[int]byte{}
	n := 0
	for _, m := range verbRe.FindAllStringSubmatch(s, -1) {
		if m[6] == "%" {
			continue
		}
		if m[2] != "" {
			n, _ = strconv.Atoi(m[2])
		} else {
			n++
		}
		v := m[6][0]
		if v == 'v' || v == 'q' {
			v = 's'
		}
		out[n] = v
	}
	return out
}

func TestI18nLanguages(t *testing.T) {
	keys, _ := i18nScan(t)
	langs := loadUILanguages()
	if len(langs) == 0 {
		t.Fatal("no language files read (i18n/*.toml)")
	}
	files, _ := filepath.Glob("i18n/*.toml")
	if len(files) != len(langs) {
		t.Errorf("%d language files, %d read: one does not (see the log)", len(files), len(langs))
	}
	for tag, l := range langs {
		if l.name == "" {
			t.Errorf("%s: no [meta] name", tag)
		}
		if l.fallback != "" && langs[l.fallback] == nil {
			t.Errorf("%s: falls back to %s, which is not there", tag, l.fallback)
		}
		missing, stale := 0, 0
		for en, m := range l.messages {
			k, ok := keys[en]
			if !ok {
				stale++
				continue
			}
			want := fmtArgs(en)
			check := func(form, s string, some bool) {
				got := fmtArgs(s)
				for i, v := range got {
					switch {
					case want[i] == 0:
						t.Errorf("%s: %q%s: %%%c of argument %d, which the English has not", tag, en, form, v, i)
					case want[i] != v:
						t.Errorf("%s: %q%s: argument %d as %%%c, the English's %%%c", tag, en, form, i, v, want[i])
					}
				}
				if !some && strings.Contains(s, "%") {
					for i := range want {
						if _, ok := got[i]; !ok {
							t.Errorf("%s: %q%s: leaves out argument %d", tag, en, form, i)
						}
					}
				}
			}
			if m.forms == nil {
				if k.formatted {
					check("", m.text, false)
				}
				continue
			}
			if !k.plural {
				t.Errorf("%s: %q has plural forms; its English has one", tag, en)
			}
			for cat, f := range m.forms {
				if !slices.Contains([]string{"zero", "one", "two", "few", "many", "other"}, cat) {
					t.Errorf("%s: %q: no plural category %q", tag, en, cat)
				}
				check(" ("+cat+")", f, cat != "other")
			}
			if m.forms["other"] == "" {
				t.Errorf("%s: %q: no other form", tag, en)
			}
		}
		for en := range keys {
			if _, ok := l.messages[en]; !ok {
				missing++
			}
		}
		t.Logf("%s (%s): %d of %d translated, %d no longer used", tag, l.english, len(keys)-missing, len(keys), stale)
	}
}

// TestI18nSwitch: a language changes T, TN and fromUI, English is the
// keys themselves, and the system's language is found by its locale.
func TestI18nSwitch(t *testing.T) {
	defer setUILanguage("en")
	langs := loadUILanguages()
	var tag, en string
	var tr uiMessage
	for tg, l := range langs {
		shared := map[string]int{} // a translation two English strings share reads back as either
		for _, m := range l.messages {
			shared[m.text]++
		}
		for k, m := range l.messages {
			if m.text != "" && !strings.Contains(k, "%") && m.text != k && shared[m.text] == 1 {
				tag, en, tr = tg, k, m
				break
			}
		}
		if tag != "" {
			break
		}
	}
	if tag == "" {
		t.Skip("no translation to try")
	}
	setUILanguage(tag)
	if got := T(en); got != tr.text {
		t.Errorf("%s: T(%q) = %q, want %q", tag, en, got, tr.text)
	}
	if got := fromUI(tr.text); got != en {
		t.Errorf("%s: fromUI(%q) = %q, want %q", tag, tr.text, got, en)
	}
	setUILanguage("en")
	if got := T(en); got != en {
		t.Errorf("en: T(%q) = %q", en, got)
	}
	if got := TN(2, "%d scene", "%d scenes"); got != "2 scenes" {
		t.Errorf("TN(2) = %q", got)
	}
	if got := TN(1, "%d scene", "%d scenes"); got != "1 scene" {
		t.Errorf("TN(1) = %q", got)
	}
	for loc, want := range map[string]string{"C": "", "en_US.UTF-8": "en", "xx_YY": ""} {
		if got := matchUILanguage(loc); got != want {
			t.Errorf("matchUILanguage(%q) = %q, want %q", loc, got, want)
		}
	}
	for tg := range langs {
		if got := matchUILanguage(strings.ReplaceAll(tg, "-", "_") + ".UTF-8"); got != tg {
			t.Errorf("matchUILanguage(%s) = %q", tg, got)
		}
	}
	cases := map[string]map[int]string{
		"ru": {1: "one", 2: "few", 5: "many", 11: "many", 21: "one", 22: "few"},
		"ar": {0: "zero", 1: "one", 2: "two", 3: "few", 11: "many", 100: "other"},
		"fr": {0: "one", 1: "one", 2: "other"},
		"en": {0: "other", 1: "one", 2: "other"},
		"ja": {1: "other"},
	}
	for lang, ns := range cases {
		for n, want := range ns {
			if got := pluralCategory(lang, n); got != want {
				t.Errorf("pluralCategory(%s, %d) = %s, want %s", lang, n, got, want)
			}
		}
	}
}

// TestPreferencesInterfaceLanguage: Preferences keeps the interface
// language chosen, and in another language than English what it saves
// is what it showed (the choices are shown translated, saved English).
func TestPreferencesInterfaceLanguage(t *testing.T) {
	w, app := newDialogTestWindow(t)
	t.Cleanup(func() {
		w.settings.SetString(uiLanguagePref, "")
		setUILanguage("en")
	})
	langs := uiLanguages()
	if len(langs) < 2 {
		t.Skip("no language but English")
	}
	tag := langs[1].tag
	pd := NewPreferencesDialog(app, w.fyneWindow)
	if pd.uiLangSelect.SelectedIndex() != 0 {
		t.Errorf("shown %q first, not the system's", pd.uiLangSelect.Selected)
	}
	pd.uiLangSelect.SetSelectedIndex(slices.Index(pd.uiLangTags, tag)) // saved, and switched to, at once
	if got := w.settings.GetString(uiLanguagePref); got != tag {
		t.Fatalf("saved %q, want %q", got, tag)
	}
	if uiLanguage() != tag {
		t.Errorf("the interface is in %s, not %s", uiLanguage(), tag)
	}
	setUILanguage("en")

	// in each language, Preferences saves the settings as they were
	keys := []string{"theme", themeVariantPref, lookPref, "export-format", "script-format", "script-language", revisionMarksPref, revisionDatePref, sceneNumberStylePref, "editor-keys"}
	look, marks := w.settings.GetString(lookPref), w.settings.GetString(revisionMarksPref)
	t.Cleanup(func() {
		w.settings.SetString(lookPref, look)
		w.settings.SetString(revisionMarksPref, marks)
	})
	w.settings.SetString(lookPref, "ribbon")
	w.settings.SetString(revisionMarksPref, "all")
	before := map[string]string{}
	for _, k := range keys {
		before[k] = w.settings.GetString(k)
	}
	for _, l := range langs[1:] {
		setUILanguage(l.tag)
		pd := NewPreferencesDialog(app, w.fyneWindow)
		pd.saveSettings()
		for _, k := range keys {
			if got := w.settings.GetString(k); got != before[k] {
				t.Errorf("%s: Preferences saved %s = %q, was %q", l.tag, k, got, before[k])
				w.settings.SetString(k, before[k])
			}
		}
		if pd.win != nil {
			pd.win.Close()
		}
	}
}
