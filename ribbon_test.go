// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/tooltip"
)

// ribbonWindow is w in Ribbon mode.
func ribbonOnFor(t *testing.T, w *MainWindow) *ribbonBar {
	t.Helper()
	old := pandocPath // the goldens have pandoc's items (CI's runners have no pandoc)
	pandocPath = func() string { return "/usr/bin/pandoc" }
	t.Cleanup(func() { pandocPath = old })
	w.settings.SetString(lookPref, "ribbon")
	t.Cleanup(func() {
		w.settings.SetString(lookPref, "menus")
		w.settings.SetString(ribbonOrderPref(true), "") // the lock's last choices (the settings are the process's)
		w.settings.SetString(ribbonOrderPref(false), "")
		w.settings.SetBoolean(quickRowPref, false)
	})
	w.applyEditorSettings()
	if !w.ribbonShown() {
		t.Fatal("the ribbon does not show")
	}
	return w.ribbon
}

// dumpRibbon is the ribbon as it shows: the tabs, the one chosen, and
// its groups' buttons (L: large, T: an icon alone), greyed or checked.
func dumpRibbon(r *ribbonBar) string {
	var b strings.Builder
	var tabs []string
	for _, t := range r.shownTabs() {
		name := t.title
		if t.selected {
			name = "[" + name + "]"
		}
		tabs = append(tabs, name)
	}
	b.WriteString("tabs: " + strings.Join(tabs, " ") + "\n")
	for _, o := range r.groupBox.Objects {
		c, ok := o.(*fyne.Container)
		if !ok || len(c.Objects) < 2 {
			continue
		}
		var launcher fyne.CanvasObject // a group's corner button (groupLauncher)
		under := c.Objects[1]
		if cap, ok := under.(*fyne.Container); ok {
			under, launcher = cap.Objects[0], cap.Objects[1]
		}
		title := under.(*widget.Label).Text
		b.WriteString("## " + title + "\n")
		var walk func(o fyne.CanvasObject)
		walk = func(o fyne.CanvasObject) {
			switch x := o.(type) {
			case *ribbonButton:
				size := "S"
				if x.large {
					size = "L"
				}
				if x.compact {
					size = "T" // an icon alone in a row of them
				}
				line := fmt.Sprintf("  %s %s", size, x.label)
				if x.mark != "" {
					line += " mark=" + x.mark
				} else {
					line += " icon=" + resourceName(x.icon)
				}
				if x.keys != "" {
					line += " keys (" + x.keys + ")" // as keysRe has them
				}
				if x.disabled {
					line += " (disabled)"
				}
				if x.checked {
					line += " (checked)"
				}
				line += " name=" + x.AccessibilityLabel()
				b.WriteString(line + "\n")
			case *widget.Select:
				b.WriteString("  select " + fyne.AccessibleLabel(x) + "\n")
			case *fyne.Container:
				for _, k := range x.Objects {
					walk(k)
				}
			}
		}
		walk(c.Objects[0])
		if launcher != nil {
			walk(launcher)
		}
	}
	return b.String()
}

// ribbonGolden compares (or, with UPDATE_RIBBON_GOLDEN=1, writes) a
// golden file of testdata/ribbon.
func ribbonGolden(t *testing.T, name, got string) {
	t.Helper()
	p := filepath.Join("testdata", "ribbon", name+".golden")
	if os.Getenv("UPDATE_RIBBON_GOLDEN") != "" {
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	w := onThisSystem(ribbonMoves(name, strings.ReplaceAll(string(want), "\r\n", "\n"))) // the golden has Linux's keys
	if w != got {
		t.Errorf("%s differs from the golden:\n%s", name, lineDiff(w, got))
	}
}

// ribbonMoves are the changes made to the ribbon since its goldens were
// written, applied to them as the commands' moves are
// (commands_golden_test.go): the goldens stay as written.
func ribbonMoves(name, golden string) string {
	// the Writer/Production switch gone (production model step 3): File's
	// Adapt group has no More (it held Start Production and Back to
	// Writing)
	if name == "screenplay-file" {
		golden = strings.Replace(golden, "  T More Adapt icon=foreground_more-horizontal.svg name=More Adapt: the group's other commands and its settings, on a tab\n", "", 1)
	}
	// Import as Version… (production model step 2b) after Record as Sent
	// Out… on the Versions tab
	if strings.HasSuffix(name, "-versions") || strings.HasSuffix(name, "-versions-flexible") {
		golden = strings.Replace(golden, "name=Record as Sent Out…\n", "name=Record as Sent Out…\n  S Import Version icon=foreground_upload.svg name=Import as Version…\n", 1)
		// Add a Document… (versions_documents.go) after it
		golden = strings.Replace(golden, "name=Import as Version…\n", "name=Import as Version…\n  S Add Document icon=foreground_file-application.svg name=Add a Document…\n", 1)
	}
	// import notes on the Revision tab (revision_doubts.go): Show >
	// Import and Take (a screenplay's), the narrow ones of Item in a
	// column of their own, Keep Reading behind its launcher; the Import
	// Notes pane in All at Once, Dismissed in Doc behind its launcher;
	// Insert Beats / Structure shorter there; Step's buttons all large
	if strings.HasSuffix(name, "-revision") {
		md := strings.HasPrefix(name, "markdown")
		line := func(kind, label, icon, name string) string {
			return "  " + kind + " " + label + " icon=" + icon + " name=" + name + "\n"
		}
		dismiss := line("S", "Dismiss", "foreground_visibility-off.svg (disabled)", "Dismiss Item")
		done := line("S", "Done", "foreground_check.svg (disabled)", "Mark To-do Done")
		restore := line("S", "Restore", "foreground_content-undo.svg (disabled)", "Restore Cut")
		newScene := line("S", "New Scene", "foreground_content-add.svg (disabled)", "New Scene from Beat")
		edit := line("S", "Edit", "foreground_document-create.svg (disabled)", "Edit Item")
		more := func(group string) string {
			return line("T", "More "+group, "foreground_more-horizontal.svg", "More "+group+": the group's other commands and its settings, on a tab")
		}
		inDoc := line("S", "Dismissed in Doc", "foreground_visibility-off.svg", "Keep Dismissed Findings in the Document")
		// Step's three large: the readout's count under its kind
		golden = strings.Replace(golden, "  S Previous icon=foreground_arrow-back.svg name=Previous Open Item\n", "  L Previous icon=foreground_arrow-back.svg name=Previous Open Item\n", 1)
		golden = strings.Replace(golden, "  S None Open icon=foreground_list.svg", "  L None Open icon=foreground_list.svg", 1)
		if md {
			golden = strings.Replace(golden, dismiss+done+restore+edit, done+edit+dismiss+restore, 1)
			golden = strings.Replace(golden, inDoc, more("All at Once"), 1)
		} else {
			golden = strings.Replace(golden, "name=Show Findings\n", "name=Show Findings\n"+line("S", "Import", "- (checked)", "Show Import Notes"), 1)
			take := line("S", "Take", "foreground_search-replace.svg (disabled)", "Take Alternative")
			golden = strings.Replace(golden, dismiss+done+restore+newScene+edit, take+done+edit+dismiss+restore+newScene+more("Item"), 1)
			golden = strings.Replace(golden, inDoc, line("S", "Import Notes", "foreground_question.svg", "Review Import Notes")+more("All at Once"), 1)
			golden = strings.Replace(golden, "  S Insert Beats / Structure icon=", "  S Insert Beats icon=", 1)
		}
		// the differences from a version stepped through (revision_diffs.go):
		// Show > Since, after the kinds
		since := line("S", "Since", "-", "Differences From…")
		if md {
			golden = strings.Replace(golden, "name=Show Findings\n", "name=Show Findings\n"+since, 1)
		} else {
			golden = strings.Replace(golden, "name=Show Import Notes\n", "name=Show Import Notes\n"+since, 1)
		}
	}
	// Close and Quit on the File tab (commands.go): icons in a row in
	// Save's group after Undo Rename; With pandoc shortened to W/ pandoc
	// and Undo Rename to Undo for the room (the tab fits 992 px)
	if strings.HasSuffix(name, "-file") {
		golden = strings.Replace(golden, "  S With pandoc ", "  S W/ pandoc ", 1)
		golden = strings.Replace(golden, "  S Undo Rename ", "  S Undo ", 1)
		golden = strings.Replace(golden, "name=Undo Rename · No rename to take back\n",
			"name=Undo Rename · No rename to take back\n"+
				"  T Close icon=foreground_cancel.svg name=Close (Ctrl+W)\n"+
				"  T Quit icon=foreground_logout.svg name=Quit\n", 1)
	}
	// Writing Prompt in File > New (llm_ui.go), Sample behind its More
	// for the room; Spelling a group of Edit's (spell_ui.go), its switch,
	// settings and LanguageTool behind More
	if strings.HasSuffix(name, "-file") {
		golden = strings.Replace(golden, "  S Markdown icon=foreground_file-text.svg name=New Markdown Document\n",
			"  S Markdown icon=foreground_file-text.svg name=New Markdown Document\n"+
				"  S Writing Prompt icon=foreground_document-create.svg name=New from a Writing Prompt…\n", 1)
		golden = strings.Replace(golden, "  S Sample icon=foreground_document.svg name=Open Sample\n", "", 1)
	}
	if strings.HasSuffix(name, "-edit") {
		// Spelling in Script's column, after Language; a Markdown
		// document's Script group was empty, so Document appears with
		// Spelling alone (its More holds the switch and settings)
		golden = strings.Replace(golden, "  S Language icon=foreground_language.svg name=Script Language…\n",
			"  S Language icon=foreground_language.svg name=Script Language…\n"+
				"  S Spelling icon=foreground_check-box-checked.svg name=Spelling…\n", 1)
		if strings.HasPrefix(name, "markdown") {
			golden = strings.Replace(golden, "## Settings\n",
				"## Document\n"+
					"  S Spelling icon=foreground_check-box-checked.svg name=Spelling…\n"+
					"  T More Document icon=foreground_more-horizontal.svg name=More Document: the group's other commands and its settings, on a tab\n"+
					"## Settings\n", 1)
		}
	}
	// Chat on Collaboration's Together and in View's Panes, Characters
	// behind Panes' More for the room (collab_chat.go: no way back to
	// chat was the bug)
	if strings.HasSuffix(name, "-collaboration") {
		golden = strings.Replace(golden, "  S Changes icon=",
			"  S Chat icon=foreground_mail-compose.svg name=Chat\n  S Changes icon=", 1)
	}
	if strings.HasSuffix(name, "-view") {
		if strings.HasPrefix(name, "markdown") {
			// the flexing ribbon (ribbon_flex.go): a Markdown View tab
			// has room, so Characters stays and Help and Side Panes
			// are out of More at a desktop's width too
			golden = strings.Replace(golden, "  S References icon=foreground_document.svg name=References\n",
				"  S References icon=foreground_document.svg name=References\n  S Help icon=foreground_help.svg name=Help\n  S Chat icon=foreground_mail-compose.svg name=Chat\n  S Side Panes icon=foreground_dock.svg name=Side Panes\n", 1)
		} else {
			golden = strings.Replace(golden, "  S Characters icon=foreground_account.svg name=Characters\n", "", 1)
			golden = strings.Replace(golden, "  S Source icon=foreground_source.svg name=Source\n",
				"  S Source icon=foreground_source.svg name=Source\n  S Chat icon=foreground_mail-compose.svg name=Chat\n", 1)
		}
	}
	// Typewriter Scrolling (ribbon_settings.go): an icon beside Fullscreen
	// in View's Window group
	if strings.HasSuffix(name, "-view") {
		golden = strings.Replace(golden, "name=Fullscreen (Ctrl+Shift+F)\n",
			"name=Fullscreen (Ctrl+Shift+F)\n  T Typewriter Scrolling icon=foreground_typewriter.svg name=Typewriter Scrolling\n", 1)
		// Ctrl+= and Ctrl+- for the text's size, in their names
		golden = strings.Replace(golden, "name=Smaller Text\n", "name=Smaller Text (Ctrl+-)\n", 1)
		golden = strings.Replace(golden, "name=Larger Text\n", "name=Larger Text (Ctrl+=)\n", 1)
	}
	// the flexing ribbon (ribbon_flex.go) at a desktop's 1000 px: a
	// screenplay's File tab demotes its least important buttons, the
	// New language/format pickers, into New's More (a wide window
	// shows them; TestRibbonFlex)
	if name == "screenplay-file" {
		golden = strings.Replace(golden, "  S New in: English icon=foreground_language.svg name=Language for New Scripts\n", "", 1)
		golden = strings.Replace(golden, "  S New as: Screenplay icon=foreground_document.svg name=Format for New Scripts\n", "", 1)
	}
	return golden
}

// The ribbon's tabs and groups, from the registry: a screenplay's, one
// with a source (the Adaptation tab), a Markdown document's.
func TestRibbonGolden(t *testing.T) {
	w := newTestWindow(t, "INT. BARN - DAY\n\nRain.\n")
	r := ribbonOnFor(t, w)
	for _, tab := range []string{"File", "Write", "Page", "Edit", "Revision", "Production", "Versions", "Collaboration", "View"} {
		r.selectTab(tab)
		ribbonGolden(t, "screenplay-"+strings.ToLower(tab), dumpRibbon(r))
	}
	// the Versions tab in Flexible: Changes Since, no Rigid group (versions_style.go)
	w.settings.SetString(revisionStylePref, styleFlexible)
	r.selectTab("Versions")
	w.ribbonRefresh()
	ribbonGolden(t, "screenplay-versions-flexible", dumpRibbon(r))
	w.settings.SetString(revisionStylePref, styleRigid)
	w.ribbonRefresh()
	// the Cards tab: the grid's, the timeline's
	w.toggleCards()
	w.ribbonRefresh()
	ribbonGolden(t, "screenplay-cards", dumpRibbon(r))
	w.setCardsLook(cardsLook{timeline: true})
	ribbonGolden(t, "screenplay-cards-timeline", dumpRibbon(r))
	w.setCardsLook(cardsLook{})
	w.showMiddle("")
	w.ribbonRefresh()
	r.selectTab("Adaptation") // not there without a source: Write
	if r.selected != "Write" {
		t.Errorf("the Adaptation tab chosen without a source: %s", r.selected)
	}

	ws := suggestWindow(t, suggestScript)
	rs := ribbonOnFor(t, ws)
	rs.selectTab("Adaptation")
	ribbonGolden(t, "screenplay-source-adaptation", dumpRibbon(rs))

	w.setDocumentType(true)
	for _, tab := range []string{"File", "Write", "Page", "Edit", "Adaptation", "Revision", "Versions", "Collaboration", "View"} {
		r.selectTab(tab)
		ribbonGolden(t, "markdown-"+strings.ToLower(tab), dumpRibbon(r))
	}
	r.selectTab("Production")
	if r.selected != "Write" {
		t.Errorf("Markdown has a Production tab: %s", r.selected)
	}
	// the Preview tab: a document's Live Preview, a script's pages
	w.settings.SetBoolean(mdTitlePagePref, false) // (another test's may be on)
	w.preview()
	ribbonGolden(t, "markdown-preview", dumpRibbon(r))
	w.preview()
	w.setDocumentType(false)
	previewAndWait(t, w)
	ribbonGolden(t, "screenplay-preview", dumpRibbon(r))
	w.hidePages()
	// the Stripboard tab: the board in front
	w.toggleStripboard()
	if r.selected != "Stripboard" {
		t.Errorf("the board in front: the %s tab", r.selected)
	}
	ribbonGolden(t, "screenplay-stripboard", dumpRibbon(r))
	w.toggleStripboard()
}

// tabButton is the ribbon's tab titled title.
func tabButton(r *ribbonBar, title string) *ribbonTabButton {
	for _, tb := range r.tabs {
		if tb.title == title {
			return tb
		}
	}
	return nil
}

// buttonOf is the ribbon's button of command id (nil if none shows).
func buttonOf(r *ribbonBar, id string) *ribbonButton {
	if bs := r.byID[id]; len(bs) > 0 {
		return bs[0]
	}
	return nil
}

// The buttons follow the script's state: a lock enables Unlock (and an
// undo of it disables it again, once typing pauses), the document's kind
// the tabs.
func TestRibbonEnablement(t *testing.T) {
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	r.selectTab("Production")
	unlock := buttonOf(r, "production.unlockNumbers")
	if unlock == nil || !unlock.Disabled() {
		t.Fatal("Unlock Scene Numbers not there, or enabled before a lock")
	}
	buttonOf(r, "production.lockNumbers").press()
	unlock = buttonOf(r, "production.unlockNumbers")
	if unlock.Disabled() {
		t.Error("Unlock disabled after the lock")
	}
	w.undo() // the text's change: the ribbon follows when typing pauses
	if !buttonOf(r, "production.unlockNumbers").Disabled() {
		t.Error("Unlock enabled after the lock was undone")
	}
	w.setDocumentType(true)
	var tabs []string
	for _, tb := range r.shownTabs() {
		tabs = append(tabs, tb.title)
	}
	if !slices.Equal(tabs, []string{"File", "Write", "Page", "Edit", "Adaptation", "Revision", "Versions", "Collaboration", "View"}) {
		t.Errorf("Markdown's tabs %q", tabs)
	}
	w.setDocumentType(false)
	if tabButton(r, "Adaptation").Visible() {
		t.Error("the Adaptation tab without a source")
	}
}

// The Adaptation tab comes when a source does (the ribbon on first),
// its commands enabled.
func TestRibbonSourceArrives(t *testing.T) {
	w, _ := scriptWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	if tabButton(r, "Adaptation").Visible() {
		t.Fatal("an Adaptation tab without a source")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "story.md")
	os.WriteFile(p, []byte(suggestStory), 0o644)
	if err := w.useSource(p); err != nil {
		t.Fatal(err)
	}
	if !tabButton(r, "Adaptation").Visible() {
		t.Error("no Adaptation tab once the source came")
	}
}

func TestRibbonSourceTab(t *testing.T) {
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	r.selectTab("Adaptation")
	if r.selected != "Adaptation" {
		t.Fatal("no Adaptation tab with a source")
	}
	if b := buttonOf(r, "source.link"); b == nil || b.Disabled() || !b.large {
		t.Error("Link Selection Here: not a large enabled button")
	}
	for _, id := range []string{"source.newScene", "source.show", "source.goScene"} {
		if b := buttonOf(r, id); b == nil || b.Disabled() {
			t.Errorf("%s: not an enabled button", id)
		}
	}
}

// The Production tab's first group is the stage's actions: Lock, then
// Revise once issued, Break Down once tagged, Schedule with a day.
func TestRibbonProductionStages(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	r.selectTab("Production")
	first := func() string {
		return r.groupBox.Objects[1].(*fyne.Container).Objects[1].(*widget.Label).Text // after the strut
	}
	if first() != "Lock" {
		t.Fatalf("first group %q", first())
	}
	issueNow(t, w, "White", time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local))
	if first() != "Revise" || buttonOf(r, "production.revisedPages") == nil {
		t.Fatalf("after White: %q", first())
	}
	ribbonGolden(t, "screenplay-production-revise", dumpRibbon(r))
	tagNow(t, w, "Mud", 0, "Props")
	if first() != "Break Down" {
		t.Fatalf("after a tag: %q", first())
	}
	ribbonGolden(t, "screenplay-production-breakdown", dumpRibbon(r))
	w.addShootDay()
	if first() != "Schedule" {
		t.Fatalf("after a day: %q", first())
	}
	ribbonGolden(t, "screenplay-production-schedule", dumpRibbon(r))
	// the stage looked at in the pane
	p := prodPane(t, w)
	p.pick(stageLock)
	if first() != "Lock" {
		t.Errorf("the pane at Lock, the ribbon at %q", first())
	}
}

// At a phone's width: one row of tabs, one of buttons that scrolls
// sideways, every button 44 px high at least, nothing wider than the
// phone.
func TestRibbonPhone(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(380, 800))
	w.fyneWindow.Canvas().Capture() // laid out at that width
	if !w.narrow || !r.phone {
		t.Fatal("not narrow")
	}
	for _, tab := range []string{"Write", "Production", "View"} {
		r.selectTab(tab)
		if got := r.box.MinSize().Width; got > 380 {
			t.Errorf("%s: the ribbon %v wide", tab, got)
		}
		for _, b := range r.buttons {
			if s := b.MinSize(); s.Height < 44 || s.Width < 44 {
				t.Errorf("%s: %s is %v", tab, b.label, s)
			}
		}
		for _, tb := range r.shownTabs() {
			if tb.MinSize().Height < 44 {
				t.Errorf("tab %s is %v", tb.title, tb.MinSize())
			}
		}
	}
	if r.groups.Direction != container.ScrollHorizontalOnly {
		t.Error("the groups do not scroll sideways")
	}
	if r.title.Visible() && r.title.Size().Width < 80 {
		t.Error("a title squeezed into the phone's tab row")
	}
}

// Key tips: unique, none the start of another, for every tab, stage,
// format and mode; F10 shows them, a letter picks a tab, then a button,
// which runs, nothing typed into the script; Esc goes back, then out.
func TestRibbonKeyTips(t *testing.T) {
	if got := keyTipsFor([]string{"Bold", "Bullets", "Back", "B", "Beta"}); !slices.Equal(got, []string{"B", "U", "A", "1", "E"}) {
		t.Errorf("tips %q", got)
	}
	many := make([]string, 70)
	for i := range many {
		many[i] = "x"
	}
	checkTips(t, "seventy", keyTipsFor(many))

	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	for _, md := range []bool{false, true} {
		w.setDocumentType(md)
		for _, f := range scriptFormatKeys() {
			w.settings.SetString("script-format", f)
			r.refresh()
			for _, tab := range r.shownTabs() {
				r.selectTab(tab.title)
				r.tipsOn = true
				r.assignTips(2)
				var tips []string
				for _, b := range r.buttons {
					if !b.Disabled() {
						tips = append(tips, b.tip)
					}
				}
				checkTips(t, fmt.Sprintf("%s md=%v %s", tab.title, md, f), tips)
				r.leaveKeyTips(false)
			}
		}
	}
	w.settings.SetString("script-format", "default")
	w.setDocumentType(false)
	r.selectTab("Write")

	text := w.textEditor.Text()
	c := w.fyneWindow.Canvas()
	c.Focus(w.textEditor)
	if !w.keyPreview(fyne.KeyF10, 0) || !r.tipsOn {
		t.Fatal("F10: no key tips")
	}
	var tabTips []string
	for _, tb := range r.shownTabs() {
		tabTips = append(tabTips, tb.tip)
	}
	checkTips(t, "tabs", append(tabTips, r.palette.tip))
	if _, ok := c.Focused().(*ribbonTabButton); !ok {
		t.Fatalf("the focus is not on the tabs: %T", c.Focused())
	}
	view := ""
	for _, tb := range r.shownTabs() {
		if tb.title == "View" {
			view = tb.tip
		}
	}
	c.Focused().TypedRune([]rune(strings.ToLower(view))[0])
	if r.selected != "View" || r.tipLevel != 2 {
		t.Fatalf("the View tab's tip %q: %s, level %d", view, r.selected, r.tipLevel)
	}
	outline := buttonOf(r, "view.outline")
	if outline.tip == "" {
		t.Fatal("Outline has no tip")
	}
	c.Focused().(fyne.Focusable).TypedRune([]rune(outline.tip)[0])
	if !w.paneShown("outline") || r.tipsOn {
		t.Errorf("Outline's tip: outline %v, tips %v", w.paneShown("outline"), r.tipsOn)
	}
	if w.textEditor.Text() != text {
		t.Error("a key tip was typed into the script")
	}
	switch c.Focused().(type) { // back to the editor, or where Outline put it
	case *ribbonTabButton, *ribbonButton:
		t.Errorf("the focus stayed on the ribbon: %T", c.Focused())
	}
	// Esc: back to the tabs' tips, then out
	w.keyPreview(fyne.KeyF10, 0)
	c.Focused().TypedRune([]rune(strings.ToLower(view))[0])
	c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if !r.tipsOn || r.tipLevel != 1 {
		t.Error("Esc did not go back to the tabs")
	}
	c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if r.tipsOn || c.Focused() != fyne.Focusable(w.textEditor) {
		t.Error("Esc did not leave the key tips")
	}
	// Alt alone: pressed and let go with no key between, the key tips
	// (the menu bar is gone in Ribbon mode, nothing else takes Alt); Alt
	// with a key shows none, nor Alt+Tab (the window loses the keyboard
	// before Alt's let-go arrives)
	alt := func() { w.keyPreview(desktop.KeyAltLeft, 0) }
	altUp := func() { w.textEditor.KeyUp(&fyne.KeyEvent{Name: desktop.KeyAltLeft}) }
	if nativeMenus {
		// a Mac: the menu bar is the system's and stays; Alt alone does
		// nothing there (F10 shows the key tips, checked above)
		if w.fyneWindow.MainMenu() == nil {
			t.Error("Ribbon mode on a Mac: the system menu bar went")
		}
	} else {
		c.Focus(w.textEditor)
		if w.fyneWindow.MainMenu() != nil {
			t.Error("Ribbon mode: the menu bar is still there (a double bar)")
		}
		alt()
		if r.tipsOn {
			t.Error("key tips before Alt was let go")
		}
		altUp()
		if !r.tipsOn {
			t.Error("Alt alone: no key tips")
		}
		c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
		if r.tipsOn || c.Focused() != fyne.Focusable(w.textEditor) {
			t.Error("Esc after Alt: tips still on, or the focus not back")
		}
		alt()
		w.keyPreview(fyne.KeyJ, fyne.KeyModifierAlt)
		altUp()
		if r.tipsOn {
			t.Error("Alt with a key showed the key tips")
		}
		alt()
		w.textEditor.FocusLost() // Alt+Tab: the window loses the keyboard
		altUp()
		if r.tipsOn {
			t.Error("Alt+Tab showed the key tips")
		}
		c.Focus(w.textEditor)
		alt() // Alt alone again, with the tips on: they go
		altUp()
		if !r.tipsOn {
			t.Fatal("Alt alone (again): no key tips")
		}
		alt()
		c.Focused().(desktop.Keyable).KeyUp(&fyne.KeyEvent{Name: desktop.KeyAltLeft}) // on the ribbon's tab
		if r.tipsOn {
			t.Error("Alt alone on the ribbon did not take the key tips away")
		}
	}
	// a click in the script while they show takes them away
	w.keyPreview(fyne.KeyF10, 0)
	c.Focus(w.textEditor)
	waitFor(t, "the key tips gone", func() bool { return !r.tipsOn })
	// in Menus mode, Alt is the menu bar's
	w.settings.SetString(lookPref, "menus")
	w.applyEditorSettings()
	if w.fyneWindow.MainMenu() == nil {
		t.Error("Menus mode: the menu bar did not come back")
	}
	c.Focus(w.textEditor)
	alt()
	altUp()
	if r.tipsOn {
		t.Error("key tips in Menus mode")
	}
}

// checkTips fails for an empty, doubled or prefix tip.
func checkTips(t *testing.T, what string, tips []string) {
	t.Helper()
	for i, a := range tips {
		if a == "" {
			t.Errorf("%s: a button without a tip", what)
		}
		for j, b := range tips {
			if i != j && strings.HasPrefix(b, a) {
				t.Errorf("%s: tips %q and %q", what, a, b)
			}
		}
	}
}

// scriptFormatKeys are the built-in formats' keys.
func scriptFormatKeys() []string {
	files, _ := builtinFormats.ReadDir("formats")
	out := []string{"default"}
	for _, f := range files {
		out = append(out, strings.TrimSuffix(f.Name(), ".toml"))
	}
	return out
}

// Tab and the arrows move between tabs and buttons; Enter presses one.
func TestRibbonKeyboard(t *testing.T) {
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	r.selectTab("View")
	c := w.fyneWindow.Canvas()
	tabs := r.shownTabs()
	c.Focus(tabs[0])
	tabs[0].TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if c.Focused() != fyne.Focusable(tabs[1]) {
		t.Fatalf("Right: %T", c.Focused())
	}
	r.up()
	c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	b, ok := c.Focused().(*ribbonButton)
	if !ok || b != r.buttons[0] {
		t.Fatalf("Down: %T", c.Focused())
	}
	b.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if c.Focused() != fyne.Focusable(r.buttons[1]) {
		t.Error("Right in the groups")
	}
	outline := buttonOf(r, "view.outline")
	c.Focus(outline)
	outline.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !w.paneShown("outline") {
		t.Error("Enter did not press Outline")
	}
	if outline.AccessibilityRole() != fyne.AccessibleRoleButton || !strings.HasPrefix(outline.AccessibilityLabel(), "Outline"+keys("Shift+O")) {
		t.Errorf("Outline's name %q", outline.AccessibilityLabel())
	}
	if tabs[0].AccessibilityRole() != fyne.AccessibleRoleTab {
		t.Error("a tab's role")
	}
}

// Every tab and button shows when it has the focus.
func TestRibbonFocusVisible(t *testing.T) {
	longTest(t)
	w, _ := scriptWindow(t, revScript)
	ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1200, 700))
	for _, name := range invisibleFocus(w.fyneWindow.Canvas()) {
		if strings.Contains(name, "tab") || strings.Contains(name, "ribbon") {
			t.Errorf("focus not visible: %s", name)
		}
	}
}

// Everything on the ribbon has a name for a screen reader.
func TestRibbonNames(t *testing.T) {
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	for _, tab := range r.shownTabs() {
		r.selectTab(tab.title)
		if u := unnamed(w.fyneWindow.Canvas()); len(u) > 0 {
			t.Errorf("%s: no name for\n  %s", tab.title, strings.Join(u, "\n  "))
		}
	}
}

// Menus mode is as it was: the header's rows, no ribbon.
func TestMenusModeUnchanged(t *testing.T) {
	w := newTestWindow(t, "")
	if w.ribbon != nil || w.headerArea.Objects[0] != w.headerBar.container {
		t.Fatal("Menus mode is not the header's rows")
	}
	ribbonOnFor(t, w)
	w.settings.SetString(lookPref, "menus")
	w.applyEditorSettings()
	if w.headerArea.Objects[0] != w.headerBar.container {
		t.Error("back to Menus: not the header's rows")
	}
}

// TestRibbonScreenshots renders the ribbon on each tab, at a phone's
// width and with key tips (SHOT_DIR=… go test -run TestRibbonScreenshots).
func TestRibbonScreenshots(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render screenshots")
	}
	os.MkdirAll(dir, 0o755)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1000, 600))
	snap := func(name string) {
		t.Helper()
		w.fyneWindow.Content().Refresh()
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		png.Encode(f, w.fyneWindow.Canvas().Capture())
	}
	for _, tab := range []string{"File", "Write", "Edit", "Adaptation", "Production", "Collaboration", "View"} {
		r.selectTab(tab)
		snap("ribbon-" + strings.ToLower(tab))
	}
	r.selectTab("Write")
	w.keyPreview(fyne.KeyF10, 0)
	snap("ribbon-keytips-tabs")
	w.fyneWindow.Canvas().Focused().TypedRune('w')
	snap("ribbon-keytips-write")
	r.leaveKeyTips(true)
	w.setDocumentType(true)
	r.selectTab("Write")
	snap("ribbon-markdown-write")
	w.setDocumentType(false)
	w.showPalette()
	test.Type(w.palette.entry, "src")
	snap("palette-desktop")
	w.palette.close()
	w.fyneWindow.Resize(fyne.NewSize(380, 800))
	r.selectTab("Write")
	snap("ribbon-phone-write")
	r.selectTab("Production")
	snap("ribbon-phone-production")
	w.showPalette()
	snap("palette-phone")
	w.palette.close()
}

// TestRibbonShotMatrix renders every tab as it can show (SHOT_DIR, names
// SHOT_PREFIX…): both roles, a screenplay with a source and a Markdown
// document, each Production stage, at 1000 px and a phone's 380 — for a
// before/after look at the ribbon.
func TestRibbonShotMatrix(t *testing.T) {
	dir := os.Getenv("SHOT_DIR")
	if dir == "" {
		t.Skip("set SHOT_DIR to render screenshots")
	}
	prefix := os.Getenv("SHOT_PREFIX")
	if prefix == "" {
		prefix = "ribbon-"
	}
	holdUI(t)
	os.MkdirAll(dir, 0o755)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	snap := func(name string) {
		t.Helper()
		w.fyneWindow.Content().Refresh()
		f, err := os.Create(filepath.Join(dir, prefix+name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		png.Encode(f, w.fyneWindow.Canvas().Capture())
	}
	stages := []string{"lock", "revise", "breakdown", "schedule"}
	for _, width := range []float32{1000, 380} {
		size := "desktop"
		if width < 600 {
			size = "phone"
		}
		w.fyneWindow.Resize(fyne.NewSize(width, map[bool]float32{true: 800, false: 600}[width < 600]))
		w.fyneWindow.Canvas().Capture()
		{
			for _, md := range []bool{false, true} {
				w.setDocumentType(md)
				doc := "screenplay"
				if md {
					doc = "markdown"
				}
				for _, tab := range commands().ribbon {
					if !tabShown(tab, w.cmdEnv()) {
						continue
					}
					r.selectTab(tab.title)
					name := strings.Join([]string{size, doc, strings.ToLower(tab.title)}, "-")
					if tab.title != "Production" {
						snap(name)
						continue
					}
					p := w.productionPane()
					if !p.shown() {
						w.togglePane("production")
					}
					for i, s := range stages {
						p.pick(stageLock + i)
						r.refresh()
						snap(name + "-" + s)
					}
					w.togglePane("production")
				}
			}
		}
	}
	w.setDocumentType(false)
	// the widest Write tabs, and the key tips over the short labels
	w.fyneWindow.Resize(fyne.NewSize(1000, 600))
	for _, f := range []string{"series", "radio"} {
		w.settings.SetString("script-format", f)
		r.selectTab("Write")
		snap("desktop-production-screenplay-write-" + f)
	}
	w.settings.SetString("script-format", "default")
	for _, tab := range []string{"Write", "View"} {
		r.selectTab(tab)
		w.keyPreview(fyne.KeyF10, 0)
		w.fyneWindow.Canvas().Focused().TypedRune([]rune(strings.ToLower(tab))[0])
		snap("desktop-production-screenplay-keytips-" + strings.ToLower(tab))
		r.leaveKeyTips(true)
	}
}

// Short labels: the group says the rest, no "…" on the ribbon, the full
// label (and keys) the button's name and its tooltip; a Markdown
// document's labels say what its commands do there.
func TestRibbonShortLabels(t *testing.T) {
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	for _, md := range []bool{false, true} {
		w.setDocumentType(md)
		for _, tab := range r.shownTabs() {
			r.selectTab(tab.title)
			for _, b := range r.buttons {
				if strings.HasSuffix(b.label, "…") {
					t.Errorf("%s: %q shows its …", tab.title, b.label)
				}
				if b.c != nil && b.homeLabel == "" && b.mark == "" && !strings.HasPrefix(b.AccessibilityLabel(), b.c.labelIn(r.env)) {
					t.Errorf("%s: %q is named %q, not its full label %q", tab.title, b.label, b.AccessibilityLabel(), b.c.labelIn(r.env))
				}
			}
		}
	}
	r.selectTab("View")
	if p := buttonOf(r, "view.preview"); p == nil || p.label != "Preview" || !strings.HasPrefix(p.AccessibilityLabel(), "Live Preview") {
		t.Errorf("Markdown's preview button: %+v", p)
	}
	old := tooltip.Delay
	tooltip.Delay = time.Millisecond
	t.Cleanup(func() { tooltip.Delay = old })
	w.setDocumentType(false)
	r.selectTab("Adaptation")
	next := buttonOf(r, "source.goScene")
	if next.label != "To the Script" {
		t.Fatalf("Go to the Script from the Source shows %q", next.label)
	}
	next.MouseIn(nil)
	waitFor(t, "the tooltip", func() bool { return w.tooltips.Text() == next.AccessibilityLabel() })
	if !strings.HasPrefix(w.tooltips.Text(), "Go to the Script from the Source") {
		t.Errorf("tooltip %q", w.tooltips.Text())
	}
	next.MouseOut()
	if w.tooltips.Text() != "" {
		t.Error("the tooltip stayed")
	}
}

// At 1000 px every tab fits without scrolling: both roles, a screenplay
// in every built-in format and a Markdown document, each Production
// stage.
func TestRibbonFitsDesktop(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1000, 700))
	w.fyneWindow.Canvas().Capture()
	check := func(what string) {
		t.Helper()
		w.fyneWindow.Canvas().Capture() // laid out
		room := r.groups.Size().Width   // what the groups have at 1000 px
		got := r.groupBox.MinSize().Width
		if testing.Verbose() {
			t.Logf("%-40s %4.0f of %4.0f", what, got, room)
		}
		if got > room {
			t.Errorf("%s: %v wide, more than %v", what, got, room)
		}
	}
	defer w.settings.SetString("script-format", "default")
	// File > New's "New in: …" in the widest language's name
	widest, ww := "en", float32(0)
	for _, l := range scriptLanguages() {
		if lw := fyne.MeasureText(languageName(l), theme.TextSize(), fyne.TextStyle{}).Width; lw > ww {
			widest, ww = l, lw
		}
	}
	w.settings.SetString("script-language", widest)
	defer w.settings.SetString("script-language", "en")
	if testing.Verbose() {
		t.Logf("New in: %s", languageName(widest))
	}
	{
		for _, md := range []bool{false, true} {
			w.setDocumentType(md)
			for _, tab := range r.shownTabs() {
				r.selectTab(tab.title)
				what := fmt.Sprintf("md=%v %s", md, tab.title)
				switch {
				case (tab.title == "Write" || tab.title == "Page") && !md: // the format's buttons; its name (every one's: the Page tab's)
					keys := scriptFormatKeys()
					if tab.title == "Page" {
						keys = nil
						for _, p := range scriptFormats() {
							keys = append(keys, p.Key)
						}
					}
					for _, f := range keys {
						w.settings.SetString("script-format", f)
						r.refresh()
						check(what + " " + f)
					}
					w.settings.SetString("script-format", "default")
					r.refresh()
				case tab.title == "Production":
					if !w.productionPane().shown() {
						w.togglePane("production")
					}
					for s := stageLock; s <= stageSchedule; s++ {
						w.productionPane().pick(s)
						r.refresh()
						check(fmt.Sprintf("%s stage %d", what, s))
					}
					w.togglePane("production")
				default:
					check(what)
				}
			}
		}
	}
	w.setDocumentType(false)
	// the Preview tab: a script's pages, a document's Live Preview
	previewAndWait(t, w) // gives up the UI's turn while the pages are made
	check("Preview screenplay")
	w.hidePages()
	w.setDocumentType(true)
	w.preview()
	check("Preview markdown")
	w.preview()
	w.setDocumentType(false)
	// the Cards tab, its grid's and its timeline's
	w.toggleCards()
	r.refresh()
	check("Cards grid")
	w.setCardsLook(cardsLook{timeline: true})
	check("Cards timeline")
	w.setCardsLook(cardsLook{})
	w.showMiddle("")
}

// On a phone the row of tabs is one switcher (the tab chosen, ▾) whose
// menu holds every tab that applies, the contextual ones after a line;
// the switcher and the row's end both fit, the script's name not cut
// away; the keys still go round the tabs and the key tips open the menu.
// SHOT_DIR: the phone's row, its menu open, and the desktop's unchanged.
func TestRibbonFitsPhone(t *testing.T) {
	holdUI(t)
	w := suggestWindow(t, suggestScript)
	r := ribbonOnFor(t, w)
	c := w.fyneWindow.Canvas()
	shot := func(name string) {
		if os.Getenv("SHOT_DIR") != "" {
			shotTo(t, w, name)
		}
	}
	w.fyneWindow.Resize(fyne.NewSize(1000, 700))
	c.Capture()
	if r.phone || !r.tabRow.Objects[0].Visible() || r.switcher.Visible() {
		t.Fatalf("desktop: phone %v, tabs %v, switcher %v", r.phone, r.tabRow.Objects[0].Visible(), r.switcher.Visible())
	}
	shot("ribbon_desktop")
	for _, width := range []float32{380, 320} {
		w.fyneWindow.Resize(fyne.NewSize(width, 800))
		c.Capture()
		if !r.phone || r.tabRow.Objects[0].Visible() || !r.switcher.Visible() {
			t.Fatalf("%v: phone %v, tabs %v, switcher %v", width, r.phone, r.tabRow.Objects[0].Visible(), r.switcher.Visible())
		}
		row, sw, end := r.tabRow.Size().Width, r.switcher, r.end.Container
		if sw.Size().Width < sw.MinSize().Width || end.Position().X < sw.Size().Width || end.Position().X+end.Size().Width > row+0.5 {
			t.Errorf("%v: switcher %v of %v, end at %v %v wide, in %v", width, sw.Size().Width, sw.MinSize().Width, end.Position().X, end.Size().Width, row)
		}
		if !r.title.Visible() || r.title.Size().Width < 40 {
			t.Errorf("%v: the name %v, %v wide", width, r.title.Visible(), r.title.Size().Width)
		}
	}
	if want := r.selected + " ▾"; r.switcher.title != want {
		t.Errorf("switcher %q, want %q", r.switcher.title, want)
	}
	shot("ribbon_phone")
	// ← → go round the tabs
	first := r.selected
	r.switcher.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if r.selected == first || r.switcher.title != r.selected+" ▾" {
		t.Errorf("→: %s chosen, switcher %q", r.selected, r.switcher.title)
	}
	r.switcher.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	if r.selected != first {
		t.Errorf("←: %s chosen, want %s", r.selected, first)
	}
	// a contextual tab: in the menu after a line, chosen and checked
	w.toggleCards()
	r.refresh()
	defer w.showMiddle("")
	m := r.tabMenu(false)
	var names []string
	sep := -1
	for i, it := range m.Items {
		if it.IsSeparator {
			sep = i
			continue
		}
		names = append(names, it.Label)
		if it.Checked != (it.Label == r.selected) {
			t.Errorf("%s checked %v, %s chosen", it.Label, it.Checked, r.selected)
		}
	}
	if len(names) != len(r.shownTabs()) || sep < 0 || m.Items[sep+1].Label != "Cards" || r.selected != "Cards" {
		t.Errorf("menu %v (line at %d), %s chosen", names, sep, r.selected)
	}
	m.Items[0].Action()
	if r.selected != names[0] {
		t.Errorf("menu's first: %s chosen, want %s", r.selected, names[0])
	}
	r.selectTab("Cards")
	// the key tips: the switcher's one opens the menu
	r.showKeyTips()
	if c.Focused() != fyne.Focusable(r.switcher) || r.switcher.tip == "" {
		t.Fatalf("key tips: focus %T, switcher's tip %q", c.Focused(), r.switcher.tip)
	}
	before := len(c.Overlays().List())
	for _, ch := range r.switcher.tip {
		r.keyTipTyped(ch)
	}
	if len(c.Overlays().List()) != before+1 || r.tipsOn {
		t.Errorf("the switcher's tip: %d overlays, %d before; tips on %v", len(c.Overlays().List()), before, r.tipsOn)
	}
	c.Capture()
	shot("ribbon_phone_menu")
	c.Overlays().Top().Hide()
	c.Overlays().Remove(c.Overlays().Top())
}

// launcherOf is the launcher named name ("More Output") among the
// ribbon's buttons, nil if none.
func launcherOf(r *ribbonBar, name string) *ribbonButton {
	for _, b := range r.buttons {
		if b.launcher && b.label == name {
			return b
		}
	}
	return nil
}

// moreLabels are the More tab's groups and their buttons' labels, ✓ by
// one on, as "## Group" lines and "label" lines.
func moreLabels(r *ribbonBar) []string {
	var out []string
	for _, line := range strings.Split(dumpRibbon(r), "\n") {
		if strings.HasPrefix(line, "## ") {
			out = append(out, line)
		}
	}
	for _, b := range r.buttons {
		l := b.label
		if b.toggle && b.checked {
			l = "✓ " + l
		}
		out = append(out, l)
	}
	return out
}

// A group's launcher (its corner ⋯) opens the group's More tab: a
// contextual tab of its less common commands, each submenu a group of
// its own with its whole depth, its settings ✓ when on; brought to the
// front with the focus on it. Its ✕, Esc and another tab chosen close
// it, the first two back to the launcher's tab and the focus on the
// launcher; at a phone's width it is in the switcher's menu.
func TestGroupLauncher(t *testing.T) {
	holdUI(t)
	w, _ := scriptWindow(t, revScript)
	r := ribbonOnFor(t, w)
	w.fyneWindow.Resize(fyne.NewSize(1400, 900))
	c := w.fyneWindow.Canvas()
	r.selectTab("File")
	b := launcherOf(r, "More Output")
	if b == nil {
		t.Fatal("File > Output: no launcher")
	}
	if buttonOf(r, "file.exportShooting") == nil || buttonOf(r, "file.sendPhone") == nil {
		t.Error("at 1400: Shooting Script/Send to Phone not promoted onto the File tab")
	}
	open := func(b *ribbonButton) {
		t.Helper()
		c.Focus(b)
		b.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		c.Capture()
		if r.selected != moreTabTitle || r.more == nil || !tabButton(r, moreTabTitle).Visible() {
			t.Fatalf("the launcher opened no More tab: %s chosen", r.selected)
		}
	}
	open(b)
	tb := tabButton(r, moreTabTitle)
	if tb.shown() != "More Output" || !strings.HasPrefix(tb.AccessibilityLabel(), "More Output tab") {
		t.Errorf("the tab shows %q (%q)", tb.shown(), tb.AccessibilityLabel())
	}
	var ids []string
	for _, x := range r.buttons {
		if x.c != nil {
			ids = append(ids, x.c.id)
		}
	}
	// at 1400 the bigger ribbon promotes Shooting Script and Send to
	// Phone out of More onto the File tab itself (ribbon_flex.go):
	// More Output holds what is not already in sight
	if want := []string{"file.exportPDF", "file.exportTreatment", "file.exportOutline", "file.exportBoards"}; !slices.Equal(ids, want) {
		t.Errorf("More Output's commands: %q, want %q", ids, want)
	}
	if f, ok := c.Focused().(*ribbonButton); !ok || f.c == nil || f.c.id != "file.exportPDF" {
		t.Errorf("the focus on %T %v, not the More tab's first command", c.Focused(), c.Focused())
	}
	// the arrows and the key tips as on any tab
	r.move(c.Focused(), 1)
	if f, _ := c.Focused().(*ribbonButton); f == nil || f.c == nil || f.c.id != "file.exportTreatment" {
		t.Errorf("→: the focus on %v", c.Focused())
	}
	r.tipsOn = true
	r.assignTips(2)
	for _, x := range r.buttons {
		if x.tip == "" {
			t.Errorf("%q has no key tip", x.label)
		}
	}
	r.leaveKeyTips(false)
	// Esc: back to File, the focus on the launcher
	c.Focus(r.buttons[1])
	r.buttons[1].TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if r.more != nil || r.selected != "File" || tabButton(r, moreTabTitle).Visible() {
		t.Fatalf("Esc: %s chosen, the More tab %v", r.selected, r.more)
	}
	if b = launcherOf(r, "More Output"); b == nil || c.Focused() != fyne.Focusable(b) {
		t.Errorf("Esc: the focus on %v, not the launcher", c.Focused())
	}
	// the tab's ✕
	open(b)
	tb = tabButton(r, moreTabTitle)
	tb.Tapped(&fyne.PointEvent{Position: fyne.NewPos(tb.Size().Width-4, tb.Size().Height/2)})
	if r.more != nil || r.selected != "File" {
		t.Fatalf("✕: %s chosen", r.selected)
	}
	if b = launcherOf(r, "More Output"); b == nil || c.Focused() != fyne.Focusable(b) {
		t.Errorf("✕: the focus on %v, not the launcher", c.Focused())
	}
	// another tab chosen closes it
	open(b)
	r.selectTab("Edit")
	if r.more != nil || r.selected != "Edit" || tabButton(r, moreTabTitle).Visible() {
		t.Errorf("Edit chosen: %s chosen, the More tab %v", r.selected, r.more)
	}
	// a submenu a group of its own, its levels kept: File > New's
	// language for new scripts, a chosen one ✓, More variants a menu
	r.selectTab("File")
	open(launcherOf(r, "More New"))
	got := moreLabels(r)
	for _, want := range []string{"## Close", "## New", "## Language for New Scripts", "## New from Structure", "Three Acts",
		"✓ " + defaultLanguageLabel(w, w.newFileLanguage()), "Use for New Scripts by Default"} {
		if !slices.ContainsFunc(got, func(s string) bool { return s == want || s == "✓ "+want }) {
			t.Errorf("More New: no %q in %q", want, got)
		}
	}
	if _, hidden := shownLanguages(scriptLanguages(), w.newFileLanguage()); len(hidden) > 0 && !slices.Contains(got, "More variants ▾") {
		t.Errorf("More New: the variants flattened: %q", got)
	}
	for _, l := range got {
		if strings.Contains(l, " > ") {
			t.Errorf("More New: a flattened item %q", l)
		}
	}
	var other *ribbonButton // another language chosen: the ✓ moves, the tab stays
	for _, x := range r.buttons {
		if x.toggle && !x.checked && x.c == nil && x.label == defaultLanguageLabel(w, "fr") {
			other = x
		}
	}
	if other == nil {
		t.Fatalf("More New: no French in %q", got)
	}
	other.press()
	if w.newLanguage != "fr" || r.selected != moreTabTitle || !slices.Contains(moreLabels(r), "✓ "+defaultLanguageLabel(w, "fr")) {
		t.Errorf("French chosen: %q, %s chosen, %q", w.newLanguage, r.selected, moreLabels(r))
	}
	w.newLanguage = ""
	r.closeMore()
	// a group's settings: ✓ when on, choices as groups
	r.selectTab("View")
	open(launcherOf(r, "More Window"))
	got = moreLabels(r)
	for _, want := range []string{"## Settings", "✓ Ribbon", "## Theme", "## Font", "Larger Text"} {
		if !slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, want) }) {
			t.Errorf("More Window: no %q in %q", want, got)
		}
	}
	r.closeMore()
	// a phone's: the launcher at the group's end, a finger's size; the
	// tab in the switcher with the contextual ones, Close on it
	w.fyneWindow.Resize(fyne.NewSize(380, 800))
	c.Capture()
	if !r.phone {
		t.Fatal("not narrow")
	}
	r.selectTab("File")
	b = launcherOf(r, "More Output")
	if b == nil {
		t.Fatal("a phone's File > Output: no launcher")
	}
	if s := b.MinSize(); s.Height < 44 {
		t.Errorf("a phone's launcher %v high", s.Height)
	}
	b.press()
	if r.selected != moreTabTitle || r.switcher.title != "More Output ▾" {
		t.Fatalf("a phone's launcher: %s chosen, the switcher %q", r.selected, r.switcher.title)
	}
	m := r.tabMenu(false)
	if last := m.Items[len(m.Items)-1]; last.Label != "More Output" || !last.Checked {
		t.Errorf("the switcher's menu ends with %q", last.Label)
	}
	var closeB *ribbonButton
	for _, x := range r.buttons {
		if x.label == "Close" {
			closeB = x
		}
	}
	if closeB == nil || closeB.MinSize().Height < 44 {
		t.Fatal("a phone's More tab: no Close a finger's size")
	}
	closeB.press()
	if r.more != nil || r.selected != "File" {
		t.Errorf("a phone's Close: %s chosen", r.selected)
	}
	b.press() // another tab from the switcher's menu closes it
	for _, it := range r.tabMenu(false).Items {
		if it.Label == "Edit" {
			it.Action()
		}
	}
	if r.more != nil || r.selected != "Edit" {
		t.Errorf("a phone's Edit chosen: %s chosen", r.selected)
	}
}
