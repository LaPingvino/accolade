// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"github.com/gdamore/tcell/v2"

	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/production"
	lexreport "github.com/LaPingvino/lexington/report"
)

// The Production pane's Break down and Schedule stages in the terminal
// (docs/TUI.md), as lists of the rows the window's pane draws
// (production_stages.go), and Show Tagged Words: the tagged words
// underlined in the script, in their category's colour where the
// terminal has colours.

// tuiStageRuns are the stages' commands in the terminal.
func tuiStageRuns() map[string]func(t *tuiSession, arg string) error {
	return map[string]func(t *tuiSession, arg string) error{
		"production.breakdown": func(t *tuiSession, _ string) error { t.showBreakdownStage(); return nil },
		"production.schedule":  func(t *tuiSession, _ string) error { t.showScheduleStage(); return nil },
		"production.showTags": func(t *tuiSession, _ string) error {
			if t.settings == nil {
				return nil
			}
			hide := !t.settings.GetBoolean(breakdownHiddenPref)
			t.settings.SetBoolean(breakdownHiddenPref, hide)
			_ = t.settings.Save()
			if hide {
				t.setStatus(T("The tagged words are not shown now (the tags are kept)"))
			} else {
				t.setStatus(T("The tagged words are shown, underlined in their category's colour"))
			}
			return nil
		},
	}
}

// stageReport is the reports of the script as it is (its scenes'
// eighths and cast), made once a text.
func (t *tuiSession) stageReport() *lexreport.Report {
	text := t.ed.Text()
	if t.stageRep == nil || !sameString(t.stageRepFor, text) {
		t.tell(T("Measuring the scenes..."))
		r, err := scriptReport(text, t.layoutJob())
		if err != nil {
			r = lexreport.Report{}
		}
		t.stageRep, t.stageRepFor = &r, text
	}
	return t.stageRep
}

// showBreakdownStage is Production > Break Down…: the cursor's scene
// broken down, as the window's stage lists it. Enter goes where a row
// says; x does a row's own (Not Cast Here, Count as Cast, Rename…); n
// goes to the next scene to break down, d marks the scene done, t tags
// the selection.
func (t *tuiSession) showBreakdownStage() {
	if t.markdown {
		t.setStatus(T("The breakdown is a screenplay's"))
		return
	}
	f, bt, ps := t.breakdownNowFound()
	sc := bt.SceneAt(t.ed.CursorOffset())
	if sc < 0 && len(bt.Scenes) > 0 {
		sc = 0
	}
	var rs *lexreport.Scene
	numbers := map[string]int{}
	if rep := t.stageReport(); sc >= 0 {
		if k := production.ReportScenes(bt, rep)[sc]; k >= 0 && k < len(rep.Scenes) {
			rs = &rep.Scenes[k]
		}
		r, bd := production.ReportWith(f, ps, bt, *rep)
		numbers = r.CastNumbers(bd)
	}
	rows := breakdownStageRows(f, bt, ps, sc, rs, numbers)
	l := &tuiList{title: cmd("production.breakdown").labelIn(t.cmdEnv()) + " · " + breakdownCountLine(f, bt, ps)}
	again := func() {
		said := t.status
		t.showBreakdownStage()
		t.setStatus(said)
	}
	t.stageList(l, rows, again)
	keys := map[rune]string{'n': "production.nextScene", 'd': "production.sceneDone", 't': "production.tag"}
	l.hints = append(l.hints, tuiKeyHint{"n", cmd("production.nextScene").ribbonLabelIn(t.cmdEnv())}, tuiKeyHint{"d", cmd("production.sceneDone").ribbonLabelIn(t.cmdEnv())})
	own := l.more
	l.more = func(k tuiKey, row int) bool {
		if !k.ctrl && !k.alt {
			if id, ok := keys[k.r]; ok {
				t.list = nil
				if id == "production.sceneDone" {
					markSceneDoneIn(t, sc)
				} else if err := t.runCommand(cmd(id), ""); err != nil {
					t.setStatus(err.Error())
				}
				if t.list == nil && t.line == nil {
					again()
				}
				return true
			}
		}
		return own(k, row)
	}
	t.showList(l)
}

// showScheduleStage is Production > Schedule…: the shoot days, the
// strips changed since they were scheduled, as the window's stage lists
// them; Enter opens the stripboard there, a adds a day.
func (t *tuiSession) showScheduleStage() {
	if t.markdown {
		t.setStatus(T("The stripboard is a screenplay's"))
		return
	}
	strips := t.measuredStrips()
	f, bt, pl := scheduleFoundIn(t)
	text := t.ed.Text()
	eighths := make([]lex.Eighths, len(bt.Scenes))
	for i, s := range strips {
		if s != nil && i < len(eighths) {
			eighths[i] = s.Eighths
		}
	}
	rows, flagged := scheduleStageRows(f, bt, pl, eighths, func(sc int) stripFlag { return flagOfIn(&t.docFile, text, f, bt, pl, sc) })
	l := &tuiList{title: cmd("production.schedule").labelIn(t.cmdEnv()) + " · " + scheduleCountLine(pl.Count(bt, eighths), flagged, len(pl.Lost))}
	t.stageList(l, rows, t.showScheduleStage)
	l.hints = append(l.hints, tuiKeyHint{"a", cmd("production.addDay").ribbonLabelIn(t.cmdEnv())})
	own := l.more
	l.more = func(k tuiKey, row int) bool {
		if !k.ctrl && !k.alt && k.r == 'a' {
			addShootDayIn(t)
			said := t.status
			t.showScheduleStage()
			t.setStatus(said)
			return true
		}
		return own(k, row)
	}
	t.showList(l)
}

// stageList puts a stage's rows in l: captions in capitals, notes as
// they are, rows indented that go where they say with Enter; x does a
// row's own action (again: the stage shown anew after it).
func (t *tuiSession) stageList(l *tuiList, rows []stageRow, again func()) {
	for _, r := range rows {
		switch r.kind {
		case stageCaption:
			if len(l.rows) > 0 {
				l.rows = append(l.rows, tuiRow{})
			}
			l.rows = append(l.rows, tuiRow{text: r.text})
			continue
		case stageNote:
			l.rows = append(l.rows, tuiWrapRows(r.text, t.listCols())...)
			continue
		}
		text := "  " + r.text
		if r.ownLabel != "" {
			text += "  [x " + r.ownLabel + "]"
		}
		l.rows = append(l.rows, tuiRow{text: text, act: t.stageGo(r, again)})
	}
	byRow := map[int]stageRow{}
	n := 0
	for i := range l.rows {
		if l.rows[i].act != nil {
			for n < len(rows) && rows[n].kind != stageItem {
				n++
			}
			byRow[i] = rows[n]
			n++
		}
	}
	if len(byRow) > 0 {
		l.hints = append(l.hints, tuiKeyHint{"x", T("Its own")})
	}
	l.more = func(k tuiKey, row int) bool {
		r, ok := byRow[row]
		if !ok || k.ctrl || k.alt || k.r != 'x' {
			return false
		}
		switch r.own {
		case ownNotCast, ownCount:
			setIntroducedIn(t, r.name, r.scene, r.own == ownCount)
			again()
		case ownRename:
			bf, _, _ := t.breakdownNowFound()
			e, ok := bf.Element(r.elem)
			if !ok {
				return true
			}
			t.list = nil
			t.ask(T("Rename Element")+" ("+e.Name+"):", e.Shown(), nil, func(short string) {
				setElementShortIn(t, r.elem, short)
				said := t.status
				again()
				t.setStatus(said)
			})
		default:
			if act := t.stageGo(r, again); act != nil {
				t.list = nil
				act()
			}
		}
		return true
	}
}

// stageGo is what Enter does on a stage's row: the stripboard there, the
// script's line or words, the element tagged here, the lost tag taken
// away (asked).
func (t *tuiSession) stageGo(r stageRow, again func()) func() {
	switch {
	case r.own == ownTagHere:
		return func() {
			tagWordsAsIn(t, r.wi, r.wj, r.category)
			said := t.status
			again()
			t.setStatus(said)
		}
	case r.own == ownLost:
		return func() {
			askerOf(t).askYesNo(T("Remove the Lost Tag?"), T("Its words are no longer in the script. Remove the tag? (Undo does not bring it back.)"), T("Remove"), T("Cancel"), false, func(a answer) {
				if a == answerYes {
					removeLostTagIn(t, r.lost)
				}
				again()
			})
		}
	case r.day >= -1:
		return func() { t.showStrips(r.scene, r.day) }
	case r.line >= 0:
		return func() { t.goToLine(r.line) }
	}
	return func() { t.ed.Select(r.start, r.end) }
}

// tagSpans are the tagged words of the script as it is now, with their
// categories' colours (none where Show Tagged Words is off, or the
// terminal has no colours: underlined only), by rune.
func (t *tuiSession) tagSpans(colours bool) []tuiTagSpan {
	if t.markdown || t.settings != nil && t.settings.GetBoolean(breakdownHiddenPref) {
		return nil
	}
	text := t.ed.Text()
	if t.tagsFor == t.ed.Buffer().Rev() && t.tagsColours == colours && t.tagsShown != nil {
		return t.tagsShown
	}
	f, _, ps := t.breakdownFound(text)
	out := []tuiTagSpan{}
	for _, x := range ps {
		if x.Lost {
			continue
		}
		sp := tuiTagSpan{start: x.Start, end: x.End, colour: tcell.ColorDefault}
		if c, ok := f.CategoryOf(x.Element.Category); ok && colours {
			if r, g, b, ok := parseHexRGB(c.Color); ok {
				sp.colour = tcell.NewRGBColor(int32(r), int32(g), int32(b))
			}
		}
		out = append(out, sp)
	}
	t.tagsFor, t.tagsColours, t.tagsShown = t.ed.Buffer().Rev(), colours, out
	return out
}

// tuiTagSpan is a tagged word's runes and its category's colour.
type tuiTagSpan struct {
	start, end int
	colour     tcell.Color
}
