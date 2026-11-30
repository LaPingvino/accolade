// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"
	"unicode"

	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
	lexreport "github.com/LaPingvino/lexington/report"
)

// The cast a scene is introduced to: by the screenplay's convention a
// character's name stands in capitals in the action where they come in
// ("The police superintendent OTCHUMYELOV crosses the square"), so a
// scene's cast is who speaks in it, who is introduced in it so, and who
// is tagged as a cast member. Introduced is a character the script knows
// already (the Characters pane's model: who speaks somewhere, who is in
// the character list, their other names, the learned not characters
// aside), named in capitals in the action: not any word in capitals, so
// sounds (BANG), props, CUT TO and the language's own words stay out, and
// a script whose letters have no capitals introduces nobody so. A name
// can be marked as not the scene's cast (notIntroduced in breakdown.json:
// the Production pane's Break down stage).

// introduced is a character introduced in a scene.
type introduced struct {
	name       string // as the reports have it: a cue's, in capitals
	scene      int    // the text's scene
	start, end int    // the runes of its first place in the scene
}

// introducedCast are the characters introduced in capitals in the
// action, once per scene, in the order they are: read once per text.
func (t *bdText) introducedCast() []introduced {
	t.introOnce.Do(func() { t.intro = findIntroduced(t) })
	return t.intro
}

// capsWord tells whether a word is written in capitals: a letter in
// capitals and none in small letters.
func capsWord(rs []rune) bool {
	upper := false
	for _, r := range rs {
		if unicode.IsLower(r) {
			return false
		}
		upper = upper || unicode.IsUpper(r)
	}
	return upper
}

func findIntroduced(t *bdText) []introduced {
	if len(t.scenes) == 0 {
		return nil
	}
	// the characters the script knows, by their names' words
	known := map[string]string{}
	most := 0
	know := func(name, as string) {
		ws := normWords(name)
		if len(ws) == 0 || as == "" {
			return
		}
		known[strings.Join(ws, " ")] = as
		most = max(most, len(ws))
	}
	m := screenplayChars(t.text, t.starts)
	for _, c := range m.chars {
		if c.Not {
			continue
		}
		as := castName(c.Key)
		know(c.Key, as)
		know(c.Name, as)
		for _, a := range c.Aliases {
			know(a, as)
		}
	}
	if len(known) == 0 {
		return nil
	}
	body := t.text[:bodyEndByte(t.text)]
	var out []introduced
	seen := map[[2]any]bool{}
	inTitle := false
	for _, row := range fountain.ParseLinesIn(langFor(t.starts), strings.NewReader(body)) {
		switch row.Type {
		case lex.TypeTitlePage:
			inTitle = true
		case lex.TypeNewPage:
			inTitle = false
		}
		if inTitle || row.Type != lex.TypeAction || row.Source <= 0 || row.Source > len(t.lineStart) {
			continue
		}
		from := t.lineStart[row.Source-1]
		to := len(t.runes)
		if row.Source < len(t.lineStart) {
			to = t.lineStart[row.Source] - 1
		}
		sc := t.sceneAt(from)
		if sc < 0 || t.scenes[sc].omitted {
			continue
		}
		words := wordsIn(t.printed, from, to) // notes blanked
		// runs of words in capitals, only spaces between them
		for i := 0; i < len(words); {
			if !capsWord(t.printed[words[i].start:words[i].end]) {
				i++
				continue
			}
			j := i + 1
			for j < len(words) && capsWord(t.printed[words[j].start:words[j].end]) &&
				strings.TrimSpace(string(t.printed[words[j-1].end:words[j].start])) == "" {
				j++
			}
			// the longest names the run has, from its start on
			for k := i; k < j; {
				n := min(most, j-k)
				for ; n > 0; n-- {
					if name, ok := knownAt(known, t, words[k:k+n]); ok {
						if key := [2]any{sc, name}; !seen[key] {
							seen[key] = true
							out = append(out, introduced{name: name, scene: sc, start: words[k].start, end: words[k+n-1].end})
						}
						break
					}
				}
				k += max(n, 1)
			}
			i = j
		}
	}
	return out
}

// knownAt is the character words name, if one: as written, or with a
// possessive's 's off the last (OTCHUMYELOV'S).
func knownAt(known map[string]string, t *bdText, ws []bdWord) (string, bool) {
	norms := make([]string, len(ws))
	for i, w := range ws {
		norms[i] = w.norm
	}
	if name, ok := known[strings.Join(norms, " ")]; ok {
		return name, true
	}
	last := ws[len(ws)-1]
	raw := string(t.printed[last.start:last.end])
	for _, s := range []string{"'S", "’S"} {
		if strings.HasSuffix(raw, s) {
			norms[len(norms)-1] = strings.TrimSuffix(last.norm, "s")
			name, ok := known[strings.Join(norms, " ")]
			return name, ok
		}
	}
	return "", false
}

// castName is a name as the reports name the cast: a cue's, in capitals.
func castName(s string) string {
	return strings.ToUpper(lexreport.CueName(strings.TrimSpace(s)))
}

// notIntroduced tells whether a name is marked as not a scene's cast.
func (f *breakdownFile) notIntroduced(name string, s bdScene) bool {
	return slices.ContainsFunc(f.NotIntroduced, func(n bdNamed) bool { return n.Name == name && n.is(s) })
}

// setIntroduced counts a name introduced in a scene as its cast, or not.
func (f *breakdownFile) setIntroduced(name string, s bdScene, cast bool) {
	f.NotIntroduced = slices.DeleteFunc(f.NotIntroduced, func(n bdNamed) bool { return n.Name == name && n.is(s) })
	if !cast {
		f.NotIntroduced = append(f.NotIntroduced, bdNamed{Name: name, bdSceneKey: s.key})
	}
}

// introducedIn are the characters introduced in a scene, and whether
// each counts (not marked otherwise).
func (f *breakdownFile) introducedIn(t *bdText, sc int) (out []introduced, counts []bool) {
	for _, in := range t.introducedCast() {
		if in.scene == sc {
			out = append(out, in)
			counts = append(counts, !f.notIntroduced(in.name, t.scenes[sc]))
		}
	}
	return out, counts
}

// productionReport is the reports and the breakdown as the production's
// reports take them (the breakdown sheets, the stripboard, the Day Out of
// Days, the one-liner, the panes' cast numbers): each scene's elements
// by the report's Order (the text's scenes mapped to the report's by
// reportScenes), the characters introduced in it first as its cast
// members, and the report's characters in the scenes they are introduced
// in as well as those they speak in.
func productionReport(f *breakdownFile, ps []placed, t *bdText, rep lexreport.Report) (lexreport.Report, lexreport.Breakdown) {
	m := reportScenes(t, &rep)
	moved := make([]placed, 0, len(ps))
	for _, p := range ps {
		if p.scene >= 0 && p.scene < len(m) {
			p.scene = m[p.scene]
		}
		if p.scene >= 0 {
			moved = append(moved, p)
		}
	}
	b := reportBreakdown(f, moved)
	in := map[string][]int{} // the report's scenes each is introduced in
	byScene := map[int][]lexreport.Element{}
	for _, x := range t.introducedCast() {
		if x.scene >= len(m) || m[x.scene] < 0 || f.notIntroduced(x.name, t.scenes[x.scene]) {
			continue
		}
		k := m[x.scene]
		byScene[k+1] = append(byScene[k+1], lexreport.Element{Category: lex.CastCategory, Name: x.name})
		in[x.name] = append(in[x.name], k)
	}
	for order, es := range byScene {
		b.Elements[order] = append(es, b.Elements[order]...)
	}
	return withIntroduced(rep, in), b
}

// withIntroduced is the report with its characters in the scenes they
// are introduced in (by index) too: their scenes, first and last, length.
func withIntroduced(rep lexreport.Report, in map[string][]int) lexreport.Report {
	if len(in) == 0 {
		return rep
	}
	order := map[string]int{}
	for i, sc := range rep.Scenes {
		order[sc.ID()] = i
	}
	rep.Characters = slices.Clone(rep.Characters)
	for i, c := range rep.Characters {
		ks := in[c.Name]
		if len(ks) == 0 {
			continue
		}
		c.Scenes = slices.Clone(c.Scenes)
		for _, k := range ks {
			sc := rep.Scenes[k]
			if !slices.Contains(c.Scenes, sc.ID()) {
				c.Scenes = append(c.Scenes, sc.ID())
				c.Eighths += sc.Eighths
			}
		}
		slices.SortStableFunc(c.Scenes, func(a, b string) int { return order[a] - order[b] })
		first, last := rep.Scenes[order[c.Scenes[0]]], rep.Scenes[order[c.Scenes[len(c.Scenes)-1]]]
		c.First, c.FirstPage, c.Last, c.LastPage = first.ID(), first.Page, last.ID(), last.Page
		rep.Characters[i] = c
	}
	return rep
}
