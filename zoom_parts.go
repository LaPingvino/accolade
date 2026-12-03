// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The ways to a part of the script from the views that list them (the
// outline, the cards, the source): each part has two, Go To (the line in
// the whole script) and Open Alone (zoom.go); a card has a third, Select
// (the current card: the script's cursor there, the cards staying), and
// the Cards view's switch says which a tap on a card does.

// cardsTapPref is what a tap on a card does: "select", "jump" (the
// default) or "open".
const cardsTapPref = "cards-tap"

// cardsTap is what a tap on a card does.
func (w *MainWindow) cardsTap() string {
	if w.settings == nil {
		return "jump"
	}
	switch s := w.settings.GetString(cardsTapPref); s {
	case "select", "open":
		return s
	}
	return "jump"
}

// setCardsTap keeps what a tap on a card does.
func (w *MainWindow) setCardsTap(how string) {
	w.changeSetting(cardsTapPref, func(s *Settings) { s.SetString(cardsTapPref, how) })
	if w.cards != nil {
		w.cards.showTap()
	}
	w.ribbonRefresh()
	w.refreshMenu()
	switch how {
	case "select":
		w.setStatus(T("A tap on a card selects it: the cards stay"))
	case "open":
		w.setStatus(T("A tap on a card opens it alone in the script"))
	default:
		w.setStatus(T("A tap on a card jumps to it in the script"))
	}
}

// cardTapped is a tap on a card (or a section's header, a beat's card,
// a timeline block), its part's first line: as the switch says.
func (w *MainWindow) cardTapped(line int) {
	switch w.cardsTap() {
	case "select":
		w.selectCard(line)
	case "open":
		w.openAloneAt(line)
	default:
		w.goToFull(line)
	}
}

// selectCard makes the card at line the current one: the script's
// cursor there, the cards staying in front.
func (w *MainWindow) selectCard(line int) {
	w.textEditor.Navigate(func(b *buffer.Buffer) {
		n, _ := b.Position(b.Len())
		b.SetCursor(b.LineStart(max(0, min(line, n))), false)
	})
	if w.cards != nil {
		w.cards.follow()
	}
}

// partMenuItems are a part's ways there, the line its first: Go To and
// Open Alone; with cards, Select first.
func (w *MainWindow) partMenuItems(line int, cards bool) []*fyne.MenuItem {
	var items []*fyne.MenuItem
	if cards {
		items = append(items, fyne.NewMenuItem(T("Select"), func() { w.selectCard(line) }))
	}
	return append(items,
		fyne.NewMenuItem(T("Go To"), func() { w.goToFull(line) }),
		fyne.NewMenuItem(T("Open Alone"), func() { w.openAloneAt(line) }))
}

// showPartMenu shows a part's menu at pos (a beat's: Go To, Open Alone).
func (w *MainWindow) showPartMenu(line int, cards bool, pos fyne.Position) {
	m := widget.NewPopUpMenu(fyne.NewMenu("", w.partMenuItems(line, cards)...), w.fyneWindow.Canvas())
	m.ShowAtPosition(pos)
}

// cardsTapSwitch is the Cards view's switch: what a tap on a card does.
func newCardsTapSwitch(w *MainWindow) *fyne.Container {
	label := widget.NewLabel(T("Tap:"))
	label.Importance = widget.LowImportance
	box := container.NewHBox(label)
	for _, c := range cardsTaps {
		how, name := c[0], c[1]
		b := widget.NewButton(T(name), func() { w.setCardsTap(how) })
		fyne.SetAccessibleLabel(b, T("A tap on a card: %s", T(name)))
		box.Add(b)
	}
	return box
}

// cardsTaps are the switch's choices and their names.
var cardsTaps = [][2]string{{"select", TL("Select")}, {"jump", TL("Jump")}, {"open", TL("Open Alone")}}

// showTapSwitch shows the switch's choice.
func showTapSwitch(w *MainWindow, box *fyne.Container) {
	how := w.cardsTap()
	for i, c := range cardsTaps {
		b := box.Objects[i+1].(*widget.Button)
		imp := widget.LowImportance
		if c[0] == how {
			imp = widget.HighImportance
		}
		if b.Importance != imp {
			b.Importance = imp
			b.Refresh()
		}
	}
}

// partLabel is a line of a list that names a part (a beat in the
// outline): a tap goes to it, a secondary tap (a long press) has its menu.
type partLabel struct {
	widget.Label
	w    *MainWindow
	line int
}

func newPartLabel(w *MainWindow) *partLabel {
	l := &partLabel{w: w, line: -1}
	l.ExtendBaseWidget(l)
	return l
}

func (l *partLabel) Tapped(*fyne.PointEvent) {
	if l.line >= 0 {
		l.w.goToFull(l.line)
	}
}

func (l *partLabel) TappedSecondary(e *fyne.PointEvent) {
	if l.line >= 0 {
		l.w.showPartMenu(l.line, false, e.AbsolutePosition)
	}
}

// zoomMenu is View > Open Alone.
func zoomMenu() []home {
	return []home{at("view.openAlone"), at("view.zoomIn"), at("view.zoomOut"), at("view.showAll"),
		sep(), at("view.previousPart"), at("view.nextPart"), sep(), at("view.dialogueOnly")}
}
