// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import "time"

// The Versions menu's commands in the terminal (docs/TUI.md), through the
// window's code (versions_front.go): the terminal is a versionsFront,
// writing the store at once.

func (t *tuiSession) addDraftLike(like savedDraft, skipSame bool, done func(d savedDraft, added bool, err error)) {
	d, ok, err := t.keepVersion(like, []byte(t.ed.Text()), draftExt(t.markdown), draftSourceOf(t.sourceRef(), t.sourceText), time.Now(), skipSame, false)
	if ok {
		t.revisionGen++ // the history read again (historyNow)
	}
	if done != nil {
		done(d, ok, err)
	}
}

func (t *tuiSession) writeStoreFiles(filesOf func(r extrasReader) ([]bundleFile, []string, error), done func(error)) {
	err := t.writeStoreNow(filesOf)
	if done != nil {
		done(err)
	}
}

func (t *tuiSession) versionsChanged() { t.revisionGen++ }

// keepDraftNow keeps the script now as a version like like, at once.
func (t *tuiSession) keepDraftNow(like savedDraft, skipSame bool, done func(error)) {
	t.addDraftLike(like, skipSame, func(_ savedDraft, _ bool, err error) { done(err) })
}

// tuiVersionsRuns are the Versions menu's commands in the terminal.
func tuiVersionsRuns() map[string]func(t *tuiSession, arg string) error {
	return map[string]func(t *tuiSession, arg string) error{
		"versions.continue": func(t *tuiSession, _ string) error {
			chooseVersionIn(t, cmd("versions.continue").labelIn(t.cmdEnv()), T("Continue"), func(d savedDraft) { askContinueIn(t, d) })
			return nil
		},
		"versions.since": func(t *tuiSession, _ string) error {
			chooseSinceIn(t, func(id string) { t.since = sinceChoice{key: t.storeKey(), id: id}; t.revisionGen++ })
			return nil
		},
		"versions.style": func(t *tuiSession, arg string) error {
			return t.chooseSetting(cmd("versions.style"), revisionStylePref, [][2]string{{styleFlexible, styleLabels[0]}, {styleRigid, styleLabels[1]}}, arg)
		},
		"set.compareLines": func(t *tuiSession, _ string) error { return t.flipSetting(cmd("set.compareLines"), compareLinesPref) },
	}
}
