// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"
	"unicode"
)

// The terminal's asker (ask.go): its four ways of asking, built on the
// bottom line and the lists, keyboard only and plain text, the cursor on
// what is being answered.
//
//   - a text: the bottom line, its default typed in; Enter takes it, its
//     check said on the status line if it is wrong (the line stays);
//   - a choice: a list; typing narrows it (every word typed, in any case,
//     as the Versions view's filter), Backspace widens it again, Escape
//     clears what was typed, then closes;
//   - yes/no/cancel: a list of the answers under the question, each
//     taken by Enter or its first letter; Escape cancels;
//   - a form: a list of its fields, "Label: value", then its OK and
//     Cancel rows. Enter changes the field chosen (a text on the bottom
//     line, a choice in its list, a check on or off; Space too), and on
//     OK takes the form; Ctrl+S takes it from anywhere. A field whose
//     value is wrong keeps the form open, the cursor on it, and says
//     why.

// tuiAsker asks in a terminal.
type tuiAsker struct{ t *tuiSession }

func (a tuiAsker) askText(title, label, text string, check func(string) error, done func(string)) {
	t := a.t
	prompt := strings.TrimSuffix(label, ":") + ": "
	if title != "" && title != label {
		prompt = title + " · " + prompt
	}
	var ask func(text, wrong string)
	ask = func(text, wrong string) {
		p := prompt
		if wrong != "" { // said where it is typed, the status line hidden under it
			p = wrong + " · " + prompt
		}
		t.ask(p, text, nil, func(typed string) {
			if check != nil {
				if err := check(typed); err != nil {
					ask(typed, err.Error())
					t.setStatus(err.Error())
					return
				}
			}
			done(typed)
		})
	}
	ask(text, "")
}

func (a tuiAsker) askChoice(title string, choices []string, chosen int, done func(int)) {
	a.t.showChoice(title, choices, chosen, done, nil)
}

// showChoice lists choices to choose one, typing narrowing them; back,
// if set, is what Escape goes back to.
func (t *tuiSession) showChoice(title string, choices []string, chosen int, done func(int), back func()) {
	l := &tuiList{title: title, ask: true, filters: true}
	var typed []rune
	fill := func(keep int) {
		l.rows = nil
		at := 0
		for i, c := range choices {
			if !filterMatches(c, string(typed)) {
				continue
			}
			mark := "  "
			if i == chosen {
				mark = "* "
			}
			if i == keep {
				at = len(l.rows)
			}
			l.rows = append(l.rows, tuiRow{text: mark + c, act: func() { done(i) }})
		}
		if len(l.rows) == 0 {
			l.rows = []tuiRow{{text: T("(nothing matches %q)", string(typed))}}
		}
		l.at = at
		l.keys = T("Type to narrow the list · Enter: choose · Escape: back")
		if len(typed) > 0 {
			l.keys = T("Narrowed to: %s", string(typed)) + " · " + T("Backspace widens · Escape clears")
		}
	}
	fill(chosen)
	// the choice chosen as the rows are now, to keep it through a filter
	now := func() int {
		if l.at < len(l.rows) && l.rows[l.at].act != nil {
			n := 0
			for i, c := range choices {
				if filterMatches(c, string(typed)) {
					if n == l.at {
						return i
					}
					n++
				}
			}
		}
		return -1
	}
	l.more = func(k tuiKey, _ int) bool {
		switch {
		case k.name == "Backspace":
			if len(typed) > 0 {
				keep := now()
				typed = typed[:len(typed)-1]
				fill(keep)
			}
			return true
		case k.name == "" && k.r != 0 && !k.ctrl && !k.alt && unicode.IsPrint(k.r):
			keep := now()
			typed = append(typed, k.r)
			fill(keep)
			return true
		}
		return false
	}
	l.esc = func() {
		if len(typed) > 0 { // Escape clears what was typed first
			keep := now()
			typed = nil
			fill(keep)
			t.list = l
			return
		}
		if back != nil {
			back()
		}
	}
	t.showList(l)
}

func (a tuiAsker) askYesNo(title, question, yes, no string, cancel bool, done func(answer)) {
	t := a.t
	l := &tuiList{title: question, ask: true}
	long := strings.Contains(question, "\n") || len([]rune(question)) > tuiWrap
	switch {
	case long: // the question as lines to read, over the answers
		l.title = title
		for _, line := range wrapRows(question, tuiWrap) {
			l.rows = append(l.rows, tuiRow{text: line})
		}
		l.rows = append(l.rows, tuiRow{})
	case title != "" && title != question:
		l.title = title + ": " + question
	}
	first := len(l.rows)
	answers := []answer{answerYes, answerNo}
	labels := []string{yes, no}
	if cancel {
		answers, labels = append(answers, answerCancel), append(labels, T("Cancel"))
	}
	// each answer's letter: its first, where no other answer starts with
	// it (in another language two may)
	letters := make([]string, len(labels))
	for i, lb := range labels {
		letters[i] = firstLetter(lb)
		for j, other := range labels {
			if j != i && firstLetter(other) == letters[i] {
				letters[i] = ""
			}
		}
	}
	var keys []string
	for i, an := range answers {
		l.rows = append(l.rows, tuiRow{text: labels[i], act: func() { done(an) }})
		if letters[i] != "" {
			keys = append(keys, letters[i]+": "+labels[i])
		}
	}
	l.keys = strings.Join(append(keys, T("Escape: cancel")), " · ")
	l.more = func(k tuiKey, _ int) bool {
		if k.name != "" || k.ctrl || k.alt {
			return false
		}
		for i := range labels {
			if letters[i] != "" && strings.EqualFold(string(k.r), letters[i]) {
				t.list = nil
				done(answers[i])
				return true
			}
		}
		return k.r != 'q' // no answer: q still closes
	}
	if !cancel { // with no Cancel, Escape is No (as the window's dialog)
		l.esc = func() { done(answerNo) }
	}
	t.showList(l)
	l.at = first
}

// firstLetter is a label's first letter, in lower case.
func firstLetter(s string) string {
	for _, r := range s {
		return string(unicode.ToLower(r))
	}
	return ""
}

func (a tuiAsker) askForm(f askForm, done func([]askField)) {
	t := a.t
	if len(f.fields) == 1 && f.fields[0].kind == askChoice && f.live == nil { // a choice alone: chosen is taken
		fields := append([]askField(nil), f.fields...)
		t.showChoice(f.title, fields[0].choices, fields[0].chosen, func(c int) {
			fields[0].chosen = c
			done(fields)
		}, nil)
		return
	}
	fields := append([]askField(nil), f.fields...)
	l := &tuiList{title: f.title, ask: true, keys: T("Enter: change or take · Space: on or off · Ctrl+S: %s · Escape: cancel", f.ok)}
	var fill func(at int)
	reopen := func(at int) func() {
		return func() {
			fill(at)
			t.list = l
		}
	}
	take := func() {
		if i, say := formProblem(fields); i >= 0 {
			fill(i)
			t.list = l
			t.setStatus(strings.TrimSuffix(fields[i].label, ":") + ": " + say)
			return
		}
		t.list = nil
		done(fields)
	}
	cancel := func() {
		if f.back != nil {
			f.back()
		}
	}
	l.esc = cancel
	// rowField is the field each row is (-1: a hint, -2: OK, -3: Cancel)
	var rowField []int
	fill = func(field int) {
		if f.live != nil {
			f.live(fields)
		}
		l.rows, rowField = nil, nil
		at := 0
		for i, fl := range fields {
			var text string
			var act func()
			switch fl.kind {
			case askNote: // wrapped, each line a row to read
				lines := wrapRows(fl.note, tuiWrap)
				for _, line := range lines[:len(lines)-1] {
					l.rows = append(l.rows, tuiRow{text: line})
					rowField = append(rowField, -1)
				}
				text = lines[len(lines)-1]
			case askText:
				text = strings.TrimSuffix(fl.label, ":") + ": " + fl.text
				act = func() {
					a.askText("", fl.label, fields[i].text, nil, func(s string) {
						fields[i].text = s
						reopen(i)()
						if say := checkField(fields[i]); say != "" {
							t.setStatus(strings.TrimSuffix(fl.label, ":") + ": " + say)
						}
					})
					t.line.esc = reopen(i)
				}
			case askChoice:
				text = strings.TrimSuffix(fl.label, ":") + ": " + fieldValue(fields[i])
				act = func() {
					t.showChoice(fl.label, fl.choices, fields[i].chosen, func(c int) {
						fields[i].chosen = c
						reopen(i)()
					}, reopen(i))
				}
			case askCheck:
				text = fieldValue(fields[i]) + " " + fl.note
				if fl.label != "" {
					text = strings.TrimSuffix(fl.label, ":") + ": " + text
				}
				act = func() {
					fields[i].on = !fields[i].on
					reopen(i)()
				}
			}
			if i == field {
				at = len(l.rows)
			}
			l.rows = append(l.rows, tuiRow{text: text, act: act})
			rowField = append(rowField, i)
			if fl.hint != "" {
				l.rows = append(l.rows, tuiRow{text: "    " + fl.hint})
				rowField = append(rowField, -1)
			}
		}
		l.rows = append(l.rows, tuiRow{text: "[ " + f.ok + " ]", act: take}, tuiRow{text: "[ " + T("Cancel") + " ]", act: cancel})
		rowField = append(rowField, -2, -3)
		l.at = max(min(at, len(l.rows)-1), 0)
	}
	l.more = func(k tuiKey, row int) bool {
		switch {
		case k.ctrl && k.r == 's':
			take()
			return true
		case k.r == ' ' && !k.ctrl && !k.alt && row < len(rowField) && rowField[row] >= 0 && fields[rowField[row]].kind == askCheck:
			fields[rowField[row]].on = !fields[rowField[row]].on
			fill(rowField[row])
			return true
		}
		return true // a form is not closed by q
	}
	first := 0
	for i, fl := range fields {
		if fl.kind != askNote {
			first = i
			break
		}
	}
	fill(first)
	t.showList(l)
	t.setStatus(fmt.Sprintf("%s · %s", f.title, l.rows[l.at].text))
}
