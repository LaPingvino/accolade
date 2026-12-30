// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"hash/fnv"
	"image/color"
	"net/url"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor"
)

// Spell-check in the editor: unknown words underlined in orange
// (never red-versus-green alone: the underline and the list carry
// the meaning, the colour only helps it be seen), right-click for
// suggestions, add-to-dictionary and ignore, Edit > Spelling for
// the list and the settings. Dictionaries are the system's
// hunspell ones, or downloaded ones (spell_download.go) — on the
// web, downloading is how spell-check arrives. Character names
// are exempt. LanguageTool is an explicit extra check, off by
// default, in the same settings.

const (
	spellEnabledPref = "spell-enabled"
	spellLangPref    = "spell-language"
)

// spellInk is the underline's colour: orange, distinct in both
// themes and for red/green colour blindness.
var spellInk = color.RGBA{R: 0xE6, G: 0x7E, B: 0x22, A: 0xFF}

func spellEnabled() bool {
	s := GetSettings()
	if !s.HasKey(spellEnabledPref) {
		return true // on where a dictionary exists; none installed accuses nobody
	}
	return s.GetBoolean(spellEnabledPref)
}

// spellDictChosen is the dictionary for the settings: the chosen
// language if set and installed, else script/interface match.
func spellDictChosen() *spellDict {
	if lang := strings.TrimSpace(GetSettings().GetString(spellLangPref)); lang != "" {
		if d, err := cachedSpellDict(lang); err == nil {
			return d
		}
	}
	return spellDictFor()
}

// spellScanCache is one window's scan, kept while the text and the
// exemptions stand (Inks is asked at every layout).
type spellScanCache struct {
	key     uint64
	issues  []spellIssue
	ignored map[string]bool
	version int
}

func (w *MainWindow) spellIssues() []spellIssue {
	if w.textEditor == nil {
		return nil
	}
	return spellIssuesFor(w.textEditor.Text(), w.markdown, &w.spell, w.docLanguage)
}

// spellIssuesFor is the scan, shared by the window and the
// terminal: cached in cache while text and exemptions stand.
func spellIssuesFor(text string, markdown bool, cache *spellScanCache, docLang string) []spellIssue {
	if !spellEnabled() {
		return nil
	}
	d := spellDictForDocument(docLang)
	if d == nil {
		return nil
	}
	h := fnv.New64a()
	h.Write([]byte(text))
	h.Write([]byte(d.Lang))
	fmt.Fprintf(h, "%d/%v", cache.version, markdown)
	key := h.Sum64()
	if cache.key == key {
		return cache.issues
	}
	exempt := map[string]bool{}
	for name := range characterNames(text) {
		for _, part := range strings.Fields(name) {
			exempt[strings.ToLower(part)] = true
		}
	}
	for word := range cache.ignored {
		exempt[word] = true
	}
	issues := spellScan(text, d, loadPersonalDict(), exempt, markdown)
	cache.key, cache.issues = key, issues
	return issues
}

// editorInksShown merges production's breakdown inks with the
// spell underlines.
func (w *MainWindow) editorInksShown() map[int][]editor.Ink {
	out := w.breakdownInksShown()
	issues := w.spellIssues()
	if len(issues) == 0 {
		return out
	}
	merged := make(map[int][]editor.Ink, len(out)+len(issues))
	for line, ks := range out {
		merged[line] = append(merged[line], ks...)
	}
	for _, is := range issues {
		merged[is.Line] = append(merged[is.Line],
			editor.Ink{Start: is.Start, End: is.End, Color: spellInk})
	}
	return merged
}

func (w *MainWindow) spellRefresh() {
	w.spell.key = 0
	w.spell.version++
	if w.textEditor != nil {
		w.textEditor.RedrawMarks()
	}
}

// spellIssueAt is the issue under the cursor, if any.
func (w *MainWindow) spellIssueAt() (spellIssue, bool) {
	if w.textEditor == nil {
		return spellIssue{}, false
	}
	text := w.textEditor.Text()
	cursor := w.textEditor.CursorOffset()
	lines := strings.Split(text, "\n")
	line, col := 0, cursor
	for i, l := range lines {
		n := len([]rune(l)) + 1
		if col < n {
			line = i
			break
		}
		col -= n
		line = i + 1
	}
	for _, is := range w.spellIssues() {
		if is.Line == line && col >= is.Start && col <= is.End {
			return is, true
		}
	}
	return spellIssue{}, false
}

// spellReplace replaces an issue's word, one undo step. When
// revisions are on it is recorded in the open revision set
// (correctionRevision): the margin mark takes that set's
// colour, the status line names it, Undo rejects the fix.
func (w *MainWindow) spellReplace(is spellIssue, with string) {
	lines := strings.Split(w.textEditor.Text(), "\n")
	if is.Line >= len(lines) {
		return
	}
	off := 0
	for i := 0; i < is.Line; i++ {
		off += len([]rune(lines[i])) + 1
	}
	w.textEditor.Replace(off+is.Start, off+is.End, with)
	w.spellRefresh()
	w.scheduleRevisionMarks()
	w.setStatus(w.correctionSaid(T("Fixed %q → %q", is.Word, with)))
}

func (w *MainWindow) spellAdd(word string) {
	if err := addPersonalWord(word); err != nil {
		w.setStatus(T("Could not add %q to your dictionary: %v", word, err))
		return
	}
	w.setStatus(T("Added %q to your dictionary", word))
	w.spellRefresh()
}

func (w *MainWindow) spellIgnore(word string) {
	if w.spell.ignored == nil {
		w.spell.ignored = map[string]bool{}
	}
	w.spell.ignored[strings.ToLower(word)] = true
	w.spellRefresh()
}

// spellHereItems are the context menu's spelling items for the
// word under the cursor: suggestions first, then add and ignore.
func (w *MainWindow) spellHereItems() []*fyne.MenuItem {
	is, ok := w.spellIssueAt()
	if !ok {
		return nil
	}
	var items []*fyne.MenuItem
	if d := spellDictForDocument(w.docLanguage); d != nil {
		for _, sug := range d.suggest(is.Word, 5) {
			sug := sug
			items = append(items, fyne.NewMenuItem(sug, func() { w.spellReplace(is, sug) }))
		}
	}
	items = append(items,
		fyne.NewMenuItem(T("Add %q to Dictionary", is.Word), func() { w.spellAdd(is.Word) }),
		fyne.NewMenuItem(T("Ignore %q", is.Word), func() { w.spellIgnore(is.Word) }),
	)
	return items
}

func (w *MainWindow) toggleSpell() {
	s := GetSettings()
	s.SetBoolean(spellEnabledPref, !spellEnabled())
	_ = s.Save()
	if spellEnabled() {
		if spellDictForDocument(w.docLanguage) == nil {
			w.setStatus(T("Spelling is on, but no dictionary is installed yet: Edit > Spelling Settings downloads one"))
		} else {
			w.setStatus(T("Spelling is on"))
		}
	} else {
		w.setStatus(T("Spelling is off"))
	}
	w.spellRefresh()
	w.refreshMenu()
}

// showSpellList is Edit > Spelling…: every unknown word, with its
// suggestions, add and ignore; choosing a word goes to it.
func (w *MainWindow) showSpellList() {
	issues := w.spellIssues()
	if spellDictForDocument(w.docLanguage) == nil {
		w.showSpellSettings()
		w.setStatus(T("No dictionary is installed yet: download one here, then spelling underlines unknown words"))
		return
	}
	if len(issues) == 0 {
		dialog.ShowInformation(T("Spelling"), T("No unknown words. Character names, your dictionary and ignored words are exempt."), w.fyneWindow)
		return
	}
	d := spellDictForDocument(w.docLanguage)
	var rows []fyne.CanvasObject
	shown := issues
	if len(shown) > 100 {
		rows = append(rows, wrappedLabel(T("The first 100 of %d unknown words:", len(issues))))
		shown = shown[:100]
	}
	var dlg dialog.Dialog
	for _, is := range shown {
		is := is
		row := []fyne.CanvasObject{widget.NewButton(
			T("%s (line %d)", is.Word, is.Line+1), func() {
				dlg.Hide()
				w.spellGoTo(is)
			})}
		for _, sug := range d.suggest(is.Word, 3) {
			sug := sug
			row = append(row, widget.NewButton(sug, func() {
				w.spellReplace(is, sug)
				dlg.Hide()
				w.showSpellList()
			}))
		}
		row = append(row,
			widget.NewButton(T("Add"), func() { w.spellAdd(is.Word); dlg.Hide(); w.showSpellList() }),
			widget.NewButton(T("Ignore"), func() { w.spellIgnore(is.Word); dlg.Hide(); w.showSpellList() }),
		)
		rows = append(rows, container.NewHBox(row...))
	}
	body := container.NewVScroll(container.NewVBox(rows...))
	dlg = dialog.NewCustom(T("Spelling"), T("Close"), body, w.fyneWindow)
	showDialogSized(w.fyneWindow, dlg, 640, 640)
}

func (w *MainWindow) spellGoTo(is spellIssue) {
	lines := strings.Split(w.textEditor.Text(), "\n")
	off := 0
	for i := 0; i < is.Line && i < len(lines); i++ {
		off += len([]rune(lines[i])) + 1
	}
	w.textEditor.Select(off+is.Start, off+is.End)
	w.fyneWindow.Canvas().Focus(w.textEditor)
}

// showSpellSettings: on/off, language, dictionary download (the
// web's way in), and LanguageTool (off by default, privacy plain).
func (w *MainWindow) showSpellSettings() {
	s := GetSettings()
	enabled := widget.NewCheck(T("Underline unknown words"), nil)
	enabled.Checked = spellEnabled()

	installed := spellLanguages()
	langSelect := widget.NewSelect(append([]string{T("Automatic (script/interface language)")}, installed...), nil)
	langSelect.SetSelectedIndex(0)
	if cur := s.GetString(spellLangPref); cur != "" {
		for i, l := range installed {
			if l == cur {
				langSelect.SetSelectedIndex(i + 1)
			}
		}
	}
	installedLabel := wrappedLabel(T("Installed dictionaries: %s", strings.Join(installed, ", ")))
	if len(installed) == 0 {
		installedLabel.SetText(T("No dictionary is installed yet. Download one below — it is kept on this machine (in the browser, in browser storage) and used offline."))
	}

	var catLabels []string
	for _, c := range spellCatalogue {
		catLabels = append(catLabels, T("%s (%s) — licence %s", c.Name, c.Code, c.Licence))
	}
	catSelect := widget.NewSelect(catLabels, nil)
	catSelect.SetSelectedIndex(0)
	downloadResult := wrappedLabel("")
	download := widget.NewButton(T("Download Dictionary"), func() {
		c := spellCatalogue[max(catSelect.SelectedIndex(), 0)]
		downloadResult.SetText(T("Downloading the %s dictionary (%s)…", c.Name, c.Licence))
		go func() {
			err := spellDownload(context.Background(), c)
			uiDo(func() {
				if err != nil {
					downloadResult.SetText(T("Download failed: %v", err))
					return
				}
				s.SetString(spellLangPref, c.Code)
				s.SetBoolean(spellEnabledPref, true)
				_ = s.Save()
				downloadResult.SetText(T("The %s dictionary is in. Unknown words are underlined now.", c.Name))
				w.spellRefresh()
			})
		}()
	})

	ltEnabled := widget.NewCheck(T("Allow LanguageTool checks"), nil)
	ltEnabled.Checked = s.GetBoolean(ltEnabledPref)
	ltBase := widget.NewEntry()
	ltBase.SetText(s.GetString(ltBasePref))
	ltBase.SetPlaceHolder(ltPublicBase)
	ltLang := widget.NewEntry()
	ltLang.SetText(s.GetString(ltLangPref))
	ltLang.SetPlaceHolder(T("auto, en-US, nl, pt-PT…"))
	ltLink := widget.NewHyperlink("languagetool.org", mustURL("https://languagetool.org"))
	ltHint := wrappedLabel(T("LanguageTool is an advanced grammar and style check, only when you run Edit > Check with LanguageTool — never while you write. The text you check (your selection, or the document up to 20KB) is sent to the address above: the public LanguageTool service unless you put your own server there. Off unless you turn it on here."))

	section := func(text string) fyne.CanvasObject {
		return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	}
	body := container.NewVScroll(container.NewVBox(
		enabled,
		section(T("Dictionary language")), langSelect, installedLabel,
		section(T("Download a dictionary")), catSelect, download, downloadResult,
		wrappedLabel(T("Dictionaries come from wooorm/dictionaries (hunspell files, each under its original licence, shown above and kept beside the download). Nothing is bundled with Accolade; character names and your personal dictionary are always exempt.")),
		section(T("LanguageTool")), ltEnabled,
		section(T("LanguageTool address")), ltBase,
		section(T("LanguageTool language")), ltLang,
		ltHint, ltLink,
	))
	dlg := dialog.NewCustomConfirm(T("Spelling Settings"), T("Save"), T("Cancel"), body, func(ok bool) {
		if !ok {
			return
		}
		s.SetBoolean(spellEnabledPref, enabled.Checked)
		if i := langSelect.SelectedIndex(); i > 0 && i-1 < len(installed) {
			s.SetString(spellLangPref, installed[i-1])
		} else if langSelect.SelectedIndex() == 0 {
			s.SetString(spellLangPref, "")
		}
		s.SetBoolean(ltEnabledPref, ltEnabled.Checked)
		s.SetString(ltBasePref, strings.TrimSpace(ltBase.Text))
		s.SetString(ltLangPref, strings.TrimSpace(ltLang.Text))
		_ = s.Save()
		w.spellRefresh()
		w.refreshMenu()
	}, w.fyneWindow)
	showDialogSized(w.fyneWindow, dlg, 620, 760)
}

func mustURL(raw string) *url.URL {
	u, _ := url.Parse(raw)
	return u
}

// checkLanguageTool is Edit > Check with LanguageTool: the
// selection, or the document, sent once, explicitly.
func (w *MainWindow) checkLanguageTool() {
	s := GetSettings()
	if !s.GetBoolean(ltEnabledPref) {
		w.showSpellSettings()
		w.setStatus(T("LanguageTool is off: turn it on in Spelling Settings, where it says where the text goes"))
		return
	}
	text := w.textEditor.SelectedText()
	base := 0
	if strings.TrimSpace(text) == "" {
		text = w.textEditor.Text()
	} else {
		base, _ = w.textEditor.Buffer().Selection()
	}
	if len(text) > ltMaxBytes {
		dialog.ShowInformation(T("LanguageTool"),
			T("That is more text than one LanguageTool check takes (20KB). Select a scene or a passage and check that."), w.fyneWindow)
		return
	}
	w.setStatus(T("Asking LanguageTool…"))
	go func() {
		matches, err := languageToolCheck(context.Background(),
			s.GetString(ltBasePref), languageToolLanguageFor(w.docLanguage), text)
		uiDo(func() {
			if err != nil {
				dialog.ShowError(err, w.fyneWindow)
				return
			}
			w.showLanguageToolMatches(matches, base)
		})
	}()
}

func (w *MainWindow) showLanguageToolMatches(matches []ltMatch, base int) {
	if len(matches) == 0 {
		dialog.ShowInformation(T("LanguageTool"), T("LanguageTool found nothing to flag in that text."), w.fyneWindow)
		return
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].Offset < matches[j].Offset })
	var rows []fyne.CanvasObject
	var dlg dialog.Dialog
	for _, m := range matches {
		m := m
		row := []fyne.CanvasObject{wrappedLabel(m.Message)}
		for _, rep := range m.Replacements {
			if len(row) > 3 {
				break
			}
			rep := rep
			row = append(row, widget.NewButton(rep, func() {
				w.textEditor.Replace(base+m.Offset, base+m.Offset+m.Length, rep)
				dlg.Hide()
				w.spellRefresh()
				w.scheduleRevisionMarks()
				w.setStatus(w.correctionSaid(T("Applied %q. Run the check again for the rest — offsets move as text changes.", rep)))
			}))
		}
		rows = append(rows, container.NewVBox(row...))
	}
	body := container.NewVScroll(container.NewVBox(rows...))
	dlg = dialog.NewCustom(T("LanguageTool"), T("Close"), body, w.fyneWindow)
	showDialogSized(w.fyneWindow, dlg, 640, 640)
}
