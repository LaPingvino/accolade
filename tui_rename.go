// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"errors"
	"path/filepath"
	"strings"
)

// The script's file renamed in the terminal (File > Rename…, Undo
// Rename): the window's relocation (relocate.go, relocateIn), the
// terminal its front end (relocFront), the choices asked in a form
// (ask.go) and picked as the window's rename editor picks them
// (renameTarget). :rename-file name renames at once.

// tuiRenameRuns are the file's rename commands as the terminal gives
// them (applyTUIMarks).
func tuiRenameRuns() map[string]func(t *tuiSession, arg string) error {
	return map[string]func(t *tuiSession, arg string) error{
		"file.rename": func(t *tuiSession, arg string) error {
			if arg = strings.TrimSpace(arg); arg != "" {
				return t.renameArg(arg)
			}
			t.askRename()
			return nil
		},
		"file.undoRename": func(t *tuiSession, _ string) error {
			var failed error
			undoRenameIn(t, func(err error) { failed = err })
			if errors.Is(failed, errRenameChanged) {
				return errors.New(T(failed.Error()))
			}
			return failed
		},
	}
}

// renameTo gives the script the name name in its folder, as the
// window's renameTo: its file and every file belonging to it renamed
// together, converted to or from a bundle as the name says; an unsaved
// script will be saved by it.
func (t *tuiSession) renameTo(name string) error {
	if name == "" {
		return errors.New(T("that is no name for a file"))
	}
	return t.relocate(t.renameToName(name))
}

// renameArg renames the script to the name typed after :rename-file
// (its extension the script's if it has none), saying how it went.
func (t *tuiSession) renameArg(arg string) error {
	old, _ := t.renameStart()
	name := renamedName(arg, old)
	if name == "" {
		return errors.New(T("that is no name for a file"))
	}
	from := t.scriptName()
	r := t.renameToName(name)
	if err := t.relocate(r); err != nil {
		return err
	}
	t.sayRenamed(from, r)
	return nil
}

// relocate carries out r, its outcome known at once (the terminal writes
// a bundle as it goes).
func (t *tuiSession) relocate(r relocation) error {
	var later error
	err := relocateIn(t, r, func(err error) { later = err })
	return cmp.Or(err, later)
}

// sayRenamed says a rename done, as the window does.
func (t *tuiSession) sayRenamed(from string, r relocation) {
	said := t.renameSaid(from, r)
	if said == "" { // not saved yet: the name it will be saved by
		said = T("Becomes: %s", filepath.Base(r.to))
	}
	t.setStatus(said)
}

// askRename asks the rename in a form, as the window's rename editor
// does: the name (a full one with its extension taken as it is), the
// language, the type, what it becomes said as it changes; where a
// bundle's drafts go if it becomes a plain file, whether the source
// beside it keeps its name, and an .accolade's plain Fountain copy.
func (t *tuiSession) askRename() {
	w := &t.docFile
	old, current := w.renameStart()
	parts := splitScriptName(old)
	fields := []askField{{label: T("Name"), kind: askText, text: parts.base, check: func(s string) error {
		if strings.TrimSpace(s) == "" || renamedName(s, old) == "" {
			return errors.New(T("that is no name for a file"))
		}
		return nil
	}}}
	langs := w.lex().languages()
	lang := -1
	if !w.markdown { // a document has no script language
		labels := make([]string, len(langs))
		for i, l := range langs {
			labels[i] = languageLabel(l)
		}
		lang = len(fields)
		fields = append(fields, askField{label: T("Language"), kind: askChoice, choices: trAll(labels), chosen: indexOf(langs, w.language)})
	}
	types, at := w.typeIn(old, w.language, current)
	kind := len(fields)
	fields = append(fields, askField{label: T("Type"), kind: askChoice, choices: trAll(typeLabels(types)), chosen: at})
	becomes := len(fields)
	fields = append(fields, askField{kind: askNote})
	where := T("Not saved yet: this is the name it will be saved by.")
	if w.currentFile != "" {
		where = T("In %s.", filepath.Dir(w.currentFile))
	}
	fields = append(fields, askField{kind: askNote, note: where})
	how, hows := -1, flattenChoices(inBrowser)
	hows = hows[:len(hows)-1] // the bundle goes: nothing keeps what is left out
	if w.bundle != nil && len(w.bundle.extras) > 0 {
		labels := make([]string, len(hows))
		for i, c := range hows {
			labels[i] = map[flattenChoice]string{flattenKept: T("Kept by Accolade"), flattenFolder: T("In a folder beside it")}[c]
		}
		how = len(fields)
		fields = append(fields, askField{label: strings.TrimSuffix(T("Its drafts and production files go:"), ":"), kind: askChoice,
			choices: labels, chosen: 0})
	}
	keepName := -1
	if ref := t.sourceRef(); !w.markdown && ref.Origin == sourceBeside {
		keepName = len(fields)
		fields = append(fields, askField{kind: askCheck, note: T("Keep the source's own name (%s)", filepath.Base(ref.Path))})
	}
	fountainCopy := -1
	if !w.markdown && w.lex().dialect(w.language) {
		fountainCopy = len(fields)
		fields = append(fields, askField{kind: askCheck, note: T("Keep a plain Fountain copy inside (text.fountain)"), on: !w.noFountainCopy})
	}
	// pick is the rename the fields say
	pick := func(fs []askField) relocation {
		l, typ, ok := w.language, current, false
		if lang >= 0 && fs[lang].chosen >= 0 && fs[lang].chosen < len(langs) {
			l = langs[fs[lang].chosen]
		}
		if c := fs[kind].chosen; c >= 0 && c < len(types) {
			typ, ok = types[c], true
		}
		l, typ = w.renamePicked(old, current, fs[0].text, l, typ, ok)
		r := w.renameTarget(old, current, fs[0].text, l, typ)
		r.how = flattenKept
		if how >= 0 && fs[how].chosen >= 0 && fs[how].chosen < len(hows) {
			r.how = hows[fs[how].chosen]
		}
		r.keepBesideName = keepName >= 0 && fs[keepName].on
		if fountainCopy >= 0 {
			noCopy := !fs[fountainCopy].on
			r.noCopy = &noCopy
		}
		return r
	}
	title := T("Rename Script")
	if w.markdown {
		title = T("Rename Document")
	}
	form := askForm{title: title, ok: T("Rename"), fields: fields, live: func(fs []askField) {
		fs[becomes].note = w.renameBecomes(pick(fs))
	}}
	askerOf(t).askForm(form, func(fs []askField) {
		r := pick(fs)
		if r.to == "" {
			t.setStatus(T("that is no name for a file"))
			return
		}
		from := t.scriptName()
		if err := t.relocate(r); err != nil {
			t.setStatus(err.Error())
			return
		}
		t.sayRenamed(from, r)
	})
}

// The terminal's part in a rename (relocFront): the script laid out
// again as its language or type changes; its writes are done as they
// return, so nothing waits for them.

func (t *tuiSession) setLanguage(lang string) {
	t.language = t.languageFor(t.lex(), lang)
	t.applyFormat()
}

func (t *tuiSession) setMarkdown(on bool) {
	t.markdown = on
	t.applyFormat()
}

func (t *tuiSession) setBundle(b *textBundle) { t.bundle = b }

func (t *tuiSession) sourceRef() sourceRef {
	entry := ""
	if t.bundle != nil {
		entry = t.bundle.source
	}
	return t.sourceRefIn(t.ed.Text(), entry)
}

func (t *tuiSession) sourceText(r sourceRef) (string, error) {
	var raw []byte
	if t.bundle != nil {
		raw = t.bundle.srcText
	}
	return t.homeSourceIn(r, t.ed.Text(), raw)
}

func (t *tuiSession) afterBundleWrites(f func()) { f() }
func (t *tuiSession) saveFailCount() int         { return 0 }
func (t *tuiSession) afterWrites(_ int, then func(failed, moved bool)) {
	then(false, false)
}

// writeDismissed writes the dismissed findings into the bundle, as the
// window's writeBeside does.
func (t *tuiSession) writeDismissed(keys []string) error {
	if t.bundle == nil {
		return nil
	}
	var files []bundleFile
	var gone []string
	if len(keys) > 0 {
		files = []bundleFile{{dismissedExtra, []byte(withDismissed("", keys) + "\n")}}
	} else {
		gone = []string{dismissedExtra}
	}
	nb, err := saveBundleFilesWithout(t.bundle, files, gone, false)
	if err != nil {
		return err
	}
	t.bundle = nb
	return nil
}

func (t *tuiSession) scriptChange() func()            { return func() {} }
func (t *tuiSession) updateTitle()                    {}
func (t *tuiSession) ribbonRefresh()                  {}
func (t *tuiSession) rememberRecent(path string)      { t.keepRecent(path) }
func (t *tuiSession) viewsAfterRename(string, string) {}

var (
	_ relocFront = (*tuiSession)(nil)
	_ relocFront = (*MainWindow)(nil)
)
