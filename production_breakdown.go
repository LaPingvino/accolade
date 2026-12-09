// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/LaPingvino/lexington/production"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	lexreport "github.com/LaPingvino/lexington/report"
)

// The Production pane's third stage, Break down (docs/PRODUCTION.md §6 and
// §13): "62% broken down · 33 scenes to go", the scene at the cursor with
// its eighths, its cast (who speaks, from the cues, and who is tagged)
// and its location (from the heading), its elements by category, the
// elements tagged in earlier scenes whose words it has (a tap tags them
// here), and the tags lost anywhere (their words gone: never dropped by
// themselves). Next Scene goes to the first scene not marked done; Mark
// Scene Done marks it. The eighths and cast come from the reports, made
// in the background once per text while the stage is shown.

// breakdownStage is the stage's buttons and what it last showed.
type breakdownStage struct {
	next, done, tag, sheets *widget.Button
	grid                    *fyne.Container // the buttons in two columns, beside the script

	scene      int // the scene shown (-1: none)
	report     *lexreport.Report
	reportFor  string // the text the report is of
	pendingFor string // the text a report is being made of
	reportRun  int
}

func (b *breakdownStage) make(p *productionPane) {
	w := p.w
	b.next = paneButton(w, "production.nextScene")
	b.next.Importance = widget.HighImportance
	b.done = paneButton(w, "production.sceneDone")
	b.tag = paneButton(w, "production.tag")
	b.sheets = paneButton(w, "production.sheets")
	b.grid = gridCols(2, b.next, b.done, b.tag, b.sheets)
	b.scene = -1
}

// productionShowsBreakdown tells whether the pane shows Break down.
func (w *MainWindow) productionShowsBreakdown() bool {
	return w.production != nil && w.production.shown() && w.production.view() == stageBreakdown
}

// showBreakdownStage is Production > Break Down…: the pane at its third
// stage.
func (w *MainWindow) showBreakdownStage() {
	if w.markdown {
		return
	}
	if w.production == nil || !w.production.shown() {
		w.showPane("production", true)
	}
	w.productionPane().pick(stageBreakdown)
}

// breakdownFollowCursor shows the scene the cursor went to, when the
// stage is shown and the tags are found for the text as it is (typing:
// the pause's refresh brings it).
func (w *MainWindow) breakdownFollowCursor() {
	if !w.productionShowsBreakdown() || w.breakdown.bt == nil || !sameString(w.breakdown.text, w.textEditor.Text()) {
		return
	}
	if w.breakdown.bt.SceneAt(w.textEditor.CursorOffset()) != w.production.bd.scene {
		w.production.refresh()
	}
}

// showBreakdown is the stage.
func (p *productionPane) showBreakdown(text string) {
	w, b := p.w, &p.bd
	f, bt, ps := w.breakdownNowFound()
	prog := f.Progress(bt)
	p.count.SetText(breakdownCountLine(f, bt, ps))

	if (b.report == nil || !sameString(b.reportFor, text)) && !sameString(b.pendingFor, text) {
		p.makeReport(text) // once a text
	}
	sc := bt.SceneAt(w.textEditor.CursorOffset())
	if sc < 0 && len(bt.Scenes) > 0 {
		sc = 0
	}
	b.scene = sc

	var rs *lexreport.Scene
	numbers := map[string]int{}
	if b.report != nil && sameString(b.reportFor, text) && sc >= 0 {
		if k := production.ReportScenes(bt, b.report)[sc]; k >= 0 {
			rs = &b.report.Scenes[k]
		}
		r, bd := production.ReportWith(f, ps, bt, *b.report)
		numbers = r.CastNumbers(bd)
	}
	var key strings.Builder
	fmt.Fprintf(&key, "breakdown\x00%d\x00%v\x00%d\x00", sc, rs != nil, len(numbers))
	if sc >= 0 {
		s := bt.Scenes[sc]
		fmt.Fprintf(&key, "%s\x00%s\x00%v\x00", s.Label, s.Heading, f.IsDone(s))
	}
	if rs != nil {
		fmt.Fprintf(&key, "%s\x00%s\x00", rs.Eighths, strings.Join(rs.Characters, ","))
	}
	for _, x := range ps {
		fmt.Fprintf(&key, "%s\x00%s\x00%d\x00%d\x00%v\x00", x.Tag.Element, x.Element.Shown(), x.Start, x.Scene, x.Lost)
	}
	if sc >= 0 {
		in, counts := f.IntroducedIn(bt, sc)
		for k, x := range in {
			fmt.Fprintf(&key, "in\x00%s\x00%d\x00%v\x00", x.Name, x.Start, counts[k])
		}
	}
	p.setRows(key.String(), func() []fyne.CanvasObject { return p.breakdownRows(f, bt, ps, sc, rs, numbers) })

	if sc >= 0 && f.IsDone(bt.Scenes[sc]) {
		b.done.SetText(T("Mark Scene Not Done"))
		b.done.SetIcon(theme.CancelIcon())
	} else {
		b.done.SetText(T("Mark Scene Done"))
		b.done.SetIcon(theme.ConfirmIcon())
	}
	if sc < 0 || bt.Scenes[sc].Omitted {
		b.done.Disable()
	} else {
		b.done.Enable()
	}
	if prog.Next < 0 {
		b.next.Disable()
	} else {
		b.next.Enable()
	}
	if p.narrow { // a phone: one under the other, at the list's end
		p.setButtons(b.next, b.done, b.tag, b.sheets)
	} else {
		p.setButtons(b.grid)
	}
}

// breakdownRows are the stage's list: the scene, its cast and location,
// its elements by category, the suggestions, the lost tags
// (production_stages.go's rows, drawn).
func (p *productionPane) breakdownRows(f *production.Breakdown, bt *production.Text, ps []production.Placed, sc int, rs *lexreport.Scene, numbers map[string]int) []fyne.CanvasObject {
	return p.stageObjects(breakdownStageRows(f, bt, ps, sc, rs, numbers), f)
}

// stageObjects draws a stage's rows: captions, notes, and rows in their
// category's ink that go where they say, a button for an action of
// their own.
func (p *productionPane) stageObjects(rows []stageRow, f *production.Breakdown) []fyne.CanvasObject {
	w := p.w
	inkOf := func(r stageRow) color.Color {
		if r.ink != "" {
			return revisionInk(r.ink)
		}
		if r.cat == "" || f == nil {
			return nil
		}
		c, _ := f.CategoryOf(r.cat)
		if red, g, bl, ok := parseHexRGB(c.Color); ok {
			return color.NRGBA{R: red, G: g, B: bl, A: 0xff}
		}
		return nil
	}
	var out []fyne.CanvasObject
	for _, r := range rows {
		switch r.kind {
		case stageCaption:
			out = append(out, caption(r.text))
			continue
		case stageNote:
			out = append(out, note(r.text))
			continue
		}
		var tap func()
		switch {
		case r.own == ownTagHere:
			tap = func() { w.tagWordsAs(r.wi, r.wj, r.category) }
		case r.own == ownLost:
			tap = func() { w.removeLostTag(r.lost) }
		case r.day >= -1:
			tap = func() { w.showStripboard(r.day, r.scene) }
		case r.line >= 0:
			tap = func() { w.goToLine(r.line) }
		default:
			tap = func() { w.selectRange(r.start, r.end) }
		}
		var own *widget.Button
		switch r.own {
		case ownNotCast, ownCount:
			own = widget.NewButton(r.ownLabel, func() { w.setIntroduced(r.name, r.scene, r.own == ownCount) })
		case ownRename:
			own = widget.NewButton(r.ownLabel, func() { w.renameElement(r.elem) })
		}
		if own != nil {
			fyne.SetAccessibleLabel(own, r.ownTip)
		}
		out = append(out, p.newRowWith(r.text, inkOf(r), tap, own))
	}
	return out
}

// makeReport makes the reports of text in the background (the scenes'
// eighths and cast), then shows the stage again.
func (p *productionPane) makeReport(text string) {
	b := &p.bd
	b.reportRun++
	run := b.reportRun
	b.pendingFor = text
	job := p.w.layoutJob()
	type made struct {
		r   lexreport.Report
		err error
	}
	inBackground(func() made {
		r, err := scriptReport(text, job)
		return made{r, err}
	}, func(m made) {
		if run != b.reportRun {
			return
		}
		b.report, b.reportFor, b.pendingFor = &m.r, text, ""
		if m.err != nil {
			b.report = &lexreport.Report{}
		}
		p.refresh()
	})
}

// selectRange selects runes [start, end) of the script and puts the focus
// there.
func (w *MainWindow) selectRange(start, end int) {
	w.textEditor.Select(start, end)
	w.fyneWindow.Canvas().Focus(w.textEditor)
}

// tagWordsAs tags words [i, j) of the text as found now as category.
func (w *MainWindow) tagWordsAs(i, j int, category string) { tagWordsAsIn(w, i, j, category) }

// nextBreakdownScene is Next Scene: the cursor to the first scene not
// marked done, its cast and location shown.
func (w *MainWindow) nextBreakdownScene() {
	nextBreakdownSceneIn(w)
	w.productionFollow()
}

// markSceneDone marks a scene done (or, if it is, not done).
func (w *MainWindow) markSceneDone(sc int) { markSceneDoneIn(w, sc) }

// markSceneDoneHere is Mark Scene Done: the scene the Break down stage
// shows, else the cursor's.
func (w *MainWindow) markSceneDoneHere() {
	if w.scriptAway(T("Mark Scene Done")) { // another middle tab in front (middle.go)
		return
	}
	if w.markdown || w.textEditor == nil {
		return
	}
	if w.productionShowsBreakdown() {
		w.markSceneDone(w.production.bd.scene)
		return
	}
	_, bt, _ := w.breakdownNowFound()
	if bt == nil {
		return
	}
	w.markSceneDone(bt.SceneAt(w.textEditor.CursorOffset()))
}

// removeLostTag asks, then takes a lost tag away.
func (w *MainWindow) removeLostTag(t production.Tag) {
	showConfirmDialog(T("Remove the Lost Tag?"), T("Its words are no longer in the script. Remove the tag? (Undo does not bring it back.)"),
		func(ok bool) {
			if !ok {
				return
			}
			removeLostTagIn(w, t)
		}, w.fyneWindow)
}
