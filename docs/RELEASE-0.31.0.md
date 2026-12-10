# Accolade 0.31.0

## No more pandoc for the common formats

Markdown documents now import from Word (`.docx` and old `.doc`), OpenDocument, RTF, EPUB, FictionBook and web pages, and export to EPUB, RTF, FictionBook and LaTeX, all through InQuire (v0.2.1) and Lexington 1.82: nothing else to install. File > Import, Choose Source, Import as Version and Export all offer the new formats. pandoc stays optional for Org, reStructuredText, AsciiDoc and other formats InQuire does not handle yet.

## Fixed

- A Markdown document exported to ODT opens in LibreOffice again (its package's first entry was written in a way LibreOffice refused).
- Exported Word files no longer give the program's name as their author.
- E-books pass the EPUB checker: centred text is written as a centred block.
