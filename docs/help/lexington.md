# Lexington on the Command Line

Lexington is the converter inside Accolade: it reads and prints every script Accolade exports. It also works on its own, on the command line, for batches, scripts and servers.

## Getting it

- **With Go:** `go install github.com/lapingvino/lexington@latest` puts `lexington` in your Go bin folder.
- **Ready-made programs:** the releases on GitHub, github.com/LaPingvino/lexington/releases.
- **In the browser, nothing to install:** lapingvino.github.io/lexington converts a script on the page; it stays on your computer.
- **Accolade itself:** started with options, Accolade runs Lexington instead of opening a window: `accolade -i script.fountain -o script.pdf`.

## Reading and writing

Lexington reads Fountain, FDX (Final Draft), Fade In (`.fadein`, `.osf`), Trelby (`.trelby`), KIT Scenarist (`.kitsp`), its own lex format and PDF. A PDF is read back into a script by its indents (Lexington's own, Final Draft's, Highland's, Fade In's, Word's); a scan with only images is read with OCR when tesseract is installed. The input format comes from the file name, else from what the file holds, or `-from`.

`lexington IN OUT` (or `lexington -i IN -o OUT`) converts any of them into any format below, each by its name, else the input by its content: `lexington script.pdf script.fountain`, `lexington -i film.fadein -o film.fdx`. Other options go before, between or after the two files. See [Coming from Another App](coming-from.md).

It writes the formats below; the output format comes from the file name, or `-to`.

<!-- formats -->

- **Its own:** PDF (`pdf`), HTML (`html`), Word (DOCX) (`docx`), OpenDocument (ODT) (`odt`), Word 97–2003 (DOC) (`doc`), Final Draft (FDX) (`fdx`), Final Draft 5–7 (FDR) (`fdr`), Fade In (`fadein`), Open Screenplay Format (OSF) (`osf`), Trelby (`trelby`), KIT Scenarist (`kitsp`), Celtx (`celtx`), Fountain (`fountain`), LaTeX (`latex`), Lexington's own (lex) (`lex`), EPUB (`epub`), FictionBook (FB2) (`fb2`), Rich Text (RTF) (`rtf`), Markdown (`markdown`).
- **With other programs installed:** PDF through HTML (`htmlpdf`), with wkhtmltopdf; PDF through LaTeX (`latexpdf`), with LaTeX; Kindle (AZW3) (`azw3`), with Calibre; Mobipocket (MOBI) (`mobi`), with Calibre; Mobipocket (PRC) (`prc`), with Calibre; eReader (PDB) (`pdb`), with Calibre; Sony Reader (LRF) (`lrf`), with Calibre; Microsoft Reader (LIT) (`lit`), with Calibre; reStructuredText (`rst`), with pandoc; Pandoc JSON (`json`), with pandoc; Pandoc native (`native`), with pandoc; Manual page (`man`), with pandoc; Textile (`textile`), with pandoc; MediaWiki (`mediawiki`), with pandoc; Org mode (`org`), with pandoc; AsciiDoc (`asciidoc`), with pandoc.

<!-- /formats -->

## Every flag

Made from Lexington's own list, so none is missing. `-i` and `-o` default to standard input and output, so Lexington works in a pipe.

<!-- flags -->

### Files, bundles and the run

- `-i value` — Input from provided filename. - means standard input. A bundle (.accolade, .highland, .textbundle, .textpack, zipped or a folder) is read for its text; a .fadein too, zipped or a folder. Many files at once: give -i more than once, a folder (its files; -r its subfolders too) or a glob in quotes ('old/*.fdr', 'old/**/*.fdr' in subfolders too), with -o a folder or a pattern; each file Lexington can read (by its name, else its content) is converted, the rest skipped, and a summary printed. (default "-")
- `-o string` — Output to provided filename. - means standard output. A bundle (.accolade, .highland, .textbundle, .textpack) gets the script as Fountain, all else in it kept; a .fadein its OSF document. For many inputs: a folder (made if missing; a folder input's subfolders mirrored, each file named as its input with -to's extension), or a pattern of ImageMagick's escapes: %d the input's folder, %t its name without extension, %e its extension, %f its name, %% a % ('out/%t.fountain', '%d/%t.fdx' beside the inputs; the format -to's, else the pattern's extension). Two inputs onto one name in a folder keep their extension in it (Film.fdr.fountain); with a pattern they fail. An existing file is not overwritten without -force. (default "-")
- `-form string` — The form of a bundle written: zip or folder (default: the bundle's own when rewritten, else zip, a .textbundle a folder).
- `-status-file string` — Write why the run failed to this file (and remove it first): for a caller that cannot see the exit code.
- `-version` — Show version information
- `-help` — Show the help: the common uses and the topics; -help TOPIC a topic's flags.
- `-h` — Short for -help.

### Formats in and out

- `-from string` — Input file type: fountain, fdx, fdr, pdf, fadein, osf, trelby, kitsp, celtx, lex, opml, text (default: as the input's name, else its content, says).
- `-to string` — Output file type. Choose from pdf, html, docx, odt, doc, fdx, fdr, fadein, osf, trelby, kitsp, celtx, fountain, latex, lex, epub, fb2, rtf, markdown, or external formats requiring other programs: htmlpdf, latexpdf, azw3, mobi, prc, pdb, lrf, lit, rst, json, native, man, textile, mediawiki, org, asciidoc.
- `-template string` — Path to a custom template file (e.g., for HTML, FDX, or LaTeX output).
- `-mode value` — How Trelby, Celtx, Fade In, OSF and Final Draft get what they have no place for: roundtrip (the default), as Fountain's markers (**bold**, BOB ^, > THE END <) and the boneyard as notes (/* … */), which read back as they were; clean, only what that program shows as its own, to hand on (emphasis it cannot style dropped, dual dialogue as two speeches, centred text as its centring or action, no boneyard); or full, roundtrip with Accolade's end blocks (/* Notes, /* Source, …) as notes too, so that the whole file comes back.
- `-osfversion string` — The Open Screenplay Format version osf and fadein are written in: 5.0 (the default, Fade In 5's), 4.0, 2.0 or 1.2.
- `-script string` — The document to read of a Celtx project with several (a screenplay and its stage play, a novel's text): its number from 1 or its title (default: the first script; -scripts lists them).
- `-scripts` — List the documents of the Celtx project IN (scripts, then text documents), for -script.
- `-saveformat string` — Write the format a Final Draft input (.fdr, .fdt, .fdx) brings, its element definitions, to this file (name.toml, for a -formats folder). Without -e such an input prints by that format.

### Many files at once

- `-r` — With a folder as -i: its subfolders' files too, into the same subfolders of -o.
- `-force` — With many inputs: overwrite output files that exist (else they are skipped).
- `-f` — Short for -force.

### Settings, presets and formats of your own

- `-config string` — Configuration file to use. (default "lexington.toml")
- `-dumpconfig` — Dump the default configuration to the location of --config to be adapted manually.
- `-formats string` — Folders of format files of your own (name.toml, as Lexington's presets), as a path list, to use with -e.
- `-e string` — Element settings to use: a preset (see -presets) or a set from the settings file (default: an .accolade's own format, else default).
- `-presets` — List the presets for -e (stage play, radio, ...).

### The page: paper, breaks, numbers, title page

- `-page string` — Paper size for pdf, docx and odt: letter, a4 or a5 (default: the preset's suggestion, else letter).
- `-pagination string` — How pages break in pdf, docx, odt and printed html: all (the default: headings, names and parentheticals never last on a page, transitions never first, two lines of a paragraph on each side of a break, speeches broken after a sentence with (MORE) and CONT'D), none, or keep, widows and more joined with + (keep+widows).
- `-scenenumbers string` — Where the PDF prints scene numbers: left, right, both (the scenes without one numbered, as -number count) or none (default: both, for the scenes with a number).
- `-number string` — Number the scenes without a number: count (on from the last whole number), or as a locked script, keeping the numbers there are: 10A (a new scene after 10 is 10A, the default style) or A11 (before 11).
- `-more string` — What the PDF prints below a speech broken over a page (default: (MORE)).
- `-contd string` — What the PDF prints after the name above a broken speech's rest (default: (CONT'D)).
- `-continueds` — Print the scenes' CONTINUEDs in the PDF: (CONTINUED) at the foot of a page a scene goes on from, CONTINUED: at the top of the next.
- `-header string` — The page's header for a script with no {{HEADER: …}} of its own, as Highland writes one: "Title | %p." (%p the page, %pp the last page, %# the section; left | centre | right).
- `-footer string` — The page's footer for a script with no {{FOOTER: …}} of its own, as -header.
- `-titlepage string` — The title page template: standard (Fountain's, the default), bold, poster, or one of the [TitlePages] in the settings file (see -titlepages).
- `-titlepages` — List the title page templates for -titlepage.
- `-notitlepage` — Leave the script's title page out.
- `-mergeomitted` — Print a run of OMITTED scenes as one heading, 12-14 OMITTED (not in FDX, Fountain or lex, which keep one a number).
- `-lock string` — Keep the locked pages in this file (as -lockpages writes them): each page's breaks and number, A-pages (12A) for text that grew; the FDX gets them as <LockedPages>.
- `-lockpages` — Write the lock of the script's pages as the PDF prints them (with -lock: locked again, A-pages kept), instead of the script.
- `-renumber string` — Number the Fountain input's scenes again, as Accolade's Renumber Scenes does: clean (every scene 1…n, A-numbers folded, OMITTED scenes dropped, their old text kept as boneyard), or a strategy in words: keep LIST (these numbers stay, the rest numbered around them) or only LIST (only these renumbered), from A and to B (only the scenes between; a scene's number or (3) the third), fold or letters (A-scenes numbered whole, or kept lettered), omitted drop, keep or runs (kept, a run printed as one): -renumber 'keep 1-40 letters omitted keep'. A locked script keeps its lock's lettering, and its production block follows (the numbers typed before the lock, the locked pages). Fountain out is the text with only its headings changed. -dryrun says what would change.

### Revisions and their colours

- `-revisions` — Print the revisions the input has (an FDX's, or a PDF's marks, page headers and title page list): the PDF the marks and the changed pages' headers, the FDX its revision sets.
- `-revisionorder string` — The order of the revision colours: wga (recommended: WGA), tan (WGA with Tan), finaldraft (Final Draft's defaults), double (Double White), ivory (Tan and Ivory), bbc (BBC, pink first), or one of the settings file's [RevisionOrders] (-revisionorders lists them; default: the settings file's RevisionOrder, else wga). See docs/revision-colours.md.
- `-revisionorders` — List the revision orders for -revisionorder, the settings file's own too.
- `-nextrevision` — Write the name of the next revision set (after the input's latest, in -revisionorder) instead of the script.

### Colors of scenes and sections

- `-colors` — Print scene headings and sections in the colors of their notes ([[red]], [[COLOR BLUE]], [[#3366ff]]).
- `-colorstyle string` — How -colors shows a color: line (a bar beside the scene, the default), marker, background or text (or with -colorscope, -colortint: marker+block, line+tint, ...); switches colors on.
- `-colorscope string` — What a marker, background or text color covers: heading (the default) or block (the scene, or a section whole, with the color).
- `-colortint` — With the line style: a light tint under the block too.
- `-colorpatterns` — With the line style: each color's bar in a pattern of its own (dashes, dots, double, ...), not told apart by hue alone.

### Sides and tags: part of the script

- `-tag value` — Keep only the scenes and sections with this note ([[London]]) or color, with all under them; give it more than once for any of several.
- `-character string` — Keep this character's sides; needs -sides.
- `-sides string` — With -character: full (the scenes they speak in), cue (their speeches after their cues) or isolated (their speeches only).
- `-cuewords int` — With -sides cue: the cue's last words only, this many (0: the whole speech before).

### Dual dialogue

- `-dualnames` — In the PDF, HTML, DOCX and ODT, print dual dialogue whose two sides have the same name (a speech and its translation, NAME and NAME ^) with the name once, where a speech's name stands; what differs goes above each column, an opening parenthetical both have prints once, and a side marked (SUBTITLE) or (TRANSLATION) prints without its name.
- `-parenmerge string` — When a parenthetical both sides of dual dialogue have at the same place in the middle is one across both columns: never (the default), speaker (only when both sides have the same name) or always. The PDF, HTML, DOCX and ODT print it once, at the parenthetical's indent; a PDF read gives such a one, across both columns, to both sides.
- `-sideparen` — With -dualnames: keep an opening parenthetical only one side has over that side's column. By default it prints once in the middle, under the name, like one both sides have.
- `-dualcontd string` — What dual dialogue broken over pages has again over its columns' rest, under NAME (CONT'D): name (the name only, the strict standard), labels (the default: the name and the labels over the columns, from the cues' extensions) or parens (also the opening parentheticals both sides had). A stage direction one side had never comes back.

### Fountain: reading, cleaning, linting

- `-loose` — Read Fountain as Lexington before 1.19 did: a scene word starts a heading anywhere, capitals after action are a name, any line ending in " TO:" is a transition, a line of spaces ends a speech.
- `-keeploose` — Write the Fountain input so that it reads under the spec as Lexington before 1.19 read it (blank lines and force marks added), instead of converting it; says how many places changed.
- `-strip string` — Take out of the Fountain input, as a comma list: Accolade's data always (its end blocks, the language line, [[from: …]] links), and the presets clean (Accolade's data only), reading (notes and outline), writer (scene numbers and OMITTED); or the options notes (every note [[…]]), boneyard (every boneyard /* … */, an omitted scene's kept text too), numbers (the scene numbers #12#), omitted (the OMITTED headings, with the scene kept under each), titlepage (the title page), outline (the writer's outline: sections # and synopses =). They add up: writer,notes. Fountain out (the default with -strip) is the text as it was, less what went.
- `-lint` — Run the Fountain linter on the input file

### Languages of the scene headings

- `-scenein string` — The script's language (en, eo, de, ...: -languages lists them): which lines are scene headings, cues and transitions, and the language OCR reads scans in (default: the input's name says, script.eo.fountain, else en).
- `-sceneout string` — The language the output is read in: Fountain gets force marks where it would read a line otherwise (default: the output's name says, else en).
- `-languages` — List the languages for -scenein, -sceneout and -translate, with their scene words and heading patterns.
- `-translate string` — Write the Fountain input's scene headings in this language's words (eo, de, ...: -languages lists them), each scene word as the matchups propose (INT. to EN.), and read it in that language from there on. Fountain out is the text with only its headings changed. -dryrun lists the proposals.
- `-words string` — With -translate: what a scene word becomes, as a comma list, INT=BIN,EXT=EKST; WORD= keeps it as typed.

### Corrections: fixing a script's lines

- `-fix string` — Corrections to apply to the script, as a comma list, in that order: the presets and your own in the settings file (-corrections lists them), or script for the corrections a Fountain script keeps in its Fix-Up block. Each matches lines by their element, a pattern or an emphasis, and says what to make of them; a Fountain script written as Fountain keeps every line they do not change.
- `-fixes string` — A file of corrections ([Corrections.name] tables as in the settings file, or [[Correction]]s): all of them applied, in its order, or with -fix the ones it names.
- `-dryrun` — With -fix or -fixes: write nothing, and say how many lines each correction matches and changes, with a diff; with -doubts, what each note taken would change; with -translate, the words proposed; with -renumber, each heading's old and new number.
- `-corrections` — List the corrections for -fix (the presets and your own), each in plain words.

### Reading PDFs and scans: OCR, import notes, pages

- `-ocr string` — A PDF's pages without a text layer (a scan): auto reads them with OCR (the built-in tompouce, with the script language's installed traineddata model, else embedded English); redo reads a scan's own text layer again with OCR too (a poor OCR's, made with the scan: slow, a few seconds a page); off leaves them out. (default "auto")
- `-ocrlanguages` — List the languages OCR reads scans in (the installed traineddata models, and the embedded English); a script's language says which.
- `-importnotes` — Reading a PDF, write the readings it was in doubt about into the script as notes, each with what else it may be: [[import KIND: REASON — "READING" → "ALTERNATIVE"]] (a word in small capitals that may be a name, a paragraph a page break may have cut, a name a letter off another...). Off by default: the notes are for a program that lists them and applies the choice (Accolade); elsewhere they are clutter in the text.
- `-doubts string` — The import notes (-importnotes) of a Fountain script: list lists them by group, numbered; numbers (3,7:2, :2 a note's second alternative) take those, and only those, and write the script (-dryrun: say what each would change).
- `-pages` — Write the script's pages as CSV instead of the script: a PDF's as it prints them (page, label, revision, kind: title or omitted, marked lines, first line), any other's as -to pdf would (page, label, revision, kind: new for an A-page).

### Markdown documents: notes, citations, page

- `-doctitlepage` — A Markdown document's title page, from its front matter's title:, author: and date:, on a page of its own.
- `-docnotes string` — Where a Markdown document's notes go: foot (at the page's foot, the default), chapter (at each chapter's end) or end.
- `-notesperchapter` — A Markdown document's notes numbered again in each chapter.
- `-altcaptions` — A Markdown document's pictures captioned by their alt text.
- `-library string` — The library (.bib, .json, .yaml) a Markdown document's citations ([@key]) are taken from, where its front matter's bibliography: names none and none is beside it (or in its bundle); its csl: is the style, else Chicago author-date.

### Versions of an .accolade: list, export, compare, keep, merge

- `-versions` — List the versions an .accolade keeps (and its documents'): number, name, kind, who from, line, date, colour, id.
- `-atversion string` — Read this version of the .accolade (its number in -versions' list, its id or its name) as the input, to write as any input.
- `-document string` — With the versions: a document kept beside the script (a synopsis, a treatment) by its name, its newest version without -atversion.
- `-compare string` — Compare two versions, A,B (now: the text as it is; A alone: A with now), word by word: [-cut-] {+added+} in each changed element, by scene.
- `-perline` — With -compare: line by line, as diff does.
- `-summary` — With -compare: how many elements changed, were cut or added, and in which scenes.
- `-saveversion string` — Keep the .accolade's text as a version of this name (not if one holds it already).
- `-importversion string` — Keep this file (any script format; a document's: Markdown, Word, OpenDocument…) as a version received, based on the version it resembles most; with -document, a version of that document (made if new).
- `-versionfrom string` — With -importversion: who it came from (default: someone else).
- `-merge string` — Merge a copy edited elsewhere into the .accolade's text: their changes since the version it was made from are taken, the text before and after kept as versions. -dryrun lists the changes.
- `-conflicts string` — With -merge, where you both changed the same place: refuse (the default: nothing merged, the conflicts listed), ours, theirs, or notes (yours kept, theirs in a note beside it).

### Reports instead of the script

- `-report string` — Write a report as CSV instead of the script: scenes (number, heading, page, length in eighths, who speaks), locations, characters or cast (numbered by size); breakdown (the breakdown sheets), elements, oneliner or dood (Day Out of Days) of an .accolade's breakdown and shooting schedule (else Beat's tags); ics, its shoot days as a calendar. With -to html (or OUT a .html) as a page to print; breakdown, oneliner and dood with -to pdf (or OUT a .pdf) as Accolade prints them. A Fountain script's cast is who speaks and who is introduced in capitals in the action. Pages are measured as -e and -page print them.
- `-lengths` — Write each scene's page and length in eighths into the FDX (SceneProperties Page and Length), measured as -e and -page print them.

### Timing: ADR cue sheets, spotting lists and subtitles

- `-timing string` — The timing of the script's cut: SRT, WebVTT, Audacity labels (start⇥end⇥text) or CSV (start,end,text[,character][,reason][,notes]; a header row names the columns), or a timing layer -to timing wrote. Its lines are matched to the script's, in order; -to says what to write: adr (the lines to record again: those with a reason, and those the script has changed), spotting (every line), as csv, html or pdf (-to adr.pdf, or the output's name says); srt or vtt, subtitles of the script's text at the cut's times (-to film.srt: as a file's name says it; the file is OUT); timing, the match as JSON for Accolade. How the lines matched (added, ambiguous, cut) is said as it runs.
- `-fps string` — With -timing: the frame rate of the timecodes: 23.976, 24, 25, 29.97df, 29.97, 30, 50, 59.94df, 59.94 (default 24; df: drop-frame).
- `-cue string` — With -timing: how ADR cues are numbered: {initials} (JOHN: JOH), {name}, {reel}, {n} (the line's number among those the rest gives the same text), {n:03} with zeros (default {initials} {reel}-{n:03}).
- `-reel string` — With -timing: how long a reel runs, for the reel column and {reel}: 20m, 1200 (seconds) or 00:20:00:00 (default: one reel).
- `-sublength int` — With -timing and -to srt or vtt: the most characters a subtitle's line takes (default 42); longer lines are reported, never cut.
- `-subspeed float` — With -timing and -to srt or vtt: the most characters a second a subtitle asks to be read at (default 17); faster ones are reported.
- `-sdh` — With -timing: match the action lines too (subtitles for the deaf and hard of hearing: [a gull cries]).
- `-changed` — With -timing and -to adr: put the lines the script has changed since they were shot on the sheet too, reason "line changed" (off by default: a transcription's slips would read as changes).

<!-- /flags -->

## Examples

Fountain to a PDF, on A4:

```sh
lexington -i script.fountain -page a4 -o script.pdf
```

Final Draft to Fountain:

```sh
lexington -i script.fdx -o script.fountain
```

A printed (or scanned) PDF back to Fountain; a scan needs tesseract:

```sh
lexington -i scan.pdf -o script.fountain
```

Scene numbers for a shooting script, keeping the ones there are (a new scene after 10 becomes 10A), OMITTED runs printed as one line, with CONTINUEDs:

```sh
lexington -i script.fountain -number 10A -mergeomitted -continueds -o shooting.pdf
```

Locked pages: write the lock once, then print later revisions on the same pages (text that grows goes onto A-pages):

```sh
lexington -i script.fountain -lockpages -o pages.lock
lexington -i script.fountain -lock pages.lock -o revised.pdf
```

A scene breakdown as CSV (number, heading, page, length in eighths, who speaks), and the cast numbered by size:

```sh
lexington -i script.fountain -report scenes -o scenes.csv
lexington -i script.fountain -report cast -o cast.csv
```

One actor's sides, the scenes they speak in:

```sh
lexington -i script.fountain -character ANNA -sides full -o anna.pdf
```

A clean Fountain copy for another app (Accolade's blocks and source links left out, as File > Export Clean Fountain… does), and the writer's version without scene numbers, OMITTED headings and notes:

```sh
lexington -i script.fountain -strip clean -o clean.fountain
lexington -i script.fountain -strip writer,notes -o draft.fountain
```

See also the [Lexington Flags](cheat-lexington.md) cheat sheet and [File Formats](formats.md).
