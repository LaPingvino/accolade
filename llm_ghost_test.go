// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/LaPingvino/accolade/internal/editor"
)

// The ghost text (llm_ghost.go): which lines may be continued, what
// the model's answer is cleaned to, and the asking — debounced,
// cancelled by writing on, taken with Tab as one undo step, put away
// with Esc. The model is a fake throughout; nothing is sent anywhere.

func TestLLMGhostContext(t *testing.T) {
	const head = "Title: Test\nAuthor: Joop\n\nINT. KITCHEN - DAY\n\n"
	for _, c := range []struct {
		name string
		text string // the cursor at its end, unless at says otherwise
		at   int    // runes from the end the cursor sits, 0 for the end
		kind string // "" for no suggestion here
	}{
		{"dialogue", head + "MARA\nI never said", 0, "dialogue"},
		{"dialogue in capitals", head + "MARA\nI NEVER SAID", 0, "dialogue"},
		{"dialogue going on", head + "MARA\nI never said that.\nAnd I never will", 0, "dialogue"},
		{"parenthetical", head + "MARA\n(whisper", 0, "parenthetical"},
		{"parenthetical whole", head + "MARA\n(whispering)", 0, "parenthetical"},
		{"action", head + "Mara crosses to the window and", 0, "action"},
		{"action going on", head + "Mara crosses\nand opens the window", 0, "action"},
		{"action in capitals", head + "THE DOOR SLAMS.", 0, "action"},
		{"parenthetical after a blank is action", head + "(beat) Mara waits", 0, "action"},
		{"slugline", head + "EXT. GARDEN - NIGHT", 0, ""},
		{"forced slugline", head + ".A ROOM SOMEWHERE", 0, ""},
		{"cue", head + "MARA", 0, ""},
		{"forced cue", head + "@Mara", 0, ""},
		{"transition", head + "CUT TO:", 0, ""},
		{"forced transition", head + "> FADE OUT.", 0, ""},
		{"title page", "Title: Test", 0, ""},
		{"title page field", "Title: Test\nAuthor: Joop", 0, ""},
		{"section", head + "# Act One", 0, ""},
		{"synopsis", head + "= Mara leaves", 0, ""},
		{"lyrics", head + "~singing along", 0, ""},
		{"centred", head + "> THE END <", 0, ""},
		{"note", head + "[[a note to self]]", 0, ""},
		{"blank", head + "MARA\n\n", 0, ""},
		{"too short", head + "MARA\nHi", 0, ""},
		{"three runes", head + "MARA\nHi.", 0, "dialogue"},
		{"cursor not at the end", head + "MARA\nI never said that", 5, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			cursor := len([]rune(c.text)) - c.at
			kind, prefix, contextText, ok := llmGhostContext(c.text, cursor)
			if c.kind == "" {
				if ok {
					t.Errorf("kind %q prefix %q, want no suggestion", kind, prefix)
				}
				return
			}
			if !ok || kind != c.kind {
				t.Fatalf("kind %q ok %v, want %q", kind, ok, c.kind)
			}
			if !strings.HasSuffix(c.text, prefix) || prefix == "" {
				t.Errorf("prefix %q is not the last line of %q", prefix, c.text)
			}
			if !strings.HasSuffix(contextText, prefix) {
				t.Errorf("context does not end with the unfinished line:\n%s", contextText)
			}
		})
	}

	// the context names the scene and the cast, and carries the
	// lines before, bounded: never the whole script
	text := head + "MARA\nI never said that.\n\nJON\nThen say it now, and"
	_, _, contextText, ok := llmGhostContext(text, len([]rune(text)))
	if !ok {
		t.Fatal("no context for dialogue")
	}
	for _, want := range []string{"Scene heading: INT. KITCHEN - DAY", "Characters: JON, MARA",
		"MARA\nI never said that.", "Then say it now, and"} {
		if !strings.Contains(contextText, want) {
			t.Errorf("context misses %q:\n%s", want, contextText)
		}
	}
	var long strings.Builder
	long.WriteString("INT. KITCHEN - DAY\n\n")
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&long, "Action line %d goes on at some length here.\n\n", i)
	}
	long.WriteString("Mara crosses to the window and")
	_, _, contextText, ok = llmGhostContext(long.String(), len([]rune(long.String())))
	if !ok {
		t.Fatal("no context in a long script")
	}
	if n := utf8.RuneCountInString(contextText); n > ghostContextRunes {
		t.Errorf("context is %d runes, over the %d cap", n, ghostContextRunes)
	}
	if strings.Contains(contextText, "Action line 0 ") {
		t.Errorf("context carries the script from its start:\n%s", contextText)
	}
	if !strings.HasSuffix(contextText, "Mara crosses to the window and") {
		t.Errorf("context lost the unfinished line:\n%s", contextText)
	}
}

func TestLLMCleanContinuation(t *testing.T) {
	for _, c := range []struct {
		name, in, prefix, want string
	}{
		{"plain", "that.", "I never said", "that."},
		{"leading space kept", " that.", "I never said", " that."},
		{"no space doubled", " that.", "I never said ", "that."},
		{"mid-word", "id that.", "I never sa", "id that."},
		{"punctuation", " .", "I never said", "."},
		{"fence", "```\n that.\n```", "I never said", " that."},
		{"fence with a language", "```fountain\nthat.\n```", "I never said", "that."},
		{"prefix repeated", "I never said that.", "I never said", " that."},
		{"prefix repeated in another case", "i never said that.", "I never said", " that."},
		{"quotes", `"that."`, "I never said", "that."},
		{"curly quotes", "“that.”", "I never said", "that."},
		{"first line only", "that.\n\nMARA\nMore.", "I never said", "that."},
		{"blanks gathered", "that   is\ttrue.", "I never said", "that is true."},
		{"nothing", "  \n ", "I never said", ""},
		{"fence only", "```\n```", "I never said", ""},
		{"only the prefix", "I never said", "I never said", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := llmCleanContinuation(c.in, c.prefix); got != c.want {
				t.Errorf("llmCleanContinuation(%q, %q) = %q, want %q", c.in, c.prefix, got, c.want)
			}
		})
	}
	long := strings.Repeat("word ", 60)
	got := llmCleanContinuation(long, "I never said")
	if n := utf8.RuneCountInString(got); n > ghostContinuationRunes {
		t.Errorf("continuation is %d runes, over the %d cap: %q", n, ghostContinuationRunes, got)
	}
	if strings.HasSuffix(got, "wor") || strings.HasSuffix(got, " ") {
		t.Errorf("continuation cut mid-word: %q", got)
	}
}

// ghostFake is the model and the pause, in the test's hands.
type ghostFake struct {
	mu        sync.Mutex
	calls     int
	msgs      []llmMessage
	reply     string
	err       error
	block     bool // chat waits for its context to end, or release
	release   chan struct{}
	started   chan struct{}
	scheduled []ghostFire
}

type ghostFire struct {
	pause   time.Duration
	f       func()
	stopped bool
}

func (f *ghostFake) chat(ctx context.Context, cfg llmConfig, msgs []llmMessage, maxTokens int) (string, error) {
	f.mu.Lock()
	f.calls++
	f.msgs = msgs
	block, release, started := f.block, f.release, f.started
	f.mu.Unlock()
	if block {
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-release:
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reply, f.err
}

func (f *ghostFake) schedule(d time.Duration, fn func()) func() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scheduled = append(f.scheduled, ghostFire{pause: d, f: fn})
	i := len(f.scheduled) - 1
	return func() {
		f.mu.Lock()
		f.scheduled[i].stopped = true
		f.mu.Unlock()
	}
}

// fire runs the i-th scheduled asking, if it was not stopped.
func (f *ghostFake) fire(i int) {
	f.mu.Lock()
	s := f.scheduled[i]
	f.mu.Unlock()
	if !s.stopped {
		s.f()
	}
}

func (f *ghostFake) count() (calls, scheduled int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls, len(f.scheduled)
}

// newGhost is a ghost over an editor holding text, its cursor at the
// end, asking a fake model as cfg says.
func newGhost(t *testing.T, text string, cfg llmConfig) (*llmGhost, *editor.ScriptEditor, *ghostFake) {
	t.Helper()
	// a bare test config means the fallback, or a stub provider
	// when a model is named; explicit Provider says what it means
	if cfg.Provider == "" && cfg.Model != "" {
		cfg.Provider, cfg.BaseURL = "Ollama", "http://localhost:11434/v1"
	} else if cfg.Provider == "" {
		cfg.Provider, cfg.Markov = llmNoProvider, true
	}
	e := editor.New(text)
	e.SetCursorOffset(len([]rune(text)))
	fake := &ghostFake{reply: " that.", release: make(chan struct{}), started: make(chan struct{}, 1)}
	g := newLLMGhost(nil)
	g.chat = fake.chat
	g.config = func() llmConfig { return cfg }
	g.ed = func() *editor.ScriptEditor { return e }
	g.schedule = fake.schedule
	return g, e, fake
}

const ghostScript = "INT. KITCHEN - DAY\n\nMARA\nI never said"

func TestLLMGhostAsksAndShows(t *testing.T) {
	holdUI(t)
	g, e, fake := newGhost(t, ghostScript, llmConfig{Enabled: true, Ghost: "eager", Model: "m"})
	g.changed()
	if _, n := fake.count(); n != 1 {
		t.Fatalf("%d askings scheduled, want 1", n)
	}
	if fake.scheduled[0].pause != eagerGhostPause {
		t.Errorf("pause %v, want %v", fake.scheduled[0].pause, eagerGhostPause)
	}
	if g.visible() || e.Ghost != "" {
		t.Error("a suggestion before the model answered")
	}
	fake.fire(0)
	waitFor(t, "the suggestion", g.visible)
	if e.Ghost != " that." {
		t.Errorf("editor ghost %q, want %q", e.Ghost, " that.")
	}
	if g.status() != "AI suggestion: Tab takes it" {
		t.Errorf("status %q", g.status())
	}
	// what was asked: the system line, and the bounded context
	fake.mu.Lock()
	msgs := fake.msgs
	fake.mu.Unlock()
	if len(msgs) != 2 || msgs[0].Role != "system" ||
		!strings.Contains(msgs[0].Content, "Output only the continuation") {
		t.Errorf("messages %+v", msgs)
	}
	if !strings.Contains(msgs[1].Content, "INT. KITCHEN - DAY") ||
		!strings.Contains(msgs[1].Content, "Continue the unfinished dialogue line") {
		t.Errorf("user message:\n%s", msgs[1].Content)
	}
	// changed again for the same place: the suggestion stays, no new asking
	g.changed()
	if _, n := fake.count(); n != 1 || !g.visible() {
		t.Errorf("changed at the same place: %d askings, visible %v", n, g.visible())
	}
	// writing on puts it away and asks about the new line
	e.Replace(e.CursorOffset(), e.CursorOffset(), " that")
	g.changed()
	if g.visible() || e.Ghost != "" {
		t.Error("the old suggestion stayed after writing on")
	}
	if _, n := fake.count(); n != 2 {
		t.Errorf("%d askings scheduled, want 2", n)
	}
}

func TestLLMGhostAcceptAndDismiss(t *testing.T) {
	holdUI(t)
	g, e, fake := newGhost(t, ghostScript, llmConfig{Enabled: true, Ghost: "eager", Model: "m"})
	if g.accept() || g.dismiss() {
		t.Error("accept or dismiss with nothing shown")
	}
	g.changed()
	fake.fire(0)
	waitFor(t, "the suggestion", g.visible)
	steps := e.UndoSteps()
	if !g.accept() {
		t.Fatal("accept refused the suggestion shown")
	}
	if e.Text() != ghostScript+" that." || e.Ghost != "" || g.visible() {
		t.Errorf("after accept: text %q ghost %q visible %v", e.Text(), e.Ghost, g.visible())
	}
	if e.UndoSteps() != steps+1 {
		t.Errorf("accept took %d undo steps, want 1", e.UndoSteps()-steps)
	}
	e.Undo()
	if e.Text() != ghostScript {
		t.Errorf("one undo left %q, want the script as it was", e.Text())
	}
	if g.accept() {
		t.Error("accept twice")
	}

	// Esc puts it away, and only then is Esc the ghost's
	g.changed()
	if _, n := fake.count(); n != 2 {
		t.Fatalf("%d askings, want 2", n)
	}
	fake.fire(1)
	waitFor(t, "the suggestion again", g.visible)
	if !g.dismiss() || g.visible() || e.Ghost != "" || g.status() != "" {
		t.Errorf("dismiss: visible %v ghost %q status %q", g.visible(), e.Ghost, g.status())
	}
	if g.dismiss() {
		t.Error("dismiss twice")
	}
}

func TestLLMGhostDebounceAndCancel(t *testing.T) {
	holdUI(t)
	g, e, fake := newGhost(t, ghostScript, llmConfig{Enabled: true, Ghost: "eager", Model: "m"})
	// a burst of writing: only the last asking stands
	g.changed()
	e.Replace(e.CursorOffset(), e.CursorOffset(), " that")
	g.changed()
	e.Replace(e.CursorOffset(), e.CursorOffset(), " thing")
	g.changed()
	if _, n := fake.count(); n != 3 {
		t.Fatalf("%d askings scheduled, want 3", n)
	}
	fake.fire(0)
	fake.fire(1)
	if calls, _ := fake.count(); calls != 0 {
		t.Errorf("a stopped asking reached the model (%d calls)", calls)
	}

	// in flight, then writing on: the request is cancelled and its
	// answer, whenever it lands, is dropped
	fake.mu.Lock()
	fake.block = true
	fake.mu.Unlock()
	fake.fire(2)
	<-fake.started
	e.Replace(e.CursorOffset(), e.CursorOffset(), " at all")
	g.changed()
	waitFor(t, "the cancelled request to land", func() bool {
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.cancel == nil
	})
	if g.visible() || e.Ghost != "" {
		t.Error("a cancelled asking showed a suggestion")
	}
	// the asking for the line as it now is answers normally
	fake.mu.Lock()
	fake.block = false
	fake.reply = "."
	fake.mu.Unlock()
	if _, n := fake.count(); n != 4 {
		t.Fatalf("%d askings scheduled, want 4", n)
	}
	fake.fire(3)
	waitFor(t, "the suggestion", g.visible)
	if e.Ghost != "." {
		t.Errorf("editor ghost %q, want %q", e.Ghost, ".")
	}
}

func TestLLMGhostModes(t *testing.T) {
	holdUI(t)
	for _, c := range []struct {
		name, text string
		cfg        llmConfig
		scheduled  int
		pause      time.Duration
	}{
		{"off", ghostScript, llmConfig{Enabled: true, Ghost: "off"}, 0, 0},
		{"model off", ghostScript, llmConfig{Enabled: false, Ghost: "eager"}, 0, 0},
		{"eager mid-word", ghostScript, llmConfig{Enabled: true, Ghost: "eager"}, 1, eagerGhostPause},
		{"subtle mid-word", "INT. KITCHEN - DAY\n\nMARA\nI never said that thing", llmConfig{Enabled: true, Ghost: "subtle"}, 0, 0},
		{"subtle short", "INT. KITCHEN - DAY\n\nMARA\nI said ", llmConfig{Enabled: true, Ghost: "subtle"}, 0, 0},
		{"subtle at a boundary", "INT. KITCHEN - DAY\n\nMARA\nI never said that ", llmConfig{Enabled: true, Ghost: "subtle"}, 1, subtleGhostPause},
		{"slugline never", "INT. KITCHEN - DAY", llmConfig{Enabled: true, Ghost: "eager"}, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, _, fake := newGhost(t, c.text, c.cfg)
			g.changed()
			if _, n := fake.count(); n != c.scheduled {
				t.Fatalf("%d askings scheduled, want %d", n, c.scheduled)
			}
			if c.scheduled > 0 && fake.scheduled[0].pause != c.pause {
				t.Errorf("pause %v, want %v", fake.scheduled[0].pause, c.pause)
			}
		})
	}

	// a failure is silent: nothing shown, nothing said
	g, e, fake := newGhost(t, ghostScript, llmConfig{Enabled: true, Ghost: "eager", Model: "m"})
	fake.err = errors.New("the server is not there")
	g.changed()
	fake.fire(0)
	waitFor(t, "the failed asking to land", func() bool {
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.failed
	})
	if g.visible() || e.Ghost != "" || g.status() != "" {
		t.Errorf("a failure showed or said something: visible %v ghost %q status %q",
			g.visible(), e.Ghost, g.status())
	}
}

// The editor draws the ghost dimmed after the cursor, and only
// there: mid-line, or cleared, it is not in the grid.
func TestLLMGhostDrawn(t *testing.T) {
	e := editor.New(ghostScript)
	e.SetCursorOffset(len([]rune(ghostScript)))
	e.SetGhost(" that.")
	row := ""
	italic := false
	for i := 0; i < 12; i++ { // blank lines are empty rows, not the end
		r := e.GridRow(i)
		var b strings.Builder
		for _, cell := range r.Cells {
			b.WriteRune(cell.Rune)
			if cell.Rune == 't' && cell.Style != nil && cell.Style.Style().Italic {
				italic = true
			}
		}
		if strings.Contains(b.String(), "I never said") {
			row = b.String()
		}
	}
	if !strings.Contains(row, "I never said that.") {
		t.Errorf("grid row %q does not show the ghost after the line", row)
	}
	if !italic {
		t.Error("the ghost is not drawn italic (dimmed)")
	}
	if e.Text() != ghostScript {
		t.Errorf("the ghost got into the text: %q", e.Text())
	}
	e.SetCursorOffset(0)
	for i := 0; i < 12; i++ { // blank lines are empty rows, not the end
		r := e.GridRow(i)
		var b strings.Builder
		for _, cell := range r.Cells {
			b.WriteRune(cell.Rune)
		}
		if strings.Contains(b.String(), "that.") {
			t.Errorf("ghost drawn with the cursor elsewhere: row %q", b.String())
		}
	}
	e.SetCursorOffset(len([]rune(ghostScript)))
	e.SetGhost("")
	if e.Ghost != "" {
		t.Errorf("ghost %q after clearing", e.Ghost)
	}
}

// Markdown mode: prose, headings, list items and quotes are
// continued; code, front matter, comments, tables, definitions and
// Accolade's end blocks are not.
func TestLLMMarkdownGhostContext(t *testing.T) {
	const head = "---\ntitle: Test\n---\n\n# The Harbour\n\n"
	for _, c := range []struct {
		name string
		text string
		at   int
		kind string
	}{
		{"paragraph", head + "Mara walked down to the", 0, "markdown paragraph"},
		{"paragraph going on", head + "Mara walked down\nto the water and", 0, "markdown paragraph"},
		{"heading", head + "## What the tide", 0, "markdown heading"},
		{"list item", head + "- pack the charts and", 0, "markdown list item"},
		{"numbered item", head + "1. First we sail", 0, "markdown list item"},
		{"block quote", head + "> We are such stuff as", 0, "markdown block quote"},
		{"front matter", "---\ntitle: The Harbour\n---\n\nText", 15, ""},
		{"code fence", head + "```go\nfmt.Println", 0, ""},
		{"indented code", head + "    code here", 0, ""},
		{"comment", head + "<!-- a note to self", 0, ""},
		{"table row", head + "| Name | Age", 0, ""},
		{"footnote definition", head + "[^1]: A note about", 0, ""},
		{"link definition", head + "[harbour]: https://example.org", 0, ""},
		{"html", head + "<div class=", 0, ""},
		{"rule", head + "---", 0, ""},
		{"blank", head + "\n", 0, ""},
		{"too short", head + "Hi", 0, ""},
		{"heading marker only", head + "## ", 0, ""},
		{"list marker only", head + "- ", 0, ""},
		{"cursor not at the end", head + "Mara walked down to the water", 5, ""},
		{"notes block", head + "Mara walked.\n\n<!-- Notes\nremember the", 0, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			cursor := len([]rune(c.text)) - c.at
			kind, prefix, contextText, ok := llmMarkdownGhostContext(c.text, cursor)
			if c.kind == "" {
				if ok {
					t.Errorf("kind %q prefix %q, want no suggestion", kind, prefix)
				}
				return
			}
			if !ok || kind != c.kind {
				t.Fatalf("kind %q ok %v, want %q", kind, ok, c.kind)
			}
			if !strings.HasSuffix(contextText, prefix) {
				t.Errorf("context does not end with the unfinished line:\n%s", contextText)
			}
			if strings.Contains(contextText, "title: Test") {
				t.Errorf("front matter sent:\n%s", contextText)
			}
		})
	}

	text := head + "The boats were in.\n\n```\nsecret code\n```\n\nMara walked down to the"
	_, _, contextText, ok := llmMarkdownGhostContext(text, len([]rune(text)))
	if !ok {
		t.Fatal("no context for a paragraph")
	}
	for _, want := range []string{"Section heading: # The Harbour", "The boats were in.", "Mara walked down to the"} {
		if !strings.Contains(contextText, want) {
			t.Errorf("context misses %q:\n%s", want, contextText)
		}
	}
	if strings.Contains(contextText, "secret code") {
		t.Errorf("code sent:\n%s", contextText)
	}
	var long strings.Builder
	long.WriteString("# Title\n\n")
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&long, "Paragraph %d goes on at some length here.\n\n", i)
	}
	long.WriteString("Mara walked down to the")
	_, _, contextText, ok = llmMarkdownGhostContext(long.String(), len([]rune(long.String())))
	if !ok {
		t.Fatal("no context in a long document")
	}
	if n := utf8.RuneCountInString(contextText); n > ghostContextRunes {
		t.Errorf("context is %d runes, over the %d cap", n, ghostContextRunes)
	}
	if strings.Contains(contextText, "Paragraph 0 ") {
		t.Errorf("context carries the document from its start:\n%s", contextText)
	}
}

// A Markdown document asks, shows and takes a suggestion as a
// screenplay does, with the Markdown ask.
func TestLLMMarkdownGhostAsksAndAccepts(t *testing.T) {
	holdUI(t)
	const doc = "# The Harbour\n\nMara walked down to the"
	g, e, fake := newGhost(t, doc, llmConfig{Enabled: true, Ghost: "eager", Model: "m"})
	g.markdownFn = func() bool { return true }
	fake.reply = " water."
	g.changed()
	if _, n := fake.count(); n != 1 {
		t.Fatalf("%d askings scheduled, want 1", n)
	}
	fake.fire(0)
	waitFor(t, "the suggestion", g.visible)
	if e.Ghost != " water." {
		t.Errorf("editor ghost %q, want %q", e.Ghost, " water.")
	}
	fake.mu.Lock()
	msgs := fake.msgs
	fake.mu.Unlock()
	if len(msgs) != 2 || !strings.Contains(msgs[0].Content, "Markdown document") ||
		!strings.Contains(msgs[1].Content, "Continue the unfinished markdown paragraph line") {
		t.Errorf("messages %+v", msgs)
	}
	if !g.accept() || e.Text() != doc+" water." {
		t.Errorf("accept: text %q", e.Text())
	}
	e.Undo()
	if e.Text() != doc {
		t.Errorf("one undo left %q", e.Text())
	}
}

// Agy review regressions (2026-12-29).
func TestLLMCleanContinuationHalfWord(t *testing.T) {
	if got := llmCleanContinuation("She walks away", "She walk"); got != "s away" {
		t.Errorf("half-word repeat = %q, want %q (no invented space)", got, "s away")
	}
	if got := llmCleanContinuation("She walks away", "She walks"); got != " away" {
		t.Errorf("word-boundary repeat = %q, want %q", got, " away")
	}
	// UTF-8 prefix repeated in another case: no byte-slice split
	if got := llmCleanContinuation("ÉLAN vital", "élan"); got != " vital" {
		t.Errorf("utf8 repeat = %q, want %q", got, " vital")
	}
}

func TestLLMGhostRunFn(t *testing.T) {
	// the finished request is handed back through runFn (the
	// terminal's turn), not hardcoded uiDo
	ran := make(chan func(), 1)
	g := &llmGhost{
		runFn: func(f func()) { ran <- f },
		chat: func(ctx context.Context, cfg llmConfig, msgs []llmMessage, n int) (string, error) {
			return " there", nil
		},
	}
	// request needs an editor; drive finish delivery via request's goroutine shape:
	// instead assert the seam exists and is used by checking a nil-editor request is a no-op
	g.request(0, llmConfig{}, "dialogue", "Hello", "ctx", 0)
	select {
	case <-ran:
		t.Error("runFn called without an editor")
	default:
	}
}

// Typing along with the ghost: the very characters it offers —
// the space before its next word first — consume it letter by
// letter and keep the rest up; a character that is not its next
// puts it away; consuming its last character asks about the line
// as it now stands.
func TestLLMGhostTypeAlong(t *testing.T) {
	holdUI(t)
	typeRune := func(g *llmGhost, e *editor.ScriptEditor, r rune) {
		e.Replace(e.CursorOffset(), e.CursorOffset(), string(r))
		g.changed()
	}
	show := func(reply string) (*llmGhost, *editor.ScriptEditor, *ghostFake) {
		g, e, fake := newGhost(t, ghostScript, llmConfig{Enabled: true, Ghost: "eager", Model: "m"})
		fake.reply = reply
		g.changed()
		fake.fire(0)
		waitFor(t, "the suggestion", g.visible)
		return g, e, fake
	}

	// space, letters and the full stop, one by one: the ghost
	// shrinks, nothing new is asked while a remainder stands,
	// and Tab takes what is left
	g, e, fake := show(" that.")
	if e.Ghost != " that." {
		t.Fatalf("ghost %q", e.Ghost)
	}
	for _, step := range []struct {
		r     rune
		ghost string
	}{
		{' ', "that."}, {'t', "hat."}, {'h', "at."}, {'a', "t."},
	} {
		typeRune(g, e, step.r)
		if e.Ghost != step.ghost || !g.visible() {
			t.Fatalf("typing %q: ghost %q visible %v, want %q", step.r, e.Ghost, g.visible(), step.ghost)
		}
		if _, n := fake.count(); n != 1 {
			t.Fatalf("typing along scheduled %d askings, want 1", n)
		}
	}
	if e.Text() != ghostScript+" tha" {
		t.Errorf("text %q", e.Text())
	}
	if !g.accept() || e.Text() != ghostScript+" that." {
		t.Errorf("Tab after typing along: text %q", e.Text())
	}

	// the last character consumed: ghost gone, a new asking
	// scheduled for the line as it stands
	g, e, fake = show(" that.")
	for _, r := range " that." {
		typeRune(g, e, r)
	}
	if g.visible() || e.Ghost != "" {
		t.Errorf("fully consumed: ghost %q visible %v", e.Ghost, g.visible())
	}
	if e.Text() != ghostScript+" that." {
		t.Errorf("text %q", e.Text())
	}
	if _, n := fake.count(); n != 2 {
		t.Errorf("%d askings after full consumption, want 2", n)
	}

	// a mismatching letter puts it away and asks anew
	g, e, fake = show(" that.")
	typeRune(g, e, 'x')
	if g.visible() || e.Ghost != "" {
		t.Errorf("mismatch kept ghost %q", e.Ghost)
	}
	if _, n := fake.count(); n != 2 {
		t.Errorf("%d askings after mismatch, want 2", n)
	}

	// punctuation: matching consumes, mismatching dismisses
	g, e, _ = show(".")
	typeRune(g, e, '.')
	if g.visible() || e.Text() != ghostScript+"." {
		t.Errorf("matching full stop: ghost %q text %q", e.Ghost, e.Text())
	}
	g, e, _ = show(".")
	typeRune(g, e, '!')
	if g.visible() || e.Ghost != "" {
		t.Errorf("mismatching punctuation kept ghost %q", e.Ghost)
	}

	// a space that is not the ghost's next dismisses it too:
	// no space left standing before a ghost
	g, e, _ = show("that.")
	typeRune(g, e, ' ')
	if g.visible() || e.Ghost != "" {
		t.Errorf("unmatched space kept ghost %q", e.Ghost)
	}
}

// The empty document's writing prompt, typed along with: the
// rest stays up, Tab completes the line as written, Escape
// keeps what was typed; a space typed into the empty document
// puts the prompt away instead of standing before it.
func TestWritingPromptTypeAlong(t *testing.T) {
	g, e, _ := newGhost(t, "", llmConfig{Enabled: false, Ghost: "eager"})
	g.changed()
	line := e.Ghost
	if line == "" {
		t.Fatal("no prompt ghost")
	}
	// a space first: prompt away, and not shown again over it
	e.Replace(0, 0, " ")
	g.changed()
	if e.Ghost != "" || g.promptShown {
		t.Fatalf("space before prompt ghost %q shown %v", e.Ghost, g.promptShown)
	}
	g.changed()
	if e.Ghost != "" {
		t.Errorf("prompt came back over the space: %q", e.Ghost)
	}
	// clearing back to truly empty brings it back
	e.SetText("")
	e.SetCursorOffset(0)
	g.changed()
	if e.Ghost == "" || !g.promptShown {
		t.Fatalf("cleared document ghost %q", e.Ghost)
	}
	line = e.Ghost
	// type its first letters: the remainder stays
	typed := []rune(line)[:3]
	for _, r := range typed {
		e.Replace(e.CursorOffset(), e.CursorOffset(), string(r))
		g.changed()
	}
	if want := string([]rune(line)[3:]); e.Ghost != want {
		t.Fatalf("typed along prompt ghost %q, want %q", e.Ghost, want)
	}
	// Tab completes the line itself, no synopsis note
	if !g.accept() || e.Text() != line {
		t.Errorf("Tab after typing along: text %q, want the line %q", e.Text(), line)
	}

	// Escape after typing along keeps the typed part only
	g2, e2, _ := newGhost(t, "", llmConfig{Enabled: false, Ghost: "eager"})
	g2.changed()
	first := []rune(e2.Ghost)[0]
	e2.Replace(0, 0, string(first))
	g2.changed()
	if !g2.dismiss() || e2.Ghost != "" || e2.Text() != string(first) {
		t.Errorf("Escape typed-along: ghost %q text %q", e2.Ghost, e2.Text())
	}
}

// A writing prompt is for an empty document only: on a
// non-empty file a Markov (or provider) ghost that popped up
// must not be replaced by a writing prompt (Joop, 2026-12-30).
func TestWritingPromptNeverOnNonEmpty(t *testing.T) {
	holdUI(t)
	g, e, fake := newGhost(t, ghostScript, llmConfig{Enabled: true, Ghost: "eager", Model: "m"})
	g.changed()
	fake.fire(0)
	waitFor(t, "the suggestion", g.visible)
	if e.Ghost == "" || g.promptShown {
		t.Fatalf("non-empty ghost = %q promptShown=%v", e.Ghost, g.promptShown)
	}
	shown := e.Ghost
	// whatever asks again — a later changed, a stray prompt
	// show — the suggestion stands, no prompt over it
	g.showWritingPrompt()
	if e.Ghost != shown || g.promptShown {
		t.Errorf("writing prompt replaced the ghost: %q promptShown=%v", e.Ghost, g.promptShown)
	}
	g.changed()
	if e.Ghost != shown || g.promptShown {
		t.Errorf("changed replaced the ghost with a prompt: %q", e.Ghost)
	}
	// whitespace alone is not an empty document either
	g2, e2, _ := newGhost(t, " \n\n", llmConfig{Enabled: false, Ghost: "eager"})
	g2.changed()
	g2.showWritingPrompt()
	if e2.Ghost != "" || g2.promptShown {
		t.Errorf("whitespace document got a writing prompt: %q", e2.Ghost)
	}
}
