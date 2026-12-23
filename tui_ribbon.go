// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"
	"unicode"
)

// The terminal's ribbon (accolade --tui with the Ribbon look, the
// window's setting): F10 opens it over the top of the screen, as the menu
// bar opens, made from the window's ribbon (ribbonLayout) as the menu is
// made from its menus. Its tabs that apply in a row, the Commands and ☰
// Menus of the window's tab row after them; under them the chosen tab's
// groups, "Group: Button · Button ⋯ │ Group: …", as many to a row as fit.
// The labels are the ribbon's short ones (the group says the rest), each
// said in full on the status line, with its key and where it is if it is
// the window's (marked ↗); a group's ⋯ lists its less common commands
// (the window's launcher). The key tips are the window's: a letter on
// each tab, then on each button, underlined where the label has it.
// Commands run through runCommand, as from the menu. The drawing is
// tui_term.go's.

// tuiRibbon is the ribbon open: where the keyboard is in it.
type tuiRibbon struct {
	// onTabs: on the tab row, item its item (a tab, Commands, Menus);
	// else on the chosen tab's buttons, btn the button
	onTabs    bool
	item, btn int
	// typed is a two-key key tip's first key ("0" of "0A")
	typed string
}

// tuiRibbonView is the ribbon as it is now: the tab row (the tabs that
// apply, then the ends), the chosen tab's groups and their buttons.
type tuiRibbonView struct {
	items   []tuiRibbonItem
	tabs    int // how many of items are tabs
	chosen  int // the chosen tab's item
	groups  []tuiRibbonGroup
	buttons []*tuiRibbonButton // the groups', in order
}

// tuiRibbonItem is a tab of the tab row (title: the registry's), or one
// of its ends (c: Commands, Menus).
type tuiRibbonItem struct {
	title, name, tip string
	c                *command
}

// tuiRibbonGroup is a group of the chosen tab: its caption, its buttons.
type tuiRibbonGroup struct {
	caption string
	buttons []*tuiRibbonButton
}

// tuiRibbonButton is a button: its command (label the ribbon's short
// one, name the full one, said), or the group's launcher (more: its less
// common commands).
type tuiRibbonButton struct {
	label, name, tip string
	c                *command
	group            int
	more             []*command
}

// tuiRibbonWindowHomes are the ribbon's homes that are not commands but
// the window's own widgets: the Smart order's Quick tab, the format's
// own buttons (its More lists them, as a window's command), the Title
// Page tab's template, the Preview's page count, the Session tab's
// people. TestTUIRibbonHomes keeps every other home a command (or the
// elements), so a new kind is decided on here.
var tuiRibbonWindowHomes = map[string]bool{
	quickHome: true, "formatButtons": true, titleTemplateHome: true, titleTemplateKeysHome: true,
	"pageCount": true, "sessionPeople": true,
}

// tuiWindowMark marks a button that is the window's.
const tuiWindowMark = "↗"

// tuiRibbonStays are the contextual tabs whose context is always there
// in the terminal: the characters are always at hand (a list,
// tuiCharactersEnv), so their tab is always there, not come forward.
var tuiRibbonStays = map[string]bool{"Characters": true}

// ribbonLook reports whether the ribbon is the look: the window's
// setting, Ribbon or Menus.
func (t *tuiSession) ribbonLook() bool {
	return t.settings != nil && t.settings.GetString(lookPref) == "ribbon"
}

// openRibbon opens the ribbon on the tab chosen last (or one come
// forward: Fix-Up, the Session, the Stripboard), on its tab row.
func (t *tuiSession) openRibbon() {
	t.ribbon = &tuiRibbon{onTabs: true}
	t.line, t.list, t.menu = nil, nil, nil
	v := t.ribbonView()
	t.ribbon.item = v.chosen
}

// flipLook is Ribbon (set.ribbon): the look the other one, kept, as
// the window's Ribbon toggle.
func (t *tuiSession) flipLook() error {
	if t.settings == nil {
		return nil
	}
	look, say := "ribbon", T("%s: on", T("Ribbon"))
	if t.ribbonLook() {
		look, say = "menus", T("%s: off", T("Ribbon"))
	}
	t.settings.SetString(lookPref, look)
	t.setStatus(say + " · " + tuiHint(t))
	return t.settings.Save()
}

// openMenuOrRibbon is F10: the ribbon with the Ribbon look, else the
// menu bar.
func (t *tuiSession) openMenuOrRibbon() {
	if t.ribbonLook() {
		t.openRibbon()
		t.setStatus(t.ribbonSaid())
		return
	}
	t.openMenu()
	t.setStatus(t.menuSaid())
}

// ribbonFollow follows the contextual tabs that come forward as they
// come and go, as the window's ribbon does (followContext): one coming
// is chosen, the tab before kept; the one chosen going, the tab before
// is chosen again.
func (t *tuiSession) ribbonFollow(env cmdEnv) {
	if t.ribbonCtx == nil {
		t.ribbonCtx = map[string]bool{}
	}
	gone := false
	for _, tab := range commands().ribbon {
		if !tab.contextual || tab.title == moreTabTitle {
			continue
		}
		shown := tabShown(tab, env)
		if shown == t.ribbonCtx[tab.title] {
			continue
		}
		t.ribbonCtx[tab.title] = shown
		switch {
		case shown && tab.forward && !tuiRibbonStays[tab.title]:
			if c, ok := tabOf(t.ribbonTab); !ok || !c.contextual {
				t.ribbonBefore = t.ribbonTab
			}
			t.ribbonTab = tab.title
		case !shown && t.ribbonTab == tab.title:
			gone = true
		}
	}
	if gone {
		t.ribbonTab = t.ribbonBefore
	}
}

// ribbonView is the ribbon as it is now, made from the registry's.
func (t *tuiSession) ribbonView() tuiRibbonView {
	env := t.cmdEnv()
	t.ribbonFollow(env)
	var v tuiRibbonView
	var chosen ribbonTab
	found := false
	for _, tab := range commands().ribbon {
		if tab.title == moreTabTitle || !tabShown(tab, env) {
			continue
		}
		if tab.title == t.ribbonTab {
			chosen, found, v.chosen = tab, true, len(v.items)
		}
		v.items = append(v.items, tuiRibbonItem{title: tab.title, name: T(tab.title)})
	}
	v.tabs = len(v.items)
	if !found { // none chosen yet, or the tab gone: Write, as the window
		for i, it := range v.items {
			if it.title == "Write" || i == 0 {
				v.chosen = i
			}
		}
		if len(v.items) > 0 {
			t.ribbonTab = v.items[v.chosen].title
			chosen, _ = tabOf(t.ribbonTab)
		}
	}
	// the window's tab row ends with the palette and ☰ (Menus…): those
	// that run here (not the Smart order's lock)
	for _, h := range commands().ribbonEnd {
		c := commands().byID[h.id]
		if c == nil || !c.applies(env) || !c.inTUI() {
			continue
		}
		name := c.ribbonLabelIn(env)
		if c.id == "view.menu" {
			name = "☰ " + T("Menus")
		}
		v.items = append(v.items, tuiRibbonItem{name: name, c: c})
	}
	labels, titles := make([]string, len(v.items)), make([]string, v.tabs)
	for i, it := range v.items {
		labels[i] = strings.TrimPrefix(it.name, "☰ ")
		if i < v.tabs {
			titles[i] = it.title
		}
	}
	for i, tip := range tabKeyTips(labels, titles) {
		v.items[i].tip = tip
	}
	v.groups = t.ribbonGroups(chosen, env)
	var bs []*tuiRibbonButton
	var labelsB []string
	for _, launchers := range []bool{false, true} { // the launchers' tips after the rest, as the window's
		for gi := range v.groups {
			for _, b := range v.groups[gi].buttons {
				if (b.c == nil) == launchers {
					bs = append(bs, b)
					labelsB = append(labelsB, b.label)
				}
			}
		}
	}
	for i, tip := range keyTipsFor(labelsB) {
		bs[i].tip = tip
	}
	for gi := range v.groups {
		v.buttons = append(v.buttons, v.groups[gi].buttons...)
	}
	return v
}

// ribbonGroups are tab's groups that apply in env, as the window's
// groupContent makes them, with the labels and launchers it gives.
func (t *tuiSession) ribbonGroups(tab ribbonTab, env cmdEnv) []tuiRibbonGroup {
	stage := -1
	if tab.title == "Production" && !env.markdown {
		stage = t.productionStage(env)
	}
	var out []tuiRibbonGroup
	for _, g := range tab.groups {
		if g.when != nil && !g.when(env) || g.stage != 0 && g.stage != stage+1 {
			continue
		}
		caption := g.title
		if env.markdown && g.mdTitle != "" {
			caption = g.mdTitle
		}
		gr := tuiRibbonGroup{caption: T(caption)}
		add := func(c *command, label, name string) {
			gr.buttons = append(gr.buttons, &tuiRibbonButton{label: label, name: name, c: c, group: len(out)})
		}
		for _, h := range g.homes {
			if h.sep || h.phoneOnly {
				continue
			}
			if h.id == "elements" { // a screenplay's elements, by name
				if !scriptEditing(env) {
					continue
				}
				for _, el := range toolbarElements {
					if c := commands().byID[elementCommandID(el)]; c != nil && c.applies(env) {
						add(c, T(el), c.labelIn(env))
					}
				}
				continue
			}
			c := commands().byID[h.id]
			if c == nil || !c.applies(env) { // the window's own widgets (tuiRibbonWindowHomes)
				continue
			}
			label, name := c.ribbonLabelIn(env), c.labelIn(env)
			if h.label != "" { // this place's own (Source Pane)
				label, name = T(h.label), T(h.label)
			}
			if h.short != "" {
				label = T(h.short)
			}
			add(c, label, name)
		}
		var more []*command
		for _, h := range g.more {
			if c := commands().byID[h.id]; c != nil && c.applies(env) {
				more = append(more, c)
			}
		}
		if len(more) > 0 {
			gr.buttons = append(gr.buttons, &tuiRibbonButton{label: "⋯", name: moreName(tab.title, caption), more: more, group: len(out)})
		}
		if len(gr.buttons) > 0 {
			out = append(out, gr)
		}
	}
	return out
}

// productionStage is the stage whose group the Production tab shows:
// the stripboard's while it is in front, else the script's.
func (t *tuiSession) productionStage(env cmdEnv) int {
	if env.strips {
		return stageSchedule
	}
	stage, _, _ := t.scriptStage()
	return stage
}

// shown is how b shows: its label, its key tip after it in brackets
// where the label has not its letter to underline (tipAt).
func (b *tuiRibbonButton) shown() string {
	s := b.label
	if b.c != nil && !b.c.inTUI() {
		s += tuiWindowMark
	}
	if tipAt(b.label, b.tip) < 0 && b.tip != "" {
		s += " [" + b.tip + "]"
	}
	return s
}

// shown is how a tab row's item shows.
func (it tuiRibbonItem) shown() string {
	if tipAt(it.name, it.tip) < 0 && it.tip != "" {
		return it.name + " [" + it.tip + "]"
	}
	return it.name
}

// tipAt is where label has its key tip's letter, the first word's
// first letter that is it if one is, in runes; -1 if it has not, or the
// tip is two keys.
func tipAt(label, tip string) int {
	if len([]rune(tip)) != 1 {
		return -1
	}
	rs := []rune(label)
	start := true
	for i, r := range rs {
		word := unicode.IsLetter(r) || unicode.IsDigit(r)
		if word && start && keyTipRune(r) == tip {
			return i
		}
		start = !word
	}
	for i, r := range rs {
		if keyTipRune(r) == tip {
			return i
		}
	}
	return -1
}

// tuiRibbonSpot is where a button or a group's caption is drawn: its
// row under the tab row, its column, its width.
type tuiRibbonSpot struct{ row, x, w int }

// The groups' separators.
const (
	tuiRibbonDot = " · "
	tuiRibbonBar = " │ "
)

// layout lays the groups out in rows of cols: each group its caption
// then its buttons, groups side by side while they fit, a group too wide
// for a row going on in the next. It gives each group's caption's spot
// and each button's, and how many rows.
func (v *tuiRibbonView) layout(cols int, width func(string) int) (captions, buttons []tuiRibbonSpot, rows int) {
	row, x := 0, 0
	cols = max(cols, 10)
	for gi, g := range v.groups {
		cap := g.caption + ":"
		need := width(cap)
		for _, b := range g.buttons {
			need += 1 + width(b.shown()) + 2
		}
		if gi > 0 {
			if x+width(tuiRibbonBar)+need > cols && x > 0 {
				row, x = row+1, 0
			} else {
				x += width(tuiRibbonBar)
			}
		}
		captions = append(captions, tuiRibbonSpot{row, x, width(cap)})
		x += width(cap) + 1
		for bi, b := range g.buttons {
			w := width(b.shown())
			if bi > 0 {
				x += width(tuiRibbonDot)
			}
			if x+w > cols && x > 0 { // on in the next row, under the caption's end
				row, x = row+1, 2
			}
			buttons = append(buttons, tuiRibbonSpot{row, x, w})
			x += w
		}
	}
	return captions, buttons, row + 1
}

// ribbonKey is a key while the ribbon is open.
func (t *tuiSession) ribbonKey(k tuiKey, cols int, width func(string) int) {
	r := t.ribbon
	v := t.ribbonView()
	r.item = min(max(r.item, 0), len(v.items)-1)
	r.btn = min(max(r.btn, 0), max(len(v.buttons)-1, 0))
	if len(v.buttons) == 0 {
		r.onTabs = true
	}
	if k.name != "" || k.ctrl || k.alt {
		r.typed = ""
	}
	choose := func(i int) { // a tab row's item: a tab shows its groups
		r.item = (i + len(v.items)) % len(v.items)
		if r.item < v.tabs {
			t.ribbonTab, r.btn = v.items[r.item].title, 0
		}
	}
	down := func() bool { // to the chosen tab's buttons
		nv := t.ribbonView()
		if len(nv.buttons) == 0 {
			return false
		}
		r.onTabs, r.btn = false, 0
		return true
	}
	// the button in the next row up or down nearest the one chosen
	_, spots, _ := v.layout(cols, width)
	vertical := func(d int) bool {
		if len(spots) == 0 {
			return false
		}
		at := spots[r.btn]
		mid := at.x + at.w/2
		best, dist := -1, 0
		for i, s := range spots {
			if s.row != at.row+d {
				continue
			}
			dd := abs(s.x + s.w/2 - mid)
			if best < 0 || dd < dist {
				best, dist = i, dd
			}
		}
		if best < 0 {
			return false
		}
		r.btn = best
		return true
	}
	switch k.name {
	case "Esc":
		if !r.onTabs {
			r.onTabs, r.item = true, v.chosen
			return
		}
		t.ribbon = nil
	case "F10":
		t.ribbon = nil
	case "F9": // the menu bar, from here too
		t.ribbon = nil
		t.openMenu()
	case "Left", "Right":
		d := map[bool]int{true: -1, false: 1}[k.name == "Left"]
		if r.onTabs {
			choose(r.item + d)
		} else {
			r.btn = (r.btn + d + len(v.buttons)) % len(v.buttons)
		}
	case "Tab", "Backtab": // the next group's first button, the one before's
		if r.onTabs {
			down()
			return
		}
		g := v.buttons[r.btn].group
		g = (g + map[bool]int{true: -1, false: 1}[k.name == "Backtab"] + len(v.groups)) % len(v.groups)
		for i, b := range v.buttons {
			if b.group == g {
				r.btn = i
				return
			}
		}
	case "Up":
		if !r.onTabs && !vertical(-1) {
			r.onTabs, r.item = true, v.chosen
		}
	case "Down":
		switch {
		case r.onTabs && r.item < v.tabs:
			down()
		case !r.onTabs:
			vertical(1)
		}
	case "Home":
		if r.onTabs {
			choose(0)
		} else {
			r.btn = 0
		}
	case "End":
		if r.onTabs {
			choose(v.tabs - 1)
		} else {
			r.btn = len(v.buttons) - 1
		}
	case "Enter":
		if r.onTabs {
			if it := v.items[r.item]; it.c != nil {
				t.ribbonRun(it.c)
			} else {
				down()
			}
			return
		}
		t.ribbonPress(v.buttons[r.btn])
	case "":
		if k.ctrl || k.alt || k.r == 0 {
			return
		}
		if k.r == ' ' && !r.onTabs { // Space presses, as a button's
			t.ribbonPress(v.buttons[r.btn])
			return
		}
		t.ribbonTip(v, k.r)
	}
}

// ribbonTip takes a letter typed in the ribbon: the key tip it is, a
// tab's (its buttons next) or a button's (pressed); the first of two.
func (t *tuiSession) ribbonTip(v tuiRibbonView, ch rune) {
	r := t.ribbon
	key := keyTipRune(ch)
	if key == "" {
		return
	}
	typed := r.typed + key
	r.typed = ""
	prefix := false
	if r.onTabs {
		for i, it := range v.items {
			switch {
			case it.tip == typed && it.c != nil:
				t.ribbonRun(it.c)
				return
			case it.tip == typed:
				r.item, t.ribbonTab, r.btn = i, it.title, 0
				if len(t.ribbonView().buttons) > 0 {
					r.onTabs = false
				}
				return
			case strings.HasPrefix(it.tip, typed):
				prefix = true
			}
		}
	} else {
		for i, b := range v.buttons {
			switch {
			case b.tip == typed:
				r.btn = i
				t.ribbonPress(b)
				return
			case strings.HasPrefix(b.tip, typed):
				prefix = true
			}
		}
	}
	if prefix {
		r.typed = typed
		t.setStatus(T("Key tip %s…", typed))
		return
	}
	t.setStatus(T("No key tip %s here", typed))
}

// ribbonRun closes the ribbon and gives c, as the menu does.
func (t *tuiSession) ribbonRun(c *command) {
	t.ribbon = nil
	if err := t.runCommand(c, ""); err != nil {
		t.setStatus(err.Error())
	}
}

// ribbonPress does what b does: its command, or a launcher's list of
// the group's other commands (Escape back to the ribbon, on it).
func (t *tuiSession) ribbonPress(b *tuiRibbonButton) {
	if b.c != nil {
		t.ribbonRun(b.c)
		return
	}
	env := t.cmdEnv()
	l := &tuiList{title: b.name, ask: true, hints: []tuiKeyHint{{"Enter", T("OK")}}}
	for _, c := range b.more {
		text := strings.TrimSuffix(c.labelIn(env), "…")
		if k := tuiKeyOf(c); k != "" && c.inTUI() {
			text += "  " + k
		}
		if !c.inTUI() {
			text += "  (" + T("in the window") + ")"
		}
		c := c
		l.rows = append(l.rows, tuiRow{text: text, act: func() {
			if err := t.runCommand(c, ""); err != nil {
				t.setStatus(err.Error())
			}
		}})
	}
	back := *t.ribbon
	t.ribbon = nil
	t.showList(l)
	l.esc = func() {
		r := back
		t.ribbon = &r
		t.setStatus(t.ribbonSaid())
	}
}

// ribbonSaid is where the keyboard is in the ribbon, for the status line
// (a screen reader's): the tab, or the group and button with its full
// name, key, key tip and whether it is the window's.
func (t *tuiSession) ribbonSaid() string {
	r := t.ribbon
	v := t.ribbonView()
	if len(v.items) == 0 {
		return T("Ribbon")
	}
	if r.onTabs || len(v.buttons) == 0 {
		it := v.items[min(max(r.item, 0), len(v.items)-1)]
		say := T("Ribbon") + ": " + it.name
		if it.c == nil {
			say = T("Ribbon") + ": " + T("%s tab", it.name)
		}
		return say + fmt.Sprintf(" · %s %s · %d/%d", T("key tip"), it.tip, r.item+1, len(v.items))
	}
	b := v.buttons[min(r.btn, len(v.buttons)-1)]
	say := fmt.Sprintf("%s > %s > %s", v.items[v.chosen].name, v.groups[b.group].caption, strings.TrimSpace(b.name))
	if b.c != nil {
		if k := tuiKeyOf(b.c); k != "" && b.c.inTUI() {
			say += " (" + k + ")"
		}
		if !b.c.inTUI() {
			say += " · " + T("in the window")
		}
	}
	return say + fmt.Sprintf(" · %s %s · %d/%d", T("key tip"), b.tip, r.btn+1, len(v.buttons))
}
