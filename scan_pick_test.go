// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/pdfin"
)

// No PDF is hidden in the PDF dialogs (the tester's report: Open a PDF…
// hid a scan). A scan (no text layer: OCR reads it when it is opened) is
// a kind of its own, listed with the kind the dialog's route reads a scan
// as and badged "Needs OCR"; one too short to tell is of no kind, listed
// as a screenplay's and a novel's, as is a PDF not read yet. Another file
// of no kind stays so.
func TestEveryPDFListed(t *testing.T) {
	short := filepath.Join(t.TempDir(), "short.pdf")
	if err := exportAs("INT. A - DAY\n\nAction.\n", short, "pdf", exportJob{}); err != nil {
		t.Fatal(err)
	}
	synthetic := filepath.Join(t.TempDir(), "synthetic-scan.pdf")
	writeImagePDF(t, synthetic, 1)
	for _, path := range []string{"testdata/scanned-tv-episode.pdf", synthetic} {
		if k := fileKindOf(path); k != kindScan {
			t.Fatalf("%s: kind %q, want a scan", path, k)
		}
		if k := pickFileKind(path, kindScreenplay); !slices.Equal(k.Kinds, []string{kindScreenplay, kindScan}) || k.Badge != "Needs OCR" {
			t.Errorf("%s: a scan listed as %+v", path, k)
		}
	}
	if k := fileKindOf(short); k != "" {
		t.Fatalf("short: kind %q, want none", k)
	}
	both := []string{kindScreenplay, kindNovel}
	if k := pickFileKind(short, kindScreenplay); !slices.Equal(k.Kinds, both) || k.Badge != "" {
		t.Errorf("short listed as %+v", k)
	}
	if k := unknownKinds(storage.NewFileURI(short)); !slices.Equal(k, both) {
		t.Errorf("a PDF not read yet listed as %v", k)
	}
	if k := unknownKinds(storage.NewFileURI("a.fdx")); k != nil {
		t.Errorf("an FDX, known by its name, listed as %v until read", k)
	}
	other := filepath.Join(t.TempDir(), "notes.xyz")
	os.WriteFile(other, []byte("x"), 0o644)
	if k := pickFileKind(other, kindScreenplay); len(k.Kinds) != 0 {
		t.Errorf("another file of no kind listed as %q", k)
	}
}

// The file type select has "Scanned PDF (read with OCR, slower)" (Joop:
// a scan only showed under All files, so it was not clear it opens): in
// the group of the kind the route reads a scan as, after its PDF, and it
// lets the scans through, not a PDF with text. The group's "All …"
// entry lists them too.
func TestScanFilter(t *testing.T) {
	dir := t.TempDir()
	scan, text := filepath.Join(dir, "scan.pdf"), filepath.Join(dir, "script.pdf")
	writeImagePDF(t, scan, 2)
	script := "Title: A Script\n\n"
	for i := range 12 {
		script += fmt.Sprintf("INT. ROOM %d - DAY\n\nShe waits.\n\nANNA\nHello, %d.\n\nBOB\n(quietly)\nHi.\n\n", i, i)
	}
	if err := exportAs(script, text, "pdf", exportJob{}); err != nil {
		t.Fatal(err)
	}
	if k := fileKindOf(text); k != kindScreenplay {
		t.Fatalf("the script's PDF reads as %q", k)
	}
	fileKindOf(scan)

	if !slices.Contains(pickFileKind(scan, kindScreenplay).Kinds, kindScan) {
		t.Error("the scan is not under Scanned PDF")
	}
	if k := pickFileKind(text, kindScreenplay); slices.Contains(k.Kinds, kindScan) || k.Badge != kindScreenplay {
		t.Errorf("a PDF with text listed as %+v", k)
	}

	// File > Open: in the screenplay group, whichever kind is shown first
	for _, prefer := range []string{kindScreenplay, kindNovel} {
		filters, _, first, as := openPickFilters(openExtensions(), prefer, kindScreenplay)
		i := slices.IndexFunc(filters, func(f dialog.NamedFilter) bool { return strings.TrimSpace(f.Name) == scanName() })
		if i < 1 || as != kindScreenplay || filters[i].Kind != kindScan || strings.TrimSpace(filters[i-1].Name) != "Screenplay (PDF)" || !strings.HasPrefix(filters[i].Name, filters[i-1].Name[:3]) {
			t.Fatalf("prefer %s: Scanned PDF at %d (%v)", prefer, i, filters)
		}
		if want := map[string]string{kindScreenplay: "All screenplay formats", kindNovel: "All novel formats"}[prefer]; filters[first].Name != want {
			t.Errorf("prefer %s: %q chosen first", prefer, filters[first].Name)
		}
		if !filters[0].Filter.Matches(storage.NewFileURI(scan)) {
			t.Error("the scan is not under All screenplay formats")
		}
	}
	// File > Import (to Markdown): in the novel group
	filters, _, _, as := openPickFilters(importExtensions, "", "")
	i := slices.IndexFunc(filters, func(f dialog.NamedFilter) bool { return strings.TrimSpace(f.Name) == scanName() })
	if i < 1 || as != kindNovel || strings.TrimSpace(filters[i-1].Name) != "Novel (PDF)" {
		t.Errorf("Import: Scanned PDF at %d as %s", i, as)
	}
	// Import PDF as Screenplay / as Markdown
	for _, kind := range []string{kindScreenplay, kindNovel} {
		fs := pdfPickFilters(kind)
		if j := slices.IndexFunc(fs, func(f dialog.NamedFilter) bool { return f.Name == scanName() }); j < 0 || fs[j].Kind != kindScan || fs[j-1].Kind != kind {
			t.Errorf("Import PDF as %s: no Scanned PDF of its kind: %v", kind, fs)
		}
	}
}

// writeImagePDF writes a PDF of pages scanned pages: an image each (its
// pixels by its page), no text.
func writeImagePDF(t *testing.T, path string, pages int) {
	t.Helper()
	os.WriteFile(path, imagePDF(pages, 0), 0o644)
}

// imagePDF is a PDF of image-only pages, 200×260 gray pixels each, its
// pixels varied by seed (another seed, other pixels).
func imagePDF(pages, seed int) []byte {
	return scanPDF(pages, seed, 200, 260, nil)
}

// scanPDF is a PDF of pages w×h gray images, varied by seed; with text,
// each page has those lines too, invisible over the image, as a
// scanner's OCR puts its text layer (no image if w is 0: the text alone).
func scanPDF(pages, seed, w, h int, text []string) []byte {
	var objs []string
	kids := ""
	for p := range pages {
		pix := make([]byte, w*h)
		for i := range pix {
			pix[i] = 255
		}
		for y := 40 + p*10; y < 60+p*10 && w > 0; y++ { // a dark bar, as a line of type
			for x := 20 + seed; x < w-20; x++ {
				pix[y*w+x] = 0
			}
		}
		n := 4 + 3*p // page, content, image (3 is the font)
		kids += fmt.Sprintf("%d 0 R ", n)
		content := ""
		if w > 0 {
			content = "q 612 0 0 792 0 0 cm /Im0 Do Q\n"
		}
		for i, l := range text {
			mode := 3 // invisible, over the scan
			if w == 0 {
				mode = 0
			}
			content += fmt.Sprintf("BT /F1 10 Tf %d Tr 1 0 0 1 72 %d Tm (%s) Tj ET\n", mode, 740-14*i, l)
		}
		objs = append(objs,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 3 0 R >> /XObject << /Im0 %d 0 R >> >> /Contents %d 0 R >>", n+2, n+1),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content),
			fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Length %d >>\nstream\n%s\nendstream", max(w, 1), max(h, 1), max(len(pix), 1), string(append(pix, make([]byte, 1-min(len(pix), 1))...))))
	}
	objs = append([]string{"<< /Type /Catalog /Pages 2 0 R >>", fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, pages),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"}, objs...)
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}

// A scan whose own text layer is a scanner's poor OCR reads as a novel:
// it is a scan (the four Joop named). The same text printed, with no
// scan under it (a PDF once OCRed and set again), stays a novel: OCR
// would have nothing to read.
func TestGarbledScan(t *testing.T) {
	var lines []string
	for i := range 45 {
		l := "The room is quiet and th~ light falls across the long table where they sit"
		if i%3 == 0 {
			l = "He wa|ks to the window • and looks out at the street be_low for a while"
		}
		lines = append(lines, l)
	}
	dir := t.TempDir()
	scan, printed := filepath.Join(dir, "garbled-scan.pdf"), filepath.Join(dir, "printed.pdf")
	os.WriteFile(scan, scanPDF(2, 0, 850, 1100, lines), 0o644)
	os.WriteFile(printed, scanPDF(2, 0, 0, 0, lines), 0o644)
	if !ocrDebris(mustSniff(t, printed)) {
		t.Fatal("the text has no debris to tell")
	}
	if k := fileKindOf(printed); k == kindScan {
		t.Error("printed text with a scanner's debris, no scan under it, reads as a scan")
	}
	if k := fileKindOf(scan); k != kindScan {
		t.Errorf("a scan with a garbled text layer reads as %q, want a scan", k)
	}
}

// mustSniff is what the sniff reads of the PDF at path.
func mustSniff(t *testing.T, path string) lex.Screenplay {
	t.Helper()
	sp, err := pdfin.ReadFileWith(path, pdfin.Options{MaxPages: sniffPages, Scenes: allSceneHeaders()})
	if err != nil {
		t.Fatal(err)
	}
	return sp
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

// The kinds' names on the dialogs' toggles and on their files' badges
// are in the interface's language (they showed in English in every
// one); the kinds themselves stay as they are, the dialog's ids.
func TestKindLabelsTranslated(t *testing.T) {
	defer setUILanguage("en")
	text := filepath.Join(t.TempDir(), "script.pdf")
	script := "Title: A Script\n\n"
	for i := range 12 {
		script += fmt.Sprintf("INT. ROOM %d - DAY\n\nShe waits.\n\nANNA\nHello, %d.\n\nBOB\n(quietly)\nHi.\n\n", i, i)
	}
	if err := exportAs(script, text, "pdf", exportJob{}); err != nil {
		t.Fatal(err)
	}
	for tag, want := range map[string][3]string{"de": {"Drehbuch", "Roman", "Braucht OCR"}, "he": {"תסריט", "רומן", "דורש OCR"}} {
		setUILanguage(tag)
		if got := [2]string{kindLabel(kindScreenplay), kindLabel(kindNovel)}; got != [2]string{want[0], want[1]} {
			t.Errorf("%s: kinds named %q", tag, got)
		}
		if k := pickFileKind(text, kindScreenplay); k.Badge != want[0] || !slices.Equal(k.Kinds, []string{kindScreenplay}) {
			t.Errorf("%s: a screenplay's PDF listed as %+v", tag, k)
		}
		if k := pickFileKind("testdata/scanned-tv-episode.pdf", kindScreenplay); k.Badge != want[2] || !slices.Contains(k.Kinds, kindScan) {
			t.Errorf("%s: a scan listed as %+v", tag, k)
		}
	}
}
