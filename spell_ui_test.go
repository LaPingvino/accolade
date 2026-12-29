// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSpellScanExemptsNames(t *testing.T) {
	d := parseSpellDict("en", "6\nthe\nkeeper\nwaits\nwatches\nsea\nand\n")
	text := "INT. HARBOUR - DAWN\n\nMARA\nThe keeper waits and wathces the sea, Mara.\n"
	issues := spellScan(text, d, map[string]bool{}, map[string]bool{"mara": true}, false)
	if len(issues) != 1 || issues[0].Word != "wathces" {
		t.Fatalf("issues = %+v, want only wathces (MARA/Mara exempt, slugline skipped)", issues)
	}
	line := strings.Split(text, "\n")[issues[0].Line]
	if got := string([]rune(line)[issues[0].Start:issues[0].End]); got != "wathces" {
		t.Errorf("issue range covers %q", got)
	}
	// ignored words are not accused again
	if got := spellScan(text, d, map[string]bool{}, map[string]bool{"mara": true, "wathces": true}, false); len(got) != 0 {
		t.Errorf("ignored word still flagged: %+v", got)
	}
}

func TestSpellSuggestions(t *testing.T) {
	d := parseSpellDict("en", "6\nwatches\nwatch\nwater\nkeeper\nsea\nthe\n")
	got := d.suggest("wathces", 5)
	if len(got) == 0 || got[0] != "watches" {
		t.Errorf("suggest(wathces) = %v, want watches first", got)
	}
	if got := d.suggest("Wathces", 5); len(got) == 0 || got[0] != "Watches" {
		t.Errorf("suggest(Wathces) = %v, want Watches (case kept)", got)
	}
}

func TestSpellAffixExpansion(t *testing.T) {
	aff := "SET UTF-8\nSFX S Y 1\nSFX S 0 s .\nSFX D Y 2\nSFX D 0 ed [^e]\nSFX D e d e\nPFX U Y 1\nPFX U 0 un .\n"
	d := parseSpellDictAff("en", "3\ncat/S\nwatch/SD\ntie/D\n", aff)
	for _, w := range []string{"cat", "cats", "watch", "watchs", "watched", "tie"} {
		if !d.words[w] {
			t.Errorf("expanded dictionary lacks %q", w)
		}
	}
	if d.words["tied"] {
		t.Error("condition [^e] ignored: tied expanded from tie")
	}
}

func TestSpellCatalogueLicences(t *testing.T) {
	if len(spellCatalogue) == 0 {
		t.Fatal("empty download catalogue")
	}
	for _, c := range spellCatalogue {
		if c.Code == "" || c.Name == "" || c.Licence == "" || !strings.Contains(c.dicURL(), "wooorm/dictionaries") {
			t.Errorf("catalogue entry incomplete: %+v", c)
		}
	}
	// the languages Joop writes in are there
	for _, code := range []string{"en", "nl", "pt-PT", "de", "fr", "es", "eo"} {
		found := false
		for _, c := range spellCatalogue {
			found = found || c.Code == code
		}
		if !found {
			t.Errorf("catalogue lacks %s", code)
		}
	}
}

func TestLanguageToolClient(t *testing.T) {
	var gotText, gotLang string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/check" || r.Method != http.MethodPost {
			t.Errorf("request %s %s", r.Method, r.URL.Path)
		}
		r.ParseForm()
		gotText, gotLang = r.Form.Get("text"), r.Form.Get("language")
		w.Write([]byte(`{"matches":[{"message":"Possible spelling mistake","offset":4,"length":7,"replacements":[{"value":"watches"}],"context":{"text":"The wathces sea"}}]}`))
	}))
	defer srv.Close()
	matches, err := languageToolCheck(context.Background(), srv.URL+"/v2", "en-US", "The wathces sea")
	if err != nil {
		t.Fatal(err)
	}
	if gotText != "The wathces sea" || gotLang != "en-US" {
		t.Errorf("sent text=%q language=%q", gotText, gotLang)
	}
	if len(matches) != 1 || matches[0].Offset != 4 || matches[0].Replacements[0] != "watches" {
		t.Errorf("matches = %+v", matches)
	}
	// over the public limit: refused before sending
	if _, err := languageToolCheck(context.Background(), srv.URL+"/v2", "en", strings.Repeat("x", 20001)); err == nil {
		t.Error("oversized text sent")
	}
}

// TUI parity: the terminal underlines (spans), lists with
// suggestions, adds and ignores, and configures LanguageTool
// (custom URL included) through :spell-settings arguments.
func TestSpellTUI(t *testing.T) {
	dir := t.TempDir()
	dic := "8\nthe\nkeeper\nwatches\nsea\nand\nwaits\ncat\ncats\n"
	if err := os.WriteFile(filepath.Join(dir, "en.dic"), []byte(dic), 0o644); err != nil {
		t.Fatal(err)
	}
	oldDirs := spellDictDirs
	spellDictDirs = func() []string { return []string{dir} }
	defer func() { spellDictDirs = oldDirs }()
	s := GetSettings()
	s.SetBoolean(spellEnabledPref, true)
	s.SetString(spellLangPref, "en")
	s.SetBoolean(ltEnabledPref, false)
	s.SetString(ltBasePref, "")
	defer func() {
		s.SetString(spellLangPref, "")
		s.SetBoolean(ltEnabledPref, false)
		s.SetString(ltBasePref, "")
	}()

	ts, err := newTUISession(s, "")
	if err != nil {
		t.Fatal(err)
	}
	ts.ed.SetText("INT. HARBOUR - DAWN\n\nMARA\nThe keeper wathces the sea, Mara.\n")
	spans := ts.spellSpans()
	if len(spans) != 1 {
		t.Fatalf("spellSpans = %v, want one (wathces)", spans)
	}
	runes := []rune(ts.ed.Text())
	if got := string(runes[spans[0][0]:spans[0][1]]); got != "wathces" {
		t.Errorf("span covers %q, want wathces", got)
	}
	// :spell list, suggestion key 1 takes it
	ts.showSpellList()
	if ts.list == nil || len(ts.list.rows) != 1 || !strings.Contains(ts.list.rows[0].text, "watches") {
		t.Fatalf("spell list = %+v", ts.list)
	}
	if !ts.list.more(tuiKey{r: '1'}, 0) {
		t.Fatal("suggestion key not handled")
	}
	if !strings.Contains(ts.ed.Text(), "watches the sea") {
		t.Errorf("after suggestion: %q", ts.ed.Text())
	}
	// ignore: a fresh unknown, ignored for the session
	ts.ed.SetText("MARA\nThe keeper wathces the sea.\n")
	ts.spellRefresh()
	ts.showSpellList()
	if ts.list == nil || !ts.list.more(tuiKey{r: 'i'}, 0) {
		t.Fatal("ignore key not handled")
	}
	if got := ts.spellIssues(); len(got) != 0 {
		t.Errorf("after ignore: %v", got)
	}
	// settings arguments: LanguageTool custom URL + on/off
	if err := ts.spellSettingsArg("languagetool-url http://localhost:8081/v2"); err != nil {
		t.Fatal(err)
	}
	if got := s.GetString(ltBasePref); got != "http://localhost:8081/v2" {
		t.Errorf("lt base = %q", got)
	}
	if err := ts.spellSettingsArg("languagetool on"); err != nil {
		t.Fatal(err)
	}
	if !s.GetBoolean(ltEnabledPref) || !strings.Contains(ts.status, "localhost:8081") {
		t.Errorf("lt on: status %q", ts.status)
	}
	if err := ts.spellSettingsArg("bogus"); err == nil {
		t.Error("bogus setting accepted")
	}
	// commands run in the terminal, not window-only
	for _, id := range []string{"edit.spellList", "edit.spellToggle", "edit.spellSettings", "edit.languageTool"} {
		if !cmd(id).inTUI() {
			t.Errorf("%s does not run in the terminal", id)
		}
	}
}
