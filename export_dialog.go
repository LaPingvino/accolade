// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"github.com/LaPingvino/lexington/cli"
	"github.com/LaPingvino/lexington/pdf"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type ExportDialog struct {
	window   *MainWindow
	dialog   *dialog.CustomDialog
	settings *Settings

	// Format selection
	formatSelect *widget.Select

	// the version (stages_export.go): the writer's or the shooting
	// script, and what it is
	versionRadio *widget.RadioGroup
	versionNote  *bidiLabel

	// the mode, for another program's format (export_mode.go): kept
	// whole or clean, and what clean drops
	modeRadio *widget.RadioGroup
	modeNote  *bidiLabel
	modeBox   *fyne.Container

	// Output settings
	outputDirEntry *widget.Entry
	filenameEntry  *widget.Entry

	// the page setup (pagesetup.go): its line, and this export's own
	// revised pages (Production's Revised Pages PDF…), not saved
	pageLine     *pageSetupLine
	revisedPages bool
	// the card the line is in, and what it says instead for a treatment
	// (updatePageSection); the outline has none
	pageSection   *widget.Card
	filterSection *widget.Card // Part of the Script: not for the outline or a treatment
	treatmentNote *bidiLabel

	// Filters (export_filters.go)
	tagChecks        []*widget.Check // one per tag, its Text the tag
	characterSelect  *widget.Select  // whose sides; noSides for none
	sidesRadio       *widget.RadioGroup
	cueRadio         *widget.RadioGroup // the cue: the whole speech or its last words
	cueWordsEntry    *widget.Entry
	sidesBox, cueBox *fyne.Container // shown with a character, with cue lines

	// Progress
	progressBar *widget.ProgressBar
	statusLabel *widget.Label

	// Buttons
	exportButton  *widget.Button
	cancelButton  *widget.Button
	previewButton *widget.Button

	// Format settings container: what the format makes, and whether it can
	formatSettingsContainer *fyne.Container
	scroll                  *container.Scroll // the settings

	// State
	isExporting bool

	// recordCheck: record the script as sent out with this export, and
	// recorded the version just recorded (export_sentout.go)
	recordCheck *widget.Check
	recorded    *savedDraft
	recordAfter bool // a Markdown document's: recorded once exported
}

func NewExportDialog(window *MainWindow) *ExportDialog {
	ed := &ExportDialog{
		window:      window,
		settings:    GetSettings(),
		isExporting: false,
	}

	ed.createWidgets()
	ed.loadSettings()
	content := ed.createContent()

	// its own buttons (NewCustom would add an empty dismiss button)
	ed.dialog = dialog.NewCustomWithoutButtons(
		T("Export Document"),
		content,
		window.fyneWindow,
	)

	ed.dialog.Resize(fitDialog(window.fyneWindow, 600, 700))
	ed.dialog.SetOnEscape(ed.cancel) // as its Cancel button

	return ed
}

func (ed *ExportDialog) createWidgets() {
	// Format selection
	ed.formatSelect = widget.NewSelect(trAll(exportFormats), func(s string) { (ed.onFormatChanged)(fromUI(s)) })
	// Don't set selected yet - wait until after containers are created

	ed.versionNote = wrappedLabel("")
	ed.versionNote.SizeName = theme.SizeNameCaptionText
	ed.versionNote.Importance = widget.LowImportance
	ed.versionRadio = widget.NewRadioGroup(trAll([]string{versionLabels[versionWriter], versionLabels[versionShooting]}), func(string) {
		ed.versionChanged()
	})
	ed.versionRadio.Required = true
	ed.versionRadio.Horizontal = !ed.window.narrow

	// Output settings
	ed.outputDirEntry = widget.NewEntry()
	ed.outputDirEntry.SetText(ed.getDefaultOutputDir())

	ed.filenameEntry = widget.NewEntry()
	ed.filenameEntry.SetText(ed.getDefaultFilename())

	// the page setup, as this export's format uses it
	ed.pageLine = ed.window.newPageSetupLine(ed.format, nil)
	ed.pageLine.setup = ed.pageSetup

	ed.createFilterWidgets()
	ed.createModeWidgets()

	// Progress
	ed.progressBar = widget.NewProgressBar()
	ed.progressBar.Hide()

	ed.statusLabel = widget.NewLabel(T("Ready to export"))

	// Buttons
	ed.exportButton = widget.NewButtonWithIcon(T("Export"), theme.DocumentSaveIcon(), ed.exportDocument)
	ed.cancelButton = widget.NewButtonWithIcon(T("Cancel"), theme.CancelIcon(), ed.cancel)
	ed.previewButton = widget.NewButtonWithIcon(T("Preview"), theme.VisibilityIcon(), ed.previewExport)
}

func (ed *ExportDialog) createContent() fyne.CanvasObject {
	// Output section
	browseButton := widget.NewButtonWithIcon("", theme.FolderOpenIcon(), ed.browseOutputDir)
	fyne.SetAccessibleLabel(browseButton, T("Choose the folder"))

	outputSection := widget.NewCard(T("Output"), "",
		container.NewVBox(
			labelled(T("Format:"), ed.formatSelect),
			labelled(T("Version:"), ed.versionRadio),
			ed.versionNote,
			labelledWith(T("Directory:"), ed.outputDirEntry, browseButton),
			labelled(T("Filename:"), ed.filenameEntry),
		),
	)

	// Format-specific settings
	ed.formatSettingsContainer = container.NewVBox()

	// Now it's safe to set the selected format which will call updateFormatSettings
	// the format of the settings (loadSettings), PDF without one; set
	// again now that the format settings have their container
	format := fromUI(ed.formatSelect.Selected)
	if format == "" {
		format = exportFormats[0]
	}
	ed.formatSelect.SetSelected("")
	ed.formatSelect.SetSelected(T(format))

	ed.treatmentNote = wrappedLabel("")
	ed.pageSection = widget.NewCard(T("Page Setup"), "", container.NewVBox(ed.formatSettingsContainer, ed.pageLine.box, ed.treatmentNote))
	pageSection := ed.pageSection
	ed.filterSection = widget.NewCard(T("Part of the Script"), "", ed.filterContent())
	filterSection := ed.filterSection
	ed.updatePageSection()

	// Progress section
	progressSection := container.NewVBox(
		ed.progressBar,
		ed.statusLabel,
	)

	// Buttons
	buttonContainer := hbox(
		ed.previewButton,
		layout.NewSpacer(),
		ed.cancelButton,
		ed.exportButton,
	)
	// the buttons stay below the settings, which scroll
	settings := container.NewVBox(outputSection, pageSection, filterSection, ed.newRecordCheck(), progressSection)
	size := fitDialog(ed.window.fyneWindow, 580+dialogMargin, 560+dialogMargin).SubtractWidthHeight(dialogMargin, dialogMargin)
	scrollContent := container.NewVScroll(settings)
	scrollContent.SetMinSize(size)
	ed.scroll = scrollContent
	return border(nil, container.NewVBox(widget.NewSeparator(), buttonContainer), nil, nil, scrollContent)
}

func (ed *ExportDialog) updateFormatSettings() {
	// Safety check in case this is called before container is initialized
	if ed.formatSettingsContainer == nil {
		return
	}

	ed.formatSettingsContainer.Objects = nil

	note := func(text string) {
		l := wrappedLabel(text)
		ed.formatSettingsContainer.Add(l)
	}
	f := exportFormatByLabel(fromUI(ed.formatSelect.Selected))
	switch f.id {
	case "docx", "odt":
		note(T("Every element is a paragraph style, to restyle in Word or LibreOffice."))
	case "fountain":
		note(T("Fountain as Lexington writes it: tidied up, every element marked as it is meant."))
	case "text-fountain":
		note(T("The script's text as it is: a copy of the .fountain file, Accolade's blocks and links in it (File > Export Clean Fountain… leaves them out)."))
	case "txt":
		note(T("The script's text as it is, as a .txt file."))
	}
	ed.addModeChoice(f)
	available := !f.lexington || f.format.Available()
	if !available {
		if inBrowser {
			note(T("%s is made with %s: only in Accolade on your computer (github.com/LaPingvino/accolade), with %s installed.", f.format.Name, f.format.Needs, f.format.Needs))
		} else {
			note(T("%s is made with %s, which is not installed.", f.format.Name, f.format.Needs))
		}
	}
	for _, o := range append([]fyne.Disableable{ed.previewButton}, ed.filterWidgets()...) {
		if o == nil {
			continue
		}
		if f.lexington && available {
			o.Enable()
		} else {
			o.Disable()
		}
	}
	if ed.pageLine != nil {
		ed.pageLine.refresh()
	}
	ed.updatePageSection()
	if ed.exportButton != nil {
		if available {
			ed.exportButton.Enable()
		} else {
			ed.exportButton.Disable()
		}
	}

	ed.formatSettingsContainer.Refresh()
}

// updatePageSection shows the Page Setup card as the format uses the page
// setup: the outline (OPML) none, so no card; a treatment only the paper,
// so that instead of the line and its Page Setup… (which would show it
// nothing); the other formats the line. The Part of the Script card goes
// with the outline and a treatment too: both are the whole story's shape,
// not a part to print (tags, a character's sides), so neither reads it.
func (ed *ExportDialog) updatePageSection() {
	if ed.pageSection == nil {
		return
	}
	switch ed.format() {
	case "opml":
		ed.pageSection.Hide()
		ed.filterSection.Hide()
	case "treatment-pdf", "treatment-docx":
		ed.pageLine.box.Hide()
		ed.treatmentNote.SetText(T("A treatment is prose: the whole script's story, with a title page from the script's; it takes only the paper of the page setup (%s).", paperName(ed.window.paperOf(ed.pageSetup().paper))))
		ed.treatmentNote.Show()
		ed.pageSection.Show()
		ed.filterSection.Hide()
	default:
		ed.treatmentNote.Hide()
		ed.pageLine.box.Show()
		ed.pageSection.Show()
		ed.filterSection.Show()
	}
}

func (ed *ExportDialog) onFormatChanged(format string) {
	ed.updateFormatSettings()
	ed.updateDefaultFilename()
	ed.followRecordCheck() // an outline or a treatment is not what goes out
}

func (ed *ExportDialog) loadSettings() {
	// Load export settings from preferences
	ed.formatSelect.SetSelected(T(exportFormatLabel(ed.settings.GetString("export-format"))))

	if dir := ed.settings.GetString("export-directory"); dir != "" {
		ed.outputDirEntry.SetText(dir)
	}
	ed.setVersion(versionShooting) // what Export… makes: File > Export Writer's Version… chooses the other
}

// version is the version to export: versionWriter or versionShooting
// (revised pages are the shooting script's).
func (ed *ExportDialog) version() string {
	if ed.revisedPages || ed.versionRadio == nil {
		return versionShooting
	}
	return versionOf(fromUI(ed.versionRadio.Selected))
}

// setVersion chooses version v.
func (ed *ExportDialog) setVersion(v string) {
	ed.versionRadio.SetSelected(T(versionLabels[v]))
	ed.versionChanged()
}

// versionChanged says what the version is, and names the file for it.
func (ed *ExportDialog) versionChanged() {
	ed.versionNote.SetText(ed.window.versionAbout(ed.version()))
	ed.followRecordCheck()
	if ed.filenameEntry != nil {
		ed.updateDefaultFilename()
	}
}

// content is the text to export: the writer's version's, or the script
// now.
func (ed *ExportDialog) content() string {
	if ed.version() == versionWriter {
		text, _ := ed.window.writerVersion()
		return text
	}
	return ed.window.textEditor.Text()
}

func (ed *ExportDialog) saveSettings() {
	// Save export settings to preferences
	ed.settings.SetString("export-format", fromUI(ed.formatSelect.Selected))
	ed.settings.SetString("export-directory", ed.outputDirEntry.Text)
	ed.settings.Save()
}

func (ed *ExportDialog) getDefaultOutputDir() string {
	if dir := ed.settings.GetString("export-directory"); dir != "" {
		return dir
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "."
	}

	return filepath.Join(homeDir, "Documents")
}

func (ed *ExportDialog) getDefaultFilename() string {
	if ed.window.currentFile != "" {
		base := filepath.Base(ed.window.currentFile)
		ext := filepath.Ext(base)
		if ext != "" {
			base = base[:len(base)-len(ext)]
		}
		return base
	}
	return "screenplay"
}

func (ed *ExportDialog) updateDefaultFilename() {
	base := ed.getDefaultFilename()
	if ed.characterSelect != nil { // (not yet while the widgets are made)
		base += filterSuffix(ed.chosenTags(), ed.chosenCharacter())
	}
	if ed.versionRadio != nil && ed.version() == versionWriter {
		base += T(" - writer")
	}
	ext := "." + exportFormatByLabel(fromUI(ed.formatSelect.Selected)).ext
	ed.filenameEntry.SetText(base + ext)
}

func (ed *ExportDialog) browseOutputDir() {
	dialog.ShowFolderOpen(func(folder fyne.ListableURI, err error) {
		if err == nil && folder != nil {
			ed.outputDirEntry.SetText(folder.Path())
		}
	}, ed.window.fyneWindow)
}

// previewExport writes the export to a temporary file: a PDF's pages
// show in the page view (the dialog steps aside, Back to Export brings
// it again), another format opens in the system's viewer for it.
func (ed *ExportDialog) previewExport() {
	if err := ed.validateFilters(); err != nil {
		showErrorDialog(err, ed.window.fyneWindow)
		return
	}
	f := exportFormatByLabel(fromUI(ed.formatSelect.Selected))
	format := f.id
	w := ed.window
	var dir string
	var err error
	if format == "pdf" {
		dir, err = previewTemp()
	} else {
		dir, err = os.MkdirTemp("", "accolade-preview-")
	}
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	name := strings.TrimSuffix(ed.filenameEntry.Text, filepath.Ext(ed.filenameEntry.Text))
	if name == "" {
		name = "preview"
	}
	out := filepath.Join(dir, name+"."+f.ext)
	content := ed.content()
	ed.statusLabel.SetText(T("Preparing the preview..."))
	job := ed.jobFor(content) // read on the UI thread
	type made struct {
		d       pdf.Drawing
		scripts []string // those the PDF cannot shape
		err     error
	}
	inBackground(func() (r made) {
		if format == "pdf" {
			r.d, r.err = drawScript(content, out, job)
			r.scripts = unshapedScripts(content, job.lang())
		} else {
			r.err = ed.performExportJob(content, out, format, job)
		}
		return r
	}, func(r made) {
		d, err := r.d, r.err
		if err != nil {
			ed.statusLabel.SetText(T("Preview failed"))
			w.showPDFError(err)
			return
		}
		ed.statusLabel.SetText(T("Ready to export"))
		if format != "pdf" {
			openFile(out)
			return
		}
		ed.dialog.Hide()
		title := T("Export preview: %s", filepath.Base(out))
		if ed.revisedPages {
			title = T("Revised pages: %s", filepath.Base(out))
		}
		v := w.showPages(d, title, out, filepath.Base(out), backButton(T("Back to Export"), func() {
			w.hidePages()
			ed.dialog.Show()
		}))
		note, acts := w.shapingNote(r.scripts, content, job)
		v.setNote(note, acts...)
		pagesShown(v)
	})
}

func (ed *ExportDialog) exportDocument() {
	if ed.isExporting {
		return
	}

	// Validate inputs
	if err := ed.validateInputs(); err != nil {
		showErrorDialog(err, ed.window.fyneWindow)
		return
	}
	out := filepath.Join(ed.outputDirEntry.Text, ed.filenameEntry.Text)
	if ed.window.currentFile != "" && sameFile(out, ed.window.currentFile) {
		showErrorDialog(fmt.Errorf(T("%s is the script itself: choose another name or directory"), filepath.Base(out)),
			ed.window.fyneWindow)
		return
	}
	if _, err := os.Stat(out); err == nil {
		showConfirmDialog(T("Replace File"), T("%s exists. Replace it?", filepath.Base(out)), func(ok bool) {
			if ok {
				ed.exportOrRecord()
			}
		}, ed.window.fyneWindow)
		return
	}
	ed.exportOrRecord()
}

// exportOrRecord exports, the script recorded as sent out first if the
// box says so (export_sentout.go).
func (ed *ExportDialog) exportOrRecord() {
	run := ed.runExport
	if ed.recording() {
		run = ed.recordThenExport // once it is clear the export goes ahead
	}
	if ed.format() == "pdf" {
		ed.window.pdfOrPrint(ed.content(), run)
		return
	}
	run()
}

// sameFile reports whether two paths name one file.
func sameFile(a, b string) bool {
	ia, errA := os.Stat(a)
	ib, errB := os.Stat(b)
	if errA == nil && errB == nil {
		return os.SameFile(ia, ib)
	}
	pa, _ := filepath.Abs(a)
	pb, _ := filepath.Abs(b)
	return pa == pb
}

func (ed *ExportDialog) validateInputs() error {
	if ed.outputDirEntry.Text == "" {
		return errors.New(T("please select an output directory"))
	}

	if ed.filenameEntry.Text == "" {
		return errors.New(T("please enter a filename"))
	}
	if err := ed.validateFilters(); err != nil {
		return err
	}

	// Check if output directory exists
	if _, err := os.Stat(ed.outputDirEntry.Text); os.IsNotExist(err) {
		return fmt.Errorf(T("output directory does not exist: %s"), ed.outputDirEntry.Text)
	}

	return nil
}

func (ed *ExportDialog) runExport() {
	ed.isExporting = true
	ed.exportButton.Disable()
	ed.progressBar.Show()
	ed.statusLabel.SetText(T("Exporting..."))

	// Save settings
	ed.saveSettings()

	// Get export parameters
	outputPath := filepath.Join(ed.outputDirEntry.Text, ed.filenameEntry.Text)
	format := exportFormatByLabel(fromUI(ed.formatSelect.Selected)).id
	content := ed.content()

	// Perform export in goroutine
	job := ed.jobFor(content) // the options, read here on the UI thread
	inBackground(func() error { return ed.performExportJob(content, outputPath, format, job) },
		func(err error) { ed.finishExport(err, outputPath) })
}

// format is the export format's id.
func (ed *ExportDialog) format() string {
	return exportFormatByLabel(fromUI(ed.formatSelect.Selected)).id
}

// pageSetup is the page setup this export prints with: the settings'
// (Page Setup), with its own revised pages.
func (ed *ExportDialog) pageSetup() pageSetup {
	p := ed.window.pageSetup()
	if ed.revisedPages {
		p.revisions, p.revisedOnly = true, true
	}
	return p
}

// job is the export as the dialog sets it up: the page setup's, of the
// part of the script chosen.
func (ed *ExportDialog) job() exportJob { return ed.jobFor(ed.content()) }

// jobFor is job for the content to export: the writer's version's is
// laid out without production's layers (revision marks, locked pages,
// the breakdown, scene numbers), which belong to the script now.
func (ed *ExportDialog) jobFor(content string) exportJob {
	part := func(j *exportJob) {
		j.tags = ed.chosenTags()
		j.character = ed.chosenCharacter()
		j.sides = ed.chosenSides()
		j.cueWords = ed.chosenCueWords()
	}
	var j exportJob
	if ed.version() == versionWriter {
		j = ed.window.writerJob(ed.pageSetup(), ed.format(), content, part)
	} else {
		j = ed.window.outputJob(ed.pageSetup(), ed.format(), content, part)
	}
	if m := ed.mode(); m.Clean() { // (roundtrip: the zero mode, as every other job's)
		j.mode = m
	}
	return j
}

func (ed *ExportDialog) performExport(content, outputPath, format string) error {
	return ed.performExportJob(content, outputPath, format, ed.job())
}

// performExportJob exports with options read beforehand (off the UI
// thread it must not read the widgets).
func (ed *ExportDialog) performExportJob(content, outputPath, format string, job exportJob) error {
	noteOutput() // an issue made before it may go out with it (issue_undo.go)
	switch format {
	case "txt":
		return ed.exportToTXT(content, outputPath)
	case "text-fountain":
		return ed.exportToFountain(content, outputPath)
	case "opml":
		return writeOutline(content, job.scenes, outputPath)
	case "treatment-pdf":
		return exportTreatment(content, job.scenes, outputPath, "pdf", job.page)
	case "treatment-docx":
		return exportTreatment(content, job.scenes, outputPath, "docx", job.page)
	}
	if _, ok := cli.FormatFor(format); !ok {
		return fmt.Errorf(T("unsupported export format: %s"), format)
	}
	return exportAs(content, outputPath, format, job)
}

func (ed *ExportDialog) exportToTXT(content, outputPath string) error {
	return writeFileAtomic(outputPath, []byte(content))
}

// exportToFountain writes the script as it is: Fountain already. (It
// used to trim every line, which turned a dialogue's "  " blank line
// into the end of the speech.)
func (ed *ExportDialog) exportToFountain(content, outputPath string) error {
	return writeFileAtomic(outputPath, []byte(content))
}

func (ed *ExportDialog) finishExport(err error, outputPath string) {
	if err == nil && inBrowser {
		offerDownload(outputPath)
	}
	ed.isExporting = false
	ed.exportButton.Enable()
	ed.progressBar.Hide()

	if err != nil {
		ed.recordFailed()
		ed.statusLabel.SetText(T("Export failed"))
		showErrorDialog(fmt.Errorf(T("export failed: %v"), err), ed.window.fyneWindow)
	} else {
		ed.recorded = nil
		if ed.recordAfter {
			ed.recordNow()
		}
		ed.statusLabel.SetText(T("Export completed successfully"))

		// Show success dialog with option to open file
		confirmDialog := dialog.NewConfirm(
			T("Export Complete"),
			T("Document exported successfully to:\n%s\n\nWould you like to open the containing folder?", outputPath),
			func(open bool) {
				if open {
					ed.openContainingFolder(outputPath)
				}
				ed.dialog.Hide()
			},
			ed.window.fyneWindow,
		)
		confirmDialog.Show()
	}
}

func (ed *ExportDialog) openContainingFolder(filePath string) {
	dir := filepath.Dir(filePath)
	// This is platform-specific and simplified
	// In a real implementation, you'd want to handle different operating systems
	showInfoDialog(T("Folder Location"), T("File saved to: %s", dir), ed.window.fyneWindow)
}

func (ed *ExportDialog) cancel() {
	if ed.isExporting {
		// TODO: Implement export cancellation
		return
	}
	ed.dialog.Hide()
}

func (ed *ExportDialog) Show() {
	ed.dialog.Show()
}
