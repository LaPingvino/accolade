// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/versions"
	"github.com/gdamore/tcell/v2"
)

// renameState is what a rename leaves: the folder's files, the script's
// text on disk, its language, the settings a rename changes (the folder,
// Accolade's data folder and the kept copies' stamps made alike; the
// entries of this folder's scripts only), the
// drafts found.
func renameState(t *testing.T, d *docFile, dir string) string {
	t.Helper()
	stamp := regexp.MustCompile(`-[0-9a-z]{8,}\b|/[0-9a-z]{10,}/`)
	norm := func(s string) string {
		s = strings.ReplaceAll(s, dir, "DIR")
		if x := os.Getenv("XDG_DATA_HOME"); x != "" {
			s = strings.ReplaceAll(s, x, "DATA")
		}
		// one separator on every system: Windows' DIR\film.fountain is DIR/film.fountain
		return stamp.ReplaceAllString(filepath.ToSlash(s), "-STAMP")
	}
	out := []string{"files: " + visible(t, dir), "file: " + norm(d.currentFile), "language: " + d.language}
	if d.currentFile != "" && d.bundle == nil {
		data, _ := os.ReadFile(d.currentFile)
		out = append(out, "text: "+string(data))
	}
	for _, k := range journalKeys {
		var es []string
		for _, e := range d.settings.GetStringSlice(k) {
			if strings.Contains(e, dir) { // this script's: the others are other tests'
				es = append(es, norm(e))
			}
		}
		out = append(out, k+": "+strings.Join(es, " | "))
	}
	h, _ := versions.Read(d.extrasHome())
	n := 0
	if h != nil {
		n = len(h.Ordered())
	}
	out = append(out, "drafts: "+strconv.Itoa(n))
	return strings.Join(out, "\n")
}

// File > Rename… in the window's rename editor and in the terminal's
// form: the same files after (the source beside and the drafts' folder
// following), the same remembered settings and recent files; Undo Rename
// in the terminal puts it all back.
func TestFileRenameBothFrontEnds(t *testing.T) {
	w, p := relocWindow(t)
	dir := filepath.Dir(p)
	w.renameScript()
	w.renameAsked.base.SetText("film")
	w.renameAsked.confirm()
	w.flushBundleWrites()
	want := renameState(t, &w.docFile, dir)
	if !strings.Contains(want, "files: film.fountain film.md film.production") {
		t.Fatalf("the window's rename:\n%s", want)
	}

	w2, p2 := relocWindow(t)
	dir2 := filepath.Dir(p2)
	before := renameState(t, &w2.docFile, dir2)
	m, ts := tuiOn(t, w2.settings, p2)
	tuiType(m, "<Esc>rename-file<Enter>")
	if ts.shownList() == nil || ts.shownList().title != "Rename Script" {
		t.Fatalf("no form: %+v (%s)", ts.shownList(), ts.status)
	}
	if !onScreen(m.s.(tcell.SimulationScreen), "Becomes: story.fountain") {
		t.Error("the form does not say what it becomes")
	}
	tuiType(m, "<Enter><C-u>film<Enter>")
	if !onScreen(m.s.(tcell.SimulationScreen), "Becomes: film.fountain") {
		t.Error("what it becomes does not follow the name typed")
	}
	tuiType(m, "<C-s>")
	if got := renameState(t, &ts.docFile, dir2); got != want {
		t.Errorf("the terminal's rename:\n%s\nthe window's:\n%s", got, want)
	}
	if !strings.Contains(ts.status, "Renamed story.fountain to film.fountain") {
		t.Errorf("status %q", ts.status)
	}
	if r := ts.sourceRef(); r.Origin != sourceBeside || filepath.Base(r.Path) != "film.md" {
		t.Errorf("source %+v", r)
	}
	if !ts.cmdEnv().renamed {
		t.Fatal("the terminal cannot give Undo Rename")
	}
	tuiType(m, "<Esc>undo-rename<Enter>")
	if got := renameState(t, &ts.docFile, dir2); got != before {
		t.Errorf("after Undo Rename:\n%s\nbefore:\n%s", got, before)
	}
	if ts.cmdEnv().renamed || !strings.Contains(ts.status, "taken back") {
		t.Errorf("after Undo Rename: %q", ts.status)
	}
}

// The language in the name (film.eo.fountain), typed in full in the form
// and given to :rename-file: as the window's rename editor does it.
func TestFileRenameLanguageBothFrontEnds(t *testing.T) {
	w, p := relocWindow(t)
	w.renameScript()
	w.renameAsked.base.SetText("film.eo.fountain")
	w.renameAsked.confirm()
	w.flushBundleWrites()
	want := renameState(t, &w.docFile, filepath.Dir(p))
	if !strings.Contains(want, "file: DIR/film.eo.fountain") || w.language != "eo" {
		t.Fatalf("the window's rename:\n%s", want)
	}

	w2, p2 := relocWindow(t)
	m, ts := tuiOn(t, w2.settings, p2)
	tuiType(m, "<Esc>rename-file<Enter><Enter><C-u>film.eo.fountain<Enter><C-s>")
	if got := renameState(t, &ts.docFile, filepath.Dir(p2)); got != want {
		t.Errorf("the terminal's form:\n%s\nthe window's:\n%s", got, want)
	}

	w3, p3 := relocWindow(t)
	m, ts = tuiOn(t, w3.settings, p3)
	tuiType(m, "<Esc>rename-file film.eo.fountain<Enter>")
	if got := renameState(t, &ts.docFile, filepath.Dir(p3)); got != want {
		t.Errorf(":rename-file (%s):\n%s\nthe window's:\n%s", ts.status, got, want)
	}
}

// A bundle renamed as another of its kind, in both: the bundle and its
// drafts under the new name, nothing else left.
func TestFileRenameBundleBothFrontEnds(t *testing.T) {
	setup := func() (*MainWindow, string) {
		w, p := relocWindow(t)
		if err := w.renameTo("film.accolade"); err != nil {
			t.Fatal(err)
		}
		w.flushBundleWrites()
		w.dropRenameUndo()
		return w, filepath.Join(filepath.Dir(p), "film.accolade")
	}
	w, p := setup()
	if err := w.renameTo("other.accolade"); err != nil {
		t.Fatal(err)
	}
	w.flushBundleWrites()
	want := renameState(t, &w.docFile, filepath.Dir(p))
	if !strings.Contains(want, "files: other.accolade\n") || !strings.Contains(want, "drafts: 1") {
		t.Fatalf("the window's rename:\n%s", want)
	}

	w2, p2 := setup()
	m, ts := tuiOn(t, w2.settings, p2)
	tuiType(m, "<Esc>rename-file other<Enter>")
	if got := renameState(t, &ts.docFile, filepath.Dir(p2)); got != want {
		t.Errorf("the terminal's (%s):\n%s\nthe window's:\n%s", ts.status, got, want)
	}
	tuiType(m, "<Esc>undo-rename<Enter>")
	if got := visible(t, filepath.Dir(p2)); got != "film.accolade" || ts.currentFile != p2 {
		t.Errorf("after Undo Rename: %s, %s (%s)", got, ts.currentFile, ts.status)
	}
}

// An unsaved script: only the name it will be saved by, in both.
func TestFileRenameUnsavedBothFrontEnds(t *testing.T) {
	w := draftsWindow(t)
	if err := w.renameTo("draft.fountain"); err != nil {
		t.Fatal(err)
	}
	m, ts := tuiOn(t, w.settings, "")
	tuiType(m, "<Esc>rename-file draft<Enter>")
	if ts.currentFile != "" || ts.suggestedName != w.suggestedName || ts.suggestedName != "draft.fountain" {
		t.Errorf("the terminal's %q (%q), the window's %q", ts.suggestedName, ts.currentFile, w.suggestedName)
	}
	if !strings.Contains(ts.status, "draft.fountain") {
		t.Errorf("status %q", ts.status)
	}
}

// A script whose drafts and source Accolade keeps (no folder or file
// beside it): their memories follow the new name alike in both.
func TestFileRenameKeptBothFrontEnds(t *testing.T) {
	setup := func() (*MainWindow, string) {
		w := draftsWindow(t)
		dir := t.TempDir()
		p := filepath.Join(dir, "story.fountain")
		os.WriteFile(p, []byte(bundleScript), 0o644)
		if err := w.LoadFile(p); err != nil {
			t.Fatal(err)
		}
		saveDraftNow(t, w, "One")
		src := filepath.Join(t.TempDir(), "novel.md")
		os.WriteFile(src, []byte(sourceStory), 0o644)
		if err := w.useSource(src); err != nil {
			t.Fatal(err)
		}
		if w.extrasHome().kind != extrasKept || w.sourceRef().Origin != sourceKept {
			t.Fatalf("drafts %+v, source %+v", w.extrasHome(), w.sourceRef())
		}
		return w, p
	}
	w, p := setup()
	if err := w.renameTo("film.fountain"); err != nil {
		t.Fatal(err)
	}
	want := renameState(t, &w.docFile, filepath.Dir(p))
	if !strings.Contains(want, "production-files: DIR/film.fountain") || !strings.Contains(want, "source-files: DIR/film.fountain") {
		t.Fatalf("the window's rename:\n%s", want)
	}

	w2, p2 := setup()
	m, ts := tuiOn(t, w2.settings, p2)
	tuiType(m, "<Esc>rename-file film<Enter>")
	if got := renameState(t, &ts.docFile, filepath.Dir(p2)); got != want {
		t.Errorf("the terminal's (%s):\n%s\nthe window's:\n%s", ts.status, got, want)
	}
	if ts.sourceRef().Origin != sourceKept {
		t.Errorf("source %+v", ts.sourceRef())
	}
}

// A bundle renamed to a plain file in both: its drafts and source kept
// by Accolade alike, the bundle gone.
func TestFileRenameOutOfBundleBothFrontEnds(t *testing.T) {
	setup := func() (*MainWindow, string) {
		w, p := relocWindow(t)
		if err := w.renameTo("film.accolade"); err != nil {
			t.Fatal(err)
		}
		w.flushBundleWrites()
		w.dropRenameUndo()
		return w, filepath.Join(filepath.Dir(p), "film.accolade")
	}
	w, p := setup()
	if err := w.renameTo("film.fountain"); err != nil {
		t.Fatal(err)
	}
	w.flushBundleWrites()
	want := renameState(t, &w.docFile, filepath.Dir(p))
	if !strings.Contains(want, "files: film.fountain\n") || !strings.Contains(want, "drafts: 1") {
		t.Fatalf("the window's rename:\n%s", want)
	}

	w2, p2 := setup()
	m, ts := tuiOn(t, w2.settings, p2)
	tuiType(m, "<Esc>rename-file film.fountain<Enter>")
	if got := renameState(t, &ts.docFile, filepath.Dir(p2)); got != want {
		t.Errorf("the terminal's (%s):\n%s\nthe window's:\n%s", ts.status, got, want)
	}
	if ts.bundle != nil || ts.sourceRef().Origin != sourceKept {
		t.Errorf("bundle %v, source %+v", ts.bundle, ts.sourceRef())
	}
	tuiType(m, "<Esc>undo-rename<Enter>")
	if got := visible(t, filepath.Dir(p2)); got != "film.accolade" || ts.bundle == nil {
		t.Errorf("after Undo Rename: %s (%s)", got, ts.status)
	}
}

// A plain script renamed into a bundle in the terminal: its source and
// drafts carried in, as the window carries them.
func TestFileRenameIntoBundleTUI(t *testing.T) {
	w, p := relocWindow(t)
	m, ts := tuiOn(t, w.settings, p)
	tuiType(m, "<Esc>rename-file film.accolade<Enter>")
	dir := filepath.Dir(p)
	if got := visible(t, dir); got != "film.accolade" {
		t.Fatalf("after the rename: %s (%s)", got, ts.status)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "film.accolade"))
	if src, ok := zipFile(t, data, "film.textbundle/assets/source.md"); !ok || src != sourceStory {
		t.Errorf("source in the bundle: %v %q", ok, src)
	}
	if h, _ := versions.Read(ts.extrasHome()); h == nil || len(h.Ordered()) != 1 || ts.extrasHome().kind != extrasBundle {
		t.Errorf("drafts %+v", ts.extrasHome())
	}
	tuiType(m, "<Esc>undo-rename<Enter>")
	if got := visible(t, dir); got != "story.fountain story.md story.production" || ts.bundle != nil {
		t.Errorf("after Undo Rename: %s", got)
	}
}
