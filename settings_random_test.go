// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/LaPingvino/lexington/rules"
)

// The tests start from the defaults, whatever the settings of who runs
// them: a run of the test program with a lexington.toml in its config
// folder does not see it.
func TestOwnSettingsStayOut(t *testing.T) {
	if os.Getenv("ACCOLADE_TEST_OWN_SETTINGS") != "" {
		if lexSettings.ParenMerge != "" || lexSettings.DualNames {
			t.Fatalf("the settings of who runs the tests: ParenMerge %q, DualNames %v", lexSettings.ParenMerge, lexSettings.DualNames)
		}
		return
	}
	conf := t.TempDir()
	if err := os.MkdirAll(filepath.Join(conf, "accolade"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(conf, "accolade", "lexington.toml"), []byte("ParenMerge = \"speaker\"\nDualNames = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(os.Args[0], "-test.run=^TestOwnSettingsStayOut$")
	c.Env = append(os.Environ(), "XDG_CONFIG_HOME="+conf, "ACCOLADE_TEST_OWN_SETTINGS=1")
	if out, err := c.CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}

// settingChoices are the values of the settings that are one of a list.
// The booleans need no line: they are found among the defaults.
func settingChoices() map[string][]any {
	list := func(s ...string) []any {
		var out []any
		for _, x := range s {
			out = append(out, x)
		}
		return out
	}
	c := map[string][]any{
		"theme-variant":      list("system", "light", "dark"),
		"font-size":          {8, 12, 17, 30},
		"auto-save-interval": {5, 30, 600},
		"look":               list("ribbon", "menus"),
		"editor-keys":        list("standard", "vim", "helix"),
		revisionStylePref:    list(styleFlexible, styleRigid),
		"page-size":          list("", "letter", "a4", "a5"),
		"markdown-page-size": list("", "letter", "a4", "a5"),
		"scene-number-style": list("10A", "A11"),
		"revision-marks":     list("last", "all"),
		"revision-date":      list("02/01/06", "2006-01-02", ""),
		"page-header":        list("", "DRAFT", "{set} – {date}"),
		"page-footer":        list("", "Émilie & Søren"),
		"your-name":          list("", "Zoë", "  "),
	}
	for _, x := range colorStyles {
		c["export-color-style"] = append(c["export-color-style"], string(x.style))
	}
	for _, x := range paginationChoices {
		if x.value == "some" { // Page Setup's word for the parts, never kept
			x.value = "keep+more"
		}
		c["export-pagination"] = append(c["export-pagination"], x.value)
	}
	for _, x := range scriptFormats() {
		c["script-format"] = append(c["script-format"], x.Key)
	}
	for _, x := range scriptLanguages() {
		c["script-language"] = append(c["script-language"], x)
	}
	return c
}

// brokenValues are what a settings file edited by hand, or written by
// another version, may hold for any setting.
var brokenValues = []any{nil, "no such value", "", -1, 1e9, true, []any{1, "x"}, map[string]any{"a": 1}}

// randomSettings is a settings file: most settings at a random value of
// theirs, and with broken now and then one that makes no sense.
func randomSettings(r *rand.Rand, broken bool) map[string]any {
	defaults := (&Settings{data: map[string]any{}})
	defaults.loadDefaults()
	choices := settingChoices()
	out := map[string]any{}
	for _, k := range slices.Sorted(maps.Keys(defaults.data)) {
		switch v := defaults.data[k].(type) {
		case bool:
			out[k] = r.IntN(2) == 0
		default:
			out[k] = v
			if c := choices[k]; len(c) > 0 {
				out[k] = c[r.IntN(len(c))]
			}
		}
		if broken && r.IntN(8) == 0 {
			out[k] = brokenValues[r.IntN(len(brokenValues))]
		}
	}
	return out
}

// randomLexington is a lexington.toml with its own switches and choices at
// random, as Lexington describes them.
func randomLexington(r *rand.Rand) string {
	var b strings.Builder
	for _, f := range rules.ConfFields() {
		if r.IntN(2) == 0 {
			continue
		}
		switch {
		case f.Kind == "bool":
			fmt.Fprintf(&b, "%s = %v\n", f.Key, r.IntN(2) == 0)
		case f.Kind == "choice" && len(f.Choices) > 0:
			fmt.Fprintf(&b, "%s = %q\n", f.Key, f.Choices[r.IntN(len(f.Choices))])
		}
	}
	return b.String()
}

const randomSettingsScript = `Title: Random Settings
Author: Zoë

INT. BARN - DAY #1#

Rain on the roof.

ANNA
(softly)
You came.

ANNA ^
(softly)
Vi venis.

# Act Two

EXT. FIELD - NIGHT #2#

= They run.

They run. [[too fast?]]

CUT TO:
`

// TestRandomSettings: with any settings a script opens as it is, its
// menus and ribbon are made, it exports, and it is saved unchanged. The
// same settings each run, a part of them broken; ACCOLADE_SETTINGS_SEEDS=500
// tries more, ACCOLADE_SETTINGS_SEED=17 one again.
func TestRandomSettings(t *testing.T) {
	first, n := 0, 12
	if s, err := strconv.Atoi(os.Getenv("ACCOLADE_SETTINGS_SEEDS")); err == nil {
		n = s
	}
	if s, err := strconv.Atoi(os.Getenv("ACCOLADE_SETTINGS_SEED")); err == nil {
		first, n = s, 1
	}
	GetSettings() // so that it is not made later, over the ones here
	for seed := first; seed < first+n; seed++ {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) { withRandomSettings(t, uint64(seed)) })
	}
}

func withRandomSettings(t *testing.T, seed uint64) {
	r := rand.New(rand.NewPCG(seed, 0))
	setTestHome(t)
	conf := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", conf)
	t.Cleanup(func() { // after the config folder is back
		lexSettings = rules.DefaultConf()
		sceneConf = lexSettings.Scenes
	})
	data, err := json.MarshalIndent(randomSettings(r, seed%3 == 2), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	toml := randomLexington(r)
	dir := filepath.Join(conf, "accolade")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string][]byte{"settings.json": data, "lexington.toml": []byte(toml)} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("again: ACCOLADE_SETTINGS_SEED=%d\n%s\n%s", seed, data, toml)
		}
	})
	old := globalSettings
	globalSettings = NewSettings()
	t.Cleanup(func() { globalSettings = old })
	reloadLexingtonSettings()

	a := test.NewApp()
	t.Cleanup(a.Quit)
	app := &Application{fyneApp: a}
	w := NewMainWindow(app)
	t.Cleanup(w.stopTimers)
	app.windows = append(app.windows, w)
	script := filepath.Join(t.TempDir(), "random.fountain")
	if err := os.WriteFile(script, []byte(randomSettingsScript), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := w.LoadFile(script); err != nil {
		t.Fatalf("open: %v", err)
	}
	if got := w.textEditor.Text(); got != randomSettingsScript {
		t.Errorf("opened, the script differs:\n%s", lineDiff(randomSettingsScript, got))
	}
	w.applyEditorSettings()
	w.menuBar(w.cmdEnv())
	if w.ribbonShown() {
		dumpRibbon(w.ribbon)
	}
	for _, format := range []string{"pdf", "fdx", "html"} {
		out := filepath.Join(t.TempDir(), "out."+format)
		if err := exportFile(w.textEditor.Text(), out, format, w.layoutJob()); err != nil {
			t.Errorf("export %s: %v", format, err)
		} else if st, err := os.Stat(out); err != nil || st.Size() == 0 {
			t.Errorf("export %s: nothing written (%v)", format, err)
		}
	}
	if err := w.saveToFile(script); err != nil {
		t.Fatalf("save: %v", err)
	}
	if b, _ := os.ReadFile(script); !strings.HasPrefix(string(b), strings.TrimRight(randomSettingsScript, "\n")) {
		t.Errorf("saved, the script differs:\n%s", lineDiff(randomSettingsScript, string(b)))
	}
}
