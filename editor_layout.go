// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"math"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/lexington/layout"
	"github.com/LaPingvino/lexington/rules"

	"github.com/LaPingvino/accolade/internal/editor/wrap"
	isyntax "github.com/LaPingvino/inquire/syntax"
	"github.com/LaPingvino/lexington/syntax"
)

// The editor lays the script out as Lexington prints it: each element in
// its column, width and alignment from the script format's rules. The
// text itself has no layout spaces (Fountain does not need them).

// elementRules are the Lexington rules of the editor's elements; the
// others are laid out as action.
var elementRules = map[isyntax.Kind]string{
	syntax.SceneHeading:  "scene",
	syntax.Character:     "speaker",
	syntax.Parenthetical: "paren",
	syntax.Dialogue:      "dialog",
	syntax.Transition:    "trans",
	syntax.Centered:      "center",
	syntax.Lyrics:        "lyrics",
}

// editorFormat is how the editor lays out each element with a set of
// rules, and how many columns wide its page is.
func editorFormat(set rules.Set) (func(isyntax.Kind) wrap.Format, int) {
	if set == nil {
		set = rules.Default
	}
	margin := layout.Margin(set)
	format := func(key string) wrap.Format { return formatOf(set.Get(key), margin) }
	action := format("action")
	formats := map[isyntax.Kind]wrap.Format{}
	page := action.Indent + action.Width
	for k, key := range elementRules {
		formats[k] = format(key)
		page = max(page, formats[k].Indent+formats[k].Width)
	}
	return func(k isyntax.Kind) wrap.Format {
		if f, ok := formats[k]; ok {
			return f
		}
		return action
	}, page
}

// formatOf is how the editor lays out an element printed in f: its
// columns from the set's margin, its alignment, its prefix and postfix
// (what the page shows besides the text: BOB:, wrap's arrange.go; none
// for an element not printed).
func formatOf(r rules.Format, margin float64) wrap.Format {
	columns := func(inches float64) int { return int(math.Round(inches * layout.CharsPerInch)) }
	f := wrap.Format{Indent: columns(r.Left - margin), Width: columns(layout.PageWidth - r.Left - r.Right)}
	if r.Align != "" {
		f.Align = strings.ToUpper(r.Align)[0]
	}
	if !r.Hide {
		f.Pre, f.Post = r.Prefix, r.Postfix
	}
	return f
}

// editorArrange is how the editor arranges the lines as the set prints
// them (Joop: "make the editor show what the page will show"): a line on
// the row of the one before it as its format's Join says (Lexington's
// rules.Set.Arrange: a parenthetical on the name's line, NAME: text, a
// transition at the end of the action, the blank lines between them
// taking no row), and an AV script's shot and its sound side by side
// (Lexington's PDF: the speeches after an action beside it). nil for a
// set that does neither: the lines as always.
func editorArrange(set rules.Set) func(lines []string, kinds []isyntax.Kind, formats []wrap.Format, rtl []bool) {
	if set == nil {
		return nil
	}
	joining := false
	for k, f := range set {
		if f.Join != "" && !f.Hide && !rules.HeadingSlot(k) { // a heading's part is no line of its own
			joining = true
		}
	}
	side := set.SideBySide()
	if !joining && !side {
		return nil
	}
	margin := layout.Margin(set)
	return func(lines []string, kinds []isyntax.Kind, formats []wrap.Format, rtl []bool) {
		placed := make([]bool, len(kinds)) // an AV row's lines: not joined
		if side {
			arrangeSides(kinds, formats, rtl, placed)
		}
		if !joining {
			return
		}
		anchor, last := -1, "" // the line the next may join, and the element its row ends with
		for i, k := range kinds {
			switch k {
			case isyntax.Empty:
				continue
			case syntax.PageBreak, syntax.TitlePage, syntax.Note, syntax.Synopsis, syntax.Section:
				anchor = -1
				continue
			}
			key := elementKey(k)
			f, ok := set[key]
			if ok && f.Join != "" && !f.Hide && anchor >= 0 && !placed[i] && !rtl[i] && !rtl[anchor] &&
				(anchor == i-1 || key == rules.KeyTrans.String()) && joinsOnto(set, key, f.To, last) {
				jf := formatOf(set.JoinFormat(key), margin)
				jf.Join, jf.Sep = f.Join, f.Separator
				formats[i] = jf
				for b := anchor + 1; b < i; b++ { // the blank lines between: no row
					formats[b].Join = wrap.JoinAfter
				}
				last = key
				continue
			}
			anchor, last = i, key
			if placed[i] {
				anchor = -1
			}
		}
	}
}

// elementKey is the element (Lexington's key) of a line of kind k.
func elementKey(k isyntax.Kind) string {
	if key, ok := elementRules[k]; ok {
		return key
	}
	return rules.KeyAction.String()
}

// joinsOnto tells whether an element (key, its format's To) goes on a
// row that ends with the element last, as Lexington's Set.joins says.
func joinsOnto(set rules.Set, key, to, last string) bool {
	if to == "" {
		to = set.JoinsTo(key)
	}
	return to == "" || to == last
}

// arrangeSides marks an AV script's shots that have sound after them, as
// Lexington's PDF prints them side by side (pdf's sideBySide): the shot
// (action lines with no blank line between) in the first column, the
// speeches after it (past the blank lines before them, which take no
// row) in the second, with the blank lines between them; placed says
// which lines are in such a row.
func arrangeSides(kinds []isyntax.Kind, formats []wrap.Format, rtl []bool, placed []bool) {
	inSpeech := func(k isyntax.Kind) bool {
		return k == syntax.Dialogue || k == syntax.Parenthetical || k == syntax.Lyrics
	}
	for i := 0; i < len(kinds); {
		if kinds[i] != isyntax.Action || rtl[i] {
			i++
			continue
		}
		shot := i + 1
		for shot < len(kinds) && kinds[shot] == isyntax.Action && !rtl[shot] {
			shot++
		}
		sound := shot
		for sound < len(kinds) && kinds[sound] == isyntax.Empty {
			sound++
		}
		end := sound
		for k := sound; k < len(kinds) && kinds[k] == syntax.Character; {
			k++
			for k < len(kinds) && inSpeech(kinds[k]) {
				k++
			}
			end = k
			for k < len(kinds) && kinds[k] == isyntax.Empty {
				k++
			}
		}
		if end == sound || slices.Contains(rtl[sound:end], true) {
			i = shot
			continue
		}
		for j := i; j < end; j++ {
			placed[j] = true
			switch {
			case j < shot:
				formats[j].Side = wrap.SideShot
			case j < sound:
				formats[j].Join = wrap.JoinAfter // (blank: no row)
			default:
				formats[j].Side = wrap.SideSound
			}
		}
		i = end
	}
}

// withoutIndents takes the layout spaces off the lines of elements the
// editor lays out itself (Accolade put them in the text before).
func withoutIndents(text string, starts []string) string {
	lines := strings.Split(text, "\n")
	for i, k := range syntax.ClassifyIn(lines, starts, dialectForStarts(starts)) {
		// (a speech's line of two spaces is its blank line: kept)
		if _, ok := elementRules[k]; ok && strings.TrimSpace(lines[i]) != "" {
			lines[i] = strings.TrimLeft(lines[i], " \t")
		}
	}
	return strings.Join(lines, "\n")
}

// editorStyles are the styles a format gives the editor's elements as it
// prints them: the centred lines' (a TV series' act titles, bold and
// underlined). The others keep the editor's own look, which says what
// each element is (a radio play's underlined action would hide that).
func editorStyles(set rules.Set) func(isyntax.Kind) fyne.TextStyle {
	if set == nil {
		return nil
	}
	style := strings.ToUpper(set.Get("center").Style)
	ts := fyne.TextStyle{Bold: strings.Contains(style, "B"), Italic: strings.Contains(style, "I"), Underline: strings.Contains(style, "U")}
	return func(k isyntax.Kind) fyne.TextStyle {
		if k == syntax.Centered {
			return ts
		}
		return fyne.TextStyle{}
	}
}
