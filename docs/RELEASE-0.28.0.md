# Accolade 0.28.0

## One engine for the window, the terminal and the command line

Much of what Accolade did on its own now lives in Lexington 1.79.0, and Accolade uses it from there. Nothing changes in how Accolade behaves; what changes is that `lexington` on the command line can now do the same things, on the same files:

- **Markdown documents:** `lexington notes.md notes.pdf` (or `.docx`, `.odt`, `.html`, `.txt`), with the title page, notes, page setup and citations as Accolade exports them; and Word, ODT, web pages and PDFs read back into Markdown. The Markdown documents inside an `.accolade` print too.
- **Versions of an `.accolade`:** `-versions` lists them, `-atversion` exports one, `-compare A,B` compares two (word by word, line by line or as a summary), `-saveversion` keeps the current text, `-importversion` takes a file in as a version, and `-merge COPY` merges a copy edited elsewhere, as Merge Changes… does.
- **Production:** `-report breakdown`, `elements`, `oneliner`, `dood` and `ics` read an `.accolade`'s breakdown and schedule, as Reports… does; an FDX or Celtx written from an `.accolade` carries its breakdown tags.
- **Outlines:** an `.opml` outline (Workflowy, OmniOutliner, Accolade's own) reads as the script's structure.
- **Renumbering:** `-renumber` with the same choices as Renumber Scenes….
- **Help:** `lexington -h` is short; `lexington help documents`, `help versions`, `help reports` and the other topics give the details.

## Reports

Lexington's scene and cast reports now count characters introduced in capitals in the action, as Accolade's reports always did, so both give the same cast.
