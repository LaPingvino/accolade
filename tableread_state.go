// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
)

// The Table Read's state in either front end (docs/TUI.md): the script
// as read for it, what is picked, the scene shown and the line read, and
// how it reads (narrator, storyboard, tints). The window draws it large
// on dark (tableread_view.go); the terminal steps through it as text,
// scene by scene (tui_tableread.go).

// trState is what the Table Read reads and where it is.
type trState struct {
	text   string // the script as read last
	script *trScript
	tags   *trTags
	pick   trPick
	order  []int // the scenes picked
	scene  int   // the scene shown (-1: none)
	// the line shown as the one being read (-1: none): a follower's
	// leader's line, or one tapped
	line                   int
	narrator, boards, tint bool
	beside                 bool // the frames beside the lines (else between)
	framesOnly             bool // the frames big, the reading lines hidden
}

// newTRState is a Table Read about to read: narrator and tints on, all
// the scenes picked.
func newTRState() trState {
	return trState{scene: -1, line: -1, narrator: true, tint: true, pick: trPick{To: -1}}
}

// readAs takes script, read from text, and its tags: the pick kept as
// far as the script still has it, the scene shown too.
func (v *trState) readAs(text string, script *trScript, tags *trTags) {
	v.text, v.script, v.tags = text, script, tags
	if v.pick.To >= len(v.script.Scenes) {
		v.pick.To = -1
	}
	v.order = v.script.picked(v.pick, v.tags)
	if v.scene >= len(v.script.Scenes) {
		v.scene = len(v.script.Scenes) - 1
	}
	if v.scene < 0 && len(v.order) > 0 {
		v.scene = v.order[0]
	}
}

// pickAgain follows a new pick: the scene shown stays if it is picked,
// else the first picked.
func (v *trState) pickAgain() {
	v.order = v.script.picked(v.pick, v.tags)
	if !slices.Contains(v.order, v.scene) {
		v.scene = -1
		if len(v.order) > 0 {
			v.scene = v.order[0]
		}
		v.line = -1
	}
}

// startAtLine makes the scene line is in the one shown.
func (v *trState) startAtLine(line int) {
	if sc := v.script.sceneAtLine(line); sc >= 0 {
		v.scene = sc
	}
}

// stepBy goes to the next (1) or the previous (-1) scene picked; if
// there is none that way, it says so.
func (v *trState) stepBy(by int) (bool, string) {
	if v.script == nil || len(v.order) == 0 {
		return false, ""
	}
	at := -1
	for i, sc := range v.order {
		if by > 0 && sc > v.scene || by < 0 && sc < v.scene {
			if by > 0 {
				at = i
				break
			}
			at = i
		}
	}
	if at < 0 {
		if by > 0 {
			return false, T("The last scene picked")
		}
		return false, T("The first scene picked")
	}
	v.scene, v.line = v.order[at], -1
	return true, ""
}

// lineNow is the script line the view is at: the line read, else the
// scene's heading (-1: none).
func (v *trState) lineNow() int {
	if v.line >= 0 {
		return v.line
	}
	if v.script != nil && v.scene >= 0 && v.scene < len(v.script.Scenes) {
		return v.script.Scenes[v.scene].Line
	}
	return -1
}

// position is where the view is, as its title says: "Scene 3 · 2 of 5 picked".
func (v *trState) position() string {
	if v.script == nil || v.scene < 0 {
		return T("Nothing picked")
	}
	sc := v.script.Scenes[v.scene]
	where := T("Opening")
	if sc.Heading != "" {
		where = T("Scene %s · %s", sc.Number, sc.Heading)
	}
	if i := slices.Index(v.order, v.scene); i >= 0 {
		return T("%s  (%d of %d)", where, i+1, len(v.order))
	}
	return T("%s  (not in the pick)", where)
}

// estimateSaid is the scene's and the pick's length.
func (v *trState) estimateSaid() string {
	if v.script == nil || v.scene < 0 {
		return ""
	}
	sc := v.script.Scenes[v.scene]
	secs, byBoards := sc.secs()
	s := T("This scene %s", trEstimate(sc.Rows, secs))
	if byBoards {
		s += T(" by its boards")
	}
	if len(v.order) > 1 {
		s += T(" · picked %s, %s", TN(len(v.order), "%d scene", "%d scenes"), trEstimate(v.script.rowsOf(v.order)))
	}
	return s
}

// sceneShown are the lines of the scene shown, as read (none: no scene
// picked).
func (v *trState) sceneShown() []trLine {
	if v.script == nil || v.scene < 0 || v.scene >= len(v.script.Scenes) {
		return nil
	}
	return v.script.Scenes[v.scene].Lines
}
