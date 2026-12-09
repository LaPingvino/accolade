// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/LaPingvino/lexington/production"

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

// tuiStripsRuns are the stripboard's commands in the terminal: the
// board's own act on the row its cursor is on (the board in front).
func tuiStripsRuns() map[string]func(t *tuiSession, arg string) error {
	board := func(t *tuiSession, _ string) error { t.showStrips(-1, -1); return nil }
	runs := map[string]func(t *tuiSession, arg string) error{
		"production.stripboard": board,
		"production.addDay": func(t *tuiSession, _ string) error {
			addShootDayIn(t)
			if t.boardInFront() {
				t.showStrips(-1, len(t.scheduleNow().Days)-1)
			}
			return nil
		},
	}
	for _, id := range stripIDs {
		runs[id] = func(t *tuiSession, _ string) error { return t.boardDo(id) }
	}
	return runs
}

// stripIDs are the Stripboard tab's commands the board's rows do.
var stripIDs = []string{"strips.moveTo", "strips.up", "strips.down", "strips.unschedule", "strips.undo", "strips.editDay",
	"strips.fold", "strips.unfold", "strips.byLocation", "strips.byCast", "strips.open", "strips.checked", "strips.close"}

// tuiBoard is the stripboard as the terminal lists it: the list, and
// what each of its rows is.
type tuiBoard struct {
	list   *tuiList
	rows   []stripRow
	strips []*lexreport.Strip
	state  stripState // what its commands can do on the cursor's row
}

// boardInFront reports whether the stripboard is the list open.
func (t *tuiSession) boardInFront() bool {
	return t.board != nil && t.list == t.board.list && !t.markdown
}

// boardEnv puts the board in the commands' rules: in front, and what
// they can do on its cursor's row (the window's stripState).
func (t *tuiSession) boardEnv(e *cmdEnv) {
	e.board = stripState{day: -1}
	if !t.boardInFront() {
		return
	}
	e.strips = true
	b := t.board
	f, _, p := scheduleFoundIn(t)
	st := stripState{day: -1, days: len(f.Days), measured: true, undo: t.schedule.undo != nil}
	if at := b.list.at; at >= 0 && at < len(b.rows) && b.rows[at].scene >= 0 {
		sc := b.rows[at].scene
		st.selected, st.day = true, b.rows[at].day
		st.up = st.day > 0 || st.day == 0 && p.At[sc] > 0 || st.day < 0 && len(f.Days) > 0
		st.down = st.day >= 0
		_, bt, _ := scheduleFoundIn(t)
		st.flag, _ = f.Changed(bt, p, sc)
	} else if at >= 0 && at < len(b.rows) {
		st.day = b.rows[at].day
	}
	e.board = st
}

// boardDo does a Stripboard command on the board's cursor's row: the
// board's keys and its menu items alike. The board not in front, it is
// shown first.
func (t *tuiSession) boardDo(id string) error {
	if !t.boardInFront() {
		t.showStrips(-1, -1)
		if !t.boardInFront() || id == "strips.close" || id == "strips.open" {
			return nil
		}
	}
	b := t.board
	l := b.list
	r := stripRow{day: -1, scene: -1}
	if l.at >= 0 && l.at < len(b.rows) {
		r = b.rows[l.at]
	}
	f, bt, p := scheduleFoundIn(t)
	again := func(said string, s, dd int) {
		t.showStrips(s, dd)
		if said != "" {
			t.setStatus(said)
		}
	}
	needStrip := func() bool {
		if r.scene < 0 {
			t.setStatus(T("Choose a strip first: ↑↓ on the board"))
			return false
		}
		return true
	}
	switch id {
	case "strips.up", "strips.down":
		if needStrip() && shiftStripIn(t, r.scene, map[string]int{"strips.up": -1, "strips.down": 1}[id], b.strips) {
			again(stripMovedSaid(t, r.scene), r.scene, -1)
		}
	case "strips.undo":
		undoScheduleIn(t)
		again(t.status, r.scene, r.day)
	case "strips.unschedule":
		if needStrip() && r.day >= 0 {
			moveStripIn(t, r.scene, -1, 0)
			again(stripMovedSaid(t, r.scene), r.scene, -1)
		}
	case "strips.checked":
		if needStrip() {
			checkStripIn(t, r.scene)
			again(T("Checked: %s", sceneName(bt, r.scene)), r.scene, -1)
		}
	case "strips.moveTo":
		if !needStrip() {
			return nil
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
			return nil
		}
		t.showChoice(T("Move %s to", sceneName(bt, r.scene)), names, 0, func(i int) {
			dd := days[i]
			at := 0
			if dd >= 0 {
				at = len(p.ScenesOf(dd))
			}
			moveStripIn(t, r.scene, dd, at)
			again(stripMovedSaid(t, r.scene), r.scene, -1)
		}, func() { t.list = l })
	case "strips.editDay":
		if r.day < 0 {
			t.setStatus(T("Choose a day's strip first: ↑↓ on the board"))
			return nil
		}
		askDayIn(t, r.day)
		t.line = nil
		if t.list != nil {
			t.list.esc = func() { t.showStrips(r.scene, r.day) }
		}
	case "strips.byLocation", "strips.byCast":
		by := map[string]string{"strips.byLocation": "location", "strips.byCast": "cast"}[id]
		groupDayIn(t, r.day, by, b.strips)
		again(t.status, r.scene, r.day)
	case "strips.fold", "strips.unfold":
		t.boardFolded = id == "strips.fold"
		if r.scene >= 0 && r.day >= 0 && t.boardFolded { // its strip folded away: on its day's head
			again("", -1, r.day)
		} else {
			again("", r.scene, r.day)
		}
	case "strips.open":
		if needStrip() {
			t.list = nil
			t.goToLine(bt.Scenes[r.scene].Line)
		}
	case "strips.close":
		t.list = nil
	}
	return nil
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
	eighths := make([]lex.Eighths, len(bt.Scenes))
	for i, s := range strips {
		if s != nil && i < len(eighths) {
			eighths[i] = s.Eighths
		}
	}
	flagged := 0
	for dd := range f.Days {
		for _, s := range p.ScenesOf(dd) {
			if ch, _ := f.Changed(bt, p, s); ch {
				flagged++
			}
		}
	}
	l := &tuiList{title: cmd("production.stripboard").labelIn(t.cmdEnv()) + " · " + scheduleCountLine(p.Count(bt, eighths), flagged, len(p.Lost)),
		keys: T("Alt+Up/Down: move · m: to a day · u: unschedule · c: checked · a: add a day · e: edit the day · g: group · f: fold the days · z: undo · Enter: go there")}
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
			if ch, _ := f.Changed(bt, p, s); ch {
				text += "  ! " + T("Changed since scheduled: check")
			}
		}
		if s == sc {
			l.at = len(l.rows)
		}
		line := bt.Scenes[s].Line
		rows = append(rows, stripRow{day, s})
		l.rows = append(l.rows, tuiRow{text: text, act: func() { t.goToLine(line) }})
	}
	for dd, day := range f.Days {
		scenes := p.ScenesOf(dd)
		head := dayLabel(dd, day) + " · " + TN(len(scenes), "%d scene", "%d scenes") + " · " + lengthText(production.DayLength(scenes, eighths))
		if day.Notes != "" {
			head += " · " + day.Notes
		}
		if sc < 0 && dd == d {
			l.at = len(l.rows)
		}
		if t.boardFolded {
			head = "▸ " + head
		}
		rows = append(rows, stripRow{dd, -1})
		l.rows = append(l.rows, tuiRow{text: head})
		if t.boardFolded {
			continue
		}
		for _, s := range scenes {
			strip(s, dd)
		}
	}
	pool := f.Unscheduled(bt, p, strips)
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
	t.board = &tuiBoard{list: l, rows: rows, strips: strips}
	keys := map[rune]string{'m': "strips.moveTo", 'u': "strips.unschedule", 'c': "strips.checked", 'e': "strips.editDay", 'z': "strips.undo"}
	l.more = func(k tuiKey, row int) bool {
		if row < 0 || row >= len(rows) {
			return false
		}
		if k.alt && (k.name == "Up" || k.name == "Down") {
			_ = t.boardDo(map[string]string{"Up": "strips.up", "Down": "strips.down"}[k.name])
			return true
		}
		if k.ctrl || k.alt || k.name != "" {
			return false
		}
		if id, ok := keys[k.r]; ok {
			_ = t.boardDo(id)
			return true
		}
		switch k.r {
		case 'a':
			addShootDayIn(t)
			t.showStrips(-1, len(t.scheduleNow().Days)-1)
		case 'f':
			_ = t.boardDo(map[bool]string{false: "strips.fold", true: "strips.unfold"}[t.boardFolded])
		case 'g':
			r := rows[row]
			t.showChoice(T("Group by"), []string{T("Location"), T("Cast")}, 0, func(i int) {
				groupDayIn(t, r.day, []string{"location", "cast"}[i], strips)
				t.showStrips(r.scene, r.day)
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
