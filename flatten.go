// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"os"
)

// Saving a bundle that has extras (drafts, production files) as a plain
// .fountain: the text keeps what is in it (scene numbers, OMITTED, the
// blocks); the extras go where the writer chose (docs/PRODUCTION.md §4):
// a copy Accolade keeps (the default), Name.production/ beside the file
// (desktop only), or nowhere, after asking. Reopening the plain file
// finds them again (extras.go: the kept copy by its path, else the
// folder beside).

// flattenChoice is where a bundle's extras go as it is saved plain.
type flattenChoice int

const (
	flattenKept   flattenChoice = iota // a copy Accolade keeps
	flattenFolder                      // Name.production/ beside the file
	flattenDrop                        // left out
)

// leftBundle puts what bundle b kept beside the plain script at p, now
// written, as the script leaves the bundle: its source (entry, src;
// entry "" none) beside it where a rename put it (sourceBeside), else
// kept by Accolade; its drafts and production files as flattenTo says.
// A window's save and a terminal's alike.
func (w *docFile) leftBundle(b *textBundle, p, entry string, src []byte) error {
	how := w.flattenTo
	w.flattenTo = flattenKept
	switch {
	case entry == "":
	case w.sourceBeside != "": // beside it, with the drafts' folder (relocate.go)
		if err := writeFileAtomic(w.sourceBeside, src); err != nil {
			return fmt.Errorf(T("the script is saved, but its source could not be put beside it: %v"), err)
		}
	case w.chosenSource(p) == "":
		if kept, err := keepSourceCopy(w.sourceName(sourceRef{}), string(src)); err == nil {
			w.rememberSource(p, kept)
		}
	}
	if err := w.placeFlattened(b, p, how); err != nil {
		return fmt.Errorf(T("the script is saved, but its drafts could not be kept: %v"), err)
	}
	return nil
}

// placeFlattened puts bundle b's extras where how says, for the plain
// script at p.
func (w *docFile) placeFlattened(b *textBundle, p string, how flattenChoice) error {
	if len(b.extras) == 0 {
		return nil
	}
	old := w.chosenExtras(p) // a kept copy from an earlier save under this name: replaced
	if how != flattenKept && old != "" {
		w.rememberExtras(p, "")
		if isKeptExtras(old) {
			os.RemoveAll(old)
		}
	}
	if how == flattenDrop {
		return nil
	}
	files, err := (extrasHome{kind: extrasBundle, b: b}).all()
	if err != nil {
		return err
	}
	if how == flattenFolder && !inBrowser {
		return extrasFolder(productionFolderOf(p)).write(files)
	}
	dir, err := newKeptExtras(p)
	if err != nil {
		return err
	}
	if err := dir.write(files); err != nil {
		os.RemoveAll(string(dir))
		return err
	}
	w.rememberExtras(p, string(dir))
	if isKeptExtras(old) && old != string(dir) {
		os.RemoveAll(old)
	}
	return nil
}
