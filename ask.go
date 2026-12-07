// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

// Asking in either front end (docs/TUI.md). A command that needs an
// answer builds what it asks — a text, a choice, yes/no/cancel, a small
// form — and gives it to its session's asker, which gathers the answer
// and calls back; what the answer does is the command's own, one
// function for the window and the terminal. The window's asker shows
// Fyne dialogs (ask_window.go), the terminal's its bottom line and lists
// (tui_ask.go). Nothing is called back when the asking is cancelled
// (but a form's back, in the terminal).

// askField is a field of a form (askForm), or a text or choice asked
// alone.
type askField struct {
	// label names the field; note is a check's words, or a line of the
	// form's own (askNote); hint, if set, a line said under the field
	label, note, hint string
	kind              askKind
	// text is a text field's value (its default, then what was typed);
	// placeholder what an empty one shows in the window
	text, placeholder string
	// choices are a choice's options, chosen the one chosen (-1 none)
	choices []string
	chosen  int
	// on is a check's value
	on bool
	// check, if set, says what is wrong with a text field's value ("" or
	// nil: nothing); the form is not taken while one says something
	check func(string) error
}

// askKind is what a field asks for.
type askKind int

const (
	askNote   askKind = iota // nothing: a line to read
	askText                  // a line of text
	askChoice                // one of choices
	askCheck                 // on or off
)

// askForm is a form: its title, the button that takes it, its fields.
type askForm struct {
	title, ok string
	fields    []askField
	// live, if set, is called with the fields as they are first shown and
	// as they change: it may rewrite their notes (askNote) from the values
	// (a name it makes, said as it is typed)
	live func(fields []askField)
	// back, if set, is where a form cancelled goes back to: the
	// terminal's list it was opened from (Page Setup's sections); the
	// window's dialog closes, over what it was opened from
	back func()
}

// answer is yes, no or cancel.
type answer int

const (
	answerCancel answer = iota
	answerYes
	answerNo
)

// asker is what asks, in a front end.
type asker interface {
	// askText asks a line of text: title, the field's label, its default
	// and check; done gets what was typed
	askText(title, label, text string, check func(string) error, done func(string))
	// askChoice asks one of choices (chosen first: chosen), typing
	// narrowing a long list; done gets its index
	askChoice(title string, choices []string, chosen int, done func(int))
	// askYesNo asks a question; cancel: a third answer, Cancel (else
	// No is the way out); done gets the answer
	askYesNo(title, question, yes, no string, cancel bool, done func(answer))
	// askForm asks the fields of f; done gets them filled in
	askForm(f askForm, done func([]askField))
}

// askerOf is s's asker.
func askerOf(s session) asker {
	switch s := s.(type) {
	case *MainWindow:
		return windowAsker{s}
	case *tuiSession:
		return tuiAsker{s}
	}
	return nil
}

// checkField says what is wrong with f's value, "" nothing.
func checkField(f askField) string {
	if f.kind != askText || f.check == nil {
		return ""
	}
	if err := f.check(f.text); err != nil {
		return err.Error()
	}
	return ""
}

// formProblem is the first field of fields whose value is wrong, and
// what is wrong with it (-1: none).
func formProblem(fields []askField) (int, string) {
	for i, f := range fields {
		if say := checkField(f); say != "" {
			return i, say
		}
	}
	return -1, ""
}

// fieldValue is a field's value as a line says it: the text, the
// choice, the check (on: [x]).
func fieldValue(f askField) string {
	switch f.kind {
	case askText:
		return f.text
	case askChoice:
		if f.chosen >= 0 && f.chosen < len(f.choices) {
			return f.choices[f.chosen]
		}
		return ""
	case askCheck:
		if f.on {
			return "[x]"
		}
		return "[ ]"
	}
	return ""
}
