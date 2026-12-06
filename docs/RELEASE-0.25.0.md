# Accolade 0.25.0

## Compare lines up

Comparing two versions now matches what a writer would call the same paragraph, even when it was retyped:

- Differences only of form are left aside: case, curly quotes, line breaks, emphasis, notes, scene numbers and (CONT'D).
- Paragraphs that appear once in both versions anchor the comparison first, as git's patience diff does. A repeated line ("Black screen.") no longer pulls the rest out of place.
- What lies between is paired by how alike the paragraphs are, and a paragraph one version split in two is matched with both pieces.

Comparing a PDF import with a retyped version of the same script used to give almost nothing in common. It now finds over 1,800 paragraphs the same and leaves only a handful cut or added.

- **Line by line**, a new toggle beside Side by side, shows a change as its old and new lines, as git's line diff does. The default is still word by word.
- **A phrase per change:** the row you are on says what changed, such as "“Lidia” → “Lydia”", "Case only", "2 words added" or "Joined with the next paragraph". A screen reader reads the same phrase.

## Step through the differences

Compare shows two versions side by side. Now you can also walk through their differences in the script itself and decide on each:

- **Revision > Show > Since** picks a version (with the filter). Next and Previous (F8) then also stop at every place the script differs from it, the same places Compare shows. Changes only of form stop only if you ask.
- At each stop the status bar says what changed ("“Lidia” → “Lydia”"). **Take** puts their text in, **Keep** leaves yours and moves on; each is one undo step.
- **Step Through in the Script**, in Compare, starts this with the version you are comparing.
- The comparison runs in the background after you stop typing, so the editor stays quick on long scripts.

## Revised pages over a version

A PDF of revised pages only (the changed pages, with A-pages and OMITTED pages) used to be refused. Now Import as Version, Merge Changes… and dropping the file all ask **"Put them over 'White'?"**:

- Each page is placed by its text, not by trusting page numbers.
- A review lists doubtful pages first, with what each one replaces and what it puts in. You can **Move Up**, **Move Down** or **Skip** a page, then **Apply**.
- A sender's change that they didn't mark is never lost. It is taken and flagged "changed but not marked", with **Keep the Version's** one click away.
- Blue pages and then Pink pages go over one another in order, each kept as its own version.

## Documents beside the script

A synopsis, treatment or source can now live in the script's own history, with versions of its own:

- **Versions > Add a Document…**, or Import as Version's "A document beside it". A Word, ODT, Markdown or prose PDF file is taken as a document by itself, and the dialog says so.
- Each document has its own versions: Open, Save as New Version, Compare, Import a New Version and Record as Sent Out. They never count as the script's revisions.
- A Markdown document's screens now speak of the document and its sections, not the script and its scenes.

## Import notes on the Revision tab

- Next and Previous (F8) also stop on import notes, with **Take** and **Keep** in the Item group.
- The readout shows the kind over the count ("Import" over "125/240"), and the tab fits with counts in the thousands.

## And more

- **Versions filter:** past 8 versions, type to filter by name, sender, colour or date, in the Versions view, Compare's From/To and Continue from Here.
- **OCR in any language:** every language Tesseract has installed is offered, in a picker you type to search. The language is guessed from the file name (`novela.es.pdf`).
- **Printed double brackets:** text a PDF printed as `[[…]]` stays visible, written as `\[[…]]`, with an import note offering to make it a note. **Find Notes Meant Printed** checks hand-typed notes that look like sound or music cues.
- **The old, looser reading:** the notice offers **Check Each Place**, which turns each place into an import note to step through.
- **Heading patterns:** the scene format has a Heading Pattern box, for formats such as the new German Drehbuch (`KÜCHE - INNEN/TAG`), French scénario (`12. INT/JOUR – CUISINE`) and UK television drama.
- **Translate Headings** now uses Lexington's shared translation, the same one its command line uses.
- **Screen readers on Windows and macOS:** the release builds now include screen reader support, as Linux's always did.

## Lexington 1.77

- Revised pages read page by page: labels (12A, 91-92), sets, dates and marks, including the "(X)" marks some studios use.
- Revision dates read back the way Lexington wrote them (1 December no longer comes back as 12 January).
- Heading patterns, slot keys and three presets built from real scripts.
- Every installed Tesseract language for OCR.
- A literal `[[` in FDX, OSF, Trelby, KIT, Celtx and the other formats stays printed text.
