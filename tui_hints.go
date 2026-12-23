// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2/driver/desktop"
)

// The hint row (Joop, 2026-12-07: "the shortcuts aren't super
// discoverable"): as nano's and htop's, a row over the bottom line with
// the few keys that matter where the keyboard is now — writing, the side
// pane, a list, the menu, a question, a part open alone. Each is a
// command's key and its label from the registry (or a list's own keys,
// given with it: tuiList.hints), never a list kept by hand; the row
// shows as many as fit, the most needed first. Preferences turns it off.
// F1 lists them all, with the terminal's help page under them.

// tuiKeyHint is a key and what it does.
type tuiKeyHint struct{ key, label string }

// keyHintsOn reports whether the hint row is shown.
func (t *tuiSession) keyHintsOn() bool {
	return t.settings == nil || t.settings.GetBoolean(tuiHintsPref)
}

// keyHints are the keys that matter now, the most needed first.
func (t *tuiSession) keyHints() []tuiKeyHint {
	env := t.cmdEnv()
	short := func(id string) string { return cmd(id).ribbonLabelIn(env) }
	help := tuiKeyHint{"F1", short("view.help")}
	switch {
	case t.line != nil:
		h := []tuiKeyHint{{"Enter", T("OK")}, {"Esc", T("Cancel")}}
		if t.line.ex || len(t.line.names) > 0 {
			h = append(h, tuiKeyHint{"Tab", T("Complete")})
		}
		return h
	case t.ribbon != nil:
		return []tuiKeyHint{{"←→", T("Choose")}, {"Enter", T("OK")}, {"↑↓", T("Tabs and buttons")}, {"abc", T("Key tips")}, {"Esc", T("Back")}, {"F9", short("view.menu")}}
	case t.menu != nil:
		return []tuiKeyHint{{"↑↓", T("Choose")}, {"Enter", T("OK")}, {"←→", T("Menus")}, {"Esc", T("Close")}}
	case t.list != nil:
		return append(listHints(t.list, T("Close")), help)
	}
	if sd := t.sideShown(); sd != nil && sd.focus {
		h := listHints(sd.list(), T("Script"))
		return append(h, tuiKeyHint{"F6", T("Script")}, tuiKeyHint{"q", T("Close")}, help)
	}
	var h []tuiKeyHint
	if t.zoom.on { // the way out first, and on (Open Alone "can kinda get you stuck")
		h = append(h, tuiKeyHint{"", t.zoomSaid()}, tuiKeyHint{t.keyOf("view.showAll"), short("view.showAll")},
			tuiKeyHint{"PgDn", short("view.nextPart")}, tuiKeyHint{"PgUp", short("view.previousPart")})
	}
	commands := tuiKeyHint{":", short("app.palette")}
	if t.editorKeys() == "standard" {
		commands.key = "Esc"
	}
	// Quit right after Help: the last to go on a narrow terminal (hints drop
	// from the end). Shown as the command line's q, which always reaches
	// Accolade: terminals take Ctrl+Q to close themselves (COSMIC's, …),
	// though it still quits where a terminal passes it on.
	quit := tuiKeyHint{commands.key + "q", T(tuiQuitCommand.label)}
	if commands.key != ":" {
		quit.key = commands.key + " q"
	}
	menus := tuiKeyHint{"F10", short("view.menu")}
	if t.ribbonLook() { // F10 the ribbon, F9 the menu bar (tui_ribbon.go)
		menus.label = T("Ribbon")
	}
	h = append(h, help, quit, menus, commands, tuiKeyHint{"F8", short("revision.next")})
	if t.side != nil && t.sideFits {
		h = append(h, tuiKeyHint{"F6", T(cmd("view.nextPane").label)})
	} else if t.sideFits {
		h = append(h, tuiKeyHint{"F6", T("Side Panes")})
	}
	if t.ribbonLook() {
		h = append(h, tuiKeyHint{"F9", short("view.menu")})
	}
	return h
}

// listHints are a list's keys: Enter where a row acts, the list's own,
// typing where it narrows the list, Escape (esc: what it does).
func listHints(l *tuiList, esc string) []tuiKeyHint {
	var h []tuiKeyHint
	if slices.ContainsFunc(l.rows, func(r tuiRow) bool { return r.act != nil }) {
		h = append(h, tuiKeyHint{"Enter", T("Open")})
	}
	h = append(h, l.hints...)
	if l.filters {
		h = append(h, tuiKeyHint{"abc", T("Type to filter")})
	}
	return append(h, tuiKeyHint{"Esc", esc})
}

// keyOf is how command id is given from the keyboard here: its F key or
// Ctrl key, vim's and helix's z key where it has one, else its ex name
// (:show-all).
func (t *tuiSession) keyOf(id string) string {
	c := cmd(id)
	if k := tuiKeyOf(c); k != "" && c.inTUI() {
		return k
	}
	for _, s := range c.keys {
		if ks, ok := s.(*desktop.CustomShortcut); ok && ks.Modifier == 0 && strings.HasPrefix(string(ks.KeyName), "F") {
			return string(ks.KeyName)
		}
	}
	if t.editorKeys() != "standard" {
		if z, ok := vimZoomKeys[id]; ok {
			return z
		}
	}
	return ":" + exNameFor(c)
}

// vimZoomKeys are the z keys vim and helix give Open Alone here
// (attachFolds).
var vimZoomKeys = map[string]string{"view.zoomIn": "zi", "view.zoomOut": "zu", "view.showAll": "zU"}

// exNameFor is the ex line's name of a registry command.
func exNameFor(c *command) string {
	for _, e := range exCommands().cmds {
		if e.id == c.id {
			return e.name
		}
	}
	return c.ex
}

// hintsText is the hint row: as many hints as fit in cols, each its key
// then its label; spans are where the keys are, to draw them marked.
func hintsText(h []tuiKeyHint, cols int, width func(string) int) (text string, keys [][2]int) {
	var b strings.Builder
	w := 0
	for _, k := range h {
		part := k.label
		if k.key != "" {
			part = k.key + " " + k.label
		}
		pw := width(part)
		if w > 0 {
			pw += 2
		}
		if w+pw > cols {
			if w == 0 { // not even one: what fits of it
				continue
			}
			break
		}
		if w > 0 {
			b.WriteString("  ")
			w += 2
		}
		if k.key != "" {
			keys = append(keys, [2]int{w, w + width(k.key)})
		}
		b.WriteString(part)
		w += width(part)
	}
	return b.String(), keys
}

// showKeys is F1: every key that matters where the keyboard is now (the
// hint row's, in full, and the Ctrl keys of the commands that run here
// while writing), then this terminal's help page; Escape goes back to
// the list open before, if one was.
func (t *tuiSession) showKeys() {
	before := t.list
	writing := t.list == nil && t.line == nil && (t.side == nil || !t.side.focus)
	hints := t.keyHints()
	t.menu, t.line, t.ribbon = nil, nil, nil
	t.showHelpPage("tui")
	if t.list == nil {
		return
	}
	l := t.list
	l.ask = true // full screen, from the pane too
	l.title = T("Keyboard Shortcuts") + " · " + l.title
	var rows []tuiRow
	for _, h := range hints {
		if h.key != "" {
			rows = append(rows, tuiRow{text: h.key + "  " + h.label})
		}
	}
	if writing {
		env := t.cmdEnv()
		var more []tuiRow
		for _, c := range commands().commands {
			if k := tuiKeyOf(c); k != "" && c.inTUI() && c.applies(env) {
				more = append(more, tuiRow{text: k + "  " + strings.TrimSuffix(c.labelIn(env), "…")})
			}
		}
		slices.SortFunc(more, func(a, b tuiRow) int { return strings.Compare(a.text, b.text) })
		rows = append(rows, more...)
		rows = append(rows, tuiRow{text: "Alt+↑↓  " + cmd("structure.up").labelIn(env)}, tuiRow{text: "Alt+←→  " + cmd("structure.promote").labelIn(env)},
			tuiRow{text: "Shift+F8  " + cmd("revision.previous").labelIn(env)})
	}
	l.rows = append(append(rows, tuiRow{}), l.rows...)
	if before != nil {
		l.esc = func() { t.list = before }
	}
}

// tuiHint is the first status line: the ways in.
func tuiHint(t *tuiSession) string {
	if t.ribbonLook() {
		if t.editorKeys() == "standard" {
			return T("F10: the ribbon · F9: the menu · F1: help · Escape: the command line (:q quits)")
		}
		return T("F10: the ribbon · F9: the menu · F1: help · : the command line (:q quits)")
	}
	if t.editorKeys() == "standard" {
		return T("F10: the menu · F1: help · Escape: the command line (:q quits)")
	}
	return T("F10: the menu · F1: help · : the command line (:q quits)")
}
