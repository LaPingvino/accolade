// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/versions"

	"github.com/LaPingvino/lexington/overlay"
	"github.com/LaPingvino/lexington/scriptdiff"
)

// Accolade's own Revised Pages PDF, read back and put over the White it
// revises, gives the script as it is now, its marks on the lines the
// revision changed and only there (docs/REVISED-PAGES.md).

// revisedPagesOf prints w's revised pages only, reads them back as a
// received file, and puts them over White (the window's first issue).
func revisedPagesOf(t *testing.T, w *MainWindow) (*receivedFile, *pagesOver, exportJob) {
	t.Helper()
	text := w.textEditor.Text()
	job := pdfJob(w, true)
	file := filepath.Join(t.TempDir(), "blue-pages.pdf")
	if err := exportAs(text, file, "pdf", job); err != nil {
		t.Fatal(err)
	}
	f := readReceivedFor(t, w, file)
	white := ""
	h := mustHistory(t, w)
	for _, d := range h.Versions {
		if d.Kind == versions.KindIssue && d.Colour == "White" {
			data, err := w.extrasHome().ReadExtra(d.Text)
			if err != nil {
				t.Fatal(err)
			}
			white, _ = decodeScript(data)
		}
	}
	if white == "" {
		t.Fatal("no White")
	}
	if !looksRevised(f, white, func(l string) bool { return isSceneHeadingIn(l, w.sceneStarts()) }) {
		hd := func(l string) bool { return isSceneHeadingIn(l, w.sceneStarts()) }
		t.Fatalf("not seen as revised pages: %q, colour %q, scenes %d of %d", f.pagesSummary(), f.Colour, scenesIn(f.Text, hd), scenesIn(white, hd))
	}
	po := newPagesOver(f, white, "White", w.mergeOptions(f.Text, true), w.layoutJob())
	return f, po, job
}

// screenplayFormat lays w out in the standard screenplay format (the
// settings are the test run's: another test may have left another).
func screenplayFormat(t *testing.T, w *MainWindow) {
	t.Helper()
	was := w.settings.GetString("script-format")
	t.Cleanup(func() { w.settings.SetString("script-format", was) })
	w.setScriptFormat("default")
}

var sceneNumberRe = regexp.MustCompile(`\s*#[^#\s]+#\s*$`)

// checkOverlaid: the result is the script now (its body, as Merge
// compares them), its marks the changed lines.
func checkOverlaid(t *testing.T, w *MainWindow, po *pagesOver, job exportJob) {
	t.Helper()
	now := w.textEditor.Text()
	o := w.mergeOptions(po.text, true)
	keys := func(s string) []string {
		var out []string
		for _, e := range scriptdiff.Split(s[:o.Body(s)], o.IsHeading) {
			if k := o.Key(e.Text); k != "" {
				out = append(out, sceneNumberRe.ReplaceAllString(k, ""))
			}
		}
		return out
	}
	got, want := keys(po.text), keys(now)
	if !slices.Equal(got, want) {
		for _, r := range scriptdiff.Diff(elemsOfKeys(want), elemsOfKeys(got)) {
			if r.Kind != scriptdiff.Same {
				t.Errorf("kind %d:\n  want %.100q\n  got  %.100q", r.Kind, r.Old, r.New)
			}
		}
		for _, p := range po.rep.Pages {
			t.Logf("page %q: %s; %+v", p.Label, problemText(p, false), p)
		}
		t.Fatal("the pages over White are not the script now")
	}
	norm := func(s string) string {
		return sceneNumberRe.ReplaceAllString(strings.TrimPrefix(strings.TrimSpace(s), "."), "")
	}
	var marked, changed []string
	for _, m := range po.marks() {
		marked = append(marked, norm(m.Text))
	}
	lines := strings.Split(now, "\n")
	for i, set := range job.marks {
		if set != "" && i < len(lines) && strings.TrimSpace(lines[i]) != "" {
			changed = append(changed, norm(lines[i]))
		}
	}
	slices.Sort(marked)
	slices.Sort(changed)
	if !slices.Equal(slices.Compact(marked), slices.Compact(changed)) {
		t.Errorf("marked:\n  %.70q\nchanged:\n  %.70q", marked, changed)
	}
	for _, p := range po.rep.Pages {
		if p.Flagged() || p.Skipped {
			t.Errorf("page %q flagged: %s (%+v)", p.Label, problemText(p, false), p)
		}
	}
}

func elemsOfKeys(keys []string) []scriptdiff.Element {
	out := make([]scriptdiff.Element, len(keys))
	for i, k := range keys {
		out[i] = scriptdiff.Element{Text: k}
	}
	return out
}

// A rewritten paragraph and a page's worth of new text (an A-page).
func TestOverlayOwnRevisedPages(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, pagesScript())
	screenplayFormat(t, w)
	lockNow(t, w)
	issueWait(t, w, "White", 1, "")
	replaceText(t, w, "R2P2 Anna walks", "R2P2 Anna runs")
	replaceText(t, w, "R6P1 ", "R6P1 "+strings.Repeat("Blue words go on and on here. ", 40))
	f, po, job := revisedPagesOf(t, w)
	if !slices.ContainsFunc(f.pages, func(p overlay.Page) bool { return strings.HasSuffix(p.Label, "A") }) {
		t.Errorf("no A-page: %s", f.pagesSummary())
	}
	checkOverlaid(t, w, po, job)
	if !po.rep.BreaksUsed {
		t.Error("White's locked pages not used")
	}
}

// A page's text cut whole (a range label, 2-3) and a paragraph cut on
// another page.
func TestOverlayOwnCut(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, pagesScript())
	screenplayFormat(t, w)
	lockNow(t, w)
	issueWait(t, w, "White", 1, "")
	text := w.textEditor.Text()
	locked := lockLabelsOf(t, w)
	k := slices.Index(locked, "3")
	from := strings.Index(text, pageStartToken(t, w, k))
	to := strings.Index(text, pageStartToken(t, w, k+1))
	if from < 0 || to <= from {
		t.Fatal("pages 3 and the next not found")
	}
	cut := []rune(text[:from])
	w.textEditor.Replace(len(cut), len(cut)+len([]rune(text[from:to])), "")
	replaceText(t, w, "R1P2 Anna walks along the wall 12a and counts", "R1P2 Anna counts")
	f, po, job := revisedPagesOf(t, w)
	if !slices.ContainsFunc(f.pages, func(p overlay.Page) bool { return strings.Contains(p.Label, "-") }) {
		t.Errorf("no range label: %s", f.pagesSummary())
	}
	checkOverlaid(t, w, po, job)
}

// tapIn taps the button labelled text in the window's top dialog.
func tapIn(t *testing.T, w *MainWindow, text string) {
	t.Helper()
	top := w.fyneWindow.Canvas().Overlays().Top()
	if top == nil {
		t.Fatalf("no dialog for %q", text)
	}
	for _, o := range test.LaidOutObjects(top) {
		if b, ok := o.(*widget.Button); ok && b.Text == T(text) {
			b.OnTapped()
			return
		}
	}
	t.Fatalf("no button %q", text)
}

// sentPages are a sender's Blue pages over its White, and a receiver's
// window holding White as a version of its own.
func sentPages(t *testing.T) (receiver *MainWindow, pdf, blue string) {
	t.Helper()
	s, _ := scriptWindow(t, pagesScript())
	screenplayFormat(t, s)
	lockNow(t, s)
	issueWait(t, s, "White", 1, "")
	white := s.textEditor.Text()
	replaceText(t, s, "R2P2 Anna walks", "R2P2 Anna runs")
	replaceText(t, s, "R6P1 ", "R6P1 "+strings.Repeat("Blue words go on and on here. ", 40))
	pdf = filepath.Join(t.TempDir(), "blue-pages.pdf")
	if err := exportAs(s.textEditor.Text(), pdf, "pdf", pdfJob(s, true)); err != nil {
		t.Fatal(err)
	}
	r, _ := scriptWindow(t, white)
	saveDraftNow(t, r, "White")
	return r, pdf, s.textEditor.Text()
}

// importOpen opens Import as Version with the file, read.
func importOpen(t *testing.T, w *MainWindow, file string) *versionImport {
	t.Helper()
	w.importVersionsFrom([]string{file})
	waitFor(t, "the file read", func() bool { return w.importing != nil && len(w.importing.files) == 1 && w.importing.busy == 0 })
	iv := w.importing
	iv.d.Hide()
	w.importing = nil
	return iv
}

// sameBody: a's body is b's, as Merge compares them.
func sameBody(t *testing.T, w *MainWindow, a, b string) bool {
	t.Helper()
	o := w.mergeOptions(a, true)
	keys := func(s string) []string {
		var out []string
		for _, e := range scriptdiff.Split(s[:o.Body(s)], o.IsHeading) {
			if k := o.Key(e.Text); k != "" {
				out = append(out, sceneNumberRe.ReplaceAllString(k, ""))
			}
		}
		return out
	}
	return slices.Equal(keys(a), keys(b))
}

// Import as Version given revised pages asks; Put Them Over… reviews,
// Apply keeps the whole script as their version, with the pages' marks.
// Keep as They Are keeps the pages alone; Cancel goes back to the
// import as it was.
func TestRevisedPagesImport(t *testing.T) {
	holdUI(t)
	w, pdf, blue := sentPages(t)
	iv := importOpen(t, w, pdf)
	if !strings.Contains(iv.list.Text, T("revised pages: %s", "")) {
		t.Errorf("the list says %q", iv.list.Text)
	}
	// Cancel: the import again, as it was
	iv.run()
	waitFor(t, "the question", func() bool { return w.offering != nil })
	tapIn(t, w, "Cancel")
	if w.importing != iv || len(mustHistory(t, w).Versions) != 1 {
		t.Fatal("Cancel did not go back to the import")
	}
	// Escape on the question: as Cancel
	iv.d.Hide()
	w.importing = nil
	iv.run()
	waitFor(t, "the question", func() bool { return w.offering != nil })
	w.offering.Hide()
	if w.offering != nil || w.importing != iv {
		t.Fatal("Escape did not go back to the import")
	}
	iv.d.Hide()
	w.importing = nil
	// Put Them Over…, Apply
	iv.run()
	waitFor(t, "the question", func() bool { return w.offering != nil })
	tapIn(t, w, "Put Them Over…")
	waitFor(t, "the review", func() bool { return w.reviewing != nil })
	r := w.reviewing
	if !r.up.Disabled() || !r.down.Disabled() { // one place each: nowhere to move
		t.Error("Move Up or Down offered for a page with one place")
	}
	if len(r.rows) != len(iv.files[0].pages) || r.sel < 0 || r.apply.Disabled() {
		t.Fatalf("the review: %d rows of %d pages, selected %d", len(r.rows), len(iv.files[0].pages), r.sel)
	}
	if strings.Contains(r.summary.Text, "flagged") {
		t.Errorf("flagged: %q", r.summary.Text)
	}
	r.apply.OnTapped()
	var got versions.Version
	waitFor(t, "the version", func() bool {
		h, _ := versions.Read(w.extrasHome())
		if h != nil && len(h.Versions) == 2 {
			got = h.Versions[1]
			return true
		}
		return false
	})
	data, err := w.extrasHome().ReadExtra(got.Text)
	if err != nil {
		t.Fatal(err)
	}
	text, _ := decodeScript(data)
	if !got.Received || got.Colour != "Blue" || got.Marks == "" || !sameBody(t, w, text, blue) {
		t.Errorf("their version %+v is not the script with their pages", got)
	}
	// Keep as They Are: the pages alone
	iv = importOpen(t, w, pdf)
	iv.run()
	waitFor(t, "the question", func() bool { return w.offering != nil })
	tapIn(t, w, "Keep as They Are")
	waitFor(t, "the pages kept", func() bool {
		h, _ := versions.Read(w.extrasHome())
		return h != nil && len(h.Versions) == 3
	})
}

// Merge Changes… given revised pages puts them over, then merges the
// whole; a file opened or dropped that is revised pages of the script is
// offered as a version (its likeness over its pages).
func TestRevisedPagesMergeAndOpen(t *testing.T) {
	holdUI(t)
	w, pdf, _ := sentPages(t)
	w.openOrOffer(pdf)
	waitFor(t, "the offer", func() bool { return w.offering != nil })
	w.offering.Hide()
	w.offering = nil
	was := chooseFileIn
	t.Cleanup(func() { chooseFileIn = was })
	chooseFileIn = func(_ fyne.Window, _ []string, then func(string)) { then(pdf) }
	runCmd(w, "file.mergeChanges")
	waitFor(t, "the question", func() bool { return w.offering != nil })
	tapIn(t, w, "Put Them Over…")
	waitFor(t, "the review", func() bool { return w.reviewing != nil })
	w.reviewing.apply.OnTapped()
	waitFor(t, "the merge", func() bool { return w.compare != nil && w.compare.merge != nil && w.compare.merge.M != nil })
	if !slices.ContainsFunc(w.compare.merge.M.Changes, func(c scriptdiff.Change) bool { return strings.Contains(c.Theirs, "Anna runs") }) {
		t.Error("their change is not offered")
	}
}

// The review: a page skipped is left out (Take Again takes it back);
// with every page skipped nothing can be applied.
func TestRevisedPagesReview(t *testing.T) {
	holdUI(t)
	w, pdf, _ := sentPages(t)
	f := readReceivedFor(t, w, pdf)
	white, _ := w.extrasHome().ReadExtra(mustHistory(t, w).Versions[0].Text)
	base, _ := decodeScript(white)
	po := newPagesOver(f, base, "White", w.mergeOptions(f.Text, true), w.layoutJob())
	r := w.showPagesReview(po, func(bool) {})
	defer r.d.Hide()
	before := po.text
	for _, k := range slices.Clone(r.rows) {
		r.sel = k
		r.toggleSkip()
		if !po.rep.Pages[k].Skipped || r.skip.Text != T("Take Again") {
			t.Fatalf("page %d not skipped", k)
		}
	}
	if !r.apply.Disabled() || po.text != base {
		t.Error("every page skipped, yet something to apply")
	}
	r.toggleSkip()
	if po.rep.Pages[r.sel].Skipped || r.apply.Disabled() {
		t.Error("Take Again did not take the page")
	}
	for k := range po.rep.Pages {
		delete(po.o.Place, k)
	}
	po.lay()
	if po.text != before {
		t.Error("taken again, not as before")
	}
}

// Another script format (a German Drehbuch: its headings printed in
// another order, its pages broken elsewhere): the same.
func TestOverlayOwnOtherFormat(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, pagesScript())
	was := w.settings.GetString("script-format")
	t.Cleanup(func() { w.settings.SetString("script-format", was) })
	w.setScriptFormat("drehbuch")
	lockNow(t, w)
	issueWait(t, w, "White", 1, "")
	replaceText(t, w, "R2P2 Anna walks", "R2P2 Anna runs")
	replaceText(t, w, "R6P1 ", "R6P1 "+strings.Repeat("Blue words go on and on here. ", 40))
	_, po, job := revisedPagesOf(t, w)
	checkOverlaid(t, w, po, job)
}

// Blue pages, then Pink pages: Import as Version puts Blue over White and
// Pink over that, each a version of its own; Pink is the script now.
func TestRevisedPagesBlueThenPink(t *testing.T) {
	holdUI(t)
	s, _ := scriptWindow(t, pagesScript())
	screenplayFormat(t, s)
	lockNow(t, s)
	issueWait(t, s, "White", 1, "")
	white := s.textEditor.Text()
	replaceText(t, s, "R2P2 Anna walks", "R2P2 Anna runs")
	replaceText(t, s, "R6P1 ", "R6P1 "+strings.Repeat("Blue words go on and on here. ", 40))
	dir := t.TempDir()
	blue, pink := filepath.Join(dir, "blue-pages.pdf"), filepath.Join(dir, "pink-pages.pdf")
	if err := exportAs(s.textEditor.Text(), blue, "pdf", pdfJob(s, true)); err != nil {
		t.Fatal(err)
	}
	issueWait(t, s, "Blue", 10, "")
	replaceText(t, s, "R8P2 Anna walks", "R8P2 Anna stops")
	replaceText(t, s, "R2P3 Anna walks", "R2P3 Anna waits")
	if err := exportAs(s.textEditor.Text(), pink, "pdf", pdfJob(s, true)); err != nil {
		t.Fatal(err)
	}
	w, _ := scriptWindow(t, white)
	saveDraftNow(t, w, "White")
	w.importVersionsFrom([]string{pink, blue})
	waitFor(t, "the files read", func() bool { return w.importing != nil && len(w.importing.files) == 2 && w.importing.busy == 0 })
	iv := w.importing
	if iv.files[0].Title() != "Blue" || iv.files[1].Title() != "Pink" {
		t.Fatalf("ordered %s, %s", iv.files[0].Title(), iv.files[1].Title())
	}
	iv.d.Hide()
	w.importing = nil
	iv.run()
	for _, set := range []string{"Blue", "Pink"} {
		waitFor(t, set+": the question", func() bool { return w.offering != nil })
		tapIn(t, w, "Put Them Over…")
		waitFor(t, set+": the review", func() bool { return w.reviewing != nil })
		if r := w.reviewing; strings.Contains(r.summary.Text, "flagged") {
			for _, p := range r.po.rep.Pages {
				t.Logf("%s page %q: %s", set, p.Label, problemText(p, false))
			}
			t.Errorf("%s: %s", set, r.summary.Text)
		}
		w.reviewing.apply.OnTapped()
	}
	var h *versions.History
	waitFor(t, "the versions", func() bool {
		h, _ = versions.Read(w.extrasHome())
		return h != nil && len(h.Versions) == 3
	})
	read := func(d versions.Version) string {
		data, err := w.extrasHome().ReadExtra(d.Text)
		if err != nil {
			t.Fatal(err)
		}
		text, _ := decodeScript(data)
		return text
	}
	b, p := h.Versions[1], h.Versions[2]
	if b.Colour != "Blue" || p.Colour != "Pink" || !slices.Equal(p.Parents, []string{b.ID}) {
		t.Fatalf("versions %+v / %+v", b, p)
	}
	if text := read(p); !sameBody(t, w, text, s.textEditor.Text()) {
		t.Error("Pink over Blue over White is not the script now")
	}
	if text := read(b); !strings.Contains(text, "Anna runs") || strings.Contains(text, "Anna stops") {
		t.Error("Blue is not Blue")
	}
}

// Apply with a page still flagged (a change not marked) takes it as
// placed; Keep the Version's keeps the base's text with one click.
func TestRevisedPagesApplyFlagged(t *testing.T) {
	holdUI(t)
	w, pdf, _ := sentPages(t)
	white, _ := w.extrasHome().ReadExtra(mustHistory(t, w).Versions[0].Text)
	base, _ := decodeScript(white)
	setup := func() (*receivedFile, *pagesReview) {
		f := readReceivedFor(t, w, pdf)
		for k := range f.pages { // the page with R2P2's change, its mark lost
			if strings.Contains(f.pages[k].Text, "Anna runs") {
				f.pages[k].Marked = nil
			}
		}
		po := newPagesOver(f, base, "White", w.mergeOptions(f.Text, true), w.layoutJob())
		return f, w.showPagesReview(po, func(bool) {})
	}
	f, r := setup()
	if !strings.Contains(r.summary.Text, "flagged") || r.sel < 0 || len(r.po.rep.Pages[r.sel].Unmarked) != 1 {
		t.Fatalf("not flagged first: %q", r.summary.Text)
	}
	r.apply.OnTapped()
	if !strings.Contains(f.Text, "Anna runs") {
		t.Error("Apply did not take the flagged page's change")
	}
	f, r = setup()
	tapIn(t, w, "Keep the Version's")
	if len(r.po.rep.Pages[r.sel].Unmarked) != 1 || !r.po.rep.Pages[r.sel].Unmarked[0].Kept || r.po.rep.Pages[r.sel].Flagged() {
		t.Errorf("kept: %+v", r.po.rep.Pages[r.sel])
	}
	r.apply.OnTapped()
	if strings.Contains(f.Text, "Anna runs") || !strings.Contains(f.Text, "R2P2 Anna walks") {
		t.Error("the version's text not kept")
	}
}
