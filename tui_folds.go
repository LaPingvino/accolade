// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
)

// Folding and Open Alone in the terminal (docs/TUI.md): the window's
// folds (editor_folds.go, block_folds.go) and its zoom (zoom.go) on the
// terminal's editor. The headless editor lays the folded lines out of
// its rows as the window's does, the folded heading drawn with " …"
// after it and a folded block as its summary (tui_term.go); the cursor
// getting into a fold opens it, and never rests on a line out of sight
// (a part open alone, the title page hidden). The part open alone is
// named on the info row, as the window's bar over the editor names it.

// tuiFoldRuns are the View menu's folding and Open Alone in the terminal.
func tuiFoldRuns() map[string]func(t *tuiSession, arg string) error {
	folding := func(do func(f *folds)) func(t *tuiSession, _ string) error {
		return func(t *tuiSession, _ string) error { do(t.folds); return nil }
	}
	zoom := func(do func(z zm)) func(t *tuiSession, _ string) error {
		return func(t *tuiSession, _ string) error {
			if t.markdown {
				return errors.New(T("Open Alone works in a screenplay"))
			}
			do(zm{t})
			return nil
		}
	}
	return map[string]func(t *tuiSession, arg string) error{
		"view.foldHere":      folding(func(f *folds) { f.fold(false, true) }),
		"view.foldSections":  folding(func(f *folds) { f.foldOverview(f.outline()) }),
		"view.headingsOnly":  folding((*folds).foldHeadings),
		"view.unfoldAll":     folding(func(f *folds) { f.foldAll(true) }),
		"view.openAlone":     zoom(zm.openAloneHere),
		"view.zoomIn":        zoom(zm.zoomIn),
		"view.zoomOut":       zoom(zm.zoomOut),
		"view.showAll":       zoom(zm.zoomShowAll),
		"view.nextPart":      zoom(func(z zm) { z.zoomPage(1) }),
		"view.previousPart":  zoom(func(z zm) { z.zoomPage(-1) }),
		"view.dialogueOnly":  zoom(zm.zoomDialogue),
		"view.hideTitlePage": zoom(zm.toggleTitleHidden),
	}
}

// attachFolds gives the terminal's editor the window's folds and Open
// Alone, and vim's z keys.
func (t *tuiSession) attachFolds() {
	e := t.ed
	t.folds = newFolds(t, e, func(text string) []outlineItem {
		if t.markdown {
			return markdownOutline(text)
		}
		return outlineOf(text, t.sceneStarts())
	})
	t.folds.blocks = true // Accolade's own blocks fold away (block_folds.go)
	e.Headings = nil      // no fold marks' column: the folded heading's " …" says it
	e.Hidden = func() [][2]int { return zm{t}.zoomHidden() }
	e.OnHidden = func(line int) bool { return zm{t}.zoomReach(line) }
	e.OnPageEdge = func(dir int) bool { return zm{t}.pageEdge(dir) }
	t.vim.fold = func(c rune) {
		f := t.folds
		switch c {
		case 'a':
			f.fold(false, true)
		case 'c':
			f.fold(false, false)
		case 'o':
			f.fold(true, false)
		case 'R':
			f.foldAll(true)
		case 'M':
			f.foldAll(false)
		case 'i':
			zm{t}.zoomIn()
		case 'u':
			zm{t}.zoomOut()
		case 'U':
			zm{t}.zoomShowAll()
		}
	}
}

// org is evil-org's keys in the terminal, as the window's (org.go):
// Tab and Shift+Tab cycle folds, gj gk the next and previous heading,
// gh the section around, gl the first heading inside, gs the scene's
// guessed link, and the Alt structural moves. Only gj and gk were wired
// before: Tab, Shift+Tab, gh, gl, gs and Alt+j/k/h/l did nothing in
// vim and helix keys here, though the help says they fold and move.
func (t *tuiSession) org(cmd string) bool {
	items := t.outline()
	line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	i := t.folds.cursorItem(items)
	goTo := func(j int) bool {
		if j < 0 || j >= len(items) {
			t.setStatus(T("No heading there"))
			return true
		}
		t.goToLine(items[j].Line)
		return true
	}
	switch cmd {
	case "tab":
		if i >= 0 && items[i].Line == line {
			t.folds.cycleAt(line)
		}
		return true
	case "stab":
		return t.folds.cycleAll()
	case "gj":
		return goTo(slices.IndexFunc(items, func(it outlineItem) bool { return it.Line > line }))
	case "gk":
		if i >= 0 && items[i].Line == line {
			i--
		}
		return goTo(i)
	case "gh": // the section around
		if i >= 0 {
			for j := i - 1; j >= 0; j-- {
				if !items[j].Scene && items[j].Level < items[i].Level {
					return goTo(j)
				}
			}
		}
		return goTo(-1)
	case "gs": // the cursor's scene's guessed link: its menu (tui_source.go)
		t.linkGuessHere()
		return true
	case "gl": // the first heading inside
		if i >= 0 && i+1 < len(items) && items[i+1].Level > items[i].Level {
			return goTo(i + 1)
		}
		return goTo(-1)
	}
	if op, ok := orgMoves[cmd]; ok { // the structural moves
		structDoIn(t, op)
		return true
	}
	return false
}

// foldsAnew forgets the folds: another document came.
func (t *tuiSession) foldsAnew() {
	if f := t.folds; f != nil {
		f.on, f.opened, f.state = nil, nil, foldShown
	}
}

// The terminal as the folds' and the zoom's front end (foldHost,
// zoomHost): no bar to show, the commands' states asked as they are
// drawn.

func (t *tuiSession) zoomChanged()     {}
func (t *tuiSession) zoomBarShow()     {}
func (t *tuiSession) zoomEditor() bool { return !t.markdown }

func (t *tuiSession) blockSummary(b *blockFold, text, inside string) string {
	return blockSummaryOf(b, text, inside, t.sourceName(t.sourceRef()), 0)
}

// foldInclude lists the file an include on line names, to read.
func (t *tuiSession) foldInclude(line int) bool {
	if t.markdown {
		return false
	}
	inc, ok := includeAt(t.ed.Text(), line)
	if !ok {
		return false
	}
	full := t.includeFull(inc.path)
	if full == "" {
		t.setStatus(T("The script is not saved: %s is read from the script's folder once it is.", inc.path))
		return true
	}
	text, err := readIncludeText(full)
	if err != nil {
		t.setStatus(T("%s cannot be read: %s\n\nIt is read from the script's folder, %s. Printed, the script has a line saying it is not there.", inc.path, err.Error(), filepath.Dir(full)))
		return true
	}
	l := &tuiList{title: inc.path}
	for _, row := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		l.rows = append(l.rows, tuiRow{text: row})
	}
	t.showList(l)
	return true
}

// zoomSaid is the part open alone, as the info row names it ("" none).
func (t *tuiSession) zoomSaid() string {
	if !t.zoom.on {
		return ""
	}
	names, _ := zm{t}.crumbs()
	return T("Open alone: %s", strings.Join(names, " › "))
}
