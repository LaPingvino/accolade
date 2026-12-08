// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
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
// stored already has no folder of its own.

const draftsIndexName = draftsDir + "drafts.json"

// draftKind is a draft's kind: one saved while writing, or an issued
// revision (step 4).
const (
	kindDraft = "draft"
	kindIssue = "issue"
)

// savedDraft is one draft in the index.
type savedDraft struct {
	ID   string    `json:"id"` // its folder's name: 02-for-anna
	Name string    `json:"name"`
	Date time.Time `json:"date"`
	Kind string    `json:"kind"`
	// Colour is an issue's revision set ("Blue": lex.RevisionName), and
	// Issued the date it was issued with ("2026-11-20"), which may be
	// another than the day it was kept (revisions.go)
	Colour string `json:"colour,omitempty"`
	Issued string `json:"issued,omitempty"`
	// Text is the file holding its text, in the bundle's names; Source
	// its source's ("" none, or kept in the script itself)
	Text   string `json:"text"`
	Source string `json:"source,omitempty"`
	// Made is what an issue changed in the production block, so that
	// Withdraw Last Issue… takes back what it made and nothing else
	// (issue_undo.go); nil for a draft, an import and an issue kept
	// before Accolade noted it
	Made *issueMade `json:"made,omitempty"`
	// Withdrawn is the day an issue was marked withdrawn ("2026-12-03";
	// "" not). An issue that may have gone out is never taken out of the
	// store (issue_undo.go): withdrawn, it keeps its text, and its colour
	// is never given to other changes; it is only no longer a set of its
	// own (the open set counts from the issue before it)
	Withdrawn string `json:"withdrawn,omitempty"`
	// MergedFrom is the outside copy a merge took changes from (its
	// file's name), and Base the draft it was compared against
	// (merge.go); "" for any other draft
	MergedFrom string `json:"mergedFrom,omitempty"`
	Base       string `json:"base,omitempty"`
	// What history.toml adds (history.go): the versions it is based on,
	// the line it is on, who it came from (meOrigin: kept here) and went
	// to, and whether it was received from someone else
	Parents  []string `json:"parents,omitempty"`
	Line     string   `json:"line,omitempty"`
	From     string   `json:"from,omitempty"`
	To       string   `json:"to,omitempty"`
	Received bool     `json:"received,omitempty"`
	// Marks is the file of the marks a received version came with (a
	// revised PDF's *, an FDX's RevisionIDs: importedMarkSet), used where
	// there is no version before it to diff (revisions.go); "" none
	Marks string `json:"marks,omitempty"`
	// Document is the document beside the script this is a version of
	// (history.go's documents: a synopsis, a treatment, a source), its
	// snapshot Markdown; "" the script (or the Markdown document) itself
	Document string `json:"document,omitempty"`
	// extra are history.toml's keys for it that Accolade does not know
	extra map[string]any
	// alsoBasedOn is a second parent for history.add (a merge's: the
	// received version its changes were taken from); not kept
	alsoBasedOn string
}

// issueMade is what an issue changed in the production block besides
// its revision line.
type issueMade struct {
	// Revision is the revision line's value before ("" none)
	Revision string `json:"revision"`
	// SceneLock: the issue locked the scene numbers (the first does, if
	// they were not)
	SceneLock bool `json:"sceneLock,omitempty"`
	// PageLock: the issue wrote the page lock (locked the pages first or
	// again); PagesBefore are the lock's lines before it ("" none)
	PageLock    bool   `json:"pageLock,omitempty"`
	PagesBefore string `json:"pagesBefore,omitempty"`
}

// draftsIndex is drafts.json.
type draftsIndex struct {
	Version int          `json:"version"`
	Drafts  []savedDraft `json:"drafts"`
}

// draftsIndexIn is the drafts' index if files hold it, else "".
func draftsIndexIn(files []bundleFile) string {
	idx := ""
	for _, f := range files {
		switch f.name {
		case historyName:
			return historyName
		case draftsIndexName:
			idx = draftsIndexName
		}
	}
	return idx
}

// readDrafts are the drafts in the store, oldest first as kept (none if
// there is no index): history.toml's versions, or drafts.json's from
// before it (history.go).
func readDrafts(r extrasReader) ([]savedDraft, error) {
	h, err := readHistory(r)
	if err != nil {
		return nil, err
	}
	return h.mainVersions(), nil
}

// draftSlug is a draft's name as a folder's: letters and digits in lower
// case, accents taken off, the rest a dash; at most 40 long.
func draftSlug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFD.String(name) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if r < 128 {
				b.WriteRune(unicode.ToLower(r))
				dash = false
			} else if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
		if b.Len() >= 40 {
			break
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "draft"
	}
	return s
}

// newDraft is what to add to the store for a draft: its entry and the
// files to write (the index among them). text is the script; ext its
// text file's extension (.fountain, .md); source is the source's
// Markdown, nil for none. A text (and a source) the same as one stored is
// not stored again. With skipSame, nothing is added if the text and the
// source are both the same as a stored draft's (no files, ok false).
func newDraft(r extrasReader, name, kind string, text []byte, ext string, source []byte, now time.Time, skipSame bool) (d savedDraft, files []bundleFile, ok bool, err error) {
	return newDraftAs(r, savedDraft{Name: name, Kind: kind}, text, ext, source, now, skipSame)
}

// newDraftAs is newDraft for a draft as like is (its name, kind, an
// issue's colour and date).
func newDraftAs(r extrasReader, like savedDraft, text []byte, ext string, source []byte, now time.Time, skipSame bool) (d savedDraft, files []bundleFile, ok bool, err error) {
	h, err := readHistory(r)
	if err != nil {
		return savedDraft{}, nil, false, err
	}
	d, files = h.stored(r, like, text, ext, source, now)
	if skipSame && len(files) == 0 {
		return savedDraft{}, nil, false, nil
	}
	d = h.add(d)
	idx, err := h.files()
	if err != nil {
		return savedDraft{}, nil, false, err
	}
	return d, append(files, idx...), true, nil
}

// stored is a version as like is, with its id and its text's (and
// source's) file in the store, and the files to write for them: none for
// a text (or source) the same as one stored already. It is not in the
// history yet (add, addReceived).
func (h *history) stored(r extrasReader, like savedDraft, text []byte, ext string, source []byte, now time.Time) (d savedDraft, files []bundleFile) {
	name, kind := like.Name, like.Kind
	ds := h.Versions
	name = strings.TrimSpace(name)
	if name == "" {
		name = T("Version %d", len(ds)+1)
	}
	d = like
	d.Name, d.Date, d.Kind, d.Text, d.Source, d.Withdrawn = name, now.UTC().Truncate(time.Second), cmp.Or(kind, kindDraft), "", "", ""
	taken := map[string]bool{}
	for _, o := range ds {
		taken[o.ID] = true
	}
	base := fmt.Sprintf("%02d-%s", len(ds)+1, draftSlug(name))
	d.ID = base
	for i := 2; taken[d.ID]; i++ {
		d.ID = fmt.Sprintf("%s-%d", base, i)
	}
	// stored already? the latest first
	same := func(ref string, data []byte) bool {
		got, err := r.readExtra(ref)
		return err == nil && bytes.Equal(got, data)
	}
	for i := len(ds) - 1; i >= 0 && d.Text == ""; i-- {
		if ds[i].Text != "" && same(ds[i].Text, text) {
			d.Text = ds[i].Text
		}
	}
	for i := len(ds) - 1; i >= 0 && source != nil && d.Source == ""; i-- {
		if ds[i].Source != "" && same(ds[i].Source, source) {
			d.Source = ds[i].Source
		}
	}
	if d.Text == "" {
		d.Text = draftsDir + d.ID + "/text" + ext
		files = append(files, bundleFile{d.Text, text})
	}
	if source != nil && d.Source == "" {
		d.Source = draftsDir + d.ID + "/source.md"
		files = append(files, bundleFile{d.Source, source})
	}
	return d, files
}

// draftExt is the extension of a draft's text file.
func draftExt(markdown bool) string {
	if markdown {
		return ".md"
	}
	return ".fountain"
}

// draftLabel is how a list names a draft: its name and date.
func draftLabel(d savedDraft) string {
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
func (w *MainWindow) addDraft(name string, skipSame bool, done func(d savedDraft, added bool, err error)) {
	w.addDraftAs(name, kindDraft, "", time.Time{}, skipSame, done)
}

// addDraftAs is addDraft for a draft of a kind: an issue with its set
// (colour) and the date it is issued with (zero for a draft).
func (w *MainWindow) addDraftAs(name, kind, colour string, issued time.Time, skipSame bool, done func(d savedDraft, added bool, err error)) {
	like := savedDraft{Name: name, Kind: kind, Colour: colour}
	if !issued.IsZero() {
		like.Issued = issued.Format("2006-01-02")
	}
	w.addDraftLike(like, skipSame, done)
}

// addDraftLike is addDraft for a draft as like is (newDraftAs).
func (w *MainWindow) addDraftLike(like savedDraft, skipSame bool, done func(d savedDraft, added bool, err error)) {
	w.addDraftText(like, []byte(w.textEditor.Text()), skipSame, done)
}

// addDraftText keeps text as a version as like is (newDraftAs).
func (w *MainWindow) addDraftText(like savedDraft, text []byte, skipSame bool, done func(d savedDraft, added bool, err error)) {
	ext, src, now := draftExt(w.markdown), w.draftSource(), time.Now()
	finish := func(d savedDraft, ok bool, err error) {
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
		var d savedDraft
		var ok bool
		p := w.bundle.Path
		warn := w.warnsHighland(p, []bundleFile{{draftsIndexName, nil}})
		w.queueBundle(bundleJob{
			run: func(b *textBundle) (*textBundle, error) {
				if b == nil {
					return nil, errors.New(T("the script's bundle is gone"))
				}
				d0, files, ok0, err := newDraftAs(b, like, text, ext, src, now, skipSame)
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

// keepVersion keeps text as a version as like is (newDraftAs): in the
// bundle (written at once; warn: a .highland marked as told Highland may
// drop it), else where a plain script's extras are, a kept copy made for
// it if it has none (ensureExtrasHome). The window writes into its
// bundle through its queue (addDraftLike) but at an opening; a terminal,
// and an import, which has no bundle, write here.
func (w *docFile) keepVersion(like savedDraft, text []byte, ext string, src []byte, now time.Time, skipSame, warn bool) (savedDraft, bool, error) {
	if w.bundle != nil {
		d, files, ok, err := newDraftAs(w.bundle, like, text, ext, src, now, skipSame)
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
		return savedDraft{}, false, err
	}
	d, files, ok, err := newDraftAs(home, like, text, ext, src, now, skipSame)
	if err == nil && ok {
		err = home.dir.write(files)
	}
	return d, ok && err == nil, err
}

// writeExtras writes extras files where the script's are: into the
// bundle at once, else the plain script's home (a kept copy made if it
// has none).
func (w *docFile) writeExtras(files []bundleFile) error {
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

// withdrawnDraft is a draft taken out of the store (an issue withdrawn
// or undone: issue_undo.go), its files as they were, so that it can be
// put back as it was: kept for the session only.
type withdrawnDraft struct {
	d     savedDraft
	files []bundleFile // its text and source, read before they went
	head  bool         // it was the history's head
}

// withWithdrawn is the index to write to mark the draft id withdrawn on
// day ("" takes the mark off): nothing else changes, its files stay.
func withWithdrawn(r extrasReader, id, day string) ([]bundleFile, error) {
	return writeHistoryWith(r, func(h *history) error {
		at := slices.IndexFunc(h.Versions, func(d savedDraft) bool { return d.ID == id })
		if at < 0 {
			return fmt.Errorf(T("the drafts store has no %s"), id)
		}
		h.Versions[at].Withdrawn = day
		return nil
	})
}

// withoutDraft is what to write to take the draft id out of the store:
// the index without it (files) and the files only it named (gone; a
// text or source another draft names stays), and the draft as it was.
func withoutDraft(r extrasReader, id string) (files []bundleFile, gone []string, kept withdrawnDraft, err error) {
	h, err := readHistory(r)
	if err != nil {
		return nil, nil, kept, err
	}
	ds := h.Versions
	at := slices.IndexFunc(ds, func(d savedDraft) bool { return d.ID == id })
	if at < 0 {
		return nil, nil, kept, fmt.Errorf(T("the drafts store has no %s"), id)
	}
	kept.d = ds[at]
	if kept.d.Withdrawn != "" { // it may have gone out: never deleted (issue_undo.go)
		return nil, nil, kept, fmt.Errorf(T("%s was marked withdrawn: it may have gone out, so it stays"), kept.d.Name)
	}
	if kept.d.Kind == kindIssue && slices.ContainsFunc(ds[at+1:], func(d savedDraft) bool { return d.Kind == kindIssue }) {
		return nil, nil, kept, errLaterIssue
	}
	rest := slices.Delete(slices.Clone(ds), at, at+1)
	named := map[string]bool{}
	for _, d := range rest {
		named[d.Text], named[d.Source] = true, true
	}
	for _, f := range []string{kept.d.Text, kept.d.Source} {
		if f == "" {
			continue
		}
		data, err := r.readExtra(f)
		if err != nil {
			return nil, nil, kept, fmt.Errorf(T("could not read %s: %v"), f, err)
		}
		kept.files = append(kept.files, bundleFile{f, data})
		if !named[f] {
			gone = append(gone, f)
		}
	}
	// its own folder too, once nothing in it is left
	own := draftsDir + kept.d.ID + "/"
	if slices.ContainsFunc(gone, func(f string) bool { return strings.HasPrefix(f, own) }) &&
		!slices.ContainsFunc(rest, func(d savedDraft) bool {
			return strings.HasPrefix(d.Text, own) || strings.HasPrefix(d.Source, own)
		}) {
		gone = append(gone, own)
	}
	kept.head = h.Head == id
	h.remove(id)
	idx, err := h.files()
	if err != nil {
		return nil, nil, kept, err
	}
	return idx, gone, kept, nil
}

// draftBack is what to write to put a withdrawn draft back, last in the
// store: its files where they were if those places are free or hold the
// same, else under a folder of its own (its id taken since: a new id),
// and the index. d is the draft as it is now in the store.
func draftBack(r extrasReader, k withdrawnDraft) (d savedDraft, files []bundleFile, err error) {
	h, err := readHistory(r)
	if err != nil {
		return d, nil, err
	}
	ds := h.Versions
	d = k.d
	taken := map[string]bool{}
	for _, o := range ds {
		taken[o.ID] = true
	}
	if taken[d.ID] {
		base := fmt.Sprintf("%02d-%s", len(ds)+1, draftSlug(d.Name))
		d.ID = base
		for i := 2; taken[d.ID]; i++ {
			d.ID = fmt.Sprintf("%s-%d", base, i)
		}
	}
	for _, f := range k.files {
		got, rerr := r.readExtra(f.name)
		switch {
		case rerr == nil && bytes.Equal(got, f.data):
			continue // there as it was (another draft names it, or left)
		case errors.Is(rerr, fs.ErrNotExist) && d.ID == k.d.ID:
			files = append(files, f)
			continue
		}
		moved := draftsDir + d.ID + "/" + path.Base(f.name)
		if f.name == d.Text {
			d.Text = moved
		}
		if f.name == d.Source {
			d.Source = moved
		}
		files = append(files, bundleFile{moved, f.data})
	}
	// based on what it was based on, those still there
	var ps []string
	for _, p := range d.Parents {
		if _, ok := h.byID(p); ok {
			ps = append(ps, p)
		}
	}
	d.Parents = ps
	h.ensureLine(d.Line)
	h.Versions = append(h.Versions, d)
	if k.head {
		h.Head = d.ID
	}
	if sentOut(d) && h.Official == "" {
		h.Official = d.Line
	}
	idx, err := h.files()
	if err != nil {
		return d, nil, err
	}
	return d, append(files, idx...), nil
}
