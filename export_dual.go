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
	return container.NewVBox(p.dualNamesCheck, p.sideParenCheck, labelled(T("Dual dialogue's shared parenthetical:"), p.parenMergeSelect))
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

// setDualDialogue makes dualNames, parenMerge and sideParen Lexington's
// settings' DualNames, ParenMerge and SideParen, the rest of the file as it was (its comments
// too); the defaults (off, never) are a file without them, so they are
// taken out.
func setDualDialogue(dualNames bool, parenMerge string, sideParen bool) error {
	if dualNames == lexSettings.DualNames && settingsParenMerge(parenMerge) == settingsParenMerge(lexSettings.ParenMerge) && sideParen == lexSettings.SideParen {
		return nil // as they are (a file that cannot be read is not asked)
	}
	d := newTOMLDoc(lexingtonConfig(), lexingtonSettingsText())
	ops := []tomlOp{drop("DualNames"), drop("ParenMerge"), drop("SideParen")}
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
