# Coming from Another App

Whatever you wrote your script in, it can come into Accolade, and go back out to the people who still use that app. Accolade reads and writes these through Lexington, its own converter: the same formats are on its command line (`lexington old.fadein new.fountain`, [Lexington on the Command Line](lexington.md)).

Every import opens as a new, unsaved script; Save puts it in a .fountain (or an .accolade) and leaves the original as it was. Check it once: each app keeps some things Fountain has another way of writing.

## From any program: its PDF

Every screenwriting app prints a PDF, so this is the way in that always works: File > Open… and pick the PDF ("Screenplay (PDF)"), or drop it on the window.

- Accolade reads the pages back into Fountain by their layout: headings, action, names, speeches, parentheticals, transitions, dual dialogue, scene numbers in the margins, the title page. Final Draft's, Highland's, Fade In's, WriterDuet's, Word's layouts and others read the same way, a stage play's names at the margin too.
- A scanned PDF is read with OCR; Accolade asks what language the pages are in.
- What came out wrong, it came out wrong the same way every time: Edit > Fix Lines Like This… sets every line of a kind right at once ([Fixing an Imported Script](fixing-imports.md)).
- A PDF shows how the script looked, not what the app knew about it: notes and colours are gone. When the app can save one of the formats below, that keeps more.
- Revised PDFs (White, Blue, Pink…) are read with their revision sets: Versions > Import as Version… keeps them as versions, in order, with their colours, dates and marked lines ([Versions and Revisions](versions.md#importing-someones-version)).

## Highland 2

- **Open:** a `.highland` opens as it is, a zip or a folder: it is Fountain inside, so nothing is converted. Its drafts, its revisions and the other files in it are kept.
- **Save:** Save keeps it a `.highland` that Highland opens; Save As… can make it an `.accolade` or a plain `.fountain`.
- Highland's `{{HEADER}}`, `{{INCLUDE}}`, `{{TOC}}` and the other directives work and print as Highland prints them. See [File Formats](formats.md#bundles).

## Final Draft

- **Open:** a `.fdx` opens with its scene numbers and colours, notes, revisions, locked pages and breakdown tags; an `.fdr` or `.fdt` of Final Draft 5–7 opens the same way.
- **Save:** File > Export… > Final Draft (FDX): a copy for Final Draft, your script staying the one you write in.
- Final Draft's keys (Tab for a character, Enter for the dialogue) work here too: [Coming from Final Draft](final-draft.md).

## Fade In

- **Open:** a `.fadein` file, or an `.osf` (Fade In's Open Screenplay Format, from File > Export in Fade In), in any of its versions: 1.2, 2, 3 and 4.
- **What comes in:** every element and its bold, italic and underline, dual dialogue, scene numbers, page breaks, Fade In's notes as Fountain notes, a scene's synopsis as its synopsis, the title page.
- **Save:** Save As… with the Fade In type (or File > Export… > Fade In), a copy for Fade In. Fade In has no outline: a section (`# Act One`) or a synopsis not under a scene heading goes in a note on the next line, which Fade In does not print either.

## Trelby

- **Open:** a `.trelby` file.
- **What comes in:** every element, Trelby's notes as notes, its act breaks as sections, the title page; Fountain's emphasis in its text (`*italics*`, `**bold**`, `_underline_`) and a caret after a second speaker (`MARY ^`) as bold, italics, underline and dual dialogue.
- **Save:** Save As… with the Trelby type, a copy for Trelby. Trelby keeps plain text, so bold, italics, underline and dual dialogue are written as those same Fountain markers, which show and print in Trelby as they are and read back as they were. No scene numbers (Trelby numbers scenes itself), no page breaks; a centred line is action there. Deeper sections and synopses go as notes that read back as what they were.

## KIT Scenarist

- **Open:** a `.kitsp` project.
- **What comes in:** every element and its emphasis, dual dialogue, scene numbers and colours, folders as sections, scene descriptions as synopses, review comments as notes, the title page's fields (its genre is the credit, its year the draft date, as KIT's own Fountain import has them).
- **Save:** Save As… with the KIT Scenarist type, a copy as a new KIT project. KIT has no page breaks.
- KIT Scenarist's successor, Story Architect (STARC), opens Fountain and Final Draft files: take either of those.

## Celtx

- **Open:** a `.celtx` project from the desktop Celtx (2.x, the one given up around 2012). A project can hold several scripts, a screenplay and its stage adaptation: the first in the project's tree opens; for another, Lexington's `-script` takes its number or title (`lexington -scripts film.celtx` lists them).
- **What comes in:** every element and its bold, italic and underline, Celtx's notes as notes, a stage play's acts as sections, each scene's index card as its synopsis, the title page (title, author, credit, source, copyright, contact). Celtx numbers scenes itself, so its numbers stay behind; attachments, the storyboard and the schedule too.
- **Breakdown tags:** the words tagged in Celtx come into Accolade's breakdown, kept by their words. Its departments become Accolade's categories: Cast as Cast Members, Extras as Background Actors, Makeup as Makeup/Hair, SpecialFX as Special Effects, OpticalFX as Visual Effects, MechanicalFX as Mechanical Effects, Livestock as Animals, AnimalHandler as Animal Wrangler, Misc as Miscellaneous; Props, Sound, Location, Wardrobe, Vehicles, Animals, Music, Stunts, Camera, Set Dressing, Greenery, Security, Special Equipment and Additional Labour as the same. Any other department (Actor, Lighting …) becomes a category of its own with Celtx's name.
- **Save:** Save As… with the Celtx type, a copy as a new Celtx project of one screenplay. Celtx has no dual dialogue, centred lines, lyrics or outline, so they go as Fountain's markers that read back as they were (`MARY ^`, `> THE END <`, `~la la`), sections and synopses as notes; no scene numbers or page breaks. The breakdown's Cast Members, Props and Sound go with it as Celtx's tags; the other categories' tags stay in Accolade. The Celtx copy is new in this version: it follows what Celtx itself writes, but has not been opened in Celtx yet.
- Any screenplay PDF goes to Celtx the same way: open the PDF, then Save As… Celtx.

## Keep everything, or clean for the other app

Save As… to Trelby, Celtx or Fade In keeps everything: what that app has no place for goes as Fountain's markers in the text, so that the copy comes back to Accolade whole. **File > Export…** asks, for those formats, **Export for:** *Keep everything (markers where needed)*, the same, or *Clean for the other app*, only what that app shows as its own: emphasis it cannot style dropped, dual dialogue as two speeches one after the other, a centred line as the app's centring or plain action, sections and synopses as plain notes. With clean chosen, a line under it says what that format drops (Lexington's own list, so it stays right when Lexington changes). The choice is remembered per format. On the command line it is `lexington -mode clean film.fountain film.trelby`.

## WriterDuet

WriterDuet has no file of its own to open outside it, but exports and imports Final Draft and Fountain:

- **In:** export the script from WriterDuet as Final Draft (.fdx), which keeps the most (notes, scene numbers), or as Fountain, and open that.
- **Out:** File > Export… > Final Draft (FDX), or save the Fountain itself, and import it there.
- Failing both, its PDF reads as any other ([From any program: its PDF](#from-any-program-its-pdf)).

## Storyboarder

Storyboarder's boards come into a script's storyboard: File > Import Storyboarder Boards… reads a `.storyboarder` project (or the `storyboards/` folder beside the script), its boards and their timings, into frame files (flattened PNGs) and `[[board:]]` notes in the script, each frame then drawn further in the app you choose (Inkscape, Krita). It is a one-way step: the boards live on as open files, not in Storyboarder.
