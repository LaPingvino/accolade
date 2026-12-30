// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/inquire/syntax"
)

// Ghost text: while the writer writes a screenplay, the model (llm.go,
// off unless turned on) is asked to continue the line the cursor is
// on, and its answer is drawn dimmed after the cursor
// (editor.ScriptEditor.Ghost). Tab takes it, as one undo step; Esc or
// writing another way puts it away, and typing along with it — the
// very letters it offers, a space or a full stop included — consumes
// it letter by letter, the rest staying up (consumeTyped). Nothing
// is asked while the writer is still
// typing: changed, called after every edit and cursor move, waits for
// a pause first, and a new change cancels whatever was pending or in
// flight, so at most one request is ever out and its answer is only
// shown for the exact place it was asked about.
//
// How eagerly it asks is the llm-ghost setting (llmConfig.Ghost):
//
//   - "off": never;
//   - "subtle": only at a word boundary — the line ends with a space
//     and holds at least subtleGhostRunes runes already — and only
//     after a longer pause, so it offers at the ends of thoughts
//     rather than mid-word;
//   - anything else ("eager", the default): any eligible line, after
//     the shorter pause.
//
// Only dialogue, action and parenthetical lines are continued
// (llmGhostContext): never a slugline, a character cue, a transition
// or the title page, where a wrong guess is a wrong element. In a
// Markdown document (llmMarkdownGhostContext) prose paragraphs,
// headings, list items and block quotes are continued, never code,
// front matter, comments, tables or the notes and character blocks
// Accolade keeps at the document's end. What is sent is bounded —
// the scene or section heading, the cast, the last few dozen lines
// and the unfinished line — never the whole document. A failure is
// silent: no suggestion, no message; the writer who wants to know
// why looks at the model settings, where the test button answers.

const (
	// eagerGhostPause is the pause in writing before an eager
	// suggestion is asked for; subtleGhostPause, subtle mode's.
	eagerGhostPause  = 400 * time.Millisecond
	subtleGhostPause = 900 * time.Millisecond
	// subtleGhostRunes is the least a line holds (trimmed) before
	// subtle mode asks about it.
	subtleGhostRunes = 12
	// ghostTimeout bounds one request: a model that has not answered
	// by then is not waited for, the writing has moved on.
	ghostTimeout = 20 * time.Second
	// ghostMaxTokens caps the reply; the continuation shown is capped
	// again in runes (llmCleanContinuation).
	ghostMaxTokens = 80
)

// llmGhost is one window's ghost text. Its state is the UI
// goroutine's, as the editor's is; the request itself runs in its own
// goroutine and hands its answer back through uiDo. The function
// fields are the seams the tests drive: the model, the settings, the
// editor and the pause.
type llmGhost struct {
	w *MainWindow
	// host hooks for a session without a window (the terminal):
	// markdown, status and scene starts; nil reads the window's
	markdownFn func() bool
	statusFn   func(string)
	startsFn   func() []string
	// adaptFn prepares the adaptation context (llm_adapt.go) for a
	// request; nil reads the window's
	adaptFn func(text string, cursor int) string
	// docLangFn is the document's language (document_language.go);
	// nil reads the window's
	docLangFn func() string
	// runFn hands a finished request back to the front end's turn;
	// nil is uiDo (the window). The terminal sets it to its timers'
	// run, or the answer never redraws there.
	runFn func(func())

	// chat asks the model; nil is newLLMClient(cfg).chat.
	chat func(ctx context.Context, cfg llmConfig, msgs []llmMessage, maxTokens int) (string, error)
	// complete is raw completion for base models; nil is the client's
	complete func(ctx context.Context, cfg llmConfig, prompt string, maxTokens int) (string, error)
	// config reads the model settings; nil is llmConfigFrom(GetSettings()).
	config func() llmConfig
	// ed is the editor suggested in; nil is the window's script
	// editor, read late (the ghost is made before it is set).
	ed func() *editor.ScriptEditor
	// schedule runs f after d unless stopped first, and gives the
	// stop; nil is the window's debounce (its timers stop with it).
	schedule func(d time.Duration, f func()) func()

	mu     sync.Mutex
	gen    uint64             // the asking generation: a stale answer is dropped
	timer  *uiTimer           // the debounce's slot (schedule nil)
	stop   func()             // stops a scheduled asking (schedule set)
	cancel context.CancelFunc // the request in flight, if any
	text   string             // the suggestion shown, "" for none
	at     int                // the cursor offset it continues
	prefix string             // the line it continues, as written then
	failed bool               // the last asking failed (silent: status says nothing)
	// the empty document's writing prompt (writing_prompt.go):
	// shown as ghost text, Tab starts with it, typing another
	// way replaces it, typing along with it adopts it as the
	// line being written (promptTyped), clearing the document
	// (or Escape) rerolls it, and whitespace typed into the
	// empty document puts it away: a prompt is for a truly
	// empty document only, never shown over the spaces
	promptLine  string
	promptShown bool
	promptTyped bool
	wasEmpty    bool
	// promptGen drops a stale localisation answer; promptAsked
	// is the built-in line a localisation was last asked for, so
	// staying empty does not ask again (llm_prompt_lang.go)
	promptGen   uint64
	promptAsked string
}

// newLLMGhost is the window's ghost text, asking as the settings say.
func newLLMGhost(w *MainWindow) *llmGhost {
	return &llmGhost{w: w}
}

func (g *llmGhost) editor() *editor.ScriptEditor {
	if g.ed != nil {
		return g.ed()
	}
	if g.w == nil {
		return nil
	}
	return g.w.textEditor
}

func (g *llmGhost) cfg() llmConfig {
	if g.config != nil {
		return g.config()
	}
	return llmConfigFrom(GetSettings())
}

func (g *llmGhost) ask(ctx context.Context, cfg llmConfig, msgs []llmMessage) (string, error) {
	if g.chat != nil {
		return g.chat(ctx, cfg, msgs, ghostMaxTokens)
	}
	return newLLMClient(cfg).chat(ctx, msgs, ghostMaxTokens)
}

// changed is called after every edit and cursor move: the suggestion
// shown no longer belongs to where the writing is (unless it still
// does, exactly), whatever was pending or in flight is cancelled,
// and a new asking is scheduled if the line, the settings and the
// mode allow one.
func (g *llmGhost) changed() {
	if g == nil {
		return
	}
	e := g.editor()
	if e == nil || e.SelectedText() != "" {
		g.clear()
		return
	}
	cfg := g.cfg()
	if !strings.EqualFold(strings.TrimSpace(cfg.Ghost), "off") && g.consumeTyped(e) {
		return // typing along with the ghost: the rest stays up
	}
	if e.Text() == "" &&
		!strings.EqualFold(strings.TrimSpace(cfg.Ghost), "off") {
		g.showWritingPrompt()
		return
	}
	g.mu.Lock()
	g.wasEmpty, g.promptShown = false, false
	g.mu.Unlock()
	if !cfg.ready() || strings.EqualFold(strings.TrimSpace(cfg.Ghost), "off") {
		g.clear()
		return
	}
	// only the line itself is looked at here, on every keystroke;
	// the context (cast, previous lines) is built in fire, once
	// the pause has passed and an asking is really made
	prefix, ok := g.lineIn(e.Text(), e.CursorOffset())
	if !ok || editor.RTL(prefix) {
		// a right-to-left line's continuation is not drawn (ghost.go),
		// so it is not offered either: Tab must never take what the
		// writer cannot see
		g.clear()
		return
	}
	g.mu.Lock()
	shown := g.text != "" && g.at == e.CursorOffset() && g.prefix == prefix
	g.mu.Unlock()
	if shown {
		return // still this line's suggestion: leave it, ask nothing
	}
	subtle := strings.EqualFold(strings.TrimSpace(cfg.Ghost), "subtle")
	if subtle && (!strings.HasSuffix(prefix, " ") ||
		utf8.RuneCountInString(strings.TrimSpace(prefix)) < subtleGhostRunes) {
		g.clear()
		return
	}
	pause := eagerGhostPause
	if subtle {
		pause = subtleGhostPause
	}
	gen := g.clear()
	at := e.CursorOffset()
	g.mu.Lock()
	g.failed = false
	g.mu.Unlock()
	fire := func() {
		kind, now, contextText, ok := g.contextIn(e.Text(), at)
		if !ok || now != prefix {
			return
		}
		g.request(gen, cfg, kind, prefix, contextText, at)
	}
	if g.schedule != nil {
		stop := g.schedule(pause, fire)
		g.mu.Lock()
		g.stop = stop
		g.mu.Unlock()
		return
	}
	if g.w != nil {
		g.w.debounce(&g.timer, pause, fire)
		return
	}
	t := time.AfterFunc(pause, func() { uiDo(fire) })
	g.mu.Lock()
	g.stop = func() { t.Stop() }
	g.mu.Unlock()
}

// consumeTyped is typing along with the ghost: one character typed
// at the cursor that is the very character the ghost offers next —
// a letter, the space before its next word, its full stop —
// consumes that character of the ghost and keeps the rest up, so
// the writer can type the suggestion out themselves and Tab only
// for what is left. It reports whether a remainder is still shown;
// a character that is not the ghost's next (or any larger edit)
// reports false and changed puts the ghost away as before, and so
// does consuming the ghost's last character, so changed goes on to
// ask about the line as it now stands. Whatever asking was pending
// or in flight belonged to the line before the character, so it is
// cancelled: a provider answer must not replace the remainder the
// writer is typing along with.
func (g *llmGhost) consumeTyped(e *editor.ScriptEditor) bool {
	g.mu.Lock()
	text, at, prefix, prompt := g.text, g.at, g.prefix, g.promptShown
	g.mu.Unlock()
	if text == "" || e.CursorOffset() != at+1 {
		return false
	}
	runes := []rune(e.Text())
	if at < 0 || at >= len(runes) {
		return false
	}
	r := runes[at]
	if head, _ := utf8.DecodeRuneInString(text); r != head {
		return false
	}
	if prompt {
		// the writing prompt is adopted as the line itself: the
		// document is exactly the part typed so far
		if e.Text() != prefix+string(r) {
			return false
		}
	} else if p, ok := g.lineIn(e.Text(), e.CursorOffset()); !ok || p != prefix+string(r) {
		return false
	}
	rest := text[len(string(r)):]
	g.mu.Lock()
	g.gen++
	stop, cancelReq := g.stop, g.cancel
	g.stop, g.cancel = nil, nil
	g.text, g.at, g.prefix = rest, at+1, prefix+string(r)
	if prompt {
		g.promptTyped = true
	}
	if rest == "" {
		g.promptShown, g.wasEmpty = false, false
	}
	g.mu.Unlock()
	if stop != nil {
		stop()
	}
	cancel(&g.timer)
	if cancelReq != nil {
		cancelReq()
	}
	e.SetGhost(rest)
	return rest != ""
}

// sceneStarts are the script language's scene heading starts, for
// telling a slugline from action; nil (English) without a window.
func (g *llmGhost) sceneStarts() []string {
	if g.startsFn != nil {
		return g.startsFn()
	}
	if g.w == nil {
		return nil
	}
	return g.w.sceneStarts()
}

// documentLanguage is the document's language for ghost
// suggestions and the Markov dictionary ("" automatic).
func (g *llmGhost) documentLanguage() string {
	if g.docLangFn != nil {
		return g.docLangFn()
	}
	if g.w != nil {
		return g.w.docLanguage
	}
	return ""
}

func (g *llmGhost) isMarkdown() bool {
	if g.markdownFn != nil {
		return g.markdownFn()
	}
	return g.w != nil && g.w.markdown
}

// contextIn is what may be asked about the cursor's line, in the
// document kind the host says: a screenplay's elements, or a
// Markdown document's prose.
// lineIn is contextIn's cheap half: the unfinished line and
// whether a suggestion may belong on it, no context built.
func (g *llmGhost) lineIn(text string, cursor int) (prefix string, ok bool) {
	if g.isMarkdown() {
		_, prefix, _, _, _, ok = llmMarkdownGhostHead(text, cursor)
		return prefix, ok
	}
	_, prefix, _, _, ok = llmGhostContextHead(text, cursor, g.sceneStarts())
	return prefix, ok
}

func (g *llmGhost) contextIn(text string, cursor int) (kind, prefix, contextText string, ok bool) {
	if g.isMarkdown() {
		return llmMarkdownGhostContext(text, cursor)
	}
	return llmGhostContextIn(text, cursor, g.sceneStarts())
}

// adaptPrep is the adaptation context for a request, the host's
// preparation or the window's; "" without a host that has one.
func (g *llmGhost) adaptPrep(text string, cursor int) string {
	if g.adaptFn != nil {
		return g.adaptFn(text, cursor)
	}
	if g.w != nil {
		return g.w.llmAdaptPrep(text, cursor)
	}
	return ""
}

func (g *llmGhost) sayStatus(s string) {
	if g.statusFn != nil {
		g.statusFn(s)
	} else if g.w != nil {
		g.w.setStatus(s)
	}
}

// request asks the model, in its own goroutine, to continue prefix.
// The place is checked again first: a pause that ended after the
// writing moved on asks nothing (changed cancels, this is the belt
// to its braces).
func (g *llmGhost) request(gen uint64, cfg llmConfig, kind, prefix, contextText string, at int) {
	e := g.editor()
	if e == nil || e.CursorOffset() != at {
		return
	}
	if _, now, _, ok := g.contextIn(e.Text(), at); !ok || now != prefix {
		return
	}
	g.mu.Lock()
	if gen != g.gen {
		g.mu.Unlock()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), ghostTimeout)
	g.cancel = cancel
	g.stop = nil
	g.mu.Unlock()

	docText := e.Text()
	if cfg.Adaptation {
		if prep := g.adaptPrep(docText, at); prep != "" {
			// before the text, never after it: a base model's raw
			// prompt must end at the unfinished line, or it
			// continues the adaptation notes instead of the writing
			contextText = strings.TrimSpace(prep) + "\n\n" + contextText
		}
	}
	system := "You continue a screenplay element in Fountain format. " +
		"Output only the continuation of the last, unfinished line: do not repeat what is " +
		"already written, no quotes around it, no explanation, no line breaks, no new " +
		"element, no character name. Keep the voice, tense and language of the script, " +
		"and stop at a natural end of the thought, in at most about twenty words."
	if strings.HasPrefix(kind, "markdown ") {
		system = "You continue a line of a Markdown document. " +
			"Output only the continuation of the last, unfinished line: do not repeat what is " +
			"already written, no quotes around it, no explanation, no line breaks, no new " +
			"heading, list item or paragraph, and no Markdown markers of your own — plain " +
			"words that follow on from the line as written. Keep the voice, tense and " +
			"language of the document, and stop at a natural end of the thought, in at " +
			"most about twenty words."
	}
	if lang := g.documentLanguage(); lang != "" {
		system += " The document's language is " + lang +
			": continue in that language, even where headings or names are in another."
	}
	if strings.Contains(contextText, "Adaptation context") {
		system += " An adaptation context comes before the text: let the source passage " +
			"and the notes steer the continuation — its intention, people and voice — " +
			"without copying the source's words."
	}
	msgs := []llmMessage{
		{Role: "system", Content: system},
		{Role: "user", Content: contextText + "\n\nContinue the unfinished " + kind +
			" line above. Output only the words that come next."},
	}
	go func() {
		run := g.runFn
		if run == nil {
			run = uiDo
		}
		// the chain: deterministic completion is Tab's list, never
		// the ghost's; the Markov fallback speaks first (instant,
		// on this machine, no provider needed); a configured
		// provider's answer replaces it when it arrives, and its
		// failure or silence leaves the fallback standing
		shown := false
		if cfg.Markov {
			before := string([]rune(docText)[:min(at, len([]rune(docText)))])
			before = strings.TrimSuffix(before, prefix)
			out := markovContinuationIn(llmSeedText(), docText, before, prefix, kind, 12)
			if out == "" {
				out = markovWordCompletionIn(docText, prefix, g.documentLanguage())
			}
			if out != "" {
				// queued before any provider answer on the same
				// turn queue, so it shows first; if the asking
				// went stale meanwhile, finish is stale too
				shown = true
				run(func() { g.show(gen, prefix, at, out) })
			}
		}
		if !cfg.llmReady() {
			run(func() { g.finish(gen, prefix, at, "", nil, shown) })
			return
		}
		var out string
		var err error
		if cfg.Capability == "base" {
			// a base model does not follow the continue-only
			// instruction; give it text to continue instead,
			// ending at the unfinished line (contextText's last)
			if g.complete != nil {
				out, err = g.complete(ctx, cfg, contextText, ghostMaxTokens)
			} else {
				out, err = newLLMClient(cfg).complete(ctx, contextText, ghostMaxTokens)
			}
		} else {
			out, err = g.ask(ctx, cfg, msgs)
		}
		run(func() { g.finish(gen, prefix, at, out, err, shown) })
	}()
}

// show puts a suggestion on screen if it is still the asking the
// writing is waiting for and the cursor is still where it was
// asked about; it reports whether it showed. The Markov fallback
// shows through here while a provider answer is still coming.
func (g *llmGhost) show(gen uint64, prefix string, at int, out string) bool {
	text := llmCleanContinuation(out, prefix)
	if text == "" {
		return false
	}
	g.mu.Lock()
	if gen != g.gen {
		g.mu.Unlock()
		return false
	}
	g.text, g.at, g.prefix, g.failed = text, at, prefix, false
	g.mu.Unlock()

	e := g.editor()
	if e == nil || e.CursorOffset() != at || e.SelectedText() != "" {
		g.clear()
		return false
	}
	e.SetGhost(text)
	g.sayStatus(g.status())
	return true
}

// showWritingPrompt puts a writing prompt on an empty document
// as ghost text. Becoming empty again (the writer cleared what
// they had) rerolls it; staying empty keeps the line shown.
func (g *llmGhost) showWritingPrompt() {
	e := g.editor()
	if e == nil || e.Text() != "" {
		return // a writing prompt is for an empty document only:
		// never over a non-empty file, and never in place of a
		// Markov or provider suggestion already shown there
	}
	g.mu.Lock()
	if g.text != "" && !g.promptShown {
		g.mu.Unlock()
		return
	}
	if !g.wasEmpty || g.promptLine == "" {
		g.promptLine = randomWritingPrompt(llmSeedPrompts(llmSeedText()), g.promptLine)
	}
	g.wasEmpty, g.promptShown = true, true
	g.promptTyped = false
	g.text, g.at, g.prefix = g.promptLine, e.CursorOffset(), ""
	line := g.promptLine
	g.mu.Unlock()
	e.SetGhost(line)
	g.sayStatus(T("Writing prompt: Tab starts with it, Escape rerolls, typing replaces it"))
	g.localisePrompt(line)
}

// localisePrompt asks the chosen model for the prompt in the
// document's language, when that differs from the interface's
// (llm_prompt_lang.go): the built-in line already shows, and
// the model's line replaces it if it arrives while the
// document is still empty and the prompt untouched.
func (g *llmGhost) localisePrompt(line string) {
	cfg, lang := g.cfg(), g.documentLanguage()
	if !llmPromptLocaliseWanted(cfg, lang) {
		return
	}
	g.mu.Lock()
	if g.promptAsked == line+"\x00"+lang {
		g.mu.Unlock()
		return
	}
	g.promptAsked = line + "\x00" + lang
	g.promptGen++
	gen := g.promptGen
	g.mu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), llmPromptLocaliseTimeout)
		defer cancel()
		var ask func(ctx context.Context, cfg llmConfig, msgs []llmMessage, maxTokens int) (string, error)
		if g.chat != nil {
			ask = g.chat
		}
		out, err := llmLocaliseWritingPrompt(ctx, cfg, line, lang, ask)
		if err != nil || out == "" {
			return // the built-in line stands
		}
		run := g.runFn
		if run == nil {
			run = uiDo
		}
		run(func() {
			e := g.editor()
			g.mu.Lock()
			stale := gen != g.promptGen || !g.promptShown || g.promptTyped || g.promptLine != line ||
				e == nil || e.Text() != ""
			if !stale {
				g.promptLine, g.text = out, out
			}
			g.mu.Unlock()
			if stale {
				return
			}
			e.SetGhost(out)
			g.sayStatus(T("Writing prompt in %s: Tab starts with it, Escape rerolls, typing replaces it", lang))
		})
	}()
}

// rerollWritingPrompt is Escape on the empty document's prompt:
// another line, at once.
func (g *llmGhost) rerollWritingPrompt() {
	g.mu.Lock()
	g.wasEmpty = false
	g.mu.Unlock()
	g.showWritingPrompt()
}

// finish settles a request: a provider answer replaces whatever
// the fallback showed; a failure, or an answer with nothing
// usable, leaves a shown fallback standing (keepShown) and
// otherwise shows nothing and says nothing.
func (g *llmGhost) finish(gen uint64, prefix string, at int, out string, err error, keepShown bool) {
	g.mu.Lock()
	if gen != g.gen {
		g.mu.Unlock()
		return
	}
	if g.cancel != nil {
		g.cancel()
		g.cancel = nil
	}
	if err != nil {
		if !keepShown {
			g.failed = true
		}
		g.mu.Unlock()
		return
	}
	g.mu.Unlock()
	if llmCleanContinuation(out, prefix) == "" {
		return // silence: the fallback, if shown, stands
	}
	g.show(gen, prefix, at, out)
}

// accept takes the suggestion shown, inserting it at the cursor as
// one undo step, and reports whether there was one to take (Tab
// falls through to what it otherwise does when there was not).
func (g *llmGhost) accept() bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	text, at, prefix, prompt, promptTyped := g.text, g.at, g.prefix, g.promptShown, g.promptTyped
	g.mu.Unlock()
	if text == "" {
		return false
	}
	e := g.editor()
	if e == nil || e.CursorOffset() != at || e.SelectedText() != "" {
		g.clear()
		return false
	}
	if prompt && promptTyped {
		// typed along with so far: Tab completes the line as
		// written, it does not start the document over as a note
		if e.Text() != prefix {
			g.clear()
			return false
		}
		g.clear()
		e.Replace(at, at, text)
		return true
	}
	if prompt {
		// Tab on the empty document: the writing prompt goes in
		// as a note at the top, with room to write under it
		g.clear()
		e.Replace(0, len([]rune(e.Text())), writingPromptStartText(text, g.isMarkdown()))
		return true
	}
	if _, now, _, ok := g.contextIn(e.Text(), at); !ok || now != prefix {
		g.clear()
		return false
	}
	// cleared first: the edit reports itself (OnChanged, the cursor
	// moving), and changed must find nothing stale to put away — it
	// schedules the next asking from the line as accepted
	g.clear()
	e.Replace(at, at, text)
	return true
}

// dismiss puts the suggestion shown away and reports whether there
// was one (Esc is only the ghost's when it was). Whatever was
// pending or in flight is cancelled either way, so Esc also means
// "do not ask about this line" until the writing changes.
func (g *llmGhost) dismiss() bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	prompt, promptTyped := g.promptShown, g.promptTyped
	g.mu.Unlock()
	if prompt && !promptTyped {
		g.rerollWritingPrompt()
		return true
	}
	if prompt {
		// partly typed along with: Escape puts the rest away
		// and keeps what the writer typed, no reroll over it
		g.clear()
		g.sayStatus("")
		return true
	}
	shown := g.visible()
	g.clear()
	if shown && (g.statusFn != nil || (g.w != nil && g.w.statusText() == g.statusText())) {
		g.sayStatus("")
	}
	return shown
}

// visible reports whether a suggestion is shown.
func (g *llmGhost) visible() bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.text != ""
}

// status is what the status bar says of the ghost: the hint while a
// suggestion is shown, and nothing otherwise — a failed asking is
// silent, never a message the writer did not ask for.
func (g *llmGhost) status() string {
	if !g.visible() {
		return ""
	}
	return g.statusText()
}

func (g *llmGhost) statusText() string {
	return T("AI suggestion: Tab takes it")
}

// clear cancels whatever was pending or in flight, puts the
// suggestion away, and gives the new generation: an answer to an
// older asking is dropped when it lands.
func (g *llmGhost) clear() uint64 {
	g.mu.Lock()
	g.gen++
	gen := g.gen
	stop, cancelReq := g.stop, g.cancel
	g.stop, g.cancel = nil, nil
	g.text, g.prefix = "", ""
	g.promptShown, g.promptTyped = false, false
	g.mu.Unlock()
	if stop != nil {
		stop()
	}
	cancel(&g.timer)
	if cancelReq != nil {
		cancelReq()
	}
	if e := g.editor(); e != nil {
		e.SetGhost("")
	}
	return gen
}

// The bounds of what one asking sends: the previous lines kept, and
// the whole context in runes. The cast and the scene heading are
// named apart from the lines, so they survive the cut.
const (
	ghostContextLines = 40
	ghostContextRunes = 4500
	ghostCastNames    = 12
)

// llmGhostContext is what may be asked about the line the cursor is
// on, in English scene headings; llmGhostContextIn is it in a script
// language's. kind is "dialogue", "action" or "parenthetical",
// prefix the unfinished line as written, contextText what is sent
// about the script so far. ok is false when no suggestion belongs
// here: the cursor not at its line's end, the line blank or under
// three runes, a slugline, a character cue, a transition, a section,
// synopsis, note, lyric or centred line, or the title page.
func llmGhostContext(text string, cursor int) (kind, prefix, contextText string, ok bool) {
	return llmGhostContextIn(text, cursor, nil)
}

func llmGhostContextHead(text string, cursor int, starts []string) (kind, prefix string, line int, lines []string, ok bool) {
	runes := []rune(text)
	cursor = min(max(cursor, 0), len(runes))
	start, end := lineBounds(runes, cursor)
	if cursor != end {
		return "", "", 0, nil, false
	}
	prefix = string(runes[start:end])
	trimmed := strings.TrimSpace(prefix)
	if utf8.RuneCountInString(trimmed) < 3 {
		return "", "", 0, nil, false
	}
	lines = strings.Split(text, "\n")
	line = strings.Count(string(runes[:start]), "\n")
	if line < max(titlePageLines(text), titlePageEnd(lines)) {
		return "", "", 0, nil, false
	}
	switch {
	case isSceneHeadingIn(trimmed, starts),
		strings.HasPrefix(trimmed, ".") && !strings.HasPrefix(trimmed, ".."), // a forced slugline
		isTransition(trimmed),
		strings.HasPrefix(trimmed, "#"), strings.HasPrefix(trimmed, "="),
		strings.HasPrefix(trimmed, ">"), strings.HasPrefix(trimmed, "~"),
		strings.HasPrefix(trimmed, "[["), strings.HasPrefix(trimmed, "/*"):
		return "", "", 0, nil, false
	}

	// the block the line is in: the unbroken run above it. A block
	// headed by a cue is dialogue (a line of it starting with "(" is
	// a parenthetical); any other block, and a line after a blank,
	// is action — unless the line itself is the cue, which is never
	// continued.
	head := line
	for head > 0 && strings.TrimSpace(lines[head-1]) != "" {
		head--
	}
	kind = "action"
	if head < line {
		first := strings.TrimSpace(lines[head])
		if isCharacterCue(first) || strings.HasPrefix(first, "@") {
			kind = "dialogue"
			if strings.HasPrefix(trimmed, "(") {
				kind = "parenthetical"
			}
		}
	} else if isCharacterCue(trimmed) || strings.HasPrefix(trimmed, "@") {
		return "", "", 0, nil, false
	}

	return kind, prefix, line, lines, true
}

func llmGhostContextIn(text string, cursor int, starts []string) (kind, prefix, contextText string, ok bool) {
	kind, prefix, line, lines, ok := llmGhostContextHead(text, cursor, starts)
	if !ok {
		return "", "", "", false
	}

	var b strings.Builder
	for i := line - 1; i >= 0; i-- {
		if h := strings.TrimSpace(lines[i]); isSceneHeadingIn(h, starts) ||
			strings.HasPrefix(h, ".") && !strings.HasPrefix(h, "..") {
			b.WriteString("Scene heading: " + h + "\n")
			break
		}
	}
	if names := ghostCast(text); len(names) > 0 {
		b.WriteString("Characters: " + strings.Join(names, ", ") + "\n")
	}
	b.WriteString("\nScreenplay so far (Fountain), its last line unfinished:\n")
	prev := lines[max(0, line-ghostContextLines):line]
	soFar := strings.Join(append(prev, prefix), "\n")
	// the lines are cut from the front, at a line's start, so the
	// unfinished line and what leads into it always survive whole
	for utf8.RuneCountInString(b.String())+utf8.RuneCountInString(soFar) > ghostContextRunes {
		i := strings.Index(soFar, "\n")
		if i < 0 {
			break
		}
		soFar = soFar[i+1:]
	}
	b.WriteString(soFar)
	return kind, prefix, b.String(), true
}

// llmMarkdownGhostContext is llmGhostContext for a Markdown
// document: kind is "markdown paragraph", "markdown heading",
// "markdown list item" or "markdown block quote". The line kinds
// are the editor's own classification (syntax.ClassifyMarkdown), so
// code, front matter, comments and rules are never continued, and
// neither are tables, footnote and link definitions, HTML, or the
// notes and character blocks at the document's end
// (markdownEndByte), where a guess would write into Accolade's own
// keeping. The context names the section heading above and carries
// the prose lines before — code, front matter and comments left
// out — bounded as a screenplay's is.
func llmMarkdownGhostHead(text string, cursor int) (kind, prefix string, line int, lines []string, kinds []syntax.Kind, ok bool) {
	runes := []rune(text)
	cursor = min(max(cursor, 0), len(runes))
	start, end := lineBounds(runes, cursor)
	if cursor != end {
		return "", "", 0, nil, nil, false
	}
	if len(string(runes[:cursor])) >= markdownEndByte(text) && markdownEndByte(text) < len(text) {
		return "", "", 0, nil, nil, false // in the notes or character block
	}
	prefix = string(runes[start:end])
	trimmed := strings.TrimSpace(prefix)
	if utf8.RuneCountInString(trimmed) < 3 {
		return "", "", 0, nil, nil, false
	}
	lines = strings.Split(text, "\n")
	kinds = syntax.ClassifyMarkdown(lines)
	line = strings.Count(string(runes[:start]), "\n")
	if line >= len(kinds) {
		return "", "", 0, nil, nil, false
	}
	switch kinds[line] {
	case syntax.Action:
		kind = "markdown paragraph"
	case syntax.MdHeading:
		kind = "markdown heading"
		if utf8.RuneCountInString(strings.TrimSpace(strings.TrimLeft(trimmed, "#"))) < 3 {
			return "", "", 0, nil, nil, false
		}
	case syntax.MdListItem:
		kind = "markdown list item"
	case syntax.MdQuote:
		kind = "markdown block quote"
	default:
		return "", "", 0, nil, nil, false
	}
	if kind != "markdown heading" {
		// the words themselves, past a list or quote mark
		words := trimmed
		if m := listMarker.FindStringSubmatch(prefix); m != nil {
			words = strings.TrimSpace(prefix[len(m[0]):])
		}
		if utf8.RuneCountInString(words) < 3 {
			return "", "", 0, nil, nil, false
		}
	}
	switch {
	case strings.HasPrefix(trimmed, "|"), // a table row
		strings.HasPrefix(trimmed, "<"), // HTML
		strings.HasPrefix(trimmed, "["), // a footnote or link definition, a citation
		strings.HasPrefix(trimmed, "!["):
		return "", "", 0, nil, nil, false
	}

	return kind, prefix, line, lines, kinds, true
}

func llmMarkdownGhostContext(text string, cursor int) (kind, prefix, contextText string, ok bool) {
	kind, prefix, line, lines, kinds, ok := llmMarkdownGhostHead(text, cursor)
	if !ok {
		return "", "", "", false
	}

	var b strings.Builder
	for i := line - 1; i >= 0; i-- {
		if kinds[i] == syntax.MdHeading {
			b.WriteString("Section heading: " + strings.TrimSpace(lines[i]) + "\n")
			break
		}
	}
	b.WriteString("\nMarkdown document so far, its last line unfinished:\n")
	var prev []string
	for i := max(0, line-ghostContextLines); i < line; i++ {
		switch kinds[i] {
		case syntax.Action, syntax.MdHeading, syntax.MdListItem, syntax.MdQuote, syntax.Empty:
			prev = append(prev, lines[i])
		}
	}
	soFar := strings.Join(append(prev, prefix), "\n")
	for utf8.RuneCountInString(b.String())+utf8.RuneCountInString(soFar) > ghostContextRunes {
		i := strings.Index(soFar, "\n")
		if i < 0 {
			break
		}
		soFar = soFar[i+1:]
	}
	b.WriteString(soFar)
	return kind, prefix, b.String(), true
}

// ghostCast is the script's character names, the most speaking first,
// at most ghostCastNames of them.
// ghostCastCache: the cast of the text last asked about, so a
// ghost pause does not recount every cue in a long script.
var ghostCastCache struct {
	sync.Mutex
	text  string
	names []string
}

func ghostCast(text string) []string {
	ghostCastCache.Lock()
	if ghostCastCache.names != nil && sameString(ghostCastCache.text, text) {
		names := ghostCastCache.names
		ghostCastCache.Unlock()
		return names
	}
	ghostCastCache.Unlock()
	counts := characterNames(text)
	names := make([]string, 0, len(counts))
	for name := range counts {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int {
		if counts[a] != counts[b] {
			return counts[b] - counts[a]
		}
		return strings.Compare(a, b)
	})
	names = names[:min(len(names), ghostCastNames)]
	ghostCastCache.Lock()
	ghostCastCache.text, ghostCastCache.names = text, names
	ghostCastCache.Unlock()
	return names
}

// ghostContinuationRunes caps a continuation shown: about a line of
// dialogue, never a paragraph the writer did not write.
const ghostContinuationRunes = 120

// llmCleanContinuation is the model's answer as a continuation of
// prefix, or "" when nothing usable is in it: code fences, a repeat
// of the line so far and quotes around the whole of it are taken
// off, only the first line is kept (a continuation is one line, a
// parenthetical's too), runs of blanks are one space, and the rest
// is capped at ghostContinuationRunes runes, cut at a word. A space
// the model put before its first word is kept when the line does
// not end with one, so a new word does not run into the last; a
// continuation of a half-written word has no such space and joins
// as it is.
func llmCleanContinuation(s, prefix string) string {
	if t := strings.TrimSpace(s); strings.HasPrefix(t, "```") {
		s = t
		_, rest, found := strings.Cut(s, "\n")
		if !found {
			return ""
		}
		s = rest // as it stands: a leading space before the first word is kept below
	}
	// the first line with anything on it
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			s = line
			break
		}
	}
	leadingSpace := strings.HasPrefix(s, " ") || strings.HasPrefix(s, "\t")
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	// a repeat of the line so far, in whatever case the model kept:
	// compared in runes (byte slicing can split UTF-8), and a space
	// is only owed when the repeat ended at a word boundary —
	// "She walk" repeated as "She walks away" continues the
	// half-written word, it does not start a new one
	if p := strings.TrimSpace(prefix); p != "" {
		sr, pr := []rune(s), []rune(p)
		if len(sr) >= len(pr) && strings.EqualFold(string(sr[:len(pr)]), p) {
			rest := sr[len(pr):]
			leadingSpace = len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t')
			s = strings.TrimSpace(string(rest))
		}
	}
	// quotes around the whole continuation (one pair, matched)
	for _, pair := range [][2]string{{`"`, `"`}, {"'", "'"}, {"“", "”"}, {"«", "»"}} {
		if len(s) > len(pair[0])+len(pair[1]) && strings.HasPrefix(s, pair[0]) &&
			strings.HasSuffix(s, pair[1]) {
			s = strings.TrimSpace(s[len(pair[0]) : len(s)-len(pair[1])])
			break
		}
	}
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return ""
	}
	if r := []rune(s); len(r) > ghostContinuationRunes {
		r = r[:ghostContinuationRunes]
		if i := lastSpace(r); i > ghostContinuationRunes/2 {
			r = r[:i]
		}
		s = strings.TrimSpace(string(r))
	}
	if leadingSpace && prefix != "" && !strings.HasSuffix(prefix, " ") &&
		!strings.HasSuffix(prefix, "\t") && !strings.ContainsRune(".,;:!?…)”’", firstRune(s)) {
		s = " " + s
	}
	return s
}

func lastSpace(r []rune) int {
	for i := len(r) - 1; i >= 0; i-- {
		if r[i] == ' ' {
			return i
		}
	}
	return -1
}

func firstRune(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}
