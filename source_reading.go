// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/prose"
	"github.com/LaPingvino/accolade/internal/storyread"
)

// What the source shows (docs/ADAPTATION.md, step 5): the picked
// passage as the story reader (internal/storyread) reads it, read-only
// at the bottom of the source pane: who says what, the scene it is in
// and the heading that suggests, what a camera cannot see, the names in
// it. Suggestions in the editor build on this later (step 6).

// readingHeight is how tall the view's text is at most, before it scrolls;
// readingLeast the least it asks for (a couple of lines). It takes at most
// readingShare of the pane's height, so a short window keeps its pages
// (Joop: in a half-screen tile, Next "nudges the ribbon up" — the view
// asked for its full 190 px as its least, and the window's content no
// longer fit).
const (
	readingHeight = 190
	readingLeast  = 44
	readingShare  = 0.4
)

// readingView is the view at the bottom of the source pane.
type readingView struct {
	title  *widget.Label
	close  *widget.Button
	text   *widget.RichText
	box    *fyne.Container
	closed bool // closed until another passage is picked
}

func newReadingView(s *sourcePane) *readingView {
	v := &readingView{}
	v.title = widget.NewLabelWithStyle(T("What the source shows"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	v.title.SizeName = theme.SizeNameCaptionText
	v.close = widget.NewButtonWithIcon("", theme.WindowCloseIcon(), func() {
		v.closed = true
		v.box.Hide()
	})
	v.close.Importance = widget.LowImportance
	fyne.SetAccessibleLabel(v.close, T("Close what the source shows"))
	v.text = widget.NewRichText()
	v.text.Wrapping = fyne.TextWrapWord
	scroll := container.NewVScroll(v.text)
	scroll.SetMinSize(fyne.NewSize(0, readingLeast))
	v.box = border(border(widget.NewSeparator(), nil, nil, v.close, v.title), nil, nil, nil, scroll)
	v.box.Hide()
	return v
}

// storyPassages are the passages as the reader takes them: a list item
// written with "-" may be a line of dialogue (— Bonjour in Markdown).
func storyPassages(ps []passage) []storyread.Passage {
	out := make([]storyread.Passage, len(ps))
	for i, p := range ps {
		sp := storyread.Passage{Text: p.Plain}
		switch p.Kind {
		case prose.Heading:
			sp.Kind, sp.Level = storyread.Heading, p.Level
		case prose.Rule:
			sp.Kind = storyread.Break
		case prose.Item:
			if strings.HasPrefix(strings.TrimSpace(p.Markdown), "-") {
				sp.Kind = storyread.DashItem
			}
		}
		out[i] = sp
	}
	return out
}

// readingLanguage is the language the source is read in: its own if its
// words say so clearly, else the script's if it has word lists, else
// English (the punctuation rules hold for every language).
func readingLanguage(src, script string) (lang string, detected bool) {
	if l, sure := storyread.Detect(src); sure {
		return l, true
	}
	if storyread.Has(script) {
		return script, false
	}
	return "en", false
}

// currentReading is the source read, made again when it, the script's
// language or what the script's adaptation block learned changed.
func (s *sourcePane) currentReading() *storyread.Reading {
	key, h := s.readingKey()
	if s.reading == nil || s.readingFor != key {
		lang, _ := readingLanguage(s.src, s.w.language)
		s.reading, s.readingFor = storyread.Read(storyPassages(s.passages), lang, h), key
	}
	return s.reading
}

// readingKey is what the source is read with: the script's language, the
// hints its adaptation block gives (adaptation_learned.go), the source.
func (s *sourcePane) readingKey() (string, storyread.Hints) {
	l, key := &learned{}, ""
	if s.w.textEditor != nil {
		l, key = readLearned(s.w.textEditor.Text())
	}
	return s.w.language + "\x00" + key + "\x00" + s.src, l.hints()
}

// showReading shows what the selected stretch of the source shows (or
// the passage the source's cursor is in), or hides the view without one.
func (s *sourcePane) showReading(picked bool) {
	v := s.view
	if picked {
		v.closed = false
	}
	if !s.selOK || s.sel.Last >= len(s.passages) || s.ref.Origin == sourceNone || s.editing || v.closed {
		v.box.Hide()
		return
	}
	in, out, either, ok := placeWords(s.w.sceneHeaders())
	if !ok {
		in, out, either = "INT.", "EXT.", "INT./EXT."
	}
	v.text.Segments = richMarkdown(readingMarkdown(s.currentReading(), s.sel.First, s.sel.Last, in, out, either), nil) // (pictures.go)
	v.text.Refresh()
	v.box.Show()
	v.box.Refresh()
}

// readingPassages is how many passages of a selection the view reads.
const readingPassages = 6

// mdEscape keeps text from reading as Markdown.
var mdEscape = strings.NewReplacer(`\`, `\\`, "*", `\*`, "_", `\_`, "`", "\\`", "[", `\[`, "]", `\]`, "#", `\#`, "<", `\<`)

// readingMarkdown is what passages [p, last] show, as the view's
// Markdown: the scene the first is in, then who says what, what a camera
// cannot see and the names, of them all (at most readingPassages).
func readingMarkdown(r *storyread.Reading, p, last int, in, out, either string) string {
	last = min(last, p+readingPassages-1, len(r.Passages)-1)
	pr := r.Passages[p]
	sc := r.Scenes[pr.Scene]
	var b strings.Builder
	where := T("in the scene from passage %s", fmt.Sprint(sc.First+1))
	if pr.SceneStart != "" {
		where = T("a scene starts here: %s", pr.SceneStart)
	}
	fmt.Fprintf(&b, T("**Scene** %s\n\n*%s*\n\n"), mdEscape.Replace(sc.Heading(in, out, either)), mdEscape.Replace(where))
	if pl := pr.Place; pl.Place != "" { // it names its own place: what New Scene suggests
		own := storyread.Scene{Setting: pl.Setting, Place: pl.Place, Given: pl.Given, Time: sc.Time}.Heading(in, out, either)
		if own != sc.Heading(in, out, either) {
			fmt.Fprintf(&b, T("**Here** %s\n\n"), mdEscape.Replace(own))
		}
	}
	var lines []storyread.Line
	var flags []storyread.Flag
	var named, places []string
	for q := p; q <= last; q++ {
		pq := r.Passages[q]
		lines, flags = append(lines, pq.Lines...), append(flags, pq.Flags...)
		for _, n := range pq.Names {
			if !slices.Contains(named, n) {
				named = append(named, n)
			}
		}
		for _, n := range pq.Places {
			if !slices.Contains(places, n) {
				places = append(places, n)
			}
		}
	}
	pr.Lines, pr.Flags, pr.Names, pr.Places = lines, flags, named, places
	if len(pr.Lines) > 0 {
		b.WriteString(T("**Who says what**\n\n"))
		for _, l := range pr.Lines {
			who := "?"
			if l.Speaker != "" {
				who = strings.ToUpper(l.Speaker)
			}
			fmt.Fprintf(&b, "- **%s**", mdEscape.Replace(who))
			if l.Manner != "" {
				fmt.Fprintf(&b, " (%s)", mdEscape.Replace(l.Manner))
			}
			fmt.Fprintf(&b, ": %s *(%s)*\n", mdEscape.Replace(shortLine(l.Text)), l.By)
		}
		b.WriteString("\n")
	}
	if len(pr.Flags) > 0 {
		b.WriteString(T("**Not seen on screen**: show it, cut it, or make it voice-over (V.O.)\n\n"))
		for _, f := range pr.Flags {
			fmt.Fprintf(&b, "- *%s*: %s\n", mdEscape.Replace(f.Word), mdEscape.Replace(shortLine(f.Sentence)))
		}
		b.WriteString("\n")
	}
	var names []string
	if len(pr.Names) > 0 {
		names = append(names, "**Named** "+mdEscape.Replace(strings.Join(pr.Names, ", ")))
	}
	if len(pr.Places) > 0 {
		names = append(names, "**Places** "+mdEscape.Replace(strings.Join(pr.Places, ", ")))
	}
	if len(names) > 0 {
		b.WriteString(strings.Join(names, " · ") + "\n\n")
	}
	if len(pr.Lines) == 0 && len(pr.Flags) == 0 && len(names) == 0 {
		b.WriteString(T("*Nothing said, no names, nothing to flag.*\n\n"))
	}
	fmt.Fprintf(&b, T("*Read as %s, by word lists: guesses, not facts.*"), mdEscape.Replace(storyread.Language(r.Lang).Name))
	return b.String()
}

// shortLine is a line or sentence cut to a readable length.
func shortLine(s string) string {
	words := strings.Fields(s)
	if len(words) > 24 {
		return strings.Join(words[:24], " ") + "…"
	}
	return strings.Join(words, " ")
}

// bodyReadingLayout lays out the source pane's body (objects[0]) with the
// reading view under it (objects[1]): the view as tall as its text up to
// readingHeight, at most readingShare of the space, never less than its
// own least; its least is all it adds to the pane's.
type bodyReadingLayout struct{}

func (bodyReadingLayout) MinSize(o []fyne.CanvasObject) fyne.Size {
	b := o[0].MinSize()
	if !o[1].Visible() {
		return b
	}
	r := o[1].MinSize()
	return fyne.NewSize(max(b.Width, r.Width), b.Height+r.Height)
}

func (bodyReadingLayout) Layout(o []fyne.CanvasObject, size fyne.Size) {
	o[0].Move(fyne.NewPos(0, 0))
	if !o[1].Visible() {
		o[0].Resize(size)
		return
	}
	least := o[1].MinSize().Height
	h := least - readingLeast + readingHeight // the header and the text at its full height
	h = min(h, max(least, size.Height*readingShare))
	h = min(h, size.Height)
	o[0].Resize(fyne.NewSize(size.Width, size.Height-h))
	o[1].Move(fyne.NewPos(0, size.Height-h))
	o[1].Resize(fyne.NewSize(size.Width, h))
}

// sourcePaneLayout stacks the pane's top (title, Next and Adapt, the
// prompt, notes; o[0], a vertical scroll) over its body (o[1]). The top
// takes its full height while that leaves the body its minimum, and
// scrolls beyond that, down to topLeast: a long anchor line or note
// never raises the pane's minimum, so it can't push the window (or a
// tiled one's ribbon) out of reach. A question in the top (keep: how far
// down its buttons reach) is shown whole all the same, the body under it
// shorter: its buttons are not hidden under the list.
type sourcePaneLayout struct {
	keep func() float32 // the top's height that must show; 0 none
}

const topLeast = 80

func (sourcePaneLayout) natural(o []fyne.CanvasObject) float32 {
	if s, ok := o[0].(*container.Scroll); ok && s.Content != nil {
		return s.Content.MinSize().Height
	}
	return o[0].MinSize().Height
}

func (l sourcePaneLayout) MinSize(o []fyne.CanvasObject) fyne.Size {
	b := o[1].MinSize()
	t := o[0].MinSize()
	return fyne.NewSize(max(b.Width, t.Width), min(l.natural(o), topLeast)+b.Height)
}

func (l sourcePaneLayout) Layout(o []fyne.CanvasObject, size fyne.Size) {
	n := l.natural(o)
	h := min(n, max(min(n, topLeast), size.Height-o[1].MinSize().Height))
	keep := float32(0)
	if l.keep != nil {
		keep = min(l.keep(), n)
		h = min(max(h, keep), size.Height)
	}
	o[0].Move(fyne.NewPos(0, 0))
	o[0].Resize(fyne.NewSize(size.Width, h))
	if sc, ok := o[0].(*container.Scroll); ok && keep > h && sc.Offset.Y < keep-h { // a pane shorter than the question: scrolled to its buttons
		sc.ScrollToOffset(fyne.NewPos(sc.Offset.X, keep-h))
	}
	o[1].Move(fyne.NewPos(0, h))
	o[1].Resize(fyne.NewSize(size.Width, size.Height-h))
}
