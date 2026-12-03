// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A PDF that prints a speech and its translation under one name imports
// with that look: the script's own choice (not Lexington's settings),
// which Page Setup switches off.
func TestImportedNamePairsKeepTheirLook(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	scratchSettings(t)
	once := filepath.Join(t.TempDir(), "once.pdf")
	job := w.layoutJob()
	job.conf.DualNames = true
	if err := exportAs(dualScript, once, "pdf", job); err != nil {
		t.Fatal(err)
	}
	w.importPDFAsync(once)
	text := waitForText(t, w)
	if !strings.Contains(text, "BIZIMA ^") {
		t.Fatalf("read as:\n%s", text)
	}
	if w.dualNames != dualNamesOn || !w.pageSetup().dualNames || !w.layoutJob().conf.DualNames {
		t.Errorf("imported: choice %q, page setup %v", w.dualNames, w.pageSetup().dualNames)
	}
	if lexSettings.DualNames {
		t.Error("the import changed Lexington's settings")
	}
	if _, err := os.Stat(lexingtonConfig()); err == nil {
		t.Error("the import wrote lexington.toml")
	}
	if s := w.statusText(); !strings.Contains(s, "under one name") {
		t.Errorf("status: %q", s)
	}
	ed := w.newPageSetup("pdf", nil)
	if !ed.dualNamesCheck.Checked {
		t.Error("Page Setup shows it off")
	}
	ed.dualNamesCheck.SetChecked(false)
	ed.ok()
	if w.dualNames != dualNamesOff || w.layoutJob().conf.DualNames {
		t.Errorf("switched off: %q", w.dualNames)
	}

	// a script without such pairs imports as the settings say
	plain := filepath.Join(t.TempDir(), "plain.pdf")
	if err := exportAs("INT. A - DAY\n\nPia waits.\n\nPIA\nHello.\n", plain, "pdf", exportJob{}); err != nil {
		t.Fatal(err)
	}
	w.importPDFAsync(plain)
	waitForText(t, w)
	if w.dualNames != "" {
		t.Errorf("a plain import: %q", w.dualNames)
	}
}

// The choice goes with the script: an .accolade's info.json, and the
// file's on this machine; a script opened without one prints as
// Lexington's settings say, which a layer of the script's cannot switch
// off.
func TestDualNamesTravel(t *testing.T) {
	w := draftsWindow(t)
	scratchSettings(t)
	dir := t.TempDir()
	if err := w.LoadFile(scriptFile(t, dir, "film.fountain")); err != nil {
		t.Fatal(err)
	}
	w.chooseDualNames(true)
	if w.keptFor(dualNamesChoicesPref, filepath.Join(dir, "film.fountain")) != dualNamesOn {
		t.Error("not kept for the file")
	}
	if err := w.renameTo("film.accolade"); err != nil {
		t.Fatal(err)
	}
	w.flushBundleWrites()
	p := filepath.Join(dir, "film.accolade")
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	info, _ := zipFile(t, data, "film.textbundle/info.json")
	if a := oursIn(t, info); a.DualNames != dualNamesOn {
		t.Errorf("info.json: %+v", a)
	}

	// another machine
	w2 := againWindow(t, w)
	scratchSettings(t)
	GetSettings().SetStringSlice(dualNamesChoicesPref, nil)
	if err := w2.LoadFile(p); err != nil {
		t.Fatal(err)
	}
	if !w2.scriptDualNames() || lexSettings.DualNames {
		t.Errorf("opened elsewhere: %q, settings %v", w2.dualNames, lexSettings.DualNames)
	}
	// on in the settings, off for the script
	lexSettings.DualNames = true
	w2.dualNames = dualNamesOff
	if w2.layoutJob().conf.DualNames {
		t.Error("the settings' DualNames over the script's off")
	}
	out := filepath.Join(t.TempDir(), "off.pdf")
	if err := exportAs(dualScript, out, "pdf", w2.layoutJob()); err != nil {
		t.Fatal(err)
	}
	if text := pdfText(t, out); strings.Count(text, "BIZIMA") != 2 {
		t.Errorf("off for the script, on in the settings:\n%s", text)
	}
}
