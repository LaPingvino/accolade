# Translated help

One folder a language, one Markdown file a page:
`i18n/<tag>/<slug>.md` translates `../<slug>.md`. English is the
source of truth. A page not yet translated falls back along the
language's chain (pt-PT piggybacks on pt-BR) to English, and both the
app and the online help say so on the page — English is never silently
shown as if it were the reader's language.

The same files feed the app's Help tab (in the interface language) and
the online help (`help/<tag>/`), generated from this one source, so
they cannot drift.

These translations are machine-drafted and unreviewed, like the
interface languages: they wait for a native speaker's check. Correcting
one is editing the file; sending a translation in any plain format to
the bug tracker (https://github.com/LaPingvino/accolade/issues/new) is
welcome too — partial is fine.

Coverage is reported by `TestCoverage` in this package
(`go test ./docs/help/ -run TestCoverage -v`). Pages made from the code
(shortcuts, ex, settings, Lexington's tables) stay English until their
generators speak the language.
