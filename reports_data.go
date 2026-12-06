// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"path/filepath"
	"strings"

	lexreport "github.com/LaPingvino/lexington/report"
	"github.com/LaPingvino/lexington/pdf"
)

// The production's reports as data, for the window's Reports… and the
// terminal's (docs/TUI.md): the script's report with the breakdown's
// tags and the shoot days, each kind a table, its summary line, and the
// PDFs Lexington draws.

// reportData is what the reports are made of.
type reportData struct {
	rep   lexreport.Report
	bd    lexreport.Breakdown // the tags, for the breakdown's reports
	lost  int                 // the tags lost
	tags  [2]int              // the tags found, and the scenes they are in
	sched lexreport.Schedule  // the shoot days, for the schedule's reports
	// lang is the script's language (the one-liner's words), title the
	// script's name without its extension, paper the page as laid out
	lang, title, paper string
}

// scheduleFoundIn is the schedule placed in the text as found now.
func scheduleFoundIn(f breakdownFront) (*scheduleFile, *bdText, schedPlaced) {
	d := f.doc()
	sf := d.scheduleNow()
	_, bt, _ := f.breakdownNowFound()
	return sf, bt, sf.place(bt)
}

// reportDataIn makes the reports of f's script (laid out as printed: it
// takes a moment).
func reportDataIn(f breakdownFront) (*reportData, error) {
	d := f.doc()
	content, job := f.scriptEditor().Text(), d.layoutJob()
	bf, bt, ps := f.breakdownNowFound()
	r, err := scriptReport(content, job)
	if err != nil {
		return nil, err
	}
	return reportDataOf(f, bf, bt, ps, r), nil
}

// reportDataOf is the reports made of r (scriptReport's) with the
// breakdown's tags and the shoot days.
func reportDataOf(f breakdownFront, bf *breakdownFile, bt *bdText, ps []placed, r lexreport.Report) *reportData {
	d := f.doc()
	rd := &reportData{lang: d.language, paper: d.layoutJob().page,
		title: strings.TrimSuffix(d.scriptName(), filepath.Ext(d.scriptName()))}
	rd.rep, rd.bd = productionReport(bf, ps, bt, r)
	scenes := map[int]bool{}
	for _, p := range ps {
		switch {
		case p.lost:
			rd.lost++
		case p.scene >= 0:
			rd.tags[0]++
			scenes[p.scene] = true
		}
	}
	rd.tags[1] = len(scenes)
	sf, sbt, p := scheduleFoundIn(f)
	rd.sched = sf.lexSchedule(p, reportScenes(sbt, &rd.rep))
	return rd
}

// tableOf is a report as a table: the breakdown's made with the tags.
func (rd *reportData) tableOf(kind string) (lexreport.Table, error) {
	switch kind {
	case lexreport.KindSheets:
		return rd.bd.SheetTable(rd.rep.Sheets(rd.bd)), nil
	case lexreport.KindElements:
		return rd.rep.ElementTable(rd.bd), nil
	case lexreport.KindOneLiner:
		return rd.rep.OneLinerTable(rd.bd, rd.sched, lexreport.StripOptions{Lang: rd.lang}), nil
	case lexreport.KindDOOD:
		return rd.rep.DOODTable(rd.bd, rd.sched), nil
	}
	return rd.rep.Table(kind)
}

// summaryOf is the line above a report.
func (rd *reportData) summaryOf(kind string) string {
	sum := reportSummary(rd.rep, kind, rd.paper)
	if kind == lexreport.KindSheets || kind == lexreport.KindElements {
		sum = breakdownSummary(rd.tags[0], rd.tags[1], rd.lost) + " " + sum
	}
	if kind == lexreport.KindOneLiner || kind == lexreport.KindDOOD {
		sum = scheduleSummary(rd.rep, rd.sched, kind)
	}
	return sum
}

// drawsPDF tells whether Lexington draws kind's PDF (the others are
// tables printed as a web page).
func drawsPDF(kind string) bool {
	switch kind {
	case lexreport.KindSheets, lexreport.KindOneLiner, lexreport.KindDOOD:
		return true
	}
	return false
}

// pdfOf is Lexington's PDF of kind (drawsPDF), and its drawing.
func (rd *reportData) pdfOf(kind string) ([]byte, pdf.Drawing, error) {
	var b bytes.Buffer
	var d pdf.Drawing
	var err error
	switch kind {
	case lexreport.KindSheets:
		d, err = lexreport.DrawSheetsPDF(&b, rd.title, rd.rep.Sheets(rd.bd), rd.paper)
	case lexreport.KindOneLiner:
		d, err = lexreport.DrawOneLinerPDF(&b, rd.title, rd.rep, rd.bd, rd.sched, lexreport.StripOptions{Lang: rd.lang}, rd.paper)
	default:
		d, err = lexreport.DrawDOODPDF(&b, rd.title, rd.rep, rd.bd, rd.sched, rd.paper)
	}
	return b.Bytes(), d, err
}

// reportLabel is kind's name, as Reports… says it.
func reportLabel(kind string) string {
	for _, k := range reportKinds {
		if k.kind == kind {
			return k.label
		}
	}
	return kind
}
