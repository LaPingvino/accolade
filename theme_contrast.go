// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/LaPingvino/accolade/internal/editor"
)

// The contrast checker: every text colour Accolade draws against every
// surface it is drawn on, and every mark that must be seen against its
// background, with WCAG 2's AA thresholds (4.5:1 for text, 3:1 for large
// text and for the parts of the interface: marks, focus, card edges).
// The tests run it over every theme; the theme editor shows its warnings
// on the colours being set.

const (
	contrastSmall = 7.0  // small or thin text: hints, captions, kind labels, the status bar, line numbers, dimmed script text (1.4.6 AAA)
	contrastText  = 4.5  // body-sized text (WCAG 1.4.3 AA)
	contrastUI    = 3.0  // large text, and marks, focus and edges (1.4.11)
	contrastHint  = 10.5 // a shortcut hint's colour: thin and short (⌘1), it loses up to a third of its contrast to antialiasing, and must still read 7:1 as drawn
)

// keyHintColor is the colour a ribbon button's shortcut is drawn in: the
// placeholder's, moved toward the text until it reads contrastHint:1 on
// the window (or as far as the text itself, if that reads less).
func keyHintColor(th fyne.Theme, v fyne.ThemeVariant) color.NRGBA {
	window := over(th.Color(theme.ColorNameBackground, v), hexColor("#ffffff"))
	ph := over(th.Color(theme.ColorNamePlaceHolder, v), window)
	fg := over(th.Color(theme.ColorNameForeground, v), window)
	for i := 0; i <= 20; i++ {
		c := blend(ph, fg, float64(i)/20)
		if contrastRatio(c, window) >= contrastHint {
			return c
		}
	}
	return fg
}

// keyHint is keyHintColor in the theme shown.
func keyHint() color.NRGBA {
	s := fyne.CurrentApp().Settings()
	return keyHintColor(s.Theme(), s.ThemeVariant())
}

// contrastPair is one colour drawn on another.
type contrastPair struct {
	What   string      // what is drawn, on what
	Keys   string      // the custom theme's keys the pair depends on ("text,background")
	FG, BG color.NRGBA // as seen: the foreground composited over the background
	Ratio  float64
	Min    float64
}

func (p contrastPair) ok() bool { return p.Ratio+1e-9 >= p.Min }

func (p contrastPair) String() string {
	mark := "ok"
	if !p.ok() {
		mark = "LOW"
	}
	return T("%-52s %s on %s  %5.2f:1 (min %.1f) %s", p.What, hexOf(p.FG), hexOf(p.BG), p.Ratio, p.Min, mark)
}

// contrastPairs are a theme's pairs in variant v.
func contrastPairs(th fyne.Theme, v fyne.ThemeVariant) []contrastPair {
	c := func(n fyne.ThemeColorName) color.Color { return th.Color(n, v) }
	opaque := func(x color.Color) color.NRGBA { return over(x, hexColor("#ffffff")) }
	window := opaque(c(theme.ColorNameBackground))
	// the surfaces text sits on, each over the window
	type surface struct {
		name string
		keys string
		c    color.NRGBA
	}
	on := func(n fyne.ThemeColorName) color.NRGBA { return over(c(n), window) }
	surfaces := []surface{
		{T("the window"), "background", window},
		{T("an entry"), "surface", on(theme.ColorNameInputBackground)},
		{T("a menu"), "surface", on(theme.ColorNameMenuBackground)},
		{T("a dialog"), "surface", on(theme.ColorNameOverlayBackground)},
		{T("a button"), "raised", on(theme.ColorNameButton)},
		{T("a header"), "surface", on(theme.ColorNameHeaderBackground)},
	}
	if r := editor.Themed(th, colorNameRaised, v, nil); r != nil {
		surfaces = append(surfaces, surface{T("a card"), "raised", on(colorNameRaised)})
	}
	dialog := on(theme.ColorNameOverlayBackground)
	tinted := func(n fyne.ThemeColorName, a uint8) color.NRGBA {
		x := color.NRGBAModel.Convert(c(n)).(color.NRGBA)
		x.A = a
		return over(x, window)
	}

	var out []contrastPair
	add := func(what, keys string, fg color.Color, bg color.NRGBA, min float64) {
		f := over(fg, bg)
		out = append(out, contrastPair{What: what, Keys: keys, FG: f, BG: bg, Ratio: contrastRatio(f, bg), Min: min})
	}
	fg := c(theme.ColorNameForeground)
	// body text, everywhere it is
	for _, s := range surfaces {
		add(T("body text on %s", s.name), "text,"+s.keys, fg, s.c, contrastText)
	}
	add(T("body text, selected"), "text,accent", fg, over(c(theme.ColorNameSelection), window), contrastText)
	add(T("body text, hovered"), "text,background", fg, over(c(theme.ColorNameHover), window), contrastText)
	add(T("body text, pressed"), "text,background", fg, over(c(theme.ColorNamePressed), window), contrastText)
	add(T("a tab's label, focused"), "text,accent", fg, over(c(theme.ColorNameFocus), window), contrastText)
	add(T("the status bar's hint"), "text,accent", fg, tinted(theme.ColorNamePrimary, 0x40), contrastText)
	add(T("search highlight"), "text,warning", fg, tinted(theme.ColorNameWarning, 0x48), contrastText)
	// secondary text: low-importance labels (hints, the notes pane's kinds), placeholders
	muted := c(theme.ColorNameDisabled)
	// (one colour, Fyne's disabled one, for hints, captions and kind
	// labels at caption size: small text, held to 7:1 wherever it is)
	for _, s := range surfaces {
		add(T("secondary text on %s", s.name), "muted,"+s.keys, muted, s.c, contrastSmall)
	}
	panel := over(editor.Themed(th, colorNamePanel, v, window), window) // the side panes
	card := over(editor.Themed(th, colorNameRaised, v, window), panel)  // a Notes item over them
	add(T("secondary text on a side pane"), "muted,surface", muted, panel, contrastSmall)
	add(T("a note's kind label (on its card)"), "muted,raised", muted, card, contrastSmall)
	add(T("a note's text (on its card)"), "text,raised", fg, card, contrastText)
	add(T("a Notes heading (on the side pane)"), "text,surface", fg, panel, contrastSmall)
	add(T("a Notes heading, hovered"), "text,surface", fg, over(c(theme.ColorNameHover), panel), contrastSmall)
	add(T("a note's kind label, hovered"), "muted,raised", muted, over(c(theme.ColorNameHover), card), contrastSmall)
	add(T("a ribbon group's caption"), "muted,background", muted, window, contrastSmall)
	add(T("a ribbon button's shortcut"), "muted,background", keyHintColor(th, v), window, min(contrastHint, contrastRatio(opaque(fg), window)))
	add(T("the status bar"), "muted,background", muted, window, contrastSmall)
	add(T("the status bar's open count"), "warning,background", c(theme.ColorNameWarning), window, contrastSmall)
	add(T("secondary text at body size (hints)"), "muted,background", muted, window, contrastText)
	add(T("placeholder in an entry"), "muted,surface", c(theme.ColorNamePlaceHolder), on(theme.ColorNameInputBackground), contrastSmall)
	add(T("line numbers"), "muted,background", c(theme.ColorNamePlaceHolder), window, contrastSmall)
	// the ribbon and the tabs
	add(T("a ribbon key tip"), "text,background", window, opaque(fg), contrastText)
	if a := editor.Themed(th, colorNameActive, v, nil); a != nil {
		add(T("the active tab's label"), "active", c(colorNameOnActive), over(a, window), contrastText)
	}
	add(T("an important button's label"), "accent", c(theme.ColorNameForegroundOnPrimary), on(theme.ColorNamePrimary), contrastText)
	add(T("an important button's label, focused"), "accent", c(theme.ColorNameForegroundOnPrimary), over(c(theme.ColorNameFocus), on(theme.ColorNamePrimary)), contrastText)
	add(T("an important button, focused, against unfocused"), "accent", over(c(theme.ColorNameFocus), on(theme.ColorNamePrimary)), on(theme.ColorNamePrimary), 1.1)
	add(T("an error button's label"), "error", c(theme.ColorNameForegroundOnError), on(theme.ColorNameError), contrastText)
	add(T("a success button's label"), "success", c(theme.ColorNameForegroundOnSuccess), on(theme.ColorNameSuccess), contrastText)
	add(T("a warning button's label"), "warning", c(theme.ColorNameForegroundOnWarning), on(theme.ColorNameWarning), contrastText)
	add(T("accent text (important labels)"), "accent,background", c(theme.ColorNamePrimary), window, contrastText)
	add(T("accent text in a dialog"), "accent,surface", c(theme.ColorNamePrimary), dialog, contrastText)
	add(T("a link"), "link,background", c(theme.ColorNameHyperlink), window, contrastText)
	add(T("a link in a dialog"), "link,surface", c(theme.ColorNameHyperlink), dialog, contrastText)
	// the editor
	heading, note, dim := editor.ElementColors(th, v) // as the editor draws them
	add(T("scene headings"), "scene,background", heading, window, contrastText)
	add(T("scene headings, selected"), "scene,accent", heading, over(c(theme.ColorNameSelection), window), contrastText)
	add(T("notes in the script (italic)"), "note,background", note, window, contrastSmall)
	add(T("dimmed script text (parentheticals, transitions, title page)"), "muted,background", dim, window, contrastSmall)
	add(T("dimmed script text, selected"), "muted,accent", dim, over(c(theme.ColorNameSelection), window), contrastText)
	add(T("text on a disabled button"), "muted,surface", muted, on(theme.ColorNameDisabledButton), contrastText)
	add(T("a folded block's summary"), "muted,background", editor.Themed(th, editor.ColorNameFold, v, c(theme.ColorNamePlaceHolder)), window, contrastSmall)
	add(T("a chip's label"), "accent,background", c(theme.ColorNamePrimary), tinted(theme.ColorNamePrimary, 0x28), contrastText)
	add(T("a warning chip's label"), "warning,background", c(theme.ColorNameWarning), tinted(theme.ColorNameWarning, 0x28), contrastText)
	add(T("cut text (drafts, merge)"), "error,background", c(theme.ColorNameError), window, contrastText)
	add(T("added text (drafts, merge)"), "success,background", c(theme.ColorNameSuccess), window, contrastText)
	add(T("a citation"), "success,text", blend(opaque(c(theme.ColorNameSuccess)), opaque(fg), 0.35), window, contrastText)
	add(T("a source warning (small italic)"), "warning,background", c(theme.ColorNameWarning), window, contrastSmall)
	// marks and edges
	add(T("focus ring (accent)"), "accent,background", c(theme.ColorNamePrimary), window, contrastUI)
	add(T("focus ring in an entry"), "accent,surface", c(theme.ColorNamePrimary), on(theme.ColorNameInputBackground), contrastUI)
	for _, k := range []openKind{openTodo, openCut, openBeat, openNote, openRevision, openCheck} {
		add(T("%s's card edge", k.String()), kindKeys(k), kindColorOf(th, v, k), window, contrastUI)
		add(T("%s's margin mark", k.String()), kindKeys(k), marginColorOf(th, v, k), window, contrastUI)
	}
	add(T("fold marks"), "muted,background", editor.Themed(th, editor.ColorNameFold, v, c(theme.ColorNamePlaceHolder)), window, contrastUI)
	for _, set := range []string{TL("White"), TL("Blue"), TL("Pink"), TL("Yellow"), TL("Green"), TL("Goldenrod")} {
		add(T("%s revision mark", T(set)), "background", fitInk(revisionInk(set), window), window, contrastUI)
	}
	return out
}

// kindKeys are the custom keys a kind's colour comes from.
func kindKeys(k openKind) string {
	switch k {
	case openTodo:
		return "warning,background"
	case openCut:
		return "accent,background"
	case openBeat:
		return "success,background"
	case openRevision:
		return "background"
	case openCheck:
		return "error,background"
	}
	return "violet,background"
}

// lowPairs are the pairs below their threshold.
func lowPairs(ps []contrastPair) []contrastPair {
	var out []contrastPair
	for _, p := range ps {
		if !p.ok() {
			out = append(out, p)
		}
	}
	return out
}

// lowKeys are the custom keys with a pair below its threshold, and what:
// of a pair's keys, those changed (the colour the user set), or all of
// them when none was.
func lowKeys(ps []contrastPair, changed map[string]string) map[string][]string {
	out := map[string][]string{}
	for _, p := range lowPairs(ps) {
		keys := strings.Split(p.Keys, ",")
		var set []string
		for _, k := range keys {
			if _, ok := changed[k]; ok {
				set = append(set, k)
			}
		}
		if len(set) > 0 {
			keys = set
		}
		for _, k := range keys {
			out[k] = append(out[k], T("%s %.1f:1 (needs %.1f)", p.What, p.Ratio, p.Min))
		}
	}
	return out
}

// themeVariants are a theme's variants, as the checker runs them.
func themeVariants(d *themeDef) []fyne.ThemeVariant {
	switch {
	case d.light == nil && d.dark == nil: // Fyne's own: both
		return []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark}
	case d.light == nil:
		return []fyne.ThemeVariant{theme.VariantDark}
	case d.dark == nil:
		return []fyne.ThemeVariant{theme.VariantLight}
	}
	return []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark}
}

func variantName(v fyne.ThemeVariant) string {
	if v == theme.VariantDark {
		return "dark"
	}
	return "light"
}
