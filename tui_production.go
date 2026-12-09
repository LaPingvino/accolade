// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/LaPingvino/lexington/production"

	lexreport "github.com/LaPingvino/lexington/report"
	"github.com/LaPingvino/lexington/versions"
)

// Production as text in the terminal (docs/TUI.md), through the window's
// code: Issue Draft… and Record as Sent Out… as forms, Withdraw asked,
// Lock and Unlock Pages, the Revised Pages PDF and Compare with the Last
// Issue; tags at the cursor or the selection, the next scene to break
// down, a scene done; the reports as a table to read, saved beside the
// script as CSV or PDF, the shoot days as .ics.

// The terminal keeps a breakdown (breakdownFront).

func (t *tuiSession) breakdownNowFound() (*production.Breakdown, *production.Text, []production.Placed) {
	followSceneNumbersIn(t)
	return t.breakdownFound(t.ed.Text())
}

func (t *tuiSession) saveBreakdown() {
	f := t.breakdownNow()
	if t.breakdown.err == nil {
		t.shareBreakdownChange(f)
	}
	if _, err := t.keepBreakdown(t.writeExtraJSON); err != nil {
		t.setStatus(err.Error())
	}
}

// tuiProductionRuns are Production's commands in the terminal.
func tuiProductionRuns() map[string]func(t *tuiSession, arg string) error {
	issue := func(t *tuiSession, _ string) error { askIssueIn(t); return nil }
	lock := func(t *tuiSession, _ string) error { lockPagesIn(t); return nil }
	report := func(kind string) func(t *tuiSession, _ string) error {
		return func(t *tuiSession, _ string) error { return t.showReport(kind) }
	}
	return map[string]func(t *tuiSession, arg string) error{
		"production.issue":       issue,
		"versions.issue":         issue,
		"versions.sentOut":       func(t *tuiSession, _ string) error { askSentOutIn(t); return nil },
		"production.withdraw":    func(t *tuiSession, _ string) error { withdrawLastIn(t); return nil },
		"production.lockPages":   lock,
		"versions.lockPages":     lock,
		"production.unlockPages": func(t *tuiSession, _ string) error { unlockPagesIn(t); return nil },
		"production.revisedPages": func(t *tuiSession, arg string) error {
			return t.revisedPages(arg)
		},
		"production.compare":   func(t *tuiSession, _ string) error { return t.compareLastIssue() },
		"production.tag":       (*tuiSession).tagArg,
		"production.untag":     func(t *tuiSession, _ string) error { untagSelectionIn(t); return nil },
		"production.nextScene": func(t *tuiSession, _ string) error { nextBreakdownSceneIn(t); return nil },
		"production.sceneDone": func(t *tuiSession, _ string) error {
			_, bt, _ := t.breakdownNowFound()
			markSceneDoneIn(t, bt.SceneAt(t.ed.CursorOffset()))
			return nil
		},
		"production.reports":  func(t *tuiSession, _ string) error { return t.showReport("") },
		"production.sheets":   report(lexreport.KindSheets),
		"production.oneLiner": report(lexreport.KindOneLiner),
		"production.dood":     report(lexreport.KindDOOD),
		"production.ics":      (*tuiSession).exportICS,
	}
}

// tagArg is Tag Selection…: the selection (or the word at the cursor)
// tagged in the category arg begins (:tag props), else chosen from the
// categories, the one tagged in last first, or a new one named.
func (t *tuiSession) tagArg(arg string) error {
	if t.markdown {
		return nil
	}
	names := tagCategoryNamesIn(t)
	if arg = strings.TrimSpace(arg); arg != "" {
		var choices []exChoice
		for _, n := range names {
			if strings.EqualFold(n, arg) {
				choices = []exChoice{{text: n}}
				break
			}
			choices = append(choices, exChoice{text: n, label: n})
		}
		m := exFilter(choices, arg)
		if len(m) == 0 {
			return fmt.Errorf(T("No category %q (Tab lists them)"), arg)
		}
		tagSelectionIn(t, m[0].text, "")
		return nil
	}
	_, bt, _ := t.breakdownNowFound()
	start, end := t.ed.Buffer().Selection()
	i, j := bt.WordRange(start, end)
	if i == j {
		t.setStatus(T("Select the words to tag (or put the cursor in a word)"))
		return nil
	}
	words := strings.Join(strings.Fields(string(bt.Runes[bt.Words[i].Start:bt.Words[j-1].End])), " ")
	names = lastFirst(names, t.lastTagCategory)
	choices := append(append([]string(nil), names...), T("A new category…"))
	askerOf(t).askChoice(T("Tag %q as", words), choices, 0, func(c int) {
		if c < len(names) {
			tagSelectionIn(t, names[c], "")
			return
		}
		askerOf(t).askText(T("Tag %q as", words), T("New category"), "", func(s string) error {
			if strings.TrimSpace(s) == "" {
				return fmt.Errorf("%s", T("a category has a name"))
			}
			return nil
		}, func(name string) { tagSelectionIn(t, strings.TrimSpace(name), "") })
	})
	return nil
}

// revisedPages is Revised Pages PDF…: the current revision's pages, with
// their marks, written beside the script (or to arg).
func (t *tuiSession) revisedPages(arg string) error {
	chain, err := t.revisionChainNow()
	if err != nil || chain == nil || len(chain.issues) == 0 {
		t.setStatus(T("Nothing issued yet: Issue White first"))
		return nil
	}
	set := t.revisions.current.Name
	if set == "" {
		set = chain.issues[len(chain.issues)-1].set.Name
	}
	out := t.exportPath(arg, "pdf")
	if strings.TrimSpace(arg) == "" {
		out = strings.TrimSuffix(out, ".pdf") + "-" + strings.ToLower(strings.ReplaceAll(set, " ", "-")) + "-pages.pdf"
	}
	text := t.ed.Text()
	p := t.pageSetup()
	p.revisions, p.revisedOnly = true, true // this export's, not the page setup's
	t.tell(T("Exporting…"))
	if err := exportFile(text, out, "pdf", t.exportJobOf(p, "pdf", versionShooting, text, nil, "")); err != nil {
		return fmt.Errorf(T("export failed: %v"), err)
	}
	t.setStatus(T("Exported to %s", out))
	return nil
}

// compareLastIssue compares the last issue with the script now.
func (t *tuiSession) compareLastIssue() error {
	ds, err := versions.ReadIssues(t.extrasHome())
	if err != nil {
		return err
	}
	var last *versions.Version
	for _, d := range ds {
		if d.Kind == versions.KindIssue && d.Withdrawn == "" { // the marks' last issue
			last = &d
		}
	}
	if last == nil {
		t.setStatus(T("Nothing issued yet: Issue White first"))
		return nil
	}
	return t.compareWith(*last)
}

// reportsNow are the reports of the script as it is (laid out as
// printed: said while it takes).
func (t *tuiSession) reportsNow() (*production.Reports, error) {
	if t.markdown {
		return nil, fmt.Errorf("%s", T("The reports are a screenplay's"))
	}
	t.tell(T("Making the reports..."))
	rd, err := reportDataIn(t)
	if err != nil {
		return nil, fmt.Errorf(T("could not make the reports: %v"), err)
	}
	return rd, nil
}

// showReport shows a report as a table to read (kind "": the one shown
// last); k picks another, c saves it as CSV beside the script, p as PDF.
func (t *tuiSession) showReport(kind string) error {
	rd, err := t.reportsNow()
	if err != nil {
		return err
	}
	if kind == "" && t.settings != nil {
		kind = t.settings.GetString("report-kind")
	}
	if kind == "" {
		kind = reportKinds[0].kind
	}
	t.reportList(rd, kind)
	return nil
}

// reportList lists rd's report kind: its summary, its columns' titles,
// a row a line.
func (t *tuiSession) reportList(rd *production.Reports, kind string) {
	if t.settings != nil && t.settings.GetString("report-kind") != kind {
		t.settings.SetString("report-kind", kind)
		_ = t.settings.Save()
	}
	table, err := rd.Table(kind)
	if err != nil {
		t.setStatus(err.Error())
		return
	}
	keys := T("k: another report · c: save as CSV · Escape: close")
	if production.DrawsPDF(kind) {
		keys = T("k: another report · c: save as CSV · p: save as PDF · Escape: close")
	}
	l := &tuiList{title: T(reportLabel(kind)), keys: keys}
	for _, line := range wrapRows(summaryOf(rd, kind), tuiWrap) {
		l.rows = append(l.rows, tuiRow{text: line})
	}
	l.rows = append(l.rows, tuiRow{})
	for _, r := range reportLines(table) {
		l.rows = append(l.rows, tuiRow{text: r})
	}
	l.at = min(len(l.rows)-1, len(wrapRows(summaryOf(rd, kind), tuiWrap))+1)
	save := func(ext string, data []byte) {
		out := t.exportPath("", ext)
		out = filepath.Join(filepath.Dir(out), fmt.Sprintf("%s - %s.%s", rd.Title, T(reportLabel(kind)), ext))
		if err := writeFileAtomic(out, data); err != nil {
			t.setStatus(err.Error())
			return
		}
		t.setStatus(T("Report saved as %s", out))
	}
	l.more = func(k tuiKey, _ int) bool {
		if k.ctrl || k.alt || k.name != "" {
			return false
		}
		switch k.r {
		case 'k':
			labels := make([]string, len(reportKinds))
			at := 0
			for i, rk := range reportKinds {
				labels[i] = T(rk.label)
				if rk.kind == kind {
					at = i
				}
			}
			t.showChoice(T("Reports"), labels, at, func(i int) { t.reportList(rd, reportKinds[i].kind) }, func() { t.list = l })
			return true
		case 'c':
			var b bytes.Buffer
			if err := table.WriteCSV(&b); err != nil {
				t.setStatus(err.Error())
				return true
			}
			save("csv", b.Bytes())
			return true
		case 'p':
			if !production.DrawsPDF(kind) {
				t.setStatus(T("This report is a table: c saves it as CSV"))
				return true
			}
			data, _, err := rd.PDF(kind)
			if err != nil {
				t.setStatus(err.Error())
				return true
			}
			save("pdf", data)
			return true
		}
		return false
	}
	t.showList(l)
}

// reportLines are a report's shown columns as lines of text: the titles,
// then each row, the columns padded to their widest (a column's cells cut
// at 30).
func reportLines(table lexreport.Table) []string {
	cols := shownOf(table)
	cells := make([][]string, 0, len(table.Rows)+1)
	head := make([]string, len(cols))
	for k, c := range cols {
		head[k] = T(table.Columns[c].Title)
	}
	cells = append(cells, head)
	for _, r := range table.Rows {
		row := make([]string, len(cols))
		for k, c := range cols {
			if c < len(r) {
				row[k] = strings.Join(strings.Fields(r[c].String()), " ")
			}
		}
		cells = append(cells, row)
	}
	width := make([]int, len(cols))
	for _, row := range cells {
		for k, s := range row {
			if n := len([]rune(s)); n > 30 {
				row[k] = string([]rune(s)[:29]) + "…"
			}
			width[k] = max(width[k], len([]rune(row[k])))
		}
	}
	out := make([]string, 0, len(cells))
	for _, row := range cells {
		var b strings.Builder
		for k, s := range row {
			if k > 0 {
				b.WriteString("  ")
			}
			b.WriteString(s)
			if k < len(row)-1 {
				b.WriteString(strings.Repeat(" ", width[k]-len([]rune(s))))
			}
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return out
}

// exportICS writes the shoot days as an .ics file beside the script (or
// to arg).
func (t *tuiSession) exportICS(arg string) error {
	rd, err := t.reportsNow()
	if err != nil {
		return err
	}
	var b bytes.Buffer
	skipped, err := lexreport.WriteICS(&b, rd.Report, rd.Schedule, lexreport.ICSOptions{Title: rd.Title, UIDDomain: "accolade.kiefte.eu"})
	if err != nil {
		return err
	}
	dated := len(t.scheduleNow().Days) - skipped
	if dated == 0 {
		t.setStatus(T("Give the shoot days their dates (the stripboard's day header) to put them in a calendar."))
		return nil
	}
	out := t.exportPath(arg, "ics")
	if strings.TrimSpace(arg) == "" {
		out = filepath.Join(filepath.Dir(out), T("%s - shoot days.ics", rd.Title))
	}
	if err := os.WriteFile(out, b.Bytes(), 0o644); err != nil {
		return err
	}
	msg := T("Shoot days saved as %s: %s", out, TN(dated, "%d day", "%d days"))
	if skipped > 0 {
		msg += T(" (%s without a date left out)", TN(skipped, "%d day", "%d days"))
	}
	t.setStatus(msg)
	return nil
}
