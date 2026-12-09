// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/versions"

	"github.com/LaPingvino/lexington/rules"
)

// The script's files: the types it can be saved as, its name's parts, and
// every file that belongs to it with where each goes when the script is
// renamed or saved as another type. The rename editor (rename.go) and Save
// As (saveas.go) show the same plan (planRows); relocate.go carries it out.

// fileType is a kind of file a script can be kept in.
type fileType struct {
	id, label, ext string
	kind           bundleKind
	desktopOnly    bool
	lang           string // a dialect's language: film.eo.fountain
}

var (
	typeFountain   = fileType{id: "fountain", label: TL("Fountain"), ext: ".fountain"}
	typeMarkdown   = fileType{id: "markdown", label: TL("Markdown"), ext: ".md"}
	typeAccolade   = fileType{id: "accolade", label: TL("Accolade"), ext: ".accolade", kind: bundleZip}
	typeHighland   = fileType{id: "highland", label: TL("Highland"), ext: ".highland", kind: bundleZip}
	typeTextPack   = fileType{id: "textpack", label: TL("TextPack"), ext: ".textpack", kind: bundleZip}
	typeTextBundle = fileType{id: "textbundle", label: TL("TextBundle folder"), ext: ".textbundle", kind: bundleFolder, desktopOnly: true}
	// typeAccoladeFolder is an .accolade unzipped: the same files in a
	// folder named Name.accolade
	typeAccoladeFolder = fileType{id: "accoladefolder", label: TL("Accolade folder"), ext: ".accolade", kind: bundleFolder, desktopOnly: true}
)

// asItIs is the type of a plain file named otherwise (.txt, .spmd,
// .markdown): its extension kept.
func asItIs(ext string) fileType {
	return fileType{id: "asis", label: T("As it is"), ext: ext}
}

// dialectType is plain Fountain in a language's own words, named for it
// (film.eo.fountain): Lexington's convention; to other Fountain apps its
// scene headings are action (fountain_dialect.go).
func dialectType(lang string) fileType {
	return fileType{id: "dialect", label: T("%s Fountain", languageName(lang)), ext: ".fountain", lang: lang}
}

// languageName is a language's name in itself, without its code.
func languageName(lang string) string {
	name := []rune(cmp.Or(selfName(lang), lang))
	if len(name) > 0 { // as a name stands: Esperanto, not esperanto
		name[0] = unicode.ToUpper(name[0])
	}
	return string(name)
}

// shownExt is the type's extension as the name has it: .eo.fountain.
func (t fileType) shownExt() string {
	if t.id == "dialect" {
		return "." + t.lang + t.ext
	}
	return t.ext
}

// langType is the type of a language's own extension (Lexington's
// [Extensions]: .hekaya for Hekaya, read with its rules, written as typed).
func langType(ext, lang string) fileType {
	label := languageName(lang)
	if lang == rules.Hekaya {
		label = T("Hekaya")
	}
	return fileType{id: "langext", label: label, ext: ext, lang: lang}
}

// langTypes are the types of the languages' own extensions, in order.
func langTypes() []fileType {
	var out []fileType
	exts := lexSettings.FileExtensions()
	for _, e := range slices.Sorted(maps.Keys(exts)) {
		out = append(out, langType("."+e, exts[e]))
	}
	return out
}

// knownTypes are the types by extension.
func knownTypes() []fileType {
	return append([]fileType{typeFountain, typeMarkdown, typeAccolade, typeHighland, typeTextPack, typeTextBundle}, langTypes()...)
}

// plainExts are the plain extensions a script or document can have.
func plainExts() []string {
	out := []string{".fountain", ".spmd", ".txt", ".md", ".markdown"}
	for _, t := range langTypes() {
		out = append(out, t.ext)
	}
	return out
}

// typeOfName is the type a file's name says; a plain one with another
// extension is "as it is", no extension Fountain (or Markdown).
func typeOfName(name string, markdown bool) fileType {
	ext := strings.ToLower(filepath.Ext(strings.TrimRight(name, `/\`)))
	if l := languageOf(name); ext == ".fountain" && l != "" && !markdown {
		return dialectType(l)
	}
	for _, t := range knownTypes() {
		if t.ext == ext {
			if t.id == typeAccolade.id && bundleKindOf(name) == bundleFolder { // there, unzipped
				return typeAccoladeFolder
			}
			return t
		}
	}
	if slices.Contains(plainExts(), ext) {
		return asItIs(filepath.Ext(name))
	}
	if markdown {
		return typeMarkdown
	}
	return typeFountain
}

// hasTypeExt tells whether a typed name ends in an extension a script's
// file can have: then it is taken as it is.
func hasTypeExt(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext != "" && (slices.ContainsFunc(knownTypes(), func(t fileType) bool { return t.ext == ext }) || slices.Contains(plainExts(), ext))
}

// scriptTypes are the types offered, in order: the document's own plain
// type first (a script in another language than the standard one: standard
// Fountain, then its language's dialect), the bundles, the other kind's
// plain type last (it switches the document); a current name with
// another plain extension adds "as it is" first. The browser has no
// folders.
func scriptTypes(c lexConf, markdown, browser bool, current, lang string) []fileType {
	own, other := typeFountain, typeMarkdown
	if markdown {
		own, other = typeMarkdown, typeFountain
	}
	var ts []fileType
	if t := typeOfName(current, markdown); t.id == "asis" {
		ts = append(ts, t)
	}
	ts = append(ts, own)
	ownExt := c.ExtensionOf(lang)                                                                      // a language with an extension of its own: that type, not .lang.fountain
	if !markdown && ownExt == "" && (c.dialect(lang) || (lang != "" && languageOf(current) == lang)) { // film.en.fountain too, as it is
		ts = append(ts, dialectType(lang))
	}
	if !markdown {
		for _, t := range langTypes() { // the language's own file, and for Arabic Hekaya's
			if t.lang == lang || lang == "ar" && t.lang == rules.Hekaya {
				ts = append(ts, t)
			}
		}
	}
	ts = append(ts, typeAccolade)
	if !browser {
		ts = append(ts, typeAccoladeFolder)
	}
	ts = append(ts, typeHighland, typeTextPack)
	if !browser {
		ts = append(ts, typeTextBundle)
	}
	return append(ts, other)
}

// keeps is the one line saying what a type keeps, for a script in
// language lang.
func (t fileType) keeps(c lexConf, markdown, browser bool, lang string) string {
	doc := T("the script")
	if markdown {
		doc = T("the document")
	}
	extras := T("drafts and production files kept by Accolade, or in a Name.production folder beside it")
	if browser {
		extras = T("drafts and production files kept by Accolade")
	}
	switch t.id {
	case "fountain":
		if markdown {
			return T("Makes the document a screenplay, as plain Fountain.")
		}
		if c.dialect(lang) {
			return T("Standard Fountain, for any Fountain app: a line only %s's words make a scene heading gets Fountain's force mark (.), the language kept in a last /* Language: %s */ line; %s.", languageName(lang), lang, extras)
		}
		return T("Plain Fountain, for any Fountain app: the script with Accolade's blocks inside; %s.", extras)
	case "dialect":
		return T("Accolade and Lexington's %s keywords, as written: other Fountain apps won't see its scene headings; %s.", languageName(lang), extras)
	case "markdown":
		if !markdown {
			return T("Makes the script a Markdown document, as plain Markdown.")
		}
		return T("Plain Markdown, for any editor: the document; %s.", extras)
	case "accolade":
		if !markdown && c.dialect(lang) {
			doc = T("the script (text.%s.fountain, and a standard text.fountain if kept)", lang)
		}
		return T("Accolade's own: everything in one file — %s, its source, drafts and production files.", doc)
	case "highland":
		return T("For Highland 2: one file Highland opens. Highland may drop Accolade's drafts and source when it saves.%s", inside(c, markdown, lang))
	case "textpack":
		return T("A zipped TextBundle, for other TextBundle apps: %s, with Accolade's files under assets/.%s", doc, inside(c, markdown, lang))
	case "accoladefolder":
		return T("An .accolade unzipped (desktop only): the same files in a folder named %s, to read, recover or keep in version control. Accolade and Lexington open it as the zip.", t.ext)
	case "textbundle":
		return T("A TextBundle folder (desktop only): the same as a TextPack, unzipped, for version control.")
	case "langext":
		if t.lang == rules.Hekaya {
			return T("Hekaya's Arabic Fountain, as written, for Hekaya's own tools (read with Hekaya's rules: its keywords, @ names, - قطع -); %s.", extras)
		}
		return T("%s Fountain under its own extension (%s), as written; %s.", languageName(t.lang), t.ext, extras)
	case "asis":
		return T("Plain text under its own name (%s), as it is now.", t.ext)
	}
	return ""
}

// inside is what a bundle says of a script's language: other apps read
// its standard text.fountain.
func inside(c lexConf, markdown bool, lang string) string {
	if markdown || !c.dialect(lang) {
		return ""
	}
	return T(" Its text.fountain is standard Fountain; Accolade reads text.%s.fountain beside it.", lang)
}

// recommendedType is the type a script is best kept in: Markdown for a
// document, .accolade once a screenplay has production data (saveAsName's
// rule), else Fountain.
func recommendedType(markdown, production bool) fileType {
	switch {
	case markdown:
		return typeMarkdown
	case production:
		return typeAccolade
	}
	return typeFountain
}

// nameParts are a script's file name's parts: "film.eo.fountain" is the
// base "film", the language "eo" and the extension ".fountain".
type nameParts struct {
	base, lang, ext string
}

// splitScriptName splits a name into its parts; a language is only a
// script language's code, an extension any.
func splitScriptName(name string) nameParts {
	ext := filepath.Ext(name)
	rest := strings.TrimSuffix(name, ext)
	if ext != "" && !hasTypeExt(name) { // "Mr. Smith": no extension
		ext, rest = "", name
	}
	p := nameParts{base: rest, ext: ext}
	if l := filepath.Ext(rest); len(l) > 1 && languageKey(l[1:]) != "" {
		p.lang = cmp.Or(rules.Tag(l[1:]), strings.ToLower(l[1:])) // as written, as BCP 47 writes it: hi-Latn
		p.base = strings.TrimSuffix(rest, l)
	}
	return p
}

// String is the name the parts make.
func (p nameParts) String() string {
	s := p.base
	if p.lang != "" {
		s += "." + p.lang
	}
	return s + p.ext
}

// composedName is the name the rename editor makes: a typed name with an
// extension as it is (for those who know; a bundle's without a language,
// which its info.json keeps), else the base with the type picked (a
// dialect's language in it).
func composedName(typed string, t fileType) string {
	typed = strings.TrimSpace(typed)
	if hasTypeExt(typed) {
		if bundleKindOf(typed) == notBundle {
			return typed
		}
		p := splitScriptName(typed)
		p.lang = ""
		return p.String()
	}
	return nameParts{base: typed, lang: t.lang, ext: t.ext}.String()
}

// relocation is a rename or a Save As: the script from its file (""
// unsaved) to another, and the choices on the way.
type relocation struct {
	rename   bool   // the old file goes (a rename), or stays (Save As)
	from, to string // the script's file now and after
	// how a bundle's drafts and production files leave it for a plain file
	how flattenChoice
	// keepBesideName: the source beside the script (story.md) keeps its
	// name, instead of following the script's (film.md)
	keepBesideName bool
	// lang is the script's language after ("" as now), noCopy whether an
	// .accolade leaves text.fountain out (nil as now)
	lang   string
	noCopy *bool
	// form is the bundle form chosen (Accolade folder, TextPack…),
	// notBundle for the name's: as it is on disk, else its type's
	form bundleKind
}

// langAfter are r's language and Fountain copy choice, those now filled in.
func (w *docFile) langAfter(r relocation) (lang string, noCopy bool) {
	lang, noCopy = cmp.Or(r.lang, w.language), w.noFountainCopy
	if r.noCopy != nil {
		noCopy = *r.noCopy
	}
	return lang, noCopy
}

// diskForm is how a script is written to path in language lang: two
// that differ are different files for the same text (script_text.go).
func (w *docFile) diskForm(path, lang string, noCopy, said bool, kind bundleKind) string {
	switch {
	case w.markdown:
		return "markdown"
	case kind != notBundle:
		if !w.lex().dialect(lang) {
			return "bundle"
		}
		copied := !noCopy || !strings.EqualFold(filepath.Ext(path), typeAccolade.ext)
		return T("bundle %s %v", lang, copied)
	case languageOf(path) != "":
		return "dialect"
	case w.lex().dialect(lang) && said:
		return "standard " + lang
	}
	return "plain"
}

// reforms tells whether r writes the script in another form than it is
// now: then written anew, not only renamed.
func (w *docFile) reforms(r relocation) bool {
	fromKind, toKind := w.kinds(r)
	lang, noCopy := w.langAfter(r)
	if fromKind != notBundle && toKind != notBundle && fromKind != toKind {
		return true // a zip unzipped, a folder zipped
	}
	if toKind == bundleZip && carriesConf(r.from) != carriesConf(r.to) && !w.markdown &&
		(carryFor(w.lex(), lang, w.scriptFormatKey(), w.titleTemplate()) != nil || (w.bundle != nil && len(w.bundle.carriedNames) > 0)) {
		return true // only an .accolade carries the settings it uses (lexington_carried.go)
	}
	return w.diskForm(r.from, w.language, w.noFountainCopy, w.languageSaid, fromKind) !=
		w.diskForm(r.to, lang, noCopy, w.languageSaid || r.lang != "", toKind)
}

// languageHome is where a script's language is kept in a file, "" for
// the standard language.
func languageHome(c lexConf, path, lang string, said bool, kind bundleKind) string {
	switch {
	case !c.dialect(lang) || (!said && kind == notBundle && languageOf(path) == ""):
		return ""
	case kind != notBundle:
		return T("in info.json, its text as text.%s.fountain", lang)
	case languageOf(path) != "":
		return T("in the name")
	}
	return T("in a last /* Language: %s */ line", lang)
}

// kinds are what the script is now and will be: a plain .highland stays
// plain when renamed to another .highland.
func (w *docFile) kinds(r relocation) (from, to bundleKind) {
	if r.from != "" && w.bundle != nil {
		from = bundleKindOf(r.from)
	}
	to = bundleKindOf(r.to)
	switch {
	case to == notBundle:
	case r.form != notBundle: // chosen
		to = r.form
	case from != notBundle && strings.EqualFold(filepath.Ext(r.from), filepath.Ext(r.to)) && !exists(r.to):
		to = from // a bundle renamed or saved as another of its type keeps its form
	}
	if r.rename && from == notBundle && w.isPlainBundle(r.from) && strings.EqualFold(filepath.Ext(r.to), ".highland") {
		to = notBundle
	}
	return from, to
}

// sameKind tells whether the script stays the kind of file it is (a
// rename then only renames): plain, a zip, a folder.
func sameKind(from, to bundleKind) bool { return from == to }

// besideTarget is where the source beside the script goes for the
// script's new name (story.md beside film.fountain: film.md), "" if it
// keeps its name or one is there already.
func (w *docFile) besideTarget(r relocation, ref sourceRef) string {
	if ref.Origin != sourceBeside || r.keepBesideName || r.to == "" {
		return ""
	}
	t := strings.TrimSuffix(r.to, filepath.Ext(r.to)) + filepath.Ext(ref.Path)
	if absPath(t) == absPath(ref.Path) {
		return ""
	}
	if _, err := os.Stat(t); err == nil {
		return ""
	}
	return t
}

// sourceOutBeside is where a bundle's source goes leaving it for a plain
// file with its drafts in the folder beside: Name.md beside it, if free;
// "" for a kept copy.
func sourceOutBeside(r relocation) string {
	if r.how != flattenFolder || inBrowser {
		return ""
	}
	t := strings.TrimSuffix(r.to, filepath.Ext(r.to)) + ".md"
	if _, err := os.Stat(t); err == nil || absPath(t) == absPath(r.to) {
		return ""
	}
	return t
}

// planRow is one file of the script in the plan: what it is, where it is
// now and where it will be. fixed: its name is the format's, not the
// writer's; warn: it is left out.
type planRow struct {
	what, now, after string
	fixed, warn      bool
}

// extrasGroups are the extras by what they are: the drafts together, the
// production files each.
func extrasGroups(names []string) (drafts int, files []string) {
	seen := map[string]bool{}
	for _, n := range names {
		if rest, ok := strings.CutPrefix(n, versions.Dir); ok {
			if dir, _, sub := strings.Cut(rest, "/"); sub && !seen[dir] { // one folder a draft
				seen[dir] = true
				drafts++
			}
			continue
		}
		files = append(files, strings.TrimPrefix(n, productionDir))
	}
	return drafts, files
}

// otherFiles are the bundle's files that are neither its text, info.json,
// its source nor Accolade's extras: another app's, copied through.
func (b *textBundle) otherFiles() []string {
	if b == nil {
		return nil
	}
	var out []string
	for _, rel := range b.Files {
		if lb.IsJunk(rel) || rel == b.textName || rel == b.native ||
			strings.EqualFold(rel, "info.json") || rel == b.source || isExtra(rel) || isCarriedEntry(rel) {
			continue
		}
		out = append(out, rel)
	}
	return out
}

// planRows are the script's files and where each goes in r.
func (w *MainWindow) planRows(r relocation) []planRow {
	fromKind, toKind := w.kinds(r)
	old := T("not saved yet")
	if r.from != "" {
		old = filepath.Base(r.from)
	}
	newName := filepath.Base(r.to)
	what := T("Script")
	if w.markdown || isMarkdownFile(r.to) {
		what = T("Document")
	}
	verb := ""
	if !r.rename && r.from != "" {
		verb = T("a copy: ")
	}
	rows := []planRow{{what: what, now: old, after: newName}}
	if r.rename && r.from != "" && exists(r.to) && absPath(r.from) != absPath(r.to) && !sameFile(r.from, r.to) {
		rows[0].after, rows[0].warn = T("%s: a file by that name is there already", newName), true
	}
	inside := func(name string) string { return "inside " + name }
	beside := func(name string) string { return T("%s beside it", name) }

	lang, noCopy := w.langAfter(r)
	// the language: where it is kept now and after
	if !w.markdown && !isMarkdownFile(r.to) && (w.lex().dialect(w.language) || w.lex().dialect(lang)) {
		row := planRow{what: T("Language: %s", languageName(lang))}
		if lang != w.language {
			row.what = T("Language: %s → %s", languageName(w.language), languageName(lang))
		}
		std := T("%s: nowhere", languageName(w.lex().standard()))
		row.now = cmp.Or(languageHome(w.lex(), r.from, w.language, true, fromKind), std)
		switch {
		case r.from == "":
			row.now = T("not saved yet")
		case !w.languageSaid && fromKind == notBundle:
			row.now = T("nowhere (the Preferences' language, assumed)")
		}
		row.after = languageHome(w.lex(), r.to, lang, w.languageSaid || r.lang != "", toKind)
		if row.after == "" && w.lex().dialect(lang) {
			row.after = T("nowhere (the Preferences' language, assumed): the text as it is")
		}
		row.after = cmp.Or(row.after, std)
		rows = append(rows, row)
	}

	// the text inside a bundle: a name the format fixes
	if toKind != notBundle {
		text := "text.fountain"
		if w.markdown {
			text = "text.md"
		}
		if fromKind != notBundle && w.bundle != nil {
			text = w.bundle.textName
		}
		if !w.markdown && w.lex().dialect(lang) {
			copied := !noCopy || !strings.EqualFold(filepath.Ext(r.to), typeAccolade.ext)
			text = "text." + lang + ".fountain"
			if copied {
				text += T(", text.fountain (standard Fountain)")
			}
		}
		now := T("the file itself")
		if fromKind != notBundle && w.bundle != nil {
			now = inside(old)
		}
		rows = append(rows, planRow{what: T("%s, info.json", text), now: now, after: inside(newName), fixed: true})
	}

	// the source
	if !w.markdown {
		ref := w.sourceRef()
		switch ref.Origin {
		case sourceInside:
			rows = append(rows, planRow{what: T("Source"), now: T("in the script (/* Source */)"), after: T("in the script")})
		case sourceBundle:
			row := planRow{what: T("Source"), now: path.Base(ref.Entry) + " " + inside(old)}
			switch {
			case toKind != notBundle:
				row.what, row.after, row.fixed = ref.Entry, inside(newName), true
			case sourceOutBeside(r) != "":
				row.after = beside(filepath.Base(sourceOutBeside(r)))
			default:
				row.after = T("kept by Accolade")
			}
			rows = append(rows, row)
		case sourceKept:
			carried := carries(fromKind, toKind, ref)
			row := planRow{what: T("Source"), now: T("%s, kept by Accolade", filepath.Base(ref.Path))}
			if !strings.HasPrefix(ref.Path, keptSourcesDir()+string(filepath.Separator)) {
				row.now = T("%s, chosen", filepath.Base(ref.Path))
			}
			switch {
			case carried:
				row.what, row.after, row.fixed = bundleSourceName, inside(newName), true
			case r.rename:
				row.after = T("kept by Accolade, as now")
			default:
				row.after = T("%skept by Accolade", verb)
			}
			rows = append(rows, row)
		case sourceBeside:
			row := planRow{what: T("Source"), now: beside(filepath.Base(ref.Path))}
			t := w.besideTarget(r, ref)
			theirs := strings.TrimSuffix(r.to, filepath.Ext(r.to)) + filepath.Ext(ref.Path)
			switch {
			case carries(fromKind, toKind, ref):
				row.what, row.after, row.fixed = bundleSourceName, inside(newName), true
			case t != "":
				row.after = verb + beside(filepath.Base(t))
			case r.keepBesideName || absPath(theirs) == absPath(ref.Path):
				row.after = T("%s, as now", beside(filepath.Base(ref.Path)))
			default:
				row.after = T("%s is there already: that one is used", filepath.Base(theirs))
				row.warn = true
			}
			rows = append(rows, row)
		}
	}

	// drafts and production files
	home := w.extrasHome()
	names := home.names()
	if len(names) > 0 {
		drafts, files := extrasGroups(names)
		type group struct{ what, dir string }
		var groups []group
		if drafts > 0 {
			label := T("%d drafts", drafts)
			if drafts == 1 {
				label = T("1 draft")
			}
			groups = append(groups, group{label, versions.Dir})
		}
		for _, f := range files {
			groups = append(groups, group{f, productionDir})
		}
		for _, g := range groups {
			row := planRow{what: g.what, fixed: true}
			switch home.kind {
			case extrasBundle:
				row.now = g.dir + " " + inside(old)
			case extrasKept:
				row.now = T("kept by Accolade")
			case extrasBeside:
				row.now = T("%s/ beside it", filepath.Base(string(home.dir)))
			}
			switch {
			case toKind != notBundle:
				row.after = g.dir + " " + inside(newName)
			case fromKind != notBundle:
				switch r.how {
				case flattenFolder:
					row.after = T("%s/ beside it", filepath.Base(productionFolderOf(r.to)))
				case flattenDrop:
					row.after, row.warn = T("left out (%s keeps them)", old), true
				default:
					row.after = T("kept by Accolade")
				}
			case home.kind == extrasKept:
				row.after = map[bool]string{true: T("kept by Accolade, as now"), false: T("%skept by Accolade", verb)}[r.rename]
			case home.kind == extrasBeside:
				row.after = T("%s%s/ beside it", verb, filepath.Base(productionFolderOf(r.to)))
			}
			rows = append(rows, row)
		}
	}

	// the Lexington settings the script uses that are not the defaults:
	// only an .accolade carries them (lexington_carried.go)
	if lang, _ := w.langAfter(r); !w.markdown && carryFor(w.lex(), lang, w.scriptFormatKey(), w.titleTemplate()) != nil {
		carry := carryFor(w.lex(), lang, w.scriptFormatKey(), w.titleTemplate())
		row := planRow{what: T("Lexington settings it uses (%s)", bundleLexDir), now: T("your settings")}
		if w.bundle != nil && len(w.bundle.carriedNames) > 0 && carriesConf(r.from) {
			row.now = inside(old)
		}
		switch {
		case carriesConf(r.to):
			row.after, row.fixed = inside(newName), true
		case w.localFormatsNote() != "": // its own format: kept, said where (format_local.go)
			row.after = w.localFormatsNote()
			if len(carry.lex.Items()) > 0 {
				row.after, row.warn = row.after+"; "+T("the rest left out: only an .accolade takes it along"), true
			}
		default:
			row.after, row.warn = T("left out: only an .accolade takes them along"), true
		}
		rows = append(rows, row)
	}

	// another app's files in the bundle
	if fromKind != notBundle && w.bundle != nil {
		if others := w.bundle.otherFiles(); len(others) > 0 {
			row := planRow{what: T("%d other files (%s)", len(others), strings.Join(firstN(others, 3), ", ")), now: inside(old)}
			if len(others) == 1 {
				row.what = T("1 other file (%s)", others[0])
			}
			switch {
			case toKind != notBundle:
				row.after, row.fixed = inside(newName), true
			case r.rename:
				row.after, row.warn = T("left out: a plain file cannot hold them"), true
			default:
				row.after, row.warn = T("left out (%s keeps them)", old), true
			}
			rows = append(rows, row)
		}
	}
	return rows
}

// firstN are the first n of ss, "…" after them if there are more.
func firstN(ss []string, n int) []string {
	if len(ss) <= n {
		return ss
	}
	return append(slices.Clone(ss[:n]), "…")
}
