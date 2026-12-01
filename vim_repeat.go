// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strconv"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// Vim's . (repeat): the last change again, at the cursor. A change is a
// command typed in normal mode that changed the text or went on to
// insert mode: its keys (x, 3dd, dad, cic, r a character …) and, if it
// went on to insert, the text typed there before Esc. So cic then a name
// renames a cue, and . renames the next one too (the extension kept);
// dad deletes a speech, . the next. A count before . takes the place of
// the change's. One undo step, as the change was.
//
// Not a change: motions, yanks, u and Ctrl+R, the command line and the
// search, folds, and what is done in visual mode (. after a visual change
// is not there). The text typed is what stands between where insert mode
// began and where the cursor is at Esc; moved away from there with the
// arrows, there is no telling, and . has nothing to repeat.

// dotState is the repeat's: the keys of the command being typed, the
// last change's, and the insert being typed after a change.
type dotState struct {
	keys      []rune // the command being typed, from its first key
	rev       uint64 // the text's revision when it began
	visual    bool   // it began in visual mode
	last      []rune // the last change's keys (nil: none yet)
	lastText  string // what it typed in insert mode
	ins       *dotInsert
	replaying bool
}

// dotInsert is an insert after a change, being typed: the change's keys,
// whether they changed the text themselves, and the text and cursor when
// insert mode began.
type dotInsert struct {
	keys    []rune
	changed bool
	before  []rune
	at      int
}

// idle reports whether no key waits for another (a command is complete).
func (v *vim) idle() bool {
	return v.count == 0 && v.op == 0 && !v.g && !v.z && !v.replace && v.bracket == 0 && v.obj == 0 && !v.match && v.find == 0
}

// dotKey notes r, typed in normal or visual mode, for the repeat; done
// is to be called once r has been handled.
func (v *vim) dotKey(r rune) (done func()) {
	d := &v.dot
	if d.replaying || v.helix != nil && v.helix() {
		return func() {}
	}
	if v.idle() {
		d.keys = d.keys[:0]
		d.rev = v.e.Buffer().Rev()
		d.visual = v.visual()
		d.ins = nil
	}
	d.keys = append(d.keys, r)
	return v.dotDone
}

// dotDone keeps the command just typed as the last change, if it is one.
func (v *vim) dotDone() {
	d := &v.dot
	if !v.idle() || d.visual || len(d.keys) == 0 {
		return // the command goes on, or no change of normal mode's
	}
	cmd := d.keys
	for len(cmd) > 1 && cmd[0] >= '0' && cmd[0] <= '9' {
		cmd = cmd[1:]
	}
	if len(cmd) == 1 && (cmd[0] == '.' || cmd[0] == 'u') { // the repeat itself, undo (ct. and ru are changes)
		return
	}
	changed := v.e.Buffer().Rev() != d.rev
	switch {
	case v.mode == vimInsert: // the text typed comes at Esc
		d.ins = &dotInsert{keys: slices.Clone(d.keys), changed: changed, before: v.e.Buffer().Runes(), at: v.e.CursorOffset()}
	case changed && !v.visual():
		d.last, d.lastText = slices.Clone(d.keys), ""
	}
}

// dotEsc ends an insert after a change (Esc): the change and what was
// typed are the last change now.
func (v *vim) dotEsc() {
	d := &v.dot
	in := d.ins
	d.ins = nil
	if in == nil || d.replaying {
		return
	}
	now := v.e.Buffer().Runes()
	c := v.e.CursorOffset()
	grew := len(now) - len(in.before)
	ok := grew >= 0 && c-in.at == grew && in.at <= len(in.before) &&
		slices.Equal(now[:in.at], in.before[:in.at]) && slices.Equal(now[c:], in.before[in.at:])
	switch {
	case !ok: // moved away while typing: no telling what was typed
		d.last, d.lastText = nil, ""
	case in.changed || grew > 0:
		d.last, d.lastText = in.keys, string(now[in.at:c])
	}
}

// repeat is . with count n (0: none): the last change again, one undo
// step.
func (v *vim) repeat(n int) {
	d := &v.dot
	if d.last == nil {
		v.say(T("Nothing to repeat yet: . repeats the last change (x, dd, dad, cic and a name …)"))
		return
	}
	keys := d.last
	if n > 0 { // the count given takes the place of the change's
		i := 0
		for i < len(keys) && keys[i] >= '0' && keys[i] <= '9' {
			i++
		}
		keys = append([]rune(strconv.Itoa(n)), keys[i:]...)
	}
	d.replaying = true
	defer func() { d.replaying = false }()
	b := v.e.Buffer()
	b.Group(func() {
		for _, r := range keys {
			v.rune(r)
		}
		if v.mode == vimInsert {
			if d.lastText != "" {
				text := d.lastText
				v.edit(func(b *buffer.Buffer, _ []rune, c int) {
					b.Replace(c, c, text)
					b.SetCursor(c+len([]rune(text)), false)
				})
			}
			v.key(&fyne.KeyEvent{Name: fyne.KeyEscape})
		}
	})
}
