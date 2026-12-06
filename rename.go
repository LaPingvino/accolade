// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"errors"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// A scriptTitle is the script's name over the editor; clicked, it opens
// the rename editor.
type scriptTitle struct {
	widget.Label
	onTap func()
}

func newScriptTitle(text string, onTap func()) *scriptTitle {
	t := &scriptTitle{onTap: onTap}
	t.Text = text
	t.ExtendBaseWidget(t)
	fyne.SetAccessibleLabel(t, T("Script name: click to rename"))
	return t
}

func (t *scriptTitle) Tapped(*fyne.PointEvent) {
	if t.onTap != nil {
		t.onTap()
	}
}

func (t *scriptTitle) Cursor() desktop.Cursor { return desktop.PointerCursor }

// scriptName is the script's name as the title has it: its file's, the
// one it will be saved as, or "" for neither.
func (w *docFile) scriptName() string {
	if w.currentFile != "" {
		return filepath.Base(w.currentFile)
	}
	return w.suggestedName
}

// renamedName is a name typed for a script: trimmed, a bare name with the
// old one's extension (draft and draft.fountain alike), "" if it is no
// name for a file.
func renamedName(typed, old string) string {
	name := strings.TrimSpace(typed)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return ""
	}
	if filepath.Ext(name) == "" {
		ext := filepath.Ext(old)
		if ext == "" {
			ext = ".fountain"
		}
		name += ext
	}
	return name
}

// planPanel is the list of the script's files and where each goes, with
// the choices that change it: where a bundle's drafts go when it becomes
// a plain file, and whether the source beside it follows the new name.
// The rename editor and Save As show the same one.
type planPanel struct {
	w        *MainWindow
	rename   bool
	rows     *fyne.Container
	how      *widget.Select
	hows     []flattenChoice
	keepName *widget.Check
	// copy: an .accolade in another language keeps text.fountain too
	copy     *widget.Check
	content  *fyne.Container
	onChange func()
}

func (w *MainWindow) newPlanPanel(rename bool, onChange func()) *planPanel {
	p := &planPanel{w: w, rename: rename, rows: container.NewVBox(), onChange: onChange}
	p.hows = flattenChoices(inBrowser)
	if rename { // the bundle goes: nothing keeps what is left out
		p.hows = p.hows[:len(p.hows)-1]
	}
	labels := make([]string, len(p.hows))
	for i, c := range p.hows {
		labels[i] = map[flattenChoice]string{
			flattenKept: T("Kept by Accolade"), flattenFolder: T("In a folder beside it"), flattenDrop: T("Left out"),
		}[c]
	}
	p.how = widget.NewSelect(trAll(labels), nil)
	p.how.SetSelectedIndex(0)
	p.how.OnChanged = func(string) { p.changed() }
	fyne.SetAccessibleLabel(p.how, T("Where the drafts and production files go"))
	p.keepName = widget.NewCheck(T("Keep the source's own name"), func(bool) { p.changed() })
	p.copy = widget.NewCheck(T("Keep a plain Fountain copy inside (text.fountain)"), nil)
	p.copy.Checked = !w.noFountainCopy
	p.copy.OnChanged = func(bool) { p.changed() }
	p.content = container.NewVBox(p.rows)
	return p
}

func (p *planPanel) changed() {
	if p.onChange != nil {
		p.onChange()
	}
}

// fill sets r's choices from the panel's.
func (p *planPanel) fill(r *relocation) {
	r.how = flattenKept
	if i := p.how.SelectedIndex(); i >= 0 && i < len(p.hows) {
		r.how = p.hows[i]
	}
	r.keepBesideName = p.keepName.Checked
	noCopy := !p.copy.Checked
	r.noCopy = &noCopy
}

// show shows r's plan, and the choices that matter for it.
func (p *planPanel) show(r relocation) {
	w := p.w
	p.rows.RemoveAll()
	for _, row := range w.planRows(r) {
		what := wrappedLabel(row.what)
		what.TextStyle = fyne.TextStyle{Bold: true}
		if row.fixed {
			what.SetText(T("%s  · name fixed by the format", row.what))
			what.TextStyle = fyne.TextStyle{Bold: true, Italic: true}
		}
		where := wrappedLabel(row.now + "  →  " + row.after)
		if row.warn {
			where.Importance = widget.WarningImportance
		}
		p.rows.Add(container.NewVBox(what, where))
	}
	fromKind, toKind := w.kinds(r)
	var extra []fyne.CanvasObject
	if lang, _ := w.langAfter(r); !w.markdown && w.lex().dialect(lang) && strings.EqualFold(filepath.Ext(r.to), typeAccolade.ext) {
		extra = append(extra, p.copy)
	}
	if fromKind != notBundle && toKind == notBundle && w.bundle != nil && len(w.bundle.extras) > 0 {
		extra = append(extra, widget.NewLabel(T("Its drafts and production files go:")), p.how)
	}
	if !w.markdown && toKind == notBundle && r.from != "" {
		if ref := w.sourceRef(); ref.Origin == sourceBeside {
			p.keepName.Text = T("Keep the source's own name (%s)", filepath.Base(ref.Path))
			p.keepName.Refresh()
			theirs := strings.TrimSuffix(r.to, filepath.Ext(r.to)) + filepath.Ext(ref.Path)
			if absPath(theirs) != absPath(ref.Path) {
				extra = append(extra, p.keepName)
			}
		}
	}
	p.content.Objects = append([]fyne.CanvasObject{p.rows}, extra...)
	p.content.Refresh()
}

// nowType is the type the script is now, by name: its file's (a folder
// is the Accolade folder); not saved yet, the one its name says, in the
// form Rename chose for it (an unsaved script renamed to an Accolade
// folder is saved first as one).
func (w *docFile) nowType(name string) fileType {
	t := typeOfName(cmp.Or(w.currentFile, name), w.markdown)
	if w.currentFile == "" && t.id == typeAccolade.id && w.suggestedForm == bundleFolder {
		t = typeAccoladeFolder
	}
	return t
}

// renameScript opens the rename editor: the base name, the script's
// language and type, the resulting name live, and every file that
// belongs to the script with where it goes. A full name typed with its
// extension is taken as it is. The language is the script's: a plain
// file's name says it as a dialect of Fountain (film.eo.fountain) if that
// type is picked; a bundle keeps it in info.json, its name plain.
func (w *MainWindow) renameScript() {
	old, current := w.renameStart()
	parts := splitScriptName(old)

	base := widget.NewEntry()
	base.SetText(parts.base)
	fyne.SetAccessibleLabel(base, T("Name"))
	langs := w.lex().languages()
	langLabels := make([]string, len(langs))
	for i, l := range langs {
		langLabels[i] = languageLabel(l)
	}
	lang := widget.NewSelect(trAll(langLabels), nil)
	fyne.SetAccessibleLabel(lang, T("Language"))
	kind := widget.NewSelect(nil, nil)
	fyne.SetAccessibleLabel(kind, T("Type"))
	var types []fileType
	// the types for a language: its dialect among them; the type picked
	// stays (a dialect another language's)
	setTypes := func(l string, keep fileType) {
		var at int
		types, at = w.typeIn(old, l, keep)
		kind.Options = trAll(typeLabels(types))
		if i := at; i >= 0 {
			kind.SetSelectedIndex(i)
		} else {
			kind.ClearSelected()
		}
		kind.Refresh()
	}
	keeps := wrappedLabel("")
	result := widget.NewLabel("")
	result.TextStyle = fyne.TextStyle{Bold: true}
	result.Wrapping = fyne.TextWrapBreak
	where := wrappedLabel("")
	if w.currentFile == "" {
		where.SetText(T("Not saved yet: this is the name it will be saved by."))
	} else {
		where.SetText(T("In %s.", filepath.Dir(w.currentFile)))
	}

	picked := func() (string, fileType) {
		l, t := w.language, current
		if i := indexOf(langLabels, fromUI(lang.Selected)); i >= 0 && !w.markdown {
			l = langs[i]
		}
		if i := kind.SelectedIndex(); i >= 0 && i < len(types) {
			t = types[i]
		}
		return l, t
	}
	var plan *planPanel
	var d *dialog.ConfirmDialog
	setting := false
	name := func() string {
		_, t := picked()
		return composedName(base.Text, t)
	}
	target := func() relocation {
		l, t := picked()
		r := w.renameTarget(old, current, base.Text, l, t)
		plan.fill(&r)
		return r
	}
	update := func() {
		if setting {
			return
		}
		typed := strings.TrimSpace(base.Text)
		if hasTypeExt(typed) { // a full name: the pickers follow it
			setting = true
			p := splitScriptName(typed)
			l, _ := picked()
			if p.lang != "" {
				l = p.lang
				selectOption(lang, languageLabel(l), langLabels)
			}
			setTypes(l, typeOfName(typed, w.markdown))
			setting = false
		}
		l, t := picked()
		keeps.SetText(t.keeps(w.lex(), w.markdown, inBrowser, l))
		if renamedName(name(), old) == "" {
			result.SetText(T("Becomes: (no name yet)"))
			plan.rows.RemoveAll()
			return
		}
		r := target()
		result.SetText(w.renameBecomes(r))
		plan.show(r)
	}
	plan = w.newPlanPanel(true, update)
	base.OnChanged = func(string) { update() }
	lang.OnChanged = func(string) {
		if setting {
			return
		}
		setting = true
		l, t := picked()
		setTypes(l, t)
		setting = false
		update()
	}
	kind.OnChanged = func(string) { update() }
	shown, _ := shownLanguages(langs, w.language) // hi-Latn, hi-Deva behind More variants… (language_variants.go)
	shownLabels := make([]string, len(shown))
	for i, l := range shown {
		shownLabels[i] = languageLabel(l)
	}
	offerVariants(lang, shownLabels, langLabels)

	form := widget.NewForm(widget.NewFormItem(T("Name"), base))
	if !w.markdown { // a document has no script language
		form.Append(T("Language"), lang)
	}
	form.Append(T("Type"), kind)
	files := widget.NewLabel(T("Its files"))
	files.TextStyle = fyne.TextStyle{Bold: true}
	content := container.NewVBox(form, keeps, result, where, widget.NewSeparator(), files, plan.content)
	scroll := container.NewVScroll(content)
	title := T("Rename Script")
	if w.markdown {
		title = T("Rename Document")
	}
	d = dialog.NewCustomConfirm(title, T("Rename"), T("Cancel"), scroll, func(ok bool) {
		if !ok {
			return
		}
		r := target()
		if r.to == "" {
			showErrorDialog(errors.New(T("that is no name for a file")), w.fyneWindow)
			return
		}
		w.doRename(r)
	}, w.fyneWindow)
	setting = true
	selectOption(lang, languageLabel(w.language), langLabels)
	setTypes(w.language, current)
	setting = false
	update()
	w.renameAsked = &renameAsk{base: base, lang: lang, kind: kind, plan: plan, confirm: d.Confirm, result: result, scroll: scroll}
	base.OnSubmitted = func(string) { d.Confirm() }
	d.Resize(fitDialog(w.fyneWindow, 560, 1000))
	d.Show()
	w.fyneWindow.Canvas().Focus(base)
}

// renameStart is what a rename starts from: the script's name (the one
// it will be saved by, if none yet) and its type now.
func (w *docFile) renameStart() (old string, current fileType) {
	old = cmp.Or(w.scriptName(), w.untitledName())
	current = w.nowType(old)
	if w.bundle == nil && w.isPlainBundle(w.currentFile) {
		current = typeFountain
	}
	return old, current
}

// typeIn are the types a script named old can become in language l, and
// the one of them picked (-1 none): keep, the one picked before (a
// dialect's following the language: another language's dialect, or
// plain Fountain if l has none).
func (w *docFile) typeIn(old, l string, keep fileType) (types []fileType, at int) {
	types = scriptTypes(w.lex(), w.markdown, inBrowser, old, l)
	if keep.id == "dialect" {
		keep = dialectType(l)
		if !w.lex().dialect(l) && languageOf(old) != l {
			keep = typeFountain
		}
	}
	return types, indexOfType(types, keep)
}

// typeLabels are types as a rename lists them: Fountain (.fountain).
func typeLabels(types []fileType) []string {
	labels := make([]string, len(types))
	for i, t := range types {
		labels[i] = t.label + " (" + t.shownExt() + ")"
	}
	return labels
}

// renamePicked are the language and type a rename takes, l and t as
// picked (ok: a type is): a full name typed rules them, as the rename
// editor's pickers follow it; with no type, the script's (current).
func (w *docFile) renamePicked(old string, current fileType, typed, l string, t fileType, ok bool) (string, fileType) {
	keep := t
	if typed = strings.TrimSpace(typed); hasTypeExt(typed) {
		if p := splitScriptName(typed); p.lang != "" {
			l = p.lang
		}
		keep, ok = typeOfName(typed, w.markdown), true
	}
	if !ok {
		return l, current
	}
	if types, at := w.typeIn(old, l, keep); at >= 0 {
		return l, types[at]
	}
	return l, current
}

// renameTarget is the rename of the script named old, now of type
// current, to the name typed (a base name, or a full one) in language l
// as type t: the rename editor's and the terminal's.
func (w *docFile) renameTarget(old string, current fileType, typed, l string, t fileType) relocation {
	n := renamedName(composedName(typed, t), old)
	noCopy := w.noFountainCopy
	r := relocation{rename: true, from: w.currentFile, to: n, noCopy: &noCopy}
	if l != w.language || t.id == "dialect" { // said only by a choice
		r.lang = l
	}
	if (t.id != current.id || w.currentFile == "") && t.kind != notBundle && bundleKindOf(n) != notBundle {
		r.form = t.kind // another type chosen, or none saved yet: its form (the same type keeps the file's)
	}
	if w.currentFile != "" && n != "" {
		r.to = filepath.Join(filepath.Dir(w.currentFile), n)
	}
	return r
}

// renameBecomes is the line saying what r names the script, and where a
// dialect's language goes if the name does not say it.
func (w *docFile) renameBecomes(r relocation) string {
	n := filepath.Base(r.to)
	if r.to == "" {
		return T("Becomes: (no name yet)")
	}
	becomes := T("Becomes: %s", n)
	if lang, _ := w.langAfter(r); !w.markdown && !isMarkdownFile(n) && languageOf(n) == "" &&
		languageHome(w.lex(), n, lang, w.languageSaid || r.lang != "", bundleKindOf(n)) != "" {
		becomes += "  (" + languageName(lang) + " inside)" // the Language row says where
	}
	return becomes
}

// renameAsk is the rename editor last opened (for the tests).
type renameAsk struct {
	base       *widget.Entry
	lang, kind *widget.Select
	plan       *planPanel
	result     *widget.Label
	scroll     *container.Scroll
	confirm    func()
}

func indexOf(ss []string, s string) int {
	for i, x := range ss {
		if x == s {
			return i
		}
	}
	return -1
}

func indexOfType(ts []fileType, t fileType) int {
	for i, x := range ts {
		if x.id == t.id && (t.id != "asis" || x.ext == t.ext) && x.lang == t.lang {
			return i
		}
	}
	return -1
}

// renameSaid is what a rename done says: from is the name the script
// had ("" none), r the rename; "" for an unsaved script's new name.
func (w *docFile) renameSaid(from string, r relocation) string {
	switch {
	case from != "" && r.from != "" && filepath.Base(r.from) == filepath.Base(r.to):
		return T("Saved in %s: %s", languageName(w.language), filepath.Base(r.to))
	case from != "" && r.from != "":
		return T("Renamed %s to %s — File > Undo Rename takes it back", from, filepath.Base(r.to))
	}
	return ""
}

// doRename carries out a rename the editor asked for, saying how it went.
func (w *MainWindow) doRename(r relocation) {
	from := w.scriptName()
	err := w.relocate(r, func(err error) {
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		if said := w.renameSaid(from, r); said != "" {
			w.setStatus(said)
		}
	})
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
	}
}

// renameTo gives the script the name name: its file and every file
// belonging to it renamed together (relocate.go), converted to or from a
// bundle as the name says; an unsaved script will be saved by it.
func (w *MainWindow) renameTo(name string) error {
	if name == "" {
		return errors.New(T("that is no name for a file"))
	}
	var later error
	err := w.relocate(w.renameToName(name), func(err error) { later = err })
	return cmp.Or(err, later)
}

// renameToName is the rename to the name name in the script's folder
// (renameTo).
func (w *docFile) renameToName(name string) relocation {
	r := relocation{rename: true, from: w.currentFile, to: name, how: w.flattenTo}
	if w.currentFile != "" {
		r.to = filepath.Join(filepath.Dir(w.currentFile), name)
	}
	return r
}
