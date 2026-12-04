// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/lex"
)

// A speech and its translation side by side (Lexington 1.72): dual
// dialogue whose two sides have the same name, NAME and NAME ^, as Hope
// Talks prints its Esperanto with the English beside it. Page Setup's
// two choices for the PDF: the name once is the script's own choice
// (dualnames_choice.go), Lexington's settings' DualNames the default for
// a script without one; the shared parenthetical is Lexington's
// ParenMerge in lexington.toml, not Accolade's: the PDF import reads a
// parenthetical across both columns by the same ParenMerge, so a PDF
// printed so reads back as it was, and the lexington command prints as
// Accolade does.
//
// What comes back over a dual dialogue's columns after NAME (CONT'D)
// when it breaks over a page is Lexington's DualContd (its next release):
// the name only, the name and the labels over the columns (the default),
// or the opening parentheticals both sides had too.

// parenMergeChoices are the choices for a parenthetical both sides have
// at the same place (lex.ParenMerge).
var parenMergeChoices = []struct {
	label string
	value lex.ParenMerge
}{
	{TL("In each column"), lex.ParenMergeNever},
	{TL("Once across both, for a speech and its translation"), lex.ParenMergeSpeaker},
	{TL("Once across both, always"), lex.ParenMergeAlways},
}

// dualContdChoices are the choices for what comes back over a dual
// dialogue's columns after NAME (CONT'D) when it breaks over a page
// (lex.DualContd; the name and labels the default).
var dualContdChoices = []struct {
	label string
	value lex.DualContd
}{
	{TL("Name only"), lex.DualContdName},
	{TL("Name and labels"), lex.DualContdLabels},
	{TL("Name, labels and shared parentheticals"), lex.DualContdParens},
}

// dualContdLabel is the choice for a DualContd value (the name and
// labels for one Lexington does not know).
func dualContdLabel(value string) string {
	m := settingsDualContd(value)
	for _, c := range dualContdChoices {
		if c.value == m {
			return c.label
		}
	}
	return dualContdChoices[1].label
}

// settingsDualContd is a DualContd setting's value (labels for "" and for
// one Lexington does not know).
func settingsDualContd(value string) lex.DualContd {
	if m, err := lex.ParseDualContd(value); err == nil {
		return m
	}
	return lex.DualContdLabels
}

// dualContdValue is a DualContd setting as the page setup keeps it: ""
// for the name and labels, the default.
func dualContdValue(value string) string {
	if m := settingsDualContd(value); m != lex.DualContdLabels {
		return string(m)
	}
	return ""
}

// parenMergeLabel is the choice for a ParenMerge value (in each column
// for one Lexington does not know).
func parenMergeLabel(value string) string {
	m := settingsParenMerge(value)
	for _, c := range parenMergeChoices {
		if c.value == m {
			return c.label
		}
	}
	return parenMergeChoices[0].label
}

// dualWidgets makes the dual dialogue's choices.
func (p *pageSetupDlg) dualWidgets() fyne.CanvasObject {
	p.dualNamesCheck = widget.NewCheck(T("A speech and its translation (NAME and NAME ^): the name once"), nil)
	var labels []string
	for _, c := range parenMergeChoices {
		labels = append(labels, c.label)
	}
	p.parenMergeSelect = widget.NewSelect(trAll(labels), nil)
	p.sideParenCheck = widget.NewCheck(T("With the name once: a parenthetical only one side has over its own column, not in the middle"), nil)
	labels = nil
	for _, c := range dualContdChoices {
		labels = append(labels, c.label)
	}
	p.dualContdSelect = widget.NewSelect(trAll(labels), nil)
	return container.NewVBox(p.dualNamesCheck, p.sideParenCheck, labelled(T("Dual dialogue's shared parenthetical:"), p.parenMergeSelect),
		labelled(T("After (CONT'D) in a dual:"), p.dualContdSelect))
}

// chosenDualContd is the DualContd chosen ("" the name and labels, the
// default).
func (p *pageSetupDlg) chosenDualContd() string {
	for _, c := range dualContdChoices {
		if c.label == fromUI(p.dualContdSelect.Selected) && c.value != lex.DualContdLabels {
			return string(c.value)
		}
	}
	return ""
}

// chosenParenMerge is the ParenMerge chosen ("" never, the default).
func (p *pageSetupDlg) chosenParenMerge() string {
	for _, c := range parenMergeChoices {
		if c.label == fromUI(p.parenMergeSelect.Selected) && c.value != lex.ParenMergeNever {
			return string(c.value)
		}
	}
	return ""
}

// setDualDialogue makes dualNames, parenMerge, sideParen and dualContd
// Lexington's settings' DualNames, ParenMerge, SideParen and DualContd,
// the rest of the file as it was (its comments too); the defaults (off,
// never, off, labels) are a file without them, so they are taken out.
func setDualDialogue(dualNames bool, parenMerge string, sideParen bool, dualContd string) error {
	if dualNames == lexSettings.DualNames && settingsParenMerge(parenMerge) == settingsParenMerge(lexSettings.ParenMerge) && sideParen == lexSettings.SideParen &&
		settingsDualContd(dualContd) == settingsDualContd(lexSettings.DualContd) {
		return nil // as they are (a file that cannot be read is not asked)
	}
	d := newTOMLDoc(lexingtonConfig(), lexingtonSettingsText())
	ops := []tomlOp{drop("DualNames"), drop("ParenMerge"), drop("SideParen"), drop("DualContd")}
	if m := settingsDualContd(dualContd); m != lex.DualContdLabels {
		ops[3] = set(string(m), "DualContd")
	}
	if sideParen {
		ops[2] = set(true, "SideParen")
	}
	if dualNames {
		ops[0] = set(true, "DualNames")
	}
	if m := settingsParenMerge(parenMerge); m != lex.ParenMergeNever {
		ops[1] = set(string(m), "ParenMerge")
	}
	if err := d.edit(ops...); err != nil {
		return err
	}
	if d.text == d.saved {
		return nil
	}
	return saveLexingtonSettings(d.text)
}

// settingsParenMerge is a ParenMerge setting's value (never for "" and
// for one Lexington does not know, as it reads them).
func settingsParenMerge(value string) lex.ParenMerge {
	if m, err := lex.ParseParenMerge(value); err == nil {
		return m
	}
	return lex.ParenMergeNever
}
