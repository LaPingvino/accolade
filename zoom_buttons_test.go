// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// The buttons a user would press for Open Alone (check-likely-buttons):
// each command is in its menu, on its ribbon tab (or its More), found by
// the palette's words, on its keys and by its `:` name.
func TestZoomLikelyButtons(t *testing.T) {
	tasks := []struct {
		id, label string
		words     []string
		keys, ex  string
		menu, tab string
	}{
		{"view.openAlone", "Open Alone", []string{"open alone", "focus", "isolate"}, "Primary+Alt+Return", "open-alone", "View", "View"},
		{"view.zoomIn", "Zoom In a Level", []string{"zoom in a level", "zoom in"}, "", "zoom-in-level", "View", "View"},
		{"view.zoomOut", "Zoom Out a Level", []string{"zoom out a level", "zoom out"}, "Primary+Shift+Alt+Return", "zoom-out-level", "View", "View"},
		{"view.showAll", "Show All", []string{"show all", "whole script"}, "", "show-all", "View", "View"},
		{"view.nextPart", "Next Part", []string{"next part", "next scene"}, "Primary+Alt+Next", "next-part", "View", "View"},
		{"view.previousPart", "Previous Part", []string{"previous part", "previous scene"}, "Primary+Alt+Prior", "previous-part", "View", "View"},
		{"view.dialogueOnly", "Dialogue Only", []string{"dialogue only", "speeches", "dialog"}, "", "dialogue-only", "View", "View"},
		{"view.hideTitlePage", "Hide Title Page", []string{"hide title page", "title page"}, "", "hide-title-page", "View", "View"},
		{"source.openAlone", "Open Alone from the Source", []string{"open alone from", "open alone source"}, "Primary+Shift+Alt+O", "open-alone-from-source", "Adaptation", "Adaptation"},
	}
	w, _ := sourceWindow(t, sourceScript, sourceStory)
	r := ribbonOnFor(t, w)
	w.textEditor.SetCursorOffset(strings.Index(sourceScript, "Anna at the door"))
	w.openAloneHere() // the commands that need a part open alone can be given
	env := w.cmdEnv()
	entries := w.paletteEntries(env)
	for _, task := range tasks {
		c := commands().byID[task.id]
		if c == nil || !c.applies(env) || c.label != task.label {
			t.Errorf("%s: no such command for a screenplay", task.id)
			continue
		}
		if c.enabled != nil && !c.enabled(env) {
			t.Errorf("%s: disabled with a part open alone and a source", task.label)
		}
		if !inMenuDef(task.menu, task.id) {
			t.Errorf("%s: not in the %s menu", task.label, task.menu)
		}
		r.selectTab(task.tab)
		if b := buttonOf(r, task.id); b == nil && !inRibbonMore(task.tab, task.id) {
			t.Errorf("%s: not on the %s tab", task.label, task.tab)
		}
		for _, q := range task.words {
			m := paletteMatches(entries, q)
			if !slices.ContainsFunc(m[:min(5, len(m))], func(e paletteEntry) bool { return e.c.id == task.id }) {
				t.Errorf("the palette's %q does not find %s", q, task.label)
			}
		}
		if task.keys != "" && !slices.ContainsFunc(c.keys, func(k fyne.Shortcut) bool { return shortcutText(k) == task.keys }) {
			t.Errorf("%s: not on %s (%v)", task.label, task.keys, commandKeys(c))
		}
		if !strings.Contains(exHelpPage(), ":"+task.ex+"**") {
			t.Errorf("%s: no :%s", task.label, task.ex)
		}
	}
	// the cards' switch, while they are in front
	w.toggleCards()
	w.ribbonRefresh()
	env = w.cmdEnv()
	for _, id := range []string{"cards.tapSelect", "cards.tapJump", "cards.tapOpen"} {
		c := commands().byID[id]
		if !c.applies(env) || !inMenuDef("Cards", id) || (buttonOf(r, id) == nil && !inRibbonMore("Cards", id)) {
			t.Errorf("%s: not in the Cards menu and tab", id)
		}
	}
}

// actionItem is the menu bar's item labelled label that does something
// (not a submenu's title), in submenus too.
func actionItem(t *testing.T, w *MainWindow, label string) *fyne.MenuItem {
	t.Helper()
	var find func(items []*fyne.MenuItem) *fyne.MenuItem
	find = func(items []*fyne.MenuItem) *fyne.MenuItem {
		for _, it := range items {
			if it.Label == label && it.Action != nil {
				return it
			}
			if it.ChildMenu != nil {
				if f := find(it.ChildMenu.Items); f != nil {
					return f
				}
			}
		}
		return nil
	}
	for _, m := range w.fyneWindow.MainMenu().Items {
		if it := find(m.Items); it != nil {
			return it
		}
	}
	t.Fatalf("no menu item %q", label)
	return nil
}

// itemLabelled is the menu item labelled label among items.
func itemLabelled(t *testing.T, items []*fyne.MenuItem, label string) *fyne.MenuItem {
	t.Helper()
	for _, it := range items {
		if it.Label == label {
			return it
		}
	}
	t.Fatalf("no %q among %d items", label, len(items))
	return nil
}

// Open Alone, every route: the menu, its keys, the palette, the `:` line,
// vim's zi (twice: Act One, then the scene), the outline's button and a
// row's menu, a card tapped in the Open Alone mode and a card's menu.
// Each opens INT. BARN alone.
func TestZoomOpenAloneRoutes(t *testing.T) {
	routes := map[string]func(t *testing.T, w *MainWindow){
		"menu":    func(t *testing.T, w *MainWindow) { actionItem(t, w, "Open Alone").Action() },
		"keys":    func(t *testing.T, w *MainWindow) { typeShortcut(w, cmd("view.openAlone").keys[0]) },
		"palette": func(t *testing.T, w *MainWindow) { runPaletteFirst(w, "open alone") },
		"ex":      func(t *testing.T, w *MainWindow) { w.runEx("open-alone") },
		"vim": func(t *testing.T, w *MainWindow) {
			w.settings.SetString("editor-keys", "vim")
			t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
			w.applyEditorSettings()
			vimKeys(w.textEditor, "<esc>zizi")
		},
		"outline": func(t *testing.T, w *MainWindow) {
			w.togglePane("outline")
			o := w.outline
			o.refresh()
			id := slices.IndexFunc(o.items, func(it outlineItem) bool { return it.Text == "INT. BARN - DAY" })
			row := o.list.CreateItem()
			o.list.UpdateItem(id, row)
			right := row.(*dragRow).content.Objects[2].(*fyne.Container)
			test.Tap(right.Objects[2].(*widget.Button))
		},
		"outlineMenu": func(t *testing.T, w *MainWindow) {
			itemLabelled(t, w.partMenuItems(lineWith(t, w, "INT. BARN"), false), "Open Alone").Action()
		},
		"card": func(t *testing.T, w *MainWindow) {
			w.toggleCards()
			w.setCardsTap("open")
			test.Tap(w.cards.tap.Objects[3].(*widget.Button)) // the switch's Open Alone: the same
			i := slices.IndexFunc(w.cards.items, func(it outlineItem) bool { return it.Text == "INT. BARN - DAY" })
			test.Tap(w.cards.card(i))
		},
		"cardMenu": func(t *testing.T, w *MainWindow) {
			w.toggleCards()
			items := w.partMenuItems(lineWith(t, w, "INT. BARN"), true)
			if items[0].Label != "Select" || items[1].Label != "Go To" {
				t.Errorf("a card's menu: %q, %q", items[0].Label, items[1].Label)
			}
			itemLabelled(t, items, "Open Alone").Action()
		},
	}
	for name, route := range routes {
		t.Run(name, func(t *testing.T) {
			w := zoomWindow(t)
			putCursor(t, w, "Rain on the roof.")
			route(t, w)
			if !w.zoom.on {
				t.Fatalf("nothing open alone (status %q)", w.statusText())
			}
			if !w.scriptInMain() {
				t.Error("the script not in front")
			}
			zoomShows(t, w, []string{"INT. BARN", "Rain on the roof."}, []string{"# Act One", "EXT. FIELD"})
		})
	}
}

// The way back and on, every route: Next Part by its keys, the palette,
// the `:` line, the breadcrumb's button, vim's and helix's ]z; Zoom Out
// by the breadcrumb's crumb, its keys, vim's zu; Show All by the bar,
// the `:` line, vim's zU.
func TestZoomPagingRoutes(t *testing.T) {
	next := map[string]func(w *MainWindow){
		"keys":    func(w *MainWindow) { typeShortcut(w, cmd("view.nextPart").keys[0]) },
		"palette": func(w *MainWindow) { runPaletteFirst(w, "next part") },
		"ex":      func(w *MainWindow) { w.runEx("next-part") },
		"bar":     func(w *MainWindow) { test.Tap(zoomBarButton(w, "Next Part")) },
		"vim":     func(w *MainWindow) { vimKeys(w.textEditor, "<esc>]z") },
		"helix":   func(w *MainWindow) { vimKeys(w.textEditor, "<esc>]z") },
	}
	for name, route := range next {
		t.Run("next-"+name, func(t *testing.T) {
			w := zoomWindow(t)
			if name == "vim" || name == "helix" {
				w.settings.SetString("editor-keys", name)
				t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
				w.applyEditorSettings()
			}
			putCursor(t, w, "Rain on the roof.")
			w.openAloneHere()
			route(w)
			zoomShows(t, w, []string{"EXT. FIELD", "Wind."}, []string{"INT. BARN"})
		})
	}
	out := map[string]func(t *testing.T, w *MainWindow){
		"crumb": func(t *testing.T, w *MainWindow) { test.Tap(zoomBarButton(w, "Zoom out to Act One")) },
		"keys":  func(t *testing.T, w *MainWindow) { typeShortcut(w, cmd("view.zoomOut").keys[0]) },
		"bar":   func(t *testing.T, w *MainWindow) { test.Tap(zoomBarButton(w, "Zoom Out")) },
		"ex":    func(t *testing.T, w *MainWindow) { w.runEx("zoom-out-level") },
		"vim": func(t *testing.T, w *MainWindow) {
			w.settings.SetString("editor-keys", "vim")
			t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
			w.applyEditorSettings()
			vimKeys(w.textEditor, "<esc>zu")
		},
	}
	for name, route := range out {
		t.Run("out-"+name, func(t *testing.T) {
			w := zoomWindow(t)
			putCursor(t, w, "Rain on the roof.")
			w.openAloneHere()
			route(t, w)
			zoomShows(t, w, []string{"# Act One", "INT. BARN", "EXT. FIELD"}, []string{"# Act Two"})
		})
	}
	all := map[string]func(t *testing.T, w *MainWindow){
		"bar":    func(t *testing.T, w *MainWindow) { test.Tap(zoomBarButton(w, "Show All")) },
		"script": func(t *testing.T, w *MainWindow) { test.Tap(zoomBarButton(w, "Zoom out to Script")) },
		"ex":     func(t *testing.T, w *MainWindow) { w.runEx("show-all") },
		"menu":   func(t *testing.T, w *MainWindow) { actionItem(t, w, "Show All").Action() },
		"vim": func(t *testing.T, w *MainWindow) {
			w.settings.SetString("editor-keys", "vim")
			t.Cleanup(func() { w.settings.SetString("editor-keys", "standard") })
			w.applyEditorSettings()
			vimKeys(w.textEditor, "<esc>zU")
		},
		"goTo": func(t *testing.T, w *MainWindow) { // a row of the outline tapped: Go To, the whole script
			w.togglePane("outline")
			w.outline.refresh()
			w.outline.goTo(lineWith(t, w, "INT. HOUSE"))
		},
	}
	for name, route := range all {
		t.Run("all-"+name, func(t *testing.T) {
			w := zoomWindow(t)
			putCursor(t, w, "Rain on the roof.")
			w.zoomDialogue()
			route(t, w)
			if w.zoom.on {
				t.Fatal("still open alone")
			}
			zoomShows(t, w, []string{"Title:", "INT. BARN", "Anna looks up.", "Dark."}, nil)
		})
	}
}

// zoomBarButton is the breadcrumb bar's button named name.
func zoomBarButton(w *MainWindow, name string) *widget.Button {
	var found *widget.Button
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		switch v := o.(type) {
		case *widget.Button:
			if v.Text == name || fyne.AccessibleLabel(v) == name {
				found = v
			}
		case *fyne.Container:
			for _, c := range v.Objects {
				walk(c)
			}
		case *container.Scroll:
			walk(v.Content)
		}
	}
	walk(w.zoomBarOf().box)
	return found
}

// The cards' switch: Select stays on the cards with the card current,
// Jump goes to the script whole, Open Alone opens it alone; the choice is
// kept, and the tab's commands and the switch agree.
func TestCardsTapModes(t *testing.T) {
	w := zoomWindow(t)
	w.toggleCards()
	c := w.cards
	field := slices.IndexFunc(c.items, func(it outlineItem) bool { return it.Text == "EXT. FIELD - DAY" })
	house := slices.IndexFunc(c.items, func(it outlineItem) bool { return it.Text == "INT. HOUSE - NIGHT" })
	test.Tap(c.tap.Objects[1].(*widget.Button)) // Select
	if w.cardsTap() != "select" || !cmd("cards.tapSelect").checked(w) {
		t.Fatalf("the switch says %q", w.cardsTap())
	}
	test.Tap(c.card(field))
	if !w.cardsShown() || c.lit != field {
		t.Errorf("Select: the cards in front %v, the current card %d (want %d)", w.cardsShown(), c.lit, field)
	}
	cmd("cards.tapOpen").run(w)
	if c.tap.Objects[3].(*widget.Button).Importance != widget.HighImportance {
		t.Error("the switch does not show Open Alone")
	}
	test.Tap(c.card(house))
	if !w.zoom.on || !w.scriptInMain() {
		t.Fatal("Open Alone: not open alone")
	}
	zoomShows(t, w, []string{"INT. HOUSE"}, []string{"EXT. FIELD"})
	w.toggleCards()
	test.Tap(w.cards.tap.Objects[2].(*widget.Button)) // Jump
	test.Tap(w.cards.card(field))
	if w.zoom.on || !w.scriptInMain() || !strings.HasPrefix(zoomCursorText(w), "EXT. FIELD") {
		t.Errorf("Jump: zoomed %v, on %q", w.zoom.on, zoomCursorText(w))
	}
	if got := w.settings.GetString(cardsTapPref); got != "jump" {
		t.Errorf("kept %q", got)
	}
}

// From the source: its Open Alone button and its menu open the deepest
// part using the words at the source's cursor; Go to from there shows the
// whole script; the source's cursor at rest does not move the zoom.
func TestZoomFromSource(t *testing.T) {
	w, _ := sourceWindow(t, sourceScript, sourceStory)
	s := w.sourcePane()
	selectSource(t, s, "Anna called")
	if s.alone.Disabled() {
		t.Fatal("Open Alone disabled with words a scene uses")
	}
	test.Tap(s.alone)
	if !w.zoom.on {
		t.Fatalf("nothing open alone (%q)", w.statusText())
	}
	zoomShows(t, w, []string{"EXT. GARDEN"}, []string{"INT. HOUSE"})
	w.zoomShowAll()
	selectSource(t, s, "Anna called")
	itemLabelled(t, s.readerItems(), "Open EXT. GARDEN - NIGHT Alone").Action()
	zoomShows(t, w, []string{"EXT. GARDEN"}, []string{"INT. HOUSE"})
	selectSource(t, s, "She opened the door")
	s.reader.SetCursorOffset(s.reader.Buffer().Cursor()) // the cursor at rest, no selection
	s.followSourceCursor()
	zoomShows(t, w, []string{"EXT. GARDEN"}, []string{"INT. HOUSE"})
	selectSource(t, s, "She opened the door")
	itemLabelled(t, s.readerItems(), "Go to INT. HOUSE - NIGHT").Action()
	if w.zoom.on {
		t.Error("Go to left the part open alone")
	}
	cmd("source.openAlone").run(w)
	zoomShows(t, w, []string{"INT. HOUSE"}, []string{"EXT. GARDEN"})
}
