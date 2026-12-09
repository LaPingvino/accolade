// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/versions"
)

// Save As, on the desktop and in the browser (docs/PRODUCTION.md §4,
// step 3):
//
//   - The name offered is the file's, else the one suggested, else
//     untitled; a screenplay with production data (drafts, a lock in its
//     production block) that would be saved plain is offered as
//     .accolade instead. Save (and auto-save) of a file that has a name
//     keep writing it as it is: a plain .fountain stays one, its drafts
//     where a plain script keeps them (extras.go).
//   - A bundle with drafts saved as a plain file asks where they go
//     (flatten.go).
//   - A .highland that holds Accolade's files (drafts, the source) says
//     once, after it is saved, that Highland may drop them: untested with
//     a real Highland (docs/HIGHLAND.md). The file remembers it was said
//     (info.json, Accolade's key), so it is said once per file.

// saveAsName is the name Save As offers: the file's (current), else the
// suggested one, else untitled; a screenplay with production data that
// would be plain is offered as .accolade.
func saveAsName(current, suggested, untitled string, production, markdown bool) string {
	name := untitled
	if current != "" {
		name = filepath.Base(current)
	} else if suggested != "" {
		name = suggested
	}
	if production && !markdown && bundleKindOf(name) == notBundle {
		name = strings.TrimSuffix(name, filepath.Ext(name)) + ".accolade"
	}
	return name
}

// offeredName is the name Save As offers for the window's script.
func (w *MainWindow) offeredName() string {
	return saveAsName(w.currentFile, w.suggestedName, w.untitledName(), w.hasProductionData() || w.hasLocalFormats(), w.markdown)
}

// browserSavePath is where the browser keeps a file named name.
func browserSavePath(name string) (string, error) {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "", errors.New(T("that is no name for a file"))
	}
	if bundleKindOf(name) == bundleFolder {
		return "", errors.New(T("a .textbundle is a folder, which the browser cannot save: use .accolade or .textpack"))
	}
	if err := os.MkdirAll("/files", 0o755); err != nil {
		return "", err
	}
	return filepath.Join("/files", name), nil
}

// saveAs saves the script as filePath, once the writes under way are
// done; a bundle's drafts saved plain are asked about first.
func (w *MainWindow) saveAs(filePath string) { w.saveAsWith(filePath, nil) }

// saveAsWith saves the script as filePath with the choices Save As's
// chooser made (nil: none made; where a bundle's drafts go is asked).
func (w *MainWindow) saveAsWith(filePath string, chosen *relocation) {
	if f, ok := otherSaveFormat(filePath); ok && !w.markdown {
		w.saveOtherCopy(filePath, f) // a copy in another program's format (other_formats.go)
		return
	}
	w.afterBundleWrites(func() {
		flattening := w.bundle != nil && len(w.bundle.extras) > 0 && bundleKindOf(filePath) == notBundle
		if flattening && chosen == nil {
			w.askFlatten(filePath, func(how flattenChoice) {
				w.finishSaveAs(filePath, relocation{how: how})
			})
			return
		}
		r := relocation{}
		if chosen != nil {
			r = *chosen
		}
		if flattening && r.how == flattenDrop {
			ask := &flattenAsk{}
			w.flattenAsked = ask
			ask.confirmDrop = func(ok bool) {
				if ok {
					w.finishSaveAs(filePath, r)
				}
			}
			showConfirmDialog(T("Leave the Drafts Out?"),
				T("%s will be saved without its drafts and production files. %s keeps them, as it is on disk now.", filepath.Base(filePath), filepath.Base(w.bundle.Path)), ask.confirmDrop, w.fyneWindow)
			return
		}
		w.finishSaveAs(filePath, r)
	})
}

// finishSaveAs writes the script to filePath, with every file belonging
// to it (relocate.go), and makes it the window's file.
func (w *MainWindow) finishSaveAs(filePath string, r relocation) {
	flattening := w.bundle != nil && len(w.bundle.extras) > 0 && bundleKindOf(filePath) == notBundle
	r.rename, r.from, r.to = false, w.currentFile, filePath
	how := r.how
	err := w.relocate(r, func(err error) {
		if err != nil {
			showErrorDialog(fmt.Errorf(T("failed to save file: %v"), err), w.fyneWindow)
			return
		}
		if flattening {
			w.setStatus(map[flattenChoice]string{
				flattenKept:   T("Saved; its drafts are kept by Accolade, found again when you open it here"),
				flattenFolder: T("Saved; its drafts are in %s beside it", filepath.Base(productionFolderOf(filePath))),
				flattenDrop:   T("Saved, without its drafts"),
			}[how])
		}
		if inBrowser {
			offerDownload(filePath)
			return
		}
		if !flattening && w.fyneWindow != nil {
			showInfoDialog(T("File Saved"), T("File saved to %s", filepath.Base(filePath)), w.fyneWindow)
		}
	})
	if err != nil {
		showErrorDialog(fmt.Errorf(T("failed to save file: %v"), err), w.fyneWindow)
	}
}

// flattenChoices are where a bundle's drafts can go as it is saved plain:
// the browser has no folder beside a file.
func flattenChoices(browser bool) []flattenChoice {
	if browser {
		return []flattenChoice{flattenKept, flattenDrop}
	}
	return []flattenChoice{flattenKept, flattenFolder, flattenDrop}
}

// flattenAsk is the question asked (for the tests: choose answers it, as
// the dialog's Save does; confirmDrop the "leave them out?" that follows).
type flattenAsk struct {
	choose      func(flattenChoice)
	confirmDrop func(bool)
}

// askFlatten asks where the bundle's drafts go as it is saved as the plain
// file p, then calls then with the answer (not if cancelled).
func (w *MainWindow) askFlatten(p string, then func(flattenChoice)) {
	bundle := filepath.Base(w.bundle.Path)
	what := "drafts"
	if h, err := versions.Read(w.extrasHome()); err == nil && len(h.Versions) == 1 { // the documents' beside it too
		what = "draft"
	} else if err == nil && len(h.Versions) > 1 {
		what = T("%d drafts", len(h.Versions))
	}
	choices := flattenChoices(inBrowser)
	labels := make([]string, len(choices))
	for i, c := range choices {
		switch c {
		case flattenKept:
			labels[i] = T("Kept by Accolade (they come back when you open %s here)", filepath.Base(p))
		case flattenFolder:
			labels[i] = T("In %s beside the file", filepath.Base(productionFolderOf(p)))
		case flattenDrop:
			labels[i] = T("Left out (%s keeps them)", bundle)
		}
	}
	radio := widget.NewRadioGroup(trAll(labels), nil)
	radio.Required = true
	radio.SetSelected(T(labels[0]))
	text := wrappedLabel(T("%s is plain Fountain: it cannot hold the %s kept in %s. Where should they go?", filepath.Base(p), what, bundle))
	ask := &flattenAsk{}
	w.flattenAsked = ask
	ask.choose = func(how flattenChoice) {
		if how != flattenDrop {
			then(how)
			return
		}
		ask.confirmDrop = func(ok bool) {
			if ok {
				then(how)
			}
		}
		showConfirmDialog(T("Leave the Drafts Out?"),
			T("%s will be saved without the %s. %s keeps them, as it is on disk now.", filepath.Base(p), what, bundle),
			ask.confirmDrop, w.fyneWindow)
	}
	d := dialog.NewCustomConfirm(T("Where Should the Drafts Go?"), T("Save"), T("Cancel"), container.NewVBox(text, radio), func(ok bool) {
		if !ok {
			return
		}
		for i, l := range labels {
			if l == fromUI(radio.Selected) {
				ask.choose(choices[i])
			}
		}
	}, w.fyneWindow)
	d.Resize(fitDialog(w.fyneWindow, 520, 300))
	d.Show()
}

// highlandWarning says, once per file, that Highland may drop Accolade's
// files from a .highland.
func (w *MainWindow) highlandWarning(p string) {
	key := absPath(p)
	if w.highlandWarned[key] {
		return
	}
	if w.highlandWarned == nil {
		w.highlandWarned = map[string]bool{}
	}
	w.highlandWarned[key] = true
	if w.fyneWindow == nil {
		return
	}
	showInfoDialog(T("Highland May Drop Accolade's Files"),
		T("Saved as %s. Accolade keeps the script's drafts (and its source) inside the file, under assets/. Highland has not been tried with them yet: when Highland saves this file, it may leave them out. To keep them safe, keep a copy as .accolade (File > Save As…). This is said once for this file.", filepath.Base(p)),
		w.fyneWindow)
}

// warnsHighland tells whether saving to p should give the Highland
// warning: a .highland holding Accolade's files (extra carried in, or
// the bundle's), not warned about before.
func (w *MainWindow) warnsHighland(p string, extra []lb.File) bool {
	if !strings.EqualFold(filepath.Ext(p), ".highland") {
		return false
	}
	b := w.bundle
	ours := len(extra) > 0
	if b != nil {
		entry, _ := w.bundleSource()
		ours = ours || len(b.extras) > 0 || entry != ""
		if b.ours.HighlandWarned && strings.EqualFold(filepath.Ext(b.Path), ".highland") {
			return false // said for this file (or the one it is a copy of)
		}
	}
	return ours && !w.highlandWarned[absPath(p)]
}
