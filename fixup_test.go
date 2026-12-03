// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/rules"
)

// Fix Lines: Lexington's corrections (rules.Correction) in a dialog, a
// correction proposed for the cursor's line, made from a line changed by
// hand, or picked from the script's own, My Corrections and the
// ready-made ones; applied in one undo step and kept in the script's
// Fix-Up block.

const fixScript = "Title: The Kite\n\nScene 3 - int. kitchen, morning\n\nPia waits by the\n\nwindow.\n\n12.\n\nTHE GUARD(quietly)\nWho goes there?\n\nScene 4 - ext. yard\n\nRain.\n\n13.\n\nScene 5 - on the roof & elsewhere\n\nWind.\n"

func fixWindow(t *testing.T, at string) *MainWindow {
	t.Helper()
	w := newTestWindow(t, fixScript)
	w.textEditor.SetCursorOffset(len([]rune(fixScript[:strings.Index(fixScript, at)])))
	return w
}

func TestPatternFixerDialog(t *testing.T) {
	w := fixWindow(t, "Scene 4")
	steps := w.textEditor.UndoSteps()
	f := w.newPatternFixer()
	if f.pattern.Text != "Scene <number> - <text>" || f.element.value() != "scene" || f.result.Text != "<text> #<number>#" || f.casing.value() != "upper" {
		t.Fatalf("proposed %q %q %q %q", f.pattern.Text, f.element.value(), f.result.Text, f.casing.value())
	}
	if want := "On action, like “Scene <number> - <text>”: rewrite it as “<text> #<number>#”; write it in capitals; make it a scene heading."; f.words.Text != want {
		t.Errorf("in plain words: %q", f.words.Text)
	}
	if !strings.HasPrefix(f.count.Text, "3 lines match") || len(w.textEditor.Highlights()) != 3 || len(f.preview.Objects) != 3 {
		t.Errorf("count %q, %d lit, %d previewed", f.count.Text, len(w.textEditor.Highlights()), len(f.preview.Objects))
	}
	if f.apply.Disabled() || f.apply.Text != "Apply to 3" {
		t.Errorf("apply button %q", f.apply.Text)
	}
	f.pattern.SetText("Scene <number> - <int/ext>. <text>")
	if !strings.HasPrefix(f.count.Text, "2 lines match") {
		t.Errorf("own pattern: %q", f.count.Text)
	}
	f.regex.SetText("(Scene")
	if f.count.Importance != widget.DangerImportance || !f.apply.Disabled() {
		t.Errorf("bad regex: %q", f.count.Text)
	}
	f.regex.SetText("")
	f.pattern.SetText("Scene <number> - <text>")
	f.d.Show()
	f.applyNow()
	text := w.textEditor.Text()
	for _, want := range []string{"\nINT. KITCHEN, MORNING #3#\n", "\nEXT. YARD #4#\n", "\n.ON THE ROOF & ELSEWHERE #5#\n",
		"/* Fix-Up\n[Corrections.1]\n", "Pattern = \"Scene <number> - <text>\"\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
	if w.textEditor.UndoSteps() != steps+1 {
		t.Errorf("%d undo steps", w.textEditor.UndoSteps()-steps)
	}
	if len(w.textEditor.Highlights()) != 0 {
		t.Error("the matches still lit after closing")
	}
	if cs := scriptCorrections(text); len(cs) != 1 || cs[0].Result != "<text> #<number>#" {
		t.Errorf("kept %+v", cs)
	}
	w.undo()
	if w.textEditor.Text() != fixScript {
		t.Errorf("undo left\n%s", w.textEditor.Text())
	}
	w.redo()
	g := w.newPatternFixer()
	if !strings.Contains(dumpTexts(g.list), "1. ") || !strings.Contains(dumpTexts(g.list), "This script's (1)") {
		t.Errorf("the script's own not listed:\n%s", dumpTexts(g.list))
	}
	g.d.Hide()
}

// dumpTexts are the texts of the labels and buttons under o, a line each.
func dumpTexts(o fyne.CanvasObject) string {
	var b strings.Builder
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		switch v := o.(type) {
		case *widget.Label:
			b.WriteString(v.Text + "\n")
		case *bidiLabel:
			b.WriteString(v.Text + "\n")
		case *widget.Button:
			b.WriteString("[" + v.Text + "]\n")
		case *widget.Accordion:
			for _, it := range v.Items {
				b.WriteString("# " + it.Title + "\n")
				walk(it.Detail)
			}
		case *fyne.Container:
			for _, c := range v.Objects {
				walk(c)
			}
		}
	}
	walk(o)
	return b.String()
}

func TestPatternFixerActions(t *testing.T) {
	w := fixWindow(t, "12.")
	f := w.newPatternFixer()
	if !f.drop.Checked || !strings.HasPrefix(f.count.Text, "2 lines") {
		t.Fatalf("page numbers: %v %q", f.drop.Checked, f.count.Text)
	}
	f.applyNow()
	w.textEditor.SetCursorOffset(strings.Index(w.textEditor.Text(), "THE GUARD"))
	f = w.newPatternFixer()
	if f.split.value() != "paren" {
		t.Fatalf("glued cue: %q", f.split.value())
	}
	f.applyNow()
	w.textEditor.SetCursorOffset(strings.Index(w.textEditor.Text(), "Pia waits"))
	f = w.newPatternFixer()
	if f.join.value() != "blank" {
		t.Fatalf("join: %q", f.join.value())
	}
	f.applyNow()
	text := w.textEditor.Text()
	for _, want := range []string{"Pia waits by the window.\n", "THE GUARD\n(quietly)\nWho goes there?", "Rain.\n\nScene 5"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
	if strings.Contains(text, "12.") {
		t.Errorf("page number kept:\n%s", text)
	}
	if n := len(scriptCorrections(text)); n != 3 {
		t.Errorf("%d corrections kept", n)
	}
}

// Fix-by-example: the line changed by hand, the correction that does it
// for every line like it.
func TestFixByExample(t *testing.T) {
	w := fixWindow(t, "Scene 4")
	f := w.newPatternFixer()
	f.drop.SetChecked(true) // something else in the editor first
	f.change.SetText("EXT. YARD #4#")
	if f.element.value() != "scene" || f.result.Text != "<text> #<number>#" || f.casing.value() != "upper" || f.drop.Checked {
		t.Fatalf("learned %+v", f.rule)
	}
	if !strings.HasPrefix(f.count.Text, "3 lines match") || f.learnNote.Text != "The correction below does just that." {
		t.Errorf("%q / %q", f.count.Text, f.learnNote.Text)
	}
	// a line taken out by hand: every line like it out
	w.textEditor.SetCursorOffset(strings.Index(w.textEditor.Text(), "13."))
	f = w.newPatternFixer()
	f.change.SetText("")
	if !f.drop.Checked || !strings.HasPrefix(f.count.Text, "2 lines match") {
		t.Errorf("taken out: %v %q", f.drop.Checked, f.count.Text)
	}
	// back as it was: the proposal again
	f.change.SetText("13.")
	if f.learnNote.Text != "" {
		t.Errorf("note %q", f.learnNote.Text)
	}
}

// My Corrections: copied into lexington.toml, listed, used, removed.
func TestMyCorrections(t *testing.T) {
	w := fixWindow(t, "12.")
	t.Cleanup(reloadLexingtonSettings)
	f := w.newPatternFixer()
	key, err := saveMyCorrection("Page numbers", f.rule)
	if err != nil || key != "page-numbers" {
		t.Fatalf("%q %v", key, err)
	}
	data, _ := os.ReadFile(lexingtonConfig())
	if !strings.Contains(string(data), "[Corrections.page-numbers]") || lexSettings.Corrections["page-numbers"].Name != "Page numbers" {
		t.Errorf("lexington.toml:\n%s", data)
	}
	if key2, _ := saveMyCorrection("Page numbers", f.rule); key2 != "page-numbers-2" {
		t.Errorf("the same name again: %q", key2)
	}
	g := w.newPatternFixer()
	if list := dumpTexts(g.list); !strings.Contains(list, "My Corrections (2)") || !strings.Contains(list, "[Page numbers]") {
		t.Errorf("not listed:\n%s", list)
	}
	if err := removeMyCorrection("page-numbers-2"); err != nil {
		t.Fatal(err)
	}
	if _, ok := lexSettings.Corrections["page-numbers-2"]; ok || len(lexSettings.Corrections) != 1 {
		t.Errorf("left %v", lexSettings.Corrections)
	}
	// a ready-made one picked from the list
	g.setRule(rules.CorrectionPresets()["split-glued-cues"], -1)
	if !strings.HasPrefix(g.count.Text, "1 line matches") {
		t.Errorf("ready-made: %q", g.count.Text)
	}
}

// The script's own: edited in place, removed, and the old one-line
// rules of before read and applied.
func TestScriptsOwnCorrections(t *testing.T) {
	text := fixScript + "\n/* Fix-Up\ndrop: <number>.\nheading: Scene <number> - <text> → <text> #<number>#\n*/\n"
	w := newTestWindow(t, text)
	cs := scriptCorrections(text)
	if len(cs) != 2 || !cs[0].Drop || cs[1].Element != "scene" {
		t.Fatalf("read %+v", cs)
	}
	w.textEditor.SetCursorOffset(strings.Index(text, "Rain"))
	f := w.newPatternFixer()
	f.setRule(cs[1], 1)
	f.casing.set("")
	f.applyNow()
	got := scriptCorrections(w.textEditor.Text())
	if len(got) != 2 || got[1].Case != "" || !strings.Contains(w.textEditor.Text(), "\n.INT. kitchen, morning #3#\n") {
		t.Errorf("edited in place: %+v\n%s", got, w.textEditor.Text())
	}
	w.setScriptCorrections(got[:1])
	if n := len(scriptCorrections(w.textEditor.Text())); n != 1 {
		t.Errorf("%d left", n)
	}
	n, _ := w.applyCorrections(scriptCorrections(w.textEditor.Text()), false, -1)
	if n != 2 || strings.Contains(w.textEditor.Text(), "\n12.\n") {
		t.Errorf("applied again: %d\n%s", n, w.textEditor.Text())
	}
}

func TestFixRulesCarriedOnReimport(t *testing.T) {
	w := fixWindow(t, "12.")
	w.suggestedName = "kite.fountain"
	f := w.newPatternFixer()
	f.applyNow()
	text, cs := w.carryFixRules("/x/kite.pdf", "Rain.\n\n7.\n\nWind.\n")
	if len(cs) != 1 || !strings.Contains(text, "/* Fix-Up\n[Corrections.1]\n") {
		t.Errorf("carried %d:\n%s", len(cs), text)
	}
	if _, cs := w.carryFixRules("/x/other.pdf", "Rain.\n"); cs != nil {
		t.Error("carried to another file's import")
	}
	w.showImported("/x/kite.pdf", "Rain.\n\n7.\n\nWind.\n", "a PDF")
	if !strings.Contains(w.textEditor.Text(), "/* Fix-Up") || !strings.Contains(w.textEditor.Text(), "7.") {
		t.Errorf("after re-import (not applied by itself):\n%s", w.textEditor.Text())
	}
	w.applyCorrections(scriptCorrections(w.textEditor.Text()), false, -1)
	if strings.Contains(w.textEditor.Text(), "7.") {
		t.Errorf("applied again:\n%s", w.textEditor.Text())
	}
	if strings.Contains(fountain.Strip(w.textEditor.Text(), nil, fountain.StripOptions{}), "Fix-Up") {
		t.Error("Clean Fountain keeps the block")
	}
}

// Underlining the format prints (a Final Draft template's) is said to be
// the format's: no correction takes it off.
func TestFixFormatUnderlines(t *testing.T) {
	const script = "INT. HOUSE - DAY\n\nPia waits, *very* still.\n\n> _CUT TO:_\n\nEXT. GARDEN - NIGHT\n\nRain.\n"
	w := newTestWindow(t, script)
	w.textEditor.SetCursorOffset(strings.Index(script, "> _CUT"))
	f := w.newPatternFixer()
	if f.remove.value() != "all" || f.emphasis.value() != "underline" {
		t.Fatalf("proposed for the transition: %+v", f.rule)
	}
	f.applyNow()
	if got := w.textEditor.Text(); !strings.Contains(got, "still.\n\nCUT TO:\n") || !strings.Contains(got, "*very*") {
		t.Fatalf("removed:\n%s", got)
	}
	if f.formatNote.Visible() {
		t.Error("a note for the screenplay's format")
	}
	under := rules.Set{}
	for k, v := range rules.Default {
		under[k] = v
	}
	tr := under["trans"]
	tr.Style = "u"
	under["trans"] = tr
	if got := fixFormatNoteFor(w, under, f.rule); !strings.Contains(got, "transitions") {
		t.Errorf("format note: %q", got)
	}
}

// The words of Lexington's corrections are all the interface's to
// translate.
func TestCorrectionWordsTranslatable(t *testing.T) {
	for _, p := range rules.PhraseFormats() {
		if !slices.Contains(correctionPhrases, p) {
			t.Errorf("%q is not in correctionPhrases", p)
		}
	}
	if len(correctionPhrases) != len(rules.PhraseFormats()) {
		t.Errorf("correctionPhrases has %d, Lexington %d", len(correctionPhrases), len(rules.PhraseFormats()))
	}
	many, _ := rules.ElementWords()
	for k, v := range many {
		if correctionElementWords[k] != v {
			t.Errorf("%s: %q, Lexington's %q", k, correctionElementWords[k], v)
		}
	}
	for k, c := range rules.CorrectionPresets() {
		if !slices.Contains(correctionPresetNames, c.Name) {
			t.Errorf("preset %s: its name is not in correctionPresetNames", k)
		}
	}
	for _, p := range rules.CorrectionParts {
		if !slices.Contains(correctionPartWords, p.About) {
			t.Errorf("%s: %q is not in correctionPartWords", p.Name, p.About)
		}
	}
	for _, k := range fixElementKeys {
		if elementLabels[k] == "" {
			t.Errorf("%s has no label", k)
		}
	}
}

// The likely buttons all lead to it: Edit > Fix Lines Like This…, the
// Fix-Up tab's Fix Lines and its Apply the Script's Corrections Again….
func TestFixLinesEntryPoints(t *testing.T) {
	w := fixWindow(t, "12.")
	w.startFixUp("/x/kite.pdf")
	runCmd(w, "edit.fixLines")
	if w.fixAsked == nil {
		t.Fatal("Fix Lines Like This… opened nothing")
	}
	w.fixAsked.applyNow()
	if !strings.Contains(w.textEditor.Text(), "/* Fix-Up") {
		t.Fatal("nothing kept")
	}
	runCmd(w, "fixup.applyRules")
	if !strings.Contains(w.statusText(), "fixed up already") {
		t.Errorf("status %q", w.statusText())
	}
}

func TestPatternFixerScreenshots(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render screenshots")
	}
	os.MkdirAll(dir, 0o755)
	for _, size := range []struct {
		name string
		size fyne.Size
	}{{"desktop", fyne.NewSize(1100, 800)}, {"phone", fyne.NewSize(380, 800)}} {
		w := fixWindow(t, "Scene 4")
		w.fyneWindow.Resize(size.size)
		f := w.newPatternFixer()
		f.d.Show()
		capture(t, w.fyneWindow.Canvas(), "fixlines-heading-"+size.name+".png")
		f.change.SetText("EXT. YARD #4#")
		capture(t, w.fyneWindow.Canvas(), "fixlines-example-"+size.name+".png")
		f.body.ScrollToOffset(fyne.NewPos(0, 520))
		capture(t, w.fyneWindow.Canvas(), "fixlines-does-"+size.name+".png")
		if acc, ok := f.list.Objects[1].(*widget.Accordion); ok {
			acc.Open(2) // the ready-made ones
		}
		f.body.ScrollToBottom()
		capture(t, w.fyneWindow.Canvas(), "fixlines-list-"+size.name+".png")
		f.d.Hide()
		w.textEditor.SetCursorOffset(strings.Index(w.textEditor.Text(), "THE GUARD"))
		f = w.newPatternFixer()
		f.d.Show()
		capture(t, w.fyneWindow.Canvas(), "fixlines-cue-"+size.name+".png")
		f.d.Hide()
	}
	_ = filepath.Join
}
