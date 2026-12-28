// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/LaPingvino/accolade/docs/help"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The window's commands the terminal gives its own way, through the
// window's code: the imports (a path typed for the file picker), the
// samples, an include, a marker, the script's format and type, its
// statistics as a list, a structure's beats, the help online.

// withPath does do with the path arg names (~ the home, relative to the
// script's folder), or asks it on the bottom line, labelled label.
func (t *tuiSession) withPath(arg, label string, do func(path string) error) error {
	if arg = strings.TrimSpace(arg); arg != "" {
		p := t.pathOf(arg)
		if _, err := os.Stat(p); err != nil {
			return fmt.Errorf(T("No file %s"), p)
		}
		return do(p)
	}
	t.ask(strings.TrimSuffix(label, "…")+":", "", nil, func(p string) {
		if strings.TrimSpace(p) == "" {
			return
		}
		if err := t.withPath(p, label, do); err != nil {
			t.setStatus(err.Error())
		}
	})
	return nil
}

// replacing does do, which replaces the document, asking first if it
// has changes not saved.
func (t *tuiSession) replacing(do func() error) error {
	if !t.hasChanges {
		return do()
	}
	t.confirm(T("You have unsaved changes. Create a new file anyway?"), func() {
		if err := do(); err != nil {
			t.setStatus(err.Error())
		}
	})
	return nil
}

// importWith imports the file arg names with read (readDocument,
// readWithPandoc) as a new document, unsaved.
func (t *tuiSession) importWith(id, arg string, read func(string) (opened, error)) error {
	return t.withPath(arg, cmd(id).labelIn(t.cmdEnv()), func(p string) error {
		return t.replacing(func() error {
			t.tell(T("Reading %s…", filepath.Base(p)))
			r, err := read(p)
			if err != nil {
				return err
			}
			t.show(r)
			return nil
		})
	})
}

// importPDF reads a PDF as a screenplay or as Markdown (File > Import
// PDF as…), its scanned pages in the language guessed.
func (t *tuiSession) importPDF(id, arg string, markdown bool) error {
	return t.importWith(id, arg, func(p string) (opened, error) {
		how, _ := t.pdfReadFor(p)
		how.markdown = markdown
		how.progress = func(n, pages int) { t.tell(T("Read %d of %d pages", n, pages)) }
		return t.readFile(p, how)
	})
}

// showSamples lists the samples; Enter opens a copy of one.
func (t *tuiSession) samplesList() *tuiList {
	l := &tuiList{title: cmd("file.openSample").labelIn(t.cmdEnv())}
	open := func(copy func() (string, error)) func() {
		return func() {
			err := t.replacing(func() error {
				p, err := copy()
				if err != nil {
					return fmt.Errorf(T("could not open the sample: %v"), err)
				}
				return t.open(p)
			})
			if err != nil {
				t.setStatus(err.Error())
			}
		}
	}
	l.rows = append(l.rows, tuiRow{text: T("A Chameleon (English)"), act: open(func() (string, error) { return sampleCopy(samplesDir()) })})
	for _, lang := range sampleLanguages() {
		s := langSamples()[lang]
		l.rows = append(l.rows, tuiRow{text: languageName(lang) + ": " + s.title, act: open(func() (string, error) {
			return copySample(samplesDir(), langSampleName(s.title), "."+s.lang+typeFountain.ext, s.text)
		})})
	}
	return l
}

// includeArg writes an include of the file arg names (Include File…).
func (t *tuiSession) includeArg(arg string) error {
	return t.withPath(arg, cmd("write.include").labelIn(t.cmdEnv()), func(p string) error {
		t.ed.Edit(func(b *buffer.Buffer) { insertInclude(b, t.includeRel(p)) })
		t.setStatus(T("Included: %s (printed where its line is)", filepath.Base(p)))
		return nil
	})
}

// markerArg writes a marker labelled arg, or asks the label (Marker…).
func (t *tuiSession) markerArg(arg string) error {
	if arg != "" {
		t.ed.Edit(func(b *buffer.Buffer) { insertMarker(b, arg) })
		return nil
	}
	t.ask(T("Label")+":", "", nil, func(label string) {
		t.ed.Edit(func(b *buffer.Buffer) { insertMarker(b, label) })
	})
	return nil
}

// documentType makes the document Markdown or a screenplay (arg; none:
// the other one), its notes and character list carried into its form.
func (t *tuiSession) documentType(arg string) error {
	md := !t.markdown
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "":
	case "markdown", "md", strings.ToLower(T("Markdown")):
		md = true
	case "screenplay", "fountain", strings.ToLower(T("Screenplay")):
		md = false
	default:
		return fmt.Errorf(T(":%s has no %q (Tab lists them)"), "document-type", arg)
	}
	if md == t.markdown {
		return nil
	}
	carryToType(t.ed, md)
	t.markdown = md
	t.rememberType(t.currentFile, md)
	t.applyFormat()
	t.shareMeta("markdown", strconv.FormatBool(md)) // shared: the others' too (collab_session.go)
	t.setStatus(map[bool]string{true: T("Markdown"), false: T("Screenplay")}[md])
	return nil
}

// scriptFormatArg makes the format arg names (its key or name) the
// script's, or lists them (Format > Script Format).
func (t *tuiSession) scriptFormatArg(arg string) error { return t.scriptFormatThen(arg, nil) }

// scriptFormatThen is scriptFormatArg, then (if set) back: after the
// format is chosen from the list, or the list is left (Page Setup's).
func (t *tuiSession) scriptFormatThen(arg string, back func()) error {
	conf := t.lex()
	top, local := conf.formatSections()
	all := append(top, local...)
	choose := func(key string) {
		t.setScriptFormat(key)
		t.shareMeta("format", key) // shared: the others' too
		if t.settings != nil {
			_ = t.settings.Save()
		}
		if t.bundle != nil && carriesConf(t.currentFile) {
			t.hasChanges = true // info.json names it
		}
		t.applyFormat()
		t.setStatus(T(conf.format(key).Name))
	}
	if arg = strings.TrimSpace(arg); arg != "" {
		for _, p := range all {
			if strings.EqualFold(p.Key, arg) || strings.EqualFold(T(p.Name), arg) {
				choose(p.Key)
				return nil
			}
		}
		return fmt.Errorf(T(":%s has no %q (Tab lists them)"), "script-format", arg)
	}
	l := &tuiList{title: cmd("format.scriptFormat").labelIn(t.cmdEnv())}
	for _, p := range all {
		key, mark := p.Key, "  "
		if key == t.scriptFormatKey() {
			mark = "* "
		}
		l.rows = append(l.rows, tuiRow{text: mark + T(p.Name), act: func() {
			choose(key)
			if back != nil {
				back()
			}
		}})
		if key == t.scriptFormatKey() {
			l.at = len(l.rows) - 1
		}
	}
	l.esc = back
	t.showList(l)
	return nil
}

// showStatistics lists the script's statistics (View > Statistics…),
// its pages estimated as the status bar counts them.
func (t *tuiSession) showStatistics() {
	text := t.ed.Text()
	e := countsOf(text, t.sceneStarts())
	d := detailsOf(text, t.sceneHeaders()).withPrinted(printedCount{Pages: e.stats.Pages, Rows: e.rows})
	l := &tuiList{title: cmd("view.statistics").labelIn(t.cmdEnv())}
	row := func(label string, v any) { l.rows = append(l.rows, tuiRow{text: fmt.Sprintf("%-24s %v", label, v)}) }
	row(T("Pages"), d.Pages)
	row(T("Words"), d.Words)
	row(TC("letters", "Characters"), d.Characters)
	row(T("Scenes"), d.Scenes)
	row(T("Interior"), d.Interior)
	row(T("Exterior"), d.Exterior)
	for _, tg := range d.Tags {
		row(tg.Tag, tg.Scenes)
	}
	for _, r := range d.Roles {
		row(r.Name, T("%d speeches", r.Speeches)+", "+TN(r.Words, "%d word", "%d words"))
	}
	t.showList(l)
}

// pasteStructure puts the outline on the terminal's clipboard in as
// sections and synopses (Edit > Paste as Structure).
func (t *tuiSession) pasteStructure() error {
	if strings.TrimSpace(t.clip) == "" {
		return errors.New(T("Nothing on the clipboard: copy an outline (OPML, or indented lines) in your outliner first"))
	}
	script, err := scriptOfOutline([]byte(t.clip), t.sceneStarts(), false)
	if err != nil {
		return err
	}
	if strings.TrimSpace(script) == "" {
		return errors.New(T("Nothing in the outline on the clipboard"))
	}
	insertStructureIn(t, script, T("The outline pasted"))
	return nil
}

// showStructures lists the structures; Enter puts one's beats in
// (Insert Beats / Structure).
func (t *tuiSession) structuresList() *tuiList {
	l := &tuiList{title: cmd("write.insertStructure").labelIn(t.cmdEnv())}
	for _, s := range structureTemplates {
		l.rows = append(l.rows, tuiRow{text: s.name, act: func() { insertStructureIn(t, structureText(s), s.name) }})
	}
	return l
}

// showNewStructure lists the structures; Enter starts a new script from
// one (File > New from Structure).
func (t *tuiSession) newStructureList() *tuiList {
	l := &tuiList{title: cmd("file.newStructure").labelIn(t.cmdEnv())}
	for _, s := range structureTemplates {
		s := s
		l.rows = append(l.rows, tuiRow{text: s.name, act: func() {
			start := func() {
				t.newDoc(false, "")
				t.ed.SetText(titlePageIn(t.lex().Language(t.language)) + structureText(s))
				t.ed.SetCursorOffset(0)
				t.hasChanges = false
				t.setStatus(T("A new script from %s: write over its synopses (Help > Structure)", s.name))
			}
			if !t.hasChanges {
				start()
				return
			}
			t.confirm(T("You have unsaved changes. Create a new file anyway?"), start)
		}})
	}
	return l
}

// exportBoardsArg is File > Export Storyboard Timeline (OTIO)…: writes
// the storyboard frames as an .otio file to arg (or asks the path).
func (t *tuiSession) exportBoardsArg(arg string) error {
	var sb *sbProject
	if t.bundle == nil && t.currentFile != "" && !inBrowser {
		dir := filepath.Join(filepath.Dir(t.currentFile), "storyboards")
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			sb = readStoryboarder(dir).orNil()
		}
	}
	secs := func(src string) float64 {
		if p := t.pictures().Load(src); p.Orig != nil {
			return animationSecs(src, p.Orig)
		}
		return 0
	}
	title, data, n := boardTimelineData(&t.docFile, t.ed.Text(), sb, secs, t.frameURLFor, printedCount{}, false)
	if n == 0 {
		t.setStatus(T("The script has no frames to put on a timeline: add one with Insert › Storyboard Frame… or New Frame."))
		return nil
	}
	write := func(p string) error {
		if err := writeFileAtomic(p, data); err != nil {
			return err
		}
		t.setStatus(T("Storyboard timeline saved as %s: %s", filepath.Base(p), TN(n, "%d frame", "%d frames")))
		return nil
	}
	if arg = strings.TrimSpace(arg); arg != "" {
		return write(t.pathOf(arg))
	}
	def := title + " - storyboard.otio"
	if t.currentFile != "" {
		def = filepath.Join(filepath.Dir(t.currentFile), def)
	}
	t.ask(cmd("file.exportBoards").labelIn(t.cmdEnv())+":", def, nil, func(p string) {
		if p = strings.TrimSpace(p); p != "" {
			if err := write(t.pathOf(p)); err != nil {
				t.setStatus(err.Error())
			}
		}
	})
	return nil
}

// helpOnline says where the help is online (a terminal opens no
// browser); report where a problem is reported, filled in.
func (t *tuiSession) helpOnline(report bool) {
	if report {
		t.setStatus(help.ProblemURL(t.problemBuild()))
		return
	}
	t.setStatus(help.URL("index", appVersion(), ""))
}

// choose picks one of opts for a setting titled title (now: its value
// now): the one arg names (its value, label or short word), else a list
// of them, the one now marked; do takes the value.
func (t *tuiSession) choose(title string, opts []pageOpt, now, arg string, do func(value string) error) error {
	if arg = strings.TrimSpace(arg); arg != "" {
		for _, o := range opts {
			if strings.EqualFold(arg, o.value) || strings.EqualFold(arg, T(o.label)) || strings.EqualFold(arg, T(o.short)) {
				return do(o.value)
			}
		}
		return fmt.Errorf(T(":%s has no %q (Tab lists them)"), title, arg)
	}
	l := &tuiList{title: title}
	for _, o := range opts {
		mark := "  "
		if o.value == now {
			mark = "* "
		}
		l.rows = append(l.rows, tuiRow{text: mark + T(o.label), act: func() {
			if err := do(o.value); err != nil {
				t.setStatus(err.Error())
			}
		}})
	}
	t.showList(l)
	return nil
}

// settingOpts are a choice setting's choices (value, label) as choose
// takes them.
func settingOpts(choices [][2]string) []pageOpt {
	var out []pageOpt
	for _, c := range choices {
		out = append(out, pageOpt{c[0], c[1], c[1]})
	}
	return out
}

// languageChoices are the languages with scene headings, as options:
// the code typed, the name shown.
func languageChoices(*docFile) []pageOpt { return languageChoicesIn(machineLex()) }

// languageChoicesIn are conf's languages with scene headings, as options.
func languageChoicesIn(conf lexConf) []pageOpt {
	var out []pageOpt
	for _, l := range conf.languages() {
		out = append(out, pageOpt{l, languageLabel(l), languageName(l)})
	}
	return out
}

// formatChoices are conf's script formats, as options.
func formatChoices(conf lexConf) []pageOpt {
	top, local := conf.formatSections()
	var out []pageOpt
	for _, p := range append(top, local...) {
		out = append(out, pageOpt{p.Key, p.Name, p.Name})
	}
	return out
}

// placeChoices are the script language's inside/outside/both heading
// words (INT., EXT., INT./EXT. in English), as options.
func placeChoices(w *docFile) []pageOpt {
	in, outside, both, ok := placeWords(w.sceneHeaders())
	if !ok {
		return nil
	}
	var out []pageOpt
	for _, word := range []string{in, outside, both} {
		out = append(out, pageOpt{word, word, word})
	}
	return out
}

// flipSetting switches c's setting key on or off, as the window's
// toggle does, and says which.
func (t *tuiSession) flipSetting(c *command, key string) error {
	if t.settings == nil {
		return nil
	}
	on := !t.settings.GetBoolean(key)
	t.settings.SetBoolean(key, on)
	t.setStatus(map[bool]string{true: T("%s: on", c.labelIn(t.cmdEnv())), false: T("%s: off", c.labelIn(t.cmdEnv()))}[on])
	return t.settings.Save()
}

// chooseSetting sets c's string setting key to the choice arg names, or
// lists them (choose).
func (t *tuiSession) chooseSetting(c *command, key string, choices [][2]string, arg string) error {
	if t.settings == nil {
		return nil
	}
	return t.choose(c.labelIn(t.cmdEnv()), settingOpts(choices), t.settings.GetString(key), arg, func(v string) error {
		t.settings.SetString(key, v)
		for _, ch := range choices {
			if ch[0] == v {
				t.setStatus(T(ch[1]))
			}
		}
		return t.settings.Save()
	})
}
