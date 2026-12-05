// SPDX-License-Identifier: MIT OR GPL-3.0-or-later
package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/celtx"
	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
)

// The Celtx project is made after Lexington's own test project
// (celtx/celtx_test.go: testRDF, testScript): a script with Cast and
// Props items, here with a Sound, a SpecialFX and a Lighting item too, a
// tag on the second line of an action with a line break, a note and an
// attachment (a media span, no tag).
const celtxTestRDF = `<?xml version="1.0"?>
<RDF:RDF xmlns:dc="http://purl.org/dc/elements/1.1/"
         xmlns:cx="http://celtx.com/NS/v1/"
         xmlns:RDF="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
  <cx:Document RDF:about="http://celtx.com/res/film"
                   dc:title="Film Version"
                   cx:localFile="script-a.html">
    <cx:doctype RDF:resource="http://celtx.com/NS/v1/ScriptDocument"/>
  </cx:Document>
  <cx:Cast RDF:about="http://celtx.com/res/ann" dc:title="ANN"/>
  <cx:Props RDF:about="http://celtx.com/res/key">
    <dc:title>Brass Key</dc:title>
  </cx:Props>
  <cx:Sound RDF:about="http://celtx.com/res/thunder" dc:title="Thunder"/>
  <cx:SpecialFX RDF:about="http://celtx.com/res/smoke" dc:title="Smoke"/>
  <cx:Lighting RDF:about="http://celtx.com/res/lamp" dc:title="Lamp"/>
  <RDF:Seq RDF:about="http://celtx.com/res/root">
    <RDF:li RDF:resource="http://celtx.com/res/film"/>
  </RDF:Seq>
  <RDF:Description RDF:about="http://celtx.com/res/root" cx:projectRoot="true" dc:title="Keys"/>
  <RDF:Seq RDF:about="http://celtx.com/res/comp">
    <RDF:li RDF:resource="http://celtx.com/res/root"/>
  </RDF:Seq>
  <cx:Project RDF:about="http://celtx.com/project/abc" cx:fileVersion="1.4" dc:title="Keys">
    <cx:components RDF:resource="http://celtx.com/res/comp"/>
  </cx:Project>
</RDF:RDF>
`

const celtxTestScript = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html>
<head>
  <title>The Key</title>
  <meta http-equiv="Content-Type" content="text/html; charset=UTF-8">
</head>
<body>
<p scenestr="1" scenenumber="1" id="h1" class="sceneheading">int. attic - day</p>
<p class="action"><span text="Look up." class="note" id="n1"></span><span ref="http://celtx.com/res/ann" class="cast">ANN</span> opens a box: a <b>brass</b>
<span ref="http://celtx.com/res/key" class="props">key</span>, <i>old</i> and <u>bent</u>.</p>
<p class="action">The attic is dark.<br>
<span ref="http://celtx.com/res/thunder" class="sound">Thunder</span> rolls. <span ref="http://celtx.com/res/smoke" class="specialfx">Smoke</span> under the <span ref="http://celtx.com/res/lamp" class="lighting">lamp</span>.</p>
<p class="character">ann<span mediares="http://celtx.com/res/m" id="m1" class="media"></span></p>
<p class="dialog">There you are.</p>
</body>
</html>
`

// celtxProject is a zip of a project's files.
func celtxProject(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	names := slices.Sorted(func(yield func(string) bool) {
		for n := range files {
			if !yield(n) {
				return
			}
		}
	})
	for _, n := range names {
		w, err := z.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(files[n]))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// placedTags are a breakdown's tags as found in text: "category:name@words@line".
func placedTags(t *testing.T, f breakdownFile, text string) []string {
	t.Helper()
	bt := readBdText(text, nil)
	var out []string
	for _, p := range bt.place(&f) {
		if p.lost {
			t.Errorf("lost %+v", p.tag)
			continue
		}
		line, _ := bt.lineCol(p.start)
		out = append(out, p.element.Category+":"+p.element.Name+"@"+string(bt.runes[p.start:p.end])+"@"+strings.TrimSpace(strings.Split(text, "\n")[line]))
	}
	slices.Sort(out)
	return out
}

// Celtx's departments as Accolade's categories: Lexington's names and
// aliases, celtxDepartments for the rest; one not mapped stays its own.
func TestCeltxDepartments(t *testing.T) {
	for dept, want := range map[string]string{
		"Cast": lex.CastCategory, "Props": "Props", "Sound": "Sound", "Location": "Location",
		"Wardrobe": "Wardrobe", "Makeup": "Makeup/Hair", "Extras": "Background Actors", "Vehicles": "Vehicles",
		"Animals": "Animals", "Livestock": "Animals", "AnimalHandler": "Animal Wrangler", "Music": "Music",
		"Stunts": "Stunts", "Camera": "Camera", "SetDressing": "Set Dressing", "Greenery": "Greenery",
		"Security": "Security", "SpecialEquipment": "Special Equipment", "AdditionalLabour": "Additional Labor",
		"SpecialFX": "Special Effects", "MechanicalFX": "Mechanical Effects", "OpticalFX": "Visual Effects",
		"Misc": "Miscellaneous", "Actor": "Actor", "Lighting": "Lighting",
	} {
		set := &lex.TagSet{Elements: []lex.TagElement{{ID: "e", Category: dept, Name: "x"}}}
		if _, ok := lex.TagCategoryOf(dept); !ok { // as Lexington's reader makes one of its own
			set.Categories = []lex.TagCategory{{ID: dept, Name: dept}}
		}
		got := celtxCategories(set)
		name := got.Elements[0].Category
		if c, ok := got.Category(name); ok {
			name = c.Name
		}
		if name != want {
			t.Errorf("%s: %s, want %s", dept, name, want)
		}
	}
}

// A Celtx project's tags come into the breakdown on their words, its
// departments as Accolade's categories; Cast, Props and Sound go out
// again in a Celtx copy and come back on the same words.
func TestCeltxTags(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "key.celtx")
	os.WriteFile(p, celtxProject(t, map[string]string{celtx.ManifestName: celtxTestRDF, "script-a.html": celtxTestScript}), 0o644)
	text, tags, _, err := readCeltx(p, langFor(nil))
	if err != nil {
		t.Fatal(err)
	}
	got := placedTags(t, tags, text)
	want := []string{
		"Cast Members:ANN@ANN@ANN opens a box: a **brass** key, *old* and _bent_. [[Look up.]]",
		"Lighting:Lamp@lamp@Thunder rolls. Smoke under the lamp.",
		"Props:Brass Key@key@ANN opens a box: a **brass** key, *old* and _bent_. [[Look up.]]",
		"Sound:Thunder@Thunder@Thunder rolls. Smoke under the lamp.",
		"Special Effects:Smoke@Smoke@Thunder rolls. Smoke under the lamp.",
	}
	if !slices.Equal(got, want) {
		t.Errorf("tags:\n%s\nwant\n%s\nin\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"), text)
	}
	if c, ok := tags.category("Lighting"); !ok || c.Color == "" {
		t.Errorf("Lighting, a category of its own: %+v %v", c, ok)
	}

	// opened in a window: kept in its breakdown
	w, _ := scriptWindow(t, "")
	if err := w.LoadFile(p); err != nil {
		t.Fatal(err)
	}
	if n := len(w.breakdownNow().Tags); n != len(want) {
		t.Errorf("%d tags kept, want %d", n, len(want))
	}

	// saved as Celtx: its Cast, Props and Sound, not the cues
	tagNow(t, w, "There", 0, "Animals") // no Celtx department written for it
	out := filepath.Join(dir, "copy.celtx")
	f, ok := otherSaveFormat(out)
	if !ok {
		t.Fatal("no Celtx save format")
	}
	w.saveOtherCopy(out, f)
	text2, back, _, err := readCeltx(out, langFor(nil))
	if err != nil {
		t.Fatal(err)
	}
	got2 := placedTags(t, back, text2)
	want2 := []string{
		"Cast Members:ANN@ANN@ANN opens a box: a **brass** key, *old* and _bent_. [[Look up.]]",
		"Props:Brass Key@key@ANN opens a box: a **brass** key, *old* and _bent_. [[Look up.]]",
		"Sound:Thunder@Thunder@Thunder rolls. Smoke under the lamp.",
	}
	if !slices.Equal(got2, want2) {
		t.Errorf("read back:\n%s\nwant\n%s\nin\n%s", strings.Join(got2, "\n"), strings.Join(want2, "\n"), text2)
	}
}

// TestCeltxOz reads the tags of the project Celtx came with, The
// Wonderful Wizard of Oz, where it is on this machine (it is Celtx's, and
// not in this repository): every tag Lexington reads is kept, none lost.
func TestCeltxOz(t *testing.T) {
	path := filepath.Join(realHome, "Projects", ".celtx-samples", "Wonderful_Wizard_of_Oz_Film.celtx")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skip("no Celtx sample at", path)
	}
	_, _, byRow, err := celtx.ParseTags(data, "")
	if err != nil {
		t.Fatal(err)
	}
	read := 0
	for _, ts := range byRow {
		for _, tg := range ts {
			read += len(tg.Elements)
		}
	}
	text, tags, _, err := readCeltx(path, langFor(nil))
	if err != nil {
		t.Fatal(err)
	}
	got := placedTags(t, tags, text)
	t.Logf("%d tags kept of %d read", len(got), read)
	if read == 0 || len(got) != read {
		t.Errorf("%d tags kept of %d read:\n%s", len(got), read, strings.Join(got, "\n"))
	}
}

// A Celtx stage play or audio play opens in its kind's format (the
// stage play's, radio's), as Lexington's command line and its Celtx
// render server lay it out; a screenplay in the settings' format.
func TestCeltxOpensInItsFormat(t *testing.T) {
	src := "Title: Biscuits\n\n# ACT ONE\n\n.SCENE 1\n\nA kitchen.\n\nANNA\nOne left.\n"
	for kind, want := range map[string]string{celtx.KindTheatre: "stageplay", celtx.KindScript: "default"} {
		w := newTestWindow(t, "")
		var b bytes.Buffer
		cw := &celtx.CeltxWriter{Kind: kind}
		if err := cw.Write(&b, fountain.Parse(englishScenes, strings.NewReader(src))); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(t.TempDir(), "biscuits.celtx")
		os.WriteFile(p, b.Bytes(), 0o644)
		if err := w.LoadFile(p); err != nil {
			t.Fatal(err)
		}
		if got := w.scriptFormatKey(); got != want {
			t.Errorf("%s: opens as %q, want %q", kind, got, want)
		}
	}
}
