// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/mddoc"
	"github.com/LaPingvino/lexington/versions"
)

// The upgrade test (Joop 2026-11-28): testdata/upgrade/<version>/
// sample.accolade is the sample as each release saved it, with a beat, a
// script format (bd), a title page template (bold) and a language (nl)
// on top: made by that release's own code, TestMakeUpgradeFixture run at
// its tag (CONTRIBUTING.md, "Releasing": every release adds its own; the
// files of 0.12.0 to 0.15.0 were made so, this test copied into each tag's
// tree, Every Section Is a Beat from 0.15.0 on). This build opens each
// with all it held, and saving it again loses nothing.

// upgradeState is what a script opened from an .accolade holds, as the
// window has it.
type upgradeState struct {
	Text, TitlePage, TitleTemplate string
	Language, Format               string
	Drafts                         []string
	Source, Notes                  string
	Beats                          []string
	EverySectionBeat               bool
	Tags                           []string
}

func upgradeStateOf(t *testing.T, w *MainWindow) upgradeState {
	t.Helper()
	text := w.textEditor.Text()
	lines := strings.Split(text, "\n")
	s := upgradeState{Text: text, TitlePage: strings.Join(lines[:titlePageEnd(lines)], "\n"), TitleTemplate: w.bundleTitlePage(),
		Language: w.language, Format: w.scriptFormatKey(), Notes: notesOf(text), EverySectionBeat: w.everySectionBeat}
	ds, err := versions.ReadMain(w.extrasHome())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ds {
		draft, err := w.extrasHome().ReadExtra(d.Text)
		if err != nil {
			t.Fatalf("draft %s: %v", d.Name, err)
		}
		s.Drafts = append(s.Drafts, fmt.Sprintf("%s:%s %s", d.Kind, cmpOr(d.Colour, d.Name), fountainHash(draft)))
	}
	_, src := w.bundleSource()
	s.Source = string(src)
	for _, b := range scriptBeats(text, outlineOf(text, w.sceneStarts()), w.everySectionBeat) {
		s.Beats = append(s.Beats, strings.Join(lines[b.from:b.to+1], "\n"))
	}
	for _, el := range w.breakdownNow().Elements {
		s.Tags = append(s.Tags, el.Category+": "+el.Name)
	}
	slices.Sort(s.Tags)
	return s
}

// check is what every release's file must hold.
func (s upgradeState) check(t *testing.T) {
	t.Helper()
	checks := []struct {
		what string
		ok   bool
	}{
		{"the text", strings.Contains(s.Text, "EXT. GENERAL ZHIGALOV'S YARD - DAY #1A#") && strings.Contains(s.Text, "\n.OMITTED #3#\n") &&
			strings.Contains(s.Text, "HRYUKIN\nDon't let go!")},
		{"the title page", strings.HasPrefix(s.TitlePage, "Title: A Chameleon\n") && strings.Contains(s.TitlePage, "Author: Anton Chekhov")},
		{"the title page template", s.TitleTemplate == "bold"},
		{"the language", s.Language == "nl"},
		{"the format", s.Format == "bd"},
		{"the drafts", len(s.Drafts) == 4 && strings.HasPrefix(s.Drafts[0], "source:Source 1 ") && strings.HasPrefix(s.Drafts[1], "draft:First draft ") &&
			strings.HasPrefix(s.Drafts[2], "issue:White ") && strings.HasPrefix(s.Drafts[3], "issue:Blue ")},
		{"the source", mddoc.FrontMatterValue(s.Source, "title") == "A Chameleon" && strings.Contains(s.Source, "Otchumyelov")},
		{"the notes", strings.Contains(s.Notes, "Public domain in the USA")},
		{"the beats", strings.Contains(s.Text, "# The bite [[beat]]") &&
			slices.ContainsFunc(s.Beats, func(b string) bool { return strings.Contains(b, "whose dog it is decides everything") })},
		{"the tags", slices.Contains(s.Tags, "Wardrobe: new overcoat") && slices.Contains(s.Tags, "Animals: white borzoy puppy") &&
			slices.Contains(s.Tags, "Props: basket") && len(s.Tags) >= 7},
	}
	for _, c := range checks {
		if !c.ok {
			t.Errorf("%s lost", c.what)
		}
	}
}

// zipEntries are an .accolade's entries, by name, and its info.json's
// Accolade key.
func zipEntries(t *testing.T, data []byte) (names []string, ours map[string]any) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		names = append(names, f.Name)
		if path.Base(f.Name) == "info.json" {
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			var info map[string]any
			if err := json.NewDecoder(r).Decode(&info); err != nil {
				t.Fatal(err)
			}
			r.Close()
			ours, _ = info[accoladeInfoKey].(map[string]any)
		}
	}
	return names, ours
}

// TestMakeUpgradeFixture writes the release's file (UPGRADE_OUT=path):
// the sample, made by the generator (sample_test.go), with what the
// upgrade test checks on top.
func TestMakeUpgradeFixture(t *testing.T) {
	out := os.Getenv("UPGRADE_OUT")
	if out == "" {
		t.Skip("UPGRADE_OUT=testdata/upgrade/<version>/sample.accolade writes the release's file")
	}
	w := sampleWindow(t, makeSample(t))
	e := w.textEditor
	at := runeIndex(t, e.Text(), "EXT. MARKET SQUARE - DAY #1#")
	e.Replace(at, at, "# The bite [[beat]]\n\n= A dog bites the goldsmith; whose dog it is decides everything.\n\n# The square\n\n")
	w.setScriptFormat("bd")
	w.chooseTitleTemplate("bold")
	w.toggleEverySectionBeat()
	w.changeLanguage("nl", markLanguage, nil)
	w.flushBundleWrites()
	e.SetCursorOffset(0)
	w.hasChanges = true
	if err := w.SaveFile(); err != nil {
		t.Fatal(err)
	}
	w.flushBundleWrites()
	data, err := os.ReadFile(w.currentFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestUpgrade(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("testdata", "upgrade", "*", "sample.accolade"))
	if len(files) < 5 {
		t.Fatalf("only %d releases' files in testdata/upgrade", len(files))
	}
	for _, f := range files {
		t.Run(filepath.Base(filepath.Dir(f)), func(t *testing.T) {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			names, ours := zipEntries(t, data)
			w := sampleWindow(t, data)
			before := upgradeStateOf(t, w)
			before.check(t)
			if every, _ := ours["everySectionBeat"].(bool); every != before.EverySectionBeat {
				t.Errorf("Every Section Is a Beat: %v, the file says %v", before.EverySectionBeat, every)
			}

			// saved again by this build, and opened again: the same
			w.hasChanges = true
			if err := w.SaveFile(); err != nil {
				t.Fatal(err)
			}
			w.flushBundleWrites()
			again, err := os.ReadFile(w.currentFile)
			if err != nil {
				t.Fatal(err)
			}
			againNames, againOurs := zipEntries(t, again)
			for _, n := range names {
				if !slices.Contains(againNames, n) {
					t.Errorf("saved again, %s is gone", n)
				}
			}
			for k, v := range ours {
				if !reflect.DeepEqual(againOurs[k], v) {
					t.Errorf("saved again, info.json's %s is %v, not %v", k, againOurs[k], v)
				}
			}
			w2 := sampleWindow(t, again)
			after := upgradeStateOf(t, w2)
			if !reflect.DeepEqual(after, before) {
				t.Errorf("saved again, it opens otherwise:\nbefore %+v\nafter  %+v", before, after)
			}

			// Versions (history.go): a version kept writes history.toml,
			// and drafts.json again from it; every draft is still there,
			// the issues the same revision sets
			oldIndex, _ := w2.extrasHome().ReadExtra(versions.IndexName)
			c0, err := readRevisionChain(w2.extrasHome())
			if err != nil {
				t.Fatal(err)
			}
			saveDraftNow(t, w2, "After the upgrade")
			w2.flushBundleWrites()
			if _, err := w2.extrasHome().ReadExtra(versions.HistoryName); oldIndex != nil && err != nil {
				t.Fatalf("no history.toml: %v", err)
			}
			// drafts.json follows it, for an older Accolade: every draft there
			if oldIndex != nil {
				idx, _ := w2.extrasHome().ReadExtra(versions.IndexName)
				var was, now versions.Index
				json.Unmarshal(oldIndex, &was)
				json.Unmarshal(idx, &now)
				if len(now.Drafts) != len(was.Drafts)+1 {
					t.Errorf("drafts.json: %d drafts, was %d", len(now.Drafts), len(was.Drafts))
				}
				for i, d := range was.Drafts {
					if i < len(now.Drafts) && (now.Drafts[i].ID != d.ID || now.Drafts[i].Text != d.Text || now.Drafts[i].Kind != d.Kind) {
						t.Errorf("drafts.json's %s: %+v", d.ID, now.Drafts[i])
					}
				}
			}
			kept := upgradeStateOf(t, w2)
			if n := len(before.Drafts); len(kept.Drafts) != n+1 || !reflect.DeepEqual(kept.Drafts[:n], before.Drafts) {
				t.Errorf("the drafts as versions:\n%v\n%v", before.Drafts, kept.Drafts)
			}
			c1, err := readRevisionChain(w2.extrasHome())
			if err != nil {
				t.Fatal(err)
			}
			if len(c1.issues) != len(c0.issues) || !reflect.DeepEqual(c1.reserved, c0.reserved) {
				t.Errorf("issues %d → %d", len(c0.issues), len(c1.issues))
			}
			for i := range c0.issues {
				if c0.issues[i].set != c1.issues[i].set || !slices.Equal(c0.issues[i].lines, c1.issues[i].lines) {
					t.Errorf("issue %d: %v → %v", i, c0.issues[i].set, c1.issues[i].set)
				}
			}
		})
	}
}
