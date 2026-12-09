// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/overlay"
	"github.com/LaPingvino/lexington/versions"
)

// Import as Version…, Add a Document… and revised-page overlays in the
// terminal (docs/TUI.md), sharing receivedReader, orderReceived,
// versions.ImportReceived and pagesOver with the window (versions_import.go,
// versions_documents.go, versions_overlay.go).

// tuiVersionImport holds the state of an Import as Version / Add a
// Document session in the terminal.
type tuiVersionImport struct {
	t         *tuiSession
	h         *versions.History
	rr        receivedReader
	files     []*receivedFile
	docOn     bool // a document beside the script
	docChosen bool // chosen by hand
	docName   string
	from      string
	bases     []versions.Version // newest first, after "(nothing)"
	baseID    string
	guessed   bool
	official  bool
}

// importVersionArg is Versions > Import as Version… (asDoc false) or
// Versions > Add a Document… (asDoc true): the file or folder at arg,
// or asked, then the import list.
func (t *tuiSession) importVersionArg(arg string, asDoc bool) error {
	id := "versions.import"
	if asDoc {
		id = "versions.addDocument"
	}
	return t.withPath(arg, cmd(id).labelIn(t.cmdEnv()), func(p string) error {
		h, err := versions.Read(t.extrasHome())
		if err != nil {
			return err
		}
		iv := &tuiVersionImport{
			t:         t,
			h:         h,
			rr:        t.receivedReaderOf(),
			docOn:     asDoc,
			docChosen: asDoc,
			guessed:   true,
		}
		iv.rr.outside = t.readOutside
		if asDoc {
			iv.rr.markdown = true
		} else if t.settings != nil {
			iv.from = t.settings.GetString(receivedFromPref)
		}
		iv.refreshBases()
		if err := iv.addPath(p); err != nil {
			return err
		}
		iv.show(0)
		return nil
	})
}

func (iv *tuiVersionImport) extensions() []string {
	if iv.docOn {
		return importVersionExtensions(true)
	}
	return importAnyExtensions(iv.t.markdown)
}

func (iv *tuiVersionImport) refreshBases() {
	if iv.docOn {
		id, ok := iv.h.DocumentNamed(iv.docDisplayName())
		var ds []versions.Version
		if ok {
			ds = slices.Clone(iv.h.OrderedOf(id))
			slices.Reverse(ds)
		}
		iv.bases = ds
		if iv.guessed {
			iv.baseID = ""
			if len(ds) > 0 {
				iv.baseID = ds[0].ID
			}
		}
		return
	}
	ds := slices.Clone(iv.h.Ordered())
	slices.Reverse(ds)
	iv.bases = ds
	if iv.guessed && len(iv.files) > 0 {
		iv.baseID = iv.t.guessBaseForText(iv.h, iv.t.ed.Text(), iv.files[0])
	}
}

func (iv *tuiVersionImport) docDisplayName() string {
	return cmp.Or(strings.TrimSpace(iv.docName), T("Synopsis"))
}

// addPath adds a file or all importable files in a folder.
func (iv *tuiVersionImport) addPath(p string) error {
	st, err := os.Stat(p)
	if err != nil {
		return err
	}
	paths := []string{p}
	if st.IsDir() {
		paths = importableIn(p, iv.extensions())
		if len(paths) == 0 {
			return fmt.Errorf("%s", T("No file yet: Add a File… or Add a Folder…"))
		}
	}
	// a screenplay file that can only be a document switches to document mode
	if !iv.docChosen && !iv.t.markdown && !iv.docOn && slices.ContainsFunc(paths, documentOnly) {
		iv.setDoc(true, false)
	}
	var problems []string
	for _, path := range paths {
		iv.t.tell(T("Reading %s…", filepath.Base(path)))
		f, err := iv.rr.read(context.Background(), path)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		iv.put(f)
	}
	iv.refreshBases()
	if len(problems) > 0 && len(iv.files) == 0 {
		return fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	if len(problems) > 0 {
		iv.t.setStatus(strings.Join(problems, "; "))
	}
	return nil
}

func (iv *tuiVersionImport) put(f *receivedFile) {
	iv.files = slices.DeleteFunc(iv.files, func(o *receivedFile) bool { return o.path == f.path })
	for _, o := range iv.files {
		o.guessed, o.Colour = false, o.setName()
	}
	iv.files = append(iv.files, f)
	orderReceived(iv.files, iv.rr.order)
}

func (iv *tuiVersionImport) setDoc(on, reread bool) {
	if iv.docOn == on {
		return
	}
	iv.docOn = on
	iv.rr.markdown = on || iv.t.markdown
	if on && iv.t.settings != nil && iv.from == iv.t.settings.GetString(receivedFromPref) {
		iv.from = ""
	}
	if reread && len(iv.files) > 0 {
		paths := make([]string, len(iv.files))
		for i, f := range iv.files {
			paths[i] = f.path
		}
		iv.files = nil
		for _, path := range paths {
			if f, err := iv.rr.read(context.Background(), path); err == nil {
				iv.put(f)
			}
		}
	}
	iv.guessed = true
	iv.refreshBases()
}

func (iv *tuiVersionImport) baseLabel() string {
	for _, d := range iv.bases {
		if d.ID == iv.baseID {
			return draftLabel(d)
		}
	}
	return T("(nothing)")
}

func (iv *tuiVersionImport) showOfficial() bool {
	if iv.docOn || iv.t.markdown {
		return false
	}
	if !slices.ContainsFunc(iv.files, func(f *receivedFile) bool { return f.Colour != "" }) {
		return false
	}
	official, _ := iv.h.OfficialLine()
	return official != ""
}

// show opens the Import as Version / Add a Document list.
func (iv *tuiVersionImport) show(at int) {
	t := iv.t
	title := T("Import as Version")
	if iv.docOn {
		title = strings.TrimSuffix(cmd("versions.addDocument").labelIn(t.cmdEnv()), "…")
	}
	l := &tuiList{
		title: title,
		ask:   true,
		keys:  T("Enter: change or take · a: Add a File… · i or Ctrl+S: Import · Escape: cancel"),
		hints: []tuiKeyHint{{"a", T("Add a File…")}, {"i", T("Import")}},
	}
	// files read
	for i, f := range iv.files {
		var b strings.Builder
		fmt.Fprintf(&b, "%d. %s", i+1, f.Title())
		if !f.Date.IsZero() {
			b.WriteString(" · " + f.Date.Local().Format("2 Jan 2006"))
		}
		b.WriteString(" · " + f.Name)
		if f.guessed {
			b.WriteString(" · " + T("White: the series' first, its set not named"))
		}
		if pagesLike(f) && f.overlaid == "" {
			b.WriteString(" · " + T("revised pages: %s", strings.Join(overlay.Labels(f.pages, 8), ", ")))
		}
		if f.overlaid != "" {
			b.WriteString(" · " + T("put over “%s”", f.overlaid))
		}
		if len(f.Marks) > 0 {
			b.WriteString(" · " + TN(len(f.Marks), "%d line marked", "%d lines marked"))
		}
		l.rows = append(l.rows, tuiRow{text: b.String()})
	}
	if len(iv.files) == 0 {
		l.rows = append(l.rows, tuiRow{text: T("No file yet: Add a File… or Add a Folder…")})
	}
	l.rows = append(l.rows, tuiRow{})

	firstAction := len(l.rows)
	// What it is
	mine := T("A version of the script")
	if t.markdown {
		mine = T("A version of this document")
	}
	whatVal := mine
	if iv.docOn {
		whatVal = T("A document beside it: a synopsis, a treatment, a source…")
	}
	rowWhat := len(l.rows)
	l.rows = append(l.rows, tuiRow{text: whatVal, act: func() {
		iv.docChosen = true
		iv.setDoc(!iv.docOn, true)
		iv.show(rowWhat)
	}})
	// Document name (when docOn)
	if iv.docOn {
		rowDoc := len(l.rows)
		l.rows = append(l.rows, tuiRow{text: T("Document") + ": " + iv.docDisplayName(), act: func() {
			t.list = nil
			askerOf(t).askText(title, T("Document"), iv.docDisplayName(), nil, func(s string) {
				iv.docName = strings.TrimSpace(s)
				iv.guessed = true
				iv.refreshBases()
				iv.show(rowDoc)
			})
			t.line.esc = func() { iv.show(rowDoc) }
		}})
	}
	// From
	rowFrom := len(l.rows)
	fromShow := iv.from
	if fromShow == "" {
		if iv.docOn {
			fromShow = versions.Me
		} else {
			fromShow = T("someone else")
		}
	}
	l.rows = append(l.rows, tuiRow{text: T("From") + ": " + fromShow, act: func() {
		t.list = nil
		askerOf(t).askText(title, T("From"), iv.from, nil, func(s string) {
			iv.from = strings.TrimSpace(s)
			iv.show(rowFrom)
		})
		t.line.esc = func() { iv.show(rowFrom) }
	}})
	// Based on
	rowBase := len(l.rows)
	l.rows = append(l.rows, tuiRow{text: T("Based on") + ": " + iv.baseLabel(), act: func() {
		labels := []string{T("(nothing)")}
		chosen := 0
		for i, d := range iv.bases {
			labels = append(labels, draftLabel(d))
			if d.ID == iv.baseID {
				chosen = i + 1
			}
		}
		t.list = nil
		t.showChoice(T("Based on"), labels, chosen, func(i int) {
			iv.guessed = false
			if i == 0 {
				iv.baseID = ""
			} else {
				iv.baseID = iv.bases[i-1].ID
			}
			iv.show(rowBase)
		}, func() { iv.show(rowBase) })
	}})
	// Official line
	if iv.showOfficial() {
		rowOff := len(l.rows)
		mark := "[ ] "
		if iv.official {
			mark = "[x] "
		}
		l.rows = append(l.rows, tuiRow{text: mark + T("Their line becomes the official line: their sets are the revision colours"), act: func() {
			iv.official = !iv.official
			iv.show(rowOff)
		}})
	}
	addMore := func() {
		t.list = nil
		_ = t.withPath("", T("Add a File…"), func(p string) error {
			if err := iv.addPath(p); err != nil {
				t.setStatus(err.Error())
			}
			iv.show(firstAction)
			return nil
		})
		if t.line != nil {
			t.line.esc = func() { iv.show(firstAction) }
		}
	}
	l.rows = append(l.rows, tuiRow{text: T("Add a File…"), act: addMore})
	l.rows = append(l.rows, tuiRow{})
	rowImport := len(l.rows)
	l.rows = append(l.rows, tuiRow{text: T("Import"), act: func() { iv.run() }})
	l.rows = append(l.rows, tuiRow{text: T("Cancel"), act: func() { t.list = nil }})

	if at <= 0 {
		l.at = rowImport
	} else {
		l.at = min(at, len(l.rows)-1)
	}
	l.more = func(k tuiKey, _ int) bool {
		if k.ctrl && k.r == 's' || !k.ctrl && !k.alt && k.name == "" && k.r == 'i' {
			t.list = nil
			iv.run()
			return true
		}
		if !k.ctrl && !k.alt && k.name == "" && k.r == 'a' {
			addMore()
			return true
		}
		return false
	}
	t.showList(l)
}

func (iv *tuiVersionImport) run() {
	t := iv.t
	if len(iv.files) == 0 {
		return
	}
	from := strings.TrimSpace(iv.from)
	if from == "" && iv.docOn {
		from = versions.Me
	} else if from == "" {
		from = T("someone else")
	} else if t.settings != nil {
		t.settings.SetString(receivedFromPref, from)
		_ = t.settings.Save()
	}
	p := receivedPlan{Plan: versions.Plan{From: from, Base: iv.baseID, Official: iv.showOfficial() && iv.official, Ext: versions.Ext(t.markdown)}, files: iv.files}
	if iv.docOn {
		p.DocName, p.Ext, p.Official = iv.docDisplayName(), versions.DocExt, false
	}
	t.pagesOverPlan(p, func(ok bool) {
		if !ok {
			iv.show(0)
			return
		}
		var got []versions.Version
		t.writeStoreFiles(func(r versions.Reader) ([]lb.File, []string, error) {
			ds, files, err := versions.ImportReceived(r, p.plan(), time.Now())
			got = ds
			return files, nil, err
		}, func(err error) {
			if err != nil {
				t.setStatus(fmt.Errorf(T("could not import it as a version: %v"), err).Error())
				iv.show(0)
				return
			}
			t.versionsChanged()
			if iv.docOn && len(got) > 0 {
				name := p.DocName
				if h, herr := t.historyNow(); herr == nil {
					name = h.DocName(got[0].Document)
				}
				t.setStatus(T("“%s”: %s, a document of its own beside it (the Versions view shows it: open, compare, update)",
					name, TN(len(got), "%d version imported", "%d versions imported")))
				return
			}
			t.setStatus(T("%s from %s, on their own line: compare them with yours, or take their changes with Merge into Now…, in the Versions view",
				TN(len(got), "%d version imported", "%d versions imported"), from))
		})
	})
}

// pagesOverPlan puts the plan's revised pages over the versions they
// revise (asked about, reviewed) before they are imported, matching the
// window's pagesOverPlan.
func (t *tuiSession) pagesOverPlan(p receivedPlan, done func(ok bool)) {
	if t.markdown || p.DocName != "" || !slices.ContainsFunc(p.files, func(f *receivedFile) bool { return len(f.pages) > 0 }) {
		done(true)
		return
	}
	base, name := "", ""
	if p.Base != "" {
		if h, err := versions.Read(t.extrasHome()); err == nil {
			if d, ok := h.ByID(p.Base); ok {
				if data, err := t.extrasHome().ReadExtra(d.Text); err == nil {
					base, _ = decodeScript(data)
					name = d.Name
				}
			}
		}
	}
	starts := t.sceneStarts()
	heading := func(l string) bool { return isSceneHeadingIn(l, starts) }
	var step func(i int, base, baseName string)
	step = func(i int, base, baseName string) {
		if i == len(p.files) {
			done(true)
			return
		}
		f := p.files[i]
		if !looksRevised(f, base, heading) {
			step(i+1, f.Text, f.Title())
			return
		}
		msg := T("%s looks like revised pages (%s): only the pages that changed. Put them over “%s”, as a binder takes them? The result is a whole version, compared and merged like any. Kept as they are, the pages alone are a version for reference.",
			f.Name, f.pagesSummary(), baseName)
		askerOf(t).askYesNo(T("Revised Pages?"), msg, T("Put Them Over…"), T("Keep as They Are"), true, func(a answer) {
			switch a {
			case answerCancel:
				done(false)
			case answerNo:
				step(i+1, base, baseName)
			case answerYes:
				t.tell(T("Laying the pages over “%s”…", baseName))
				po := newPagesOver(f, base, baseName, t.mergeOptions(f.Text, true), t.layoutJob())
				t.showPagesReview(po, func(ok bool) {
					if !ok {
						done(false)
						return
					}
					step(i+1, f.Text, f.Title())
				})
			}
		})
	}
	step(0, base, name)
}

// showPagesReview lists po's pages (flagged first) in the terminal so
// the writer can move or skip pages and Apply.
func (t *tuiSession) showPagesReview(po *pagesOver, then func(ok bool)) {
	var show func(sel int)
	show = func(sel int) {
		order := po.order()
		in, flagged, out := po.placed()
		parts := []string{TN(in, "%d page goes in", "%d pages go in")}
		if flagged > 0 {
			parts = append(parts, TN(flagged, "%d of them flagged", "%d of them flagged"))
		}
		if out > 0 {
			parts = append(parts, TN(out, "%d left out", "%d left out"))
		}
		l := &tuiList{
			title: T("Put Pages Over “%s”", po.baseName) + " · " + strings.Join(parts, " · "),
			ask:   true,
			keys:  T("Enter or a: Apply · s: Skip · [ / ]: move · Escape: cancel"),
			hints: []tuiKeyHint{{"a", T("Apply")}, {"s", T("Skip")}},
			esc:   func() { then(false) },
		}
		apply := func() {
			if in == 0 {
				return
			}
			po.apply()
			then(true)
		}
		for i, k := range order {
			k := k
			p := po.rep.Pages[k]
			mark := "✓ "
			switch {
			case p.Skipped:
				mark = "– "
			case p.Flagged():
				mark = "⚑ "
			}
			skipped := po.o.Place[k] == -1
			l.rows = append(l.rows, tuiRow{
				text: mark + pageTitle(p) + " · " + problemText(p, skipped),
				act:  apply,
			})
			if k == sel {
				l.at = i
			}
		}
		l.more = func(k tuiKey, row int) bool {
			if k.ctrl || k.alt || k.name != "" {
				return false
			}
			switch k.r {
			case 'a':
				if in > 0 {
					t.list = nil
					apply()
				}
				return true
			case 's':
				if row >= 0 && row < len(order) {
					idx := order[row]
					po.skip(idx, po.o.Place[idx] != -1)
					show(idx)
				}
				return true
			case '[':
				if row >= 0 && row < len(order) {
					idx := order[row]
					po.move(idx, -1)
					show(idx)
				}
				return true
			case ']':
				if row >= 0 && row < len(order) {
					idx := order[row]
					po.move(idx, 1)
					show(idx)
				}
				return true
			}
			return false
		}
		t.showList(l)
	}
	show(-1)
}
