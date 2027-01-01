// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// quickIDs are the Quick tab's buttons' commands, in order.
func quickIDs(r *ribbonBar) []string {
	var out []string
	for _, b := range r.buttons {
		if b.quick && b.c != nil {
			out = append(out, b.c.id)
		}
	}
	return out
}

// restartQuick is the app started again: the counts read anew.
func restartQuick(w *MainWindow) {
	w.quick().save()
	w.app.quick = nil
	if w.ribbon != nil {
		w.ribbon.builtFor = ""
	}
	w.ribbonRefresh()
}

// toPhone lays w out at a phone's width.
func toPhone(t *testing.T, w *MainWindow) {
	t.Helper()
	w.fyneWindow.Resize(fyne.NewSize(380, 800))
	w.fyneWindow.Canvas().Capture()
	if !w.narrow {
		t.Fatal("not narrow")
	}
}

// The score: the built-in priority per kind and role, the use as the
// app started (log of the count), the counts halving every two weeks.
func TestQuickScoring(t *testing.T) {
	now := time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC)
	old := quickNow
	quickNow = func() time.Time { return now }
	t.Cleanup(func() { quickNow = old })
	s := loadQuickStore(filepath.Join(t.TempDir(), quickFileName))
	el := elementCommandID
	// Parenthetical before Preview: the spare room completes the
	// Element block before opening Print (quickGroupBonus)
	want := []string{el(elementScene), "edit.undo", el(elementAction), el(elementCharacter), el(elementDialogue),
		"file.save", "edit.find", el(elementParenthetical), "view.preview", "edit.redo"}
	if got := s.picks(cmdEnv{}); !slices.Equal(got, want) {
		t.Errorf("a screenplay's picks:\n got %q\nwant %q", got, want)
	}
	src := s.picks(cmdEnv{source: true})
	if !slices.Contains(src, "source.link") || !slices.Contains(src, "source.newScene") || len(src) != quickSize {
		t.Errorf("adapting: %q", src)
	}
	if prod := s.picks(cmdEnv{}); slices.Contains(prod, "production.tag") {
		t.Errorf("a screenplay's first picks have production's Tag (it comes in by use): %q", prod)
	}
	md := s.picks(cmdEnv{markdown: true})
	if md[0] != "md.headings" || slices.Contains(md, el(elementScene)) || !slices.Contains(md, "format.bold") {
		t.Errorf("Markdown's picks %q", md)
	}
	for _, env := range []cmdEnv{{}, {markdown: true}} {
		for _, id := range s.picks(env) {
			if strings.HasPrefix(id, "preview.") || id == "app.palette" || id == "view.menu" || id == "view.ribbonLock" {
				t.Errorf("%s among the picks", id)
			}
		}
	}
	// use: twenty uses of Move Up bring it in, Redo (the last) out
	for range 20 {
		s.used("structure.up")
	}
	s.save()
	s2 := loadQuickStore(s.path)
	if got := s2.picks(cmdEnv{}); !slices.Contains(got, "structure.up") || slices.Contains(got, "edit.redo") {
		t.Errorf("after twenty uses: %q", got)
	}
	if got := s2.frozen["structure.up"]; got != 20 {
		t.Errorf("count %v", got)
	}
	now = now.Add(quickHalfLife) // two weeks on: half
	s3 := loadQuickStore(s.path)
	if got := s3.frozen["structure.up"]; got < 9.99 || got > 10.01 {
		t.Errorf("after two weeks: %v, not 10", got)
	}
	if u := s3.data.Uses["structure.up"]; u.at(now.Add(quickHalfLife)) > 5.01 {
		t.Errorf("after four weeks: %v", u.at(now.Add(quickHalfLife)))
	}
}

// Stable in a session: uses change nothing until the app starts again,
// a source's commands come in at the end, nothing before them moves.
func TestQuickStableInSession(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	toPhone(t, w)
	if !w.cmdEnv().smart || r.selected != quickTab || r.shownTabs()[0].title != quickTab {
		t.Fatalf("a phone's ribbon: smart=%v, %s chosen", w.cmdEnv().smart, r.selected)
	}
	first := quickIDs(r)
	if len(first) < 8 || len(first) > quickMax {
		t.Fatalf("Quick holds %d: %q", len(first), first)
	}
	for range 40 {
		w.noteUse(cmd("structure.down"))
	}
	r.builtFor = ""
	r.refresh()
	if got := quickIDs(r); !slices.Equal(got, first) {
		t.Errorf("moved within the session:\n %q\n %q", first, got)
	}
	r.selectTab("Edit")
	r.selectTab(quickTab)
	if got := quickIDs(r); !slices.Equal(got, first) {
		t.Errorf("moved after another tab: %q", got)
	}
	// a source: Link and New Scene from Source come in (context slots),
	// the core stays
	p := filepath.Join(t.TempDir(), "story.md")
	if err := os.WriteFile(p, []byte(suggestStory), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := w.useSource(p); err != nil {
		t.Fatal(err)
	}
	w.ribbonRefresh()
	got := quickIDs(r)
	if !slices.Contains(got, "source.link") || !slices.Contains(got, "source.newScene") ||
		!slices.Contains(got, elementCommandID(elementScene)) || !slices.Contains(got, "file.save") {
		t.Errorf("a source's commands not in, or the core gone:\n %q\n %q", first, got)
	}
	if b := buttonOf(r, "source.newScene"); b == nil || b.label != "New Scene from Source" {
		t.Errorf("New Scene from Selection on Quick: %+v", b)
	}
	// started again: the uses count
	restartQuick(w)
	if got := quickIDs(r); !slices.Contains(got, "structure.down") {
		t.Errorf("after a restart, Move Down (40 uses) is not on Quick: %q", got)
	}
}

// Pinning: a long press or right-click on any button, Pin to Quick puts
// it in the Pinned group first, kept over a restart; Unpin takes it
// off; Remove takes a pick off for good.
func TestQuickPin(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	toPhone(t, w)
	before := quickIDs(r)
	r.selectTab("Edit")
	b := buttonOf(r, "edit.selectAll")
	ev := &desktop.MouseEvent{Button: desktop.MouseButtonPrimary}
	var fire func()
	oldAfter := longPressAfter
	longPressAfter = func(d time.Duration, f func()) *time.Timer {
		fire = f
		return time.NewTimer(time.Hour)
	}
	t.Cleanup(func() { longPressAfter = oldAfter })
	c := w.fyneWindow.Canvas()
	b.MouseDown(ev)
	fire()
	if c.Overlays().Top() == nil {
		t.Fatal("no menu after a long press")
	}
	if m := r.quickMenu(b); m.Items[0].Label != "Pin to Quick" {
		t.Errorf("the menu: %q", m.Items[0].Label)
	}
	for c.Overlays().Top() != nil {
		c.Overlays().Remove(c.Overlays().Top())
	}
	b.Tapped(&fyne.PointEvent{}) // the release after the long press: no tap
	if b.pressed {
		t.Error("the long press's tap not swallowed")
	}
	r.quickMenu(b).Items[0].Action()
	r.selectTab(quickTab)
	got := quickIDs(r)
	if len(got) == 0 || got[0] != "edit.selectAll" {
		t.Errorf("pinned not first in its Pinned group:\n %q\n %q", before, got)
	}
	restartQuick(w)
	if got := quickIDs(r); got[0] != "edit.selectAll" {
		t.Errorf("after a restart the pin is not first: %q", got)
	}
	sa := buttonOf(r, "edit.selectAll")
	if m := r.quickMenu(sa); m.Items[0].Label != "Unpin from Quick" {
		t.Errorf("a pin's menu: %q", m.Items[0].Label)
	}
	r.quickMenu(sa).Items[0].Action()
	if slices.Contains(quickIDs(r), "edit.selectAll") {
		t.Error("still there after Unpin")
	}
	// a pick taken off stays off
	find := buttonOf(r, "edit.find")
	if m := r.quickMenu(find); m.Items[0].Label != "Remove from Quick" {
		t.Fatalf("a pick's menu: %q", m.Items[0].Label)
	}
	r.quickMenu(find).Items[0].Action()
	restartQuick(w)
	if slices.Contains(quickIDs(r), "edit.find") {
		t.Error("Find back after a restart")
	}
	// the tab row's buttons and a format's own have no menu
	if r.quickMenu(r.order) != nil || r.quickMenu(r.palette) != nil {
		t.Error("the tab row's buttons have the Quick menu")
	}
}

// The lock: Fixed on the desktop, Smart on a phone, one tap switching in
// place (the tab in front kept if both have it), per window; flipping
// twice shows the same ribbon; Smart orders the groups by use.
func TestQuickToggle(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1000, 700))
	w.fyneWindow.Canvas().Capture()
	if w.cmdEnv().smart || tabButton(r, quickTab).Visible() {
		t.Fatal("the desktop starts Smart")
	}
	if r.order.icon != lockIcon || !r.order.checked || r.order.Disabled() {
		t.Error("the lock is not shut in Fixed")
	}
	for range 30 { // Edit > Structure, used a lot before the app started
		w.noteUse(cmd("structure.up"))
	}
	restartQuick(w)
	r.selectTab("Edit")
	fixed := dumpRibbon(r)
	if !strings.Contains(fixed, "## Undo") || strings.Index(fixed, "## Undo") > strings.Index(fixed, "## Structure") {
		t.Errorf("Fixed is not the standard order:\n%s", fixed)
	}
	r.order.Tapped(&fyne.PointEvent{})
	if !w.cmdEnv().smart || r.selected != "Edit" || r.order.icon != unlockIcon {
		t.Fatalf("after the tap: smart=%v, %s chosen", w.cmdEnv().smart, r.selected)
	}
	smart := dumpRibbon(r)
	if strings.Index(smart, "## Structure") > strings.Index(smart, "## Undo") {
		t.Errorf("Smart does not put the used group first:\n%s", smart)
	}
	if r.shownTabs()[0].title != quickTab {
		t.Error("no Quick tab first in Smart")
	}
	// another window keeps its own (a new one starts as the lock was last
	// set on the desktop: Smart now)
	w2, _ := scriptWindow(t, revScript)
	ribbonOnFor(t, w2)
	w.app.windows = append(w.app.windows, w2)
	before := w2.ribbonSmart()
	r.order.Tapped(&fyne.PointEvent{})
	if w2.ribbonSmart() != before || w2.ribbonOrder == "" {
		t.Error("the other window switched too")
	}
	w.app.windows = slices.DeleteFunc(w.app.windows, func(x *MainWindow) bool { return x == w2 })
	if got := dumpRibbon(r); got != fixed {
		t.Errorf("Fixed again differs:\n%s", lineDiff(fixed, got))
	}
	r.order.Tapped(&fyne.PointEvent{})
	if got := dumpRibbon(r); got != smart {
		t.Errorf("Smart again differs:\n%s", lineDiff(smart, got))
	}
	// on Quick, Fixed has no Quick tab: Write; back to Smart keeps Write
	r.selectTab(quickTab)
	w.toggleRibbonOrder()
	if r.selected != "Write" {
		t.Errorf("Fixed from Quick: %s", r.selected)
	}
	w.toggleRibbonOrder()
	if r.selected != "Write" {
		t.Errorf("Smart from Write: %s", r.selected)
	}
	// the lock's key tip, unique with the tabs'; it switches
	w.keyPreview(fyne.KeyF10, 0)
	tips := []string{r.order.tip, r.palette.tip, r.menus.tip}
	for _, tb := range r.shownTabs() {
		tips = append(tips, tb.tip)
	}
	checkTips(t, "Smart's tabs", tips)
	for _, ch := range r.order.tip {
		w.fyneWindow.Canvas().Focused().TypedRune(ch)
	}
	if w.cmdEnv().smart {
		t.Error("the lock's key tip did not switch")
	}
	// in the ☰ menu (View), checked when Fixed
	var found bool
	for _, m := range w.menusMenu().Items {
		for _, it := range m.ChildMenu.Items {
			if it.Label == "Lock Ribbon Order" {
				found = it.Checked
			}
		}
	}
	if !found {
		t.Error("no checked Lock Ribbon Order in ☰")
	}
	// a phone: Smart and Quick at first
	toPhone(t, w2)
	if !w2.cmdEnv().smart || w2.ribbon.selected != quickTab {
		t.Errorf("a phone: smart=%v, %s", w2.cmdEnv().smart, w2.ribbon.selected)
	}
	// remembered per phone or desktop: Fixed on the phone, a new window
	// (or a restart: the settings) starts Fixed there, the desktop as it was
	w2.toggleRibbonOrder()
	w2.ribbonOrder = "" // as a new window has it
	if w2.ribbonSmart() {
		t.Error("the phone's Fixed not remembered")
	}
	if got := w2.settings.GetString(ribbonOrderPref(true)); got != "fixed" {
		t.Errorf("the phone's setting %q", got)
	}
	last := w.ribbonSmart() // w, on the desktop, toggled last
	w.ribbonOrder = ""      // as a new desktop window has it
	if w.ribbonSmart() != last || w.settings.GetString(ribbonOrderPref(false)) == "" {
		t.Error("a new desktop window does not take the desktop's last choice")
	}
}

// A window turning narrow with the page view open keeps the Preview tab
// in front, and a tab the user chose.
func TestQuickNarrowKeepsPreview(t *testing.T) {
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1000, 700))
	w.fyneWindow.Canvas().Capture()
	previewAndWait(t, w)
	toPhone(t, w)
	if r.selected != "Preview" {
		t.Errorf("narrow with the preview: %s in front", r.selected)
	}
	w.closePreview()
	if r.selected != "Write" && r.selected != quickTab {
		t.Errorf("after the preview: %s", r.selected)
	}
	w.fyneWindow.Resize(fyne.NewSize(1000, 700))
	w.fyneWindow.Canvas().Capture()
	r.selectTab("Edit")
	toPhone(t, w)
	if r.selected != "Edit" {
		t.Errorf("narrow took the chosen tab: %s", r.selected)
	}
}

// The Preview tab and Quick: the preview comes forward over Quick and
// gives it back when it closes.
func TestQuickAndPreview(t *testing.T) {
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	toPhone(t, w)
	if r.selected != quickTab {
		t.Fatalf("%s chosen", r.selected)
	}
	previewAndWait(t, w)
	if r.selected != "Preview" {
		t.Errorf("the preview did not come forward: %s", r.selected)
	}
	w.closePreview()
	if r.selected != quickTab {
		t.Errorf("after the preview: %s", r.selected)
	}
}

// The desktop: the Quick tab (Smart) and the Quick row (Fixed, off at
// first) fit 1000 px; the row's buttons have level-one key tips.
func TestQuickFitsDesktop(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1000, 700))
	if r.quickRowBox.Visible() {
		t.Error("the Quick row on at first")
	}
	for _, md := range []bool{false, true} {
		w.setDocumentType(md)
		w.ribbonOrder = "smart"
		r.selectTab(quickTab)
		w.fyneWindow.Canvas().Capture()
		if got, room := r.groupBox.MinSize().Width, r.groups.Size().Width; got > room {
			t.Errorf("md=%v Quick: %v wide, more than %v", md, got, room)
		}
		w.ribbonOrder = "fixed"
		cmd("set.quickRow").run(w)
		w.fyneWindow.Canvas().Capture()
		if !r.quickRowBox.Visible() || len(r.rowButtons) < 8 {
			t.Fatalf("md=%v: no Quick row (%d)", md, len(r.rowButtons))
		}
		room := r.quickRowBox.Size().Width
		got := r.quickRow.MinSize().Width
		if testing.Verbose() {
			t.Logf("md=%v the Quick row: %v of %v", md, got, room)
		}
		if got > room {
			t.Errorf("md=%v the Quick row %v wide, more than %v", md, got, room)
		}
		w.keyPreview(fyne.KeyF10, 0)
		var tips []string
		for _, b := range append([]*ribbonButton{r.order, r.palette, r.menus}, r.rowButtons...) {
			tips = append(tips, b.tip)
		}
		for _, tb := range r.shownTabs() {
			tips = append(tips, tb.tip)
		}
		checkTips(t, "the Quick row's", tips)
		r.leaveKeyTips(false)
		cmd("set.quickRow").run(w)
	}
	w.setDocumentType(false)
}

// TestQuickScreenshots renders Smart and Fixed on a phone and the
// desktop, the Quick row, a button's Pin menu (SHOT_DIR=… go test -run
// TestQuickScreenshots).
func TestQuickScreenshots(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render screenshots")
	}
	os.MkdirAll(dir, 0o755)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	for range 30 { // Edit > Find and Lines used a lot: first in Smart
		w.noteUse(cmd("edit.findNext"))
		w.noteUse(cmd("structure.up"))
	}
	restartQuick(w)
	snap := func(name string) {
		t.Helper()
		w.fyneWindow.Content().Refresh()
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		png.Encode(f, w.fyneWindow.Canvas().Capture())
	}
	toPhone(t, w)
	snap("quick-phone-smart")
	r.selectTab("Edit")
	snap("quick-phone-smart-edit")
	w.toggleRibbonOrder()
	snap("quick-phone-fixed")
	w.toggleRibbonOrder()
	r.selectTab(quickTab)
	snap("quick-phone-grouped")
	r.fold.Tapped(&fyne.PointEvent{})
	snap("quick-phone-folded")
	r.fold.Tapped(&fyne.PointEvent{})
	r.showQuickMenu(r.buttons[3], fyne.Position{})
	snap("quick-phone-pin-menu")
	for c := w.fyneWindow.Canvas(); c.Overlays().Top() != nil; {
		c.Overlays().Remove(c.Overlays().Top())
	}
	w.fyneWindow.Resize(fyne.NewSize(1000, 600))
	w.fyneWindow.Canvas().Capture()
	w.ribbonOrder = ""
	r.selectTab("Write")
	snap("quick-desktop-fixed")
	w.toggleRibbonOrder()
	r.selectTab(quickTab)
	snap("quick-desktop-smart")
	w.toggleRibbonOrder()
	cmd("set.quickRow").run(w)
	snap("quick-desktop-fixed-row")
	w.keyPreview(fyne.KeyF10, 0)
	snap("quick-desktop-row-keytips")
	r.leaveKeyTips(false)
	cmd("set.quickRow").run(w)
}

// A phone's Quick tab: its buttons in two balanced rows, every one inside
// the window and not cut; the script below gets the height left, a row
// less on Quick, and going to another tab and back lays it out as before.
func TestQuickPhoneTwoRows(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	toPhone(t, w)
	if r.selected != quickTab {
		t.Fatalf("%s in front", r.selected)
	}
	d := fyne.CurrentApp().Driver()
	type geo struct{ top, height, ribbon float32 }
	at := func() geo {
		w.fyneWindow.Canvas().Capture() // laid out
		var e fyne.CanvasObject = w.textEditor
		if w.narrow && w.paneSplit != nil { // the script over the panes: their split shares the height
			e = w.paneSplit
		}
		return geo{d.AbsolutePositionForObject(e).Y, e.Size().Height, d.AbsolutePositionForObject(r.box).Y + r.box.Size().Height}
	}
	quick := at()
	bs := r.buttons
	if len(bs) < 8 {
		t.Fatalf("Quick holds %d", len(bs))
	}
	rows := map[float32][]string{}
	for _, b := range bs {
		p, s, m := d.AbsolutePositionForObject(b), b.Size(), b.MinSize()
		if p.X < 0 || p.X+s.Width > 380 || p.Y+s.Height > quick.ribbon {
			t.Errorf("%s at %v, %v: outside", b.label, p, s)
		}
		if s.Width < m.Width || s.Height < m.Height {
			t.Errorf("%s is %v, less than its %v", b.label, s, m)
		}
		rows[p.Y] = append(rows[p.Y], b.label)
	}
	if len(rows) != 2 {
		t.Errorf("Quick in %d rows: %v", len(rows), rows)
	}
	var counts []int
	for _, row := range rows {
		counts = append(counts, len(row))
	}
	if counts[0]-counts[1] > 1 || counts[1]-counts[0] > 1 {
		t.Errorf("rows not balanced: %v", rows)
	}
	if r.groups.Offset.X != 0 || r.groupBox.MinSize().Width > r.groups.Size().Width {
		t.Errorf("Quick scrolls: %v wide in %v", r.groupBox.MinSize().Width, r.groups.Size().Width)
	}
	if quick.top < quick.ribbon {
		t.Errorf("the script at %v, under the ribbon's foot at %v", quick.top, quick.ribbon)
	}
	r.selectTab("Write")
	write := at()
	if write.top >= quick.top || write.height <= quick.height {
		t.Errorf("Write's script not taller: %+v vs Quick's %+v", write, quick)
	}
	if write.top < write.ribbon || write.top-write.ribbon != quick.top-quick.ribbon {
		t.Errorf("a gap or overlap: Write %+v, Quick %+v", write, quick)
	}
	if d := (quick.top - write.top) - (write.height - quick.height); d > 0.5 || d < -0.5 {
		t.Errorf("the script and panes did not get the height left: %+v vs %+v", write, quick)
	}
	r.selectTab(quickTab)
	if again := at(); again != quick {
		t.Errorf("Quick again: %+v, was %+v", again, quick)
	}
	r.selectTab("Write")
	if again := at(); again != write {
		t.Errorf("Write again: %+v, was %+v", again, write)
	}
	// the desktop keeps Quick in three-row columns, one ribbon height
	w.fyneWindow.Resize(fyne.NewSize(1000, 700))
	w.ribbonOrder = "smart"
	r.selectTab("Write")
	dw := at()
	r.selectTab(quickTab)
	if dq := at(); dq != dw {
		t.Errorf("the desktop's Quick changes the height: %+v vs %+v", dq, dw)
	}
}

// Quick fills the window it has, grouped, from the whole collection:
// a wider desktop holds more than a narrower one and neither scrolls;
// groups keep their own captions; a command behind a group's More and
// a menu-bar command are candidates too, so Quick can be the only menu.
func TestQuickFillsGrouped(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	w.ribbonOrder = "smart"
	counts := map[float32]int{}
	for _, width := range []float32{760, 1000, 1600} {
		w.fyneWindow.Resize(fyne.NewSize(width, 700))
		w.fyneWindow.Canvas().Capture()
		r.selectTab(quickTab)
		w.fyneWindow.Canvas().Capture()
		counts[width] = len(quickIDs(r))
		// the room the groups actually have, not width less an assumed
		// padding: a theme's padding differs (macOS's is not 8 a side)
		if got, room := r.groupBox.MinSize().Width, r.groups.Size().Width; got > room {
			t.Errorf("at %v: Quick %v wide, more than %v (scrolls)", width, got, room)
		}
	}
	if counts[1000] <= 12 || counts[1600] <= counts[1000] || counts[760] >= counts[1000] {
		t.Errorf("Quick does not fill by width: %v", counts)
	}
	dump := dumpRibbon(r)
	for _, group := range []string{"## Element", "## Save", "## Find"} {
		if !strings.Contains(dump, group) {
			t.Errorf("no %s group on Quick:\n%s", group, dump)
		}
	}
	// the whole collection: behind More and on the menu bar
	s := loadQuickStore(filepath.Join(t.TempDir(), quickFileName))
	ids := map[string]bool{}
	for _, cand := range s.candidates(cmdEnv{}) {
		ids[cand.id] = true
	}
	for _, id := range []string{"write.marker", "edit.caseTitle", "help.about"} {
		if !ids[id] {
			t.Errorf("%s (behind More / menu bar) is not a Quick candidate", id)
		}
	}
	// a phone fills too, in its two rows, without scrolling
	toPhone(t, w)
	r.selectTab(quickTab)
	w.fyneWindow.Canvas().Capture()
	if len(quickIDs(r)) < 8 || r.groupBox.MinSize().Width > r.groups.Size().Width {
		t.Errorf("phone Quick: %d buttons, %v wide in %v", len(quickIDs(r)),
			r.groupBox.MinSize().Width, r.groups.Size().Width)
	}
}

// The spare room groups more together per block: at a desktop fill
// the next commands of blocks already there (Save As with Save, Find
// Next with Find, Italic with Bold) come in before new singleton
// blocks open, and the core picks are untouched.
func TestQuickGroupsMorePerBlock(t *testing.T) {
	s := loadQuickStore(filepath.Join(t.TempDir(), quickFileName))
	ids := s.listFor(cmdEnv{}, 24)
	for _, id := range []string{"file.saveAs", "edit.findNext", "edit.findPrevious", "format.italic", "format.underline", "file.print"} {
		if !slices.Contains(ids, id) {
			t.Errorf("%s does not complete its block at 24: %q", id, ids)
		}
	}
	singles := 0
	for _, g := range s.groups(cmdEnv{}, 24) {
		if len(g.ids) == 1 {
			singles++
		}
	}
	if singles > 2 {
		t.Errorf("%d singleton blocks at 24, want at most 2: %v", singles, s.groups(cmdEnv{}, 24))
	}
	// the core is the ranked list: a phone's fill keeps its picks
	if got := s.picks(cmdEnv{}); !slices.Contains(got, "edit.redo") || !slices.Contains(got, "view.preview") {
		t.Errorf("the core picks changed: %q", got)
	}
	// wider reveals fuller blocks, not just more blocks: the average
	// block holds more than two commands and singletons stay rare
	gs := s.groups(cmdEnv{}, 53)
	singles = 0
	for _, g := range gs {
		if len(g.ids) == 1 {
			singles++
		}
	}
	if singles > 4 || float64(53)/float64(len(gs)) < 2 {
		t.Errorf("at 53: %d blocks, %d singletons: wider scatters instead of filling", len(gs), singles)
	}
}

// A phone folds the ribbon up for more screen: the groups go, the tab
// row (and its chevron) stays, the script gains the height; unfolding
// and choosing a tab bring the buttons back.
func TestQuickMobileFold(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	toPhone(t, w)
	r.selectTab(quickTab)
	w.fyneWindow.Canvas().Capture()
	d := fyne.CurrentApp().Driver()
	top := func() float32 {
		w.fyneWindow.Canvas().Capture()
		return d.AbsolutePositionForObject(w.textEditor).Y
	}
	before := top()
	if r.fold == nil || !r.groupsWrap.Visible() {
		t.Fatal("no fold chevron, or the groups already folded")
	}
	r.fold.Tapped(&fyne.PointEvent{})
	if !r.folded || r.groupsWrap.Visible() || !r.tabRow.Visible() {
		t.Errorf("folded=%v, groups visible=%v, tab row visible=%v", r.folded, r.groupsWrap.Visible(), r.tabRow.Visible())
	}
	if after := top(); after >= before {
		t.Errorf("folding gave no screen: script top %v, was %v", after, before)
	}
	r.fold.Tapped(&fyne.PointEvent{})
	if r.folded || !r.groupsWrap.Visible() || top() != before {
		t.Errorf("unfolded=%v, groups visible=%v, script top %v, was %v", !r.folded, r.groupsWrap.Visible(), top(), before)
	}
	// choosing a tab unfolds too
	cmd("view.foldRibbon").run(w)
	r.selectTab("Write")
	if r.folded || !r.groupsWrap.Visible() {
		t.Error("choosing a tab did not unfold")
	}
}

// Agy's corners on the Quick redo: unfolding after a refresh while
// folded brings the Quick Row back; a phone's two-row split leaves no
// separator at a row's edge; a duplicated group caption translates
// both halves; down() while folded does not focus a hidden button.
func TestQuickCorners(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	cmd("set.quickRow").run(w)
	if !r.quickRowBox.Visible() || len(r.rowButtons) == 0 {
		t.Fatal("no Quick Row to fold away")
	}
	r.setFolded(true)
	r.builtFor = ""
	r.refresh() // a rebuilding refresh while folded clears the row's buttons
	r.setFolded(false)
	if !r.quickRowBox.Visible() || len(r.rowButtons) == 0 {
		t.Errorf("unfolding did not restore the Quick Row: visible=%v buttons=%d",
			r.quickRowBox.Visible(), len(r.rowButtons))
	}
	// down() while folded unfolds instead of focusing a hidden button
	r.setFolded(true)
	r.down()
	if r.folded {
		t.Error("down() while folded left the ribbon folded (focus on a hidden button)")
	}
	if f, ok := w.fyneWindow.Canvas().Focused().(fyne.CanvasObject); !ok || !f.Visible() {
		t.Errorf("down() focused %v, not a visible button", f)
	}
}

func TestQuickPhoneSplitSeparator(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	toPhone(t, w)
	r.refresh()
	// two one-button groups of equal width: the split by width lands
	// just after the separator between them
	g := ribbonGroup{title: quickTab, quickIDs: []string{"edit.undo", "edit.redo"},
		quickFlow: []quickGroup{{title: "A", ids: []string{"edit.undo"}},
			{title: "B", ids: []string{"edit.redo"}}}}
	content := r.groupContent(g)
	rows, ok := content.(*fyne.Container)
	if !ok || len(rows.Objects) != 2 {
		t.Fatalf("phone Quick flow is %T with %d rows", content, len(rows.Objects))
	}
	for i, rowObj := range rows.Objects {
		row := rowObj.(*fyne.Container).Objects
		if len(row) == 0 {
			t.Fatalf("row %d empty", i)
		}
		if _, isSep := row[0].(*widget.Separator); isSep {
			t.Errorf("row %d starts with a separator", i)
		}
		if _, isSep := row[len(row)-1].(*widget.Separator); isSep {
			t.Errorf("row %d ends with a separator", i)
		}
	}
}

func TestQuickDuplicateCaptionTranslated(t *testing.T) {
	holdUI(t)
	s := loadQuickStore(filepath.Join(t.TempDir(), quickFileName))
	var enTitle string
	for _, g := range s.groups(cmdEnv{}, quickMax) {
		if strings.Contains(g.title, " · ") {
			enTitle = g.title
			break
		}
	}
	if enTitle == "" {
		t.Fatal("no duplicated group caption at full Quick capacity")
	}
	tab, group, _ := strings.Cut(enTitle, " · ")
	setUILanguage("de")
	defer setUILanguage("en")
	want := T(tab) + " · " + T(group)
	if want == enTitle {
		t.Skipf("German leaves %q as it is", enTitle)
	}
	for _, g := range s.groups(cmdEnv{}, quickMax) {
		if g.title == want {
			return
		}
	}
	t.Errorf("no group titled %q in German (English %q)", want, enTitle)
}
