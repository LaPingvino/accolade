// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The Export dialog's Record as sent out: off at first, then as left;
// ticked, the export records the version first and writes what was
// recorded (its scene numbers in the headings); a failed export lets
// Undo take the recording back.
func TestExportRecordsSentOut(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	w.settings.SetBoolean(exportRecordPref, false)
	t.Cleanup(func() { w.settings.SetBoolean(exportRecordPref, false) })
	ed := NewExportDialog(w)
	if ed.recordCheck == nil || ed.recordCheck.Checked || ed.recordCheck.Text != "Record as sent out (White)" {
		t.Fatalf("the box: %+v", ed.recordCheck)
	}
	ed.recordCheck.SetChecked(true)
	if NewExportDialog(w).recordCheck.Checked != true {
		t.Error("the box does not remember it was ticked")
	}
	ed.formatSelect.SetSelected(exportFormatLabel("text-fountain"))
	dir := t.TempDir()
	ed.outputDirEntry.SetText(dir)
	ed.filenameEntry.SetText("rain.fountain")
	ed.exportDocument()
	waitFor(t, "exported", func() bool { return !ed.isExporting && len(issueNames(t, w)) == 1 })
	waitFor(t, "written", func() bool {
		data, err := os.ReadFile(filepath.Join(dir, "rain.fountain"))
		return err == nil && strings.Contains(string(data), "INT. HOUSE - DAY #1#")
	})
	data, _ := os.ReadFile(filepath.Join(dir, "rain.fountain"))
	ds := draftsOf(t, w)
	snap, _ := w.extrasHome().readExtra(ds[len(ds)-1].Text)
	if string(snap) != string(data) {
		t.Errorf("what went out is not the version recorded:\n%s\n---\n%s", data, snap)
	}
	if ed.followRecordCheck(); ed.recordCheck.Text != "Record as sent out (Blue)" {
		t.Errorf("the next: %q", ed.recordCheck.Text)
	}
}

// A PDF export records too, after the PDF check; an outline, a treatment
// or a character's sides never record (they are not what went out).
func TestExportRecordsPDFNotParts(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	w.settings.SetBoolean(exportRecordPref, true)
	t.Cleanup(func() { w.settings.SetBoolean(exportRecordPref, false) })
	ed := NewExportDialog(w)
	ed.formatSelect.SetSelected(exportFormatLabel("opml"))
	if ed.recordCheck.Visible() || ed.recording() {
		t.Error("an outline records as sent out")
	}
	ed.formatSelect.SetSelected(exportFormatLabel("pdf"))
	if !ed.recordCheck.Visible() || !ed.recording() {
		t.Fatal("a PDF does not record")
	}
	dir := t.TempDir()
	ed.outputDirEntry.SetText(dir)
	ed.filenameEntry.SetText("rain.pdf")
	ed.exportDocument()
	waitFor(t, "exported", func() bool {
		_, err := os.Stat(filepath.Join(dir, "rain.pdf"))
		return err == nil && !ed.isExporting && len(issueNames(t, w)) == 1
	})
	if ds := draftsOf(t, w); ds[len(ds)-1].To != "" {
		t.Errorf("the export guessed who it went to: %q", ds[len(ds)-1].To)
	}
}
