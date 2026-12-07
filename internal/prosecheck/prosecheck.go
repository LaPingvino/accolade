// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

// Package prosecheck implements language-aware prose checks for Markdown
// documents and adaptation sources: doubled words, near repetitions,
// long sentences, and (for English) filter words and passive voice.
package prosecheck

import (
	"bytes"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/LaPingvino/accolade/internal/editor/syntax"
)

// The prose checks' kinds.
const (
	CheckRepeat   = "repeat"
	CheckDouble   = "double"
	CheckSentence = "sentence"
	CheckFilter   = "filter"
	CheckPassive  = "passive"
)

// proseLong is the words a sentence has before it is a long one.
const proseLong = 45

// proseNear is how many words apart a word comes again close together.
const proseNear = 6

var (
	proseWordRe = regexp.MustCompile(`[\p{L}\p{M}][\p{L}\p{M}\p{N}'’]*`)
	// masked before reading: a link's address, a footnote's mark, a comment
	proseMaskRe = regexp.MustCompile(`\]\([^)]*\)|\[\^[^\]]*\]|<!--.*?-->|<[^>]+>`)
)

// englishStop are English's longer function words (proseLangs has the
// short ones), a repetition of which is not one.
var (
	englishStop = setOf("that", "this", "with", "from", "have", "were", "would", "could", "should", "there", "their", "they", "them", "then", "than",
		"what", "when", "which", "while", "will", "your", "about", "into", "only", "some", "very", "just", "been", "said", "says", "like", "also",
		"more", "much", "here", "where", "after", "before", "over", "under", "again", "even", "upon", "such", "each", "other", "these", "those")
	filterWords = setOf("felt", "feel", "feels", "saw", "sees", "heard", "hears", "noticed", "notices", "realized", "realised", "realizes",
		"wondered", "wonders", "seemed", "seems", "watched", "knew", "decided", "thought")
	beWords     = setOf("am", "is", "are", "was", "were", "be", "been", "being")
	participles = setOf("taken", "given", "seen", "done", "made", "known", "written", "told", "found", "held", "left", "brought", "thrown",
		"shown", "broken", "chosen", "driven", "eaten", "forgotten", "hidden", "spoken", "stolen", "torn", "worn", "kept", "sent", "put", "set",
		"caught", "taught", "bought", "built", "paid", "sold", "struck", "hit", "cut", "shut", "beaten", "bitten", "drawn", "grown", "thrust")
)

func setOf(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

// proseLang is what the prose checks know of a language: the common
// words that tell it, its function words (never a repetition), and the
// words that may stand twice in a row (Dutch "dat dat", English "had
// had": no typo).
type proseLang struct {
	common, stop, doubles map[string]bool
}

// proseLangs are the languages the checks tell, by code.
var proseLangs = map[string]proseLang{
	"en": {
		common:  setOf("the", "and", "of", "to", "a", "in", "is", "was", "it", "that", "he", "she", "with", "for", "his", "her", "you", "i", "on", "at"),
		stop:    englishStop,
		doubles: setOf("had", "that", "is"),
	},
	"nl": {
		common: setOf("de", "het", "een", "en", "van", "ik", "je", "dat", "die", "niet", "is", "op", "te", "er", "zijn", "met", "voor", "maar", "hij", "ze", "was", "naar", "ook", "wat"),
		stop: setOf("aan", "alle", "alles", "als", "altijd", "andere", "want", "toch", "toen", "tegen", "door", "over", "omdat", "zodat", "terwijl", "nadat", "voordat",
			"maar", "niet", "niets", "niemand", "iets", "iemand", "veel", "weer", "wel", "zich", "zelf", "zelfs", "zijn", "haar", "hun", "hen", "hem", "mijn", "jouw",
			"onze", "jullie", "deze", "dit", "dat", "die", "daar", "hier", "waar", "wat", "wie", "welke", "hoe", "naar", "voor", "achter", "onder", "boven", "tussen",
			"zonder", "binnen", "buiten", "bij", "uit", "met", "tot", "sinds", "heeft", "hebben", "had", "hadden", "was", "waren", "wordt", "worden", "werd", "werden",
			"zal", "zullen", "zou", "zouden", "kan", "kunnen", "kon", "konden", "moet", "moeten", "moest", "wil", "willen", "wilde", "mag", "mogen", "mocht",
			"geweest", "geen", "nog", "ook", "dan", "toe", "even", "heel", "erg", "meer", "meest", "zeer", "zo", "nu", "al", "pas", "eens", "ooit", "nooit"),
		doubles: setOf("je", "die", "dat", "er", "ze", "haar", "wat", "zij"),
	},
	"de": {
		common: setOf("der", "die", "und", "das", "ist", "nicht", "ich", "sie", "es", "ein", "eine", "zu", "den", "mit", "auf", "sich", "dem", "auch", "war", "er"),
		stop: setOf("aber", "alle", "alles", "als", "also", "auch", "auf", "aus", "bei", "bin", "bis", "dann", "darum", "dass", "dein", "deine", "denn", "dessen",
			"diese", "dieser", "dieses", "doch", "dort", "durch", "eine", "einem", "einen", "einer", "eines", "etwas", "gegen", "habe", "haben", "hatte", "hatten",
			"hier", "ihre", "ihren", "ihrem", "ihrer", "immer", "jetzt", "kann", "kein", "keine", "konnte", "können", "mein", "meine", "mich", "mir", "muss",
			"musste", "nach", "nicht", "nichts", "noch", "nun", "oder", "ohne", "schon", "sehr", "sein", "seine", "seinem", "seinen", "seiner", "sich", "sind",
			"soll", "sollte", "über", "unter", "viel", "vom", "von", "vor", "war", "waren", "warum", "was", "weil", "wenn", "werden", "wird", "wieder", "will",
			"wir", "wird", "wollte", "wurde", "wurden", "zum", "zur", "zwischen", "während", "einmal", "selbst", "euch", "uns", "unser", "unsere", "welche"),
		doubles: setOf("die", "das", "sie", "der"),
	},
	"fr": {
		common: setOf("le", "la", "les", "de", "et", "un", "une", "est", "que", "il", "elle", "je", "ne", "pas", "en", "du", "des", "dans", "qui", "pour"),
		stop: setOf("avec", "dans", "pour", "mais", "elle", "elles", "nous", "vous", "leur", "leurs", "cette", "cela", "comme", "tout", "tous", "toute", "toutes",
			"sans", "sous", "était", "étaient", "avait", "avaient", "sont", "être", "avoir", "fait", "plus", "très", "aussi", "encore", "quand", "alors", "donc",
			"puis", "même", "dont", "entre", "vers", "chez", "depuis", "pendant", "avant", "après", "rien", "jamais", "toujours", "quelque", "notre", "votre"),
		doubles: setOf("nous", "vous"),
	},
	"es": {
		common: setOf("el", "la", "los", "las", "de", "y", "que", "en", "un", "una", "es", "no", "se", "por", "con", "su", "para", "lo", "del", "al"),
		stop: setOf("como", "pero", "para", "porque", "cuando", "donde", "este", "esta", "esto", "estos", "estas", "ese", "esa", "eso", "todo", "toda", "todos",
			"todas", "muy", "más", "también", "sobre", "entre", "hasta", "desde", "sin", "había", "habían", "estaba", "estaban", "era", "eran", "fue", "ser",
			"estar", "tiene", "tenía", "ella", "ellos", "ellas", "nosotros", "nada", "nunca", "siempre", "ahora", "entonces", "después", "antes", "sus"),
		doubles: setOf(),
	},
	"eo": {
		common: setOf("la", "kaj", "estas", "estis", "de", "en", "al", "mi", "li", "ŝi", "ne", "ke", "kun", "por", "el", "sed", "tio", "ĉu", "ili", "ni"),
		stop: setOf("estas", "estis", "estos", "kiam", "ankaŭ", "ankoraŭ", "ĉar", "tiam", "kiu", "kiuj", "kio", "kiel", "kie", "tio", "tiu", "tiuj", "ĉiuj",
			"nur", "tre", "post", "antaŭ", "inter", "sur", "sub", "pri", "ŝin", "lin", "ilin", "ŝia", "ŝiaj", "lia", "liaj", "ilia", "iliaj", "nia", "via",
			"mia", "neniu", "ĉiu", "oni", "povas", "povis", "devas", "devis", "havas", "havis", "jam", "ankoraŭ", "eĉ", "ĉiam", "neniam", "nun", "poste"),
		doubles: setOf(),
	},
}

// proseLangOf is the language words read as (its code, "" for none told):
// the one whose common words are most among them, enough of them.
func proseLangOf(words []proseWord) string {
	if len(words) < 8 {
		return ""
	}
	best, bestN := "", 0
	for _, code := range slices.Sorted(maps.Keys(proseLangs)) {
		n := 0
		for _, w := range words {
			if proseLangs[code].common[w.low] {
				n++
			}
		}
		if n > bestN {
			best, bestN = code, n
		}
	}
	if bestN*100 < len(words)*15 {
		return ""
	}
	return best
}

// proseWord is a word of a paragraph: where it is (bytes, in the text)
// and its lower case.
type proseWord struct {
	start, end int
	low        string
}

// Para is a paragraph: its lines and bytes in the text.
type Para struct {
	First, Last int // lines
	Start, End  int // bytes
}

// proseParas are a Markdown text's paragraphs of prose (not headings,
// code, comments, lists, front matter), up to end (bytes).
func proseParas(text string, end int) []Para {
	lines := strings.Split(text, "\n")
	kinds := syntax.ClassifyMarkdown(lines)
	var out []Para
	at := 0
	open := false
	for i, l := range lines {
		if at >= end {
			break
		}
		prose := kinds[i] == syntax.Action || kinds[i] == syntax.MdQuote
		switch {
		case prose && open:
			p := &out[len(out)-1]
			p.Last, p.End = i, at+len(l)
		case prose:
			out = append(out, Para{First: i, Last: i, Start: at, End: at + len(l)})
			open = true
		default:
			open = false
		}
		at += len(l) + 1
	}
	return out
}

// proseWords are a paragraph's words, code spans and marks left out.
func proseWords(text string, p Para, codeSpans func(string) [][2]int) []proseWord {
	b := []byte(text[p.Start:p.End])
	for _, m := range proseMaskRe.FindAllIndex(b, -1) {
		for k := m[0]; k < m[1]; k++ {
			b[k] = ' '
		}
	}
	if codeSpans != nil {
		for ls := 0; ls <= len(b); {
			le := bytes.IndexByte(b[ls:], '\n')
			if le < 0 {
				le = len(b)
			} else {
				le += ls
			}
			for _, c := range codeSpans(string(b[ls:le])) {
				for k := ls + c[0]; k < ls+c[1]; k++ {
					b[k] = ' '
				}
			}
			ls = le + 1
		}
	}
	var out []proseWord
	for _, m := range proseWordRe.FindAllIndex(b, -1) {
		out = append(out, proseWord{p.Start + m[0], p.Start + m[1], strings.ToLower(string(b[m[0]:m[1]]))})
	}
	return out
}

// Finding is a prose check finding in bytes, carrying the structured
// details needed to render its message in any language.
type Finding struct {
	Start, End int
	Check      string
	Para       Para
	Word1      string // CheckDouble: first word; CheckRepeat: lowered word
	Word2      string // CheckDouble: second word
	Count      int    // CheckRepeat: span in words; CheckSentence: sentence words; CheckFilter/Passive: count
	List       string // CheckFilter/Passive: comma-separated sample words
}

// Find returns a Markdown text's prose findings up to bodyEnd (bytes),
// in their order.
func Find(text string, bodyEnd int, codeSpans func(string) [][2]int) []Finding {
	paras := proseParas(text, bodyEnd)
	words := make([][]proseWord, len(paras))
	var all []proseWord
	for i, p := range paras {
		words[i] = proseWords(text, p, codeSpans)
		all = append(all, words[i]...)
	}
	lang := proseLangOf(all)
	english := lang == "en" && len(all) >= 20
	known := proseLangs[lang] // none: no lists
	// the commonest words (more than 1 in 100, in a text long enough to
	// tell) are its function words too: not repetitions (in a language
	// without a list, all it knows of them)
	common := map[string]bool{}
	if !english && len(all) >= 300 {
		n := map[string]int{}
		for _, w := range all {
			n[w.low]++
		}
		for w, c := range n {
			if c >= 3 && c*100 > len(all) {
				common[w] = true
			}
		}
	}
	var out []Finding
	for i, p := range paras {
		ws := words[i]
		var found []Finding
		function := func(w string) bool { return known.stop[w] || known.common[w] || common[w] }
		// a word doubled, a typo (the first): not a valid double of the
		// language; in one without a list, a content word only
		for k := 0; k+1 < len(ws); k++ {
			w, n := ws[k], ws[k+1]
			if n.low != w.low || strings.TrimSpace(text[w.end:n.start]) != "" || known.doubles[w.low] ||
				(known.common == nil && (utf8.RuneCountInString(w.low) < 4 || function(w.low))) {
				continue
			}
			found = append(found, Finding{
				Start: w.start, End: n.end, Check: CheckDouble, Para: p,
				Word1: text[w.start:w.end], Word2: text[n.start:n.end],
			})
			break
		}
		// a content word twice close together (the first such pair; one
		// right after the other is the doubled word's)
		for k := range ws {
			w := ws[k]
			if utf8.RuneCountInString(w.low) < 4 || function(w.low) {
				continue
			}
			for j := k + 1; j < len(ws) && j-k <= proseNear; j++ {
				if j == k+1 && strings.TrimSpace(text[w.end:ws[j].start]) == "" {
					continue
				}
				if ws[j].low == w.low && !sentenceBetween(text[w.end:ws[j].start]) {
					found = append(found, Finding{
						Start: w.start, End: ws[j].end, Check: CheckRepeat, Para: p,
						Word1: w.low, Count: j - k + 1,
					})
					break
				}
			}
			if slices.ContainsFunc(found, func(f Finding) bool { return f.Check == CheckRepeat }) {
				break
			}
		}
		// the longest sentence, if long
		longS, longE, longN := 0, 0, 0
		forSentences(text, ws, func(s, e, n int) {
			if n > longN {
				longS, longE, longN = s, e, n
			}
		})
		if longN > proseLong {
			found = append(found, Finding{
				Start: longS, End: longE, Check: CheckSentence, Para: p, Count: longN,
			})
		}
		if english {
			var fl, pa []int // the words' indexes
			for k, w := range ws {
				if filterWords[w.low] {
					fl = append(fl, k)
				}
				if beWords[w.low] && k+1 < len(ws) {
					n := k + 1
					if strings.HasSuffix(ws[n].low, "ly") && n+1 < len(ws) {
						n++
					}
					if participle(ws[n].low) && !sentenceBetween(text[w.end:ws[n].start]) {
						pa = append(pa, k, n)
					}
				}
			}
			if len(fl) >= 3 {
				found = append(found, Finding{
					Start: ws[fl[0]].start, End: ws[fl[len(fl)-1]].end, Check: CheckFilter, Para: p,
					Count: len(fl), List: wordList(text, ws, fl, 1),
				})
			}
			if len(pa) >= 6 {
				found = append(found, Finding{
					Start: ws[pa[0]].start, End: ws[pa[len(pa)-1]].end, Check: CheckPassive, Para: p,
					Count: len(pa) / 2, List: wordList(text, ws, pa, 2),
				})
			}
		}
		slices.SortStableFunc(found, func(a, b Finding) int { return a.Start - b.Start })
		out = append(out, found...)
	}
	return out
}

// participle tells whether a word reads as a past participle.
func participle(w string) bool {
	return participles[w] || (strings.HasSuffix(w, "ed") && utf8.RuneCountInString(w) > 4)
}

// sentenceEnds end a sentence: Latin, Devanagari's danda, CJK's, Arabic's
// and Urdu's.
const sentenceEnds = ".!?।॥。！？؟۔"

// sentenceBetween tells whether a sentence ends in s (the text between two words).
func sentenceBetween(s string) bool {
	return strings.ContainsAny(s, sentenceEnds+";") || strings.Contains(s, "\n\n")
}

// forSentences calls f with each sentence of a paragraph's words: its
// bytes (first word's start to last's end) and its words.
func forSentences(text string, ws []proseWord, f func(s, e, n int)) {
	from := 0
	for k := range ws {
		if k+1 == len(ws) || strings.ContainsAny(text[ws[k].end:ws[k+1].start], sentenceEnds) {
			f(ws[from].start, ws[k].end, k-from+1)
			from = k + 1
		}
	}
}

// wordList names the first words at idx (a group of per words each), up
// to three groups.
func wordList(text string, ws []proseWord, idx []int, per int) string {
	var parts []string
	for g := 0; g+per <= len(idx) && len(parts) < 3; g += per {
		parts = append(parts, text[ws[idx[g]].start:ws[idx[g+per-1]].end])
	}
	s := strings.Join(parts, ", ")
	if len(idx)/per > 3 {
		s += "…"
	}
	return s
}
