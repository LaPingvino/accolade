// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/layout"
	"github.com/LaPingvino/lexington/lex"
)

// printedOf is the window's script counted as its PDF prints it, at once.
func printedOf(t *testing.T, w *MainWindow) printedCount {
	t.Helper()
	text := w.textEditor.Text()
	job, _ := w.printedJob(text)
	lines, err := printedLines(text, job)
	if err != nil {
		t.Fatal(err)
	}
	return countPrinted(lines)
}

// dualHeavyScript is a script mostly of speeches beside their
// translation, labelled (the name once puts the labels on a row of
// their own: a page count of its own).
func dualHeavyScript() string {
	var b strings.Builder
	for i := range 30 {
		fmt.Fprintf(&b, "INT. CAFÉ %d - DAY\n\nThe café is full.\n\n", i+1)
		for range 3 {
			b.WriteString("BIZIMA (ESPERANTO)\nBonvenon al la kafejo, kie ni trinkas kafon kaj parolas Esperanton kun la tuta mondo.\n\n" +
				"BIZIMA (ENGLISH) ^\nWelcome to the café, where we drink coffee and speak Esperanto with the whole world.\n\n")
		}
		b.WriteString("She sits.\n\n")
	}
	return b.String()
}

// The page count is the PDF's: a dual-heavy script, with the name once
// and without, has as many pages as the preview's PDF draws; and the
// table read's scenes add up to its rows.
func TestPrintedPagesAsThePDF(t *testing.T) {
	text := dualHeavyScript()
	w := newTestWindow(t, text)
	old := lexSettings
	reloadLexingtonSettings() // (this test's empty configuration: DualNames off)
	t.Cleanup(func() { lexSettings = old })
	pages := map[bool]int{}
	for _, once := range []bool{false, true} {
		w.dualNames = dualNamesOff
		if once {
			w.dualNames = dualNamesOn
		}
		c := printedOf(t, w)
		d, err := drawer(text, w.outputJob(w.pageSetup(), "pdf", text, nil))(nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Pages != len(d.Pages) {
			t.Errorf("name once %v: %d pages counted, the PDF has %d", once, c.Pages, len(d.Pages))
		}
		if got := detailsOf(text, w.sceneHeaders()).withPrinted(c).Pages; got != len(d.Pages) {
			t.Errorf("name once %v: Statistics' %d pages, the PDF has %d", once, got, len(d.Pages))
		}
		pages[once] = c.Pages
		s := readTable(text, w.sceneStarts(), w.dialect(), nil)
		if !s.withSceneRows(c) {
			t.Fatalf("name once %v: the table read's %d scenes are not the %d headings printed", once, len(s.Scenes), len(c.SceneRows))
		}
		rows, _ := s.rowsOf(s.picked(trPick{To: -1}, nil))
		if rows != c.Rows {
			t.Errorf("name once %v: the scenes' rows add up to %d, the pages' %d", once, rows, c.Rows)
		}
		// a translation under its speech: the read leaves its rows out,
		// so the scenes keep their estimate
		if s := readTable(ownSpeechSample, w.sceneStarts(), w.dialect(), nil); s.withSceneRows(c) {
			t.Error("a (TRANSLATION) cue's rows put in the table read")
		}
	}
	if pages[true] == pages[false] {
		t.Errorf("the name once takes as many pages as twice (%d): the test tells nothing", pages[true])
	}
}

// The status bar has the estimate as one types, then the PDF's count
// (no ~); Statistics waits for it.
func TestPrintedPagesInTheStatusBar(t *testing.T) {
	countPrintedPages = true
	t.Cleanup(func() { countPrintedPages = false })
	text := dualHeavyScript()
	w := newTestWindow(t, text)
	w.dualNames = dualNamesOn
	want := printedOf(t, w).Pages
	w.updateStatusBar() // (laid out at once under the tests)
	if got := w.statsLabel.Text; !strings.Contains(got, TN(want, "%d page", "%d pages")) || strings.Contains(got, "~") {
		t.Errorf("the status bar %q, want the PDF's %d pages", got, want)
	}
	w.textEditor.SetText(text + "INT. GARDEN - NIGHT\n\nRain.\n")
	if c, ok := w.printedFor(w.textEditor.Text()); !ok || c.Pages < want {
		t.Errorf("after an edit: %+v %v", c, ok)
	}
	var got printedCount
	w.withPrinted(func(c printedCount, ok bool) { got = c })
	if got.Pages == 0 || got.Rows == 0 {
		t.Errorf("Statistics' count %+v", got)
	}
	// typing on: the last count, with what the estimate grew since (~)
	countPrintedPages = false
	more := w.textEditor.Text() + strings.Repeat("More action.\n\n", 110) // 220 rows: 4 pages
	w.textEditor.SetText(more)
	if n, printed := w.pagesShown(more, countsOf(more, w.sceneStarts())); printed || n != got.Pages+4 {
		t.Errorf("while typing: %d pages (printed %v), want ~%d", n, printed, got.Pages+4)
	}
	if !strings.Contains(w.statsLabel.Text, "~"+TN(got.Pages+4, "%d page", "%d pages")) {
		t.Errorf("the status bar while typing %q", w.statsLabel.Text)
	}
}

// A dual dialogue's columns are on the same rows: counted once; the
// rows between the elements count, and a wrapped heading is one scene.
func TestCountPrinted(t *testing.T) {
	ln := func(typ lex.ElementType, row, col int) layout.Line {
		return layout.Line{Type: typ, Row: row, Column: col}
	}
	lines := []layout.Line{
		{Block: "title"}, {PageBreak: true},
		ln(lex.TypeScene, 0, 0), ln(lex.TypeScene, 1, 0), // wrapped
		ln(lex.TypeAction, 3, 0),
		ln(lex.TypeSpeaker, 5, 1), ln(lex.TypeDialog, 6, 1), ln(lex.TypeSpeaker, 5, 2), ln(lex.TypeDialog, 6, 2),
		{PageBreak: true},
		ln(lex.TypeAction, 0, 0),
		ln(lex.TypeScene, 2, 0),
		ln(lex.TypeAction, 4, 0),
	}
	c := countPrinted(lines)
	if c.Pages != 2 || c.Rows != 7+5 || c.DialogueRows != 2 || c.ActionRows != 3 {
		t.Errorf("%+v", c)
	}
	if len(c.SceneRows) != 2 || c.SceneRows[0] != 7+2 || c.SceneRows[1] != 3 {
		t.Errorf("the scenes' rows %v", c.SceneRows)
	}
}

// A count is the page setup's: the name once or another dual dialogue
// setting changed, the count made before is not the one now, and the
// count made again is the PDF's.
func TestPrintedPagesFollowTheSetup(t *testing.T) {
	text := dualHeavyScript()
	w := newTestWindow(t, text)
	old := lexSettings
	reloadLexingtonSettings()
	t.Cleanup(func() { lexSettings = old })
	w.dualNames = dualNamesOff
	var before printedCount
	w.withPrinted(func(c printedCount, ok bool) { before = c })
	if _, ok := w.printedFor(text); !ok || before.Pages == 0 {
		t.Fatalf("not counted: %+v", before)
	}
	w.dualNames = dualNamesOn
	if _, ok := w.printedFor(text); ok {
		t.Error("the name once on: the count without it stands")
	}
	var after printedCount
	w.withPrinted(func(c printedCount, ok bool) { after = c })
	d, err := drawer(text, w.outputJob(w.pageSetup(), "pdf", text, nil))(nil)
	if err != nil {
		t.Fatal(err)
	}
	if after.Pages != len(d.Pages) || after.Pages == before.Pages {
		t.Errorf("the name once: %d pages counted (%d before), the PDF has %d", after.Pages, before.Pages, len(d.Pages))
	}
	lexSettings.DualContd = string(lex.DualContdName)
	if _, ok := w.printedFor(text); ok {
		t.Error("what comes back after (CONT'D) changed: the count before stands")
	}
}

// As the app has it: the count waits for a pause in typing, an edit
// while one is made gets one more, and the count that stands is the
// last text's.
func TestPrintedPagesAfterTyping(t *testing.T) {
	countPrintedPages = true
	t.Cleanup(func() { countPrintedPages = false })
	holdUI(t)
	w := newTestWindow(t, dualHeavyScript())
	realPaths(t)
	e := w.textEditor
	e.SetText(e.Text() + "INT. GARDEN - NIGHT\n\nRain.\n")
	if w.printed.timer == nil {
		t.Fatal("no count pending after an edit")
	}
	cancel(&w.printed.timer)
	w.countPrinted(nil) // (the pause over)
	if !w.printed.running {
		t.Fatal("no count under way")
	}
	e.SetText(e.Text() + "\nWind.\n")
	w.countPrinted(nil) // (another pause: waits for the one under way)
	last := e.Text()
	waitFor(t, "the last text's count", func() bool { _, ok := w.printedFor(last); return ok && !w.printed.running })
	if c, _ := w.printedFor(last); c.Pages == 0 {
		t.Errorf("%+v", c)
	}
	if !strings.Contains(w.statsLabel.Text, " pages") || strings.Contains(w.statsLabel.Text, "~") {
		t.Errorf("the status bar %q", w.statsLabel.Text)
	}
}
