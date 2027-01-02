// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import "strings"

// A screenplay published as a book (Fitzgerald's Three Comrades is
// the specimen) arrives with a cover, contents, preface and cast
// list in front of the script. Imported as a screenplay those pages
// become elements nobody wants, so importPDF drops them: everything
// before the script's own start (FADE IN, else its first slugline)
// goes, but only when what precedes it is plainly book front matter
// — contents/preface/copyright markers over a substantial run of
// lines — never a script's own title page. A sane Title:/Author:
// from that title page is kept; OCR garbage in those fields is not.

var bookFrontMatterMarkers = []string{
	"CONTENTS", "PREFACE", "FOREWORD", "INTRODUCTION",
	"ACKNOWLEDGMENTS", "ACKNOWLEDGEMENTS", "EDITORIAL NOTE",
	"COPYRIGHT", "ALL RIGHTS RESERVED", "ISBN",
}

func trimBookFrontMatter(text string) string {
	lines := strings.Split(text, "\n")
	start := -1
	limit := min(len(lines), 400)
	for i := 0; i < limit; i++ {
		if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(lines[i])), "FADE IN") {
			start = i
			break
		}
	}
	if start < 0 {
		for i := 0; i < limit; i++ {
			up := strings.ToUpper(strings.TrimSpace(lines[i]))
			if strings.HasPrefix(up, "INT.") || strings.HasPrefix(up, "EXT.") ||
				strings.HasPrefix(up, "INT/EXT") || strings.HasPrefix(up, "EST.") {
				start = i
				break
			}
		}
	}
	if start < 20 {
		return text
	}
	markers := 0
	seen := map[string]bool{}
	for _, line := range lines[:start] {
		up := strings.ToUpper(strings.TrimSpace(line))
		for _, m := range bookFrontMatterMarkers {
			if !seen[m] && (up == m || strings.HasPrefix(up, m+" ") || strings.HasPrefix(up, m+":")) {
				seen[m] = true
				markers++
			}
		}
	}
	if markers < 2 && !(markers == 1 && start >= 60) {
		return text
	}
	var kept []string
	for _, line := range lines[:min(start, 15)] {
		for _, key := range []string{"Title:", "Author:"} {
			if strings.HasPrefix(line, key) && saneTitleValue(strings.TrimSpace(line[len(key):])) {
				kept = append(kept, line)
			}
		}
	}
	body := strings.Join(lines[start:], "\n")
	if len(kept) == 0 {
		return body
	}
	return strings.Join(kept, "\n") + "\n\n" + body
}

// saneTitleValue: a title page field worth keeping, not OCR confetti
// ("i a a"): real words, mostly longer than a letter, with vowels.
func saneTitleValue(v string) bool {
	words := strings.Fields(v)
	if len(words) == 0 {
		return false
	}
	letters, vowels := 0, 0
	for _, w := range words {
		for _, r := range strings.ToLower(w) {
			if r >= 'a' && r <= 'z' {
				letters++
				if strings.ContainsRune("aeiouy", r) {
					vowels++
				}
			}
		}
	}
	return letters >= 3 && vowels > 0 && float64(letters)/float64(len(words)) >= 2.5
}
