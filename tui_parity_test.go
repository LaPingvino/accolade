// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/celtx"
	"github.com/LaPingvino/lexington/cli"
	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/production"
	"github.com/LaPingvino/lexington/versions"
)

// openedSnap is what a front end shows of a file it opened: the text,
// its kind, format and language, whether it is unsaved (an import) and
// the name Save suggests, the versions kept with it and its breakdown
// tags.
type openedSnap struct {
	text, format, lang string
	markdown, unsaved  bool
	file, suggested    string
	versions           []string
	tags               int
}

func (s openedSnap) String() string {
	return fmt.Sprintf("format %s, lang %s, markdown %v, unsaved %v, file %q, suggested %q, versions %v, tags %d",
		s.format, s.lang, s.markdown, s.unsaved, filepath.Base(s.file), s.suggested, s.versions, s.tags)
}

// snapOf is d's document as opened, with text the editor's.
func snapOf(t *testing.T, d *docFile, text string) openedSnap {
	t.Helper()
	s := openedSnap{text: text, format: d.scriptFormatKey(), lang: d.language, markdown: d.markdown,
		unsaved: d.hasChanges, file: filepath.Base(d.currentFile), suggested: d.suggestedName}
	ds, err := versions.ReadMain(d.extrasHome())
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range ds {
		s.versions = append(s.versions, v.Name+"|"+v.Kind+"|"+v.Colour)
	}
	slices.Sort(s.versions)
	if f, err := readBreakdown(d.extrasHome()); err == nil {
		s.tags = len(f.Tags)
	}
	return s
}

// openInWindow opens path in a new window, as File > Open does: a PDF
// read in the background (its OCR language asked, the guess taken).
func openInWindow(t *testing.T, path string) openedSnap {
	t.Helper()
	w, _ := newDialogTestWindow(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	holdUI(t)
	if err := w.LoadFile(path); err != nil {
		t.Fatalf("window: %v", err)
	}
	text := w.textEditor.Text()
	if strings.EqualFold(filepath.Ext(path), ".pdf") {
		if n := pdfPagesOf(path); n.scanned > 0 {
			tapDialogButton(t, w, "Read")
		}
		text = waitForText(t, w)
	}
	return snapOf(t, &w.docFile, text)
}

// openInTUI opens path in a terminal session, as accolade --tui path.
func openInTUI(t *testing.T, path string) openedSnap {
	t.Helper()
	setTestHome(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	ts, err := newTUISession(NewSettings(), path)
	if err != nil {
		t.Fatalf("terminal: %v", err)
	}
	return snapOf(t, &ts.docFile, ts.ed.Text())
}

// parityFiles are a file of every kind Accolade opens, made in dir.
func parityFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	put := func(name, content string) {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		files[name] = p
	}
	put("film.fountain", "Title: Film\n\nINT. HALL - DAY\n\nAnna waits.\n\nANNA\nIs he coming?\n")
	put("notes.md", "# Notes\n\nA *list*:\n\n- one\n- two\n")
	put("film.ru.fountain", "ИНТ. ЗАЛ - ДЕНЬ\n\nАнна ждёт.\n")
	b := filepath.Join(dir, "Script.accolade")
	os.WriteFile(b, makeZip(t, bundleItems("Script.textbundle/")), 0o644)
	files["Script.accolade"] = b

	// Final Draft: an issued revision with its mark; a lock with no sets
	text := "INT. KITCHEN - DAY\n\nMud everywhere.\n\nDry at last, and warm.\n"
	marks := make([]string, strings.Count(text, "\n")+1)
	marks[4] = "Blue"
	rev := filepath.Join(dir, "rev.fdx")
	job := exportJob{revisions: &lex.Revisions{Sets: []lex.RevisionSet{{Name: "Blue"}}}, marks: marks}
	if err := exportAs(text, rev, "fdx", job); err != nil {
		t.Fatal(err)
	}
	files["rev.fdx"] = rev
	l := &pageLock{lock: &lex.PageLock{Paper: "letter", Pages: []lex.LockedPage{{Label: "1", Words: "int kitchen day"}}},
		format: "default", pagination: "keep+widows"}
	locked := text + "\n/* Production\n" + withPageLock("", l) + "\n*/\n"
	lock := filepath.Join(dir, "lock.fdx")
	if err := exportAs(locked, lock, "fdx", exportJob{}); err != nil {
		t.Fatal(err)
	}
	files["lock.fdx"] = lock

	fdrSrc := lexingtonFDR(t)
	fdrPath := filepath.Join(dir, "Lighthouse.fdr")
	copyIn(t, fdrSrc, fdrPath)
	files["Lighthouse.fdr"] = fdrPath

	// Celtx: a screenplay with its breakdown, a stage play in its format
	cp := filepath.Join(dir, "key.celtx")
	os.WriteFile(cp, celtxProject(t, map[string]string{celtx.ManifestName: celtxTestRDF, "script-a.html": celtxTestScript}), 0o644)
	files["key.celtx"] = cp
	src := "Title: Biscuits\n\n# ACT ONE\n\n.SCENE 1\n\nA kitchen.\n\nANNA\nOne left.\n"
	var sb strings.Builder
	cw := &celtx.CeltxWriter{Kind: celtx.KindTheatre}
	if err := cw.Write(&sb, fountain.Parse(englishScenes, strings.NewReader(src))); err != nil {
		t.Fatal(err)
	}
	put("play.celtx", sb.String())

	// another program's (Trelby), an outline, a PDF with text
	tp := filepath.Join(dir, "film.trelby")
	sp := fountain.Parse(englishScenes, strings.NewReader(otherScript))
	if err := cli.Write(context.Background(), sp, cli.Options{To: "trelby", Output: tp}); err != nil {
		t.Fatal(err)
	}
	files["film.trelby"] = tp
	put("plan.opml", `<?xml version="1.0"?><opml version="2.0"><head><title>Plan</title></head><body>`+
		`<outline text="Act One"><outline text="The hall" _note="Anna waits."/></outline></body></opml>`)
	// a script with Beat's tags in its block
	body := "INT. KITCHEN - DAY\n\nA cup on the table. A truck outside.\n"
	cup, truck := strings.Index(body, "cup"), strings.Index(body, "truck")
	put("beat.fountain", body+"\n"+production.BeatMarker+` {"Text Length":`+itoaPlain(len(body))+`,"Tags":[{"range":[`+itoaPlain(cup)+`,3],"type":"prop","definition":"d1"},`+
		`{"range":[`+itoaPlain(truck)+`,5],"type":"vehicle","definition":"d2"}],"TagDefinitions":[{"type":"prop","name":"cup","id":"d1"},`+
		`{"type":"vehicle","name":"truck","id":"d2"}]} `+production.BeatEnd+"\n")

	pdf := filepath.Join(dir, "film.pdf")
	if err := exportAs("INT. A - DAY\n\nAction here.\n\nANNA\nHello.\n", pdf, "pdf", exportJob{}); err != nil {
		t.Fatal(err)
	}
	files["film.pdf"] = pdf
	return files
}

// Opening a file is one path for both front ends: every kind opens in
// the terminal as in the window, with the same text, format, language,
// versions and breakdown tags.
func TestOpenParity(t *testing.T) {
	dir := t.TempDir()
	files := parityFiles(t, dir)
	if !testing.Short() {
		if langs, _ := ocrLanguages(); len(langs) > 0 {
			files["scanned.pdf"] = "testdata/scanned-tv-episode.pdf"
		}
	}
	files["Script.highland"] = otherAppHighland(t, dir)
	if p := filepath.Join(realHome, "Projects", ".celtx-samples", "Wonderful_Wizard_of_Oz_Film.celtx"); fileExists(p) {
		files["oz.celtx"] = p
	}
	for _, name := range slices.Sorted(func(yield func(string) bool) {
		for n := range files {
			if !yield(n) {
				return
			}
		}
	}) {
		t.Run(name, func(t *testing.T) {
			// each its own copy: opening may write into it (a bundle's draft)
			own := func() string {
				p := filepath.Join(t.TempDir(), filepath.Base(files[name]))
				copyIn(t, files[name], p)
				return p
			}
			win := openInWindow(t, own())
			t.Logf("window: %s\n%.300s", win, win.text)
			term := openInTUI(t, own())
			if win.text != term.text {
				t.Errorf("text differs:\nwindow:\n%s\nterminal:\n%s", win.text, term.text)
			}
			win.text, term.text = "", ""
			if win.String() != term.String() {
				t.Errorf("\nwindow:   %s\nterminal: %s", win, term)
			}
		})
	}
}

// An import in the terminal keeps what came with it through its first
// save, as a plain file or an .accolade: its revisions' issue and its
// breakdown tags are there when the saved file is opened again.
func TestTUIImportKeptOnSave(t *testing.T) {
	dir := t.TempDir()
	files := parityFiles(t, dir)
	for _, c := range []struct{ from, to, version string }{
		{"rev.fdx", "rev.fountain", "Blue (imported)|issue|Blue"},
		{"rev.fdx", "rev.accolade", "Blue (imported)|issue|Blue"},
		{"key.celtx", "key.fountain", ""},
		{"key.celtx", "key.accolade", ""},
	} {
		t.Run(c.to, func(t *testing.T) {
			setTestHome(t)
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			settings := NewSettings()
			ts, err := newTUISession(settings, files[c.from])
			if err != nil {
				t.Fatal(err)
			}
			before := snapOf(t, &ts.docFile, ts.ed.Text())
			out := filepath.Join(t.TempDir(), c.to)
			if err := ts.saveTo(out); err != nil {
				t.Fatal(err)
			}
			again, err := newTUISession(settings, out)
			if err != nil {
				t.Fatal(err)
			}
			after := snapOf(t, &again.docFile, again.ed.Text())
			if !slices.Equal(after.versions, before.versions) || after.tags != before.tags || after.tags+len(after.versions) == 0 {
				t.Errorf("imported: %s\nsaved and opened again: %s", before, after)
			}
			if c.version != "" && !slices.Contains(after.versions, c.version) {
				t.Errorf("no %s: %v", c.version, after.versions)
			}
		})
	}
}

// Every export runs in the terminal through the window's export code: a
// script's formats and a Markdown document's, beside the file, written
// as the window's Export writes them.
func TestTUIExports(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "film.fountain")
	os.WriteFile(script, []byte("Title: Film\n\nINT. HALL - DAY\n\n= Anna arrives.\n\nAnna waits.\n\nANNA\nIs he coming?\n"), 0o644)
	m, _ := newTestTUI(t, "", "vim", 80, 24)
	ts := m.t
	if err := ts.open(script); err != nil {
		t.Fatal(err)
	}
	w, _ := newDialogTestWindow(t)
	if err := w.LoadFile(script); err != nil {
		t.Fatal(err)
	}
	ed := NewExportDialog(w)
	for _, c := range []struct{ cmd, file, format string }{
		{":export fdx<Enter>", "film.fdx", "fdx"},
		{":export html<Enter>", "film.html", "html"},
		{":export text-fountain " + filepath.Join(dir, "copy.fountain") + "<Enter>", "copy.fountain", "text-fountain"},
		{":export-outline<Enter>", "film.opml", "opml"},
		{":export pdf<Enter>", "film.pdf", ""},
		{":export-treatment docx<Enter>", "film.docx", ""},
	} {
		tuiType(m, c.cmd)
		out := filepath.Join(dir, c.file)
		got, err := os.ReadFile(out)
		if err != nil {
			t.Errorf("%s: nothing written (%s): %v", c.cmd, ts.status, err)
			continue
		}
		if !strings.Contains(ts.status, out) {
			t.Errorf("%s: says %q", c.cmd, ts.status)
		}
		if c.format == "" {
			continue
		}
		ed.formatSelect.SetSelected(exportFormatLabel(c.format))
		want := filepath.Join(t.TempDir(), c.file)
		if err := exportFile(w.textEditor.Text(), want, c.format, ed.job()); err != nil {
			t.Fatal(err)
		}
		if w, _ := os.ReadFile(want); string(w) != string(got) {
			t.Errorf("%s: the terminal's export differs from the window's:\n%s\n---\n%s", c.cmd, got, w)
		}
	}
	tuiType(m, ":export-clean<Enter>")
	if _, err := os.Stat(filepath.Join(dir, "film - clean.fountain")); err != nil {
		t.Errorf("clean copy: %v (%s)", err, ts.status)
	}

	// a Markdown document
	md := filepath.Join(dir, "CHECKLIST.md")
	os.WriteFile(md, []byte("# Checklist\n\n- one\n- *two*\n"), 0o644)
	if err := ts.open(md); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ cmd, file string }{
		{":export html<Enter>", "CHECKLIST.html"},
		{":export docx<Enter>", "CHECKLIST.docx"},
		{":export-as-pdf<Enter>", "CHECKLIST.pdf"},
	} {
		tuiType(m, c.cmd)
		if _, err := os.Stat(filepath.Join(dir, c.file)); err != nil {
			t.Errorf("%s: %v (%s)", c.cmd, err, ts.status)
		}
	}
}

// The window's commands that need no widget run in the terminal: the
// imports (a path typed), the samples, writing a section, synopsis,
// note, marker or include, the script's format and type, its statistics,
// a structure's beats, Every Section Is a Beat.
func TestTUIRunsWindowCommands(t *testing.T) {
	m, _ := newTestTUI(t, "INT. HALL - DAY\n\nAnna waits.\n", "standard", 80, 24)
	ts := m.t
	run := func(id, arg string) {
		t.Helper()
		if !cmd(id).inTUI() {
			t.Fatalf("%s does not run in the terminal", id)
		}
		if err := ts.runCommand(cmd(id), arg); err != nil {
			t.Fatalf("%s %q: %v", id, arg, err)
		}
	}
	dir := t.TempDir()
	run("write.section", "")
	run("write.synopsis", "")
	run("write.note", "")
	run("write.marker", "come back")
	inc := filepath.Join(dir, "part.fountain")
	os.WriteFile(inc, []byte("EXT. YARD - DAY\n"), 0o644)
	run("write.include", inc)
	text := ts.ed.Text()
	for _, want := range []string{"# Act One", "= What happens here", "[[]]", "{{%m: come back}}", "{{INCLUDE: " + inc + "}}"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
	ts.ed.SetCursorOffset(0)
	run("write.nextMarker", "")
	if ts.ed.CursorOffset() != strings.Index(text, "{{%m") {
		t.Errorf("Next Marker: cursor at %d", ts.ed.CursorOffset())
	}
	run("set.everySectionBeat", "")
	if !ts.everySectionBeat {
		t.Error("Every Section Is a Beat stays off")
	}
	run("format.scriptFormat", "stageplay")
	if ts.scriptFormatKey() != "stageplay" {
		t.Errorf("format %q", ts.scriptFormatKey())
	}
	run("format.scriptFormat", "default")
	run("view.statistics", "")
	if ts.shownList() == nil || len(ts.shownList().rows) < 6 {
		t.Errorf("statistics: %+v", ts.shownList())
	}
	ts.list = nil
	run("write.insertStructure", "")
	ts.listKey(tuiKey{name: "Enter"}, 10)
	if !strings.Contains(ts.ed.Text(), "# ") || !strings.Contains(ts.status, "put in") {
		t.Errorf("structure: %q", ts.status)
	}
	ts.clip = "Act One\n  The hall\n"
	run("edit.pasteStructure", "")
	if !strings.Contains(ts.ed.Text(), "The hall") {
		t.Error("the outline was not pasted")
	}
	// the page setup and the settings the exports print with
	title := ts.pageSetup().titlePage
	run("page.titlePage", "")
	if ts.pageSetup().titlePage == title {
		t.Error("Print the Title Page did not switch")
	}
	run("page.paper", "a4")
	if ts.pageSetup().paper != "a4" {
		t.Errorf("paper %q", ts.pageSetup().paper)
	}
	run("page.breaks", "")
	if ts.shownList() == nil || len(ts.shownList().rows) < 2 {
		t.Error("Page Breaks lists no choices")
	}
	ts.list = nil
	cont := ts.settings.GetBoolean(continuedsPref)
	run("set.continueds", "")
	if ts.settings.GetBoolean(continuedsPref) == cont {
		t.Error("CONTINUEDs did not switch")
	}
	run("set.revisionMarks", "all")
	if ts.settings.GetString(revisionMarksPref) != "all" {
		t.Errorf("marks since %q", ts.settings.GetString(revisionMarksPref))
	}
	run("help.online", "")
	if !strings.Contains(ts.status, "http") {
		t.Errorf("online help: %q", ts.status)
	}

	// the document's type, and back
	run("view.documentType", "markdown")
	if !ts.markdown {
		t.Error("not Markdown")
	}
	run("view.documentType", "")
	if ts.markdown {
		t.Error("not a screenplay again")
	}

	// an import, as File > Import as Markdown… gives it a path
	ts.hasChanges = false
	doc := filepath.Join(dir, "novel.html")
	os.WriteFile(doc, []byte("<h1>Novel</h1><p>It was day.</p>"), 0o644)
	run("file.import", doc)
	if !ts.markdown || !strings.Contains(ts.ed.Text(), "It was day.") || ts.suggestedName != "novel.md" {
		t.Errorf("import: markdown %v, suggested %q:\n%s", ts.markdown, ts.suggestedName, ts.ed.Text())
	}
	if slices.Contains(ts.recentFiles(), doc) { // Open would not read it as Markdown again
		t.Errorf("an imported document in Open Recent: %v", ts.recentFiles())
	}
	ts.hasChanges = false
	run("file.importPDFScreenplay", parityFiles(t, dir)["film.pdf"])
	if ts.markdown || !strings.Contains(ts.ed.Text(), "INT. A - DAY") {
		t.Errorf("PDF import:\n%s", ts.ed.Text())
	}

	// a sample
	ts.hasChanges = false
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	run("file.openSample", "")
	ts.listKey(tuiKey{name: "Enter"}, 10)
	if ts.currentFile == "" || !strings.Contains(filepath.Base(ts.currentFile), "sample") {
		t.Errorf("sample: %q (%s)", ts.currentFile, ts.status)
	}
}

// otherAppHighland is a .highland in Esperanto whose text.fountain
// another app (Highland) changed since Accolade saved it: opened, that
// change is the script and the script before it a draft.
func otherAppHighland(t *testing.T, dir string) string {
	t.Helper()
	w := draftsWindow(t)
	p := filepath.Join(dir, "Script.highland")
	os.WriteFile(p, makeZip(t, bundleItems("Script.textbundle/")), 0o644)
	if err := w.LoadFile(p); err != nil {
		t.Fatal(err)
	}
	w.setLanguage("eo")
	w.textEditor.SetText(eoScript)
	w.SaveFile()
	w.flushBundleWrites()
	data, _ := os.ReadFile(p)
	theirs := eoFountain + "\n.EKST. GARDENO - NOKTO\n\nHighland wrote this.\n"
	os.WriteFile(p, withEntry(t, data, "Script.textbundle/text.fountain", theirs), 0o644)
	return p
}

// An export follows scenes renumbered since the script was opened: the
// breakdown's tags (and the schedule's strips) take the scenes' new
// numbers before the export is laid out, in a terminal as in the window
// (exportJobOf, followNumbersIn).
func TestExportFollowsRenumberedScenes(t *testing.T) {
	holdUI(t)
	w, p := scriptWindow(t, followScript)
	w.lockSceneNumbers()
	tagNow(t, w, "revolver", 1, "Props") // the second kitchen: scene 3
	if err := w.SaveFile(); err != nil {
		t.Fatal(err)
	}
	if f := w.breakdownNow(); len(f.Tags) != 1 || f.Tags[0].Scene != "3" {
		t.Fatalf("tag %+v", f.Tags)
	}
	ts, err := newTUISession(w.settings, p)
	if err != nil {
		t.Fatal(err)
	}
	text := ts.ed.Text()
	if !strings.Contains(text, "INT. KITCHEN - NIGHT #3#") {
		t.Fatalf("not numbered:\n%s", text)
	}
	ts.ed.SetText(strings.Replace(text, "INT. KITCHEN - NIGHT #3#", "INT. KITCHEN - NIGHT #7#", 1)) // renumbered by hand
	if err := ts.exportArg("fdx"); err != nil {
		t.Fatal(err)
	}
	f, err := readBreakdown(ts.extrasHome())
	if err != nil || len(f.Tags) != 1 || f.Tags[0].Scene != "7" {
		t.Fatalf("after the export the tag is %+v (%v), not scene 7's", f.Tags, err)
	}
	fdx, _ := os.ReadFile(strings.TrimSuffix(p, filepath.Ext(p)) + ".fdx")
	if !strings.Contains(string(fdx), "revolver") {
		t.Errorf("the FDX has no tag on the revolver:\n%.400s", fdx)
	}
}
