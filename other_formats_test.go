// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/cli"
	"github.com/LaPingvino/lexington/fountain"
)

const otherScript = `Title: The Visit

INT. HALL - DAY

Anna waits.

ANNA
Is he coming?

BRAM ^
Soon.
`

// Fade In, Trelby and KIT Scenarist files open as imports, by
// Lexington's list of what it reads; Save As writes a copy in them, the
// window staying on its own file.
func TestOtherProgramsFormats(t *testing.T) {
	dir := t.TempDir()
	script := fountain.Parse(englishScenes, strings.NewReader(otherScript))
	for _, ext := range []string{".fadein", ".osf", ".trelby", ".kitsp"} {
		if _, ok := otherFormat("film" + ext); !ok {
			t.Errorf("%s is not another program's format", ext)
		}
		if name, kind := extFormat(ext); kind != kindScreenplay || strings.HasPrefix(name, strings.ToUpper(ext[1:])) {
			t.Errorf("%s: %q, %q", ext, name, kind)
		}
		p := filepath.Join(dir, "film"+ext)
		if err := cli.Write(context.Background(), script, cli.Options{To: ext[1:], Output: p}); err != nil {
			t.Fatal(err)
		}
		w := newTestWindow(t, "")
		if err := w.LoadFile(p); err != nil {
			t.Fatalf("%s: %v", ext, err)
		}
		text := w.textEditor.Text()
		if !strings.Contains(text, "ANNA") || !strings.Contains(text, "INT. HALL - DAY") || !strings.Contains(text, "Soon.") {
			t.Errorf("%s opened as\n%s", ext, text)
		}
		if w.currentFile == p {
			t.Errorf("%s: the import is the window's file", ext)
		}
	}
	for _, ext := range []string{".fadein", ".trelby", ".kitsp"} {
		found := false
		for _, e := range saveExtensions() {
			found = found || e == ext
		}
		if !found {
			t.Errorf("Save As has no %s", ext)
		}
	}
	w := newTestWindow(t, otherScript)
	own := filepath.Join(dir, "own.fountain")
	w.currentFile = own
	copyTo := filepath.Join(dir, "copy.trelby")
	w.saveAsWith(copyTo, nil)
	if data, err := os.ReadFile(copyTo); err != nil || !strings.Contains(string(data), "#Start-Script") {
		t.Fatalf("no Trelby copy: %v %.60q", err, data)
	}
	if w.currentFile != own {
		t.Errorf("Save As a copy made %s the window's file", w.currentFile)
	}
}

// Lexington's own .lex opens and imports like the other programs'
// formats, and round-trips: exported, reopened, exported again, the
// document is the same. A malformed .lex is an error, not a script.
func TestLexOpensAndRoundTrips(t *testing.T) {
	dir := t.TempDir()
	if _, ok := otherFormat("film.lex"); !ok {
		t.Fatal(".lex is not an opening format")
	}
	if !slices.Contains(openExtensions(), ".lex") {
		t.Error("Open does not offer .lex")
	}
	if name, kind := extFormat(".lex"); kind != kindScreenplay || name == "LEX" {
		t.Errorf(".lex: %q, %q", name, kind)
	}
	if !opensAsScript("film.lex") {
		t.Error("a received .lex does not open as a script")
	}
	script := fountain.Parse(englishScenes, strings.NewReader(otherScript))
	p := filepath.Join(dir, "film.lex")
	if err := cli.Write(context.Background(), script, cli.Options{To: "lex", Output: p}); err != nil {
		t.Fatal(err)
	}
	w := newTestWindow(t, "")
	if err := w.LoadFile(p); err != nil {
		t.Fatalf("open .lex: %v", err)
	}
	text := w.textEditor.Text()
	if !strings.Contains(text, "ANNA") || !strings.Contains(text, "INT. HALL - DAY") || !strings.Contains(text, "Soon.") {
		t.Errorf(".lex opened as\n%s", text)
	}
	if w.currentFile == p {
		t.Error("the .lex import is the window's file")
	}
	// round trip: Save As a .lex copy, reopen it, same document
	copyTo := filepath.Join(dir, "copy.lex")
	w.saveAsWith(copyTo, nil)
	w2 := newTestWindow(t, "")
	if err := w2.LoadFile(copyTo); err != nil {
		t.Fatalf("reopen .lex copy: %v", err)
	}
	if w2.textEditor.Text() != text {
		t.Errorf("round trip changed the document:\n%s\n---\n%s", text, w2.textEditor.Text())
	}
	// malformed .lex: an error, the window's document untouched
	bad := filepath.Join(dir, "bad.lex")
	if err := os.WriteFile(bad, []byte("(script (scene"), 0o644); err != nil {
		t.Fatal(err)
	}
	w3 := newTestWindow(t, otherScript)
	if err := w3.LoadFile(bad); err == nil {
		t.Error("malformed .lex opened without error")
	}
	if w3.textEditor.Text() != otherScript {
		t.Errorf("malformed .lex changed the document:\n%s", w3.textEditor.Text())
	}
}
