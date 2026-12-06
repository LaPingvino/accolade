// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/lexington/lex"
)

// The breakdown in the window (breakdown.go has the file and the
// anchors): tagging the words selected (Production > Tag Selection…, the
// editor's right click or long press, the Production pane's Tag button),
// Untag, the tagged words drawn in their category's colour and
// underlined (Production > Show Tagged Words), found again 400 ms after
// typing pauses (as the revision marks are: never per key).

// breakdownState is the script's breakdown and its tags as found in a
// text.
type breakdownState struct {
	key  string // what the file was read for (breakdownKey)
	file breakdownFile
	err  error

	text   string // the text the tags were found in
	bt     *bdText
	placed []placed
	inks   map[int][]editor.Ink // in the categories' own colours

	shown   map[int][]editor.Ink // as drawn: mixed with the theme's text colour
	shownFg color.Color          // the text colour they are mixed with
}

// breakdownHiddenPref hides the tagged words' colours in the editor.
const breakdownHiddenPref = "breakdown-tags-hidden"

// breakdownKey is what the file is read again for: another script, or an
// import (breakdownGen).
func (w *docFile) breakdownKey() string {
	return w.revisionKey() + fmt.Sprintf("|%d", w.breakdownGen)
}

// breakdownNow is the script's breakdown, read again if need be.
func (w *docFile) breakdownNow() *breakdownFile {
	if key := w.breakdownKey(); w.breakdown.key != key {
		f, err := readBreakdown(w.extrasHome())
		w.breakdown = breakdownState{key: key, file: f, err: err}
	}
	return &w.breakdown.file
}

// scheduleBreakdown finds the tags again once typing pauses.
func (w *MainWindow) scheduleBreakdown() {
	if w.markdown || w.textEditor == nil {
		return
	}
	w.debounce(&w.breakdownTimer, revisionPause, w.updateBreakdown)
}

// updateBreakdown finds the tags in the text (in the background) and
// shows them.
func (w *MainWindow) updateBreakdown() {
	if w.markdown || w.textEditor == nil {
		return
	}
	w.followSceneNumbers() // an Undo of Renumber, say
	f := w.breakdownNow()
	text, starts, key := w.textEditor.Text(), w.sceneStarts(), w.breakdown.key
	if len(f.Tags) == 0 && len(f.Done) == 0 && !w.productionShowsBreakdown() {
		if w.breakdown.inks != nil {
			w.breakdown.inks = nil
			w.textEditor.RedrawMarks()
		}
		w.breakdown.text, w.breakdown.bt, w.breakdown.placed = text, nil, nil
		return
	}
	file := *f
	file.Tags = append([]bdTag(nil), f.Tags...)
	w.breakdownRun++
	run := w.breakdownRun
	type found struct {
		bt     *bdText
		placed []placed
		inks   map[int][]editor.Ink
	}
	inBackground(func() found {
		bt := readBdText(text, starts)
		ps := bt.place(&file)
		return found{bt, ps, inksOf(bt, &file, ps, func(c lex.TagCategory) color.Color {
			if r, g, b, ok := parseHexRGB(c.Color); ok {
				return color.NRGBA{R: r, G: g, B: b, A: 0xff}
			}
			return nil
		})}
	}, func(r found) {
		if run != w.breakdownRun || key != w.breakdown.key {
			return // a later text's are coming
		}
		w.breakdown.text, w.breakdown.bt, w.breakdown.placed, w.breakdown.inks = text, r.bt, r.placed, r.inks
		w.breakdown.shown = nil
		w.textEditor.RedrawMarks()
		w.productionFollow()
	})
}

// breakdownNowFound is the breakdown found in the text as it is now
// (found at once if the last finding is of another text).
func (w *MainWindow) breakdownNowFound() (*breakdownFile, *bdText, []placed) {
	text := w.textEditor.Text()
	if w.breakdown.bt == nil || !sameString(w.breakdown.text, text) {
		w.followSceneNumbers()
	}
	return w.breakdownFound(text)
}

// breakdownFound is the breakdown found in text (found at once if the
// last finding is of another text).
func (w *docFile) breakdownFound(text string) (*breakdownFile, *bdText, []placed) {
	f := w.breakdownNow()
	if w.breakdown.bt == nil || !sameString(w.breakdown.text, text) {
		bt := readBdText(text, w.sceneStarts())
		w.breakdown.text, w.breakdown.bt, w.breakdown.placed = text, bt, bt.place(f)
	}
	return f, w.breakdown.bt, w.breakdown.placed
}

// breakdownInksShown are the editor's inks (its Inks).
func (w *MainWindow) breakdownInksShown() map[int][]editor.Ink {
	// production's colours, unless Show Tagged Words is off; the tags are kept
	if w.settings != nil && w.settings.GetBoolean(breakdownHiddenPref) || w.breakdown.inks == nil {
		return nil
	}
	fg := w.textEditor.Theme().Color(theme.ColorNameForeground, fyne.CurrentApp().Settings().ThemeVariant())
	if w.breakdown.shown == nil || w.breakdown.shownFg != fg { // mixed again only for another theme
		shown := make(map[int][]editor.Ink, len(w.breakdown.inks))
		for line, ks := range w.breakdown.inks {
			out := make([]editor.Ink, len(ks))
			for i, k := range ks {
				out[i] = k
				if k.Color == nil {
					out[i].Color = fg
				} else {
					out[i].Color = mixInk(k.Color, fg)
				}
			}
			shown[line] = out
		}
		w.breakdown.shown, w.breakdown.shownFg = shown, fg
	}
	return w.breakdown.shown
}

// toggleBreakdownTags is Production > Show Tagged Words.
func (w *MainWindow) toggleBreakdownTags() {
	if w.settings == nil {
		return
	}
	w.settings.SetBoolean(breakdownHiddenPref, !w.settings.GetBoolean(breakdownHiddenPref))
	_ = w.settings.Save()
	w.updateBreakdown()
	w.textEditor.RedrawMarks()
	w.refreshMenu()
}

// saveBreakdown writes the breakdown where the script's extras are, and
// shows it again; shared, the peers get what changed (collab_extras.go).
func (w *MainWindow) saveBreakdown() {
	if f := w.breakdownNow(); w.breakdown.err == nil {
		w.shareBreakdownChange(f)
	}
	w.storeBreakdown()
}

// storeBreakdown writes the breakdown as it is, and shows it again.
func (w *MainWindow) storeBreakdown() {
	written, err := w.keepBreakdown(w.writeExtra)
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
	}
	if !written {
		return
	}
	if p := w.charsPane; p != nil { // and the Characters pane's cast numbers
		p.castOf = ""
		p.readCast(w.textEditor.Text())
	}
	w.updateBreakdown()
	w.productionFollow()
}

// keepBreakdown writes the breakdown as it is with write (where the
// script's extras are: the window's, or a terminal's writeExtraJSON),
// never over one that could not be read (written: false).
func (w *docFile) keepBreakdown(write func(rel string, v any) error) (written bool, err error) {
	f := w.breakdownNow()
	if err := w.breakdown.err; err != nil { // never written over what could not be read
		w.breakdown.key = "" // read again next time
		return false, fmt.Errorf(T("the breakdown could not be read, so it is not written over (%v): "+
			"mend or move %s first"), err, breakdownName)
	}
	f.Version = 1
	if err = write(breakdownName, f); err != nil {
		err = fmt.Errorf(T("could not keep the breakdown: %v"), err)
	}
	w.breakdown.key = w.breakdownKey() // a kept copy made for it: the same breakdown
	w.breakdown.bt = nil
	w.schedule.measuredFor = "" // the strips' cast measured again (a silent one tagged)
	return true, err
}

// tagSelectionAs tags the words selected (or at the cursor) as an
// element of category.
func (w *MainWindow) tagSelectionAs(category string) {
	w.tagSelectionNamed(category, "")
}

// tagSelectionNamed is tagSelectionAs, the element given a short name
// for the lists and reports ("": as it is, the words if new).
func (w *MainWindow) tagSelectionNamed(category, short string) {
	if w.markdown || w.textEditor == nil {
		return
	}
	f, bt, _ := w.breakdownNowFound()
	start, end := w.textEditor.Buffer().Selection()
	i, j := bt.wordRange(start, end)
	if i == j && bt.inNote(start, end) {
		w.setStatus(T("Tags go on the script's words, not a note's or a source link's"))
		return
	}
	if i == j {
		w.setStatus(T("Select the words to tag (or put the cursor in a word)"))
		return
	}
	if bt.sceneOf[i] < 0 {
		w.setStatus(T("Tags go in a scene: these words are before the first"))
		return
	}
	if l1, _ := bt.lineCol(bt.words[i].start); func() bool { l2, _ := bt.lineCol(bt.words[j-1].start); return l1 != l2 }() {
		w.setStatus(T("Tag words on one line"))
		return
	}
	e, added := f.tagWords(bt, i, j, category)
	renamed := strings.TrimSpace(short) != "" && f.setShort(e.ID, short)
	if el, ok := f.element(e.ID); ok {
		e = el
	}
	w.lastTagCategory = e.Category
	if !added && !renamed {
		w.setStatus(T("%q is tagged as %s here already", e.shown(), e.Category))
		return
	}
	w.saveBreakdown()
	scene := bt.scenes[bt.sceneOf[i]].label
	if added {
		w.setStatus(T("Tagged %q as %s in scene %s", e.shown(), e.Category, scene))
	} else {
		w.setStatus(T("Renamed to %q", e.shown()))
	}
}

// untagSelection takes away the tags on the words selected (or at the
// cursor).
func (w *MainWindow) untagSelection() {
	if w.scriptAway(T("Untag")) { // another middle tab in front (middle.go)
		return
	}
	if w.markdown || w.textEditor == nil {
		return
	}
	f, bt, _ := w.breakdownNowFound()
	start, end := w.textEditor.Buffer().Selection()
	if n := f.untag(bt, start, end); n > 0 {
		w.saveBreakdown()
		w.setStatus(T("Untagged %s", TN(n, "%d tag", "%d tags")))
		return
	}
	w.setStatus(T("No tag here"))
}

// tagsAt are the tags placed over the cursor or selection.
func (w *MainWindow) tagsAt() []placed {
	_, _, ps := w.breakdownNowFound()
	start, end := w.textEditor.Buffer().Selection()
	var out []placed
	for _, p := range ps {
		if !p.lost && ((start == end && p.start <= start && start <= p.end) || (start != end && p.end > start && p.start < end)) {
			out = append(out, p)
		}
	}
	return out
}

// showTagMenu is the editor's right click (a long press): tag as the
// category last used, tag as another, untag; the clipboard and a note
// (a Markdown document's: those alone).
func (w *MainWindow) showTagMenu(at fyne.Position) {
	items := w.menuItems(commands().context, w.cmdEnv())
	showMenuAt(fyne.NewMenu("", items...), w.fyneWindow.Canvas(), at)
}

// tagAsLastItems are the context menu's Tag as (the category tagged
// last), if one was.
func (w *MainWindow) tagAsLastItems() []*fyne.MenuItem {
	c := w.lastTagCategory
	if c == "" || w.markdown {
		return nil
	}
	return []*fyne.MenuItem{fyne.NewMenuItem(T("Tag as %s", c), func() { w.tagSelectionAs(c) })}
}

// untagHereItems are the context menu's Untag, one for each tag at the
// cursor or in the selection.
func (w *MainWindow) untagHereItems() []*fyne.MenuItem {
	if w.markdown {
		return nil
	}
	var items []*fyne.MenuItem
	for _, p := range w.tagsAt() {
		items = append(items, fyne.NewMenuItem(T("Untag %q (%s)", p.element.shown(), p.element.Category), func() {
			f := w.breakdownNow()
			if f.untag(w.breakdown.bt, p.start, p.end) > 0 {
				w.saveBreakdown()
			}
		}), fyne.NewMenuItem(T("Rename %q…", p.element.shown()), func() { w.renameElement(p.element.ID) }))
	}
	return items
}

// renameElement asks for an element's short name, the name the lists
// and reports give it (empty: the words tagged).
func (w *MainWindow) renameElement(id string) {
	f := w.breakdownNow()
	e, ok := f.element(id)
	if !ok {
		return
	}
	entry := widget.NewEntry()
	entry.SetText(e.shown())
	entry.SetPlaceHolder(e.Name)
	d := dialog.NewForm(T("Rename Element"), T("Rename"), T("Cancel"), []*widget.FormItem{
		widget.NewFormItem(T("Name"), entry),
		widget.NewFormItem("", note(T("In the element lists and breakdown sheets. The tags stay on their words: “%s”.", e.Name))),
	}, func(ok bool) {
		if ok {
			w.setElementShort(id, entry.Text)
		}
	}, w.fyneWindow)
	entry.OnSubmitted = func(string) { d.Submit() }
	d.Resize(fitDialog(w.fyneWindow, 420+dialogMargin, 220+dialogMargin))
	d.Show()
	w.fyneWindow.Canvas().Focus(entry)
}

// setElementShort gives an element its short name ("": the words).
func (w *MainWindow) setElementShort(id, short string) {
	f := w.breakdownNow()
	if !f.setShort(id, short) {
		return
	}
	w.saveBreakdown()
	if e, ok := f.element(id); ok {
		w.setStatus(T("Renamed to %q", e.shown()))
	}
}

// setIntroduced counts a name introduced in capitals in a scene's action
// as its cast, or not (breakdown_cast.go).
func (w *MainWindow) setIntroduced(name string, sc int, cast bool) {
	f, bt, _ := w.breakdownNowFound()
	if sc < 0 || sc >= len(bt.scenes) {
		return
	}
	f.setIntroduced(name, bt.scenes[sc], cast)
	w.saveBreakdown()
	if cast {
		w.setStatus(T("%s counts as cast in scene %s", name, bt.scenes[sc].label))
	} else {
		w.setStatus(T("%s is not cast in scene %s", name, bt.scenes[sc].label))
	}
}

// clipboard is the app's clipboard.
func (w *MainWindow) clipboard() fyne.Clipboard {
	if a := fyne.CurrentApp(); a != nil {
		return a.Clipboard()
	}
	return nil
}

// ownCategoryColours are the colours new categories get, in turn.
var ownCategoryColours = []string{"#C71585", "#2F4F4F", "#FF8C00", "#4B0082", "#556B2F", "#8B008B", "#00688B"}

// tagPicker is the category picker of Tag Selection…: a filter (or a new
// category's name) and the categories, the last used first. A tap tags.
type tagPicker struct {
	w      *MainWindow
	d      dialog.Dialog
	filter *widget.Entry
	name   *widget.Entry // the element's short name ("": the words)
	list   *fyne.Container
	words  string
}

// showTagPicker is Production > Tag Selection….
func (w *MainWindow) showTagPicker() {
	if w.scriptAway(T("Tag Selection")) { // another middle tab in front (middle.go)
		return
	}
	if w.markdown || w.textEditor == nil {
		return
	}
	_, bt, _ := w.breakdownNowFound()
	start, end := w.textEditor.Buffer().Selection()
	i, j := bt.wordRange(start, end)
	if i == j {
		w.setStatus(T("Select the words to tag (or put the cursor in a word)"))
		return
	}
	tp := &tagPicker{w: w, words: string(bt.runes[bt.words[i].start:bt.words[j-1].end])}
	tp.filter = widget.NewEntry()
	tp.filter.SetPlaceHolder(T("Filter, or a new category's name"))
	tp.filter.OnChanged = func(string) { tp.fill() }
	tp.filter.OnSubmitted = func(string) { tp.pickFirst() }
	tp.list = container.NewVBox()
	tp.fill()
	words := strings.Join(strings.Fields(tp.words), " ")
	tp.name = widget.NewEntry()
	tp.name.SetPlaceHolder(T("Its name in the reports: %s", words))
	tp.name.OnSubmitted = func(string) { tp.pickFirst() }
	head := wrappedLabel(T("Tag %q as", words))
	content := border(container.NewVBox(head, tp.filter), labelled(T("Name:"), tp.name), nil, nil, container.NewVScroll(tp.list))
	tp.d = dialog.NewCustom(T("Tag Selection"), T("Cancel"), content, w.fyneWindow)
	tp.d.Resize(fitDialog(w.fyneWindow, 380+dialogMargin, 560+dialogMargin))
	tp.d.Show()
	w.lastPicker = tp
	if !w.narrow { // on a phone the keyboard would cover the list
		w.fyneWindow.Canvas().Focus(tp.filter)
	}
}

// fill lists the categories that match the filter (and the new one it
// names).
func (tp *tagPicker) fill() {
	f := tp.w.breakdownNow()
	q := strings.ToLower(strings.TrimSpace(tp.filter.Text))
	var objs []fyne.CanvasObject
	cats := f.categories()
	if last := tp.w.lastTagCategory; last != "" { // the last used first
		for k, c := range cats {
			if c.Name == last {
				cats = append([]lex.TagCategory{c}, append(cats[:k:k], cats[k+1:]...)...)
				break
			}
		}
	}
	exact := false
	for _, c := range cats {
		if q != "" && !strings.Contains(strings.ToLower(c.Name), q) {
			continue
		}
		exact = exact || strings.EqualFold(c.Name, q)
		objs = append(objs, tp.button(c.Name, c.Color, func() { tp.pick(c.Name) }))
	}
	if q != "" && !exact {
		name := strings.TrimSpace(tp.filter.Text)
		objs = append(objs, tp.button(T("New category “%s”", name), "", func() { tp.pick(name) })) // made by tagWords
	}
	tp.list.Objects = objs
	tp.list.Refresh()
}

// button is a category's row: its colour and its name.
func (tp *tagPicker) button(name, col string, tap func()) fyne.CanvasObject {
	b := widget.NewButton(name, tap)
	b.Alignment = widget.ButtonAlignLeading
	sw := canvas.NewRectangle(color.Transparent)
	if r, g, bl, ok := parseHexRGB(col); ok {
		sw.FillColor = color.NRGBA{R: r, G: g, B: bl, A: 0xff}
	}
	sw.SetMinSize(fyne.NewSize(6, 0))
	return border(nil, nil, sw, nil, b)
}

// pickFirst is Enter: the first category listed.
func (tp *tagPicker) pickFirst() {
	if len(tp.list.Objects) == 0 {
		return
	}
	if b, ok := tp.list.Objects[0].(*fyne.Container).Objects[0].(*widget.Button); ok {
		b.OnTapped()
	}
}

func (tp *tagPicker) pick(category string) {
	tp.d.Hide()
	tp.w.tagSelectionNamed(category, tp.name.Text)
}
