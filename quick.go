// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The Quick tab and the ribbon's order (Joop, 2026-11-22: "for mobile …
// auto reorder the ribbon by usage/priority/utility, and maybe have a
// quick access ribbon that puts the most prio from all together to avoid
// having to scroll to the side all the time").
//
// The ribbon has two orders, switched by the lock on its tab row (beside
// ☰), per window, one tap, live:
//
//   - Smart (a phone's at first): the Quick tab first and chosen, filled
//     to the window with the most useful commands from every menu and
//     tab, kept in their groups; the other tabs' groups ordered by how
//     much they are used.
//   - Fixed (the desktop's at first): the standard order, no Quick tab.
//
// A command's score is a built-in priority for the kind of document and
// the role (quickPriority) plus its use: each time it is given (a button,
// a menu, a key, the palette) its count goes up by one, and the counts
// halve every two weeks. The counts are kept on this device only
// (ribbon-usage.json beside settings.json), never in a script, never
// shared or synced.
//
// Nothing moves under the finger: the counts are read once, when the app
// starts, and the order made from them holds until it starts again.
// Within a session the Quick tab's order is kept (per kind of document)
// and what comes in later (a source chosen: Next Passage, a pin) goes at
// its end; flipping Smart and Fixed shows the same two layouts all
// session.
//
// A long press (or a right-click) on a ribbon button pins it to the Quick
// tab or unpins it; one on a button the Quick tab chose itself takes it
// off. Pins come first, in the order pinned, and are kept with the counts.
//
// The desktop can also have the Quick commands as a row under the ribbon
// (View > Quick Row, Preferences, or a right-click on any ribbon button;
// off at first), like Office's Quick Access toolbar, while the order is Fixed.

const (
	quickTab      = "Quick"
	quickHome     = "quick" // the Quick tab's group's home: its buttons (groupContent)
	quickFileName = "ribbon-usage.json"
	quickRowPref  = "ribbon-quick-row" // the desktop's Quick row (off at first)
	quickSize     = 10                 // a phone-width Quick tab's first fill
	quickMax      = 64                 // the most a very wide Quick tab holds
	quickHalfLife = 14 * 24 * time.Hour
	quickUseScale = 24.0 // a use's weight against the priorities (log1p of the count: 20 uses ≈ 73)
)

// quickNow is the clock of the usage counts (a test's own).
var quickNow = time.Now

// quickUse is a command's decayed count as of T (Unix seconds).
type quickUse struct {
	N float64 `json:"n"`
	T int64   `json:"t"`
}

// at is the count decayed to now.
func (u quickUse) at(now time.Time) float64 {
	age := now.Sub(time.Unix(u.T, 0))
	if age <= 0 {
		return u.N
	}
	return u.N * math.Exp2(-float64(age)/float64(quickHalfLife))
}

// quickData is the usage file.
type quickData struct {
	Uses   map[string]quickUse `json:"uses"`
	Pins   []string            `json:"pins,omitempty"`   // pinned to the Quick tab, in that order
	Hidden []string            `json:"hidden,omitempty"` // taken off the Quick tab
}

// quickStore is the app's usage counts and its session's Quick order.
type quickStore struct {
	path string
	data quickData
	// frozen are the counts as the app started (decayed to then): every
	// order of the session is made from these
	frozen map[string]float64
	// order is the Quick tab's order this session, per kind of document
	// (true: Markdown); computed: the score's picks made per env
	order    map[bool][]string
	computed map[string]bool
	gen      int // up by one at each pin, unpin, taking off
}

// quick is the app's store, read the first time it is asked for.
func (w *MainWindow) quick() *quickStore {
	if w.app == nil {
		if w.ownQuick == nil {
			w.ownQuick = loadQuickStore(filepath.Join(getConfigDir(), quickFileName))
		}
		return w.ownQuick
	}
	if w.app.quick == nil {
		w.app.quick = loadQuickStore(filepath.Join(getConfigDir(), quickFileName))
	}
	return w.app.quick
}

func loadQuickStore(path string) *quickStore {
	s := &quickStore{path: path, frozen: map[string]float64{}, order: map[bool][]string{}, computed: map[string]bool{}}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &s.data)
	}
	if s.data.Uses == nil {
		s.data.Uses = map[string]quickUse{}
	}
	now := quickNow()
	for id, u := range s.data.Uses {
		s.frozen[id] = u.at(now)
	}
	return s
}

// save writes the usage file (whole or not at all).
func (s *quickStore) save() {
	if s.path == "" {
		return
	}
	b, err := json.MarshalIndent(s.data, "", " ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.path), 0o755)
	_ = writeFileAtomic(s.path, append(b, '\n'))
}

// used counts one use of id (the frozen counts stay as they are).
func (s *quickStore) used(id string) {
	now := quickNow()
	u := s.data.Uses[id]
	s.data.Uses[id] = quickUse{N: u.at(now) + 1, T: now.Unix()}
}

// noteUse counts a use of c, saved once things are quiet.
func (w *MainWindow) noteUse(c *command) {
	if c == nil || c.id == "" || !quickCounts(c.id) {
		return
	}
	s := w.quick()
	s.used(c.id)
	w.debounce(&w.quickTimer, 5*time.Second, s.save)
}

// quickCounts reports whether id's use is counted: not the ribbon's own
// (the palette's button, ☰, the lock) and not the panes' keys. A
// contextual tab's commands count too: while their context is there,
// Quick may hold them (it is meant to be the only menu needed).
func quickCounts(id string) bool {
	switch id {
	case "app.palette", "view.menu", "view.ribbonLock", "view.foldRibbon", "view.keyTips", "view.nextPane", "view.previousPane", "set.quickRow":
		return false
	}
	return true
}

// quickPriority is the built-in priority of the commands for the Quick
// tab, in env: a screenplay's elements, Undo, Save, Find, Preview, the
// source's Next and Adapt while adapting, production's tagging; a
// Markdown document's headings, emphasis, lists and links.
func quickPriority(env cmdEnv) map[string]float64 {
	if env.markdown {
		return map[string]float64{
			"md.headings": 95, "edit.undo": 92, "file.save": 88, "format.bold": 85, "format.italic": 84,
			"md.bullets": 76, "md.link": 74, "edit.find": 72, "view.preview": 70, "md.footnote": 66,
			"md.quote": 55, "md.numbers": 54, "edit.redo": 50, "file.startScreenplay": 45,
		}
	}
	p := map[string]float64{
		elementCommandID(elementScene): 95, "edit.undo": 92, elementCommandID(elementAction): 90,
		elementCommandID(elementCharacter): 88, elementCommandID(elementDialogue): 86, "file.save": 84,
		"edit.find": 75, "view.preview": 72, elementCommandID(elementParenthetical): 70, "edit.redo": 55,
		"write.character": 50, elementCommandID(elementTransition): 45, "file.export": 42, "format.bold": 40,
	}
	if env.source { // adapting: linking the selection, and its new scene
		p["source.link"], p["source.newScene"] = 80, 78
	}
	return p
}

// quickCandidate is one command Quick may hold, with the place it was
// found: the tab or menu and group it belongs to, so Quick can keep
// commands grouped as their own menus group them.
type quickCandidate struct {
	id, tab, group, label string
	score                 float64
	order                 int // authored order: the tie's, stable
}

// quickContextBoost is the moment's say in a command's importance, the
// same primitive the ribbon's flex uses (ribbon_flex.go).
func quickContextBoost(env cmdEnv, id string) float64 {
	boost := 0.0
	switch {
	case env.source && (strings.HasPrefix(id, "source.") || id == "view.source"):
		boost += 25
	case env.shared && (id == "view.chat" || id == "view.changes" || strings.HasPrefix(id, "collab.")):
		boost += 25
	case env.characters && id == "view.characters":
		boost += 30
	case env.fixup && id == "view.importNotes":
		boost += 30
	case env.cards && id == "view.cards":
		boost += 25
	case env.titlePage && id == "file.titlePage":
		boost += 25
	case (env.preview || env.livePreview) && id == "view.preview":
		boost += 25
	}
	return boost
}

// candidates are every command Quick may hold in env, from the whole
// collection: every ribbon tab (the contextual ones while their moment
// is there), every group's homes and its More, submenus whole, and the
// menu bar's own. A command in several places keeps its best place.
// Only commands that can be given now are candidates (a pin is kept
// regardless, in listFor): filling Quick with greyed-out commands
// would make it silly again. Ranked by importance: the built-in Quick
// priority, the flex importance (category, authored place, flex mark,
// context), and use as the app started.
func (s *quickStore) candidates(env cmdEnv) []quickCandidate {
	prio := quickPriority(env)
	best := map[string]quickCandidate{}
	order := 0
	add := func(tab, group string, h home, place, n int, penalty float64) {
		order++
		if h.sep || h.id == "" || !quickCounts(h.id) {
			return
		}
		c := commands().byID[h.id]
		if c == nil || !c.canRun(env) {
			return
		}
		cat, _, _ := strings.Cut(h.id, ".")
		score := prio[h.id] + flexCategory[cat]/3
		if n > 1 {
			score += 20 * float64(n-1-place) / float64(n-1) / 3
		} else {
			score += 20.0 / 3
		}
		score -= 10 * float64(h.flex) // authored: grouped away first
		score += quickContextBoost(env, h.id)
		score += quickUseScale * math.Log1p(s.frozen[h.id])
		score -= penalty
		if !c.bareRuns() {
			score -= 6 // a submenu is a menu, not a verb
		}
		if h.phoneOnly {
			score += 10 // a picker standing for its whole group (Headings)
		}
		label := h.short
		if label == "" {
			label = h.label
		}
		cand := quickCandidate{id: h.id, tab: tab, group: group, label: label, score: score, order: order}
		if old, ok := best[h.id]; !ok || cand.score > old.score {
			best[h.id] = cand
		}
	}
	var homes func(tab, group string, hs []home, penalty float64)
	homes = func(tab, group string, hs []home, penalty float64) {
		for i, h := range hs {
			if h.id == "elements" {
				for j, el := range toolbarElements {
					add(tab, group, home{id: elementCommandID(el), label: el}, j, len(toolbarElements), penalty)
				}
				continue
			}
			add(tab, group, h, i, len(hs), penalty)
			if len(h.sub) > 0 {
				sub := group
				if h.label != "" {
					sub = h.label
				}
				homes(tab, sub, h.sub, penalty+4)
			}
		}
	}
	for _, t := range commands().ribbon {
		if t.title == quickTab || t.when != nil && !t.when(env) {
			continue
		}
		penalty := 0.0
		if t.contextual {
			penalty = -12 // its moment is here: it matters now
		}
		for _, g := range t.groups {
			if g.when != nil && !g.when(env) {
				continue
			}
			group := g.title
			if env.markdown && g.mdTitle != "" {
				group = g.mdTitle
			}
			p := penalty
			if g.stage != 0 {
				p += 6 // one stage of Production, not every day
			}
			homes(t.title, group, g.homes, p)
			homes(t.title, group, g.more, p+10) // behind More: less common, still reachable
		}
	}
	for _, m := range commands().menuBar {
		if m.when != nil && !m.when(env) {
			continue
		}
		homes(m.title, m.title, m.homes, 8) // the menus' own, below their ribbon homes
	}
	out := make([]quickCandidate, 0, len(best))
	for _, cand := range best {
		if !slices.Contains(s.data.Hidden, cand.id) {
			out = append(out, cand)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].score != out[j].score {
			return out[i].score > out[j].score
		}
		return out[i].order < out[j].order
	})
	return out
}

// score is id's Quick score without a place: priority and use (the
// top row's ranking, toprow.go).
func (s *quickStore) score(id string, prio map[string]float64) float64 {
	return prio[id] + quickUseScale*math.Log1p(s.frozen[id])
}

// picks are the first quickSize commands the score chooses in env, pins
// first.
func (s *quickStore) picks(env cmdEnv) []string {
	return s.listFor(env, quickSize)
}

// quickEnvKey is what the ranking depends on, besides the frozen counts.
func quickEnvKey(env cmdEnv) string {
	return strings.Join([]string{boolKey(env.markdown), boolKey(env.source), boolKey(env.away), boolKey(env.midDoc),
		boolKey(env.browser), boolKey(env.shared), boolKey(env.characters), boolKey(env.fixup), boolKey(env.cards),
		boolKey(env.titlePage), boolKey(env.preview), boolKey(env.livePreview), boolKey(env.locked), boolKey(env.pages)}, "")
}

// ranked is env's candidates in the session's stable order: the first
// ranking holds, what a new context brings in goes at its end, so
// nothing moves under the finger and a wider window only reveals more
// of the same list.
func (s *quickStore) ranked(env cmdEnv) []quickCandidate {
	cands := s.candidates(env)
	order := s.order[env.markdown]
	if key := quickEnvKey(env); !s.computed[key] {
		s.computed[key] = true
		for _, cand := range cands {
			if !slices.Contains(order, cand.id) {
				order = append(order, cand.id)
			}
		}
		s.order[env.markdown] = order
	}
	byID := map[string]quickCandidate{}
	for _, cand := range cands {
		byID[cand.id] = cand
	}
	var out []quickCandidate
	for _, id := range order {
		if cand, ok := byID[id]; ok {
			out = append(out, cand)
		}
	}
	return out
}

// quickGroupBonus is what joining a block already on Quick is worth
// when the spare room is filled: a block's caption and column are
// already paid for, so its next command is worth more there than a
// new block's first. It fades as the block fills, so singletons are
// completed before full blocks grow.
func quickGroupBonus(size int) float64 {
	if size <= 0 {
		return 0
	}
	return 12 / math.Sqrt(float64(size))
}

// listFor is Quick's commands in env, filled to capacity: pins always,
// the moment's commands, then the ranked list in its stable order for
// the core; the spare room after that groups more together per block,
// preferring the next command of a block already there over opening a
// new one (quickGroupBonus), so a wider window fills its blocks
// instead of scattering singletons.
func (s *quickStore) listFor(env cmdEnv, capacity int) []string {
	if capacity <= 0 {
		capacity = quickSize
	}
	capacity = min(capacity, quickMax)
	var out []string
	for _, id := range s.data.Pins {
		if c := commands().byID[id]; c != nil && c.applies(env) && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	ranked := s.ranked(env)
	// The moment's own commands come in even though the session order
	// holds them at its end (a source chosen, a script shared): a few
	// context slots, then the stable order fills the rest.
	contextSlots := max(2, capacity/5)
	var context []quickCandidate
	for _, cand := range ranked {
		if quickContextBoost(env, cand.id) > 0 && !slices.Contains(out, cand.id) {
			context = append(context, cand)
		}
	}
	sort.SliceStable(context, func(i, j int) bool { return context[i].score > context[j].score })
	for _, cand := range context {
		if contextSlots <= 0 || len(out) >= capacity {
			break
		}
		out = append(out, cand.id)
		contextSlots--
	}
	// the core: the ranked list in its stable order
	core := capacity - capacity/3
	for _, cand := range ranked {
		if len(out) >= core {
			break
		}
		if !slices.Contains(out, cand.id) {
			out = append(out, cand.id)
		}
	}
	// the spare room: group more together per block. Each pick is the
	// best score with its block's bonus; ties keep the ranked order,
	// and the pick order is the trim order (the last in goes first).
	byID := map[string]quickCandidate{}
	for _, cand := range ranked {
		byID[cand.id] = cand
	}
	blocks := map[string]int{}
	for _, id := range out {
		if cand, ok := byID[id]; ok {
			blocks[cand.tab+"\x00"+cand.group]++
		}
	}
	for len(out) < capacity {
		best, bestScore := -1, math.Inf(-1)
		for i, cand := range ranked {
			if slices.Contains(out, cand.id) {
				continue
			}
			if score := cand.score + quickGroupBonus(blocks[cand.tab+"\x00"+cand.group]); score > bestScore {
				best, bestScore = i, score
			}
		}
		if best < 0 {
			break
		}
		cand := ranked[best]
		out = append(out, cand.id)
		blocks[cand.tab+"\x00"+cand.group]++
	}
	return out
}

// list is Quick's commands at a phone's fill.
func (s *quickStore) list(env cmdEnv) []string { return s.listFor(env, quickSize) }

// quickGroup is one group of Quick's buttons, as its own menu groups
// them (pins their own group, first).
type quickGroup struct {
	title  string
	ids    []string
	labels map[string]string
}

// groups is Quick filled to capacity, grouped: pins first, then each
// command under its own tab-or-menu group, groups in the order their
// first command ranks, commands in ranked order within a group. A
// caption shared by two tabs says which tab it is.
func (s *quickStore) groups(env cmdEnv, capacity int) []quickGroup {
	ids := s.listFor(env, capacity)
	byID := map[string]quickCandidate{}
	for _, cand := range s.ranked(env) {
		byID[cand.id] = cand
	}
	type bucket struct {
		tab, group string
		g          quickGroup
	}
	var buckets []*bucket
	seen := map[string]*bucket{}
	for _, id := range ids {
		cand, ok := byID[id]
		tab, group, label := cand.tab, cand.group, cand.label
		if s.pinned(id) {
			tab, group = "", TL("Pinned")
		} else if !ok {
			continue
		}
		key := tab + "\x00" + group
		b := seen[key]
		if b == nil {
			b = &bucket{tab: tab, group: group, g: quickGroup{title: group, labels: map[string]string{}}}
			seen[key] = b
			buckets = append(buckets, b)
		}
		b.g.ids = append(b.g.ids, id)
		if label != "" {
			b.g.labels[id] = label
		}
	}
	captions := map[string]int{}
	for _, b := range buckets {
		captions[b.group]++
	}
	out := make([]quickGroup, 0, len(buckets))
	for _, b := range buckets {
		if captions[b.group] > 1 && b.tab != "" && b.tab != b.group {
			b.g.title = T(b.tab) + " · " + T(b.group) // both halves, not the joined key
		}
		out = append(out, b.g)
	}
	return out
}

// quickCapacity is how many commands Quick is filled with for room:
// a phone's two rows, a desktop's three, generously — the build then
// trims what does not actually fit (ribbon.go), so the tab fills the
// window it has without scrolling.
func quickCapacity(room float32, phone bool) int {
	if room <= 0 {
		return quickSize
	}
	if phone {
		return min(max(int(room/34), 8), 28)
	}
	return min(max(int(room/30), 12), quickMax)
}

// pinned reports whether id is pinned to the Quick tab.
func (s *quickStore) pinned(id string) bool { return slices.Contains(s.data.Pins, id) }

// pin pins id to the Quick tab, at its end.
func (s *quickStore) pin(id string) {
	if s.pinned(id) {
		return
	}
	s.data.Pins = append(s.data.Pins, id)
	s.data.Hidden = slices.DeleteFunc(s.data.Hidden, func(x string) bool { return x == id })
	for _, md := range []bool{false, true} {
		if !slices.Contains(s.order[md], id) {
			s.order[md] = append(s.order[md], id)
		}
	}
	s.gen++
	s.save()
}

// unpin takes id off the Quick tab: unpinned if pinned, else kept off it
// (hidden) until pinned again.
func (s *quickStore) unpin(id string) {
	if s.pinned(id) {
		s.data.Pins = slices.DeleteFunc(s.data.Pins, func(x string) bool { return x == id })
	} else if !slices.Contains(s.data.Hidden, id) {
		s.data.Hidden = append(s.data.Hidden, id)
	}
	for md := range s.order {
		s.order[md] = slices.DeleteFunc(s.order[md], func(x string) bool { return x == id })
	}
	s.gen++
	s.save()
}

// groupUse is how much a group was used as the app started.
func (s *quickStore) groupUse(g ribbonGroup) float64 {
	var n float64
	for _, h := range g.homes {
		if h.id == "elements" {
			for _, el := range toolbarElements {
				n += s.frozen[elementCommandID(el)]
			}
			continue
		}
		n += s.frozen[h.id]
	}
	return n
}

// groupsOf are t's groups in the ribbon's order: the standard one, or
// in Smart the most used first (a Production stage's group stays first;
// unused groups keep their standard order after the used ones).
func (r *ribbonBar) groupsOf(t ribbonTab) []ribbonGroup {
	if !r.env.smart || t.title == quickTab || t.contextual {
		return t.groups
	}
	s := r.w.quick()
	gs := slices.Clone(t.groups)
	sort.SliceStable(gs, func(i, j int) bool {
		si, sj := gs[i].stage != 0, gs[j].stage != 0
		if si != sj {
			return si
		}
		return s.groupUse(gs[i]) > s.groupUse(gs[j])
	})
	return gs
}

// The order: Smart or Fixed.

// ribbonOrderPref is the order the lock was last set to on a phone or
// the desktop (a new window's, and after a restart): "smart", "fixed", or
// "" (Smart on a phone, Fixed on the desktop).
func ribbonOrderPref(phone bool) string {
	if phone {
		return "ribbon-order-phone"
	}
	return "ribbon-order-desktop"
}

// ribbonSmart reports whether the window's ribbon is in the Smart order:
// as the lock was set in this window, else as it was last set on a
// phone or the desktop, else Smart on a phone and Fixed on the desktop.
func (w *MainWindow) ribbonSmart() bool {
	order := w.ribbonOrder
	if order == "" && w.settings != nil {
		order = w.settings.GetString(ribbonOrderPref(w.narrow))
	}
	switch order {
	case "smart":
		return true
	case "fixed":
		return false
	}
	return w.narrow
}

// toggleRibbonOrder is the lock's tap: Smart to Fixed or back, in this
// window, the tab in front kept if both have it.
func (w *MainWindow) toggleRibbonOrder() {
	if w.app != nil { // the others keep theirs, whatever this one saves
		for _, x := range w.app.windows {
			if x != w && x.ribbonOrder == "" {
				x.ribbonOrder = map[bool]string{true: "smart", false: "fixed"}[x.ribbonSmart()]
			}
		}
	}
	defer func() { // remembered for a new window, and the next start
		if w.settings != nil {
			w.settings.SetString(ribbonOrderPref(w.narrow), w.ribbonOrder)
			_ = w.settings.Save()
		}
	}()
	if w.ribbonSmart() {
		w.ribbonOrder = "fixed"
		w.setStatus(T("Ribbon order: Fixed — the standard order (the lock again for Smart)"))
	} else {
		w.ribbonOrder = "smart"
		w.setStatus(T("Ribbon order: Smart — the Quick tab first, groups by use (the lock again for Fixed)"))
	}
	w.ribbonRefresh()
	w.refreshMenu() // the item's check
}

// quickLabels are the Quick tab's labels where a tab's short one needs
// its group ("Next" is Adaptation > Passages' next source passage).
var quickLabels = map[string]string{
	"source.newScene": TL("New Scene from Source"), "source.goScene": TL("To the Script"), "source.show": TL("In the Source"),
	"edit.findNext": TL("Find Next"), "edit.findPrevious": TL("Find Previous"), "source.update": TL("Update Links"),
	"source.linkUp": TL("Link Up"), "source.link": TL("Link"), "production.nextScene": TL("Next Scene"),
	"view.production": TL("Production"), "file.newEmpty": TL("New Empty"),
}

// quickPhoneLabels are elements' labels on a phone's Quick tab (the
// name and tooltip stay the full one).
var quickPhoneLabels = map[string]string{elementScene: TL("Scene"), elementParenthetical: TL("Paren.")}

// quickLabel is c's label on the Quick tab: one that stands alone.
func quickLabel(c *command, env cmdEnv) string {
	if l, ok := quickLabels[c.id]; ok {
		return l
	}
	return c.ribbonLabelIn(env)
}

// quickRoom is the width Quick may fill: the window's, less padding.
func (r *ribbonBar) quickRoom() float32 {
	if r.w.fyneWindow == nil {
		return 0
	}
	return r.w.fyneWindow.Canvas().Size().Width - 2*theme.Padding()
}

// quickButton is id's button on Quick (an element's as the Write tab
// has it; label its place's own, where the group says the rest).
func (r *ribbonBar) quickButton(id, label string) *ribbonButton {
	c := cmd(id)
	b := newRibbonButton(r, c, false)
	if el, ok := strings.CutPrefix(id, "format.element."); ok {
		b.label, b.mark = T(el), elementMarks[el]
		if short, ok := quickPhoneLabels[el]; ok && r.phone {
			b.label = T(short) // one more in a phone's width
		}
		b.keys = c.keysShort()
	} else if label != "" {
		b.label = T(label)
	} else {
		b.label = quickLabel(c, r.env) // its name stays the full label
	}
	b.quick = true
	return b
}

// quickTabGroups is the Quick tab's groups for this window: filled to
// its width, grouped as their own menus group them, at the capacity
// the build trimmed to because the generous fill did not actually
// fit (r.quickCap).
func (r *ribbonBar) quickTabGroups() []ribbonGroup {
	capacity := quickCapacity(r.quickRoom(), r.phone)
	if r.quickCap > 0 {
		capacity = min(capacity, r.quickCap)
	}
	r.quickSelected = r.w.quick().listFor(r.env, capacity)
	var out []ribbonGroup
	var flow []quickGroup
	for _, g := range r.w.quick().groups(r.env, capacity) {
		ids := g.ids
		if len(ids) == 0 {
			continue
		}
		if r.phone { // one two-row flow, groups separated in it (ribbon.go)
			g.ids = ids
			flow = append(flow, g)
			continue
		}
		out = append(out, ribbonGroup{title: g.title, quickIDs: ids, quickLabels: g.labels})
	}
	if r.phone && len(flow) > 0 {
		var ids []string
		labels := map[string]string{}
		for _, g := range flow {
			ids = append(ids, g.ids...)
			for id, label := range g.labels {
				labels[id] = label
			}
		}
		out = append(out, ribbonGroup{title: quickTab, quickIDs: ids, quickLabels: labels, quickFlow: flow})
	}
	return out
}

// quickButtons are the Quick commands' buttons in one list, grouped
// order (the Quick row's).
func (r *ribbonBar) quickButtons() []*ribbonButton {
	var out []*ribbonButton
	for _, g := range r.w.quick().groups(r.env, quickCapacity(r.quickRoom(), r.phone)) {
		for _, id := range g.ids {
			out = append(out, r.quickButton(id, g.labels[id]))
		}
	}
	return out
}

// quickRows lays a phone Quick group's buttons out in two rows, in
// their order, row by row: the first row the larger half, so a phone
// shows them all without a swipe.
func quickRows(bs []*ribbonButton) fyne.CanvasObject {
	n := (len(bs) + 1) / 2
	row := func(bs []*ribbonButton) fyne.CanvasObject {
		objs := make([]fyne.CanvasObject, len(bs))
		for i, b := range bs {
			objs[i] = b
		}
		return container.New(layout.NewCustomPaddedHBoxLayout(2), objs...)
	}
	return container.New(layout.NewCustomPaddedVBoxLayout(2), row(bs[:n]), row(bs[n:]))
}

// quickRowShown reports whether the desktop's Quick row shows: set, in
// the Fixed order (Smart has the tab), not on a phone.
func (r *ribbonBar) quickRowShown() bool {
	w := r.w
	return w.settings != nil && w.settings.GetBoolean(quickRowPref) && !r.env.smart && !w.narrow
}

// buildQuickRow makes the desktop's Quick row again (or hides it):
// grouped, filling the window's width, trimmed to what fits.
func (r *ribbonBar) buildQuickRow() {
	for _, b := range r.rowButtons {
		b.hover.Out(r.w.tooltips, b.hoverTip())
	}
	r.rowButtons = nil
	r.quickRow.Objects = nil
	if r.quickRowShown() && !r.folded {
		room := r.quickRoom()
		capacity := min(max(int(room/64), 8), 32) // one row: wider buttons, fewer
		for {
			r.rowButtons = nil
			r.quickRow.Objects = nil
			for gi, g := range r.w.quick().groups(r.env, capacity) {
				ids := g.ids
				if len(ids) == 0 {
					continue
				}
				if gi > 0 && len(r.rowButtons) > 0 {
					r.quickRow.Add(widget.NewSeparator())
				}
				for _, id := range ids {
					b := r.quickButton(id, g.labels[id])
					b.row = true
					b.keys = "" // the tooltip has them: the row stays narrow
					r.rowButtons = append(r.rowButtons, b)
					r.quickRow.Add(b)
				}
			}
			if room <= 0 || r.quickRow.MinSize().Width <= room || capacity <= 1 {
				break
			}
			capacity-- // re-selected smaller: grouping made for the room
		}
	}
	shown := len(r.rowButtons) > 0 && !r.folded
	setVisible(r.quickRowBox, shown)
	r.quickRow.Refresh()
}

// quickMenu is a ribbon button's menu (a long press, a right-click): pin
// it to the Quick tab, or take it off.
func (r *ribbonBar) quickMenu(b *ribbonButton) *fyne.Menu {
	if b.c == nil || !quickCounts(b.c.id) || b.onTabRow() {
		return nil
	}
	id := b.c.id
	s := r.w.quick()
	on := false
	for _, b := range append(slices.Clone(r.buttons), r.rowButtons...) {
		on = on || b.quick && b.c != nil && b.c.id == id
	}
	var item *fyne.MenuItem
	switch {
	case s.pinned(id):
		item = fyne.NewMenuItem(T("Unpin from Quick"), func() { r.w.unpinQuick(id) })
	case on:
		item = fyne.NewMenuItem(T("Remove from Quick"), func() { r.w.unpinQuick(id) })
	default:
		item = fyne.NewMenuItem(T("Pin to Quick"), func() { r.w.pinQuick(id) })
	}
	items := []*fyne.MenuItem{item}
	if row := cmd("set.quickRow"); row.applies(r.env) { // the desktop's, as Office's right-click has it
		it := fyne.NewMenuItem(T("Show the Quick Row"), func() { row.run(r.w) })
		if r.quickRowShown() && !r.folded {
			it.Label = T("Hide the Quick Row")
		}
		items = append(items, fyne.NewMenuItemSeparator(), it)
	}
	return fyne.NewMenu("", items...)
}

// pinQuick pins id to the Quick tab, at its end.
func (w *MainWindow) pinQuick(id string) {
	s := w.quick()
	s.pin(id)
	w.setStatus(T("%s pinned to the Quick tab", cmd(id).labelIn(w.cmdEnv())))
	w.quickChanged()
}

// unpinQuick takes id off the Quick tab.
func (w *MainWindow) unpinQuick(id string) {
	pinned := w.quick().pinned(id)
	w.quick().unpin(id)
	if pinned {
		w.setStatus(T("%s unpinned from the Quick tab", cmd(id).labelIn(w.cmdEnv())))
	} else {
		w.setStatus(T("%s taken off the Quick tab (pin it to have it back)", cmd(id).labelIn(w.cmdEnv())))
	}
	w.quickChanged()
}

// quickChanged shows a pin's change in every window's ribbon.
func (w *MainWindow) quickChanged() {
	ws := []*MainWindow{w}
	if w.app != nil {
		for _, x := range w.app.windows {
			if x != w {
				ws = append(ws, x)
			}
		}
	}
	for _, x := range ws {
		x.ribbonRefresh()
	}
}

// showQuickMenu shows b's menu at pos (or under it).
func (r *ribbonBar) showQuickMenu(b *ribbonButton, pos fyne.Position) bool {
	m := r.buttonMenu(b)
	if m == nil {
		return false
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(b)
	if c == nil {
		return false
	}
	if pos == (fyne.Position{}) {
		pos = belowObject(b)
	}
	b.hover.Out(r.w.tooltips, b.hoverTip())
	showMenuAt(m, c, pos)
	return true
}

// The commands: the lock and the desktop's Quick row.
func quickCommands() []*command {
	lock := &command{id: "view.ribbonLock", label: "Lock Ribbon Order", ribbonLabel: "Lock", icon: res(unlockIcon),
		when: func(e cmdEnv) bool { return e.ribbon },
		iconFor: func(w *MainWindow) fyne.Resource {
			if w.ribbonSmart() {
				return unlockIcon
			}
			return lockIcon
		},
		nameFor: func(w *MainWindow) string {
			if w.ribbonSmart() {
				return T("Ribbon order: Smart, the Quick tab first and groups by use (tap to lock to the standard order)")
			}
			return T("Ribbon order: Fixed, the standard order (tap for Smart: the Quick tab first, groups by use)")
		},
		checked: func(w *MainWindow) bool { return !w.ribbonSmart() },
		run:     (*MainWindow).toggleRibbonOrder}
	fold := &command{id: "view.foldRibbon", label: "Fold Ribbon", ribbonLabel: "Fold", icon: theme.MoveUpIcon,
		tip:  "Fold the ribbon's buttons away for more screen (the tab row stays); again to unfold",
		when: func(e cmdEnv) bool { return e.ribbon },
		iconFor: func(w *MainWindow) fyne.Resource {
			if w.ribbon != nil && w.ribbon.folded {
				return theme.MoveDownIcon()
			}
			return theme.MoveUpIcon()
		},
		nameFor: func(w *MainWindow) string {
			if w.ribbon != nil && w.ribbon.folded {
				return T("Unfold the ribbon")
			}
			return T("Fold the ribbon away for more screen")
		},
		checked: func(w *MainWindow) bool { return w.ribbon != nil && w.ribbon.folded },
		run: func(w *MainWindow) {
			if w.ribbon != nil {
				w.ribbon.toggleFold()
			}
		}}
	row := toggleSetting("set.quickRow", T("Quick Row"), quickRowPref, quickIcon, nil)
	row.tip = "The Quick commands in a row under the ribbon, while the order is Fixed"
	row.when = func(e cmdEnv) bool { return e.ribbon && !e.smart && !e.phone } // Smart and a phone have the tab
	return []*command{lock, fold, row}
}
