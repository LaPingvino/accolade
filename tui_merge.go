// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/scriptdiff"
	"github.com/LaPingvino/lexington/versions"
)

// File > Merge Changes… in the terminal (docs/TUI.md): the copy's file
// typed, its base found among the versions as the window finds it, and
// the Compare tab's take/leave view as a list. Each change of theirs is
// a row, under its scene, with its choice in brackets; t or Enter takes
// it, l leaves it, e edits a conflict's text, a takes all from the
// change's scene, m merges what is taken (merge.go's mergeIn: the
// script kept as a draft first, one undo step, a new draft). What was
// left is offered again, as in the window.

// mergeArg is Merge Changes…: the copy at arg, or asked. A PDF is read
// with its revisions, kept as a version from their side, then merged
// (as the window's mergePDF does).
func (t *tuiSession) mergeArg(arg string) error {
	return t.withPath(arg, cmd("file.mergeChanges").labelIn(t.cmdEnv()), func(p string) error {
		if strings.EqualFold(filepath.Ext(p), ".pdf") {
			return t.mergePDF(p)
		}
		ds, err := t.versions()
		if err != nil {
			return err
		}
		ms, err := t.prepareMerge(p, t.ed.Text(), ds, t.versionText)
		if err != nil {
			return err
		}
		t.showMergeList(ms, -1)
		return nil
	})
}

// mergePDF is Merge Changes… given a PDF in the terminal: read with its
// revisions, kept as a version from their side (revised pages put over
// their base if asked), then its changes offered to merge.
func (t *tuiSession) mergePDF(path string) error {
	rr := t.receivedReaderOf()
	t.tell(T("Reading %s…", filepath.Base(path)))
	f, err := rr.read(context.Background(), path)
	if err != nil {
		return err
	}
	h, err := versions.Read(t.extrasHome())
	if err != nil {
		return err
	}
	from := ""
	if t.settings != nil {
		from = t.settings.GetString(receivedFromPref)
	}
	from = strings.TrimSpace(from)
	if from == "" {
		from = T("someone else")
	}
	plan := receivedPlan{Plan: versions.Plan{From: from, Base: t.guessBaseForText(h, t.ed.Text(), f), Ext: versions.Ext(t.markdown)}, files: []*receivedFile{f}}
	var outErr error
	t.pagesOverPlan(plan, func(ok bool) {
		if !ok {
			return
		}
		var got []versions.Version
		t.writeStoreFiles(func(r versions.Reader) ([]lb.File, []string, error) {
			ds, files, err := versions.ImportReceived(r, plan.plan(), time.Now())
			got = ds
			return files, nil, err
		}, func(err error) {
			if err != nil {
				outErr = fmt.Errorf(T("could not import it as a version: %v"), err)
				t.setStatus(outErr.Error())
				return
			}
			t.versionsChanged()
			h, err := t.historyNow()
			if err != nil || len(got) == 0 {
				return
			}
			d, _ := h.ByID(got[0].ID)
			ms, err := t.prepareVersionMerge(t.ed.Text(), h, d)
			if err != nil {
				outErr = err
				t.setStatus(err.Error())
				return
			}
			t.showMergeList(ms, -1)
			t.setStatus(T("%s is kept as a version from %s (the Versions view has it); its changes are offered here: Take or Leave each, then Merge", f.Name, from))
		})
	})
	return outErr
}

// mergeChangeLines are a change as the terminal says it: the words cut
// in [- -], the added in {+ +}; a conflict's two texts one under the
// other.
func mergeChangeLines(c scriptdiff.Change) []string {
	var text []string
	switch {
	case c.Kind == scriptdiff.SceneMoved:
	case c.Conflict && c.Kind == scriptdiff.ChangeEdit && c.Ours != "" && c.Theirs != "":
		text = append(text, T("Yours")+": "+c.Ours, T("Theirs")+": "+c.Theirs)
	case c.Kind == scriptdiff.SceneCut || c.Row == scriptdiff.Removed:
		text = append(text, wordDiffText(scriptdiff.Row{Kind: scriptdiff.Removed, Old: c.Ours}))
	case c.Row == scriptdiff.Added:
		text = append(text, wordDiffText(scriptdiff.Row{Kind: scriptdiff.Added, New: c.Theirs}))
	default:
		text = append(text, wordDiffText(scriptdiff.Row{Kind: scriptdiff.Changed, Old: c.Ours, New: c.Theirs, Words: c.Words}))
	}
	var out []string
	for _, s := range text {
		for _, l := range strings.Split(s, "\n") {
			out = append(out, wrapRows(l, tuiWrap-6)...)
		}
	}
	return out
}

// editLines are a text's lines on one line, between ⏎, and back.
const editLines = " ⏎ "

func onOneLine(s string) string { return strings.ReplaceAll(s, "\n", editLines) }

func fromOneLine(s string) string {
	parts := strings.Split(s, "⏎")
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
	}
	return strings.Join(parts, "\n")
}

// showMergeList lists ms's changes by scene, the cursor on change at
// (-1: the first).
func (t *tuiSession) showMergeList(ms *versions.MergeState, at int) {
	m := ms.M
	l := &tuiList{title: cmd("file.mergeChanges").labelIn(t.cmdEnv()) + " · " + ms.Summary(),
		keys: T("t or Enter: take · l: leave · e: edit a conflict · a: take all from its scene · m: %s · Escape: close", mergeLabel(ms))}
	change := map[int]int{} // a row's change (its id); a heading's: -1-scene
	reshow := func(id int) func() { return func() { t.showMergeList(ms, id) } }
	for si, sc := range m.Scenes {
		change[len(l.rows)] = -1 - si
		l.rows = append(l.rows, tuiRow{text: ms.SceneTitle(si), act: func() {
			said := takeSceneOf(ms, si)
			reshow(sc.Changes[0])()
			t.setStatus(said)
		}})
		for _, id := range sc.Changes {
			c := m.Changes[id]
			if id == at || (at < 0 && len(change) == 1) {
				l.at = len(l.rows)
			}
			change[len(l.rows)] = id
			l.rows = append(l.rows, tuiRow{text: "  [" + T(ms.Choice(id)) + "] " + changeWhat(c), act: func() {
				ms.Choose(id, versions.ChoiceTake, "")
				reshow(nextChange(m, id))()
			}})
			for _, line := range mergeChangeLines(c) {
				change[len(l.rows)] = id
				l.rows = append(l.rows, tuiRow{text: "      " + line})
			}
		}
	}
	if len(m.Changes) == 0 {
		l.rows = []tuiRow{{text: ms.Summary()}}
	}
	l.more = func(k tuiKey, row int) bool {
		if k.ctrl || k.alt || k.name != "" {
			return false
		}
		id, ok := change[row]
		switch k.r {
		case 'm':
			t.list = nil
			mergeIn(t, ms, t.keepDraftNow, func(err error) {
				if err != nil {
					t.setStatus(err.Error())
					t.showMergeList(ms, id)
					return
				}
				said := t.status
				t.mergeAgain(ms)
				t.setStatus(said)
			})
			return true
		case 'a':
			if ok {
				si := -1 - id
				if id >= 0 {
					si = m.Changes[id].Scene
				}
				said := takeSceneOf(ms, si)
				t.showMergeList(ms, max(id, m.Scenes[si].Changes[0]))
				t.setStatus(said)
			}
			return true
		case 't', 'l':
			if ok && id >= 0 {
				ms.Choose(id, map[rune]string{'t': versions.ChoiceTake, 'l': versions.ChoiceLeave}[k.r], "")
				t.showMergeList(ms, nextChange(m, id))
			}
			return true
		case 'e':
			if !ok || id < 0 {
				return true
			}
			c := m.Changes[id]
			if !versions.Editable(c) {
				t.setStatus(T("Only a conflict's text is edited: take or leave this one"))
				return true
			}
			text := c.Theirs
			if e, edited := ms.Edits[id]; edited {
				text = e
			}
			t.list = nil
			askerOf(t).askText(strings.TrimSuffix(changeWhat(c), ":"), T("Their text (⏎ between lines)"), onOneLine(text), nil, func(s string) {
				ms.Choose(id, versions.ChoiceEdit, fromOneLine(s))
				t.showMergeList(ms, nextChange(m, id))
			})
			t.line.esc = reshow(id)
			return true
		}
		return false
	}
	t.showList(l)
}

// nextChange is the change after id (id itself at the last).
func nextChange(m *scriptdiff.Merge, id int) int {
	for i, c := range m.Changes {
		if c.ID == id && i+1 < len(m.Changes) {
			return m.Changes[i+1].ID
		}
	}
	return id
}

// mergeAgain compares the same base and copy with the script as merged:
// what was left is offered still (the window's Compare tab does so).
func (t *tuiSession) mergeAgain(ms *versions.MergeState) {
	ours := t.ed.Text()
	next := *ms
	next.Ours, next.Take, next.Edits = ours, map[int]bool{}, map[int]string{}
	next.M = scriptdiff.NewMerge(ms.Base, ours, ms.Theirs, t.mergeOptions(ms.Theirs, ms.Lossy))
	if len(next.M.Changes) > 0 {
		t.showMergeList(&next, -1)
	}
}
