// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"github.com/LaPingvino/lexington/mddoc"

	"github.com/LaPingvino/lexington/cite"
	"github.com/LaPingvino/lexington/syntax"
)

// Citations in a Markdown document, as Zettlr has them (LOOP.md,
// 2026-11-22): Pandoc's syntax ([@key, p. 12], @key, [-@key]) coloured
// in the editor (Lexington's syntax/cite.go); the document's library
// (Lexington's cite) read from its front matter's bibliography:, else one
// in its bundle's assets/ or beside it, else Preferences' main library;
// @ completes a key from it (cite_complete.go); the pointer over a
// citation (a tap on a phone) shows the entry; Pandoc's exports cite
// with --citeproc and the front matter's csl:.
//
// The library is watched: whenever it is looked at (the @ list, a
// hover, the References pane) and a second has passed, the file's time
// and size are compared, and a changed file (Zotero's Better BibTeX
// exporting again) is read again in the background. A file read while
// it is being written does not parse: the library read before is kept
// until it does.

// citeLibraryPref is Preferences' main library (a .json or .bib path).
const citeLibraryPref = "citation-library"

// citeCheckEvery is how often the library's file is looked at again.
const citeCheckEvery = time.Second

// citeState is the window's library: what it was found for, read from,
// and what it holds.
type citeState struct {
	key     string      // the document and its front matter's bibliography it was found for
	src     cite.Source // where it was read
	stamp   string      // the file's time and size when read
	lib     *cite.Library
	err     error // why it could not be read ("" with lib: read)
	checked time.Time
	loading bool
	changed []func() // told when what it holds changes (the @ list, the References pane)
	tipRev  uint64   // the text's revision when it last changed: a cursor moved at another is typing's, no tap (citeTipAtCursor)
}

// citeInputs is what finding the library needs, taken on the UI
// goroutine for the background's work.
type citeInputs struct {
	mddoc.Inputs
	key    string
	bundle *textBundle
}

// citeInputsFor gathers where text (the window's document) is.
func (w *docFile) citeInputsFor(text string) citeInputs {
	front := cite.FrontOf(text)
	in := citeInputs{Inputs: mddoc.Inputs{Place: cite.Place{Front: front.Bibliography}, CSL: front.CSL, NoFiles: inBrowser},
		bundle: w.bundle}
	if b := w.bundle; b != nil {
		in.Inputs.Bundle = b.ReadExtra
		in.Entries = func() []string {
			var names []string
			if es, err := b.Entries(); err == nil {
				for _, e := range es {
					names = append(names, strings.TrimPrefix(e.Name, b.Prefix))
				}
			}
			return names
		}
	}
	if w.settings != nil {
		in.Place.Main = strings.TrimSpace(w.settings.GetString(citeLibraryPref))
	}
	if !inBrowser {
		in.Place.Home, _ = os.UserHomeDir()
	}
	file := w.currentFile
	if b := w.bundle; b != nil {
		file = b.Path
	}
	if file != "" && !inBrowser {
		in.Place.Dir = filepath.Dir(file)
		in.Place.Stem = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	} else if file == "" && w.unsavedDir != "" && !inBrowser {
		in.Place.Dir = w.unsavedDir
	}
	in.key = file + "|" + front.Bibliography + "|" + in.Place.Main + "|" + front.CSL // a bundle saved again is the same (its stamp says if the library changed)
	return in
}

// stampOf is a source's time and size ("" if it cannot be seen): a
// bundle's entry is the bundle's, as read.
func (in citeInputs) stampOf(s cite.Source) string {
	if s.Bundle {
		if b := in.bundle; b != nil && !b.Zipped {
			if st, err := os.Stat(filepath.Join(b.Path, filepath.FromSlash(s.Name))); err == nil {
				return st.ModTime().String() + "/" + fmt.Sprint(st.Size())
			}
		}
		return fmt.Sprintf("%p", in.bundle)
	}
	if st, err := os.Stat(s.Name); err == nil {
		return st.ModTime().String() + "/" + fmt.Sprint(st.Size())
	}
	return ""
}

// citeFound is what the background found.
type citeFound struct {
	in    citeInputs
	src   cite.Source
	stamp string
	lib   *cite.Library
	err   error
	same  bool // the source as before, unchanged: nothing read
}

// find reads the library: the file read before again if its time or
// size changed (the same document: what it cites from is known), else
// it is found anew.
func (in citeInputs) find(prevSrc cite.Source, prevStamp string) citeFound {
	f := citeFound{in: in}
	if prevSrc.Name != "" {
		f.src, f.stamp = prevSrc, in.stampOf(prevSrc)
		if f.stamp == prevStamp {
			f.same = true
			return f
		}
		data, err := in.Read(prevSrc)
		if err == nil {
			f.lib, err = cite.Parse(prevSrc.Name, data)
		}
		f.err = err
		in.ReadStyle(f.lib)
		return f
	}
	in.Listed()
	f.src, f.lib, f.err = cite.Resolve(in.Place, in.Read)
	f.stamp = in.stampOf(f.src)
	in.ReadStyle(f.lib)
	return f
}

// citations is the window's library state, made when first asked for.
func (w *MainWindow) citations() *citeState {
	if w.cites == nil {
		w.cites = &citeState{}
		// a phone's tip on a citation said "Reading the library…": the entry now
		w.cites.changed = append(w.cites.changed, func() {
			if w.narrow && w.noteTipShown != "" {
				w.noteTipShown = "" // shown again, as it is now
				w.citeTipAtCursor()
			}
		}, func() { // the preview's citations and references, from the library as read now
			if p := w.previewPane; w.previewVisible && p != nil {
				w.updateLivePreview()
				if p.showsPages() && p.pages != nil && !w.followEdits() && p.pages.view.d != nil { // not made again by the update
					p.pages.update(p.last)
				}
			}
		})
	}
	return w.cites
}

// library is the document's library as last read (nil for none), and
// looks again in the background when it is time: the document, its
// front matter's bibliography or the file changed.
func (w *MainWindow) library() *cite.Library {
	if !w.markdown {
		return nil
	}
	st := w.citations()
	in := w.citeInputsFor(w.textEditor.Text())
	if st.loading || in.key == st.key && time.Since(st.checked) < citeCheckEvery {
		return st.lib
	}
	if in.key != st.key { // another document or library: the old one is not this one's
		st.lib, st.err, st.src, st.stamp = nil, nil, cite.Source{}, ""
	}
	st.loading, st.checked = true, time.Now()
	prevSrc, prevStamp := st.src, st.stamp
	inBackground(func() citeFound { return in.find(prevSrc, prevStamp) }, func(f citeFound) {
		st.loading, st.checked = false, time.Now()
		w.citeApply(f)
	})
	return st.lib
}

// citeApply takes what the background found.
func (w *MainWindow) citeApply(f citeFound) {
	st := w.citations()
	if cur := w.citeInputsFor(w.textEditor.Text()); cur.key != f.in.key {
		st.key = "" // the document changed meanwhile: look again next time
		return
	}
	st.key = f.in.key
	if f.same && f.src == st.src {
		return
	}
	if f.src == st.src && st.lib != nil && (f.err != nil || f.lib != nil && f.lib.Warning != "" && len(f.lib.Entries) < len(st.lib.Entries)) {
		return // being written again (half a file: unreadable, or a .bib cut short): the library before is kept
	}
	st.src, st.stamp, st.lib, st.err = f.src, f.stamp, f.lib, f.err
	for _, c := range st.changed {
		c()
	}
}

// libraryNote says where the library is, or why there is none, for the
// status bar and the References pane.
func (w *MainWindow) libraryNote() string {
	st := w.citations()
	switch {
	case st.err != nil:
		return T("The library cannot be read: %s", st.err.Error())
	case st.lib == nil && st.loading:
		return T("Reading the library…")
	case st.lib == nil:
		return T("No library: name one in the front matter (bibliography: refs.bib), put a .bib or CSL-JSON .json beside the document, or choose a main library in Preferences > Files & Sharing.")
	}
	n := len(st.lib.Entries)
	s := T("%d entries in %s.", n, st.src)
	if n == 1 {
		s = T("1 entry in %s.", st.src)
	}
	if st.lib.Warning != "" {
		s += " " + st.lib.Warning
	}
	if st.lib.StyleNote != "" {
		s += " " + st.lib.StyleNote
	}
	return s
}

// citeTipAt is the tip for offset of a Markdown text: the entries of the
// citation there ("" if offset is on none).
func (w *MainWindow) citeTipAt(text string, offset int) string {
	line, col := lineOfOffset(text, offset)
	for _, c := range syntax.Citations(line) {
		if col < c.Start || col >= c.End {
			continue
		}
		keys := c.Keys
		for _, k := range c.Keys { // over one key of several: that one
			if col >= k.Start && col < k.End {
				keys = []syntax.CiteKey{k}
			}
		}
		lib := w.library()
		var parts []string
		for _, k := range keys {
			e := lib.Get(k.Key)
			switch {
			case e != nil:
				parts = append(parts, e.Tip())
			case lib == nil:
				parts = append(parts, "@"+k.Key+": "+w.libraryNote())
			default:
				parts = append(parts, T("@%s is not in %s.", k.Key, w.citations().src.Base()))
			}
		}
		return strings.Join(parts, "\n\n")
	}
	return ""
}

// lineOfOffset is the line holding the rune offset and offset's column in it.
func lineOfOffset(text string, offset int) (string, int) {
	start, n := 0, 0
	for i, r := range text {
		if n == offset {
			break
		}
		if r == '\n' {
			start = i + 1
		}
		n++
	}
	end := strings.IndexByte(text[start:], '\n')
	if end < 0 {
		end = len(text) - start
	}
	line := text[start : start+end]
	col := offset - utf8.RuneCountInString(text[:start])
	return line, col
}

// citeTipAtCursor shows the citation's entry under the cursor on a
// phone, which has no pointer to hover with: a tap on a citation shows
// it, a tap elsewhere puts it away.
func (w *MainWindow) citeTipAtCursor() {
	if !w.markdown || !w.narrow || w.citePop != nil && w.citePop.open() {
		return
	}
	if w.textEditor.Buffer().Rev() != w.citations().tipRev { // typing moved it, not a tap (citeFollow keeps the revision)
		if w.noteTipShown != "" {
			w.showEditorTip("", fyne.Position{}, fyne.Size{})
		}
		return
	}
	tip := w.citeTipAt(w.textEditor.Text(), w.textEditor.CursorOffset())
	if tip == "" && w.noteTipShown == "" {
		return
	}
	w.showEditorTip(tip, w.textEditor.CursorPosition(), w.textEditor.CellSize())
}

// citedBody is the part of a Markdown document that is shown and
// printed (markdownBody), its citations in its style and its
// bibliography added when it has a library (lib; nil: the citations as
// written) — what the Live Preview, the page view and Accolade's own
// PDF, Word, ODT and web page show. The style is the front matter's
// csl: (a .csl file, or apa, chicago-author-date, ieee, vancouver:
// Lexington's cite/csl.go), else Accolade's own author-date one
// (style.go). Pandoc's exports cite with --citeproc and the same .csl.
func citedBody(text string, lib *cite.Library) string {
	return mdPageSetup{Lib: lib}.CitedBody(text)
}
