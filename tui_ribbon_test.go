// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

// newRibbonTUI is a test terminal with the Ribbon look.
func newRibbonTUI(t *testing.T, text string, cols, rows int) (*tuiTerm, tcell.SimulationScreen) {
	t.Helper()
	m, s := newTestTUI(t, text, "standard", cols, rows)
	m.t.settings.SetString(lookPref, "ribbon")
	return m, s
}

// ribbonAt puts the keyboard on the chosen tab's button of command id.
func ribbonAt(t *testing.T, m *tuiTerm, tab, id string) {
	t.Helper()
	m.t.ribbonTab = tab
	v := m.t.ribbonView()
	for i, b := range v.buttons {
		if b.c != nil && b.c.id == id {
			m.t.ribbon.onTabs, m.t.ribbon.btn = false, i
			return
		}
	}
	t.Fatalf("%s: no button %s", tab, id)
}

// F10 opens the ribbon with the Ribbon look: the tabs in a row, the
// chosen tab's groups under them, said on the status line; the arrows
// move, Escape goes back to the tab row and then out; F9 is the menu bar.
func TestTUIRibbon(t *testing.T) {
	m, s := newRibbonTUI(t, "INT. BARN - DAY\n\nRain.\n", 120, 30)
	tuiType(m, "<F10>")
	if m.t.ribbon == nil || m.t.menu != nil {
		t.Fatal("F10 with the Ribbon look: no ribbon")
	}
	top := screenText(s)[0]
	for _, want := range []string{T("File"), T("Write"), T("View"), " " + T("Menus")} {
		if !strings.Contains(top, want) {
			t.Errorf("the tab row has no %q: %q", want, top)
		}
	}
	if !strings.Contains(m.t.status, T("%s tab", T("Write"))) {
		t.Errorf("the tab chosen is not said: %q", m.t.status)
	}
	if !onScreen(s, T("Element")+":") || !onScreen(s, T(elementTransition)) {
		t.Errorf("the Write tab's groups are not shown:\n%s", strings.Join(screenText(s), "\n"))
	}
	tuiType(m, "<Down>")
	if m.t.ribbon.onTabs || !strings.Contains(m.t.status, T("Write")+" > "+T("Element")+" > ") {
		t.Errorf("Down: not on the first button: %q", m.t.status)
	}
	tuiType(m, "<Right>")
	if m.t.ribbon.btn != 1 {
		t.Errorf("Right: button %d", m.t.ribbon.btn)
	}
	tuiType(m, "<Esc>")
	if m.t.ribbon == nil || !m.t.ribbon.onTabs {
		t.Fatal("Escape on the buttons did not go back to the tab row")
	}
	tuiType(m, "<Right>")
	if m.t.ribbonTab == "Write" || !strings.Contains(m.t.status, T("%s tab", T(m.t.ribbonTab))) {
		t.Errorf("Right on the tab row: %q, %q", m.t.ribbonTab, m.t.status)
	}
	tuiType(m, "<Esc>")
	if m.t.ribbon != nil {
		t.Fatal("Escape on the tab row left the ribbon open")
	}
	if !strings.HasPrefix(screenText(s)[0], "Accolade") {
		t.Errorf("the title row is not back: %q", screenText(s)[0])
	}
	// the tab chosen last is chosen again; F9 is the menu bar
	was := m.t.ribbonTab
	tuiType(m, "<F10>")
	if m.t.ribbonTab != was {
		t.Errorf("opened again on %q, not %q", m.t.ribbonTab, was)
	}
	tuiType(m, "<F9>")
	if m.t.ribbon != nil || m.t.menu == nil {
		t.Error("F9 in the ribbon did not open the menu bar")
	}
	tuiType(m, "<Esc><F9>")
	if m.t.menu == nil || m.t.ribbon != nil {
		t.Error("F9 with the Ribbon look did not open the menu bar")
	}
}

// Enter gives the button's command through runCommand: one that runs
// here runs, one of the window's says where it is.
func TestTUIRibbonRuns(t *testing.T) {
	m, _ := newRibbonTUI(t, "INT. BARN - DAY\n\nRain.\n", 120, 30)
	m.t.ed.SetCursorOffset(len([]rune("INT. BARN - DAY\n\n")))
	tuiType(m, "<F10>")
	ribbonAt(t, m, "Write", elementCommandID(elementTransition))
	tuiType(m, "<Enter>")
	if m.t.ribbon != nil {
		t.Error("the ribbon stayed open after a command")
	}
	if got := m.t.ed.Text(); !strings.Contains(got, "> Rain.") && !strings.Contains(got, "RAIN.") {
		t.Errorf("Write > Element > Transition: %q", got)
	}
	tuiType(m, "<F10>")
	ribbonAt(t, m, "File", "file.print")
	m.draw()
	if !strings.Contains(m.t.ribbonSaid(), T("in the window")) {
		t.Errorf("Print is not said to be the window's: %q", m.t.ribbonSaid())
	}
	tuiType(m, "<Enter>")
	if st := m.t.status; !strings.Contains(st, "Print") || !strings.Contains(st, ":export pdf") {
		t.Errorf("File > Output > Print: %q", st)
	}
}

// The key tips are the window's: a tab's letter shows its buttons, a
// button's gives it; Commands and Menus have theirs.
func TestTUIRibbonKeyTips(t *testing.T) {
	m, _ := newRibbonTUI(t, "INT. BARN - DAY\n\nRain.\n", 120, 30)
	tuiType(m, "<F10>")
	v := m.t.ribbonView()
	tip := ""
	for _, it := range v.items {
		if it.title == "View" {
			tip = it.tip
		}
	}
	if tip == "" {
		t.Fatal("the View tab has no key tip")
	}
	tuiType(m, strings.ToLower(tip))
	if m.t.ribbonTab != "View" || m.t.ribbon.onTabs {
		t.Fatalf("key tip %s: on %q, tab row %v", tip, m.t.ribbonTab, m.t.ribbon.onTabs)
	}
	v = m.t.ribbonView()
	seen := map[string]bool{}
	var stats string
	for _, b := range v.buttons {
		if seen[b.tip] {
			t.Errorf("key tip %s twice", b.tip)
		}
		seen[b.tip] = true
		if b.c != nil && b.c.id == "view.statistics" {
			stats = b.tip
		}
	}
	if stats == "" {
		t.Fatal("View: no Statistics button with a key tip")
	}
	tuiType(m, strings.ToLower(stats))
	if m.t.ribbon != nil || m.t.list == nil {
		t.Errorf("key tip %s: Statistics not shown", stats)
	}
	// Menus by its key tip opens the menu bar
	m.t.list = nil
	tuiType(m, "<F10>")
	v = m.t.ribbonView()
	for _, it := range v.items {
		if it.c != nil && it.c.id == "view.menu" {
			tuiType(m, strings.ToLower(it.tip))
		}
	}
	if m.t.menu == nil {
		t.Error("Menus' key tip did not open the menu bar")
	}
}

// A group's ⋯ lists its less common commands; Escape goes back to it.
func TestTUIRibbonMore(t *testing.T) {
	m, _ := newRibbonTUI(t, "INT. BARN - DAY\n\nRain.\n", 120, 30)
	tuiType(m, "<F10>")
	m.t.ribbonTab = "File"
	v := m.t.ribbonView()
	at := -1
	for i, b := range v.buttons {
		if b.c == nil && v.groups[b.group].caption == T("Open") {
			at = i
		}
	}
	if at < 0 {
		t.Fatal("File > Open has no ⋯")
	}
	m.t.ribbon.onTabs, m.t.ribbon.btn = false, at
	tuiType(m, "<Enter>")
	l := m.t.list
	if l == nil || l.title != moreName("File", "Open") {
		t.Fatalf("File > Open ⋯: no list (%v)", l)
	}
	found := false
	for _, r := range l.rows {
		found = found || strings.HasPrefix(r.text, strings.TrimSuffix(cmd("file.importPDFScreenplay").labelIn(m.t.cmdEnv()), "…"))
	}
	if !found {
		t.Errorf("File > Open ⋯ has no Import PDF as Screenplay: %v", l.rows)
	}
	tuiType(m, "<Esc>")
	if m.t.ribbon == nil || m.t.ribbon.btn != at || m.t.ribbon.onTabs {
		t.Error("Escape from ⋯'s list did not go back to it")
	}
}

// Every tab, in a screenplay and a Markdown document, on a narrow
// terminal: each button in sight, none past the edge, each with a key
// tip and words to say.
func TestTUIRibbonEveryTab(t *testing.T) {
	for _, text := range []string{"INT. BARN - DAY\n\nRain.\n", "# Notes\n\nText.\n"} {
		m, s := newRibbonTUI(t, text, 80, 24)
		if strings.HasPrefix(text, "#") {
			m.t.markdown = true
		}
		tuiType(m, "<F10>")
		v := m.t.ribbonView()
		for i := 0; i < v.tabs; i++ {
			m.t.ribbon.item = i
			m.t.ribbonTab = v.items[i].title
			m.draw()
			tv := m.t.ribbonView()
			_, spots, rows := tv.layout(80, runewidth.StringWidth)
			if rows > m.bodyRows() {
				t.Errorf("%s: %d rows of groups", tv.items[i].title, rows)
			}
			for j, b := range tv.buttons {
				if sp := spots[j]; sp.x+sp.w > 80 {
					t.Errorf("%s: %q past the edge", tv.items[i].title, b.label)
				}
				if b.tip == "" || strings.TrimSpace(b.label) == "" || strings.TrimSpace(b.name) == "" {
					t.Errorf("%s: a button without a tip or words: %+v", tv.items[i].title, b)
				}
			}
			if len(tv.buttons) > 0 && !onScreen(s, tv.groups[0].caption+":") {
				t.Errorf("%s: its first group is not shown:\n%s", tv.items[i].title, strings.Join(screenText(s), "\n"))
			}
		}
	}
}

// The ribbon's homes are commands, a screenplay's elements, or the
// window's own widgets the terminal leaves out (tuiRibbonWindowHomes):
// a new kind of home is decided on.
func TestTUIRibbonHomes(t *testing.T) {
	for _, tab := range commands().ribbon {
		for _, g := range tab.groups {
			for _, h := range append(append([]home{}, g.homes...), g.more...) {
				if h.id == "" || h.id == "elements" || tuiRibbonWindowHomes[h.id] {
					continue
				}
				if commands().byID[h.id] == nil {
					t.Errorf("%s > %s: %q is no command: the terminal's ribbon leaves it out", tab.title, g.title, h.id)
				}
			}
		}
	}
}

// Ribbon (set.ribbon) and Preferences' Look turn the look on and off in
// the terminal; with Menus F10 is the menu bar.
func TestTUIRibbonLook(t *testing.T) {
	m, _ := newTestTUI(t, "INT. BARN - DAY\n", "standard", 100, 30)
	m.t.settings.SetString(lookPref, "menus")
	tuiType(m, "<F10>")
	if m.t.menu == nil || m.t.ribbon != nil {
		t.Fatal("F10 with the Menus look: not the menu bar")
	}
	tuiType(m, "<Esc>")
	if err := m.t.runCommand(cmd("set.ribbon"), ""); err != nil {
		t.Fatal(err)
	}
	if !m.t.ribbonLook() || !m.t.cmdEnv().ribbon {
		t.Fatal("Ribbon did not turn the ribbon on")
	}
	tuiType(m, "<F10>")
	if m.t.ribbon == nil {
		t.Fatal("F10 after Ribbon: no ribbon")
	}
	tuiType(m, "<F10>")
	if m.t.ribbon != nil {
		t.Error("F10 again did not close the ribbon")
	}
	found := false
	for _, p := range tuiPrefs() {
		found = found || p.key == lookPref
	}
	if !found {
		t.Error("Preferences has no Look")
	}
}

// A contextual tab comes forward as its context comes (Fix-Up after an
// import), and the tab chosen before is chosen again as it goes.
func TestTUIRibbonContextual(t *testing.T) {
	m, _ := newRibbonTUI(t, "INT. BARN - DAY\n\nRain.\n", 120, 30)
	tuiType(m, "<F10>")
	m.t.ribbonTab = "File"
	tuiType(m, "<Esc>")
	m.t.fixupFrom = "barn.fdx"
	tuiType(m, "<F10>")
	if m.t.ribbonTab != "Fix-Up" {
		t.Fatalf("after an import the ribbon opened on %q, not Fix-Up", m.t.ribbonTab)
	}
	tuiType(m, "<Esc>")
	m.t.fixupFrom = ""
	tuiType(m, "<F10>")
	if m.t.ribbonTab != "File" {
		t.Errorf("Fix-Up gone: the ribbon opened on %q, not File", m.t.ribbonTab)
	}
}

// ↑↓ go between the rows of buttons and back up to the tabs; on a
// narrow terminal the tab row scrolls to the item chosen.
func TestTUIRibbonRowsAndScroll(t *testing.T) {
	m, s := newRibbonTUI(t, "INT. BARN - DAY\n\nRain.\n", 80, 24)
	tuiType(m, "<F10>")
	m.t.ribbonTab = "File"
	tuiType(m, "<Down>")
	v := m.t.ribbonView()
	_, spots, rows := v.layout(80, runewidth.StringWidth)
	if rows < 2 {
		t.Fatalf("File at 80 columns: %d row", rows)
	}
	tuiType(m, "<Down>")
	if got := spots[m.t.ribbon.btn].row; got != 1 {
		t.Errorf("Down: on row %d", got)
	}
	tuiType(m, "<Up>")
	if got := spots[m.t.ribbon.btn].row; got != 0 || m.t.ribbon.onTabs {
		t.Errorf("Up: on row %d (tabs %v)", got, m.t.ribbon.onTabs)
	}
	tuiType(m, "<Up>")
	if !m.t.ribbon.onTabs {
		t.Error("Up from the first row: not on the tab row")
	}
	if strings.Contains(screenText(s)[0], " "+T("Menus")) {
		t.Fatal("80 columns: Menus in sight already; the test needs a narrower terminal")
	}
	for i := 0; i < 20 && !strings.Contains(m.t.status, T("Menus")); i++ {
		tuiType(m, "<Right>")
	}
	if top := screenText(s)[0]; !strings.HasSuffix(top, " "+T("Menus")) || !strings.HasPrefix(top, "‹") {
		t.Errorf("Menus chosen but not in sight: %q", top)
	}
}
