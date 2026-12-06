# Accolade 0.26.1

## The terminal does much more

- **Opens everything the window opens:** Final Draft (FDX and the old FDR), Celtx, the other programs' formats, outlines, and PDFs read as a screenplay or as a document, scans included. A scan's language comes from the file name or your preference, and the progress shows on the status line. What an import brings (revisions, locked pages, breakdown tags) is kept, as in the window.
- **Exports:** `:export` takes a format and an optional path, and lists the formats when given none. It works for Markdown documents too (`:export html`, `:export-as-pdf`), as do the writer's and shooting versions, the outline and the treatment. The file goes beside the script, and the status line says where.
- **More commands run in the terminal:** 162 now, from 118. Among them:
  - the Page tab;
  - Import as Markdown or with pandoc;
  - markers;
  - sections, synopses and notes;
  - Statistics;
  - Open Sample and Clear Recent.
  
  What still needs the window says where it is.
- **No display, no problem:** plain `accolade film.fountain` opens in the terminal when there is no display, over SSH or on a console. `--gui` asks for the window anyway. A launcher or a file manager never gets the terminal.

## Under the hood

The window and the terminal now share one way to open and import a file, and one way to export. About 1,100 lines of duplicate code are gone. Exports bring the breakdown along when scenes are renumbered, in both.

## Fixed

- Opening a file no longer starts auto-save at the default interval, whatever your setting.
- Converted documents no longer go into Open Recent, which couldn't read them back.
