// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/fix"
	"github.com/LaPingvino/lexington/rules"
)

// Edit > Fix Lines Like This… (fixup.go): the corrections' dialog. The
// line the cursor is on is the example: the correction it suggests
// (fix.Propose) is in the editor, in plain words above its fields, each
// field editable; changing the example by hand (Change It To) makes the
// correction that does just that (fix.Learn). Every line it matches is
// counted, lit in the script and listed with what it becomes; Apply
// makes the change in one undo step and keeps the correction in the
// script's /* Fix-Up */ block. Under it the corrections there are: the
// script's own (each to edit, or all applied again), My Corrections
// (lexington.toml's), the ready-made ones; any of them to load into the
// editor, and Copy to My Corrections… keeps the one in it for every
// script, as Copy to My Formats does a format.

// fixPreviewMax is how many changes the preview lists.
const fixPreviewMax = 40

// fixRememberPref remembers the "keep it with the script" box.
const fixRememberPref = "fixup-remember"

// choice is a select of values shown by their labels, "" first as —.
type choice struct {
	sel    *widget.Select
	values []string
}

func newChoice(values, labels []string, changed func(string)) *choice {
	c := &choice{values: append([]string{""}, values...)}
	shown := []string{"—"}
	for _, l := range labels {
		shown = append(shown, T(l))
	}
	c.sel = widget.NewSelect(shown, func(string) {
		if changed != nil {
			changed(c.value())
		}
	})
	c.sel.SetSelectedIndex(0)
	return c
}

func (c *choice) value() string {
	if i := c.sel.SelectedIndex(); i > 0 && i < len(c.values) {
		return c.values[i]
	}
	return ""
}

func (c *choice) set(v string) {
	i := max(slices.Index(c.values, strings.ToLower(v)), 0)
	c.sel.SetSelectedIndex(i)
}

// fixupDlg is the dialog and its controls.
type fixupDlg struct {
	w          *MainWindow
	d          dialog.Dialog
	body       *container.Scroll
	m          *fixModel // what it shows, either front end's (fixup_model.go)
	example    *bidiLabel
	change     *widget.Entry
	learnNote  *bidiLabel
	words      *bidiLabel
	on         map[string]*widget.Check // the elements it looks at, by Lexington's names
	onBox      *fyne.Container
	pattern    *widget.Entry
	regex      *widget.Entry
	regexBox   *widget.Accordion
	emphasis   *choice
	result     *widget.Entry
	remove     *choice
	spaces     *widget.Check
	split      *choice
	casing     *choice
	element    *choice
	cue        *widget.Entry
	join       *choice
	drop       *widget.Check
	formatNote *bidiLabel
	sameLine   *widget.Check // the format that joins what it splits off (fixup.go)
	sameWhat   *bidiLabel    // which, under it
	sameNote   *bidiLabel    // the script's format joins it already
	count      *bidiLabel
	preview    *fyne.Container
	remember   *widget.Check
	apply      *widget.Button
	copyMine   *widget.Button
	list       *fyne.Container
	filling    bool // the controls are being set from a correction
}

// showPatternFixer opens Fix Lines on the cursor's line.
func (w *MainWindow) showPatternFixer() {
	if w.scriptAway(T("Fix Lines Like This")) || w.markdown || w.textEditor == nil {
		return
	}
	f := w.newPatternFixer()
	f.d.Show()
	w.fyneWindow.Canvas().Focus(f.pattern)
}

// cursorLineAt is the script's line the cursor is on (cursorLineIn).
func (w *MainWindow) cursorLineAt() (string, int) { return cursorLineIn(w.textEditor) }

// cursorLine is the script's line the cursor is on (cursorLineAt).
func (w *MainWindow) cursorLine() string {
	l, _ := w.cursorLineAt()
	return l
}

// fixElementKeys are the elements in the order the dialog lists them.
var fixElementKeys = []string{"scene", "action", "speaker", "dialog", "paren", "trans", "center", "lyrics", "section", "synopse"}

// correctionElementNames are the labels of keys.
func correctionElementNames(keys []string) []string {
	var out []string
	for _, k := range keys {
		out = append(out, elementLabels[k])
	}
	return out
}

// newPatternFixer is the dialog for the cursor's line (not shown).
//
//nolint:funlen // the dialog's controls, in their order
func (w *MainWindow) newPatternFixer() *fixupDlg {
	f := &fixupDlg{w: w, m: newFixModel(w), filling: true} // filling: no control reads the others while they are made
	w.fixAsked = f
	bold := func(s string) fyne.CanvasObject {
		return widget.NewLabelWithStyle(s, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	}
	low := func(s string) *bidiLabel {
		l := wrappedLabel(s)
		l.Importance = widget.LowImportance
		return l
	}
	upd := func() {
		if !f.filling {
			f.readFields()
		}
	}
	intro := wrappedLabel(T("Corrections set an imported script right: each is a rule, what lines it matches and what it does to them. Nothing changes until Apply, and one Undo takes it back."))

	f.example = wrappedLabel(f.m.example)
	f.change = widget.NewMultiLineEntry()
	f.change.SetText(f.m.example)
	f.change.Wrapping = fyne.TextWrapWord
	f.change.SetMinRowsVisible(2)
	fyne.SetAccessibleLabel(f.change, T("Change it to"))
	f.change.OnChanged = func(string) { f.learn() }
	f.learnNote = low("")

	f.words = wrappedLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Italic: true})
	// the elements as checks that wrap to the dialog's width (a phone's too)
	f.on = map[string]*widget.Check{}
	f.onBox = container.NewGridWrap(fyne.NewSize(150, 36))
	for _, k := range fixElementKeys {
		c := widget.NewCheck(T(elementLabels[k]), func(bool) { upd() })
		f.on[k] = c
		f.onBox.Add(c)
	}
	f.pattern = widget.NewEntry()
	fyne.SetAccessibleLabel(f.pattern, T("Pattern"))
	f.pattern.OnChanged = func(string) {
		if f.filling {
			return
		}
		f.regex.SetText("")
		f.readFields()
	}
	f.regex = widget.NewEntry()
	fyne.SetAccessibleLabel(f.regex, T("Regular expression"))
	f.regex.OnChanged = func(string) { upd() }
	parts := []string{}
	for _, p := range rules.CorrectionParts {
		parts = append(parts, p.Name+" "+T(p.About))
	}
	f.regexBox = widget.NewAccordion(widget.NewAccordionItem(T("Pattern parts, regular expression"), container.NewVBox(
		low(T("The parts a pattern can have: %s. The rest is matched as written, in any case, any dash for a dash.", strings.Join(parts, "; "))),
		f.regex,
		low(T("A regular expression written here is used instead of the pattern, matched against each line's text without its marks; its groups go in the result as <1>, <2>… or by their names.")))))
	f.emphasis = newChoice(fixEmphases, fixEmphasisLabels, func(string) { upd() })

	f.result = widget.NewEntry()
	fyne.SetAccessibleLabel(f.result, T("Rewrite as"))
	f.result.SetPlaceHolder(T("as it is"))
	f.result.OnChanged = func(string) { upd() }
	f.remove = newChoice(rules.CorrectionRemoves, fixRemoveLabels, func(string) { upd() })
	f.spaces = widget.NewCheck(T("Runs of spaces made one"), func(bool) { upd() })
	f.split = newChoice(rules.CorrectionSplits, fixSplitLabels, func(string) { upd() })
	f.casing = newChoice(rules.CorrectionCases, fixCaseLabels, func(string) { upd() })
	f.element = newChoice(fixElementKeys, correctionElementNames(fixElementKeys), func(string) { upd() })
	f.cue = widget.NewEntry()
	fyne.SetAccessibleLabel(f.cue, T("Cue above it"))
	f.cue.SetPlaceHolder(T("none"))
	f.cue.OnChanged = func(string) { upd() }
	f.join = newChoice(rules.CorrectionJoins, fixJoinLabels, func(string) { upd() })
	f.drop = widget.NewCheck(T("Take the lines out (page debris)"), func(bool) { upd() })

	// label and control side by side, or one above the other on a phone
	narrow := w.fyneWindow.Canvas().Size().Width < 560
	form := func(rows ...fyne.CanvasObject) fyne.CanvasObject {
		if !narrow {
			return container.New(layout.NewFormLayout(), rows...)
		}
		return container.NewVBox(rows...)
	}
	lines := form(
		widget.NewLabel(T("Elements")), f.onBox,
		widget.NewLabel(T("Pattern")), f.pattern,
		widget.NewLabel(T("Emphasis")), f.emphasis.sel,
	)
	does := form(
		widget.NewLabel(T("Rewrite as")), f.result,
		widget.NewLabel(T("Remove emphasis")), f.remove.sel,
		widget.NewLabel(T("Spaces")), f.spaces,
		widget.NewLabel(T("Split off")), f.split.sel,
		widget.NewLabel(T("Case")), f.casing.sel,
		widget.NewLabel(T("Make it")), f.element.sel,
		widget.NewLabel(T("Cue above it")), f.cue,
		widget.NewLabel(T("Join")), f.join.sel,
		widget.NewLabel(""), f.drop,
	)
	f.formatNote = wrappedLabel("")
	f.formatNote.Importance = widget.WarningImportance
	f.formatNote.Hide()
	f.sameLine = widget.NewCheck(T("Keep the page as it was"), func(on bool) { f.m.sameOn = on })
	f.sameLine.SetChecked(true) // the page as it was, unless unticked
	f.sameLine.Hide()
	f.sameWhat = low("")
	f.sameWhat.Hide()
	f.sameNote = low("")
	f.sameNote.Hide()
	f.count = wrappedLabel("")
	f.preview = container.NewVBox()
	f.remember = widget.NewCheck(T("Keep it with the script"), f.m.setKeep)
	f.remember.Checked = f.m.keep // on unless switched off
	f.list = container.NewVBox()

	body := container.NewVBox(intro,
		bold(T("Line like this")), f.example,
		bold(T("Change it to")), f.change, low(T("Change the line here as you want it: the correction that does that is made below, for every line like it.")), f.learnNote,
		widget.NewSeparator(),
		bold(T("The correction")), f.words,
		bold(T("Lines it matches")), lines, f.count, f.regexBox,
		bold(T("What it does")), low(T("In this order; a part split off keeps its own case.")), does,
		f.formatNote,
		bold(T("Preview")), f.preview,
		f.sameLine, f.sameWhat, f.sameNote,
		f.remember, low(T("Kept in its Fix-Up block, to apply again after a re-import.")),
		widget.NewSeparator(),
		f.list,
	)
	f.body = container.NewVScroll(body)
	cancel := widget.NewButton(T("Cancel"), func() { f.d.Hide() })
	f.apply = widget.NewButton(T("Apply"), f.applyNow)
	f.apply.Importance = widget.HighImportance
	f.copyMine = widget.NewButton(T("Copy to My Corrections…"), f.askCopyMine)
	f.d = dialog.NewCustomWithoutButtons(T("Fix Lines Like This"), border(nil, w.dialogButtons(cancel, f.copyMine, f.apply), nil, nil, f.body), w.fyneWindow)
	f.d.SetOnClosed(func() {
		w.textEditor.SetHighlights(nil)
		if w.fixAsked == f {
			w.fixAsked = nil
		}
	})
	f.d.Resize(fitDialog(w.fyneWindow, 680, 800))
	f.filling = false
	f.showList()
	f.fill()
	return f
}

// propose puts the correction the example suggests in the editor.
func (f *fixupDlg) propose() {
	f.m.propose()
	f.fill()
}

// learn makes the correction that changes the example as Change It To
// has it, for every line like it.
func (f *fixupDlg) learn() {
	if f.filling {
		return
	}
	f.m.learn(f.change.Text)
	f.learnNote.SetText(f.m.learned)
	f.fill()
}

// setRule puts a correction in the editor; at is the script's own it is
// (from 0), -1 for none.
func (f *fixupDlg) setRule(c rules.Correction, at int) {
	f.m.setRule(c, at)
	f.fill()
}

// fill shows the model's rule in the controls, and what it does.
func (f *fixupDlg) fill() {
	f.filling = true
	f.setFields(f.m.rule)
	f.filling = false
	f.update()
}

// setFields shows a correction in the controls.
func (f *fixupDlg) setFields(c rules.Correction) {
	es := c.Elements()
	for k, check := range f.on {
		check.SetChecked(slices.Contains(es, k))
	}
	f.pattern.SetText(c.Pattern)
	f.regex.SetText(c.Regexp)
	if c.Regexp != "" {
		f.regexBox.Open(0)
	}
	f.emphasis.set(c.Emphasis)
	f.result.SetText(c.Result)
	f.remove.set(c.RemoveEmphasis)
	f.spaces.SetChecked(c.Spaces != "")
	f.split.set(c.Split)
	f.casing.set(c.Case)
	e, _ := rules.CorrectionElement(c.Element)
	f.element.set(e)
	f.cue.SetText(c.Cue)
	f.join.set(c.Join)
	f.drop.SetChecked(c.Drop)
}

// readFields makes the correction of what the controls say.
func (f *fixupDlg) readFields() {
	r := f.m.rule
	c := rules.Correction{Name: r.Name, Description: r.Description, Inverts: r.Inverts}
	for _, k := range fixElementKeys {
		if f.on[k].Checked {
			c.On = append(c.On, k)
		}
	}
	c.Pattern = f.pattern.Text
	c.Regexp = f.regex.Text
	c.Emphasis = f.emphasis.value()
	c.Result = f.result.Text
	c.RemoveEmphasis = f.remove.value()
	if f.spaces.Checked {
		c.Spaces = "collapse"
	}
	c.Split = f.split.value()
	c.Case = f.casing.value()
	c.Element = f.element.value()
	c.Cue = f.cue.Text
	c.Join = f.join.value()
	c.Drop = f.drop.Checked
	f.m.rule = c
	f.m.update()
	f.update()
}

// update shows what the model found: the correction in plain words,
// its matches counted and lit in the script, what they become.
func (f *fixupDlg) update() {
	if f.count == nil {
		return
	}
	m := f.m
	f.preview.RemoveAll()
	f.apply.SetText(T("Apply"))
	f.apply.Disable()
	f.copyMine.Disable()
	f.words.SetText(m.words)
	f.count.Importance = widget.MediumImportance
	if m.wrong {
		f.count.Importance = widget.DangerImportance
	}
	f.count.SetText(m.count)
	f.count.Refresh()
	if m.valid {
		f.copyMine.Enable()
	}
	if !m.valid || m.wrong {
		f.w.textEditor.SetHighlights(nil)
		f.formatNote.Hide()
		f.showSameLine()
		return
	}
	f.w.textEditor.SetHighlights(lineRanges(strings.Split(f.w.textEditor.Text(), "\n"), m.matched))
	f.showFormatNote()
	f.showSameLine()
	for k, ch := range m.changes {
		if k == fixPreviewMax {
			f.preview.Add(widget.NewLabel(T("… and %d more", len(m.changes)-fixPreviewMax)))
			break
		}
		f.preview.Add(fixChangeView(ch.Before, ch.After))
	}
	if len(m.changes) > 0 {
		f.apply.SetText(T("Apply to %d", len(m.changes)))
		f.apply.Enable()
	}
}

// correctionWordsOrNot is a correction in plain words, or what it lacks
// for any.
func correctionWordsOrNot(c rules.Correction) string {
	if c.Does() == "" {
		return T("It does nothing yet: choose what it does below.")
	}
	return correctionWords(c)
}

// correctionError is what is wrong with a correction, in words.
func correctionError(c rules.Correction, err error) string {
	switch {
	case c.Does() == "":
		return T("Choose what it does to the lines.")
	case c.Drop && c.Does() != "drop":
		return T("Lines taken out cannot be changed as well: untick Take the lines out, or clear the rest.")
	}
	return T("The regular expression does not read: %s", err.Error())
}

// showFormatNote says where emphasis to take off is the format's (a Final
// Draft template's underlined headings), which no correction can take.
func (f *fixupDlg) showFormatNote() {
	f.formatNote.SetText(f.m.formatNote)
	if f.m.formatNote == "" {
		f.formatNote.Hide()
	} else {
		f.formatNote.Show()
	}
}

// showSameLine offers, for a correction that takes apart what a format
// prints on one line (sameLineElement) and changes lines, the script's
// format with it joined, so that the page looks as it did; or says that
// the script's format joins it already.
func (f *fixupDlg) showSameLine() {
	f.sameLine.Hide()
	f.sameWhat.Hide()
	f.sameNote.Hide()
	switch {
	case f.m.sameNote != "":
		f.sameNote.SetText(f.m.sameNote)
		f.sameNote.Show()
	case f.m.sameOffer:
		f.sameWhat.SetText(f.m.sameWhat)
		f.sameLine.Show()
		f.sameWhat.Show()
	}
}

// fixFormatNoteFor is what to say of the emphasis c takes off that the
// format set prints by itself (fix.FormatEmphasis), "" for none.
func fixFormatNoteFor(w *docFile, set rules.Set, c rules.Correction) string {
	es := fix.FormatEmphasis(set, c)
	if len(es) == 0 {
		return ""
	}
	var ws []string
	for _, e := range es {
		ws = append(ws, T(correctionElementWords[e]))
	}
	return T("The script's format (%s) prints %s with emphasis of its own: that is no part of the text, and no correction takes it off. Change it under Page > Script Format, or choose a standard format there.",
		T(w.lex().format(w.scriptFormatKey()).Name), strings.Join(ws, ", "))
}

// matchCount is "1 line matches", "3 lines match".
func matchCount(n int) string {
	if n == 1 {
		return T("1 line matches")
	}
	return T("%d lines match", n)
}

// fixChangeView is one change in the preview: the lines as they are,
// quiet, and what they become.
func fixChangeView(before, after []string) fyne.CanvasObject {
	b, a := fixChangeLines(before, after)
	was := wrappedLabel(b)
	was.Importance = widget.LowImportance
	now := wrappedLabelWithStyle(a, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return container.NewVBox(was, now, widget.NewSeparator())
}

// applyNow makes the change, in one undo step, and keeps the correction.
func (f *fixupDlg) applyNow() {
	f.m.sameOn = f.sameLine.Visible() && f.sameLine.Checked
	said, ok := f.m.apply()
	if !ok {
		return
	}
	f.d.Hide()
	f.w.updateTitle()
	f.w.setStatus(said)
}

// applyCorrections applies corrections to the script (applyCorrectionsIn).
func (w *MainWindow) applyCorrections(cs []rules.Correction, keep bool, at int) (int, error) {
	return applyCorrectionsIn(w, cs, keep, at), nil
}

// writeCorrected puts out in place of text (writeCorrectedIn).
func (w *MainWindow) writeCorrected(text, out string, cs []rules.Correction, keep bool, at int) {
	writeCorrectedIn(w.textEditor, text, out, cs, keep, at)
}

// setScriptCorrections writes the script's Fix-Up block anew, in one
// undo step.
func (w *MainWindow) setScriptCorrections(cs []rules.Correction) {
	setScriptCorrectionsIn(w.textEditor, cs)
}

// showList lists the corrections there are, each to load into the
// editor: the script's own, My Corrections, the ready-made ones.
func (f *fixupDlg) showList() {
	f.list.RemoveAll()
	w := f.w
	low := func(s string) *bidiLabel {
		l := wrappedLabel(s)
		l.Importance = widget.LowImportance
		return l
	}
	row := func(title string, c rules.Correction, load func(), extra ...fyne.CanvasObject) fyne.CanvasObject {
		b := widget.NewButton(title, load)
		b.Alignment = widget.ButtonAlignLeading
		head := fyne.CanvasObject(b)
		if len(extra) > 0 {
			head = border(nil, nil, nil, container.NewHBox(extra...), b)
		}
		return container.NewVBox(head, low(correctionWords(c)))
	}
	var items []*widget.AccordionItem
	own, mine, ready := fixLists(w.textEditor.Text())
	// the script's own
	ownBox := container.NewVBox()
	if len(own) == 0 {
		ownBox.Add(low(T("None yet: a correction applied with Keep it with the script ticked is kept here.")))
	}
	for _, o := range own {
		remove := widget.NewButton(T("Remove"), func() {
			removeScriptCorrectionIn(w, o.index)
			f.showList()
		})
		ownBox.Add(row(o.title, o.c, func() { f.setRule(o.c, o.index); f.body.ScrollToTop() }, remove))
	}
	if len(own) > 0 {
		ownBox.Add(widget.NewButton(T("Apply Them All Again…"), func() { w.askApplySaved(scriptCorrections(w.textEditor.Text()), f.d) }))
	}
	items = append(items, widget.NewAccordionItem(T("This script's (%d)", len(own)), ownBox))
	// my own
	mineBox := container.NewVBox()
	if len(mine) == 0 {
		mineBox.Add(low(T("None yet: Copy to My Corrections… keeps the correction above for every script, in your lexington.toml.")))
	}
	for _, o := range mine {
		remove := widget.NewButton(T("Remove"), func() { f.askRemoveMine(o.mine) })
		mineBox.Add(row(o.title, o.c, func() { f.setRule(o.c, -1); f.body.ScrollToTop() }, remove))
	}
	items = append(items, widget.NewAccordionItem(T("My Corrections (%d)", len(mine)), mineBox))
	// ready-made
	readyBox := container.NewVBox()
	for _, o := range ready {
		readyBox.Add(row(o.title, o.c, func() { f.setRule(o.c, -1); f.body.ScrollToTop() }))
	}
	items = append(items, widget.NewAccordionItem(T("Ready-made"), readyBox))
	acc := widget.NewAccordion(items...)
	acc.MultiOpen = true
	if len(own) > 0 {
		acc.Open(0)
	}
	f.list.Add(widget.NewLabelWithStyle(T("Corrections"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	f.list.Add(acc)
}

// askCopyMine asks a name for the correction in the editor and keeps it
// among My Corrections, for every script.
func (f *fixupDlg) askCopyMine() {
	c := f.m.rule
	if c.Validate() != nil {
		return
	}
	name := widget.NewEntry()
	name.SetText(correctionTitle("", c))
	if name.Text == "" {
		name.SetPlaceHolder(T("Name"))
	}
	d := dialog.NewForm(T("Copy to My Corrections"), T("Copy"), T("Cancel"),
		[]*widget.FormItem{widget.NewFormItem(T("Name"), name)}, func(ok bool) {
			if !ok {
				return
			}
			key, err := saveMyCorrection(strings.TrimSpace(name.Text), c)
			if err != nil {
				dialog.ShowError(err, f.w.fyneWindow)
				return
			}
			f.showList()
			f.w.setStatus(T("%s is one of My Corrections now (%s in your lexington.toml), for every script", strings.TrimSpace(name.Text), key))
		}, f.w.fyneWindow)
	name.OnSubmitted = func(string) { d.Submit() }
	showDialogWide(f.w.fyneWindow, d, 520)
	f.w.fyneWindow.Canvas().Focus(name)
}

// askRemoveMine asks before taking one of My Corrections out of
// lexington.toml.
func (f *fixupDlg) askRemoveMine(key string) {
	dialog.ShowConfirm(T("Remove From My Corrections"), T("%s out of your lexington.toml? Scripts that keep it in their Fix-Up block keep their copy.", key), func(ok bool) {
		if !ok {
			return
		}
		if err := removeMyCorrection(key); err != nil {
			dialog.ShowError(err, f.w.fyneWindow)
			return
		}
		f.showList()
	}, f.w.fyneWindow)
}

// saveMyCorrection keeps c in lexington.toml under a key made of name
// (one not taken yet), and is that key.
func saveMyCorrection(name string, c rules.Correction) (string, error) {
	base := formatKey(name)
	if base == "" {
		return "", errors.New(T("give the correction a name"))
	}
	key := base
	for i := 2; ; i++ {
		_, own := lexSettings.Corrections[key]
		_, ready := rules.CorrectionPresets()[key]
		if !own && !ready {
			break
		}
		key = fmt.Sprintf("%s-%d", base, i)
	}
	c.Name = name
	item := rules.Item{Kind: rules.ItemCorrection, Key: key}
	return key, changeLexingtonSettings(item, func(text string) (string, error) {
		return setConfItem(text, item, key, rules.TOMLConf{Corrections: map[string]rules.Correction{key: c}})
	}, &rules.TOMLConf{Corrections: map[string]rules.Correction{key: c}})
}

// removeMyCorrection takes one of My Corrections out of lexington.toml.
func removeMyCorrection(key string) error {
	item := rules.Item{Kind: rules.ItemCorrection, Key: key}
	return changeLexingtonSettings(item, func(text string) (string, error) {
		return dropTables(text, "Corrections."+key), nil
	}, nil)
}

// changeLexingtonSettings changes one item of lexington.toml as text
// (its comments and the rest kept): to as want has it, or taken out for
// nil; a change that would not read back so, or would change anything
// else, is refused and nothing written.
func changeLexingtonSettings(item rules.Item, edit func(string) (string, error), want *rules.TOMLConf) error {
	text := ""
	if b, err := os.ReadFile(lexingtonConfig()); err == nil {
		text = string(b)
	}
	before, err := rules.Decode([]byte(text))
	if err != nil {
		return fmt.Errorf(T("your lexington.toml cannot be read (%v): nothing was changed"), err)
	}
	now, err := edit(text)
	if err != nil {
		return err
	}
	after, err := rules.Decode([]byte(now))
	if err != nil {
		return fmt.Errorf(T("changing your lexington.toml would break it (%v): nothing was changed"), err)
	}
	wants := map[rules.Item]rules.TOMLConf{}
	if want != nil {
		wants[item] = *want
	} else if _, still := after.Of(item); still {
		return errors.New(T("your lexington.toml is written in a way Accolade cannot change safely: nothing was changed"))
	} else {
		wants[item] = rules.TOMLConf{}
	}
	if err := sameButFor(before, after, wants); err != nil {
		return fmt.Errorf(T("your lexington.toml is written in a way Accolade cannot change safely (%v): nothing was changed"), err)
	}
	return saveLexingtonSettings(now)
}

// askApplySaved asks before applying the script's corrections again: how
// many places each changes (savedPlan), then one undo step for all.
func (w *MainWindow) askApplySaved(cs []rules.Correction, parent dialog.Dialog) {
	lines, total := savedPlan(w, cs)
	if total == 0 {
		w.setStatus(T("The script's corrections change nothing: it is fixed up already"))
		return
	}
	msg := wrappedLabel(T("%s\n\nOne undo step takes it all back.", strings.Join(lines, "\n")))
	d := dialog.NewCustomConfirm(T("Apply the Script's Corrections Again"), T("Apply"), T("Cancel"), container.NewVScroll(msg), func(ok bool) {
		if !ok {
			return
		}
		if parent != nil {
			parent.Hide()
		}
		applySavedIn(w, cs)
	}, w.fyneWindow)
	d.Resize(fitDialog(w.fyneWindow, 520, 380))
	d.Show()
}

// carryFixRules is the imported text with the Fix-Up block of the script
// it replaces (prev, its text), if that was imported from a file of the
// same name (a re-import), and the corrections carried; the window then
// offers to apply them (offerFixRules), never applying them itself.
func (w *docFile) carryFixRules(prev, filePath, text string) (string, []rules.Correction) {
	if w.markdown {
		return text, nil
	}
	cs := scriptCorrections(prev)
	if len(cs) == 0 {
		return text, nil
	}
	stem := func(p string) string {
		b := filepath.Base(p)
		for filepath.Ext(b) != "" && len(b) > len(filepath.Ext(b)) {
			b = strings.TrimSuffix(b, filepath.Ext(b))
		}
		return strings.ToLower(b)
	}
	was := w.currentFile
	if was == "" {
		was = w.suggestedName
	}
	if was == "" || stem(was) != stem(filePath) {
		return text, nil
	}
	start, end, block := withScriptCorrections(text, cs)
	rs := []rune(text)
	return string(rs[:start]) + block + string(rs[end:]), cs
}

// offerFixRules asks whether to apply the corrections a re-import
// carried.
func (w *MainWindow) offerFixRules(cs []rules.Correction) {
	if len(cs) == 0 {
		return
	}
	w.askApplySaved(cs, nil)
}
