// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/LaPingvino/accolade/internal/structure"
	"github.com/LaPingvino/lexington/scriptdiff"
	"github.com/LaPingvino/lexington/versions"
)

// File > Merge Changes… (LOOP.md, Joop 2026-11-20): someone edits a copy
// outside Accolade — a co-writer in Highland or Final Draft, production's
// FDX, the flattened .fountain — and it comes back. The drafts store
// (drafts.go) holds the version it was made from, so the changes are
// told apart three ways (Lexington's scriptdiff's merge): theirs are offered
// in the Compare middle tab (drafts_view.go, merge_view.go), each to Take
// or Leave; ours stay; where both changed the same element both are
// shown, to pick or edit. Nothing is written until one takes a change
// and merges: then only what was taken goes in, as one undo step and a
// new draft, the script as it was kept as a draft first. Stored drafts
// and issues are never written into (the locked stages of LOOP.md's
// layers stay as they are).
//
// What an outside copy cannot carry is not counted as their change: an
// FDX has no sections, synopses or boneyard and moves a note into the
// next cue; a Clean Fountain has no source links; either may lose the
// scene numbers. Those are left out of the comparison, and a change taken
// keeps ours' (links, notes, a locked number on its heading). Accolade's
// blocks at the end (Source, Adaptation, Production, Characters, Notes:
// the cut marks among them) are ours and stay; the tags and strips follow
// their words and scenes, as after a structural move.

// outsideCopy is the copy from outside, read.
type outsideCopy struct {
	path string
	name string // its file's name, as the compare says it
	text string // in the editor's form
	// lossy: a format without Fountain's outline, boneyard and inline
	// notes (FDX)
	lossy bool
}

// outsideID stands for the outside copy among the versions to compare.
const outsideID = "\x00outside"

// mergeExtensions are the copies Compare's File… reads as a copy: the
// scripts Accolade opens, without PDF (Merge Changes… takes a PDF in
// as a received version first: mergeChangesExtensions).
func mergeExtensions() []string {
	return slices.DeleteFunc(openExtensions(), func(e string) bool { return strings.EqualFold(e, ".pdf") || strings.EqualFold(e, ".opml") })
}

// mergeChangesExtensions are the files File > Merge Changes… reads: a
// copy, or a PDF (kept as a version from their side, then merged).
func mergeChangesExtensions() []string {
	return append(mergeExtensions(), ".pdf")
}

// readOutside reads a copy of the script from outside as the editor has
// a script's text: a bundle's text (Highland's change if it made one), a
// Final Draft file converted, a plain file as opening it reads it.
func (w *docFile) readOutside(path string) (*outsideCopy, error) {
	oc := &outsideCopy{path: path, name: filepath.Base(path)}
	ext := strings.ToLower(filepath.Ext(path))
	if b, ok := bundleOf(path); ok {
		path = b
	}
	var text string
	switch {
	case ext == ".pdf":
		return nil, errors.New(T("a PDF is merged with File > Merge Changes…: it is kept as a version from their side first"))
	case isOtherExt(ext): // Fade In, Trelby, KIT Scenarist… (other_formats.go)
		t, err := readOtherFormat(oc.path, w.lex().Language(w.language))
		if err != nil {
			return nil, fmt.Errorf(T("could not read %s: %v"), oc.name, err)
		}
		text, oc.lossy = t, true
	case ext == ".fdx":
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		if text, err = importFDX(f, w.lex().Language(w.language)); err != nil {
			return nil, fmt.Errorf(T("could not read %s: %v"), oc.name, err)
		}
		oc.lossy = true
	case isBundlePath(path):
		b, content, err := readBundle(path)
		if errors.Is(err, errNotZip) && ext == ".highland" { // Fountain with Highland's name
			content, err = os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			text, _ = decodeScript(content)
			text, _ = plainFileText(path, text)
			break
		}
		if err != nil {
			return nil, err
		}
		text, _ = decodeScript(content)
		if !w.markdown {
			text, _ = bundleScriptText(b, content, text)
		}
	default:
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		text, _ = decodeScript(data)
		if !w.markdown {
			text, _ = plainFileText(path, text)
		}
	}
	if !w.markdown {
		text = withoutIndents(text, w.sceneStarts())
	}
	oc.text = text
	return oc, nil
}

// mergeOptions are how the script now, its drafts and theirs are
// compared for a merge (versions.MergeOptions): a scene heading as the
// script's language has them, its end blocks left out.
func (w *docFile) mergeOptions(theirs string, lossy bool) scriptdiff.MergeOptions {
	var heading func(string) bool
	if w.markdown {
		heading = func(l string) bool { return strings.HasPrefix(l, "#") }
	} else {
		starts := w.sceneStarts()
		heading = func(l string) bool { return isSceneHeadingIn(l, starts) || strings.HasPrefix(l, "# ") }
	}
	return versions.MergeOptions(theirs, lossy, w.markdown, heading, bodyEndByte)
}

// mergeBase is the version theirs was most likely made from
// (versions.FindBase), the drafts read from the store as the editor
// reads a script.
func (w *docFile) mergeBase(drafts []versions.Version, theirs, ours string, o scriptdiff.MergeOptions) string {
	home := w.extrasHome()
	return versions.FindBase(drafts, func(d versions.Version) (string, bool) {
		data, err := home.ReadExtra(d.Text)
		if err != nil {
			return "", false
		}
		text, _ := decodeScript(data)
		return text, true
	}, theirs, ours, o)
}

// mergeChanges is File > Merge Changes…: a file to merge, chosen.
func (w *MainWindow) mergeChanges() {
	w.chooseFile(mergeChangesExtensions(), w.mergeFrom)
}

// mergeFrom merges the copy at path: read, its base found, compared. A
// PDF is no copy to compare as it is (its text read back from pages):
// it is kept as a version from their side (Import as Version), and its
// changes are merged from that version (Merge into Now…).
func (w *MainWindow) mergeFrom(path string) {
	if strings.EqualFold(filepath.Ext(path), ".pdf") {
		w.mergePDF(path)
		return
	}
	oc, err := w.readOutside(path)
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	w.afterBundleWrites(func() {
		ds, err := versions.ReadMain(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		slices.Reverse(ds) // newest first
		base := w.mergeBase(ds, oc.text, w.textEditor.Text(), w.mergeOptions(oc.text, oc.lossy))
		showMerge(w, ds, base, oc)
	})
}

// applyMerge puts what was taken into the script (mergeIn), the window
// keeping its drafts through its bundle's queue.
func (w *MainWindow) applyMerge(ms *versions.MergeState, done func(error)) {
	mergeIn(w, ms, func(like versions.Version, skipSame bool, done func(error)) {
		w.addDraftLike(like, skipSame, func(_ versions.Version, _ bool, err error) { done(err) })
	}, done)
}

// draftKeeper keeps the script now as a version like like (skipSame: not
// if one holds it already); done gets the error.
type draftKeeper func(like versions.Version, skipSame bool, done func(error))

// mergeIn puts what was taken into s's script: the script as it is kept
// as a draft first (unless one holds it), the text changed in one undo
// step with the extras following, and kept as a new draft (keep keeps
// them: the window's queue, the terminal's at once). done (may be nil)
// gets the error.
func mergeIn(s session, ms *versions.MergeState, keep draftKeeper, done func(error)) {
	finish := func(err error) {
		if done != nil {
			done(err)
		}
	}
	e := s.scriptEditor()
	text := e.Text()
	after, lineMap, pos, err := ms.Apply(text)
	if err != nil {
		finish(errors.New(T(err.Error()))) // versions' errors, in the interface's language
		return
	}
	n := ms.Taken()
	keep(ms.BeforeVersion(), true, func(err error) {
		if err != nil {
			finish(err)
			return
		}
		if e.Text() != text {
			finish(errors.New(T(versions.ErrChanged.Error())))
			return
		}
		applyMergedIn(s, text, after, lineMap, pos, T("Merged %s from %s, kept as a new draft", TN(n, "%d change", "%d changes"), ms.From))
		keep(ms.MergedVersion(), false, finish)
	})
}

// applyMerged puts a merge's text (Merge.Apply's, with its lines' map)
// into the script as one undo step, the extras following, the cursor on
// the first line that changed: Merge into Now's, and the Revision tab's
// Take Theirs (revision_diffs.go).
func (w *MainWindow) applyMerged(text, after string, lineMap, pos []int, msg string) {
	applyMergedIn(w, text, after, lineMap, pos, msg)
}

// applyMergedIn is applyMerged in either front end.
func applyMergedIn(s session, text, after string, lineMap, pos []int, msg string) {
	first := 0
	for first < len(lineMap) && lineMap[first] == first {
		first++
	}
	lines := strings.Split(after, "\n")
	first = min(first, len(lines)-1)
	res := structure.Result{Lines: lines, Map: lineMap, Pos: pos, First: first, Last: first, Msg: msg}
	if w, ok := s.(*MainWindow); ok { // the window's: a part open alone follows
		w.applyStruct(text, res, false, -1, 0)
		return
	}
	applyStructIn(s, text, res, false, -1, 0)
}

// The take/leave choices, as both front ends make them: the merge's
// (versions.MergeState).

// takeSceneOf takes every change in scene si but the edited ones (Take
// All From This Scene), and says so.
func takeSceneOf(ms *versions.MergeState, si int) string {
	if !ms.TakeScene(si) {
		return ""
	}
	return T("Took all from %s", cmpTitle(ms.M.Scenes[si].Heading))
}

// mergeLabel is Merge Taken's label, with how many are taken.
func mergeLabel(ms *versions.MergeState) string {
	if n := ms.Taken(); n > 0 {
		return T("Merge %s", TN(n, "%d Taken Change", "%d Taken Changes"))
	}
	return T("Merge Taken Changes")
}

// prepareMerge reads the copy at path and finds its base among the
// versions (newest first) and the script now (ours): the merge to show,
// computed (File > Merge Changes… in a terminal; the window computes it
// in its Compare tab, in the background). baseText reads a version.
func (w *docFile) prepareMerge(path, ours string, drafts []versions.Version, baseText func(versions.Version) (string, error)) (*versions.MergeState, error) {
	oc, err := w.readOutside(path)
	if err != nil {
		return nil, err
	}
	o := w.mergeOptions(oc.text, oc.lossy)
	baseID := w.mergeBase(drafts, oc.text, ours, o)
	base := ours
	for _, d := range drafts {
		if d.ID == baseID {
			if base, err = baseText(d); err != nil {
				return nil, err
			}
			break
		}
	}
	return versions.NewMergeState(oc.name, baseID, "", baseID+"\x00"+outsideID, base, ours, oc.text, oc.lossy, o), nil
}

// prepareVersionMerge prepares a versions.MergeState for taking changes from
// version d into ours (Merge into Now…, and a PDF merged in the
// terminal).
func (w *docFile) prepareVersionMerge(ours string, h *versions.History, d versions.Version) (*versions.MergeState, error) {
	home := w.extrasHome()
	data, err := home.ReadExtra(d.Text)
	if err != nil {
		return nil, err
	}
	theirs, _ := decodeScript(data)
	baseID := ""
	if len(d.Parents) > 0 {
		baseID = d.Parents[0]
	} else {
		baseID = w.guessBaseText(h, ours, theirs)
	}
	base := ours
	if baseID != "" {
		if bd, ok := h.ByID(baseID); ok {
			if bdata, err := home.ReadExtra(bd.Text); err == nil {
				base, _ = decodeScript(bdata)
			}
		}
	}
	o := w.mergeOptions(theirs, true)
	return versions.NewMergeState(d.Name, baseID, d.ID, baseID+"\x00"+d.ID, base, ours, theirs, true, o), nil
}
