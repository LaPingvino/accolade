// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/overlay"
	"github.com/LaPingvino/lexington/versions"

	"github.com/LaPingvino/lexington/lex"
)

// memExtras is a store in memory.
type memExtras map[string][]byte

func (m memExtras) ReadExtra(rel string) ([]byte, error) {
	if d, ok := m[rel]; ok {
		return d, nil
	}
	return nil, fs.ErrNotExist
}

func (m memExtras) write(files []lb.File) {
	for _, f := range files {
		m[f.Name] = f.Data
	}
}

// longRevScript is revScript with enough scenes for several pages.
func longRevScript() string {
	var b strings.Builder
	b.WriteString(revScript)
	for i := 1; i <= 30; i++ {
		b.WriteString("\nEXT. FIELD " + strings.Repeat("I", i%5+1) + " - DAY\n\nThe wind moves the grass, row after row, as far as the eye can see.\n")
	}
	return b.String()
}

// revisedPDFs are the PDFs of a script as it went out White, Blue and
// Pink, printed with their revision marks (the header with the set's
// name and date on a changed page, * on a changed line): what a
// production office sends.
func revisedPDFs(t *testing.T) (dir string, white, blue, pink string) {
	t.Helper()
	w, _ := scriptWindow(t, longRevScript())
	dir = t.TempDir()
	export := func(name string) string {
		p := filepath.Join(dir, name)
		job := w.withRevisions(w.layoutJob(), w.textEditor.Text(), false, false)
		if err := exportAs(w.textEditor.Text(), p, "pdf", job); err != nil {
			t.Fatal(err)
		}
		return p
	}
	issueNow(t, w, "White", time.Date(2026, 11, 2, 0, 0, 0, 0, time.Local))
	white = export("film-white.pdf")
	replaceText(t, w, "Dry at last.", "Dry at last, and warm.")
	issueNow(t, w, "Blue", time.Date(2026, 11, 20, 0, 0, 0, 0, time.Local))
	blue = export("film-blue.pdf")
	replaceText(t, w, "Mud everywhere.", "Mud everywhere, and a dog.")
	issueNow(t, w, "Pink", time.Date(2026, 11, 25, 0, 0, 0, 0, time.Local))
	pink = export("film-pink.pdf")
	return dir, white, blue, pink
}

// readReceivedFor reads a received file as the window would.
func readReceivedFor(t *testing.T, w *MainWindow, path string) *receivedFile {
	t.Helper()
	rr := w.receivedReaderOf()
	rr.outside = w.readOutside
	f, err := rr.read(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// A series of revised PDFs rebuilds the history: in the order of their
// sets whatever order they come in, named and dated from their pages'
// headers (White guessed for the first, which names none), each based
// on the one before, on the sender's line, their marks kept; with
// nothing sent on our side their line is the official one, and the
// margin's colours are theirs. The script's text and head stay.
func TestImportRevisedPDFSeries(t *testing.T) {
	holdUI(t)
	dir, white, blue, pink := revisedPDFs(t)
	w, _ := scriptWindow(t, longRevScript())
	before := w.textEditor.Text()
	var fs []*receivedFile
	for _, p := range []string{pink, white, blue} { // as a folder may list them
		fs = append(fs, readReceivedFor(t, w, p))
	}
	orderReceived(fs, w.revisionOrder())
	var names []string
	for _, f := range fs {
		names = append(names, f.Title())
	}
	if !slices.Equal(names, []string{"White", "Blue", "Pink"}) || !fs[0].guessed {
		t.Fatalf("ordered %q (White guessed %v)", names, fs[0].guessed)
	}
	if got := fs[1].Date.Format("2006-01-02"); got != "2026-11-20" {
		t.Errorf("Blue's date read %s", got)
	}
	if len(fs[1].Marks) == 0 || !slices.ContainsFunc(fs[1].Marks, func(m versions.Mark) bool { return strings.Contains(m.Text, "and warm") }) {
		t.Errorf("Blue's marks: %+v", fs[1].Marks)
	}
	// the folder gives the same three
	if got := importableIn(dir, importVersionExtensions(false)); len(got) != 3 {
		t.Errorf("the folder's files: %q", got)
	}
	p := receivedPlan{Plan: versions.Plan{From: "Production office", Ext: ".fountain"}, files: fs}
	var got []versions.Version
	var err error
	done := false
	w.writeHistoryFiles(func(r versions.Reader) ([]lb.File, error) {
		var files []lb.File
		got, files, err = versions.ImportReceived(r, p.plan(), time.Now())
		return files, err
	}, func(e error) { err, done = e, true })
	waitFor(t, "imported", func() bool { return done })
	if err != nil {
		t.Fatal(err)
	}
	h, err := versions.Read(w.extrasHome())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || len(h.Versions) != 3 {
		t.Fatalf("%d versions imported, %d in the history", len(got), len(h.Versions))
	}
	for i, d := range h.Versions {
		if !d.Received || d.From != "Production office" || d.Line != h.Versions[0].Line || d.Line == versions.MainLine || d.Colour != names[i] {
			t.Errorf("version %d: %+v", i, d)
		}
		if i > 0 && !slices.Equal(d.Parents, []string{h.Versions[i-1].ID}) {
			t.Errorf("%s based on %v", d.Name, d.Parents)
		}
	}
	if h.Versions[1].Marks == "" || h.Versions[1].Issued != "2026-11-20" {
		t.Errorf("Blue kept without its marks or date: %+v", h.Versions[1])
	}
	if off, _ := h.OfficialLine(); off != h.Versions[0].Line {
		t.Errorf("official %q, not theirs", off)
	}
	if h.Head != "" || w.textEditor.Text() != before {
		t.Errorf("the head %q or the text changed", h.Head)
	}
	// history.toml says it, and reads back the same
	data, _ := w.extrasHome().ReadExtra(versions.HistoryName)
	if !strings.Contains(string(data), `kind      = "received"`) || !strings.Contains(string(data), `marks     = "assets/drafts/`) {
		t.Errorf("history.toml:\n%s", data)
	}
	// the revision sets are theirs, in order
	c, err := w.revisionChainNow()
	if err != nil || len(c.issues) != 3 || c.issues[2].set.Name != "Pink" {
		t.Fatalf("chain %v %v", c, err)
	}
	if next := c.nextSet(time.Now()).Name; next != "Yellow" {
		t.Errorf("the next set is %s", next)
	}
}

// One version from someone else, when ours went out already: on their
// line (not official unless chosen), based on the version of ours it
// resembles, our head and text left alone; Merge into Now… takes its
// changes in, the merge based on both.
func TestImportVersionAndMerge(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	issueNow(t, w, "White", time.Date(2026, 11, 2, 0, 0, 0, 0, time.Local))
	saveDraftNow(t, w, "Mine after White")
	theirs := strings.Replace(w.textEditor.Text(), "It never stops.", "It never, ever stops.", 1)
	p := filepath.Join(t.TempDir(), "anna-notes.fountain")
	os.WriteFile(p, []byte(theirs), 0o644)
	was := chooseFileIn
	chooseFileIn = func(_ fyne.Window, _ []string, then func(string)) { then(p) }
	t.Cleanup(func() { chooseFileIn = was })
	runCmd(w, "versions.import")
	var iv *versionImport
	waitFor(t, "the dialog", func() bool {
		iv = shownImport(w)
		return iv != nil && len(iv.files) == 1
	})
	if !iv.off.Hidden || iv.basedOn.SelectedIndex() == 0 { // no colour: no official line to choose
		t.Errorf("official choice hidden %v, base %q", iv.off.Hidden, iv.basedOn.Selected)
	}
	iv.from.SetText("Anna (producer)")
	head := mustHistory(t, w).Head
	iv.run()
	var h *versions.History
	waitFor(t, "imported", func() bool {
		h = mustHistory(t, w)
		return len(h.Versions) == 3
	})
	d := h.Versions[2]
	if !d.Received || d.Line != "anna-producer" || d.From != "Anna (producer)" || len(d.Parents) != 1 {
		t.Fatalf("received %+v", d)
	}
	if off, _ := h.OfficialLine(); off != versions.MainLine || h.Head != head {
		t.Errorf("official %q, head %q (was %q)", off, h.Head, head)
	}
	if w.versions == nil || w.mid.shown != "versions" {
		t.Error("the Versions view is not in front after the import")
	}
	// Merge into Now… from the view
	vv := w.versions
	vv.list.Select(slices.IndexFunc(vv.rows, func(r versions.Version) bool { return r.ID == d.ID }))
	if vv.merge.Hidden {
		t.Fatal("no Merge into Now… on a received version")
	}
	vv.merge.OnTapped()
	cv := w.compare
	waitFor(t, "the merge", func() bool { return cv != nil && cv.merge != nil && cv.merge.M != nil })
	if len(cv.merge.M.Changes) != 1 {
		t.Fatalf("changes %+v", cv.merge.M.Changes)
	}
	cv.choices[0].SetSelected(versions.ChoiceTake)
	var err error
	merged := false
	w.applyMerge(cv.merge, func(e error) { err, merged = e, true })
	waitFor(t, "merged", func() bool { return merged })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.textEditor.Text(), "It never, ever stops.") {
		t.Error("their change not taken")
	}
	h = mustHistory(t, w)
	m := h.Versions[len(h.Versions)-1]
	if m.MergedFrom == "" || !slices.Contains(m.Parents, d.ID) {
		t.Errorf("the merge %+v is not based on theirs %s", m, d.ID)
	}
}

// mustHistory is the window's history.
func mustHistory(t *testing.T, w *MainWindow) *versions.History {
	t.Helper()
	h, err := versions.Read(w.extrasHome())
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// shownImport is the Import as Version dialog shown (nil none).
func shownImport(w *MainWindow) *versionImport { return w.importing }

// Revised pages alone are told from a whole script (a coloured PDF of
// few scenes, or whose page numbers skip); kept as they are when so
// chosen (Keep as They Are), never refused.
func TestImportPagesOnly(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, longRevScript())
	saveDraftNow(t, w, "Whole")
	h := mustHistory(t, w)
	whole := w.textEditor.Text()
	starts := w.sceneStarts()
	heading := func(l string) bool { return isSceneHeadingIn(l, starts) }
	pages := &receivedFile{Received: versions.Received{Name: "blue-pages.pdf", Text: "EXT. FIELD II - DAY\n\nThe wind moves the grass.\n", Colour: "Blue"}, pages: []overlay.Page{{Label: "12", Set: "Blue"}}}
	if !looksRevised(pages, whole, heading) {
		t.Error("a page of a long script: not revised pages")
	}
	again := &receivedFile{Received: versions.Received{Name: "blue.pdf", Text: whole, Colour: "Blue"}, pages: []overlay.Page{{Label: ""}, {Label: "2"}, {Label: "3"}}}
	if looksRevised(again, whole, heading) {
		t.Error("the whole script: revised pages")
	}
	if looksRevised(&receivedFile{Received: versions.Received{Text: pages.Text, Colour: "Blue"}}, whole, heading) {
		t.Error("a file of no pages (not a PDF): revised pages")
	}
	p := receivedPlan{Plan: versions.Plan{From: "Office", Base: h.Versions[0].ID, Ext: ".fountain"}, files: []*receivedFile{pages}}
	if ds, _, err := versions.ImportReceived(w.extrasHome(), p.plan(), time.Now()); err != nil || len(ds) != 1 {
		t.Errorf("kept as they are: %v %v", ds, err)
	}
}

// An FDX's locked pages, opened, are a version received from the file;
// exported again, its <LockedPages> are the same.
func TestImportedFDXLockRoundTrip(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, pagesScript())
	lockNow(t, w)
	fdxFile := filepath.Join(t.TempDir(), "locked.fdx")
	if err := exportAs(w.textEditor.Text(), fdxFile, "fdx", w.layoutJob()); err != nil {
		t.Fatal(err)
	}
	locked := regexp.MustCompile(`(?s)<LockedPages.*?</LockedPages>`)
	first, _ := os.ReadFile(fdxFile)
	want := locked.Find(first)
	if want == nil {
		t.Fatal("no LockedPages exported")
	}
	o, _ := newDialogTestWindow(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := o.LoadFile(fdxFile); err != nil {
		t.Fatal(err)
	}
	var h *versions.History
	waitFor(t, "the lock kept as a version", func() bool {
		h, _ = versions.Read(o.extrasHome())
		return h != nil && len(h.Versions) == 1
	})
	if d := h.Versions[0]; !d.Received || d.From != "locked.fdx" {
		t.Errorf("the lock's version %+v", d)
	}
	again := filepath.Join(t.TempDir(), "again.fdx")
	if err := exportAs(o.textEditor.Text(), again, "fdx", o.layoutJob()); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(again)
	if got := locked.Find(second); string(got) != string(want) {
		t.Errorf("LockedPages after a round trip:\n%s\nwant\n%s", got, want)
	}
}

// Every button for importing someone's version leads there: the
// Versions menu and tab, File, the palette, the Versions view; for a
// Markdown document too.
func TestImportVersionRoutes(t *testing.T) {
	for _, md := range []bool{false, true} {
		w := newTestWindow(t, "INT. BARN - DAY\n\nRain.\n")
		w.setDocumentType(md)
		if !inMenuDef("Versions", "versions.import") || !inMenuDef("File", "versions.import") {
			t.Error("Import as Version… is not in the Versions and File menus")
		}
		r := ribbonOnFor(t, w)
		r.selectTab("Versions")
		if buttonOf(r, "versions.import") == nil {
			t.Errorf("markdown %v: not on the Versions tab", md)
		}
		entries := w.paletteEntries(w.cmdEnv())
		for _, q := range []string{"import as version", "revised pdf", "received", "their version"} {
			m := paletteMatches(entries, q)
			if !slices.ContainsFunc(m[:min(4, len(m))], func(e paletteEntry) bool { return e.c.id == "versions.import" }) {
				t.Errorf("markdown %v: the palette's %q does not find it", md, q)
			}
		}
		w.showVersions()
		waitFor(t, "the view", func() bool { return w.versions != nil })
		if findButton(w.versions.box, "Import as Version…") == nil {
			t.Error("the Versions view has no Import as Version…")
		}
		// a document beside it (versions_documents.go): the File and
		// Versions menus, the tab, the palette, the view
		if !inMenuDef("Versions", "versions.addDocument") || !inMenuDef("File", "versions.addDocument") || buttonOf(r, "versions.addDocument") == nil {
			t.Errorf("markdown %v: Add a Document… is not in the menus or on the Versions tab", md)
		}
		for _, q := range []string{"synopsis", "treatment", "add document", "attach"} {
			m := paletteMatches(entries, q)
			if !slices.ContainsFunc(m[:min(4, len(m))], func(e paletteEntry) bool { return e.c.id == "versions.addDocument" }) {
				t.Errorf("markdown %v: the palette's %q does not find Add a Document…", md, q)
			}
		}
		if findButton(w.versions.box, "Add a Document…") == nil {
			t.Error("the Versions view has no Add a Document…")
		}
	}
}

// Their sets on a line of their own, with ours sent already: the
// official line stays ours unless chosen; chosen, it is theirs. The
// head stays ours either way, and a second import from the same sender
// joins their line.
func TestImportReceivedOfficialLine(t *testing.T) {
	for _, official := range []bool{false, true} {
		m := memExtras{}
		d, files, _, err := versions.NewAs(m, versions.Version{Name: "White", Kind: versions.KindIssue, Colour: "White"}, []byte("INT. A - DAY\n\nA.\n"), ".fountain", nil, time.Now(), false)
		if err != nil {
			t.Fatal(err)
		}
		m.write(files)
		blue := &receivedFile{Received: versions.Received{Name: "blue.fdx", Text: "INT. A - DAY\n\nA, and B.\n", Colour: "Blue", Sets: nil}}
		p := receivedPlan{Plan: versions.Plan{From: "Office", Base: d.ID, Official: official, Ext: ".fountain"}, files: []*receivedFile{blue}}
		got, files, err := versions.ImportReceived(m, p.plan(), time.Now())
		if err != nil {
			t.Fatal(err)
		}
		m.write(files)
		h, err := versions.Read(m)
		if err != nil {
			t.Fatal(err)
		}
		off, err := h.OfficialLine()
		want := versions.MainLine
		if official {
			want = "office"
		}
		if err != nil || off != want || h.Head != d.ID {
			t.Errorf("chosen %v: official %q (%v), head %q", official, off, err, h.Head)
		}
		if !slices.Equal(got[0].Parents, []string{d.ID}) || got[0].Line != "office" || !versions.SentOut(got[0]) {
			t.Errorf("received %+v", got[0])
		}
		pink := &receivedFile{Received: versions.Received{Name: "pink.fdx", Text: "INT. A - DAY\n\nA, and B, and C.\n", Colour: "Pink"}}
		got, files, err = versions.ImportReceived(m, receivedPlan{Plan: versions.Plan{From: "office", Base: got[0].ID, Ext: ".fountain"}, files: []*receivedFile{pink}}.plan(), time.Now())
		if err != nil || got[0].Line != "office" {
			t.Errorf("a second import from the same sender: %+v, %v", got, err)
		}
		m.write(files)
		if _, err := versions.Read(m); err != nil {
			t.Errorf("versions.History after both: %v", err)
		}
	}
}

// The order of a series: by the colours' order whatever their dates;
// a date read month first (05/12/26: 12 May) that would put Pink before
// Blue is read day first (5 Dec); a file of no set before Blue is White.
func TestOrderReceivedDates(t *testing.T) {
	local := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.Local) }
	set := func(name string, date time.Time) *receivedFile {
		return &receivedFile{Received: versions.Received{Name: strings.ToLower(name) + ".pdf", Colour: name, Date: date, Dated: true, Sets: []lex.RevisionSet{{Name: name, Date: date}}}}
	}
	white := &receivedFile{Received: versions.Received{Name: "film.pdf", Date: local(2026, 12, 6)}} // its file's time: later than both
	blue := set("Blue", local(2026, 11, 20))
	pink := set("Pink", local(2026, 5, 12))
	fs := []*receivedFile{pink, white, blue}
	orderReceived(fs, lex.RevisionSequences[0])
	if fs[0] != white || fs[1] != blue || fs[2] != pink || !white.guessed || white.Colour != "White" {
		t.Fatalf("order %s %s %s", fs[0].Title(), fs[1].Title(), fs[2].Title())
	}
	if !pink.Date.Equal(local(2026, 12, 5)) || !pink.Sets[0].Date.Equal(local(2026, 12, 5)) {
		t.Errorf("Pink's date %v, not read day first", pink.Date)
	}
	// the undated White is not dated after Blue, and has no sent date
	m := memExtras{}
	white.Text, blue.Text, pink.Text = "INT. A - DAY\n\nA.\n", "INT. A - DAY\n\nA, B.\n", "INT. A - DAY\n\nA, B, C.\n"
	got, _, err := versions.ImportReceived(m, receivedPlan{Plan: versions.Plan{From: "Office", Ext: ".fountain"}, files: fs}.plan(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Issued != "" || got[0].Date.After(got[1].Date) {
		t.Errorf("White: sent %q, dated %v after Blue's %v", got[0].Issued, got[0].Date, got[1].Date)
	}
	if got[1].Issued != "2026-11-20" || got[2].Issued != "2026-12-05" {
		t.Errorf("sent %q, %q", got[1].Issued, got[2].Issued)
	}
}

// A file the document cannot read as a copy, read without the window's
// reader (in the background), is an error, never a crash.
func TestReceivedReaderWithoutOutside(t *testing.T) {
	p := filepath.Join(t.TempDir(), "notes.docx")
	os.WriteFile(p, []byte("not really a docx"), 0o644)
	for _, rr := range []receivedReader{{markdown: false}, {markdown: true}} {
		q := p
		if rr.markdown {
			q = filepath.Join(t.TempDir(), "film.fdx")
			os.WriteFile(q, []byte("<FinalDraft/>"), 0o644)
		}
		if _, err := rr.read(context.Background(), q); err == nil {
			t.Errorf("markdown %v: %s read with no reader", rr.markdown, filepath.Base(q))
		}
	}
}
