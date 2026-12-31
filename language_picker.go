// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// The languages OCR reads are every one whose model data is
// installed here, and built-in English (about 116 with all of the
// data installed), too many
// for a drop-down: the picker is a list under a box to type in, each
// language named in itself with its code ("español (es)"), found by that
// name, its code, its English name or its name in the interface's
// language ("Spanish", "Spaans"). The one guessed is chosen and in
// sight; the line under the list says which one is chosen, whatever the
// filter shows.

// languagePicker is a filtered list of languages, one chosen.
type languagePicker struct {
	widget.BaseWidget
	codes  []string // Lexington's language tags, in their order
	labels []string // each named in itself with its code
	keys   []string // what typing finds each by, in lower case
	shown  []int    // the codes the filter lets through
	chosen int      // in codes; -1 none
	filter *widget.Entry
	list   *widget.List
	says   *widget.Label // which one is chosen
	box    fyne.CanvasObject
	// changed is told the code chosen (nil: nobody asks)
	changed func(code string)
	seating bool // the list's selection set by the picker, not a tap
}

// pickerRows are how many rows of languages the list shows at once.
const pickerRows = 7

// newLanguagePicker lists codes with chosen chosen ("" none).
func newLanguagePicker(codes []string, chosen string) *languagePicker {
	p := &languagePicker{codes: codes, chosen: slices.Index(codes, chosen)}
	ui := display.Tags(language.Make(uiLanguage()))
	for _, c := range codes {
		label := ocrLanguageLabel(c)
		tag := language.Make(c)
		p.labels = append(p.labels, label)
		p.keys = append(p.keys, strings.ToLower(strings.Join([]string{label, display.English.Tags().Name(tag), ui.Name(tag), c}, "\x00")))
	}
	p.filter = widget.NewEntry()
	p.filter.SetPlaceHolder(T("Type to filter: a name or a code (Spanish, es)"))
	fyne.SetAccessibleLabel(p.filter, T("Filter the languages"))
	p.filter.OnChanged = func(string) { p.refilter() }
	p.filter.OnSubmitted = func(string) {
		if len(p.shown) > 0 {
			p.choose(p.shown[0])
		}
	}
	p.list = widget.NewList(func() int { return len(p.shown) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, o fyne.CanvasObject) { o.(*widget.Label).SetText(p.labels[p.shown[id]]) })
	p.list.OnSelected = func(id widget.ListItemID) {
		if !p.seating && id < len(p.shown) {
			p.choose(p.shown[id])
		}
	}
	p.says = widget.NewLabel("")
	p.says.Truncation = fyne.TextTruncateEllipsis
	room := canvas.NewRectangle(color.Transparent)
	room.SetMinSize(fyne.NewSize(280, pickerRows*(theme.TextSize()+2*theme.InnerPadding()+theme.Padding())))
	p.box = container.NewBorder(p.filter, p.says, nil, nil, container.NewStack(room, p.list))
	p.ExtendBaseWidget(p)
	p.refilter()
	return p
}

func (p *languagePicker) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(p.box) }

// Selected is the code chosen, "" none.
func (p *languagePicker) Selected() string {
	if p.chosen < 0 {
		return ""
	}
	return p.codes[p.chosen]
}

// choose makes codes[i] the one chosen.
func (p *languagePicker) choose(i int) {
	p.chosen = i
	p.seat()
	if p.changed != nil {
		p.changed(p.codes[i])
	}
}

// refilter shows the languages the filter finds, in their order. A
// filter that leaves the one chosen out chooses the first it finds: the
// one lit is the one read with.
func (p *languagePicker) refilter() {
	f := strings.ToLower(strings.TrimSpace(p.filter.Text))
	p.shown = p.shown[:0]
	for i, k := range p.keys {
		if f == "" || strings.Contains(k, f) {
			p.shown = append(p.shown, i)
		}
	}
	p.list.Refresh()
	if len(p.shown) > 0 && !slices.Contains(p.shown, p.chosen) {
		p.choose(p.shown[0])
		return
	}
	p.seat()
}

// seat lights the one chosen in the list, in sight, and says it.
func (p *languagePicker) seat() {
	p.seating = true
	defer func() { p.seating = false }()
	at := slices.Index(p.shown, p.chosen)
	if at < 0 {
		p.list.UnselectAll()
	} else {
		p.list.Select(at)
		p.list.ScrollTo(at)
	}
	switch {
	case len(p.shown) == 0 && p.chosen >= 0:
		p.says.SetText(T("None found; still chosen: %s", p.labels[p.chosen]))
	case len(p.shown) == 0:
		p.says.SetText(T("None found"))
	case p.chosen >= 0:
		p.says.SetText(T("Chosen: %s", p.labels[p.chosen]))
	default:
		p.says.SetText("")
	}
}

// ocrNames are the own names of languages OCR reads that the display
// tables lack (or name otherwise), with the Fraktur model's.
var ocrNames = map[string]string{
	"ceb": "Sinugboanon", "co": "corsu", "dv": "ދިވެހި", "enm": "Middle English", "frk": "Deutsch (Fraktur)",
	"frm": "moyen français", "grc": "Ἀρχαία Ἑλληνική", "ht": "kreyòl ayisyen", "iu": "ᐃᓄᒃᑎᑐᑦ", "jv": "basa Jawa",
	"kmr": "Kurdî (Kurmancî)", "la": "Latina", "mi": "Māori", "oc": "occitan", "sa": "संस्कृतम्",
	"sr-Latn": "srpski (latinica)", "su": "basa Sunda", "syr": "ܠܫܢܐ ܣܘܪܝܝܐ",
}

// ocrLanguageLabel names a language OCR reads in itself, with its code;
// one with no name of its own known by its English name, else its code.
func ocrLanguageLabel(code string) string {
	if n := ocrNames[code]; n != "" {
		if strings.HasSuffix(n, ")") {
			return strings.TrimSuffix(n, ")") + ", " + code + ")"
		}
		return n + " (" + code + ")"
	}
	if selfName(code) == "" {
		if n := display.English.Tags().Name(language.Make(code)); n != "" {
			return n + " (" + code + ")"
		}
	}
	return languageLabel(code)
}
