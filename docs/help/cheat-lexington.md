# Lexington Flags

`lexington -i in -o out [flags]`: formats from the file names. Full page: [Lexington on the Command Line](lexington.md).

<!-- flags -->

### Files, bundles and the run

- `-i` — Input from provided filename.
- `-o` — Output to provided filename.
- `-form` — The form of a bundle written …
- `-status-file` — Write why the run failed to this file (and remove it first): for a caller that cannot see the exit code.
- `-version` — Show version information
- `-help` — Show the help: the common uses and the topics; -help TOPIC a topic's flags.
- `-h` — Short for -help.

### Formats in and out

- `-from` — Input file type …
- `-to` — Output file type.
- `-template` — Path to a custom template file (e.g., for HTML, FDX, or LaTeX output).
- `-mode` — How Trelby, Celtx, Fade In, OSF and Final Draft get what they have no place for …
- `-osfversion` — The Open Screenplay Format version osf and fadein are written in …
- `-script` — The document to read of a Celtx project with several (a screenplay and its stage play, a novel's text) …
- `-scripts` — List the documents of the Celtx project IN (scripts, then text documents), for -script.
- `-saveformat` — Write the format a Final Draft input (.fdr, .fdt, .fdx) brings, its element definitions, to this file (name.toml, for a -formats folder).

### Many files at once

- `-r` — With a folder as -i: its subfolders' files too, into the same subfolders of -o.
- `-force` — With many inputs: overwrite output files that exist (else they are skipped).
- `-f` — Short for -force.

### Settings, presets and formats of your own

- `-config` — Configuration file to use.
- `-dumpconfig` — Dump the default configuration to the location of --config to be adapted manually.
- `-formats` — Folders of format files of your own (name.toml, as Lexington's presets), as a path list, to use with -e.
- `-e` — Element settings to use …
- `-presets` — List the presets for -e (stage play, radio, ...).

### The page: paper, breaks, numbers, title page

- `-page` — Paper size for pdf, docx and odt: letter, a4 or a5 (default: the preset's suggestion, else letter).
- `-pagination` — How pages break in pdf, docx, odt and printed html …
- `-scenenumbers` — Where the PDF prints scene numbers …
- `-number` — Number the scenes without a number …
- `-more` — What the PDF prints below a speech broken over a page (default: (MORE)).
- `-contd` — What the PDF prints after the name above a broken speech's rest (default: (CONT'D)).
- `-continueds` — Print the scenes' CONTINUEDs in the PDF …
- `-header` — The page's header for a script with no {{HEADER …
- `-footer` — The page's footer for a script with no {{FOOTER: …}} of its own, as -header.
- `-titlepage` — The title page template …
- `-titlepages` — List the title page templates for -titlepage.
- `-notitlepage` — Leave the script's title page out.
- `-mergeomitted` — Print a run of OMITTED scenes as one heading, 12-14 OMITTED (not in FDX, Fountain or lex, which keep one a number).
- `-lock` — Keep the locked pages in this file (as -lockpages writes them) …
- `-lockpages` — Write the lock of the script's pages as the PDF prints them (with -lock: locked again, A-pages kept), instead of the script.
- `-renumber` — Number the Fountain input's scenes again, as Accolade's Renumber Scenes does …

### Revisions and their colours

- `-revisions` — Print the revisions the input has (an FDX's, or a PDF's marks, page headers and title page list) …
- `-revisionorder` — The order of the revision colours …
- `-revisionorders` — List the revision orders for -revisionorder, the settings file's own too.
- `-nextrevision` — Write the name of the next revision set (after the input's latest, in -revisionorder) instead of the script.

### Colors of scenes and sections

- `-colors` — Print scene headings and sections in the colors of their notes ([[red]], [[COLOR BLUE]], [[#3366ff]]).
- `-colorstyle` — How -colors shows a color …
- `-colorscope` — What a marker, background or text color covers …
- `-colortint` — With the line style: a light tint under the block too.
- `-colorpatterns` — With the line style …

### Sides and tags: part of the script

- `-tag` — Keep only the scenes and sections with this note ([[London]]) or color, with all under them …
- `-character` — Keep this character's sides; needs -sides.
- `-sides` — With -character …
- `-cuewords` — With -sides cue: the cue's last words only, this many (0: the whole speech before).

### Dual dialogue

- `-dualnames` — In the PDF, HTML, DOCX and ODT, print dual dialogue whose two sides have the same name (a speech and its translation, NAME and NAME ^) with the name once, where a speech's name stands …
- `-parenmerge` — When a parenthetical both sides of dual dialogue have at the same place in the middle is one across both columns …
- `-sideparen` — With -dualnames: keep an opening parenthetical only one side has over that side's column.
- `-dualcontd` — What dual dialogue broken over pages has again over its columns' rest, under NAME (CONT'D) …

### Fountain: reading, cleaning, linting

- `-loose` — Read Fountain as Lexington before 1.19 did …
- `-keeploose` — Write the Fountain input so that it reads under the spec as Lexington before 1.19 read it (blank lines and force marks added), instead of converting it …
- `-strip` — Take out of the Fountain input, as a comma list …
- `-lint` — Run the Fountain linter on the input file

### Languages of the scene headings

- `-scenein` — The script's language (en, eo, de, ...: -languages lists them) …
- `-sceneout` — The language the output is read in …
- `-languages` — List the languages for -scenein, -sceneout and -translate, with their scene words and heading patterns.
- `-translate` — Write the Fountain input's scene headings in this language's words (eo, de, ...: -languages lists them), each scene word as the matchups propose (INT. to EN.), and read it in that language from there on.
- `-words` — With -translate: what a scene word becomes, as a comma list, INT=BIN,EXT=EKST; WORD= keeps it as typed.

### Corrections: fixing a script's lines

- `-fix` — Corrections to apply to the script, as a comma list, in that order …
- `-fixes` — A file of corrections ([Corrections.name] tables as in the settings file, or [[Correction]]s) …
- `-dryrun` — With -fix or -fixes …
- `-corrections` — List the corrections for -fix (the presets and your own), each in plain words.

### Reading PDFs and scans: OCR, import notes, pages

- `-ocr` — A PDF's pages without a text layer (a scan) …
- `-ocrlanguages` — List the languages OCR reads scans in (tesseract's installed ones); a script's language says which.
- `-importnotes` — Reading a PDF, write the readings it was in doubt about into the script as notes, each with what else it may be …
- `-doubts` — The import notes (-importnotes) of a Fountain script …
- `-pages` — Write the script's pages as CSV instead of the script …

### Markdown documents: notes, citations, page

- `-doctitlepage` — A Markdown document's title page, from its front matter's title:, author: and date:, on a page of its own.
- `-docnotes` — Where a Markdown document's notes go …
- `-notesperchapter` — A Markdown document's notes numbered again in each chapter.
- `-altcaptions` — A Markdown document's pictures captioned by their alt text.
- `-library` — The library (.bib, .json, .yaml) a Markdown document's citations ([@key]) are taken from, where its front matter's bibliography …

### Versions of an .accolade: list, export, compare, keep, merge

- `-versions` — List the versions an .accolade keeps (and its documents') …
- `-atversion` — Read this version of the .accolade (its number in -versions' list, its id or its name) as the input, to write as any input.
- `-document` — With the versions …
- `-compare` — Compare two versions, A,B (now: the text as it is; A alone: A with now), word by word …
- `-perline` — With -compare: line by line, as diff does.
- `-summary` — With -compare: how many elements changed, were cut or added, and in which scenes.
- `-saveversion` — Keep the .accolade's text as a version of this name (not if one holds it already).
- `-importversion` — Keep this file (any script format; a document's: Markdown, Word, OpenDocument…) as a version received, based on the version it resembles most …
- `-versionfrom` — With -importversion: who it came from (default: someone else).
- `-merge` — Merge a copy edited elsewhere into the .accolade's text …
- `-conflicts` — With -merge, where you both changed the same place …

### Reports instead of the script

- `-report` — Write a report as CSV instead of the script …
- `-lengths` — Write each scene's page and length in eighths into the FDX (SceneProperties Page and Length), measured as -e and -page print them.

<!-- /flags -->

## Often used

- `lexington -i script.fountain -o script.pdf`
- `lexington -i script.fdx -o script.fountain`
- `lexington -i scan.pdf -o script.fountain`
- `lexington -i script.fountain -report scenes -o scenes.csv`
