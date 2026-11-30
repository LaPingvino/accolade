// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/lexington/cli"
	"github.com/LaPingvino/lexington/writer"
)

// modeScript has what Trelby has no place for: emphasis, dual dialogue,
// a centred line, a deeper section.
const modeScript = "INT. BARN - DAY\n\n## The search\n\nANN looks **hard**.\n\nANN\nHere.\n\nBOB ^\nThere.\n\n> THE END <\n"

// The note before a clean export is Lexington's list of what the format
// drops, each feature of it named.
func TestCleanNote(t *testing.T) {
	for _, f := range cli.Formats {
		if !f.Modes {
			continue
		}
		note := cleanNote(f)
		if !strings.HasPrefix(note, "Clean for "+f.Name+" drops or changes: ") {
			t.Errorf("%s: %q", f.Key, note)
		}
		for _, d := range f.Clean {
			if !strings.Contains(note, strings.ToLower(writer.FeatureNames[d.Feature])) {
				t.Errorf("%s: %s not named in %q", f.Key, d.Feature, note)
			}
		}
	}
	tr, _ := cli.FormatFor("trelby")
	if n := cleanNote(tr); n != "Clean for Trelby drops or changes: emphasis, dual dialogue, centred text, "+
		"sections and synopses, notes, scene numbers, boneyard." { // Lexington 1.69: clean leaves these out too
		t.Errorf("trelby: %q", n)
	}
}

// The Export dialog asks a format with modes how to export, keeps the
// answer per format, says what clean drops, and exports so; Save As
// keeps everything.
func TestExportModes(t *testing.T) {
	w := newTestWindow(t, modeScript)
	for _, k := range []string{"trelby", "celtx"} {
		prev := w.settings.GetString(modeSetting(k))
		t.Cleanup(func() { w.settings.SetString(modeSetting(k), prev) })
		w.settings.SetString(modeSetting(k), "")
	}
	prev := w.settings.GetString("export-format")
	t.Cleanup(func() { w.settings.SetString("export-format", prev) })

	ed := NewExportDialog(w)
	ed.formatSelect.SetSelected(exportFormatByLabel("pdf").label)
	if shown(ed) {
		t.Error("PDF asks for a mode")
	}
	if ed.job().mode.Clean() {
		t.Error("PDF: not roundtrip")
	}
	ed.formatSelect.SetSelected(exportFormatByLabel("trelby").label)
	if !shown(ed) {
		t.Fatal("Trelby asks for no mode")
	}
	if ed.modeRadio.Selected != modeKeepLabel || ed.modeNote.Visible() {
		t.Errorf("Trelby: %q chosen first, note shown %v", ed.modeRadio.Selected, ed.modeNote.Visible())
	}
	ed.modeRadio.SetSelected(modeCleanLabel)
	tr, _ := cli.FormatFor("trelby")
	if !ed.modeNote.Visible() || ed.modeNote.Text != cleanNote(tr) {
		t.Errorf("clean: note %q", ed.modeNote.Text)
	}
	if ed.job().mode != writer.Clean {
		t.Error("clean chosen, not in the job")
	}
	dir := t.TempDir()
	clean := filepath.Join(dir, "clean.trelby")
	if err := ed.performExportJob(modeScript, clean, "trelby", ed.job()); err != nil {
		t.Fatal(err)
	}
	// another format keeps its own; Trelby's is remembered
	ed.formatSelect.SetSelected(exportFormatByLabel("celtx").label)
	if ed.modeRadio.Selected != modeKeepLabel || ed.job().mode.Clean() {
		t.Errorf("Celtx: %q", ed.modeRadio.Selected)
	}
	if again := NewExportDialog(w); func() bool {
		again.formatSelect.SetSelected(exportFormatByLabel("trelby").label)
		return again.modeRadio.Selected != modeCleanLabel
	}() {
		t.Error("Trelby's clean is not remembered")
	}

	// Save As: everything kept, as Fountain's markers
	kept := filepath.Join(dir, "kept.trelby")
	w.saveOtherCopy(kept, tr)
	for path, markers := range map[string]bool{clean: false, kept: true} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range []string{"**hard**", "BOB ^", "## The search"} {
			if strings.Contains(string(data), m) != markers {
				t.Errorf("%s: %q there: %v\n%s", filepath.Base(path), m, !markers, data)
			}
		}
	}
}

// shown tells whether the dialog asks for the mode.
func shown(ed *ExportDialog) bool {
	return slices.Contains(ed.formatSettingsContainer.Objects, fyne.CanvasObject(ed.modeBox))
}
