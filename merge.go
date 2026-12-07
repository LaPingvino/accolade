// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/LaPingvino/accolade/internal/scriptdiff"
	"github.com/LaPingvino/accolade/internal/structure"
)

// File > Merge Changes… (LOOP.md, Joop 2026-11-20): someone edits a copy
// outside Accolade — a co-writer in Highland or Final Draft, production's
// FDX, the flattened .fountain — and it comes back. The drafts store
// (drafts.go) holds the version it was made from, so the changes are
// told apart three ways (internal/scriptdiff's merge): theirs are offered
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

// mergeCarried is what the outside copy carries of what Accolade writes:
// what it has none of is left out of the comparison.
type mergeCarried struct {
	links, notes, numbers, outline bool
}

var (
	mergeLinkRe   = regexp.MustCompile(`(?s)\s?\[\[from:.*?\]\]`)
	mergeNoteRe   = regexp.MustCompile(`(?s)\s?\[\[.*?\]\]`)
	mergeNumberRe = regexp.MustCompile(`\s+#[\p{L}\p{N}.\-]+#\s*$`)
)

// carriedBy is what text carries; a lossy copy (FDX) has no outline,
// boneyard or notes of its own: what it brings is not Fountain's.
func carriedBy(text string, lossy bool, isHeading func(string) bool) mergeCarried {
	c := mergeCarried{links: strings.Contains(text, "[[from:"), notes: !lossy && strings.Contains(text, "[[")}
	for _, e := range scriptdiff.Split(text, isHeading) {
		first, _, _ := strings.Cut(e.Text, "\n")
		if e.Heading && mergeNumberRe.MatchString(first) {
			c.numbers = true
		}
		if !lossy && outlineElement(e.Text) {
			c.outline = true
		}
	}
	return c
}

// outlineElement: a section, a synopsis or a boneyard.
func outlineElement(s string) bool {
	return strings.HasPrefix(s, "#") || strings.HasPrefix(s, "=") || strings.HasPrefix(s, "/*")
}

// mergeOptions are how the script now, its drafts and theirs are
// compared for a merge.
func (w *docFile) mergeOptions(theirs string, lossy bool) scriptdiff.MergeOptions {
	var heading func(string) bool
	if w.markdown {
		heading = func(l string) bool { return strings.HasPrefix(l, "#") }
	} else {
		starts := w.sceneStarts()
		heading = func(l string) bool { return isSceneHeadingIn(l, starts) || strings.HasPrefix(l, "# ") }
	}
	c := carriedBy(theirs, lossy, heading)
	o := scriptdiff.MergeOptions{IsHeading: heading, Key: mergeKey(c, w.markdown), Carry: mergeCarry(c)}
	if !w.markdown {
		o.Body = bodyEndByte
	}
	return o
}

// mergeKey is an element as compared: without what the copy does not
// carry, its spaces as one; "" for what it cannot carry at all.
func mergeKey(c mergeCarried, markdown bool) func(string) string {
	return func(s string) string {
		if !markdown && !c.outline && outlineElement(s) {
			return ""
		}
		if !c.notes {
			s = mergeNoteRe.ReplaceAllString(s, "")
		} else if !c.links {
			s = mergeLinkRe.ReplaceAllString(s, "")
		}
		lines := strings.Split(s, "\n")
		out := lines[:0]
		for i, l := range lines {
			if i == 0 && !c.numbers && !markdown {
				l = mergeNumberRe.ReplaceAllString(l, "")
			}
			l = strings.Join(strings.Fields(l), " ")
			if strings.HasPrefix(l, ">") && strings.HasSuffix(l, "<") && len(l) > 1 { // centred, however spaced
				l = ">" + strings.TrimSpace(l[1:len(l)-1]) + "<"
			}
			if l != "" {
				out = append(out, l)
			}
		}
		return strings.Join(out, "\n")
	}
}

// mergeCarry is theirs' text for ours' element: with ours' links (or
// notes) where the copy has none, and ours' heading's number where
// theirs' heading has none.
func mergeCarry(c mergeCarried) func(o, t string) string {
	return func(o, t string) string {
		re := mergeLinkRe
		if !c.notes {
			re = mergeNoteRe
		}
		if !c.links || !c.notes {
			var add []string
			for _, n := range re.FindAllString(o, -1) {
				if n = strings.TrimSpace(n); !strings.Contains(t, n) {
					add = append(add, n)
				}
			}
			if len(add) > 0 {
				t = strings.TrimRight(t, " ") + " " + strings.Join(add, " ")
			}
		}
		{ // a locked number stays, whether the copy has numbers or not
			of, _, _ := strings.Cut(o, "\n")
			tf, rest, more := strings.Cut(t, "\n")
			if n := mergeNumberRe.FindString(of); n != "" && !mergeNumberRe.MatchString(tf) {
				tf = strings.TrimRight(tf, " ") + " " + strings.TrimSpace(n)
				if more {
					tf += "\n" + rest
				}
				t = tf
			}
		}
		return t
	}
}

// mergeBase is the version theirs was most likely made from: of the
// drafts (newest first) and the script now (ours), the one with most of
// theirs' elements as they are, then the fewest of its own theirs has
// not, then the newest (a draft before the script now).
func (w *docFile) mergeBase(drafts []savedDraft, theirs, ours string, o scriptdiff.MergeOptions) string {
	best, bestSame, bestOther := nowID, -1, 0
	seen := map[string]bool{}
	try := func(id, text string) {
		same, other := scriptdiff.Resemblance(text, theirs, o)
		if same > bestSame || (same == bestSame && other < bestOther) {
			best, bestSame, bestOther = id, same, other
		}
	}
	for _, d := range drafts { // newest first
		if seen[d.Text] {
			continue
		}
		seen[d.Text] = true
		data, err := w.extrasHome().readExtra(d.Text)
		if err != nil {
			continue
		}
		text, _ := decodeScript(data)
		try(d.ID, text)
	}
	try(nowID, ours)
	return best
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
		ds, err := readDrafts(w.extrasHome())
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
func (w *MainWindow) applyMerge(ms *mergeState, done func(error)) {
	mergeIn(w, ms, func(like savedDraft, skipSame bool, done func(error)) {
		w.addDraftLike(like, skipSame, func(_ savedDraft, _ bool, err error) { done(err) })
	}, done)
}

// draftKeeper keeps the script now as a version like like (skipSame: not
// if one holds it already); done gets the error.
type draftKeeper func(like savedDraft, skipSame bool, done func(error))

// mergeIn puts what was taken into s's script: the script as it is kept
// as a draft first (unless one holds it), the text changed in one undo
// step with the extras following, and kept as a new draft (keep keeps
// them: the window's queue, the terminal's at once). done (may be nil)
// gets the error.
func mergeIn(s session, ms *mergeState, keep draftKeeper, done func(error)) {
	finish := func(err error) {
		if done != nil {
			done(err)
		}
	}
	e := s.scriptEditor()
	text := e.Text()
	if ms.m == nil || text != ms.ours {
		finish(errors.New(T("the script changed since it was compared: compare again")))
		return
	}
	after, lineMap, pos := ms.m.Apply(ms.take, ms.edits)
	if after == text {
		finish(errors.New(T("nothing taken: Take the changes to merge first")))
		return
	}
	n := scriptdiff.Taken(ms.take, ms.edits)
	name := ms.from
	keep(savedDraft{Name: T("Before merging %s", name), Kind: kindDraft}, true, func(err error) {
		if err != nil {
			finish(err)
			return
		}
		if e.Text() != text {
			finish(errors.New(T("the script changed since it was compared: compare again")))
			return
		}
		applyMergedIn(s, text, after, lineMap, pos, T("Merged %s from %s, kept as a new draft", TN(n, "%d change", "%d changes"), name))
		like := savedDraft{Name: T("Merged from %s", name), Kind: kindDraft, MergedFrom: name, Base: ms.baseID}
		if ms.theirsID != "" { // a version's changes: the merge is based on it too
			like.Base, like.alsoBasedOn = "", ms.theirsID
		}
		keep(like, false, finish)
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

// The take/leave choices, as both front ends make them.

// choose sets change id's choice: Take, Leave, or Edit with its text.
func (ms *mergeState) choose(id int, choice, edited string) {
	delete(ms.edits, id)
	ms.take[id] = choice == choiceTake
	if choice == choiceEdit {
		ms.edits[id] = edited
	}
}

// choice is change id's choice.
func (ms *mergeState) choice(id int) string {
	switch _, edited := ms.edits[id]; {
	case edited:
		return choiceEdit
	case ms.take[id]:
		return choiceTake
	}
	return choiceLeave
}

// editable: a conflict whose text can be edited (not a cut).
func editable(c scriptdiff.Change) bool {
	return c.Conflict && c.Kind != scriptdiff.SceneCut && c.Row != scriptdiff.Removed
}

// takeSceneOf takes every change in scene si but the edited ones (Take
// All From This Scene), and says so.
func (ms *mergeState) takeSceneOf(si int) string {
	if ms.m == nil || si < 0 || si >= len(ms.m.Scenes) {
		return ""
	}
	for _, id := range ms.m.Scenes[si].Changes {
		if _, edited := ms.edits[id]; !edited {
			ms.choose(id, choiceTake, "")
		}
	}
	return T("Took all from %s", cmpTitle(ms.m.Scenes[si].Heading))
}

// sceneTitle is scene si's title as the merge shows it.
func (ms *mergeState) sceneTitle(si int) string {
	m := ms.m
	sc := m.Scenes[si]
	title := sc.Heading
	if title == "" {
		title = T("Before the first scene")
	}
	if sc.New {
		if len(sc.Changes) > 0 && m.Changes[sc.Changes[0]].Conflict {
			title += T("  (you cut it)")
		} else {
			title += "  (new)"
		}
	}
	return title
}

// summary says what the merge offers and how much is taken.
func (ms *mergeState) summary() string {
	m := ms.m
	if len(m.Changes) == 0 {
		s := T("Nothing of theirs to take: the copy has no changes of its own since the base.")
		if m.Kept > 0 {
			s += T(" %s of yours since then stay as they are.", TN(m.Kept, "%d change", "%d changes"))
		}
		return s
	}
	n := scriptdiff.Taken(ms.take, ms.edits)
	conflicts := 0
	for _, c := range m.Changes {
		if c.Conflict {
			conflicts++
		}
	}
	s := T("%s from %s in %s", TN(len(m.Changes), "%d change", "%d changes"), ms.from, TN(len(m.Scenes), "%d scene", "%d scenes"))
	if conflicts > 0 {
		s += T(", %s (you changed it too)", TN(conflicts, "%d conflict", "%d conflicts"))
	}
	if m.Kept > 0 {
		verb := "stay"
		if m.Kept == 1 {
			verb = "stays"
		}
		s += T("; %s of yours %s", TN(m.Kept, "%d change", "%d changes"), verb)
	}
	return T("%s. %d taken.", s, n)
}

// mergeLabel is Merge Taken's label, with how many are taken.
func (ms *mergeState) mergeLabel() string {
	if n := scriptdiff.Taken(ms.take, ms.edits); n > 0 {
		return T("Merge %s", TN(n, "%d Taken Change", "%d Taken Changes"))
	}
	return T("Merge Taken Changes")
}

// prepareMerge reads the copy at path and finds its base among the
// versions (newest first) and the script now (ours): the merge to show,
// computed (File > Merge Changes… in a terminal; the window computes it
// in its Compare tab, in the background). baseText reads a version.
func (w *docFile) prepareMerge(path, ours string, drafts []savedDraft, baseText func(savedDraft) (string, error)) (*mergeState, error) {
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
	return &mergeState{from: oc.name, baseID: baseID, ours: ours, lossy: oc.lossy, base: base, theirs: oc.text,
		key: baseID + "\x00" + outsideID, take: map[int]bool{}, edits: map[int]string{},
		m: scriptdiff.NewMerge(base, ours, oc.text, o)}, nil
}

// prepareVersionMerge prepares a mergeState for taking changes from
// version d into ours (Merge into Now…, and a PDF merged in the
// terminal).
func (w *docFile) prepareVersionMerge(ours string, h *history, d savedDraft) (*mergeState, error) {
	home := w.extrasHome()
	data, err := home.readExtra(d.Text)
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
		if bd, ok := h.byID(baseID); ok {
			if bdata, err := home.readExtra(bd.Text); err == nil {
				base, _ = decodeScript(bdata)
			}
		}
	}
	o := w.mergeOptions(theirs, true)
	return &mergeState{from: d.Name, baseID: baseID, theirsID: d.ID, ours: ours, lossy: true, base: base, theirs: theirs,
		key: baseID + "\x00" + d.ID, take: map[int]bool{}, edits: map[int]string{},
		m: scriptdiff.NewMerge(base, ours, theirs, o)}, nil
}
