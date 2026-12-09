// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/LaPingvino/lexington/fountain"
)

// Where a script's source is kept, in layers, looked for in this order:
//
//  1. Inside the script: a boneyard block at its end, before the notes,
//     "/* Source … */" (Adaptation > Keep Source in the Script, off by
//     default). Other Fountain apps ignore a boneyard, so one .fountain
//     file carries the script and its source anywhere.
//  2. In the bundle, when the script is a TextBundle (.textbundle,
//     .textpack, .highland, .accolade; bundle.go): assets/source.md (or the entry
//     Accolade's key in info.json names, or a source.md beside the text).
//     The bundle carries it wherever it goes; Choose Source puts the
//     source there for such a script, and edits are written into it.
//  3. A copy Accolade keeps: Adaptation > Choose Source… reads a Markdown file
//     (or a Word, OpenDocument, web page or text file, through
//     Lexington's prose) and keeps it as Markdown in Accolade's own folder,
//     remembered per script in settings.json ("source-files", as
//     doctype.go keeps document types). On the desktop the folder is the
//     app's data folder; in the browser, which has no folder of the
//     user's (an opened file is an upload), the settings folder, which
//     the page keeps (web/index.html's memfsPersist). Adaptation > Save Source
//     As… gets it out again.
//  4. Beside the script, on the desktop: story.md (or .markdown) next to
//     story.fountain.
//
// The pane says which one is in use.

// sourceOrigin is where a source is kept.
type sourceOrigin int

const (
	sourceNone   sourceOrigin = iota
	sourceInside              // in the script
	sourceBundle              // in the script's bundle
	sourceKept                // a copy Accolade keeps (or a file chosen for the script)
	sourceBeside              // the file beside the script
)

// sourceRef is a script's source: where it is, and its file (for
// sourceKept and sourceBeside) or its entry in the bundle (sourceBundle).
type sourceRef struct {
	Origin sourceOrigin
	Path   string
	Entry  string
}

// describe is how the pane names it.
func (r sourceRef) describe() string {
	switch r.Origin {
	case sourceInside:
		return T("Kept in the script")
	case sourceBundle:
		return T("%s · in the bundle", path.Base(r.Entry))
	case sourceKept:
		if strings.HasPrefix(r.Path, keptSourcesDir()+string(filepath.Separator)) {
			return T("%s · kept by Accolade", filepath.Base(r.Path))
		}
		return T("%s · chosen", filepath.Base(r.Path))
	case sourceBeside:
		return T("%s · beside the script", filepath.Base(r.Path))
	}
	return T("Source")
}

// sourceMarks are the source block's, as the notes block's (notes.go).
var sourceMarks = endMarks(fountain.EndSource)

// sourceBlock is the source kept in the script: the block closing just
// before the notes (or at the end), or before the adaptation block
// there (adaptation.go); where it is, in runes, from the blank lines
// before it to what follows, and the Markdown.
func sourceBlock(text string) (start, end int, md string, ok bool) {
	b, _ := tailBlocks(text)
	if !b.ok {
		return 0, 0, "", false
	}
	return b.start, b.end, b.md, true // its last line ending as a file's
}

// withSourceBlock is the edit that puts md in the script as its source
// block (replacing one there): where (runes) and what.
func withSourceBlock(text, md string) (start, end int, block string) {
	if s, e, _, ok := sourceBlock(text); ok {
		start, end = s, e
	} else {
		end = notesStart(text)
		start = len([]rune(strings.TrimRight(string([]rune(text)[:end]), "\n")))
	}
	block = strings.TrimRight(sourceMarks.text(md), "\n")
	if end == len([]rune(text)) { // no notes after it: the script ends with a new line
		block += "\n"
	}
	return start, end, block
}

// keptSourcesDir is the folder of the sources Accolade keeps: the app's
// data folder on the desktop ($XDG_DATA_HOME/accolade, or
// ~/.local/share/accolade on Linux; beside the settings elsewhere), the
// kept settings folder in the browser.
func keptSourcesDir() string {
	if !inBrowser {
		if d := os.Getenv("XDG_DATA_HOME"); d != "" {
			return filepath.Join(d, "accolade", "sources")
		}
		if runtime.GOOS == "linux" {
			if home, err := os.UserHomeDir(); err == nil {
				return filepath.Join(home, ".local", "share", "accolade", "sources")
			}
		}
	}
	return filepath.Join(getConfigDir(), "sources")
}

// keepSourceCopy keeps md as a source in Accolade's folder, as name
// (its extension made .md, a screenplay's .fountain), in a folder of its
// own so the name stays what it was (Save Source As offers it).
func keepSourceCopy(name, md string) (string, error) {
	ext := ".md"
	if strings.EqualFold(filepath.Ext(name), ".fountain") {
		ext = ".fountain"
	}
	name = strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)) + ext
	dir := filepath.Join(keptSourcesDir(), strconv.FormatInt(time.Now().UnixNano(), 36))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, name)
	return p, writeFileAtomic(p, []byte(md))
}

// sourceEntry is how a script's source is remembered in the settings.
func sourceEntry(script, source string) string { return script + "\t" + source }

// companionOf is the Markdown file with a script's name beside it
// (story.fountain: story.md, else story.markdown), if there is one.
func companionOf(script string) string {
	if script == "" {
		return ""
	}
	base := strings.TrimSuffix(script, filepath.Ext(script))
	for _, ext := range []string{".md", ".markdown", ".MD"} {
		if p := base + ext; p != script {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}

// chosenSource is the source file remembered for a script, if any.
func (w *docFile) chosenSource(script string) string {
	if script == "" {
		return w.unsavedSource
	}
	if w.settings == nil {
		return ""
	}
	script = absPath(script)
	for _, e := range w.settings.GetStringSlice("source-files") {
		if s, ok := strings.CutPrefix(e, script+"\t"); ok {
			return s
		}
	}
	return ""
}

// sourceRef is the window's script's source, looked for in the layers'
// order; none for a Markdown document, which is a source itself.
func (w *MainWindow) sourceRef() sourceRef {
	entry, _ := w.bundleSource()
	return w.sourceRefIn(w.textEditor.Text(), entry)
}

// sourceRefIn is the source of the script whose text is text, its
// bundle's source entry (a write under way's) entry ("" none), looked
// for in the layers' order: a window's or a terminal's alike.
func (w *docFile) sourceRefIn(text, entry string) sourceRef {
	if w.markdown {
		return sourceRef{}
	}
	if _, _, _, ok := sourceBlock(text); ok {
		return sourceRef{Origin: sourceInside}
	}
	if entry != "" {
		return sourceRef{Origin: sourceBundle, Entry: entry}
	}
	if s := w.chosenSource(w.currentFile); s != "" {
		if _, err := os.Stat(s); err == nil {
			return sourceRef{Origin: sourceKept, Path: s}
		}
	}
	if c := companionOf(w.currentFile); c != "" {
		return sourceRef{Origin: sourceBeside, Path: c}
	}
	return sourceRef{}
}

// rememberSource keeps the source file for a script ("" forgets it).
func (w *docFile) rememberSource(script, source string) {
	if script == "" {
		w.unsavedSource = source
		return
	}
	if w.settings == nil {
		return
	}
	script = absPath(script)
	if source != "" {
		source = absPath(source)
	}
	var list []string
	if source != "" {
		list = append(list, sourceEntry(script, source))
	}
	old := w.settings.GetStringSlice("source-files")
	for _, e := range old {
		if !strings.HasPrefix(e, script+"\t") && len(list) < maxDocumentTypes {
			list = append(list, e)
		}
	}
	if len(list) == 0 && len(old) == 0 {
		return
	}
	w.settings.SetStringSlice("source-files", list)
	_ = w.settings.Save()
}

// forgetUnsavedSource lets go of the source of a script not saved yet,
// when another document takes the window's place (New, an import): it
// was that script's, not the next one's.
func (w *MainWindow) forgetUnsavedSource() {
	w.forgetUnsavedExtras() // and its drafts (extras.go)
	if old := w.unsavedSource; old != "" {
		w.unsavedSource = ""
		w.dropKeptCopy(old)
	}
}

// sourceAfterRename keeps a script's source through a rename or Save As:
// the old name's remembered source, or the file beside the old name,
// becomes the new name's, unless the new name has one beside it.
func (w *docFile) sourceAfterRename(oldPath, newPath string) {
	if newPath == "" || (oldPath != "" && absPath(oldPath) == absPath(newPath)) {
		return
	}
	if j := w.relocating; j != nil && j.carried {
		return // into the new bundle: its own (relocate.go)
	}
	source := w.chosenSource(oldPath)
	if source == "" {
		source = companionOf(oldPath)
	} else if !w.oldGoes(oldPath) && strings.HasPrefix(source, keptSourcesDir()+string(filepath.Separator)) {
		// Save As: a copy of its own, the old file keeping its
		if md, err := os.ReadFile(source); err == nil {
			if kept, err := keepSourceCopy(filepath.Base(source), string(md)); err == nil {
				w.rememberSource(newPath, kept)
				return
			}
		}
	}
	if oldPath != "" {
		w.rememberSource(oldPath, "")
	} else {
		w.unsavedSource = ""
	}
	if source != "" && companionOf(newPath) == "" {
		w.rememberSource(newPath, source)
	}
}

// oldGoes tells whether a script's old file goes as it gets a new name:
// a rename (relocate.go), or it is gone already; not a Save As.
func (w *docFile) oldGoes(oldPath string) bool {
	if oldPath == "" {
		return true
	}
	if j := w.relocating; j != nil {
		return j.rename
	}
	_, err := os.Stat(oldPath)
	return err != nil
}

// useSource makes a file the script's source: read as Markdown
// (toMarkdown: Markdown and text as they are, Word, OpenDocument and web
// pages converted), put in the script's bundle, else kept in Accolade's
// folder and remembered.
func (w *MainWindow) useSource(path string) error {
	md, _, _, err := toMarkdown(path)
	if err != nil {
		return err
	}
	return w.useSourceText(path, md)
}

// useSourceText makes md, read from path, the script's source (the
// ribbon's Adaptation tab comes with it).
func (w *MainWindow) useSourceText(path, md string) (err error) {
	defer func() {
		if err == nil {
			w.ribbonRefresh()
			w.shareSourceAnew() // shared: the new source goes to the peers (collab_source.go)
		}
	}()
	if w.bundle != nil {
		return w.saveBundleSource(md)
	}
	if err := w.keepChosenCopy(path, md); err != nil {
		return err
	}
	if inBrowser && w.currentFile == "" {
		w.keepDraft() // a reload keeps the source with the script
	}
	return nil
}

// keepChosenCopy keeps md, the source chosen from path, as a copy
// Accolade keeps for the script (not a bundle's), the one kept before
// dropped once no script has it.
func (w *docFile) keepChosenCopy(path, md string) error {
	old := w.chosenSource(w.currentFile)
	kept, err := keepSourceCopy(filepath.Base(path), md)
	if err != nil {
		return fmt.Errorf(T("could not keep the source: %v"), err)
	}
	w.rememberSource(w.currentFile, kept)
	w.dropKeptCopy(old)
	return nil
}

// dropKeptCopy deletes a source copy Accolade kept, once no script has it
// (a novel per copy soon filled the browser's storage).
func (w *docFile) dropKeptCopy(p string) {
	dir := keptSourcesDir() + string(filepath.Separator)
	if p == "" || !strings.HasPrefix(p, dir) || p == w.unsavedSource {
		return
	}
	if w.settings != nil {
		for _, e := range w.settings.GetStringSlice("source-files") {
			if strings.HasSuffix(e, "\t"+p) {
				return
			}
		}
	}
	if folder := filepath.Dir(p); folder+string(filepath.Separator) != dir {
		os.RemoveAll(folder) // its own folder (keepSourceCopy)
	} else {
		os.Remove(p)
	}
}

// sourceText is the source's Markdown as it is now: an open source
// document's (document.go), being edited, else as its home has it.
func (w *MainWindow) sourceText(r sourceRef) (string, error) {
	if d := w.srcDoc; d != nil && d.ref == r {
		return d.Text(), nil
	}
	return w.homeSourceText(r)
}

// homeSourceText is the source's Markdown as its home has it.
func (w *MainWindow) homeSourceText(r sourceRef) (string, error) {
	switch r.Origin {
	case sourceBundle: // decoded once per bundle as read (the pane asks on every cursor move)
		_, raw := w.bundleSource()
		if c := &w.bundleSrc; c.ok && len(c.raw) == len(raw) && (len(raw) == 0 || &c.raw[0] == &raw[0]) {
			return c.text, nil
		}
		text, _ := decodeScript(raw)
		w.bundleSrc.raw, w.bundleSrc.text, w.bundleSrc.ok = raw, text, true
		return text, nil
	}
	return w.docFile.homeSourceIn(r, w.textEditor.Text(), nil)
}

// homeSourceIn is the source's Markdown as its home has it, for the
// script whose text is text, its bundle's source holding raw.
func (w *docFile) homeSourceIn(r sourceRef, text string, raw []byte) (string, error) {
	switch r.Origin {
	case sourceInside:
		_, _, md, _ := sourceBlock(text)
		return md, nil
	case sourceBundle:
		md, _ := decodeScript(raw)
		return md, nil
	case sourceKept, sourceBeside:
		data, err := os.ReadFile(r.Path)
		md, _ := decodeScript(data)
		return md, err
	}
	return "", nil
}

// saveBundleSource writes md as the source in the script's bundle (the
// text in the bundle as it was saved last), in the background
// (bundle_queue.go); meanwhile the source is md already.
func (w *MainWindow) saveBundleSource(md string) error {
	entry, _ := w.bundleSource()
	p := &pendingSource{entry: cmp.Or(entry, bundleSourceName), raw: []byte(md)}
	w.srcPending = p
	name := filepath.Base(w.bundle.Path)
	w.queueBundle(bundleJob{
		run: func(b *textBundle) (*textBundle, error) {
			if b == nil {
				return nil, errors.New(T("no bundle"))
			}
			return saveBundleSource(b, p.raw)
		},
		done: func(err error) {
			if w.srcPending == p {
				w.srcPending = nil
			}
			if err != nil && w.fyneWindow != nil {
				showErrorDialog(fmt.Errorf(T("could not write the source into %s: %v"), name, err), w.fyneWindow)
			}
		},
	})
	return nil
}

// pendingSource is a source being written into the bundle.
type pendingSource struct {
	entry string
	raw   []byte
}

// bundleSource is the bundle's source: its entry ("" none) and what it
// holds, a write under way included.
func (w *MainWindow) bundleSource() (string, []byte) {
	if w.bundle == nil {
		return "", nil
	}
	if p := w.srcPending; p != nil {
		return p.entry, p.raw
	}
	return w.bundle.source, w.bundle.srcText
}

// sourceNameKey is a file name as a link's is compared: its base, without its
// extension (story.md, story.html: a link written for the exported page
// is the source's too), in lower case.
func sourceNameKey(name string) string {
	name = path.Base(filepath.ToSlash(name))
	return strings.ToLower(strings.TrimSuffix(name, path.Ext(name)))
}

// sourceNames are the names a link's file part may give the script's
// source (textfrag.go): the one in use, and those of every layer that
// has one (the file beside the script, the bundle's entry, the one
// chosen). One source for now: a link naming another is read against it.
func (w *MainWindow) sourceNames(r sourceRef) map[string]bool {
	names := map[string]bool{sourceNameKey(w.sourceName(r)): true}
	if c := companionOf(w.currentFile); c != "" {
		names[sourceNameKey(c)] = true
	}
	if entry, _ := w.bundleSource(); entry != "" {
		names[sourceNameKey(entry)] = true
	}
	if s := w.chosenSource(w.currentFile); s != "" {
		names[sourceNameKey(s)] = true
	}
	return names
}

// sourceName is the name Save Source As offers.
func (w *docFile) sourceName(r sourceRef) string {
	if r.Path != "" {
		return filepath.Base(r.Path)
	}
	if r.Entry != "" {
		return path.Base(r.Entry)
	}
	name := cmp.Or(w.currentFile, w.suggestedName, w.untitledName())
	return strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)) + ".md"
}

// keepSourceInside moves the source into the script (on) or out of it
// into a copy Accolade keeps (off); each one edit, undone as one.
func (w *MainWindow) keepSourceInside(on bool) error {
	err := keepSourceInsideIn(w, on, w.saveBundleSource)
	w.refreshMenu() // Keep Source in the Script, checked
	return err
}

// keepSourceInsideIn moves f's source into its script (on) or out of it
// into a copy Accolade keeps, or its bundle (saveBundle writes it there);
// each one edit, undone as one.
func keepSourceInsideIn(f sourceFront, on bool, saveBundle func(md string) error) error {
	r := f.sourceRef()
	e := f.scriptEditor()
	w := f.doc()
	if on {
		if r.Origin == sourceInside {
			return nil
		}
		if r.Origin == sourceNone {
			return fmt.Errorf(T("the script has no source yet: %s first"), f.sourceWhere())
		}
		md, err := f.sourceText(r)
		if err != nil {
			return err
		}
		start, end, block := withSourceBlock(e.Text(), md)
		e.Replace(start, end, block)
		return nil
	}
	if r.Origin != sourceInside {
		return nil
	}
	md, _ := f.sourceText(r)
	kept := w.chosenSource(w.currentFile)
	if w.bundle != nil { // out into the bundle
		if err := saveBundle(md); err != nil {
			return err
		}
	} else if !strings.HasPrefix(kept, keptSourcesDir()+string(filepath.Separator)) { // a copy of its own
		var err error
		if kept, err = keepSourceCopy(w.sourceName(r), md); err != nil {
			return fmt.Errorf(T("could not keep the source: %v"), err)
		}
	} else if err := writeFileAtomic(kept, []byte(md)); err != nil {
		return err
	}
	if w.bundle == nil {
		w.rememberSource(w.currentFile, kept)
	}
	start, end, _, _ := sourceBlock(e.Text())
	tail := ""
	if end == len([]rune(e.Text())) {
		tail = "\n"
	}
	e.Replace(start, end, tail)
	return nil
}
