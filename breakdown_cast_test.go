// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/production"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	lexreport "github.com/LaPingvino/lexington/report"
)

// castScript introduces ANNA, BOB (by his possessive) and the waiter
// (listed, never speaking) in capitals in scene 1's action; ANNA and BOB
// speak later. BANG, CUT TO and the heading's capitals are no one; a
// note's, the boneyard's and an OMITTED scene's names are not the
// script's action.
const castScript = `Title: The Cafe

INT. CAFE - DAY #1#

ANNA (30s) sits down. A loud BANG outside. THE WAITER pours, then CUT TO BOB'S hat on the rack. [[ANNA again?]]

.OMITTED #2#

/* Omitted 2
INT. KITCHEN - DAY #2#

ANNA cooks.
*/

EXT. ANNA'S HOUSE - NIGHT #3#

ANNA
Home at last.

INT. CAFE - NIGHT #4#

BOB
Closed.

/* Characters
ANNA: The regular.
The Waiter: Never speaks.
*/

/* Production
scene numbers: locked, 10A
*/
`

// introducedNames are the names introduced, "scene:NAME", in order.
func introducedNames(bt *production.Text) []string {
	var out []string
	for _, in := range bt.IntroducedCast() {
		out = append(out, bt.Scenes[in.Scene].Label+":"+in.Name)
	}
	return out
}

// Characters named in capitals in the action are introduced: the known
// ones only, in the action only.
func TestIntroducedCast(t *testing.T) {
	bt := readBdText(castScript, nil)
	got := introducedNames(bt)
	if want := []string{"1:ANNA", "1:THE WAITER", "1:BOB"}; !slices.Equal(got, want) {
		t.Errorf("introduced %v, want %v", got, want)
	}
	if in := bt.IntroducedCast(); len(in) > 0 && string(bt.Runes[in[0].Start:in[0].End]) != "ANNA" {
		t.Errorf("ANNA's place: %q", string(bt.Runes[in[0].Start:in[0].End]))
	}
	// on the second line of an action paragraph
	two := "INT. CAFE - DAY\n\nThe door opens\nand in comes TOM, wet.\n\nINT. HALL - DAY\n\nTOM\nHi.\n"
	if got := introducedNames(readBdText(two, nil)); !slices.Equal(got, []string{"1:TOM"}) {
		t.Errorf("second line: %v", got)
	}
	// a script whose letters have no capitals, and one in small letters
	for _, s := range []string{
		"नदी किनारे - दिन\n\nराम आता है।\n\nराम\nनमस्ते।\n",
		"INT. CAFE - DAY\n\nAnna sits down.\n\nANNA\nHello.\n",
	} {
		if got := introducedNames(readBdText(s, nil)); len(got) != 0 {
			t.Errorf("introduced %v in %q", got, s)
		}
	}
	// the learned not characters are no one
	not := strings.Replace(castScript, "/* Characters", "/* Adaptation\nnot characters: Bob\n*/\n\n/* Characters", 1)
	not = strings.Replace(not, "BOB\nClosed.", "ANNA\nClosed.", 1)
	if got := introducedNames(readBdText(not, nil)); slices.Contains(got, "1:BOB") {
		t.Errorf("a learned not-character introduced: %v", got)
	}
}

// The introduced are each report's cast: the sheets, the cast's scenes,
// the Day Out of Days; Not Cast Here takes one out, Count as Cast back.
func TestIntroducedCastInReports(t *testing.T) {
	w, _ := scriptWindow(t, castScript)
	rep, err := scriptReport(w.textEditor.Text(), w.layoutJob())
	if err != nil {
		t.Fatal(err)
	}
	f, bt, ps := w.breakdownNowFound()
	sheet := func(f *production.Breakdown) []string {
		r, bd := production.ReportWith(f, ps, bt, rep)
		for _, sh := range r.Sheets(bd) {
			if sh.ID() == "1" {
				return sh.Cast
			}
		}
		return nil
	}
	if got := sheet(f); !slices.Equal(got, []string{"1 ANNA", "2 BOB", "3 THE WAITER"}) {
		t.Errorf("scene 1's cast %v", got)
	}
	r, bd := production.ReportWith(f, ps, bt, rep)
	for _, c := range r.Characters {
		if c.Name == "ANNA" && (!slices.Equal(c.Scenes, []string{"1", "3"}) || c.First != "1") {
			t.Errorf("ANNA's scenes %v, first %s", c.Scenes, c.First)
		}
	}
	// the Day Out of Days: ANNA starts on day 1, where she is introduced
	s := lexreport.Schedule{Days: []lexreport.Day{{ID: "a", Scenes: []int{1}}, {ID: "b", Scenes: []int{3}}}}
	dood := map[string][]string{}
	for _, row := range r.DOOD(bd, s) {
		dood[row.Name] = row.Codes
	}
	if got := dood["ANNA"]; !slices.Equal(got, []string{"SW", "WF"}) {
		t.Errorf("ANNA's days %v (all %v)", got, dood)
	}
	if got := dood["THE WAITER"]; !slices.Equal(got, []string{"SWF", ""}) {
		t.Errorf("the waiter's days %v", got)
	}
	// without the rule ANNA would start on day 2: the reports say it
	if plain := rep.DOOD(lexreport.Breakdown{}, s); len(plain) == 0 || plain[0].Codes[0] != "" {
		t.Errorf("the plain report: %+v", plain)
	}
	// the Reports say the rule, and count only the tags (none here)
	w.lastReports = nil
	w.showReportsOf(lexreport.KindSheets)
	waitFor(t, "the reports", func() bool { return w.lastReports != nil })
	if s := w.lastReports.summary.Text; !strings.Contains(s, "Breakdown: 0 tags in 0 scenes") || !strings.Contains(s, "introduced in capitals") {
		t.Errorf("summary %q", s)
	}
	w.lastReports.dialog.Hide()

	// Not Cast Here, in the pane
	p := prodPane(t, w)
	p.pick(stageBreakdown)
	w.goToLine(4)
	w.updateBreakdown()
	p.refresh()
	b := rowButton(p, "ANNA (introduced)")
	if b == nil || b.Text != "Not Cast Here" {
		t.Fatalf("no Not Cast Here for ANNA: %v", labelTexts(p))
	}
	test.Tap(b)
	f, bt, ps = w.breakdownNowFound()
	if got := sheet(f); len(got) != 2 || !strings.HasSuffix(got[0], " BOB") || !strings.HasSuffix(got[1], " THE WAITER") {
		t.Errorf("ANNA left out: scene 1's cast %v", got)
	}
	if len(f.NotIntroduced) != 1 || f.NotIntroduced[0].Name != "ANNA" || f.NotIntroduced[0].Scene != "1" {
		t.Errorf("kept %+v", f.NotIntroduced)
	}
	if m := bdFromEntries(bdEntries(f)); !slices.Equal(m.NotIntroduced, f.NotIntroduced) { // shared
		t.Errorf("shared %+v", m.NotIntroduced)
	}
	p.refresh()
	b = rowButton(p, "ANNA (introduced, not counted)")
	if b == nil || b.Text != "Count as Cast" {
		t.Fatalf("no Count as Cast for ANNA: %v", labelTexts(p))
	}
	test.Tap(b)
	f, bt, ps = w.breakdownNowFound()
	if got := sheet(f); !slices.Contains(got, "1 ANNA") || len(f.NotIntroduced) != 0 {
		t.Errorf("counted again: %v, %+v", got, f.NotIntroduced)
	}
}

// labelTexts are the pane's rows' texts.
func labelTexts(p *productionPane) []string {
	var out []string
	for _, l := range rowLabels(p) {
		out = append(out, l.Text)
	}
	return out
}

// rowButton is the own button (newRowWith's) of the row whose text ends
// with suffix.
func rowButton(p *productionPane, suffix string) *widget.Button {
	for _, o := range p.rows.Objects {
		c, ok := o.(*fyne.Container)
		if !ok {
			continue
		}
		var label *tapLabel
		var own *widget.Button
		for _, x := range c.Objects {
			switch x := x.(type) {
			case *tapLabel:
				label = x
			case *fyne.Container:
				for _, y := range x.Objects {
					if b, ok := y.(*widget.Button); ok && own == nil {
						own = b
					}
				}
			}
		}
		if label != nil && strings.HasSuffix(label.Text, suffix) {
			return own
		}
	}
	return nil
}

// An element's short name: in the lists and sheets, the tag on its words;
// tagging the short name's words joins it; the words again clear it.
func TestElementShortName(t *testing.T) {
	script := "INT. YARD - DAY #1#\n\nA crowd has sprung out of the earth around the gate.\n\nEXT. ROAD - DAY #2#\n\nThe crowd follows.\n\n/* Production\nscene numbers: locked, 10A\n*/\n"
	w, _ := scriptWindow(t, script)
	tagNow(t, w, "crowd has sprung out of the earth", 0, "Background Actors")
	f := w.breakdownNow()
	id := f.Elements[0].ID
	w.setElementShort(id, "  Crowd ")
	f = w.breakdownNow()
	if e := f.Elements[0]; e.Short != "Crowd" || e.Name != "crowd has sprung out of the earth" || e.Shown() != "Crowd" {
		t.Fatalf("element %+v", e)
	}
	if got := found(w); len(got) != 1 || !strings.Contains(got[0], "@crowd has sprung out of the earth@") {
		t.Errorf("the tag moved: %v", got)
	}
	rep, _ := scriptReport(w.textEditor.Text(), w.layoutJob())
	f, bt, ps := w.breakdownNowFound()
	if sh := prodSheets(f, ps, bt, rep); len(sh) == 0 || len(sh[0].Groups) != 1 || !slices.Equal(sh[0].Groups[0].Names, []string{"Crowd"}) {
		t.Errorf("sheets %+v", sh)
	}
	// "crowd" in scene 2 is the same element (its short name)
	tagNow(t, w, "crowd", 1, "Background Actors")
	if f := w.breakdownNow(); len(f.Elements) != 1 || len(f.Tags) != 2 {
		t.Errorf("elements %+v, tags %d", f.Elements, len(f.Tags))
	}
	// kept in the file, and shared
	if data, err := w.extrasHome().ReadExtra(breakdownName); err != nil || !strings.Contains(string(data), `"short": "Crowd"`) {
		t.Errorf("file: %s %v", data, err)
	}
	if m := bdFromEntries(bdEntries(w.breakdownNow())); m.Elements[0].Short != "Crowd" {
		t.Errorf("shared %+v", m.Elements)
	}
	// the pane lists it so, with Rename…
	p := prodPane(t, w)
	p.pick(stageBreakdown)
	w.goToLine(2)
	w.updateBreakdown()
	p.refresh()
	if b := rowButton(p, "Crowd"); b == nil || b.Text != "Rename…" {
		t.Errorf("no Rename… on Crowd: %v", labelTexts(p))
	}
	// the words again: no short name
	w.setElementShort(id, "Crowd has sprung out of the earth")
	if e := w.breakdownNow().Elements[0]; e.Short != "Crowd has sprung out of the earth" {
		t.Logf("other case kept: %+v", e)
	}
	w.setElementShort(id, "")
	if e := w.breakdownNow().Elements[0]; e.Short != "" || e.Shown() != e.Name {
		t.Errorf("cleared: %+v", e)
	}
	// Tag Selection… with a name
	selectWords(t, w, "gate", 0)
	w.tagSelectionNamed("Set Dressing", "Gate")
	if e, ok := elementByShown(w.breakdownNow(), "Gate"); !ok || e.Name != "gate" {
		t.Errorf("tagged with a name: %+v", w.breakdownNow().Elements)
	}
}

// elementByShown is the element shown as name.
func elementByShown(f *production.Breakdown, name string) (production.Element, bool) {
	for _, e := range f.Elements {
		if e.Shown() == name {
			return e, true
		}
	}
	return production.Element{}, false
}
