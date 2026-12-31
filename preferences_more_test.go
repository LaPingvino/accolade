// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
)

// Production > Revision Order writes Lexington's settings' RevisionOrder
// (the file's comments and the rest kept, Accolade's settings untouched),
// and the window's next revision follows it at once; the recommended
// order takes it out. An order of one's own is listed once the settings
// have it.
func TestPreferencesRevisionOrder(t *testing.T) {
	w, app := newDialogTestWindow(t) // a config folder of the test's
	old := lexSettings               // the settings as they were (the config folder is still the test's in a cleanup)
	t.Cleanup(func() {
		lexSettings, sceneConf = old, old.Scenes
		startsDialects.Clear()
		lastStarts.Store(nil)
	})
	if err := saveLexingtonSettings("# mine\nRevisionOrder = \"tan\"\n"); err != nil {
		t.Fatal(err)
	}
	keys := slices.Clone(w.settings.GetKeys())

	pd := NewPreferencesDialog(app, w.fyneWindow)
	t.Cleanup(pd.close)
	if r := pd.row(revisionOrderRow); r == nil || !slices.Contains(pd.sections[pd.sectionByID("production")].rows, r) {
		t.Fatal("no Revision Order row on the Production page")
	}
	if got := pd.revisionOrderKeys[pd.revisionOrderSelect.SelectedIndex()]; got != "tan" {
		t.Fatalf("the list shows %q, the file says tan", got)
	}
	if !strings.Contains(pd.revisionOrderLine.Text, "Tan") {
		t.Errorf("the line under it: %q", pd.revisionOrderLine.Text)
	}

	pd.revisionOrderSelect.SetSelectedIndex(slices.Index(pd.revisionOrderKeys, "bbc"))
	b, _ := os.ReadFile(lexingtonConfig())
	if !strings.Contains(string(b), `RevisionOrder = "bbc"`) || !strings.Contains(string(b), "# mine") {
		t.Errorf("lexington.toml after choosing bbc:\n%s", b)
	}
	if got := w.revisionOrder().Name(1); got != "Pink" {
		t.Errorf("the next after White in the window: %q, want BBC's Pink", got)
	}
	if !strings.Contains(pd.revisionOrderLine.Text, "White, Pink, Blue") {
		t.Errorf("the line under it: %q", pd.revisionOrderLine.Text)
	}
	if after := w.settings.GetKeys(); len(after) != len(keys) {
		t.Errorf("Accolade's settings changed: %v, were %v", after, keys)
	}

	pd.revisionOrderSelect.SetSelectedIndex(slices.Index(pd.revisionOrderKeys, "wga"))
	b, _ = os.ReadFile(lexingtonConfig())
	if strings.Contains(string(b), "RevisionOrder") || !strings.Contains(string(b), "# mine") {
		t.Errorf("lexington.toml after choosing the WGA's:\n%s", b)
	}
	if got := w.revisionOrder().Name(1); got != "Blue" {
		t.Errorf("the next after White: %q, want Blue", got)
	}

	// an order of one's own, saved in the settings editor
	if err := saveLexingtonSettings("# mine\n[RevisionOrders.studio]\nName = \"Our studio\"\nColours = [\"White\", \"Puce\", \"Mauve\"]\nNext = \"Double\"\n"); err != nil {
		t.Fatal(err)
	}
	pd.settingsFilesChanged()
	i := slices.Index(pd.revisionOrderKeys, "studio")
	if i < 0 || pd.revisionOrderSelect.Options[i] != "Our studio" {
		t.Fatalf("one's own order is not listed: %v", pd.revisionOrderSelect.Options)
	}
	pd.revisionOrderSelect.SetSelectedIndex(i)
	if got := w.revisionOrder().Name(3); got != "Double Puce" {
		t.Errorf("studio's after Mauve: %q", got)
	}
	if !strings.Contains(pd.revisionOrderLine.Text, "White, Puce, Mauve … Double Puce") {
		t.Errorf("the line under it: %q", pd.revisionOrderLine.Text)
	}
}

// Scanned PDFs: the OCR in use, and Clear OCR Cache, which empties the
// cache folder and the session's memory and says so on the button.
func TestPreferencesOCR(t *testing.T) {
	w, app := newDialogTestWindow(t)
	dir := t.TempDir()
	was, installed := ocrCacheDir, ocrInstalled
	ocrCacheDir = func() string { return dir }
	ocrInstalled = func() []string { return []string{"en", "he"} }
	t.Cleanup(func() { ocrCacheDir, ocrInstalled = was, installed; forgetOCRMemory() })
	os.WriteFile(filepath.Join(dir, "a.hocr"), make([]byte, 3<<20), 0o644)
	os.WriteFile(filepath.Join(dir, "b.hocr"), make([]byte, 512<<10), 0o644)
	os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("not a page"), 0o644)
	keepInMemory("k", "<div/>")

	pd := NewPreferencesDialog(app, w.fyneWindow)
	t.Cleanup(pd.close)
	pd.showSection(pd.sectionByID("ocr"))
	for _, k := range []string{ocrEngineRow, ocrCacheRow} {
		if r := pd.row(k); r == nil || !shows(pd.page.Content, r.box) {
			t.Errorf("%s: not on the Scanned PDFs page", k)
		}
	}
	if pd.ocrEngineLabel.Text != "Built-in (tompouce)" || !strings.Contains(pd.ocrLanguagesLine.Text, "(he)") {
		t.Errorf("the engine: %q, %q", pd.ocrEngineLabel.Text, pd.ocrLanguagesLine.Text)
	}
	if got := pd.ocrCacheButton.Text; got != "Clear OCR Cache (3.5 MB)" || pd.ocrCacheButton.Disabled() {
		t.Errorf("the button before: %q (disabled %v)", got, pd.ocrCacheButton.Disabled())
	}

	test.Tap(pd.ocrCacheButton)
	if got := pd.ocrCacheButton.Text; got != "Clear OCR Cache (0 KB)" || !pd.ocrCacheButton.Disabled() {
		t.Errorf("the button after: %q (disabled %v)", got, pd.ocrCacheButton.Disabled())
	}
	left, _ := filepath.Glob(filepath.Join(dir, "*"))
	if len(left) != 1 || filepath.Base(left[0]) != "keep.txt" {
		t.Errorf("left in the folder: %v", left)
	}
	if _, ok := ocrCached("k", ".hocr"); ok {
		t.Error("a page kept in memory is still read from it")
	}

	// nothing installed: English, which is built in, and the note
	// says a language's traineddata is what reads others
	ocrInstalled = func() []string { return []string{"en"} }
	pd.showOCREngine()
	if pd.ocrEngineLabel.Text != "Built-in (tompouce)" || !strings.Contains(pd.ocrLanguagesLine.Text, "traineddata") {
		t.Errorf("nothing installed: %q, %q", pd.ocrEngineLabel.Text, pd.ocrLanguagesLine.Text)
	}
}
