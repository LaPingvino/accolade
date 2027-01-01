// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"path"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The Storyboard pane (View > Storyboard): the script's [[board: …]]
// frames as a view of their own, beside the script in the dock or full
// in the middle (midFirst, as Cards). Three ways to look at the same
// frames: Grid, a card per frame (one column in the sidebar, as many
// as fit in the middle); Timeline, one row per frame in script order
// with its place in the running time; Detail, one frame large with
// prev/next. A filter narrows by file, scene or the line a frame
// illustrates. The editor's chips stay where they are (in the text);
// this is for seeing the board whole — 269 frames in a script (Hope
// Talks) are a wall of chips there and a grid here.
//
// Lazy: collecting the frames reads no picture. Thumbnails are asked
// for only in the grid/timeline items Fyne shows (both virtualised),
// and the detail's picture only when shown. An untimed frame counts
// otioDefaultSecs, as the OTIO export does; an animated file's own
// length is probed only for animated formats, never for stills.

type boardMode int

const (
	boardModeGrid boardMode = iota
	boardModeTimeline
	boardModeDetail
)

// boardItem is one frame in the pane: its note, where it stands and
// its place in the running time.
type boardItem struct {
	frame   frameLine
	src     string // as the loader names it (boardSrc)
	scene   string // the heading it stands under ("" before the first)
	context string // the line it illustrates (the last said before it)
	line    int    // its note's line in the script
	secs    float64
	at      float64 // running time at its start
	timed   bool    // secs is the note's or the file's, not the default
}

// boardAnimated: a format whose file says how long it runs.
func boardAnimated(src string) bool {
	switch strings.ToLower(path.Ext(src)) {
	case ".json", ".lottie", ".sif", ".sifz":
		return true
	}
	return false
}

// collectBoardItems are the script's frames in order, with scenes,
// context and running time. fileSecs (may be nil) is asked only for
// untimed animated frames. No picture is read here.
func collectBoardItems(text string, starts []string, fileSecs func(string) float64) []boardItem {
	body := text[:bodyEndByte(text)]
	dataPath := boardDataPath(text)
	frames := findFrames(body)
	if len(frames) == 0 {
		return nil
	}
	// scene and context by line, in one pass
	lines := strings.Split(body, "\n")
	sceneAt := make([]string, len(lines))
	ctxAt := make([]string, len(lines))
	scene, ctx := "", ""
	for i, l := range lines {
		t := strings.TrimSpace(l)
		prevBlank := i == 0 || strings.TrimSpace(lines[i-1]) == ""
		switch {
		case prevBlank && (isSceneHeadingIn(t, starts) || (strings.HasPrefix(t, ".") && !strings.HasPrefix(t, ".."))):
			scene, ctx = strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(t, "."))), t
		case t != "" && !strings.HasPrefix(t, "[["):
			ctx = t
		}
		sceneAt[i], ctxAt[i] = scene, ctx
	}
	// each frame's line, from its rune offset: frames stand in script
	// order, so one (pos, line) cursor advances through the runes
	// once (lineOf from the start per frame was O(frames x runes))
	runes := []rune(body)
	pos, lineAt := 0, 0
	lineOf := func(off int) int {
		off = min(off, len(runes))
		if off < pos { // out of order: start over
			pos, lineAt = 0, 0
		}
		for ; pos < off; pos++ {
			if runes[pos] == '\n' {
				lineAt++
			}
		}
		return lineAt
	}
	var out []boardItem
	at := 0.0
	for _, f := range frames {
		src := boardSrc(f.board, dataPath)
		secs, timed := f.board.Duration, f.board.Duration > 0
		if !timed && fileSecs != nil && boardAnimated(src) {
			if s := fileSecs(src); s > 0 {
				secs, timed = s, true
			}
		}
		if secs <= 0 {
			secs = otioDefaultSecs
		}
		line := lineOf(f.start)
		it := boardItem{frame: f, src: src, line: line, secs: secs, at: at, timed: timed}
		if line < len(lines) {
			it.scene, it.context = sceneAt[line], ctxAt[line]
		}
		out = append(out, it)
		at += secs
	}
	return out
}

// boardTotal is the frames' running time together.
func boardTotal(items []boardItem) float64 {
	if len(items) == 0 {
		return 0
	}
	last := items[len(items)-1]
	return last.at + last.secs
}

// boardClock is a running time as m:ss (h:mm:ss past the hour).
func boardClock(secs float64) string {
	s := int(secs + 0.5)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s%3600/60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// boardMatches: the filter against a frame's file, scene and context.
func boardMatches(it boardItem, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return true
	}
	for _, s := range []string{it.frame.board.File, it.scene, it.context} {
		if strings.Contains(strings.ToLower(s), q) {
			return true
		}
	}
	return false
}

type storyboardPane struct {
	w      *MainWindow
	items  []boardItem // all frames
	shown  []int       // indices into items, after the filter
	sel    int         // index into shown (-1: none)
	mode   boardMode
	filter *widget.Entry
	head   *widget.Label
	grid   *widget.GridWrap
	list   *widget.List
	detail *fyne.Container
	body   *fyne.Container // grid, list or detail, swapped
	box    fyne.CanvasObject
	modes  [3]*widget.Button
	timer  *uiTimer // the edited debounce (edited)
}

func (w *MainWindow) storyboardPane() *storyboardPane {
	if w.boardPane == nil {
		w.boardPane = newStoryboardPane(w)
	}
	return w.boardPane
}

func newStoryboardPane(w *MainWindow) *storyboardPane {
	p := &storyboardPane{w: w, sel: -1}
	p.head = widget.NewLabel("")
	p.head.Truncation = fyne.TextTruncateEllipsis
	p.filter = widget.NewEntry()
	p.filter.SetPlaceHolder(T("Filter frames…"))
	fyne.SetAccessibleLabel(p.filter, T("Filter storyboard frames"))
	p.filter.OnChanged = func(string) { p.refilter() }

	p.grid = widget.NewGridWrap(
		func() int { return len(p.shown) },
		func() fyne.CanvasObject { return p.card() },
		func(id widget.GridWrapItemID, o fyne.CanvasObject) { p.fillCard(o, id) },
	)
	fyne.SetAccessibleLabel(p.grid, T("Storyboard frames"))
	p.grid.OnSelected = func(id widget.GridWrapItemID) { p.pick(id, true) }

	p.list = widget.NewList(
		func() int { return len(p.shown) },
		func() fyne.CanvasObject { return p.row() },
		func(id widget.ListItemID, o fyne.CanvasObject) { p.fillRow(o, id) },
	)
	fyne.SetAccessibleLabel(p.list, T("Storyboard timeline"))
	p.list.OnSelected = func(id widget.ListItemID) { p.pick(id, true) }

	p.detail = container.NewStack()
	p.body = container.NewStack(p.grid)
	names := []string{T("Grid"), T("Timeline"), T("Detail")}
	var modeBtns []fyne.CanvasObject
	for i, name := range names {
		m := boardMode(i)
		b := widget.NewButton(name, func() { p.setMode(m) })
		p.modes[i] = b
		modeBtns = append(modeBtns, b)
	}
	top := container.NewVBox(
		border(nil, nil, nil, nil, p.head),
		p.filter,
		container.NewGridWithColumns(3, modeBtns...),
	)
	p.box = border(top, nil, nil, nil, p.body)
	p.setMode(boardModeGrid)
	return p
}

// card is a grid cell: thumbnail over name and time. Its MinSize is
// the cell's: one column in the sidebar, many in the middle.
func (p *storyboardPane) card() fyne.CanvasObject {
	img := canvas.NewImageFromImage(nil)
	img.FillMode = canvas.ImageFillContain
	img.ScaleMode = canvas.ImageScaleSmooth
	img.SetMinSize(fyne.NewSize(168, 94))
	name := widget.NewLabel("")
	name.Truncation = fyne.TextTruncateEllipsis
	name.TextStyle = fyne.TextStyle{Bold: true}
	meta := widget.NewLabel("")
	meta.Truncation = fyne.TextTruncateEllipsis
	meta.SizeName = theme.SizeNameCaptionText
	meta.Importance = widget.LowImportance
	return container.NewPadded(container.NewVBox(img, name, meta))
}

func (p *storyboardPane) fillCard(o fyne.CanvasObject, id int) {
	it, ok := p.item(id)
	if !ok {
		return
	}
	box := o.(*fyne.Container).Objects[0].(*fyne.Container)
	img := box.Objects[0].(*canvas.Image)
	// lazy: only a shown cell asks for its thumbnail
	if thumb := p.w.pictures().Thumbnail(it.src, 336, 189); thumb != nil {
		img.Image = thumb
	} else {
		img.Image = nil
	}
	img.Refresh()
	fyne.SetAccessibleLabel(img, T("Storyboard frame %s", it.frame.board.File))
	box.Objects[1].(*widget.Label).SetText(fmt.Sprintf("%d · %s", p.shown[id]+1, path.Base(it.frame.board.File)))
	box.Objects[2].(*widget.Label).SetText(p.meta(it))
}

// row is a timeline row: time, thumbnail, scene/context, duration bar.
func (p *storyboardPane) row() fyne.CanvasObject {
	at := widget.NewLabel("")
	at.TextStyle = fyne.TextStyle{Monospace: true}
	img := canvas.NewImageFromImage(nil)
	img.FillMode = canvas.ImageFillContain
	img.ScaleMode = canvas.ImageScaleSmooth
	img.SetMinSize(fyne.NewSize(84, 47))
	title := widget.NewLabel("")
	title.Truncation = fyne.TextTruncateEllipsis
	title.TextStyle = fyne.TextStyle{Bold: true}
	ctx := widget.NewLabel("")
	ctx.Truncation = fyne.TextTruncateEllipsis
	ctx.SizeName = theme.SizeNameCaptionText
	ctx.Importance = widget.LowImportance
	bar := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	bar.SetMinSize(fyne.NewSize(8, 6))
	left := container.New(fixedWidth(96), container.NewVBox(at, img))
	return container.NewPadded(border(nil, nil, left, nil,
		container.NewVBox(title, ctx, container.NewHBox(bar))))
}

func (p *storyboardPane) fillRow(o fyne.CanvasObject, id int) {
	it, ok := p.item(id)
	if !ok {
		return
	}
	outer := o.(*fyne.Container).Objects[0].(*fyne.Container) // border: centre, left
	left := outer.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container)
	left.Objects[0].(*widget.Label).SetText(boardClock(it.at))
	img := left.Objects[1].(*canvas.Image)
	if thumb := p.w.pictures().Thumbnail(it.src, 168, 94); thumb != nil {
		img.Image = thumb
	} else {
		img.Image = nil
	}
	img.Refresh()
	fyne.SetAccessibleLabel(img, T("Storyboard frame %s", it.frame.board.File))
	title := it.scene
	if title == "" {
		title = path.Base(it.frame.board.File)
	}
	box := outer.Objects[0].(*fyne.Container)
	box.Objects[0].(*widget.Label).SetText(fmt.Sprintf("%d · %s", p.shown[id]+1, title))
	box.Objects[1].(*widget.Label).SetText(it.context)
	barBox := box.Objects[2].(*fyne.Container)
	bar := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	barBox.Objects = []fyne.CanvasObject{container.New(fixedWidth(min(16+float32(it.secs)*24, 260)), bar)}
	barBox.Refresh()
}

// meta is a frame's card line: at · duration (· scene).
func (p *storyboardPane) meta(it boardItem) string {
	s := fmt.Sprintf("%s · %.1fs", boardClock(it.at), it.secs)
	if !it.timed {
		s += "?"
	}
	if it.frame.board.Continued {
		s += " ↻"
	}
	if it.scene != "" {
		s += " · " + it.scene
	}
	return s
}

func (p *storyboardPane) item(id int) (boardItem, bool) {
	if id < 0 || id >= len(p.shown) {
		return boardItem{}, false
	}
	return p.items[p.shown[id]], true
}

// update recollects the frames from the script's text.
func (p *storyboardPane) update(text string) {
	p.items = collectBoardItems(text, p.w.sceneStarts(), p.w.frameFileSecs)
	p.refilter()
}

// edited is the dock's edited: recollect once typing pauses, as the
// characters pane does (collecting on every keystroke over a whole
// script is the typing's, not the pane's).
func (p *storyboardPane) edited() {
	p.w.debounce(&p.timer, followPause, func() {
		if p.w.paneInSight("storyboard") {
			p.update(p.w.textEditor.Text())
		}
	})
}

// refilter applies the filter, keeping the selection on its frame.
func (p *storyboardPane) refilter() {
	keep := -1
	if it, ok := p.item(p.sel); ok {
		keep = it.frame.start
	}
	p.shown = p.shown[:0]
	for i, it := range p.items {
		if boardMatches(it, p.filter.Text) {
			p.shown = append(p.shown, i)
		}
	}
	p.sel = -1
	for i, idx := range p.shown {
		if p.items[idx].frame.start == keep {
			p.sel = i
		}
	}
	if p.sel < 0 && len(p.shown) > 0 {
		p.sel = 0
	}
	untimed := 0
	for _, it := range p.items {
		if !it.timed {
			untimed++
		}
	}
	head := T("%d frames · %s", len(p.items), boardClock(boardTotal(p.items)))
	if len(p.shown) != len(p.items) {
		head += T(" · %d shown", len(p.shown))
	}
	if untimed > 0 {
		head += T(" · %d untimed count %.0fs", untimed, otioDefaultSecs)
	}
	if len(p.items) == 0 {
		head = T("No storyboard frames yet: Insert › Storyboard Frame…")
	}
	p.head.SetText(head)
	p.grid.Refresh()
	p.list.Refresh()
	if p.mode == boardModeDetail {
		p.showDetail()
	}
}

// setMode shows grid, timeline or detail.
func (p *storyboardPane) setMode(m boardMode) {
	p.mode = m
	for i, b := range p.modes {
		if boardMode(i) == m {
			b.Importance = widget.HighImportance
		} else {
			b.Importance = widget.MediumImportance
		}
		b.Refresh()
	}
	switch m {
	case boardModeTimeline:
		p.body.Objects = []fyne.CanvasObject{p.list}
		if p.sel > 0 {
			p.list.ScrollTo(p.sel)
		}
	case boardModeDetail:
		p.showDetail()
		p.body.Objects = []fyne.CanvasObject{p.detail}
	default:
		p.body.Objects = []fyne.CanvasObject{p.grid}
		if p.sel > 0 {
			p.grid.ScrollTo(p.sel)
		}
	}
	p.body.Refresh()
}

// pick selects shown id; toDetail opens it large (a tap).
func (p *storyboardPane) pick(id int, toDetail bool) {
	if id < 0 || id >= len(p.shown) {
		return
	}
	p.sel = id
	// unselect in both lists: returning from Detail, the same card or
	// row must tap again (a still-selected item fires no OnSelected)
	p.grid.UnselectAll()
	p.list.UnselectAll()
	if toDetail {
		p.setMode(boardModeDetail)
	}
}

// step moves the selection by d in detail, wrapping.
func (p *storyboardPane) step(d int) {
	if len(p.shown) == 0 {
		return
	}
	p.sel = ((p.sel+d)%len(p.shown) + len(p.shown)) % len(p.shown)
	p.showDetail()
}

// showDetail is the selected frame large, with its place and ways on.
func (p *storyboardPane) showDetail() {
	it, ok := p.item(p.sel)
	if !ok {
		p.detail.Objects = []fyne.CanvasObject{widget.NewLabel(T("No frame selected"))}
		p.detail.Refresh()
		return
	}
	var pic fyne.CanvasObject
	if picObj := p.w.pictures().Load(it.src); picObj.OK() {
		img := canvas.NewImageFromImage(picObj.Image)
		img.FillMode = canvas.ImageFillContain
		img.ScaleMode = canvas.ImageScaleSmooth
		fyne.SetAccessibleLabel(img, T("Storyboard frame %s", it.frame.board.File))
		pic = img
	} else {
		pic = picturePlaceholder(it.frame.board.File, it.src, picObj.Err)
	}
	about := fmt.Sprintf("%d/%d · %s · %s", p.shown[p.sel]+1, len(p.items),
		it.frame.board.File, p.meta(it))
	if it.context != "" {
		about += "\n" + it.context
	}
	prev := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() { p.step(-1) })
	fyne.SetAccessibleLabel(prev, T("Previous frame"))
	next := widget.NewButtonWithIcon("", theme.NavigateNextIcon(), func() { p.step(1) })
	fyne.SetAccessibleLabel(next, T("Next frame"))
	toLine := widget.NewButton(T("Go to Line"), func() { p.w.goToScript(it.line) })
	edit := widget.NewButton(T("Edit Note"), func() {
		p.w.goToScript(it.line)
		p.w.textEditor.SetCursorOffset(it.frame.start + 2)
		p.w.focusMain()
	})
	large := widget.NewButton(T("Large"), func() {
		p.w.showFrame(it.frame.board, it.src, it.frame.start)
	})
	buttons := container.NewHBox(prev, next, toLine, edit, large)
	p.detail.Objects = []fyne.CanvasObject{
		border(nil, container.NewVBox(wrappedLabel(about), buttons), nil, nil, pic),
	}
	p.detail.Refresh()
}
