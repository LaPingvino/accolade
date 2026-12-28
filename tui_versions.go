// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/versions"
)

// The Versions menu's commands in the terminal (docs/TUI.md), through the
// window's code (versions_front.go): the terminal is a versionsFront,
// writing the store at once.

func (t *tuiSession) addDraftLike(like versions.Version, skipSame bool, done func(d versions.Version, added bool, err error)) {
	t.addDraftText(like, []byte(t.ed.Text()), skipSame, done)
}

func (t *tuiSession) addDraftText(like versions.Version, text []byte, skipSame bool, done func(d versions.Version, added bool, err error)) {
	d, ok, err := t.keepVersion(like, text, versions.Ext(t.markdown), draftSourceOf(t.sourceRef(), t.sourceText), time.Now(), skipSame, false)
	if ok {
		t.revisionGen++ // the history read again (historyNow)
	}
	if done != nil {
		done(d, ok, err)
	}
}

func (t *tuiSession) writeStoreFiles(filesOf func(r versions.Reader) ([]lb.File, []string, error), done func(error)) {
	err := t.writeStoreNow(filesOf)
	if done != nil {
		done(err)
	}
}

func (t *tuiSession) versionsChanged() { t.revisionGen++ }

// keepDraftNow keeps the script now as a version like like, at once.
func (t *tuiSession) keepDraftNow(like versions.Version, skipSame bool, done func(error)) {
	t.addDraftLike(like, skipSame, func(_ versions.Version, _ bool, err error) { done(err) })
}

// tuiVersionsRuns are the Versions menu's commands in the terminal.
func tuiVersionsRuns() map[string]func(t *tuiSession, arg string) error {
	return map[string]func(t *tuiSession, arg string) error{
		"versions.continue": func(t *tuiSession, _ string) error {
			chooseVersionIn(t, cmd("versions.continue").labelIn(t.cmdEnv()), T("Continue"), func(d versions.Version) { askContinueIn(t, d) })
			return nil
		},
		"versions.since": func(t *tuiSession, arg string) error {
			set := func(id string) { t.since = sinceChoice{key: t.storeKey(), id: id}; t.revisionGen++ }
			if strings.TrimSpace(arg) == "" {
				chooseSinceIn(t, set)
				return nil
			}
			labels, ids, _, err := sinceOptions(t)
			if err != nil {
				return err
			}
			var choices []exChoice
			for _, l := range labels {
				choices = append(choices, exChoice{text: l, label: l})
			}
			m := exFilter(choices, arg)
			if len(m) == 0 {
				return fmt.Errorf(T(":%s has no %q (Tab lists them)"), "changes-since", arg)
			}
			for i, l := range labels {
				if l == m[0].text {
					set(ids[i])
				}
			}
			return nil
		},
		"versions.style": func(t *tuiSession, arg string) error {
			return t.chooseSetting(cmd("versions.style"), revisionStylePref, [][2]string{{styleFlexible, styleLabels[0]}, {styleRigid, styleLabels[1]}}, arg)
		},
		"versions.editHistory": func(t *tuiSession, _ string) error { t.editHistoryFile(); return nil },
		"versions.import":      func(t *tuiSession, arg string) error { return t.importVersionArg(arg, false) },
		"versions.addDocument": func(t *tuiSession, arg string) error { return t.importVersionArg(arg, true) },
		"set.compareLines":     func(t *tuiSession, _ string) error { return t.flipSetting(cmd("set.compareLines"), compareLinesPref) },
	}
}

// editHistoryFile is Versions > Edit Relations File… in the terminal:
// history.toml line by line, checked before it is saved (a mistake is
// said on the status line and the file stays open).
func (t *tuiSession) editHistoryFile() {
	data, err := historyFileText(t.extrasHome())
	if err != nil {
		t.setStatus(err.Error())
		return
	}
	if len(data) == 0 {
		t.setStatus(T("No versions yet: Save Version… keeps one"))
		return
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	var show func(at int)
	show = func(at int) {
		l := &tuiList{
			title: T("Edit Relations File") + " · " + versions.HistoryName,
			ask:   true,
			keys:  T("Enter: edit line · o: insert line · d: delete line · s or Ctrl+S: Save · Escape: cancel"),
			hints: []tuiKeyHint{{"Enter", T("Edit")}, {"o", T("Insert")}, {"d", T("Delete")}, {"s", T("Save")}},
		}
		editLine := func(i int) {
			t.list = nil
			askerOf(t).askText(versions.HistoryName, fmt.Sprintf("%d", i+1), lines[i], nil, func(s string) {
				lines[i] = s
				show(i)
			})
			t.line.esc = func() { show(i) }
		}
		for i, line := range lines {
			i := i
			l.rows = append(l.rows, tuiRow{text: line, act: func() { editLine(i) }})
		}
		l.at = min(max(at, 0), len(l.rows)-1)
		l.more = func(k tuiKey, row int) bool {
			if k.ctrl && k.r == 's' || !k.ctrl && !k.alt && k.name == "" && k.r == 's' {
				t.list = nil
				text := []byte(strings.Join(lines, "\n") + "\n")
				saveHistoryText(t, text, func(err error) {
					if err != nil {
						t.setStatus(err.Error())
						show(row)
					}
				})
				return true
			}
			if k.ctrl || k.alt || k.name != "" {
				return false
			}
			switch k.r {
			case 'e':
				editLine(row)
				return true
			case 'o':
				t.list = nil
				askerOf(t).askText(versions.HistoryName, fmt.Sprintf("%d", row+2), "", nil, func(s string) {
					lines = slices.Insert(lines, row+1, s)
					show(row + 1)
				})
				t.line.esc = func() { show(row) }
				return true
			case 'd':
				if len(lines) <= 1 {
					lines = []string{""}
				} else {
					lines = slices.Delete(lines, row, row+1)
				}
				show(min(row, len(lines)-1))
				return true
			}
			return false
		}
		t.showList(l)
	}
	show(0)
}
