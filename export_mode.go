// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/cli"
	"github.com/LaPingvino/lexington/writer"
)

// Another program's format with less room than Fountain (Trelby, Celtx,
// Fade In: Lexington's formats with modes) is exported in one of two
// modes, Lexington's -mode: everything kept, what the program has no
// place for as Fountain's markers in the text, which read back as they
// were (writer.Roundtrip, what Save As writes too: the file comes back
// whole); or clean for the other program, only what it shows as its own
// (writer.Clean). The Export dialog asks, per format, and remembers the
// answer; with clean it says what that format drops, from Lexington's
// own list (cli.Format.Clean), so that a format Lexington changes says
// so here by itself.

// The choices' labels.
var (
	modeKeepLabel  = TL("Keep everything (markers where needed)")
	modeCleanLabel = TL("Clean for the other app")
)

// modeSetting is the setting a format's mode is remembered in.
func modeSetting(format string) string { return "export-mode-" + format }

// hasModes tells whether an export format is written in a mode: one of
// Lexington's that drops something clean.
func hasModes(f exportFormat) bool { return f.lexington && f.format.Modes && len(f.format.Clean) > 0 }

// rememberedMode is the mode a format was exported in last (roundtrip
// for one never exported clean).
func rememberedMode(s *Settings, format string) writer.Mode {
	if s.GetString(modeSetting(format)) == string(writer.Clean) {
		return writer.Clean
	}
	return writer.Roundtrip
}

// cleanNote is the line that says what a clean export to f drops or
// writes otherwise: the features of Lexington's list of it (how each
// goes is in the help, and Lexington's README).
func cleanNote(f cli.Format) string {
	var parts []string
	for _, d := range f.Clean {
		name := writer.FeatureNames[d.Feature]
		if name == "" {
			name = d.Feature
		}
		parts = append(parts, strings.ToLower(name))
	}
	return T("Clean for %s drops or changes: %s.", f.Name, strings.Join(parts, ", "))
}

// createModeWidgets makes the mode's choice and its note.
func (ed *ExportDialog) createModeWidgets() {
	ed.modeNote = widget.NewLabel("")
	ed.modeNote.Wrapping = fyne.TextWrapWord
	ed.modeNote.SizeName = theme.SizeNameCaptionText
	ed.modeNote.Importance = widget.LowImportance
	ed.modeRadio = widget.NewRadioGroup(trAll([]string{modeKeepLabel, modeCleanLabel}), func(string) {
		f := exportFormatByLabel(fromUI(ed.formatSelect.Selected))
		if !hasModes(f) {
			return
		}
		ed.settings.SetString(modeSetting(f.id), string(ed.mode()))
		ed.showModeNote(f)
	})
	ed.modeRadio.Required = true
	ed.modeBox = container.NewVBox(labelled(T("Export for:"), ed.modeRadio), ed.modeNote)
}

// showModeNote shows what clean drops, with clean chosen.
func (ed *ExportDialog) showModeNote(f exportFormat) {
	if ed.mode() == writer.Clean {
		ed.modeNote.SetText(cleanNote(f.format))
		ed.modeNote.Show()
	} else {
		ed.modeNote.Hide()
	}
}

// addModeChoice puts the mode's choice in the format's settings, as last
// chosen for it, for a format with modes.
func (ed *ExportDialog) addModeChoice(f exportFormat) {
	if ed.modeRadio == nil || !hasModes(f) {
		return
	}
	label := modeKeepLabel
	if rememberedMode(ed.settings, f.id) == writer.Clean {
		label = modeCleanLabel
	}
	ed.modeRadio.SetSelected(T(label))
	ed.showModeNote(f)
	ed.formatSettingsContainer.Add(ed.modeBox)
}

// mode is the mode chosen: roundtrip for a format without modes.
func (ed *ExportDialog) mode() writer.Mode {
	if ed.modeRadio == nil || !hasModes(exportFormatByLabel(fromUI(ed.formatSelect.Selected))) ||
		fromUI(ed.modeRadio.Selected) != modeCleanLabel {
		return writer.Roundtrip
	}
	return writer.Clean
}
