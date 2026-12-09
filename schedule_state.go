// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/LaPingvino/lexington/production"

	"github.com/LaPingvino/lexington/lex"
	lexreport "github.com/LaPingvino/lexington/report"
)

// The schedule in the window (production.Schedule has the file and the anchors):
// read once per script, written at each change (Undo on the stripboard
// takes the last change back; the text's Undo does not), and measured in
// the background once per text while the stripboard or the Schedule stage
// is shown: the report's eighths and cast for each scene, its strip's
// colour, and all issues' revision marks, for the change flags.

// scheduleState is the script's schedule and what it was measured with.
type scheduleState struct {
	key  string // what the file was read for (breakdownKey)
	file production.Schedule
	err  error
	undo *production.Schedule // the file before the last change on the board

	measuredFor string // the text measured
	pendingFor  string // the text being measured
	run         int
	rep         *lexreport.Report
	toReport    []int              // the text's scenes to the report's (-1 none)
	strips      []*lexreport.Strip // by the text's scene (nil: not measured)
	// lens are the scenes' lengths as last measured, by headingKeys, for
	// the timeline and its strip (kept while typing makes the measure
	// stale); lensRun counts the measures they came from
	lens      map[string]int
	lensRun   int
	marks     []string // all issues' marks, a line each
	set       string   // the current revision's set ("" before any issue)
	breakdown lexreport.Breakdown
}

// scheduleNow is the script's schedule, read again if need be.
func (w *docFile) scheduleNow() *production.Schedule {
	if key := w.breakdownKey(); w.schedule.key != key {
		f, err := readSchedule(w.extrasHome())
		// measured again too (another script, or a new issue's marks); a
		// measure under way is not taken
		w.schedule = scheduleState{key: key, file: f, err: err, run: w.schedule.run + 1, lensRun: w.schedule.lensRun + 1}
	}
	return &w.schedule.file
}

// scheduleFound is the schedule and its strips as found in the text now.
func (w *MainWindow) scheduleFound() (*production.Schedule, *production.Text, production.Placement) {
	f := w.scheduleNow()
	_, bt, _ := w.breakdownNowFound()
	return f, bt, f.Place(bt)
}

// scheduleFront is a session that keeps a breakdown and a schedule.
type scheduleFront interface {
	breakdownFront
	// writeSchedule writes the schedule, shared, and shows it again
	writeSchedule()
}

// changeSchedule changes the schedule (change says whether it did) and
// writes it, keeping the one before for the board's Undo.
func (w *MainWindow) changeSchedule(change func(f *production.Schedule, bt *production.Text, p production.Placement) bool) bool {
	return changeScheduleIn(w, change)
}

// changeScheduleIn is changeSchedule in either front end.
func changeScheduleIn(s scheduleFront, change func(f *production.Schedule, bt *production.Text, p production.Placement) bool) bool {
	w := s.doc()
	f, bt, p := scheduleFoundIn(s)
	if err := w.schedule.err; err != nil { // never written over what could not be read
		showErrorIn(s, fmt.Errorf(T("the schedule could not be read, so it is not written over (%v): "+
			"mend or move %s first"), err, scheduleName))
		w.schedule.key = ""
		return false
	}
	before := cloneSchedule(*f)
	if !change(f, bt, p) {
		return false
	}
	f.Prune(bt)
	w.schedule.undo = &before
	s.writeSchedule()
	return true
}

// undoSchedule takes the board's last change back.
func (w *MainWindow) undoSchedule() { undoScheduleIn(w) }

// undoScheduleIn is undoSchedule in either front end.
func undoScheduleIn(s scheduleFront) {
	w := s.doc()
	if w.schedule.undo == nil {
		s.setStatus(T("No board change to undo"))
		return
	}
	w.schedule.file, w.schedule.undo = *w.schedule.undo, nil
	s.writeSchedule()
	s.setStatus(T("Schedule: the last change undone"))
}

// writeSchedule writes the schedule where the script's extras are, and
// shows it again; shared, the peers get what changed (collab_extras.go).
func (w *MainWindow) writeSchedule() {
	if f := w.scheduleNow(); w.schedule.err == nil {
		w.shareScheduleChange(f)
	}
	w.storeSchedule()
}

// storeSchedule writes the schedule as it is, and shows it again.
func (w *MainWindow) storeSchedule() {
	if err := w.keepSchedule(w.writeExtra); err != nil {
		showErrorDialog(err, w.fyneWindow)
	}
	w.scheduleFollow()
}

// keepSchedule writes the schedule as it is with write (where the
// script's extras are).
func (w *docFile) keepSchedule(write func(rel string, v any) error) error {
	f := w.scheduleNow()
	f.Version = 1
	if f.Days == nil {
		f.Days = []production.Day{}
	}
	err := write(scheduleName, f)
	if err != nil {
		err = fmt.Errorf(T("could not keep the schedule: %v"), err)
	}
	w.schedule.key = w.breakdownKey() // a kept copy made for it: the same schedule
	return err
}

func cloneSchedule(f production.Schedule) production.Schedule {
	out := f
	out.Days = make([]production.Day, len(f.Days))
	for i, d := range f.Days {
		d.Strips = append([]production.Strip{}, d.Strips...)
		out.Days[i] = d
	}
	return out
}

// currentSet is the revision a strip put on a day now is of: the open
// set, or the last issued ("" before any issue).
func (w *docFile) currentSet() string {
	if w.schedule.set != "" {
		return w.schedule.set
	}
	return w.revisions.current.Name
}

// scheduleFollow shows the schedule again where it is shown: the board
// and the pane's stage.
func (w *MainWindow) scheduleFollow() {
	if w.stripsShown() {
		w.stripboard.update()
	}
	w.productionFollow()
}

// measureSchedule measures the text in the background (once a text):
// the reports' scenes, the strips, all issues' marks; then shows the
// schedule again.
func (w *MainWindow) measureSchedule() {
	w.scheduleNow() // read again first: that lets the measures go
	text := w.textEditor.Text()
	s := &w.schedule
	if sameString(s.measuredFor, text) || sameString(s.pendingFor, text) {
		return
	}
	s.run++
	run := s.run
	s.pendingFor = text
	job := w.layoutJob()
	f, bt, ps := w.breakdownNowFound()
	file := *f
	chain, _ := w.revisionChainNow()
	lang := w.language
	inBackground(func() scheduleMeasure {
		return measureScheduleOf(text, job, &file, bt, ps, chain, lang)
	}, func(m scheduleMeasure) {
		if run != s.run {
			return
		}
		s.took(text, bt, m)
		w.scheduleFollow()
		w.storyMeasured()
	})
}

// scheduleMeasure is a measure of the text for the schedule.
type scheduleMeasure struct {
	rep      *lexreport.Report
	toReport []int
	strips   []*lexreport.Strip
	bd       lexreport.Breakdown
	marks    []string
	set      string
}

// measureScheduleOf measures text (laid out as job prints it) with its
// breakdown: the reports' scenes, the strips, all issues' marks.
func measureScheduleOf(text string, job exportJob, file *production.Breakdown, bt *production.Text, ps []production.Placed, chain *revisionChain, lang string) scheduleMeasure {
	var m scheduleMeasure
	r, err := scriptReport(text, job)
	if err != nil {
		r = lexreport.Report{}
	}
	r, m.bd = production.ReportWith(file, ps, bt, r)
	m.rep = &r
	m.toReport = production.ReportScenes(bt, &r)
	all := r.Strips(m.bd, lexreport.StripOptions{Lang: lang})
	m.strips = make([]*lexreport.Strip, len(bt.Scenes))
	for i, k := range m.toReport {
		if k >= 0 && k < len(all) {
			m.strips[i] = &all[k]
		}
	}
	if chain != nil && len(chain.issues) > 0 {
		var cur lex.RevisionSet
		m.marks, _, cur = chain.marksOf(text, true, time.Now())
		m.set = cur.Name
	}
	return m
}

// took takes measure m of text as the schedule's.
func (s *scheduleState) took(text string, bt *production.Text, m scheduleMeasure) {
	s.measuredFor, s.pendingFor = text, ""
	s.rep, s.toReport, s.strips, s.breakdown, s.marks, s.set = m.rep, m.toReport, m.strips, m.bd, m.marks, m.set
	heads := make([]int, len(bt.Scenes))
	for i, sc := range bt.Scenes {
		heads[i] = sc.Line
	}
	s.lens = map[string]int{}
	for i, key := range headingKeys(strings.Split(text, "\n"), heads) {
		if i < len(m.strips) && m.strips[i] != nil && m.strips[i].Eighths > 0 {
			s.lens[key] = int(m.strips[i].Eighths)
		}
	}
	s.lensRun++
}

// measured tells whether the schedule's measures are of the text now.
func (w *MainWindow) scheduleMeasured() bool {
	return w.schedule.rep != nil && sameString(w.schedule.measuredFor, w.textEditor.Text())
}

// stripOfScene is a scene's strip as measured (nil: not yet).
func (w *MainWindow) stripOfScene(sc int) *lexreport.Strip {
	if !w.scheduleMeasured() || sc < 0 || sc >= len(w.schedule.strips) {
		return nil
	}
	return w.schedule.strips[sc]
}

// sceneEighths are the scenes' lengths as measured (nil: not yet).
func (w *MainWindow) sceneEighths() []lex.Eighths {
	if !w.scheduleMeasured() {
		return nil
	}
	out := make([]lex.Eighths, len(w.schedule.strips))
	for i, s := range w.schedule.strips {
		if s != nil {
			out[i] = s.Eighths
		}
	}
	return out
}

// strip flags: a scheduled scene changed since it was put on its day.
type stripFlag struct {
	changed bool
	in      string // the revision it changed in ("" none known)
}

func (w *MainWindow) flagOf(f *production.Schedule, bt *production.Text, p production.Placement, sc int) stripFlag {
	return flagOfIn(&w.docFile, w.textEditor.Text(), f, bt, p, sc)
}

// text is the flag as the strip says it.
func (s stripFlag) text() string {
	if s.in != "" {
		return T("Changed in %s: check", s.in)
	}
	return T("Changed since scheduled: check")
}

// The schedule's exports: the one-liner and the DOOD (Production >
// Reports…), the shoot days as .ics.

// scheduleTitle is the script's name without its extension.
func (w *MainWindow) scheduleTitle() string {
	return strings.TrimSuffix(w.scriptName(), filepath.Ext(w.scriptName()))
}

// lexScheduleNow is the schedule as Lexington's reports take it, with the
// report it is of (measured now if need be).
func (w *MainWindow) lexScheduleFor(rep *lexreport.Report) lexreport.Schedule {
	f, bt, p := scheduleFoundIn(w)
	return f.ReportSchedule(p, production.ReportScenes(bt, rep))
}

// exportICS saves the shoot days as an .ics file (the browser downloads
// it).
func (w *MainWindow) exportICS() {
	if w.markdown {
		return
	}
	content, job := w.textEditor.Text(), w.layoutJob()
	w.setStatus(T("Making the calendar..."))
	inBackground(func() *lexreport.Report {
		r, err := scriptReport(content, job)
		if err != nil {
			return nil
		}
		return &r
	}, func(r *lexreport.Report) {
		if r == nil {
			showErrorDialog(errors.New(T("could not measure the script for the calendar")), w.fyneWindow)
			return
		}
		data, skipped, err := w.icsOf(r)
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		dated := len(w.scheduleNow().Days) - skipped
		if dated == 0 {
			showInfoDialog(T("No Dated Shoot Days"), T("Give the shoot days their dates (the stripboard's day header) to put them in a calendar."), w.fyneWindow)
			return
		}
		name := T("%s - shoot days.ics", w.scheduleTitle())
		w.saveNamedFile(name, func(p string) error {
			if err := writeFileAtomic(p, data); err != nil {
				return err
			}
			msg := T("Shoot days saved as %s: %s", filepath.Base(p), TN(dated, "%d day", "%d days"))
			if skipped > 0 {
				msg += T(" (%s without a date left out)", TN(skipped, "%d day", "%d days"))
			}
			w.setStatus(msg)
			return nil
		})
	})
}

// icsOf is the shoot days as iCalendar, and how many were left out (no
// date).
func (w *MainWindow) icsOf(r *lexreport.Report) ([]byte, int, error) {
	var b bytes.Buffer
	n, err := lexreport.WriteICS(&b, *r, w.lexScheduleFor(r), lexreport.ICSOptions{
		Title: w.scheduleTitle(), UIDDomain: "accolade.kiefte.eu"})
	return b.Bytes(), n, err
}

// dayLabel is a day's head: "Day 2 · Tue 1 Dec · Call 07:00".
func dayLabel(i int, d production.Day) string {
	parts := []string{T("Day %d", i+1)}
	if t := d.Time(); !t.IsZero() {
		parts = append(parts, t.Format("Mon 2 Jan 2006"))
	}
	if d.Call != "" {
		parts = append(parts, T("Call %s", d.Call))
	}
	return strings.Join(parts, " · ")
}

// lengthText is a length as the board writes it: "4 6/8 pages", "3/8
// page".
func lengthText(e lex.Eighths) string {
	if e > 0 && e <= 8 {
		return e.String() + " page"
	}
	return e.String() + " pages"
}

// scheduleCountLine is the Schedule stage's count: "18 of 87 scenes on a
// day · 3 days".
func scheduleCountLine(c production.ScheduleCount, flagged, lost int) string {
	parts := []string{T("%d of %s on a day", c.Scheduled, TN(c.Total, "%d scene", "%d scenes")), TN(c.Days, "%d day", "%d days")}
	if c.Total == 0 {
		parts[0] = T("No scenes to schedule yet")
	} else if c.Measured { // the scenes' pages as Export lays them out: the script's, OMITTED ones having none
		parts[0] += " " + T("(%s of %s pages)", c.ScheduledLength.String(), c.Length.String())
	}
	if flagged > 0 {
		parts = append(parts, T("%s to check", TN(flagged, "%d changed scene", "%d changed scenes")))
	}
	if lost > 0 {
		parts = append(parts, TN(lost, "%d lost strip", "%d lost strips"))
	}
	return strings.Join(parts, " · ")
}

// sceneName is a scene as the board names it: "12 INT. KITCHEN - NIGHT".
func sceneName(bt *production.Text, sc int) string {
	s := bt.Scenes[sc]
	return cmp.Or(s.Label, fmt.Sprint(sc+1)) + " " + s.Heading
}
