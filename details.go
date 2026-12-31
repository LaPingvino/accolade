// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/lexington/fountain"
	"github.com/LaPingvino/lexington/lex"
)

// View > Statistics: the script as Lexington prints it (in the chosen
// script format), counted: its length, its scenes, how long it plays
// (a page a minute, the screenwriters' rule), and who speaks how much.

// role is a character's part in the script.
type role struct {
	Name     string
	Speeches int
	Words    int
}

// details are the script's statistics.
type details struct {
	Words, Characters int
	// the pages and lines as the PDF prints them (printed_pages.go),
	// without the title page: Lines the rows printed on (the blank ones
	// between the elements too), the two columns of dual dialogue on the
	// same rows; ActionLines and DialogueLines the rows with action, and
	// with names, parentheticals and dialogue
	Pages         int
	Lines         int
	ActionLines   int
	DialogueLines int
	Scenes        int
	Interior      int
	Exterior      int
	Tags          []tag  // scenes by what their headings start with, most first
	Roles         []role // most speeches first
}

// tag is a scene heading start (INT, EXT, BIN, ИНТ, ...) and how many
// scenes have it.
type tag struct {
	Tag    string
	Scenes int
}

// linesAPage is a screenplay page in Courier 12: 55 lines, a minute.
const linesAPage = 55

// withPrinted are the details with the pages and lines printed.
func (d details) withPrinted(c printedCount) details {
	d.Pages, d.Lines, d.ActionLines, d.DialogueLines = c.Pages, c.Rows, c.ActionRows, c.DialogueRows
	return d
}

// insideOutside reports whether a scene heading is inside, outside or
// both, in the language of scenes (its heading starts): the first one
// with a slash pairs them (INT./EXT, BIN./BUI, EN/EKST, ИНТ/НАТ), and a
// heading starting with a slash is both.
func insideOutside(heading string, scenes []string) (in, out bool) {
	word, _, _ := strings.Cut(strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(heading)), "."), " ")
	if strings.Contains(word, "/") {
		return true, true
	}
	clean := func(s string) string { return strings.Trim(s, ". ") }
	word = clean(word)
	for _, s := range scenes {
		if i, o, ok := strings.Cut(strings.ToUpper(s), "/"); ok {
			like := func(half string) bool {
				half = clean(half)
				return half != "" && word != "" && (strings.HasPrefix(word, half) || strings.HasPrefix(half, word))
			}
			return like(i), like(o)
		}
	}
	return false, false
}

// headingTag is the start of a scene heading as written in the script's
// language (scenes: its starts), without its dot; "" for a heading
// without one (forced with a dot).
func headingTag(heading string, scenes []string) string {
	h := strings.ToUpper(strings.TrimSpace(heading))
	best := ""
	for _, s := range scenes {
		t := strings.TrimRight(strings.ToUpper(s), ".")
		if len(t) > len(best) && strings.HasPrefix(h, t) && (len(h) == len(t) || strings.ContainsRune(". -", rune(h[len(t)]))) {
			best = t
		}
	}
	return best
}

// detailsOf are text's counts but its printed ones (withPrinted).
func detailsOf(text string, scenes []string) details {
	var d details
	tags := map[string]int{}
	s := fountain.ParseIn(langFor(scenes), strings.NewReader(text))
	roles := map[string]*role{}
	var speaker *role
	inTitle := false
	speech := lex.OwnSpeech(s) // a speech and its translation are one speech
	for i, l := range s {
		switch l.Type {
		case lex.TypeTitlePage:
			inTitle = true
		case lex.TypeNewPage:
			inTitle = false
		case lex.TypeScene:
			d.Scenes++
			in, out := insideOutside(l.Contents, scenes)
			if in {
				d.Interior++
			}
			if out {
				d.Exterior++
			}
			if t := headingTag(l.Contents, scenes); t != "" {
				tags[t]++
			}
		case lex.TypeSpeaker:
			if !speech[i] {
				speaker = nil
				break
			}
			name := strings.TrimSpace(l.Contents)
			if i := strings.Index(name, "("); i > 0 {
				name = strings.TrimSpace(name[:i])
			}
			if roles[name] == nil {
				roles[name] = &role{Name: name}
			}
			speaker = roles[name]
			speaker.Speeches++
		case lex.TypeDialog:
			if speaker != nil {
				speaker.Words += len(strings.Fields(l.Contents))
			}
		case lex.TypeEmpty, lex.TypeParen:
		default:
			speaker = nil
		}
		if !inTitle && l.Type != fountain.TypeBoneyard {
			d.Words += len(strings.Fields(l.Contents))
			d.Characters += len([]rune(strings.TrimSpace(l.Contents)))
		}
	}
	for _, r := range roles {
		d.Roles = append(d.Roles, *r)
	}
	sort.Slice(d.Roles, func(i, j int) bool {
		if d.Roles[i].Speeches != d.Roles[j].Speeches {
			return d.Roles[i].Speeches > d.Roles[j].Speeches
		}
		return d.Roles[i].Name < d.Roles[j].Name
	})
	for t, n := range tags {
		d.Tags = append(d.Tags, tag{t, n})
	}
	sort.Slice(d.Tags, func(i, j int) bool {
		if d.Tags[i].Scenes != d.Tags[j].Scenes {
			return d.Tags[i].Scenes > d.Tags[j].Scenes
		}
		return d.Tags[i].Tag < d.Tags[j].Tag
	})
	return d
}

func hasTitlePage(s lex.Screenplay) bool {
	return len(s) > 0 && s[0].Type == lex.TypeTitlePage
}

// minutes is how long lines play: a page (55 lines) a minute.
func minutes(lines int) string {
	secs := lines * 60 / linesAPage
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}

// showStatistics shows the script's statistics.
// The pages are the PDF's: counted first when they are not yet (a long
// script takes a moment).
func (w *MainWindow) showStatistics() {
	text := w.textEditor.Text()
	d := detailsOf(text, w.sceneHeaders())
	if _, ok := w.printedFor(text); !ok {
		w.setStatus(T("Laying the pages out…"))
	}
	w.withPrinted(func(c printedCount, ok bool) {
		if !ok { // the estimate (stats.go)
			w.setStatus(T("The pages could not be laid out: their number estimated"))
			e := countsOf(text, w.sceneStarts())
			c = printedCount{Pages: e.stats.Pages, Rows: e.rows}
		}
		w.statisticsDialog(d.withPrinted(c))
	})
}

// statisticsDialog shows the details d.
func (w *MainWindow) statisticsDialog(d details) {
	row := func(label, value string) fyne.CanvasObject {
		v := widget.NewLabel(value)
		v.Alignment = fyne.TextAlignTrailing
		return border(nil, nil, widget.NewLabel(label), v)
	}
	length := widget.NewCard(T("Length"), "", container.NewVBox(
		row(T("Pages"), fmt.Sprint(d.Pages)),
		row(T("Words"), fmt.Sprint(d.Words)),
		row(TC("letters", "Characters"), fmt.Sprint(d.Characters)),
	))
	duration := widget.NewCard(T("Duration"), T("A page a minute"), container.NewVBox(
		row(T("In all (with headings)"), minutes(d.Lines)),
		row(T("Action"), minutes(d.ActionLines)),
		row(T("Dialogue"), minutes(d.DialogueLines)),
	))
	scenes := widget.NewCard(T("Scenes"), "", container.NewVBox(
		row(T("Scenes"), fmt.Sprint(d.Scenes)),
		row(T("Interior"), fmt.Sprint(d.Interior)),
		row(T("Exterior"), fmt.Sprint(d.Exterior)),
	))
	if len(d.Tags) > 0 { // each heading start as written, folded away
		byTag := container.NewVBox()
		for _, t := range d.Tags {
			byTag.Add(row(t.Tag, fmt.Sprint(t.Scenes)))
		}
		scenes.Content.(*fyne.Container).Add(widget.NewAccordion(widget.NewAccordionItem(T("By heading"), byTag)))
	}
	cast := container.NewVBox()
	for _, r := range d.Roles {
		speeches := T("%d speeches", r.Speeches)
		if r.Speeches == 1 {
			speeches = T("1 speech")
		}
		cast.Add(row(r.Name, speeches+", "+TN(r.Words, "%d word", "%d words")))
	}
	if len(d.Roles) == 0 {
		cast.Add(widget.NewLabel(T("No one speaks yet.")))
	}
	roles := widget.NewCard(T("Characters"), "", cast)
	cols := 3
	if c := w.fyneWindow.Canvas().Size(); c.Width > 0 && c.Width < 600 {
		cols = 1 // a phone: the cards one under another, not squeezed
	}
	content := container.NewVScroll(container.NewVBox(
		gridCols(cols, length, duration, scenes), roles))
	dlg := dialog.NewCustom(T("Statistics"), T("Close"), content, w.fyneWindow)
	showDialogSized(w.fyneWindow, dlg, 652, 520)
}
