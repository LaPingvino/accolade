# Accolade 0.33.0

## Word files come in more whole

Markdown documents now import through InQuire 0.5.2 and Lexington 1.85.1, which read much more of a Word file:

- Citations inserted by Word come through, and Word's own source list becomes the document's references.
- Headers and footers, old-style text boxes and the picture of an embedded object are read instead of lost.
- Tables: a table inside a table, cells merged across columns, pictures in cells, cell shading and table borders.
- Lists keep a), b) and I., II., continue their numbering after a paragraph in between, and keep custom bullets.
- Pictures linked rather than embedded stay links; BMP and TIFF pictures show and print.
- Nothing is dropped silently any more: what can't be brought in is said.

## Fixed

- PDFs copy out the right text everywhere: where a font has no glyph for a character, copying and searching gave the wrong character.
