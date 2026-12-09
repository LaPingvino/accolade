// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/versions"
)

// The Export dialog's "Record as sent out" (versions_commands.go): the
// export and the record in one step, the box as it was left last time
// (Joop 2026-12-03). A screenplay is recorded first, so that what is
// exported is the version recorded, its scene numbers written; an export
// that fails then says so, and Undo takes the recording back (nothing
// went out). A Markdown document, which recording does not change, is
// recorded once the export has succeeded.

// exportRecordPref is whether the box was ticked last time.
const exportRecordPref = "export-record-sent"

// newRecordCheck is the box, its label naming what the export goes out
// as.
func (ed *ExportDialog) newRecordCheck() *widget.Check {
	c := widget.NewCheck("", func(on bool) {
		ed.settings.SetBoolean(exportRecordPref, on)
		ed.settings.Save()
	})
	c.SetChecked(ed.settings.GetBoolean(exportRecordPref))
	ed.recordCheck = c
	ed.followRecordCheck()
	return c
}

// followRecordCheck names the next version in the box, and hides it for
// the writer's version (an earlier text: not what goes out now).
func (ed *ExportDialog) followRecordCheck() {
	c := ed.recordCheck
	if c == nil {
		return
	}
	w := ed.window
	label := T("Record as sent out")
	if !w.markdown {
		if chain, err := w.revisionChainNow(); err == nil {
			label = T("Record as sent out (%s)", chain.nextSet(time.Now()).Name)
		}
	}
	c.SetText(label)
	if ed.versionRadio != nil && ed.version() == versionWriter && !w.markdown || ed.formatSelect != nil && !ed.whole() {
		c.Hide()
	} else {
		c.Show()
	}
}

// whole tells whether the export is the whole document as it goes out:
// not a character's sides, the scenes of some tags, an outline or a
// treatment (none of those is what was sent).
func (ed *ExportDialog) whole() bool {
	switch ed.format() {
	case "opml", "treatment-pdf", "treatment-docx":
		return false
	}
	return (ed.characterSelect == nil || ed.chosenCharacter() == "") && len(ed.chosenTags()) == 0
}

// recording tells whether this export records the script as sent out.
func (ed *ExportDialog) recording() bool {
	return ed.recordCheck != nil && ed.recordCheck.Checked && ed.recordCheck.Visible() && ed.whole()
}

// recordThenExport records the script as sent out, then exports it (a
// Markdown document: exports, then records).
func (ed *ExportDialog) recordThenExport() {
	w := ed.window
	if w.markdown {
		ed.recordAfter = true
		ed.runExport()
		return
	}
	name := ""
	if chain, err := w.revisionChainNow(); err == nil {
		name = chain.nextSet(time.Now()).Name
	}
	// who it went to is not asked here: left empty rather than guessed
	w.recordSentOut(name, "", time.Now(), func(d versions.Version, err error) {
		if err != nil {
			showErrorDialog(fmt.Errorf(T("could not record it as sent out: %v"), err), w.fyneWindow)
			return
		}
		ed.recorded = &d
		ed.runExport()
	})
}

// recordNow records a Markdown document as sent out, its export done.
func (ed *ExportDialog) recordNow() {
	ed.recordAfter = false
	w := ed.window
	name := T("Version %d", 1)
	if h, err := versions.Read(w.extrasHome()); err == nil {
		name = T("Version %d", len(h.MainVersions())+1)
	}
	w.recordSentOut(name, "", time.Now(), func(d versions.Version, err error) {
		if err != nil {
			showErrorDialog(fmt.Errorf(T("could not record it as sent out: %v"), err), w.fyneWindow)
			return
		}
		w.setStatus(T("“%s” recorded as sent out", d.Name))
	})
}

// recordFailed says that the export of a version just recorded failed:
// it did not go out, so Undo takes the recording back as if nothing
// had been output (issue_undo.go).
func (ed *ExportDialog) recordFailed() {
	d := ed.recorded
	ed.recorded, ed.recordAfter = nil, false
	if d == nil {
		return
	}
	w := ed.window
	if rec := w.sessionRecord(d.ID); rec != nil {
		rec.outputs = outputsMade.Load()
	}
	w.setStatus(T("“%s” is recorded as sent out, but the export failed: Undo takes the recording back", d.Name))
}
