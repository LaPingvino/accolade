// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"errors"
	"time"

	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/versions"
)

// Drafts (LOOP.md, Joop 2026-11-20): earlier versions of the script, and
// of its source, kept with it so one can go back. Collaboration > Save Draft…
// keeps the script as it is now under a name, at any time (before a lock
// too); Collaboration > Drafts… lists them, compares two (or one with the script
// now: drafts_view.go) and restores one as a new draft, never
// overwriting. Production's issues (White, Blue …, PRODUCTION step 4)
// will be drafts of the kind "issue", in the same store.
//
// The store is among the script's extras (extras.go):
//
//	assets/drafts/drafts.json            the index
//	assets/drafts/01-first-draft/text.fountain
//	assets/drafts/02-for-anna/text.fountain
//	assets/drafts/02-for-anna/source.md  the source, when it changed
//
// The index names each draft's text and source by their files, so a text
// (or a source) the same as one stored already is not stored again: the
// new draft names the one there. A draft whose text and source are both
// stored already has no folder of its own. The store itself (history.toml,
// keeping a version, taking one out) is Lexington's versions package;
// this file keeps the window's side of it.

// draftLabel is how a list names a draft: its name and date.
func draftLabel(d versions.Version) string {
	return d.Name + " · " + d.Date.Local().Format("2 Jan 2006 15:04")
}

// draftSource is the source to keep with a draft: its Markdown, nil when
// there is none or it is kept in the script (the text holds it then).
func (w *MainWindow) draftSource() []byte { return draftSourceOf(w.sourceRef(), w.sourceText) }

// draftSourceOf is the source r names, as a version keeps it (nil: none,
// or the one in the script).
func draftSourceOf(r sourceRef, read func(sourceRef) (string, error)) []byte {
	if r.Origin == sourceNone || r.Origin == sourceInside {
		return nil
	}
	md, err := read(r)
	if err != nil {
		return nil
	}
	return []byte(md)
}

// addDraft keeps the script as it is now as a draft named name (with
// skipSame, not if a draft holds it already); done (may be nil) gets the
// draft and whether one was added, on the UI goroutine. In a bundle it is
// written in the background (bundle_queue.go); a plain script's go to its
// kept copy or its folder (extras.go), a kept copy made if it has none.
func (w *MainWindow) addDraft(name string, skipSame bool, done func(d versions.Version, added bool, err error)) {
	w.addDraftAs(name, versions.KindDraft, "", time.Time{}, skipSame, done)
}

// addDraftAs is addDraft for a draft of a kind: an issue with its set
// (colour) and the date it is issued with (zero for a draft).
func (w *MainWindow) addDraftAs(name, kind, colour string, issued time.Time, skipSame bool, done func(d versions.Version, added bool, err error)) {
	like := versions.Version{Name: name, Kind: kind, Colour: colour}
	if !issued.IsZero() {
		like.Issued = issued.Format("2006-01-02")
	}
	w.addDraftLike(like, skipSame, done)
}

// addDraftLike is addDraft for a draft as like is (versions.NewAs).
func (w *MainWindow) addDraftLike(like versions.Version, skipSame bool, done func(d versions.Version, added bool, err error)) {
	w.addDraftText(like, []byte(w.textEditor.Text()), skipSame, done)
}

// addDraftText keeps text as a version as like is (versions.NewAs).
func (w *MainWindow) addDraftText(like versions.Version, text []byte, skipSame bool, done func(d versions.Version, added bool, err error)) {
	ext, src, now := versions.Ext(w.markdown), w.draftSource(), time.Now()
	finish := func(d versions.Version, ok bool, err error) {
		if ok {
			w.revisionGen++        // the history read again (historyNow)
			if w.versions != nil { // the Versions view shows it (versions_view.go)
				w.versions.refresh()
			}
		}
		if done != nil {
			done(d, ok, err)
		}
	}
	if w.bundle != nil {
		var d versions.Version
		var ok bool
		p := w.bundle.Path
		warn := w.warnsHighland(p, []lb.File{{Name: versions.IndexName, Data: nil}})
		w.queueBundle(bundleJob{
			run: func(b *textBundle) (*textBundle, error) {
				if b == nil {
					return nil, errors.New(T("the script's bundle is gone"))
				}
				d0, files, ok0, err := versions.NewAs(b, like, text, ext, src, now, skipSame)
				if err != nil || !ok0 {
					return b, err
				}
				nb, err := saveBundleFiles(b, files, warn)
				if err == nil {
					d, ok = d0, true
				}
				return nb, err
			},
			done: func(err error) {
				if err == nil && ok && warn {
					w.highlandWarning(p)
				}
				finish(d, ok, err)
			},
		})
		return
	}
	d, ok, err := w.keepVersion(like, text, ext, src, now, skipSame, false)
	finish(d, ok, err)
}

// keepVersion keeps text as a version as like is (versions.NewAs): in the
// bundle (written at once; warn: a .highland marked as told Highland may
// drop it), else where a plain script's extras are, a kept copy made for
// it if it has none (ensureExtrasHome). The window writes into its
// bundle through its queue (addDraftLike) but at an opening; a terminal,
// and an import, which has no bundle, write here.
func (w *docFile) keepVersion(like versions.Version, text []byte, ext string, src []byte, now time.Time, skipSame, warn bool) (versions.Version, bool, error) {
	if w.bundle != nil {
		d, files, ok, err := versions.NewAs(w.bundle, like, text, ext, src, now, skipSame)
		if err != nil || !ok {
			return d, false, err
		}
		nb, err := saveBundleFiles(w.bundle, files, warn)
		if err != nil {
			return d, false, err
		}
		w.bundle = nb
		return d, true, nil
	}
	home, err := w.ensureExtrasHome()
	if err != nil {
		return versions.Version{}, false, err
	}
	d, files, ok, err := versions.NewAs(home, like, text, ext, src, now, skipSame)
	if err == nil && ok {
		err = home.dir.write(files)
	}
	return d, ok && err == nil, err
}

// writeExtras writes extras files where the script's are: into the
// bundle at once, else the plain script's home (a kept copy made if it
// has none).
func (w *docFile) writeExtras(files []lb.File) error {
	if w.bundle != nil {
		nb, err := saveBundleFiles(w.bundle, files, false)
		if err == nil {
			w.bundle = nb
		}
		return err
	}
	home, err := w.ensureExtrasHome()
	if err != nil {
		return err
	}
	return home.dir.write(files)
}

// ensureExtrasHome is a plain script's extras' home, a kept copy made
// for it if it has none yet.
func (w *docFile) ensureExtrasHome() (extrasHome, error) {
	home := w.extrasHome()
	if home.kind != extrasNone {
		return home, nil
	}
	dir, err := newKeptExtras(cmp.Or(w.currentFile, w.suggestedName, w.untitledName()))
	if err != nil {
		return home, err
	}
	w.rememberExtras(w.currentFile, string(dir))
	if w.currentFile == "" && w.keepUnsaved != nil {
		w.keepUnsaved() // the browser's reload keeps them with the script
	}
	return extrasHome{kind: extrasKept, dir: dir}, nil
}
