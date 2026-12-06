// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/lexington/fdr"
	"github.com/LaPingvino/lexington/fdx"
	"github.com/LaPingvino/lexington/rules"
)

// itemLabels are a menu's items as lines: "---" a separator, "✓" before
// the ticked one.
func itemLabels(items []*fyne.MenuItem) []string {
	var out []string
	for _, it := range items {
		switch {
		case it.IsSeparator:
			out = append(out, "---")
		case it.Checked:
			out = append(out, "✓"+it.Label)
		default:
			out = append(out, it.Label)
		}
	}
	return out
}

// menuItem is the item labelled label in items, nil for none.
func menuItemLabelled(items []*fyne.MenuItem, label string) *fyne.MenuItem {
	for _, it := range items {
		if it.Label == label {
			return it
		}
	}
	return nil
}

// ownLook is a screenplay's elements with a look of their own: Final
// Draft 7's way (headings not bold, the cue further left), and wider
// action.
func ownLook() rules.Set {
	set := rules.Set{}
	for k, v := range rules.Default {
		set[k] = v
	}
	scene, action, cue := set.Get("scene"), set.Get("action"), set.Get("speaker")
	scene.Style, action.Right, cue.Left = "", 0.5, 3.5
	set["scene"], set["action"], set["speaker"] = scene, action, cue
	return set
}

// importWithLook opens an .fdr whose element definitions have a look of
// their own (ownLook) as an import.
func importWithLook(t *testing.T) (*MainWindow, rules.Preset) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Lighthouse.fdr")
	var b bytes.Buffer
	sp := parseForExport("Title: THE LAMP\n\nINT. LIGHTHOUSE - NIGHT\n\nThe lamp turns.\n\nKEEPER\nNot tonight.\n")
	if err := (&fdr.FDRWriter{Elements: ownLook()}).Write(&b, sp); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	w, _ := newDialogTestWindow(t)
	was := w.settings.GetString("script-format") // (the run's settings: the switch to the standard is not left to the next test)
	t.Cleanup(func() { w.settings.SetString("script-format", was) })
	if err := w.LoadFile(path); err != nil {
		t.Fatal(err)
	}
	p, err := fdr.ParseFormat(bytes.NewReader(b.Bytes()), path)
	if err != nil {
		t.Fatal(err)
	}
	if _, d := nearestStandard(p.Elements); d < sameAsStandard {
		t.Fatalf("the .fdr's look is a standard one: %+v", p.Elements.Get("scene"))
	}
	return w, p
}

// An .fdr opened is laid out in its own format: a file-local one after
// the line in every format list, ticked, its element set the file's
// (fdr.ParseFormat, kept as rules.FormatFile and read back alike); the
// nearest standard one click away and back again, nothing lost.
func TestImportedFormat(t *testing.T) {
	w, p := importWithLook(t)
	near, _ := nearestStandard(p.Elements)
	key := w.scriptFormatKey()
	if key != p.Key || !w.lex().isLocalFormat(key) {
		t.Fatalf("format %q (local %v), want the file's %q", key, w.lex().isLocalFormat(key), p.Key)
	}
	if rules.Distance(w.currentScriptFormat(), p.Elements) > 1e-9 {
		t.Errorf("the format as kept differs from the file's: %v", rules.Distance(w.currentScriptFormat(), p.Elements))
	}
	if !strings.Contains(w.statusText(), p.Name) {
		t.Errorf("status: %q", w.statusText())
	}
	labels := itemLabels(w.scriptFormatMenu().Items)
	line := slices.Index(labels, "---")
	mine := slices.Index(labels, "✓"+p.Name)
	if line < 0 || mine < line || labels[0] != T("Screenplay") {
		t.Errorf("the list: %q", labels)
	}
	toStandard := T("Switch to the Standard: %s", T(near.Name))
	if !slices.Contains(labels, toStandard) || !slices.Contains(labels, T("Copy to My Formats…")) {
		t.Errorf("no way to the standard or to one's own: %q", labels)
	}
	// to the standard and back: the same elements
	menuItemLabelled(w.scriptFormatMenu().Items, toStandard).Action()
	if w.scriptFormatKey() != near.Key || !w.lex().isLocalFormat(p.Key) {
		t.Fatalf("after the switch: %q, the file's kept %v", w.scriptFormatKey(), w.lex().isLocalFormat(p.Key))
	}
	if slices.Contains(itemLabels(w.scriptFormatMenu().Items), toStandard) {
		t.Error("the switch offered with the standard in use")
	}
	menuItemLabelled(w.scriptFormatMenu().Items, p.Name).Action()
	if w.scriptFormatKey() != p.Key || rules.Distance(w.currentScriptFormat(), p.Elements) > 1e-9 {
		t.Errorf("back: %q", w.scriptFormatKey())
	}
	// Save As offers an .accolade, which carries it
	if !strings.HasSuffix(w.offeredName(), ".accolade") {
		t.Errorf("offered %q", w.offeredName())
	}
}

// Switched to the standard and saved as an .accolade, the file-local
// format goes along; reopened, it is still there to switch back to, the
// same; saved as .fountain, it is kept for that file and comes back with
// it, the one in use too.
func TestImportedFormatKept(t *testing.T) {
	w, p := importWithLook(t)
	near, _ := nearestStandard(p.Elements)
	w.chooseScriptFormat(near.Key)
	dir := t.TempDir()
	bundle := filepath.Join(dir, "Lighthouse.accolade")
	if err := w.saveToFile(bundle); err != nil {
		t.Fatal(err)
	}
	w.flushBundleWrites()
	w2, _ := newDialogTestWindow(t)
	if err := w2.LoadFile(bundle); err != nil {
		t.Fatal(err)
	}
	if !w2.lex().isLocalFormat(p.Key) || rules.Distance(w2.lex().formatElements(p.Key), p.Elements) > 1e-9 {
		t.Fatalf("the bundle lost the file's format: %v", w2.lex().localFormatKeys())
	}
	w2.chooseScriptFormat(p.Key)
	if w2.scriptFormatKey() != p.Key {
		t.Errorf("back in the bundle: %q", w2.scriptFormatKey())
	}
	// a .fountain: kept for it on this machine
	plain := filepath.Join(dir, "Lighthouse.fountain")
	if err := w2.saveToFile(plain); err != nil {
		t.Fatal(err)
	}
	w3, _ := newDialogTestWindow(t)
	w3.settings = w2.settings
	if err := w3.LoadFile(plain); err != nil {
		t.Fatal(err)
	}
	if w3.scriptFormatKey() != p.Key || rules.Distance(w3.currentScriptFormat(), p.Elements) > 1e-9 {
		t.Errorf("the .fountain reopened: %q, local %v", w3.scriptFormatKey(), w3.lex().localFormatKeys())
	}
	// and the Save As plan says where it goes
	if note := w3.localFormatsNote(); !strings.Contains(note, p.Name) {
		t.Errorf("plan: %q", note)
	}
}

// Copy to My Formats makes it one of one's own: in every script's list
// above the line, New as: starts new scripts in it at once, and a new
// script (File > New, New from Structure) is in it.
func TestCopyToMyFormats(t *testing.T) {
	scratchSettings(t)
	w, p := importWithLook(t)
	menuItemLabelled(w.scriptFormatMenu().Items, T("Copy to My Formats…")).Action()
	if !userFormat(p.Key) {
		t.Fatalf("not in one's formats folder: %s", userFormatDir())
	}
	if w.lex().isLocalFormat(p.Key) {
		t.Error("still file-local")
	}
	if !machineLex().hasFormat(p.Key) || rules.Distance(machineLex().formatElements(p.Key), p.Elements) > 1e-9 {
		t.Error("the machine's copy differs")
	}
	labels := itemLabels(w.newFormatMenu().Items)
	if !slices.Contains(labels, "✓"+p.Name) || slices.Contains(labels, "---") {
		t.Errorf("New as: %q", labels)
	}
	w.hasChanges = false
	w.NewFile()
	if w.scriptFormatKey() != p.Key {
		t.Errorf("File > New: %q", w.scriptFormatKey())
	}
	w.hasChanges = false
	w.newFromStructure(structureTemplates[0])
	if w.scriptFormatKey() != p.Key {
		t.Errorf("New from Structure: %q", w.scriptFormatKey())
	}
	m := cmd("file.newStructure").submenu(w)
	if last := m.Items[len(m.Items)-1]; last.ChildMenu == nil || !strings.Contains(last.Label, p.Name) {
		t.Errorf("New from Structure's New as: %q", last.Label)
	}
}

// An FDX exported in a file-local format carries its look as Final
// Draft's element settings (FDXWriter.Elements), read back as the same
// format; and the format applies to FDX in Page Setup.
func TestExportFDXInLocalFormat(t *testing.T) {
	w, p := importWithLook(t)
	out := filepath.Join(t.TempDir(), "out.fdx")
	text := w.textEditor.Text()
	if err := exportAs(text, out, "fdx", w.outputJob(w.pageSetup(), "fdx", text, nil)); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(out)
	back, err := fdx.ParseFormat(bytes.NewReader(data), out)
	if err != nil {
		t.Fatal(err)
	}
	if d := rules.Distance(back.Elements, p.Elements); d > 0.05 {
		t.Errorf("the FDX's element settings are %v from the format's", d)
	}
	if !pageSetupApplies("fdx", false).scriptFormat || !pageSetupApplies("fdr", false).scriptFormat {
		t.Error("Page Setup: no script format for Final Draft")
	}
}

// An FDX without element settings of its own is the screenplay: no
// file-local copy of it, the screenplay its format.
func TestImportedStandardFormat(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	path := filepath.Join(t.TempDir(), "plain.fdx")
	const plain = `<?xml version="1.0" encoding="UTF-8" standalone="no" ?>
<FinalDraft DocumentType="Script" Template="No" Version="1">
<Content>
<Paragraph Type="Scene Heading"><Text>INT. ROOM - DAY</Text></Paragraph>
<Paragraph Type="Action"><Text>Rain.</Text></Paragraph>
</Content>
</FinalDraft>
`
	if err := os.WriteFile(path, []byte(plain), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := w.LoadFile(path); err != nil {
		t.Fatal(err)
	}
	if len(w.lex().localFormatKeys()) != 0 || w.scriptFormatKey() != rules.ScreenplayPreset {
		t.Errorf("format %q, local %v", w.scriptFormatKey(), w.lex().localFormatKeys())
	}
}

// Real Final Draft files (FDR_SAMPLES, never in the repository): each
// one's format read, kept as a format file and read back, is the same.
func TestImportedFormatRealSamples(t *testing.T) {
	dir := os.Getenv("FDR_SAMPLES")
	if dir == "" {
		t.Skip("set FDR_SAMPLES to a folder of .fdr files")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.fdr"))
	for _, f := range files {
		data, _ := os.ReadFile(f)
		p, err := importedFormat(data, f, true)
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(f), err)
			continue
		}
		list, err := rules.WithPresetFiles(nil, map[string][]byte{p.Key: rules.FormatFile(p)})
		if err != nil || len(list) != 1 {
			t.Errorf("%s: read back: %v", filepath.Base(f), err)
			continue
		}
		near, dist := nearestStandard(p.Elements)
		t.Logf("%s: %s, %.2f from %s; read back %.4f off", filepath.Base(f), p.Key, dist, near.Key, rules.Distance(list[0].Elements, p.Elements))
		if d := rules.Distance(list[0].Elements, p.Elements); d > 1e-9 {
			t.Errorf("%s: read back %v off", filepath.Base(f), d)
		}
	}
}

// Every format the list offers, Lexington 1.73's presets from Final
// Draft's templates and its same-line elements (Join: the continuité's
// parenthetical on the name's line) among them, lays the script out in
// the editor and draws its pages for the preview, its lines found on
// them (the preview's click to the script), without a fault.
func TestEveryFormatEditorAndPreview(t *testing.T) {
	const script = "Title: Formats\n\nINT. ROOM - DAY\n\nAnna enters.\n\nANNA\n(softly)\nHello there, a speech long enough to wrap over the line at least once in every layout.\n\nBOB ^\n(loud)\nHi.\n\n> CUT TO:\n\n> THE END <\n\n~Sing along\n"
	w := newTestWindow(t, script)
	for _, p := range w.lex().formats() {
		f, page := editorFormat(p.Elements)
		if page <= 0 || f(0).Width <= 0 {
			t.Errorf("%s: the editor's page is %d wide", p.Key, page)
		}
		job := w.layoutJob()
		job.format = p.Key
		d, err := drawer(script, job)(nil)
		if err != nil || len(d.Pages) == 0 {
			t.Errorf("%s: %v, %d pages", p.Key, err, len(d.Pages))
			continue
		}
		sources := 0
		for _, pg := range d.Pages {
			if pg.First > 0 && pg.Last >= pg.First {
				sources++
			}
		}
		if sources == 0 {
			t.Errorf("%s: no line of the script found on its pages", p.Key)
		}
	}
}

// The Page tab, the format list with a Final Draft import's own format
// under the line, and Copy to My Formats with New as: after it, as
// SHOT_DIR/page-*.png (none without SHOT_DIR).
func TestPageTabShots(t *testing.T) {
	if os.Getenv("SHOT_DIR") == "" {
		t.Skip("set SHOT_DIR to take the pictures")
	}
	scratchSettings(t)
	w, p := importWithLook(t)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1280, 1120)) // the whole list in sight
	press := func(id string) {
		t.Helper()
		for _, b := range r.buttons {
			if b.c != nil && b.c.id == id {
				b.press()
				return
			}
		}
		t.Fatalf("no %s on the %s tab", id, r.selected)
	}
	r.selectTab("Page")
	shotTo(t, w, "page-tab")
	press("format.scriptFormat")
	shotTo(t, w, "page-format-list")
	closeOverlays(w)
	menuItemLabelled(w.scriptFormatMenu().Items, T("Copy to My Formats…")).Action()
	press("format.scriptFormat")
	shotTo(t, w, "page-format-list-copied")
	closeOverlays(w)
	r.selectTab("File")
	press("set.newFormat")
	shotTo(t, w, "page-copy-to-my-formats-new-as")
	closeOverlays(w)
	if !strings.Contains(w.statusText(), p.Name) {
		t.Errorf("status: %q", w.statusText())
	}
}
