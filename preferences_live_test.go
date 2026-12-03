// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// prefsKeys are the settings Preferences had before its sections (the
// General, Editor and Script tabs): each still has its row.
var prefsKeys = []string{
	uiLanguagePref, rolePref, "theme", themeVariantPref, lookPref, "toolbar-visible", "statusbar-visible",
	tipsPref, quickRowPref, "auto-save", "auto-save-interval", "your-name",
	"font-family", "font-size", "show-line-numbers", "auto-indent", "auto-close-brackets", "editor-keys", citeLibraryPref,
	"script-format", "script-language", "export-format", "export-directory", pageSetupPref, "frame-editors", suggestPref,
	sceneNumberStylePref, revisionMarksPref, revisionHeaderPref, revisionDatePref,
}

// The redesign kept the settings: every one has its row in a section, the
// rows are in the page shown, and Preferences saves them as they were
// (shown and saved again, nothing changes); a field changed saves its
// setting alone.
func TestPreferencesSettingsUnchanged(t *testing.T) {
	w, app := newDialogTestWindow(t)
	s := w.settings
	saved := map[string]any{}
	for _, k := range s.GetKeys() {
		saved[k] = s.get(k)
	}
	t.Cleanup(func() {
		for k, v := range saved {
			s.set(k, v)
		}
	})
	// settings away from their defaults, so a field that loses one shows
	s.SetString(rolePref, roleProduction)
	s.SetString("theme", "dark")
	s.SetString(lookPref, "ribbon")
	s.SetBoolean("toolbar-visible", false)
	s.SetBoolean(tipsPref, false)
	s.SetInt("auto-save-interval", 45)
	s.SetString("your-name", "Ada")
	s.SetInt("font-size", 15)
	s.SetString("editor-keys", "helix")
	s.SetString("export-directory", "/tmp/out")
	s.SetString(revisionMarksPref, "all")
	s.SetString(sceneNumberStylePref, "A11")
	s.SetString(revisionHeaderPref, "{set} – {date}")
	for _, kind := range frameToolOrder {
		s.SetString(frameTools[kind].pref, "prog-"+kind+" {file}")
	}
	before := map[string]any{}
	for _, k := range s.GetKeys() {
		before[k] = s.get(k)
	}

	pd := NewPreferencesDialog(app, w.fyneWindow)
	t.Cleanup(pd.close)
	for _, k := range prefsKeys {
		r := pd.row(k)
		if r == nil {
			t.Errorf("no row for %s", k)
			continue
		}
		var in *prefSection
		for _, sec := range pd.sections {
			if slices.Contains(sec.rows, r) {
				in = sec
			}
		}
		pd.showSection(pd.sectionByID(in.id))
		if !shows(pd.page.Content, r.box) {
			t.Errorf("%s: its row is not on the %s page", k, in.id)
		}
		if strings.TrimSpace(T(r.label)) == "" || r.hint == "" && r.hintObj == nil {
			t.Errorf("%s: a row without its name or its line", k)
		}
	}
	pd.saveSettings()
	for k, v := range before {
		if got := s.get(k); !sameSetting(got, v) {
			t.Errorf("shown and saved again, %s = %v, was %v", k, got, v)
		}
	}
	// one field changed: that setting alone (one changed on the ribbon since keeps its value)
	s.SetBoolean("show-line-numbers", true) // as the ribbon's Line Numbers does, unseen here
	pd.statusbarVisibleCheck.SetChecked(!s.GetBoolean("statusbar-visible"))
	if s.GetBoolean("statusbar-visible") == before["statusbar-visible"] {
		t.Error("the status bar's checkbox did not save at once")
	}
	if !s.GetBoolean("show-line-numbers") {
		t.Error("a change in Preferences put back a setting it did not change")
	}
}

// sameSetting compares a setting's values as the settings file keeps them
// (a number read back is a float).
func sameSetting(a, b any) bool {
	num := func(v any) any {
		if i, ok := v.(int); ok {
			return float64(i)
		}
		return v
	}
	return fmt.Sprint(num(a)) == fmt.Sprint(num(b))
}

// shows reports whether o is in what (its containers, a scroll's content).
func shows(what, o fyne.CanvasObject) bool {
	if what == o {
		return true
	}
	switch v := what.(type) {
	case *fyne.Container:
		for _, c := range v.Objects {
			if shows(c, o) {
				return true
			}
		}
	case *container.Scroll:
		return shows(v.Content, o)
	}
	return false
}

// The search finds settings by their names, their words and their lines,
// in every section; in another language by the English too.
func TestPreferencesSearch(t *testing.T) {
	w, app := newDialogTestWindow(t)
	pd := NewPreferencesDialog(app, w.fyneWindow)
	t.Cleanup(pd.close)
	keys := func(q string) []string {
		var out []string
		for _, rows := range pd.found(q) {
			for _, r := range rows {
				out = append(out, r.key)
			}
		}
		return out
	}
	for q, want := range map[string][]string{
		"language":  {uiLanguagePref, "script-language"},
		"interface": {uiLanguagePref},
		"vim":       {"editor-keys"},
		"dark":      {themeVariantPref},
		"zotero":    {citeLibraryPref},
		"font size": {"font-size"},
	} {
		got := keys(q)
		for _, k := range want {
			if !slices.Contains(got, k) {
				t.Errorf("%q finds %v, not %s", q, got, k)
			}
		}
		if len(got) > 6 {
			t.Errorf("%q finds too much: %v", q, got)
		}
	}
	if got := keys("qqxz"); len(got) != 0 {
		t.Errorf("nonsense finds %v", got)
	}
	pd.search.SetText("language")
	if pd.current != -1 || !shows(pd.page.Content, pd.row(uiLanguagePref).box) || shows(pd.page.Content, pd.row("theme").box) {
		t.Error("the page does not show what the search found")
	}
	pd.search.SetText("")
	if pd.current < 0 {
		t.Error("an emptied search did not go back to the section")
	}
	t.Cleanup(func() { setUILanguage("en") })
	for _, tag := range []string{"nl", "ar", "ja"} {
		setUILanguage(tag)
		if got := keys("language"); !slices.Contains(got, uiLanguagePref) {
			t.Errorf("%s: English \"language\" finds %v", tag, got)
		}
	}
	setUILanguage("en")
	if e := pd.palette(); e == nil {
		t.Error("the palette does not find Preferences by \"interface language\"")
	}
}

// palette is the palette's first entry for "interface language".
func (pd *PreferencesDialog) palette() *paletteEntry {
	w := pd.app.windows[0]
	for _, q := range []string{"interface language", "language", "interface"} {
		found := false
		for _, e := range paletteMatches(w.paletteEntries(w.cmdEnv()), q) {
			if e.c.id == "app.preferences" {
				found = true
			}
		}
		if !found {
			return nil
		}
	}
	m := paletteMatches(w.paletteEntries(w.cmdEnv()), "interface language")
	return &m[0]
}

// The interface's language switches where the writer is: en → pt-BR → ar
// → en, the script, its undo history, the cursor and the pane open stay,
// the window's words change (and its direction, in Arabic), Preferences
// stays on its Language section, the language's list in hand.
func TestLiveLanguageSwitch(t *testing.T) {
	w, app := newDialogTestWindow(t)
	t.Cleanup(func() {
		w.settings.SetString(uiLanguagePref, "")
		setUILanguage("en")
		middleViews = makeMiddleViews()
	})
	w.textEditor.SetText("INT. BARN - DAY\n\nRain.\n\nANNA\nHello.\n")
	w.filledWith = ""
	c := w.fyneWindow.Canvas()
	c.Focus(w.textEditor)
	w.textEditor.SetCursorOffset(len([]rune("INT. BARN - DAY\n\nRain.")))
	test.Type(w.textEditor, " Wind.")
	text, cursor, steps := w.textEditor.Text(), w.textEditor.CursorOffset(), w.textEditor.UndoSteps()
	w.togglePane("characters")
	oldPane := w.charsPane
	pd := NewPreferencesDialog(app, w.fyneWindow)
	app.prefs = pd
	t.Cleanup(func() { app.prefs = nil })
	pd.Show()
	pd.showSection(pd.sectionByID("language"))

	for _, tag := range []string{"pt-BR", "ar", "en"} {
		pd = app.prefs
		pd.uiLangSelect.SetSelectedIndex(slices.Index(pd.uiLangTags, tag))
		if uiLanguage() != tag {
			t.Fatalf("%s: the interface is in %s", tag, uiLanguage())
		}
		if w.textEditor.Text() != text || w.textEditor.CursorOffset() != cursor || w.textEditor.UndoSteps() != steps {
			t.Errorf("%s: the script changed: %q, cursor %d (was %d), %d undo steps (were %d)", tag,
				w.textEditor.Text(), w.textEditor.CursorOffset(), cursor, w.textEditor.UndoSteps(), steps)
		}
		if !w.paneShown("characters") || w.charsPane == oldPane || w.charsPane == nil {
			t.Errorf("%s: the Characters pane was not made again in place", tag)
		}
		oldPane = w.charsPane
		if got := w.charsPane.filter.PlaceHolder; got != T("Filter characters") || tag != "en" && got == "Filter characters" {
			t.Errorf("%s: the Characters pane says %q", tag, got)
		}
		if got := w.fyneWindow.MainMenu().Items[0].Label; got != T("File") || tag != "en" && got == "File" {
			t.Errorf("%s: the first menu is %q", tag, got)
		}
		if tab := w.dock.tabOf("characters"); tab == nil || tab.title != T("Characters") {
			t.Errorf("%s: the pane's tab is %v", tag, tab)
		}
		if rtl() != (tag == "ar") {
			t.Errorf("%s: right to left %v", tag, rtl())
		}
		if w.sideSplit == nil || (w.sideSplit.Offset > 0.5) != (tag == "ar") {
			t.Errorf("%s: the panes are not at the start (the split at %v)", tag, w.sideSplit)
		}
		if app.prefs != pd && app.prefs == nil {
			t.Fatalf("%s: Preferences closed", tag)
		}
		pd = app.prefs
		if pd.current != pd.sectionByID("language") {
			t.Errorf("%s: Preferences shows section %d, not Language", tag, pd.current)
		}
		if pd.win.Canvas().Focused() != fyne.Focusable(pd.uiLangSelect) {
			t.Errorf("%s: the language's list lost the keyboard", tag)
		}
		if pd.win.Title() != T("Preferences") || pd.sideButtons[0].Text != T("Writing") {
			t.Errorf("%s: Preferences is in another language: %q, %q", tag, pd.win.Title(), pd.sideButtons[0].Text)
		}
		if pd.uiLangSelect.SelectedIndex() != slices.Index(pd.uiLangTags, tag) {
			t.Errorf("%s: the list shows %q", tag, pd.uiLangSelect.Selected)
		}
	}
	w.textEditor.Undo()
	if w.textEditor.Text() == text {
		t.Error("Undo after the switches did nothing: the history was lost")
	}
}

// TestPreferencesShots renders Preferences in English (Look & Keys, and a
// search) and in Arabic (SHOT_DIR as in TestScreenshots).
func TestPreferencesShots(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render screenshots")
	}
	w, app := newDialogTestWindow(t)
	t.Cleanup(func() {
		w.settings.SetString(uiLanguagePref, "")
		setUILanguage("en")
		middleViews = makeMiddleViews()
	})
	shot := func(pd *PreferencesDialog, name string) {
		pd.win.Resize(fyne.NewSize(prefsWidth, prefsHeight))
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		png.Encode(f, pd.win.Canvas().Capture())
	}
	pd := NewPreferencesDialog(app, w.fyneWindow)
	app.prefs = pd
	pd.Show()
	for _, id := range []string{"writing", "look", "language", "production", "ocr"} {
		pd.showSection(pd.sectionByID(id))
		shot(pd, "preferences-"+id+".png")
	}
	pd.showSection(pd.sectionByID("production"))
	pd.page.ScrollToBottom()
	shot(pd, "preferences-production-end.png")
	pd.search.SetText("language")
	shot(pd, "preferences-search.png")
	pd.search.SetText("")
	pd.showSection(pd.sectionByID("language"))
	pd.uiLangSelect.SetSelectedIndex(slices.Index(pd.uiLangTags, "ar"))
	pd = app.prefs
	shot(pd, "preferences-ar-language.png")
	pd.showSection(pd.sectionByID("look"))
	shot(pd, "preferences-ar-look.png")
	for _, id := range []string{"production", "ocr"} {
		pd.showSection(pd.sectionByID(id))
		pd.page.ScrollToBottom() // Production's Revision Order is its last
		shot(pd, "preferences-ar-"+id+".png")
	}
	w.fyneWindow.Resize(fyne.NewSize(1100, 650))
	f, _ := os.Create(filepath.Join(dir, "window-ar-live.png"))
	png.Encode(f, w.fyneWindow.Canvas().Capture())
	f.Close()
	pd.showSection(pd.sectionByID("language"))
	pd.uiLangSelect.SetSelectedIndex(slices.Index(pd.uiLangTags, "en"))
	pd = app.prefs
	test.Tap(pd.uiLangSelect) // the list open: each language in its own name
	shot(pd, "preferences-language-list.png")
	pd.close()
}
