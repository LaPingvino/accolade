// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/LaPingvino/lexington/cli"
	"github.com/LaPingvino/lexington/layout"
	"github.com/LaPingvino/lexington/lex"
)

// The script's pages as its PDF prints them: Lexington lays the script
// out with the window's job (Page Setup's paper, pagination, the name
// once in dual dialogue, the merged parentheticals, what comes back
// after (CONT'D), the locked pages, the frames) and its lines are
// counted here, so that the page count, the minutes and a scene's length
// are the printed PDF's. It takes a while (a long script about two
// seconds): it is laid out in the background, after a pause in typing,
// once per text and page setup; what asks before it lands has the
// estimate (stats.go) meanwhile.

// printedCount is a script counted as its PDF prints it.
type printedCount struct {
	Pages int // the pages after the title page
	// Rows are the rows the pages print on, the blank ones between the
	// elements among them (a page's from its top to its last line); a
	// dual dialogue's two columns are on the same rows, counted once
	Rows int
	// ActionRows and DialogueRows are the rows with action, and with a
	// name, a parenthetical or dialogue on them
	ActionRows, DialogueRows int
	// SceneRows are each scene's rows, by its heading in the order
	// printed (what is before the first heading the first scene's); nil:
	// no heading printed
	SceneRows []int
}

// countPrinted counts the lines a PDF prints (cli.Lines).
func countPrinted(lines []layout.Line) printedCount {
	var c printedCount
	// the pages: a PageBreak before each but the first
	var pages [][]layout.Line
	from := 0
	for i, l := range lines {
		if l.PageBreak {
			pages = append(pages, lines[from:i])
			from = i + 1
		}
	}
	pages = append(pages, lines[from:])
	type at struct{ page, row int }
	var heights []int // each body page's rows
	var heads []at    // the scene headings' first rows
	kind := map[at]int{}
	const action, dialogue = 1, 2
	for i, pg := range pages {
		body := slices.IndexFunc(pg, func(l layout.Line) bool { return l.Block == "" }) >= 0
		if !body && (i == 0 || len(pg) > 0) { // the title page (or none)
			continue
		}
		page, h := len(heights), 0
		last := -2 // the row of the heading line before
		for _, l := range pg {
			if l.Block != "" {
				continue
			}
			h = max(h, l.Row+1)
			here := at{page, l.Row}
			switch l.Type {
			case lex.TypeAction:
				kind[here] |= action
			case lex.TypeSpeaker, lex.TypeDialog, lex.TypeParen:
				kind[here] |= dialogue
			case lex.TypeScene:
				if l.Column == 0 && l.Row != last+1 { // (a heading wrapped goes on)
					heads = append(heads, here)
				}
				last = l.Row
			}
		}
		heights = append(heights, h)
	}
	c.Pages = len(heights)
	for _, h := range heights {
		c.Rows += h
	}
	for _, k := range kind {
		if k&dialogue != 0 {
			c.DialogueRows++
		} else {
			c.ActionRows++
		}
	}
	// rows from a to b (b after a), over the pages between them
	between := func(a, b at) int {
		if a.page == b.page {
			return b.row - a.row
		}
		n := heights[a.page] - a.row
		for p := a.page + 1; p < b.page; p++ {
			n += heights[p]
		}
		return n + b.row
	}
	if len(heads) > 0 {
		end := at{len(heights) - 1, heights[len(heights)-1]}
		c.SceneRows = make([]int, len(heads))
		for k, h := range heads {
			next := end
			if k+1 < len(heads) {
				next = heads[k+1]
			}
			c.SceneRows[k] = between(h, next)
		}
		c.SceneRows[0] += between(at{0, 0}, heads[0]) // the opening, the first scene's
	}
	return c
}

// printedLines lays text out as job prints it as a PDF (the job's
// locked pages too, as the preview's); safe in the background. Lexington
// failing is an error, not the window gone.
func printedLines(text string, job exportJob) (lines []layout.Line, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf(T("the pages could not be laid out: %v"), p)
		}
	}()
	job = withLockedPages(text, "pdf", job)
	return cli.Lines(context.Background(), job.script(text), job.options("pdf", ""))
}

// printedJob is the job the pages are counted with: Preview PDF's,
// without the revision marks (which print in the margin, the page count
// the same) or the revised pages only (the count is the script's).
func (w *MainWindow) printedJob(text string) (exportJob, string) {
	p := w.printedSetup()
	return w.outputJob(p, "pdf", text, nil), w.printedKey(p)
}

func (w *MainWindow) printedSetup() pageSetup {
	p := w.pageSetup()
	p.revisions, p.revisedOnly, p.pageColours = false, false, false
	return p
}

// printedKey is what a count is made with besides the text: the page
// setup, the script format, its language, the dual dialogue's settings.
func (w *MainWindow) printedKey(p pageSetup) string {
	l := w.lex() // (the job's: a script's carried settings over the machine's)
	return fmt.Sprintf("%v\x00%s\x00%s\x00%q\x00%v %q %v %q", p, w.scriptFormatKey(), w.language, w.sceneHeaders(),
		l.DualNames, l.ParenMerge, l.SideParen, l.DualContd)
}

// printedState is the window's last count, and the one under way.
type printedState struct {
	text, key string
	count     printedCount
	ok        bool
	estRows   int // the rows the estimate (stats.go) gave its text
	running   bool
	again     bool // a later text waits for the one under way
	timer     *uiTimer
	waiting   []func(printedCount, bool)
}

// printedPause is how long typing pauses before the pages are counted.
const printedPause = 1500 * time.Millisecond

// countPrintedPages: the pages are counted as one types (off under the
// tests but theirs, where every edit would lay them out at once; in the
// browser, where it would hold the page up, only asked for).
var countPrintedPages = !inBrowser

// printedFor is text's count, if made with the page setup now.
func (w *MainWindow) printedFor(text string) (printedCount, bool) {
	s := &w.printed
	if !s.ok || !sameString(s.text, text) {
		return printedCount{}, false
	}
	if w.printedKey(w.printedSetup()) != s.key {
		return printedCount{}, false
	}
	return s.count, true
}

// pagesShown are the pages to show for text, whose estimate (stats.go)
// is est: the PDF's (printed true); while it is being counted after an
// edit, the last count's with what the estimate grew or shrank since;
// else the estimate.
func (w *MainWindow) pagesShown(text string, est scriptCounts) (pages int, printed bool) {
	if c, ok := w.printedFor(text); ok {
		return c.Pages, true
	}
	if s := &w.printed; s.ok && s.key == w.printedKey(w.printedSetup()) && est.stats.Pages > 0 {
		grown := float64(est.rows-s.estRows) / linesPerPage
		return max(1, s.count.Pages+int(math.Round(grown))), false
	}
	return est.stats.Pages, false
}

// followPrinted counts the script's pages after a pause in typing, then
// shows them (the status bar, the Production pane).
func (w *MainWindow) followPrinted() {
	if !countPrintedPages || w.textEditor == nil || w.markdown {
		return
	}
	if _, ok := w.printedFor(w.textEditor.Text()); ok {
		cancel(&w.printed.timer)
		return
	}
	w.debounce(&w.printed.timer, printedPause, func() { w.countPrinted(nil) })
}

// withPrinted calls then with the script's count, at once when it is
// made, else once it is (ok false: it could not be).
func (w *MainWindow) withPrinted(then func(printedCount, bool)) {
	if c, ok := w.printedFor(w.textEditor.Text()); ok {
		then(c, true)
		return
	}
	cancel(&w.printed.timer)
	w.countPrinted(then)
}

// countPrinted counts the script as it is now in the background, one
// count at a time (a later text's after the one under way), then
// calls then.
func (w *MainWindow) countPrinted(then func(printedCount, bool)) {
	s := &w.printed
	if then != nil {
		s.waiting = append(s.waiting, then)
	}
	if s.running {
		s.again = true
		return
	}
	text := w.textEditor.Text()
	job, key := w.printedJob(text)
	if s.ok && sameString(s.text, text) && s.key == key {
		w.printedLanded()
		return
	}
	s.running = true
	starts := w.sceneStarts()
	type got struct {
		c    printedCount
		rows int
		err  error
	}
	inBackground(func() got {
		lines, err := printedLines(text, job)
		return got{countPrinted(lines), countScript(text, starts).rows, err}
	}, func(g got) {
		s.running = false
		if g.err == nil {
			s.text, s.key, s.count, s.estRows, s.ok = text, key, g.c, g.rows, true
		}
		if s.again { // (the same text and setup: landed at once)
			s.again = false
			w.countPrinted(nil)
			return
		}
		if g.err != nil {
			waiting := s.waiting
			s.waiting = nil
			for _, f := range waiting {
				f(printedCount{}, false)
			}
			return
		}
		w.printedLanded()
	})
}

// printedLanded shows the count made: to those waiting for it, the
// status bar and the Production pane.
func (w *MainWindow) printedLanded() {
	s := &w.printed
	waiting := s.waiting
	s.waiting = nil
	for _, f := range waiting {
		f(s.count, true)
	}
	w.updateStatusBar()
	if w.production != nil && w.paneInSight("production") {
		w.production.refresh()
	}
	if v := w.tableRead; v != nil && w.tableReadOpen() && !v.printed && v.script != nil && sameString(v.text, s.text) {
		v.printed = true // (tried: scenes not the ones printed keep their estimate)
		if v.script.withSceneRows(s.count) {
			v.estimate.SetText(v.estimateText())
		}
	}
}

// withSceneRows puts the printed rows of each scene in the table read's
// scenes, where its scenes are the headings printed (one each, in
// order), and none is a translation printed under its speech (rows the
// read leaves out); else they keep their estimate.
func (s *trScript) withSceneRows(c printedCount) bool {
	if s.translationRows {
		return false
	}
	headed := slices.IndexFunc(s.Scenes, func(sc trScene) bool { return sc.Heading != "" }) >= 0
	switch {
	case !headed && c.SceneRows == nil && len(s.Scenes) == 1:
		s.Scenes[0].Rows = c.Rows // the opening alone
		return true
	case len(c.SceneRows) != len(s.Scenes) || !headed:
		return false
	}
	for i := range s.Scenes {
		if s.Scenes[i].Heading == "" {
			return false
		}
	}
	for i := range s.Scenes {
		s.Scenes[i].Rows = c.SceneRows[i]
	}
	return true
}
