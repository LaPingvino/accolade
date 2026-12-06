// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/fountain"
)

type TitlePageDialog struct {
	window *MainWindow
	dialog dialog.Dialog

	// Title page fields
	titleEntry     *widget.Entry
	creditEntry    *widget.Entry
	authorEntry    *widget.Entry
	basedOnEntry   *widget.Entry
	draftDateEntry *widget.Entry
	contactEntry   *widget.Entry

	// Contact details
	nameEntry    *widget.Entry
	addressEntry *widget.Entry
	phoneEntry   *widget.Entry
	emailEntry   *widget.Entry

	// Options
	includeTitlePage *widget.Check
	includeContact   *widget.Check
	includeDate      *widget.Check
	template         *widget.Select // the title page's template (titlepage_template.go)

	// Buttons
	insertButton  *widget.Button
	previewButton *widget.Button
	cancelButton  *widget.Button
}

func NewTitlePageDialog(window *MainWindow) *TitlePageDialog {
	tpd := &TitlePageDialog{
		window: window,
	}

	tpd.createWidgets()
	tpd.loadDefaults()
	content := tpd.createContent()

	// its own buttons (NewCustom would add an empty dismiss button)
	d := dialog.NewCustomWithoutButtons(
		T("Title Page Configuration"),
		content,
		window.fyneWindow,
	)
	d.SetOnEscape(d.Hide) // as its Cancel button
	tpd.dialog = d

	tpd.dialog.Resize(fitDialog(window.fyneWindow, 500, 600))

	return tpd
}

func (tpd *TitlePageDialog) createWidgets() {
	// Main title page fields
	tpd.titleEntry = widget.NewEntry()
	tpd.titleEntry.SetPlaceHolder(T("Your Screenplay Title"))

	tpd.creditEntry = widget.NewEntry()
	tpd.creditEntry.SetText(T("Written by"))

	tpd.authorEntry = widget.NewEntry()
	tpd.authorEntry.SetPlaceHolder(T("Your Name"))

	tpd.basedOnEntry = widget.NewEntry()
	tpd.basedOnEntry.SetPlaceHolder(T("Based on... (optional)"))

	tpd.draftDateEntry = widget.NewEntry()
	tpd.draftDateEntry.SetText(time.Now().Format("January 2, 2006"))

	// Contact information
	tpd.nameEntry = widget.NewEntry()
	tpd.nameEntry.SetPlaceHolder(T("Your Name"))

	tpd.addressEntry = widget.NewEntry()
	tpd.addressEntry.SetPlaceHolder(T("Your Address\nCity, State ZIP"))

	tpd.phoneEntry = widget.NewEntry()
	tpd.phoneEntry.SetPlaceHolder("(555) 123-4567")

	tpd.emailEntry = widget.NewEntry()
	tpd.emailEntry.SetPlaceHolder(T("your.email@example.com"))

	// Options
	tpd.includeTitlePage = widget.NewCheck(T("Include title page"), nil)
	tpd.includeTitlePage.SetChecked(true)

	tpd.includeContact = widget.NewCheck(T("Include contact information"), nil)
	tpd.includeContact.SetChecked(true)

	tpd.includeDate = widget.NewCheck(T("Include draft date"), nil)
	tpd.includeDate.SetChecked(true)

	tpd.template = tpd.window.newTitleTemplateSelect(nil)
	tpd.window.selectTitleTemplate(tpd.template, tpd.window.titleTemplate())

	// Buttons
	tpd.insertButton = widget.NewButton(T("Insert Title Page"), tpd.insertTitlePage)
	tpd.previewButton = widget.NewButton(T("Preview"), tpd.previewTitlePage)
	tpd.cancelButton = widget.NewButton(T("Cancel"), func() {
		tpd.dialog.Hide()
	})
}

func (tpd *TitlePageDialog) loadDefaults() {
	w := tpd.window
	tpd.setValues(titlePageValuesOf(&w.docFile, w.textEditor.Text()))
}

// setValues shows v in the fields.
func (tpd *TitlePageDialog) setValues(v titlePageValues) {
	for e, s := range map[*widget.Entry]string{tpd.titleEntry: v.title, tpd.creditEntry: v.credit, tpd.authorEntry: v.author,
		tpd.basedOnEntry: v.source, tpd.draftDateEntry: v.draftDate, tpd.nameEntry: v.name, tpd.addressEntry: v.address,
		tpd.phoneEntry: v.phone, tpd.emailEntry: v.email} {
		e.SetText(s)
	}
	tpd.includeTitlePage.SetChecked(v.include)
	tpd.includeContact.SetChecked(v.contact)
	tpd.includeDate.SetChecked(v.date)
}

// values are the fields as filled in.
func (tpd *TitlePageDialog) values() titlePageValues {
	return titlePageValues{title: tpd.titleEntry.Text, credit: tpd.creditEntry.Text, author: tpd.authorEntry.Text,
		source: tpd.basedOnEntry.Text, draftDate: tpd.draftDateEntry.Text, name: tpd.nameEntry.Text,
		address: tpd.addressEntry.Text, phone: tpd.phoneEntry.Text, email: tpd.emailEntry.Text,
		include: tpd.includeTitlePage.Checked, contact: tpd.includeContact.Checked, date: tpd.includeDate.Checked,
		template: tpd.window.chosenTitleTemplate(tpd.template)}
}

func (tpd *TitlePageDialog) createContent() fyne.CanvasObject {
	// Title information section
	titleSection := widget.NewCard(T("Title Information"), "",
		container.NewVBox(
			labelled(T("Title:"), tpd.titleEntry),
			labelled(T("Credit:"), tpd.creditEntry),
			labelled(T("Author:"), tpd.authorEntry),
			labelled(T("Based on:"), tpd.basedOnEntry),
			labelled(T("Draft date:"), tpd.draftDateEntry),
		),
	)

	// Contact information section
	contactSection := widget.NewCard(T("Contact Information"), "",
		container.NewVBox(
			labelled(T("Name:"), tpd.nameEntry),
			labelled(T("Address:"), tpd.addressEntry),
			labelled(T("Phone:"), tpd.phoneEntry),
			labelled(T("Email:"), tpd.emailEntry),
		),
	)

	// Options section
	optionsSection := widget.NewCard(T("Options"), "",
		container.NewVBox(
			labelled(T("Template:"), tpd.template),
			tpd.includeTitlePage,
			tpd.includeContact,
			tpd.includeDate,
		),
	)

	// the buttons stay below the form, which scrolls
	buttonContainer := hbox(
		tpd.previewButton,
		layout.NewSpacer(),
		tpd.cancelButton,
		tpd.insertButton,
	)
	scrollContent := container.NewVScroll(container.NewVBox(titleSection, contactSection, optionsSection))
	scrollContent.SetMinSize(fitDialog(tpd.window.fyneWindow, 480+dialogMargin, 480+dialogMargin).SubtractWidthHeight(dialogMargin, dialogMargin))
	return border(nil, container.NewVBox(widget.NewSeparator(), buttonContainer), nil, nil, scrollContent)
}

func (tpd *TitlePageDialog) insertTitlePage() {
	writeTitlePage(tpd.window, tpd.values())
	tpd.window.updateTitle()
	tpd.dialog.Hide()
}

// previewTitlePage shows the title page as it prints, with the template
// chosen: drawn as the PDF draws it.
func (tpd *TitlePageDialog) previewTitlePage() {
	w := tpd.window
	img, err := w.titlePageImage(tpd.fullTitlePageText(), w.chosenTitleTemplate(tpd.template), 1.0)
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	pic := canvas.NewImageFromImage(img)
	pic.FillMode = canvas.ImageFillContain
	pic.SetMinSize(fyne.NewSize(306, 396))
	previewDialog := dialog.NewCustom(T("Title Page Preview"), T("Close"), container.NewPadded(pic), w.fyneWindow)
	previewDialog.Resize(fitDialog(w.fyneWindow, 420, 560))
	previewDialog.Show()
}

// fullTitlePageText is the title page the dialog writes: its fields,
// then the script's fields it does not edit (Copyright, Logline, ...),
// as they are.
func (tpd *TitlePageDialog) fullTitlePageText() string {
	return tpd.values().fullText(tpd.window.textEditor.Text(), tpd.window.dialect())
}

func (tpd *TitlePageDialog) generateTitlePageText() string { return tpd.values().text() }

func (tpd *TitlePageDialog) hasExistingTitlePage(text string) bool {
	return titlePageEnd(strings.Split(text, "\n")) > 0
}

// removeExistingTitlePage returns text without its leading title page.
func (tpd *TitlePageDialog) removeExistingTitlePage(text string) string {
	lines := strings.Split(text, "\n")
	return strings.Join(lines[titlePageEnd(lines):], "\n")
}

// titlePageEnd returns the index of the first script line after a leading
// Fountain title page, or 0 if there is none. The title page is the run of
// "Key: value" fields, their indented continuation lines and the blank
// lines between them, read the way lexington's parser reads it.
func titlePageEnd(lines []string) int {
	end, sawField := 0, false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			continue
		case sawField && (strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "   ")):
		case isTitleField(line, lines, i):
			sawField = true
		default:
			if !sawField {
				return 0
			}
			return i
		}
		end = i + 1
	}
	if !sawField {
		return 0
	}
	for end < len(lines) && strings.TrimSpace(lines[end]) == "" {
		end++
	}
	return end
}

// isTitleField reports whether lines[i] is a "Key: value" field rather than
// script text such as a scene heading or a "FADE IN:" cue.
func isTitleField(line string, lines []string, i int) bool {
	if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
		return false
	}
	key, value, ok := strings.Cut(line, ":")
	if !ok || strings.TrimSpace(key) == "" || isSceneHeadingIn(line, nil) {
		return false
	}
	// a key is a word, not Fountain markup (as Lexington reads it): a
	// [[note: …]], "# Act 1: the kitchen", ".SCENE 1: NIGHT"
	if r, _ := utf8.DecodeRuneInString(key); !unicode.IsLetter(r) && !unicode.IsDigit(r) {
		return false
	}
	if strings.TrimSpace(value) != "" || key != strings.ToUpper(key) {
		return true
	}
	return i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" &&
		(strings.HasPrefix(lines[i+1], "   ") || strings.HasPrefix(lines[i+1], "\t"))
}

func (tpd *TitlePageDialog) Show() {
	tpd.dialog.Show()
}

// titleField is a field of a title page: its key, the standard key it
// is in the script's language (Titolo: Title), value and the lines it
// takes (with its indented continuation lines).
type titleField struct {
	key, std, value string
	more            []string // continuation lines, trimmed
	raw             []string
}

// dialogField are the fields the dialog edits.
var dialogField = map[string]bool{"title": true, "credit": true, "author": true, "authors": true,
	"source": true, "draft date": true, "contact": true}

// titleFields are the fields of a title page's lines.
func titleFields(lines []string, d *fountain.Dialect) []titleField {
	var out []titleField
	for i, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if (strings.HasPrefix(l, "   ") || strings.HasPrefix(l, "\t")) && len(out) > 0 {
			f := &out[len(out)-1]
			f.more = append(f.more, strings.TrimSpace(l))
			f.raw = append(f.raw, l)
			continue
		}
		if key, value, ok := strings.Cut(l, ":"); ok && isTitleField(l, lines, i) {
			k := strings.TrimSpace(key)
			out = append(out, titleField{key: k, std: d.TitleKey(k), value: strings.TrimSpace(value), raw: []string{l}})
		}
	}
	return out
}

// loadFromScript fills the dialog from the script's title page.
func (tpd *TitlePageDialog) loadFromScript() {
	v := tpd.values()
	v.fromScript(tpd.window.textEditor.Text(), tpd.window.dialect())
	tpd.setValues(v)
}

// isPhone reports whether a contact line is a telephone number.
func isPhone(s string) bool {
	digits := 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case strings.ContainsRune(" +-().", r):
		default:
			return false
		}
	}
	return digits >= 6
}
