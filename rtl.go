// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"regexp"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The interface mirrored for a right-to-left language (docs/RTL.md):
// rows run from the right, side panes swap sides, directional icons turn.
// Each helper is Fyne's own call when rtl() is false, so a left-to-right
// interface is laid out exactly as before. Timelines, charts, the Table
// Read's media controls, the script and the page views do not use them:
// they keep their direction.

// mirrorLayout lays out as its layout does, then mirrors each object's
// place across the container: what was at the left is at the right. The
// objects keep their order, which is the order Tab goes through them (and
// a screen reader): first is now rightmost, where a right-to-left reader
// starts.
type mirrorLayout struct{ inner fyne.Layout }

func (m mirrorLayout) MinSize(objs []fyne.CanvasObject) fyne.Size { return m.inner.MinSize(objs) }

func (m mirrorLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	m.inner.Layout(objs, size)
	mirrorObjects(objs, size)
}

// rtlLayout is l, mirrored in a right-to-left interface.
func rtlLayout(l fyne.Layout) fyne.Layout {
	if !rtl() {
		return l
	}
	return mirrorLayout{l}
}

// hbox is container.NewHBox, from the right in a right-to-left interface.
func hbox(objs ...fyne.CanvasObject) *fyne.Container {
	if !rtl() {
		return container.NewHBox(objs...)
	}
	return container.New(mirrorLayout{layout.NewHBoxLayout()}, objs...)
}

// border is container.NewBorder, left and right swapped in a
// right-to-left interface (left: the start, where reading begins).
func border(top, bottom, left, right fyne.CanvasObject, objs ...fyne.CanvasObject) *fyne.Container {
	if !rtl() {
		return container.NewBorder(top, bottom, left, right, objs...)
	}
	c := container.NewBorder(top, bottom, left, right, objs...)
	c.Layout = mirrorLayout{c.Layout}
	return c
}

// gridCols is container.NewGridWithColumns, its columns from the right
// in a right-to-left interface.
func gridCols(n int, objs ...fyne.CanvasObject) *fyne.Container {
	c := container.NewGridWithColumns(n, objs...)
	c.Layout = rtlLayout(c.Layout)
	return c
}

// startEnd puts a split's two sides in reading order: start, end in a
// left-to-right interface, end, start (start at the right) in a
// right-to-left one, with the offset of the start's share turned to the
// left side's. back turns a split's offset into the start's share again.
func startEnd(start, end fyne.CanvasObject, offset float64) (left, right fyne.CanvasObject, leftOffset float64) {
	if !rtl() {
		return start, end, offset
	}
	return end, start, 1 - offset
}

// hsplit is a split with start and end side by side in reading order,
// the start's share offset.
func hsplit(start, end fyne.CanvasObject, offset float64) *container.Split {
	l, r, o := startEnd(start, end, offset)
	s := container.NewHSplit(l, r)
	s.Offset = o
	return s
}

// startShare is the share of a split made by startEnd the start has.
func startShare(offset float64) float64 {
	if !rtl() {
		return offset
	}
	return 1 - offset
}

// mirrorObjects mirrors objects laid out in size across it, in a
// right-to-left interface (a widget's own renderer's).
func mirrorObjects(objs []fyne.CanvasObject, size fyne.Size) {
	if !rtl() {
		return
	}
	for _, o := range objs {
		if !o.Visible() {
			continue // laid out again when shown
		}
		w := o.Size().Width
		if w == 0 { // a text moved, not sized: as wide as it draws
			w = o.MinSize().Width
		}
		p := o.Position()
		o.Move(fyne.NewPos(size.Width-p.X-w, p.Y))
	}
}

// scrollStart shows a sideways scroller's start: in a right-to-left
// interface its content's right end, where a mirrored row begins.
func scrollStart(s *container.Scroll) {
	if !rtl() || s.Offset.X != 0 {
		return
	}
	if over := s.Content.MinSize().Width - s.Size().Width; over > 0 {
		s.Offset.X = over
		s.Refresh()
	}
}

// showMenuAt pops a menu up at pos: from there rightwards, or in a
// right-to-left interface leftwards (its right edge at pos).
func showMenuAt(m *fyne.Menu, c fyne.Canvas, pos fyne.Position) {
	if rtl() {
		pos.X = max(pos.X-widget.NewMenu(m).MinSize().Width, 0)
	}
	widget.ShowPopUpMenuAtPosition(m, c, pos)
}

// belowObject is where a menu opening under o starts: o's bottom left
// corner, or in a right-to-left interface its bottom right (showMenuAt).
func belowObject(o fyne.CanvasObject) fyne.Position {
	p := fyne.CurrentApp().Driver().AbsolutePositionForObject(o).AddXY(0, o.Size().Height)
	if rtl() {
		p.X += o.Size().Width
	}
	return p
}

// alignStart and alignEnd are a label's alignment at the start of a line
// (where it begins reading) and at its end.
func alignStart() fyne.TextAlign {
	if rtl() {
		return fyne.TextAlignTrailing
	}
	return fyne.TextAlignLeading
}

func alignEnd() fyne.TextAlign {
	if rtl() {
		return fyne.TextAlignLeading
	}
	return fyne.TextAlignTrailing
}

// Icons: one that shows a direction (next, back, indent, a list's
// bullets, undo's curl) points the other way in a right-to-left
// interface; a picture (a lock, a camera) and alignment's (it names the
// physical side) stay.

// dirIcon is an icon as the interface reads: itself, or in a
// right-to-left interface a directional one turned. Fyne's next and back,
// undo and redo are each other's mirror images: swapped; a bulleted
// list's bullets go to the right. Every other icon is a picture, or
// names a physical side (align left), or has digits in it (the numbered
// list): as it is.
func dirIcon(res fyne.Resource) fyne.Resource {
	if !rtl() || res == nil {
		return res
	}
	switch res.Name() {
	case theme.NavigateNextIcon().Name():
		return theme.NavigateBackIcon()
	case theme.NavigateBackIcon().Name():
		return theme.NavigateNextIcon()
	case theme.ContentUndoIcon().Name():
		return theme.ContentRedoIcon()
	case theme.ContentRedoIcon().Name():
		return theme.ContentUndoIcon()
	case bulletsIcon.Name():
		return flippedIcon(res)
	}
	return res
}

var flipped struct {
	sync.Mutex
	m map[string]fyne.Resource
}

var svgOpen = regexp.MustCompile(`(?s)<svg[^>]*>`)
var svgWidth = regexp.MustCompile(`viewBox="\s*[-\d.]+[\s,]+[-\d.]+[\s,]+([\d.]+)`)

// flippedIcon is an SVG icon mirrored left to right, under a name of its
// own ("rtl-…": Fyne keeps drawn icons by name), themed as the icon was.
func flippedIcon(res fyne.Resource) fyne.Resource {
	flipped.Lock()
	defer flipped.Unlock()
	if r, ok := flipped.m[res.Name()]; ok {
		return r
	}
	t, themed := res.(fyne.ThemedResource)
	data := res.Content() // a themed one's coloured: themed again below

	open := svgOpen.Find(data)
	end := bytes.LastIndex(data, []byte("</svg>"))
	if open == nil || end < 0 {
		return res // not an SVG: as it is
	}
	w := "24"
	if m := svgWidth.FindSubmatch(open); m != nil {
		w = string(m[1])
	}
	start := bytes.Index(data, open) + len(open)
	var b bytes.Buffer
	b.Write(data[:start])
	b.WriteString(`<g transform="translate(` + w + `,0) scale(-1,1)">`)
	b.Write(data[start:end])
	b.WriteString(`</g>`)
	b.Write(data[end:])
	var out fyne.Resource = fyne.NewStaticResource("rtl-"+res.Name(), b.Bytes())
	if themed {
		nt := theme.NewThemedResource(out)
		nt.ColorName = t.ThemeColorName()
		out = nt
	}
	if flipped.m == nil {
		flipped.m = map[string]fyne.Resource{}
	}
	flipped.m[res.Name()] = out
	return out
}
