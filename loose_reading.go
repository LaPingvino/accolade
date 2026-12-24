// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/fountain"
)

// Lexington 1.19 reads Fountain as the spec has it where it used to read
// more loosely: a scene heading and a character cue need a blank line
// before them, a transition is in capitals with blank lines around it, a
// line of two spaces keeps a speech going. A script written against the
// old reading may mean something else now. On opening one (a plain file
// or a bundle, on the desktop or in the browser), Accolade asks once,
// above the status bar: Keep It As It Was (Lexington's fountain.KeepLoose:
// blank lines and force marks added so that it reads as it did; one undo
// step), Check Each Place (each place written in as an import note,
// fountain.LoosePlaces and NoteDoubts, one undo step: the Import Notes
// pane and the Revision tab step through them, Take reading it as before,
// Keep as the spec does) or Read It the New Way. The answer is remembered per script
// (settings.json "loose-reading", "keep\t/path", "check\t/path" or
// "new\t/path", moved
// with a rename), so it never asks twice; a script not saved yet is asked
// once while it is open.

// looseReadingPref is the setting that remembers the answers.
const looseReadingPref = "loose-reading"

// noticeRow is the row above the status bar that asks something of the
// script in the window: what it says, and its answers (two, or three). The loose
// reading's question is one (below); an import with readings in doubt
// another (doubts_pane.go). One at a time: a script opened or imported
// hides what was asked of the one before.
type noticeRow struct {
	box                *fyne.Container
	text               *widget.Label
	primary, secondary *widget.Button
	third              *widget.Button // hidden for a question of two answers
	close              *widget.Button // × in its corner: put away unanswered
}

// noticeAnswer is one of a notice's buttons.
type noticeAnswer struct {
	label string
	icon  fyne.Resource // nil: none
	do    func()
}

func (w *MainWindow) newNoticeRow() *fyne.Container {
	n := &noticeRow{text: widget.NewLabel("")}
	n.text.Wrapping = fyne.TextWrapWord
	n.primary = widget.NewButton("", nil)
	n.primary.Importance = widget.HighImportance
	n.secondary = widget.NewButton("", nil)
	n.third = widget.NewButton("", nil)
	n.third.Hide()
	// × puts the notice away without answering it (Joop: the PDF's notice
	// stayed over the text); what it was about stays where it was noted
	n.close = widget.NewButtonWithIcon("", theme.CancelIcon(), w.hideNotice)
	n.close.Importance = widget.LowImportance
	fyne.SetAccessibleLabel(n.close, T("Close"))
	n.box = container.NewVBox(
		widget.NewSeparator(),
		container.NewBorder(nil, nil, nil, container.NewVBox(n.close), n.text),
		newFlowBox(n.primary, n.third, n.secondary), // three wrap on a narrow window
	)
	n.box.Hide()
	w.notice = n
	return n.box
}

// showNotice asks text, with the answers primary and secondary, and a
// third if one is given.
func (w *MainWindow) showNotice(text string, primary, secondary noticeAnswer, third ...noticeAnswer) {
	n := w.notice
	if n == nil {
		return
	}
	set := func(b *widget.Button, a noticeAnswer) {
		b.SetText(a.label)
		b.SetIcon(a.icon)
		b.OnTapped = a.do
	}
	set(n.primary, primary)
	set(n.secondary, secondary)
	if len(third) > 0 {
		set(n.third, third[0])
		n.third.Show()
	} else {
		n.third.Hide()
	}
	n.text.SetText(text)
	n.box.Show()
}

// hideNotice takes the notice away, whatever it asked.
func (w *MainWindow) hideNotice() {
	if w.notice != nil {
		w.notice.box.Hide()
	}
}

// checkLooseReading shows the notice if the script in the window reads
// otherwise under the spec than it did, and its answer is not known.
func (w *MainWindow) checkLooseReading() {
	w.hideNotice()
	if w.markdown || w.textEditor == nil || w.looseAnswer(w.currentFile) != "" {
		return
	}
	if _, places := fountain.KeepLoose(w.textEditor.Text(), w.sceneHeaders()); places > 0 {
		w.showLooseNotice(places)
	}
}

func (w *MainWindow) showLooseNotice(places int) {
	w.showNotice(T("This script relied on Lexington's old, looser reading in %s.", placesText(places)),
		noticeAnswer{T("Keep It As It Was"), theme.HistoryIcon(), w.keepLooseReading},
		noticeAnswer{T("Read It the New Way"), nil, w.readTheNewWay},
		noticeAnswer{T("Check Each Place"), theme.SearchIcon(), w.checkEachPlace})
}

// placesText is "1 place", "2 places".
func placesText(n int) string {
	if n == 1 {
		return T("1 place")
	}
	return T("%d places", n)
}

// keepLooseReading writes the script so that it reads as it did: one
// edit, one undo step.
func (w *MainWindow) keepLooseReading() {
	w.hideNotice()
	old := w.textEditor.Text()
	kept, places := fountain.KeepLoose(old, w.sceneHeaders())
	w.rememberLooseAnswer(w.currentFile, "keep")
	if places == 0 {
		w.setStatus(T("The script reads the same either way: nothing to change"))
		return
	}
	w.replaceText(old, kept)
	w.setStatus(T("Kept as it was: blank lines and force marks in %s (Undo takes them back)", placesText(places)))
}

// checkEachPlace writes each place of the old reading into the script as
// an import note (one edit, one undo step), to take or keep one by one
// in the Import Notes pane or on the Revision tab: Take reads it as
// before, Keep as the spec does.
func (w *MainWindow) checkEachPlace() {
	w.hideNotice()
	w.rememberLooseAnswer(w.currentFile, "check")
	n := w.noteFoundDoubts(fountain.LoosePlaces(w.textEditor.Text(), w.sceneHeaders()))
	if n == 0 {
		w.setStatus(T("The script reads the same either way: nothing to change"))
		return
	}
	w.setStatus(T("%s noted where they are: Take reads one as before, Keep as the spec does (Undo takes the notes out)", placesText(n)))
}

// readTheNewWay leaves the script as it is, read as the spec has it.
func (w *MainWindow) readTheNewWay() {
	w.hideNotice()
	w.rememberLooseAnswer(w.currentFile, "new")
	w.setStatus(T("Read the new way, as the Fountain spec has it"))
}

// looseAnswer is what was answered for a script: "keep", "check", "new"
// or "".
// A script not saved yet: the window's answer, while it is open.
func (w *docFile) looseAnswer(script string) string {
	if script == "" {
		return w.looseUnsaved
	}
	if w.settings == nil {
		return ""
	}
	script = absPath(script)
	for _, e := range w.settings.GetStringSlice(looseReadingPref) {
		if how, path, ok := strings.Cut(e, "\t"); ok && path == script {
			return how
		}
	}
	return ""
}

// rememberLooseAnswer keeps the answer for a script ("" forgets it).
func (w *docFile) rememberLooseAnswer(script, how string) {
	if script == "" {
		w.looseUnsaved = how
		return
	}
	if w.settings == nil {
		return
	}
	script = absPath(script)
	var list []string
	if how != "" {
		list = append(list, how+"\t"+script)
	}
	old := w.settings.GetStringSlice(looseReadingPref)
	for _, e := range old {
		if _, path, _ := strings.Cut(e, "\t"); path != script && len(list) < maxDocumentTypes {
			list = append(list, e)
		}
	}
	if len(list) == 0 && len(old) == 0 {
		return
	}
	w.settings.SetStringSlice(looseReadingPref, list)
	_ = w.settings.Save()
}

// looseAfterRename carries a script's answer to its new name (a script
// saved for the first time: the window's answer).
func (w *docFile) looseAfterRename(from, to string) {
	how := w.looseAnswer(from)
	if how == "" || to == "" {
		return
	}
	w.rememberLooseAnswer(to, how)
	if from == "" {
		w.looseUnsaved = ""
	}
}
