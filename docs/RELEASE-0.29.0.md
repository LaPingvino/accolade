# Accolade 0.29.0

## Lexington's own PDF engine

Accolade's PDFs now come from Lexington 1.80's own PDF engine instead of the old gofpdf library.

- **Screenplays print exactly as before**, page for page, and the files are a little smaller.
- **Markdown documents print every character a font on your computer has:** a symbol such as 🟙, Chinese or Japanese, taken glyph by glyph from a system font instead of being refused or left blank. Copying and searching the text in the PDF works for all of it.
- **Markdown PDFs are tagged for screen readers and braille displays:** headings, lists, tables, pictures with their descriptions, links and notes come in reading order, with the document's language; page numbers are left out of the reading.
