// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/storyread"
)

// The source pane: the Notes pane's other tab (View > Source), the
// script's source to read, as a reference to stay on track and move
// around in (Joop, adapting "Kredu min, sinjorino!": "It really shouldn't
// work as a todo list"). Any stretch of it can be selected and linked to
// the cursor's part of the script, at any level: an act to a third of
// the novel, a beat to a few paragraphs, a scene to a sentence. The
// cursor's part lights the stretch it adapts, the part around it fainter;
// the source's cursor shows where its words are used in the script, and
// at rest takes the script there (source_view.go). Nothing is counted
// and nothing is owed: what no part adapts is simply not lit.
//
// It shows the source read-only; Edit opens it as text in the pane, and
// Done saves it to its file (the browser too: there is one window, so no
// window of its own). A source changed elsewhere (in another window, by
// another app) is read again when its file's time or size changes, which
// the pane looks at whenever it follows the cursor.

// sourceWidth is how wide the side panel is with the source in it.
const sourceWidth = 320

type sourcePane struct {
	w  *MainWindow
	of docKey // the script it follows (state.go)

	ref      sourceRef // where the source is
	modTime  time.Time
	size     int64
	src      string
	passages []passage
	err      error

	model    *sourceModel
	modelFor string       // the script text the model was made from
	matcher  *linkMatcher // the passages' links found, kept while they stay
	tree     *adaptTree   // the script's parts and the links each holds (adapt_tree.go), for modelFor

	text    *sourceText          // the source as the reader shows it (source_text.go)
	reader  *editor.ScriptEditor // the source to read and select from (source_view.go)
	readerV fyne.CanvasObject    // in its scroll
	here    int                  // the part of the script the cursor is in (tree's), as lit
	hereLit string               // what is lit, for the script text and cursor it was lit for
	sel     srcSpan              // the source's selection (or the cursor's word)
	selOK   bool
	jumping bool     // the cursor (the script's or the source's) is moving because of the other
	settle  *uiTimer // the source's cursor at rest: the script follows it (source_view.go)
	cycle   int      // which of the parts there Go to the Script went to last
	offered int      // the selection's first passage, for the suggestions (-1 none)

	changed  map[int]bool // linked passages changed since they were linked
	base     sourceBase   // what "changed since the script was linked" is measured from (source_base.go)
	linksOf  docKey       // the script hadLinks is of: whether it linked a passage when last looked (linksSeen)
	hadLinks bool
	// linkedSrc is the source's text the script's links were last looked
	// at against (relink.go), for linkedRef; snapWritten the one last kept
	// for the script's next opening
	linkedSrc, snapWritten string
	linkedRef              sourceRef
	linkedScript           string        // the script it was for (another source for it: Choose Source)
	up                     linkUp        // the scenes' guesses (linkup.go)
	linkUpDialog           dialog.Dialog // Link Up the Script… as shown
	seedAsked              bool          // an unwritten script offered to start from the source

	screenplay bool            // the source reads as a screenplay: compared, not adapted (screenplay_source.go)
	sp         *screenplayView // its body

	reading    *storyread.Reading // what the source shows (source_reading.go)
	readingFor string
	view       *readingView
	learned    *learnedView // what Accolade learned (adaptation_learned_view.go)

	peerRead *uiTimer    // a peer's edit of the shared source: read again once they pause (collab_source.go)
	loading  *sourceRead // the source being read in the background

	title    *widget.Label
	info     *bidiLabel
	edit     *widget.Button
	choose   *widget.Button
	where    *widget.Label   // the cursor's part and the stretch of the source it adapts
	link     *widget.Button  // Link: the selection to the cursor's part
	newScene *widget.Button  // New Scene: a scene for the selection
	alone    *widget.Button  // Open Alone: the deepest part using the selection (zoom.go)
	used     *fyne.Container // where the source's cursor is used in the script: a button each
	prompt   *statusPrompt
	editing  bool              // the source open as text in the pane (the window's source document)
	empty    fyne.CanvasObject // no source
	blank    fyne.CanvasObject // a source with no passages yet
	tools    *fyne.Container   // Link, New Scene and where: hidden without a source
	body     *fyne.Container   // the reader, the editor or the empty state
	box      fyne.CanvasObject
}

func newSourcePane(w *MainWindow) *sourcePane {
	s := &sourcePane{w: w, offered: -1, here: -1, ref: sourceRef{Origin: -1}} // none read yet: the first load shows what there is, the empty state too
	s.title = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	s.title.Truncation = fyne.TextTruncateEllipsis
	s.info = wrappedLabel("")
	s.info.SizeName = theme.SizeNameCaptionText
	s.info.Importance = widget.LowImportance
	s.newReader()
	s.edit = widget.NewButtonWithIcon(T("Edit"), theme.DocumentCreateIcon(), s.toggleEdit)
	s.edit.Importance = widget.LowImportance
	fyne.SetAccessibleLabel(s.edit, T("Edit the source as text"))
	s.choose = widget.NewButtonWithIcon("", theme.FolderOpenIcon(), w.chooseSource)
	s.choose.Importance = widget.LowImportance
	fyne.SetAccessibleLabel(s.choose, T("Choose the source…"))
	s.where = widget.NewLabel("")
	s.where.SizeName = theme.SizeNameCaptionText
	s.where.TextStyle.Bold = true
	s.where.Wrapping = fyne.TextWrapWord
	s.link = widget.NewButtonWithIcon(T("Link"), linkIcon, w.linkToSource)
	s.link.Importance = widget.HighImportance
	fyne.SetAccessibleLabel(s.link, T("Link the selected words to the cursor's part of the script (a section, a beat or a scene)"))
	s.newScene = widget.NewButtonWithIcon(T("New Scene"), theme.ContentAddIcon(), w.newSceneFromSource)
	s.newScene.Importance = widget.LowImportance
	fyne.SetAccessibleLabel(s.newScene, T("A new scene for the selected words, after the cursor's scene"))
	s.alone = widget.NewButtonWithIcon(T("Open Alone"), openAloneIcon, w.openAloneFromSource)
	s.alone.Importance = widget.LowImportance
	fyne.SetAccessibleLabel(s.alone, T("Open alone in the script the deepest part that uses the selected words"))
	s.alone.Disable()
	s.used = container.NewHBox()
	s.prompt = newStatusPrompt(s)
	none := wrappedLabel(noSourceText())
	s.empty = container.NewVBox(none, widget.NewButtonWithIcon(T("Choose Source…"), theme.FolderOpenIcon(), w.chooseSource))
	blank := wrappedLabel(T("The source has no text yet. Edit writes it here."))
	s.blank = container.NewVBox(blank)
	s.body = container.NewStack(s.readerV)
	head := border(nil, nil, nil, hbox(s.edit, s.choose), s.title)
	s.tools = container.NewVBox(border(nil, nil, hbox(s.link, s.newScene, s.alone), nil, container.NewHScroll(s.used)), s.where)
	s.view = newReadingView(s)
	s.learned = newLearnedView(s)
	s.sp = newScreenplayView(s)
	topBox := container.NewVBox(head, s.tools, s.prompt.box, s.info, s.learned.box)
	top := container.NewVScroll(topBox)
	s.box = container.New(sourcePaneLayout{keep: func() float32 { return promptBottom(topBox, s.prompt.box) }}, top,
		container.New(bodyReadingLayout{}, s.body, s.view.box))
	return s
}

// promptBottom is how far down the top's box the prompt reaches, shown;
// 0 hidden. Its parts' heights at the top's width: a question wrapped on
// a narrow pane is as tall as it shows.
func promptBottom(top *fyne.Container, prompt fyne.CanvasObject) float32 {
	if !prompt.Visible() {
		return 0
	}
	y := float32(0)
	for _, o := range top.Objects {
		if !o.Visible() {
			continue
		}
		if y > 0 {
			y += theme.Padding()
		}
		y += o.MinSize().Height
		if o == prompt {
			return y
		}
	}
	return 0
}

// layoutTop lays the pane's top and body out again, at the size it has:
// the top's parts (the question, a note) grown or gone since. Only the
// two are placed: nothing in them is refreshed but what changed size.
func (s *sourcePane) layoutTop() {
	if c, ok := s.box.(*fyne.Container); ok && c.Layout != nil && c.Size().Height > 0 {
		c.Layout.Layout(c.Objects, c.Size())
	}
}

// tint is a theme colour, see-through.
func tint(name fyne.ThemeColorName, alpha uint8) color.Color {
	r, g, b, _ := theme.Color(name).RGBA()
	return color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), alpha}
}

// load reads the window's script's source again if it is another one
// now, or it changed: its block in the script, or its file's time or
// size.
func (s *sourcePane) load() { s.loadSource(false) }

// sourceRead is a source read: where it is, its file's time and size,
// its Markdown.
type sourceRead struct {
	ref     sourceRef
	modTime time.Time
	size    int64
	src     string
	err     error
	disk    bool // read from its file (not an open document's text, nor the script's)
}

func (r *sourceRead) same(o *sourceRead) bool {
	return o != nil && r.ref == o.ref && r.modTime.Equal(o.modTime) && r.size == o.size &&
		sameString(r.src, o.src) && (r.err == nil) == (o.err == nil)
}

// backgroundSource is how long a source is (bytes) before it is parted
// into passages in the background: a short one is at once.
const backgroundSource = 64 << 10

// loadSource is load; in the background (the pane follows the cursor), a
// long source is parted into passages in a goroutine, the pane as it was
// meanwhile, and follows again when they are in.
func (s *sourcePane) loadSource(background bool) {
	ref := s.w.sourceRef()
	var mod time.Time
	var size int64
	if ref.Path != "" {
		if st, err := os.Stat(ref.Path); err == nil {
			mod, size = st.ModTime(), st.Size()
		}
	}
	var src string
	var err error
	disk := false
	if open := s.w.srcDoc; ref.Origin == sourceInside || ref.Origin == sourceBundle || open != nil && open.ref == ref { // in memory (an open document's text)
		src, _ = s.w.sourceText(ref)
		if ref == s.ref && sameString(src, s.src) {
			s.loading = nil
			return
		}
	} else {
		if ref == s.ref && mod.Equal(s.modTime) && size == s.size && s.err == nil {
			s.loading = nil
			return
		}
		src, err = s.w.sourceText(ref)
		disk = true
	}
	r := &sourceRead{ref: ref, modTime: mod, size: size, src: src, err: err, disk: disk}
	starts := s.w.sceneStarts()
	if !background || len(src) < backgroundSource {
		s.loading = nil
		if err == nil && screenplayShaped(src, starts) { // compared, not adapted (screenplay_source.go)
			s.useScreenplay(r)
			return
		}
		s.use(r, passagesOf(src))
		return
	}
	if r.same(s.loading) {
		return // being read
	}
	s.loading = r
	type parted struct {
		ps         []passage
		screenplay bool
	}
	inBackground(func() parted { // a long source's shape is read here too: a novel takes a while in some languages
		if err == nil && screenplayShaped(r.src, starts) {
			return parted{screenplay: true}
		}
		return parted{ps: passagesOf(r.src)}
	}, func(p parted) {
		if s.loading != r {
			return // another one since
		}
		s.loading = nil
		if p.screenplay {
			s.useScreenplay(r)
		} else {
			s.use(r, p.ps)
		}
		s.follow()
	})
}

// use shows a source read, parted into passages.
func (s *sourcePane) use(r *sourceRead, ps []passage) {
	defer s.relinkRead(r, s.ref, s.src, ps) // the links looked at again for the source as it is now (relink.go)
	s.screenplay = false
	if (r.ref.Origin == sourceInside) != (s.ref.Origin == sourceInside) {
		s.w.refreshMenu() // Keep Source in the Script (an undo can change it)
	}
	if r.ref != s.ref { // another source: its offers are new, the last one's question gone
		s.up, s.seedAsked = linkUp{}, false
		s.prompt.hide()
		s.base.session = sessionRead{}
	}
	s.ref, s.modTime, s.size, s.src, s.err = r.ref, r.modTime, r.size, r.src, r.err
	s.passages = ps
	s.model, s.modelFor, s.matcher, s.tree = nil, "", nil, nil
	s.reading = nil
	s.showText()
	s.showBody()
	s.showReading(false)
}

// noSourceText is what the pane says without a source: where one comes
// from (the browser has no folder beside the script).
func noSourceText() string {
	t := T("No source yet. Choose the story this script adapts: Markdown, Word, OpenDocument, a web page or text.")
	if !inBrowser {
		t += T(" A Markdown file beside the script with its name (story.md for story.fountain) is its source too.")
	}
	return t
}

// showBody shows the reader, the source's text being edited, or what
// to do without a source.
func (s *sourcePane) showBody() {
	var o fyne.CanvasObject
	s.title.SetText(s.ref.describe())
	s.tools.Show()
	switch {
	case s.ref.Origin == sourceNone:
		s.edit.Hide()
		s.tools.Hide() // nothing to link or go to
		o = s.empty
	case s.editing && s.w.srcDoc != nil:
		o = s.w.srcDoc.view
	case s.screenplay:
		s.edit.Show()
		s.tools.Hide()
		s.title.SetText(T("%s · a screenplay", s.ref.describe()))
		o = s.sp.box
	case !slices.ContainsFunc(s.passages, passage.linkable) && s.err == nil:
		s.edit.Show()
		o = s.blank
	default:
		s.edit.Show()
		o = s.readerV
	}
	if s.err != nil {
		s.setInfo(T("Could not read it: %s", s.err.Error()))
	}
	if len(s.body.Objects) == 0 || s.body.Objects[0] != o {
		s.body.Objects = []fyne.CanvasObject{o}
		s.body.Refresh()
	}
	s.reader.SetOffstage(o != s.readerV)
	s.w.docsOnStage() // the source's editor in sight, or out of it (document.go)
}

// current is the model of the script as it is now, made again if the
// script changed.
func (s *sourcePane) current() *sourceModel {
	text := s.w.textEditor.Text()
	if s.model == nil || !sameString(s.modelFor, text) {
		if s.matcher == nil || !samePassages(s.matcher.ps, s.passages) {
			s.matcher = matcherFor(s.passages)
			defer s.w.textEditor.RedrawMarks() // the chips count the passages again (link_chips.go)
		}
		s.model, s.modelFor = newSourceModelWith(s.matcher, text, s.w.sceneStarts()), text
		s.model.guessEnd = s.guessEnd()
		s.tree = adaptTreeOf(text, s.w.sceneStarts(), s.model.links)
	}
	return s.model
}

// changedIn reports whether a passage the link found is in changed.
func changedIn(changed map[int]bool, mt linkMatch) bool {
	for p := mt.Passages[0]; p <= mt.last(); p++ {
		if changed[p] {
			return true
		}
	}
	return false
}

// samePassages reports whether a and b are the same passages, not
// read again since.
func samePassages(a, b []passage) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

// shown reports whether the source is in sight.
func (s *sourcePane) shown() bool {
	return s.w.paneInSight("source")
}

// follow lights the stretch of the source the cursor's part of the
// script adapts (its own links and those of the parts inside it), and
// fainter the stretch of the part around it that has one; scrolls the
// source there when the cursor came to another part; and says what of
// its links was not found.
func (s *sourcePane) follow() {
	defer s.layoutTop() // the top as tall as what it says now
	s.of = s.w.scriptKey()
	cancel(&s.w.followTimer) // done now
	s.w.learnFromWriting()
	if !s.shown() {
		s.updateGuesses() // the tags beside the script, with the source read already
		return
	}
	s.loadSource(true)
	if s.loading != nil { // being read: the pane follows when it is in
		s.title.SetText(s.loading.ref.describe())
		s.setInfo(T("Reading the source…"))
		return
	}
	if s.screenplay { // compared with the script, not adapted (screenplay_source.go)
		s.followScreenplay()
		return
	}
	s.relinkAgain() // a look at the links dropped (relink.go)
	if s.ref.Origin == sourceNone {
		s.setInfo("")
		s.where.SetText("")
		s.learned.box.Hide()
		s.learned.ok = false
		s.prompt.hide()
		return
	}
	m := s.current()
	s.noteChanges(m)
	s.learned.update(s)
	s.offerStart(m)
	s.updateGuesses()
	line, _ := s.w.textEditor.Buffer().Position(s.w.textEditor.CursorOffset())
	t := s.tree
	k := t.at(line)
	var problems []string
	var names map[string]bool // the source's names, if a link names a file
	for _, i := range t.nodes[k].Links {
		mt := m.matches[i]
		q := "“" + shortQuote(m.links[i].Quote) + "”"
		if f := m.links[i].Ref.File; f != "" {
			if names == nil {
				names = s.w.sourceNames(s.ref)
			}
			if !names[sourceNameKey(f)] {
				problems = append(problems, T("%s names %s, not this script's source: read against it", q, f))
			}
		}
		g, guessed := s.w.linkGuesses[m.links[i].Ref.rawKey()]
		if guessed { // relink.go
			say := q + ": " + g.Why
			if g.Target {
				say += T("; its chip offers to move it there")
			}
			problems = append(problems, say)
		}
		switch mt.Kind {
		case linkFound, linkNear:
			if mt.Kind == linkNear || changedIn(s.changed, mt) {
				problems = append(problems, T("%s: the source changed since it was linked; check it", q))
			}
		case linkAmbiguous:
			problems = append(problems, T("%s fits %d places in the source alike: nothing tells which this adapts", q, len(mt.Passages)))
		case linkMissing:
			if bad := m.links[i].Ref.Bad; bad != "" {
				problems = append(problems, T("A link cannot be read: %s", bad))
			} else if !guessed {
				problems = append(problems, T("%s is not in the source: its words were taken out, or changed past finding", q))
			}
		}
	}
	info := strings.Join(problems, "\n")
	changed := 0
	for _, mt := range m.matches {
		if mt.found() && changedIn(s.changed, mt) {
			changed++
		}
	}
	if changed > 0 {
		info = strings.TrimSpace(info + "\n" + TN(changed, "%d link's words changed since the script was linked: check them, then Relink From Here", "%d links' words changed since the script was linked: check them, then Relink From Here"))
	}
	if a, n := m.count(linkAmbiguous), m.count(linkMissing); a+n > 0 {
		info = strings.TrimSpace(info + T("\nIn the script: %d of %d links ambiguous, %d not found", a, len(m.links), n) + m.warnedWhere())
	}
	s.setInfo(info)
	s.lightHere(k)
	s.showUsed() // the links may have changed under the source's cursor
}

// followPause is how long typing pauses before the source pane follows
// the text: the links are read again then, once.
const followPause = 200 * time.Millisecond

// followSource has the source pane follow the cursor: at once when it
// moves, once after a pause when the text changes (the cursor and the
// text both say they changed on a keystroke).
func (w *MainWindow) followSource() {
	if w.source == nil { // made once shown: it learns from the writing hidden too (follow)
		return
	}
	s := w.source
	rev := w.textEditor.Buffer().Rev()
	edited := rev != w.seenRev
	w.seenRev = rev
	if edited || w.followTimer != nil {
		w.debounce(&w.followTimer, followPause, s.follow)
		return
	}
	s.follow()
}

// setInfo says what the scene's links found; the pane is laid out again
// for the label's new height.
func (s *sourcePane) setInfo(text string) {
	if text == s.info.Text {
		return
	}
	s.info.SetText(text)
	if text == "" {
		s.info.Hide()
	} else {
		s.info.Show()
	}
	if c, ok := s.box.(*fyne.Container); ok {
		c.Refresh()
	}
}

func sameSet(a, b map[int]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

// shortQuote is a link's words cut to a few, for a message. The messages
// quote it in double quotes, so its own double quotes become single ones,
// as a quote inside a quote is written: “‘So you bite, you damned
// brute?’…”, not “"So you bite…"…”.
func shortQuote(q string) string {
	words := strings.Fields(q)
	if len(words) > 6 {
		q = strings.Join(words[:6], " ") + "…"
	}
	return nestedQuotes(q)
}

// nestedQuotes writes a text's double quotes as single ones: a straight
// one opening at a word's start, closing elsewhere.
func nestedQuotes(s string) string {
	if !strings.ContainsAny(s, "\"“”„") {
		return s
	}
	var b strings.Builder
	prev := ' '
	for _, r := range s {
		switch r {
		case '"':
			if unicode.IsSpace(prev) || strings.ContainsRune("([{—–-", prev) {
				r = '‘'
			} else {
				r = '’'
			}
		case '“':
			r = '‘'
		case '”':
			r = '’'
		case '„':
			r = '‚'
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}

// toggleEdit opens the source as text in the pane, or saves it and
// shows it as passages again. The text is the window's source document
// (document.go), the one Open in the Middle puts in the middle.
func (s *sourcePane) toggleEdit() {
	if s.ref.Origin == sourceNone {
		return
	}
	if !s.editing {
		d := s.w.sourceDoc()
		if d == nil {
			return
		}
		s.editing = true
		s.edit.SetText(T("Done"))
		s.edit.SetIcon(theme.ConfirmIcon())
		fyne.SetAccessibleLabel(s.edit, T("Done: save the source"))
		s.showBody()
		s.showReading(false)
		s.w.fyneWindow.Canvas().Focus(d.ed)
		return
	}
	d := s.w.srcDoc
	s.w.relinkAfterEdit(d) // the source edited: its links looked at again (relink.go)
	if err := s.w.closeDoc(d); err != nil {
		showErrorDialog(err, s.w.fyneWindow)
		return
	}
	if s.editing { // no document (another script since): the pane's state alone
		s.endEdit()
	}
}

// endEdit shows the source as passages again (its document saved and
// let go: closeDoc).
func (s *sourcePane) endEdit() {
	s.editing = false
	s.edit.SetText(T("Edit"))
	s.edit.SetIcon(theme.DocumentCreateIcon())
	fyne.SetAccessibleLabel(s.edit, T("Edit the source as text"))
	s.modTime = time.Time{} // read again
	s.load()
	s.showBody()
	s.follow()
}

// focusTarget is what takes the keyboard in the pane.
func (s *sourcePane) focusTarget() fyne.Focusable {
	if s.editing && s.w.srcDoc != nil {
		return s.w.srcDoc.ed
	}
	return s.reader
}

// sourcePane is the Notes pane's source tab, made when first wanted.
func (w *MainWindow) sourcePane() *sourcePane {
	if w.source == nil {
		w.source = newSourcePane(w)
	}
	return w.source
}

// chooseSource is Adaptation > Choose Source…: a story to be the script's
// source, kept by Accolade (source_file.go) and remembered for it.
func (w *MainWindow) chooseSource() {
	exts := append([]string{".md", ".markdown", ".txt", ".docx", ".odt", ".html", ".htm", ".xhtml"}, screenplaySourceExts...)
	w.chooseFile(exts, func(path string) { w.chooseSourceFile(path) })
}

// screenplaySourceExts are the screenplays Choose Source reads as one
// (screenplay_source.go): the script being fixed up was made from it.
var screenplaySourceExts = append([]string{".fountain", ".fdx", ".pdf"}, otherFormatExts()...)

// chooseSourceFile makes path the script's source: converted in the
// background (a Word novel took seconds in the browser), then kept for
// the script it was chosen for, if the window still has that one. A
// screenplay (Fountain, Final Draft, a PDF) is read as one.
func (w *MainWindow) chooseSourceFile(path string) {
	type read struct {
		md  string
		err error
	}
	w.sourceGen++
	gen, script, bundle := w.sourceGen, w.currentFile, w.bundle
	var pages string // a PDF's, as printed (screenplay_pages.go)
	took := func(path, md string, err error) {
		if w.takeChosenSource(gen, script, bundle, path, md, err) {
			w.keepSourcePages(pages)
			w.showSource()
			if w.bundle != nil {
				w.setStatus(T("Source: %s, put in %s", filepath.Base(path), filepath.Base(w.bundle.Path)))
			} else {
				w.setStatus(T("Source: %s, kept by Accolade", filepath.Base(path)))
			}
		}
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch {
	case ext == ".pdf": // a screenplay's PDF, as File > Import reads one (its scans asked about)
		lang := languageOf(path)
		readAs := func(chosen string, ocrText bool) {
			scenes := allSceneHeaders()
			if chosen != "" {
				scenes = sceneHeaders(chosen)
			}
			w.readPDFInBackground(path, T("the source"), func(ctx context.Context, progress func(done, pages int)) (string, []string, error) {
				text, skipped, err := importPDF(ctx, path, scenes, chosen, ocrText, false, progress) // a source is read, not settled
				if err == nil {
					pages = pdfPagesText(path)
				}
				return text, skipped, err
			}, func(text string) { took(fountainName(path), screenplaySourceText(w, text, path), nil) })
		}
		w.readPDFAsking(path, lang, readAs, func() { readAs(lang, false) })
		return
	case slices.Contains(screenplaySourceExts, ext):
		oc, err := w.readOutside(path)
		if err != nil {
			took(path, "", err)
			return
		}
		took(fountainName(path), screenplaySourceText(w, oc.text, path), nil)
		return
	}
	w.setStatus(T("Reading %s…", filepath.Base(path)))
	inBackground(func() read {
		md, _, _, err := toMarkdown(path)
		return read{md, err}
	}, func(r read) { took(path, r.md, r.err) })
}

// fountainName is a screenplay source's name as Accolade keeps it.
func fountainName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) + ".fountain"
}

// screenplaySourceText is a screenplay read to be a source, as the
// editor has a script's text; one that does not read as a screenplay
// (a novel's PDF) is said so.
func screenplaySourceText(w *MainWindow, text, path string) string {
	text = withoutIndents(text, w.sceneStarts())
	if !screenplayShaped(text, w.sceneStarts()) {
		w.setStatus(T("%s does not read as a screenplay: its text is the source, as passages", filepath.Base(path)))
	}
	return text
}

// takeChosenSource makes what Choose Source read the script's source, if
// it is still for the script it was chosen for (gen: no later Choose
// Source; the same file and bundle open) and could be read.
func (w *MainWindow) takeChosenSource(gen int, script string, bundle *textBundle, path, md string, err error) bool {
	if gen != w.sourceGen {
		return false // another one chosen since
	}
	if w.currentFile != script || w.bundle != bundle {
		w.setStatus(T("Another script is open now: %s was not made its source", filepath.Base(path)))
		return false
	}
	if err == nil {
		defer w.scriptChange()() // the views follow the new source (state.go)
		// the source open as a document is the one replaced: written to
		// its home first, and its middle tab opened again on the new one
		// (in a bundle the home stays the same: the tab kept the old text,
		// which the pane read, and an edit there was saved over the new)
		tab := w.mid.has("source")
		if tab {
			w.closeMiddle("source")
		}
		if err = w.closeDoc(w.srcDoc); err == nil {
			err = w.useSourceText(path, md)
		}
		if err == nil && tab {
			if w.source != nil {
				w.source.ref = sourceRef{Origin: -1} // read again
			}
			w.openMiddle("source") // in front: showSource shows the new source
		}
	}
	if err != nil {
		showErrorDialog(fmt.Errorf(T("could not use %s as the source: %v"), filepath.Base(path), err), w.fyneWindow)
		return false
	}
	return true
}

// showSource shows the source pane, the source read again.
func (w *MainWindow) showSource() {
	s := w.sourcePane()
	s.ref = sourceRef{Origin: -1} // read again
	if !s.shown() {
		w.showPane("source", true)
	}
	s.follow()
}

// saveSourceAs is Adaptation > Save Source As…: the source, wherever it is
// kept, written out as Markdown (the browser downloads it).
func (w *MainWindow) saveSourceAs() {
	r := w.sourceRef()
	if r.Origin == sourceNone {
		w.setStatus(T("No source: %s", w.sourceWhere()))
		return
	}
	md, err := w.sourceText(r)
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	name := w.sourceName(r)
	if inBrowser {
		p := filepath.Join("/files", name)
		if err := os.MkdirAll("/files", 0o755); err == nil {
			err = os.WriteFile(p, []byte(md), 0o644)
		}
		if err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		offerDownload(p)
		return
	}
	d := dialog.NewFileSave(func(c fyne.URIWriteCloser, err error) {
		if err != nil || c == nil {
			return
		}
		p := c.URI().Path()
		c.Close()
		if err := writeFileAtomic(p, []byte(md)); err != nil {
			showErrorDialog(fmt.Errorf(T("could not save the source: %v"), err), w.fyneWindow)
			return
		}
		w.setStatus(T("Source saved as %s", filepath.Base(p)))
	}, w.fyneWindow)
	d.SetFileName(name)
	d.Show()
}

// toggleSourceInside is Adaptation > Keep Source in the Script: the source
// moved into the script's end as a boneyard block, or out of it again.
func (w *MainWindow) toggleSourceInside() {
	in := w.sourceRef().Origin != sourceInside
	d := w.srcDoc
	if d != nil { // open: what is being written moves with it, its home moving (not going)
		if err := d.store(); err != nil {
			showErrorDialog(err, w.fyneWindow)
			return
		}
		d.moving = true
	}
	err := w.keepSourceInside(in)
	if d != nil {
		d.moving = false
		if w.srcDoc == d {
			d.rehome() // kept where the source is now
		}
	}
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	if in {
		w.setStatus(T("The source is kept in the script now, at its end"))
	} else {
		w.setStatus(T("The source is kept by Accolade now, out of the script"))
	}
	if w.source != nil {
		w.source.follow()
	}
	w.shareSourceAnew() // shared: in the script now, or out of it in a Doc of its own (collab_source.go)
}

// showLearned is Adaptation > What Accolade Learned…: the source pane,
// with its list of what was learned open.
func (w *MainWindow) showLearned() {
	if w.markdown {
		return
	}
	s := w.sourcePane()
	if !s.shown() {
		w.showPane("source", true)
	}
	if w.sourceRef().Origin == sourceNone {
		w.setStatus(T("No source: %s", w.sourceWhere()))
		return
	}
	s.learned.update(s)
	if s.learned.n == 0 {
		w.setStatus(T("Accolade has learned nothing from your writing yet"))
		return
	}
	s.learned.open = true
	s.learned.layout()
}

// noteChanges finds the linked passages changed since they were linked:
// linked nearly (the quoted words changed), or their words other than
// the base's (source_base.go); and tells the stages whether the script
// links its source (the first link locks it).
func (s *sourcePane) noteChanges(m *sourceModel) {
	changed := map[int]bool{}
	diff := s.baseDiff()
	found := false
	for _, mt := range m.matches {
		if !mt.found() {
			continue
		}
		found = true
		for p := mt.Passages[0]; p <= mt.last(); p++ {
			if diff[p] || mt.Kind == linkNear {
				changed[p] = true
			}
		}
	}
	s.linksSeen(found)
	if !sameSet(changed, s.changed) {
		s.changed = changed
		s.w.refreshMenu() // Relink From Here
	}
}
