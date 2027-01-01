// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"math"
	"strings"

	"fyne.io/fyne/v2/theme"
)

// The ribbon fits the window it has (Joop, 2027-01-01: flexible fit,
// bigger screens a bigger ribbon, smaller smart picking; importance
// scores by category, auto-grouped, redone as the screen size changes,
// auto/quick). A tab wider than the room demotes its least important
// small buttons into their group's More (the ⋯ launcher, so nothing is
// lost, only grouped away); a wide window promotes a group's More
// commands back into the group, most important first, while they fit.
// Large buttons (the verbs), compact tool rows, the elements and the
// format's own buttons (build shrinks those first) never move, and
// Chat never leaves sight (Joop: no way back to it). A phone's ribbon
// scrolls and does not flex.
//
// Importance is a score, not a list to keep by hand: the command's
// category (its id's first part), its authored place in its group
// (earlier counts more), a home's flex mark (dock.go: the panes that
// used to sit under More by hand), the Quick priorities, and — in
// Smart (auto/quick) order only — the frozen usage counts and pins
// (quick.go: nothing moves under the finger; Fixed keeps the authored
// score alone). Promoted and demoted buttons auto-group with their
// group: in its columns on the tab, or on its More tab.

const (
	// flexPromoteRoom is the breakpoint a window needs before More
	// commands come out onto the tab: the authored layout is the
	// ~1000 px desktop's, a bigger screen earns the bigger ribbon.
	// Between the authored fit and this breakpoint nothing moves, so
	// resizing around a breakpoint does not flicker buttons in and
	// out (hysteresis); demotion happens only on real overflow.
	flexPromoteRoom = 1120
	flexMaxSteps    = 48 // demotions/promotions tried in one build
)

// flexGuard are commands never grouped away, however narrow: the way
// back to chat, and undo/redo. Pins are guarded too (flexDemotePick).
var flexGuard = map[string]bool{
	"view.chat": true, "edit.undo": true, "edit.redo": true,
}

// flexKey names a home in its tab and group (a command may sit in
// several groups; each place flexes on its own).
func flexKey(tab, group, id string) string { return tab + "\x00" + group + "\x00" + id }

// flexCategory is a category's base importance: writing and finding
// first, the window's own arrangement and settings last.
var flexCategory = map[string]float64{
	"write": 60, "format": 58, "edit": 56, "md": 54, "file": 50,
	"source": 48, "view": 44, "production": 42, "versions": 40,
	"collab": 40, "structure": 38, "cards": 36, "chars": 36,
	"tableread": 34, "revision": 34, "page": 32, "help": 20,
	"app": 18, "set": 12,
}

// flexScore is home h's importance in its group (place: its authored
// index, of n): higher stays in sight longer and comes out of More
// sooner.
func (r *ribbonBar) flexScore(h home, place, n int) float64 {
	cat, _, _ := strings.Cut(h.id, ".")
	score := flexCategory[cat]
	if n > 1 {
		score += 20 * float64(n-1-place) / float64(n-1) // earlier in the group counts more
	} else {
		score += 20
	}
	if h.large {
		score += 40
	}
	score -= 30 * float64(h.flex) // authored: this one goes under More first
	score += quickPriority(r.env)[h.id] / 2
	score += r.flexContextBoost(h.id)
	// Usage shifts importance subtly and personally: the frozen
	// counts (quick.go: nothing moves under the finger) nudge a
	// command this person actually uses up by a few points, enough
	// to break a near-tie in their favour, never enough to overturn
	// the authored order or a flex mark. Smart (auto/quick) nudges
	// a little stronger; pins are guarded outright.
	uses := math.Log1p(r.w.quick().frozen[h.id])
	if r.env.smart {
		score += min(2*uses, 12)
	} else {
		score += min(uses, 6)
	}
	return score
}

// flexContextBoost is the context's say in importance: what the
// moment is about stays in sight longer (adapting keeps Source,
// a shared script keeps Chat/Changes, the Characters pane in sight
// keeps Characters, an import's doubts keep Import Notes).
func (r *ribbonBar) flexContextBoost(id string) float64 {
	env := r.env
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

// flexGroup is g as it is laid out now: demoted homes under its More,
// promoted More homes among its own (auto-grouped either way).
func (r *ribbonBar) flexGroup(tab string, g ribbonGroup) ribbonGroup {
	if len(r.flexOff) == 0 && len(r.flexOn) == 0 {
		return g
	}
	out := g
	out.homes, out.more = nil, nil
	for _, h := range g.homes {
		if r.flexOff[flexKey(tab, g.title, h.id)] {
			h.large, h.compact = false, false // a plain small button under More, label kept
			out.more = append(out.more, h)
			continue
		}
		out.homes = append(out.homes, h)
	}
	for _, h := range g.more {
		if r.flexOn[flexKey(tab, g.title, h.id)] {
			out.homes = append(out.homes, h)
			continue
		}
		out.more = append(out.more, h)
	}
	return out
}

// flexFit makes tab t fit room (the window's width for the groups):
// first the format's own buttons shrink (build's old way), then the
// least important small buttons demote into More; on a wide window
// the most important More commands promote out while they fit. The
// groups are rebuilt after each move and measured as built.
func (r *ribbonBar) flexFit(t ribbonTab, room float32) {
	width := func() float32 { return r.groupBox.MinSize().Width }
	for steps := 0; width() > room && steps < flexMaxSteps; steps++ {
		if r.blocksShown > 0 {
			r.blocksMax = r.blocksShown - 1
			r.buildGroups(t)
			continue
		}
		key, ok := r.flexDemotePick(t, width()-room)
		if !ok {
			return
		}
		r.flexOff[key] = true
		r.buildGroups(t)
	}
	// Promotion is for a tab that fits as authored on a wide window:
	// one that had to shrink or demote to fit has no room to give
	// back, and promoting then would pick the just-demoted homes out
	// of the effective More as no-ops, spinning every step.
	if room < flexPromoteRoom || len(r.flexOff) > 0 || r.blocksMax >= 0 {
		return
	}
	for steps := 0; steps < flexMaxSteps; steps++ {
		key, ok := r.flexPromotePick(t)
		if !ok {
			return
		}
		r.flexOn[key] = true
		r.buildGroups(t)
		if width() > room { // it did not fit: back under More, try the next
			delete(r.flexOn, key)
			r.flexTried[key] = true
			r.buildGroups(t)
		}
	}
}

// flexItem is one home in a group's simulated layout: its kind and
// its button's width as built.
type flexItem struct {
	key   string // flexKey, for a demotable home
	score float64
	kind  byte // 'L' large, 'C' compact, 'S' small, '-' separator, '?' special
	width float32
}

// flexItems simulates each shown group's layout from the buttons as
// built (groupContent's columns: large a column each, compact rows,
// smalls three to a column), so a demotion's saving can be told
// before rebuilding: removing one of three in a column may save
// nothing, removing the fourth saves a column.
func (r *ribbonBar) flexItems(t ribbonTab) [][]flexItem {
	used := map[string]int{} // byID queues, in build order
	buttonWidth := func(id string) float32 {
		bs := r.byID[id]
		if used[id] < len(bs) {
			w := bs[used[id]].MinSize().Width
			used[id]++
			return w
		}
		return 72 // not built (does not apply): a small button's guess
	}
	var groups [][]flexItem
	for _, g := range r.groupsOf(t) {
		eg := r.flexGroup(t.title, g)
		if eg.when != nil && !eg.when(r.env) || eg.stage != 0 && eg.stage != r.stage+1 {
			continue
		}
		var items []flexItem
		for i, h := range eg.homes {
			switch {
			case h.sep:
				items = append(items, flexItem{kind: '-'})
			case h.keys || h.phoneOnly:
				// not on a desktop ribbon as a plain button
				if h.phoneOnly {
					continue
				}
				items = append(items, flexItem{kind: 'S', width: buttonWidth(h.id)})
			case commands().byID[h.id] == nil:
				items = append(items, flexItem{kind: '?', width: 96}) // elements, formatButtons, …
			case !cmd(h.id).applies(r.env):
				continue
			case h.large:
				items = append(items, flexItem{kind: 'L', width: buttonWidth(h.id)})
			case h.compact:
				items = append(items, flexItem{kind: 'C', width: buttonWidth(h.id)})
			default:
				items = append(items, flexItem{key: flexKey(t.title, g.title, h.id),
					score: r.flexScore(h, i, len(eg.homes)), kind: 'S', width: buttonWidth(h.id)})
			}
		}
		groups = append(groups, items)
	}
	return groups
}

// flexGroupWidth is a simulated group's width without item skip
// (-1: with them all), groupContent's column rules.
func flexGroupWidth(items []flexItem, skip int) float32 {
	var cols []float32
	var smalls []float32
	var row float32
	rowN := 0
	flushRow := func() {
		if rowN > 0 {
			smalls = append(smalls, row)
			row, rowN = 0, 0
		}
	}
	flush := func() {
		flushRow()
		for len(smalls) > 0 {
			n := min(3, len(smalls))
			w := float32(0)
			for _, s := range smalls[:n] {
				w = max(w, s)
			}
			cols = append(cols, w)
			smalls = smalls[n:]
		}
	}
	for i, it := range items {
		if i == skip {
			continue
		}
		switch it.kind {
		case '-':
			flushRow()
		case 'L':
			flush()
			cols = append(cols, it.width)
		case 'C':
			if rowN > 0 {
				row += 2
			}
			row += it.width
			rowN++
		default: // 'S', '?'
			flushRow()
			smalls = append(smalls, it.width)
		}
	}
	flush()
	w := float32(0)
	for i, c := range cols {
		if i > 0 {
			w += theme.Padding()
		}
		w += c
	}
	return w
}

// flexDemotePick picks the next home to demote: the least important,
// full stop, ties broken by saving then by key. A stable order: the
// demotion sequence is the importance order, so a narrower window's
// demoted set always contains a wider one's (no button comes back
// as the window shrinks, none flickers at a breakpoint), and the
// same width always makes the same layout. Guarded commands, pins
// and a group's last home never demote; what cannot demote and
// still does not fit scrolls, unimportant later, with an edge cue
// (ribbon.go: flexEdgeCue).
func (r *ribbonBar) flexDemotePick(t ribbonTab, overflow float32) (string, bool) {
	type cand struct {
		key    string
		score  float64
		saving float32
	}
	var cands []cand
	for _, items := range r.flexItems(t) {
		homes := 0
		for _, it := range items {
			if it.key != "" {
				homes++
			}
		}
		full := flexGroupWidth(items, -1)
		for i, it := range items {
			id := it.key[strings.LastIndex(it.key, "\x00")+1:]
			if it.key == "" || homes <= 1 || flexGuard[id] || r.w.quick().pinned(id) {
				continue
			}
			cands = append(cands, cand{it.key, it.score, full - flexGroupWidth(items, i)})
		}
	}
	if len(cands) == 0 {
		return "", false
	}
	_ = overflow // importance decides; the loop measures as built
	best := cands[0]
	for _, c := range cands[1:] {
		if c.score < best.score ||
			c.score == best.score && (c.saving > best.saving ||
				c.saving == best.saving && c.key < best.key) {
			best = c
		}
	}
	return best.key, true
}

// flexPromotePick picks the most important More home not yet tried
// that could come out onto the tab: a plain command, not a setting
// (settings keep their ✓ on the More tab), not already on the tab.
func (r *ribbonBar) flexPromotePick(t ribbonTab) (string, bool) {
	bestKey, bestScore := "", math.Inf(-1)
	for _, g := range r.groupsOf(t) {
		eg := r.flexGroup(t.title, g)
		if eg.when != nil && !eg.when(r.env) || eg.stage != 0 && eg.stage != r.stage+1 {
			continue
		}
		onTab := map[string]bool{}
		for _, h := range eg.homes {
			onTab[h.id] = true
		}
		// the authored More only: a demoted home in the effective
		// More is not a promotion candidate (flexGroup would leave
		// it where it is), and neither is one already promoted
		for i, h := range g.more {
			key := flexKey(t.title, g.title, h.id)
			if h.sep || h.large || h.compact || h.keys || h.phoneOnly || onTab[h.id] ||
				h.sub != nil || h.items != nil || // a submenu stays on More, whole
				r.flexOn[key] || r.flexTried[key] || strings.HasPrefix(h.id, "set.") ||
				commands().byID[h.id] == nil || !cmd(h.id).applies(r.env) {
				continue
			}
			if s := r.flexScore(h, i, len(g.more)); s > bestScore {
				bestKey, bestScore = key, s
			}
		}
	}
	return bestKey, bestKey != ""
}
