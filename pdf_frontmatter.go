// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/LaPingvino/lexington/rules"
	"golang.org/x/text/unicode/norm"
)

// A screenplay published as a book (Fitzgerald's Three Comrades is
// the specimen) arrives with a cover, contents, preface and cast
// list in front of the script. Imported as a screenplay those pages
// become elements nobody wants, so importPDF marks them as
// boneyard (/* … */): preserved and restorable, never printed or
// counted as script, not dropped. That happens only when what
// precedes the script's own start is plainly book front matter —
// contents/preface/copyright markers over a substantial run of
// lines — never a script's own title page. First, the title-page
// fields are parsed out of the front matter (Title, Author, Credit,
// Source, Draft date, Copyright, Contact, Logline): explicit sane
// fields win, a contents byline ("Three Comrades, A Screenplay by
// …") and a copyright line fill what the cover's OCR garbled.
//
// The script's start is not only FADE IN: whatever opens it in
// screenplay format counts — a transition (CUT TO:, DISSOLVE TO:),
// a slugline in any of the script languages (INT./EXT., numbered
// shooting-script style included), an act/prologue heading, or a
// dialogue cluster with no slugline at all. A candidate must be
// followed by more screenplay format (a cluster, not a lone line
// the preface happens to quote), and no book marker may resume
// after it: a quoted excerpt in the preface is not the script.

// bookFrontMatterMarkers are the front-matter headings, by concept
// (contents in three languages is still one marker), in the scripts
// books are published in. Matching folds case and accents/diacritics
// (foldLine), so PREFÁCIO, Prefacio and PREFACE all count, and
// Arabic/Hebrew vowel marks may come and go.
var bookFrontMatterMarkers = [][]string{
	{"CONTENTS", "TABLE OF CONTENTS", "INHOUD", "INHOUDSOPGAVE", "INHALT",
		"INHALTSVERZEICHNIS", "SOMMAIRE", "TABLE DES MATIERES", "INDICE",
		"ENHAVO", "المحتويات", "الفهرس", "תוכן העניינים", "فهرست",
		"विषय-सूची", "विषय सूची", "目录", "目次", "목차", "СОДЕРЖАНИЕ",
		"ЗМІСТ", "ΠΕΡΙΕΧΟΜΕΝΑ", "İÇİNDEKİLER", "SPIS TREŚCI", "INNEHÅLL",
		"INDHOLD", "SISÄLLYS", "DAFTAR ISI", "MỤC LỤC", "สารบัญ"},
	{"PREFACE", "FOREWORD", "VOORWOORD", "VORWORT", "GELEITWORT",
		"AVANT-PROPOS", "PROLOGO", "PREFACIO", "PREFAZIONE", "ANTAŬPAROLO",
		"المقدمة", "تمهيد", "تصدير", "הקדמה", "پیشگفتار", "دیباچہ",
		"प्रस्तावना", "序言", "前言", "序文", "서문", "머리말",
		"ПРЕДИСЛОВИЕ", "ПЕРЕДМОВА", "ΠΡΟΛΟΓΟΣ", "ÖNSÖZ", "PRZEDMOWA",
		"FÖRORD", "FORORD", "ESIPUHE", "KATA PENGANTAR", "LỜI NÓI ĐẦU", "คำนำ"},
	{"INTRODUCTION", "INLEIDING", "EINLEITUNG", "INTRODUCCION",
		"INTRODUCAO", "INTRODUZIONE", "ENKONDUKO", "مدخل", "מבוא",
		"مقدمه", "भूमिका", "引言", "はじめに", "ВВЕДЕНИЕ", "ВСТУП",
		"ΕΙΣΑΓΩΓΗ", "GİRİŞ", "WSTĘP", "INLEDNING", "INDLEDNING",
		"JOHDANTO", "PENDAHULUAN", "GIỚI THIỆU", "บทนำ"},
	{"ACKNOWLEDGMENTS", "ACKNOWLEDGEMENTS", "DANKWOORD", "DANKSAGUNG",
		"REMERCIEMENTS", "AGRADECIMIENTOS", "AGRADECIMENTOS",
		"RINGRAZIAMENTI", "DANKOJ", "شكر وتقدير", "תודות", "致谢",
		"謝辞", "БЛАГОДАРНОСТИ", "ΕΥΧΑΡΙΣΤΙΕΣ"},
	{"EDITORIAL NOTE", "NOTE DE L'EDITEUR", "NOTA EDITORIAL",
		"ملاحظة المحرر", "הערת העורך"},
	{"COPYRIGHT", "ALL RIGHTS RESERVED", "ALLE RECHTEN VOORBEHOUDEN",
		"ALLE RECHTE VORBEHALTEN", "TOUS DROITS RESERVES",
		"TODOS LOS DERECHOS RESERVADOS", "TODOS OS DIREITOS RESERVADOS",
		"حقوق النشر", "כל הזכויות שמורות", "版权所有", "著作権",
		"ВСЕ ПРАВА ЗАЩИЩЕНЫ"},
	{"ISBN"},
	{"CAST", "CHARACTERS", "DRAMATIS PERSONAE", "ROLVERDELING",
		"BESETZUNG", "DISTRIBUTION", "REPARTO", "ELENCO", "INTERPRETI",
		"الشخصيات", "طاقم العمل", "דמויות", "演员表", "人物表",
		"登場人物", "등장인물", "ДЕЙСТВУЮЩИЕ ЛИЦА"},
}

// foldLine folds a line for marker/keyword matching: upper case,
// accents and vowel marks gone, punctuation at the edges gone.
func foldLine(s string) string {
	s = norm.NFD.String(strings.TrimSpace(s))
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, s)
	s = strings.ToUpper(norm.NFC.String(s))
	return strings.Trim(s, " \t#*.:：-—–")
}

func trimBookFrontMatter(text string) string {
	lines := strings.Split(text, "\n")
	start := screenplayStart(lines)
	if start < 0 {
		return text
	}
	fields := parseFrontMatterFields(lines[:start])
	front := strings.TrimRight(strings.Join(lines[:start], "\n"), " \t\n")
	// a boneyard mark inside cannot end the boneyard early
	front = strings.ReplaceAll(front, "*/", "* /")
	boneyard := "/* Book front matter (cover, contents, preface) — preserved, not part of the script\n" +
		front + "\n*/"
	body := strings.Join(lines[start:], "\n")
	if len(fields) == 0 {
		return boneyard + "\n\n" + body
	}
	return strings.Join(fields, "\n") + "\n\n" + boneyard + "\n\n" + body
}

// parseFrontMatterFields reads the title-page fields out of book
// front matter, in title-page order. Explicit sane fields first
// (first occurrence wins); byline and copyright patterns fill the
// gaps. OCR garbage values are refused.
func parseFrontMatterFields(lines []string) []string {
	found := map[string]string{}
	var contact []string
	canonical := map[string]string{
		"title": "Title", "credit": "Credit", "author": "Author",
		"authors": "Author", "source": "Source", "draft date": "Draft date",
		"copyright": "Copyright", "logline": "Logline", "notes": "Notes",
		"contact": "Contact",
	}
	// every script language's own title-page keys (العنوان is Title,
	// TITEL is Title), folded like the markers
	for _, lang := range append(scriptLanguages(), rules.Hekaya) {
		for key, std := range lexSettings.Language(lang).TitleKeys {
			switch std {
			case "Title", "Credit", "Author", "Source", "Draft date",
				"Copyright", "Logline", "Notes", "Contact":
				canonical[foldLine(key)] = std
			}
		}
	}
	for i, line := range lines {
		key, value, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if canonical[foldLine(key)] == "Contact" && i < 25 && len(contact) == 0 {
			if value != "" && saneTitleValue(value) {
				contact = append(contact, value)
			}
			for j := i + 1; j < len(lines); j++ {
				if !strings.HasPrefix(lines[j], "   ") && !strings.HasPrefix(lines[j], "\t") {
					break
				}
				if v := strings.TrimSpace(lines[j]); v != "" {
					contact = append(contact, v)
				}
			}
			continue
		}
		name, known := canonical[foldLine(key)]
		if !known {
			name, known = canonical[strings.ToLower(strings.TrimSpace(key))]
		}
		if !known || found[name] != "" || utf8.RuneCountInString(value) > 100 || !saneTitleValue(value) {
			continue
		}
		found[name] = value
	}
	// Inferred: a contents byline, a "Screenplay/Written by" line, a
	// copyright line.
	for _, line := range lines[:min(len(lines), 160)] {
		t := strings.TrimSpace(line)
		for _, sep := range []string{", A Screenplay by ", ", a screenplay by ",
			", A screenplay by ", " — a screenplay by ", " - a screenplay by "} {
			if title, author, ok := strings.Cut(t, sep); ok {
				if found["Title"] == "" && saneTitleValue(title) {
					found["Title"] = strings.TrimSpace(title)
				}
				if found["Author"] == "" {
					found["Author"] = namePrefix(author)
				}
			}
		}
		for _, p := range []string{"Screenplay by ", "Written by ", "Adapted by "} {
			if strings.HasPrefix(t, p) && found["Author"] == "" && saneName(t[len(p):]) {
				found["Author"] = strings.TrimSpace(t[len(p):])
				if found["Credit"] == "" && p != "Written by " {
					found["Credit"] = strings.TrimSuffix(p, " by ")
				}
			}
		}
		if rest, ok := strings.CutPrefix(t, "Copyright "); ok && found["Copyright"] == "" {
			if saneTitleValue(rest) {
				found["Copyright"] = rest
			}
			if _, author, ok := strings.Cut(rest, " by "); ok &&
				found["Author"] == "" && saneName(author) {
				found["Author"] = strings.TrimSpace(author)
			}
		}
	}
	var out []string
	for _, name := range []string{"Title", "Credit", "Author", "Source",
		"Draft date", "Copyright", "Logline", "Notes"} {
		if found[name] != "" {
			out = append(out, name+": "+found[name])
		}
	}
	// a lone OCR word is no contact: an address has an @, a number,
	// or more than one line
	addressLike := len(contact) > 1
	for _, c := range contact {
		if strings.ContainsAny(c, "@0123456789") {
			addressLike = true
		}
	}
	if len(contact) > 0 && addressLike {
		out = append(out, "Contact:")
		for _, c := range contact {
			out = append(out, "    "+c)
		}
	}
	return out
}

// namePrefix is the name at the start of s, stopping where OCR
// confetti or the next contents entry begins ("F Scott Fitzgerald
// A i i i i Afterword …" is F Scott Fitzgerald).
func namePrefix(s string) string {
	var words []string
	for _, w := range strings.Fields(s) {
		if len(words) >= 4 || strings.Contains(w, ".") && len(w) > 2 && !strings.HasSuffix(w, ".") {
			break
		}
		if r, _ := utf8.DecodeRuneInString(w); unicode.IsLower(r) &&
			!nameParticle(w) || utf8.RuneCountInString(w) == 1 && len(words) >= 2 {
			break // lowercase or a stray letter: confetti or prose
		}
		words = append(words, w)
	}
	name := strings.Join(words, " ")
	if !saneName(name) {
		return ""
	}
	return name
}

// saneName: a person's name, not a sentence or OCR confetti.
func saneName(s string) bool {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "."))
	words := strings.Fields(s)
	if len(words) == 0 || len(words) > 5 || !saneTitleValue(s) {
		return false
	}
	for _, w := range words {
		if r, _ := utf8.DecodeRuneInString(w); unicode.IsLower(r) &&
			utf8.RuneCountInString(w) > 2 && !nameParticle(w) {
			return false // a lowercase word: prose (particles excepted)
		}
	}
	return true
}

// nameParticle: the lowercase words names carry (van, de, bin, …).
func nameParticle(w string) bool {
	switch strings.ToLower(w) {
	case "van", "von", "de", "der", "den", "ten", "ter", "het", "'t",
		"di", "da", "do", "dos", "das", "del", "della", "le", "la",
		"bin", "ibn", "ben", "bar", "al", "el", "af", "av", "zu", "zum":
		return true
	}
	return false
}

// screenplayStart is where the script itself begins in a book's
// front matter, or -1: the earliest line that opens in screenplay
// format, is followed by a cluster of it, has book markers before
// it and none resuming after it. A lone strong line (a slugline or
// transition with no cluster after it) is the fallback, as before.
func screenplayStart(lines []string) int {
	limit := min(len(lines), 600)
	fallback := -1
	for i := 20; i < limit; i++ {
		kind := scriptLineKind(lines, i)
		if kind == kindNone {
			continue
		}
		if !bookMarkersBefore(lines, i) || bookMarkerAfter(lines, i) {
			continue
		}
		// a no-capitals cue must come back (the repeat rule): a
		// short prose line over a sentence is not a name
		if kind == kindCue && !isCharacterCue(strings.TrimSpace(lines[i])) &&
			!cueRepeats(lines, i) {
			continue
		}
		if formatCluster(lines, i) {
			return i
		}
		if fallback < 0 && kind != kindCue {
			fallback = i
		}
	}
	return fallback
}

// bookMarkersBefore: what precedes i is plainly book front matter —
// at least two distinct markers, or one over a long run.
func bookMarkersBefore(lines []string, i int) bool {
	seen := map[string]bool{}
	for _, line := range lines[:i] {
		if m := bookMarker(line); m != "" {
			seen[m] = true
		}
	}
	return len(seen) >= 2 || (len(seen) == 1 && i >= 60)
}

// bookMarkerAfter: a book marker resuming shortly after i means i
// was inside the front matter (a quoted excerpt), not the script.
func bookMarkerAfter(lines []string, i int) bool {
	for j := i + 1; j < min(len(lines), i+150); j++ {
		if bookMarker(lines[j]) != "" {
			return true
		}
	}
	return false
}

func bookMarker(line string) string {
	folded := foldLine(line)
	for i, forms := range bookFrontMatterMarkers {
		for _, m := range forms {
			fm := foldLine(m)
			if folded == fm || strings.HasPrefix(folded, fm+" ") ||
				strings.HasPrefix(folded, fm+":") || strings.HasPrefix(folded, fm+"：") {
				return string(rune('a' + i)) // the concept, not the wording
			}
		}
	}
	return ""
}

type scriptKind int

const (
	kindNone scriptKind = iota
	kindSlugline
	kindTransition
	kindAct
	kindCue
)

// scriptLineKind classifies a line as a screenplay element that can
// open a script. A cue counts only with dialogue under it: a cast
// list's names over names are not dialogue.
func scriptLineKind(lines []string, i int) scriptKind {
	trimmed := strings.TrimSpace(lines[i])
	if trimmed == "" || bookMarker(trimmed) != "" {
		return kindNone
	}
	up := strings.ToUpper(trimmed)
	switch {
	case isSlugline(up):
		return kindSlugline
	case isOpeningTransition(up):
		return kindTransition
	case isActHeading(up):
		return kindAct
	case isCueWithDialogue(lines, i):
		return kindCue
	}
	return kindNone
}

// isSlugline: a scene heading in any script language, forced (a
// leading dot), numbered shooting-script style ("1. INT. …"), or
// with OCR's comma for the dot ("INT, HOUSE").
func isSlugline(up string) bool {
	s := strings.TrimPrefix(up, ".")
	// a scene number in front: digits, then . or ) or -
	j := 0
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	if j > 0 && j < len(s) && strings.ContainsRune(".)-", rune(s[j])) {
		s = strings.TrimSpace(s[j+1:])
	}
	for _, p := range []string{"INT,", "EXT,", "INT;", "EXT;"} {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	for _, lang := range scriptLanguages() {
		if isSceneHeadingIn(s, sceneStarts(lang)) {
			return true
		}
	}
	return false
}

// isOpeningTransition: FADE IN and its kin, plus Fountain's
// transitions (an uppercase line ending in TO:, or forced with >).
func isOpeningTransition(up string) bool {
	for _, p := range []string{"FADE IN", "IRIS IN", "IRIS OUT",
		"淡入", "फ़ेड इन", "פייד אין", "ظهور تدريجي", "F.I.", "F.I"} {
		if up == p || strings.HasPrefix(up, p+":") || strings.HasPrefix(up, p+".") ||
			strings.HasPrefix(up, p+"：") {
			return true
		}
	}
	if isTransition(up) && up != "THE END" {
		return true
	}
	// every script language's own transitions and transition ends
	// (قطع إلى, 淡出, 디졸브, …), marks around them allowed
	folded := foldLine(up)
	for _, lang := range append(scriptLanguages(), rules.Hekaya) {
		l := lexSettings.Language(lang)
		for _, tr := range l.Transitions {
			if folded == foldLine(tr) {
				return true
			}
		}
		for _, end := range l.TransitionEnds {
			if end != "" && hasTransitionEnd(up, folded, end) {
				return true
			}
		}
	}
	return false
}

// hasTransitionEnd reports whether a line ends in a TransitionEnd
// (" TO:", " ל:", " टू"). foldLine strips the trailing colon, and
// the colon is vital here: prose ending in the word "to" is not a
// transition, and PHOTO: is not " TO:" either. So an end that
// carries a colon demands one on the line (fullwidth counts), a
// leading space in the end demands the word boundary, and a
// colonless end (Hindi " टू") matches with or without one.
func hasTransitionEnd(up, folded, end string) bool {
	trimmedEnd := strings.TrimSpace(end)
	if strings.HasSuffix(trimmedEnd, ":") || strings.HasSuffix(trimmedEnd, "：") {
		line := strings.Trim(up, " \t#*-—–")
		if !strings.HasSuffix(line, ":") && !strings.HasSuffix(line, "：") {
			return false
		}
	}
	core := foldLine(end)
	if core == "" {
		return false
	}
	if strings.HasPrefix(end, " ") {
		return folded == core || strings.HasSuffix(folded, " "+core)
	}
	return strings.HasSuffix(folded, core)
}

// isActHeading: the headings a script can open under instead of a
// slugline.
func isActHeading(up string) bool {
	s := strings.TrimPrefix(up, "#")
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), ":"))
	for _, h := range []string{
		"ACT ONE", "ACT TWO", "ACT THREE", "ACT 1", "ACT 2", "ACT 3",
		"PROLOGUE", "EPILOGUE", "TEASER", "COLD OPEN", "MONTAGE",
		"SERIES OF SHOTS", "INTERCUT", "FLASHBACK",
		"EERSTE BEDRIJF", "ERSTER AKT", "ACTE I", "ACTO I", "ATTO I",
		"الفصل الأول", "מערכה ראשונה", "第一幕", "第一场", "제1막",
		"ДЕЙСТВИЕ ПЕРВОЕ", "ΠΡΑΞΗ ΠΡΩΤΗ",
	} {
		if s == h || strings.HasPrefix(s, h+" ") || strings.HasPrefix(s, h+" -") {
			return true
		}
	}
	return false
}

// isCueWithDialogue: a character cue with a dialogue line under it
// — sentence-like, not another name or heading.
func isCueWithDialogue(lines []string, i int) bool {
	trimmed := strings.TrimSpace(lines[i])
	name := strings.TrimPrefix(trimmed, "@")
	if utf8.RuneCountInString(name) > 40 || bookMarker(name) != "" {
		return false
	}
	if !isCharacterCue(name) && !isNoCapsCue(name) {
		return false
	}
	for j := i + 1; j < min(len(lines), i+3); j++ {
		next := strings.TrimSpace(lines[j])
		if next == "" {
			continue
		}
		if scriptLineKind(lines, j) != kindNone || isCharacterCue(next) {
			return false
		}
		// dialogue talks: a sentence's shape, in any script — words
		// enough, or CJK length, and not a name over a name
		return len(strings.Fields(next)) >= 2 || utf8.RuneCountInString(next) >= 6
	}
	return false
}

// isNoCapsCue: a cue in a script without capitals (Arabic, Hebrew,
// CJK, Devanagari…): a short name-shaped line, no sentence end.
// The cluster check keeps prose headings from counting alone.
func isNoCapsCue(name string) bool {
	if strings.ContainsAny(name, ".!?؟。！？:：،؛") {
		return false
	}
	words := strings.Fields(name)
	if len(words) == 0 || len(words) > 4 {
		return false
	}
	for _, r := range name {
		if unicode.IsLetter(r) && unicode.IsUpper(r) {
			return false // a cased script: caps rule already judged it
		}
	}
	return hasLetter(name)
}

// cueRepeats: the same cue line again within sixty lines.
func cueRepeats(lines []string, i int) bool {
	name := strings.TrimSpace(lines[i])
	for j := i + 1; j < min(len(lines), i+60); j++ {
		if strings.TrimSpace(lines[j]) == name && isCueWithDialogue(lines, j) {
			return true
		}
	}
	return false
}

// formatCluster: screenplay format keeps coming after i — at least
// two kinds of element, or three cues — within the next sixty
// lines. A lone slugline the preface quotes has prose after it.
func formatCluster(lines []string, i int) bool {
	kinds := map[scriptKind]bool{}
	cues := 0
	for j := i; j < min(len(lines), i+60); j++ {
		switch k := scriptLineKind(lines, j); k {
		case kindNone:
		case kindCue:
			kinds[k] = true
			cues++
		default:
			kinds[k] = true
		}
	}
	return len(kinds) >= 2 || cues >= 3
}

// saneTitleValue: a title page field worth keeping, not OCR confetti
// ("i a a"): real words, mostly longer than a letter, with vowels.
func saneTitleValue(v string) bool {
	words := strings.Fields(v)
	if len(words) == 0 {
		return false
	}
	letters, vowels, cased := 0, 0, 0
	for _, w := range words {
		for _, r := range foldLine(w) {
			if !unicode.IsLetter(r) {
				continue
			}
			letters++
			if unicode.IsUpper(r) || unicode.IsLower(r) {
				cased++
			}
			if strings.ContainsRune("AEIOUYАЕЁИОУЫЭЮЯΑΕΗΙΟΥΩ", r) {
				vowels++
			}
		}
	}
	if letters < 2 {
		return false
	}
	// confetti is single letters repeated ("i a a"); CJK/Arabic/
	// Hebrew titles need no vowels and no spaces
	if cased > 0 && vowels == 0 {
		return false
	}
	if len(words) >= 3 {
		return float64(letters)/float64(len(words)) >= 2.5
	}
	return float64(letters)/float64(len(words)) >= 2 || letters >= 4
}
