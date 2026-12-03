# Accolade 0.20.0

## Versions

A new **Versions** menu and ribbon tab, for every screenplay and Markdown document, in any role. Accolade keeps earlier versions of a script with it, so you can go back to one, compare two, and know exactly what went out to whom. A kept version never changes. See the new help page, Versions and Revisions.

- **Two styles,** your own setting (Preferences > Versions & Production, or Options on the Versions tab):
  - **Flexible:** write freely; sent-out versions stay strict and comparable. The margin's marks show the changes since one version, by default your last sent-out one (Versions > Changes Since chooses another).
  - **Rigid:** lock pages, issue Blue pages, A-pages, as in Final Draft. A Rigid group on the tab has Issue Revision… (its button names the next colour: Issue Blue) and Lock Pages.

  New users start Flexible; if you worked as Production before, you start Rigid. You can switch at any time: both use the same versions.
- **Save Version…** (Save Draft… before) keeps the script as it is now, under a name.
- **Record as Sent Out…** keeps the version that went to someone: its name (a screenplay's next colour), who it went to, its date. The Export dialog has the same as a box, **Record as sent out**: the export then writes exactly the version recorded.
- **The Versions view** (a tab beside the script, in place of the Drafts dialog): every version, newest first, with its colour, kind, date, from and to. Open one read only, Compare with Now, Continue from Here… (the text as it was is saved first, and Undo takes it back), Details…, and Withdraw… for the newest sent-out one.
- **Lines and the official line:** versions from different places (yours, a producer's, the office's) are kept apart, and only the official line's sent-out versions set the colours on the pages.
- **The relations file:** how the versions relate lives in `history.toml`, plain text you can read and edit (Versions > Edit Relations File…). Accolade checks it on every read and never writes over one it cannot read. A script from before is read as it was: every draft and issue on one line. Accolade 0.19 can still open a script saved by 0.20 and find every draft and issue.

## Production fixes

- **No letters while writing:** a new scene got a letter (10A) in its heading as soon as the scene numbers were locked, even before anything went out, and while working as Writer. Now a letter is written only once a version with those numbers has gone out.
- **Sent-out issues are never deleted:** Withdraw Last Issue deleted an issue even after it had been sent, and the next issue reused its colour. Now an issue that may have gone out (it was exported, printed, shared, or made in an earlier session) is marked withdrawn and kept, and its colour stays taken: after a withdrawn Blue comes Pink. One that surely never left Accolade is still taken out as before. Undo and Redo can no longer delete a withdrawn issue either.

## Writing

- **A heading's time once:** after "EXT. GARDEN - ", the completion list offered every time of day twice (once as "- - DAY"). It offers each once, and DAY and Day count as one.
- **A speech and its translation are one speech:** dual dialogue whose two sides have the same name (`BIZIMA` and `BIZIMA ^`: a speech with its translation beside it) counts as one speech in the Characters tab, Details and the sides, and a cue marked `(TRANSLATION)` or `(SUBTITLE)` counts as none. The Table Read shows such a pair under one name, and counts its time once.

## Printing a speech and its translation

Page Setup (PDF) has two new choices for dual dialogue:

- **A speech and its translation: the name once** prints the name once over both columns.
- **Dual dialogue's shared parenthetical:** a parenthetical both sides have in the middle prints in each column (as before), or once across both, for a speech and its translation or always.

Both are Lexington's settings too, so the `lexington` command prints the same way, and a PDF import reads a shared parenthetical back by the same choice.

## PDF import (Lexington 1.72)

- **A speech and its translation side by side,** one name over two columns (as Hope Talks prints its Esperanto with the English beside it), comes in as dual dialogue with the name on both sides.
- **Coloured text comes in as colour:** a scene in coloured text gets its colour on the heading, with a tag naming it (Blue, Teal…) that you can rename to what it means, and the export's tag filter lists it. Coloured text marked as revised in the margin names its revision set.
- **More scripts read right:** scripts that set their names, speeches and parentheticals in other columns (Jurassic Park, The Simpsons), double-spaced sitcom speech, word processors' layouts (names and parentheticals at the margin, small capitals, "(con't)"), screenplays printed as books, and revision marks other than `*`.
- **Scans:** a line printed at two heights is one line, stray specks and OCR apostrophes no longer end up as page or scene numbers, and Tesseract no longer slows to a crawl on a busy computer.
- **Encrypted PDFs** with AES-256 (Acrobat X and later) open when they need no password.

Accolade already offered to read a scan's garbled text layer again with OCR; that is what Lexington's new `-ocr redo` does on the command line.

## Translations

The new texts (Versions, Page Setup's dual dialogue choices) are translated into the 18 interface languages, as drafts, like the rest. Corrections are welcome.
