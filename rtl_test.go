// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// inRTL runs a test in an Arabic interface, English after.
func inRTL(t *testing.T, tag string) {
	t.Helper()
	setUILanguage(tag)
	t.Cleanup(func() { setUILanguage("en") })
	if !rtl() {
		t.Fatalf("%s: not right to left", tag)
	}
}

func TestRTLSwitch(t *testing.T) {
	for tag, want := range map[string]bool{"ar": true, "he": true, "en": false, "fr": false, "pt-BR": false} {
		setUILanguage(tag)
		if rtl() != want {
			t.Errorf("%s: rtl %v", tag, rtl())
		}
	}
	setUILanguage("en")
}

// visual is a row's pieces as drawn, left to right, joined.
func visual(row bidiRow) string {
	var b strings.Builder
	for _, p := range row.pieces {
		b.WriteString(p.Text)
	}
	return b.String()
}

// TestBidiWrap: a wrapped label's paragraph in a right-to-left interface
// is laid out by the bidi algorithm: the first word at the right, Latin
// inside it where it reads, the closing period at the left, brackets
// mirrored, and the lines in the order written.
func TestBidiWrap(t *testing.T) {
	inRTL(t, "ar")
	size := float32(14)
	rows := bidiRows("احفظ بـ Ctrl+S في Accolade.", 0, true, size, fyne.TextStyle{})
	if len(rows) != 1 {
		t.Fatalf("%d rows", len(rows))
	}
	if got, want := visual(rows[0]), ".Accolade في Ctrl+S بـ احفظ"; got != want {
		t.Errorf("drawn %q, want %q", got, want)
	}
	rows = bidiRows("اللغة (English)", 0, true, size, fyne.TextStyle{})
	if got, want := visual(rows[0]), "(English) اللغة"; got != want {
		t.Errorf("drawn %q, want %q", got, want)
	}
	// a left-to-right paragraph keeps its order
	rows = bidiRows("Ctrl+S saves.", 0, true, size, fyne.TextStyle{})
	if got := visual(rows[0]); got != "Ctrl+S saves." {
		t.Errorf("drawn %q", got)
	}
	// wrapped: the first words on the first line, at its right
	text := "الأولى الثانية الثالثة الرابعة الخامسة السادسة"
	w := fyne.MeasureText("الأولى الثانية الثالثة", size, fyne.TextStyle{}).Width + 1
	rows = bidiRows(text, w, true, size, fyne.TextStyle{})
	if len(rows) < 2 {
		t.Fatalf("%d rows at %v", len(rows), w)
	}
	if got, want := visual(rows[0]), "الثالثة الثانية الأولى"; got != want {
		t.Errorf("first line %q, want %q", got, want)
	}
	if p := rows[1].pieces; p[len(p)-1].Text != "الرابعة" {
		t.Errorf("second line %q: not the fourth word first, at the right", visual(rows[1]))
	}
}

// TestBidiLabel: the label a right-to-left interface wraps with is a
// *widget.Label drawn by the bidi renderer, right-aligned, following
// SetText; an English interface's is Fyne's own.
func TestBidiLabel(t *testing.T) {
	if l := wrappedLabel("x"); l.Wrapping != fyne.TextWrapWord {
		t.Error("English: not wrapping")
	} else if _, ok := test.WidgetRenderer(l).(*bidiLabelRenderer); ok {
		t.Error("English: the bidi renderer")
	}
	inRTL(t, "ar")
	l := wrappedLabel("احفظ بـ Ctrl+S")
	win := test.NewWindow(l)
	defer win.Close()
	win.Resize(fyne.NewSize(400, 100))
	l.Resize(fyne.NewSize(400, l.MinSize().Height))
	r, ok := test.WidgetRenderer(l).(*bidiLabelRenderer)
	if !ok {
		t.Fatalf("renderer %T", test.WidgetRenderer(l))
	}
	r.Layout(l.Size())
	at := map[string]float32{}
	right := float32(0)
	for _, o := range r.Objects() {
		tx := o.(*canvas.Text)
		at[tx.Text] = tx.Position().X
		right = max(right, tx.Position().X+tx.Size().Width)
	}
	if !(at["احفظ"] > at["بـ"] && at["بـ"] > at["Ctrl+S"]) {
		t.Errorf("pieces at %v", at)
	}
	if right < 390 {
		t.Errorf("not right-aligned: ends at %v of 400", right)
	}
	l.SetText("نص آخر")
	found := false
	for _, o := range r.Objects() {
		found = found || o.(*canvas.Text).Text == "آخر"
	}
	if !found {
		t.Error("SetText not followed")
	}

}

// absAt is o's place in its window.
func absAt(o fyne.CanvasObject) fyne.Position {
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
}

// TestRTLMirror: in Arabic and Hebrew the window is mirrored: the dock
// right of the script, the ribbon's first tab rightmost and ☰ at the left
// end, a small button's icon right of its label, Next pointing left; an
// English window as ever.
func TestRTLMirror(t *testing.T) {
	for _, tag := range []string{"en", "ar", "he"} {
		t.Run(tag, func(t *testing.T) {
			setUILanguage(tag)
			t.Cleanup(func() { setUILanguage("en") })
			mirrored := tag != "en"
			w, _ := newDialogTestWindow(t)
			keepDockSettings(t, w)
			w.textEditor.SetText(outlineScript)
			r := ribbonOnFor(t, w)
			w.fyneWindow.Resize(fyne.NewSize(1280, 800))
			w.onWindowWidth(1280)
			cmd("view.outline").run(w)
			w.fyneWindow.Content().Refresh()
			if w.sideSplit == nil {
				t.Fatal("no dock beside the script")
			}
			// the dock is the split's start: at the left, or at the right
			split := w.sideSplit
			if got := absAt(split.Trailing).X > absAt(split.Leading).X && split.Leading.Size().Width > split.Trailing.Size().Width; got != mirrored {
				t.Errorf("split: %v wide at %v, %v wide at %v", split.Leading.Size(), absAt(split.Leading), split.Trailing.Size(), absAt(split.Trailing))
			}
			// the dock's width read back as the dock's share, either side
			share := startShare(w.sideSplit.Offset)
			if share <= 0 || share >= 0.5 {
				t.Errorf("the dock's share %v (offset %v)", share, w.sideSplit.Offset)
			}
			var tabs []*ribbonTabButton
			for _, tb := range r.tabs {
				if tb.Visible() {
					tabs = append(tabs, tb)
				}
			}
			if got := absAt(tabs[0]).X > absAt(tabs[1]).X; got != mirrored {
				t.Errorf("first tab at %v, second at %v", absAt(tabs[0]), absAt(tabs[1]))
			}
			if got := absAt(r.menus).X < absAt(tabs[0]).X; got != mirrored {
				t.Errorf("☰ at %v, first tab at %v", absAt(r.menus), absAt(tabs[0]))
			}
			next, back := theme.NavigateNextIcon(), theme.NavigateBackIcon()
			if got := dirIcon(next).Name() == back.Name(); got != mirrored {
				t.Errorf("Next's icon %q", dirIcon(next).Name())
			}
			if got := strings.Contains(dirIcon(bulletsIcon).Name(), "rtl-"); got != mirrored {
				t.Errorf("bullets' icon %q", dirIcon(bulletsIcon).Name())
			}
			if dirIcon(lockIcon) != lockIcon || dirIcon(numbersIcon) != numbersIcon {
				t.Error("a picture's icon turned")
			}
			// the Table Read's previous and next are media controls: as ever
			if c, ok := r.groupContent(tableReadTab().groups[0]).(*fyne.Container); !ok {
				t.Error("no Table Read scenes group")
			} else if _, m := c.Layout.(mirrorLayout); m {
				t.Error("the Table Read's previous and next mirrored")
			}
			// a small ribbon button: its shortcut at the label's end
			checked := false
			for _, b := range r.buttons {
				if b.large || b.compact || b.iconOnly || !b.Visible() || b.Size().Width == 0 {
					continue
				}
				var label, key *canvas.Text // the label, its shortcut at the end
				for _, o := range test.WidgetRenderer(b).Objects() {
					if tx, ok := o.(*canvas.Text); ok && tx.Visible() && tx.Text != "" {
						switch {
						case strings.HasPrefix(tx.Text, "Ctrl") || strings.ContainsAny(tx.Text, "⌘⌥⇧⌃"): // a Mac shows ⌘
							key = tx
						case label == nil || len(tx.Text) > len(label.Text):
							label = tx
						}
					}
				}
				if label == nil || key == nil {
					continue
				}
				if got := key.Position().X < label.Position().X; got != mirrored {
					t.Errorf("%q: label at %v, %s at %v", label.Text, label.Position(), key.Text, key.Position())
				}
				checked = true
				break
			}
			if !checked {
				t.Error("no small button with a shortcut")
			}
		})
	}
}

// TestBidiLabelGrows: a wrapped label in a narrower window takes more
// lines and pushes what is under it down, in Arabic as in English.
func TestBidiLabelGrows(t *testing.T) {
	for _, tag := range []string{"en", "ar"} {
		setUILanguage(tag)
		l := wrappedLabel("لغة قوائم Accolade وأزراره ورسائله؛ أما لغة السيناريو نفسه فتحت «السيناريو». تظهر من تشغيل Accolade التالي.")
		b := widget.NewButton("x", nil)
		win := test.NewWindow(container.NewVBox(l, b))
		at := func(w float32) float32 {
			win.Resize(fyne.NewSize(w, 400))
			win.Content().Refresh()
			return b.Position().Y
		}
		at(900)
		wide := at(900)
		narrow := at(220)
		if narrow <= wide+10 {
			t.Errorf("%s: the button at %v wide, %v narrow", tag, wide, narrow)
		}
		win.Close()
	}
	setUILanguage("en")
}
