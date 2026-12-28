# Accolade's website languages

One JSON file a language, its tag the file's name (`pt-BR.json`,
`eo.json`): the landing page and the Fountain cheat sheet's frame,
rendered by `site/gen` at build time (English at the root, other
languages under `<tag>/`). English (`en.json`) is the source; a string
not in a file falls back along `meta.fallback` (a language piggybacking
on another, as pt-PT on pt-BR) and then to English, so a partial
translation is fine and a regional variant need not repeat its parent.

```json
{"meta": {"name": "Português (Portugal)", "english": "Portuguese (Portugal)",
          "dir": "ltr", "draft": true, "fallback": "pt-BR"},
 "strings": {"tagline": "…"}}
```

- `draft: true` = machine-drafted, waiting for a native speaker's
  check. The page's translate section says so; the switcher never
  does — a language is named as itself, not as a draft.
- Keep `%s` where English has it; product names stay as they are.
- Match the app's words: `i18n/<tag>.toml` at the repo root is the
  interface in the same language.
- No code needed to contribute: the site links a plain-text list
  (`i18n/en.txt` online) to fill in and send to the bug tracker
  (https://github.com/LaPingvino/accolade/issues/new). A maintainer
  turns it into the JSON file here.
- `af` (Afrikaans), `fa` (Persian) and `io` (Ido) are site-only for now: the app's
  interface does not speak them yet, and the page does not claim it does.

The help's translations live in `docs/help/i18n/`; see its README.
