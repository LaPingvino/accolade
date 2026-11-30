// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/rules"
)

// A long heading on a card keeps its time of day in sight: the place is
// what is shortened, wherever the language puts the time (after the place
// in Hindi's place/time/io, at the end in INT. PLACE - TIME).
func TestCardHeadingKeepsTheTime(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	hi := fountain.NewDialect(rules.DefaultConf().Language("hi-Deva"))
	en := fountain.NewDialect(rules.DefaultConf().Language("en"))
	for _, c := range []struct {
		d          *fountain.Dialect
		text, tail string
	}{
		{hi, "1. नदी के बीच मगरमच्छ का घर/शाम/बाहर", "/शाम/बाहर"},
		{en, "INT. THE CROCODILE'S HOUSE IN THE MIDDLE OF THE RIVER - NIGHT", " - NIGHT"},
		{en, "INT. BARN", ""},
		{en, "Rain on the roof.", ""},
	} {
		head, tail := splitAfterPlace(c.d, c.text)
		if tail != c.tail || head+tail != c.text {
			t.Errorf("%q: %q + %q, want the tail %q", c.text, head, tail, c.tail)
		}
		o := headingTitle(c.d, c.text)
		if c.tail == "" {
			if _, ok := o.(*widget.Label); !ok {
				t.Errorf("%q: %T, want one label", c.text, o)
			}
			continue
		}
		box := o.(*fyne.Container)
		// narrow: the head shortened, the tail whole beside it
		box.Resize(fyne.NewSize(200, box.MinSize().Height))
		whole, h, tl := box.Objects[0], box.Objects[1], box.Objects[2]
		if whole.Visible() || !h.Visible() || !tl.Visible() {
			t.Fatalf("%q at 200: whole %v, head %v, tail %v", c.text, whole.Visible(), h.Visible(), tl.Visible())
		}
		if tl.(*widget.Label).Text != c.tail || tl.Position().X+tl.Size().Width > 200.5 || tl.Size().Width < tl.MinSize().Width {
			t.Errorf("%q: the tail %q at %v, %v wide", c.text, tl.(*widget.Label).Text, tl.Position(), tl.Size())
		}
		// wide: the heading whole
		box.Resize(fyne.NewSize(2000, box.MinSize().Height))
		if !whole.Visible() || h.Visible() || tl.Visible() {
			t.Errorf("%q at 2000: not whole", c.text)
		}
	}
}
