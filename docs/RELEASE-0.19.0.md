# Accolade 0.19.0

## Final Draft 5–7 files

Accolade now opens Final Draft's pre-FDX format, `.fdr` scripts and `.fdt` templates, from Final Draft 5 to 7 (through Lexington 1.71).

- **What comes in:** every element, bold, italic and underline in any combination, scene numbers (1A included), dual dialogue, script notes, revisions with their marks, locked pages and the title page. Text saved on a Mac or on Windows reads with its accents and quotes intact.
- **Where:** File > Open lists it as "Final Draft 5–7 (FDR)", and so do drag and drop, Open Recent, Choose Source, Merge and the command palette ("fdr", "final draft 7").
- **Writing:** Export and Save As can write `.fdr` as well, revisions included, for anyone who still works in Final Draft 7.

The format was worked out from Final Draft's own files and checked by opening Accolade's files in a real Final Draft 7.

Open Recent now also remembers scripts imported from other programs (Final Draft, Celtx and the like), not only Accolade's own files.

## Scanned PDFs

- **Visible in Open:** scanned PDFs are no longer hidden under All Files. The file type list has "Scanned PDF (read with OCR, slower)", and a scan carries a "Needs OCR" label next to its name. A PDF Accolade hasn't read yet shows under both Screenplay and Novel until it knows.
- **Junk text layers:** scans whose built-in text layer is OCR junk count as scans too.
- **OCR done once:** each page's OCR result is kept, so switching an import between Screenplay and Markdown, or opening the same scan again, no longer reads everything anew. The cache holds up to 200 MB, and Preferences can clear it.

## Preferences

- **Sections:** Preferences is split into sections (Writing, Script & Pages, Production, Look & Keys, Language, Files & Sharing, Scanned PDFs), with a search field.
- **Language in place:** changing the interface language takes effect at once, without a restart, and Preferences stays where you were.
- **Revision Order** (Production): Issue Draft names revisions in the order you pick, such as the WGA's (the default), with Tan, Final Draft's, Double White, with Ivory, the BBC's, or an order of your own from Lexington's settings.
- **Scanned PDFs:** which OCR engine is used (Tesseract and its languages, or the built-in one), and a button to clear the OCR cache.

## PDF import

The PDF import (Lexington 1.70–1.71) reads many more scripts correctly, measured on a few hundred real screenplays:

- **Clean-up:** Final Draft's CONTINUED lines and revision asterisks no longer end up in the text.
- **Revision colours:** they are read from a revised page's header and from the title page's list of revisions.
- **OCR without tesseract:** a scan is read with OCR by itself, using tesseract when it is installed and the built-in OCR otherwise.

## Writing and production

- **Vim:**
  - `.` repeats the last change, the screenplay's own objects included;
  - `f t F T` with `;` and `,`;
  - `iw`/`aw` word objects (Helix: `miw`/`maw`).
- **TV series:** End of Act numbers its own act, acts come before the scene, and titles follow the script's language. Format Blocks is in the palette and on the ribbon.
- **Production:**
  - cast introduced in capitals in the action counts;
  - "Not Cast Here" leaves one out of a scene;
  - elements can have short names;
  - page totals agree with the exported PDF.
- **Adaptation:** a passage counts as adapted once its scene has something in it, and a passage's quotes nest properly.
- **Palette:** a click on the chosen entry runs it; a setting's entry says what it did.
- **Smaller things:** File > Export as PDF…, help search snippets that scroll, and Edit Together explaining sharing first.

## Translations

The file dialogs' kinds ("Screenplay", "Novel", "Needs OCR") and all new texts are translated into the 18 interface languages, as drafts, like the rest. Corrections are welcome.
