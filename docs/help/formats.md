# File Formats

Accolade's own files are plain text: a screenplay is Fountain, a story or any other document is Markdown. Everything else is opened, imported or exported through them.

## Screenplays

- **.fountain** — the usual Fountain file. See [Fountain Reference](fountain.md).
- **.spmd** — Fountain under an older name, opened the same way.
- **.txt** — opened as a screenplay too.

Accolade saves a file the way it found it: a Windows-1252 file stays Windows-1252, a byte order mark and Windows line endings (CR LF) are kept.

### A script in another language

A script's language sets the words a scene heading starts with: EN. and EKST. in Esperanto, BIN. and BUI. in Dutch (Lexington's settings, which you can change). INT. and EXT. are part of Fountain itself, so a script in another language is a dialect of Fountain: other Fountain apps read `EN. DOMO - TAGO` as action. Where the language is kept decides which one a file holds:

- **`film.eo.fountain`** — *Esperanto Fountain*: the name says the language, the text is as written, in Accolade's and Lexington's Esperanto keywords. Other Fountain apps won't see its scene headings.
- **`film.fountain`** — standard Fountain, for any app: a scene heading only the language knows gets Fountain's force mark (`.EN. DOMO - TAGO`), a line English would take for a heading but the language does not gets `!` (action) or `@` (a character), and the language is kept in a last line, `/* Language: eo */`, which no app prints. Accolade takes the marks and the line back when it opens the file, so you see the script as written; a mark you put on purpose stays. (A line inside a speech has no force mark: one starting INT. there is read as a heading by other apps.) A .fountain that says no language is read in the language set in the Preferences and saved exactly as it is: only a language the file says, or you choose (the rename editor, Edit > Script Language…, Save As), is written this way. Which words are "standard" is Lexington's setting (`Standard`, English unless changed), and every language's words come from its `[Scenes]` (Preferences > Script & Pages); Lexington's parser decides each mark, so a language you add there works the same way.
- **a bundle** (.accolade, .highland, .textpack, .textbundle) — the name never says the language; `info.json` does (Accolade's entry, `"language": "eo"`). The bundle holds the script twice from the same text: `text.eo.fountain` as written, the one Accolade reads, and `text.fountain` as standard Fountain for Highland and other apps, which ignore the other file. An .accolade may leave `text.fountain` out (*Keep a plain Fountain copy inside*, in the rename editor and Save As; on by default). If another app changed `text.fountain` since Accolade saved it, that change wins when you open the bundle: its force marks are taken back, the script as it was before is kept as a version, and the status line says so (Versions > Compare… shows what changed). A bundle from before, named `film.eo.highland`, is still read in Esperanto.

A language of your own goes along in an .accolade, so the script reads the same on a machine without it (see [Settings that travel with an .accolade](#settings-that-travel-with-an-accolade)); a plain .fountain or another app's bundle does not take it along.

Each line runs the way its own letters say — Hebrew or Arabic right to left, Latin left to right — so a script that mixes them stays mixed; Format > Right to Left Line turns one line with a mark. Only a line with no letters of either kind (`…`, `2.`, a bare number) takes the script language's direction, from Lexington's `[Directions]` (`he = "rtl"`; Arabic and Hebrew are right to left unless changed, every other language left to right, and a language of your own can set it).

A Markdown document has no script language. Edit > Script Language… changes the language: a plain file's name follows (`film.eo.fountain`), a bundle is saved with the new one inside.

## Markdown documents

- **.md** and **.markdown** open as Markdown documents: Markdown colours, an outline of the headings, a preview beside the editor (Ctrl+Shift+P), and their own Export. File > New Markdown Document starts one.

View > Document Type > Screenplay or Markdown switches a file without renaming it; Accolade remembers the choice for that file. Renaming a file to .md or .fountain switches it too. Syntax: [Markdown Syntax](cheat-markdown.md).

## Save As and Rename

**File > Save As…** (Ctrl+Shift+S) first asks for the type, each with a line saying what it keeps: Fountain (and, for a script in another language, its dialect, e.g. Esperanto Fountain), Accolade, Accolade folder (desktop only), Highland, TextPack, TextBundle folder (desktop only), and Markdown — the other kind of document last, since it switches the document. The type the file has now is chosen; the recommended one is marked (Accolade once a screenplay has drafts or a lock, else Fountain; Markdown for a document). Then comes the system's save dialog, showing that type's files and giving the name its extension. In the browser the name is asked in the same window, and the file is downloaded.

**Renaming:** click the name over the editor, or File > Rename…. The rename editor has the name, the script's **Language** and the **Type**, and shows the resulting name as you type, with where the language will be kept. For a script in another language the types include its dialect, *Esperanto Fountain (.eo.fountain)*, beside standard *Fountain (.fountain)* (see [A script in another language](#a-script-in-another-language)); a bundle keeps the language inside and its name stays plain. Typing a whole name with its extensions (`film.nl.fountain`) works too: the pickers follow it. Changing the type to or from a bundle converts the file; nothing is refused.

Both show **every file that belongs to the script** and where each goes:

- the script itself, and where its language is kept (the name, a last line, or `info.json` with `text.eo.fountain`);
- its source: in the script, inside the bundle (`assets/source.md`), kept by Accolade, or beside it (`story.md`);
- its drafts and production files (`breakdown.json`, `schedule.json`, `revisions.json`): inside the bundle under `assets/`, kept by Accolade, or in `story.production/` beside it;
- another app's files inside a bundle (Highland's `sprints.json`, pictures).

They move together by what the new type needs: renaming `story.fountain` to `film.fountain` renames `story.md` to `film.md` and `story.production/` to `film.production/` (untick *Keep the source's own name* to leave `story.md` as it is); making it `film.accolade` moves them inside the bundle; making a bundle plain again asks where its drafts go (kept by Accolade, or in a folder beside it, with the source as `film.md`). Names a format fixes — `text.fountain`, `info.json`, `assets/…` — are shown as fixed. Save As copies these files; a rename moves them.

A rename is all or nothing: if any step fails, everything is put back as it was. **File > Undo Rename** takes the last rename back — the old files return exactly as they were, the new ones go — until another document is opened or the window is closed. A plain file cannot hold another app's files from a bundle: the list warns before a rename leaves them out, and Undo Rename brings them back.

To hand a script to someone else, use File > Export… (PDF, Final Draft, Fountain as written) or File > Export Clean Fountain…; the Save As window links to both.

## Bundles

A bundle keeps the text and everything that goes with it in one file. All of them are TextBundles inside: an `info.json`, the text (`text.fountain` or `text.md`), and an `assets/` folder.

- **.accolade** — Accolade's own: a Highland bundle plus Accolade's drafts and production files under `assets/`, and the Lexington settings its script uses (below). Save As recommends it once a script has drafts or a lock.
- **.highland** — Highland 2's file. Accolade opens and saves it, and keeps everything Highland put in it. A .highland that is not a zip is read as plain Fountain. Saving drafts or production files into a .highland works, and Accolade says once per file that Highland may not keep them.
- **.textpack** — a TextBundle zipped.
- **.textbundle** — a TextBundle folder. Desktop only.

**Highland's directives.** A script moves between Highland 2 and Accolade with Highland's `{{…}}` as written, and both print them alike (through Lexington):

- **`{{INCLUDE: file}}`** — another file printed where the line is, its path from the script's folder (a .fountain, a .highland…; includes can include). In the editor the line is a chip naming the file and its scenes; tap it (or `zo` in vim keys) to read the file, and **Open** to edit it. **Format > Include File…** writes one. A file not there is a warning chip, and a line in print saying so.
- **`{{HEADER: …}}` and `{{FOOTER: …}}`** — the page's header and footer: *Left | Centre | Right*, `%p` the page, `%pp` the last page, `%#` the section, `%none` nothing. **File > Page Setup…** has them as Header and Footer for every script without its own; a script's own wins, shows there, and changed there is changed in the script.
- **`{{PAGENUMBER: 10}}`** numbers the pages from 10; **`{{SERIES}}`** prints 1, 2, 3… (`{{SERIES: 5}}` sets it); **`{{TIMESTAMP}}`** today's date; **`{{TOC}}`** the sections with their pages.
- **Markers, `{{%m: label}}`** — Highland's places to come back to, never printed. They stay markers: a chip ⚑ in the editor, **Format > Marker…** to write one, **Next Marker** and **Previous Marker** to go round them. Notes (`[[…]]`) are already the same in both apps, so neither is turned into the other.

**Zipped or a folder.** Every bundle comes in two forms that hold the same files: a zip, or a plain folder. `.textpack` and `.textbundle` are the two forms of one TextBundle, and an `.accolade` (or `.highland`) unzipped is a folder named `Film.accolade`. Highland 2 is described as writing the zip (no file of its own has been tried yet); whether it opens a `.highland` folder has not been tried either. Rename can make a script not saved yet an *Accolade folder*: its first save writes the folder. Accolade tells them apart by what is on disk and saves a bundle back in the form it was opened in. Save As and Rename switch it: *Accolade folder* and *TextBundle folder* write the folder form, *Accolade*, *Highland* and *TextPack* the zip. To open a folder, use **File > Open Bundle Folder…**, or go into the folder with Open… and pick its `text.fountain` or `text.md`. The folder form is handy for version control, and for reading or recovering a script with any text editor. Lexington's command line reads and writes both forms (`lexington -i film.accolade -o film.pdf`, `lexington check film.accolade`), prints an `.accolade` with the language and format it carries, and `lexington -i film.accolade -o film.fountain` gives its script with Accolade's blocks. A rough description of what is inside, and how to recover a script by hand: [The bundle format (draft)](https://github.com/LaPingvino/accolade/blob/main/docs/FORMAT.md).

Whether the text is a screenplay or Markdown comes from the text file's name inside. A screenplay in another language than English keeps it in `info.json` and holds `text.eo.fountain` beside `text.fountain` (see [A script in another language](#a-script-in-another-language)).

On save, Accolade changes only the text, its own entry in `info.json` and its own files. Every other file in the bundle is copied as it was, so another app's data survives. A script's source can live in the bundle too, as `assets/source.md` (see [Adapting a Story](adapting.md#where-the-source-is-kept)).

### Settings that travel with an .accolade

A language or a script format of your own (Preferences > Script & Pages: Edit Lexington Settings…, New Format from This…; see [Settings Files](settings.md)) lives in your settings, so another machine would not know it. An .accolade takes along what its script uses, so it reads and prints the same anywhere:

- `assets/lexington/lexington.toml` — the script's language's scene words and matchup, which language is standard Fountain's (`Standard`) and its words, in full — even when they are Lexington's own, so the script reads the same on a machine whose words for that language were changed — and a format kept in your Lexington settings if it differs from Lexington's defaults;
- `assets/lexington/formats/name.toml` — the script's format, if it is one of your own, and any of your own it starts from (`Base`);
- `info.json` names the format (Accolade's entry, `"format": "my-radio"`): an .accolade keeps its own format, whatever the one chosen for new scripts;
- its file-local formats, a Final Draft import's look among them, whether in use or not, so switching to a standard format and back loses nothing (see [Script formats](#script-formats-the-standard-ones-yours-the-scripts-own)).

Opening it, these are used for that script only, over your own settings: its own wins for it, other scripts and windows keep yours, and nothing in your settings changes. Saving it again takes them along again. If it brought something you do not have, or have otherwise under the same name, the status line says so.

**File > Add to My Settings…** (also on Preferences > Script & Pages while such a script is open) lists what the script brought and copies it into your settings. Something you have none of is added (untick it to leave it out). Something you have under the same name but otherwise shows both, yours and theirs, with a choice: **Keep mine** (the default: nothing of yours changes), **Take theirs** (replaces yours), or **Keep both** (theirs added under another name, `xq-2`, which this script then uses). Nothing is overwritten without that choice. Your lexington.toml is changed as text, its comments and the rest left as they are; if it is written in a way Accolade cannot add to safely, nothing is changed and you are told so.

Only an .accolade carries them: a .highland, .textpack, .textbundle or plain .fountain made from it leaves them out (but keeps the script's file-local formats for that file on this machine) (the script there reads your settings), and Save As or a rename to one of those writes the file anew without them. In the browser, your settings are the ones it keeps.

### Saving a bundle as plain Fountain

Save As… or a rename to a .fountain asks where the drafts and production files go (in the list of the script's files):

- **kept by Accolade,** found again when you open the .fountain here;
- **in a folder beside it,** `Name.production/` (desktop only);
- **left out,** after asking a second time (Save As only: the bundle keeps them).

Saving or renaming a plain script as .accolade carries them in, with its source.

## Opening other apps' scripts

File > Open… (in the browser: Open from Your Computer…) also takes these. They open as a new, unsaved script; Save asks where to put the .fountain and leaves the original alone.

- **Final Draft (.fdx)** — the whole script, with scene numbers and colours, notes, revisions, locked pages and breakdown tags. Details in [Coming from Final Draft](final-draft.md#opening-final-draft-files).
- **Final Draft 5–7 (.fdr, .fdt)** — the binary files Final Draft saved before FDX, read as an FDX is: elements, emphasis, notes, scene numbers, dual dialogue, revisions, locked pages and the title page. Details in [Coming from Final Draft](final-draft.md#final-draft-57-fdr-fdt).
- **PDF of a screenplay** — read back into Fountain by its layout (Lexington's own, Final Draft's, Highland's, Fade In's, Word's). A scanned PDF is read with OCR: Accolade asks what language the pages are in, and uses its built-in OCR (tompouce), which reads English and every language whose model data (traineddata) is installed on the computer — the Tesseract program itself is not needed (over a hundred languages with all of the data installed), so the question is a list under a box to type in: each language named in itself with its code (*español (es)*), found by that name, its code, or its name in English or in Accolade's language; the one guessed — the file name's (`script.he.pdf`, `novela.es.pdf`, any language), else that of new scripts, else Accolade's — is chosen and in sight, and the line under the list says which one is chosen. A scan whose own text layer looks garbled is offered to be read with OCR instead (the writer can keep the text). In the Open dialog a PDF is listed by what it holds, once its first pages are read (until then under both *Screenplay (PDF)* and *Novel (PDF)*): a screenplay's or a novel's, and a scan, with no text of its own or only a scanner's garbled text, marked *Needs OCR* and listed under *Scanned PDF (read with OCR, slower)* as well, in the screenplay formats (in File > Import as Markdown… and Import PDF as Markdown… with the novel's, read as prose); it opens like any other PDF, a page at a time with OCR. The built-in OCR reads a screenplay with its grammar and the character names and locations it has learned from the pages before, so a name read surely once helps read it again. Each page OCR has read is kept, so reading the same scan again (as Markdown after as a screenplay, or opening it another day) is quick; the pages are kept in Accolade's cache folder, `ocr` (`~/.cache/accolade/ocr` on Linux, `~/Library/Caches/accolade/ocr` on macOS, `%LocalAppData%\accolade\ocr` on Windows), up to 200 MB, the oldest dropped first; Preferences > Scanned PDFs > Clear OCR Cache clears it (and says how much it holds), as deleting the folder does. The same page says which OCR is in use: the built-in one (tompouce) and the languages it reads here. A screenplay published as a book is imported from the script itself: cover, contents, preface and cast list in front of the script itself — wherever it opens, FADE IN, a slugline, a transition or dialogue — are kept as boneyard (/* … */: preserved and restorable, never printed), with the title, author and other title-page fields parsed out of them first. Check the result: a PDF only shows how a script looked. Lines of a kind it read wrong are set right all at once with Edit > Fix Lines Like This… ([Fixing an Imported Script](fixing-imports.md)).
- **Fade In (.fadein, .osf), Trelby (.trelby), KIT Scenarist (.kitsp), Celtx (.celtx)** — read by Lexington: elements, emphasis, notes, the title page, as much as each app keeps (Celtx's breakdown tags too); Save As… writes a copy in each. Details in [Coming from Another App](coming-from.md).
- **Lexington's own (.lex)** — the s-expression form Export writes, read back whole: elements, emphasis, notes, the title page. Save As… writes a copy in it too.
- **Beat** — a Fountain file from Beat opens as it is; Beat's breakdown tags in its data block are read into the breakdown.

## Importing documents

File > Import as Markdown… turns a document into a Markdown document, ready to use as a story source:

- **Word (.docx)**, **OpenDocument (.odt)**, **RTF (.rtf)** — headings, lists, quotes, tables, bold, italic, strikethrough, links and footnotes; pictures are saved in a folder beside the file (`Name.assets/`), and one that cannot be is left out, with a comment where it was.
- **Word 97–2003 (.doc)** — the text, headings, lists, tables and footnotes; its pictures, headers and footers, comments and text boxes are not read yet, and the status line says so.
- **E-books: EPUB (.epub)** and **FictionBook (.fb2)**.
- **Web pages (.html, .htm, .xhtml).**
- **PDF** — read as prose, with OCR for scanned pages as above.
- **Text (.txt, .md, .markdown).**

All of them are read by InQuire, Accolade's document engine, in the browser too. File > Import with pandoc… (desktop, with pandoc installed) reads what only pandoc reads: LaTeX, Org, reStructuredText, Textile, DocBook and Typst.

## Exporting a screenplay

File > Export… (Ctrl+E) writes:

- **PDF** — the printed script.
- **HTML**, **Word (DOCX)**, **OpenDocument (ODT)** — every element its own paragraph style, to restyle in Word or LibreOffice.
- **Final Draft (FDX)** and **Final Draft 5–7 (FDR)** — see [Coming from Final Draft](final-draft.md#saving-for-final-draft).
- **Fountain (as written)** — a copy of the file; **Fountain (rewritten by Lexington)** — tidied, every element marked; **Plain text**.
- **LaTeX** and **Lexington's own (lex)**.
- **EPUB**, **FictionBook (FB2)**, **RTF** and **Markdown**, written by InQuire, no other program needed.
- With other programs installed: PDF through HTML (wkhtmltopdf), PDF through LaTeX, reStructuredText, Org and other text formats (pandoc), Kindle and other e-book formats (Calibre). A format that needs a missing program says so.

The dialog has the format, the folder and the file name, and what part of the script: only the scenes with a tag or colour, or one character's sides. How the pages look is File > Page Setup…'s, which the dialog shows in a line with a Page Setup… button.

### The Page tab

The ribbon's **Page** tab (in the Menus look, the **Page** menu) has how the script prints in one place, each a toggle that shows whether it is on or a list that shows what is chosen: Format, Paper, Page Breaks; Title Page (print it, its look, Edit…); Scene Numbers, CONTINUEDs (as Production), MORE/CONT'D; Revision Marks in print (once a revision is issued), Colours and their style; Name Once and the shared parenthetical of dual dialogue; Preview and Page Setup…. They are Page Setup's settings: a change here shows in Page Setup and in Export's, Print's and the preview's line at once, and a preview shown is made again. The title page's look and Name Once are the script's own choices, as in Page Setup. The palette finds each by the words one would type (paper, a4, cont'd, widows, dual dialogue, translation, colours or colors), and Preferences' search finds Page Setup by them.

### Script formats: the standard ones, yours, the script's own

Every list of formats (Page > Format, Format > Script Format, the Page menu, the toolbar's in the Menus look, Page Setup, the Fix-Up tab after an import) is laid out the same: the standard formats and your own first, then a thin line, then the script's own **file-local** formats, the one in use ticked.

- **A Final Draft script brings its look.** An `.fdr`, `.fdt` or `.fdx` opened is laid out in its own element definitions (margins, case, bold, underlining, spacing), read by Lexington as a format named after the file, *From CSI.fdr*: it prints as Final Draft printed it, and the status line says which standard format is nearest. Final Draft 7's own screenplay template is such a look (headings not bold, the cue at 3.5"). A file whose look is the same as a standard format's (an FDX without element settings) simply uses that format.
- **The nearest standard, one click away.** With a file-local format in use, the list ends with *Switch to the Standard: Screenplay* (the nearest one) and *Copy to My Formats…*. Switching keeps the file-local format with the script, under the line: choose it again to switch back, nothing lost.
- **Copy to My Formats…** makes it one of your own (your formats folder, as Add to My Settings… keeps a format an .accolade brought), in every script's list above the line. **File > New as:** (on the ribbon File > New, and at the end of File > New from Structure) chooses the format File > New and New from Structure start a script in, and starts in the copy at once: scan or import a script, copy its format over, start a new script in it.
- **Where the script keeps it.** An .accolade keeps it inside, `assets/lexington/formats/from-csi.toml`, `info.json` naming it, so it prints the same anywhere and with Lexington's command line too. Any other file (.fountain, .highland, .textbundle) keeps it for that file on this machine (in the browser, in the settings it keeps), following a rename or Save As; Save As offers .accolade for such a script, and its list of the script's files says where the format goes. Nothing is dropped without saying so.
- **Exports.** An FDX or FDR export writes the format's look as Final Draft's element settings, so Final Draft opens it laid out the same; Page Setup shows the format for them.

What the editor shows is what the page shows: each element in its format's column and width; what a format prints besides the text, its prefix and postfix (a radio play's `BOB:`), drawn where it prints but no part of the text (the cursor passes it by, and it is never copied or searched); a format's same-line elements (its `Join`: the French continuité's parenthetical on the name's line, `NAME: speech`, a transition at the end of the action) on the row of the line before them, the blank lines between them taking no row; and an AV script's shot and the speeches after it side by side. A format can print a heading by a **pattern**, its parts in another order or with other signs: the German *Drehbuch* format prints `INNEN. KÜCHE - TAG` as `KÜCHE - INNEN/TAG`, the French *Scénario* `12. INT/JOUR – CUISINE`, *UK television drama* with full stops. The format editor has it under the scene element (**Heading Pattern**, a chip for each part: `{n}` the number, `{io}` INT./EXT., `{place}`, `{time}`, `{any}` the heading as typed); the parts are read in the script's language, so a German or Korean heading's are its own. The editor shows the heading as typed; the PDF, Word, ODT, HTML and the preview print it by the pattern. The text stays Fountain, each element on a line of its own: Home and End go to the start and end of the line the cursor is on, also where it shares a row with another. A line read right to left is laid out on its own.

### Page Setup

File > Page Setup… (also on the ribbon's Page tab, by Print, and in Production > Options) sets how the script prints, for Export, Print and Preview PDF alike: the script format and paper, the title page, scene numbers, CONTINUEDs (Production), colours from the scenes' colour notes and how they show, page breaks, revision marks (once issued), revised pages only and their colour's paper, and FDX's and LaTeX's template. It shows only what the format at its top uses: open from Export, that export's format; from Print, Print; from Preview PDF, the PDF. Export, Print and Preview PDF each show the page setup in a line, with a Page Setup… button; Preview PDF makes the pages again after a change. Locked pages keep the layout they were locked in. The Page tab's toggles and lists are the same settings.

### Preview PDF

View > Preview PDF (Ctrl+Shift+P) shows the script's PDF pages beside the script, in its place on a phone: Accolade paints the pages Lexington draws, in the PDF's own fonts, so it needs no PDF viewer and looks the same on the desktop, in the browser and on a phone. Fit and 100% set the size, the magnifiers zoom; with the pages in focus (a tap, or Tab), the arrow keys and Page Up/Down move through them, Left and Right go a page, + and − zoom, 0 fits, 1 is 100%, Escape closes. In the browser two fingers zoom too. Save PDF… (Download PDF in the browser) keeps the PDF, Open in Viewer opens it in the computer's viewer. Export's Preview of a PDF, Production's Revised Pages PDF… and the reports' sheets, one-liner and Day Out of Days show their pages the same way, with a button back to their dialog.

In the Ribbon look the Preview tab comes forward while pages (or a Markdown document's Live Preview) are shown, and goes when they close: Zoom, the page and Previous/Next, Save PDF… and Open in Viewer, Page Setup… (its paper on the button, the whole setup in its tooltip), Text or Pages for a Markdown document, Refresh (F5 on the desktop) and Follow Edits, Close Preview. In the Menus look the same are in the bar over the pages. With Follow Edits on (as it starts), the pages follow the script as you type: the page you type on is laid out again at once and the pages after it dimmed, and once typing pauses the pages are made again from the page before, only as far as they change — a word typed on page 57 of a feature lays out two or three pages, not 113. Off, a dot on Refresh says the pages are behind the script; Refresh makes them again where you were, at the same zoom. Locked pages and revision marks are made whole each time.

### Clean Fountain

File > Export Clean Fountain… writes a `.fountain` copy for other apps and other people, without Accolade's data: the end blocks (Notes, Source, Adaptation, Production, Characters, Fix-Up) and the source links `[[from: …]]` always go. Ticked, more goes too: all notes, all boneyard (an omitted scene's kept text too), scene numbers, OMITTED headings (with the scene kept under each), the title page, and sections and synopses (the writer's outline). The ticks are remembered. Three presets set them: **Clean** (Accolade's data only), **Reading copy** (no notes, no outline) and **Writer's version** (no scene numbers, no OMITTED: the writer's draft without the shooting script's layers).

The rest of the file stays exactly as written. A line that held only what was taken out goes with it, and a line that would read as something else without it gets its force mark, so the copy reads as the script does. A script in another language is written as standard Fountain, as other apps read it. The script itself is never changed; in the browser the copy downloads. On the command line it is Lexington's `-strip` (see [Lexington on the Command Line](lexington.md)).

File > Print… (Ctrl+P) prints through a web page, with the system's or the browser's print dialog, after a line saying the page setup it prints with. It has no revision marks and no locked pages; use a PDF for those.

## Exporting a Markdown document

In a Markdown document, File > Export… offers:

- **Web page (HTML)**, with footnotes;
- **Word (DOCX)** and **OpenDocument (ODT)**, with real lists and footnotes in the programs' own styles;
- **PDF**, written by Accolade: headings, emphasis, links, lists, quotes, code, tables and footnotes (at the end), the text in Noto Sans and code in Courier Badi, page numbers at the foot; a document with text read right to left (Hebrew, Arabic) or characters those fonts have not got (Chinese, Japanese…) is made with Chromium if it is installed, else through the print dialog's Save as PDF;
- **Markdown (as written)** and **Plain text**;
- **E-book (EPUB)**, **Rich Text (RTF)**, **FictionBook (FB2)** and **LaTeX**, written by InQuire with the pictures and footnotes, citing as the PDF and Word do, in the browser too;
- with pandoc on the desktop: Org mode, reStructuredText and AsciiDoc.

A document's Page Setup (File > Page Setup…) has its paper (by default A4 in Word, ODT and PDF, the printer's for the web page) and a title page: the front matter's `title:`, else the first heading, and its `author:`, centred on a page of its own. Export, Print and Live Preview use it. Live Preview's **Pages** (beside **Text** at its top) shows the PDF's pages, made again a moment after the typing stops.

## Production files

- **Reports** (Production > Reports…): CSV, PDF, or printed.
- **Shoot days** (Production > Export Shoot Days (.ics)…): an iCalendar file for any calendar app.

See [Production](production.md).

## In the browser

The browser version is the same program, with these differences:

- **Files:** Open takes a file from the browser's file picker; Save, Save As and every export hand the file to the browser as a download. The script you are working on is kept in the browser, to come back to after a reload.
- **Formats:** .fountain, .spmd, .txt, .md, .markdown, .highland, .accolade, .textpack, .fdx, .fdr, .fdt and .pdf open. A .textbundle folder does not.
- **OCR:** scanned pages of a PDF are read with the built-in OCR (tompouce), English only; its English model (about 4 MB) is fetched the first time a scan is read and kept in the browser after that, so later scans read offline. A browser has no installed model data to read, so other languages' scans are the desktop app's, which reads the model data installed there.
- **No other programs:** nothing that needs pandoc, Calibre, LaTeX or wkhtmltopdf (EPUB, RTF and FictionBook are Accolade's own, so they are there). Import with pandoc… is not there.
- **PDF of a Markdown document** goes through the browser's print dialog.
- **No folder beside a file:** a bundle saved as .fountain keeps its drafts in Accolade's kept data, or leaves them out.
- **One window:** New Window is not there.

Formats that need no other program are offered, and their files are downloaded. Adapting and production work as on the desktop. For converting files without the editor, see [Lexington on the Command Line](lexington.md).
