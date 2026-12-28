// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"maps"
	"slices"
	"strings"
)

// The Revision tab's items in the terminal (docs/TUI.md): the item at the
// cursor among those F8 steps through, and what is done with it, through
// the window's code (revision_items.go): Done, Restore, Dismiss, Edit,
// Keep, Take Theirs, Keep Mine; on many at once Remove Done To-dos and
// Restore Cuts in This Scene; the kinds shown; the notes meant printed;
// where dismissed findings are kept.

// tuiRevisionRuns are the Revision tab's commands in the terminal.
func tuiRevisionRuns() map[string]func(t *tuiSession, arg string) error {
	on := func(what string, do func(t *tuiSession, it openItem)) func(t *tuiSession, _ string) error {
		return func(t *tuiSession, _ string) error {
			if it, ok := t.itemHere(T(what)); ok {
				do(t, it)
			}
			return nil
		}
	}
	runs := map[string]func(t *tuiSession, arg string) error{
		"revision.done":    on("Done", func(t *tuiSession, it openItem) { markDoneIn(t, it) }),
		"revision.restore": on("Restore", func(t *tuiSession, it openItem) { restoreItemIn(t, it) }),
		"revision.edit":    on("Edit", func(t *tuiSession, it openItem) { editItemIn(t, it) }),
		"revision.dismiss": on("Dismiss", func(t *tuiSession, it openItem) {
			if it.Kind == openCheck {
				t.dismissFinding(it)
				return
			}
			dismissNoteIn(t, it)
		}),
		"revision.keep": on("Keep", func(t *tuiSession, it openItem) {
			switch it.Kind {
			case openImport:
				if err := t.keepImportNote(); err != nil {
					t.setStatus(err.Error())
				}
			case openDiff:
				keepMineIn(t, it)
			default:
				keepFindingIn(t, it)
			}
		}),
		"revision.takeTheirs": func(t *tuiSession, _ string) error { t.onDiff(T("Take Theirs"), takeTheirsIn); return nil },
		"revision.keepMine":   func(t *tuiSession, _ string) error { t.onDiff(T("Keep Mine"), keepMineIn); return nil },
		"revision.removeDone": func(t *tuiSession, _ string) error { removeDoneIn(t, t.scriptItems(t.ed.Text()), nil); return nil },
		"revision.restoreScene": func(t *tuiSession, _ string) error {
			restoreSceneCutsIn(t, t.scriptItems(t.ed.Text()), nil)
			return nil
		},
		"revision.show.import": func(t *tuiSession, _ string) error {
			t.openHide[openImport] = !t.openHide[openImport]
			t.saidShown(cmd("revision.show.import"), !t.openHide[openImport])
			return nil
		},
		"revision.notesMeantPrinted": func(t *tuiSession, _ string) error { notesMeantPrintedIn(t); return nil },
		"revision.dismissInDoc":      func(t *tuiSession, _ string) error { t.flipDismissedPlace(); return nil },
		"revision.beats":             func(t *tuiSession, arg string) error { return t.pickList("where-beats-land", arg, t.beatsList()) },
		"revision.nextOff":           func(t *tuiSession, _ string) error { t.stepOff(1); return nil },
		"revision.previousOff":       func(t *tuiSession, _ string) error { t.stepOff(-1); return nil },
	}
	for k := range noteFilters {
		id := "revision.show." + strings.ToLower(strings.ReplaceAll(noteFilterNames[k], " ", ""))
		runs[id] = func(t *tuiSession, _ string) error {
			t.toggleOpenKindOf(k)
			t.saidShown(cmd(id), !t.openHide[noteFilters[k][0]])
			return nil
		}
	}
	return runs
}

// saidShown says a filter's state: on, F8 stops at them.
func (t *tuiSession) saidShown(c *command, on bool) {
	if on {
		t.setStatus(T("%s: on (F8 stops at them)", c.labelIn(t.cmdEnv())))
	} else {
		t.setStatus(T("%s: off", c.labelIn(t.cmdEnv())))
	}
}

// itemHere is the item at the cursor, of the kinds shown; false (said on
// the status line) if there is none.
func (t *tuiSession) itemHere(what string) (openItem, bool) {
	items := t.openItems()
	i := t.currentIn(t.ed, items, t.ed.CursorOffset())
	if i < 0 {
		t.setStatus(T("%s: the cursor is on no open item (Next Open Item, F8, goes to one)", what))
		return openItem{}, false
	}
	return items[i], true
}

// onDiff does do on the difference from a version at the cursor.
func (t *tuiSession) onDiff(what string, do func(s session, it openItem)) {
	d := t.diffs
	if d == nil {
		t.setStatus(T("%s: no version to step through the differences from (Show > Since picks one)", what))
		return
	}
	text := t.ed.Text()
	t.scriptItems(text) // compared now
	stops := t.diffItems(text)
	i := t.currentIn(t.ed, stops, t.ed.CursorOffset())
	if i < 0 {
		t.setStatus(T("%s: the cursor is on no difference from %s (Next, F8, goes to one)", what, d.label))
		return
	}
	do(t, stops[i])
}

// dismissFinding puts the finding it out of sight, where dismissals are
// kept (dismissed_place.go), as the window's Dismiss does.
func (t *tuiSession) dismissFinding(it openItem) {
	text := t.ed.Text()
	keys := t.dismissedKeys(it, t.allDismissedOf(text), []string{text}, []bool{t.markdown}, t.sourceRef().Origin != sourceNone)
	t.setStatus(t.dismissedSaid(it, storeDismissedIn(t, keys)))
}

// flipDismissedPlace is Keep Dismissed Findings in the Document: the
// setting flipped, this script's dismissals moved there.
func (t *tuiSession) flipDismissedPlace() {
	on := !t.dismissInDocument()
	var err error
	if t.settings != nil {
		t.settings.SetBoolean(dismissedInDocPref, on)
		err = t.settings.Save()
	}
	if all := t.allDismissedOf(t.ed.Text()); len(all) > 0 {
		if e := storeDismissedIn(t, slices.Collect(maps.Keys(all))); e != nil {
			err = e
		}
	}
	switch {
	case err != nil:
		t.setStatus(T("Could not move the dismissed findings: %s", err.Error()))
	case on:
		t.setStatus(T("Dismissed findings are kept in the document's notes block now"))
	default:
		t.setStatus(T("Dismissed findings are kept beside the document now, the document clean"))
	}
}

// onTaggedStep follows a tagged undo step: Keep Mine's, the difference
// back on Undo (the window's onTaggedStep, issue_undo.go).
func (t *tuiSession) onTaggedStep(tag any, redo bool) bool {
	switch tag := tag.(type) {
	case *diffKept:
		tag.d.keep(tag.keys, redo)
	case *headStep: // Continue from Here's: the head with the text
		return headStepIn(t, tag, redo)
	case *issueStep: // an issue's, or a withdrawal's: the drafts store follows
		return issueStepIn(t, tag, redo)
	}
	return true
}

// beatPlaces lays the script's pages out (kept for this text) and
// returns where its sections land.
func (t *tuiSession) beatPlaces() ([]beatPlace, string, bool) {
	if t.markdown {
		return nil, "", false
	}
	text := t.ed.Text()
	if !strings.Contains(text, "#") {
		return nil, "", true
	}
	l := &t.beats
	if !l.ok || !sameString(l.text, text) {
		t.tell(T("Laying the pages out…"))
		job := t.outputJob(t.pageSetup(), "pdf", text, nil)
		d, err := drawer(text, job)(nil)
		if err != nil {
			return nil, "", true
		}
		l.places, l.structure = placesOf(text, t.sceneStarts(), d)
		l.text, l.ok = text, true
	}
	return l.places, l.structure, l.ok
}

// showBeats is Revision > Where the Beats Land: the sections and where
// they land, each going there with its advice; n and p step to the next
// and previous section off its range.
func (t *tuiSession) beatsList() *tuiList {
	places, structure, ok := t.beatPlaces()
	rows, notes := beatsRows(places, structure, ok)
	l := &tuiList{title: cmd("revision.beats").labelIn(t.cmdEnv())}
	for _, r := range rows {
		r := r
		l.rows = append(l.rows, tuiRow{text: r.text, act: func() { t.goToLine(r.line); t.setStatus(r.say) }})
	}
	if len(rows) > 0 && len(notes) > 0 {
		l.rows = append(l.rows, tuiRow{})
	}
	for _, n := range notes {
		l.rows = append(l.rows, tuiWrapRows(n, t.listCols())...)
	}
	line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	if k := placeAtLine(places, line); k >= 0 && k < len(rows) {
		l.at = k
	}
	if len(offPlaces(places)) > 0 {
		l.hints = []tuiKeyHint{
			{"n", cmd("revision.nextOff").ribbonLabelIn(t.cmdEnv())},
			{"p", cmd("revision.previousOff").ribbonLabelIn(t.cmdEnv())},
		}
		l.more = func(k tuiKey, _ int) bool {
			if k.ctrl || k.alt || k.name != "" {
				return false
			}
			switch k.r {
			case 'n':
				t.list = nil
				t.stepOff(1)
				return true
			case 'p':
				t.list = nil
				t.stepOff(-1)
				return true
			}
			return false
		}
	}
	return l
}

// stepOff is Next / Previous Section Off Its Range in the terminal.
func (t *tuiSession) stepOff(dir int) {
	places, _, ok := t.beatPlaces()
	line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
	target, say := offStep(places, ok, line, dir)
	if target >= 0 {
		t.goToLine(target)
	}
	t.setStatus(say)
}
