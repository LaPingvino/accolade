// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/accolade/internal/scriptdiff"
)

// The likeness threshold on Accolade's own scripts: unrelated scripts
// (two adaptations of one story among them) and a translation are far
// under it; a draft with half its paragraphs rewritten, and the
// script's own PDF read back, far over it.
func TestVersionLikeness(t *testing.T) {
	holdUI(t)
	w := newTestWindow(t, "INT. A - DAY\n")
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	files := []string{"example_screenplay.fountain", "examples/a-chameleon.fountain", "testdata/adapt-bench/christmas-carol/script.fountain",
		"testdata/adapt-bench/jane-eyre/script.fountain", "testdata/adapt-bench/synth-carol/script.fountain", "examples/sample.de.fountain"}
	for i, a := range files {
		for _, b := range files[i+1:] {
			if l := w.likeness(read(a), read(b)); l >= versionLikeness/4 {
				t.Errorf("%s and %s: %.3f", a, b, l)
			}
		}
	}
	base := read("examples/a-chameleon.fountain")
	paras := strings.Split(base, "\n\n")
	for i := range paras {
		if i%2 == 0 {
			paras[i] += " (rewritten)"
		}
	}
	if l := w.likeness(base, strings.Join(paras, "\n\n")); l < 2*versionLikeness {
		t.Errorf("half rewritten: %.3f", l)
	}
	w2, _ := scriptWindow(t, base)
	p := filepath.Join(t.TempDir(), "c.pdf")
	if err := exportAs(base, p, "pdf", w2.layoutJob()); err != nil {
		t.Fatal(err)
	}
	if l := w2.likeness(base, readReceivedFor(t, w2, p).text); l < 0.9 {
		t.Errorf("its own PDF: %.3f", l)
	}
}

// File > Open… (and a drop) of a file that resembles the script here
// offers Add as a Version beside opening it; Add as a Version is Import
// as Version with the file read. An unrelated file opens as before,
// and so does any file in a window with no script of its own.
func TestOpenOffersVersion(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, longRevScript())
	dir := t.TempDir()
	theirs := filepath.Join(dir, "anna.fountain")
	os.WriteFile(theirs, []byte(strings.Replace(longRevScript(), "Dry at last.", "Dry at last, and warm.", 1)), 0o644)
	w.openOrOffer(theirs)
	if w.offering == nil {
		t.Fatal("no offer for a version of the script")
	}
	w.offering.Dismiss() // Add as a Version…
	waitFor(t, "the import dialog", func() bool { return w.importing != nil && len(w.importing.files) == 1 })
	if w.importing.files[0].name != "anna.fountain" || w.importing.basedOn.SelectedIndex() < 0 {
		t.Errorf("the import has %+v", w.importing.files[0].name)
	}
	w.importing.d.Hide()
	w.importing = nil

	other := filepath.Join(dir, "other.fountain")
	b, _ := os.ReadFile("testdata/adapt-bench/jane-eyre/script.fountain")
	os.WriteFile(other, b, 0o644)
	w.offering = nil
	w.openOrOffer(other)
	if w.offering != nil {
		t.Error("an unrelated script offered as a version")
	}
	n := draftsWindow(t)
	n.openOrOffer(theirs)
	if n.offering != nil || n.currentFile != theirs {
		t.Errorf("a window with no script of its own: offered %v, opened %q", n.offering != nil, n.currentFile)
	}
}

// File > Merge Changes… given a PDF: kept as a version from their side,
// then merged from it at once, the status line says so; a PDF of
// revised pages only is refused, nothing kept.
func TestMergeChangesPDF(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, longRevScript())
	theirs := strings.Replace(longRevScript(), "Dry at last.", "Dry at last, and warm.", 1)
	p := filepath.Join(t.TempDir(), "office.pdf")
	if err := exportAs(theirs, p, "pdf", w.layoutJob()); err != nil {
		t.Fatal(err)
	}
	was := chooseFileIn
	t.Cleanup(func() { chooseFileIn = was })
	var exts []string
	chooseFileIn = func(_ fyne.Window, e []string, then func(string)) { exts = e; then(p) }
	runCmd(w, "file.mergeChanges")
	if !slices.Contains(exts, ".pdf") {
		t.Errorf("Merge Changes… does not offer PDFs: %v", exts)
	}
	waitFor(t, "the merge", func() bool { return w.compare != nil && w.compare.merge != nil && w.compare.merge.m != nil })
	h := mustHistory(t, w)
	if len(h.Versions) != 1 || !h.Versions[0].Received || h.Versions[0].Name != "office" {
		t.Fatalf("versions %+v", h.Versions)
	}
	if got := w.compare.idOf(fromUI(w.compare.to.Selected)); got != h.Versions[0].ID {
		t.Errorf("merging from %q, not the version kept", got)
	}
	if !slices.ContainsFunc(w.compare.merge.m.Changes, func(c scriptdiff.Change) bool { return strings.Contains(c.Theirs, "and warm") }) {
		t.Error("their change is not offered")
	}
	if !strings.Contains(w.statusLabel.Text, "kept as a version") {
		t.Errorf("status %q", w.statusLabel.Text)
	}
	// revised pages only: refused
	saveDraftNow(t, w, "Whole")
	pages := filepath.Join(t.TempDir(), "blue-pages.pdf")
	if err := exportAs("Title: X\n\nINT. HOUSE - DAY\n\nRain on the roof, and hail.\n", pages, "pdf", w.layoutJob()); err != nil {
		t.Fatal(err)
	}
	before := len(mustHistory(t, w).Versions)
	f := readReceivedFor(t, w, pages)
	f.colour = "Blue" // as its header would name it
	w.mergeReceived(f)
	waitFor(t, "the refusal", func() bool { return len(w.fyneWindow.Canvas().Overlays().List()) > 0 })
	if len(mustHistory(t, w).Versions) != before {
		t.Error("revised pages kept as a version")
	}
}
