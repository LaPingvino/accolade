// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// The buttons a user would press for each adapting task all lead there
// (check-likely-buttons): link the selection to the cursor's part, show
// the part's stretch in the source, go from the source to the script,
// start from the story's chapters. Each is in the Adaptation menu, on the
// Adaptation tab, found by the palette's words, on its keys and by its
// `:` name.
func TestAdaptLikelyButtons(t *testing.T) {
	tasks := []struct {
		id    string
		label string
		words []string // what a user may type in the palette
		keys  string   // its shortcut, "" none
		ex    string   // its `:` name
		menu  string
	}{
		{"source.link", "Link Selection Here", []string{"link selection", "link source", "link to source"}, "Primary+Alt+K", "link-selection-here", "Adaptation"},
		{"source.newScene", "New Scene from Selection", []string{"new scene from", "scene from selection"}, "Primary+Alt+A", "new-scene-from-selection", "Adaptation"},
		{"source.show", "Show in the Source", []string{"show in source", "in the source"}, "Primary+Alt+S", "show-in-source", "Adaptation"},
		{"source.goScene", "Go to the Script from the Source", []string{"go to script", "from the source"}, "Primary+Alt+O", "go-to-script", "Adaptation"},
		{"source.sections", "Source Headings as Sections", []string{"headings as sections", "chapters"}, "", "source-headings-as-sections", "Adaptation"},
	}
	w, _ := sourceWindow(t, sourceScript, sourceStory)
	r := ribbonOnFor(t, w)
	r.selectTab("Adaptation")
	env := w.cmdEnv()
	entries := w.paletteEntries(env)
	for _, task := range tasks {
		c := commands().byID[task.id]
		if c == nil || !c.applies(env) || c.label != task.label {
			t.Errorf("%s: no such command for a screenplay with a source", task.id)
			continue
		}
		if !inMenuDef(task.menu, task.id) {
			t.Errorf("%s: not in the %s menu", task.label, task.menu)
		}
		if b := buttonOf(r, task.id); b == nil && !inRibbonMore("Adaptation", task.id) {
			t.Errorf("%s: not on the Adaptation tab", task.label)
		}
		for _, q := range task.words {
			m := paletteMatches(entries, q)
			if !slices.ContainsFunc(m[:min(5, len(m))], func(e paletteEntry) bool { return e.c.id == task.id }) {
				t.Errorf("the palette's %q does not find %s", q, task.label)
			}
		}
		if task.keys != "" && !slices.ContainsFunc(c.keys, func(k fyne.Shortcut) bool { return shortcutText(k) == task.keys }) {
			t.Errorf("%s: not on %s", task.label, task.keys)
		}
		if !strings.Contains(exHelpPage(), ":"+task.ex+"**") {
			t.Errorf("%s: no :%s", task.label, task.ex)
		}
	}
	if !inMenuDef("File", "file.startScreenplay") && !slices.ContainsFunc(w.fyneWindow.MainMenu().Items[0].Items, func(it *fyne.MenuItem) bool { return it.Label == startScreenplayLabel }) {
		t.Error("File has no " + startScreenplayLabel)
	}
}

// Linking, every route: the pane's Link, the right-click menu in the
// source, the keyboard, the menu's command, the palette, the `:` line.
// Each links the words selected in the source to the cursor's part.
func TestAdaptLinkRoutes(t *testing.T) {
	script := "INT. HOUSE - NIGHT\n\nAnna waits.\n"
	routes := map[string]func(w *MainWindow, s *sourcePane){
		"pane": func(w *MainWindow, s *sourcePane) { test.Tap(s.link) },
		"rightClick": func(w *MainWindow, s *sourcePane) {
			for _, it := range s.readerItems() {
				if it.Label == "Link Selection Here" && !it.Disabled {
					it.Action()
				}
			}
		},
		"keys": func(w *MainWindow, s *sourcePane) {
			w.fyneWindow.Canvas().Focus(s.reader)
			typeShortcut(w, cmd("source.link").keys[0])
		},
		"menu":    func(w *MainWindow, s *sourcePane) { menuItemByLabel(t, w, "Link Selection Here").Action() },
		"palette": func(w *MainWindow, s *sourcePane) { runPaletteFirst(w, "link selection here") },
		"ex":      func(w *MainWindow, s *sourcePane) { w.runEx("link-selection-here") },
	}
	for name, route := range routes {
		t.Run(name, func(t *testing.T) {
			w, _ := sourceWindow(t, script, sourceStory)
			s := w.sourcePane()
			w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineEnd(lineWith(t, w, "Anna waits.")))
			selectSource(t, s, "Anna called")
			route(w, s)
			l := w.textEditor.Buffer().Line(lineWith(t, w, "Anna waits."))
			if !strings.Contains(l, "[[from: #:~:text=") {
				t.Fatalf("not linked: %q (status %q)", l, w.statusText())
			}
			if lit, _ := litText(s); !slices.Contains(lit, "Anna called") {
				t.Errorf("its words are not lit: %q", lit)
			}
		})
	}
}

// From the script to the source, every route: the menu's command, its
// keys, the palette, the `:` line, a card's stretch, the outline's row.
func TestAdaptShowRoutes(t *testing.T) {
	script := "INT. HOUSE - NIGHT\n\nAnna waits. [[from: #:~:text=Anna called]]\n\nINT. GARDEN - DAY\n\nRain.\n"
	routes := map[string]func(w *MainWindow, s *sourcePane){
		"menu":    func(w *MainWindow, s *sourcePane) { menuItemByLabel(t, w, "Show in the Source").Action() },
		"keys":    func(w *MainWindow, s *sourcePane) { typeShortcut(w, cmd("source.show").keys[0]) },
		"palette": func(w *MainWindow, s *sourcePane) { runPaletteFirst(w, "show in the source") },
		"ex":      func(w *MainWindow, s *sourcePane) { w.runEx("show-in-source") },
		"span": func(w *MainWindow, s *sourcePane) { // the cards' and outline's "↗ …"
			line := lineWith(t, w, "INT. HOUSE")
			l := w.sourceSpanLabels()[line]
			if !strings.Contains(l, "Anna called") {
				t.Fatalf("the scene's stretch reads %q", l)
			}
			test.Tap(sourceSpanLink(w, line, l))
		},
	}
	for name, route := range routes {
		t.Run(name, func(t *testing.T) {
			w, _ := sourceWindow(t, script, sourceStory)
			s := w.sourcePane()
			at := lineWith(t, w, "Anna waits.")
			if name == "span" {
				at = lineWith(t, w, "Rain.") // the link takes the cursor there
			}
			w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(at))
			s.reader.SetCursorOffset(0)
			route(w, s)
			if got := s.reader.Buffer().SelectedText(); got != "Anna called" {
				t.Errorf("selected %q in the source (status %q)", got, w.statusText())
			}
		})
	}
}

// From the source to the script, every route: Enter in the source, the
// menu's command, its keys, the palette, the "Used in" button, the tag
// after the paragraph, and the source's cursor at rest.
func TestAdaptGoRoutes(t *testing.T) {
	script := "Title: T\n\nINT. HOUSE - NIGHT\n\nAnna waits. [[from: #:~:text=Anna called]]\n\nINT. GARDEN - DAY\n\nRain.\n"
	routes := map[string]func(w *MainWindow, s *sourcePane){
		"enter":   func(w *MainWindow, s *sourcePane) { s.reader.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn}) },
		"menu":    func(w *MainWindow, s *sourcePane) { menuItemByLabel(t, w, "Go to the Script from the Source").Action() },
		"keys":    func(w *MainWindow, s *sourcePane) { typeShortcut(w, cmd("source.goScene").keys[0]) },
		"palette": func(w *MainWindow, s *sourcePane) { runPaletteFirst(w, "go to the script from the source") },
		"used": func(w *MainWindow, s *sourcePane) {
			if len(s.used.Objects) < 2 {
				t.Fatal("no Used in")
			}
			test.Tap(s.used.Objects[1].(*widget.Button))
		},
		"tag": func(w *MainWindow, s *sourcePane) {
			p := passageNamed(t, s.passages, `"Who's`)
			tags := s.usedTags()
			line := s.text.lines[p+1] - 2
			if tags[line].Label != "← INT. HOUSE - NIGHT" {
				t.Fatalf("tags %v", tags)
			}
			s.tagTapped(line, fyne.Position{})
		},
		"rest": func(w *MainWindow, s *sourcePane) { s.followSourceCursor() },
	}
	for name, route := range routes {
		t.Run(name, func(t *testing.T) {
			w, _ := sourceWindow(t, script, sourceStory)
			s := w.sourcePane()
			w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(lineWith(t, w, "Rain.")))
			caretSource(t, s, "Anna called") // at rest: it may take the script there already
			rain := lineWith(t, w, "Rain.")
			s.jumping = true // the script's cursor put back, the source's left where it is
			w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(rain))
			s.jumping = false
			if cursorLine(w) != rain || !slices.Contains(s.usedHere(), s.tree.at(lineWith(t, w, "INT. HOUSE"))) {
				t.Fatalf("not set up: line %d, used %v", cursorLine(w), s.usedHere())
			}
			w.fyneWindow.Canvas().Focus(s.reader)
			route(w, s)
			if got := cursorLine(w); got != lineWith(t, w, "INT. HOUSE") {
				t.Errorf("the script's cursor on line %d (status %q)", got, w.statusText())
			}
		})
	}
}

// Link an act to a block, then refine: in a scene inside the act, a tap
// in the act's block leaves the cursor in the scene (it is in a part
// using those words already), and a sentence linked there is the scene's.
// The scene lights its sentence, the act's block fainter around it.
func TestAdaptRefineAct(t *testing.T) {
	script := "Title: T\n\n# Act One\n\nINT. HOUSE - NIGHT\n\nAnna waits.\n\n# Act Two\n\nEXT. GARDEN - DAY\n\nFrost.\n"
	w, _ := sourceWindow(t, script, sourceStory)
	s := w.sourcePane()
	// the act: the first chapter, a rough block
	w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(lineWith(t, w, "# Act One")))
	selectSource(t, s, "She opened the door to the garden and stepped out into the rain.\n\n\"Who's there?\" Anna called, but nobody answered.")
	w.linkToSource()
	if l := w.textEditor.Buffer().Line(lineWith(t, w, "# Act One")); !strings.HasPrefix(l, "# Act One [[from: #:~:text=") {
		t.Fatalf("the act's link is not on its heading: %q", l)
	}
	// into the scene; the source's cursor in the act's block: it stays
	scene := lineWith(t, w, "Anna waits.")
	w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(scene))
	if _, soft := litText(s); len(soft) != 1 || !strings.HasPrefix(soft[0], "She opened") {
		t.Errorf("the scene shows no act around it: %q", soft)
	}
	caretSource(t, s, "the garden and stepped")
	s.followSourceCursor()
	if cursorLine(w) != scene {
		t.Fatalf("a tap in the act's block took the cursor to line %d", cursorLine(w))
	}
	selectSource(t, s, "stepped out into the rain")
	w.linkToSource()
	tr := s.tree
	k := tr.at(cursorLine(w))
	if tr.nodes[k].Kind != nodeScene || len(tr.nodes[k].Links) != 1 {
		t.Fatalf("the sentence's link went to %+v", tr.nodes[k])
	}
	lit, soft := litText(s)
	if len(lit) != 1 || lit[0] != "stepped out into the rain." || len(soft) != 1 || !strings.HasPrefix(soft[0], "She opened") {
		t.Errorf("the scene lights %q, around it %q", lit, soft)
	}
	shotAdapt(t, w, "refine-scene") // the scene's sentence, the act's block around it
	// the act's heading lights its whole block, the scene's sentence in it
	w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(lineWith(t, w, "# Act One")))
	if lit, _ := litText(s); len(lit) != 2 {
		t.Errorf("the act lights %q", lit)
	}
	// from the source's sentence: the deepest part, the scene, first
	w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(lineWith(t, w, "Frost.")))
	caretSource(t, s, "out into the rain")
	s.followSourceCursor()
	if got := cursorLine(w); got != lineWith(t, w, "INT. HOUSE") {
		t.Errorf("at rest in the sentence: line %d", got)
	}
	if n := len(s.used.Objects); n != 3 { // "Used in:", the scene, the act
		t.Errorf("used: %d", n)
	}
	// a beat's link goes on its line, and is the beat's
	w.textEditor.SetText(script + "\n= The frost comes.\n")
	w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineEnd(lineWith(t, w, "= The frost")))
	selectSource(t, s, "white with frost")
	w.linkToSource()
	if l := w.textEditor.Buffer().Line(lineWith(t, w, "= The frost")); !strings.HasPrefix(l, "= The frost comes. [[from: #:~:text=") {
		t.Errorf("the beat's link: %q", l)
	}
	if k := s.tree.at(lineWith(t, w, "= The frost")); s.tree.nodes[k].Kind != nodeBeat || len(s.tree.nodes[k].Links) != 1 {
		t.Errorf("the beat owns %+v", s.tree.nodes[k])
	}
}

// Starting top-down: the story's chapters as sections, each linked to
// its chapter; a section renamed keeps its stretch.
func TestAdaptTopDown(t *testing.T) {
	w, _ := sourceWindow(t, "Title: The Garden\n", sourceStory)
	s := w.sourcePane()
	if !s.prompt.box.Visible() {
		t.Fatal("not offered to start from the source")
	}
	test.Tap(s.prompt.yes)
	replaceText(t, w, "## Chapter 1 ", "## The Rain ")
	line := lineWith(t, w, "## The Rain")
	w.textEditor.SetCursorOffset(w.textEditor.Buffer().LineStart(line))
	lit, _ := litText(s)
	if len(lit) != 1 || !strings.HasPrefix(lit[0], "Chapter 1") || strings.Contains(lit[0], "Chapter 2") {
		t.Errorf("the renamed section lights %q", lit)
	}
	if l := w.sourceSpanLabels()[line]; !strings.Contains(l, "Chapter 1") || !strings.Contains(l, "%") {
		t.Errorf("its stretch reads %q", l)
	}
	shotAdapt(t, w, "top-down")
}

// runPaletteFirst runs the palette's first match for q, as typing it and
// Enter do.
func runPaletteFirst(w *MainWindow, q string) {
	m := paletteMatches(w.paletteEntries(w.cmdEnv()), q)
	if len(m) > 0 {
		m[0].c.run(w)
	}
}

// shotAdapt writes the window, the source pane beside the outline, as
// ~/Projects/.gotmp/adapt/name.png when SHOT_DIR is set.
func shotAdapt(t *testing.T, w *MainWindow, name string) {
	t.Helper()
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		return
	}
	w.fyneWindow.Resize(fyne.NewSize(1280, 1000))
	if !w.paneInSight("outline") {
		w.togglePane("outline")
	}
	w.sourcePane().follow()
	shotTo(t, w, "adapt-"+name)
}

// inRibbonMore tells whether a ribbon tab has command id among a group's
// less common ones (its ⋯).
func inRibbonMore(tab, id string) bool {
	for _, t := range commands().ribbon {
		if t.title != tab {
			continue
		}
		for _, g := range t.groups {
			if slices.ContainsFunc(append(slices.Clone(g.homes), g.more...), func(h home) bool { return h.id == id }) {
				return true
			}
		}
	}
	return false
}
