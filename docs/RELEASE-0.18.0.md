# Accolade 0.18.0

## Accolade in your language

The whole interface can now be used in 18 languages:

- Portuguese (Brazil and Portugal)
- Esperanto
- Tetum
- Dutch, Spanish, French, German, Italian
- Russian
- Arabic, Hebrew
- Hindi
- Indonesian
- Chinese (Simplified), Japanese, Korean
- Toki Pona

The translated interface covers menus, the ribbon, every pane and dialog, Preferences, status messages and errors, and Fyne's own buttons and file dialog.

- **Choosing a language:** Preferences > General > Interface Language. It follows your system by default, and a change applies at the next start.
- **Plurals:** counts use each language's own plural forms, for example Arabic's six and Russian's three.
- **English commands still work:** the command palette also finds commands by their English names.

Every translation is a **draft**: none has been checked by a native speaker yet. Corrections are very welcome. Each language is one file, `i18n/<language>.toml`, with a glossary of the terms its translator was unsure of.

Still in English: the help pages, the structure templates and the descriptions of the keys. On Windows and macOS, Fyne's own dialogs follow the system language.

## Right to left

Arabic and Hebrew are translated, but the interface is not mirrored yet; that comes in 0.18.1. The script itself, in the editor and on the page, already follows its own direction.
