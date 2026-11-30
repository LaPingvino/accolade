// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor"
)

// Text in a right-to-left interface (docs/RTL.md): Fyne's labels wrap
// and draw a line's pieces in the order written, left to right, so an
// Arabic sentence's words came out back to front and Latin inside it
// (Accolade, Ctrl+S) landed elsewhere. A wrapped label in an RTL
// interface lays each paragraph out with the bidi algorithm instead (the
// script editor's), its lines right-aligned. In a left-to-right
// interface these are Fyne's own label and dialogs, unchanged.

// wrappedLabel is a label that wraps at words. In a left-to-right
// interface it is Fyne's label exactly (its renderer); in a right-to-left
// one it is laid out by the bidi algorithm. Everything a label has
// (SetText, Text, Importance) it has.
func wrappedLabel(text string) *bidiLabel {
	return wrappedLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{})
}

// wrappedLabelWithStyle is wrappedLabel aligned and styled.
func wrappedLabelWithStyle(text string, align fyne.TextAlign, style fyne.TextStyle) *bidiLabel {
	b := &bidiLabel{}
	b.Text, b.Alignment, b.TextStyle = text, align, style
	b.Wrapping = fyne.TextWrapWord
	b.ExtendBaseWidget(b)
	return b
}

// bidiText is a one-line label laid out by the bidi algorithm in a
// right-to-left interface ("Language:" with its colon at the end, at the
// left), Fyne's label in a left-to-right one.
func bidiText(text string) *bidiLabel {
	b := wrappedLabel(text)
	b.Wrapping = fyne.TextWrapOff
	return b
}

// bidiLabel is a wrapping label: in a right-to-left interface drawn
// paragraph by paragraph with the bidi algorithm, its lines from the
// right (wrapped labels, dialog messages).
type bidiLabel struct{ widget.Label }

// CreateRenderer: Fyne's label's, or in a right-to-left interface the
// bidi one (the label's own is made too, not drawn: SetText refreshes
// through it).
func (b *bidiLabel) CreateRenderer() fyne.WidgetRenderer {
	r := b.Label.CreateRenderer()
	if !rtl() || b.Truncation != fyne.TextTruncateOff { // (a truncated one: Fyne's)
		return r
	}
	return &bidiLabelRenderer{l: b}
}

type bidiLabelRenderer struct {
	l     *bidiLabel
	texts []*canvas.Text
	objs  []fyne.CanvasObject
	minH  float32
}

// bidiRow is one line's pieces, placed left to right.
type bidiRow struct {
	pieces []editor.Piece
	widths []float32
	width  float32 // all of them
	height float32
	gap    bool // a paragraph's first line after another's: line spacing above
}

func (r *bidiLabelRenderer) textSize() float32 {
	name := r.l.SizeName
	if name == "" {
		name = theme.SizeNameText
	}
	return r.l.Theme().Size(name)
}

func (r *bidiLabelRenderer) colorName() fyne.ThemeColorName {
	switch r.l.Importance {
	case widget.LowImportance:
		return theme.ColorNameDisabled
	case widget.HighImportance:
		return theme.ColorNamePrimary
	case widget.DangerImportance:
		return theme.ColorNameError
	case widget.WarningImportance:
		return theme.ColorNameWarning
	case widget.SuccessImportance:
		return theme.ColorNameSuccess
	}
	return theme.ColorNameForeground
}

// rows lays the text out in lines at most width wide (no limit at 0 or
// for a label that does not wrap).
func (r *bidiLabelRenderer) rows(width float32) []bidiRow {
	return bidiRows(r.l.Text, width, r.l.Wrapping != fyne.TextWrapOff, r.textSize(), r.l.TextStyle)
}

// bidiRows breaks text's paragraphs into lines width wide (wrap), at
// spaces, in the order written, and orders each line's pieces as the
// bidi algorithm draws them, in its paragraph's direction: right to left
// with any right-to-left letter in it or with no letter, else left to
// right.
func bidiRows(text string, width float32, wrap bool, size float32, style fyne.TextStyle) []bidiRow {
	var out []bidiRow
	measure := func(s string) fyne.Size { return fyne.MeasureText(s, size, style) }
	for p, para := range strings.Split(text, "\n") {
		rs := []rune(para)
		// a translation's paragraph reads right to left even when it starts
		// with a name ("System هو…"); one with no RTL letter reads as written
		lv := editor.ParagraphLevels(rs, editor.HasRTL(rs) || editor.ParagraphRTL(rs, true))
		line := func(from, to int) {
			for to > from && rs[to-1] == ' ' {
				to--
			}
			row := bidiRow{height: measure("M").Height, gap: p > 0 && from == 0}
			row.pieces = editor.Pieces(rs[from:to], lv[from:to])
			for _, pc := range row.pieces {
				w := measure(pc.Text).Width
				row.widths = append(row.widths, w)
				row.width += w
			}
			out = append(out, row)
		}
		from, last := 0, -1 // last: the end of the last word that fitted
		for k := 0; k <= len(rs); k++ {
			if k < len(rs) && rs[k] != ' ' {
				continue
			}
			if k > 0 && rs[k-1] == ' ' {
				continue // spaces after spaces
			}
			if wrap && width > 0 && last > from && measure(string(rs[from:k])).Width > width {
				line(from, last)
				from = last
				for from < len(rs) && rs[from] == ' ' {
					from++
				}
			}
			last = k
		}
		line(from, len(rs))
	}
	return out
}

// height is the rows' with the label's padding.
func (r *bidiLabelRenderer) height(rows []bidiRow) float32 {
	th := r.l.Theme()
	h := 2 * th.Size(theme.SizeNameInnerPadding)
	for _, row := range rows {
		h += row.height
		if row.gap {
			h += th.Size(theme.SizeNameLineSpacing)
		}
	}
	return h
}

func (r *bidiLabelRenderer) inner(width float32) float32 {
	return width - 2*r.l.Theme().Size(theme.SizeNameInnerPadding)
}

func (r *bidiLabelRenderer) MinSize() fyne.Size {
	pad := 2 * r.l.Theme().Size(theme.SizeNameInnerPadding)
	if r.l.Wrapping == fyne.TextWrapOff {
		rows := r.rows(0)
		w := float32(0)
		for _, row := range rows {
			w = max(w, row.width)
		}
		return fyne.NewSize(w+pad, r.height(rows))
	}
	r.minH = r.height(r.rows(r.inner(r.l.Size().Width)))
	return fyne.NewSize(fyne.MeasureText("M", r.textSize(), r.l.TextStyle).Width+pad, r.minH)
}

func (r *bidiLabelRenderer) Layout(size fyne.Size) {
	th := r.l.Theme()
	pad := th.Size(theme.SizeNameInnerPadding)
	rows := r.rows(r.inner(size.Width))
	n := 0
	for _, row := range rows {
		n += len(row.pieces)
	}
	for len(r.texts) < n {
		t := canvas.NewText("", nil)
		r.texts = append(r.texts, t)
	}
	r.texts = r.texts[:n]
	r.objs = r.objs[:0]
	col := th.Color(r.colorName(), fyne.CurrentApp().Settings().ThemeVariant())
	y, i := pad, 0
	for _, row := range rows {
		if row.gap {
			y += th.Size(theme.SizeNameLineSpacing)
		}
		x := pad + r.inner(size.Width) - row.width // the start (the right) first
		switch r.l.Alignment {
		case fyne.TextAlignCenter:
			x = pad + (r.inner(size.Width)-row.width)/2
		case fyne.TextAlignTrailing: // the end of a right-to-left line: its left
			x = pad
		}
		for k, pc := range row.pieces {
			t := r.texts[i]
			i++
			t.Text, t.Color, t.TextSize, t.TextStyle = pc.Text, col, r.textSize(), r.l.TextStyle
			t.Move(fyne.NewPos(x, y))
			t.Resize(fyne.NewSize(row.widths[k], row.height))
			x += row.widths[k]
			r.objs = append(r.objs, t)
		}
		y += row.height
	}
	if h := r.height(rows); h != r.minH {
		r.minH = h
		canvas.Refresh(r.l) // the height for this width changed: the layout above asks again
	}
}

func (r *bidiLabelRenderer) Objects() []fyne.CanvasObject { return r.objs }

func (r *bidiLabelRenderer) Refresh() {
	r.Layout(r.l.Size())
	for _, t := range r.texts {
		t.Refresh()
	}
}

func (r *bidiLabelRenderer) Destroy() {}

// The message dialogs: Fyne's in a left-to-right interface; in a
// right-to-left one the message is a bidi label and the buttons run from
// the right (the default one at the left end).

// showErrorDialog is dialog.ShowError.
func showErrorDialog(err error, parent fyne.Window) {
	if !rtl() || err == nil {
		dialog.ShowError(err, parent)
		return
	}
	msg := err.Error()
	if r, n := utf8.DecodeRuneInString(msg); r != utf8.RuneError {
		msg = string(unicode.ToUpper(r)) + msg[n:] // as Fyne's: a sentence
	}
	rtlMessage(T("Error"), msg, theme.ErrorIcon(), parent)
}

// showInfoDialog is dialog.ShowInformation.
func showInfoDialog(title, message string, parent fyne.Window) {
	if !rtl() {
		dialog.ShowInformation(title, message, parent)
		return
	}
	rtlMessage(title, message, theme.InfoIcon(), parent)
}

// rtlMessage shows a message with an OK button.
func rtlMessage(title, message string, icon fyne.Resource, parent fyne.Window) {
	l := wrappedLabelWithStyle(message, fyne.TextAlignCenter, fyne.TextStyle{})
	d := dialog.NewCustomWithoutButtons(title, l, parent)
	d.SetIcon(icon)
	d.SetButtons([]fyne.CanvasObject{&widget.Button{Text: T("OK"), Importance: widget.HighImportance, OnTapped: d.Hide}})
	showTextDialog(d, l, parent)
}

// showTextDialog shows a message dialog as wide as Fyne's: the message's
// unwrapped width, at most 600 or nine tenths of the window, as high as
// the message wrapped to that.
func showTextDialog(d *dialog.CustomDialog, l *bidiLabel, parent fyne.Window) {
	const padWidth = 32 // Fyne's dialog's, round its content
	w := widget.NewLabel(l.Text).MinSize().Width + padWidth + 2*theme.Padding()
	w = min(w, 600)
	if parent != nil {
		w = min(w, parent.Canvas().Size().Width*0.9)
	}
	l.Resize(fyne.NewSize(w-padWidth, l.MinSize().Height))
	d.Resize(fyne.NewSize(w, d.MinSize().Height))
	d.Show()
}

// showConfirmDialog is dialog.ShowConfirm.
func showConfirmDialog(title, message string, callback func(bool), parent fyne.Window) {
	if !rtl() {
		dialog.ShowConfirm(title, message, callback, parent)
		return
	}
	l := wrappedLabelWithStyle(message, fyne.TextAlignCenter, fyne.TextStyle{})
	d := dialog.NewCustomWithoutButtons(title, l, parent)
	d.SetIcon(theme.QuestionIcon())
	answer := func(yes bool) func() {
		return func() {
			d.Hide()
			if callback != nil {
				callback(yes)
			}
		}
	}
	d.SetOnEscape(answer(false))
	// Fyne's order (No, Yes) mirrored: Yes at the left end
	d.SetButtons(rtlButtons(
		&widget.Button{Text: T("No"), Icon: theme.CancelIcon(), OnTapped: answer(false)},
		&widget.Button{Text: T("Yes"), Icon: theme.ConfirmIcon(), Importance: widget.HighImportance, OnTapped: answer(true)},
	))
	showTextDialog(d, l, parent)
}

// rtlButtons are a dialog's buttons in Fyne's order (dismiss first,
// confirm last) as a right-to-left interface has them: reversed, the
// default one at the left end.
func rtlButtons(buttons ...fyne.CanvasObject) []fyne.CanvasObject {
	if !rtl() {
		return buttons
	}
	out := make([]fyne.CanvasObject, len(buttons))
	for i, b := range buttons {
		out[len(buttons)-1-i] = b
	}
	return out
}
