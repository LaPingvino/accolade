// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LaPingvino/lexington/fdr"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
	"github.com/LaPingvino/lexington/versions"
)

// Final Draft 5–7's own files (.fdr scripts, .fdt templates), read
// through Lexington's fdr package as their FDX.

// lexingtonFDR is Lexington's .fdr fixture (fdr/testdata/lighthouse.fdr),
// in the module cache.
func lexingtonFDR(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/LaPingvino/lexington").Output()
	if err != nil {
		t.Skip("no go list:", err)
	}
	p := filepath.Join(strings.TrimSpace(string(out)), "fdr", "testdata", "lighthouse.fdr")
	if _, err := os.Stat(p); err != nil {
		t.Fatal(err)
	}
	return p
}

// Every way in offers an .fdr: Open's extensions and its picker's
// format, the file's kind by its name, Choose Source, Merge; Save As
// writes .fdr (not the template's .fdt).
func TestFDRWaysIn(t *testing.T) {
	for _, ext := range []string{".fdr", ".fdt"} {
		if !slices.Contains(openExtensions(), ext) {
			t.Errorf("Open does not offer %s: %v", ext, openExtensions())
		}
		if name, kind := extFormat(ext); !strings.Contains(name, "Final Draft 5–7") || kind != kindScreenplay {
			t.Errorf("%s in the picker: %q, %q", ext, name, kind)
		}
		if md, known := kindOfName("old" + ext); md || !known {
			t.Errorf("%s: markdown %v, known %v", ext, md, known)
		}
		if !slices.Contains(screenplaySourceExts, ext) {
			t.Errorf("Choose Source does not offer %s", ext)
		}
		if !isFDRFile("Old" + strings.ToUpper(ext)) {
			t.Errorf("%s is not Final Draft 5–7's", ext)
		}
	}
	if s := saveExtensions(); !slices.Contains(s, ".fdr") || slices.Contains(s, ".fdt") {
		t.Errorf("Save As: %v", s)
	}
	if isFDRFile("a.fdx") {
		t.Error("an FDX taken for an .fdr")
	}
}

// Lexington's fixture opens as an import: the title page, the heading,
// its script note, the emphasis and the speech; unsaved, its .fountain
// name suggested, and in Open Recent.
func TestOpenFDR(t *testing.T) {
	src := lexingtonFDR(t)
	path := filepath.Join(t.TempDir(), "Lighthouse.fdr")
	copyIn(t, src, path)
	w, _ := newDialogTestWindow(t)
	if err := w.LoadFile(path); err != nil {
		t.Fatal(err)
	}
	text := w.textEditor.Text()
	for _, s := range []string{"Title: THE LAMP", "Author: A. Keeper", "INT. LIGHTHOUSE - NIGHT [[Shot on the coast.]]",
		"The lamp turns. *Slowly*.", "KEEPER\n(to the gulls)\nNot tonight", "CUT TO:"} {
		if !strings.Contains(text, s) {
			t.Errorf("missing %q:\n%s", s, text)
		}
	}
	if w.currentFile != "" || w.suggestedName != "Lighthouse.fountain" || !w.hasChanges {
		t.Errorf("file %q, suggested %q, changes %v", w.currentFile, w.suggestedName, w.hasChanges)
	}
	if r := w.settings.GetStringSlice("recent-files"); len(r) == 0 || r[0] != path {
		t.Errorf("recent: %v", r)
	}
	// the text is the same as Lexington's own reading of it
	data, _ := os.ReadFile(src)
	sp, err := fdr.Parse(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	want, _ := writeFountain(sp, langFor(nil))
	if strings.TrimSpace(text) != strings.TrimSpace(want) {
		t.Errorf("import:\n%s\nLexington:\n%s", text, want)
	}
}

// A script with scene numbers, dual dialogue and an issued revision goes
// out as an .fdr and comes back as an FDX does: the numbers, both
// speeches, the issue with its marks.
func TestFDRRoundTrip(t *testing.T) {
	script := "Title: Rain\n\nINT. HOUSE - DAY #12A#\n\nRain on the roof.\n\nANNA\nIt never stops.\n\nBEN ^\nNever.\n\nEXT. GARDEN - DAY #13#\n\nMud everywhere.\n\nINT. HOUSE - NIGHT #14#\n\nDry at last.\n"
	w, _ := scriptWindow(t, script)
	issueNow(t, w, "White", time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	replaceText(t, w, "Dry at last.", "Dry at last, and warm.")
	out := filepath.Join(t.TempDir(), "rain.fdr")
	job := w.withAllRevisions(w.layoutJob(), w.textEditor.Text())
	if err := exportAs(w.textEditor.Text(), out, "fdr", job); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(out)
	if !fdr.IsFDR(data) {
		t.Fatalf("not an .fdr: % x", data[:min(16, len(data))])
	}
	w2, _ := newDialogTestWindow(t)
	if err := w2.LoadFile(out); err != nil {
		t.Fatal(err)
	}
	text := w2.textEditor.Text()
	for _, s := range []string{"INT. HOUSE - DAY #12A#", "EXT. GARDEN - DAY #13#", "ANNA\nIt never stops.", "BEN ^\nNever.", "Dry at last, and warm."} {
		if !strings.Contains(text, s) {
			t.Errorf("missing %q:\n%s", s, text)
		}
	}
	// the .fdr names its sets as the script does (Lexington 1.71.1;
	// 1.71.0 named them as Final Draft 7's blank script, First Revision
	// …): the change after White's issue is in Blue
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	_, sets, _, _, err := importFDRTagged(f, w.lex().Language(w.language))
	f.Close()
	if err != nil || len(sets) != 1 || sets[0].Name != "Blue" {
		t.Errorf("the .fdr's sets %+v (%v), want the script's Blue", sets, err)
	}
	ds := draftsOf(t, w2)
	if len(ds) != 1 || ds[0].Kind != versions.KindIssue || ds[0].Colour != "Blue" {
		t.Fatalf("imported store %+v", ds)
	}
	if got := marked(w2); len(got) != 1 || got["Dry at last, and warm."] != ds[0].Colour {
		t.Errorf("imported marks %v, the issue %s", got, ds[0].Colour)
	}
	if !strings.Contains(currentRevisionOf(text), "imported from rain.fdr") {
		t.Errorf("revision line %q", currentRevisionOf(text))
	}
}

// Export offers Final Draft 5–7 next to the FDX, the text formats after
// both.
func TestExportListFDR(t *testing.T) {
	var ids []string
	for _, f := range exportFormatList() {
		ids = append(ids, f.id)
	}
	i := slices.Index(ids, "fdx")
	if i < 0 || i+3 >= len(ids) || ids[i+1] != "fdr" || ids[i+2] != "text-fountain" || ids[i+3] != "txt" {
		t.Errorf("formats: %v", ids)
	}
	f := exportFormatByLabel("fdr")
	if f.id != "fdr" || f.ext != "fdr" || !strings.Contains(f.label, "Final Draft 5–7") {
		t.Errorf("fdr: %+v", f)
	}
}

// withLexSettings makes the machine's Lexington settings conf for the
// test.
func withLexSettings(t *testing.T, toml string) {
	t.Helper()
	conf, err := rules.Decode([]byte(toml))
	if err != nil {
		t.Fatal(err)
	}
	old := lexSettings
	lexSettings = conf
	t.Cleanup(func() { lexSettings = old })
}

// The next revision is named in the settings' RevisionOrder: the WGA's
// by default, BBC's Pink first, Final Draft's 2nd White after Tan, an
// order of one's own; one that cannot be read is the WGA's.
func TestRevisionOrderNaming(t *testing.T) {
	chain := func(names ...string) *revisionChain {
		c := &revisionChain{}
		for _, n := range names {
			c.issues = append(c.issues, issue{set: lex.RevisionSet{Name: n}})
		}
		return c
	}
	now := time.Now()
	for _, c := range []struct {
		toml  string
		after []string
		want  string
	}{
		{"", nil, "White"},
		{"", []string{"White"}, "Blue"},
		{"", []string{"White", "Blue", "Pink", "Yellow", "Green", "Goldenrod", "Buff", "Salmon", "Cherry"}, "Second Blue"},
		{`RevisionOrder = "bbc"`, []string{"White"}, "Pink"},
		{`RevisionOrder = "bbc"`, []string{"White", "Pink"}, "Blue"},
		{`RevisionOrder = "finaldraft"`, []string{"White", "Blue", "Pink", "Yellow", "Green", "Goldenrod", "Buff", "Salmon", "Cherry", "Tan"}, "2nd White"},
		{`RevisionOrder = "double"`, []string{"Tan"}, "Double White"},
		{"RevisionOrder = \"studio\"\n[RevisionOrders.studio]\nColours = [\"White\", \"Puce\", \"Mauve\"]\nNext = \"Double\"\n", []string{"White", "Puce", "Mauve"}, "Double Puce"},
		{"RevisionOrder = \"studio\"\n[RevisionOrders.studio]\nColours = [\"White\", \"Puce\", \"Puce\"]\n", []string{"White"}, "Blue"}, // a colour twice: the WGA's
		{`RevisionOrder = "nosuch"`, []string{"White"}, "Blue"},
	} {
		withLexSettings(t, c.toml)
		var ch *revisionChain
		if c.after != nil {
			ch = chain(c.after...)
		}
		if got := ch.nextSet(now).Name; got != c.want {
			t.Errorf("%q after %v: %s, want %s", c.toml, c.after, got, c.want)
		}
	}
	// a window's order is its settings' (the script's over the machine's)
	withLexSettings(t, `RevisionOrder = "bbc"`)
	w, _ := scriptWindow(t, revScript)
	if q := w.revisionOrder(); q.Key != "bbc" {
		t.Errorf("window's order %q", q.Key)
	}
	issueNow(t, w, "White", time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	replaceText(t, w, "Mud everywhere.", "Mud, mud.")
	if got := marked(w); got["Mud, mud."] != "Pink" {
		t.Errorf("after White in BBC's order: %v", got)
	}
	c, err := w.revisionChainNow()
	if err != nil || c.nextSetAfter(lex.RevisionSet{Name: "Pink"}).Name != "Blue" {
		t.Errorf("after Pink: %v", err)
	}
}

// Real Final Draft 5–7 files (FDR_SAMPLES: a folder of them, never in the
// repository) open through the import as Lexington reads them.
func TestFDRRealSamples(t *testing.T) {
	dir := os.Getenv("FDR_SAMPLES")
	if dir == "" {
		t.Skip("set FDR_SAMPLES to a folder of .fdr files")
	}
	var files []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && isFDRFile(p) {
			files = append(files, p)
		}
		return nil
	})
	if len(files) == 0 {
		t.Skip("no .fdr files in", dir)
	}
	for _, p := range files {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		text, sets, marks, _, err := importFDRTagged(f, langFor(nil))
		f.Close()
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(p), err)
			continue
		}
		data, _ := os.ReadFile(p)
		sp, err := fdr.Parse(bytes.NewReader(data))
		if err != nil {
			t.Errorf("%s: Lexington: %v", filepath.Base(p), err)
			continue
		}
		want, _ := writeFountain(sp, langFor(nil))
		if !strings.HasPrefix(strings.TrimSpace(text), strings.TrimSpace(want)) {
			t.Errorf("%s: the import differs from Lexington's reading", filepath.Base(p))
		}
		t.Logf("%s: %d lines, %d revision sets, %d marks", filepath.Base(p), strings.Count(text, "\n"), len(sets), len(marks))
	}
}
