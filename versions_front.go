// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"slices"
	"unicode/utf8"

	lb "github.com/LaPingvino/lexington/bundle"
	"github.com/LaPingvino/lexington/versions"
)

// The versions' commands for either front end (docs/TUI.md): what they
// need of one beyond the session, and the commands made of it —
// Continue from Here…, Changes Since, the version chosen. The window
// writes a bundle's store through its queue, a terminal at once.

// versionsFront is a session that keeps versions.
type versionsFront interface {
	session
	// addDraftLike keeps the script now as a version like like (skipSame:
	// not if one holds it already); done gets it and whether one was added
	addDraftLike(like versions.Version, skipSame bool, done func(d versions.Version, added bool, err error))
	// addDraftText keeps text as a version like like (used for hand-off snapshots)
	addDraftText(like versions.Version, text []byte, skipSame bool, done func(d versions.Version, added bool, err error))
	// writeStoreFiles writes the files made from the store as it is, and
	// takes away those gone
	writeStoreFiles(filesOf func(r versions.Reader) (files []lb.File, gone []string, err error), done func(error))
	// versionsChanged: what shows the versions follows
	versionsChanged()
}

// showErrorIn shows err in s's front end: the window's error dialog, the
// terminal's status line.
func showErrorIn(s session, err error) {
	if w, ok := s.(*MainWindow); ok {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	s.setStatus(err.Error())
}

// writeStoreNow writes the files made from the store at once, and takes
// away those gone: in the bundle, else where the plain script's extras
// are (a kept copy made if it has none).
func (w *docFile) writeStoreNow(filesOf func(r versions.Reader) ([]lb.File, []string, error)) error {
	if w.bundle != nil {
		files, gone, err := filesOf(w.bundle)
		if err != nil {
			return err
		}
		nb, err := saveBundleFilesWithout(w.bundle, files, gone, false)
		if err == nil {
			w.bundle = nb
		}
		return err
	}
	home, err := w.ensureExtrasHome()
	if err != nil {
		return err
	}
	files, gone, err := filesOf(home.dir)
	if err == nil {
		err = home.dir.write(files)
	}
	if err == nil && len(gone) > 0 {
		err = home.dir.remove(gone)
	}
	return err
}

// writeHistoryNow is writeStoreNow with nothing gone.
func (w *docFile) writeHistoryNow(filesOf func(r versions.Reader) ([]lb.File, error)) error {
	return w.writeStoreNow(func(r versions.Reader) ([]lb.File, []string, error) {
		files, err := filesOf(r)
		return files, nil, err
	})
}

// writeHistoryIn changes the store's history.toml as edit says, checked
// first; done (may be nil) gets the error.
func writeHistoryIn(f versionsFront, edit func(h *versions.History) error, done func(error)) {
	f.writeStoreFiles(func(r versions.Reader) ([]lb.File, []string, error) {
		files, err := versions.WriteWith(r, edit)
		return files, nil, err
	}, done)
}

// versionsNewest are the versions, newest first.
func (w *docFile) versionsNewest() ([]versions.Version, error) {
	h, err := versions.Read(w.extrasHome())
	if err != nil || h == nil {
		return nil, err
	}
	ds := slices.Clone(h.Ordered())
	slices.Reverse(ds)
	return ds, nil
}

// chooseVersionIn asks for one of the versions, newest first; verb
// takes it.
func chooseVersionIn(f versionsFront, title, verb string, then func(versions.Version)) {
	ds, err := f.doc().versionsNewest()
	if err != nil {
		showErrorIn(f, err)
		return
	}
	if len(ds) == 0 {
		f.setStatus(T("No versions yet: Save Version… keeps one"))
		return
	}
	labels := make([]string, len(ds))
	for i, d := range ds {
		labels[i] = draftLabel(d)
	}
	askerOf(f).askForm(askForm{title: title, ok: verb, fields: []askField{{label: T("Version"), kind: askChoice, choices: labels, chosen: 0}}},
		func(fs []askField) {
			if i := fs[0].chosen; i >= 0 {
				then(ds[i])
			}
		})
}

// askContinueIn asks whether to continue from d, then does.
func askContinueIn(f versionsFront, d versions.Version) {
	what := T("The script becomes this version's text again, and the next version is based on it. The script as it is now is saved as a version first, so nothing is lost; Undo takes the text back.")
	done := T("Continuing from “%s”: the script as it was is saved as a version", d.Name)
	if f.isMarkdown() {
		what = T("The document becomes this version's text again, and the next version is based on it. The document as it is now is saved as a version first, so nothing is lost; Undo takes the text back.")
		done = T("Continuing from “%s”: the document as it was is saved as a version", d.Name)
	}
	confirmIn(f, T("Continue from “%s”?", d.Name), what, func() {
		continueIn(f, d, func(err error) {
			if err != nil {
				showErrorIn(f, err)
				return
			}
			f.setStatus(done)
		})
	})
}

// continueIn makes version d's text the script's, the script as it was
// saved as a version first (unless one holds it already), the text
// replaced in one undo step, and d made the head: the next version is
// based on it.
func continueIn(f versionsFront, d versions.Version, done func(error)) {
	w := f.doc()
	finish := func(err error) {
		f.versionsChanged()
		if done != nil {
			done(err)
		}
	}
	data, err := w.extrasHome().ReadExtra(d.Text)
	if err != nil {
		finish(fmt.Errorf(T("could not read the version %s: %v"), d.Name, err))
		return
	}
	text, _ := decodeScript(data)
	f.addDraftLike(versions.Version{Name: T("Before continuing from %s", d.Name), Kind: versions.KindDraft}, true, func(_ versions.Version, _ bool, err error) {
		if err != nil {
			finish(err)
			return
		}
		before := ""
		if h, err := versions.Read(w.extrasHome()); err == nil {
			before = h.Head
		}
		e := f.scriptEditor()
		mark := e.UndoSteps()
		e.Replace(0, utf8.RuneCountInString(e.Text()), text)
		step := &headStep{store: w.storeKey(), before: before, after: d.ID, pending: true}
		if e.UndoSteps() > mark {
			e.TagLastStep(step) // Undo takes the head back with the text
		}
		writeHistoryIn(f, func(h *versions.History) error {
			if _, ok := h.ByID(d.ID); !ok {
				return fmt.Errorf(T("the drafts store has no %s"), d.ID)
			}
			h.Head = d.ID
			return nil
		}, func(err error) {
			step.pending = false
			finish(err)
		})
	})
}

// headStepIn follows a Continue from Here step being undone (redo false)
// or redone: the head with the text. false keeps the step (its write is
// still under way).
func headStepIn(f versionsFront, st *headStep, redo bool) bool {
	if st.pending {
		f.setStatus(T("The versions are still being written: try again in a moment"))
		return false
	}
	if st.store != f.doc().storeKey() {
		return true
	}
	head := st.before
	if redo {
		head = st.after
	}
	st.pending = true
	writeHistoryIn(f, func(h *versions.History) error {
		if _, ok := h.ByID(head); !ok && head != "" {
			return nil // gone since: the head stays
		}
		h.Head = head
		return nil
	}, func(err error) {
		st.pending = false
		if err != nil {
			showErrorIn(f, fmt.Errorf(T("could not change the version: %v"), err))
		}
		f.versionsChanged()
	})
	return true
}

// sinceOptions are Changes Since's options: labels, and the version id
// each sets ("" my last sent-out), and which is chosen now.
func sinceOptions(f versionsFront) (labels, ids []string, at int, err error) {
	ds, err := f.doc().versionsNewest()
	if err != nil {
		return nil, nil, 0, err
	}
	chosen := f.doc().sinceID()
	labels, ids = []string{T("My Last Sent-Out Version")}, []string{""}
	for i, d := range ds {
		labels = append(labels, draftLabel(d))
		ids = append(ids, d.ID)
		if d.ID == chosen {
			at = i + 1
		}
	}
	return labels, ids, at, nil
}

// chooseSinceIn is Changes Since: my last sent-out version, or one of
// them all, as the version Flexible's marks count from.
func chooseSinceIn(f versionsFront, set func(id string)) {
	labels, ids, at, err := sinceOptions(f)
	if err != nil {
		showErrorIn(f, err)
		return
	}
	askerOf(f).askChoice(T("Changes Since"), labels, at, func(i int) {
		set(ids[i])
		if d, ok := f.doc().sinceVersion(); ok {
			f.setStatus(T("Since: %s", d.Name))
		} else {
			f.setStatus(T("Since: %s", T("nothing sent yet")))
		}
	})
}

// historyFileText reads history.toml as it is, or as it would be written
// from the store's versions (nil, nil if there are none yet).
func historyFileText(home versions.Reader) ([]byte, error) {
	data, err := home.ReadExtra(versions.HistoryName)
	if err == nil {
		return data, nil
	}
	h, herr := versions.Read(home)
	if herr != nil {
		return nil, herr
	}
	if len(h.Versions) == 0 {
		return nil, nil
	}
	return h.Encode(), nil
}

// saveHistoryText checks text as history.toml and writes it with its
// drafts.json projection; done gets any error.
func saveHistoryText(f versionsFront, text []byte, done func(error)) {
	f.writeStoreFiles(func(r versions.Reader) ([]lb.File, []string, error) {
		h, err := versions.Parse(text)
		if err == nil {
			err = h.Check(text, r)
		}
		if err != nil {
			return nil, nil, err
		}
		proj, err := h.Projection() // drafts.json follows, for an older Accolade
		if err != nil {
			return nil, nil, err
		}
		return []lb.File{{Name: versions.HistoryName, Data: text}, proj}, nil, nil
	}, func(err error) {
		if err == nil {
			f.versionsChanged()
			f.setStatus(T("history.toml saved"))
		}
		if done != nil {
			done(err)
		}
	})
}
