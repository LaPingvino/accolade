// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"time"

	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
)

// accoladeScript is laid out the way Accolade's editor and title page
// dialog write scripts.
var accoladeScript = strings.Join([]string{
	"Title: The Barn",
	"Author: Jane Smith",
	"Contact:",
	"    Jane Smith",
	"    1 Writer's Lane",
	"",
	"FADE IN:",
	"",
	"INT. BARN - DAY",
	"",
	"Rain hammers the roof.",
	"",
	"JOHN",
	"(beat)",
	"It's coming.",
	"",
	"CUT TO:",
	"",
}, "\n")

func TestParseForExportElementTypes(t *testing.T) {
	var got []string
	for _, l := range parseForExport(accoladeScript) {
		if l.Type != "empty" {
			got = append(got, string(l.Type)+"="+string(l.Contents))
		}
	}
	want := []string{
		"titlepage=", "Title=The Barn", "Author=Jane Smith", // no metasection row since Lexington 1.49
		"Contact=Jane Smith", "Contact=1 Writer's Lane", "newpage=",
		"action=FADE IN:", "scene=INT. BARN - DAY", "action=Rain hammers the roof.",
		"speaker=JOHN", "paren=(beat)", "dialog=It's coming.", "trans=CUT TO:",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("elements:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestExportPDF(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "barn.pdf")
	if err := exportAs(accoladeScript, out, "pdf", exportJob{format: "default"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) || len(data) < 1000 {
		t.Errorf("not a PDF (%d bytes): %q", len(data), data[:min(len(data), 20)])
	}
	// Accolade's own PDF reader, layout and all: checked everywhere,
	// no pdftotext to be missing or flaky
	text := pdfPagesText(out)
	if text == "" {
		t.Fatal("the PDF has no readable text")
	}
	for _, s := range []string{"The Barn", "1 Writer's Lane", "FADE IN:", "INT. BARN - DAY", "(beat)", "It's coming.", "CUT TO:"} {
		if !strings.Contains(text, s) {
			t.Errorf("PDF text is missing %q:\n%s", s, text)
		}
	}
	// the speaker sits in its column, well right of the dialogue
	speaker := false
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "JOHN" {
			speaker = len(line)-len(strings.TrimLeft(line, " ")) >= 20
		}
	}
	if !speaker {
		t.Errorf("JOHN not in the speaker column:\n%s", text)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("leftover files: %v", entries)
	}
}

func TestExportHTML(t *testing.T) {
	out := filepath.Join(t.TempDir(), "barn.html")
	if err := exportAs(accoladeScript, out, "html", exportJob{format: "default"}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(out)
	page := string(data)
	for _, s := range []string{"The Barn", "Jane Smith", "1 Writer&#39;s Lane", "FADE IN:", "INT. BARN - DAY", "JOHN", "(beat)", "It&#39;s coming.", "CUT TO:"} {
		if !strings.Contains(page, s) {
			t.Errorf("HTML is missing %q", s)
		}
	}
}

func TestExportToMissingDirectoryFails(t *testing.T) {
	out := filepath.Join(t.TempDir(), "nope", "barn.pdf")
	if err := exportAs(accoladeScript, out, "pdf", exportJob{format: "default"}); err == nil {
		t.Error("expected an error writing into a missing directory")
	}
}

// DOCX and ODT go through Lexington: zip documents with the script's
// styles, on the chosen paper.
func TestExportDocuments(t *testing.T) {
	m, _ := rules.GetPreset("musical")
	for _, c := range []struct{ format, part, want string }{
		{"docx", "word/document.xml", `<w:pgSz w:w="8395"`}, // A5
		{"odt", "styles.xml", `fo:page-width="5.830in"`},    // A5
	} {
		out := filepath.Join(t.TempDir(), "script."+c.format)
		if err := exportAs(accoladeScript, out, c.format, exportJob{format: "musical", page: m.Page}); err != nil {
			t.Fatal(err)
		}
		z, err := zip.OpenReader(out)
		if err != nil {
			t.Fatalf("%s: %v", c.format, err)
		}
		found := false
		for _, f := range z.File {
			if f.Name == c.part {
				r, _ := f.Open()
				b, _ := io.ReadAll(r)
				r.Close()
				found = strings.Contains(string(b), c.want)
			}
		}
		z.Close()
		if !found {
			t.Errorf("%s: %s lacks %s", c.format, c.part, c.want)
		}
	}
}

// None leaves every scene number out of the print: the script's own and
// a locked script's (Joop: they could not be turned off).
func TestExportJobNoSceneNumbers(t *testing.T) {
	text := "INT. ONE - DAY #1#\n\nHi.\n\nINT. TWO - DAY #7# [[a note]]\n\nHo.\n"
	for _, j := range []exportJob{{noSceneNumbers: true}, {noSceneNumbers: true, numberScenes: true}} {
		for _, l := range j.script(text) {
			if l.Type == lex.TypeScene && strings.Contains(l.Contents, "#") {
				t.Errorf("a number printed: %q", l.Contents)
			}
		}
	}
}

// The Export dialog's script options: without the title page, scenes
// numbered after the last given number.
func TestExportJobScript(t *testing.T) {
	text := "Title: T\nAuthor: A\n\nINT. ONE - DAY\n\nHi.\n\nINT. TWO - DAY #7#\n\nHo.\n\nEXT. THREE - NIGHT\n"
	s := exportJob{omitTitlePage: true, numberScenes: true}.script(text)
	var scenes []string
	for _, l := range s {
		if l.Type == lex.TypeTitlePage || l.Type == "Title" {
			t.Errorf("title page left: %+v", l)
		}
		if l.Type == lex.TypeScene {
			scenes = append(scenes, l.Contents)
		}
	}
	want := []string{"INT. ONE - DAY #1#", "INT. TWO - DAY #7#", "EXT. THREE - NIGHT #8#"}
	if strings.Join(scenes, "|") != strings.Join(want, "|") {
		t.Errorf("scenes %q", scenes)
	}
	if s := (exportJob{}).script(text); s[0].Type != lex.TypeTitlePage {
		t.Error("the title page is kept by default")
	}
}

// A PDF opens as its script, imported: unsaved, with a .fountain name.
func TestOpenPDF(t *testing.T) {
	out := filepath.Join(t.TempDir(), "script.pdf")
	if err := exportAs(accoladeScript, out, "pdf", exportJob{format: "default"}); err != nil {
		t.Fatal(err)
	}
	w, _ := newDialogTestWindow(t)
	holdUI(t) // the PDF is read in the background; the window's own steps run in the UI's turn
	if err := w.LoadFile(out); err != nil {
		t.Fatal(err)
	}
	text := waitForText(t, w)
	for _, want := range []string{"Title: The Barn", "Contact: Jane Smith\n    1 Writer's Lane", "INT. BARN - DAY",
		"Rain hammers the roof.", "\n" + "JOHN\n" + "(beat)\n" + "It's coming.", "CUT TO:"} {
		if !strings.Contains(text, want) {
			t.Errorf("imported script lacks %q:\n%s", want, text)
		}
	}
	if w.currentFile != "" || w.suggestedName != "script.fountain" || !w.hasChanges {
		t.Errorf("imported: file %q, name %q, changed %v", w.currentFile, w.suggestedName, w.hasChanges)
	}
}

// Dropping files opens them; a window with work in it is not replaced.
func TestDropOpens(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.fountain"), filepath.Join(dir, "b.fountain")
	os.WriteFile(a, []byte("INT. A - DAY\n"), 0o644)
	os.WriteFile(b, []byte("INT. B - DAY\n"), 0o644)
	w, app := newDialogTestWindow(t)
	w.onDropped(fyne.Position{}, []fyne.URI{storage.NewFileURI(a)})
	if w.textEditor.Text() != "INT. A - DAY\n" {
		t.Fatalf("dropped file not opened: %q", w.textEditor.Text())
	}
	w.onDropped(fyne.Position{}, []fyne.URI{storage.NewFileURI(b)})
	if w.textEditor.Text() != "INT. A - DAY\n" || len(app.windows) != 2 || app.windows[1].textEditor.Text() != "INT. B - DAY\n" {
		t.Errorf("second drop: this window %q, %d windows", w.textEditor.Text(), len(app.windows))
	}
}

// waitForText waits for a PDF import (in the background) to fill the
// editor.
func waitForText(t *testing.T, w *MainWindow) string {
	t.Helper()
	// The import hands its text over in the UI's turn: a test holding the
	// turn (holdUI) gives it up while it waits.
	deadline := time.Now().Add(2 * time.Minute)
	for waiting := true; waiting; {
		select {
		case <-w.imported:
			waiting = false
		default:
			if time.Now().After(deadline) {
				t.Fatal("the import did not finish")
			}
			uiSleep(5 * time.Millisecond)
		}
	}
	var text string
	fyne.DoAndWait(func() { text = w.textEditor.Text() })
	return text
}

// A scanned script opens through OCR: tesseract or the built-in one.
func TestOpenScannedPDF(t *testing.T) {
	if testing.Short() {
		t.Skip("OCR takes seconds a page")
	}
	w, _ := newDialogTestWindow(t)
	holdUI(t)
	if err := w.LoadFile("testdata/scanned-tv-episode.pdf"); err != nil {
		t.Fatal(err)
	}
	tapDialogButton(t, w, "Read") // the language asked: English, as guessed
	if s := w.statusLabel.Text; !strings.Contains(s, "has no text layer: reading it with OCR") {
		t.Errorf("the status line does not say OCR reads it: %q", s)
	}
	text := waitForText(t, w)
	// the heading's dash as OCR reads it: tesseract's "-", the built-in
	// one's (tompouce) "—-"
	if !strings.Contains(text, "INT. OFFICE KITCHEN - DAY") && !strings.Contains(text, "INT. OFFICE KITCHEN —- DAY") {
		t.Errorf("OCRed script lacks the kitchen heading:\n%s", text)
	}
	for _, want := range []string{"Title: BISCUITS", "\n" + "ANNA\n" + "Just one left.", "BRAM ^"} {
		if !strings.Contains(text, want) {
			t.Errorf("OCRed script lacks %q:\n%s", want, text)
		}
	}
}

// The Export dialog starts with the format of the preferences, refuses
// the open script as its target, and the Fountain export is the script.
func TestExportDialogFormatAndTarget(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	w.settings.SetString("export-format", "DOCX")
	t.Cleanup(func() { w.settings.SetString("export-format", "PDF") })
	ed := NewExportDialog(w)
	if ed.formatSelect.Selected != exportFormatLabel("docx") {
		t.Errorf("opens on %q", ed.formatSelect.Selected)
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "film.fountain")
	text := "INT. A - DAY\n\nANNA\nHello.\n  \nStill Anna.\n"
	os.WriteFile(script, []byte(text), 0o644)
	if err := w.LoadFile(script); err != nil {
		t.Fatal(err)
	}
	if !sameFile(filepath.Join(dir, ".", "film.fountain"), script) {
		t.Error("sameFile")
	}
	out := filepath.Join(dir, "copy.fountain")
	if err := exportFile(w.textEditor.Text(), out, "text-fountain", exportJob{}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(out); string(b) != text {
		t.Errorf("Fountain export %q, want the script %q", b, text)
	}
}

// Cancelling an import (its dialog's Cancel) stops it.
func TestImportPDFCancel(t *testing.T) {
	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "s.pdf")
	if err := exportAs("INT. A - DAY\n\nAction.\n", pdfPath, "pdf", exportJob{}); err != nil {
		t.Fatal(err)
	}
	if text, _, err := importPDF(context.Background(), pdfPath, nil, "", false, false, nil); err != nil || !strings.Contains(text, "INT. A - DAY") {
		t.Fatalf("import: %q %v", text, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := importPDF(ctx, pdfPath, nil, "", false, false, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled import: %v", err)
	}
}

// A Russian script's PDF reads its ИНТ. headings as scene headings with
// the Russian scene words (with English ones, as action).
func TestImportPDFInItsLanguage(t *testing.T) {
	script := "ИНТ. КУХНЯ - ДЕНЬ\n\nАнна смотрит в окно.\n\nАННА\nОпять дождь.\n"
	pdfPath := filepath.Join(t.TempDir(), "kitchen.pdf")
	if err := exportAs(script, pdfPath, "pdf", exportJob{scenes: sceneHeaders("ru")}); err != nil {
		t.Fatal(err)
	}
	ru, _, err := importPDF(context.Background(), pdfPath, sceneHeaders("ru"), "", false, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ru, "\nИНТ. КУХНЯ - ДЕНЬ\n") && !strings.HasPrefix(ru, "ИНТ. КУХНЯ - ДЕНЬ\n") {
		t.Errorf("no scene heading in Russian:\n%s", ru)
	}
	en, _, _ := importPDF(context.Background(), pdfPath, nil, "", false, false, nil)
	if strings.Contains(en, "\nИНТ. КУХНЯ - ДЕНЬ\n") {
		t.Logf("English took it as a heading too (uppercase, bold?):\n%s", en)
	}
}
