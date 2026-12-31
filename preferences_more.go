// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/lex"
	"github.com/LaPingvino/lexington/rules"
)

// Two kinds of setting Preferences shows that are not in the settings
// file: Production's Revision Order, which is Lexington's (RevisionOrder
// in lexington.toml, the exports and the lexington command read it too),
// and Scanned PDFs: the OCR in use and the pages it keeps (ocr_cache.go).
// Neither is in writeFields: a change writes its own file at once.

// Rows' keys for them (no setting of Accolade's has these names).
const (
	revisionOrderRow = "revision-order"
	ocrEngineRow     = "ocr-engine"
	ocrCacheRow      = "ocr-cache"
)

// revisionOrderTitles are Lexington's orders' titles, translated where
// they are shown.
var revisionOrderTitles = []string{TL("WGA, recommended"), TL("WGA with Tan"), TL("Final Draft's defaults"),
	TL("Double White"), TL("Tan and Ivory"), TL("BBC, pink first")}

// revisionOrderLabel is how the list names order key of c: its own
// Name, or a built-in one's title in the interface's language.
func revisionOrderLabel(c rules.TOMLConf, key string) string {
	if o, own := c.RevisionOrders[key]; own && o.Name != "" {
		return o.Name
	}
	return T(c.RevisionOrderName(key))
}

// offerRevisionOrders fills the Revision Order list from Lexington's
// settings as they are now (orders of one's own come and go with them),
// the one they choose selected.
func (pd *PreferencesDialog) offerRevisionOrders() {
	was := pd.loading
	pd.loading = true
	defer func() { pd.loading = was }()
	c := lexSettings
	pd.revisionOrderKeys = c.RevisionOrderNames()
	labels := make([]string, len(pd.revisionOrderKeys))
	for i, k := range pd.revisionOrderKeys {
		labels[i] = revisionOrderLabel(c, k)
	}
	pd.revisionOrderSelect.SetOptions(labels)
	chosen := cmp.Or(c.RevisionOrder, lex.DefaultRevisionSequence)
	for i, k := range pd.revisionOrderKeys {
		if k == chosen {
			pd.revisionOrderSelect.SetSelectedIndex(i)
		}
	}
	pd.showRevisionOrder()
}

// showRevisionOrder says under Revision Order what the chosen order is:
// its colours, and what comes after the last.
func (pd *PreferencesDialog) showRevisionOrder() {
	i := pd.revisionOrderSelect.SelectedIndex()
	if i < 0 || i >= len(pd.revisionOrderKeys) {
		pd.revisionOrderLine.SetText(T("Orders of your own go in Lexington's settings (Edit Lexington Settings…)."))
		return
	}
	q, err := lexSettings.RevisionSequence(pd.revisionOrderKeys[i])
	line := ""
	if err != nil || len(q.Colors) == 0 {
		why := T("no colours")
		if err != nil {
			why = err.Error()
		}
		line = T("This order cannot be read (%s): the WGA's is used.", why)
	} else {
		names := make([]string, len(q.Colors)+1)
		for n := range names {
			names[n] = q.Name(n)
		}
		line = T("Issue Draft… names the revisions in this order: %s.", strings.Join(names[:len(q.Colors)], ", ")+" … "+names[len(q.Colors)])
	}
	pd.revisionOrderLine.SetText(line + " " + T("Orders of your own go in Lexington's settings (Edit Lexington Settings…)."))
}

// revisionOrderChosen writes the order chosen into Lexington's settings
// and shows it at once: the margin's marks, the next colour.
func (pd *PreferencesDialog) revisionOrderChosen() {
	if pd.loading {
		return
	}
	i := pd.revisionOrderSelect.SelectedIndex()
	if i < 0 || i >= len(pd.revisionOrderKeys) {
		return
	}
	if err := setRevisionOrder(pd.revisionOrderKeys[i]); err != nil {
		showErrorDialog(err, pd.host)
		pd.offerRevisionOrders() // the file's choice again
		return
	}
	pd.showRevisionOrder()
	if pd.app != nil {
		for _, w := range pd.app.windows {
			w.updateRevisionMarks()
		}
	}
}

// setRevisionOrder makes key Lexington's settings' RevisionOrder, the
// rest of the file as it was (its comments too); the recommended order
// is the one a file without RevisionOrder has, so it takes it out.
func setRevisionOrder(key string) error {
	d := newTOMLDoc(lexingtonConfig(), lexingtonSettingsText())
	op := set(key, "RevisionOrder")
	if key == lex.DefaultRevisionSequence {
		op = drop("RevisionOrder")
	}
	if err := d.edit(op); err != nil {
		return err
	}
	if d.text == d.saved {
		return nil
	}
	return saveLexingtonSettings(d.text)
}

// showOCREngine says which OCR reads scanned pages, and in what
// languages: the built-in one (tompouce), over the model data
// installed here and its built-in English (in the browser, English
// only).
func (pd *PreferencesDialog) showOCREngine() {
	pd.ocrAllButton.Hide()
	langs := ocrInstalled()
	pd.ocrEngineLabel.SetText(T("Built-in (tompouce)"))
	const shown = 10
	var names []string
	for i, l := range firstLanguages(langs, uiLanguage(), pd.settings.GetString("script-language")) {
		if i == shown {
			names = append(names, TN(len(langs)-shown, "%d more", "%d more"))
			pd.ocrAllButton.SetText(T("All %d Languages…", len(langs)))
			pd.ocrAllButton.OnTapped = func() { pd.showOCRLanguages(langs) }
			pd.ocrAllButton.Show()
			break
		}
		names = append(names, ocrLanguageLabel(l))
	}
	pd.ocrLanguagesLine.SetText(T("Reads %s", strings.Join(names, ", ")) + "\n" + builtInOCRNote())
}

// firstLanguages are langs with those of first that are among them
// (the interface's, new scripts') in front: what the line names first.
func firstLanguages(langs []string, first ...string) []string {
	var out []string
	for _, f := range first {
		if m := ocrMatch(f, langs); m != "" && !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	for _, l := range langs {
		if !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	return out
}

// showOCRLanguages lists every language OCR reads, to look one up by
// typing its name or code.
func (pd *PreferencesDialog) showOCRLanguages(langs []string) {
	p := newLanguagePicker(langs, "")
	p.says.Hide() // nothing is chosen here: only looked up
	info := wrappedLabel(T("The built-in OCR (tompouce) reads %d languages here.", len(langs)) + " " + builtInOCRNote())
	d := dialog.NewCustom(T("Languages OCR Reads"), T("Close"), container.NewBorder(info, nil, nil, nil, p), pd.host)
	showDialogSized(pd.host, d, 460, 520)
	pd.host.Canvas().Focus(p.filter)
}

// showOCRCache puts the cache's size on its button (none: nothing to
// clear).
func (pd *PreferencesDialog) showOCRCache() {
	if inBrowser && ocrBrowserCacheSize != nil {
		// The browser's cache is its kept English model, in Cache
		// Storage: asking how much it holds waits on promises, so
		// the button fills in when the answer comes.
		pd.ocrCacheButton.SetText(T("Clear OCR Cache (%s)", byteSize(0)))
		pd.ocrCacheButton.Disable()
		go func() {
			n, kept := ocrBrowserCacheSize()
			uiDo(func() {
				pd.ocrCacheButton.SetText(T("Clear OCR Cache (%s)", byteSize(n)))
				if kept && n > 0 {
					pd.ocrCacheButton.Enable()
				} else {
					pd.ocrCacheButton.Disable()
				}
			})
		}()
		return
	}
	n := ocrCacheSize()
	pd.ocrCacheButton.SetText(T("Clear OCR Cache (%s)", byteSize(n)))
	if n == 0 || inBrowser {
		pd.ocrCacheButton.Disable()
	} else {
		pd.ocrCacheButton.Enable()
	}
}

// clearOCRCacheTapped empties the cache and shows it empty.
func (pd *PreferencesDialog) clearOCRCacheTapped() {
	if inBrowser && ocrBrowserCacheClear != nil {
		pd.ocrCacheButton.Disable()
		go func() {
			err := ocrBrowserCacheClear()
			_ = clearOCRCache() // the session's pages too
			uiDo(func() {
				if err != nil {
					showErrorDialog(err, pd.host)
				}
				pd.showOCRCache()
			})
		}()
		return
	}
	if err := clearOCRCache(); err != nil {
		showErrorDialog(err, pd.host)
	}
	pd.showOCRCache()
}

// ocrCacheSize is how much the cache folder holds, in bytes.
func ocrCacheSize() int64 {
	dir := ocrCacheDir()
	if dir == "" {
		return 0
	}
	var all int64
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".hocr" {
			return nil
		}
		if info, err := d.Info(); err == nil {
			all += info.Size()
		}
		return nil
	})
	return all
}

// clearOCRCache forgets every page OCR read: the cache folder's and the
// session's (a page read again is read anew). The folder stays.
func clearOCRCache() error {
	ocrMem.Lock()
	clear(ocrMem.m)
	ocrMem.size = 0
	ocrMem.Unlock()
	dir := ocrCacheDir()
	if dir == "" {
		return nil
	}
	var first error
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".hocr" {
			return nil
		}
		if err := os.Remove(p); err != nil && first == nil {
			first = err
		}
		return nil
	})
	return first
}

// byteSize is a size as the interface writes it: KB below a megabyte,
// else MB.
func byteSize(n int64) string {
	if n < 1<<20 {
		return T("%d KB", (n+1023)>>10)
	}
	return T("%.1f MB", float64(n)/(1<<20))
}

// newOCRWidgets makes Scanned PDFs' fields.
func (pd *PreferencesDialog) newOCRWidgets() {
	pd.ocrEngineLabel = bidiText("")
	pd.ocrLanguagesLine = hint("")
	pd.ocrAllButton = widget.NewButton("", nil)
	pd.ocrAllButton.Importance = widget.LowImportance
	pd.ocrCacheButton = widget.NewButton("", pd.clearOCRCacheTapped)
	pd.showOCREngine()
	pd.showOCRCache()
}

// ocrCacheFolder says where the pages are kept (nothing in the browser).
func ocrCacheFolder() fyne.CanvasObject {
	dir := ocrCacheDir()
	if dir == "" || inBrowser {
		return nil
	}
	return hint(T("Kept in %s", dir))
}
