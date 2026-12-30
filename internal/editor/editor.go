// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

// Package editor is Accolade's own script editor: a text model (buffer)
// wrapped into rows (wrap) and drawn in a Fyne TextGrid, so selection,
// highlights and single-step undo are under Accolade's control. See
// docs/EDITOR_WIDGET.md; this is step 3 (display and keyboard).
package editor

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/LaPingvino/lexington/fountain"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor/cluster"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
	"github.com/LaPingvino/accolade/internal/editor/wrap"
	"github.com/LaPingvino/inquire/direction"
	isyntax "github.com/LaPingvino/inquire/syntax"
	"github.com/LaPingvino/lexington/syntax"
)

// ScriptEditor edits a screenplay in a monospace grid.
type ScriptEditor struct {
	widget.BaseWidget

	// layoutMu serialises relayout: a background redraw (the lazy
	// spell scan's, spell_lazy.go) can land while the UI relayouts
	// an edit — under Fyne's test driver uiDo runs on the calling
	// goroutine — and interleaved relayouts drew rows from one
	// layout with the other's ghost/cursor state (index panic).
	layoutMu sync.Mutex

	found [3]uint64 // the match SelectFound selected: start, end, the text's revision

	// OnChanged is called with the text after every edit.
	OnChanged func(text string)
	// OnEnter, when set, handles Enter instead of inserting a line break
	// (Accolade formats the completed line); it reports whether it did.
	OnEnter func() bool
	// OnRune, when set, handles a typed character instead of inserting it
	// (Accolade closes brackets); it reports whether it did.
	OnRune func(r rune) bool
	// OnTab, when set, handles Tab instead of indenting (Accolade
	// completes names); it reports whether it did.
	OnTab func() bool
	// OnKey, when set, sees every key first (a vim mode: Escape); it
	// reports whether it handled the key.
	OnKey func(k *fyne.KeyEvent) bool
	// OnKeyUp, if set, sees each key let go (Alt alone: the ribbon's key
	// tips); OnFocusLost the keyboard going elsewhere
	OnKeyUp     func(k *fyne.KeyEvent)
	OnKeyDown   func(k *fyne.KeyEvent) // every key pressed, modifiers too (the key log)
	OnFocusLost func()
	// OnTaggedStep, when set, is asked before a tagged step (TagLastStep)
	// is undone (redo false) or redone, by any way in (a menu, Ctrl+Z,
	// vim's u): it does what the step means beyond its text (Accolade's
	// Issue: the drafts store), or reports false to keep it, the text
	// untouched.
	OnTaggedStep func(tag any, redo bool) bool
	// OnShortcut, when set, sees shortcuts first (vim's Ctrl+R); it
	// reports whether it handled the shortcut.
	OnShortcut func(s fyne.Shortcut) bool
	// SceneStarts are what scene headings start with in the script's
	// language, for the colours (nil: English)
	SceneStarts []string
	// Dialect is the script's language's rules as Lexington reads them
	// (its heading patterns, cue and transition rules): nil reads by
	// SceneStarts as English Fountain.
	Dialect *fountain.Dialect
	casts   *fountain.CastCache // Dialect's, the text's cast kept between keys
	// cueHold is a cue's line, plus one, whose name is being typed again
	// (vim's cic): while the cursor is on it and it holds no more than an
	// extension, it stays a cue (HoldCue); 0 none
	cueHold int
	// LanguageRTL is the script's language's direction (Lexington's
	// [Directions]): a line with no direction mark and no strong letter
	// reads right to left, laid out mirrored. Every other line follows its
	// own letters.
	LanguageRTL bool
	// Format, when set, lays out each line as its element (its column,
	// width and alignment), instead of by its leading spaces.
	Format func(isyntax.Kind) wrap.Format
	// Arrange, when set with Format, changes the lines' formats by the
	// lines around them, as the page prints them (wrap's arrange.go: a
	// line on the row of the one before it, an AV script's sound beside
	// its shot): kinds are the lines', formats theirs by Format, to change
	// in place. A line read right to left is never arranged.
	Arrange func(lines []string, kinds []isyntax.Kind, formats []wrap.Format, rtl []bool)
	// ElementStyle, when set, is a style the format gives an element on
	// top of the editor's own (a TV series' centred act titles bold and
	// underlined, as they print)
	ElementStyle func(isyntax.Kind) fyne.TextStyle
	// Folds are the line ranges hidden (nil: none): the lines under a
	// folded heading, or a block folded to one line. A fold the cursor
	// gets into opens: its heading's line goes to OnUnfold.
	Folds    func() []Fold
	OnUnfold func(heading int)
	// Hidden, when set, are lines kept out of sight that do not open as a
	// fold does, ranges [from, to) in order (Accolade's Open Alone: all
	// but the part open; a hidden title page). Asked at each layout. The
	// cursor never rests on one (hidden.go): a step into one goes on to
	// the next line shown that way; taken further into one (a search, Go
	// to Line, Undo), OnHidden is told its line first, and may show it
	// (true: Hidden is asked again). Select All selects what is shown,
	// and a line break at its edge is not deleted.
	Hidden   func() [][2]int
	OnHidden func(line int) bool
	// OnPageEdge, when set, is told of Page Down on the last row shown
	// (dir 1) and Page Up on the first (-1), with no selection being
	// made: true if it took the key (Open Alone goes on to the next part
	// or the one before).
	OnPageEdge func(dir int) bool
	// FoldLabel is what a folded block's line shows instead of its text
	// (Fold.Block), asked only for the rows drawn.
	FoldLabel func(heading int) string
	// Chips, when set, are stretches of the text drawn as a short label
	// (Accolade's source links: "↗ source"), sorted and apart, unless the
	// cursor is inside one (Start < cursor < End): that one is drawn as
	// its text. Asked at each layout, with the editor's text: the same
	// slice back for the same text (a new one re-lays the text out). A
	// screenplay's only: not for Markdown, nor on a line read right to left.
	Chips func(text string) []Chip
	// OnChipPressed is told of a right click or a long press on a chip,
	// with its cell's place and size in the editor (to show its Tip).
	OnChipPressed func(c Chip, at fyne.Position, cell fyne.Size)
	// OnChipTapped is told of a tap on a chip with an Image or Tap (one
	// without is tapped into: its text shown).
	OnChipTapped func(c Chip, at fyne.Position, cell fyne.Size)
	// Headings, when set, are the lines that can fold: a gutter column
	// shows ▾ on them (▸ folded), and a tap there goes to OnFoldTapped.
	Headings     func() map[int]bool
	OnFoldTapped func(line int)
	// Marks, when set, are the lines with a mark in a colour of their
	// own: a bar beside them in the fold marks' column (production's
	// revision colours). Read at each layout, as Headings.
	Marks func() map[int]color.Color
	// Inks, when set, are words drawn in a colour of their own and
	// underlined (production's breakdown tags), by line: each a range of
	// the line's columns (runes). Read at each layout, as Marks.
	Inks func() map[int][]Ink
	// Tags, when set, are labels drawn faintly after a line's text (a
	// guess beside a scene heading: "↗ link?"), by line. Not text: the
	// cursor never goes into one and nothing of it is in the buffer; a
	// tap (or a right click, a long press) on it goes to OnTagTapped, with
	// its first cell's place and size. Read at each layout, as Marks. A
	// tag that does not fit after the line's last row is not drawn.
	Tags        func() map[int]Tag
	OnTagTapped func(line int, t Tag, at fyne.Position, cell fyne.Size)
	// Ghost is a suggestion drawn dimmed after the cursor (ghost.go):
	// not text, never in the buffer. Set it with SetGhost, or set it
	// and Refresh; "" is none. A headless editor hands it to its front
	// end in View.
	Ghost string
	// OnSecondaryTapped, when set, is told of a right click (a long press
	// on a touch screen) at a position on the canvas: the cursor is put
	// there first, unless it is in the selection.
	OnSecondaryTapped func(at fyne.Position)
	// OnShiftTab handles Shift+Tab, and reports whether it did.
	OnShiftTab func() bool
	// typewriter keeps the cursor's line in the middle of the view as it
	// moves (NewScroll, NewPageScroll): typewriter scrolling; SetTypewriter.
	typewriter bool
	// onTypewriter lays the page out again when it is switched (NewPageScroll)
	onTypewriter func()
	// PageColumns, when set, is the page's width (NewPageScroll's columns).
	PageColumns int
	// OnCursorChanged is called when the cursor or selection moves.
	OnCursorChanged func()
	// OnHover, when set, is told of the character under the pointer as it
	// moves over the text: its offset (-1: none, or the pointer gone), and
	// its cell's place and size in the editor.
	OnHover func(offset int, at fyne.Position, cell fyne.Size)
	// AccessibleName is what screen readers call the editor ("Script").
	AccessibleName string
	// OnPeer, when set, is told of the pointer over a co-writer's bar in
	// the gutter, or a tap on it (peers.go): their names, and its cell's
	// place and size; names "" when the pointer left it.
	OnPeer func(names string, at fyne.Position, cell fyne.Size)

	peers     []Peer // the co-writers shown (SetPeers), their places buffer marks
	peerShown bool   // OnPeer was told of a bar under the pointer

	buf     *buffer.Buffer
	layout  wrap.Layout
	rtl     []bool // per line: it reads right to left (drawn mirrored)
	grid    *runGrid
	columns int
	focused bool
	shift   bool
	// preferred column for moving up and down
	goalCol int
	// dragging: selecting from dragFrom
	dragging bool
	dragFrom int

	// highlights are ranges shown with a highlight background (search
	// matches); [start, end) rune offsets
	highlights [][2]int
	// flash is a range shown lit for a moment (a scene gone to from the
	// source pane: SetFlash); [start, end) rune offsets, empty for none
	flash [2]int
	// Syntax colours the text by Fountain element
	Syntax bool
	// Markdown: the text is Markdown, coloured as such and wrapped as
	// prose (Format is not used)
	Markdown bool
	// ReadOnly: the text is to read and select, not to change: typing,
	// deleting, pasting, cutting and undoing do nothing (Enter and Tab
	// still go to OnEnter and OnTab); the cursor moves and selects as ever
	ReadOnly bool
	// lit and soft are ranges lit in the primary colour, soft fainter (SetLit)
	lit, soft [][2]int
	// lineNumbers shows each line's number in a gutter (SetLineNumbers)
	lineNumbers bool

	// onCursorMoved is told where the cursor is (see NewScroll)
	onCursorMoved func(cursor fyne.Position, height float32)

	// In a scroll (NewScroll) the grid holds only the rows in view, and
	// some around them: a whole long script's rows took seconds to lay
	// out at every resize and keystroke. viewTop and viewHeight are the
	// part of the editor in view; gridFirst is the grid's first row.
	viewed              bool
	onView              func() // the view again (after a resize)
	viewTop, viewHeight float32
	gridFirst, gridEnd  int
	draw                drawing                             // what relayout found, to draw rows with
	foldAt              map[int]bool                        // the folded headings' lines
	blockAt             map[int]bool                        // those of blocks, drawn as their labels
	foldRoom            []wrap.Row                          // room for the rows the folds leave
	hidden              [][2]int                            // the lines out of sight (Hidden), as asked last
	shownLine           int                                 // the cursor's line when last laid out, shown
	shownRev            uint64                              // the text's revision then
	headings            map[int]bool                        // the lines that can fold (Headings)
	marks               map[int]*widget.CustomTextGridStyle // the lines' marks (Marks), as drawn
	inks                map[int][]Ink                       // the lines' inked words (Inks)
	tags                map[int]Tag                         // the lines' tags (Tags)
	chips               []Chip                              // the text's (Chips), as asked last
	laid                laidOut                             // the last layout, for its key
	// offstage: out of sight (SetOffstage); stale: changed since laid out
	offstage, stale bool
	// headless: no Fyne app behind it (NewHeadless): laid out, never
	// drawn; pageSize is its page's rows (SetPageRows)
	headless bool
	pageSize int
}

// Chip is a stretch of the text, [Start, End) in runes, drawn as Label
// (Chips); Tip is the caller's (what a hover shows).
type Chip struct {
	Start, End int
	Label, Tip string
	Warn       bool // drawn in the warning colour (a link that cannot find its passage alone)
	// Image, when set, is drawn over the label's first ImageCols cells
	// (spaces in Label), its shape kept, a row high: a storyboard frame's
	// thumbnail. A tap on such a chip goes to OnChipTapped.
	Image     image.Image
	ImageCols int
	// Tap sends a tap on the chip to OnChipTapped, as an Image's does
	// (an included file's, shown).
	Tap bool
}

// Tag is a label after a line (Tags); Short is drawn instead where Label
// has no room (a phone's long heading); Tip is the caller's.
type Tag struct {
	Label, Short, Tip string
}

// Fold is a fold of lines: those in [From, To) hidden under the
// heading, line From-1. A Block's heading is its first line: the cursor
// on it is inside the fold too (it opens), and while folded the line is
// drawn as FoldLabel's summary, one row, instead of its text.
type Fold struct {
	From, To int
	Block    bool
}

// Ink is words of a line drawn in Color and underlined: the line's
// columns [Start, End), in runes.
type Ink struct {
	Start, End int
	Color      color.Color
}

// drawing is what rows are drawn with: the text, its kinds and styles.
type drawing struct {
	text                                     []rune
	kinds                                    []isyntax.Kind
	inline                                   map[int][]isyntax.Span // Markdown's emphasis, by line
	lineStart                                []int                  // each line's first offset
	th                                       fyne.Theme
	v                                        fyne.ThemeVariant
	selected, cursor, highlight, number      *widget.CustomTextGridStyle
	fold                                     *widget.CustomTextGridStyle // the fold marks and a folded block's summary
	chip, chipWarn                           *widget.CustomTextGridStyle // a chip's label; a warning chip's
	flash, soft                              color.Color
	selStart, selEnd, curRow, curCol, gutter int
	ghostSegs                                []string      // the ghost wrapped (ghost.go): first segment on curRow, rest extra display rows
	others                                   []buffer.Span // more selections
	otherCursors                             map[int][]int // their cursors' columns by row
	peers                                    peerDrawing   // the co-writers' bars and selections (peers.go)
}

// viewMargin is how many rows beyond the view the grid holds, so that
// scrolling a little needs no redrawing.
const viewMargin = 60

// New creates an editor holding text.
func New(text string) *ScriptEditor {
	e := &ScriptEditor{buf: buffer.New(text), columns: 80, goalCol: -1}
	e.grid = newRunGrid(e)
	e.ExtendBaseWidget(e)
	e.relayout()
	return e
}

// Buffer gives access to the text model (selection, Replace, Group, undo).
func (e *ScriptEditor) Buffer() *buffer.Buffer { return e.buf }

// Text is the edited text.
func (e *ScriptEditor) Text() string { return e.buf.Text() }

// SetText replaces the text and forgets the undo history; OnChanged is
// called, as Fyne's Entry does.
func (e *ScriptEditor) SetText(text string) {
	e.layoutMu.Lock()
	e.buf.SetText(text)
	e.relayoutLocked()
	e.layoutMu.Unlock()
	e.changedCallbacks(true)
}

// SetLineNumbers shows or hides line numbers in a gutter on the left.
func (e *ScriptEditor) SetLineNumbers(on bool) {
	e.lineNumbers = on
	e.relayout()
}

// gutter is the number of columns the line numbers take (0 when hidden):
// the digits of the highest line number and a space.
func (e *ScriptEditor) gutter() int {
	return e.numbersWidth() + e.foldWidth()
}

// GutterWidth is how many columns come before the text: the line numbers
// and the fold marks.
func (e *ScriptEditor) GutterWidth() int { return e.gutter() }

// numbersWidth is the line numbers' part of the gutter.
func (e *ScriptEditor) numbersWidth() int {
	if !e.lineNumbers {
		return 0
	}
	return len(strconv.Itoa(e.buf.LineCount())) + 1
}

// foldWidth is the fold marks' part of the gutter, after the numbers.
func (e *ScriptEditor) foldWidth() int {
	if e.Headings == nil {
		return 0
	}
	return 2
}

// SetHighlights marks ranges of the text, such as all search matches, with
// a highlight background; nil clears them.
func (e *ScriptEditor) SetHighlights(ranges [][2]int) {
	e.highlights = ranges
	e.relayout()
}

// SetLit lights ranges in the primary colour (a source's stretch that a
// scene adapts), and soft ones fainter (what is around them: the act's
// block around the scene's sentence); nil clears them.
func (e *ScriptEditor) SetLit(lit, soft [][2]int) {
	e.lit, e.soft = lit, soft
	e.relayout()
}

// Lit are the ranges SetLit lit, and the soft ones.
func (e *ScriptEditor) Lit() (lit, soft [][2]int) { return e.lit, e.soft }

// Highlights are the ranges SetHighlights marked.
func (e *ScriptEditor) Highlights() [][2]int { return e.highlights }

// SetFlash lights [start, end) (rune offsets) apart from the search's
// highlights, until it is set again (an empty range: none). The caller
// takes it away after a moment.
func (e *ScriptEditor) SetFlash(start, end int) {
	if e.flash == [2]int{start, end} {
		return
	}
	e.flash = [2]int{start, end}
	e.relayout()
}

// Flash is the range SetFlash lights.
func (e *ScriptEditor) Flash() (start, end int) { return e.flash[0], e.flash[1] }

// Edit changes the text through the buffer and reports the change: use
// Buffer().Group inside for one undo step.
func (e *ScriptEditor) Edit(f func(b *buffer.Buffer)) {
	f(e.buf)
	e.changed(true)
}

// Navigate changes the cursor or selection through the buffer.
func (e *ScriptEditor) Navigate(f func(b *buffer.Buffer)) {
	e.layoutMu.Lock()
	f(e.buf)
	e.relayoutLocked()
	e.layoutMu.Unlock()
	e.changedCallbacks(false)
}

// Select selects [start, end) (rune offsets), cursor at end.
func (e *ScriptEditor) Select(start, end int) {
	e.Navigate(func(b *buffer.Buffer) { b.Select(start, end) })
}

// SelectFound selects a search's match, and remembers it was a search's
// (FoundSelected): vim's operators act on a selection, but not on one a
// search left, where d w after a find means the word.
func (e *ScriptEditor) SelectFound(start, end int) {
	e.Select(start, end)
	b := e.Buffer()
	e.found = [3]uint64{uint64(start), uint64(end), b.Rev()}
}

// FoundSelected reports whether the selection is still the one
// SelectFound made, the text unchanged.
func (e *ScriptEditor) FoundSelected() bool {
	b := e.Buffer()
	s, end := b.Selection()
	return b.HasSelection() && e.found == [3]uint64{uint64(s), uint64(end), b.Rev()}
}

// Replace replaces [start, end) with text as one undo step.
func (e *ScriptEditor) Replace(start, end int, text string) {
	e.Edit(func(b *buffer.Buffer) { b.Replace(start, end, text) })
}

// GridRow is what the editor shows in a visual row (for tests and
// inspection).
func (e *ScriptEditor) GridRow(row int) widget.TextGridRow {
	e.fresh()
	if row < 0 || row >= e.displayRows() {
		return widget.TextGridRow{}
	}
	if layoutRow, seg := e.displayRow(row); seg > 0 {
		cells, _, _, _ := e.ghostRowCells(seg)
		return cells
	} else {
		return e.row(layoutRow)
	}
}

// SelectedText is the selected text.
func (e *ScriptEditor) SelectedText() string { return e.buf.SelectedText() }

// CursorOffset is the cursor's rune offset.
func (e *ScriptEditor) CursorOffset() int { return e.buf.Cursor() }

// SetCursorOffset moves the cursor, dropping the selection.
func (e *ScriptEditor) SetCursorOffset(off int) {
	e.Navigate(func(b *buffer.Buffer) { b.SetCursor(off, false) })
}

// Undo undoes the last edit step.
func (e *ScriptEditor) Undo() {
	if t := e.buf.UndoTag(); t != nil && e.OnTaggedStep != nil && !e.OnTaggedStep(t, false) {
		return
	}
	rev := e.buf.Rev()
	if e.buf.Undo() {
		e.changed(e.buf.Rev() != rev) // a marked step (MarkStep): no edit
	}
}

// Redo redoes the last undone step.
func (e *ScriptEditor) Redo() {
	if t := e.buf.RedoTag(); t != nil && e.OnTaggedStep != nil && !e.OnTaggedStep(t, true) {
		return
	}
	rev := e.buf.Rev()
	if e.buf.Redo() {
		e.changed(e.buf.Rev() != rev)
	}
}

// UndoSteps is how many steps there are to undo: a mark for
// JoinStepsSince.
func (e *ScriptEditor) UndoSteps() int { return e.buf.Steps() }

// JoinStepsSince makes the steps after mark n one undo step (buffer's
// JoinSince).
func (e *ScriptEditor) JoinStepsSince(n int) bool { return e.buf.JoinSince(n) }

// TagLastStep tags the last undo step: OnTaggedStep is asked before it is
// undone or redone.
func (e *ScriptEditor) TagLastStep(tag any) bool { return e.buf.Tag(tag) }

// MarkStep makes an undo step of no edit, tagged (buffer's Mark): its
// undo and redo change no text, OnTaggedStep is asked as for any.
func (e *ScriptEditor) MarkStep(tag any) { e.buf.Mark(tag) }

// UndoTag and RedoTag are the tags of the steps Undo and Redo would take.
func (e *ScriptEditor) UndoTag() any { return e.buf.UndoTag() }
func (e *ScriptEditor) RedoTag() any { return e.buf.RedoTag() }

// Columns is the number of columns the text is wrapped to.
func (e *ScriptEditor) Columns() int { return e.columns }

// SetOffstage takes the editor out of sight (its document's tab behind
// another: Accolade's middle tabs) or back. Out of sight, an
// edit does not wrap and colour the whole text again: that waits until
// the layout is asked for (a cursor's place, a row, a key's motion) or the
// editor is back in sight, laid out once then. Its text, undo history and
// callbacks go on as always.
func (e *ScriptEditor) SetOffstage(off bool) {
	if e.offstage == off {
		return
	}
	e.offstage = off
	if !off && e.stale {
		e.relayout()
		if e.onCursorMoved != nil {
			e.onCursorMoved(e.CursorPosition(), e.cellHeight())
		}
	}
}

// Offstage reports whether the editor is out of sight (SetOffstage).
func (e *ScriptEditor) Offstage() bool { return e.offstage }

// fresh lays the editor out if it changed out of sight: what reads the
// layout reads the text as it is.
func (e *ScriptEditor) fresh() {
	if e.stale {
		off := e.offstage
		e.offstage = false
		e.relayout()
		e.offstage = off
	}
}

// CreateRenderer draws the grid, where its rows are.
func (e *ScriptEditor) CreateRenderer() fyne.WidgetRenderer {
	return &editorRenderer{e: e}
}

type editorRenderer struct{ e *ScriptEditor }

func (r *editorRenderer) Layout(size fyne.Size) {
	h := r.e.cellHeight()
	r.e.grid.Move(fyne.NewPos(0, float32(r.e.gridFirst)*h))
	r.e.grid.Resize(fyne.NewSize(size.Width, float32(r.e.gridEnd-r.e.gridFirst)*h))
}
func (r *editorRenderer) MinSize() fyne.Size           { return r.e.MinSize() }
func (r *editorRenderer) Refresh()                     { r.Layout(r.e.Size()); r.e.grid.Refresh() }
func (r *editorRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.e.grid} }
func (r *editorRenderer) Destroy()                     {}

// setView tells the editor which part of it is in view (in a scroll);
// the grid is redrawn when the view leaves the rows it holds.
func (e *ScriptEditor) setView(top, height float32) {
	e.viewed, e.viewTop, e.viewHeight = true, top, max(height, 1)
	first, end := e.viewRows()
	if first < e.gridFirst || end > e.gridEnd || e.gridEnd-e.gridFirst > end-first+4*viewMargin {
		e.drawRows()
	}
}

// viewRows are the rows in view (all of them without a view).
func (e *ScriptEditor) viewRows() (first, end int) {
	e.fresh()
	n := e.displayRows()
	if !e.viewed {
		return 0, n
	}
	h := e.cellHeight()
	first = min(max(int(e.viewTop/h), 0), n)
	end = min(max(int((e.viewTop+e.viewHeight)/h)+1, first), n)
	return first, end
}

// Resize re-wraps the text to the new width.
func (e *ScriptEditor) Resize(size fyne.Size) {
	e.BaseWidget.Resize(size)
	if cols := int(size.Width / e.cellWidth()); cols > 0 && cols != e.columns {
		e.columns = cols
		e.relayout()
	}
}

// MinSize is a few columns wide and as tall as the wrapped text.
func (e *ScriptEditor) MinSize() fyne.Size {
	e.fresh()
	return fyne.NewSize(e.cellWidth()*10, e.cellHeight()*float32(e.displayRows()))
}

func (e *ScriptEditor) cellSize() fyne.Size {
	// in the font the grid draws in (the editor's theme's: MeasureText
	// measures the app theme's, which is not the editor's font)
	th, style := e.Theme(), fyne.TextStyle{Monospace: true}
	size, _ := fyne.CurrentApp().Driver().RenderedTextSize("M", th.Size(theme.SizeNameText), style, th.Font(style))
	// the width as the font has it: a run of text is that wide a character
	return fyne.NewSize(size.Width, float32(math.Round(float64(size.Height))))
}

func (e *ScriptEditor) cellWidth() float32  { return max(e.cellSize().Width, 1) }
func (e *ScriptEditor) cellHeight() float32 { return max(e.cellSize().Height, 1) }

// relayout re-wraps the text and redraws the grid.
func (e *ScriptEditor) relayout() {
	e.layoutMu.Lock()
	defer e.layoutMu.Unlock()
	e.relayoutLocked()
}

func (e *ScriptEditor) relayoutLocked() {
	if e.offstage {
		e.stale = true // laid out when asked for, or back in sight
		return
	}
	e.stale = false
	e.keepShown()
	g := e.gutter()
	line := -1 // the kinds depend on the cursor's line only while typing a screenplay
	if e.Format != nil && !e.Markdown {
		line, _ = e.buf.Position(e.buf.Cursor())
	}
	key := layoutKey{rev: e.buf.Rev(), columns: e.columns, gutter: g, page: e.PageColumns, line: line,
		markdown: e.Markdown, syntax: e.Syntax, format: e.Format != nil, rtl: e.LanguageRTL, raw: -1,
		hold: line >= 0 && e.cueHold == line+1}
	e.chips = nil
	if e.Chips != nil && !e.Markdown {
		e.chips = e.Chips(e.buf.Text())
		if len(e.chips) > 0 {
			key.chips, key.nchips = &e.chips[0], len(e.chips)
			key.raw = chipAround(e.chips, e.buf.Cursor())
		}
	}
	if !e.laid.ok || e.laid.key != key {
		e.laid = e.layOut(key)
	}
	text, kinds, inline, lineStart := e.laid.text, e.laid.kinds, e.laid.inline, e.laid.lineStart
	e.rtl, e.layout = e.laid.rtl, e.laid.layout
	e.foldAt = e.fold()
	e.headings = nil
	if e.Headings != nil {
		e.headings = e.Headings()
	}
	e.inks = nil
	if e.Inks != nil {
		e.inks = e.Inks()
	}
	e.tags = nil
	if e.Tags != nil && !e.Markdown {
		e.tags = e.Tags()
	}
	e.marks = nil
	if e.Marks != nil {
		for line, c := range e.Marks() {
			if e.marks == nil {
				e.marks = map[int]*widget.CustomTextGridStyle{}
			}
			e.marks[line] = &widget.CustomTextGridStyle{FGColor: c}
		}
	}

	if e.headless { // a terminal draws it from View (headless.go)
		selStart, selEnd := e.buf.Selection()
		curRow, curCol := e.layout.RowCol(e.buf.Cursor())
		e.draw = drawing{lineStart: lineStart, selStart: selStart, selEnd: selEnd,
			curRow: curRow, curCol: curCol, gutter: g}
		e.draw.ghostSegs = e.ghostSegments(0)
		return
	}
	th := e.Theme()
	v := theme.VariantLight
	if app := fyne.CurrentApp(); app != nil {
		v = app.Settings().ThemeVariant()
	}
	selected := &widget.CustomTextGridStyle{BGColor: th.Color(theme.ColorNameSelection, v)}
	cursor := &widget.CustomTextGridStyle{
		FGColor: th.Color(theme.ColorNameBackground, v),
		BGColor: th.Color(theme.ColorNameForeground, v),
	}
	highlight := &widget.CustomTextGridStyle{BGColor: th.Color(theme.ColorNameHover, v)}
	if c := th.Color(theme.ColorNameWarning, v); c != nil {
		r, g, b, _ := c.RGBA()
		highlight.BGColor = color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: 0x48}
	}
	selStart, selEnd := e.buf.Selection()
	curRow, curCol := e.layout.RowCol(e.buf.Cursor())

	number := &widget.CustomTextGridStyle{FGColor: th.Color(theme.ColorNamePlaceHolder, v)}
	fold := &widget.CustomTextGridStyle{FGColor: Themed(th, ColorNameFold, v, number.FGColor)}
	others := e.buf.Spans()[1:]
	var otherCursors map[int][]int
	for _, o := range others {
		if otherCursors == nil {
			otherCursors = map[int][]int{}
		}
		r, c := e.layout.RowCol(o.Cursor)
		otherCursors[r] = append(otherCursors[r], c)
	}
	fr, fg, fb, _ := th.Color(theme.ColorNamePrimary, v).RGBA()
	flash := color.NRGBA{R: uint8(fr >> 8), G: uint8(fg >> 8), B: uint8(fb >> 8), A: 0x50}
	soft := color.NRGBA{R: uint8(fr >> 8), G: uint8(fg >> 8), B: uint8(fb >> 8), A: 0x1c}
	chip := &widget.CustomTextGridStyle{FGColor: th.Color(theme.ColorNamePrimary, v),
		BGColor: color.NRGBA{R: uint8(fr >> 8), G: uint8(fg >> 8), B: uint8(fb >> 8), A: 0x28}}
	wr, wg, wb, _ := th.Color(theme.ColorNameWarning, v).RGBA()
	chipWarn := &widget.CustomTextGridStyle{FGColor: th.Color(theme.ColorNameWarning, v),
		BGColor: color.NRGBA{R: uint8(wr >> 8), G: uint8(wg >> 8), B: uint8(wb >> 8), A: 0x28}}
	e.draw = drawing{chip: chip, chipWarn: chipWarn, flash: flash, soft: soft, text: text, kinds: kinds, inline: inline, lineStart: lineStart, th: th, v: v, selected: selected, cursor: cursor,
		highlight: highlight, number: number, fold: fold, selStart: selStart, selEnd: selEnd,
		curRow: curRow, curCol: curCol, gutter: g, others: others, otherCursors: otherCursors, peers: e.drawPeers()}
	e.draw.ghostSegs = e.ghostSegments(1) // the last column clear, as a tag's
	e.drawRows()
}

// layoutKey is what a layout was made for: when a cursor move leaves it
// the same, the text is not wrapped and classified again (that took
// tens of milliseconds a move in a long script).
type layoutKey struct {
	rev                      uint64
	columns, gutter, page    int
	line                     int
	markdown, syntax, format bool
	rtl                      bool // LanguageRTL
	hold                     bool // the cursor's line is a cue held (HoldCue)
	// the chips (Chips: their slice) and the one drawn as text (-1: none)
	chips       *Chip
	nchips, raw int
}

// laidOut is the text laid out for a key.
type laidOut struct {
	key       layoutKey
	ok        bool
	text      []rune
	lines     []string // the text's lines
	rtl       []bool
	layout    wrap.Layout
	kinds     []isyntax.Kind
	inline    map[int][]isyntax.Span
	lineStart []int
	chipAt    map[int]int // the chips drawn as labels, by their start: which of key's
}

// TypingKinds are the lines' kinds as the editor has them laid out now
// (syntax.ClassifyTyping at the cursor's line), when it has: ok is false
// for Markdown, without Format, or before the editor laid out this text.
func (e *ScriptEditor) TypingKinds() (kinds []isyntax.Kind, ok bool) {
	k := e.laid.key
	if !e.laid.ok || !k.format || k.markdown || k.rev != e.buf.Rev() {
		return nil, false
	}
	if line, _ := e.buf.Position(e.buf.Cursor()); line != k.line {
		return nil, false
	}
	return e.laid.kinds, true
}

// MarkdownKinds are the lines' kinds as the editor laid out its
// Markdown just now (isyntax.ClassifyMarkdown): ok is false for a
// screenplay, without Syntax, or before it laid out this text.
func (e *ScriptEditor) MarkdownKinds() (kinds []isyntax.Kind, ok bool) {
	k := e.laid.key
	if !e.laid.ok || !k.markdown || !k.syntax || k.rev != e.buf.Rev() {
		return nil, false
	}
	return e.laid.kinds, true
}

// layOut wraps and classifies the text.
func (e *ScriptEditor) layOut(key layoutKey) laidOut {
	l := laidOut{key: key, ok: true, text: e.buf.Runes()}
	text, g := l.text, key.gutter
	lines := strings.Split(e.buf.Text(), "\n")
	l.lines = lines
	// the lines an edit left as they were, before and after it, keep what
	// the last layout found in them (a line's direction, its emphasis)
	was := &e.laid
	then := was.sameLines(lines)
	l.rtl = make([]bool, len(lines))
	for i, ln := range lines {
		if j := then(i); j >= 0 && was.key.rtl == key.rtl {
			l.rtl[i] = was.rtl[j]
			continue
		}
		l.rtl[i] = direction.LineRTL(ln, key.rtl)
	}
	spans := l.chipSpans(e.chips, key.raw, lines)
	var kinds []isyntax.Kind
	if e.Format != nil && !e.Markdown {
		kinds = e.classifyTyping(lines, key.line)
		if key.hold {
			kinds = heldCue(lines, key.line, kinds, e.SceneStarts, e.Dialect)
		}
		formats := make([]wrap.Format, len(kinds))
		page := e.PageColumns
		if page <= 0 {
			page = max(e.columns-g, 1)
		}
		for i, k := range kinds {
			formats[i] = e.Format(k)
		}
		if e.Arrange != nil {
			e.Arrange(lines, kinds, formats, l.rtl)
		}
		for i := range formats {
			if l.rtl[i] {
				formats[i] = mirrored(formats[i], page)
			}
		}
		l.layout = wrap.WrapFormattedSpans(text, max(e.columns-g, 1), formats, spans)
	} else {
		l.layout = wrap.WrapSpans(text, max(e.columns-g, 1), spans)
	}
	switch {
	case e.Markdown && e.Syntax:
		kinds = isyntax.ClassifyMarkdown(lines)
		l.inline, l.lineStart = map[int][]isyntax.Span{}, make([]int, len(lines))
		off := 0
		for i, ln := range lines {
			l.lineStart[i] = off
			off += utf8.RuneCountInString(ln) + 1
			if !inlineKind(kinds[i]) {
				continue
			}
			if j := then(i); j >= 0 && was.inline != nil && inlineKind(was.kinds[j]) {
				if s := was.inline[j]; s != nil {
					l.inline[i] = s
				}
				continue
			}
			if s := isyntax.MarkdownInline(ln); s != nil {
				l.inline[i] = s
			}
		}
	case kinds == nil && e.Syntax:
		kinds = e.classifyTyping(lines, -1)
	}
	if l.lineStart == nil { // where each line starts, for Inks
		l.lineStart = make([]int, len(lines))
		off := 0
		for i, ln := range lines {
			l.lineStart[i] = off
			off += utf8.RuneCountInString(ln) + 1
		}
	}
	l.kinds = kinds
	return l
}

// inlineKind reports whether a Markdown line of kind k is looked at for
// emphasis, code and links (MarkdownInline).
func inlineKind(k isyntax.Kind) bool {
	switch k {
	case isyntax.Action, isyntax.MdHeading, isyntax.MdQuote, isyntax.MdListItem:
		return true
	}
	return false
}

// sameLines maps the lines now to the same lines in l, its layout's: those
// before an edit and those after it, matched from the start and from the
// end. then(i) is line i's index in l, or -1 (changed, or no layout).
func (l *laidOut) sameLines(now []string) (then func(i int) int) {
	old := l.lines
	if !l.ok || old == nil {
		return func(int) int { return -1 }
	}
	n := min(len(old), len(now))
	p := 0
	for p < n && old[p] == now[p] {
		p++
	}
	s := 0
	for s < n-p && old[len(old)-1-s] == now[len(now)-1-s] {
		s++
	}
	return func(i int) int {
		switch {
		case i < p:
			return i
		case i >= len(now)-s:
			return i - len(now) + len(old)
		}
		return -1
	}
}

// chipSpans are the chips drawn as labels (all but raw, and none on a
// line read right to left), as spans to wrap in one piece; chipAt is
// filled in.
func (l *laidOut) chipSpans(chips []Chip, raw int, lines []string) []wrap.Span {
	if len(chips) == 0 {
		return nil
	}
	var spans []wrap.Span
	line, off := 0, 0 // the line chip i is on, and its start
	for i, c := range chips {
		if i == raw || c.End <= c.Start {
			continue
		}
		for line < len(lines)-1 && off+utf8.RuneCountInString(lines[line]) < c.Start {
			off += utf8.RuneCountInString(lines[line]) + 1
			line++
		}
		if line < len(l.rtl) && l.rtl[line] {
			continue
		}
		cols := cluster.Width(c.Label)
		if l.chipAt == nil {
			l.chipAt = map[int]int{}
		}
		l.chipAt[c.Start] = i
		spans = append(spans, wrap.Span{Start: c.Start, End: c.End, Cols: cols})
	}
	return spans
}

// chipAround is the chip the offset is inside (-1: none).
func chipAround(chips []Chip, off int) int {
	i := sort.Search(len(chips), func(i int) bool { return chips[i].End > off })
	if i < len(chips) && chips[i].Start < off && off < chips[i].End {
		return i
	}
	return -1
}

// ChipAt is the chip drawn as its label at offset off, if there is one.
func (e *ScriptEditor) ChipAt(off int) (Chip, bool) {
	e.fresh()
	if s, ok := e.layout.SpanAt(off); ok {
		if i, ok := e.laid.chipAt[s.Start]; ok && i < len(e.chips) {
			return e.chips[i], true
		}
	}
	return Chip{}, false
}

// chipUnder is the chip drawn under a position in the editor, and its
// first cell's place.
func (e *ScriptEditor) chipUnder(p fyne.Position) (Chip, fyne.Position, bool) {
	off, at := e.charAt(p)
	if off < 0 {
		return Chip{}, at, false
	}
	c, ok := e.ChipAt(off)
	return c, at, ok
}

// drawRows puts the rows in view (and viewMargin around them) in the grid.
func (e *ScriptEditor) drawRows() {
	first, end := e.viewRows()
	if e.viewed {
		first, end = max(first-viewMargin, 0), min(end+viewMargin, e.displayRows())
	}
	rows := make([]widget.TextGridRow, end-first)
	order := make([]rowBidi, end-first)
	cols := make([][]cellCol, end-first)
	for i := first; i < end; i++ {
		layoutRow, seg := e.displayRow(i)
		if seg == 0 && (layoutRow < 0 || layoutRow >= len(e.layout.Rows)) {
			continue // a stale view past a shorter layout: a blank row, never a panic
		}
		if seg > 0 {
			row, cc, from, to := e.ghostRowCells(seg)
			rows[i-first], cols[i-first], order[i-first] = row, cc, newRowBidi(row.Cells, from, to, false)
		} else {
			row, cc, from, to := e.rowCells(layoutRow)
			rows[i-first], cols[i-first], order[i-first] = row, cc, newRowBidi(row.Cells, from, to, e.rowRTL(layoutRow))
		}
	}
	e.gridFirst, e.gridEnd = first, end
	e.grid.Rows, e.grid.Bidi, e.grid.Cols = rows, order, cols
	e.BaseWidget.Refresh()
}

// row is the grid row of the wrapped row i.
func (e *ScriptEditor) row(i int) widget.TextGridRow {
	row, _, _, _ := e.rowCells(i)
	return row
}

// rowCells is the grid row of the wrapped row i, the columns its cells
// take, and its text's cells [from, end) (none for a folded block's
// summary).
func (e *ScriptEditor) rowCells(i int) (_ widget.TextGridRow, _ []cellCol, from, end int) {
	d := &e.draw
	kinds, th, v, g := d.kinds, d.th, d.v, d.gutter
	curRow, curCol := d.curRow, d.curCol
	cursor, number, fold := d.cursor, d.number, d.fold
	r := e.layout.Rows[i]
	size := g + r.Indent + r.End - r.Start + 1
	b := rowBuilder{cells: make([]widget.TextGridCell, 0, size), cols: make([]cellCol, 0, size)}
	first := i == 0 || e.layout.Rows[i-1].Line != r.Line // the line's first row
	if n := e.numbersWidth(); n > 0 {
		label := ""
		if first {
			label = strconv.Itoa(r.Line + 1)
		}
		label = fmt.Sprintf("%*s ", n-1, label)
		for _, ch := range label {
			b.plain(ch, number)
		}
	}
	if e.foldWidth() > 0 {
		mark := "  "
		switch {
		case first && e.foldAt[r.Line]:
			mark = "▸ "
		case first && e.headings[r.Line]:
			mark = "▾ "
		}
		for _, ch := range mark {
			b.plain(ch, fold)
		}
		if m := e.marks[r.Line]; m != nil { // the mark's bar, on each of the line's rows
			b.cells[len(b.cells)-1] = widget.TextGridCell{Rune: markBar, Style: m}
		}
	}
	if bar := d.peers.bar[r.Line]; bar != nil && g > 0 { // a co-writer's line: their bar, over a revision mark's
		b.cells[g-1] = widget.TextGridCell{Rune: markBar, Style: bar}
	}
	for c := 0; c < r.Indent; c++ {
		b.plain(' ', nil)
	}
	var lineStyle widget.TextGridStyle
	if r.Line < len(kinds) {
		lineStyle = kindStyle(kinds[r.Line], th, v)
		if e.ElementStyle != nil {
			lineStyle = withTextStyle(lineStyle, e.ElementStyle(kinds[r.Line]), th.Color(theme.ColorNameForeground, v))
		}
	}
	if first && e.blockAt[r.Line] { // a folded block: its summary, quiet
		at := len(b.cells)
		e.labelCells(&b, r, fold)
		return widget.TextGridRow{Cells: b.cells}, b.cols, at, at
	}
	from = len(b.cells)
	for _, sg := range r.Segs() { // the row's own text, then other lines' shown on it (wrap's arrange.go)
		for b.width() < g+sg.Col { // (the row's own starts at its indent)
			b.plain(' ', nil)
		}
		style := lineStyle
		if sg.Line != r.Line && sg.Line < len(kinds) {
			style = kindStyle(kinds[sg.Line], th, v)
			if e.ElementStyle != nil {
				style = withTextStyle(style, e.ElementStyle(kinds[sg.Line]), th.Color(theme.ColorNameForeground, v))
			}
		}
		b.label([]rune(sg.Pre), func(int) widget.TextGridStyle { return style }) // shown, not text: no offset
		e.textCells(&b, sg, style)
		b.label([]rune(sg.Post), func(int) widget.TextGridStyle { return style })
	}
	end = len(b.cells)
	if r.Last && e.foldAt[r.Line] { // a folded heading: what it holds is hidden
		for _, ch := range " …" {
			b.plain(ch, number)
		}
	}
	if _, label, ok := e.tagOf(i); ok && !e.ghostOnRow(i) { // a tag after the line: faint, not text (the ghost text takes its place)
		b.plain(' ', nil)
		b.label([]rune(label), func(int) widget.TextGridStyle { return number })
	}
	e.drawGhost(&b, i) // the suggestion after the cursor, dimmed (ghost.go); the cursor over its first cell
	if e.focused && i == curRow {
		b.setCursor(g+curCol, cursor)
	}
	for _, c := range d.otherCursors[i] {
		if e.focused {
			b.setCursor(g+c, cursor)
		}
	}
	return widget.TextGridRow{Cells: b.cells}, b.cols, from, end
}

// textCells adds the cells of a row's stretch of text r (wrap.Seg) to b,
// in the line's style: chips as their labels, inline emphasis, inks, the
// selection and highlights.
func (e *ScriptEditor) textCells(b *rowBuilder, sg wrap.Seg, lineStyle widget.TextGridStyle) {
	r := sg
	d := &e.draw
	text, th, v := d.text, d.th, d.v
	selStart, selEnd, selected, highlight := d.selStart, d.selEnd, d.selected, d.highlight
	in := func(rs [][2]int, off int) bool {
		for _, h := range rs {
			if off >= h[0] && off < h[1] {
				return true
			}
		}
		return false
	}
	spans := d.inline[r.Line]
	inks := e.inks[r.Line]
	for off := r.Start; off < r.End; off++ {
		if i, ok := e.laid.chipAt[off]; ok && i < len(e.chips) { // a chip: its label
			c := e.chips[i]
			var style widget.TextGridStyle = d.chip
			if c.Warn {
				style = d.chipWarn
			}
			if off >= selStart && off < selEnd {
				style = withBackground(style, selected.BGColor)
			}
			label := []rune(c.Label)
			if c.Image != nil && c.ImageCols > 0 { // the picture over its first cells
				label = slices.Clone(label)
				for k := range min(c.ImageCols, len(label)) {
					label[k] = ' '
				}
			}
			b.label(label, func(k int) widget.TextGridStyle {
				if k < c.ImageCols && c.Image != nil {
					return &pictureCell{TextGridStyle: style, img: c.Image, lead: k == 0}
				}
				return style
			})
			off = min(c.End, r.End) - 1
			continue
		}
		cell := widget.TextGridCell{Rune: text[off], Style: lineStyle}
		for _, s := range spans {
			if at := off - d.lineStart[r.Line]; at >= s.Start && at < s.End {
				cell.Style = inlineStyle(lineStyle, s.Kind, th, v)
			}
		}
		for _, k := range inks {
			if at := off - d.lineStart[r.Line]; at >= k.Start && at < k.End {
				cell.Style = inked(cell.Style, k.Color)
			}
		}
		switch {
		case off >= selStart && off < selEnd, d.inOther(off):
			cell.Style = withBackground(cell.Style, selected.BGColor)
		case in(e.highlights, off):
			cell.Style = withBackground(cell.Style, highlight.BGColor)
		case off >= e.flash[0] && off < e.flash[1], in(e.lit, off):
			cell.Style = withBackground(cell.Style, d.flash)
		case in(e.soft, off):
			cell.Style = withBackground(cell.Style, d.soft)
		case len(d.peers.sels) > 0 && d.peers.peerSelAt(off) != nil: // a co-writer's selection
			cell.Style = withBackground(cell.Style, d.peers.peerSelAt(off))
		}
		// its columns in its cluster (a wide character's two, a
		// Devanagari cluster's sign none); a row starts a cluster
		b.add(cell, e.layout.RuneCols(off), off > r.Start && !cluster.Boundary(text, off))
	}
}

// tagOf is the tag drawn after row i, if one is, and the label drawn:
// on a line's last row, read left to right, not a folded block, with
// room for it (its Short if only that has room).
func (e *ScriptEditor) tagOf(i int) (Tag, string, bool) {
	if i < 0 || i >= len(e.layout.Rows) || len(e.tags) == 0 {
		return Tag{}, "", false
	}
	r := e.layout.Rows[i]
	t, ok := e.tags[r.Line]
	if !ok || !r.Last || e.blockAt[r.Line] || e.rowRTL(i) {
		return Tag{}, "", false
	}
	room := e.columns - 1 - e.tagStart(i) - 1 // the last column clear (a scroll bar over it)
	for _, l := range []string{t.Label, t.Short} {
		if l != "" && cluster.Width(l) <= room {
			return t, l, true
		}
	}
	return Tag{}, "", false
}

// tagStart is the column (the gutter's counted) after row i's text,
// where its tag's space goes.
func (e *ScriptEditor) tagStart(i int) int {
	r := e.layout.Rows[i]
	c := e.gutter() + r.Indent + e.layout.RowWidth(i)
	if e.foldAt[r.Line] {
		c += 2 // " …"
	}
	return c
}

// tagAt is the line whose tag is drawn at p, its tag, and its first
// cell's place.
func (e *ScriptEditor) tagAt(p fyne.Position) (int, Tag, fyne.Position, bool) {
	e.fresh()
	if e.OnTagTapped == nil || p.Y < 0 || len(e.layout.Rows) == 0 {
		return 0, Tag{}, fyne.Position{}, false
	}
	row, col := int(p.Y/e.cellHeight()), int(p.X/e.cellWidth())
	if layoutRow, seg := e.displayRow(row); seg > 0 {
		return 0, Tag{}, fyne.Position{}, false
	} else {
		row = layoutRow
	}
	t, label, ok := e.tagOf(row)
	if !ok {
		return 0, Tag{}, fyne.Position{}, false
	}
	start := e.tagStart(row) + 1
	if col < start || col >= start+cluster.Width(label) {
		return 0, Tag{}, fyne.Position{}, false
	}
	return e.layout.Rows[row].Line, t, fyne.NewPos(float32(start)*e.cellWidth(), float32(e.layoutToDisplay(row))*e.cellHeight()), true
}

// TagRect is where line's tag is drawn in the editor (its first cell's
// place), if it is: for a menu opened on it from the keyboard.
func (e *ScriptEditor) TagRect(line int) (fyne.Position, fyne.Size, bool) {
	e.fresh()
	for i, r := range e.layout.Rows {
		if r.Line != line || !r.Last {
			continue
		}
		if _, _, ok := e.tagOf(i); !ok {
			return fyne.Position{}, fyne.Size{}, false
		}
		return fyne.NewPos(float32(e.tagStart(i)+1)*e.cellWidth(), float32(e.layoutToDisplay(i))*e.cellHeight()), fyne.NewSize(e.cellWidth(), e.cellHeight()), true
	}
	return fyne.Position{}, fyne.Size{}, false
}

// labelCells puts a folded block's row in b after the gutter's cells: its
// label (FoldLabel), cut to the row's width (between clusters).
func (e *ScriptEditor) labelCells(b *rowBuilder, r wrap.Row, style widget.TextGridStyle) {
	label := "…"
	if e.FoldLabel != nil {
		label = e.FoldLabel(r.Line)
	}
	room := max(e.columns-e.draw.gutter-r.Indent-1, 1) // the last column clear (a scroll bar over it)
	if k := e.draw.kinds; e.Format != nil && !e.Markdown && r.Line < len(k) {
		if f := e.Format(k[r.Line]); f.Width > 0 { // the line's element's width (a phone's narrower page)
			room = max(min(room, f.Width), 1)
		}
	}
	runes := []rune(label)
	if len(runes) > 0 {
		ws := cluster.Cells(runes)
		used, n := 0, 0
		for n < len(runes) {
			end, w := cluster.End(runes, n), 0
			for _, c := range ws[n:end] {
				w += c
			}
			if used+w > room {
				break
			}
			used, n = used+w, end
		}
		if n < len(runes) { // its last cluster gives way to "…"
			for n = max(n-1, 0); n > 0 && !cluster.Boundary(runes, n); n-- {
			}
			runes = append(runes[:n:n], '…')
		}
	}
	quiet := &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Italic: true}, FGColor: style.TextColor()}
	for c := 0; c < r.Indent; c++ {
		b.plain(' ', nil)
	}
	b.label(runes, func(int) widget.TextGridStyle { return quiet })
}

// markBar is a marked line's bar (Marks).
const markBar = '┃'

// wideFill is the cell after a wide character, which it is drawn over.
const wideFill = rune(0)

// setCursor shows the cursor at column col (on all of a cluster's cells:
// a wide character's two, a conjunct's), past the row's end in a space.
func (b *rowBuilder) setCursor(col int, cursor widget.TextGridStyle) {
	i := cellAt(b.cols, col)
	for len(b.cells) <= i {
		b.plain(' ', nil)
	}
	for k := i; k < clusterCells(b.cols, i); k++ {
		b.cells[k].Style = cursor
	}
}

// cellAt is the cell shown at column col (cols: the columns each cell
// takes): marks and a cluster's signs take no column of their own.
func cellAt(cols []cellCol, col int) int {
	i, c := 0, 0
	for ; i < len(cols); i++ {
		w := int(cols[i].W)
		if c+w > col && w > 0 {
			return i
		}
		c += w
	}
	return i + (col - c)
}

// fold leaves the folded lines out of the layout (one the cursor is in
// opens) and returns the folded headings' lines.
func (e *ScriptEditor) fold() map[int]bool {
	if e.Folds == nil && len(e.hidden) == 0 {
		return nil
	}
	e.blockAt = nil
	var ranges []Fold
	if e.Folds != nil {
		ranges = e.Folds()
	}
	if len(ranges) == 0 && len(e.hidden) == 0 {
		return nil
	}
	line, _ := e.buf.Position(e.buf.Cursor())
	var shut [][2]int // the cursor's fold opens
	headings := map[int]bool{}
	for _, r := range ranges {
		from := r.From
		if r.Block {
			from-- // the block's first line is in it
		}
		if line >= from && line < r.To {
			if e.OnUnfold != nil {
				e.OnUnfold(r.From - 1)
			}
			continue
		}
		shut = append(shut, [2]int{r.From, r.To})
		headings[r.From-1] = true
		if r.Block {
			if e.blockAt == nil {
				e.blockAt = map[int]bool{}
			}
			e.blockAt[r.From-1] = true
		}
	}
	shut = append(shut, e.hidden...) // out of sight, never open
	if len(shut) == 0 {
		return headings
	}
	hidden := func(l int) bool {
		for _, r := range shut {
			if l >= r[0] && l < r[1] {
				return true
			}
		}
		return false
	}
	// the rows left, in room kept from the last time (a cursor move lays
	// the rows out again: no new room each time)
	all := e.layout.Rows
	rows := e.foldRoom[:0]
	for i, r := range all {
		more := i > 0 && all[i-1].Line == r.Line // a block's line: its first row only
		if hidden(r.Line) || more && e.blockAt[r.Line] {
			continue
		}
		// other lines' stretches on a row shown go with their lines
		// (a speech on its folded cue's row: wrap's arrange.go)
		if slices.ContainsFunc(r.Also, func(s wrap.Seg) bool { return hidden(s.Line) }) {
			var also []wrap.Seg
			for _, s := range r.Also {
				if !hidden(s.Line) {
					also = append(also, s)
				}
			}
			r.Also = also
		}
		rows = append(rows, r)
	}
	e.foldRoom = rows
	e.layout.Rows = rows
	return headings
}

// inOther reports whether off is in one of the other selections.
func (d drawing) inOther(off int) bool {
	for _, o := range d.others {
		if off >= o.Start() && off < o.End() {
			return true
		}
	}
	return false
}

// Refresh redraws the editor with the current theme's colours: Fyne
// refreshes every widget when the theme changes, and the syntax colours
// are baked into the grid's cell styles.
// RedrawMarks draws the rows again with the Marks as they are now (the
// text's layout kept).
func (e *ScriptEditor) RedrawMarks() { e.relayout() }

func (e *ScriptEditor) Refresh() {
	e.laid.ok = false // its settings may have changed (Format, SceneStarts)
	e.relayout()
}

// kindStyle is how a Fountain element is shown (nil for plain action and
// dialogue). Scene headings, the landmarks of a script, are the only
// element in the accent colour; character names are bold; parentheticals,
// transitions, the title page and notes are dimmed.
func kindStyle(k isyntax.Kind, th fyne.Theme, v fyne.ThemeVariant) widget.TextGridStyle {
	fg := th.Color(theme.ColorNameForeground, v)
	heading, note, dim := ElementColors(th, v)
	switch k {
	case syntax.SceneHeading:
		return &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Bold: true}, FGColor: heading}
	case syntax.Character:
		return &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Bold: true}, FGColor: fg}
	case syntax.Parenthetical:
		return &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Italic: true}, FGColor: dim}
	case syntax.Lyrics:
		return &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Italic: true}, FGColor: fg}
	case syntax.Transition, syntax.TitlePage, syntax.PageBreak:
		return &widget.CustomTextGridStyle{FGColor: dim}
	case syntax.Note, syntax.Section, syntax.Synopsis:
		return &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Italic: true}, FGColor: note}
	// Markdown: headings are its landmarks, as scene headings are a script's
	case isyntax.MdHeading:
		return &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Bold: true}, FGColor: heading}
	case isyntax.MdQuote:
		return &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Italic: true}, FGColor: fg}
	case isyntax.MdCode, isyntax.MdCodeFence, isyntax.MdRule, isyntax.MdFrontMatter:
		return &widget.CustomTextGridStyle{FGColor: dim}
	case isyntax.MdComment:
		return &widget.CustomTextGridStyle{TextStyle: fyne.TextStyle{Italic: true}, FGColor: note}
	}
	return nil
}

// inlineStyle is a line's style with Markdown's emphasis on it: bold,
// italic, code dimmed, links in the accent colour, citations in green.
func inlineStyle(line widget.TextGridStyle, k isyntax.InlineKind, th fyne.Theme, v fyne.ThemeVariant) widget.TextGridStyle {
	out := &widget.CustomTextGridStyle{FGColor: th.Color(theme.ColorNameForeground, v)}
	if line != nil {
		out.TextStyle, out.FGColor = line.Style(), line.TextColor()
	}
	switch k {
	case isyntax.Strong:
		out.TextStyle.Bold = true
	case isyntax.Emphasis:
		out.TextStyle.Italic = true
	case isyntax.CodeSpan:
		_, _, out.FGColor = ElementColors(th, v)
	case isyntax.Link:
		out.FGColor = th.Color(theme.ColorNamePrimary, v)
	case isyntax.Cite: // the theme's green, towards the text's colour to be read as text
		out.FGColor = mix(th.Color(theme.ColorNameSuccess, v), th.Color(theme.ColorNameForeground, v), 0.35)
	}
	return out
}

// withTextStyle is a line style with bold, italic and underline added
// as ts has them (fg its colour if it had none).
func withTextStyle(s widget.TextGridStyle, ts fyne.TextStyle, fg color.Color) widget.TextGridStyle {
	if !ts.Bold && !ts.Italic && !ts.Underline {
		return s
	}
	out := &widget.CustomTextGridStyle{FGColor: fg}
	if s != nil {
		out.TextStyle, out.FGColor, out.BGColor = s.Style(), s.TextColor(), s.BackgroundColor()
	}
	out.TextStyle.Bold = out.TextStyle.Bold || ts.Bold
	out.TextStyle.Italic = out.TextStyle.Italic || ts.Italic
	out.TextStyle.Underline = out.TextStyle.Underline || ts.Underline
	return out
}

// mix blends a towards b by the fraction t.
func mix(a, b color.Color, t float64) color.Color {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	f := func(x, y uint32) uint8 { return uint8((float64(x)*(1-t) + float64(y)*t) / 257) }
	return color.NRGBA{R: f(ar, br), G: f(ag, bg), B: f(ab, bb), A: 0xff}
}

// inked is a style in an ink's colour, underlined (the underline is
// drawn in the text's colour).
func inked(s widget.TextGridStyle, c color.Color) widget.TextGridStyle {
	out := &widget.CustomTextGridStyle{FGColor: c}
	if s != nil {
		out.TextStyle, out.BGColor = s.Style(), s.BackgroundColor()
	}
	out.TextStyle.Underline = true
	return out
}

// pictureCell is a cell a picture is drawn over (a chip's thumbnail):
// lead in the first of its run.
type pictureCell struct {
	widget.TextGridStyle
	img  image.Image
	lead bool
}

// withBackground is a line style with a background colour added.
func withBackground(s widget.TextGridStyle, bg color.Color) widget.TextGridStyle {
	out := &widget.CustomTextGridStyle{BGColor: bg}
	if s != nil {
		out.TextStyle, out.FGColor = s.Style(), s.TextColor()
	}
	return out
}

// changed re-lays out after an edit or cursor move.
func (e *ScriptEditor) changed(edited bool) {
	e.relayout()
	e.changedCallbacks(edited)
}

// changedCallbacks tells the owner the cursor/text moved; outside
// layoutMu, so a callback may use the editor again.
func (e *ScriptEditor) changedCallbacks(edited bool) {
	if e.onCursorMoved != nil && !e.offstage {
		e.onCursorMoved(e.CursorPosition(), e.cellHeight())
	}
	if e.OnCursorChanged != nil {
		e.OnCursorChanged()
	}
	if edited && e.OnChanged != nil {
		e.OnChanged(e.buf.Text())
	}
}

// Focus handling: the window's focus can change inside a browser event,
// so the cursor is redrawn after it, not in it.

func (e *ScriptEditor) FocusGained() { e.focused = true; fyne.Do(e.relayout) }
func (e *ScriptEditor) FocusLost() {
	e.focused = false
	e.shift = false
	if e.OnFocusLost != nil {
		e.OnFocusLost()
	}
	fyne.Do(e.relayout)
}

// Tapped focuses the editor and places the cursor at the click (Shift
// extends the selection).
func (e *ScriptEditor) Tapped(ev *fyne.PointEvent) {
	if names, at, ok := e.peerBarAt(ev.Position); ok && e.OnPeer != nil { // whose bar (the focus where it is)
		e.peerShown = true
		e.OnPeer(names, at, fyne.NewSize(e.cellWidth(), e.cellHeight()))
		return
	}
	if line, ok := e.foldMarkAt(ev.Position); ok {
		e.OnFoldTapped(line)
		return
	}
	if line, t, at, ok := e.tagAt(ev.Position); ok {
		e.OnTagTapped(line, t, at, fyne.NewSize(e.cellWidth(), e.cellHeight()))
		return
	}
	if c, at, ok := e.chipUnder(ev.Position); ok && !e.shift && (c.Image != nil || c.Tap) && e.OnChipTapped != nil {
		e.OnChipTapped(c, at, fyne.NewSize(e.cellWidth(), e.cellHeight()))
		return
	}
	e.focus()
	off := e.offsetAt(ev.Position)
	if c, _, ok := e.chipUnder(ev.Position); ok && !e.shift { // a chip tapped: into it, its text shown
		off = min(c.Start+2, c.End-1)
	}
	e.buf.SetCursor(off, e.shift)
	e.goalCol = -1
	e.changed(false)
}

// TappedSecondary puts the cursor at a right click (unless it is in the
// selection) and tells OnSecondaryTapped.
func (e *ScriptEditor) TappedSecondary(ev *fyne.PointEvent) {
	if line, t, at, ok := e.tagAt(ev.Position); ok {
		e.OnTagTapped(line, t, at, fyne.NewSize(e.cellWidth(), e.cellHeight()))
		return
	}
	if c, at, ok := e.chipUnder(ev.Position); ok && e.OnChipPressed != nil {
		e.OnChipPressed(c, at, fyne.NewSize(e.cellWidth(), e.cellHeight()))
		return
	}
	if e.OnSecondaryTapped == nil {
		return
	}
	e.focus()
	off := e.offsetAt(ev.Position)
	if start, end := e.buf.Selection(); start == end || off < start || off > end {
		e.buf.SetCursor(off, false)
		e.goalCol = -1
		e.changed(false)
	}
	e.OnSecondaryTapped(ev.AbsolutePosition)
}

// foldMarkAt is the heading whose fold mark is at p, if p is on one.
func (e *ScriptEditor) foldMarkAt(p fyne.Position) (int, bool) {
	e.fresh()
	if e.OnFoldTapped == nil || e.foldWidth() == 0 || len(e.layout.Rows) == 0 {
		return 0, false
	}
	row, col := int(p.Y/e.cellHeight()), int(p.X/e.cellWidth())
	if layoutRow, seg := e.displayRow(row); seg > 0 {
		return 0, false
	} else {
		row = layoutRow
	}
	if row < 0 || row >= len(e.layout.Rows) || col < e.numbersWidth() || col >= e.gutter() {
		return 0, false
	}
	line := e.layout.Rows[row].Line
	if !e.headings[line] && !e.foldAt[line] {
		return 0, false
	}
	return line, true
}

// DoubleTapped selects the word under the pointer.
func (e *ScriptEditor) DoubleTapped(ev *fyne.PointEvent) {
	e.focus()
	start, end := e.wordAt(e.offsetAt(ev.Position))
	e.buf.Select(start, end)
	e.changed(false)
}

// Dragged selects from where the drag started to the pointer.
func (e *ScriptEditor) Dragged(ev *fyne.DragEvent) {
	if !e.dragging {
		e.focus()
		e.dragging = true
		e.dragFrom = e.offsetAt(ev.Position.Subtract(ev.Dragged))
	}
	e.buf.Select(e.dragFrom, e.offsetAt(ev.Position))
	e.changed(false)
}

// DragEnd ends a drag selection.
func (e *ScriptEditor) DragEnd() { e.dragging = false }

// Cursor shows the text cursor over the editor.
func (e *ScriptEditor) Cursor() desktop.Cursor { return desktop.TextCursor }

// MouseIn, MouseMoved and MouseOut tell OnHover what is under the pointer.
func (e *ScriptEditor) MouseIn(ev *desktop.MouseEvent) { e.MouseMoved(ev) }
func (e *ScriptEditor) MouseMoved(ev *desktop.MouseEvent) {
	if e.peerHover(ev.Position, false) {
		return // a co-writer's bar: its tip, not the text's
	}
	if e.OnHover == nil {
		return
	}
	off, at := e.charAt(ev.Position)
	e.OnHover(off, at, fyne.NewSize(e.cellWidth(), e.cellHeight()))
}
func (e *ScriptEditor) MouseOut() {
	e.peerHover(fyne.Position{}, true)
	if e.OnHover != nil {
		e.OnHover(-1, fyne.Position{}, fyne.Size{})
	}
}

// charAt is the character whose cell is at a position in the editor, and
// the cell's place (-1 if there is none: the gutter, past the text).
func (e *ScriptEditor) charAt(p fyne.Position) (int, fyne.Position) {
	e.fresh()
	row, col := int(p.Y/e.cellHeight()), int(p.X/e.cellWidth())-e.gutter()
	if layoutRow, seg := e.displayRow(row); seg > 0 {
		return -1, fyne.Position{} // a ghost continuation row: no character there
	} else {
		row = layoutRow
	}
	if p.Y < 0 || row >= len(e.layout.Rows) || col < 0 {
		return -1, fyne.Position{}
	}
	r := e.layout.Rows[row]
	if b, cells, cols := e.order(row); b.reordered() || b.RTL {
		k, _, ok := e.cellDrawnAt(b, cells, cols, float32(col)+0.5)
		if !ok {
			return -1, fyne.Position{}
		}
		at := drawnCols(cols, b)[k]
		return e.layout.Offset(row, e.logicalCol(cols, k)), fyne.NewPos(float32(at)*e.cellWidth(), float32(e.layoutToDisplay(row))*e.cellHeight())
	}
	if col < r.Indent || col >= r.Indent+e.layout.RowWidth(row) {
		return -1, fyne.Position{}
	}
	return e.layout.Offset(row, col), fyne.NewPos(float32(e.gutter()+col)*e.cellWidth(), float32(e.layoutToDisplay(row))*e.cellHeight())
}

// order is how row's text is drawn, its cells and the columns they take
// (none when it is drawn as written).
func (e *ScriptEditor) order(row int) (rowBidi, []widget.TextGridCell, []cellCol) {
	if row < 0 || row >= len(e.layout.Rows) {
		return rowBidi{}, nil, nil
	}
	rtl := e.rowRTL(row)
	if !rtl && !e.mayReorder(row) {
		return rowBidi{}, nil, nil
	}
	gr, cols, from, end := e.rowCells(row)
	return newRowBidi(gr.Cells, from, end, rtl), gr.Cells, cols
}

// mayReorder: row's text (or a chip's label shown in it) has a character
// at or past Hebrew's, so it may have right-to-left letters (a quick look
// before building its cells).
func (e *ScriptEditor) mayReorder(row int) bool {
	text := e.draw.text
	for _, r := range e.layout.Rows[row].Segs() {
		for off := min(r.Start, len(text)); off < min(r.End, len(text)); off++ {
			if text[off] >= 0x0590 {
				return true
			}
			if i, ok := e.laid.chipAt[off]; ok && i < len(e.chips) { // a chip shows its label
				for _, ch := range e.chips[i].Label {
					if ch >= 0x0590 {
						return true
					}
				}
			}
		}
	}
	return false
}

// cellDrawnAt is the text cell of a row (drawn as b orders it, its cells
// taking cols) drawn at column x (from the text area's left, fractions
// within a cell kept), and how far into its cluster x is (0 at its left
// edge, 1 at its right): a cell of a cluster (a wide character's second,
// a conjunct's second consonant) is its cluster's first.
func (e *ScriptEditor) cellDrawnAt(b rowBidi, cells []widget.TextGridCell, cols []cellCol, x float32) (k int, frac float32, ok bool) {
	at := drawnCols(cols, b)
	x += float32(e.gutter())
	end := min(b.From+len(b.Levels), len(cells))
	for i := b.From; i < end; i++ {
		w := float32(cols[i].W)
		if w == 0 || x < float32(at[i]) || x >= float32(at[i])+w {
			continue
		}
		s := i
		for s > b.From && cols[s].Join {
			s--
		}
		l, r := at[s], at[s]
		for k := s; k < min(clusterCells(cols, s), end); k++ {
			l, r = min(l, at[k]), max(r, at[k]+int(cols[k].W))
		}
		return s, (x - float32(l)) / float32(max(r-l, 1)), true
	}
	return 0, 0, false
}

// logicalCol is the layout column of cell k of a row whose cells take
// cols (the gutter left out).
func (e *ScriptEditor) logicalCol(cols []cellCol, k int) int {
	c := 0
	for _, cc := range cols[:k] {
		c += int(cc.W)
	}
	return c - e.gutter()
}

func (e *ScriptEditor) focus() {
	if app := fyne.CurrentApp(); app != nil {
		if c := app.Driver().CanvasForObject(e); c != nil {
			c.Focus(e)
		}
	}
}

// offsetAt is the text offset nearest to a position in the editor (clicks
// land between characters).
func (e *ScriptEditor) offsetAt(p fyne.Position) int {
	e.fresh()
	if len(e.layout.Rows) == 0 {
		return 0
	}
	row := int(p.Y / e.cellHeight())
	col := int(math.Round(float64(p.X/e.cellWidth()))) - e.gutter()
	if layoutRow, seg := e.displayRow(row); seg > 0 {
		return e.buf.Cursor() // a click on the ghost lands at its line's end
	} else {
		row = layoutRow
	}
	if row >= len(e.layout.Rows) {
		return e.buf.Len()
	}
	if b, cells, cols := e.order(max(row, 0)); b.reordered() || b.RTL {
		return e.offsetDrawnAt(max(row, 0), b, cells, cols, p.X/e.cellWidth()-float32(e.gutter()))
	}
	row = max(row, 0)
	// a click on a cluster wider than a column (a conjunct, a wide
	// character): its nearer edge
	x := p.X/e.cellWidth() - float32(e.gutter())
	if start := e.layout.Offset(row, max(int(x), 0)); start < e.buf.Len() {
		end := e.clusterAfter(start)
		r1, cs := e.layout.RowCol(start)
		r2, ce := e.layout.RowCol(end)
		if r1 == row && r2 == row && ce-cs > 1 && x >= float32(cs) && x < float32(ce) {
			if x-float32(cs) < float32(ce)-x {
				return start
			}
			return end
		}
	}
	return e.layout.Offset(row, max(col, 0)) // Offset gives a cluster's edge
}

// isClusterEdge tells whether the cursor can stand at an offset: not
// inside a cluster (cluster.Boundary), which is drawn whole.
func (e *ScriptEditor) isClusterEdge(off int) bool {
	if off <= 0 || off >= e.buf.Len() {
		return true
	}
	if !cluster.Joins(e.buf.At(off-1), e.buf.At(off)) {
		return true // the quick answer, for most text
	}
	// the runes before off back to its cluster's start: a line's at most,
	// and maxCluster (a longer cluster is cut there)
	const maxCluster = 64
	s := off - 1
	for s > 0 && off-s < maxCluster && e.buf.At(s) != '\n' {
		s--
	}
	rs := make([]rune, off+1-s)
	for k := range rs {
		rs[k] = e.buf.At(s + k)
	}
	return cluster.Boundary(rs, off-s)
}

// clusterEdge is the edge of the cluster at off: its start, or with after
// its end; off itself at an edge.
func (e *ScriptEditor) clusterEdge(off int, after bool) int {
	for !e.isClusterEdge(off) {
		if after {
			off++
		} else {
			off--
		}
	}
	return off
}

// clusterBefore and clusterAfter are the cursor's places one cluster
// before and after off.
func (e *ScriptEditor) clusterBefore(off int) int { return e.clusterEdge(max(off-1, 0), false) }
func (e *ScriptEditor) clusterAfter(off int) int {
	return e.clusterEdge(min(off+1, e.buf.Len()), true)
}

// offsetDrawnAt is the offset nearest to column x of a reordered row:
// before the character clicked or after it, by the half clicked and the
// way it reads; past the text, its start or end by the side.
func (e *ScriptEditor) offsetDrawnAt(row int, b rowBidi, cells []widget.TextGridCell, cols []cellCol, x float32) int {
	r := e.layout.Rows[row]
	if k, frac, ok := e.cellDrawnAt(b, cells, cols, x); ok {
		col := e.logicalCol(cols, k)
		after := frac >= 0.5
		if b.level(k)%2 == 1 {
			after = !after
		}
		if after { // past its cluster
			for _, c := range cols[k:clusterCells(cols, k)] {
				col += int(c.W)
			}
		}
		return e.layout.Offset(row, col)
	}
	start, end := r.Indent, r.Indent+e.layout.RowWidth(row)
	at := drawnCols(cols, b)
	lo := at[min(b.From, len(cells))] - e.gutter()
	for i := b.From; i < min(b.From+len(b.Levels), len(cells)); i++ {
		lo = min(lo, at[i]-e.gutter())
	}
	if (x < float32(lo)) == b.RTL {
		return e.layout.Offset(row, end)
	}
	return e.layout.Offset(row, start)
}

// wordAt is the word (letters, digits and their marks) around an offset, or the single
// character there if it is not part of a word.
func (e *ScriptEditor) wordAt(off int) (start, end int) {
	text := []rune(e.buf.Text())
	isWord := func(i int) bool {
		r := rune(0)
		if i >= 0 && i < len(text) {
			r = text[i]
		}
		// a word's marks and joiners are of it (हिन्दी: its vowel signs, its virama)
		return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == 0x200C || r == 0x200D
	}
	if !isWord(off) && isWord(off-1) {
		off--
	}
	if !isWord(off) {
		return off, min(off+1, len(text))
	}
	start, end = off, off
	for isWord(start - 1) {
		start--
	}
	for isWord(end) {
		end++
	}
	return start, end
}

// CellSize is the size of a character's cell (the cursor's).
func (e *ScriptEditor) CellSize() fyne.Size { return fyne.NewSize(e.cellWidth(), e.cellHeight()) }

// CursorPosition is where the cursor cell is drawn, relative to the editor.
func (e *ScriptEditor) CursorPosition() fyne.Position {
	e.fresh()
	row, col := e.layout.RowCol(e.buf.Cursor())
	return fyne.NewPos(float32(e.gutter()+e.visualCol(row, col))*e.cellWidth(), float32(row)*e.cellHeight())
}

// rowRTL reports whether a visual row reads right to left: its cells are
// drawn mirrored, the start of its text at the right.
func (e *ScriptEditor) rowRTL(row int) bool {
	if row < 0 || row >= len(e.layout.Rows) {
		return false
	}
	l := e.layout.Rows[row].Line
	return l < len(e.rtl) && e.rtl[l]
}

// visualCol is where column col of a row is drawn: where the bidi
// algorithm puts its cell (a right-to-left row's end left of its text).
func (e *ScriptEditor) visualCol(row, col int) int {
	b, cells, cols := e.order(row)
	if !b.reordered() && !b.RTL {
		return col
	}
	g := e.gutter()
	at := drawnCols(cols, b)
	if i := cellAt(cols, g+col); i < len(cells) {
		return at[i] - g
	}
	end := min(b.From+len(b.Levels), len(cells))
	if b.RTL && b.From < end { // past the cells: on from the text's left
		return max(at[len(cells)-1]-g-(g+col-(at[len(cells)]-1)), 0)
	}
	return col
}

// ShiftHeld reports whether Shift is held (a vim mode's Tab and Shift+Tab).
func (e *ScriptEditor) ShiftHeld() bool { return e.shift }

// KeyDown and KeyUp track Shift for selecting with the arrow keys.
func (e *ScriptEditor) KeyDown(k *fyne.KeyEvent) {
	if k.Name == desktop.KeyShiftLeft || k.Name == desktop.KeyShiftRight {
		e.shift = true
	}
	if e.OnKeyDown != nil {
		e.OnKeyDown(k)
	}
}

func (e *ScriptEditor) KeyUp(k *fyne.KeyEvent) {
	if k.Name == desktop.KeyShiftLeft || k.Name == desktop.KeyShiftRight {
		e.shift = false
	}
	if e.OnKeyUp != nil {
		e.OnKeyUp(k)
	}
}

// TypedRune inserts a typed character.
func (e *ScriptEditor) TypedRune(r rune) {
	if e.OnRune != nil && e.OnRune(r) {
		e.goalCol = -1
		return
	}
	if e.ReadOnly {
		return
	}
	e.insert(string(r))
	e.goalCol = -1
	e.changed(true)
}

// insert types text at the selection, or at every one there is.
func (e *ScriptEditor) insert(text string) {
	if !e.buf.HasOthers() {
		e.buf.Insert(text)
		return
	}
	e.buf.EditSpans(func(s buffer.Span) (int, int, string) { return s.Start(), s.End(), text })
}

// deleteAt deletes the selection, else the character before (or after)
// the cursor: at every selection there is.
func (e *ScriptEditor) deleteAt(before bool) {
	switch {
	case !e.buf.HasOthers() && before:
		e.buf.DeleteBackward()
	case !e.buf.HasOthers() && e.buf.HasSelection():
		e.buf.DeleteForward()
	case !e.buf.HasOthers(): // the cluster after it whole (a conjunct, a letter and its signs)
		cur := e.buf.Cursor()
		e.buf.Replace(cur, e.clusterAfter(cur), "")
	default:
		e.buf.EditSpans(func(s buffer.Span) (int, int, string) {
			switch {
			case s.Start() != s.End():
				return s.Start(), s.End(), ""
			case before:
				return max(s.Start()-1, 0), s.End(), ""
			}
			return s.Start(), e.clusterAfter(s.End()), ""
		})
	}
}

// TypedKey handles editing and cursor keys.
func (e *ScriptEditor) TypedKey(k *fyne.KeyEvent) {
	if e.OnKey != nil && e.OnKey(k) {
		return
	}
	e.Key(k.Name, e.shift) // Shift as held (selecting)
}

// Key does what the key does, past OnKey (a vim mode's motions use the
// cursor keys); with extend, as with Shift held: the selection grows.
func (e *ScriptEditor) Key(name fyne.KeyName, extend bool) {
	shift := e.shift
	e.shift = extend
	defer func() { e.shift = shift }()
	k := &fyne.KeyEvent{Name: name}
	e.fresh()
	cur := e.buf.Cursor()
	row, col := e.layout.RowCol(cur)
	move := func(off int) {
		e.buf.SetCursor(off, e.shift)
		e.changed(false)
	}
	// up and down go through the text's own order (Joop: "up/down should
	// follow the Fountain structure, not the screen layout"): to the
	// stretch before or after the cursor's, a line's wrapped rows one by
	// one, whatever row an arranged format shows it on (an AV script's
	// sound beside its shot, a line joined onto another's row: wrap's
	// arrange.go); with no row shared, a stretch is a row
	// where the cursor is in that order: its place, how many there are,
	// and the offset for the goal column in each
	place := func() (at, n int, offset func(i int) int) {
		if !slices.ContainsFunc(e.layout.Rows, func(r wrap.Row) bool { return len(r.Also) > 0 }) {
			return row, len(e.layout.Rows), func(i int) int { return e.layout.Offset(i, e.goalCol) }
		}
		ss := e.layout.Stretches()
		_, sg := e.layout.SegOf(cur)
		at, _ = slices.BinarySearchFunc(ss, sg.Start, func(s wrap.Seg, start int) int { return s.Start - start })
		return at, len(ss), func(i int) int { return e.layout.SegOffset(ss[i], e.goalCol) }
	}
	vertical := func(d int) {
		if e.goalCol < 0 {
			e.goalCol = col
		}
		at, n, offset := place()
		switch target := at + d; {
		case target < 0:
			move(0)
		case target >= n:
			move(e.buf.Len())
		default:
			move(e.clusterEdge(offset(target), false))
		}
	}
	// Page Up on the first line shown and Page Down on the last, in the
	// text's order (an AV script's last row may be a shot's, its last
	// line the sound beside it), go to OnPageEdge first
	edge := func(dir int) bool {
		if e.shift || e.OnPageEdge == nil {
			return false
		}
		if at, n, _ := place(); dir < 0 && at > 0 || dir > 0 && at < n-1 {
			return false
		}
		return e.OnPageEdge(dir)
	}

	switch k.Name {
	case fyne.KeyUp:
		vertical(-1)
		return
	case fyne.KeyDown:
		vertical(1)
		return
	case fyne.KeyPageUp:
		if edge(-1) {
			return
		}
		vertical(-e.pageRows())
		return
	case fyne.KeyPageDown:
		if edge(1) {
			return
		}
		vertical(e.pageRows())
		return
	}
	e.goalCol = -1

	key := k.Name
	if e.rowRTL(row) { // the arrows move the way the text is drawn
		switch key {
		case fyne.KeyLeft:
			key = fyne.KeyRight
		case fyne.KeyRight:
			key = fyne.KeyLeft
		}
	}
	switch key {
	case fyne.KeyLeft:
		if s, _ := e.buf.Selection(); e.buf.HasSelection() && !e.shift {
			move(s)
		} else {
			move(e.clusterBefore(cur))
		}
	case fyne.KeyRight:
		if _, end := e.buf.Selection(); e.buf.HasSelection() && !e.shift {
			move(end)
		} else {
			move(e.clusterAfter(cur))
		}
	case fyne.KeyHome, fyne.KeyEnd:
		start, end := 0, math.MaxInt32
		if len(e.layout.Rows[row].Also) > 0 { // the cursor's stretch of a row shared with other lines (wrap's arrange.go)
			_, sg := e.layout.SegOf(cur)
			start, end = sg.TextCol(), sg.TextCol()+e.layout.SegCols(sg)
		}
		if key == fyne.KeyHome {
			move(e.layout.Offset(row, start))
		} else {
			move(e.layout.Offset(row, end))
		}
	case fyne.KeyBackspace, fyne.KeyDelete:
		if e.ReadOnly || e.joinsHidden(name == fyne.KeyBackspace) {
			return
		}
		e.deleteAt(name == fyne.KeyBackspace)
		e.changed(true)
	case fyne.KeyReturn, fyne.KeyEnter:
		if !e.buf.HasOthers() && e.OnEnter != nil && e.OnEnter() || e.ReadOnly {
			return
		}
		e.insert("\n")
		e.changed(true)
	case fyne.KeyTab:
		if e.shift && e.OnShiftTab != nil && e.OnShiftTab() {
			return
		}
		if e.OnTab != nil && e.OnTab() || e.ReadOnly {
			return
		}
		e.buf.Insert("    ")
		e.changed(true)
	}
}

// AcceptsTab keeps Tab in the editor (element completion, indenting):
// without it Fyne moved the focus on, and Tab never reached the script.
func (e *ScriptEditor) AcceptsTab() bool { return true }

func (e *ScriptEditor) pageRows() int {
	if e.headless {
		return max(e.pageSize-1, 1)
	}
	return max(int(e.Size().Height/e.cellHeight())-1, 1)
}

// wordKey runs the keys every text editor has (Joop: missing): Ctrl+←/→
// a word on, Ctrl+Backspace/Delete the word before or on, Ctrl+Home/End
// the text's start or end; with Shift they select. On a Mac Option is
// the words' and Cmd+↑/↓ the ends'. False: not one of them.
func (e *ScriptEditor) wordKey(name fyne.KeyName, mod fyne.KeyModifier) bool {
	shift := mod&fyne.KeyModifierShift != 0
	mod &^= fyne.KeyModifierShift
	words, ends := fyne.KeyModifierControl, fyne.KeyModifierControl
	if runtime.GOOS == "darwin" {
		words, ends = fyne.KeyModifierAlt, fyne.KeyModifierSuper
	}
	cur := e.buf.Cursor()
	to := -1
	switch {
	case mod == words && (name == fyne.KeyLeft || name == fyne.KeyBackspace):
		to = e.wordEdge(cur, -1)
	case mod == words && (name == fyne.KeyRight || name == fyne.KeyDelete):
		to = e.wordEdge(cur, 1)
	case mod == ends && (name == fyne.KeyHome || runtime.GOOS == "darwin" && name == fyne.KeyUp):
		to = 0
	case mod == ends && (name == fyne.KeyEnd || runtime.GOOS == "darwin" && name == fyne.KeyDown):
		to = e.buf.Len()
	default:
		return false
	}
	e.goalCol = -1
	if name == fyne.KeyBackspace || name == fyne.KeyDelete {
		if e.ReadOnly || shift {
			return true
		}
		if e.buf.HasSelection() {
			e.deleteAt(name == fyne.KeyBackspace)
		} else {
			e.buf.Replace(min(cur, to), max(cur, to), "")
		}
		e.changed(true)
		return true
	}
	e.buf.SetCursor(to, shift)
	e.changed(false)
	return true
}

// wordEdge is the next word's edge from off going dir: back to the start
// of the word before, on to the end of the word after (spaces and marks
// between skipped), as text editors move by words.
func (e *ScriptEditor) wordEdge(off, dir int) int {
	text := []rune(e.buf.Text())
	isWord := func(i int) bool {
		if i < 0 || i >= len(text) {
			return false
		}
		r := text[i]
		return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == 0x200C || r == 0x200D || r == '\''
	}
	i := min(max(off, 0), len(text))
	if dir < 0 {
		for i > 0 && !isWord(i-1) {
			i--
		}
		for i > 0 && isWord(i-1) {
			i--
		}
		return i
	}
	for i < len(text) && !isWord(i) {
		i++
	}
	for i < len(text) && isWord(i) {
		i++
	}
	return i
}

// SetTypewriter turns typewriter scrolling on or off: the cursor's line
// kept in the middle of the view. In a page (NewPageScroll) the page has
// room above its first line and below its last, so that even a new
// script's first line can stand in the middle (Joop: "it can fake the
// top", only in typewriter mode).
func (e *ScriptEditor) SetTypewriter(on bool) {
	if e.typewriter == on {
		return
	}
	e.typewriter = on
	if e.onTypewriter != nil {
		e.onTypewriter()
	}
	if on && e.onCursorMoved != nil {
		e.onCursorMoved(e.CursorPosition(), e.cellHeight())
	}
}

// Typewriter reports whether typewriter scrolling is on.
func (e *ScriptEditor) Typewriter() bool { return e.typewriter }

// TypedShortcut handles clipboard, select all, undo and redo.
func (e *ScriptEditor) TypedShortcut(s fyne.Shortcut) {
	if e.OnShortcut != nil && e.OnShortcut(s) {
		return
	}
	// the editor keeps Tab (AcceptsTab): Ctrl+Tab and Ctrl+Shift+Tab move
	// the focus on, as in other editors that take Tab
	if cs, ok := s.(*desktop.CustomShortcut); ok && cs.KeyName == fyne.KeyTab {
		if c := fyne.CurrentApp().Driver().CanvasForObject(e); c != nil {
			switch cs.Modifier {
			case fyne.KeyModifierControl:
				c.FocusNext()
				return
			case fyne.KeyModifierControl | fyne.KeyModifierShift:
				c.FocusPrevious()
				return
			}
		}
	}
	if cs, ok := s.(*desktop.CustomShortcut); ok && e.wordKey(cs.KeyName, cs.Modifier) {
		return
	}
	if e.ReadOnly {
		switch s.(type) {
		case *fyne.ShortcutCut, *fyne.ShortcutPaste, *fyne.ShortcutUndo, *fyne.ShortcutRedo:
			return
		}
	}
	switch sc := s.(type) {
	case *fyne.ShortcutCopy:
		if text, ok := e.selectionsText(); ok {
			sc.Clipboard.SetContent(text)
		}
	case *fyne.ShortcutCut:
		if text, ok := e.selectionsText(); ok {
			sc.Clipboard.SetContent(text)
			if len(e.buf.Spans()) > 1 { // every selection, one undo step
				e.buf.EditSpans(func(s buffer.Span) (int, int, string) { return s.Start(), s.End(), "" })
			} else {
				e.buf.DeleteBackward()
			}
			e.changed(true)
		}
	case *fyne.ShortcutPaste:
		if text := sc.Clipboard.Content(); text != "" {
			s, end := e.buf.Selection()
			e.buf.Replace(s, end, text)
			e.changed(true)
		}
	case *fyne.ShortcutSelectAll:
		e.buf.Select(e.shownSpan()) // what is shown (Hidden)
		e.changed(false)
	case *fyne.ShortcutUndo:
		e.Undo()
	case *fyne.ShortcutRedo:
		e.Redo()
	}
}

// selectionsText is what Copy and Cut take: the selection, or with
// several (a block, helix's) each in the text's order, a line each, an
// empty one an empty line (a block's short line keeps its row); ok:
// some selection holds text.
func (e *ScriptEditor) selectionsText() (string, bool) {
	spans := e.buf.Spans()
	slices.SortFunc(spans, func(a, b buffer.Span) int { return a.Start() - b.Start() })
	rows := make([]string, len(spans))
	ok := false
	for i, sp := range spans {
		rows[i] = e.buf.Slice(sp.Start(), sp.End())
		ok = ok || sp.Start() < sp.End()
	}
	return strings.Join(rows, "\n"), ok
}

// NewScroll puts the editor in a vertical scroll container that keeps the
// cursor in view as it moves.
func NewScroll(e *ScriptEditor) *container.Scroll {
	return newScroll(e, e)
}

// NewPageScroll is NewScroll with the text in a centred column at most
// columns characters wide (plus the line number gutter), like a page;
// the margins scroll too. Once the text reaches the window's bottom it
// scrolls a screen further below the last line, less a line (Joop: typing
// at the end, the line typed sat at the bottom edge, under the status
// bar), so the line written can come up to the top.
func NewPageScroll(e *ScriptEditor, columns int) *container.Scroll {
	p := newPage(e, columns)
	s := newScroll(e, p)
	// only once the text reaches the bottom: a script shorter than the
	// window gets no room and no scroll bar (Joop), a longer one a screen
	p.layout.view = func() float32 { return s.Size().Height }
	e.onTypewriter = func() {
		s.Content.Refresh()
		s.Refresh()
	}
	p.layout.tail = func() float32 {
		view, top := s.Size().Height, p.layout.top()
		if !e.typewriter && e.MinSize().Height+top+(1+scrollLines)*e.cellHeight() <= view {
			return 0
		}
		return max(view-e.cellHeight()-top, 0)
	}
	return s
}

// page holds the editor's column; a click in the margins beside it goes
// to the editor at the nearest column (left of a line: its start).
type page struct {
	widget.BaseWidget
	e       *ScriptEditor
	content *fyne.Container
	layout  *pageLayout
}

func newPage(e *ScriptEditor, columns int) *page {
	l := &pageLayout{e: e, columns: columns}
	p := &page{e: e, content: container.New(l, e), layout: l}
	p.ExtendBaseWidget(p)
	return p
}

func (p *page) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(p.content) }

// Tapped handles clicks in the margins (clicks on the text reach the
// editor directly).
func (p *page) Tapped(ev *fyne.PointEvent) {
	at := ev.Position.Subtract(p.e.Position())
	at.X = min(max(at.X, 0), p.e.Size().Width-1)
	at.Y = min(max(at.Y, 0), p.e.Size().Height-1)
	p.e.Tapped(&fyne.PointEvent{Position: at, AbsolutePosition: ev.AbsolutePosition})
}

// scrollLines is how many lines the scroll keeps between the cursor's
// line and the view's edge (Joop: the last line stuck to the status bar),
// as vim's scrolloff.
const scrollLines = 2

// headroom is that room for lines h high in a view that high: less in a
// view too low for it.
func headroom(h, view float32) float32 { return max(min(scrollLines*h, (view-h)/2), 0) }

func newScroll(e *ScriptEditor, content fyne.CanvasObject) *container.Scroll {
	s := container.NewVScroll(content)
	// the editor's place in the content: in a page, under its top
	// margin; as the content itself (NewScroll, the source pane's
	// reader) the scroll moves it to -offset, so its place is 0 and
	// counting Position would count the offset twice, drawing the
	// rows at twice the depth scrolled to and leaving the pane blank
	base := func() float32 {
		if fyne.CanvasObject(e) == content {
			return 0
		}
		return e.Position().Y
	}
	// the part of the editor in view; a screen's height until the
	// scroll has a size of its own
	inView := func() {
		h := s.Size().Height
		if h < 1 {
			h = 2000
		}
		e.setView(s.Offset.Y-base(), h)
	}
	e.viewed, e.viewHeight = true, 2000
	s.OnScrolled = func(fyne.Position) { inView() }
	e.onView = inView
	e.onCursorMoved = func(p fyne.Position, h float32) {
		p.Y += base() // the editor's place in the page: under its top margin
		view := s.Size().Height
		y := s.Offset.Y
		switch {
		case e.typewriter && view > 0: // the line in the middle
			if y = p.Y + h/2 - view/2; math.Abs(float64(y-s.Offset.Y)) < 1 {
				return
			}
		case p.Y-headroom(h, view) < y:
			y = p.Y - headroom(h, view)
		case p.Y+h+headroom(h, view) > y+view:
			y = p.Y + h + headroom(h, view) - view
		default:
			return
		}
		// the text grew (a line typed at the end): the content its new
		// height first, or the scroll stops at the old end
		if c := s.Content; c.Size().Height < c.MinSize().Height {
			c.Resize(fyne.NewSize(c.Size().Width, c.MinSize().Height))
		}
		s.ScrollToOffset(fyne.NewPos(s.Offset.X, max(y, 0)))
		inView()
	}
	return s
}

// pageLayout centres the editor in a column of a given number of
// characters, or the full width when the window is narrower.
type pageLayout struct {
	e       *ScriptEditor
	columns int
	// tail is the room below the last line (NewPageScroll); nil: none
	tail func() float32
	// view is the scroll's height (NewPageScroll), for typewriter
	// scrolling's room above the first line; nil: none
	view func() float32
}

func (l *pageLayout) tailRoom() float32 {
	if l.tail == nil {
		return 0
	}
	return l.tail()
}

func (l *pageLayout) width(avail float32) float32 {
	columns := l.columns
	if l.e.PageColumns > 0 {
		columns = l.e.PageColumns
	}
	w := l.e.cellWidth()*float32(columns+l.e.gutter()) + 1
	return min(w, avail)
}

// top is the space above the first line: in typewriter scrolling enough
// for the first line to stand in the middle.
func (l *pageLayout) top() float32 {
	top := 3 * theme.Padding()
	if l.e.typewriter && l.view != nil {
		top = max(top, (l.view()-l.e.cellHeight())/2)
	}
	return top
}

func (l *pageLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	w := l.width(size.Width)
	l.e.Resize(fyne.NewSize(w, max(size.Height-l.top()-l.tailRoom(), l.e.MinSize().Height)))
	l.e.Move(fyne.NewPos((size.Width-w)/2, l.top()))
	if l.e.onView != nil {
		l.e.onView() // the rows in view, at the new size
	}
}

func (l *pageLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return l.e.MinSize().Add(fyne.NewSize(0, l.top()+l.tailRoom()))
}

var (
	_ fyne.Focusable      = (*ScriptEditor)(nil)
	_ fyne.Draggable      = (*ScriptEditor)(nil)
	_ fyne.DoubleTappable = (*ScriptEditor)(nil)
	_ desktop.Cursorable  = (*ScriptEditor)(nil)
	_ desktop.Hoverable   = (*ScriptEditor)(nil)
	_ fyne.Shortcutable   = (*ScriptEditor)(nil)
	_ fyne.Tappable       = (*ScriptEditor)(nil)
	_ desktop.Keyable     = (*ScriptEditor)(nil)
)

// classifyTyping is syntax.ClassifyTypingIn by the editor's Dialect, its
// cast kept between keys (line -1: no cursor line).
// HoldCue keeps line a cue while its name is typed again (vim's cic
// empties it to its extension, " (OFF)", which alone reads as action, the
// dialogue under it too: the line jumped to the margin until the first
// letter of the name came). It holds while the cursor is on the line and
// the line has no more than an extension; -1 lets go.
func (e *ScriptEditor) HoldCue(line int) {
	if e.cueHold == line+1 {
		return
	}
	e.cueHold = line + 1
	e.relayout()
	e.Refresh()
}

// heldCue are the kinds with line held a cue: read as if a name were
// typed before its extension, if the line has nothing but one.
func heldCue(lines []string, line int, kinds []isyntax.Kind, sceneStarts []string, d *fountain.Dialect) []isyntax.Kind {
	if line < 0 || line >= len(lines) || kinds[line] == syntax.Character {
		return kinds
	}
	t := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(lines[line]), "^"))
	if t != "" && !(strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")")) {
		return kinds
	}
	typed := append([]string(nil), lines...)
	typed[line] = "@X" + lines[line] // @: a cue in any language, capitals or none
	if k := syntax.ClassifyIn(typed, sceneStarts, d); k[line] == syntax.Character {
		return k
	}
	return kinds
}

func (e *ScriptEditor) classifyTyping(lines []string, line int) []isyntax.Kind {
	if e.Dialect == nil {
		return syntax.ClassifyTyping(lines, e.SceneStarts, line)
	}
	if e.casts == nil || e.casts.Dialect() != e.Dialect {
		e.casts = e.Dialect.NewCastCache()
	}
	return syntax.ClassifyTypingCached(lines, e.SceneStarts, e.casts, line)
}

// LineHeight is the height of a row of text (a pop-up under the cursor's
// line goes this far below CursorPosition).
func (e *ScriptEditor) LineHeight() float32 { return e.cellHeight() }
