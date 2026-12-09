// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/versions"
)

// Finding a version in a long list (a folder of templates imported as
// versions): the Versions view (versions_view.go), Compare's From and To
// (drafts_view.go) and Continue from Here… get a filter past
// versionFilterMin entries. Typing narrows the list to the versions whose
// name, who they are from or went to, colour or date hold every word
// typed; Up and Down choose, Enter takes the one chosen, Esc clears or
// closes. A short list looks and works as it always did.

// versionFilterMin is how many entries a list shows without a filter.
// Up to it a list is read at a glance (a drop-down of eight fits under
// its select; the Versions view shows five or six of its two-line rows
// in a window 700 points high, a short scroll more), and the views look
// as they did; past it, a folder of imports or a long production, the
// filter.
const versionFilterMin = 8

// versionHaystack is what a version is found by: its name and date (as
// the lists show it, and as 2026-12-06), who it is from and went to, its
// colour (as kept and in the interface's language), its issue date.
func versionHaystack(d versions.Version) string {
	parts := []string{draftLabel(d), d.Date.Local().Format("2006-01-02"), d.Issued, d.To}
	if d.From != versions.Me {
		parts = append(parts, d.From)
	}
	if d.Colour != "" {
		parts = append(parts, d.Colour, T(d.Colour))
	}
	return strings.Join(parts, " ")
}

// filterMatches says whether hay holds every word of query, in any
// case (an empty query: everything).
func filterMatches(hay, query string) bool {
	hay = strings.ToLower(hay)
	for _, w := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}

// filterField is a filter's entry: Up, Down, Page Up and Page Down
// choose in its list, Enter takes, Esc clears (and, empty, closes).
type filterField struct {
	widget.Entry
	step  func(int)
	enter func()
	esc   func() // the text empty already; nil: nothing
	// clearing is true while Esc empties it
	clearing bool
}

func newFilterField(step func(int), enter func()) *filterField {
	f := &filterField{step: step, enter: enter}
	f.ExtendBaseWidget(f)
	f.SetPlaceHolder(T("Filter: name, from, colour, date"))
	fyne.SetAccessibleLabel(f, T("Filter the versions"))
	return f
}

func (f *filterField) TypedKey(k *fyne.KeyEvent) {
	switch k.Name {
	case fyne.KeyDown:
		f.step(1)
	case fyne.KeyUp:
		f.step(-1)
	case fyne.KeyPageDown:
		f.step(8)
	case fyne.KeyPageUp:
		f.step(-8)
	case fyne.KeyReturn, fyne.KeyEnter:
		f.enter()
	case fyne.KeyEscape:
		if f.Text != "" {
			f.clearing = true
			f.SetText("")
			f.clearing = false
		} else if f.esc != nil {
			f.esc()
		}
	default:
		f.Entry.TypedKey(k)
	}
}

// filterSelect is a drop-down of versions (Compare's From and To,
// Continue from Here…): a Select as before up to versionFilterMin
// options, past them a list under a filter in its place. keyOf is what
// option i is found by (versionHaystack for a version).
type filterSelect struct {
	widget.Select
	keyOf func(i int) string
	pop   *filterPopup // open (tests)
}

func newFilterSelect(options []string, keyOf func(int) string, changed func(string)) *filterSelect {
	s := &filterSelect{keyOf: keyOf}
	s.Options, s.OnChanged = options, changed
	s.ExtendBaseWidget(s)
	return s
}

func (s *filterSelect) filtered() bool { return len(s.Options) > versionFilterMin }

func (s *filterSelect) Tapped(e *fyne.PointEvent) {
	if !s.filtered() || s.Disabled() {
		s.Select.Tapped(e)
		return
	}
	s.open("")
}

func (s *filterSelect) TypedKey(k *fyne.KeyEvent) {
	switch k.Name {
	case fyne.KeySpace, fyne.KeyUp, fyne.KeyDown, fyne.KeyReturn, fyne.KeyEnter:
		if s.filtered() {
			s.open("")
			return
		}
	}
	s.Select.TypedKey(k)
}

// TypedRune opens the filter with the letter typed.
func (s *filterSelect) TypedRune(r rune) {
	if s.filtered() && r != ' ' {
		s.open(string(r))
	}
}

func (s *filterSelect) AccessibilityPerformAction(a fyne.AccessibleAction) bool {
	if !s.filtered() || s.Disabled() {
		return s.Select.AccessibilityPerformAction(a)
	}
	switch a {
	case fyne.AccessibleActionPress, fyne.AccessibleActionShowMenu:
		s.open("")
		return true
	}
	return false
}

// filterPopup is a filterSelect's list under its filter.
type filterPopup struct {
	s      *filterSelect
	pop    *widget.PopUp
	field  *filterField
	list   *widget.List
	shown  []int // the options matching, in their order
	chosen int
	moving bool
}

// open shows the options under a filter holding typed, the one selected
// chosen.
func (s *filterSelect) open(typed string) {
	c := fyne.CurrentApp().Driver().CanvasForObject(s)
	if c == nil || s.Disabled() {
		return
	}
	p := &filterPopup{s: s}
	p.field = newFilterField(p.step, p.take)
	p.field.esc = p.close
	p.list = widget.NewList(func() int { return len(p.shown) },
		func() fyne.CanvasObject {
			l := widget.NewLabel("")
			l.Truncation = fyne.TextTruncateEllipsis
			return l
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			if id < len(p.shown) {
				o.(*widget.Label).SetText(s.Options[p.shown[id]])
			}
		})
	p.list.OnSelected = func(id widget.ListItemID) {
		p.chosen = id
		if !p.moving { // a click or a tap takes it
			p.take()
		}
	}
	p.field.OnChanged = func(string) { p.filter(-1) }
	p.field.SetText(typed)
	p.field.CursorColumn = len([]rune(typed)) // the next letter after it
	p.filter(s.SelectedIndex())
	p.pop = widget.NewPopUp(border(p.field, nil, nil, nil, p.list), c)
	p.pop.OnEscape = func() bool { p.close(); return true }
	// under the select (over it when there is no room below), as wide
	// as it or a reasonable width
	at := fyne.CurrentApp().Driver().AbsolutePositionForObject(s)
	size := c.Size()
	pad := theme.Padding()
	width := min(max(s.Size().Width, 320), size.Width-2*pad)
	height := min(float32(400), size.Height-2*pad)
	x := min(max(at.X, pad), size.Width-width-pad)
	y := at.Y + s.Size().Height
	if y+height > size.Height-pad {
		y = max(pad, min(at.Y-height, size.Height-height-pad))
	}
	p.pop.ShowAtPosition(fyne.NewPos(x, y))
	p.pop.Resize(fyne.NewSize(width, height))
	s.pop = p
	c.Focus(p.field)
}

// filter shows the options matching the filter, option keep chosen if
// it is among them, else the first.
func (p *filterPopup) filter(keep int) {
	p.shown = p.shown[:0]
	p.chosen = 0
	for i := range p.s.Options {
		if filterMatches(p.s.keyOf(i), p.field.Text) {
			if i == keep {
				p.chosen = len(p.shown)
			}
			p.shown = append(p.shown, i)
		}
	}
	p.list.Refresh()
	p.mark()
}

func (p *filterPopup) mark() {
	if len(p.shown) == 0 {
		p.list.UnselectAll()
		return
	}
	p.moving = true
	p.list.Select(p.chosen)
	p.list.ScrollTo(p.chosen)
	p.moving = false
}

func (p *filterPopup) step(by int) {
	if n := len(p.shown); n > 0 {
		p.chosen = min(max(p.chosen+by, 0), n-1)
		p.mark()
	}
}

// take selects the option chosen and closes.
func (p *filterPopup) take() {
	if p.chosen < 0 || p.chosen >= len(p.shown) {
		return
	}
	i := p.shown[p.chosen]
	p.close()
	p.s.SetSelectedIndex(i)
}

func (p *filterPopup) close() {
	p.pop.Hide()
	p.s.pop = nil
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.s); c != nil {
		c.Focus(p.s)
	}
}

// The Versions view's filter.

// versionsFilter is the Versions view's filter over its rows: the
// field, and the rows shown (indexes into vv.rows).
type versionsFilter struct {
	field *filterField
	none  *widget.Label // no version matches
	shown []int
}

func (vv *versionsView) newFilter() {
	f := &versionsFilter{}
	vv.filter = f
	f.field = newFilterField(vv.stepFiltered, func() {
		vv.open.OnTapped() // a document's opens to edit (versions_documents.go)
	})
	f.field.OnChanged = func(string) { vv.applyFilter(f.field.clearing) }
	f.none = widget.NewLabel("")
	f.none.Importance = widget.LowImportance
	f.none.Wrapping = fyne.TextWrapWord
	vv.list.keyed = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
			vv.open.OnTapped()
			return true
		}
		return false
	}
	vv.list.typed = func(r rune) bool { // a letter typed in the list: to the filter
		if f.field.Hidden || r == ' ' {
			return false
		}
		c := fyne.CurrentApp().Driver().CanvasForObject(f.field)
		if c == nil {
			return false
		}
		c.Focus(f.field)
		f.field.TypedRune(r)
		return true
	}
}

// filterOn says whether the view has enough versions for the filter.
func (vv *versionsView) filterOn() bool { return len(vv.rows) > versionFilterMin }

// applyFilter shows the rows matching the filter, the first chosen
// (what is typed finds it: Enter opens it); with stay, the version
// chosen stays chosen if it is among them (Esc clearing the filter).
func (vv *versionsView) applyFilter(stay bool) {
	f := vv.filter
	keep := ""
	if d, ok := vv.chosen(); ok && stay {
		keep = d.ID
	}
	query := ""
	if vv.filterOn() {
		query = f.field.Text
		f.field.Show()
	} else {
		f.field.Hide()
	}
	f.shown = f.shown[:0]
	at := 0
	for i, d := range vv.rows {
		if filterMatches(versionHaystack(d), query) {
			if d.ID == keep {
				at = len(f.shown)
			}
			f.shown = append(f.shown, i)
		}
	}
	none := len(f.shown) == 0 && len(vv.rows) > 0
	if none {
		f.none.SetText(T("No version matches “%s”.", strings.TrimSpace(query)))
	}
	setVisible(f.none, none)
	vv.list.UnselectAll()
	vv.list.Refresh()
	vv.selected = -1
	if len(f.shown) > 0 {
		vv.list.Select(at)
		vv.list.ScrollTo(at)
	}
	vv.follow()
}

// stepFiltered chooses the row by rows from the chosen one.
func (vv *versionsView) stepFiltered(by int) {
	n := len(vv.filter.shown)
	if n == 0 {
		return
	}
	at := 0
	for i, r := range vv.filter.shown {
		if r == vv.selected {
			at = i
		}
	}
	at = min(max(at+by, 0), n-1)
	vv.list.Select(at)
	vv.list.ScrollTo(at)
}

// filterBox is the filter's place over the list.
func (vv *versionsView) filterBox() fyne.CanvasObject {
	return container.NewVBox(vv.filter.field, vv.filter.none)
}
