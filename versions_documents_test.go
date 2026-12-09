// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/versions"
)

// A Markdown document has the script's versions, plain and in a bundle:
// Save Version and Record as Sent Out keep .md snapshots; a file from
// someone else imported as a version (theirs, based on the one it
// resembles), compared, its change merged into now; Continue from Here
// takes an earlier text back; Word read as a version; and every screen
// says "document", not "script".
func TestMarkdownVersionsFlow(t *testing.T) {
	for _, kind := range []string{"plain", "bundle"} {
		t.Run(kind, func(t *testing.T) {
			holdUI(t)
			w := draftsWindow(t)
			doc := "# One\n\nIt rains.\n\n# Two\n\nThe sun.\n"
			var p string
			if kind == "plain" {
				p = filepath.Join(t.TempDir(), "essay.md")
				os.WriteFile(p, []byte(doc), 0o644)
			} else {
				p = filepath.Join(t.TempDir(), "Essay.accolade")
				os.WriteFile(p, makeZip(t, []zipItem{{name: "Essay.textbundle/"}, {name: "Essay.textbundle/info.json", data: `{"version":2}`},
					{name: "Essay.textbundle/text.md", data: doc}}), 0o644)
			}
			if err := w.LoadFile(p); err != nil {
				t.Fatal(err)
			}
			if !w.markdown {
				t.Fatal("not read as Markdown")
			}
			first, _ := saveDraftNow(t, w, "First")
			if !strings.HasSuffix(first.Text, "/text.md") {
				t.Errorf("snapshot %s", first.Text)
			}
			called := false
			w.recordSentOut("To Sam", "Sam", time.Now(), func(d versions.Version, err error) {
				if err != nil || versions.KindName(d) != versions.Sent {
					t.Errorf("sent %+v %v", d, err)
				}
				called = true
			})
			waitFor(t, "sent", func() bool { return called })
			// Sam's copy, imported as a version
			theirs := filepath.Join(t.TempDir(), "sam.md")
			os.WriteFile(theirs, []byte(strings.Replace(doc, "It rains.", "It pours.", 1)), 0o644)
			was := chooseFileIn
			chooseFileIn = func(_ fyne.Window, _ []string, then func(string)) { then(theirs) }
			t.Cleanup(func() { chooseFileIn = was })
			runCmd(w, "versions.import")
			var iv *versionImport
			waitFor(t, "the dialog", func() bool {
				iv = shownImport(w)
				return iv != nil && len(iv.files) == 1
			})
			if iv.doc.on || !strings.Contains(iv.doc.intro.Text, "your document") {
				t.Errorf("a Markdown document's import: as a document %v, %q", iv.doc.on, iv.doc.intro.Text)
			}
			iv.from.SetText("Sam")
			iv.run()
			var h *versions.History
			waitFor(t, "imported", func() bool {
				h = mustHistory(t, w)
				return len(h.Versions) == 3
			})
			d := h.Versions[2]
			if !d.Received || d.Line != "sam" || len(d.Parents) != 1 || !strings.HasSuffix(d.Text, ".md") || d.Document != "" {
				t.Errorf("received %+v", d)
			}
			vv := w.versions
			if vv == nil || len(vv.rows) != 3 || vv.docRow.Visible() {
				t.Fatalf("the Versions view: %+v", vv)
			}
			vv.list.Select(slices.IndexFunc(vv.rows, func(r versions.Version) bool { return r.ID == d.ID }))
			vv.compare.OnTapped()
			waitFor(t, "compare", func() bool { return w.compare != nil && w.compare.rows != nil })
			if w.compare.to.Selected != "The document now" || !strings.Contains(w.compare.summary.Text, "section") {
				t.Errorf("Compare says %q, %q", w.compare.to.Selected, w.compare.summary.Text)
			}
			vv.merge.OnTapped()
			cv := w.compare
			waitFor(t, "the merge", func() bool { return cv != nil && cv.merge != nil && cv.merge.M != nil })
			if len(cv.merge.M.Changes) != 1 {
				t.Fatalf("changes %+v", cv.merge.M.Changes)
			}
			cv.choices[0].SetSelected(versions.ChoiceTake)
			merged := false
			w.applyMerge(cv.merge, func(err error) {
				if err != nil {
					t.Error(err)
				}
				merged = true
			})
			waitFor(t, "merged", func() bool { return merged })
			if !strings.Contains(w.textEditor.Text(), "It pours.") {
				t.Errorf("their change not taken: %q", w.textEditor.Text())
			}
			// Continue from Here: the first text back, the head on it
			done := false
			w.continueFrom(first, func(err error) {
				if err != nil {
					t.Error(err)
				}
				done = true
			})
			waitFor(t, "continued", func() bool { return done })
			if w.textEditor.Text() != doc || mustHistory(t, w).Head != first.ID {
				t.Errorf("continued: %q, head %s", w.textEditor.Text(), mustHistory(t, w).Head)
			}
			if vv.refresh(); !strings.Contains(vv.describe(first), "the document continues from here") {
				t.Errorf("the head's line: %q", vv.describe(first))
			}
			// Word read as a version
			dx := filepath.Join(t.TempDir(), "sam2.docx")
			if err := exportMarkdown(strings.Replace(doc, "The sun.", "The moon.", 1), "Essay", dx, "docx"); err != nil {
				t.Fatal(err)
			}
			if f := readReceivedFor(t, w, dx); !strings.Contains(f.Text, "The moon.") {
				t.Errorf("Word read %q", f.Text)
			}
		})
	}
}

// Documents beside the script are versions in the same history.toml,
// each its own graph: never the head, never the revision sets, never in
// drafts.json; a version is based on its own document's only; the file
// reads back as written.
func TestHistoryDocuments(t *testing.T) {
	m := memExtras{}
	white, files, _, err := versions.NewAs(m, versions.Version{Name: "White", Kind: versions.KindIssue, Colour: "White"}, []byte("INT. A - DAY\n\nA.\n"), ".fountain", nil, time.Now(), false)
	if err != nil {
		t.Fatal(err)
	}
	m.write(files)
	syn := &receivedFile{Received: versions.Received{Name: "synopsis.docx", Text: "# Synopsis\n\nA man walks.\n"}}
	got, files, err := versions.ImportReceived(m, receivedPlan{Plan: versions.Plan{From: versions.Me, Ext: versions.DocExt, DocName: "Synopsis", DocLang: "es"}, files: []*receivedFile{syn}}.plan(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	m.write(files)
	s1 := got[0]
	if s1.Document != "synopsis" || s1.Line != versions.MainLine || s1.Received || len(s1.Parents) != 0 || !strings.HasSuffix(s1.Text, ".md") {
		t.Errorf("the synopsis %+v", s1)
	}
	// someone's newer synopsis: based on the newest, on their line, received;
	// sent, it is still no revision set
	syn2 := &receivedFile{Received: versions.Received{Name: "synopsis-anna.md", Text: "# Synopsis\n\nA man runs.\n", Colour: "Blue"}}
	got, files, err = versions.ImportReceived(m, receivedPlan{Plan: versions.Plan{From: "Anna", Base: s1.ID, Ext: versions.DocExt, DocName: "synopsis"}, files: []*receivedFile{syn2}}.plan(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	m.write(files)
	s2 := got[0]
	if s2.Document != "synopsis" || !s2.Received || s2.Line != "anna" || !slices.Equal(s2.Parents, []string{s1.ID}) {
		t.Errorf("the second %+v", s2)
	}
	h, err := versions.Read(m)
	if err != nil {
		t.Fatal(err)
	}
	if h.Head != white.ID || len(h.Ordered()) != 1 || len(h.OrderedOf("synopsis")) != 2 || len(h.MainVersions()) != 1 {
		t.Errorf("head %s, script %d, synopsis %d", h.Head, len(h.Ordered()), len(h.OrderedOf("synopsis")))
	}
	if off, err := h.OfficialLine(); off != versions.MainLine || err != nil {
		t.Errorf("official %q %v", off, err)
	}
	if h.DocName("synopsis") != "Synopsis" || h.DocLanguage("synopsis") != "es" {
		t.Errorf("the document %+v", h.Documents)
	}
	if l, _ := h.LatestOf("synopsis"); l.ID != s2.ID {
		t.Errorf("latest %s", l.ID)
	}
	data := string(m[versions.HistoryName])
	for _, want := range []string{"[documents.synopsis]", `name = "Synopsis"`, `document  = "synopsis"`, `language = "es"`} {
		if !strings.Contains(data, want) {
			t.Errorf("history.toml has no %s:\n%s", want, data)
		}
	}
	if strings.Contains(string(m[versions.IndexName]), "synopsis") {
		t.Error("drafts.json (for an Accolade before 0.20) lists the synopsis as a draft")
	}
	if ds, _ := versions.ReadMain(m); len(ds) != 1 {
		t.Errorf("drafts %+v", ds)
	}
	// a document's version based on the script's, or the head on a document: refused
	bad := strings.Replace(data, `parents   = ["`+s1.ID+`"]`, `parents   = ["`+white.ID+`"]`, 1)
	if h, err := versions.Parse([]byte(bad)); err != nil || h.Check([]byte(bad), nil) == nil {
		t.Errorf("a synopsis based on the script: %v", err)
	}
	bad = strings.Replace(data, `head = "`+white.ID+`"`, `head = "`+s1.ID+`"`, 1)
	if h, err := versions.Parse([]byte(bad)); err != nil || h.Check([]byte(bad), nil) == nil {
		t.Errorf("the head on the synopsis: %v", err)
	}
	// read and written again: the same file, the documents kept
	again := h.Encode()
	h2, err := versions.Parse(again)
	if err != nil || string(h2.Encode()) != string(again) || h2.DocName("synopsis") != "Synopsis" || len(h2.OrderedOf("synopsis")) != 2 {
		t.Errorf("history.toml read and written again: %v\n%s", err, lineDiff(string(again), string(h2.Encode())))
	}
}

// A screenplay holds its synopsis and its source beside it: a Word file
// given to Import as Version is taken as a document (said so, read as
// prose), kept with versions of its own; opened, edited and saved as its
// next version; compared; a newer file imported as its next; Add a
// Document… starts there; a prose PDF is taken as a document too. The
// script's text and head never change.
func TestScreenplayDocuments(t *testing.T) {
	for _, kind := range []string{"plain", "bundle"} {
		t.Run(kind, func(t *testing.T) { screenplayDocuments(t, kind) })
	}
}

func screenplayDocuments(t *testing.T, kind string) {
	holdUI(t)
	w, p := scriptWindow(t, revScript)
	if kind == "bundle" {
		p = filepath.Join(t.TempDir(), "Hope Talks.accolade")
		os.WriteFile(p, makeZip(t, bundleItems("Hope Talks.textbundle/")), 0o644)
		if err := w.LoadFile(p); err != nil {
			t.Fatal(err)
		}
	}
	saveDraftNow(t, w, "Mine")
	head := mustHistory(t, w).Head
	script := w.textEditor.Text()
	dir := t.TempDir()
	dx := filepath.Join(dir, "synopsis.docx")
	if err := exportMarkdown("# Hope Talks\n\nA girl talks to the rain.\n", "Synopsis", dx, "docx"); err != nil {
		t.Fatal(err)
	}
	pick := dx
	was := chooseFileIn
	var offered []string
	chooseFileIn = func(_ fyne.Window, exts []string, then func(string)) { offered = exts; then(pick) }
	t.Cleanup(func() { chooseFileIn = was })
	runCmd(w, "versions.import")
	if !slices.Contains(offered, ".docx") || !slices.Contains(offered, ".fdx") {
		t.Errorf("a screenplay's Import as Version offers %v", offered)
	}
	var iv *versionImport
	waitFor(t, "the dialog", func() bool {
		iv = shownImport(w)
		return iv != nil && len(iv.files) == 1 && iv.busy == 0
	})
	if !iv.doc.on || !iv.rr.markdown || !strings.Contains(iv.list.Text, "Read as a document") ||
		!strings.Contains(iv.note.Text, "can only be a document") || !iv.doc.nameRow.Visible() {
		t.Errorf("a Word file in a screenplay's import: document %v, list %q, note %q", iv.doc.on, iv.list.Text, iv.note.Text)
	}
	if !strings.Contains(iv.doc.intro.Text, "never as a screenplay") {
		t.Errorf("intro %q", iv.doc.intro.Text)
	}
	iv.run()
	var h *versions.History
	waitFor(t, "imported", func() bool {
		h = mustHistory(t, w)
		return len(h.Versions) == 2
	})
	s1 := h.Versions[1]
	if s1.Document != "synopsis" || h.DocName("synopsis") != "Synopsis" || s1.Received || !strings.HasSuffix(s1.Text, ".md") {
		t.Errorf("the synopsis %+v", s1)
	}
	if h.Head != head || w.textEditor.Text() != script {
		t.Error("the script changed with its synopsis")
	}
	vv := w.versions
	if vv == nil || vv.doc != "synopsis" || !vv.docRow.Visible() || len(vv.rows) != 1 || vv.continueBtn.Visible() || vv.save.Visible() {
		t.Fatalf("the Versions view on the synopsis: %+v", vv)
	}
	// opened: edited, saved as its next version
	vv.list.Select(0)
	vv.open.OnTapped()
	if w.versionText == nil || w.mid.shown != "version" {
		t.Fatal("the synopsis is not open")
	}
	save := findButton(w.versionText.box, "Save as New Version")
	if save == nil || !save.Disabled() {
		t.Fatal("no Save as New Version, or it is on before an edit")
	}
	ed := w.versionText.ed
	ed.SetText(strings.Replace(ed.Text(), "talks to", "sings to", 1))
	ed.OnChanged(ed.Text())
	// closed with its edits not kept (Close, the tab's ×, the menu): asked first, kept open
	w.closeMiddle("version")
	if !w.mid.has("version") || !dialogShows(w, "not kept as a new version") {
		t.Fatal("the edits were let go of without asking")
	}
	ov := w.fyneWindow.Canvas().Overlays()
	ov.Remove(ov.Top())
	save.OnTapped()
	waitFor(t, "saved", func() bool { return len(mustHistory(t, w).OrderedOf("synopsis")) == 2 })
	h = mustHistory(t, w)
	s2, _ := h.LatestOf("synopsis")
	if !slices.Equal(s2.Parents, []string{s1.ID}) || h.Head != head {
		t.Errorf("the edit %+v, head %s", s2, h.Head)
	}
	if data, _ := w.extrasHome().ReadExtra(s2.Text); !strings.Contains(string(data), "sings to") {
		t.Errorf("the edit's text %q", data)
	}
	// recorded as sent out (a synopsis to a producer): sent, never a revision set
	off, _ := h.OfficialLine()
	w.askDocumentSentOut(s2, "x", nil)
	if !dialogShows(w, "never one of the script's revision sets") {
		t.Error("no Record as Sent Out for a document")
	}
	ov.Remove(ov.Top())
	var sent versions.Version
	w.saveDocumentVersion(s2, "# Hope Talks\n\nA girl sings to the rain.\n", versions.Version{Name: "To Anna", Kind: versions.KindIssue, To: "Anna", Issued: "2026-12-06"},
		func(d versions.Version, err error) {
			if err != nil {
				t.Error(err)
			}
			sent = d
		})
	waitFor(t, "sent", func() bool { return sent.ID != "" })
	h = mustHistory(t, w)
	if o, err := h.OfficialLine(); versions.KindName(sent) != versions.Sent || sent.Document != "synopsis" || o != off || err != nil || len(readIssuesOf(t, w)) != 0 {
		t.Errorf("sent %+v, official %q (was %q) %v", sent, o, off, err)
	}
	if w.versions.refresh(); strings.Contains(w.versions.title(sent), "★") {
		t.Error("a document's sent version is starred as a revision set")
	}
	s2 = sent // the newest now
	// compared: its two versions, as prose
	w.compareDocument("synopsis", s1.ID, "")
	waitFor(t, "compare", func() bool { return w.compare != nil && w.compare.doc == "synopsis" && w.compare.rows != nil })
	if len(w.compare.ids) != 3 || !strings.Contains(w.compare.summary.Text, "1 section") {
		t.Errorf("the synopsis compared: %v, %q", w.compare.ids, w.compare.summary.Text)
	}
	// a newer file, imported as its next version from the view
	newer := filepath.Join(dir, "synopsis-v3.md")
	os.WriteFile(newer, []byte("# Hope Talks\n\nA girl sings to the sea.\n"), 0o644)
	pick = newer
	w.versions.imp.OnTapped()
	waitFor(t, "the dialog", func() bool {
		iv = shownImport(w)
		return iv != nil && len(iv.files) == 1 && iv.busy == 0
	})
	if !iv.doc.on || iv.doc.name() != "Synopsis" || iv.basedOn.SelectedIndex() != 1 || iv.bases[0].ID != s2.ID {
		t.Errorf("Import a New Version…: document %v %q, based on %d", iv.doc.on, iv.doc.name(), iv.basedOn.SelectedIndex())
	}
	iv.run()
	waitFor(t, "imported", func() bool { return len(mustHistory(t, w).OrderedOf("synopsis")) == 4 })
	s3, _ := mustHistory(t, w).LatestOf("synopsis")
	if !slices.Equal(s3.Parents, []string{s2.ID}) {
		t.Errorf("the third %+v", s3)
	}
	if data, _ := w.extrasHome().ReadExtra(s3.Text); string(data) != "# Hope Talks\n\nA girl sings to the sea.\n" {
		t.Errorf("the Markdown file kept as %q", data)
	}
	// Add a Document…: a source, as a prose PDF
	pdf := filepath.Join(dir, "fuente.pdf")
	book, err := os.ReadFile("testdata/adapt-bench/christmas-carol-de/source.md") // a book: enough to tell it by
	if err != nil {
		t.Fatal(err)
	}
	if err := exportMarkdown(string(book[:30000]), "Quelle", pdf, "pdf"); err != nil {
		t.Fatal(err)
	}
	pick = pdf
	runCmd(w, "versions.addDocument")
	waitFor(t, "the dialog", func() bool {
		iv = shownImport(w)
		return iv != nil && len(iv.files) == 1 && iv.busy == 0
	})
	if !iv.doc.on || !strings.Contains(iv.files[0].Text, "Marley war tot") {
		t.Fatalf("Add a Document… read %v %+v", iv.doc.on, iv.files)
	}
	iv.doc.names.SetText("Source")
	iv.run()
	waitFor(t, "imported", func() bool { return len(mustHistory(t, w).OrderedOf("source")) == 1 })
	if w.versions.doc != "source" || len(w.versions.docIDs) != 3 {
		t.Errorf("the view on %q of %v", w.versions.doc, w.versions.docIDs)
	}
	// a prose PDF given to Import as Version is a document by itself
	runCmd(w, "versions.import")
	waitFor(t, "the dialog", func() bool {
		iv = shownImport(w)
		return iv != nil && len(iv.files) == 1 && iv.busy == 0
	})
	if !iv.doc.on || !strings.Contains(iv.note.Text, "reads as prose") {
		t.Errorf("a prose PDF: document %v, note %q", iv.doc.on, iv.note.Text)
	}
	// chosen back as the script's: read as a screenplay again
	iv.doc.as.SetSelected(iv.doc.as.Options[0])
	waitFor(t, "read again", func() bool { return iv.busy == 0 && len(iv.files) == 1 })
	if iv.doc.on || iv.rr.markdown || !strings.Contains(iv.list.Text, "Read as a screenplay") {
		t.Errorf("chosen as the script's: document %v, %q", iv.doc.on, iv.list.Text)
	}
	if len(iv.bases) != 1 || iv.bases[0].Document != "" || len(iv.basedOn.Options) != 2 {
		t.Errorf("Based on, back as the script's: %+v %v", iv.bases, iv.basedOn.Options)
	}
	iv.d.Hide()
	w.importing = nil
	h = mustHistory(t, w)
	if h.Head != head || w.textEditor.Text() != script || len(h.Ordered()) != 1 {
		t.Errorf("the script's versions after its documents: head %s, %d", h.Head, len(h.Ordered()))
	}
	// Compare offers the documents beside the script
	w.compareDrafts()
	waitFor(t, "compare", func() bool { return w.compare != nil && w.compare.doc == "" })
	if !slices.Contains(w.compare.what.Options, "Synopsis") || !slices.Contains(w.compare.what.Options, "Source") {
		t.Errorf("Compare: %v", w.compare.what.Options)
	}
	if kind == "bundle" { // the .accolade opened again: the documents are in it
		w.flushBundleWrites()
		w2 := againWindow(t, w)
		if err := w2.LoadFile(p); err != nil {
			t.Fatal(err)
		}
		h2 := mustHistory(t, w2)
		if len(h2.OrderedOf("synopsis")) != 4 || len(h2.OrderedOf("source")) != 1 || h2.DocName("source") != "Source" {
			t.Errorf("reopened: %+v", h2.Documents)
		}
	}
}

// A document kept before any version of the script: Save Version and
// Record as Sent Out are the script's still, never based on it.
func TestDocumentBeforeScriptVersions(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	w.settings.SetString(revisionStylePref, styleFlexible)
	t.Cleanup(func() { w.settings.SetString(revisionStylePref, styleRigid) })
	var files []lb.File
	w.writeHistoryFiles(func(r versions.Reader) ([]lb.File, error) {
		_, fs, err := versions.ImportReceived(r, receivedPlan{Plan: versions.Plan{From: versions.Me, Ext: versions.DocExt, DocName: "Synopsis"}, files: []*receivedFile{{Received: versions.Received{Name: "synopsis.md", Text: "# S\n\nA.\n"}}}}.plan(), time.Now())
		files = fs
		return fs, err
	}, func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	})
	if len(files) == 0 {
		t.Fatal("no synopsis kept")
	}
	d, _ := saveDraftNow(t, w, "Mine")
	if len(d.Parents) != 0 || d.Document != "" {
		t.Errorf("the script's first version %+v", d)
	}
	called := false
	w.recordSentOut("White", "Anna", time.Now(), func(d versions.Version, err error) {
		if err != nil {
			t.Fatal(err)
		}
		called = true
	})
	waitFor(t, "sent", func() bool { return called })
	h := mustHistory(t, w)
	if len(h.Ordered()) != 2 || h.Head == "" || h.Versions[0].Document != "synopsis" {
		t.Errorf("versions.History %+v", h.Versions)
	}
}

// The adaptation's source lock is a version of the script, as before: in
// the script's list, compared with the adaptation's Source, even beside
// a document named Source.
func TestSourceLockBesideDocuments(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	story := filepath.Join(t.TempDir(), "novel.md")
	os.WriteFile(story, []byte("# Novel\n\nNight.\n"), 0o644)
	if err := w.useSource(story); err != nil {
		t.Fatal(err)
	}
	locked := false
	w.lockSource(false, func(ok bool) { locked = ok })
	waitFor(t, "locked", func() bool { return locked })
	w.writeHistoryFiles(func(r versions.Reader) ([]lb.File, error) {
		_, fs, err := versions.ImportReceived(r, receivedPlan{Plan: versions.Plan{From: versions.Me, Ext: versions.DocExt, DocName: "Source"}, files: []*receivedFile{{Received: versions.Received{Name: "fuente.md", Text: "# Fuente\n\nNoche.\n"}}}}.plan(), time.Now())
		return fs, err
	}, nil)
	h := mustHistory(t, w)
	ms := h.Ordered()
	if len(ms) != 1 || ms[0].Kind != versions.KindSource || ms[0].Source == "" || h.Head != ms[0].ID || len(h.OrderedOf("source")) != 1 {
		t.Fatalf("the lock %+v, head %s", ms, h.Head)
	}
	w.compareStage(ms[0])
	waitFor(t, "compare", func() bool { return w.compare != nil && w.compare.rows != nil })
	cv := w.compare
	if i := cv.what.SelectedIndex(); cv.what.Selected != "Source" || cv.whatDocs[i] != "" || !slices.Contains(cv.what.Options, "Source · Document") {
		t.Errorf("Compare: %q of %v", cv.what.Selected, cv.what.Options)
	}
}

// readIssuesOf are the window's revision sets.
func readIssuesOf(t *testing.T, w *MainWindow) []versions.Version {
	t.Helper()
	is, err := versions.ReadIssues(w.extrasHome())
	if err != nil {
		t.Fatal(err)
	}
	return is
}

// The version filter works over a document's versions too: the Versions
// view on the document, Compare's From and To on its versions.
func TestFilterOverDocumentVersions(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	for i := range 10 {
		w.writeHistoryFiles(func(r versions.Reader) ([]lb.File, error) {
			f := &receivedFile{Received: versions.Received{Name: fmt.Sprintf("draft%d.md", i), Text: fmt.Sprintf("# S\n\nTake %d.\n", i)}}
			if i == 7 {
				f.Name = "for-the-festival.md"
			}
			_, fs, err := versions.ImportReceived(r, receivedPlan{Plan: versions.Plan{From: versions.Me, Ext: versions.DocExt, DocName: "Synopsis"}, files: []*receivedFile{f}}.plan(), time.Now())
			return fs, err
		}, nil)
	}
	w.showVersionsOf("synopsis")
	waitFor(t, "the view", func() bool { return w.versions != nil && len(w.versions.rows) == 10 })
	vv := w.versions
	if !vv.filterOn() {
		t.Fatal("no filter over ten versions of the synopsis")
	}
	vv.filter.field.SetText("festival")
	if len(vv.filter.shown) != 1 || vv.rows[vv.filter.shown[0]].Name != "for-the-festival" {
		t.Errorf("filtered %v", vv.filter.shown)
	}
	w.compareDocument("synopsis", "", "")
	waitFor(t, "compare", func() bool { return w.compare != nil && w.compare.doc == "synopsis" })
	cv := w.compare
	at := slices.IndexFunc(cv.ids, func(id string) bool { return strings.Contains(id, "festival") })
	if !cv.from.filtered() || at < 0 || !strings.Contains(cv.haystack(at), "for-the-festival") {
		t.Errorf("Compare's From over the synopsis: filtered %v, %v", cv.from.filtered(), cv.ids)
	}
}
