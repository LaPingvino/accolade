// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2/dialog"
	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/versions"

	"github.com/LaPingvino/lexington/scriptdiff"
)

// Two more ways into Import as Version (versions_import.go), where a
// writer would go first:
//
//   - File > Merge Changes… given a PDF: it is kept as a version from
//     their side, then merged at once (Merge into Now…).
//   - File > Open… or a file dropped on the window that resembles the
//     script open here: Accolade offers Add as a Version beside opening
//     it as a script of its own (the default). An unrelated file opens
//     as before, asking nothing.

// versionLikeness is how much a file must have of the script to be
// offered as a version of it (likeness). Measured on Accolade's own
// scripts (2026-12-05): unrelated scripts, a story's two adaptations and
// a translation 0.00–0.01; a draft with every other paragraph rewritten
// 0.50, every tenth 0.89; the script's own PDF read back 0.96.
const versionLikeness = 0.2

// likeness is how alike two texts are, 0 to 1: the elements they have
// the same (as Merge Changes… keys them, their form aside: a copy
// retyped is as like), of the most either has.
func (w *MainWindow) likeness(a, b string) float64 {
	o := w.mergeOptions(b, false)
	same, other := scriptdiff.ResemblanceInForm(a, b, o)
	_, theirs := scriptdiff.ResemblanceInForm(b, a, o)
	return float64(same) / float64(max(1, same+max(other, theirs)))
}

// likenessToScript is the most text resembles the script here: as it
// is now, or any version of it.
func (w *MainWindow) likenessToScript(text string) float64 {
	best := 0.0
	if w.textEditor != nil {
		best = w.likeness(w.textEditor.Text(), text)
	}
	h, err := versions.Read(w.extrasHome())
	if err != nil {
		return best
	}
	seen := map[string]bool{}
	for _, d := range h.MainVersions() {
		if d.Kind == versions.KindSource || seen[d.Text] {
			continue
		}
		seen[d.Text] = true
		if data, err := w.extrasHome().ReadExtra(d.Text); err == nil {
			t, _ := decodeScript(data)
			best = max(best, w.likeness(t, text))
		}
	}
	return best
}

// hasOwnScript tells whether the window holds a script of its own (a
// file, or edits beyond what it was filled with): one a file can be a
// version of.
func (w *MainWindow) hasOwnScript() bool {
	return w.textEditor != nil && (w.currentFile != "" || w.textEditor.Text() != w.filledWith)
}

// openOrOffer is File > Open… and a file dropped on the window: a file
// that resembles the script here is offered as a version of it (or
// opened as its own); any other opens as openPath opens it.
func (w *MainWindow) openOrOffer(path string) {
	ext := strings.ToLower(filepath.Ext(path))
	if !w.hasOwnScript() || isTOMLFile(path) || ext == ".opml" ||
		!slices.ContainsFunc(importVersionExtensions(w.markdown), func(e string) bool { return strings.EqualFold(e, ext) }) ||
		w.currentFile != "" && absPath(w.currentFile) == absPath(path) {
		w.openPath(path)
		return
	}
	rr := w.receivedReaderOf()
	rr.noOCR = true // a scan is read when opened, not to be compared
	offer := func(f *receivedFile, err error) {
		if err != nil || f == nil || w.likenessOf(f) < versionLikeness {
			w.openPath(path)
			return
		}
		w.offerAsVersion(path, f)
	}
	if !slowToRead(path, w.markdown) {
		rr.outside = w.readOutside
		f, err := rr.read(context.Background(), path)
		offer(f, err)
		return
	}
	w.setStatus(T("Reading %s…", filepath.Base(path)))
	type got struct {
		f   *receivedFile
		err error
	}
	inBackground(func() got {
		f, err := rr.read(context.Background(), path)
		return got{f, err}
	}, func(g got) { offer(g.f, g.err) })
}

// offerAsVersion asks what a file that resembles the script is: a
// script of its own (opened, the default), or a version of this one
// (Import as Version, its dialog with the file read).
func (w *MainWindow) offerAsVersion(path string, f *receivedFile) {
	name := w.untitledName()
	if w.currentFile != "" {
		name = filepath.Base(w.currentFile)
	}
	msg := T("%s looks like a version of %s. Open it as a script of its own, or add it to this script's versions, from someone else's side (compared with yours, never written into it)?", filepath.Base(path), name)
	d := dialog.NewCustomConfirm(T("A Version of This Script?"), T("Open as Its Own Script"), T("Add as a Version…"),
		wrappedLabel(msg), func(open bool) {
			w.offering = nil
			if open {
				w.openPath(path)
				return
			}
			w.importVersionsRead([]*receivedFile{f})
		}, w.fyneWindow)
	w.offering = d
	d.Resize(fitDialog(w.fyneWindow, 520, 240))
	d.Show()
}

// importVersionsRead is Import as Version's dialog with files read
// already.
func (w *MainWindow) importVersionsRead(fs []*receivedFile) {
	w.afterBundleWrites(func() {
		h, err := versions.Read(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		iv := &versionImport{w: w, rr: w.receivedReaderOf(), h: h, guessed: true}
		iv.rr.outside = w.readOutside
		iv.show()
		iv.files = fs
		orderReceived(iv.files, iv.rr.order)
		iv.refresh()
	})
}

// mergePDF is Merge Changes… given a PDF: read with its revisions, kept
// as a version from their side (on the sender's line, based on the
// version it resembles), then its changes merged (Merge into Now…).
// Revised pages only are asked about as Import as Version asks: put
// over the version they revise, they are merged as the whole script.
func (w *MainWindow) mergePDF(path string) {
	rr := w.receivedReaderOf()
	w.setStatus(T("Reading %s…", filepath.Base(path)))
	type got struct {
		f   *receivedFile
		err error
	}
	inBackground(func() got {
		f, err := rr.read(context.Background(), path)
		return got{f, err}
	}, func(g got) {
		if g.err != nil {
			showErrorDialog(g.err, w.fyneWindow)
			return
		}
		w.afterBundleWrites(func() { w.mergeReceived(g.f) })
	})
}

// mergeReceived keeps f as a received version and merges it.
func (w *MainWindow) mergeReceived(f *receivedFile) {
	h, err := versions.Read(w.extrasHome())
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	from := ""
	if w.settings != nil {
		from = w.settings.GetString(receivedFromPref)
	}
	from = strings.TrimSpace(from)
	if from == "" {
		from = T("someone else")
	}
	p := receivedPlan{Plan: versions.Plan{From: from, Base: w.guessBaseFor(h, f), Ext: versions.Ext(w.markdown)}, files: []*receivedFile{f}}
	w.pagesOverPlan(p, func(ok bool) {
		if ok {
			w.mergePlan(p, f, from)
		}
	})
}

// mergePlan keeps the plan's file as a received version and merges it.
func (w *MainWindow) mergePlan(p receivedPlan, f *receivedFile, from string) {
	var got []versions.Version
	w.writeHistoryFiles(func(r versions.Reader) ([]lb.File, error) {
		ds, files, err := versions.ImportReceived(r, p.plan(), time.Now())
		got = ds
		return files, err
	}, func(err error) {
		if err != nil {
			showErrorDialog(fmt.Errorf(T("could not import it as a version: %v"), err), w.fyneWindow)
			return
		}
		w.versionsChanged()
		h, err := w.historyNow()
		if err != nil || len(got) == 0 {
			return
		}
		rows := slices.Clone(h.Ordered())
		slices.Reverse(rows) // newest first, as the Versions view has them
		d, _ := h.ByID(got[0].ID)
		w.mergeVersionIntoNow(rows, d)
		w.setStatus(T("%s is kept as a version from %s (the Versions view has it); its changes are offered here: Take or Leave each, then Merge", f.Name, from))
	})
}
