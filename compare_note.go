// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/scriptdiff"
)

// What a change is, in a phrase (scriptdiff.Summarize): Compare says it
// for the row in front (focused with Tab, or tapped) on the line under
// the summary and in the status bar, and a screen reader reads it with
// the row.

// changePhrase is a row's change in the interface's language.
func changePhrase(r scriptdiff.Row) string {
	s := scriptdiff.Summarize(r)
	words := func(n int) string { return TN(n, "%d word", "%d words") }
	var p string
	switch s.Kind {
	case scriptdiff.SumSame:
		p = T("The same")
	case scriptdiff.SumCase:
		p = T("Case only")
	case scriptdiff.SumPunctuation:
		p = T("Punctuation only")
	case scriptdiff.SumSpacing:
		p = T("Spacing only")
	case scriptdiff.SumForm:
		p = T("Form only: notes, numbers or emphasis")
	case scriptdiff.SumReplaced:
		p = T("“%s” → “%s”", s.Old, s.New)
	case scriptdiff.SumWordsAdded:
		p = T("%s added: “%s”", words(s.Added), s.New)
	case scriptdiff.SumWordsCut:
		p = T("%s cut: “%s”", words(s.Removed), s.Old)
	case scriptdiff.SumRewritten:
		p = T("%s cut, %s added", words(s.Removed), words(s.Added))
	case scriptdiff.SumCut:
		p = T("Cut: %s", words(s.Removed))
	case scriptdiff.SumNew:
		p = T("New: %s", words(s.Added))
	case scriptdiff.SumMoved:
		p = T("Moved")
	}
	piece := map[scriptdiff.Piece]string{
		scriptdiff.JoinsNext: T("Joined with the next paragraph"), scriptdiff.JoinsPrev: T("Joined with the previous paragraph"),
		scriptdiff.SplitNext: T("Was one paragraph with the next"), scriptdiff.SplitPrev: T("Was one paragraph with the previous"),
	}[s.Piece]
	switch {
	case piece == "":
		return p
	case s.Kind == scriptdiff.SumSame:
		return piece
	}
	return piece + "; " + p
}

// diffRowBox is a compared row Compare can bring in front: Tab reaches
// it, a tap focuses it, and its change is said (onFocus) while it is.
type diffRowBox struct {
	widget.BaseWidget
	body    fyne.CanvasObject
	ring    *canvas.Rectangle
	phrase  string
	onFocus func(phrase string)
}

func newDiffRowBox(body fyne.CanvasObject, phrase, text string, onFocus func(string)) *diffRowBox {
	b := &diffRowBox{body: body, phrase: phrase, onFocus: onFocus}
	b.ring = canvas.NewRectangle(color.Transparent)
	b.ring.StrokeWidth = 1
	b.ExtendBaseWidget(b)
	fyne.SetAccessibleLabel(b, phrase+": "+text)
	return b
}

func (b *diffRowBox) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(b.body, b.ring))
}

func (b *diffRowBox) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(b); c != nil {
		c.Focus(b)
	} else {
		b.FocusGained()
	}
}

func (b *diffRowBox) FocusGained() {
	b.ring.StrokeColor = theme.Color(theme.ColorNameFocus)
	b.ring.Refresh()
	if b.onFocus != nil {
		b.onFocus(b.phrase)
	}
}

func (b *diffRowBox) FocusLost() {
	b.ring.StrokeColor = color.Transparent
	b.ring.Refresh()
}

func (b *diffRowBox) TypedRune(rune)          {}
func (b *diffRowBox) TypedKey(*fyne.KeyEvent) {}

// showNote says a row's change under the summary and in the status bar.
func (cv *compareView) showNote(phrase string) {
	cv.note.SetText(phrase)
	cv.note.Show()
	cv.w.setStatus(phrase)
}
