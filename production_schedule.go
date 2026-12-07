// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The Production pane's fourth stage, Schedule (docs/PRODUCTION.md §6 and
// §14): "18 of 87 scenes on a day · 3 days", the days (date, call, scenes,
// length; a tap opens the stripboard there), the scenes changed since they
// were scheduled ("changed in Blue: check"), and the buttons: Open
// Stripboard, Add Day, One-Liner…, Day Out of Days…, Export .ics….

// scheduleStage is the stage's buttons.
type scheduleStage struct {
	open, addDay, oneLiner, dood, ics *widget.Button
	grid                              *fyne.Container
}

func (s *scheduleStage) make(p *productionPane) {
	w := p.w
	s.open = widget.NewButtonWithIcon(T("Open Stripboard"), theme.ListIcon(), func() { w.showStripboard(-1, -1) })
	s.open.Alignment = widget.ButtonAlignLeading
	s.open.Importance = widget.HighImportance
	s.addDay = paneButton(w, "production.addDay")
	s.oneLiner = paneButton(w, "production.oneLiner")
	s.dood = paneButton(w, "production.dood")
	s.ics = paneButton(w, "production.ics")
	s.grid = container.NewGridWithColumns(2, s.open, s.addDay, s.oneLiner, s.dood, s.ics)
}

// showScheduleStage is Production > Schedule…: the pane at its fourth
// stage.
func (w *MainWindow) showScheduleStage() {
	if w.markdown {
		return
	}
	if w.production == nil || !w.production.shown() {
		w.showPane("production", true)
	}
	w.productionPane().pick(stageSchedule)
}

// showSchedule is the stage.
func (p *productionPane) showSchedule(text string) {
	w, s := p.w, &p.sched
	w.measureSchedule()
	f, bt, pl := w.scheduleFound()
	eighths := w.sceneEighths()
	rows, flagged := scheduleStageRows(f, bt, pl, eighths, func(sc int) stripFlag { return w.flagOf(f, bt, pl, sc) })
	p.count.SetText(scheduleCountLine(pl.count(bt, eighths), flagged, len(pl.lost)))
	var key strings.Builder
	fmt.Fprintf(&key, "schedule\x00%v\x00", eighths != nil)
	for _, r := range rows {
		fmt.Fprintf(&key, "%s|%s|", r.text, r.ink)
	}
	p.setRows(key.String(), func() []fyne.CanvasObject { return p.stageObjects(rows, nil) })
	if len(f.Days) == 0 {
		s.oneLiner.Disable()
		s.dood.Disable()
		s.ics.Disable()
	} else {
		s.oneLiner.Enable()
		s.dood.Enable()
		s.ics.Enable()
	}
	if p.narrow {
		p.setButtons(s.open, s.addDay, s.oneLiner, s.dood, s.ics)
	} else {
		p.setButtons(s.grid)
	}
}
