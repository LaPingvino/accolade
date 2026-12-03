// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"

	"github.com/LaPingvino/lexington/lex"
)

// Places in the script for what comes from the source: the scenes'
// names, where a new scene goes. Pure functions of the text.

// spanLabels are the script's spans' names as the pane shows them, by
// their first line: a scene by its number ("Scene 4", the locked label
// if the numbers are locked, else counted), a section by its heading,
// the part before any heading as such.
func spanLabels(text string, starts []string) map[int]string {
	body := text[:bodyEndByte(text)]
	heads := sceneHeads(body, starts)
	o := lex.NumberOptions{}
	if l := sceneLockOf(text); l.locked {
		o = lex.NumberOptions{Locked: true, Style: l.style}
	}
	nums := sceneNumbersFor(heads, o)
	out := map[int]string{0: T("the title page")}
	for i, h := range heads {
		n := nums[i]
		if n == "" {
			n = fmt.Sprint(i + 1)
		}
		out[h.line] = T("Scene %s", n)
	}
	for _, it := range outlineOf(body, starts) {
		if !it.Scene {
			out[it.Line] = strings.Repeat("#", max(it.Level, 1)) + " " + it.Text
		}
	}
	return out
}

// runeLineOf is the line a rune offset is on.
func runeLineOf(text string, at int) int {
	r := []rune(text)
	return strings.Count(string(r[:max(0, min(at, len(r)))]), "\n")
}

// spanHeading is a span's heading after its label: " · INT. HOUSE".
func spanHeading(s sceneSpan) string {
	if s.Heading == "" {
		return ""
	}
	return " · " + s.Heading
}

// scriptBodyLines is how many lines the script has before its blocks (the
// Adaptation, Source and notes blocks at its end): a scene put "at the
// end" goes before them.
func scriptBodyLines(text string) int {
	body := []rune(text)[:bodyEnd(text)]
	return strings.Count(strings.TrimRight(string(body), "\n"), "\n") + 1
}

// afterParagraph is the line after the paragraph at line: the next blank
// line's (the line itself if blank).
func afterParagraph(text string, line int) int {
	ls := strings.Split(text, "\n")
	for i := line; i < len(ls); i++ {
		if strings.TrimSpace(ls[i]) == "" {
			return i
		}
	}
	return len(ls)
}

// insertBlock is the edit putting block in before line (at the end of
// the script's body, before its blocks, for a line past it), with a
// blank line before and after it: an insertion only, nothing replaced
// (a shared script merges it as it is: docs/COLLAB.md).
func insertBlock(text string, line int, block string) sceneEdit {
	r := []rune(text)
	body := bodyEnd(text)
	lines := scriptBodyLines(text)
	if line < lines {
		at := 0 // line's start
		for i, l := 0, 0; i < len(r) && l < line; i++ {
			if r[i] == '\n' {
				l++
				at = i + 1
			}
		}
		ed := sceneEdit{At: at, Replace: at, Text: block + "\n\n"}
		if at >= 2 && r[at-2] != '\n' { // the line before is not blank
			ed.Text = "\n" + ed.Text
		}
		if at < len(r) && r[at] == '\n' { // the line there is blank already
			ed.Text = strings.TrimSuffix(ed.Text, "\n")
		}
		return ed
	}
	at := len([]rune(strings.TrimRight(string(r[:body]), "\n")))
	lead := "\n\n"
	if at == 0 {
		lead = ""
	}
	trailing := 0 // the newlines after the body, kept after the block
	for i := at; i < len(r) && r[i] == '\n'; i++ {
		trailing++
	}
	need := 2 // a blank line before the blocks
	if body == len(r) {
		need = 1 // the file's last line ended
	}
	ed := sceneEdit{At: at, Replace: at, Text: lead + block}
	if trailing < need {
		ed.Text += strings.Repeat("\n", need-trailing)
	}
	return ed
}
