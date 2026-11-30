// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"reflect"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// The interface's language switched without a restart (Joop, 2026-11-30:
// "most people can't easily find the language option back, and that's
// easy to correct if you stay in place"). Preferences' language changed,
// every window is rebuilt in it where it stands: the ribbon or the menus,
// the header, the find bar, the middle's and the dock's tabs through the
// paths a role or look change takes (applyLook, roleChanged, relayout);
// the panes built once (Outline, Notes, Characters, Cards, Production,
// Help, the Stripboard, the Table Read …) are dropped and made again at
// their next need, which is at once for those in sight. What the writer
// has stays: the editor (its text, undo history, cursor and scroll), the
// documents, the panes open and the middle tab in front. The Source pane
// keeps what it has worked out of the source (its links, its base), so it
// is kept and its words and its direction turned (retranslate).
// Preferences stays open on the Language section, the language's list in
// the keyboard's hands as it was. Fyne's own file dialogs may keep the
// system's language where Fyne reads it only at its start.

// switchLanguage makes tag the interface's language and rebuilds the
// windows and Preferences in it.
func (app *Application) switchLanguage(tag string) {
	if tag == uiLanguage() {
		return
	}
	old := shownStrings()
	wasRTL := rtl()
	for _, w := range app.windows {
		if w.dock != nil {
			w.dock.keepSizes() // the panes' width read in the direction it was made in,
			w.sideSplit = nil  // not again in the other
		}
	}
	setUILanguage(tag)
	flipped := wasRTL != rtl()
	middleViews = makeMiddleViews() // their titles, in the language now
	for _, w := range app.windows {
		w.languageChanged(old, flipped)
	}
	if deskApp, ok := app.fyneApp.(desktop.App); ok && !inBrowser {
		deskApp.SetSystemTrayMenu(app.createSystemTrayMenu())
	}
	for _, e := range app.tomlEditors {
		if e.win != nil {
			retranslate(e.win.Content(), old, flipped)
		}
	}
	if pd := app.prefs; pd != nil {
		pd.rebuild()
	}
}

// shownStrings is the way back from what the interface shows now to its
// English: the language's strings and the options shown (fromUI's).
func shownStrings() map[string]string {
	i18n.RLock()
	defer i18n.RUnlock()
	out := make(map[string]string, len(i18n.back)+len(i18n.listed))
	for k, v := range i18n.back {
		out[k] = v
	}
	for k, v := range i18n.listed {
		out[k] = v
	}
	return out
}

// languageChanged rebuilds the window's interface in the language now
// (old: the way back from the language before to English; flipped: the
// direction changed with it).
func (w *MainWindow) languageChanged(old map[string]string, flipped bool) {
	if w.fyneWindow == nil || w.textEditor == nil {
		return
	}
	c := w.fyneWindow.Canvas()
	editorFocused := c.Focused() == fyne.Focusable(w.textEditor)
	if p := w.palette; p != nil && p.pop != nil && p.pop.Visible() {
		p.close()
	}
	if r := w.ribbon; r != nil {
		r.leaveKeyTips(false)
	}

	// the header: the toolbar's rows and the find bar, made again (the
	// find bar with what it had)
	w.headerBar = NewHeaderBar(w)
	sb := NewSearchBar(w)
	if before := w.searchBar; before != nil {
		sb.SetSearchText(before.GetSearchText())
		sb.SetReplaceText(before.GetReplaceText())
		sb.caseSensitiveCheck.SetChecked(before.caseSensitiveCheck.Checked)
		sb.wholeWordCheck.SetChecked(before.wholeWordCheck.Checked)
		sb.regexCheck.SetChecked(before.regexCheck.Checked)
		if before.IsVisible() {
			sb.Show()
			sb.SetReplaceMode(before.replaceMode)
		}
	}
	w.searchBar = sb
	w.headerArea.Objects = []fyne.CanvasObject{w.headerBar.container, widget.NewSeparator()}
	w.toolbarContainer.Objects = []fyne.CanvasObject{w.headerArea, w.searchBar.container}
	if r := w.ribbon; r != nil { // the ribbon, on the tab it was on
		nr := newRibbon(w)
		nr.selected, nr.picked, nr.stage, nr.beforeContext = r.selected, r.picked, r.stage, r.beforeContext
		w.ribbon = nr
	}

	// the panes made once: made again at their next need
	help := ""
	if w.help != nil {
		help = w.help.page.Slug
	}
	if v := w.tableRead; v != nil && v.win == nil {
		v.stopFollow()
		w.tableRead = nil
	}
	w.outline, w.notes, w.charsPane, w.cardsDock, w.cards = nil, nil, nil, nil, nil
	w.production, w.help, w.references, w.changesPanel = nil, nil, nil, nil
	w.stripboard, w.strip = nil, nil

	// what is kept: its words and its direction turned
	kept := []fyne.CanvasObject{w.statusBar, w.bottom, w.exBar}
	if w.source != nil {
		kept = append(kept, w.source.box)
	}
	if w.compare != nil {
		kept = append(kept, w.compare.box)
	}
	if w.pages != nil {
		kept = append(kept, w.pages)
	}
	if w.previewPane != nil {
		kept = append(kept, w.previewPane.box)
	}
	if v := w.tableRead; v != nil && v.win != nil {
		kept = append(kept, v.win.Content())
	}
	for _, d := range w.mid.docs {
		if d != nil && d.view != nil {
			kept = append(kept, d.view)
		}
	}
	for _, o := range kept {
		retranslate(o, old, flipped)
	}
	if w.statsLabel != nil {
		w.statsLabel.Alignment = alignEnd()
	}

	// made again for the language: the title, the status, the commands
	w.titleOf, w.statusOf, w.commandsOf = docKey{}, docKey{}, docKey{}
	w.applySettings() // the look: the ribbon or the header's rows in their place
	w.roleChanged(false)
	if help != "" {
		w.helpPane().open(help, "")
	}
	slots := []int{dockTop, dockBottom}
	if w.narrow {
		slots = []int{dockSheet}
	}
	for _, slot := range slots {
		w.dock.refreshFront(slot) // the panes in sight read what they show
	}
	if id := w.mid.shown; id != "" {
		if p := w.dock.pane(id); p != nil && p.shown != nil && w.mid.docs[id] == nil {
			p.shown(w)
		} else if v := middleView(id); v != nil && v.shown != nil {
			v.shown(w)
		}
	}
	w.updateTitle()
	w.updateCurrentElement()
	w.updateStatusBar()
	w.headerArea.Refresh() // its new rows laid out, at the size it had
	w.relayoutTop()
	if editorFocused {
		c.Focus(w.textEditor)
	}
}

// retranslate turns what o shows from the language before (old: back to
// English) into the language now: labels, buttons, checks, a list's
// options and a field's placeholder, the strings the interface made
// (the script's own text is no interface string: it stays). flipped: the
// direction changed, the rows made by hbox, border and rtlLayout
// mirrored the other way.
func retranslate(o fyne.CanvasObject, old map[string]string, flipped bool) {
	if o == nil {
		return
	}
	if v := reflect.ValueOf(o); v.Kind() == reflect.Pointer && v.IsNil() {
		return // a part not made yet (the ex line)
	}
	again := func(s string) (string, bool) {
		if en, ok := old[s]; ok {
			return T(en), true
		}
		if s != "" && T(s) != s { // shown in English (the language before had no word for it)
			return T(s), true
		}
		return s, false
	}
	switch v := o.(type) {
	case *bidiLabel:
		if s, ok := again(v.Text); ok {
			v.SetText(s)
		}
		if flipped {
			v.Refresh()
		}
		return
	case *widget.Label:
		if s, ok := again(v.Text); ok {
			v.SetText(s)
		}
		return
	case *widget.Button:
		if s, ok := again(v.Text); ok {
			v.SetText(s)
		}
		return
	case *widget.Check:
		if s, ok := again(v.Text); ok {
			v.Text = s
			v.Refresh()
		}
		return
	case *widget.Select:
		opts := make([]string, len(v.Options))
		changed := false
		for i, s := range v.Options {
			opts[i], _ = again(s)
			changed = changed || opts[i] != s
		}
		if changed {
			sel := v.SelectedIndex()
			on := v.OnChanged
			v.OnChanged = nil
			v.SetOptions(trAll(englishOf(v.Options, old)))
			if sel >= 0 {
				v.SetSelectedIndex(sel)
			}
			v.OnChanged = on
		}
		if s, ok := again(v.PlaceHolder); ok {
			v.PlaceHolder = s
			v.Refresh()
		}
		return
	case *widget.Entry:
		if s, ok := again(v.PlaceHolder); ok {
			v.SetPlaceHolder(s)
		}
		return
	case *container.Scroll:
		retranslate(v.Content, old, flipped)
		return
	case *container.Split:
		retranslate(v.Leading, old, flipped)
		retranslate(v.Trailing, old, flipped)
		if flipped && v.Horizontal {
			v.Leading, v.Trailing = v.Trailing, v.Leading
			v.SetOffset(1 - v.Offset)
		}
		return
	case *container.ThemeOverride:
		retranslate(v.Content, old, flipped)
		return
	case *fyne.Container:
		if flipped {
			mirrorContainer(v)
		}
		for _, c := range v.Objects {
			retranslate(c, old, flipped)
		}
		v.Refresh()
		return
	}
}

// englishOf is each option's English, as old has it.
func englishOf(options []string, old map[string]string) []string {
	out := make([]string, len(options))
	for i, s := range options {
		out[i] = s
		if en, ok := old[s]; ok {
			out[i] = en
		}
	}
	return out
}

// mirrorContainer turns a row's direction: the mirroring taken away from
// one hbox, border or rtlLayout made in a right-to-left interface, or put
// on one made in a left-to-right one.
func mirrorContainer(c *fyne.Container) {
	switch l := c.Layout.(type) {
	case mirrorLayout:
		if !rtl() {
			c.Layout = l.inner
		}
	default:
		if rtl() && mirrorable(c.Layout) {
			c.Layout = mirrorLayout{c.Layout}
		}
	}
}

// mirrorable reports whether a layout places things side by side (and so
// has a direction): a row, a border's sides, a grid's columns.
func mirrorable(l fyne.Layout) bool {
	if l == nil {
		return false
	}
	if _, ok := l.(*statusRow); ok {
		return true
	}
	for _, x := range []fyne.Layout{layout.NewHBoxLayout(), layout.NewBorderLayout(nil, nil, nil, nil), layout.NewGridLayout(2), layout.NewRowWrapLayout()} {
		if reflect.TypeOf(x) == reflect.TypeOf(l) {
			return true
		}
	}
	return false
}

// rebuild makes Preferences again in the language now, on the section it
// shows, the language's list taking the keyboard (the list it was in).
func (pd *PreferencesDialog) rebuild() {
	pd.flush()
	section := pd.current
	if section < 0 {
		section = pd.shown
	}
	if id := pd.sectionByID("language"); id >= 0 && pd.focusedOnLanguage() {
		section = id
	}
	pd.current = section
	content := pd.build()
	if pd.dlg != nil {
		pd.dlg.Hide()
		pd.dlg = dialog.NewCustomWithoutButtons(T("Preferences"), content, pd.parent)
		pd.dlg.Resize(fitDialog(pd.parent, prefsWidth, prefsHeight))
		pd.dlg.Show()
		return
	}
	pd.win.SetTitle(T("Preferences"))
	pd.win.SetContent(content)
	pd.win.Canvas().Focus(pd.uiLangSelect)
}

// focusedOnLanguage reports whether the language is what was changed: its
// list has the keyboard, or its section is shown.
func (pd *PreferencesDialog) focusedOnLanguage() bool {
	if pd.win != nil && pd.win.Canvas().Focused() == fyne.Focusable(pd.uiLangSelect) {
		return true
	}
	i := pd.sectionByID("language")
	return pd.current == i || pd.current < 0
}
