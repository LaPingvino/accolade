// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"embed"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"github.com/BurntSushi/toml"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// A script format is a file like Lexington's presets (name.toml): its
// name, the format it starts from (Base) and the elements that differ,
// and Accolade's part, which Lexington skips: the buttons the toolbar
// shows for it, inserting what that kind of script uses often (pages and
// panels in a comic, acts in a series, blackouts in a play):
//
//	[[Accolade.Buttons]]
//	Label = "Panel"
//	Insert = "Panel {n}. {:What the panel shows.}"
//	Restart = ".PAGE"
//
// {n} numbers it ({N} in words: ONE, TWO): one more than the lines up to
// the cursor that start as Insert does (up to the number) with a number,
// counting again after a line starting with Restart. A page break (===)
// starting Insert is left out for number 1. {:words} are a sample, put in
// selected to type over, so the button shows what goes after its marks.
// Line = true puts it on the next line, not in a paragraph of its own.
//
// Accolade's own formats (formats/) are written to builtinFormatDir; one's
// own, and changed copies of those, are in userFormatDir, over them.

//go:embed formats/*.toml
var builtinFormats embed.FS

// builtinFormatDir is where Accolade's formats are, as files for Lexington
// (written there if they are not yet).
func builtinFormatDir() string {
	dir := filepath.Join(getConfigDir(), "formats-builtin")
	if !fileExists(dir) {
		writeBuiltinFormats(dir)
	}
	return dir
}

// userFormatDir is where one's own formats are.
func userFormatDir() string { return filepath.Join(getConfigDir(), "formats") }

// formatDirs are the format folders as Lexington takes them (a path list).
func formatDirs() string {
	return builtinFormatDir() + string(os.PathListSeparator) + userFormatDir()
}

// writeBuiltinFormats puts Accolade's formats where Lexington reads them
// (again each start: they change with Accolade).
func writeBuiltinFormats(dir string) {
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	files, _ := builtinFormats.ReadDir("formats")
	for _, f := range files {
		if b, err := builtinFormats.ReadFile("formats/" + f.Name()); err == nil {
			_ = os.WriteFile(filepath.Join(dir, f.Name()), b, 0o644)
		}
	}
}

type formatButton struct {
	Label   string
	Insert  string
	Restart string `toml:",omitempty"`
	// Line: on the line after the cursor's, not as a paragraph of its own
	// (lyrics go under the singer's name, line after line)
	Line bool `toml:",omitempty"`
	// Of, if set, is the label of the button whose part this one closes
	// (End of Act's Act): it numbers the part the cursor is in, as that
	// button counts them (ONE before any), not one more than its own
	Of string `toml:",omitempty"`
	// Before: with the cursor on a scene heading it goes in before the
	// scene, not inside it (a cold open, an act start before their first
	// scene)
	Before bool `toml:",omitempty"`
	// In is its Insert in other script languages, by language (nl = "#
	// BEDRIJF {N}"), {N} in that language's words: the script's language
	// chooses, not the interface's; English (Insert) for one not here
	In map[string]string `toml:",omitempty"`
	// Keywords are what the command palette finds it by beside its label
	// ("act break")
	Keywords []string `toml:",omitempty"`
}

// formatFile is the file of a format: one's own, else Accolade's ("" if
// neither has one).
func formatFile(key string) string {
	for _, dir := range []string{userFormatDir(), builtinFormatDir()} {
		if p := filepath.Join(dir, key+".toml"); fileExists(p) {
			return p
		}
	}
	return ""
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// formatButtons are the buttons of the format with key, from its file.
func formatButtons(key string) []formatButton { return machineLex().formatButtons(key) }

// formatButtons are the buttons of the format with key, from its file:
// the one the script brought, else the machine's.
func (c lexConf) formatButtons(key string) []formatButton {
	var f struct {
		Accolade struct{ Buttons []formatButton }
	}
	if c.carried != nil && c.carried.formats[key] != nil {
		_, _ = toml.Decode(string(c.carried.formats[key]), &f)
	} else if p := formatFile(key); p != "" {
		_, _ = toml.DecodeFile(p, &f)
	}
	return f.Accolade.Buttons
}

// numberWord is n in words, as acts and pages are numbered (ONE, TWO),
// in figures past twenty.
func numberWord(n int) string { return numberWordIn("en", n) }

// numberWordIn is n in words in language lang (English's if it has none
// here), in figures past twenty.
func numberWordIn(lang string, n int) string {
	words := numberWords
	if _, w, ok := forLanguage(languageNumbers, lang); ok {
		words = w
	}
	if n >= 1 && n <= len(words) {
		return words[n-1]
	}
	return strconv.Itoa(n)
}

// forLanguage is what m has for language lang: its own, else its
// language's without the last subtag (pt-BR, pt), and so on; the key it
// was found by.
func forLanguage[V any](m map[string]V, lang string) (string, V, bool) {
	for t := lang; t != ""; {
		if v, ok := m[t]; ok {
			return t, v, true
		}
		i := strings.LastIndex(t, "-")
		if i < 0 {
			break
		}
		t = t[:i]
	}
	var zero V
	return "", zero, false
}

// numbered reports whether rest (a line after a button's prefix) starts
// with a number, in figures or words of any language here: "> 3. WHO" is
// a song, "> BLACKOUT." is not.
func numbered(rest string) bool {
	if r, _ := utf8.DecodeRuneInString(rest); unicode.IsLetter(r) {
		return false // ACTE after ACT: another word
	}
	word, _, _ := strings.Cut(strings.TrimSpace(rest), " ")
	word = strings.TrimRight(word, ".:<")
	if word == "" {
		return false
	}
	if word[0] >= '0' && word[0] <= '9' {
		return true
	}
	for _, words := range languageNumbers {
		for _, w := range words {
			if first, _, _ := strings.Cut(w, " "); strings.EqualFold(word, first) {
				return true
			}
		}
	}
	return false
}

// insertIn is the button's Insert in the script's language lang, and the
// language it is in ("en" for its own).
func (fb formatButton) insertIn(lang string) (string, string) {
	if k, s, ok := forLanguage(fb.In, lang); ok && s != "" {
		return s, k
	}
	return fb.Insert, "en"
}

// prefixes are what the lines a button inserts start with, up to their
// number, in each language it has ("" for one without a number).
func (fb formatButton) prefixes() []string {
	var out []string
	for _, s := range append([]string{fb.Insert}, slices.Sorted(maps.Values(fb.In))...) {
		if i := numberAt(s); i >= 0 {
			if p := strings.TrimSpace(strings.TrimPrefix(s[:i], "===\n\n")); p != "" && !slices.Contains(out, p) {
				out = append(out, p)
			}
		}
	}
	return out
}

// A buttonPlace is where a button inserts: the script's language and its
// format's buttons (an Of's), and which lines are scene headings (a
// Before's). The zero one is an English script, none.
type buttonPlace struct {
	lang    string
	buttons []formatButton
	heading func(line string) bool
}

// insertButton inserts a button's text as a paragraph of its own at the
// cursor's line, numbered, with the cursor after it.
func insertButton(b *buffer.Buffer, fb formatButton) { insertButtonAt(b, fb, buttonPlace{}) }

// insertButtonAt is insertButton in a script's place: in its language,
// numbered as the part the cursor is in for an Of, before the scene for
// a Before on a scene heading.
func insertButtonAt(b *buffer.Buffer, fb formatButton, p buttonPlace) {
	line, _ := b.Position(b.Cursor())
	insert, lang := fb.insertIn(p.lang)
	n := 1
	if numberAt(insert) >= 0 {
		counted := fb
		for _, o := range p.buttons {
			if fb.Of != "" && o.Label == fb.Of {
				counted = o
			}
		}
		parts := 0
		for l := 0; l <= line; l++ {
			t := strings.TrimSpace(b.Line(l))
			if counted.Restart != "" && strings.HasPrefix(t, counted.Restart) {
				parts = 0
				continue
			}
			for _, prefix := range counted.prefixes() {
				if strings.HasPrefix(t, prefix) && numbered(t[len(prefix):]) {
					parts++
					break
				}
			}
		}
		n = parts + 1
		if fb.Of != "" { // the part the cursor is in: the first before any
			n = max(1, parts)
		}
	}
	text := strings.ReplaceAll(insert, "{n}", strconv.Itoa(n))
	text = strings.ReplaceAll(text, "{N}", numberWordIn(lang, n))
	if n == 1 {
		text = strings.TrimPrefix(text, "===\n\n")
	}
	at := b.LineEnd(line)
	after := ""
	switch {
	case fb.Before && !fb.Line && p.heading != nil && p.heading(b.Line(line)):
		at, after = b.LineStart(line), "\n\n" // before the scene, not inside it
		if line > 0 && strings.TrimSpace(b.Line(line-1)) != "" {
			text = "\n" + text
		}
	case fb.Line && strings.TrimSpace(b.Line(line)) != "":
		text = "\n" + text
	case strings.TrimSpace(b.Line(line)) == "":
		at = b.LineStart(line)
		if line > 0 && strings.TrimSpace(b.Line(line-1)) != "" {
			text = "\n" + text
		}
	default:
		text = "\n\n" + text
	}
	text, from, to := sampleIn(text)
	b.Replace(at, at, text+after)
	if from >= 0 { // its words selected to type over
		b.Select(at+from, at+to)
		return
	}
	b.SetCursor(at+len([]rune(text)), false)
}

// numberAt is where {n} or {N} is in an Insert (bytes), -1 if neither.
func numberAt(insert string) int {
	i, j := strings.Index(insert, "{n}"), strings.Index(insert, "{N}")
	if i < 0 || j >= 0 && j < i {
		return j
	}
	return i
}

// sampleIn takes an Insert's sample, {:words}, out of its marks: the text
// and where the words are in it (runes; -1 if it has none), to select
// them to type over, so a button shows what goes after its marks.
func sampleIn(text string) (string, int, int) {
	i := strings.Index(text, "{:")
	if i < 0 {
		return text, -1, -1
	}
	j := strings.Index(text[i:], "}")
	if j < 0 {
		return text, -1, -1
	}
	words := text[i+2 : i+j]
	out := text[:i] + words + text[i+j+1:]
	from := len([]rune(text[:i]))
	return out, from, from + len([]rune(words))
}

// insertFormatButton is a format button given (its toolbar button, the
// command palette, the ribbon's More): inserted in the script, in its
// language, the focus back on it.
func (w *MainWindow) insertFormatButton(fb formatButton) {
	if w.scriptAway(T(fb.Label)) { // another middle tab in front (middle.go)
		return
	}
	p := w.buttonPlace()
	w.textEditor.Edit(func(b *buffer.Buffer) { insertButtonAt(b, fb, p) })
	w.fyneWindow.Canvas().Focus(w.textEditor)
}

// buttonPlace is the script's place for its format's buttons.
func (w *MainWindow) buttonPlace() buttonPlace {
	lc, lang := w.lex(), w.language
	return buttonPlace{lang: lang, buttons: lc.formatButtons(w.scriptFormatKey()), heading: func(line string) bool {
		_, _, _, ok := lc.headingLine(line, lang)
		return ok
	}}
}

// formatBlocksID is the command of the format's buttons: a menu of them
// (the Format menu, the Script group's More, the ':' line), each found
// in the command palette as Insert Act (TV series).
const formatBlocksID = "write.formatBlocks"

// formatBlockCommands are the format's buttons as a command.
func formatBlockCommands() []*command {
	return []*command{{id: formatBlocksID, label: "Format Blocks", ex: "format-blocks", icon: func() fyne.Resource { return insertBlockIcon },
		tip:  "What the script's format inserts often: a TV series' acts, a comic's pages and panels, a play's blackouts",
		when: func(e cmdEnv) bool { return !e.markdown && e.blocks }, editing: true,
		submenu: func(w *MainWindow) *fyne.Menu {
			var items []*fyne.MenuItem
			for _, fb := range w.lex().formatButtons(w.scriptFormatKey()) {
				items = append(items, fyne.NewMenuItem(T(fb.Label), func() { w.insertFormatButton(fb) }))
			}
			return fyne.NewMenu(T("Format Blocks"), items...)
		}}}
}

// formatBlockEntries are the command palette's entries of the format's
// buttons: "Insert Act (TV series)", found by its keywords too.
func (w *MainWindow) formatBlockEntries(c *command, home string, away bool) []paletteEntry {
	key := w.scriptFormatKey()
	name := T(w.lex().format(key).Name)
	var out []paletteEntry
	for _, fb := range w.lex().formatButtons(key) {
		words := append(trAll(fb.Keywords), fb.Keywords...)
		words = append(words, fb.Label, "insert "+fb.Label)
		out = append(out, paletteEntry{c: c, label: T("Insert %s (%s)", T(fb.Label), name), home: home,
			action: func() { w.insertFormatButton(fb) }, away: away, words: words})
	}
	return out
}

// formatHasBlocks reports whether the script's format has buttons of its
// own: read once a format (applyScriptFormat forgets it), not at each
// cmdEnv.
func (w *MainWindow) formatHasBlocks() bool {
	if w.blocks == nil {
		has := len(w.lex().formatButtons(w.scriptFormatKey())) > 0
		w.blocks = &has
	}
	return *w.blocks
}
