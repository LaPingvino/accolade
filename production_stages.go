// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/LaPingvino/lexington/production"

	"github.com/LaPingvino/lexington/textfrag"

	"github.com/LaPingvino/lexington/lex"
	lexreport "github.com/LaPingvino/lexington/report"
)

// The Production pane's Break down and Schedule stages as rows, for
// either front end (docs/TUI.md): what each row says, its category's ink,
// where it goes and the action of its own (Not Cast Here, Rename…, Tag
// Here). The window's pane draws them as its rows and buttons
// (production_breakdown.go, production_schedule.go); the terminal lists
// them (tui_stages.go).

// stageRowKind is what a row of a stage is.
type stageRowKind int

const (
	stageCaption stageRowKind = iota // a heading over rows
	stageItem                        // a row that goes somewhere
	stageNote                        // a word on what is (not) there
)

// stageOwn is a row's action of its own.
type stageOwn int

const (
	ownNone    stageOwn = iota
	ownNotCast          // a name introduced: not this scene's cast
	ownCount            // one left out: counted as its cast again
	ownRename           // an element's short name
	ownTagHere          // an element tagged elsewhere: tagged here too
	ownLost             // a lost tag: taken away (asked)
)

// stageRow is a row of a stage.
type stageRow struct {
	kind stageRowKind
	text string
	cat  string // the category its ink is ("" none)
	ink  string // or a revision's colour (the schedule's flags)
	// where it goes: a line, else the script's runes [start, end), else
	// the stripboard's day and strip (day -2: none)
	line, start, end int
	day, scene       int
	own              stageOwn
	ownLabel         string
	ownTip           string
	// what the action takes: a name and scene (cast), an element's id,
	// words [wi, wj) and a category (Tag Here), a lost tag
	name     string
	elem     string
	wi, wj   int
	category string
	lost     production.Tag
}

// goRow is a row that goes to line.
func goRow(text, cat string, line int) stageRow {
	return stageRow{kind: stageItem, text: text, cat: cat, line: line, day: -2, scene: -1}
}

// rangeRow is a row that selects runes [start, end) of the script.
func rangeRow(text, cat string, start, end int) stageRow {
	return stageRow{kind: stageItem, text: text, cat: cat, line: -1, start: start, end: end, day: -2, scene: -1}
}

// breakdownCountLine is the stage's count: how much is broken down, the
// lost tags.
func breakdownCountLine(f *production.Breakdown, bt *production.Text, ps []production.Placed) string {
	prog := f.Progress(bt)
	lost := 0
	for _, x := range ps {
		if x.Lost {
			lost++
		}
	}
	var parts []string
	switch {
	case prog.Total == 0:
		parts = append(parts, T("No scenes to break down yet"))
	case prog.Done == prog.Total:
		parts = append(parts, T("100% broken down"), TN(prog.Total, "%d scene", "%d scenes"))
	default:
		parts = append(parts, T("%d%% broken down", prog.Percent()), T("%s to go", TN(prog.Total-prog.Done, "%d scene", "%d scenes")))
	}
	if lost > 0 {
		parts = append(parts, TN(lost, "%d lost tag", "%d lost tags"))
	}
	return strings.Join(parts, " · ")
}

// breakdownStageRows are the Break down stage's rows for scene sc: the
// scene, its cast and location, its elements by category, the
// suggestions, the lost tags (rs: its report, nil while measuring;
// numbers: the cast's numbers).
func breakdownStageRows(f *production.Breakdown, bt *production.Text, ps []production.Placed, sc int, rs *lexreport.Scene, numbers map[string]int) []stageRow {
	if sc < 0 {
		return []stageRow{{kind: stageNote, text: T("No scenes yet: a breakdown lists each scene's cast and elements.")}}
	}
	s := bt.Scenes[sc]
	title := T("Scene %s", s.Label)
	if f.IsDone(s) {
		title += T(" · done")
	}
	out := []stageRow{{kind: stageCaption, text: title}}
	head := s.Heading
	if rs != nil {
		head += " · " + rs.Eighths.String()
		if rs.Eighths.Pages() == 0 {
			head += " page"
		} else {
			head += " pages"
		}
	} else {
		head += T(" · measuring…")
	}
	out = append(out, goRow(head, "", s.Line))
	if s.Omitted {
		return append(out, stageRow{kind: stageNote, text: T("OMITTED: nothing to break down.")})
	}
	if rs != nil && rs.Location != "" {
		where := rs.Location
		if more := strings.Join(slices.DeleteFunc([]string{rs.Place, rs.Time}, func(x string) bool { return x == "" }), ", "); more != "" {
			where += " (" + more + ")"
		}
		out = append(out, goRow(T("Location: %s", where), "Location", s.Line))
	}

	// the cast: who speaks (the cues), then who is tagged
	var castRows []stageRow
	seen := map[string]bool{}
	if rs != nil {
		for _, name := range rs.Characters {
			seen[name] = true
			label := T("%s (speaks)", name)
			if n := numbers[name]; n > 0 {
				label = strconv.Itoa(n) + " " + label
			}
			castRows = append(castRows, goRow(label, lex.CastCategory, s.Line))
		}
	}
	// who is introduced in capitals in the action (breakdown_cast.go)
	in, counts := f.IntroducedIn(bt, sc)
	for k, x := range in {
		if seen[x.Name] {
			continue
		}
		seen[x.Name] = true
		r := rangeRow(T("%s (introduced)", x.Name), lex.CastCategory, x.Start, x.End)
		r.own, r.ownLabel, r.ownTip, r.name, r.scene = ownNotCast, T("Not Cast Here"), T("Not this scene's cast: %s", x.Name), x.Name, sc
		if !counts[k] {
			r.text, r.own, r.ownLabel, r.ownTip = T("%s (introduced, not counted)", x.Name), ownCount, T("Count as Cast"), T("Count %s as this scene's cast", x.Name)
		} else if n := numbers[x.Name]; n > 0 {
			r.text = strconv.Itoa(n) + " " + r.text
		}
		castRows = append(castRows, r)
	}
	groups := map[string][]stageRow{}
	var order []string
	tagged := map[string]bool{} // the elements tagged in the scene
	for k := range ps {
		x := ps[k]
		if x.Lost || x.Scene != sc {
			continue
		}
		tagged[x.Element.ID] = true
		c, _ := f.CategoryOf(x.Element.Category)
		if c.Name == lex.CastCategory {
			name := production.CastName(x.Element.Shown())
			if seen[name] {
				continue
			}
			seen[name] = true
			label := name
			if n := numbers[name]; n > 0 {
				label = strconv.Itoa(n) + " " + name
			}
			castRows = append(castRows, rangeRow(label, lex.CastCategory, x.Start, x.End))
			continue
		}
		if _, ok := groups[c.Name]; !ok {
			order = append(order, c.Name)
		}
		r := rangeRow(x.Element.Shown(), c.Name, x.Start, x.End)
		r.own, r.ownLabel, r.ownTip, r.elem = ownRename, T("Rename…"), T("Rename “%s”", x.Element.Shown()), x.Element.ID
		groups[c.Name] = append(groups[c.Name], r)
	}
	out = append(out, stageRow{kind: stageCaption, text: T("Cast Members")})
	if len(castRows) == 0 {
		out = append(out, stageRow{kind: stageNote, text: T("Nobody speaks or is introduced in capitals here: tag a silent cast member with Tag Selection…, Cast Members.")})
	}
	out = append(out, castRows...)
	if len(in) > 0 {
		out = append(out, stageRow{kind: stageNote, text: T("Introduced: named in capitals in the action, a character the script knows. Not Cast Here leaves one out of this scene's cast.")})
	}
	rank := map[string]int{}
	for i, c := range f.AllCategories() {
		rank[c.Name] = i
	}
	slices.SortStableFunc(order, func(a, b string) int { return rank[a] - rank[b] })
	for _, name := range order {
		out = append(out, stageRow{kind: stageCaption, text: name})
		out = append(out, groups[name]...)
	}
	if len(order) == 0 {
		out = append(out, stageRow{kind: stageNote, text: T("No elements tagged here yet: select words (a prop, a vehicle, wardrobe) and Tag Selection….")})
	}

	// suggestions: elements tagged elsewhere whose words this scene has
	var sugg []stageRow
	lo, hi := bt.SceneWords(sc)
	for _, e := range f.Elements {
		if tagged[e.ID] {
			continue
		}
		c, _ := f.CategoryOf(e.Category)
		if c.Name == lex.CastCategory {
			continue
		}
		want := textfrag.Words(e.Name)
		for i := lo; len(want) > 0 && i+len(want) <= hi; i++ {
			if bt.WordsAt(i, want) {
				r := stageRow{kind: stageItem, text: T("Tag “%s” here (%s)", e.Shown(), c.Name), cat: c.Name, line: -1, day: -2, scene: -1,
					own: ownTagHere, wi: i, wj: i + len(want), category: e.Category}
				sugg = append(sugg, r)
				break
			}
		}
	}
	if len(sugg) > 0 {
		out = append(out, stageRow{kind: stageCaption, text: T("Tagged in other scenes, found here")})
		out = append(out, sugg...)
	}

	// lost tags, anywhere
	var lost []stageRow
	for _, x := range ps {
		if !x.Lost {
			continue
		}
		where := x.Tag.Scene
		if where == "" {
			where = strings.ToUpper(x.Tag.Heading)
		}
		lost = append(lost, stageRow{kind: stageItem, text: T("Lost: “%s” (%s), scene %s: its words are gone", x.Words, x.Element.Category, where),
			line: -1, day: -2, scene: -1, own: ownLost, lost: x.Tag})
	}
	if len(lost) > 0 {
		out = append(out, stageRow{kind: stageCaption, text: T("Lost tags (a tap removes one)")})
		out = append(out, lost...)
	}
	return out
}

// scheduleStageRows are the Schedule stage's rows: the shoot days, the
// strips changed since they were scheduled (flag tells), the strips
// lost; eighths nil while measuring. flagged is how many are.
func scheduleStageRows(f *production.Schedule, bt *production.Text, pl production.Placement, eighths []lex.Eighths, flag func(sc int) stripFlag) (out []stageRow, flagged int) {
	type flaggedStrip struct {
		sc, day int
		flag    stripFlag
	}
	var flags []flaggedStrip
	for d := range f.Days {
		for _, sc := range pl.ScenesOf(d) {
			if fl := flag(sc); fl.changed {
				flags = append(flags, flaggedStrip{sc, d, fl})
			}
		}
	}
	if len(f.Days) == 0 {
		return []stageRow{{kind: stageNote, text: T("No shoot days yet. Add Day makes one; on the stripboard each scene is a strip in its colour (white INT. DAY, yellow EXT. DAY, blue INT. NIGHT, green EXT. NIGHT), dragged onto a day or moved there with Move to.")}}, len(flags)
	}
	out = append(out, stageRow{kind: stageCaption, text: T("Shoot days")})
	for d, day := range f.Days {
		scenes := pl.ScenesOf(d)
		parts := []string{dayLabel(d, day), TN(len(scenes), "%d scene", "%d scenes")}
		if eighths != nil {
			parts = append(parts, lengthText(production.DayLength(scenes, eighths)))
		} else {
			parts = append(parts, T("measuring…"))
		}
		if day.Notes != "" {
			parts = append(parts, day.Notes)
		}
		out = append(out, stageRow{kind: stageItem, text: strings.Join(parts, " · "), line: -1, day: d, scene: -1})
	}
	if len(flags) > 0 {
		out = append(out, stageRow{kind: stageCaption, text: T("Changed since scheduled")})
		for _, x := range flags {
			label := T("%s (Day %d): %s", sceneName(bt, x.sc), x.day+1, strings.ToLower(x.flag.text()[:1])+x.flag.text()[1:])
			out = append(out, stageRow{kind: stageItem, text: label, ink: x.flag.in, line: -1, day: x.day, scene: x.sc})
		}
	}
	if len(pl.Lost) > 0 {
		out = append(out, stageRow{kind: stageNote, text: T("%s lost: their scenes are gone (the stripboard lists them).", TN(len(pl.Lost), "%d strip", "%d strips"))})
	}
	return out, len(flags)
}

// flagOfIn is scene sc's strip's flag: changed since it was scheduled,
// and in which revision where the schedule's measures are of text.
func flagOfIn(d *docFile, text string, f *production.Schedule, bt *production.Text, p production.Placement, sc int) stripFlag {
	changed, since := f.Changed(bt, p, sc)
	if !changed {
		return stripFlag{}
	}
	var in string
	if d.schedule.rep != nil && sameString(d.schedule.measuredFor, text) {
		in = production.SceneChangedIn(bt, sc, d.schedule.marks, since, d.revisionOrder())
	}
	return stripFlag{true, in}
}

// The rows' actions, in either front end.

// setIntroducedIn counts a name introduced in capitals in scene sc's
// action as its cast, or not (breakdown_cast.go).
func setIntroducedIn(s breakdownFront, name string, sc int, cast bool) {
	f, bt, _ := s.breakdownNowFound()
	if sc < 0 || sc >= len(bt.Scenes) {
		return
	}
	f.SetIntroduced(name, bt.Scenes[sc], cast)
	s.saveBreakdown()
	if cast {
		s.setStatus(T("%s counts as cast in scene %s", name, bt.Scenes[sc].Label))
	} else {
		s.setStatus(T("%s is not cast in scene %s", name, bt.Scenes[sc].Label))
	}
}

// setElementShortIn gives an element its short name ("": the words).
func setElementShortIn(s breakdownFront, id, short string) {
	f, _, _ := s.breakdownNowFound()
	if !f.SetShort(id, short) {
		return
	}
	s.saveBreakdown()
	if e, ok := f.Element(id); ok {
		s.setStatus(T("Renamed to %q", e.Shown()))
	}
}

// removeLostTagIn takes a lost tag away.
func removeLostTagIn(s breakdownFront, t production.Tag) {
	f, _, _ := s.breakdownNowFound()
	for k, x := range f.Tags {
		if x == t {
			f.Tags = slices.Delete(f.Tags, k, k+1)
			break
		}
	}
	f.PruneElements()
	s.saveBreakdown()
}

// tagWordsAsIn tags words [i, j) of the text as found now as category.
func tagWordsAsIn(s breakdownFront, i, j int, category string) {
	_, bt, _ := s.breakdownNowFound()
	if j > len(bt.Words) {
		return
	}
	s.scriptEditor().Select(bt.Words[i].Start, bt.Words[j-1].End)
	tagSelectionIn(s, category, "")
}
