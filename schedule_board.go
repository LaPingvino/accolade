// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/LaPingvino/lexington/production"

	lexreport "github.com/LaPingvino/lexington/report"
)

// The stripboard's changes, for the window's board and the terminal's
// table of days and strips alike (docs/TUI.md): a day added, edited or
// removed, a strip moved to a day, up or down, unscheduled, checked, a
// day grouped; each written at once, the board's Undo taking the last
// back (schedule_state.go).

// addShootDayIn adds a day at the end.
func addShootDayIn(s scheduleFront) {
	var n int
	changeScheduleIn(s, func(f *production.Schedule, _ *production.Text, _ production.Placement) bool {
		n = f.NewDay()
		return true
	})
	s.setStatus(T("Day %d added: drag strips onto it, or select one and Move to Day %d", n+1, n+1))
}

// moveStripIn moves scene sc's strip to day d (-1 the unscheduled),
// before its at-th strip; whether it moved.
func moveStripIn(s scheduleFront, sc, d, at int) bool {
	set := s.doc().currentSet()
	return changeScheduleIn(s, func(f *production.Schedule, bt *production.Text, p production.Placement) bool {
		if p.DayOf[sc] == d && (d < 0 || p.At[sc] == at) {
			return false
		}
		f.Move(bt, p, sc, d, at, set)
		return true
	})
}

// shiftStripIn moves scene sc's strip up (-1) or down (1), the
// unscheduled in their order (strips: as measured, nil not yet).
func shiftStripIn(s scheduleFront, sc, dir int, strips []*lexreport.Strip) bool {
	set := s.doc().currentSet()
	return changeScheduleIn(s, func(f *production.Schedule, bt *production.Text, p production.Placement) bool {
		return f.Shift(bt, p, sc, dir, set, f.Unscheduled(bt, p, strips))
	})
}

// stripMovedSaid says where scene sc's strip is now.
func stripMovedSaid(s scheduleFront, sc int) string {
	_, bt, p := scheduleFoundIn(s)
	if sc < 0 || sc >= len(bt.Scenes) {
		return ""
	}
	if d := p.DayOf[sc]; d >= 0 {
		return T("Scene %s on Day %d", bt.Scenes[sc].Label, d+1)
	}
	return T("Scene %s unscheduled", bt.Scenes[sc].Label)
}

// groupDayIn sorts day (-1: the unscheduled) by location or cast, once.
func groupDayIn(s scheduleFront, day int, by string, strips []*lexreport.Strip) {
	changeScheduleIn(s, func(f *production.Schedule, _ *production.Text, p production.Placement) bool {
		if day < 0 {
			f.Pool = by
			return true
		}
		f.SortDay(p, day, by, strips)
		return true
	})
	what := T("the unscheduled")
	if day >= 0 {
		what = T("Day %d", day+1)
	}
	s.setStatus(T("Grouped %s by %s (Undo takes it back)", what, by))
}

// checkStripIn takes scene sc's strip's change flag away.
func checkStripIn(s scheduleFront, sc int) {
	set := s.doc().currentSet()
	changeScheduleIn(s, func(f *production.Schedule, bt *production.Text, p production.Placement) bool {
		f.Check(bt, p, sc, set)
		return true
	})
}

// setDayIn sets a day's date, call and notes, or removes it.
func setDayIn(s scheduleFront, d int, date, call, notes string, remove bool) {
	changeScheduleIn(s, func(f *production.Schedule, _ *production.Text, _ production.Placement) bool {
		if d >= len(f.Days) {
			return false
		}
		if remove {
			f.RemoveDay(d)
			return true
		}
		if h, m, ok := lexreport.ParseCall(call); ok {
			call = fmt.Sprintf("%02d:%02d", h, m)
		}
		f.Days[d].Date, f.Days[d].Call, f.Days[d].Notes = date, call, notes
		return true
	})
}

// askDayIn is Edit Day…: day d's date, call and notes, or its removal.
func askDayIn(s scheduleFront, d int) {
	f := s.doc().scheduleNow()
	if d < 0 || d >= len(f.Days) {
		return
	}
	day := f.Days[d]
	fields := []askField{
		{label: T("Date"), kind: askText, text: day.Date, placeholder: "2026-12-01", check: func(v string) error {
			if v = strings.TrimSpace(v); v == "" {
				return nil
			}
			if _, err := time.Parse("2006-01-02", v); err != nil {
				return errors.New(T("a date as 2026-12-01"))
			}
			return nil
		}},
		{label: T("Call"), kind: askText, text: day.Call, placeholder: "07:00", check: func(v string) error {
			if v = strings.TrimSpace(v); v == "" {
				return nil
			}
			if _, _, ok := lexreport.ParseCall(v); !ok {
				return errors.New(T("a time as 07:00"))
			}
			return nil
		}},
		{label: T("Notes"), kind: askText, text: day.Notes, placeholder: T("Where the unit goes: address, parking, base camp")},
		{kind: askCheck, note: T("Remove this day (its scenes go back to the unscheduled)")},
	}
	askerOf(s).askForm(askForm{title: T("Day %d", d+1), ok: T("Done"), fields: fields}, func(fs []askField) {
		setDayIn(s, d, strings.TrimSpace(fs[0].text), strings.TrimSpace(fs[1].text), strings.TrimSpace(fs[2].text), fs[3].on)
	})
}
