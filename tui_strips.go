// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/LaPingvino/lexington/lex"
	lexreport "github.com/LaPingvino/lexington/report"
)

// The stripboard in the terminal (docs/TUI.md): a table of the shoot days
// and their strips, then the unscheduled, through the window's schedule
// code (schedule_board.go). The cursor's row is the strip acted on:
// Alt+Up and Alt+Down move it, m moves it to a day, u unschedules it,
// c checks a changed one; a adds a day, e edits the row's day, g groups
// it by location or cast; z takes the board's last change back; Enter
// goes to the scene.

func (t *tuiSession) writeSchedule() {
	if f := t.scheduleNow(); t.schedule.err == nil {
		t.shareScheduleChange(f)
	}
	if err := t.keepSchedule(t.writeExtraJSON); err != nil {
		t.setStatus(err.Error())
	}
}

// measuredStrips measures the script for the board (at once, once a
// text): the strips by scene.
func (t *tuiSession) measuredStrips() []*lexreport.Strip {
	t.scheduleNow()
	text := t.ed.Text()
	s := &t.schedule
	if !sameString(s.measuredFor, text) {
		t.tell(T("Measuring the scenes..."))
		bf, bt, ps := t.breakdownNowFound()
		chain, _ := t.revisionChainNow()
		s.took(text, bt, measureScheduleOf(text, t.layoutJob(), bf, bt, ps, chain, t.language))
	}
	return s.strips
}

// tuiStripsRuns are the stripboard's commands in the terminal.
func tuiStripsRuns() map[string]func(t *tuiSession, arg string) error {
	board := func(t *tuiSession, _ string) error { t.showStrips(-1, -1); return nil }
	return map[string]func(t *tuiSession, arg string) error{
		"production.stripboard": board,
		"production.schedule":   board,
		"production.addDay": func(t *tuiSession, _ string) error {
			addShootDayIn(t)
			return nil
		},
		"strips.undo": func(t *tuiSession, _ string) error { undoScheduleIn(t); return nil },
	}
}

// stripRow is what a row of the board is: a day's head (scene -1) or a
// strip (its scene, and its day: -1 the unscheduled).
type stripRow struct{ day, scene int }

// showStrips lists the days and their strips, then the unscheduled, the
// cursor on scene sc's strip (or day d's head; -1 -1: the first strip).
func (t *tuiSession) showStrips(sc, d int) {
	if t.markdown {
		t.setStatus(T("The stripboard is a screenplay's"))
		return
	}
	strips := t.measuredStrips()
	f, bt, p := scheduleFoundIn(t)
	eighths := make([]lex.Eighths, len(bt.scenes))
	for i, s := range strips {
		if s != nil && i < len(eighths) {
			eighths[i] = s.Eighths
		}
	}
	flagged := 0
	for dd := range f.Days {
		for _, s := range p.scenesOf(dd) {
			if ch, _ := f.changed(bt, p, s); ch {
				flagged++
			}
		}
	}
	l := &tuiList{title: cmd("production.stripboard").labelIn(t.cmdEnv()) + " · " + scheduleCountLine(p.count(bt, eighths), flagged, len(p.lost)),
		keys: T("Alt+Up/Down: move · m: to a day · u: unschedule · c: checked · a: add a day · e: edit the day · g: group · z: undo · Enter: go there")}
	var rows []stripRow
	strip := func(s, day int) {
		text := "    " + sceneName(bt, s)
		if st := strips[s]; st != nil {
			text += "  " + st.IE() + "/" + map[bool]string{false: "D", true: "N"}[st.Night] + "  " + lengthText(st.Eighths)
			if len(st.CastNumbers) > 0 {
				var cs []string
				for _, n := range st.CastNumbers {
					cs = append(cs, strconv.Itoa(n))
				}
				text += "  " + T("cast") + " " + strings.Join(cs, ",")
			}
		}
		if day >= 0 {
			if ch, _ := f.changed(bt, p, s); ch {
				text += "  ! " + T("Changed since scheduled: check")
			}
		}
		if s == sc {
			l.at = len(l.rows)
		}
		line := bt.scenes[s].line
		rows = append(rows, stripRow{day, s})
		l.rows = append(l.rows, tuiRow{text: text, act: func() { t.goToLine(line) }})
	}
	for dd, day := range f.Days {
		scenes := p.scenesOf(dd)
		head := dayLabel(dd, day) + " · " + TN(len(scenes), "%d scene", "%d scenes") + " · " + lengthText(dayLength(scenes, eighths))
		if day.Notes != "" {
			head += " · " + day.Notes
		}
		if sc < 0 && dd == d {
			l.at = len(l.rows)
		}
		rows = append(rows, stripRow{dd, -1})
		l.rows = append(l.rows, tuiRow{text: head})
		for _, s := range scenes {
			strip(s, dd)
		}
	}
	pool := f.pool(bt, p, strips)
	rows = append(rows, stripRow{-1, -1})
	l.rows = append(l.rows, tuiRow{text: T("Unscheduled") + " · " + TN(len(pool), "%d scene", "%d scenes")})
	for _, s := range pool {
		strip(s, -1)
	}
	if sc < 0 && d < 0 && l.at == 0 {
		for i, r := range rows {
			if r.scene >= 0 {
				l.at = i
				break
			}
		}
	}
	again := func(said string, s, dd int) {
		t.showStrips(s, dd)
		if said != "" {
			t.setStatus(said)
		}
	}
	l.more = func(k tuiKey, row int) bool {
		if row < 0 || row >= len(rows) {
			return false
		}
		r := rows[row]
		if k.alt && (k.name == "Up" || k.name == "Down") {
			if r.scene >= 0 && shiftStripIn(t, r.scene, map[string]int{"Up": -1, "Down": 1}[k.name], strips) {
				again(stripMovedSaid(t, r.scene), r.scene, -1)
			}
			return true
		}
		if k.ctrl || k.alt || k.name != "" {
			return false
		}
		switch k.r {
		case 'a':
			addShootDayIn(t)
			again(t.status, -1, len(t.scheduleNow().Days)-1)
		case 'z':
			undoScheduleIn(t)
			again(t.status, r.scene, r.day)
		case 'u':
			if r.scene >= 0 && r.day >= 0 {
				moveStripIn(t, r.scene, -1, 0)
				again(stripMovedSaid(t, r.scene), r.scene, -1)
			}
		case 'c':
			if r.scene >= 0 {
				checkStripIn(t, r.scene)
				again(T("Checked: %s", sceneName(bt, r.scene)), r.scene, -1)
			}
		case 'm':
			if r.scene < 0 {
				return true
			}
			var names []string
			var days []int
			for dd := range f.Days {
				if dd != r.day {
					names, days = append(names, T("Day %d", dd+1)), append(days, dd)
				}
			}
			if r.day >= 0 {
				names, days = append(names, T("Unscheduled")), append(days, -1)
			}
			if len(names) == 0 {
				t.setStatus(T("No day to move it to: a adds one"))
				return true
			}
			t.showChoice(T("Move %s to", sceneName(bt, r.scene)), names, 0, func(i int) {
				dd := days[i]
				at := 0
				if dd >= 0 {
					at = len(p.scenesOf(dd))
				}
				moveStripIn(t, r.scene, dd, at)
				again(stripMovedSaid(t, r.scene), r.scene, -1)
			}, func() { t.list = l })
		case 'e':
			if r.day >= 0 {
				askDayIn(t, r.day)
				t.line = nil
				if t.list != nil {
					t.list.esc = func() { t.showStrips(r.scene, r.day) }
				}
			}
		case 'g':
			t.showChoice(T("Group by"), []string{T("Location"), T("Cast")}, 0, func(i int) {
				groupDayIn(t, r.day, []string{"location", "cast"}[i], strips)
				again(t.status, r.scene, r.day)
			}, func() { t.list = l })
		default:
			return false
		}
		return true
	}
	t.showList(l)
	if len(f.Days) == 0 && len(pool) > 0 {
		t.setStatus(fmt.Sprint(T("No shoot days yet: a adds one")))
	}
}
