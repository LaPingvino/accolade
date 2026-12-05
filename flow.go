// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Rows that wrap: what goes on a row goes on as many as it needs at the
// width there is, so a narrow pane, a long translation or a large text
// size never pushes a button out of sight.

// flowLayout lays its objects out in rows, as many as fit, each its
// minimum size: the chips of a pattern on a phone, a row's buttons in a
// narrow pane. One wider than the row is cut to its width (the row's
// owner shortens its text: fitButton); in a right-to-left interface the
// rows run from the right.
type flowLayout struct{}

func (flowLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	pad := theme.Padding()
	x, y, row := float32(0), float32(0), float32(0)
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		if x > 0 && x+m.Width > size.Width {
			x, y, row = 0, y+row+pad, 0
		}
		m.Width = min(m.Width, max(size.Width, 0))
		o.Move(fyne.NewPos(x, y))
		o.Resize(m)
		x += m.Width + pad
		row = max(row, m.Height)
	}
	if rtl() {
		mirrorObjects(objs, size)
	}
}

func (flowLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	for _, o := range objs {
		if o.Visible() {
			m := o.MinSize()
			w, h = max(w, m.Width), max(h, m.Height)
		}
	}
	return fyne.NewSize(w, h)
}

// flowBox is a flowLayout whose height follows its width: its rows at
// the width it was last laid out at (the driver lays it out again when
// its minimum size changes).
type flowBox struct {
	widget.BaseWidget
	box   *fyne.Container
	width float32
}

// newFlowBox is a flowBox of objs.
func newFlowBox(objs ...fyne.CanvasObject) *flowBox {
	f := &flowBox{box: container.New(flowLayout{}, objs...)}
	f.ExtendBaseWidget(f)
	return f
}

func (f *flowBox) CreateRenderer() fyne.WidgetRenderer { return &flowRenderer{f: f} }

type flowRenderer struct{ f *flowBox }

func (r *flowRenderer) Layout(s fyne.Size) {
	r.f.box.Resize(s)
	if s.Width != r.f.width {
		r.f.width = s.Width
		r.f.Refresh()
	}
}
func (r *flowRenderer) Refresh()                     { r.f.box.Refresh() }
func (r *flowRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.f.box} }
func (r *flowRenderer) Destroy()                     {}

// MinSize is the rows' height at the last width (the widest object's
// before the first layout).
func (r *flowRenderer) MinSize() fyne.Size {
	pad := theme.Padding()
	least := flowLayout{}.MinSize(r.f.box.Objects)
	width := max(r.f.width, least.Width)
	x, y, row := float32(0), float32(0), float32(0)
	for _, o := range r.f.box.Objects {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		if x > 0 && x+m.Width > width {
			x, y, row = 0, y+row+pad, 0
		}
		x += m.Width + pad
		row = max(row, m.Height)
	}
	return fyne.NewSize(least.Width, y+row)
}

// fitButton gives b text, cut with an ellipsis until b is no wider than
// width (a reading on a button in a pane's row: the whole of it in the
// button's accessible label and the script).
func fitButton(b *widget.Button, text string, width float32) {
	b.SetText(text)
	if width <= 0 || b.MinSize().Width <= width {
		return
	}
	r := []rune(text)
	lo, hi := 0, len(r) // the longest cut that fits, at least one letter
	for lo < hi {
		mid := (lo + hi + 1) / 2
		b.SetText(string(r[:mid]) + "…")
		if b.MinSize().Width <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	b.SetText(string(r[:max(lo, 1)]) + "…")
}

// layoutStack is Fyne's stack layout.
var layoutStack = layout.NewStackLayout()

// widthWatch lays its objects out as a stack and tells changed when its
// width changes: a list whose rows' heights follow its width measures
// them again.
type widthWatch struct {
	width   float32
	changed func()
}

func (l *widthWatch) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return layoutStack.MinSize(objs)
}

func (l *widthWatch) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	layoutStack.Layout(objs, size)
	if size.Width != l.width {
		was := l.width
		l.width = size.Width
		if was > 0 && l.changed != nil {
			l.changed()
		}
	}
}

// watchWidth is objs stacked, changed told when their width changes.
func watchWidth(changed func(), objs ...fyne.CanvasObject) *fyne.Container {
	return container.New(&widthWatch{changed: changed}, objs...)
}
