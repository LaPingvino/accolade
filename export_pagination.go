// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/rules"
)

// Page breaks as screenplay software makes them (Lexington's pagination):
// the script format's own way, all of it, none, or some of its parts.
// The "export-pagination" setting is Lexington's value: "" (the format's),
// "all", "none" or parts joined with "+" ("keep+more").

// paginationChoices are Page Setup's choices; the last one picks parts.
var paginationChoices = []struct{ label, value string }{
	{TL("Script format's"), ""},
	{TL("All (as screenplay software)"), "all"},
	{TL("None (as before)"), "none"},
	{TL("Some:"), "some"},
}

// keptPagination is the setting's value, the script format's own for one
// Lexington does not know (a settings file edited by hand, or another
// version's): it would stop every export.
func keptPagination(value string) string {
	if _, err := rules.ParsePagination(value); err != nil {
		return ""
	}
	return value
}

// paginationWidgets makes the page breaks' choice and its parts.
func (p *pageSetupDlg) paginationWidgets() fyne.CanvasObject {
	var labels []string
	for _, c := range paginationChoices {
		labels = append(labels, c.label)
	}
	p.paginationSelect = widget.NewSelect(trAll(labels), func(string) { p.enable() })
	p.paginationKeep = widget.NewCheck(T("Headings and names with what follows"), nil)
	p.paginationWidows = widget.NewCheck(T("Two lines each side of a break"), nil)
	p.paginationMore = widget.NewCheck(T("Speeches split with (MORE), (CONT'D)"), nil)
	p.setPagination("")
	return container.NewVBox(labelled(T("Page breaks:"), p.paginationSelect),
		container.NewPadded(container.NewVBox(p.paginationKeep, p.paginationWidows, p.paginationMore)))
}

// setPagination shows a setting's value.
func (p *pageSetupDlg) setPagination(value string) {
	choice, pg := paginationOf(value)
	p.paginationKeep.SetChecked(pg.Keep)
	p.paginationWidows.SetChecked(pg.Widows)
	p.paginationMore.SetChecked(pg.More)
	p.paginationSelect.SetSelected(T(paginationChoices[choice].label))
}

// chosenPagination is the value chosen, for Lexington and the setting.
func (p *pageSetupDlg) chosenPagination() string {
	choice := 0
	for i, c := range paginationChoices {
		if c.label == fromUI(p.paginationSelect.Selected) {
			choice = i
		}
	}
	return paginationValue(choice, rules.Pagination{Keep: p.paginationKeep.Checked, Widows: p.paginationWidows.Checked, More: p.paginationMore.Checked})
}

// paginationOf is the choice (of paginationChoices) a setting's value
// shows, and its parts: all of them where it is not Some, ready should
// some be chosen (Page Setup's, the window's and a terminal's).
func paginationOf(value string) (int, rules.Pagination) {
	pg, err := rules.ParsePagination(value)
	if value == "" || err != nil {
		return 0, rules.AllPagination
	}
	switch pg {
	case rules.AllPagination:
		return 1, pg
	case rules.Pagination{}:
		return 2, pg
	}
	return 3, pg
}

// paginationValue is the setting's value for a choice of
// paginationChoices, with Some its parts.
func paginationValue(choice int, parts rules.Pagination) string {
	if choice < 0 || choice >= len(paginationChoices) {
		return ""
	}
	if c := paginationChoices[choice]; c.value != "some" {
		return c.value
	}
	return parts.String()
}

// paginationLabel is the choice a setting's value shows.
func paginationLabel(value string) string {
	choice, _ := paginationOf(value)
	if choice == 3 {
		return paginationChoices[3].label + " " + value
	}
	return paginationChoices[choice].label
}
