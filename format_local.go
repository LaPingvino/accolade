// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"io"
	"maps"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/fdr"
	"github.com/LaPingvino/lexington/fdx"
	"github.com/LaPingvino/lexington/rules"
)

// File-local formats (Joop, 2026-12-03): a format that is the script's
// own and not one of this machine's: what an .accolade brought that the
// machine lacks, or the layout of a Final Draft file read in
// (fdr.ParseFormat, fdx.ParseFormat: "From CSI.fdr", its element
// definitions). The script prints in it, as Final Draft printed it.
//
// The format list (every picker: the Page tab, Format > Script Format,
// the header's, Page Setup) has the standard formats and one's own
// first, a line, then the file-local ones; the one in use ticked. With a
// file-local one in use the list ends with the standard nearest to it
// (rules.NearestPreset), one click, and Copy to My Formats… (it becomes
// one of one's own, in the formats folder, for every script: Add to My
// Settings' way, lexington_adopt.go). Switching to the standard keeps
// the file-local one with the script, so switching back is lossless.
// The workflow (Joop): "scan, copy over settings, create new file in
// that format": File > New as: (and New from Structure) offers one's own
// formats, a copied one at once.
//
// Where a file-local format is kept:
//   - an .accolade: assets/lexington/formats/<key>.toml, and info.json's
//     format its key (lexington_carried.go), so it prints the same
//     anywhere, Lexington's command line too;
//   - any other file (.fountain, .highland, .textbundle…): for that file
//     on this machine, in the settings' "script-formats" (keptFor), as
//     its title page template is (titlepage_choice.go), following a
//     rename and Save As (relocate.go) and working in the browser. Save
//     As offers .accolade for a script with one, and its plan says where
//     the format goes; nothing is dropped silently.

// localFormatsPref keeps, per plain file, its file-local formats and the
// one it uses (keptFormats as JSON).
const localFormatsPref = "script-formats"

// keptFormats is what a plain file keeps: the format it uses (a
// file-local one, or one New as: or an import chose; "" the settings'),
// and its file-local formats' files by key.
type keptFormats struct {
	Use   string            `json:"use,omitempty"`
	Files map[string]string `json:"files,omitempty"`
}

// sameAsStandard is how near (rules.Distance) an imported layout is to a
// standard format to be that format: no file-local copy is made of it.
const sameAsStandard = 0.05

// machineFormatKeys are the keys of the machine's formats.
func machineFormatKeys() map[string]bool {
	keys := map[string]bool{}
	for _, p := range machineLex().formats() {
		keys[p.Key] = true
	}
	return keys
}

// localFormatKeys are the keys of the script's file-local formats: what
// it brought that the machine has none of, sorted.
func (c lexConf) localFormatKeys() []string {
	if c.carried == nil || len(c.carried.formats) == 0 {
		return nil
	}
	machine := machineFormatKeys()
	var out []string
	for _, k := range slices.Sorted(maps.Keys(c.carried.formats)) {
		if !machine[k] {
			out = append(out, k)
		}
	}
	return out
}

// isLocalFormat tells whether key is one of the script's file-local
// formats.
func (c lexConf) isLocalFormat(key string) bool { return slices.Contains(c.localFormatKeys(), key) }

// formatSections are the formats in the list's two parts: the standard
// ones and one's own, then the file-local ones.
func (c lexConf) formatSections() (top, local []rules.Preset) {
	locals := c.localFormatKeys()
	for _, p := range c.formats() {
		if slices.Contains(locals, p.Key) {
			local = append(local, p)
		} else {
			top = append(top, p)
		}
	}
	return top, local
}

// nearestStandard is the standard format (Lexington's presets) whose
// look is nearest to set, and how far it is.
func nearestStandard(set rules.Set) (rules.Preset, float64) {
	return rules.NearestPreset(set, rules.Presets())
}

// formatMenuItems are the formats to choose from in conf, cur ticked
// (formatSections: a line before the file-local ones); choose gets the
// key chosen. With actions, a file-local one in use is followed by the
// standard nearest to it and Copy to My Formats….
func (w *MainWindow) formatMenuItems(conf lexConf, cur string, choose func(key string), actions bool) []*fyne.MenuItem {
	top, local := conf.formatSections()
	item := func(p rules.Preset) *fyne.MenuItem {
		key := p.Key
		it := fyne.NewMenuItem(T(p.Name), func() { choose(key) })
		it.Checked = key == cur
		return it
	}
	var items []*fyne.MenuItem
	for _, p := range top {
		items = append(items, item(p))
	}
	if len(local) > 0 {
		items = append(items, fyne.NewMenuItemSeparator())
		for _, p := range local {
			items = append(items, item(p))
		}
	}
	if actions && conf.isLocalFormat(cur) {
		near, _ := nearestStandard(conf.format(cur).Elements)
		items = append(items, fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(T("Switch to the Standard: %s", T(near.Name)), func() { choose(near.Key) }),
			fyne.NewMenuItem(T("Copy to My Formats…"), func() { w.copyToMyFormats(cur) }))
	}
	return items
}

// chooseScriptFormat makes key the script's format, from a picker: the
// editor, the ribbon, the header and the preview follow; an .accolade
// that names another format is changed.
func (w *MainWindow) chooseScriptFormat(key string) {
	before := w.scriptFormatKey()
	w.setScriptFormat(key)
	if w.settings != nil {
		_ = w.settings.Save()
	}
	if key != before && w.bundle != nil && carriesConf(w.currentFile) {
		w.hasChanges = true // info.json names it
		w.updateTitle()
	}
	if w.app != nil {
		w.app.applySettingsToWindows()
	} else if w.textEditor != nil {
		w.applyScriptFormat()
		if w.headerBar != nil && w.headerBar.format != nil {
			w.headerBar.showFormats()
		}
	}
	w.ribbonRefresh()
	w.refreshMenu()
}

// scriptFormatLabel is the script format's name, the Page tab's picker's
// label.
func (w *MainWindow) scriptFormatLabel() string { return T(w.lex().format(w.scriptFormatKey()).Name) }

// cutName is name, at most n characters (an ellipsis at the cut).
func cutName(name string, n int) string {
	r := []rune(name)
	if len(r) > n {
		return string(append(r[:n-1], '…'))
	}
	return name
}

// formatPicker is a button showing a format, the format list under it
// (formatMenuItems): the header's and Page Setup's.
type formatPicker struct {
	button  *widget.Button
	w       *MainWindow
	conf    func() lexConf
	key     string
	changed func(key string)
	actions bool
}

// newFormatPicker is a picker of conf's formats showing key; changed
// gets the key chosen; actions: the nearest standard and Copy to My
// Formats with a file-local one.
func (w *MainWindow) newFormatPicker(conf func() lexConf, key string, actions bool, changed func(key string)) *formatPicker {
	p := &formatPicker{w: w, conf: conf, key: key, changed: changed, actions: actions}
	p.button = widget.NewButtonWithIcon("", theme.MenuDropDownIcon(), p.open)
	p.button.IconPlacement = widget.ButtonIconTrailingText
	fyne.SetAccessibleLabel(p.button, T("Script format"))
	p.show()
	return p
}

// menu is the picker's list.
func (p *formatPicker) menu() *fyne.Menu {
	return fyne.NewMenu(T("Script Format"), p.w.formatMenuItems(p.conf(), p.key, func(k string) {
		p.set(k)
		if p.changed != nil {
			p.changed(k)
		}
	}, p.actions)...)
}

func (p *formatPicker) open() { showMenuBy(p.w, p.button, p.menu()) }

// set shows key.
func (p *formatPicker) set(key string) {
	p.key = key
	p.show()
}

func (p *formatPicker) show() { p.button.SetText(cutName(T(p.conf().format(p.key).Name), 28)) }

// Importing a Final Draft file's format.

// importedFormat reads the format a Final Draft file brings (its element
// definitions): data is the file, fdr its being Final Draft 5–7's.
func importedFormat(data []byte, source string, isFDR bool) (rules.Preset, error) {
	read := fdx.ParseFormat
	if isFDR {
		read = fdr.ParseFormat
	}
	return read(bytes.NewReader(data), source)
}

// useImportedFormat makes an imported Final Draft file's layout the
// script's format: a file-local one ("From CSI.fdr") unless it is the
// same as a standard format, which is then the script's. It says which
// in the status line, after what came before it.
func (w *MainWindow) useImportedFormat(p rules.Preset) {
	near, dist := nearestStandard(p.Elements)
	if dist < sameAsStandard {
		w.setCarried(w.carried, near.Key)
		w.setStatus(sentence(w.statusText()) + T("Its layout is the standard %s.", T(near.Name)))
		return
	}
	c := &carriedConf{}
	if w.carried != nil {
		c.lex, c.formats = w.carried.lex, maps.Clone(w.carried.formats)
	}
	if c.formats == nil {
		c.formats = map[string][]byte{}
	}
	c.formats[p.Key] = rules.FormatFile(p)
	w.setCarried(c, p.Key)
	w.setStatus(sentence(w.statusText()) + T("It prints in its own layout, %s (nearest standard: %s): Page > Format switches.", p.Name, T(near.Name)))
}

// sentence is the status line's text ended as a sentence, with room for
// the next ("" none).
func sentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if !strings.HasSuffix(s, ".") && !strings.HasSuffix(s, ":") {
		s += "."
	}
	return s + " "
}

// importFormatOf reads the format of the Final Draft file at path and
// makes it the script's (nothing for a file whose format cannot be read:
// the script was read, it prints in the settings' format).
func (w *MainWindow) importFormatOf(path string, r io.ReadSeeker) {
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return
	}
	p, err := importedFormat(data, path, isFDRFile(path))
	if err != nil || p.Elements == nil {
		return
	}
	w.useImportedFormat(p)
}

// hasLocalFormats tells whether the script has file-local formats (Save
// As then offers .accolade, which carries them anywhere).
func (w *MainWindow) hasLocalFormats() bool { return !w.markdown && len(w.lex().localFormatKeys()) > 0 }

// Keeping them for a plain file.

// keptFormatsValue is what a plain file keeps of the script's formats
// ("" nothing): its file-local ones, and the one it uses if it is its own
// choice (ownFormat).
func (w *MainWindow) keptFormatsValue() string {
	k := keptFormats{Use: w.ownFormat}
	conf := w.lex()
	for _, key := range conf.localFormatKeys() {
		if k.Files == nil {
			k.Files = map[string]string{}
		}
		k.Files[key] = string(w.carried.formats[key])
	}
	if k.Use == "" && len(k.Files) == 0 {
		return ""
	}
	b, err := json.Marshal(k) // (a tab in a file is \t: keptFor's separator stays one)
	if err != nil {
		return ""
	}
	return string(b)
}

// keepFormatsFor keeps the script's formats for the plain file at path
// (an .accolade carries them itself: nothing kept for it).
func (w *MainWindow) keepFormatsFor(path string) {
	if path == "" || w.markdown {
		return
	}
	if carriesConf(path) {
		w.keepFor(localFormatsPref, path, "")
		return
	}
	w.keepFor(localFormatsPref, path, w.keptFormatsValue())
}

// keptFormatsOf is what is kept for the plain file at path: its
// file-local formats (nil none) and the format it uses ("" the
// settings').
func (w *MainWindow) keptFormatsOf(path string) (*carriedConf, string) {
	v := w.keptFor(localFormatsPref, path)
	if v == "" {
		return nil, ""
	}
	var k keptFormats
	if json.Unmarshal([]byte(v), &k) != nil {
		return nil, ""
	}
	var c *carriedConf
	for key, text := range k.Files {
		if formatKey(key) != key { // as a bundle's are read (readCarried)
			continue
		}
		if c == nil {
			c = &carriedConf{formats: map[string][]byte{}}
		}
		c.formats[key] = []byte(text)
	}
	return c, k.Use
}

// localFormatsNote is the Save As plan's word on the file-local formats
// for a file that is no .accolade ("" none).
func (w *MainWindow) localFormatsNote() string {
	keys := w.lex().localFormatKeys()
	if len(keys) == 0 {
		return ""
	}
	var names []string
	for _, k := range keys {
		names = append(names, w.lex().format(k).Name)
	}
	return T("its own format (%s): kept for the file on this machine; an .accolade takes it along", strings.Join(names, ", "))
}

// Copy to My Formats.

// copyToMyFormats makes the file-local format key one of one's own (the
// formats folder, for every script), with what it starts from if that is
// file-local too; one of one's own of that key already, and it is kept
// under another name. New as: then starts new scripts in it.
func (w *MainWindow) copyToMyFormats(key string) {
	conf := w.lex()
	var choices []adoptChoice
	for k := key; k != "" && conf.isLocalFormat(k) && !slices.ContainsFunc(choices, func(c adoptChoice) bool { return c.item.key == k }); {
		data := w.carried.formats[k]
		it := carriedItem{kind: "format", key: k, theirsFile: data, state: itemNew}
		c := adoptChoice{item: it, how: adoptAdd}
		if userFormat(k) || builtinFormat(k) { // (not the same: it would not be file-local)
			c.item.state, c.how, c.name = itemClash, adoptKeepBoth, bothName(it)
		}
		choices = append(choices, c)
		k = baseOf(data)
	}
	if len(choices) == 0 {
		return
	}
	renamed, err := adopt(choices)
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	mine := cmp.Or(renamed["format:"+key], key)
	w.newFormat = mine
	if w.app != nil {
		w.app.scriptFormatsChanged()
	}
	w.ribbonRefresh()
	w.refreshMenu()
	w.setStatus(T("%s is one of your formats now, for every script: File > New as: starts new scripts in it", machineLex().format(mine).Name))
}

// New as:

// newFileFormat is the format New starts a script in here: the one
// picked last (New as:), else the settings' (Preferences > Script &
// Pages), one the machine has.
func (w *MainWindow) newFileFormat() string {
	key := w.newFormat
	if key == "" && w.settings != nil {
		key = w.settings.GetString("script-format")
	}
	if !machineLex().hasFormat(key) {
		return rules.ScreenplayPreset
	}
	return key
}

// newFormatCommand chooses the format of new scripts, on the File tab's
// New group as "New as: Screenplay", beside New in:.
func newFormatCommand() *command {
	return &command{id: "set.newFormat", label: "Format for New Scripts", icon: theme.DocumentIcon,
		tip: "The format File > New and New from Structure start a script in: the standard ones and your own",
		ribbonLabelFor: func(w *MainWindow) string {
			return T("New as: %s", cutName(T(machineLex().format(w.newFileFormat()).Name), 14))
		},
		submenu: (*MainWindow).newFormatMenu}
}

// newFormatMenu is New as:'s list: the machine's formats, the one New
// starts in ticked.
func (w *MainWindow) newFormatMenu() *fyne.Menu {
	return fyne.NewMenu(T("Format for New Scripts"), w.formatMenuItems(machineLex(), w.newFileFormat(), func(k string) {
		w.newFormat = k
		w.ribbonRefresh()
		w.refreshMenu()
		w.setStatus(T("New scripts start as %s here", T(machineLex().format(k).Name)))
	}, false)...)
}
