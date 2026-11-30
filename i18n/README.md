# Accolade's interface languages

One TOML file a language, its tag the file's name (`pt-BR.toml`,
`eo.toml`). The code is written in English and the English is the key:

```toml
[meta]
name = "Português (Brasil)"   # in itself, for Preferences
english = "Portuguese (Brazil)"
draft = true                  # machine-drafted: waits for a native speaker's check
fallback = "pt-BR"            # (pt-PT only) asked first, before English

[messages]
"Open Recent" = "Abrir Recente"
"Saved %s" = "%s salvo"
"%d scenes" = { one = "%d cena", other = "%d cenas" }
```

- Keep every verb (`%s`, `%d`, `%q`); reorder with `%[2]s`.
- A plural is keyed by its English plural and has the forms of the
  language's CLDR rules (`pluralCategory`, i18n.go).
- A string not in the file falls back to its `fallback` language, then
  to English.
- `TestI18nLanguages` checks each file's verbs and logs how much of
  the interface is translated. `I18N_CATALOG=file go test -run
  TestI18nStrings` writes the list of strings to translate.
- Correcting a draft: change the string, and when the whole file has
  been read by a native speaker, set `draft = false`.
