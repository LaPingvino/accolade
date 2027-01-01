// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/color"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/tooltip"
)

// The ribbon (Preferences > Look & Keys > Look: Ribbon) is the header bar's
// other look: a row of tabs and, under it, the chosen tab's groups of
// buttons, icons with their labels, large for the common actions. All of
// it comes from the command registry (commands.go: ribbonLayout), so a
// command is defined once and its rules (when it applies, when it can be
// given) grey or hide its button here as they do elsewhere. The menu bar
// is taken away where Fyne draws it in the window (Linux, Windows, the
// browser: menuless), so there is one bar, not two; its keys stay (as in
// full screen) and the ☰ button at the tab row's end opens the same menus.
// A Mac's menu bar is the system's and stays. The header's two rows are
// hidden while the ribbon shows.
//
// The Production tab follows the script's stage (the Production pane's
// strip: Lock, Revise, Break down, Schedule): its first group is that
// stage's actions. The buttons follow the script's state (a source, a
// lock, the document's kind) when typing pauses and when the menu is made
// again.
//
// At a phone's width the tabs are one row and the groups one row that
// scrolls sideways, every button at least 44 px high.
//
// The lock beside ☰ switches the window's ribbon between Smart (a Quick
// tab first, groups by use: a phone's at first) and Fixed (the order
// below: the desktop's); quick.go.
//
// Keyboard: F10, or Alt pressed and let go with no key between (where the
// ribbon took the menu bar's place; seen with the focus in the script or
// on the ribbon), shows key tips: a
// letter on each tab, then (a tab chosen by its letter) on each button
// of its groups; the letter runs it. Esc goes back a level, then leaves.
// Tab and the arrow keys move between the tabs and buttons; Enter or
// Space presses one. Screen readers hear each button's label and keys.

// lookPref is the setting of the header's look: "menus" or "ribbon".
const lookPref = "look"

// defaultLook is a new user's look: the ribbon (Joop, 2026-11-21). The
// tests start in Menus (TestMain), as they were written for it.
var defaultLook = "ribbon"

// ribbonOn reports whether the window shows the ribbon.
func (w *MainWindow) ribbonOn() bool {
	return w.settings != nil && w.settings.GetString(lookPref) == "ribbon"
}

// applyLook shows the header bar's rows or the ribbon, as set.
func (w *MainWindow) applyLook() {
	if w.headerArea == nil || w.headerBar == nil {
		return
	}
	var top fyne.CanvasObject = w.headerBar.container
	if w.ribbonOn() {
		if w.ribbon == nil {
			w.ribbon = newRibbon(w)
		}
		top = w.ribbon.box
		w.ribbon.refresh()
	} else if w.ribbon != nil {
		w.ribbon.leaveKeyTips(false)
		if m := w.ribbon.more; m != nil { // its More tab goes with it (Ribbon unticked on it)
			w.ribbon.dropMore()
			w.ribbon.selected = m.tab
		}
	}
	if w.headerArea.Objects[0] != top {
		w.headerArea.Objects[0] = top
		w.headerArea.Refresh()
	}
	for _, v := range []*pageView{w.pages, w.mdPagesView()} { // the bar over the pages: when no ribbon is
		if v != nil {
			v.followLook()
		}
	}
	if w.menuless() != w.menuGone { // the menu bar away, or back
		w.refreshMenu()
	}
}

// nativeMenus: the menu bar is the system's (a Mac's), not in the window.
var nativeMenus = runtime.GOOS == "darwin" && !inBrowser

// menuless reports whether the ribbon replaces the in-window menu bar:
// it shows, and the menu bar is Fyne's own.
func (w *MainWindow) menuless() bool { return !nativeMenus && w.ribbonShown() }

// showMenusAt is the ☰ button: the menu bar's menus, as the role and the
// document have them, in a menu by anchor.
func (w *MainWindow) showMenusAt(anchor fyne.CanvasObject) {
	showMenuBy(w, anchor, w.menusMenu())
}

// menusMenu is the menu bar as one menu, a menu's items under its title;
// Quit last, as Fyne puts it in the menu bar's first menu.
func (w *MainWindow) menusMenu() *fyne.Menu {
	var items []*fyne.MenuItem
	for i, m := range w.buildMainMenu().Items {
		sub := fyne.NewMenu(m.Label, m.Items...)
		if i == 0 && !inBrowser {
			quit := fyne.NewMenuItem(T("Quit"), func() { fyne.CurrentApp().Quit() })
			quit.IsQuit = true
			sub = fyne.NewMenu(m.Label, append(append([]*fyne.MenuItem{}, m.Items...), fyne.NewMenuItemSeparator(), quit)...)
		}
		item := fyne.NewMenuItem(m.Label, nil)
		item.ChildMenu = sub
		items = append(items, item)
	}
	return fyne.NewMenu(T("Menus"), items...)
}

// ribbonShown reports whether the ribbon is in sight.
func (w *MainWindow) ribbonShown() bool {
	return w.ribbon != nil && w.ribbonOn() && w.headerArea != nil && w.headerArea.Visible() &&
		len(w.headerArea.Objects) > 0 && w.headerArea.Objects[0] == w.ribbon.box
}

// ribbonFollow refreshes the ribbon soon (the text changed: a lock, a
// source block), once typing pauses.
func (w *MainWindow) ribbonFollow() {
	if !w.ribbonShown() {
		return
	}
	w.debounce(&w.ribbonTimer, 300*time.Millisecond, func() { w.ribbon.refresh() })
}

// ribbonRefresh refreshes the ribbon at once, if it shows.
func (w *MainWindow) ribbonRefresh() {
	if w.ribbonShown() {
		w.ribbon.refresh()
	}
}

// ribbonBar is the window's ribbon.
type ribbonBar struct {
	w   *MainWindow
	box *fyne.Container

	tabBox *fyne.Container // the tabs
	tabs   []*ribbonTabButton
	// a phone's one switcher in the tabs' place: the tab chosen, ▾, its
	// menu every tab that applies (the contextual ones too)
	switcher   *ribbonTabButton
	title      *scriptTitle
	palette    *ribbonButton // the command palette's, at the tab row's end
	order      *ribbonButton // the lock: Smart or Fixed (quick.go)
	fold       *ribbonButton // fold the groups away for more screen (quick.go)
	menus      *ribbonButton // ☰: the menus, beside it
	folded     bool          // the groups folded away, the tab row staying
	foldSep    fyne.CanvasObject
	groupsWrap fyne.CanvasObject
	tabRow     *fyne.Container
	// the tab row's end (toprow.go): the name, what was added, the
	// search field (the palette's button on a phone), the lock, ☰;
	// those without room in its … menu
	end      *overflowRow
	pinned   []*ribbonButton // added to the top row
	search   *topSearch
	groupBox *fyne.Container // the groups of the tab chosen
	groups   *wheelScroll
	// flexCueL/R: the edge cues, chevrons at the groups' edges while
	// more of the tab scrolls beyond them (ribbon_flex.go: what
	// could not demote, unimportant later, grouped in More)
	flexCueL, flexCueR *widget.Button
	// the desktop's Quick row, under the groups (quick.go)
	quickRow    *fyne.Container
	quickRowBox *fyne.Container
	rowButtons  []*ribbonButton

	selected string  // the tab chosen
	height   float32 // the ribbon's height as last built
	picked   bool    // chosen by the user (a phone's Quick does not take its place)
	// the contextual tabs (Preview, Stripboard, Cards, Fix-Up, Title
	// Page, Characters, Session, Compare) shown as last refreshed; beforeContext: the tab chosen before
	// the first came forward (or was chosen), chosen again when the last
	// goes (followContext)
	ctxShown      map[string]bool
	beforeContext string
	more          *moreOpen     // a group's More tab, open (ribbon_more.go)
	pageCount     *widget.Label // the Preview tab's "Page n of N"
	env           cmdEnv
	stage         int    // the Production stage shown (stageLock …)
	builtFor      string // what the groups were made for
	// blocksShown are the format's own buttons on the Write tab's Script
	// group, at most blocksMax (-1: all): a narrow window has room for
	// fewer (build); widthStep is the window's width in steps, which
	// fit again as it changes
	blocksShown, blocksMax int
	widthStep              int
	// flexOff/flexOn: the homes this build demoted into their group's
	// More / promoted out of it to fit the window (ribbon_flex.go);
	// flexTried: promotions that did not fit, not tried again
	flexOff, flexOn, flexTried map[string]bool
	// quickSelected: Quick's fill for this window; quickCap: the
	// capacity the build trimmed it to because the generous fill did
	// not actually fit (0: the window's own) — re-selected at that
	// capacity, so the grouping is made for the space there is
	// (quick.go)
	quickSelected []string
	quickCap      int
	phone         bool

	buttons  []*ribbonButton            // the groups' buttons, in order
	elements map[string]*ribbonButton   // the element buttons, by element
	titleTpl *widget.Select             // the title page's template, on the Title Page tab
	byID     map[string][]*ribbonButton // the buttons by command id

	tipsOn   bool
	tipLevel int    // 1: the tabs', 2: the buttons'
	typed    string // the key tip's letters typed so far
	tipsFrom fyne.Focusable
	altAlone bool // Alt went down with no other key yet
}

func newRibbon(w *MainWindow) *ribbonBar {
	// no tab chosen yet: the order's first (Quick in Smart, else Write)
	r := &ribbonBar{w: w, stage: -1, byID: map[string][]*ribbonButton{}, ctxShown: map[string]bool{}}
	r.tabBox = hbox()
	for _, t := range commands().ribbon {
		title := t.title
		tb := newRibbonTabButton(r, title, func() { r.selectTab(title) })
		r.tabs = append(r.tabs, tb)
		r.tabBox.Add(tb)
	}
	r.switcher = newRibbonTabButton(r, "", func() { r.showTabMenu(false) })
	r.switcher.switcher, r.switcher.selected = true, true
	r.title = newScriptTitle(T("Untitled"), w.renameScript)
	r.title.Alignment = fyne.TextAlignCenter
	r.title.TextStyle = fyne.TextStyle{Bold: true}
	r.title.Truncation = fyne.TextTruncateEllipsis
	if w.headerBar != nil {
		r.title.SetText(w.headerBar.titleLabel.Text)
	}
	r.palette = newRibbonButton(r, cmd("app.palette"), false)
	r.palette.iconOnly = true
	r.order = newRibbonButton(r, cmd("view.ribbonLock"), false)
	r.order.iconOnly = true
	r.fold = newRibbonButton(r, cmd("view.foldRibbon"), false)
	r.fold.iconOnly = true
	r.menus = newRibbonButton(r, cmd("view.menu"), false)
	r.menus.iconOnly = true
	r.menus.homeLabel = T("Menus")
	r.groupBox = hbox()
	r.groups = newWheelScroll(r.groupBox)
	r.flexCueL = flexEdgeCue(r, -1)
	r.flexCueR = flexEdgeCue(r, 1)
	r.groups.OnScrolled = func(fyne.Position) { r.flexCues() }
	r.quickRow = hbox()
	r.quickRowBox = container.NewVBox(widget.NewSeparator(), container.NewHScroll(r.quickRow))
	r.quickRowBox.Hide()
	r.phone = w.narrow
	r.buildEnd()
	r.tabRow = container.New(rtlLayout(&tabRowLayout{r: r}), container.NewHScroll(r.tabBox), r.end.Container, r.switcher)
	r.foldSep = widget.NewSeparator()
	r.groupsWrap = container.New(&flexCueLayout{r: r}, r.groups, r.flexCueL, r.flexCueR)
	r.box = container.NewVBox(r.tabRow, r.foldSep, r.groupsWrap, r.quickRowBox)
	return r
}

// tabRowLayout puts the tabs at the left (on a phone the one switcher in
// their place), the row's end at the right: the script's name, then the
// icons; where there is too little room the tabs scroll in less than
// half the row and the end keeps the name before its less used icons
// (toprow.go).
type tabRowLayout struct{ r *ribbonBar }

func (l *tabRowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	h := max(objects[0].MinSize().Height, l.r.tabBox.MinSize().Height, objects[1].MinSize().Height)
	if l.r.phone {
		h = max(objects[1].MinSize().Height, objects[2].MinSize().Height)
		return fyne.NewSize(objects[1].MinSize().Width+objects[2].MinSize().Width, h)
	}
	return fyne.NewSize(objects[1].MinSize().Width+2*ribbonPhoneHeight, h)
}

func (l *tabRowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	tabs, end, sw := objects[0], objects[1], objects[2]
	setVisible(tabs, !l.r.phone)
	setVisible(sw, l.r.phone)
	if l.r.phone { // the switcher as wide as its name, the end the rest
		tw := min(sw.MinSize().Width, max(size.Width-end.MinSize().Width, 0))
		sw.Move(fyne.NewPos(0, 0))
		sw.Resize(fyne.NewSize(tw, size.Height))
		end.Move(fyne.NewPos(tw, 0))
		end.Resize(fyne.NewSize(size.Width-tw, size.Height))
		return
	}
	tabsWant := l.r.tabBox.MinSize().Width
	endWant := l.r.end.natural()
	tw := tabsWant
	if tabsWant+endWant > size.Width {
		tw = max(size.Width-endWant, min(tabsWant, size.Width*0.4))
	}
	tw = max(min(tw, size.Width-end.MinSize().Width), 0)
	tabs.Move(fyne.NewPos(0, 0))
	tabs.Resize(fyne.NewSize(tw, size.Height))
	if s, ok := tabs.(*container.Scroll); ok {
		scrollStart(s) // the first tabs in sight in a right-to-left interface
	}
	end.Move(fyne.NewPos(tw, 0))
	end.Resize(fyne.NewSize(size.Width-tw, size.Height))
}

// buildEnd makes the tab row's end again, as the top row's changes have
// it (toprow.go).
func (r *ribbonBar) buildEnd() {
	w := r.w
	for _, b := range r.pinned {
		b.stopPress()
		b.hover.Out(w.tooltips, b.hoverTip())
	}
	r.pinned, r.search = nil, nil
	homes := w.ribbonEndHomes()
	env := r.env
	if w.textEditor != nil {
		env = w.cmdEnv()
	}
	var items []overflowItem
	var ranks []float64
	for i, h := range homes {
		if h.sep {
			continue
		}
		var b *ribbonButton
		switch h.id {
		case "app.palette":
			b = r.palette
		case "view.ribbonLock":
			b = r.order
		case "view.foldRibbon":
			b = r.fold
		case "view.menu":
			b = r.menus
		default:
			c := cmd(h.id)
			b = newRibbonButton(r, c, false)
			b.compact, b.top = true, true
			if el, ok := strings.CutPrefix(h.id, "format.element."); ok {
				b.label, b.mark = T(el), elementMarks[el]
			}
			r.pinned = append(r.pinned, b)
		}
		it := r.endItem(b)
		if h.id == "app.palette" {
			r.search = w.newTopSearch(b, w.narrow)
			it.obj = r.search.Container
		}
		items = append(items, it)
		ranks = append(ranks, w.topRank(h.id, env)+float64(len(homes)-i)/100)
	}
	end := newOverflowRow(w.tooltips, items, r.title, 0)
	end.more.Tip = T("More")
	end.keepFill = topTitleRoom
	end.fillMenu = func() []*fyne.MenuItem { return []*fyne.MenuItem{w.renameItem()} }
	end.rank = func(i int) float64 { return ranks[i] }
	r.end = end
	if r.tabRow != nil {
		r.tabRow.Objects[1] = end.Container
		r.tabRow.Refresh()
	}
}

// endItem is b on the tab row's end: in its … menu, its command (☰'s
// menus as a submenu).
func (r *ribbonBar) endItem(b *ribbonButton) overflowItem {
	return overflowItem{obj: b, menu: func(fyne.CanvasObject) []*fyne.MenuItem {
		if b == r.menus {
			item := fyne.NewMenuItem(T("Menus"), nil)
			item.Icon = theme.MenuIcon()
			item.ChildMenu = r.w.menusMenu()
			return []*fyne.MenuItem{item}
		}
		item := fyne.NewMenuItem(b.c.labelIn(r.env), b.press)
		item.Icon = b.icon
		item.Disabled = b.disabled
		return []*fyne.MenuItem{item}
	}}
}

// onEnd reports whether b is on the tab row's end now (not taken off).
func (r *ribbonBar) onEnd(b *ribbonButton) bool {
	for _, it := range r.end.items {
		if it.obj == fyne.CanvasObject(b) || r.search != nil && b == r.palette && it.obj == fyne.CanvasObject(r.search.Container) {
			return true
		}
	}
	return false
}

// tabShown reports whether the tab titled t applies in env.
func tabShown(t ribbonTab, env cmdEnv) bool { return t.when == nil || t.when(env) }

// selectTab shows a tab's groups.
func (r *ribbonBar) selectTab(title string) {
	if t, ok := tabOf(title); ok && t.contextual && !t.forward && r.selected != title { // chosen by hand (Title Page): gone, it goes back there
		if c, ok := tabOf(r.selected); !ok || !c.contextual {
			r.beforeContext = r.selected
		}
	}
	r.selected, r.picked = title, true
	if r.folded {
		r.setFolded(false) // choosing a tab asks for its buttons
	}
	r.refresh()
}

// toggleFold folds the ribbon's groups away for more screen (a
// phone's especially: Quick is two rows tall), the tab row staying so
// unfolding, the palette, the lock and ☰ are one tap away; again
// unfolds. Choosing a tab unfolds too.
func (r *ribbonBar) toggleFold() { r.setFolded(!r.folded) }

func (r *ribbonBar) setFolded(folded bool) {
	if r.folded == folded {
		return
	}
	r.folded = folded
	setVisible(r.foldSep, !folded)
	setVisible(r.groupsWrap, !folded)
	if folded {
		setVisible(r.quickRowBox, false)
	} else {
		r.buildQuickRow() // a refresh while folded cleared its buttons
	}
	r.height = r.box.MinSize().Height
	r.box.Refresh()
	r.w.relayoutTop()
	if r.fold != nil {
		r.fold.follow(r.env)
	}
	if folded {
		r.w.setStatus(T("Ribbon folded: more screen (the chevron, or a tab, unfolds it)"))
	}
}

// tabOf is the registry's tab titled title.
func tabOf(title string) (ribbonTab, bool) {
	for _, t := range commands().ribbon {
		if t.title == title {
			return t, true
		}
	}
	return ribbonTab{}, false
}

// followContext follows the contextual tabs (Preview, Stripboard,
// Cards, Fix-Up, Title Page) as their contexts come and go: one coming
// forward is chosen, the tab chosen before kept (a contextual one keeps
// the one before it); one chosen going, another forward one still there
// is chosen (the first in the ribbon's order), else that tab before.
func (r *ribbonBar) followContext(env cmdEnv) {
	var gone bool
	for _, t := range commands().ribbon {
		if !t.contextual {
			continue
		}
		shown := tabShown(t, env)
		if shown == r.ctxShown[t.title] {
			continue
		}
		r.ctxShown[t.title] = shown
		switch {
		case shown && t.forward:
			if c, ok := tabOf(r.selected); !ok || !c.contextual {
				r.beforeContext = r.selected
			}
			r.selected = t.title
		case !shown && r.selected == t.title:
			gone = true
		}
	}
	if !gone {
		return
	}
	r.selected = r.beforeContext
	for _, t := range commands().ribbon {
		if t.contextual && t.forward && r.ctxShown[t.title] {
			r.selected = t.title
			return
		}
	}
}

// inContext reports whether a contextual tab that comes forward is there.
func (r *ribbonBar) inContext() bool {
	for _, t := range commands().ribbon {
		if t.contextual && t.forward && r.ctxShown[t.title] {
			return true
		}
	}
	return false
}

// productionStage is the stage the Production pane shows (the one looked
// at, while it is in sight), else the script's own.
func (w *MainWindow) productionStage() int {
	if w.markdown || w.textEditor == nil {
		return stageLock
	}
	if w.stripsShown() { // the stripboard's buttons with it
		return stageSchedule
	}
	if w.production != nil && w.production.shown() {
		return w.production.view()
	}
	stage, _, _ := w.scriptStage()
	return stage
}

// refresh shows the ribbon for the window as it is now: the tabs that
// apply, the chosen tab's groups (made again when what they hold
// changed), each button enabled as its command's rules say.
func (r *ribbonBar) refresh() {
	w := r.w
	env := w.cmdEnv()
	r.env = env
	phone := w.narrow
	for i, t := range commands().ribbon {
		setVisible(r.tabs[i], tabShown(t, env))
	}
	r.menus.follow(env)
	r.order.follow(env)
	r.followContext(env) // a contextual tab came or went
	// another tab chosen, or come forward: the More tab closes
	if r.more != nil && r.selected != moreTabTitle {
		r.dropMore()
		env = w.cmdEnv()
		r.env = env
		for i, t := range commands().ribbon {
			setVisible(r.tabs[i], tabShown(t, env))
		}
	}
	if t, ok := tabOf(r.selected); !ok || !tabShown(t, env) {
		r.selected = "Write" // the tab gone (Fixed has no Quick tab), or none chosen yet
		if env.smart {
			r.selected = quickTab
		}
	}
	for _, tb := range r.tabs {
		tb.setSelected(tb.title == r.selected)
	}
	r.phone = phone
	if phone {
		r.end.keepFill = 84 // the fold chevron's room: the name keeps 80+
	} else {
		r.end.keepFill = topTitleRoom
	}
	if title := r.tabName(r.selected) + " ▾"; r.switcher.title != title {
		r.switcher.title = title
		r.switcher.Refresh()
	}
	r.tabInSight()
	stage := -1
	if r.selected == "Production" && !env.markdown {
		stage = w.productionStage()
	}
	r.stage = stage
	key := strings.Join([]string{r.selected, boolKey(env.markdown), boolKey(env.source), boolKey(env.browser), boolKey(env.pandoc), boolKey(env.rigid),
		boolKey(env.away), boolKey(env.midDoc), boolKey(env.strips), boolKey(phone), boolKey(env.preview), boolKey(env.livePreview), boolKey(env.cards), boolKey(env.timeline),
		boolKey(env.fixup), boolKey(env.fixupPDF), boolKey(env.titlePage), boolKey(env.characters), boolKey(env.shared), boolKey(env.compare), w.hereKey(), string(rune('0' + stage + 1)), w.scriptFormatKey(), w.language, w.newScriptLanguage(),
		boolKey(env.smart), strconv.Itoa(w.quick().gen), boolKey(r.quickRowShown()), r.titleTemplateKey(env), r.moreKey(), r.widthKey(env)}, "\x00")
	if key != r.builtFor {
		r.builtFor = key
		r.phone = phone
		r.build()
		r.buildQuickRow()
	}
	for _, b := range r.buttons {
		b.follow(env)
	}
	for _, b := range r.rowButtons {
		b.follow(env)
	}
	r.palette.follow(env)
	for _, b := range r.pinned {
		b.follow(env)
	}
	r.tabRow.Refresh()
	if r.tipsOn && r.tipLevel == 2 {
		r.assignTips(2) // other buttons now
	}
	r.followPreview()
}

// tabInSight scrolls the tab row (a phone's, too narrow for them all) to
// the tab chosen: the Preview tab, last, comes forward out of sight.
func (r *ribbonBar) tabInSight() {
	sc, ok := r.tabRow.Objects[0].(*container.Scroll)
	if !ok || sc.Size().Width <= 0 {
		return
	}
	x := float32(0)
	for _, tb := range r.tabs {
		if !tb.Visible() {
			continue
		}
		w := tb.MinSize().Width
		if tb.title == r.selected {
			switch {
			case x < sc.Offset.X:
				sc.Offset.X = x
			case x+w > sc.Offset.X+sc.Size().Width:
				sc.Offset.X = x + w - sc.Size().Width
			default:
				return
			}
			sc.Refresh()
			return
		}
		x += w + theme.Padding()
	}
}

func boolKey(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// build makes the chosen tab's groups.
func (r *ribbonBar) build() {
	w := r.w
	t, _ := tabOf(r.selected)
	r.blocksMax = -1
	r.flexOff, r.flexOn, r.flexTried = map[string]bool{}, map[string]bool{}, map[string]bool{}
	r.quickCap = 0
	r.buildGroups(t)
	if t.title == quickTab { // filled to the window, trimmed to what fits
		if room := r.quickRoom(); room > 0 {
			// trim by re-selecting one smaller, not by dropping the
			// tail: the grouping (blocks completed in the spare room)
			// is then made for the capacity that actually fits
			for r.groupBox.MinSize().Width > room && len(r.quickSelected) > 1 {
				if r.quickCap == 0 {
					r.quickCap = len(r.quickSelected)
				}
				if r.quickCap <= 1 {
					break // pins alone overflow: they stay
				}
				r.quickCap--
				r.buildGroups(t)
			}
		}
	}
	// the tab fits the window it has: a narrow one demotes its least
	// important buttons into More, a wide one promotes More's out
	// (ribbon_flex.go); a phone's groups scroll instead
	if room := w.fyneWindow.Canvas().Size().Width - 2*theme.Padding(); !r.phone && room > 0 && t.title != moreTabTitle && t.title != quickTab {
		r.flexFit(t, room)
	}
	r.groups.Offset.X = 0
	scrollStart(&r.groups.Scroll)
	r.groups.Refresh()
	r.flexCues() // the reset fires no OnScrolled: cues would go stale
	r.showElement(w.currentElement)
	if h := r.box.MinSize().Height; h != r.height { // the phone's Quick tab is a row taller
		r.height = h
		w.relayoutTop()
	}
}

// buildGroups makes tab t's groups (and its More tab's) in the group box.
func (r *ribbonBar) buildGroups(t ribbonTab) {
	w := r.w
	for _, b := range r.buttons { // going: a tip or a long press of theirs goes with them
		b.stopPress()
		b.hover.Out(w.tooltips, b.hoverTip())
	}
	r.buttons, r.byID, r.elements = nil, map[string][]*ribbonButton{}, map[string]*ribbonButton{}
	r.groupBox.Objects = nil
	r.blocksShown = 0
	// every tab the same height (three small buttons and a title), so the
	// script does not jump when another is chosen
	title := widget.NewLabel("X")
	title.SizeName = theme.SizeNameCaptionText
	rows := ribbonPhoneHeight
	if !r.phone {
		rows = 3 * ribbonSmallHeight
	}
	cell := canvas.NewRectangle(color.Transparent)
	cell.SetMinSize(fyne.NewSize(1, float32(rows)))
	h := border(nil, title, nil, nil, container.NewVBox(cell)).MinSize().Height
	if !r.phone {
		h += 2 * theme.Padding() // the VBox's gaps between three
	}
	strut := canvas.NewRectangle(color.Transparent)
	strut.SetMinSize(fyne.NewSize(0, h))
	r.groupBox.Add(strut)
	first := true
	if t.title == moreTabTitle { // a group's More tab (ribbon_more.go)
		for _, mg := range r.moreGroups() {
			if !first {
				r.groupBox.Add(widget.NewSeparator())
			}
			first = false
			r.groupBox.Add(border(nil, groupTitle(mg.caption), nil, nil, mg.content))
		}
	}
	groups := r.groupsOf(t) // in Smart the most used first (quick.go)
	if t.title == quickTab {
		groups = r.quickTabGroups() // filled and grouped for this window
	}
	for _, g := range groups {
		g = r.flexGroup(t.title, g) // as flexed to the window (ribbon_flex.go)
		content := r.groupContent(g)
		if content == nil {
			continue
		}
		if !first {
			r.groupBox.Add(widget.NewSeparator())
		}
		first = false
		caption := g.title
		if r.env.markdown && g.mdTitle != "" {
			caption = g.mdTitle
		}
		title := groupTitle(caption)
		var under fyne.CanvasObject = title
		if more := r.groupLauncher(t, g, caption); more != nil {
			r.add(more)  // after the group's buttons: the arrows and key tips reach it last
			if r.phone { // no corner at a finger's size: the row's last button
				content = hbox(content, more)
			} else {
				under = container.New(rtlLayout(groupCaption{}), title, more) // More in the end corner
			}
		}
		r.groupBox.Add(border(nil, under, nil, nil, content))
	}
	r.groupBox.Refresh()
}

// groupTitle is a group's title, under its buttons.
func groupTitle(caption string) *widget.Label {
	title := widget.NewLabel(capsLabel(T(caption)))
	title.SizeName = theme.SizeNameCaptionText
	title.Importance = widget.LowImportance
	title.TextStyle.Bold = themeTraits().caps
	title.Alignment = fyne.TextAlignCenter
	fyne.SetAccessibleLabel(title, T("%s group", T(caption)))
	return title
}

// groupContent is a group's buttons: large ones a column each, small
// ones three to a column (all one row on a phone); nil if none apply.
func (r *ribbonBar) groupContent(g ribbonGroup) fyne.CanvasObject {
	env := r.env
	if g.when != nil && !g.when(env) {
		return nil
	}
	if g.stage != 0 && g.stage != r.stage+1 {
		return nil
	}
	if len(g.quickIDs) > 0 { // a Quick group (quick.go)
		var bs []*ribbonButton
		for _, id := range g.quickIDs {
			b := r.quickButton(id, g.quickLabels[id])
			if el, ok := strings.CutPrefix(id, "format.element."); ok {
				r.elements[el] = b
			}
			r.add(b)
			bs = append(bs, b)
		}
		if r.phone {
			if len(g.quickFlow) == 0 {
				return quickRows(bs)
			}
			// one flow in two rows, a separator where a group ends:
			// grouped without each group paying for its own caption
			// and columns on a phone's width. Rows split by width.
			byID := map[string]*ribbonButton{}
			for _, b := range bs {
				byID[b.c.id] = b
			}
			var objs []fyne.CanvasObject
			var widths []float32
			total := float32(0)
			for gi, qg := range g.quickFlow {
				if gi > 0 {
					sep := widget.NewSeparator()
					objs = append(objs, sep)
					widths = append(widths, sep.MinSize().Width+2)
					total += widths[len(widths)-1]
				}
				for _, id := range qg.ids {
					b := byID[id]
					objs = append(objs, b)
					widths = append(widths, b.MinSize().Width+2)
					total += widths[len(widths)-1]
				}
			}
			split, acc := len(objs), float32(0)
			for i, w := range widths {
				acc += w
				if acc >= total/2 {
					split = i + 1
					break
				}
			}
			row1, row2 := objs[:split], objs[split:]
			for len(row1) > 0 { // no separator at a row's edge
				if _, isSep := row1[len(row1)-1].(*widget.Separator); !isSep {
					break
				}
				row1 = row1[:len(row1)-1]
			}
			for len(row2) > 0 {
				if _, isSep := row2[0].(*widget.Separator); !isSep {
					break
				}
				row2 = row2[1:]
			}
			row := func(objs []fyne.CanvasObject) fyne.CanvasObject {
				return container.New(layout.NewCustomPaddedHBoxLayout(2), objs...)
			}
			return container.New(layout.NewCustomPaddedVBoxLayout(2), row(row1), row(row2))
		}
		var cols []fyne.CanvasObject
		for len(bs) > 0 {
			n := min(3, len(bs))
			var smalls []fyne.CanvasObject
			for _, b := range bs[:n] {
				smalls = append(smalls, b)
			}
			cols = append(cols, container.New(ribbonRows{}, smalls...))
			bs = bs[n:]
		}
		return hbox(cols...)
	}
	var cols []fyne.CanvasObject
	var smalls []fyne.CanvasObject
	var row []fyne.CanvasObject // compact buttons, side by side
	flushRow := func() {
		if len(row) > 0 {
			smalls = append(smalls, container.New(rtlLayout(layout.NewCustomPaddedHBoxLayout(2)), row...))
			row = nil
		}
	}
	flush := func() {
		flushRow()
		for len(smalls) > 0 {
			n := min(3, len(smalls))
			cols = append(cols, container.New(ribbonRows{}, smalls[:n]...))
			smalls = smalls[n:]
		}
	}
	addSmall := func(o fyne.CanvasObject) {
		if r.phone {
			cols = append(cols, o)
			return
		}
		smalls = append(smalls, o)
	}
	for _, h := range g.homes {
		if h.sep { // a row of compact buttons ends
			flushRow()
			continue
		}
		if h.keys && r.phone || h.phoneOnly && !r.phone {
			continue
		}
		switch h.id {
		case quickHome: // the Quick tab's (quick.go)
			bs := r.quickButtons()
			for _, b := range bs {
				if el, ok := strings.CutPrefix(b.c.id, "format.element."); ok {
					r.elements[el] = b
				}
				r.add(b)
				if !r.phone {
					addSmall(b)
				}
			}
			if r.phone && len(bs) > 0 { // two rows, so all are in sight (Joop, 2026-11-22)
				cols = append(cols, quickRows(bs))
			}
			continue
		case "elements":
			if !scriptEditing(env) { // the main editor holds Markdown, or no editor (middle.go)
				continue
			}
			for _, el := range toolbarElements {
				c := cmd(elementCommandID(el))
				b := newRibbonButton(r, c, false)
				b.label, b.mark = T(el), elementMarks[el]
				b.keys = c.keysShort() // typed all the time: the key shows
				r.elements[el] = b
				r.add(b)
				addSmall(b)
			}
			continue
		case titleTemplateHome: // the Title Page tab's template (titlepage_template.go)
			addSmall(r.titleTemplateSelect())
			continue
		case titleTemplateKeysHome:
			for _, b := range r.titleTemplateKeyButtons() {
				r.add(b)
				addSmall(b)
			}
			continue
		case "pageCount": // the Preview tab's "Page n of N"
			if r.pageCount == nil {
				r.pageCount = widget.NewLabel("")
				r.pageCount.Alignment = fyne.TextAlignCenter
				fyne.SetAccessibleLabel(r.pageCount, T("Page"))
			}
			r.pageCount.SetText("")
			if v := r.w.previewView(); v != nil {
				r.pageCount.SetText(v.count.Text)
			}
			addSmall(r.pageCount)
			continue
		case "sessionPeople": // the Session tab's: who is here (session_tab.go)
			for _, o := range r.peopleHere() {
				addSmall(o)
			}
			continue
		case "formatButtons":
			if !scriptEditing(env) { // they write in the script, in the main editor
				continue
			}
			fbs := r.w.lex().formatButtons(r.w.scriptFormatKey())
			for _, fb := range fbs {
				if r.blocksMax >= 0 && r.blocksShown >= r.blocksMax {
					break // no room (build)
				}
				r.blocksShown++
				fb := fb
				b := newRibbonButton(r, nil, false)
				b.label, b.icon = T(fb.Label), insertBlockIcon
				b.onTap = func() { r.w.insertFormatButton(fb) }
				r.add(b)
				addSmall(b)
			}
			if r.blocksShown < len(fbs) { // the rest in a menu, under the others: in sight
				b := newRibbonButton(r, cmd(formatBlocksID), false)
				r.add(b)
				addSmall(b)
			}
			continue
		}
		c := cmd(h.id)
		if !c.applies(env) {
			continue
		}
		b := newRibbonButton(r, c, h.large)
		b.compact, b.split = h.compact, h.split
		if h.keys {
			b.keys = c.keysShort()
		}
		if h.label != "" { // this place's own (Source Pane)
			b.label, b.homeLabel = T(h.label), T(h.label)
			b.name = T(h.label) + c.keysTip()
		}
		if h.short != "" {
			b.label = T(h.short)
		}
		r.add(b)
		switch {
		case h.large || r.phone:
			flush()
			cols = append(cols, b)
		case h.compact:
			row = append(row, b)
		default:
			flushRow()
			addSmall(b)
		}
	}
	flush()
	if len(cols) == 0 {
		return nil
	}
	if g.ltr {
		return container.NewHBox(cols...)
	}
	return hbox(cols...)
}

// groupLauncher is g's launcher, the small ⋯ button in its corner (a
// phone's at its row's end): it opens the group's More tab, its less
// common commands (more) and its settings (ribbon_more.go); nil if none
// of the less common ones applies.
func (r *ribbonBar) groupLauncher(t ribbonTab, g ribbonGroup, caption string) *ribbonButton {
	some := false
	for _, h := range g.more {
		some = some || h.id != "" && cmd(h.id).applies(r.env)
	}
	if !some {
		return nil
	}
	name := moreName(t.title, caption)
	b := newRibbonButton(r, nil, false)
	b.compact, b.launcher, b.moreOf = true, true, caption
	b.icon = theme.MoreHorizontalIcon()
	b.label, b.name = name, T("%s: the group's other commands and its settings, on a tab", name)
	tab := t.title
	b.onTap = func() { r.openMore(tab, caption, g) }
	return b
}

// groupCaption lays a group's title out with its launcher in the bottom
// right corner, no taller than the title: every tab keeps its height.
type groupCaption struct{}

func (groupCaption) MinSize(objects []fyne.CanvasObject) fyne.Size {
	t := objects[0].MinSize()
	return fyne.NewSize(t.Width+2*launcherSize(t.Height), t.Height) // the title centred clear of it
}

func (groupCaption) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(size)
	s := launcherSize(size.Height)
	objects[1].Move(fyne.NewPos(size.Width-s, size.Height-s))
	objects[1].Resize(fyne.NewSquareSize(s))
}

// launcherSize is a launcher's side in a caption h high: small, a corner's.
func launcherSize(h float32) float32 { return min(h, 22) }

// ribbonRows lays a column of small buttons out in the group's three
// rows, each row a third of the height, each button centred in its row:
// the rows line up across columns and groups, whatever is in them (the
// script format's list is taller than a button).
type ribbonRows struct{}

func (ribbonRows) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var w float32
	for _, o := range objects {
		w = max(w, o.MinSize().Width)
	}
	return fyne.NewSize(w, 3*ribbonSmallHeight+2*theme.Padding())
}

func (ribbonRows) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	row := size.Height / 3
	for i, o := range objects {
		h := min(max(o.MinSize().Height, ribbonSmallHeight), row)
		if _, ok := o.(*widget.Select); ok {
			h = row - 2 // as tall as the row lets it
		}
		o.Move(fyne.NewPos(0, float32(i)*row+(row-h)/2))
		o.Resize(fyne.NewSize(size.Width, h))
	}
}

// add keeps b among the groups' buttons.
func (r *ribbonBar) add(b *ribbonButton) {
	r.buttons = append(r.buttons, b)
	if b.c != nil {
		r.byID[b.c.id] = append(r.byID[b.c.id], b)
	}
}

// showElement shows the cursor line's element among the element buttons.
func (r *ribbonBar) showElement(el string) {
	for e, b := range r.elements {
		b.setSelected(e == el)
	}
}

// widthKey is the window's width as far as the groups are made for
// it: the tab flexes to it (ribbon_flex.go).
func (r *ribbonBar) widthKey(env cmdEnv) string {
	if r.phone && r.selected != quickTab {
		return "" // a phone's groups scroll; Quick fills, so its width matters
	}
	return strconv.Itoa(r.widthStep)
}

// tabHasBlocks reports whether the tab chosen shows the format's own
// buttons (the Write tab).
func (r *ribbonBar) tabHasBlocks() bool {
	t, _ := tabOf(r.selected)
	for _, g := range t.groups {
		if containsHome(g.homes, "formatButtons") {
			return true
		}
	}
	return false
}

// widthChanged makes the groups again for a window's new width, in
// steps: the tab is redone for the screen size it has now, demoting
// or promoting as the room changes (ribbon_flex.go).
func (r *ribbonBar) widthChanged(width float32) {
	if step := int(width / 40); step != r.widthStep {
		r.widthStep = step
		if (!r.phone || r.selected == quickTab) && r.w.ribbonOn() {
			r.refresh()
		}
	}
}

// showFormats shows the formats again (one added or chosen).
func (r *ribbonBar) showFormats() {
	r.builtFor = "" // the format's own buttons made again
	r.refresh()
}

// shownTabs are the tabs that apply.
func (r *ribbonBar) shownTabs() []*ribbonTabButton {
	var out []*ribbonTabButton
	for _, t := range r.tabs {
		if t.Visible() {
			out = append(out, t)
		}
	}
	return out
}

// move gives the focus to the tab or button step from o in its row.
func (r *ribbonBar) move(o fyne.Focusable, step int) {
	c := r.w.fyneWindow.Canvas()
	if tb, ok := o.(*ribbonTabButton); ok {
		tabs := r.shownTabs()
		for i, t := range tabs {
			if t == tb {
				c.Focus(tabs[(i+step+len(tabs))%len(tabs)])
				return
			}
		}
		return
	}
	var row []*ribbonButton
	for _, b := range r.buttons {
		if !b.Disabled() {
			row = append(row, b)
		}
	}
	for i, b := range row {
		if fyne.Focusable(b) == o {
			c.Focus(row[(i+step+len(row))%len(row)])
			return
		}
	}
}

// tabMenu is the switcher's menu: every tab that applies, the chosen one
// checked; keys: chosen by the keyboard, the focus then on its buttons.
func (r *ribbonBar) tabMenu(keys bool) *fyne.Menu {
	var items, ctx []*fyne.MenuItem // the contextual ones after a line
	for _, tb := range r.shownTabs() {
		title := tb.title
		it := fyne.NewMenuItem(r.tabName(title), func() {
			r.selectTab(title)
			if keys {
				r.down()
			}
		})
		it.Checked = title == r.selected
		if t, _ := tabOf(title); t.contextual {
			ctx = append(ctx, it)
		} else {
			items = append(items, it)
		}
	}
	if len(ctx) > 0 {
		items = append(append(items, fyne.NewMenuItemSeparator()), ctx...)
	}
	return fyne.NewMenu("", items...)
}

// showTabMenu opens the switcher's menu under it.
func (r *ribbonBar) showTabMenu(keys bool) {
	showMenuAt(r.tabMenu(keys), r.w.fyneWindow.Canvas(), r.w.menuBelow(r.switcher))
}

// stepTab chooses the tab step from the chosen one (the switcher's ← →).
func (r *ribbonBar) stepTab(step int) {
	tabs := r.shownTabs()
	for i, t := range tabs {
		if t.title == r.selected {
			r.selectTab(tabs[(i+step+len(tabs))%len(tabs)].title)
			return
		}
	}
}

// down and up go between the tab row and the group row.
func (r *ribbonBar) down() {
	if r.folded {
		r.setFolded(false) // the buttons it would focus are hidden
	}
	for _, b := range r.buttons {
		if !b.Disabled() {
			r.w.fyneWindow.Canvas().Focus(b)
			return
		}
	}
}

func (r *ribbonBar) up() {
	if r.phone {
		r.w.fyneWindow.Canvas().Focus(r.switcher)
		return
	}
	for _, t := range r.shownTabs() {
		if t.title == r.selected {
			r.w.fyneWindow.Canvas().Focus(t)
		}
	}
}

// Key tips.

// keyTipsFor are the key tips of labels, one each, unique and none the
// start of another: a word's first letter if free, else another letter
// of the label, else a digit, else any letter; past those (35), two
// keys starting with 0 (36 more).
func keyTipsFor(labels []string) []string {
	used := map[string]bool{}
	out := make([]string, len(labels))
	try := func(i int, s string) bool {
		if s == "" || used[s] {
			return false
		}
		used[s] = true
		out[i] = s
		return true
	}
	for i, label := range labels {
		var cands []string
		for _, word := range strings.FieldsFunc(label, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
			cands = append(cands, keyTipRune([]rune(word)[0]))
		}
		for _, ch := range label {
			cands = append(cands, keyTipRune(ch))
		}
		done := false
		for _, s := range cands {
			if s != "0" && try(i, s) {
				done = true
				break
			}
		}
		for d := '1'; !done && d <= '9'; d++ {
			done = try(i, string(d))
		}
		for ch := 'A'; !done && ch <= 'Z'; ch++ { // any letter free
			done = try(i, string(ch))
		}
		for ch := 'A'; !done && ch <= 'Z'; ch++ {
			done = try(i, "0"+string(ch))
		}
		for d := '0'; !done && d <= '9'; d++ {
			done = try(i, "0"+string(d))
		}
	}
	return out
}

// tipsLast are tabs that take their key tip after every other tab and
// button: tabs added later, so that the tabs before them keep their
// letters (Versions after View, which keeps V; Page after Production,
// which keeps P).
var tipsLast = map[string]bool{"Versions": true, "Page": true}

// tabKeyTips are keyTipsFor labels (the tabs' first, titled titles,
// then the rest's), the tabs of tipsLast choosing last: the window's
// ribbon and the terminal's (tui_ribbon.go).
func tabKeyTips(labels []string, titles []string) []string {
	var order []int
	for _, last := range []bool{false, true} {
		for i := range labels {
			if (i < len(titles) && tipsLast[titles[i]]) == last {
				order = append(order, i)
			}
		}
	}
	in := make([]string, len(order))
	for k, i := range order {
		in[k] = labels[i]
	}
	got := keyTipsFor(in)
	out := make([]string, len(labels))
	for k, i := range order {
		out[i] = got[k]
	}
	return out
}

// keyTipRune is a label's character as a key tip ("" for none: not a
// letter or digit of A–Z, 0–9).
func keyTipRune(ch rune) string {
	ch = unicode.ToUpper(ch)
	if ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' {
		return string(ch)
	}
	return ""
}

// showKeyTips shows the tabs' key tips, the focus on the chosen tab (the
// letters typed go to the ribbon, not the script).
func (r *ribbonBar) showKeyTips() {
	if !r.w.ribbonShown() {
		return
	}
	c := r.w.fyneWindow.Canvas()
	if !r.tipsOn {
		r.tipsFrom = c.Focused()
	}
	r.tipsOn = true
	r.assignTips(1)
	r.up()
	r.w.setStatus(T("Key tips: a letter chooses; Esc goes back"))
}

// assignTips puts the key tips of a level on its tabs or buttons (and
// takes the other level's away).
func (r *ribbonBar) assignTips(level int) {
	r.tipLevel, r.typed = level, ""
	r.clearTips()
	if level == 1 {
		tabs := r.shownTabs()
		if r.phone { // the switcher's one tip opens its menu
			tabs = []*ribbonTabButton{r.switcher}
		}
		labels := make([]string, 0, len(tabs)+3+len(r.rowButtons))
		for _, t := range tabs {
			labels = append(labels, strings.TrimSuffix(r.tabName(t.title), " ▾"))
		}
		ends := r.tipEnds()
		for _, b := range ends {
			labels = append(labels, b.c.labelIn(r.env))
			if b == r.palette || b == r.order {
				labels[len(labels)-1] = b.label
			}
			if b == r.menus {
				labels[len(labels)-1] = T("Menus")
			}
		}
		for _, b := range r.rowButtons { // the desktop's Quick row
			labels = append(labels, b.label)
		}
		titles := make([]string, len(tabs))
		for i, t := range tabs {
			titles[i] = t.title
		}
		tips := tabKeyTips(labels, titles)
		for i, t := range tabs {
			t.setTip(tips[i])
		}
		n := len(tabs)
		for i, b := range ends {
			b.setTip(tips[n+i])
		}
		for i, b := range r.rowButtons {
			b.setTip(tips[n+len(ends)+i])
		}
		return
	}
	var bs []*ribbonButton
	var labels []string
	for _, launchers := range []bool{false, true} { // the launchers' after the rest: they take no button's letter
		for _, b := range r.buttons {
			if !b.Disabled() && b.launcher == launchers {
				bs = append(bs, b)
				labels = append(labels, b.label)
			}
		}
	}
	tips := keyTipsFor(labels)
	for i, b := range bs {
		b.setTip(tips[i])
	}
}

// clearTips takes every key tip away.
func (r *ribbonBar) clearTips() {
	for _, t := range append([]*ribbonTabButton{r.switcher}, r.tabs...) {
		t.setTip("")
	}
	for _, b := range append(append(append([]*ribbonButton{r.palette, r.menus, r.order}, r.pinned...), r.buttons...), r.rowButtons...) {
		b.setTip("")
	}
}

// focusLeft takes the key tips away once the focus is out of the ribbon
// (a click in the script, Tab out of it): looked at after the focus
// moved, as the widget losing it does not know where it goes.
func (r *ribbonBar) focusLeft() {
	if !r.tipsOn {
		return
	}
	r.w.after(0, func() {
		switch r.w.fyneWindow.Canvas().Focused().(type) {
		case *ribbonTabButton, *ribbonButton:
		default:
			r.leaveKeyTips(false)
		}
	})
}

// keyTipTyped takes a letter typed while key tips show; it reports
// whether it was one.
func (r *ribbonBar) keyTipTyped(ch rune) bool {
	if !r.tipsOn {
		return false
	}
	k := keyTipRune(ch)
	if k == "" {
		return true // nothing, but not typed in the script either
	}
	typed := r.typed + k
	var match func()
	prefix := false
	if r.tipLevel == 1 {
		for _, t := range r.shownTabs() {
			if t.tip == typed {
				title := t.title
				match = func() {
					r.selectTab(title)
					r.assignTips(2)
					r.down()
				}
			} else if strings.HasPrefix(t.tip, typed) {
				prefix = true
			}
		}
		if r.phone && r.switcher.tip == typed {
			match = func() {
				r.leaveKeyTips(false)
				r.showTabMenu(true)
			}
		}
		if r.palette.tip == typed {
			match = func() {
				r.leaveKeyTips(true)
				r.w.showPalette()
			}
		}
		if r.menus.tip == typed {
			match = func() {
				r.leaveKeyTips(true)
				var at fyne.CanvasObject = r.menus
				if !r.menus.Visible() { // in the … menu: by it
					at = r.end.more
				}
				r.w.showMenusAt(at)
			}
		}
		for _, b := range append(append([]*ribbonButton{r.order}, r.pinned...), r.rowButtons...) { // the lock, those added, the Quick row
			if b.tip == typed {
				b := b
				match = func() {
					r.leaveKeyTips(true)
					b.press()
				}
			} else if strings.HasPrefix(b.tip, typed) {
				prefix = true
			}
		}
	} else {
		for _, b := range r.buttons {
			if b.tip == "" {
				continue
			}
			if b.tip == typed {
				b := b
				match = func() {
					r.leaveKeyTips(true)
					b.press()
				}
			} else if strings.HasPrefix(b.tip, typed) {
				prefix = true
			}
		}
	}
	switch {
	case match != nil:
		match()
	case prefix:
		r.typed = typed
	default:
		r.typed = ""
	}
	return true
}

// keyTipEscape is Esc while key tips show: back to the tabs' tips, or
// out of them.
func (r *ribbonBar) keyTipEscape() bool {
	if !r.tipsOn {
		return false
	}
	if r.tipLevel == 2 {
		r.assignTips(1)
		r.up()
		return true
	}
	r.leaveKeyTips(true)
	return true
}

// leaveKeyTips takes the key tips away, the focus back where it was
// (restore).
func (r *ribbonBar) leaveKeyTips(restore bool) {
	if !r.tipsOn {
		return
	}
	r.tipsOn, r.typed = false, ""
	r.clearTips()
	if restore {
		c := r.w.fyneWindow.Canvas()
		if r.tipsFrom != nil {
			c.Focus(r.tipsFrom)
		} else {
			r.w.focusMain()
		}
	}
	r.tipsFrom = nil
}

// altKey sees each key go down (keyPreview): Alt going down alone, where
// the ribbon took the menu bar's place, may be Alt alone (altUp); any
// other key between makes it Alt with a key (Alt+J, Alt+Enter).
func (w *MainWindow) altKey(name fyne.KeyName) {
	r := w.ribbon
	if r == nil {
		return
	}
	if name != desktop.KeyAltLeft && name != desktop.KeyAltRight || !w.menuGone || !w.ribbonShown() {
		r.altAlone = false
		return
	}
	r.altAlone = true // held, it repeats: still alone
}

// altUp sees a key let go: Alt let go alone shows the key tips, or takes
// them away.
func (w *MainWindow) altUp(name fyne.KeyName) {
	r := w.ribbon
	if r == nil || !r.altAlone || name != desktop.KeyAltLeft && name != desktop.KeyAltRight {
		return
	}
	r.altAlone = false
	if !w.menuGone || !w.ribbonShown() {
		return
	}
	if r.tipsOn {
		r.leaveKeyTips(true)
		return
	}
	r.showKeyTips()
}

// altCancel: the keyboard went elsewhere while Alt was down (Alt+Tab to
// another window, which sends Alt's let-go after): no key tips for it.
func (w *MainWindow) altCancel() {
	if w.ribbon != nil {
		w.ribbon.altAlone = false
	}
}

// The tabs and buttons.

// ribbonTabButton is a tab of the ribbon.
type ribbonTabButton struct {
	widget.BaseWidget
	r                          *ribbonBar
	title                      string
	onTap                      func()
	selected, hovered, focused bool
	tip                        string
	switcher                   bool // a phone's switcher (r.switcher)
}

func newRibbonTabButton(r *ribbonBar, title string, tap func()) *ribbonTabButton {
	t := &ribbonTabButton{r: r, title: title, onTap: tap}
	t.ExtendBaseWidget(t)
	return t
}

func (t *ribbonTabButton) setSelected(on bool) {
	if t.selected != on {
		t.selected = on
		t.Refresh()
	}
}

func (t *ribbonTabButton) setTip(tip string) {
	if t.tip != tip {
		t.tip = tip
		t.Refresh()
	}
}

func (t *ribbonTabButton) Tapped(e *fyne.PointEvent) {
	if t.closable() && e.Position.X >= t.Size().Width-tabCloseWidth() { // its ✕
		t.r.closeMore()
		return
	}
	t.onTap()
}

// closable reports whether t has a ✕: the More tab's (ribbon_more.go).
func (t *ribbonTabButton) closable() bool { return t.title == moreTabTitle && !t.switcher }

// tabCloseWidth is the width of a tab's ✕, its room to be tapped.
func tabCloseWidth() float32 {
	return fyne.MeasureText(tabCloseMark, theme.TextSize(), fyne.TextStyle{}).Width + 2*theme.InnerPadding()
}

// tabCloseMark is the More tab's ✕.
const tabCloseMark = "✕"

func (t *ribbonTabButton) MouseIn(*desktop.MouseEvent) {
	t.hovered = true
	t.Refresh()
}
func (t *ribbonTabButton) MouseMoved(*desktop.MouseEvent) {}
func (t *ribbonTabButton) MouseOut() {
	t.hovered = false
	t.Refresh()
}
func (t *ribbonTabButton) FocusGained() {
	t.focused = true
	t.Refresh()
}
func (t *ribbonTabButton) FocusLost() {
	t.focused = false
	t.Refresh()
	t.r.focusLeft()
	t.r.w.altCancel()
}

// KeyDown and KeyUp: Alt let go alone takes the key tips away (altUp).
func (t *ribbonTabButton) KeyDown(*fyne.KeyEvent) {}
func (t *ribbonTabButton) KeyUp(k *fyne.KeyEvent) { t.r.w.altUp(k.Name) }
func (b *ribbonButton) KeyDown(*fyne.KeyEvent)    {}
func (b *ribbonButton) KeyUp(k *fyne.KeyEvent)    { b.r.w.altUp(k.Name) }
func (b *ribbonButton) onTabRow() bool {
	return b == b.r.palette || b == b.r.menus || b == b.r.order || b.top
}

// tipEnds are the tab row's end's buttons with key tips: the palette's,
// ☰, the lock (the order they always had), then those added; not those
// taken off the row.
func (r *ribbonBar) tipEnds() []*ribbonButton {
	var out []*ribbonButton
	for _, b := range append([]*ribbonButton{r.palette, r.menus, r.order}, r.pinned...) {
		if r.onEnd(b) {
			out = append(out, b)
		}
	}
	return out
}
func (t *ribbonTabButton) TypedRune(ch rune) {
	if ch == ' ' && !t.r.tipsOn {
		t.onTap()
		return
	}
	t.r.keyTipTyped(ch)
}
func (t *ribbonTabButton) TypedKey(k *fyne.KeyEvent) {
	if t.switcher {
		switch k.Name {
		case fyne.KeyLeft:
			t.r.stepTab(-1)
		case fyne.KeyRight:
			t.r.stepTab(1)
		case fyne.KeyDown:
			t.r.down()
		case fyne.KeyReturn, fyne.KeyEnter:
			t.r.showTabMenu(true)
		case fyne.KeyEscape:
			if !t.r.keyTipEscape() && !t.r.moreEscape() {
				t.r.w.focusMain()
			}
		}
		return
	}
	switch k.Name {
	case fyne.KeyLeft:
		t.r.move(t, -1)
	case fyne.KeyRight:
		t.r.move(t, 1)
	case fyne.KeyDown:
		t.onTap()
		t.r.down()
	case fyne.KeyReturn, fyne.KeyEnter:
		t.onTap()
		t.r.down()
	case fyne.KeyEscape:
		if !t.r.keyTipEscape() && !t.r.moreEscape() {
			t.r.w.focusMain()
		}
	}
}

func (t *ribbonTabButton) AccessibilityLabel() string {
	if t.switcher {
		return T("Ribbon tab: %s", t.r.tabName(t.r.selected))
	}
	if t.closable() {
		return T("%s tab (Esc or ✕ closes it)", t.r.tabName(t.title))
	}
	return T("%s tab", T(t.title))
}
func (t *ribbonTabButton) AccessibilityRole() fyne.AccessibleRole {
	if t.switcher {
		return fyne.AccessibleRoleButton
	}
	return fyne.AccessibleRoleTab
}
func (t *ribbonTabButton) AccessibilityStates() []fyne.AccessibleState {
	if t.selected && !t.switcher {
		return []fyne.AccessibleState{fyne.AccessibleStateSelected}
	}
	return nil
}
func (t *ribbonTabButton) AccessibilityActions() []fyne.AccessibleAction {
	return []fyne.AccessibleAction{fyne.AccessibleActionSelect}
}
func (t *ribbonTabButton) AccessibilityPerformAction(fyne.AccessibleAction) bool {
	t.onTap()
	return true
}

// shown is the name t shows: the More tab's its group's.
func (t *ribbonTabButton) shown() string {
	if t.switcher {
		return t.title
	}
	return t.r.tabName(t.title)
}

func (t *ribbonTabButton) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = theme.InputRadiusSize()
	line := canvas.NewRectangle(color.Transparent)
	text := canvas.NewText(t.shown(), theme.Color(theme.ColorNameForeground))
	text.TextSize = theme.TextSize()
	cross := canvas.NewText(tabCloseMark, theme.Color(theme.ColorNameForeground)) // the More tab's ✕
	cross.TextSize = theme.TextSize()
	badge := newKeyTipBadge()
	r := &ribbonRenderer{objects: []fyne.CanvasObject{bg, line, text, cross, badge.bg, badge.text}}
	closeW := func() float32 {
		if t.closable() {
			return tabCloseWidth()
		}
		return 0
	}
	r.layout = func(size fyne.Size) {
		bg.Resize(size)
		line.Move(fyne.NewPos(0, size.Height-3))
		line.Resize(fyne.NewSize(size.Width, 3))
		ts := text.MinSize()
		cw := closeW()
		text.Move(fyne.NewPos((size.Width-cw-ts.Width)/2, (size.Height-ts.Height)/2))
		cs := cross.MinSize()
		cross.Move(fyne.NewPos(size.Width-cw+(cw-cs.Width)/2-theme.InnerPadding()/2, (size.Height-cs.Height)/2))
		badge.place(size, true)
	}
	r.min = func() fyne.Size {
		ts := fyne.MeasureText(t.shown(), theme.TextSize(), fyne.TextStyle{Bold: true})
		h := ts.Height + 2*theme.InnerPadding()
		if t.r.phone {
			h = max(h, 44)
		}
		return fyne.NewSize(ts.Width+3*theme.InnerPadding()+closeW(), h)
	}
	r.refresh = func() {
		text.Text = t.shown()
		paintTab(bg, line, text, t.selected, t.focused, t.hovered)
		cross.Hidden = !t.closable()
		cross.Color = text.Color
		badge.show(t.tip)
		bg.Refresh()
		line.Refresh()
		text.Refresh()
		cross.Refresh()
	}
	r.refresh()
	return r
}

// ribbonButton is a button of the ribbon: a command's (c), or a script
// format's own (onTap); large is an icon over its label, small an icon
// before it; on a phone every one is at least 44 px high. mark, if set,
// is shown in the icon's place (an element's Fountain mark).
type ribbonButton struct {
	widget.BaseWidget
	r     *ribbonBar
	c     *command
	label string
	icon  fyne.Resource
	mark  string
	// keys, if set, shows dim after the label (an element's Ctrl+1:
	// elements are given by their keys all the time; other buttons leave
	// their keys to the tooltip, as Word's ribbon does)
	keys string
	// homeLabel is its place's own label, if any (Source Pane)
	homeLabel string
	iconOnly  bool   // no label on a phone (the palette's: the tabs have the row)
	top       bool   // added to the top row (toprow.go)
	compact   bool   // an icon alone, always (B I U)
	split     bool   // large: always two lines, at its last space (a readout: its count under its kind)
	launcher  bool   // a group's launcher (groupLauncher)
	moreOf    string // a launcher's: its group's caption
	toggle    bool   // on a More tab: a setting or a choice, ✓ when on (ribbon_more.go)
	large     bool
	onTap     func()
	quick     bool // on the Quick tab or the Quick row (quick.go)
	row       bool // on the desktop's Quick row: not one of the groups'
	// holding: a long press under way (a finger: its menu, Pin to Quick);
	// pressed: it was long, the tap after it is not one; pressAt: the
	// groups' scroll as it began (a finger scrolling them is no press)
	holding *time.Timer
	pressed bool
	pressAt fyne.Position

	disabled, selected, checked, hovered, focused bool
	dot                                           bool   // a dot by the icon (Refresh: the pages are stale)
	tip                                           string // the key tip
	name                                          string // the screen reader's
	hover                                         tooltip.Hover
}

// hoverTip is b's tooltip: its full name and keys, as a screen reader
// says it (the label may be a short one).
func (b *ribbonButton) hoverTip() string { return b.AccessibilityLabel() }

func newRibbonButton(r *ribbonBar, c *command, large bool) *ribbonButton {
	b := &ribbonButton{r: r, c: c, large: large}
	if c != nil {
		b.label = c.ribbonLabelIn(r.env)
		if c.ribbonLabelFor != nil {
			b.label = c.ribbonLabelFor(r.w)
		}
		if c.id == "write.place" { // in the script's language: BIN./BUI. in Dutch
			if _, _, both, ok := placeWords(r.w.sceneHeaders()); ok {
				b.label = both
			}
		}
		if c.icon != nil {
			b.icon = dirIcon(c.icon())
		}
		b.name = c.labelIn(r.env) + c.keysTip()
		if c.nameFor != nil {
			b.name = c.nameFor(r.w) + c.keysTip()
		}
		b.dot = c.dot != nil && c.dot(r.w)
		if c.iconFor != nil {
			b.icon = c.iconFor(r.w)
		}
	}
	b.ExtendBaseWidget(b)
	return b
}

// setDot shows the dot by b's icon, or not.
func (b *ribbonButton) setDot(on bool) {
	if b.dot != on {
		b.dot = on
		b.Refresh()
	}
}

// follow enables b and shows it checked as its command's rules say.
func (b *ribbonButton) follow(env cmdEnv) {
	if b.c == nil {
		return
	}
	dis := !b.c.canRun(env)
	checked := b.c.checked != nil && b.c.checked(b.r.w)
	name := b.c.labelIn(env) + b.c.keysTip() // its menu item's words
	if b.homeLabel != "" {
		name = b.homeLabel + b.c.keysTip()
	}
	if b.c.nameFor != nil {
		name = b.c.nameFor(b.r.w) + b.c.keysTip()
	}
	if why := b.c.offWhy(env); dis && why != "" { // grey: what to do first (reach.go)
		name += " · " + why
	}
	label := b.label
	if b.c.ribbonLabelFor != nil {
		label = b.c.ribbonLabelFor(b.r.w)
	}
	dot := b.c.dot != nil && b.c.dot(b.r.w)
	if b.c.iconFor != nil {
		if ic := b.c.iconFor(b.r.w); ic != b.icon {
			b.icon = ic
			b.Refresh()
		}
	}
	if dis != b.disabled || checked != b.checked || name != b.name || label != b.label || dot != b.dot {
		b.disabled, b.checked, b.name, b.label, b.dot = dis, checked, name, label, dot
		b.Refresh()
	}
}

func (b *ribbonButton) setSelected(on bool) {
	if b.selected != on {
		b.selected = on
		b.Refresh()
	}
}

func (b *ribbonButton) setTip(tip string) {
	if b.tip != tip {
		b.tip = tip
		b.Refresh()
	}
}

// press does what b does: its command as a button does it (a picker
// opening by it).
func (b *ribbonButton) press() {
	if b.disabled { // a tap (no tooltip on a phone): why it is grey (reach.go)
		if b.c != nil {
			if why := b.c.offWhy(b.r.w.cmdEnv()); why != "" {
				b.r.w.setStatus(why)
			}
		}
		return
	}
	b.hover.Out(b.r.w.tooltips, b.hoverTip()) // by a key too: the tip goes with the press
	if b.onTap != nil {
		b.onTap()
		return
	}
	c := b.c
	if c.submenu != nil && (c.direct == nil || !c.direct(b.r.w)) { // Open Recent, Document Type: their menu by it
		b.r.w.noteUse(c)
		showMenuBy(b.r.w, b, c.submenu(b.r.w))
		return
	}
	b.r.w.tapped(c, b)()
	b.r.w.ribbonRefresh() // a state it changed (a lock, a pane)
}

func (b *ribbonButton) Disabled() bool { return b.disabled }
func (b *ribbonButton) Enable() {
	b.disabled = false
	b.Refresh()
}
func (b *ribbonButton) Disable() {
	b.disabled = true
	b.Refresh()
}

func (b *ribbonButton) Tapped(*fyne.PointEvent) {
	b.hover.Out(b.r.w.tooltips, b.hoverTip())
	if b.pressed { // a long press: its menu showed
		b.pressed = false
		return
	}
	b.press()
}

// TappedSecondary is a right-click (a long press on a phone's own
// build): the button's menu, Pin to Quick or Unpin (quick.go).
func (b *ribbonButton) TappedSecondary(e *fyne.PointEvent) {
	b.r.showQuickMenu(b, e.AbsolutePosition)
}

// buttonMenu is a ribbon button's menu: the Quick tab's (quick.go), and
// the top row's (toprow.go); nil if it has neither.
func (r *ribbonBar) buttonMenu(b *ribbonButton) *fyne.Menu {
	var items []*fyne.MenuItem
	if m := r.quickMenu(b); m != nil {
		items = m.Items
	}
	if b.c != nil {
		if it := r.w.topRowItem(b.c.id); it != nil {
			if len(items) > 0 {
				items = append([]*fyne.MenuItem{items[0], it}, items[1:]...)
			} else {
				items = []*fyne.MenuItem{it}
			}
		}
	}
	if len(items) == 0 {
		return nil
	}
	return fyne.NewMenu("", items...)
}

// MouseDown and MouseUp: a press held half a second is a long one, its
// menu (the browser on a phone sends a finger as the mouse); not if the
// groups scrolled meanwhile (the finger swiped them).
func (b *ribbonButton) MouseDown(e *desktop.MouseEvent) {
	b.pressed = false
	b.stopPress()
	if e.Button != desktop.MouseButtonPrimary || b.r.buttonMenu(b) == nil {
		return
	}
	pos := e.AbsolutePosition
	b.pressAt = b.r.groups.Offset
	b.holding = longPressAfter(500*time.Millisecond, func() {
		if b.holding == nil || b.r.groups.Offset != b.pressAt {
			return
		}
		b.holding = nil
		b.pressed = b.r.showQuickMenu(b, pos)
	})
}

func (b *ribbonButton) MouseUp(*desktop.MouseEvent) { b.stopPress() }

// stopPress ends a long press under way.
func (b *ribbonButton) stopPress() {
	if b.holding != nil {
		b.holding.Stop()
		b.holding = nil
	}
}
func (b *ribbonButton) MouseIn(*desktop.MouseEvent) {
	b.hovered = true
	b.Refresh()
	b.hover.In(b.r.w.tooltips, b, b.hoverTip)
}
func (b *ribbonButton) MouseMoved(*desktop.MouseEvent) {}
func (b *ribbonButton) MouseOut() {
	b.hovered = false
	b.stopPress() // dragged away: no long press
	b.Refresh()
	b.hover.Out(b.r.w.tooltips, b.hoverTip())
}
func (b *ribbonButton) FocusGained() {
	b.focused = true
	b.Refresh()
	if !b.r.tipsOn { // the key tips say enough
		b.hover.Now(b.r.w.tooltips, b, b.hoverTip())
	}
}
func (b *ribbonButton) FocusLost() {
	b.focused = false
	b.Refresh()
	b.hover.Out(b.r.w.tooltips, b.hoverTip())
	b.r.focusLeft()
	b.r.w.altCancel()
}
func (b *ribbonButton) TypedRune(ch rune) {
	if ch == ' ' && !b.r.tipsOn {
		b.press()
		return
	}
	b.r.keyTipTyped(ch)
}
func (b *ribbonButton) TypedKey(k *fyne.KeyEvent) {
	switch k.Name {
	case fyne.KeyLeft:
		b.r.move(b, -1)
	case fyne.KeyRight:
		b.r.move(b, 1)
	case fyne.KeyUp:
		if !b.onTabRow() {
			b.r.up()
		}
	case fyne.KeyDown:
		if b.onTabRow() {
			b.r.down()
		}
	case fyne.KeyReturn, fyne.KeyEnter:
		b.r.leaveKeyTips(false)
		b.press()
	case fyne.KeyEscape:
		if !b.r.keyTipEscape() && !b.r.moreEscape() {
			b.r.w.focusMain()
		}
	}
}

func (b *ribbonButton) AccessibilityLabel() string {
	if b.name != "" {
		return b.name
	}
	return b.label
}
func (b *ribbonButton) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }
func (b *ribbonButton) AccessibilityStates() []fyne.AccessibleState {
	var out []fyne.AccessibleState
	if b.disabled {
		out = append(out, fyne.AccessibleStateDisabled)
	}
	if b.checked {
		out = append(out, fyne.AccessibleStateChecked)
	}
	if b.selected {
		out = append(out, fyne.AccessibleStateSelected)
	}
	return out
}
func (b *ribbonButton) AccessibilityActions() []fyne.AccessibleAction {
	return []fyne.AccessibleAction{fyne.AccessibleActionPress}
}
func (b *ribbonButton) AccessibilityPerformAction(fyne.AccessibleAction) bool {
	b.press()
	return true
}

// largeLines is a large button's label on two lines, split at the space
// nearest its middle (one line if short).
func largeLines(label string) []string {
	if len([]rune(label)) <= 10 || !strings.Contains(label, " ") {
		return []string{label}
	}
	mid, best := len(label)/2, -1
	for i, ch := range label {
		if ch == ' ' && (best < 0 || abs(i-mid) < abs(best-mid)) {
			best = i
		}
	}
	return []string{label[:best], label[best+1:]}
}

// keysShort is c's first key as the platform writes it ("Ctrl+1", "⌘1"),
// "" if none.
func (c *command) keysShort() string {
	return strings.TrimSuffix(strings.TrimPrefix(c.keysTip(), " ("), ")")
}

// The sizes of the buttons.
const (
	ribbonSmallHeight = 28
	ribbonPhoneHeight = 48 // a finger's (44 at least)
	ribbonIconSmall   = 16
	ribbonIconLarge   = 28
)

func (b *ribbonButton) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = theme.InputRadiusSize()
	img := canvas.NewImageFromResource(nil)
	img.FillMode = canvas.ImageFillContain
	mark := canvas.NewText("", theme.Color(theme.ColorNameForeground))
	mark.TextStyle.Monospace = true
	mark.TextStyle.Bold = true
	keyT := canvas.NewText("", keyHint())
	var lines []*canvas.Text
	badge := newKeyTipBadge()
	dot := canvas.NewCircle(theme.Color(theme.ColorNamePrimary))
	objects := []fyne.CanvasObject{bg, img, mark, keyT, dot}
	for i := 0; i < 2; i++ {
		t := canvas.NewText("", theme.Color(theme.ColorNameForeground))
		lines = append(lines, t)
		objects = append(objects, t)
	}
	objects = append(objects, badge.bg, badge.text)
	r := &ribbonRenderer{objects: objects}
	texts := func() []string {
		if b.iconOnly && b.r.phone || b == b.r.menus || b == b.r.order || b == b.r.fold || b.compact {
			return nil // the palette's on a phone's tab row; ☰ and the lock always
		}
		if b.large || b.r.phone {
			if b.r.phone {
				return []string{b.label}
			}
			if i := strings.LastIndex(b.label, " "); b.split && i > 0 {
				return []string{b.label[:i], b.label[i+1:]}
			}
			return largeLines(b.label)
		}
		return []string{b.label}
	}
	textSize := func() float32 {
		if b.large || b.r.phone {
			return theme.CaptionTextSize()
		}
		return theme.TextSize()
	}
	iconSize := func() float32 {
		switch {
		case b.r.phone:
			return 20
		case b.large:
			return ribbonIconLarge
		}
		return ribbonIconSmall
	}
	pad := theme.InnerPadding() / 2
	// keyShown: the keys after a small button's label (not on a phone:
	// no keyboard to type them on)
	keyShown := func() string {
		if b.large || b.compact || b.r.phone {
			return ""
		}
		return b.keys
	}
	keySize := func() float32 { return theme.CaptionTextSize() }
	keyGap := theme.Padding()
	r.min = func() fyne.Size {
		ts := textSize()
		var tw, th float32
		for _, l := range texts() {
			s := fyne.MeasureText(l, ts, fyne.TextStyle{})
			tw = max(tw, s.Width)
			th += s.Height
		}
		is := iconSize()
		if b.compact {
			if b.r.phone {
				return fyne.NewSquareSize(ribbonPhoneHeight)
			}
			return fyne.NewSquareSize(ribbonSmallHeight)
		}
		if b.large || b.r.phone {
			w := max(tw, is) + 2*pad + 4
			h := is + th + 3*pad
			if b.r.phone {
				return fyne.NewSize(max(w, ribbonPhoneHeight), max(h, ribbonPhoneHeight))
			}
			return fyne.NewSize(max(w, 52), max(h, 3*ribbonSmallHeight))
		}
		w := is + tw + 3*pad + 2
		if k := keyShown(); k != "" {
			w += keyGap + fyne.MeasureText(k, keySize(), fyne.TextStyle{}).Width
		}
		return fyne.NewSize(w, ribbonSmallHeight)
	}
	r.layout = func(size fyne.Size) {
		bg.Resize(size)
		is := iconSize()
		ts := textSize()
		ls := texts()
		if b.compact {
			img.Move(fyne.NewPos((size.Width-is)/2, (size.Height-is)/2))
			img.Resize(fyne.NewSize(is, is))
		} else if b.large || b.r.phone {
			// the icon and the first line at the same height in every
			// large button, one line or two: laid out as for two
			lh := fyne.MeasureText("Mg", ts, fyne.TextStyle{}).Height
			th := lh * float32(max(len(ls), 1))
			if !b.r.phone {
				th = 2 * lh
			}
			top := (size.Height - is - th - pad) / 2
			img.Move(fyne.NewPos((size.Width-is)/2, top))
			img.Resize(fyne.NewSize(is, is))
			y := top + is + pad
			for i, t := range lines {
				if i < len(ls) {
					s := fyne.MeasureText(ls[i], ts, fyne.TextStyle{})
					t.Move(fyne.NewPos((size.Width-s.Width)/2, y))
					y += s.Height
				}
			}
		} else {
			img.Move(fyne.NewPos(pad, (size.Height-is)/2))
			img.Resize(fyne.NewSize(is, is))
			if len(ls) > 0 {
				s := fyne.MeasureText(ls[0], ts, fyne.TextStyle{})
				lines[0].Move(fyne.NewPos(pad*2+is, (size.Height-s.Height)/2))
			}
			if k := keyShown(); k != "" { // right-aligned, on the label's line
				ks := fyne.MeasureText(k, keySize(), fyne.TextStyle{})
				ls := fyne.MeasureText("Mg", ts, fyne.TextStyle{})
				// the baselines close: the key's text sits low in the label's
				keyT.Move(fyne.NewPos(size.Width-pad-2-ks.Width, (size.Height-ls.Height)/2+(ls.Height-ks.Height)*0.6))
			}
		}
		ms := mark.MinSize()
		mark.Move(fyne.NewPos(img.Position().X+(is-ms.Width)/2, img.Position().Y+(is-ms.Height)/2))
		ds := max(is/3, 6) // the dot: over the icon's top right corner
		dot.Move(img.Position().AddXY(is-ds*0.6, -ds*0.4))
		dot.Resize(fyne.NewSquareSize(ds))
		badge.place(size, b.large || b.r.phone)
	}
	r.refresh = func() {
		fg := theme.Color(theme.ColorNameForeground)
		if b.disabled {
			fg = theme.Color(theme.ColorNameDisabled)
		}
		switch {
		case b.focused:
			bg.FillColor = theme.Color(theme.ColorNameFocus)
		case b.hovered && !b.disabled:
			bg.FillColor = theme.Color(theme.ColorNameHover)
		case b.selected || b.checked:
			bg.FillColor = theme.Color(theme.ColorNameSelection)
		default:
			bg.FillColor = color.Transparent
		}
		ic := b.icon
		if ic != nil && b.disabled {
			ic = theme.NewDisabledResource(ic)
		}
		img.Resource = ic
		img.Hidden = ic == nil || b.mark != ""
		mark.Text = b.mark
		if b.toggle { // a More tab's setting or choice: ✓ when on, else nothing
			img.Hidden, mark.Text = true, ""
			if b.checked {
				mark.Text = "✓"
			}
		}
		mark.Color = fg
		keyT.Text = keyShown()
		keyT.TextSize = keySize()
		keyT.Color = keyHint()
		if b.disabled {
			keyT.Color = theme.Color(theme.ColorNameDisabled)
		}
		keyT.Refresh()
		mark.TextSize = iconSize() * 0.8
		ls := texts()
		for i, t := range lines {
			t.Text = ""
			if i < len(ls) {
				t.Text = ls[i]
			}
			t.TextSize = textSize()
			t.Color = fg
			t.Refresh()
		}
		badge.show(b.tip)
		dot.FillColor = theme.Color(theme.ColorNamePrimary)
		dot.Hidden = !b.dot
		dot.Refresh()
		bg.Refresh()
		img.Refresh()
		mark.Refresh()
	}
	r.refresh()
	return r
}

// keyTipBadge is a key tip shown on a tab or button.
type keyTipBadge struct {
	bg   *canvas.Rectangle
	text *canvas.Text
}

func newKeyTipBadge() *keyTipBadge {
	k := &keyTipBadge{bg: canvas.NewRectangle(color.Black), text: canvas.NewText("", color.White)}
	k.bg.CornerRadius = 3
	k.text.TextStyle.Bold = true
	k.text.TextSize = theme.CaptionTextSize()
	k.bg.Hide()
	k.text.Hide()
	return k
}

// place puts the badge at the bottom middle (below: of a tab or a large
// button) or at the left (a small button's, over its icon).
func (k *keyTipBadge) place(size fyne.Size, below bool) {
	ts := fyne.MeasureText(k.text.Text+"W", k.text.TextSize, k.text.TextStyle)
	bw, bh := ts.Width, ts.Height
	pos := fyne.NewPos((size.Width-bw)/2, size.Height-bh)
	if !below {
		pos = fyne.NewPos(1, (size.Height-bh)/2)
	}
	k.bg.Move(pos)
	k.bg.Resize(fyne.NewSize(bw, bh))
	tw := fyne.MeasureText(k.text.Text, k.text.TextSize, k.text.TextStyle)
	k.text.Move(pos.AddXY((bw-tw.Width)/2, (bh-tw.Height)/2))
}

func (k *keyTipBadge) show(tip string) {
	k.text.Text = tip
	k.bg.FillColor = theme.Color(theme.ColorNameForeground)
	k.text.Color = theme.Color(theme.ColorNameBackground)
	k.bg.Hidden, k.text.Hidden = tip == "", tip == ""
	k.bg.Refresh()
	k.text.Refresh()
}

// ribbonRenderer is the tabs' and buttons' renderer.
type ribbonRenderer struct {
	objects []fyne.CanvasObject
	layout  func(fyne.Size)
	min     func() fyne.Size
	refresh func()
	size    fyne.Size
}

func (r *ribbonRenderer) Layout(s fyne.Size) {
	r.size = s
	r.layout(s)
	mirrorObjects(r.objects, s) // an icon right of its label, in a right-to-left interface
}
func (r *ribbonRenderer) MinSize() fyne.Size           { return r.min() }
func (r *ribbonRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *ribbonRenderer) Destroy()                     {}
func (r *ribbonRenderer) Refresh() {
	r.refresh()
	r.Layout(r.size)
}

// wheelScroll is the groups' sideways scroll, which the mouse wheel
// scrolls too, whatever its slant: Fyne turns the wheel sideways only
// for content whose height fits to the pixel and a wheel with no sideways
// part (the tester's wheel did not scroll the ribbon in the browser;
// either may be why, neither was seen here).
type wheelScroll struct{ container.Scroll }

func newWheelScroll(content fyne.CanvasObject) *wheelScroll {
	s := &wheelScroll{}
	s.Content = content
	s.Direction = container.ScrollHorizontalOnly
	s.ExtendBaseWidget(s)
	return s
}

// sideways is a wheel's turn as the sideways scroll it is here.
func sideways(dx, dy float32) (float32, float32) {
	if abs32(dy) > abs32(dx) {
		return dy, 0
	}
	return dx, 0
}

func abs32(f float32) float32 {
	if f < 0 {
		return -f
	}
	return f
}

func (s *wheelScroll) Scrolled(e *fyne.ScrollEvent) {
	turned := *e
	turned.Scrolled.DX, turned.Scrolled.DY = sideways(e.Scrolled.DX, e.Scrolled.DY)
	s.Scroll.Scrolled(&turned)
}

func (s *wheelScroll) CanScroll(dx, dy float32) bool {
	return s.Scroll.CanScroll(sideways(dx, dy))
}

// flexEdgeCue is a chevron at one edge of the groups: shown while
// more of the tab scrolls beyond that edge, it scrolls a page that
// way. The tab flexes first (ribbon_flex.go); what still does not
// fit is the least important, later, grouped in More — and this cue
// says there is more, instead of the groups just ending.
func flexEdgeCue(r *ribbonBar, dir float32) *widget.Button {
	icon := theme.NavigateNextIcon()
	if dir < 0 {
		icon = theme.NavigateBackIcon()
	}
	b := widget.NewButtonWithIcon("", icon, func() {
		page := r.groups.Size().Width * 0.8
		maxOff := max(r.groupBox.MinSize().Width-r.groups.Size().Width, 0)
		r.groups.Offset.X = min(max(r.groups.Offset.X+dir*page, 0), maxOff)
		r.groups.Refresh()
		r.flexCues()
	})
	b.Importance = widget.LowImportance
	fyne.SetAccessibleLabel(b, T("More"))
	b.Hide()
	return b
}

// flexCues shows each edge cue while the groups scroll beyond it.
func (r *ribbonBar) flexCues() {
	if r.flexCueL == nil {
		return
	}
	content, view := r.groupBox.MinSize().Width, r.groups.Size().Width
	setVisible(r.flexCueL, r.groups.Offset.X > 1)
	setVisible(r.flexCueR, view > 0 && r.groups.Offset.X+view < content-1)
}

// flexCueLayout lays the groups full-size with the edge cues over
// their edges, vertically centred.
type flexCueLayout struct{ r *ribbonBar }

func (l *flexCueLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return objects[0].MinSize()
}

func (l *flexCueLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(size)
	for i, cue := range objects[1:] {
		s := cue.MinSize()
		x := float32(0)
		if i == 1 {
			x = size.Width - s.Width
		}
		cue.Move(fyne.NewPos(x, (size.Height-s.Height)/2))
		cue.Resize(s)
	}
	l.r.flexCues()
}
