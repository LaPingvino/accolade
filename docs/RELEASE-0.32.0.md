# Accolade 0.32.0

## One document model underneath

Markdown documents now go through InQuire's one document model (InQuire 0.4.1, Lexington 1.84.0) for every export and import: one Word writer, one ODT writer, one typesetter for the PDF. Nothing changes in how you work; what changes is that fixes in one place now reach every format.

## Fixed and improved

- Word files with a bibliography: entries hang as they should (Word's own hanging-indent setting, which stricter readers need); the bibliography entries use a Bibliography style in Word, ODT and the web page.
- Bold or italic ending in a space no longer comes back as literal asterisks when importing from Word or ODT.
- Text inside Word content controls (form fields, placeholders) is imported instead of dropped.
- List numbering no longer restarts after an indented paragraph in an imported Word file.
- Web pages in older encodings (Latin-1 and others) import without garbled letters.
- Word and ODT exports carry bookmarks for the headings, and a note cited twice is one note.
- A5 is the ISO size in PDFs, as in Word and ODT.
