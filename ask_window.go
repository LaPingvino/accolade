// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// windowAsker asks in Accolade's window: Fyne dialogs (ask.go).
type windowAsker struct{ w *MainWindow }

// windowAsked is the dialog the window's asker opened last, for the tests:
// its fields as widgets, and its buttons.
type windowAsked struct {
	entries map[int]*widget.Entry
	selects map[int]*filterSelect
	checks  map[int]*widget.Check
	ok      func()
	cancel  func()
	// answer gives a yes/no/cancel question its answer
	answer func(answer)
}

func (a windowAsker) askText(title, label, text string, check func(string) error, done func(string)) {
	a.askForm(askForm{title: title, ok: T("OK"), fields: []askField{{label: label, kind: askText, text: text, check: check}}},
		func(fs []askField) { done(fs[0].text) })
}

func (a windowAsker) askChoice(title string, choices []string, chosen int, done func(int)) {
	a.askForm(askForm{title: title, ok: T("OK"), fields: []askField{{kind: askChoice, choices: choices, chosen: chosen}}},
		func(fs []askField) {
			if fs[0].chosen >= 0 {
				done(fs[0].chosen)
			}
		})
}

// refocusEditor puts the keyboard back in the editor as a dialog
// closes: left in the dialog's hidden entry, Undo and typing would
// go there instead of the script (a rename taken, Ctrl+Z doing
// nothing to it). done runs after, so a dialog it opens takes the
// focus for itself.
func (w *MainWindow) refocusEditor() {
	if e := w.writeEditor(); e != nil {
		w.fyneWindow.Canvas().Focus(e)
	}
}

func (a windowAsker) askYesNo(title, question, yes, no string, cancel bool, done func(answer)) {
	w := a.w
	if !cancel {
		var forced *answer // the tests' answer, given as a button gives it
		d := dialog.NewConfirm(title, question, func(ok bool) {
			w.refocusEditor()
			if forced != nil {
				done(*forced)
				return
			}
			done(map[bool]answer{true: answerYes, false: answerNo}[ok])
		}, w.fyneWindow)
		d.SetConfirmText(yes)
		d.SetDismissText(no)
		w.asked = &windowAsked{answer: func(an answer) { forced = &an; d.Hide() }}
		showDialogWide(w.fyneWindow, d, 520)
		return
	}
	var d *dialog.CustomDialog
	gave := func(an answer) func() {
		return func() {
			d.Hide()
			w.refocusEditor()
			done(an)
		}
	}
	yesB := widget.NewButton(yes, gave(answerYes))
	yesB.Importance = widget.HighImportance
	noB := widget.NewButton(no, gave(answerNo))
	cancelB := widget.NewButton(T("Cancel"), gave(answerCancel))
	d = dialog.NewCustomWithoutButtons(title, border(nil, w.dialogButtons(cancelB, noB, yesB), nil, nil, wrappedLabel(question)), w.fyneWindow)
	w.asked = &windowAsked{answer: func(an answer) { gave(an)() }}
	showDialogWide(w.fyneWindow, d, 520)
}

func (a windowAsker) askForm(f askForm, done func([]askField)) {
	w := a.w
	fields := append([]askField(nil), f.fields...)
	asked := &windowAsked{entries: map[int]*widget.Entry{}, selects: map[int]*filterSelect{}, checks: map[int]*widget.Check{}}
	var items []*widget.FormItem
	var first fyne.Focusable
	if f.live != nil {
		f.live(fields)
	}
	notes := map[int]*bidiLabel{}
	var live func() // the notes follow the values (askForm's live)
	changed := func() {
		if live != nil {
			live()
		}
	}
	for i, fl := range fields {
		var obj fyne.CanvasObject
		switch fl.kind {
		case askText:
			e := widget.NewEntry()
			e.SetText(fl.text)
			e.SetPlaceHolder(fl.placeholder)
			if fl.check != nil {
				e.Validator = func(s string) error {
					if err := fl.check(s); err != nil {
						return errors.New(err.Error())
					}
					return nil
				}
			}
			e.OnChanged = func(string) { changed() }
			asked.entries[i] = e
			obj = e
			if first == nil {
				first = e
			}
		case askChoice:
			s := newFilterSelect(fl.choices, func(j int) string { return fl.choices[j] }, nil)
			if fl.chosen >= 0 && fl.chosen < len(fl.choices) {
				s.SetSelectedIndex(fl.chosen)
			}
			s.OnChanged = func(string) { changed() }
			asked.selects[i] = s
			obj = s
		case askCheck:
			c := widget.NewCheck(fl.note, func(bool) { changed() })
			c.Checked = fl.on
			asked.checks[i] = c
			obj = c
		default:
			notes[i] = wrappedLabel(fl.note)
			obj = notes[i]
		}
		it := widget.NewFormItem(fl.label, obj)
		it.HintText = fl.hint
		items = append(items, it)
	}
	take := func() []askField {
		for i := range fields {
			if e := asked.entries[i]; e != nil {
				fields[i].text = e.Text
			}
			if s := asked.selects[i]; s != nil {
				fields[i].chosen = s.SelectedIndex()
			}
			if c := asked.checks[i]; c != nil {
				fields[i].on = c.Checked
			}
		}
		return fields
	}
	if f.live != nil {
		live = func() {
			fs := take()
			f.live(fs)
			for i, l := range notes {
				l.SetText(fs[i].note)
			}
		}
	}
	var d *dialog.FormDialog
	submitted := false
	submit := func() {
		if submitted {
			return
		}
		fs := take()
		if _, say := formProblem(fs); say != "" {
			// the form stays up behind the error, to fix the value in
			showErrorDialog(errors.New(say), w.fyneWindow)
			return
		}
		submitted = true // Enter and the OK button both reach here
		d.Hide()
		w.refocusEditor()
		done(fs)
	}
	// Enter in a text field takes the form, as its OK button does: a
	// rename typed and entered must not sit there doing nothing.
	for _, e := range asked.entries {
		e.OnSubmitted = func(string) { submit() }
	}
	d = dialog.NewForm(f.title, f.ok, T("Cancel"), items, func(ok bool) {
		if ok {
			submit()
		} else if !submitted {
			w.refocusEditor() // cancelled: the keyboard back to the script
		}
	}, w.fyneWindow)
	asked.ok = submit
	asked.cancel = d.Hide
	w.asked = asked
	showDialogWide(w.fyneWindow, d, 560)
	if first != nil {
		w.fyneWindow.Canvas().Focus(first)
		if e, ok := first.(*widget.Entry); ok && e.Text != "" {
			// the value given (a character's name to rename) selected:
			// typing replaces it instead of running into it
			e.TypedShortcut(&fyne.ShortcutSelectAll{})
		}
	}
}
