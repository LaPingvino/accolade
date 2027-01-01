// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"fmt"
	"github.com/LaPingvino/inquire/pdfparse"
	"github.com/LaPingvino/inquire/pdfread"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// pagedScript is a script of several pages: a title page, scenes with
// colours, speeches broken over pages, a speech and its translation side
// by side.
func pagedScript() string {
	var b strings.Builder
	b.WriteString("Title: The Barn\nAuthor: Anna\n\n===\n\n")
	for i := 1; i <= 14; i++ {
		fmt.Fprintf(&b, "INT. BARN %d - DAY [[blue]]\n\nRain falls on the roof of the barn, and the animals listen to it for a long while.\n\n", i)
		fmt.Fprintf(&b, "ANNA\n(quietly)\nIt has rained for %d days now, and the river is over its banks. We cannot stay here, not with the hay wet and the roof as it is. Tomorrow we go up the hill.\n\n", i)
		b.WriteString("BIZIMA\n(in Esperanto)\nBonvenon al la kafejo, kie ni trinkas kafon kaj parolas Esperanton.\n\n")
		b.WriteString("BIZIMA ^\n(in Esperanto)\nWelcome to the café, where we drink coffee and speak Esperanto.\n\n")
	}
	return b.String()
}

// tuiTo puts the open list's cursor on the row saying what.
func tuiTo(t *testing.T, m *tuiTerm, what string) {
	t.Helper()
	l := m.t.shownList()
	if l == nil {
		t.Fatalf("no list open to find %q in (%s)", what, m.t.status)
	}
	tuiType(m, "<Home>")
	for range l.rows {
		if strings.Contains(l.rows[l.at].text, what) {
			return
		}
		tuiType(m, "<Down>")
	}
	var rows []string
	for _, r := range l.rows {
		rows = append(rows, r.text)
	}
	t.Fatalf("no row %q in %q:\n%s", what, l.title, strings.Join(rows, "\n"))
}

// tuiPick chooses, in the open form, the choice field saying field: the
// option saying option (typed to narrow the list).
func tuiPick(t *testing.T, m *tuiTerm, field, option string) {
	t.Helper()
	tuiTo(t, m, field)
	tuiType(m, "<Enter>")
	tuiTo(t, m, option)
	tuiType(m, "<Enter>")
}

// pdfPrint is what a PDF prints: each page's lines, and each page's size.
func pdfPrint(t *testing.T, path string) (pages [][]pdfread.PageLine, sizes []string) {
	t.Helper()
	pages, err := pdfread.Pages(path)
	if err != nil {
		t.Fatal(err)
	}
	f, r, err := pdfparse.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for i := 1; i <= r.NumPage(); i++ {
		box := r.Page(i).MediaBox()
		if box.Len() != 4 {
			t.Fatalf("page %d MediaBox %v, want four numbers", i, box)
		}
		var parts []string
		for j := range 4 {
			parts = append(parts, fmt.Sprintf("%g", box.Index(j).Float64()))
		}
		sizes = append(sizes, strings.Join(parts, " "))
	}
	if len(sizes) != len(pages) {
		t.Fatalf("%d page sizes for %d pages", len(sizes), len(pages))
	}
	return pages, sizes
}

// Page Setup in the terminal and in the window: every setting set alike
// in each (the window's dialog; the terminal's sections, by its keys)
// keeps the same page setup, and the PDF each then exports prints the
// same pages, on the same paper, unlike the defaults'.
func TestPageSetupBothFrontEnds(t *testing.T) {
	old := lexSettings
	w, path := scriptWindow(t, pagedScript())
	reloadLexingtonSettings() // (this test's empty configuration)
	t.Cleanup(func() { defaultPageSetup().writeTo(w.settings); lexSettings = old })
	issueNow(t, w, "White", time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	replaceText(t, w, "for a long while.", "for a long, long while.")
	if err := w.SaveFile(); err != nil {
		t.Fatal(err)
	}
	if err := w.storePageSetup(defaultPageSetup()); err != nil { // (from the defaults)
		t.Fatal(err)
	}
	dir := t.TempDir()
	windowPDF := func(name string) string {
		t.Helper()
		ed := NewExportDialog(w)
		ed.formatSelect.SetSelected(exportFormatLabel("pdf"))
		out := filepath.Join(dir, name)
		if err := exportFile(w.textEditor.Text(), out, "pdf", ed.job()); err != nil {
			t.Fatal(err)
		}
		return out
	}
	defaults := w.pageSetup()
	defaultPages, defaultSizes := pdfPrint(t, windowPDF("defaults.pdf"))

	// the window: its dialog, every setting away from its default (but the
	// title page, on: its template shows)
	keys, names := w.lex().titleTemplateNames()
	if len(keys) < 2 {
		t.Fatalf("title page templates: %q", keys)
	}
	p := w.newPageSetup("pdf", nil)
	p.paperSelect.SetSelected("A5")
	p.templateEntry.SetText("/t/mine.fdx")
	p.titleTemplateSelect.SetSelected(names[1])
	p.sceneNumbersSelect.SetSelected(T("Number every scene"))
	p.continuedsCheck.SetChecked(true)
	p.framesCheck.SetChecked(true)
	p.colorsCheck.SetChecked(true)
	p.colorStyleSelect.SetSelected("Marker")
	p.colorBlockCheck.SetChecked(true)
	p.colorTintCheck.SetChecked(true)
	p.colorPatternsCheck.SetChecked(true)
	p.paginationSelect.SetSelected("Some:")
	p.paginationKeep.SetChecked(false)
	p.paginationWidows.SetChecked(true)
	p.paginationMore.SetChecked(true)
	p.headerEntry.SetText("The Barn | %p.")
	p.footerEntry.SetText("Blue draft")
	p.dualNamesCheck.SetChecked(true)
	p.sideParenCheck.SetChecked(true)
	p.parenMergeSelect.SetSelected("Once across both, for a speech and its translation")
	p.dualContdSelect.SetSelected("Name only")
	p.revisionsCheck.SetChecked(false)
	p.revisedOnlyCheck.SetChecked(true)
	p.pageColoursCheck.SetChecked(true)
	p.ok()
	want := w.pageSetup()
	wantPages, wantSizes := pdfPrint(t, windowPDF("window.pdf"))
	// every setting changed, but the title page's, on as it was
	dv, wv := reflect.ValueOf(defaults), reflect.ValueOf(want)
	for i := range dv.NumField() {
		name := dv.Type().Field(i).Name
		if name == "noSceneNumbers" { // one choice with numberScenes: Number every scene leaves it off
			continue
		}
		if same := fmt.Sprint(dv.Field(i)) == fmt.Sprint(wv.Field(i)); same != (name == "titlePage") {
			t.Errorf("the window's %s: %v, by default %v (the test sets every setting but the title page)", name, wv.Field(i), dv.Field(i))
		}
	}
	if reflect.DeepEqual(wantPages, defaultPages) || reflect.DeepEqual(wantSizes, defaultSizes) {
		t.Fatal("the window's PDF prints as the defaults'")
	}

	// back to the defaults, then the terminal on the same file
	if err := w.storePageSetup(defaults); err != nil {
		t.Fatal(err)
	}
	if w.pageSetup() != defaults {
		t.Fatalf("not back to the defaults: %+v", w.pageSetup())
	}
	m, ts := tuiOn(t, w.settings, path)
	tuiType(m, "<Esc>page-setup<Enter>")
	if ts.shownList() == nil || !strings.Contains(ts.shownList().title, "Page Setup") {
		t.Fatalf("no Page Setup: %+v (%s)", ts.shownList(), ts.status)
	}
	section := func(name string) {
		t.Helper()
		tuiTo(t, m, name+":")
		tuiType(m, "<Enter>")
		if ts.shownList() == nil || !strings.Contains(ts.shownList().title, name) {
			t.Fatalf("no form %q: %+v", name, ts.shownList())
		}
	}
	save := func() {
		t.Helper()
		tuiType(m, "<C-s>")
		if ts.shownList() == nil || !strings.Contains(ts.shownList().title, "Page Setup") || ts.status != "Page setup saved" {
			t.Fatalf("not back at the sections after Save: %+v (%s)", ts.shownList(), ts.status)
		}
	}
	check := func(note string) {
		t.Helper()
		tuiTo(t, m, note)
		tuiType(m, " ")
	}

	section("Paper")
	tuiPick(t, m, "Paper:", "A5")
	tuiTo(t, m, "Template:")
	tuiType(m, "<Enter>/t/mine.fdx<Enter>")
	save()

	section("Title page and scenes")
	tuiPick(t, m, "Title page:", names[1])
	tuiPick(t, m, "Scene numbers:", "Number every scene")
	check("CONTINUED where a scene breaks")
	check("Print storyboard frames")
	// Escape goes back to the sections, nothing kept
	check("Title page")
	tuiType(m, "<Esc>")
	if ts.shownList() == nil || !strings.Contains(ts.shownList().title, "Page Setup") || !ts.pageSetup().titlePage || ts.pageSetup().numberScenes {
		t.Fatalf("Escape: %+v, %+v", ts.shownList(), ts.pageSetup())
	}
	section("Title page and scenes")
	tuiPick(t, m, "Title page:", names[1])
	tuiPick(t, m, "Scene numbers:", "Number every scene")
	check("CONTINUED where a scene breaks")
	check("Print storyboard frames")
	save()

	section("Colours")
	check("Colours: headings")
	tuiPick(t, m, "Style:", "Marker")
	check("Whole block")
	check("Tint the block")
	check("Patterns on the line")
	save()

	section("Page breaks")
	tuiPick(t, m, "Page breaks:", "Some:")
	check("Headings and names with what follows") // (all three are on with Some:)
	save()

	section("Header and footer")
	tuiTo(t, m, "Header:")
	tuiType(m, "<Enter>The Barn | %p.<Enter>")
	tuiTo(t, m, "Footer:")
	tuiType(m, "<Enter>Blue draft<Enter>")
	save()

	section("Dual dialogue")
	check("the name once")
	check("over its own column")
	tuiPick(t, m, "shared parenthetical:", "for a speech and its translation")
	tuiPick(t, m, "After (CONT'D) in a dual:", "Name only")
	save()

	section("Revision marks")
	check("Revision marks (*")
	check("Only the pages with a change")
	check("Changed pages on their colour's paper")
	save()
	tuiType(m, "<Esc>")

	got := ts.pageSetup()
	if got != want {
		t.Errorf("the terminal kept\n%+v\nthe window\n%+v", got, want)
	}
	if lexSettings.DualNames != true || lexSettings.ParenMerge != "speaker" || !lexSettings.SideParen || lexSettings.DualContd != "name" {
		t.Errorf("Lexington's settings: %+v", lexSettings)
	}
	out := filepath.Join(dir, "terminal.pdf")
	tuiType(m, "<Esc>export pdf "+out+"<Enter>")
	gotPages, gotSizes := pdfPrint(t, out)
	if !reflect.DeepEqual(gotSizes, wantSizes) {
		t.Errorf("the terminal's PDF's pages %q, the window's %q", gotSizes, wantSizes)
	}
	if len(gotPages) != len(wantPages) {
		t.Fatalf("the terminal's PDF has %d pages, the window's %d", len(gotPages), len(wantPages))
	}
	for i := range gotPages {
		if !reflect.DeepEqual(gotPages[i], wantPages[i]) {
			t.Errorf("page %d differs:\n%+v\n---\n%+v", i+1, gotPages[i], wantPages[i])
			break
		}
	}

	// Defaults, asked: back as it starts
	tuiType(m, "<Esc>page-setup<Enter>")
	tuiTo(t, m, "[ Defaults ]")
	tuiType(m, "<Enter>")
	tuiTo(t, m, "Defaults")
	tuiType(m, "<Enter>")
	if d := defaultPageSetup(); ts.pageSetup() != d {
		t.Errorf("Defaults: %+v, not %+v", ts.pageSetup(), d)
	}
}

// A script's own {{HEADER: …}} wins over the setting: the terminal's Page
// Setup shows it and changes it in the script (undoably), the setting
// left as it was, as the window's does.
func TestTUIPageSetupScriptHeader(t *testing.T) {
	old := lexSettings
	t.Cleanup(func() { lexSettings = old })
	w, path := scriptWindow(t, "{{HEADER: Old | %p.}}\n\nINT. BARN - DAY\n\nRain.\n")
	w.settings.SetString(headerPref, "The setting")
	t.Cleanup(func() { w.settings.SetString(headerPref, "") })
	m, ts := tuiOn(t, w.settings, path)
	tuiType(m, "<Esc>page-setup<Enter>")
	// the script format: its list, then back at the sections
	format := ts.scriptFormatKey()
	t.Cleanup(func() { w.settings.SetString("script-format", format) })
	tuiTo(t, m, "Script format:")
	tuiType(m, "<Enter><Down><Enter>")
	if ts.scriptFormatKey() == format || ts.shownList() == nil || !strings.Contains(ts.shownList().title, "Page Setup") {
		t.Fatalf("the script format: %q (was %q), %+v", ts.scriptFormatKey(), format, ts.shownList())
	}
	tuiTo(t, m, "Header and footer:")
	tuiType(m, "<Enter>")
	tuiTo(t, m, "Header:")
	if r := ts.shownList().rows[ts.shownList().at].text; !strings.HasSuffix(r, "Old | %p.") {
		t.Fatalf("the header shown: %q", r)
	}
	tuiTo(t, m, "{{HEADER}}") // the note says whose it is
	tuiTo(t, m, "Header:")
	tuiType(m, "<Enter><C-u>New | %p.<Enter><C-s>")
	if text := ts.ed.Text(); !strings.Contains(text, "{{HEADER: New | %p.}}") || strings.Contains(text, "Old") {
		t.Errorf("the script:\n%s", text)
	}
	if h := ts.pageSetup().header; h != "The setting" {
		t.Errorf("the setting: %q", h)
	}
}

// A Markdown document's Page Setup in the terminal is the window's form:
// the same settings kept.
func TestTUIPageSetupMarkdown(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "notes.md")
	os.WriteFile(path, []byte("# Notes\n\nSome text.[^1]\n\n[^1]: A note.\n"), 0o644)
	writePageSetup(mdPageSetup{}, w.settings) // (from the defaults: a window's settings may be another test's)
	t.Cleanup(func() { writePageSetup(mdPageSetup{}, w.settings) })
	m, ts := tuiOn(t, w.settings, path)
	if !ts.markdown {
		t.Fatal("not a Markdown document")
	}
	tuiType(m, "<Esc>page-setup<Enter>")
	tuiPick(t, m, "Paper:", "A5")
	tuiTo(t, m, "Title page")
	tuiType(m, " ")
	tuiPick(t, m, "Notes:", "After the text")
	tuiPick(t, m, "Numbering:", "Again in each chapter")
	tuiTo(t, m, "Alt text as caption")
	tuiType(m, " <C-s>")
	got := ts.markdownPageSetup()
	got.Pics = nil

	// the window's dialog, the same chosen, from the defaults
	writePageSetup(mdPageSetup{}, w.settings)
	w.markdown = true
	d := w.newMarkdownPageSetup(nil)
	d.paper.SetSelected("A5")
	d.titlePage.SetChecked(true)
	d.notes.SetSelected("After the text")
	d.numbering.SetSelected("Again in each chapter")
	d.captions.SetChecked(true)
	d.ok.OnTapped()
	want := w.docFile.markdownPageSetup()
	want.Pics = nil
	if !reflect.DeepEqual(got, want) || got.Paper != "a5" || !got.TitlePage || !got.AltCaptions || !got.NotesPerChapter {
		t.Errorf("the terminal kept %+v, the window %+v", got, want)
	}
}
