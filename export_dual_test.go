// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"github.com/LaPingvino/inquire/pdfread"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/inquire/canvas"
)

// Page Setup's choices for a speech and its translation side by side
// (PDF) are Lexington's settings' DualNames and ParenMerge: OK writes
// them into lexington.toml (and takes them out again at the defaults),
// the PDF prints by them, and it reads back as it was.
func TestPageSetupDualDialogue(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	old := lexSettings
	reloadLexingtonSettings() // (this test's empty configuration)
	t.Cleanup(func() { lexSettings = old })
	// (speeches of more than a line: a PDF's two columns are read so
	// where their rows are)
	const script = "INT. CAFÉ - DAY\n\nThe café is full.\n\n" +
		"BIZIMA\n(in Esperanto)\nBonvenon al la kafejo, kie ni trinkas kafon kaj parolas Esperanton kun la tuta mondo.\n\n" +
		"BIZIMA ^\n(in Esperanto)\nWelcome to the café, where we drink coffee and speak Esperanto with the whole world.\n\n" +
		"She sits.\n"
	w.textEditor.SetText(script)
	pdfOf := func(name string) []byte {
		t.Helper()
		out := filepath.Join(t.TempDir(), name)
		if err := exportAs(script, out, "pdf", w.layoutJob()); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	plain := pdfOf("plain.pdf")

	ed := w.newPageSetup("pdf", nil)
	if ed.dualNamesCheck.Checked || ed.parenMergeSelect.Selected != "In each column" {
		t.Fatalf("defaults: %v %q", ed.dualNamesCheck.Checked, ed.parenMergeSelect.Selected)
	}
	shown := false
	for _, o := range ed.box.Objects {
		shown = shown || o == ed.dualBox
	}
	if !shown {
		t.Error("the PDF's settings without the dual dialogue's")
	}
	ed.formatSelect.SetSelected(pageFormatLabel("fdx"))
	for _, o := range ed.box.Objects {
		if o == ed.dualBox {
			t.Error("FDX's settings with the PDF's dual dialogue")
		}
	}
	ed.dualNamesCheck.SetChecked(true)
	ed.parenMergeSelect.SetSelected("Once across both, for a speech and its translation")
	ed.ok()
	if !lexSettings.DualNames || lexSettings.ParenMerge != "speaker" {
		t.Fatalf("Lexington's settings: DualNames %v, ParenMerge %q", lexSettings.DualNames, lexSettings.ParenMerge)
	}
	b, _ := os.ReadFile(lexingtonConfig())
	if !strings.Contains(string(b), "DualNames = true") || !strings.Contains(string(b), `ParenMerge = "speaker"`) {
		t.Errorf("lexington.toml:\n%s", b)
	}
	if !strings.Contains(w.pageSummary(w.pageSetup(), "pdf"), "translations under one name") {
		t.Errorf("the summary: %q", w.pageSummary(w.pageSetup(), "pdf"))
	}

	// the name once: another PDF, which reads back as the pair it was
	once := pdfOf("once.pdf")
	if bytes.Equal(plain, once) {
		t.Error("DualNames left the PDF as it was")
	}
	out := filepath.Join(t.TempDir(), "once.pdf")
	if err := os.WriteFile(out, once, 0o644); err != nil {
		t.Fatal(err)
	}
	text, _, err := importPDF(context.Background(), out, nil, "", false, false, nil)
	// (the opening parenthetical both sides have, printed once, comes back
	// on the first side only: Lexington 1.72.0's reading, as its own
	// command reads it)
	if err != nil || !strings.Contains(text, "BIZIMA ^\n") || !strings.Contains(text, "\nWelcome to the café,") {
		t.Errorf("read back: %v\n%s", err, text)
	}

	// the defaults: out of the file again
	ed = w.newPageSetup("pdf", nil)
	if !ed.dualNamesCheck.Checked || ed.chosenParenMerge() != "speaker" {
		t.Errorf("shown again: %v %q", ed.dualNamesCheck.Checked, ed.chosenParenMerge())
	}
	ed.defaults()
	ed.ok()
	b, _ = os.ReadFile(lexingtonConfig())
	if lexSettings.DualNames || lexSettings.ParenMerge != "" || strings.Contains(string(b), "DualNames") || strings.Contains(string(b), "ParenMerge") {
		t.Errorf("at the defaults: %v %q\n%s", lexSettings.DualNames, lexSettings.ParenMerge, b)
	}
}

// dualScript is a speech and its translation side by side (NAME and
// NAME ^), as Hope Talks prints them.
const dualScript = "INT. CAFÉ - DAY\n\nThe café is full.\n\n" +
	"BIZIMA\n(in Esperanto)\nBonvenon al la kafejo, kie ni trinkas kafon kaj parolas Esperanton kun la tuta mondo.\n\n" +
	"BIZIMA ^\n(in Esperanto)\nWelcome to the café, where we drink coffee and speak Esperanto with the whole world.\n\n" +
	"She sits.\n"

// namesPrinted counts the cue BIZIMA in a drawing's pages.
func namesPrinted(d canvas.Drawing) int {
	n := 0
	for _, p := range drawnTexts(d) {
		for _, s := range strings.Split(p, "|") {
			if strings.TrimSpace(s) == "BIZIMA" {
				n++
			}
		}
	}
	return n
}

// Page Setup's "the name once" changes the open preview at once, and
// the PDF the preview saves and the Export dialog's: OK took the setting
// in before the preview's check for a change in the page setup, which
// then saw none (Accolade 0.20.0).
func TestPageSetupDualNamesInThePreview(t *testing.T) {
	w := newTestWindow(t, dualScript)
	old := lexSettings
	reloadLexingtonSettings() // (this test's empty configuration)
	t.Cleanup(func() { lexSettings = old })
	w.fyneWindow.Resize(fyne.NewSize(1200, 800))
	v := previewAndWait(t, w)
	if n := namesPrinted(*v.d); n != 2 {
		t.Fatalf("before: the name printed %d times", n)
	}
	ed := w.newPageSetup("pdf", nil)
	ed.dualNamesCheck.SetChecked(true)
	v = pagesAfter(t, ed.ok)
	if n := namesPrinted(*v.d); n != 1 {
		t.Errorf("the preview: the name printed %d times", n)
	}
	// the PDF Save PDF… and Open in Viewer give
	var saved string
	v.withFreshPDF(func() { saved = v.pdfPath })
	if text := pdfText(t, saved); strings.Count(text, "BIZIMA") != 1 {
		t.Errorf("the preview's PDF:\n%s", text)
	}
	// the Export dialog's
	out := filepath.Join(t.TempDir(), "out.pdf")
	if err := exportAs(dualScript, out, "pdf", w.outputJob(w.pageSetup(), "pdf", dualScript, nil)); err != nil {
		t.Fatal(err)
	}
	if text := pdfText(t, out); strings.Count(text, "BIZIMA") != 1 {
		t.Errorf("the exported PDF:\n%s", text)
	}
	// and off again
	ed = w.newPageSetup("pdf", nil)
	ed.dualNamesCheck.SetChecked(false)
	v = pagesAfter(t, ed.ok)
	if n := namesPrinted(*v.d); n != 2 {
		t.Errorf("off again: the name printed %d times", n)
	}
}

// pdfText is the text of a PDF's pages.
func pdfText(t *testing.T, path string) string {
	t.Helper()
	pages, err := pdfread.Pages(path)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, p := range pages {
		for _, l := range p {
			b.WriteString(l.Text + "\n")
		}
	}
	return b.String()
}

// The script's own name once prints though Lexington's settings have it
// off (an imported PDF's look, or a choice made on another device): every
// job prints with the script's choice, the preview's and the following
// pages' too, not only Page Setup's default.
func TestScriptDualNamesOverSettings(t *testing.T) {
	w := newTestWindow(t, dualScript)
	old := lexSettings
	reloadLexingtonSettings() // (this test's empty configuration: DualNames off)
	t.Cleanup(func() { lexSettings = old })
	w.dualNames = dualNamesOn // the script's, as an import or another device left it
	w.fyneWindow.Resize(fyne.NewSize(1200, 800))
	v := previewAndWait(t, w)
	if n := namesPrinted(*v.d); n != 1 {
		t.Errorf("the preview: the name printed %d times", n)
	}
	out := filepath.Join(t.TempDir(), "out.pdf")
	if err := exportAs(dualScript, out, "pdf", w.outputJob(w.pageSetup(), "pdf", dualScript, nil)); err != nil {
		t.Fatal(err)
	}
	if text := pdfText(t, out); strings.Count(text, "BIZIMA") != 1 {
		t.Errorf("the exported PDF:\n%s", text)
	}
	d, err := drawer(dualScript, w.outputJob(w.pageSetup(), "pdf", dualScript, nil))(nil)
	if err != nil {
		t.Fatal(err)
	}
	if n := namesPrinted(d); n != 1 {
		t.Errorf("the following pages: the name printed %d times", n)
	}
}

// The Page tab's toggle changes the open pages, as Page Setup's does.
func TestPageTabDualNamesInThePreview(t *testing.T) {
	w := newTestWindow(t, dualScript)
	old := lexSettings
	reloadLexingtonSettings()
	t.Cleanup(func() { lexSettings = old })
	w.fyneWindow.Resize(fyne.NewSize(1200, 800))
	v := previewAndWait(t, w)
	if n := namesPrinted(*v.d); n != 2 {
		t.Fatalf("before: the name printed %d times", n)
	}
	v = pagesAfter(t, func() { runCmd(w, "page.nameOnce") })
	if n := namesPrinted(*v.d); n != 1 {
		t.Errorf("after the Page tab's toggle: the name printed %d times", n)
	}
}

// Page Setup's "After (CONT'D) in a dual" is Lexington's settings'
// DualContd: OK writes it into lexington.toml (and takes it out again at
// the default, the name and labels), the Page tab's menu chooses it too,
// every job carries it, and a dual dialogue broken over a page prints
// its shared opening parenthetical again after (CONT'D) only with the
// parentheticals chosen.
func TestPageSetupDualContd(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	old := lexSettings
	reloadLexingtonSettings() // (this test's empty configuration)
	t.Cleanup(func() { lexSettings = old })
	long := strings.Repeat("The rain keeps on falling over the barn and the fields around it. ", 40)
	script := "INT. BARN - DAY\n\nRain falls.\n\nIVO\n(softly)\n" + long + "\n\nPIM ^\n(softly)\n" + long + "\n\nThey stop.\n"
	w.textEditor.SetText(script)
	parens := func() int {
		t.Helper()
		out := filepath.Join(t.TempDir(), "dual.pdf")
		if err := exportAs(script, out, "pdf", w.layoutJob()); err != nil {
			t.Fatal(err)
		}
		text := pdfText(t, out)
		if !strings.Contains(text, "(CONT'D)") {
			t.Fatalf("the dual dialogue did not break over a page:\n%s", text)
		}
		return strings.Count(text, "(softly)")
	}

	ed := w.newPageSetup("pdf", nil)
	if ed.dualContdSelect.Selected != "Name and labels" || ed.chosenDualContd() != "" {
		t.Fatalf("the default: %q", ed.dualContdSelect.Selected)
	}
	labels := parens()
	ed.dualContdSelect.SetSelected("Name only")
	ed.ok()
	b, _ := os.ReadFile(lexingtonConfig())
	if lexSettings.DualContd != "name" || !strings.Contains(string(b), `DualContd = "name"`) {
		t.Fatalf("Lexington's settings: DualContd %q\n%s", lexSettings.DualContd, b)
	}
	if c := w.layoutJob().options("pdf", "x").Conf; c == nil || c.DualContd != "name" {
		t.Errorf("the job's configuration: %+v", c)
	}
	name := parens()

	// the Page tab's menu: the parentheticals too
	var chosen bool
	for _, it := range cmd("page.dualContd").submenu(w).Items {
		if it.Label == "Name, labels and shared parentheticals" {
			it.Action()
			chosen = true
		}
	}
	if !chosen || lexSettings.DualContd != "parens" || w.pageSetup().dualContd != "parens" {
		t.Fatalf("the Page tab's choice: %v %q", chosen, lexSettings.DualContd)
	}
	if got := cmd("page.dualContd").ribbonLabelFor(w); got != "CONT'D: Labels, ( )" {
		t.Errorf("the ribbon's label: %q", got)
	}
	both := parens()
	if !(name < both) || labels > both {
		t.Errorf("(softly) printed: name only %d, labels %d, parentheticals %d", name, labels, both)
	}

	// the default: out of the file again
	ed = w.newPageSetup("pdf", nil)
	if ed.chosenDualContd() != "parens" {
		t.Errorf("shown again: %q", ed.dualContdSelect.Selected)
	}
	ed.defaults()
	ed.ok()
	b, _ = os.ReadFile(lexingtonConfig())
	if lexSettings.DualContd != "" || strings.Contains(string(b), "DualContd") {
		t.Errorf("at the default: %q\n%s", lexSettings.DualContd, b)
	}
}
