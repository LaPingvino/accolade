// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"strings"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/production"
	"github.com/LaPingvino/lexington/versions"
)

// The breakdown (docs/PRODUCTION.md §13, step 7): words of the script
// tagged as elements of a category (lex.TagCategories, Final Draft's, and
// one's own), each scene marked done when broken down. Its model, its
// file (assets/production/breakdown.json) and how a tag is found again
// by its words are Lexington's (production.Breakdown, production.Text),
// so its command line makes the same reports of a bundle; Accolade
// keeps the file in the script's extras (the bundle's, else the copy
// Accolade keeps for a plain script, else Name.production/ beside it:
// extras.go), reads the text with its own outline and character list
// (readBdText), and draws the tags in the editor (inksOf).
//
// So an edit elsewhere, in any program, does not move a tag, and a tag
// whose words are gone is shown as lost (the Production pane's list),
// never dropped by itself. The cast needs no tags: who speaks in a scene
// is its cast (the reports'), and who is introduced in it in capitals in
// the action (a character the script knows: the Characters pane's), unless
// marked not to be (notIntroduced); a tag in Cast Members adds a silent
// one. Undo does not cover the file: Untag takes a tag away.

const breakdownName = production.BreakdownName

// readBreakdown reads the extras' breakdown (an empty one if none).
func readBreakdown(r versions.Reader) (production.Breakdown, error) {
	data, err := r.ReadExtra(breakdownName)
	if errors.Is(err, fs.ErrNotExist) {
		return production.Breakdown{Version: 1}, nil
	}
	if err != nil {
		return production.Breakdown{Version: 1}, err
	}
	return production.ParseBreakdown(data)
}

// readBdText reads a text's scenes and words for the breakdown and the
// schedule, as Accolade reads them: its outline's headings, its blocks at
// the end, its lock, and the characters the Characters pane knows (who
// speaks, the character list, the learned names: not the learned not
// characters).
func readBdText(text string, starts []string) *production.Text {
	return production.ReadText(text, breakdownScript(text, starts))
}

// breakdownScript is the script a text is read with for the breakdown (readBdText).
func breakdownScript(text string, starts []string) production.Script {
	body := bodyEndByte(text)
	heads := sceneHeads(text[:body], starts)
	fh := make([]fountain.SceneHead, len(heads))
	for i, h := range heads {
		fh[i] = h.lexington()
	}
	return production.Script{
		Lang:    langFor(starts),
		Dialect: wordsDialect(starts),
		Body:    body,
		Heads:   fh,
		Lock:    sceneLockOf(text).lexington(),
		Known:   func() []production.Known { return knownCharacters(text, starts) },
	}
}

// knownCharacters are the characters of the Characters pane's model as
// the breakdown knows them: by their key, their name and their other
// names, as the reports name them.
func knownCharacters(text string, starts []string) []production.Known {
	var out []production.Known
	for _, c := range screenplayChars(text, starts).chars {
		if c.Not {
			continue
		}
		out = append(out, production.Known{As: production.CastName(c.Key),
			Names: append([]string{c.Key, c.Name}, c.Aliases...)})
	}
	return out
}

// mixInk is a category's colour as the editor draws words in it: mixed
// a little towards the text's colour, so that light ones (Camera's
// yellow-green) read on a light page and dark ones on a dark.
func mixInk(c, fg color.Color) color.Color {
	r, g, b, _ := c.RGBA()
	fr, fgc, fb, _ := fg.RGBA()
	mix := func(x, y uint32) uint8 { return uint8(float64(x>>8)*0.7 + float64(y>>8)*0.3) }
	return color.NRGBA{R: mix(r, fr), G: mix(g, fgc), B: mix(b, fb), A: 0xff}
}

// parseHexRGB reads #RRGGBB.
func parseHexRGB(s string) (r, g, b uint8, ok bool) {
	var v uint32
	if _, err := fmt.Sscanf(strings.TrimPrefix(s, "#"), "%06x", &v); err != nil || len(strings.TrimPrefix(s, "#")) != 6 {
		return 0, 0, 0, false
	}
	return uint8(v >> 16), uint8(v >> 8), uint8(v), true
}

// inksOf are the editor's inks of the tags placed: each tag's words, by
// line, in its category's colour.
func inksOf(t *production.Text, f *production.Breakdown, ps []production.Placed, ink func(lex.TagCategory) color.Color) map[int][]editor.Ink {
	out := map[int][]editor.Ink{}
	for _, p := range ps {
		if p.Lost {
			continue
		}
		c, _ := f.CategoryOf(p.Element.Category)
		col := ink(c)
		for off := p.Start; off < p.End; {
			line, colStart := t.LineCol(off)
			lineEnd := len(t.Runes)
			if line+1 < len(t.LineStart) {
				lineEnd = t.LineStart[line+1] - 1
			}
			end := min(p.End, lineEnd)
			out[line] = append(out[line], editor.Ink{Start: colStart, End: colStart + end - off, Color: col})
			off = end + 1
		}
	}
	return out
}
