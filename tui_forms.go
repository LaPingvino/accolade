// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"strings"
)

// The window's commands that ask something, given in the terminal through
// its asker (ask.go, tui_ask.go): the question built and the answer taken
// by the same code as the window's dialogs. docs/TUI.md ranks them.

// tuiFormRuns are the commands the terminal gives through its asker
// (applyTUIMarks takes them with tuiRuns).
func tuiFormRuns() map[string]func(t *tuiSession, arg string) error {
	onChar := func(do func(t *tuiSession, m *charModel, key string)) func(t *tuiSession, arg string) error {
		return func(t *tuiSession, arg string) error { return t.onCharacter(arg, do) }
	}
	return map[string]func(t *tuiSession, arg string) error{
		// the characters: the one at the cursor, else chosen from a list
		"view.characters": func(t *tuiSession, _ string) error { t.showCharacters(); return nil },
		"chars.rename":    onChar(func(t *tuiSession, m *charModel, key string) { askRenameCharacter(t, m, key, nil) }),
		"chars.merge":     onChar(func(t *tuiSession, m *charModel, key string) { askMergeCharacter(t, m, key, nil) }),
		"chars.alias":     onChar(func(t *tuiSession, m *charModel, key string) { askAliasCharacter(t, m, key, nil) }),
		"chars.not": onChar(func(t *tuiSession, m *charModel, key string) {
			c, _ := m.charOf(key)
			setNotCharacter(t, m, key, !c.Not)
		}),
		"chars.nextCue": onChar(func(t *tuiSession, m *charModel, key string) {
			c, _ := m.charOf(key)
			stepToCharacter(t, m, c, 1)
		}),
		"chars.previousCue": onChar(func(t *tuiSession, m *charModel, key string) {
			c, _ := m.charOf(key)
			stepToCharacter(t, m, c, -1)
		}),
		"chars.scenes": onChar(func(t *tuiSession, m *charModel, key string) { t.showTheirScenes(m, key) }),
		// the scene numbers
		"production.lockNumbers":   func(t *tuiSession, _ string) error { lockSceneNumbersIn(t); return nil },
		"production.omit":          func(t *tuiSession, _ string) error { omitSceneIn(t); return nil },
		"production.restore":       func(t *tuiSession, _ string) error { restoreSceneIn(t); return nil },
		"format.numberScenes":      func(t *tuiSession, _ string) error { toggleNumbersInHeadingsIn(t); return nil },
		"production.unlockNumbers": (*tuiSession).unlockArg,
		"production.renumber":      func(t *tuiSession, _ string) error { return t.askRenumber() },
	}
}

// unlockArg unlocks the scene numbers keeping them or removing the ones
// the lock gave (arg keep or remove), else asks which, as the window's
// Unlock dialog does.
func (t *tuiSession) unlockArg(arg string) error {
	text := t.ed.Text()
	if !sceneLockOf(text).locked {
		return errors.New(T("The scene numbers are not locked"))
	}
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "keep":
		unlockNumbersIn(t, false)
		return nil
	case "remove":
		unlockNumbersIn(t, true)
		return nil
	case "":
	default:
		return fmt.Errorf(T(":unlock takes keep or remove, not %s"), arg)
	}
	question, _, gone := unlockQuestion(&t.docFile, text)
	if gone == 0 { // nothing the lock gave: only Keep
		askerOf(t).askYesNo(T("Unlock Scene Numbers"), question, T("Keep the Numbers"), T("Cancel"), false, func(a answer) {
			if a == answerYes {
				unlockNumbersIn(t, false)
			}
		})
		return nil
	}
	askerOf(t).askYesNo(T("Unlock Scene Numbers"), question, T("Keep the Numbers"), T("Remove the Numbers"), true, func(a answer) {
		if a != answerCancel {
			unlockNumbersIn(t, a == answerNo)
		}
	})
	return nil
}

// askRenumber asks Renumber Scenes…'s choices as a form (the window's
// dialog's, renumber_dialog.go), first as its preset would set them, and
// renumbers as they say.
func (t *tuiSession) askRenumber() error {
	text := t.ed.Text()
	heads := sceneHeads(text[:bodyEndByte(text)], t.sceneStarts())
	numbered := false
	for _, h := range heads {
		numbered = numbered || h.num != ""
	}
	if !numbered {
		return errors.New(T("No scene numbers to renumber: Lock Scene Numbers numbers the scenes"))
	}
	ctx := renumberContextIn(t, text, heads)
	c := cleanChoice()
	if issued, _ := t.firstIssue(); issued {
		if chain, err := t.revisionChainNow(); err == nil {
			c = sentChoice(sentNumbers(chain, t.sceneStarts(), heads), ctx.printRuns)
		}
	}
	labels := make([]string, len(heads))
	for i, h := range heads {
		labels[i] = sceneLabel(i, h)
	}
	from, to := ctx.selFrom, ctx.selTo
	fields := []askField{
		{label: T("Scenes"), kind: askChoice, choices: trAll(scopeOptions), chosen: int(c.Scope)},
		{label: T("From"), kind: askChoice, choices: labels, chosen: from, hint: T(scopeOptions[scopeRange])},
		{label: T("To"), kind: askChoice, choices: labels, chosen: to},
		{label: T("List"), kind: askChoice, choices: trAll(listOptions), chosen: int(c.List)},
		{label: T("Numbers"), kind: askText, text: c.Numbers, hint: T("5, 12A, 20-24 (a range: as the script has them)")},
		{label: T("Letters"), kind: askChoice, choices: trAll(letterOptions), chosen: map[bool]int{false: 0, true: 1}[c.KeepLetters]},
		{label: T("OMITTED"), kind: askChoice, choices: trAll(omittedOptions), chosen: int(c.Omitted)},
	}
	askerOf(t).askForm(askForm{title: cmd("production.renumber").labelIn(t.cmdEnv()), ok: T("Renumber"), fields: fields}, func(fs []askField) {
		c := renumberChoice{
			Scope: renumberScope(max(fs[0].chosen, 0)), From: max(fs[1].chosen, 0), To: max(fs[2].chosen, 0),
			List: renumberList(max(fs[3].chosen, 0)), Numbers: fs[4].text, KeepLetters: fs[5].chosen == 1,
			Omitted: omittedChoice(max(fs[6].chosen, 0)),
		}
		t.rememberChoice(c)
		renumberWithIn(t, c, renumberContextIn(t, t.ed.Text(), heads))
	})
	return nil
}

// tuiCharactersEnv: in a terminal the characters are always at hand (a
// list, View > Characters), and the commands on one choose it when none
// is at the cursor.
func tuiCharactersEnv(e *cmdEnv) { e.characters, e.character = true, true }

// onCharacter does do with the character arg names, else the one whose
// cue the cursor is on, else the one chosen from a list.
func (t *tuiSession) onCharacter(arg string, do func(t *tuiSession, m *charModel, key string)) error {
	m := charactersOf(t)
	if len(m.chars) == 0 {
		return fmt.Errorf("%s", T("No characters yet"))
	}
	if arg != "" {
		if _, ok := m.charOf(charKey(arg)); !ok {
			return fmt.Errorf(T("No character %q"), arg)
		}
		do(t, m, charKey(arg))
		return nil
	}
	if key := characterAtCursor(t, m); key != "" {
		do(t, m, key)
		return nil
	}
	names := make([]string, len(m.chars))
	for i, c := range m.chars {
		names[i] = c.Name
	}
	askerOf(t).askChoice(T("Which character?"), names, -1, func(i int) { do(t, m, m.chars[i].Key) })
	return nil
}

// characterAtCursor is the character whose cue (or, in Markdown, name)
// the cursor is on ("" none).
func characterAtCursor(s session, m *charModel) string {
	e := s.scriptEditor()
	cur := e.CursorOffset()
	line, _ := e.Buffer().Position(cur)
	for _, c := range m.chars {
		for _, sp := range c.Cues {
			if sp.line == line {
				return c.Key
			}
		}
		for _, at := range c.Mentions {
			if cur >= at && cur <= at+len([]rune(c.Name)) {
				return c.Key
			}
		}
	}
	return ""
}

// showCharacters lists the characters (View > Characters); Enter on one
// lists what can be done with them.
func (t *tuiSession) showCharacters() {
	m := charactersOf(t)
	l := &tuiList{title: cmd("view.characters").labelIn(t.cmdEnv())}
	for _, c := range m.chars {
		text := c.Name
		if !m.markdown {
			text += " · " + T("%d speeches", c.Speeches) + ", " + TN(len(c.Scenes), "%d scene", "%d scenes")
		}
		if c.Not {
			text += " · " + T("not a character")
		}
		l.rows = append(l.rows, tuiRow{text: text, act: func() { t.characterActions(c.Key) }})
	}
	if len(l.rows) == 0 {
		l.rows = []tuiRow{{text: T("No characters yet")}}
	}
	t.showList(l)
}

// characterActions lists the commands on a character, Enter giving one.
func (t *tuiSession) characterActions(key string) {
	m := charactersOf(t)
	c, ok := m.charOf(key)
	if !ok {
		return
	}
	l := &tuiList{title: c.Name}
	runs := tuiFormRuns()
	for _, id := range []string{"chars.rename", "chars.merge", "chars.alias", "chars.not", "chars.nextCue", "chars.previousCue", "chars.scenes"} {
		cc := cmd(id)
		if cc.when != nil && !cc.applies(t.cmdEnv()) {
			continue
		}
		run := runs[id]
		l.rows = append(l.rows, tuiRow{text: cc.labelIn(t.cmdEnv()), act: func() {
			if err := run(t, c.Name); err != nil {
				t.setStatus(err.Error())
			}
		}})
	}
	l.esc = t.showCharacters
	t.showList(l)
}

// showTheirScenes lists the scenes the character speaks in; Enter goes
// to one.
func (t *tuiSession) showTheirScenes(m *charModel, key string) {
	c, _ := m.charOf(key)
	l := &tuiList{title: T("Their Scenes") + ": " + c.Name}
	for _, sc := range c.Scenes {
		if sc < 0 || sc >= len(m.scenes) {
			continue
		}
		s := m.scenes[sc]
		l.rows = append(l.rows, tuiRow{text: s.label + ". " + s.heading, act: func() { t.goToLine(s.line) }})
	}
	if len(l.rows) == 0 {
		l.rows = []tuiRow{{text: T("No scenes yet")}}
	}
	t.showList(l)
}

// followUndone takes the breakdown and the schedule with an Undo or Redo
// of a rename (followRenamedIn), as the window's Undo does.
func (t *tuiSession) followUndone() {
	if t.followedLast == nil {
		return
	}
	if say := t.followRenamedIn(t.ed.Text()); say != "" {
		t.setStatus(say)
	}
}
