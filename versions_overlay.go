// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/LaPingvino/lexington/cli"
	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/overlay"
	"github.com/LaPingvino/lexington/scriptdiff"
	"github.com/LaPingvino/lexington/versions"
)

// Revised pages over a version (docs/REVISED-PAGES.md): a PDF of only
// the pages that changed, as production sends a revision, is put over
// the version it revises as a binder takes the pages (Lexington's overlay);
// the result is an ordinary received version, its marks the pages'.
// Import as Version, Merge Changes… and a file opened or dropped ask
// first (versions_overlay_view.go).

// looksRevised tells whether f is revised pages only, against the text
// of the version it would be based on: a coloured PDF of pages each
// headed with its set and no title page, or whose page numbers skip, or
// that holds under half the version's scenes or elements.
func looksRevised(f *receivedFile, base string, heading func(string) bool) bool {
	if len(f.pages) == 0 || f.Colour == "" || base == "" {
		return false
	}
	if pagesLike(f) {
		return true
	}
	if heading != nil {
		if before, now := scenesIn(base, heading), scenesIn(f.Text, heading); before >= 4 && now*2 < before {
			return true
		}
	}
	return len(scriptdiff.Split(f.Text, nil))*2 < len(scriptdiff.Split(base, nil))
}

// pagesLike tells whether f is pages by what it says of itself (each
// page headed with its set, no title page; or page numbers that skip):
// its likeness to a version is over its pages only.
func pagesLike(f *receivedFile) bool {
	return f != nil && len(f.pages) > 0 && (f.pagesOnly || overlay.Partial(f.pages))
}

// baseBreaks are base's printed pages, where each starts: its own locked
// pages if it has them (locked: the pages revised pages are printed
// against), else as job lays it out. Lexington failing gives none.
func baseBreaks(base string, job exportJob) (breaks []overlay.Break, locked bool) {
	defer func() {
		if recover() != nil {
			breaks, locked = nil, false
		}
	}()
	var lock *lex.PageLock
	if l := pageLockOf(base); l != nil {
		lock, locked = l.lock, true
	} else {
		job = withLockedPages(base, "pdf", job)
		if job.lock != nil {
			lock = job.lock
		} else if l, err := cli.LockPages(job.script(base), job.options("pdf", "")); err == nil {
			lock = &l
		}
	}
	if lock == nil {
		return nil, false
	}
	job.lines = true
	s := job.script(base)
	for k, at := range lex.LocatePages(s, lock) {
		if at == lex.Missing || at.Row >= len(s) || s[at.Row].Source <= 0 {
			continue
		}
		breaks = append(breaks, overlay.Break{Label: lock.Pages[k].Label, Line: s[at.Row].Source - 1, Word: at.Word})
	}
	return breaks, locked
}

// pagesOver is one set of revised pages put over a base: what is needed
// to lay them again with other choices (fast: the base's pages are
// laid out once).
type pagesOver struct {
	f        *receivedFile
	base     string // the base's text
	baseName string
	o        overlay.Options
	// the result as laid now
	text string
	rep  overlay.Report
}

// newPagesOver lays f's pages over base (in the background: the base's
// pages are laid out); o is the window's merge options for f's text.
func newPagesOver(f *receivedFile, base, baseName string, o scriptdiff.MergeOptions, job exportJob) *pagesOver {
	po := &pagesOver{f: f, base: base, baseName: baseName}
	po.o = overlay.Options{IsHeading: o.IsHeading, Key: o.Key, Carry: o.Carry, Body: o.Body, Place: map[int]int{},
		KeepBase: map[[2]int]bool{}}
	po.o.Breaks, po.o.Locked = baseBreaks(base, job)
	po.lay()
	return po
}

// lay lays the pages with the choices made.
func (po *pagesOver) lay() {
	po.text, po.rep = overlay.Overlay(po.base, po.f.pages, po.o)
}

// marks are the result's marked lines, as a received version keeps them.
func (po *pagesOver) marks() []versions.Mark {
	lines := strings.Split(po.text, "\n")
	var out []versions.Mark
	for _, m := range po.rep.Marks {
		if m.Line < len(lines) {
			out = append(out, versions.Mark{Line: m.Line, Set: m.Set, Text: strings.TrimSpace(lines[m.Line])})
		}
	}
	return out
}

// apply makes f the result: its text, its marks.
func (po *pagesOver) apply() {
	po.f.Text, po.f.Marks, po.f.overlaid = po.text, po.marks(), po.baseName
}

// placed counts the pages that go in, and of them the flagged ones.
func (po *pagesOver) placed() (in, flagged, out int) {
	for _, p := range po.rep.Pages {
		switch {
		case p.Skipped:
			out++
		case p.Flagged():
			in++
			flagged++
		default:
			in++
		}
	}
	return
}

// move takes page k (an index in the pages) to its place before (-1) or
// after (+1) the one it has; false when there is none.
func (po *pagesOver) move(k, by int) bool {
	r := po.rep.Pages[k]
	c := r.Choice + by
	if r.Skipped || c < 0 || c >= r.Choices {
		return false
	}
	po.o.Place[k] = c
	po.lay()
	return true
}

// skip leaves page k out, or takes it again (where its text fits best).
func (po *pagesOver) skip(k int, out bool) {
	if out {
		po.o.Place[k] = overlay.Skip
	} else {
		delete(po.o.Place, k)
	}
	po.lay()
}

// keepBase keeps the base's text for an unmarked change (or takes the
// page's again).
func (po *pagesOver) keepBase(u overlay.Unmarked, keep bool) {
	if keep {
		po.o.KeepBase[[2]int{u.Page, u.Elem}] = true
	} else {
		delete(po.o.KeepBase, [2]int{u.Page, u.Elem})
	}
	po.lay()
}

// wordDiff is an unmarked change's words: the base's taken out in [- -],
// the page's put in in {+ +}, long runs alike shortened.
func wordDiff(base, page string) string {
	var b strings.Builder
	for _, w := range scriptdiff.Words(base, page) {
		t := strings.Join(strings.Fields(w.Text), " ")
		switch w.Kind {
		case scriptdiff.Removed:
			b.WriteString(" [-" + t + "-] ")
		case scriptdiff.Added:
			b.WriteString(" {+" + t + "+} ")
		default:
			b.WriteString(excerpt(t, 25))
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// order is the pages as the review lists them: the flagged first, each
// group in the pages' order.
func (po *pagesOver) order() []int {
	var flagged, rest []int
	for k, p := range po.rep.Pages {
		if p.Flagged() && !(p.Skipped && po.o.Place[k] == overlay.Skip) {
			flagged = append(flagged, k)
		} else {
			rest = append(rest, k)
		}
	}
	return append(flagged, rest...)
}

// problemText says why a page is flagged, or how it went in.
func problemText(r overlay.PageReport, chosen bool) string {
	var why []string
	if r.Problems&overlay.Unplaced != 0 {
		why = append(why, T("nothing tells where it goes: left out"))
	}
	if r.Problems&overlay.CutUnknown != 0 {
		why = append(why, T("what it takes out cannot be told: nothing taken out"))
	}
	if r.Problems&overlay.Weak != 0 {
		why = append(why, T("little of its text is in the version"))
	}
	if r.Problems&overlay.Unsure != 0 {
		why = append(why, T("new text at its edge: where it starts is a guess"))
	}
	if r.Problems&overlay.OutOfOrder != 0 {
		why = append(why, T("its number comes before the page before it"))
	}
	if r.Problems&overlay.Elsewhere != 0 {
		why = append(why, T("put where it fits second best"))
	}
	if r.Problems&overlay.UnmarkedChange != 0 {
		why = append(why, T("changed but not marked"))
	}
	switch {
	case len(why) > 0:
		return strings.Join(why, "; ")
	case r.Skipped && chosen:
		return T("skipped")
	case r.Omitted:
		return T("OMITTED: its text taken out")
	}
	return T("fits")
}

// pageTitle is a page as the review lists it.
func pageTitle(r overlay.PageReport) string {
	label := r.Label
	if label == "" {
		label = T("page %d", r.Page+1)
	}
	if r.Set != "" {
		label += " · " + r.Set
	}
	if !r.Skipped && !r.Omitted {
		label += " · " + T("%d%% found", int(r.Confidence*100+0.5))
	}
	return label
}

// excerpt is the start and the end of a text, for a line.
func excerpt(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= 2*n+3 {
		return s
	}
	return string(r[:n]) + " … " + string(r[len(r)-n:])
}

// textLineAt is the line (from 1) at byte at of text.
func textLineAt(text string, at int) int {
	return strings.Count(text[:min(max(at, 0), len(text))], "\n") + 1
}

// spanText says what page k replaces in the base, and what it puts in.
func (po *pagesOver) spanText(k int) (replaces, puts string) {
	r := po.rep.Pages[k]
	if r.Skipped {
		return "", ""
	}
	if r.To > r.From {
		replaces = fmt.Sprintf(T("Replaces lines %d–%d of “%s”: %s"), textLineAt(po.base, r.From), textLineAt(po.base, r.To-1), po.baseName,
			excerpt(po.base[r.From:r.To], 60))
	} else {
		replaces = fmt.Sprintf(T("Goes in at line %d of “%s”, replacing nothing"), textLineAt(po.base, r.From), po.baseName)
	}
	if r.End > r.At {
		puts = T("Puts in: %s", excerpt(po.text[r.At:r.End], 60))
	} else {
		puts = T("Puts in nothing: its text is taken out")
	}
	return replaces, puts
}

// summary is the pages for a sentence: their numbers, their set and date
// ("12, 12A, 30–31, Blue, 1 Dec 2026").
func (f *receivedFile) pagesSummary() string {
	parts := overlay.Labels(f.pages, 8)
	if f.Colour != "" {
		parts = append(parts, f.Colour)
	}
	if f.Dated {
		parts = append(parts, f.Date.Local().Format("2 Jan 2006"))
	}
	return strings.Join(parts, ", ")
}

// pagesLikeness is how much of a set of pages the script here has, as
// it is now or any version: the share of the pages' elements found
// (pages are always unlike a whole script, so its other elements do not
// count).
func (w *MainWindow) pagesLikeness(text string) float64 {
	o := w.mergeOptions(text, true)
	all, _ := scriptdiff.Resemblance(text, text, o)
	if all == 0 {
		return 0
	}
	best := 0
	try := func(t string) {
		same, _ := scriptdiff.Resemblance(t, text, o)
		best = max(best, same)
	}
	if w.textEditor != nil {
		try(w.textEditor.Text())
	}
	if h, err := versions.Read(w.extrasHome()); err == nil {
		seen := map[string]bool{}
		for _, d := range h.Versions {
			if d.Kind == versions.KindSource || seen[d.Text] {
				continue
			}
			seen[d.Text] = true
			if data, err := w.extrasHome().ReadExtra(d.Text); err == nil {
				t, _ := decodeScript(data)
				try(t)
			}
		}
	}
	return float64(best) / float64(all)
}

// guessBaseFor is the version a received file is based on: as guessBase
// finds it, for pages by the most of their elements found (the newest
// of the same).
func (w *MainWindow) guessBaseFor(h *versions.History, f *receivedFile) string {
	now := ""
	if w.textEditor != nil {
		now = w.textEditor.Text()
	}
	return w.guessBaseForText(h, now, f)
}

func (w *docFile) guessBaseForText(h *versions.History, nowText string, f *receivedFile) string {
	if !pagesLike(f) {
		return w.guessBaseText(h, nowText, f.Text)
	}
	o := w.mergeOptions(f.Text, true)
	best, bestSame := "", 0
	ds := slices.Clone(h.Ordered())
	slices.Reverse(ds) // newest first: one of the same likeness wins
	seen := map[string]bool{}
	for _, d := range ds {
		if d.Received && d.Kind != versions.KindIssue || seen[d.Text] {
			continue
		}
		seen[d.Text] = true
		data, err := w.extrasHome().ReadExtra(d.Text)
		if err != nil {
			continue
		}
		t, _ := decodeScript(data)
		if same, _ := scriptdiff.Resemblance(t, f.Text, o); same > bestSame {
			best, bestSame = d.ID, same
		}
	}
	return best
}

// pagesOverPlan puts the plan's revised pages over the versions they
// revise (asked about, reviewed) before they are imported: the first's
// base is the plan's; then done (false: cancelled).
func (w *MainWindow) pagesOverPlan(p receivedPlan, done func(ok bool)) {
	if w.markdown || p.DocName != "" || !slices.ContainsFunc(p.files, func(f *receivedFile) bool { return len(f.pages) > 0 }) {
		done(true)
		return
	}
	base, name := "", ""
	if p.Base != "" {
		if h, err := versions.Read(w.extrasHome()); err == nil {
			if d, ok := h.ByID(p.Base); ok {
				if data, err := w.extrasHome().ReadExtra(d.Text); err == nil {
					base, _ = decodeScript(data)
					name = d.Name
				}
			}
		}
	}
	starts := w.sceneStarts()
	w.putPagesOver(p.files, base, name, func(l string) bool { return isSceneHeadingIn(l, starts) }, done)
}

// likenessOf is how much a file read resembles the script here: for
// revised pages over their pages only (pagesLikeness).
func (w *MainWindow) likenessOf(f *receivedFile) float64 {
	if pagesLike(f) {
		return w.pagesLikeness(f.Text)
	}
	return w.likenessToScript(f.Text)
}
