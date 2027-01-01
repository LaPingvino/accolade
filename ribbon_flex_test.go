// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// The ribbon flexes to the window (ribbon_flex.go): at a desktop's
// 1000 px the View tab fits with its least important panes grouped
// into More (Storyboard first) and Chat in sight; a wide window
// shows them all and promotes More commands out; a narrow one
// demotes further and still fits. Resizing redoes the layout.
func TestRibbonFlex(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	at := func(width float32) {
		t.Helper()
		w.fyneWindow.Resize(fyne.NewSize(width, 700))
		w.fyneWindow.Canvas().Capture()
		r.selectTab("View")
		w.fyneWindow.Canvas().Capture()
		if got, room := r.groupBox.MinSize().Width, width-2*theme.Padding(); got > room {
			t.Errorf("at %v: View %v wide, more than %v", width, got, room)
		}
		if buttonOf(r, "view.chat") == nil {
			t.Errorf("at %v: Chat grouped away", width)
		}
	}
	at(1000)
	if buttonOf(r, "view.storyboard") != nil {
		t.Error("at 1000: Storyboard in sight, want it under Panes' More")
	}
	if buttonOf(r, "view.cards") == nil || buttonOf(r, "view.source") == nil {
		t.Error("at 1000: Cards/Source grouped away, want them in sight")
	}
	at(1600)
	for _, id := range []string{"view.storyboard", "view.characters", "view.production", "view.help", "view.dock"} {
		if buttonOf(r, id) == nil {
			t.Errorf("at 1600: %s not in sight on the bigger ribbon", id)
		}
	}
	// a More command promoted out on the wide window (Show's, say)
	promoted := false
	for _, id := range []string{"set.lineNumbers", "view.tip", "view.headingsOnly", "view.showAll", "view.zoomIn"} {
		if buttonOf(r, id) != nil {
			promoted = true
		}
	}
	if !promoted {
		t.Error("at 1600: nothing promoted out of More")
	}
	at(760)
	if buttonOf(r, "view.storyboard") != nil {
		t.Error("at 760: Storyboard in sight")
	}
	at(1600) // and back: the layout is redone for the size it has
	if buttonOf(r, "view.storyboard") == nil {
		t.Error("back at 1600: Storyboard not in sight again")
	}
}

// The flex invariants (Agy's guards): a stable importance order, so
// demotion is monotonic in width and the same width always makes the
// same layout; breakpoints with hysteresis, so nothing promotes
// below flexPromoteRoom; guards never grouped away; and what still
// does not fit scrolls with an edge cue saying so.
func TestRibbonFlexInvariants(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	demotedAt := func(width float32) map[string]bool {
		t.Helper()
		w.fyneWindow.Resize(fyne.NewSize(width, 700))
		w.fyneWindow.Canvas().Capture()
		r.selectTab("View")
		w.fyneWindow.Canvas().Capture()
		out := map[string]bool{}
		for k := range r.flexOff {
			out[k] = true
		}
		if buttonOf(r, "view.chat") == nil {
			t.Errorf("at %v: guarded Chat grouped away", width)
		}
		return out
	}
	// monotonic: narrower demotes a superset of wider
	prev := demotedAt(1600)
	for _, width := range []float32{1300, 1150, 1050, 1000, 900, 800, 700} {
		cur := demotedAt(width)
		for k := range prev {
			if !cur[k] {
				t.Errorf("at %v: %s back in sight after demoting wider (unstable order)", width, k)
			}
		}
		prev = cur
	}
	// deterministic: same width, same layout, either direction
	a := demotedAt(1000)
	demotedAt(1600)
	b := demotedAt(1000)
	if len(a) != len(b) {
		t.Errorf("at 1000 twice: %d then %d demoted", len(a), len(b))
	}
	for k := range a {
		if !b[k] {
			t.Errorf("at 1000 twice: %s demoted once only", k)
		}
	}
	// breakpoint hysteresis: below flexPromoteRoom nothing promotes
	w.fyneWindow.Resize(fyne.NewSize(flexPromoteRoom-40, 700))
	w.fyneWindow.Canvas().Capture()
	r.selectTab("View")
	if len(r.flexOn) != 0 {
		t.Errorf("below the promote breakpoint: %v promoted", r.flexOn)
	}
	// guards on Edit too, however narrow
	w.fyneWindow.Resize(fyne.NewSize(640, 700))
	w.fyneWindow.Canvas().Capture()
	r.selectTab("Edit")
	if buttonOf(r, "edit.undo") == nil || buttonOf(r, "edit.redo") == nil {
		t.Error("at 640: guarded Undo/Redo grouped away")
	}
	// what still does not fit scrolls, with the edge cue showing
	r.selectTab("View")
	w.fyneWindow.Canvas().Capture()
	if r.groupBox.MinSize().Width > r.groups.Size().Width && !r.flexCueR.Visible() {
		t.Error("groups overflow with no right edge cue")
	}
	if r.flexCueR.Visible() {
		r.flexCueR.OnTapped()
		if r.groups.Offset.X <= 0 {
			t.Error("edge cue did not scroll the groups")
		}
	}
}

// Usage on disk shifts importance subtly and personally: a heavy
// Storyboard user in the statistics file (ribbon-usage.json) gets a
// few points, enough for a near-tie, never enough to overturn a
// flex mark or the authored order.
func TestRibbonFlexUsageFile(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	plain := r.flexScore(home{id: "view.storyboard", flex: 2}, 5, 12)
	// the statistics file as it sits on disk, read back at startup
	dir := t.TempDir()
	s := loadQuickStore(dir + "/" + quickFileName)
	for range 200 {
		s.used("view.storyboard")
		s.used("view.help")
	}
	s.save()
	loaded := loadQuickStore(s.path)
	if loaded.frozen["view.storyboard"] < 199 {
		t.Fatalf("usage file read back: %v", loaded.frozen["view.storyboard"])
	}
	w.ownQuick = loaded
	if w.app != nil {
		w.app.quick = loaded
	}
	used := r.flexScore(home{id: "view.storyboard", flex: 2}, 5, 12)
	if used <= plain {
		t.Errorf("heavy use did not shift importance: %v -> %v", plain, used)
	}
	if shift := used - plain; shift > 12 {
		t.Errorf("usage shift %v, want subtle (<=12)", shift)
	}
	cards := r.flexScore(home{id: "view.cards"}, 4, 12)
	if used >= cards {
		t.Errorf("usage overturned the flex mark: storyboard %v, cards %v", used, cards)
	}
}

// A wide window whose tab still overflows demotes, and then must not
// promote: the demoted home sits in the effective More, and picking
// it back out was a no-op that spun flexFit through all its steps
// rebuilding the ribbon (Agy's catch). Demotion and promotion never
// happen in the same build.
func TestRibbonFlexNoPromoteAfterDemote(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1150, 700))
	w.fyneWindow.Canvas().Capture()
	r.selectTab("View")
	w.fyneWindow.Canvas().Capture()
	if len(r.flexOff) == 0 {
		t.Fatal("at 1150: nothing demoted, the overflow case is not exercised")
	}
	if len(r.flexOn) != 0 {
		t.Errorf("at 1150: promoted %v in the same build that demoted %v", r.flexOn, r.flexOff)
	}
}

// Switching away from an overflowing, scrolled tab leaves the edge
// cues stale unless build refreshes them: resetting the scroll
// offset fires neither OnScrolled nor the cue layout (Agy's catch).
func TestRibbonFlexCuesAfterBuild(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1600, 700))
	w.fyneWindow.Canvas().Capture()
	r.selectTab("View")
	w.fyneWindow.Canvas().Capture()
	r.groups.Offset.X = 50 // as if scrolled on an overflowing tab
	r.flexCues()
	if !r.flexCueL.Visible() {
		t.Fatal("scrolled: left edge cue not showing, stale case not set up")
	}
	r.build() // fitting tab: offset back to 0, cues must follow
	if r.flexCueL.Visible() || r.flexCueR.Visible() {
		t.Errorf("after build on a fitting tab: cues stale (L %v, R %v)",
			r.flexCueL.Visible(), r.flexCueR.Visible())
	}
}

// A demoted home keeps its custom label (and short form) under More;
// only large/compact clear, so it lays out as a plain small button.
func TestRibbonFlexDemotedKeepsLabel(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	g := ribbonGroup{title: "Panes", homes: []home{
		{id: "view.source", label: "Source Pane", short: "Source", large: true},
		at("view.cards"),
	}}
	r.flexOff = map[string]bool{flexKey("View", "Panes", "view.source"): true}
	r.flexOn = map[string]bool{}
	eg := r.flexGroup("View", g)
	if len(eg.more) != 1 {
		t.Fatalf("demoted: more = %v", eg.more)
	}
	if eg.more[0].label != "Source Pane" || eg.more[0].short != "Source" {
		t.Errorf("demoted home lost its label: %+v", eg.more[0])
	}
	if eg.more[0].large || eg.more[0].compact {
		t.Errorf("demoted home still large/compact: %+v", eg.more[0])
	}
}

// A submenu home under More is never promoted onto the tab: it is a
// menu, not a button, and stays whole on the More tab.
func TestRibbonFlexPromoteSkipsSubmenu(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	r.flexOn, r.flexTried = map[string]bool{}, map[string]bool{}
	tab := ribbonTab{title: "View", groups: []ribbonGroup{{
		title: "Show",
		homes: []home{at("view.cards")},
		more:  []home{{id: "view.zoomIn", label: "Open Alone", sub: []home{at("view.zoomIn")}}},
	}}}
	if key, ok := r.flexPromotePick(tab); ok {
		t.Errorf("promoted a submenu home: %q", key)
	}
}
