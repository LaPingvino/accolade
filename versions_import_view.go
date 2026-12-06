// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/overlay"
)

// Import as Version's dialog (versions_import.go): the files read, in
// their order, with what each is (its set and date, its marks), more
// files or a folder to add, who they came from, what the first is based
// on and, for a screenplay's revision sets, whether their line becomes
// the official one.

// versionImport is one Import as Version, its files read so far.
type versionImport struct {
	w     *MainWindow
	rr    receivedReader
	files []*receivedFile
	h     *history
	// the dialog's
	list    *bidiLabel
	from    *widget.Entry
	basedOn *widget.Select
	bases   []savedDraft // basedOn's, after "(nothing)"
	guessed bool         // basedOn as guessed, not chosen
	setting bool         // basedOn being set by the guess
	off     *widget.Check
	note    *bidiLabel
	d       *dialog.ConfirmDialog
	busy    int // files being read
}

// importAsVersion is Versions > Import as Version…: a file chosen, then
// the dialog (more files or a folder can be added there).
func (w *MainWindow) importAsVersion() {
	if w.textEditor == nil {
		return
	}
	w.chooseFile(importVersionExtensions(w.markdown), func(p string) { w.importVersionsFrom([]string{p}) })
}

// importVersionsFrom reads the files at paths and shows the dialog.
func (w *MainWindow) importVersionsFrom(paths []string) {
	w.afterBundleWrites(func() {
		h, err := readHistory(w.extrasHome())
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		iv := &versionImport{w: w, rr: w.receivedReaderOf(), h: h, guessed: true}
		iv.rr.outside = w.readOutside
		iv.show()
		iv.add(paths)
	})
}

// slowToRead tells whether a file is read in the background: a PDF,
// a screenplay's Final Draft file, a document's Word, ODT or HTML (none
// of them read as Merge Changes… reads a copy); the others are read at
// once.
func slowToRead(path string, markdown bool) bool {
	ext := strings.ToLower(filepath.Ext(path))
	if markdown {
		return slices.Contains([]string{".pdf", ".docx", ".odt", ".html", ".htm", ".xhtml"}, ext)
	}
	return ext == ".pdf" || ext == ".fdx" || isFDRFile(path)
}

// add reads the files at paths (a file already there is read again in
// its place) and puts them in order.
func (iv *versionImport) add(paths []string) {
	w := iv.w
	put := func(f *receivedFile) {
		iv.files = slices.DeleteFunc(iv.files, func(o *receivedFile) bool { return o.path == f.path })
		for _, o := range iv.files {
			o.guessed, o.colour = false, o.setName()
		}
		iv.files = append(iv.files, f)
		orderReceived(iv.files, iv.rr.order)
	}
	var problems []string
	for _, p := range paths {
		if !slowToRead(p, iv.rr.markdown) {
			f, err := iv.rr.read(context.Background(), p)
			if err != nil {
				problems = append(problems, err.Error())
				continue
			}
			put(f)
			continue
		}
		iv.busy++
		rr := iv.rr
		rr.outside = nil // not on this goroutine: the slow ones need none
		type got struct {
			f   *receivedFile
			err error
		}
		inBackground(func() got {
			f, err := rr.read(context.Background(), p)
			return got{f, err}
		}, func(g got) {
			iv.busy--
			if g.err != nil {
				showErrorDialog(g.err, w.fyneWindow)
			} else {
				put(g.f)
			}
			iv.refresh()
		})
	}
	if len(problems) > 0 {
		showErrorDialog(fmt.Errorf("%s", strings.Join(problems, "\n")), w.fyneWindow)
	}
	iv.refresh()
}

// setName is a file's set again, as read (a guess undone).
func (f *receivedFile) setName() string {
	if n := len(f.sets); n > 0 {
		return f.sets[n-1].Name
	}
	return ""
}

// addFolder adds the files of a folder Import as Version reads.
func (iv *versionImport) addFolder() {
	w := iv.w
	d := dialog.NewFolderOpen(func(u fyne.ListableURI, err error) {
		if err != nil || u == nil {
			return
		}
		iv.add(importableIn(u.Path(), importVersionExtensions(w.markdown)))
	}, w.fyneWindow)
	if w.currentFile != "" {
		if l, err := storage.ListerForURI(storage.NewFileURI(filepath.Dir(w.currentFile))); err == nil {
			d.SetLocation(l)
		}
	}
	d.Show()
}

// importableIn are the files in dir (not in its folders) with one of
// exts, by name.
func importableIn(dir string, exts []string) []string {
	es, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range es {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if slices.ContainsFunc(exts, func(x string) bool { return strings.EqualFold(x, filepath.Ext(e.Name())) }) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	slices.Sort(out)
	return out
}

// show makes the dialog.
func (iv *versionImport) show() {
	w := iv.w
	iv.list = wrappedLabel("")
	iv.from = widget.NewEntry()
	iv.from.SetPlaceHolder(T("a producer, an editor, the production office…"))
	if w.settings != nil {
		iv.from.SetText(w.settings.GetString(receivedFromPref))
	}
	none := T("(nothing)")
	labels := []string{none}
	ds := slices.Clone(iv.h.ordered())
	slices.Reverse(ds)
	for _, d := range ds {
		iv.bases = append(iv.bases, d)
		labels = append(labels, draftLabel(d))
	}
	iv.basedOn = widget.NewSelect(labels, nil)
	iv.basedOn.SetSelectedIndex(0)
	iv.basedOn.OnChanged = func(string) {
		if !iv.setting {
			iv.guessed = false // chosen: kept as more files come
		}
	}
	iv.off = widget.NewCheck(T("Their line becomes the official line: their sets are the revision colours"), nil)
	iv.off.Hide()
	iv.note = wrappedLabel("")
	iv.note.Importance = widget.LowImportance
	addFile := widget.NewButtonWithIcon(T("Add a File…"), theme.ContentAddIcon(), func() {
		w.chooseFile(importVersionExtensions(w.markdown), func(p string) { iv.add([]string{p}) })
	})
	addFolder := widget.NewButtonWithIcon(T("Add a Folder…"), theme.FolderOpenIcon(), iv.addFolder)
	clearList := widget.NewButtonWithIcon(T("Clear List"), theme.ContentClearIcon(), func() {
		iv.files, iv.guessed = nil, true
		iv.refresh()
	})
	if inBrowser {
		addFolder.Hide() // the browser picks files, not folders
	}
	intro := wrappedLabel(T("A version from someone else, kept as it is: compared with yours, never written into your script. Several revised PDFs (White, Blue, Pink…) rebuild their history, each based on the one before."))
	where := wrappedLabel(draftsWhere(w))
	where.Importance = widget.LowImportance
	form := widget.NewForm(
		widget.NewFormItem(T("From"), iv.from),
		widget.NewFormItem(T("Based on"), iv.basedOn),
	)
	content := container.NewVBox(intro, widget.NewSeparator(), iv.list, hbox(addFile, addFolder, clearList), form, iv.off, iv.note, where)
	iv.d = dialog.NewCustomConfirm(T("Import as Version"), T("Import"), T("Cancel"), container.NewVScroll(content), func(ok bool) {
		w.importing = nil
		if ok {
			iv.run()
		}
	}, w.fyneWindow)
	w.importing = iv
	iv.d.Resize(fitDialog(w.fyneWindow, 600, 560))
	iv.d.Show()
	w.fyneWindow.Canvas().Focus(iv.from)
}

// refresh shows the files as they are now, the guess of the base, and
// what the import will do with the official line.
func (iv *versionImport) refresh() {
	if iv.list == nil {
		return
	}
	var b strings.Builder
	for i, f := range iv.files {
		fmt.Fprintf(&b, "%d. %s", i+1, f.title())
		if !f.date.IsZero() {
			b.WriteString(" · " + f.date.Local().Format("2 Jan 2006"))
		}
		b.WriteString(" · " + f.name)
		if f.guessed {
			b.WriteString(" · " + T("White: the series' first, its set not named"))
		}
		if pagesLike(f) && f.overlaid == "" {
			b.WriteString(" · " + T("revised pages: %s", strings.Join(overlay.Labels(f.pages, 8), ", ")))
		}
		if f.overlaid != "" {
			b.WriteString(" · " + T("put over “%s”", f.overlaid))
		}
		if len(f.marks) > 0 {
			b.WriteString(" · " + TN(len(f.marks), "%d line marked", "%d lines marked"))
		}
		b.WriteString("\n")
	}
	if iv.busy > 0 {
		b.WriteString(T("Reading %s…", TN(iv.busy, "%d file", "%d files")) + "\n")
	}
	if len(iv.files) == 0 && iv.busy == 0 {
		b.WriteString(T("No file yet: Add a File… or Add a Folder…"))
	}
	iv.list.SetText(strings.TrimSpace(b.String()))
	if iv.guessed && len(iv.files) > 0 {
		base := iv.w.guessBaseFor(iv.h, iv.files[0])
		iv.setting = true
		iv.basedOn.SetSelectedIndex(0)
		if i := slices.IndexFunc(iv.bases, func(d savedDraft) bool { return d.ID == base }); i >= 0 {
			iv.basedOn.SetSelectedIndex(i + 1)
		}
		iv.setting = false
	}
	// the official line: theirs if none is yet, else as chosen
	coloured := slices.ContainsFunc(iv.files, func(f *receivedFile) bool { return f.colour != "" })
	official, _ := iv.h.officialLine()
	iv.off.Hide()
	iv.note.SetText("")
	switch {
	case iv.w.markdown || !coloured:
	case official == "":
		iv.note.SetText(T("Nothing has gone out on your side yet: their sets become the revision colours (Details… can change that later)."))
	default:
		iv.off.Show()
	}
	if iv.d != nil {
		iv.d.Refresh()
	}
}

// run imports the files as versions: revised pages among them asked
// about and put over the version before them first.
func (iv *versionImport) run() {
	w := iv.w
	if iv.busy > 0 {
		iv.again(fmt.Errorf("%s", T("Some files are still being read: import again when they are")))
		return
	}
	if len(iv.files) == 0 {
		return
	}
	from := strings.TrimSpace(iv.from.Text)
	if from == "" {
		from = T("someone else")
	} else if w.settings != nil {
		w.settings.SetString(receivedFromPref, from)
		_ = w.settings.Save()
	}
	p := receivedPlan{from: from, official: iv.off.Visible() && iv.off.Checked, files: iv.files, ext: draftExt(w.markdown)}
	if i := iv.basedOn.SelectedIndex(); i > 0 {
		p.base = iv.bases[i-1].ID
	}
	w.pagesOverPlan(p, func(ok bool) {
		if !ok {
			iv.w.importing = iv
			iv.d.Show() // as it was: nothing lost
			return
		}
		iv.write(p, from)
	})
}

// write imports the plan's files as versions.
func (iv *versionImport) write(p receivedPlan, from string) {
	w := iv.w
	var got []savedDraft
	w.writeHistoryFiles(func(r extrasReader) ([]bundleFile, error) {
		ds, files, err := importReceived(r, p, time.Now())
		got = ds
		return files, err
	}, func(err error) {
		if err != nil {
			iv.again(fmt.Errorf(T("could not import it as a version: %v"), err))
			return
		}
		w.versionsChanged()
		w.showVersions()
		w.setStatus(T("%s from %s, on their own line: compare them with yours, or take their changes with Merge into Now…, in the Versions view", TN(len(got), "%d version imported", "%d versions imported"), from))
	})
}

// again shows err, then the dialog again as it was: nothing read is
// lost, and a file can be taken out by reading the folder anew.
func (iv *versionImport) again(err error) {
	iv.w.importing = iv
	iv.d.Show()
	showErrorDialog(err, iv.w.fyneWindow)
}

// mergeVersionIntoNow is the Versions view's Merge into Now…: a received
// version's changes taken into the script, compared against the version
// it is based on (Compare, merging: Take or Leave each), the merge then
// based on both.
func (w *MainWindow) mergeVersionIntoNow(rows []savedDraft, d savedDraft) {
	h, err := w.historyNow()
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	base := ""
	if len(d.Parents) > 0 {
		base = d.Parents[0]
	} else if data, err := w.extrasHome().readExtra(d.Text); err == nil {
		text, _ := decodeScript(data)
		base = w.guessBase(h, text)
	}
	if base == "" {
		base = nowID // compared with the script now: every difference theirs
	}
	showCompareWith(w, rows, base, d.ID, nil, true)
}
