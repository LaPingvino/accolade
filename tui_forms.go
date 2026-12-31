// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/LaPingvino/lexington/rules"

	"github.com/LaPingvino/accolade/internal/structure"
)

// The window's commands that ask something, given in the terminal through
// its asker (ask.go, tui_ask.go): the question built and the answer taken
// by the same code as the window's dialogs. docs/TUI.md lists them by area.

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
		"chars.note": onChar(func(t *tuiSession, m *charModel, key string) {
			c, _ := m.charOf(key)
			askerOf(t).askText(c.Name, T("Their Note"), charNoteIn(t, key), nil, func(s string) {
				writeCharEntryIn(t, key, c.Name, nil, func(e *charEntry) { e.Note = s })
			})
		}),
		"file.addSettings": func(t *tuiSession, _ string) error { t.addToMySettings(); return nil },
		// the scene numbers
		"production.lockNumbers":   func(t *tuiSession, _ string) error { lockSceneNumbersIn(t); return nil },
		"production.omit":          func(t *tuiSession, arg string) error { return exOmitIn(t, false, arg) },
		"production.restore":       func(t *tuiSession, arg string) error { return exOmitIn(t, true, arg) },
		"format.numberScenes":      func(t *tuiSession, _ string) error { toggleNumbersInHeadingsIn(t); return nil },
		"production.unlockNumbers": (*tuiSession).unlockArg,
		"production.renumber":      (*tuiSession).renumberArg,
		// the script's language, and new scripts'
		"format.language":     (*tuiSession).languageArg,
		"set.defaultLanguage": func(t *tuiSession, _ string) error { t.toggleDefaultLanguage(); return nil },
		"set.newLanguage":     (*tuiSession).newLanguageArg,
		"set.newFormat":       (*tuiSession).newFormatArg,
		// the title page
		"file.titlePage":     func(t *tuiSession, _ string) error { t.askTitlePage(); return nil },
		"titlepage.toScript": func(t *tuiSession, _ string) error { toScriptIn(t.ed); return nil },
		"app.preferences":    func(t *tuiSession, _ string) error { t.askPreferences(); return nil },
		"view.cards":         func(t *tuiSession, _ string) error { t.showCards(cmd("view.cards").labelIn(t.cmdEnv())); return nil },
		// the structural moves, the breakdown, schedule and numbers with them
		"structure.up":        func(t *tuiSession, _ string) error { t.structStep(-1, structure.MoveUp); return nil },
		"structure.down":      func(t *tuiSession, _ string) error { t.structStep(1, structure.MoveDown); return nil },
		"structure.promote":   structRun(structure.Promote),
		"structure.demote":    structRun(structure.Demote),
		"structure.intoPrev":  structRun(structure.IntoPrev),
		"structure.intoNext":  structRun(structure.IntoNext),
		"structure.barf":      structRun(structure.Barf),
		"structure.slurp":     structRun(structure.Slurp),
		"structure.transpose": structRun(structure.Transpose),
		"structure.raise":     func(t *tuiSession, _ string) error { raiseLowerIn(t, true); return nil },
		"structure.lower":     func(t *tuiSession, _ string) error { raiseLowerIn(t, false); return nil },
		"structure.expand":    func(t *tuiSession, _ string) error { expandSelectionIn(t); return nil },
		"structure.shrink":    func(t *tuiSession, _ string) error { shrinkSelectionIn(t); return nil },
		"structure.move": func(t *tuiSession, arg string) error {
			return t.askStruct(arg, T(":move wants where: :move 3..5 after 9"), func(a string) error { return exMoveUnitsIn(t, a, 0, 0, false) })
		},
		"structure.swap": func(t *tuiSession, arg string) error {
			return t.askStruct(arg, T(":swap wants two: :swap 3..4 with 8"), func(a string) error { return exSwapIn(t, a) })
		},
	}
}

// tuiTitleKeyRuns are the Title Page tab's Add commands, a key each.
func tuiTitleKeyRuns() map[string]func(t *tuiSession, arg string) error {
	out := map[string]func(t *tuiSession, arg string) error{}
	for _, k := range titleKeys {
		std := k
		out[titleKeyID(std)] = func(t *tuiSession, _ string) error { addTitleKeyIn(t, std); return nil }
	}
	return out
}

// askTitlePage asks Title Page…'s fields as a form, filled as the
// window's dialog opens, and writes the title page as it does.
func (t *tuiSession) askTitlePage() {
	v := titlePageValuesOf(&t.docFile, t.ed.Text())
	keys, names := t.lex().titleTemplateNames()
	tpl := 0
	for i, k := range keys {
		if k == v.template || v.template == "" && i == 0 {
			tpl = i
		}
	}
	text := func(label, value string) askField { return askField{label: label, kind: askText, text: value} }
	check := func(note string, on bool) askField { return askField{kind: askCheck, note: note, on: on} }
	fields := []askField{
		{kind: askNote, note: T("Title Information")},
		text(T("Title:"), v.title), text(T("Credit:"), v.credit), text(T("Author:"), v.author),
		text(T("Based on:"), v.source), text(T("Draft date:"), v.draftDate),
		{kind: askNote, note: T("Contact Information")},
		text(T("Name:"), v.name), {label: T("Address:"), kind: askText, text: strings.ReplaceAll(v.address, "\n", " / "), hint: T("Lines parted by /")},
		text(T("Phone:"), v.phone), text(T("Email:"), v.email),
		{kind: askNote, note: T("Options")},
		{label: T("Template:"), kind: askChoice, choices: trAll(names), chosen: tpl},
		check(T("Include title page"), v.include), check(T("Include contact information"), v.contact), check(T("Include draft date"), v.date),
	}
	askerOf(t).askForm(askForm{title: T("Title Page Configuration"), ok: T("Insert Title Page"), fields: fields}, func(fs []askField) {
		address := strings.Split(fs[8].text, " / ") // as it was joined: a / in a line stays (c/o)
		for i := range address {
			address[i] = strings.TrimSpace(address[i])
		}
		v = titlePageValues{title: fs[1].text, credit: fs[2].text, author: fs[3].text, source: fs[4].text, draftDate: fs[5].text,
			name: fs[7].text, address: strings.Join(address, "\n"), phone: fs[9].text, email: fs[10].text,
			include: fs[13].on, contact: fs[14].on, date: fs[15].on}
		if i := fs[12].chosen; i > 0 && i < len(keys) {
			v.template = keys[i]
		}
		writeTitlePage(t, v)
		t.setStatus(T("Title page written (Undo takes it back)"))
	})
}

// languageArg changes the script's language to the one arg names (its
// code or name, the headings only marked), else asks it and how, as the
// window's Script Language… does: only mark, keep the words in Fountain
// form, or translate the heading words (each asked, its proposal typed in).
func (t *tuiSession) languageArg(arg string) error {
	langs := t.lex().languages()
	if arg = strings.TrimSpace(arg); arg != "" {
		for _, l := range langs {
			if strings.EqualFold(l, arg) || strings.EqualFold(languageName(l), arg) || strings.EqualFold(languageLabel(l), arg) {
				return changeLanguageIn(t, l, markLanguage, nil)
			}
		}
		return fmt.Errorf(T(":%s has no %q (Tab lists them)"), "script-language", arg)
	}
	labels := make([]string, len(langs))
	now := -1
	for i, l := range langs {
		labels[i] = languageLabel(l)
		if l == t.language {
			now = i
		}
	}
	askerOf(t).askChoice(T("The script is in %s. Change it to:", languageLabel(t.language)), labels, now, func(i int) {
		lang := langs[i]
		if lang == t.language {
			t.setStatus(T("The script is in %s.", languageLabel(lang)))
			return
		}
		f, _, a := t.lex().headingChanges(t.ed.Text(), t.language, lang, fountainForm, nil)
		hows := []string{T("Only mark"), T("Keep words"), T("Translate")}
		note := T("Only mark: the text stays as written, read in %s.\n%s%s\nTranslate: choose what each heading word becomes, from a proposal; action lines get or lose a ! as needed.",
			languageLabel(lang), T("Keep words: %d headings get or lose a dot so they stay headings (EN. KUIRO in English is .EN. KUIRO).", f), bangsNote(a))
		askerOf(t).askForm(askForm{title: T("Script Language") + ": " + languageLabel(lang), ok: T("OK"), fields: []askField{
			{label: T("How"), kind: askChoice, choices: hows, chosen: 0},
			{kind: askNote, note: note},
			{kind: askCheck, note: T(useByDefault), on: lang == t.preferredLanguage()},
		}}, func(fs []askField) {
			if fs[2].on {
				t.setDefaultLanguage(lang)
			}
			var err error
			switch fs[0].chosen {
			case 1:
				err = changeLanguageIn(t, lang, fountainForm, nil)
			case 2:
				t.askTranslation(lang)
			default:
				err = changeLanguageIn(t, lang, markLanguage, nil)
			}
			if err != nil {
				t.setStatus(err.Error())
			}
		})
	})
	return nil
}

// bangsNote says how many action lines get or lose a ! (none: "").
func bangsNote(n int) string {
	if n == 0 {
		return ""
	}
	return T(" %d action lines get or lose a ! so they stay action.", n)
}

// askTranslation asks what each heading word becomes in lang, from
// Lexington's proposals (cleared: the word stays), and translates.
func (t *tuiSession) askTranslation(lang string) {
	props := t.lex().ProposedWords(t.ed.Text(), t.language, lang)
	if len(props) == 0 {
		t.setStatus(T("The script has no scene headings with words to translate; marking it as %s is enough.", languageLabel(lang)))
		return
	}
	fields := []askField{{kind: askNote, note: T("Proposed from Lexington's matchups; change any, or clear one to keep it. A heading that is no heading in %s gets a dot.", languageLabel(lang))}}
	for _, p := range props {
		fields = append(fields, askField{label: fmt.Sprintf("%s. (%d×)", p.Word, p.Count), kind: askText, text: p.Proposed})
	}
	askerOf(t).askForm(askForm{title: T("Translate Headings to %s", languageLabel(lang)), ok: T("Translate"), fields: fields}, func(fs []askField) {
		words := map[string]string{}
		for i, p := range props {
			words[p.Word] = fs[i+1].text
		}
		if err := changeLanguageIn(t, lang, translateHeadings, words); err != nil {
			t.setStatus(err.Error())
		}
	})
}

// setDefaultLanguage makes lang the language new scripts start in.
func (t *tuiSession) setDefaultLanguage(lang string) {
	if t.settings == nil || lang == "" || lang == t.preferredLanguage() {
		return
	}
	t.settings.SetString("script-language", lang)
	_ = t.settings.Save()
	t.setStatus(T("New scripts are in %s by default", languageLabel(lang)))
}

// toggleDefaultLanguage makes the script's language the default for new
// scripts; if it is already, English again (the window's).
func (t *tuiSession) toggleDefaultLanguage() {
	lang := t.language
	if lang == t.preferredLanguage() {
		lang = "en"
	}
	t.setDefaultLanguage(lang)
}

// newLanguageArg sets the language new scripts start in: a terminal
// has one document, so the default (the window's New in: for its next).
func (t *tuiSession) newLanguageArg(arg string) error {
	langs := scriptLanguages()
	labels := make([]string, len(langs))
	now := -1
	for i, l := range langs {
		labels[i] = languageLabel(l)
		if l == t.preferredLanguage() {
			now = i
		}
		if arg != "" && (strings.EqualFold(arg, l) || strings.EqualFold(arg, languageName(l))) {
			t.setDefaultLanguage(l)
			return nil
		}
	}
	if arg != "" {
		return fmt.Errorf(T(":%s has no %q (Tab lists them)"), "new-language", arg)
	}
	askerOf(t).askChoice(cmd("set.newLanguage").labelIn(t.cmdEnv()), labels, now, func(i int) { t.setDefaultLanguage(langs[i]) })
	return nil
}

// tuiAltMoves are the structural moves' keys, as the window's: Alt with
// an arrow (and Shift, "S").
var tuiAltMoves = map[[2]string]string{
	{"Up", ""}: "structure.up", {"Down", ""}: "structure.down", {"Left", ""}: "structure.promote", {"Right", ""}: "structure.demote",
	{"Up", "S"}: "structure.intoPrev", {"Down", "S"}: "structure.intoNext", {"Left", "S"}: "structure.barf", {"Right", "S"}: "structure.slurp",
}

// structRun is a structural move as a terminal's command.
func structRun(op structure.Op) func(t *tuiSession, _ string) error {
	return func(t *tuiSession, _ string) error { structDoIn(t, op); return nil }
}

// structStep moves the unit at the cursor up or down (a Markdown
// document's lines), as the window's Move Up and Move Down.
func (t *tuiSession) structStep(dir int, op structure.Op) {
	if t.markdown {
		moveLines(t.ed, dir)
		return
	}
	structDoIn(t, op)
}

// askStruct does a move or swap typed as :move's or :swap's words (arg,
// else asked, how it is written said: usage).
func (t *tuiSession) askStruct(arg, usage string, do func(string) error) error {
	if strings.TrimSpace(arg) != "" {
		return do(arg)
	}
	askerOf(t).askText("", usage, "", nil, func(a string) {
		if err := do(a); err != nil {
			t.setStatus(err.Error())
		}
	})
	return nil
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

// renumberArg renumbers as :renumber's choices say (arg), as the
// window's :renumber does, else asks them (askRenumber).
func (t *tuiSession) renumberArg(arg string) error {
	if strings.TrimSpace(arg) == "" {
		return t.askRenumber()
	}
	r, err := scriptRefsIn(t)
	if err != nil {
		return err
	}
	if !r.numbered {
		return errors.New(T("No scene numbers to renumber: :lock numbers the scenes"))
	}
	c, err := parseRenumber(arg, r)
	if err != nil {
		return err
	}
	text := t.ed.Text()
	heads := sceneHeads(text[:bodyEndByte(text)], t.sceneStarts())
	t.rememberChoice(c)
	if msg := renumberWithIn(t, c, renumberContextIn(t, text, heads)); strings.HasPrefix(msg, fmtPrefix(T("Not renumbered: %s"))) {
		return errors.New(msg)
	}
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
	cues := map[int]int{} // a cue's line: its character's row
	for i, c := range m.chars {
		for _, sp := range c.Cues {
			cues[sp.line] = i
		}
	}
	l.here = func() []int { // the character whose cue the cursor is on
		line, _ := t.ed.Buffer().Position(t.ed.CursorOffset())
		if i, ok := cues[line]; ok {
			return []int{i}
		}
		return nil
	}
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
	for _, id := range []string{"chars.rename", "chars.merge", "chars.alias", "chars.not", "chars.note", "chars.nextCue", "chars.previousCue", "chars.scenes"} {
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
	if c.Entry >= 0 {
		l.rows = append(l.rows, tuiRow{text: T("Remove from the List…"), act: func() {
			askRemoveCharacterEntry(t, m, key, func() { t.characterActions(key) })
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

// newFormatArg picks the format New starts a script in here (the window's
// New as:): the one arg names, else chosen from the machine's formats.
func (t *tuiSession) newFormatArg(arg string) error {
	conf := machineLex()
	top, local := conf.formatSections()
	all := append(top, local...)
	set := func(key string) {
		t.newFormat = key
		t.setStatus(T("New scripts start as %s here", T(conf.format(key).Name)))
	}
	now := t.newFormat
	if now == "" && t.settings != nil {
		now = t.settings.GetString("script-format")
	}
	names := make([]string, len(all))
	at := -1
	for i, p := range all {
		names[i] = T(p.Name)
		if arg != "" && (strings.EqualFold(p.Key, arg) || strings.EqualFold(T(p.Name), arg)) {
			set(p.Key)
			return nil
		}
		if p.Key == now {
			at = i
		}
	}
	if arg != "" {
		return fmt.Errorf(T(":%s has no %q (Tab lists them)"), "new-format", arg)
	}
	askerOf(t).askChoice(cmd("set.newFormat").labelIn(t.cmdEnv()), names, at, func(i int) { set(all[i].Key) })
	return nil
}

// addToMySettings is File > Add to My Settings… in the terminal: each
// setting the script brought, Enter cycling what to do with it, a or
// Ctrl+S adding them through adopt.
func (t *tuiSession) addToMySettings() {
	items := t.carried.toAdd()
	if len(items) == 0 {
		t.setStatus(T("This script brought nothing your settings do not have already."))
		return
	}
	choices := make([]adoptChoice, len(items))
	for i, it := range items {
		c := adoptChoice{item: it, how: adoptAdd}
		if it.state != itemNew {
			c.how = adoptKeepMine
			c.name = bothName(it)
		}
		choices[i] = c
	}
	howLabel := func(c adoptChoice) string {
		switch c.how {
		case adoptAdd:
			return T("Add")
		case adoptSkip:
			return T("Skip")
		case adoptTakeTheirs:
			return T(pickTheirs)
		case adoptKeepBoth:
			return T(pickBoth) + " (" + c.name + ")"
		default:
			return T(pickMine)
		}
	}
	apply := func() {
		var added []string
		for _, c := range choices {
			if c.how == adoptAdd || c.how == adoptTakeTheirs || (c.how == adoptKeepBoth && c.item.kind != "standard") {
				added = append(added, c.item.label())
			}
		}
		renamed, err := adopt(choices)
		if err != nil {
			t.setStatus(err.Error())
			return
		}
		if n := renamed["language:"+t.language]; n != "" {
			t.setLanguage(n)
			t.languageSaid = true
			t.hasChanges = true
		} else {
			t.setLanguage(t.language)
		}
		if n := renamed[rules.ItemTitlePage+":"+t.titleTemplate()]; n != "" {
			t.chooseTitleTemplate(n)
			t.hasChanges = true
		}
		if n := cmp2(renamed["format:"+t.scriptFormatKey()], renamed["elements:"+t.scriptFormatKey()]); n != "" {
			t.ownFormat = n
			t.applyFormat()
			t.hasChanges = true
		}
		if len(added) == 0 {
			t.setStatus(T("Nothing added: your settings are as they were"))
			return
		}
		t.setStatus(T("Added to your settings: %s", strings.Join(added, ", ")))
	}
	var show func(at int)
	show = func(at int) {
		l := &tuiList{
			title: T("Add to My Settings"),
			ask:   true,
			keys:  T("Enter: change or take · a or Ctrl+S: Add · Escape: cancel"),
			hints: []tuiKeyHint{{"a", T("Add")}},
		}
		for i := range choices {
			i := i
			c := choices[i]
			l.rows = append(l.rows, tuiRow{
				text: upperFirst(c.item.label()) + " — " + howLabel(c),
				act: func() {
					if c.item.state == itemNew {
						if choices[i].how == adoptAdd {
							choices[i].how = adoptSkip
						} else {
							choices[i].how = adoptAdd
						}
					} else {
						switch choices[i].how {
						case adoptKeepMine:
							choices[i].how = adoptTakeTheirs
						case adoptTakeTheirs:
							if c.item.kind == "standard" {
								choices[i].how = adoptKeepMine
							} else {
								choices[i].how = adoptKeepBoth
							}
						default:
							choices[i].how = adoptKeepMine
						}
					}
					show(i)
				},
			})
		}
		l.rows = append(l.rows, tuiRow{})
		rowAdd := len(l.rows)
		l.rows = append(l.rows, tuiRow{text: T("Add"), act: apply})
		l.rows = append(l.rows, tuiRow{text: T("Cancel"), act: func() { t.list = nil }})
		if at < 0 {
			l.at = rowAdd
		} else {
			l.at = min(at, len(l.rows)-1)
		}
		l.more = func(k tuiKey, _ int) bool {
			if k.ctrl && k.r == 's' || !k.ctrl && !k.alt && k.name == "" && k.r == 'a' {
				t.list = nil
				apply()
				return true
			}
			return false
		}
		t.showList(l)
	}
	show(-1)
}
