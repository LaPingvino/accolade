// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"strings"
)

// The Table Read in the terminal (docs/TUI.md): the window's state
// (tableread_state.go) stepped through scene by scene as text, no audio:
// the heading, the narrator's mark where the narration starts, each cue
// with its speech under it, the transitions to the right. Pick chooses
// the scenes (a range, a character's, a tag's) as the window's panel
// does; Enter on a line goes there in the script.

// trWrap is the width the Table Read's lines wrap at.
const trWrap = tuiWrap - 8

// tuiTableReadRuns are the Table Read's commands in the terminal.
func tuiTableReadRuns() map[string]func(t *tuiSession, arg string) error {
	open := func(do func(t *tuiSession, v *trState)) func(t *tuiSession, _ string) error {
		return func(t *tuiSession, _ string) error {
			if t.tableRead == nil {
				return errors.New(T("The Table Read is not open: View > Table Read"))
			}
			do(t, t.tableRead)
			t.showTableRead()
			return nil
		}
	}
	return map[string]func(t *tuiSession, arg string) error{
		"view.tableRead": func(t *tuiSession, _ string) error {
			if t.markdown {
				return errors.New(T("The Table Read reads a screenplay"))
			}
			fresh := t.tableRead == nil
			t.readTable()
			if fresh {
				line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
				t.tableRead.startAtLine(line)
			}
			t.showTableRead()
			return nil
		},
		"tableread.next":       open(func(t *tuiSession, v *trState) { t.trStep(1) }),
		"tableread.previous":   open(func(t *tuiSession, v *trState) { t.trStep(-1) }),
		"tableread.pick":       func(t *tuiSession, _ string) error { return t.askTablePick() },
		"tableread.narrator":   open(func(_ *tuiSession, v *trState) { v.narrator = !v.narrator }),
		"tableread.storyboard": open(func(_ *tuiSession, v *trState) { v.boards = !v.boards }),
		"tableread.beside":     open(func(_ *tuiSession, v *trState) { v.beside = !v.beside; v.boards = v.boards || v.beside }),
		"tableread.tints":      open(func(_ *tuiSession, v *trState) { v.tint = !v.tint }),
		"tableread.close": func(t *tuiSession, _ string) error {
			t.tableRead = nil
			if t.list != nil && t.list.tableRead {
				t.list = nil
			}
			return nil
		},
	}
}

// readTable reads the script for the Table Read anew, if it changed.
func (t *tuiSession) readTable() {
	if t.tableRead == nil {
		v := newTRState()
		t.tableRead = &v
	}
	v, text := t.tableRead, t.ed.Text()
	if v.script != nil && sameString(text, v.text) {
		return
	}
	script := readTableWith(text, t.sceneStarts(), t.dialect(), nil, nil)
	v.readAs(text, script, tableReadTagsIn(script, t, !t.markdown))
}

// trStep goes to the next (1) or previous (-1) scene picked.
func (t *tuiSession) trStep(by int) {
	if moved, said := t.tableRead.stepBy(by); !moved && said != "" {
		t.setStatus(said)
	}
}

// showTableRead shows the scene the Table Read is at, as text.
func (t *tuiSession) showTableRead() {
	t.readTable()
	v := t.tableRead
	l := &tuiList{title: cmd("view.tableRead").labelIn(t.cmdEnv()) + " · " + v.position(), tableRead: true,
		keys: T("→ or Space: next scene · ←: previous · p: pick · n: narrator · t: tints · Enter: to the script · Escape: close")}
	row := func(text string, line int) {
		var act func()
		if line >= 0 {
			act = func() {
				t.goToLine(line)
				t.setStatus(T("In the script: line %d (the Table Read stays open: View > Table Read)", line+1))
			}
		}
		l.rows = append(l.rows, tuiRow{text: text, act: act})
	}
	if say := v.estimateSaid(); say != "" {
		row(say, -1)
	}
	lines := v.sceneShown()
	if lines == nil {
		row(T("No scene is picked: Pick chooses which are read."), -1)
	}
	for _, ln := range lines {
		if ln.Kind == trFrame && !v.boards {
			continue
		}
		if len(l.rows) > 0 && (ln.Kind == trCue || ln.NarratorStart && v.narrator || ln.Kind == trHeading) {
			row("", -1)
		}
		if ln.Narrator && v.narrator && ln.NarratorStart {
			row(v.script.Narrator, -1)
		}
		for _, r := range trTextRows(ln, v) {
			row(r, ln.Line)
		}
	}
	l.more = func(k tuiKey, _ int) bool {
		switch {
		case k.name == "Right" || k.r == ' ' && !k.ctrl:
			t.trStep(1)
		case k.name == "Left":
			t.trStep(-1)
		case k.r == 'p' && !k.ctrl && !k.alt:
			if err := t.askTablePick(); err != nil {
				t.setStatus(err.Error())
			}
			return true
		case k.r == 'n' && !k.ctrl && !k.alt:
			v.narrator = !v.narrator
		case k.r == 't' && !k.ctrl && !k.alt:
			v.tint = !v.tint
		default:
			return false
		}
		t.showTableRead()
		return true
	}
	t.showList(l)
}

// trTextRows are a Table Read line's rows as the terminal shows it: the
// heading in capitals, a cue indented with its speaker's tint mark (a
// letter, as no colour may be there), its speech under it, a
// transition to the right.
func trTextRows(ln trLine, v *trState) []string {
	tint := ""
	if v.tint && ln.Speaker != "" {
		if i := v.script.tintOf(ln.Speaker); i >= 0 {
			tint = string(rune('A'+i)) + " "
		}
	}
	indent := func(n int, s string) []string {
		var out []string
		for _, r := range wrapRows(s, trWrap-n) {
			out = append(out, strings.Repeat(" ", n)+r)
		}
		return out
	}
	switch ln.Kind {
	case trHeading:
		return []string{strings.ToUpper(ln.Text)}
	case trCue:
		return []string{"    " + tint + ln.Text}
	case trParen:
		return indent(8, ln.Text)
	case trSpeech, trLyric:
		return indent(6, ln.Text)
	case trTransition:
		return []string{strings.Repeat(" ", max(trWrap-len([]rune(ln.Text)), 0)) + ln.Text}
	case trFrame:
		return []string{"  [" + T("Storyboard") + "] " + ln.Text}
	}
	return indent(0, ln.Text)
}

// askTablePick asks what the Table Read reads: from which scene to which,
// a character's scenes, a tag's (the window's panel).
func (t *tuiSession) askTablePick() error {
	if t.markdown {
		return errors.New(T("The Table Read reads a screenplay"))
	}
	t.readTable()
	v := t.tableRead
	s := v.script
	if len(s.Scenes) == 0 {
		return errors.New(T("No scene is picked: Pick chooses which are read."))
	}
	var scenes []string
	for _, sc := range s.Scenes {
		scenes = append(scenes, trSceneLabel(sc))
	}
	to := v.pick.To
	if to < 0 || to >= len(s.Scenes) {
		to = len(s.Scenes) - 1
	}
	cast := []string{T("Everyone")}
	chosen := 0
	for i, k := range s.Cast {
		cast = append(cast, s.Names[k])
		if k == v.pick.Character {
			chosen = i + 1
		}
	}
	tags := []string{T("All")}
	tagAt := 0
	for i, k := range v.tags.keys {
		tags = append(tags, v.tags.labels[k])
		if k == v.pick.Tag {
			tagAt = i + 1
		}
	}
	askerOf(t).askForm(askForm{title: T("Pick What Is Read"), ok: T("Pick"), fields: []askField{
		{label: T("From"), kind: askChoice, choices: scenes, chosen: max(v.pick.From, 0)},
		{label: T("To"), kind: askChoice, choices: scenes, chosen: to},
		{label: T("Character"), kind: askChoice, choices: cast, chosen: chosen},
		{label: T("Tag"), kind: askChoice, choices: tags, chosen: tagAt},
	}}, func(fs []askField) {
		p := trPick{From: max(fs[0].chosen, 0), To: max(fs[1].chosen, fs[0].chosen)}
		if c := fs[2].chosen; c > 0 {
			p.Character = s.Cast[c-1]
		}
		if g := fs[3].chosen; g > 0 {
			p.Tag = v.tags.keys[g-1]
		}
		v.pick = p
		v.pickAgain()
		t.showTableRead()
	})
	return nil
}
