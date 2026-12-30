# AI Writing Help

Accolade can ask a language model for writing suggestions. It is **off until you turn it on** (File > AI Writing Help…), and nothing is sent anywhere before that. The quick way in: the settings suggest a small model for this machine, and one **Download & use** press fetches it, starts it here, and turns writing help on with it — no address, key or model name to fill in, and your text stays on this machine. Everything else (your own provider, Ollama, an online service) is under **Advanced** in the same dialog.

## The Markov fallback

Under the suggestions sits a built-in fallback: a small Markov chain trained on your own document (and an optional seed file of your own — a book of writing prompts, a source book — chosen in the AI settings; its sections also become writing prompts in New from a Writing Prompt). It needs no provider, address or key, works in the browser too, and nothing leaves this machine. It speaks first; a provider, when you choose one, replaces its suggestion when its answer arrives, and if the provider does not answer the fallback's suggestion stands. It is on unless you turn it off in the AI settings. It cannot write an outline, so New from a Writing Prompt still needs a provider, and says so plainly.

## Providers (Advanced)

One kind of connection works with many providers: an OpenAI-compatible address. Presets cover Ollama, LM Studio and llama.cpp running on your own machine, and OpenRouter and OpenAI online; a custom address works too. Pick the provider, fetch its models or type a model name, and test the connection.

- A provider on your own machine (localhost) keeps your script on this machine.
- An online provider receives the text Accolade sends it: for a suggestion, the scene heading, the character names and the last few dozen lines before the cursor — never the whole script. The settings say plainly where text goes before you enable it.
- An API key, if your provider needs one, is kept in a private file beside Accolade's settings (in the browser, in the browser's storage for this site). It is never written into a script, a bundle or a shared session.

## Suggestions while writing

With AI writing help on, a dimmed suggestion can appear after the cursor while you write dialogue, action or a parenthetical — or, in a Markdown document, a prose paragraph, heading, list item or block quote. **Tab** takes it, **Escape** puts it away, and typing replaces it. Scene headings and character names keep Accolade's own instant completion; the model is only asked where that has nothing to give. In Markdown, code, front matter, comments and tables are never continued. Suggestions can be eager, subtle (only after a longer pause, on a longer line) or off. If the provider does not answer, nothing interrupts your writing.

When you are adapting, **Send adaptation context with suggestions** (in the AI settings, off unless you turn it on) also sends the source passage linked to the part you are writing — a bounded excerpt, never the whole source — and your adaptation and character notes, so the suggestion follows the source's intention and voices instead of inventing past it. In a Markdown document it sends the character notes, for drafting and novelizing.

## New from a Writing Prompt

File > New from a Writing Prompt… is one random line to get started: **Reroll** until one catches, tweak it inline, **Start writing** — the prompt goes into the new script as a note at the top (a synopsis; in Markdown, a comment), yours to keep or delete, and you write from there. No model is asked and nothing is sent anywhere; a seed file's sections join the built-in lines when you have one. An empty document shows one as ghost text by itself: **Tab** starts with it, **Escape** rerolls, typing replaces it, and clearing the document brings a new line (in the terminal too). The command is also a button in the ribbon's File > New group. Under **Advanced** in the same dialog, a model can expand the prompt instead: pick a shape (feature, short, TV teaser, stage play; in Markdown, short story, novel chapter, essay or outline), add genre and characters if you like, and it drafts an outline and a first scene (or opening) for you to read and edit before it becomes a document — one Undo takes it back. That expansion needs a provider; the Markov fallback alone cannot do it, and says so plainly.

## A model on your own machine

File > Local Models… (desktop) is the fuller list behind the settings' recommended model: other sizes, delete, stop. Accolade suggests a size for your machine's memory, downloads the model and the llama.cpp server program only when you ask, checks them, and runs the server on this machine while you write. Completion needs little power: the smallest models are a few hundred megabytes. The models offered are Apache-2.0 licensed (Qwen2.5, SmolLM2); llama.cpp is MIT licensed. In the browser this cannot run; use a local server program there and pick it as the provider instead.

## Spelling

Unknown words are underlined orange while you write, in the window, in the browser and in the terminal (`accolade --tui`), once a dictionary for your language is in. Character names, scene headings, cues and transitions are never accused. Right-click (or press and hold) an underlined word for suggestions, **Add to Dictionary** and **Ignore**; Edit > Spelling… (in the terminal `:spell`) lists them all. No dictionary is bundled: Edit > Spelling Settings… (`:spell-settings`) downloads one when you ask — English, Dutch, Portuguese, German, French, Spanish, Esperanto and more — showing its licence first and keeping the licence file beside it; dictionaries already on your machine (hunspell's) are found as they are. Your own added words stay in a personal dictionary on this machine (in the browser, in the browser's storage).

**Check with LanguageTool** (`:languagetool`) is the advanced check — grammar as well as spelling — and is off until you turn it on in the spelling settings. It sends the selection, or the document up to 20KB, to the address set there: the public [LanguageTool](https://languagetool.org) service by default, or your own LanguageTool server (on your VPS, say) if you put its address in. Nothing is sent before you run the check.
