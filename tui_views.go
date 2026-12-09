// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/LaPingvino/accolade/internal/structure"
)

// The window's views as the terminal shows them: from the same data, as
// lists to read and act on (docs/TUI.md).

// showCards lists the sections and scenes as the cards and the outline
// show them (View > Outline, View > Cards): each with its synopsis, the
// beats standing in it and, in a screenplay, its breakdown's tags. Enter
// goes to one; Alt+Up and Alt+Down move it past the one before or after,
// Alt+Left and Alt+Right promote and demote it, by the structural moves
// (the extras with them, one undo step each).
func (t *tuiSession) showCards(title string) {
	items := t.outline()
	tags := map[int][]string{} // a scene's tags, by its place among the scenes
	if !t.markdown {
		_, _, ps := t.breakdownFound(t.ed.Text())
		for _, p := range ps {
			if !p.Lost && p.Scene >= 0 {
				tags[p.Scene] = append(tags[p.Scene], p.Element.Category+": "+p.Words)
			}
		}
	}
	l := &tuiList{title: title, keys: T("Enter: go there · Alt+Up/Down: move it · Alt+Left/Right: promote, demote · Escape: close"),
		hints: []tuiKeyHint{{key: "Alt+↑↓", label: cmd("structure.up").labelIn(t.cmdEnv())}, {key: "Alt+←→", label: cmd("structure.promote").labelIn(t.cmdEnv())}}}
	cur, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	lineOf := map[int]int{} // a row's item's line (-1: a row under it)
	scene := 0
	for _, it := range items {
		indent := strings.Repeat("  ", max(it.Level-1, 0))
		text := indent + it.Text
		if it.Scene {
			scene++
			text = indent + strconv.Itoa(scene) + ". " + it.Text
		}
		if it.Color != "" {
			text += " [" + it.Color + "]"
		}
		line := it.Line
		if line <= cur {
			l.at = len(l.rows)
		}
		lineOf[len(l.rows)] = line
		l.rows = append(l.rows, tuiRow{text: text, act: func() { t.goToLine(line) }})
		under := indent + "    "
		if it.Synopsis != "" {
			l.rows = append(l.rows, tuiRow{text: under + "= " + it.Synopsis})
		}
		for _, b := range it.Loose {
			l.rows = append(l.rows, tuiRow{text: under + "· " + b.Text})
		}
		if it.Scene {
			if ts := tags[scene-1]; len(ts) > 0 {
				slices.Sort(ts)
				l.rows = append(l.rows, tuiRow{text: under + T("Tags") + ": " + strings.Join(slices.Compact(ts), "; ")})
			}
		}
	}
	var heads [][2]int // each item's row and line, in order
	for row := range l.rows {
		if line, ok := lineOf[row]; ok {
			heads = append(heads, [2]int{row, line})
		}
	}
	l.here = func() []int { // the item the cursor is in: the last starting before it
		line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
		at := -1
		for _, h := range heads {
			if h[1] <= line {
				at = h[0]
			}
		}
		if at < 0 {
			return nil
		}
		return []int{at}
	}
	moves := map[string]structure.Op{"Up": structure.MoveUp, "Down": structure.MoveDown, "Left": structure.Promote, "Right": structure.Demote}
	l.more = func(k tuiKey, row int) bool {
		op, ok := moves[k.name]
		if !k.alt || !ok {
			return false
		}
		for row >= 0 { // a row under an item: the item's
			if _, ok := lineOf[row]; ok {
				break
			}
			row--
		}
		if row < 0 {
			return true
		}
		t.goToLine(lineOf[row])
		said := ""
		if t.markdown && (op == structure.MoveUp || op == structure.MoveDown) {
			t.structStep(map[bool]int{true: -1, false: 1}[op == structure.MoveUp], op)
		} else {
			structDoIn(t, op)
		}
		said = t.status
		t.showCards(title) // again, on where it went
		t.setStatus(said)
		return true
	}
	t.showList(l)
}
