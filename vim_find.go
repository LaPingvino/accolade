// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// f t F T and a character: on the line, to the character's next place
// (f), to just before it (t), back (F T); with a count, its nth place;
// ; and , the last again, the same way and back the other way. After d
// c y they are motions (dfa deletes through the a, ct. changes up to the
// full stop); in visual mode they extend the selection. Helix: f t F T
// select from the cursor to there (in select mode the selection grows);
// its ; and , are its own.

// findKind reports whether r is one of f t F T.
func findKind(r rune) bool { return strings.ContainsRune("ftFT", r) }

// findTarget is where k (f t F T) to ch goes from c in t, n times, on
// c's line; again (; ,): t and T step over the character beside them.
func findTarget(t []rune, c int, k, ch rune, n int, again bool) (int, bool) {
	s, e := lineBounds(t, c)
	back := k == 'F' || k == 'T'
	i := c + 1
	if back {
		i = c - 1
	}
	if again && k == 't' {
		i++
	}
	if again && k == 'T' {
		i--
	}
	for ; i >= s && i < e; i += map[bool]int{false: 1, true: -1}[back] {
		if t[i] != ch {
			continue
		}
		if n--; n > 0 {
			continue
		}
		switch k {
		case 't':
			return i - 1, true
		case 'T':
			return i + 1, true
		}
		return i, true
	}
	return c, false
}

// findChar does k (f t F T) to ch: a motion, an operator's (d c y
// pending), the visual cursor's, or helix's selection. again: ; or ,.
func (v *vim) findChar(k, ch rune, again bool) {
	if !again {
		v.lastFind = [2]rune{k, ch}
	}
	n := v.times()
	op := v.op
	v.op = 0
	t := []rune(v.e.Text())
	c := v.e.CursorOffset()
	helix := v.helix != nil && v.helix()
	bf := v.e.Buffer()
	switch {
	case helix: // from the selection's head, its last character
		if from, to := bf.Selection(); bf.HasSelection() && c == to && to > from {
			c = to - 1
		}
	case v.visual():
		c = v.vcur
	}
	to, ok := findTarget(t, c, k, ch, n, again)
	if !ok {
		v.say(T("No %s further on this line", string(ch)))
		return
	}
	forward := k == 'f' || k == 't'
	switch {
	case helix:
		anchor, end := c, to+1
		if !forward {
			anchor, end = c+1, to
		}
		if v.mode == vimVisual { // select mode: the selection grows
			anchor = v.anchor
		}
		v.e.Navigate(func(b *buffer.Buffer) { b.Select(anchor, end) })
		v.helixUnit = [3]int{0, 0, 0}
	case op == 'd' || op == 'c' || op == 'y' || isCaseOp(op):
		from, end := c, to+1 // forward: through the character (f), or the one before it (t)
		if !forward {
			from, end = to, c
		}
		v.apply(op, t, from, end, false)
	case op != 0: // m: no move by characters
	case v.visual():
		v.vcur = to
		v.select_()
	default:
		v.e.Navigate(func(b *buffer.Buffer) { b.SetCursor(to, false) })
	}
}

// findAgain is ; (back: ,): the last f t F T again.
func (v *vim) findAgain(back bool) {
	k, ch := v.lastFind[0], v.lastFind[1]
	if k == 0 {
		v.times()
		v.op = 0
		v.say(T("No f t F T yet for ; and , to repeat"))
		return
	}
	if back {
		k = map[rune]rune{'f': 'F', 'F': 'f', 't': 'T', 'T': 't'}[k]
	}
	v.findChar(k, ch, true)
}
