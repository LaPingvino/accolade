// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// No PDF is hidden in the PDF dialogs (the tester's report: Open a PDF…
// hid a scan): one of no kind — a scan (no text layer), which OCR reads
// when it is opened, or one too short to tell — is listed with the kind
// the dialog shows first. Another file of no kind stays so.
func TestEveryPDFListed(t *testing.T) {
	short := filepath.Join(t.TempDir(), "short.pdf")
	if err := exportAs("INT. A - DAY\n\nAction.\n", short, "pdf", exportJob{}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"testdata/scanned-tv-episode.pdf", short} {
		if k := fileKindOf(path); k != "" {
			t.Fatalf("%s: kind %q, want none", path, k)
		}
		for _, kind := range []string{kindScreenplay, kindNovel} {
			if k := pickKind(path, kind); k != kind {
				t.Errorf("%s listed as %q in the %s dialog", path, k, kind)
			}
		}
	}
	other := filepath.Join(t.TempDir(), "notes.xyz")
	os.WriteFile(other, []byte("x"), 0o644)
	if k := pickKind(other, kindScreenplay); k != "" {
		t.Errorf("another file of no kind listed as %q", k)
	}
}

// File > Export as PDF… opens the Export dialog with PDF chosen, whatever
// the last export's format; the palette finds it by "pdf".
func TestExportAsPDF(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	w.settings.SetString("export-format", "DOCX")
	t.Cleanup(func() { w.settings.SetString("export-format", "PDF") })
	cmd("file.exportPDF").run(w)
	top := w.fyneWindow.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("no Export dialog")
	}
	var selected []string
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if s, ok := o.(*widget.Select); ok {
			selected = append(selected, s.Selected)
		}
		if c, ok := o.(*fyne.Container); ok {
			for _, x := range c.Objects {
				walk(x)
			}
		}
		if wr, ok := o.(fyne.Widget); ok {
			for _, x := range test.WidgetRenderer(wr).Objects() {
				walk(x)
			}
		}
	}
	walk(top)
	pdf := T(exportFormatLabel("pdf"))
	found := false
	for _, s := range selected {
		found = found || s == pdf
	}
	if !found {
		t.Errorf("the format is not %q: %q", pdf, selected)
	}
}
