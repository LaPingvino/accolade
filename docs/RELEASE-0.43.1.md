# Accolade 0.43.1

## Fixes

- **Source pane far-scroll rendering:** Fixed a double-counted scroll offset in plain scrolls (`NewScroll`) that rendered rows at 2× depth and left long adaptation source files blank when scrolled far down.

## Improvements

- **Expanded local model catalogue & best-fit ranking:** Added **Gemma 4 E2B / E4B / 12B Instruct** (Apache-2.0, ungated), **Qwen3 4B** (Apache-2.0), and **gpt-oss 20B** (Apache-2.0). Models are now ranked by strength, memory fit, document language, licence, and already-downloaded status, with **"Why this one"** reasons shown in **AI Writing Help…** and `:ai-writing-help local`.
- **Metadata-only online model lookup:** Added **Look up models online** (`:ai-writing-help local refresh`), cached for a week, querying trusted makers on Hugging Face for ungated single-file GGUFs with stated acceptable licences. Nothing is downloaded by looking; lookup-found models run the viability probe on first use.
- **Writing prompts in the document's language:** When the document language is set and differs from the interface language (and an instruct model is enabled), writing prompts in the empty-document ghost and **New from a Writing Prompt…** dialog are localised to fit that language, with the built-in line shown immediately as fallback.
