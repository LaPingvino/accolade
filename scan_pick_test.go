// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// A scanned PDF (no text layer) is a scan, which the PDF dialogs list
// with the kind they show first, never hidden (the tester's report: Open
// a PDF… hid it); OCR reads it when it is opened.
func TestScannedPDFListed(t *testing.T) {
	const scan = "testdata/scanned-tv-episode.pdf"
	if k := fileKindOf(scan); k != kindScan {
		t.Fatalf("a scan's kind %q, want %q", k, kindScan)
	}
	for _, kind := range []string{kindScreenplay, kindNovel} {
		if k := pickKind(scan, kind); k != kind {
			t.Errorf("listed as %q in the %s dialog", k, kind)
		}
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
