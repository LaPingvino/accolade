// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"path/filepath"
	"strings"

	"github.com/LaPingvino/lexington/production"

	lexreport "github.com/LaPingvino/lexington/report"
)

// The production's reports as data, for the window's Reports… and the
// terminal's (docs/TUI.md): Lexington's production.Reports (the script's
// report with the breakdown's tags and the shoot days, each kind a
// table, and the PDFs Lexington draws), made of what the window has
// found, and each kind's summary line in the interface's language.

// scheduleFoundIn is the schedule placed in the text as found now.
func scheduleFoundIn(f breakdownFront) (*production.Schedule, *production.Text, production.Placement) {
	d := f.doc()
	sf := d.scheduleNow()
	_, bt, _ := f.breakdownNowFound()
	return sf, bt, sf.Place(bt)
}

// reportDataIn makes the reports of f's script (laid out as printed: it
// takes a moment).
func reportDataIn(f breakdownFront) (*production.Reports, error) {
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
// breakdown's tags and the shoot days (production.MakeReports).
func reportDataOf(f breakdownFront, bf *production.Breakdown, bt *production.Text, ps []production.Placed, r lexreport.Report) *production.Reports {
	d := f.doc()
	sf, sbt, p := scheduleFoundIn(f)
	rd := production.MakeReports(r, bf, bt, ps, sf, sbt, p)
	rd.Lang, rd.Paper = d.language, d.layoutJob().page
	rd.Title = strings.TrimSuffix(d.scriptName(), filepath.Ext(d.scriptName()))
	return &rd
}

// summaryOf is the line above a report.
func summaryOf(rd *production.Reports, kind string) string {
	sum := reportSummary(rd.Report, kind, rd.Paper)
	if kind == lexreport.KindSheets || kind == lexreport.KindElements {
		sum = breakdownSummary(rd.Tags, rd.TagScenes, rd.Lost) + " " + sum
	}
	if kind == lexreport.KindOneLiner || kind == lexreport.KindDOOD {
		sum = scheduleSummary(rd.Report, rd.Schedule, kind)
	}
	return sum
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
