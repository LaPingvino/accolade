// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/LaPingvino/accolade/internal/editor"
)

// Renaming a script, or saving it as another file, with every file that
// belongs to it (script_files.go's plan), as one action: all or nothing.
// What it does to the files is journaled — files made, files renamed,
// files it would delete parked under a hidden name beside them — so a
// failure on the way, or File > Undo Rename after, puts everything back:
// the parked files return, the made ones go, the settings that remember
// a script's source, drafts and type are as they were, and so is the
// window. Parked files are deleted once nothing can take the rename back
// (another rename, another document, the window closed).

// fileJournal is what a rename or Save As did to the files.
type fileJournal struct {
	renamed  [][2]string // from, to
	created  []string    // made; removed again
	parked   [][2]string // a file it replaced or let go of, and where it is parked
	settings map[string][]string
	state    windowState
	from, to string // the script's file before and after
	text     string // the script's text then
	wrote    bool   // the script's text was written to the new file
	rename   bool   // a rename: the old file goes
	carried  bool   // the source goes into the new bundle
	print    string // the extras and source as they were after it (fingerprint)
	done     bool   // committed: what it parked is the undo's
}

// journalKeys are the settings a rename changes.
var journalKeys = []string{"source-files", "production-files", "document-types", "recent-files", looseReadingPref, cardsLookPref, titleChoicesPref, localFormatsPref}

// windowState is the window's part in a rename.
type windowState struct {
	currentFile, suggestedName, plainBundle, language  string
	suggestedForm                                      bundleKind
	unsavedSource, unsavedExtras                       string
	bundle                                             *textBundle
	markdown, hasChanges, noFountainCopy, languageSaid bool
}

// relocFront is a front end's part in a rename or Save As: the window's
// (MainWindow) or a terminal's (tuiSession). What a rename does to the
// files and the settings is the same code for both (relocateIn,
// rollback, undoRenameIn); the front end shows the script as it becomes,
// and writes it its own way (the window's bundles in the background, the
// terminal's at once).
type relocFront interface {
	doc() *docFile
	scriptEditor() *editor.ScriptEditor
	setStatus(text string)
	// the script's language, type and bundle as a rename sets them, the
	// views following
	setLanguage(lang string)
	setMarkdown(on bool)
	setBundle(b *textBundle)
	// the script's source and its Markdown now (an open source document's)
	sourceRef() sourceRef
	sourceText(r sourceRef) (string, error)
	// saveToFile writes the script to path, the file still the old one
	saveToFile(path string) error
	// afterBundleWrites runs f once the writes under way are done (at
	// once if none is); saveFailures counts the writes that failed, and
	// afterWrites runs then with whether one failed since failures and
	// whether another document came meanwhile
	afterBundleWrites(f func())
	saveFailCount() int
	afterWrites(failures int, then func(failed, moved bool))
	// writeDismissed writes the dismissed findings into the bundle
	writeDismissed(keys []string) error
	// what shows the script follows: scriptChange's at its end, the title,
	// the ribbon, the recent files' menus, what the views keep by its name
	scriptChange() func()
	updateTitle()
	ribbonRefresh()
	rememberRecent(path string)
	viewsAfterRename(oldPath, newPath string)
}

// beginJournal starts a journal of the script as f has it.
func beginJournal(f relocFront, from, to string) *fileJournal {
	w := f.doc()
	j := &fileJournal{settings: map[string][]string{}, from: from, to: to, text: f.scriptEditor().Text()}
	if w.settings != nil {
		for _, k := range journalKeys {
			j.settings[k] = w.settings.GetStringSlice(k)
		}
	}
	j.state = windowState{
		currentFile: w.currentFile, suggestedName: w.suggestedName, suggestedForm: w.suggestedForm, plainBundle: w.plainBundle, language: w.language,
		unsavedSource: w.unsavedSource, unsavedExtras: w.unsavedExtras,
		bundle: w.bundle, markdown: w.markdown, hasChanges: w.hasChanges, noFountainCopy: w.noFountainCopy,
		languageSaid: w.languageSaid,
	}
	return j
}

// move renames from to to (copying across file systems), journaled.
func (j *fileJournal) move(from, to string) error {
	if err := movePath(from, to); err != nil {
		return err
	}
	j.renamed = append(j.renamed, [2]string{from, to})
	return nil
}

// copy copies a file or folder from to to, journaled.
func (j *fileJournal) copy(from, to string) error {
	if err := copyPath(from, to); err != nil {
		os.RemoveAll(to)
		return err
	}
	j.created = append(j.created, to)
	return nil
}

// park moves p out of the way under a hidden name beside it, journaled;
// nothing there is no error.
func (j *fileJournal) park(p string) error {
	if _, err := os.Lstat(p); err != nil {
		return nil
	}
	to := filepath.Join(filepath.Dir(p), "."+filepath.Base(p)+".accolade-undo-"+strconv.FormatInt(time.Now().UnixNano(), 36))
	if err := movePath(p, to); err != nil {
		return err
	}
	j.parked = append(j.parked, [2]string{p, to})
	return nil
}

// made notes a file that was made, if it is there and not one renamed
// there.
func (j *fileJournal) made(p string) {
	if p == "" || !exists(p) {
		return
	}
	for _, m := range j.renamed {
		if absPath(m[1]) == absPath(p) {
			return
		}
	}
	j.created = append(j.created, p)
}

// undoFiles puts the files back: the made ones removed, the renamed ones
// back, the parked ones returned (last first).
func (j *fileJournal) undoFiles() error {
	var errs []string
	for i := len(j.created) - 1; i >= 0; i-- {
		if err := os.RemoveAll(j.created[i]); err != nil {
			errs = append(errs, err.Error())
		}
	}
	for i := len(j.renamed) - 1; i >= 0; i-- {
		if err := movePath(j.renamed[i][1], j.renamed[i][0]); err != nil {
			errs = append(errs, err.Error())
		}
	}
	for i := len(j.parked) - 1; i >= 0; i-- {
		os.RemoveAll(j.parked[i][0]) // what took its place, if anything
		if err := movePath(j.parked[i][1], j.parked[i][0]); err != nil {
			errs = append(errs, err.Error())
		}
	}
	j.created, j.renamed, j.parked = nil, nil, nil
	if len(errs) > 0 {
		return fmt.Errorf(T("not everything could be put back: %s"), strings.Join(errs, "; "))
	}
	return nil
}

// forget deletes what the journal parked: nothing takes it back now.
func (j *fileJournal) forget() {
	if j == nil {
		return
	}
	for _, p := range j.parked {
		os.RemoveAll(p[1])
	}
	j.parked = nil
}

// rollback puts the files, the settings and the script (as f has it)
// back as the journal found them.
func rollback(f relocFront, j *fileJournal) error {
	w := f.doc()
	err := j.undoFiles()
	if w.settings != nil {
		// only the entries of the script's two names: what other windows
		// remembered since stays
		mine := map[string]bool{}
		for _, p := range []string{j.from, j.to} {
			if p != "" {
				mine[absPath(p)] = true
			}
		}
		for _, k := range journalKeys {
			now := w.settings.GetStringSlice(k)
			var kept, back []string
			for _, e := range j.settings[k] {
				if mine[entryScript(e)] {
					back = append(back, e)
				}
			}
			for _, e := range now {
				if !mine[entryScript(e)] {
					kept = append(kept, e)
				}
			}
			if list := append(back, kept...); !slicesEqual(list, now) {
				w.settings.SetStringSlice(k, list)
			}
		}
		_ = w.settings.Save()
	}
	s := j.state
	w.currentFile, w.suggestedName, w.suggestedForm, w.plainBundle = s.currentFile, s.suggestedName, s.suggestedForm, s.plainBundle
	w.unsavedSource, w.unsavedExtras = s.unsavedSource, s.unsavedExtras
	b := s.bundle
	if b != nil { // as it is on disk again (a rename moved the one in hand)
		if nb, _, rerr := readBundle(s.currentFile); rerr == nil {
			b = nb
		} else {
			b.Path = s.currentFile
		}
	}
	f.setBundle(b)
	if w.markdown != s.markdown {
		f.setMarkdown(s.markdown)
	}
	if w.language != s.language {
		f.setLanguage(s.language)
	}
	w.noFountainCopy, w.languageSaid = s.noFountainCopy, s.languageSaid
	w.hasChanges = s.hasChanges || f.scriptEditor().Text() != j.text
	f.updateTitle()
	f.ribbonRefresh()
	return err
}

// entryScript is the script a remembered entry is about: "script\tsource",
// "markdown:script", or the path itself (recent files).
func entryScript(e string) string {
	if s, _, ok := strings.Cut(e, "\t"); ok {
		return absPath(s)
	}
	for _, p := range []string{"markdown:", "screenplay:"} {
		if s, ok := strings.CutPrefix(e, p); ok {
			return absPath(s)
		}
	}
	return absPath(e)
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// discard lets go of a file a rename leaves behind: parked while a rename
// runs (so it can be taken back), else deleted.
func (w *docFile) discard(p string) {
	if j := w.relocating; j != nil {
		if err := j.park(p); err == nil {
			return
		}
	}
	os.RemoveAll(p)
}

// movePath renames from to to, copying and then deleting where a rename
// cannot (another file system).
func movePath(from, to string) error {
	if err := os.Rename(from, to); err == nil {
		return nil
	} else if _, serr := os.Lstat(from); serr != nil {
		return err
	}
	if err := copyPath(from, to); err != nil {
		os.RemoveAll(to)
		return err
	}
	return os.RemoveAll(from)
}

// copyPath copies a file, or a folder with what is in it.
func copyPath(from, to string) error {
	st, err := os.Stat(from)
	if err != nil {
		return err
	}
	if !st.IsDir() {
		return copyFile(from, to, st.Mode().Perm())
	}
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		dst := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		return copyFile(p, dst, 0o644)
	})
}

func copyFile(from, to string, perm fs.FileMode) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// relocate carries out r: the script and its files renamed, or saved as
// another file, once the writes under way are done. done (may be nil)
// gets the outcome once it is known: the bundle written, or nothing done.
func (w *MainWindow) relocate(r relocation, done func(error)) error {
	if done == nil {
		done = func(error) {}
	}
	// the source and notes open as documents written, the script back in
	// the main editor: their homes move with it (document.go)
	w.leaveDocs()
	if w.bundleBusy() { // a save under way finishes first
		gen, file := w.bundleGen, w.currentFile
		w.afterBundleWrites(func() {
			if w.bundleGen != gen || w.currentFile != file {
				done(errors.New(T("another document was opened meanwhile: nothing was renamed or saved")))
				return
			}
			if err := relocateIn(w, r, done); err != nil {
				done(err)
			}
		})
		return nil
	}
	return relocateIn(w, r, done)
}

// relocateIn is a rename or Save As in f, with no bundle write pending:
// the window's (relocate) and the terminal's alike. Its error is what
// failed at once (then nothing changed); a bundle written in the
// background that fails puts everything back and says so (done).
func relocateIn(f relocFront, r relocation, done func(error)) error {
	w := f.doc()
	// the views follow at the end (state.go)
	defer f.scriptChange()()
	oldName := cmp.Or(r.from, w.suggestedName, w.untitledName())
	if r.rename && r.how == flattenDrop { // the bundle goes: nothing would keep them
		r.how = flattenKept
	}
	lang, noCopy := w.langAfter(r)
	said := w.languageSaid || r.lang != ""
	if r.rename && r.from == "" { // not saved yet: only the name it will be saved by
		w.suggestedName, w.suggestedForm = filepath.Base(r.to), r.form // the form chosen, for the first save
		f.setLanguage(lang)
		w.noFountainCopy, w.languageSaid = noCopy, said
		afterNewName(f, oldName, "", filepath.Base(r.to))
		done(nil)
		return nil
	}
	same := r.from != "" && (absPath(r.from) == absPath(r.to) || sameFile(r.from, r.to))
	if same && r.rename && filepath.Base(r.from) == filepath.Base(r.to) {
		if !w.reforms(r) && lang == w.language && noCopy == w.noFountainCopy && said == w.languageSaid {
			done(nil)
			return nil // nothing to do
		}
		// the same file, in another language: saved so (Edit > Script
		// Language… changes it back)
		f.setLanguage(lang)
		w.noFountainCopy, w.languageSaid = noCopy, said
		w.hasChanges = true
		_, w.bundleForm = w.kinds(r)
		err := f.saveToFile(r.from)
		w.bundleForm = notBundle
		if err != nil {
			return err
		}
		f.afterBundleWrites(func() { done(nil) })
		return nil
	}
	if _, err := os.Lstat(r.to); err == nil && r.rename && !same {
		return fmt.Errorf(T("%s already exists"), filepath.Base(r.to))
	}
	fromKind, toKind := w.kinds(r)
	reform := w.reforms(r)
	ref := sourceRef{}
	if !w.markdown {
		ref = f.sourceRef()
	}
	home := w.extrasHome()
	j := beginJournal(f, r.from, r.to)
	j.rename = r.rename
	j.carried = carries(fromKind, toKind, ref)
	w.relocating = j
	// the language and the Fountain copy as chosen (rollback puts them back)
	f.setLanguage(lang)
	w.noFountainCopy, w.languageSaid = noCopy, said
	// what may be made for the new name, to know it was
	keptSource, keptExtras := w.chosenSource(r.to), w.chosenExtras(r.to)
	oldSource, oldExtras := w.chosenSource(r.from), w.chosenExtras(r.from) // moved, not made
	folder, besideMd := productionFolderOf(r.to), strings.TrimSuffix(r.to, filepath.Ext(r.to))+".md"
	folderThere, besideMdThere := exists(folder), exists(besideMd)
	// what was made for the new name: a kept copy, the folder or the
	// source beside it
	noteMade := func() {
		if k := w.chosenSource(r.to); k != keptSource && k != oldSource {
			if strings.HasPrefix(k, keptSourcesDir()+string(filepath.Separator)) {
				j.made(filepath.Dir(k))
			}
		}
		if k := w.chosenExtras(r.to); k != keptExtras && k != oldExtras && isKeptExtras(k) {
			j.made(k)
		}
		if !folderThere {
			j.made(folder)
		}
		if !besideMdThere {
			j.made(besideMd)
		}
	}
	fail := func(err error) error {
		noteMade()
		w.flattenTo = flattenKept
		w.carrySource, w.sourceBeside = nil, ""
		w.relocating = nil
		rollback(f, j)
		return err
	}

	// the source beside the script follows its name (story.md: film.md)
	if t := w.besideTarget(r, ref); t != "" && !j.carried {
		var err error
		if r.rename {
			err = j.move(ref.Path, t)
		} else {
			err = j.copy(ref.Path, t)
		}
		if err != nil {
			return fail(fmt.Errorf(T("could not take %s along: %v"), filepath.Base(ref.Path), err))
		}
	}
	var after []func() // once the script is written: what the rename leaves behind
	failures := f.saveFailCount()
	if r.rename && sameKind(fromKind, toKind) && !reform {
		// the same kind of file: renamed, the folder beside it too
		wasPlain := w.isPlainBundle(r.from)
		if err := j.move(r.from, r.to); err != nil {
			return fail(fmt.Errorf(T("could not rename the file: %v"), err))
		}
		if w.bundle != nil {
			w.bundle.Path = r.to
		}
		if wasPlain {
			w.plainBundle = ""
			if strings.EqualFold(filepath.Ext(r.to), ".highland") {
				w.plainBundle = r.to
			}
		}
		if home.kind == extrasBeside {
			if to := productionFolderOf(r.to); !exists(to) {
				if err := j.move(string(home.dir), to); err != nil {
					return fail(fmt.Errorf(T("could not rename %s: %v"), filepath.Base(string(home.dir)), err))
				}
			}
		}
	} else {
		// written anew: a bundle made, left or changed for another kind
		if !same {
			if err := j.park(r.to); err != nil { // replaced (Save As over a file): back if it fails
				return fail(err)
			}
		}
		w.flattenTo = r.how
		w.carrySource = nil
		if j.carried {
			md, err := f.sourceText(ref)
			if err != nil {
				return fail(fmt.Errorf(T("could not read the source to carry in: %v"), err))
			}
			w.carrySource = []byte(md)
		}
		w.sourceBeside = ""
		if fromKind != notBundle && toKind == notBundle {
			w.sourceBeside = sourceOutBeside(r)
		}
		w.bundleForm = toKind
		err := f.saveToFile(r.to)
		w.carrySource, w.sourceBeside, w.bundleForm = nil, "", notBundle
		if !same { // a bundle may be written yet (in the background): its name noted now
			j.created = append(j.created, r.to)
		}
		if err != nil {
			return fail(err)
		}
		j.wrote = true
		if !r.rename {
			if h, ok := f.(sharer); ok {
				saySaved(h)
			}
		}
		if j.carried {
			if r.rename && ref.Origin == sourceBeside {
				p := ref.Path
				after = append(after, func() { w.discard(p) })
			}
		}
		if r.rename {
			from := r.from
			after = append(after, func() { w.discard(from) })
			if toKind != notBundle && fromKind == notBundle && home.kind == extrasBeside {
				dir := string(home.dir)
				after = append(after, func() { w.discard(dir) })
			}
		}
	}
	// the window follows: its file, its source's and drafts' memories, its
	// type and language
	w.currentFile = r.to
	w.suggestedName, w.suggestedForm = "", notBundle
	f.rememberRecent(r.to)
	afterNewName(f, oldName, r.from, r.to)
	noteMade()
	if j.carried {
		// carried in: the bundle has it now
		kept := ref.Path
		w.rememberSource(r.to, "")
		if r.rename && ref.Origin == sourceKept {
			w.rememberSource(r.from, "")
			after = append(after, func() {
				if strings.HasPrefix(kept, keptSourcesDir()+string(filepath.Separator)) {
					if dir := filepath.Dir(kept); dir != keptSourcesDir() {
						w.discard(dir)
					} else {
						w.discard(kept)
					}
				}
			})
		}
	}
	f.updateTitle()
	f.afterWrites(failures, func(failed, moved bool) { // moved: another document since
		if failed || !exists(r.to) { // the bundle could not be written: all back
			w.relocating = nil
			var err error
			if moved { // the files only: the window is another's now
				err = j.undoFiles()
			} else {
				err = rollback(f, j)
			}
			done(cmp.Or(err, fmt.Errorf(T("%s could not be written: nothing was changed"), filepath.Base(r.to))))
			return
		}
		for _, f := range after {
			f()
		}
		w.relocating = nil
		j.done = true
		w.dropRenameUndo() // only the last one, and not after a Save As
		if r.rename && !moved {
			if j.wrote {
				j.print = extrasPrint(f)
			}
			w.renameUndo = j
		} else {
			j.forget() // the file it replaced is gone for good
		}
		f.ribbonRefresh()
		done(nil)
	})
	return nil
}

// carries tells whether a script's source goes into the bundle it becomes:
// a plain script's kept copy or file beside (the bundle's own then).
func carries(fromKind, toKind bundleKind, ref sourceRef) bool {
	return fromKind == notBundle && toKind != notBundle && (ref.Origin == sourceKept || ref.Origin == sourceBeside)
}

// afterNewName is what a new name means for the script (a rename, Save
// As): the type and language it says, the source's, drafts' and other
// memories of it following.
func afterNewName(f relocFront, oldName, oldPath, newName string) {
	w := f.doc()
	newPath := w.currentFile
	if l := languageOf(newName); l != "" && bundleKindOf(newName) == notBundle {
		f.setLanguage(l)
		w.languageSaid = true
	}
	typeAfterRename(f, oldPath, oldName, newPath, newName)
	w.looseAfterRename(oldPath, newPath)
	w.cardsLookAfterRename(oldPath, newPath)
	w.titleHiddenAfterRename(oldPath, newPath)
	f.viewsAfterRename(oldPath, newPath)
	w.keepTitleChoice(newPath, cmp.Or(w.titleChoice, w.titleKept))
	w.keepFor(dualNamesChoicesPref, newPath, w.dualNames)
	w.keepFormatsFor(newPath)
	f.updateTitle()
}

// exists tells whether something is at p.
func exists(p string) bool {
	_, err := os.Lstat(p)
	return p != "" && err == nil
}

// errRenameChanged: Undo Rename would lose what changed since.
var errRenameChanged = errors.New(TL("Drafts, production files or the source changed since the rename: taking it back would lose that. Rename it back instead (File > Rename…)."))

// undoRename takes the last rename back (File > Undo Rename), once the
// writes under way are done.
func (w *MainWindow) undoRename() {
	undoRenameIn(w, func(err error) {
		switch {
		case errors.Is(err, errRenameChanged):
			showInfoDialog(T("Undo Rename"), T(err.Error()), w.fyneWindow)
		case err != nil:
			showErrorDialog(err, w.fyneWindow)
		}
	})
}

// undoRenameIn takes the last rename back in f, once the writes under
// way are done, saying so; done gets what failed (errRenameChanged: it
// would lose what changed since), not called if nothing was tried.
func undoRenameIn(f relocFront, done func(error)) {
	w := f.doc()
	j := w.renameUndo
	if j == nil || !w.canUndoRename() {
		f.setStatus(T("No rename to take back"))
		return
	}
	f.afterBundleWrites(func() {
		if w.renameUndo != j {
			return
		}
		if j.wrote && j.print != extrasPrint(f) {
			done(errRenameChanged)
			return
		}
		w.renameUndo = nil
		name := filepath.Base(j.to)
		if err := rollback(f, j); err != nil {
			done(err)
			return
		}
		f.setStatus(T("Rename taken back: %s is %s again", name, filepath.Base(cmp.Or(j.from, w.scriptName(), w.untitledName()))))
		done(nil)
	})
}

// canUndoRename tells whether Undo Rename can be given: the script is
// still the file the last rename made.
func (w *docFile) canUndoRename() bool {
	j := w.renameUndo
	return j != nil && w.currentFile != "" && absPath(w.currentFile) == absPath(j.to)
}

// extrasPrint is a fingerprint of the script's drafts, production files
// and source as they are now: Undo Rename after a conversion would lose
// what changed since.
func extrasPrint(f relocFront) string {
	w := f.doc()
	h := sha256.New()
	files, _ := w.extrasHome().all()
	for _, f := range files {
		fmt.Fprintf(h, "%s %d\n", f.Name, len(f.Data))
		h.Write(f.Data)
	}
	if !w.markdown {
		if md, err := f.sourceText(f.sourceRef()); err == nil {
			fmt.Fprintf(h, "source %d\n%s", len(md), md)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// dropRenameUndo lets the last rename's undo go (another document, the
// window closed): what it parked is deleted.
func (w *docFile) dropRenameUndo() {
	w.renameUndo.forget()
	w.renameUndo = nil
}

// The window's part (relocFront); the rest of it is the window's own
// methods.

func (w *MainWindow) saveFailCount() int { return w.saveFailures }

func (w *MainWindow) afterWrites(failures int, then func(failed, moved bool)) {
	gen, file := w.bundleGen, w.currentFile
	w.afterBundleWrites(func() {
		moved := w.bundleGen != gen || w.currentFile != file
		failed := w.saveFailures != failures
		if failed && !moved {
			w.saveFailures = failures
		}
		then(failed, moved)
	})
}

func (w *MainWindow) writeDismissed(keys []string) error { return w.writeBeside(keys) }

func (w *MainWindow) viewsAfterRename(oldPath, newPath string) {
	w.zoom.titleFor = "" // read again
}
