// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"github.com/LaPingvino/accolade/internal/structure"
	"github.com/LaPingvino/lexington/rules"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// newScriptEditor creates the screenplay editor (internal/editor) with
// Accolade's behaviour: Fountain colouring, and on Enter the completed line
// is formatted and the next one indented (dialogue after a character
// name). Formatting only touches the line just completed and is one undo
// step together with the line break.
func newScriptEditor(w *MainWindow) *editor.ScriptEditor {
	e := editor.New("")
	e.Syntax = true
	e.OnEnter = func() bool { return completeLine(w, e) }
	if w != nil {
		e.OnTaggedStep = w.onTaggedStep // an issue's step: the drafts store follows (issue_undo.go)
	}
	tab := &completer{starts: w.sceneStarts}
	if w != nil {
		tab.first = func(cursor int) ([]string, []string) { return w.suggester().firsts(cursor) }
		tab.lang = func() rules.Language { return w.lex().Language(w.language) }
		tab.chosen = func(*completion) int { return w.compl.chosenNow() }
		w.complete = tab
		w.llm = newLLMGhost(w)
	}
	e.OnTab = func() bool {
		if w != nil && w.scriptFolds.cycleHere() {
			return true
		}
		if w != nil && w.compl.tab() { // the completion list's chosen one, while it is open (complete_list.go)
			return true
		}
		if w != nil && w.compl.open() && tab.tab(e) { // going through the completions shown
			return true
		}
		if w != nil && !w.markdown && w.suggester().tab() { // from the source (suggest.go)
			return true
		}
		if (w == nil || !w.markdown) && tab.tab(e) { // names and headings: a screenplay's
			return true
		}
		if w != nil && w.llm != nil && w.llm.accept() { // AI ghost text, when no list is open
			return true
		}
		return flowTab(w) // the Final Draft flow (keyflow.go)
	}
	vi := attachVim(w, e, true)
	if w != nil {
		w.scriptFolds = newFolds(w, e, w.outlineItems)
		w.scriptFolds.blocks = true // Accolade's own blocks fold away (block_folds.go)
		e.Hidden = w.zoomHidden     // a part open alone, the title page hidden (zoom.go)
		e.OnHidden = w.zoomReach
		e.OnPageEdge = w.zm().pageEdge // Page Down past the part open alone: the next part
		e.Chips = w.editorChips        // and its links and storyboard frames are chips (link_chips.go, storyboard.go)
		e.OnChipPressed = w.chipPressed
		e.OnChipTapped = w.chipTapped
		e.Tags = w.guessTags // a scene's guessed link beside its heading (linkup.go)
		e.OnTagTapped = w.guessTagTapped
		e.Marks = w.marksShown     // the revisions' colours, the notes' marks (notes_marks.go)
		e.OnPeer = w.peerTip       // whose bar in the gutter (collab_cursors.go)
		e.Inks = w.editorInksShown // breakdown tags and spelling underlines
		e.OnSecondaryTapped = w.showTagMenu
		w.vim = vi
	}
	return e
}

// attachVim gives an editor the window's keys: vim or helix as the
// preferences say (vim.go), the menu's shortcuts in full screen, and
// brackets closed as they are typed. script: the screenplay editor, whose
// vim moves through the outline (a document's does not); each folds its
// own headings.
func attachVim(w *MainWindow, e *editor.ScriptEditor, script bool) *vim {
	var s session
	if w != nil {
		s = w
	}
	vi := attachKeys(s, e, script)
	vi.org = func(cmd string) bool { return script && w != nil && w.org(cmd) }
	vi.noticed = func(what string, line int) {
		if script && w != nil {
			w.tipNoticed(what, line)
		}
	}
	vi.fold = func(cmd rune) {
		if w == nil {
			return
		}
		f := w.foldsOf(e)
		if f == nil {
			return
		}
		switch cmd {
		case 'a':
			f.fold(false, true)
		case 'c':
			f.fold(false, false)
		case 'o':
			f.fold(true, false)
		case 'R':
			f.foldAll(true)
		case 'M':
			f.foldAll(false)
		case 'i', 'u', 'U': // Open Alone: the script's (zoom.go)
			if e != w.textEditor {
				w.setStatus(T("Open Alone works in the script's editor"))
				return
			}
			switch cmd {
			case 'i':
				w.zoomIn()
			case 'u':
				w.zoomOut()
			default:
				w.zoomShowAll()
			}
		}
	}
	if script && w != nil {
		vi.zoomPage = w.zoomPage
	}
	onKey, onShortcut, onRune := e.OnKey, e.OnShortcut, e.OnRune
	e.OnKey = func(k *fyne.KeyEvent) bool {
		logKey("typed key %s", k.Name)
		if w != nil {
			w.tipInput() // no tip while typing (tips.go)
		}
		if script && w != nil && w.compl.key(k) { // the completion list's ↑↓, Enter, Esc (complete_list.go)
			return true
		}
		// Esc puts a suggestion away; vim's insert mode ends too
		if script && k.Name == fyne.KeyEscape && w != nil && w.llm != nil && w.llm.dismiss() && !vi.active() {
			return true
		}
		if script && k.Name == fyne.KeyEscape && w != nil && w.suggest != nil && w.suggest.dismiss() && !vi.active() {
			return true
		}
		if script && w != nil && w.citeKey(k) { // the @ list's keys while it is open (cite_complete.go)
			return true
		}
		return onKey(k)
	}
	e.OnShortcut = func(s fyne.Shortcut) bool {
		logKey("shortcut %s", s.ShortcutName())
		if plainPasteKey(s) { // Ctrl+Shift+V: Paste in any mode, vim's normal mode's too
			e.TypedShortcut(&fyne.ShortcutPaste{Clipboard: commandClip{fyne.CurrentApp().Clipboard()}})
			return true
		}
		if vi.blockWanted() && keyPaste(s) { // the Ctrl+V key is blockwise visual, not the menu's Paste
			return onShortcut(s)
		}
		if w != nil && w.menuShortcut(s) {
			return true
		}
		return onShortcut(s)
	}
	e.OnRune = func(r rune) bool {
		logKey("character %q", r)
		if w != nil {
			w.tipInput()
		}
		return onRune(r)
	}
	e.OnKeyDown = func(k *fyne.KeyEvent) { logKey("down %s", k.Name) }
	if w != nil { // Alt let go alone: the ribbon's key tips (ribbon.go)
		e.OnKeyUp = func(k *fyne.KeyEvent) { logKey("up %s", k.Name); w.altUp(k.Name) }
		e.OnFocusLost = w.altCancel
	}
	return vi
}

// attachKeys gives an editor a session's keys, as both front ends have
// them: vim or helix as the preferences say (vim.go), Tab's cue typed in
// capitals (keyflow.go), brackets closed as they are typed. s may be nil
// (an editor alone). script: the script's editor, read as its units.
func attachKeys(s session, e *editor.ScriptEditor, script bool) *vim {
	none := isNilSession(s)
	vi := newVim(e)
	vi.on = func() bool { return !none && s.editorKeys() != "standard" }
	vi.helix = func() bool { return !none && s.editorKeys() == "helix" }
	vi.status = func(text string) {
		if !none {
			s.setStatus(text)
		}
	}
	vi.search = func() {
		if !none {
			s.showFind()
		}
	}
	vi.ex = func(visual [2]int) {
		if !none {
			s.showExWith(visual, "")
		}
	}
	vi.tree = func() *structure.Tree { // the script as the session reads it (its language's headings)
		if !script || none || s.isMarkdown() {
			return nil
		}
		tr, _ := s.structTree(e.Text())
		return tr
	}
	vi.beats = func() []beatAt { // the session's: its language's headings, Every Section Is a Beat
		if !script || none || s.isMarkdown() {
			return nil
		}
		text := e.Text()
		if b := scriptBeats(text, outlineOf(text, s.sceneStarts()), s.everySection()); b != nil {
			return b
		}
		return []beatAt{} // none: not read plainly again
	}
	vi.caseRead = func(lost []int) caseRead { // the script's names, its language's elements (case.go)
		if none {
			return readForCase(e.Text(), nil, lost)
		}
		return s.caseReadOf(e, lost)
	}
	vi.exWith = func(visual [2]int, text string) {
		if !none {
			s.showExWith(visual, text)
		}
	}
	vi.prompt = func(label string, names []string, done func(string)) {
		if !none {
			s.showPromptNames(label, names, done)
		}
	}
	e.OnKey = vi.key
	e.OnShortcut = vi.shortcut
	e.OnRune = func(r rune) bool {
		if vi.rune(r) {
			return true
		}
		if script && unicode.IsLower(r) && cueHere(s) { // a cue Tab started: in capitals
			e.Edit(func(b *buffer.Buffer) { b.Insert(string(unicode.ToUpper(r))) })
			return true
		}
		if none || s.prefs() == nil || !s.prefs().GetBoolean("auto-close-brackets") {
			return false
		}
		return closeBracket(e, r)
	}
	return vi
}

// brackets are the pairs closed as they are typed: a parenthetical, a
// note ([[...]]).
var brackets = map[rune]rune{'(': ')', '[': ']'}

// closeBracket types an opening bracket with its closing one after the
// cursor (or around the selection), and steps over a closing bracket
// that is already there. It reports false for other characters.
func closeBracket(e *editor.ScriptEditor, r rune) bool {
	if closing, ok := brackets[r]; ok {
		e.Edit(func(b *buffer.Buffer) {
			b.Group(func() {
				start, end := b.Selection()
				sel := b.Slice(start, end)
				b.Replace(start, end, string(r)+sel+string(closing))
				if sel == "" {
					b.SetCursor(start+1, false)
				} else {
					b.Select(start+1, start+1+len([]rune(sel)))
				}
			})
		})
		return true
	}
	for _, closing := range brackets {
		if r != closing {
			continue
		}
		b := e.Buffer()
		if c := b.Cursor(); !b.HasSelection() && c < b.Len() && b.Slice(c, c+1) == string(r) {
			e.Navigate(func(b *buffer.Buffer) { b.SetCursor(c+1, false) })
			return true
		}
	}
	return false
}

// completeLine handles Enter: format the current line if the cursor is at
// its end, then break the line. It reports false
// to leave Enter to the editor (auto-indent off, or a selection).
func completeLine(w *MainWindow, e *editor.ScriptEditor) bool {
	var s session
	if w != nil {
		s = w
	}
	return enterLine(s, e)
}

// enterLine is completeLine in a session (nil: an editor alone).
func enterLine(s session, e *editor.ScriptEditor) bool {
	none := isNilSession(s)
	if !none && !autoIndent(s) {
		return false
	}
	if !none && s.isMarkdown() { // no screenplay elements: lists go on
		return continueList(e)
	}
	if e.SelectedText() != "" {
		return false
	}
	if flowEnter(s) { // the Final Draft flow (keyflow.go)
		return true
	}

	text := []rune(e.Text())
	cursor := e.CursorOffset()
	start, end := lineBounds(text, cursor)
	line := string(text[start:end])

	formatted, kind := line, ""
	if cursor == end {
		prev := ""
		if start > 0 {
			ps, _ := lineBounds(text, start-1)
			prev = string(text[ps : start-1])
		}
		var starts []string
		if !none {
			starts = s.sceneStarts()
		}
		formatted, kind = formatCompletedLine(prev, line, starts)
	}
	// after a scene heading, the blank line Fountain wants and the action
	breaks := "\n"
	if kind == "Scene Heading" && flowOn(s) {
		breaks = "\n\n"
	}

	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			if formatted != line {
				b.Replace(start, end, formatted)
			}
			b.Insert(breaks)
		})
	})
	if len(breaks) == 2 {
		flowHeadingDone(s)
	}
	return true
}

// lineBounds returns the rune range [start, end) of the line containing pos.
func lineBounds(text []rune, pos int) (start, end int) {
	start, end = pos, pos
	for start > 0 && text[start-1] != '\n' {
		start--
	}
	for end < len(text) && text[end] != '\n' {
		end++
	}
	return start, end
}

// formatCompletedLine returns how a just-completed line should look, given
// the line before it, and which element it is. Lines that are not clearly
// a screenplay element are returned unchanged.
func formatCompletedLine(prev, line string, starts []string) (string, string) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return line, "Empty"
	}
	upper := strings.ToUpper(trimmed)
	afterBlank := strings.TrimSpace(prev) == ""

	switch {
	case isSceneHeadingIn(upper, starts) && afterBlank:
		return upper, "Scene Heading"
	case isTransition(upper) && afterBlank:
		// Only "...TO:" is a transition by itself in Fountain; others such
		// as FADE OUT. need the ">" marker for other Fountain apps (and
		// the PDF export) to read them as one.
		if !strings.HasSuffix(upper, "TO:") && !strings.HasPrefix(upper, ">") {
			upper = "> " + upper
		}
		return upper, "Transition"
	case strings.HasPrefix(trimmed, "(") && strings.HasSuffix(trimmed, ")") && !afterBlank:
		return trimmed, "Parenthetical"
	case isCharacterCue(trimmed) && afterBlank:
		return trimmed, "Character"
	}
	return line, "Action"
}

// isSceneHeading reports whether a line starts like an English scene
// heading.
func isSceneHeading(line string) bool { return isSceneHeadingIn(line, nil) }

// isTransition follows Fountain: an uppercase line ending in TO:, or one
// forced with ">", plus the usual endings like FADE OUT. that a writer types
// without the marker. FADE IN: is deliberately not one.
func isTransition(line string) bool {
	upper := strings.ToUpper(strings.TrimSpace(line))
	if strings.HasSuffix(upper, " TO:") || upper == "CUT TO:" {
		return true
	}
	if strings.HasPrefix(upper, ">") && !strings.HasSuffix(upper, "<") {
		return true
	}
	switch upper {
	case "FADE OUT.", "FADE OUT:", "FADE TO BLACK.", "THE END":
		return true
	}
	return false
}

// isCharacterCue reports whether a trimmed line reads as a character name:
// entirely uppercase with at least one letter, optionally followed by an
// extension like (V.O.) or (CONT'D).
func isCharacterCue(trimmed string) bool {
	name := trimmed
	if i := strings.Index(trimmed, "("); i > 0 && strings.HasSuffix(trimmed, ")") {
		name = strings.TrimSpace(trimmed[:i])
	}
	if len(name) < 2 || strings.HasSuffix(name, ":") || strings.ContainsAny(name, ".!?") {
		return false
	}
	// capitals only, and at least one (Hebrew, Arabic: no cue without @)
	return name == strings.ToUpper(name) && strings.IndexFunc(name, unicode.IsUpper) >= 0
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
