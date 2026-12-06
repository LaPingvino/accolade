# Versions and Revisions

Accolade keeps earlier versions of a script or a Markdown document with it, so you can go back to one, compare two, and know exactly what went out to whom. Each version is a snapshot: once kept, its text never changes. What changes is only what is compared with what.

The **Versions** menu and ribbon tab are there for every screenplay and every Markdown document. A Markdown document has everything on this page except the screenplay's colours and locked pages: Save Version, Record as Sent Out, Import as Version, the Versions view, Compare, Merge into Now and Continue from Here work the same, its snapshots are Markdown, and Compare goes through it by its headings.

A script can also keep **documents beside it**, such as its synopsis, its treatment or the book it adapts, each with versions of its own: see [Documents beside the script](#documents-beside-the-script).

## Two styles

Preferences > Versions & Production > **Versions style** (also on the Versions tab, under Options) chooses how a screenplay's revisions work. It is your own setting, so a writer and a production office can each keep theirs on the same file.

- **Flexible:** write freely; sent-out versions stay strict and comparable.
- **Rigid:** lock pages, issue Blue pages, A-pages, as in Final Draft.

Both styles use the same versions underneath, and you can switch at any time. A Markdown document always works the Flexible way. New users start Flexible. If you worked as Production in an Accolade before 0.24 (the Writer/Production switch is gone), you start Rigid.

## Saving a version

**Versions > Save Version…** keeps the document as it is now, under a name. Use it before a big change, or to mark where a draft stands. A text that is already kept is not stored twice.

## Recording what went out

**Versions > Record as Sent Out…** keeps the document as it is now as the version that went to someone: a producer, an editor, a contest. It asks for its name (a screenplay's next colour, such as Blue), who it went to, and its date. A sent-out version is strict: it is never deleted, and its colour is never reused.

The Export dialog has the same as a box, **Record as sent out**. Ticked, a screenplay's export first records the version, then writes exactly that text; a Markdown document is recorded once its export has succeeded. The box stays as you last left it. If a screenplay's export fails, Undo takes the recording back.

For a screenplay, recording a version as sent out writes the scene numbers into the headings (`#12#`), so other programs see them too. From then on a new scene gets its letter (10A) when the next version is recorded.

## Importing someone's version

**Versions > Import as Version…** (also on File, beside Merge Changes…, and in the Versions view) keeps a file from someone else as a version **from their side**: a producer's notes pass, the production office's Blue pages, an editor's returned Word file. It is kept exactly as it came, on a line of its own, and never written into your script.

- **Any format Accolade reads:** a screenplay's PDF, Final Draft (.fdx, .fdr), Fountain, Highland, Fade In and the others Open reads; for a Markdown document also Word (.docx), ODT and HTML.
- **What it is:** the dialog starts with a choice between a version of the script and a document beside it. The list of files says how they are read: as a screenplay, or as a document (prose, Markdown). A Word, ODT, Markdown or HTML file given to a screenplay can only be a document, and a PDF that reads as prose (a book, not a script) is taken as one too. The dialog then says so, and you can choose otherwise.
- **From** is who it came from. Their versions go on a line named after them; the next import from the same name joins it.
- **Based on** is the version of yours it was made from. Accolade guesses it, as Merge Changes… does: the one it resembles most. Change it if it guessed wrong.
- **Several files at once** rebuild a history. **Add a File…** and **Add a Folder…** add more: for example the White, Blue and Pink PDFs of a script that was in production before Accolade. Accolade reads each one's revision set and date from its pages' headers and its title page (Lexington's reading of revised PDFs), puts them in that order whatever order they came in, and bases each on the one before. A first PDF that names no set, before a Blue one, is taken as White, and the dialog says so.
- **Colours and marks:** an imported PDF's or Final Draft file's revision set is its colour, and the lines it marked (a PDF's `*`, Final Draft's revision marks) are kept with it. Where it has no version before it to compare with, its own marks are its changes.
- **The official line:** if nothing has gone out on your side yet, their sets become the revision colours. If you have sent versions already, the dialog asks whether their line becomes the official one; you can change it later in Details….
- **Revised pages only** (a PDF of the Blue pages alone): see [Revised pages](#revised-pages) below.

A received version is compared like any other. **Merge into Now…** in the Versions view takes its changes into your script, as Merge Changes… does ([Compare and Merging](merging.md)): compared against the version it is based on, each change taken or left, and the merge is a new version based on both yours and theirs.

**File > Open…** and a file dropped on the window notice when the file looks like a version of the script open here: when at least a fifth of its scenes, speeches and lines are the same as in the script now or one of its versions (unrelated scripts share almost none; the script's own PDF read back shares nearly all). Accolade then asks: **Open as Its Own Script** (the default, as before) or **Add as a Version…**, which opens this dialog with the file. An unrelated file opens as before, without a question. **File > Merge Changes…** given a PDF keeps it as a version the same way and goes straight into merging it.

Opening a Final Draft file (File > Open…) does the same for what it carries: its revision sets, or its locked pages, become a version received from that file.

## Revised pages

In production nobody resends the whole script: a revision goes out as **revised pages**, only the pages that changed, each with its set and date in the header, a mark by each changed line, A-pages (12A) where a page overflowed, and OMITTED pages or a page numbered "12-13" where text was cut. Accolade prints them itself (Production > Revised Pages PDF…), and takes them in the way a binder does: it puts them over the version they revise.

When **Import as Version**, **Merge Changes…** or a file opened or dropped on the window gets such a PDF, Accolade asks: "These look like revised pages (12, 12A, 30–31, Blue, 1 Dec 2026). Put them over 'White'?" It knows them by their headers (a set's on every page, no title page), page numbers that skip, or a PDF holding far less of the script than the version it is based on. The version is the one **Based on** names: the one most of the pages' text is found in.

- **Put Them Over…** lays each page over the part of the version its text covers. A page is placed by its **text**, not its number: Accolade finds its paragraphs and speeches in the version, in order, so other software's page breaks, fonts and margins do not matter. Its number decides only the order, and places a page of new text alone between its neighbours. Where the version has its own pages (its locked pages, else its pages as laid out now) and they agree with the pages' text, they settle the rest: where a page whose top is new text starts, and what an OMITTED page or a page numbered "12-13" takes out.
- **The review** lists the pages, those to look at first (flagged ⚑), with what each replaces and what it puts in. A page is flagged when little of its text is found in the version, when new text at its edge leaves where it starts a guess, when its number comes before the page before it, when it fits best where another page is, or when what it takes out cannot be told (then nothing is taken out). A page with no place at all is left out. **Move Up** and **Move Down** put the selected page at the place before or after, where its text fits too; **Skip** leaves it out, **Take Again** takes it back.
- **Changed but not marked:** where the pages mark their changes and a paragraph differs from the version without a mark, Accolade tells the two kinds apart. The same text read another way (a heading printed in another order, case, wrapping, CONT'D, a scene number) keeps the version's text. A real difference takes the page's text, and the review flags it with the words that differ: **Keep the Version's** keeps yours instead, **Take Theirs** takes theirs again.
- **Apply** takes every page that is not skipped, flagged ones as they are placed. The result is an ordinary received version: the whole script, on the sender's line, based on the version the pages were put over, with the pages' marks as its marks. Compare it, or take its changes with Merge into Now…; Merge Changes… goes straight on to that.
- **Keep as They Are** keeps the pages alone as a version, for reference.
- **Several sets at once** (the Blue pages, then the Pink pages) go over one another in their order, each on the result before it, and each is a version of its own.

## Documents beside the script

A screenplay often comes with documents that are not the script: its synopsis, a treatment, the novel or play it adapts. Accolade keeps them with the script, inside the .accolade (or in its data folder for a plain file), each with versions of its own. They are always read as prose (Markdown), never as a screenplay, and they never change the script.

- **Versions > Add a Document…** (also in the File menu and in the Versions view) chooses a file: Word (.docx), ODT, Markdown, HTML, or a PDF read as prose. The Import as Version dialog opens with **A document beside it** chosen. Give the document a name (Synopsis, Treatment, Source, or your own). A new name starts a new document; a name that is already there gets a new version, based on its newest.
- **A scanned PDF** asks first what language its pages are in, so text recognition (OCR) reads a Spanish source in Spanish. Accolade remembers the language with the document.
- **From** may stay empty for a document of your own. A name puts its versions on that person's line, as received.
- **The Versions view** has a **Document** choice at the top once there is a document beside the script. Choose one to see its versions:
  - **Open** shows its text in an editor. Change it and press **Save as New Version**: your edits become its next version, based on the one you opened. A version itself is never changed. Closing it with edits not yet kept asks first.
  - **Record as Sent Out…** keeps it as it went to someone (the synopsis sent to a producer), with to whom and when. It is strict like any sent-out version, but never one of the script's revision sets.
  - **Compare…** compares it with its newest version (or the newest with the one before).
  - **Import a New Version…** reads a newer file, for example the synopsis after you changed it in Word, as its next version.
  - **Details…** names it and says what it is based on, as for the script's versions.
- **Compare** (Versions > Compare…) lists the documents beside the script under **Compare:**, so you can go from the script's versions to the synopsis's and back.

A document's versions are never the script's revision sets, never its head, and Continue from Here and Merge into Now are not offered for them: they belong to the document, not to the script.

## The Versions view

**Versions > Versions…** opens the view as a tab beside the script. It lists the versions, newest first. Each line shows its name, its colour, what kind it is (saved, sent out, received, withdrawn), when, from and to whom, and what it is based on. A ★ marks the official line (see below). Past eight versions (a folder of templates imported as versions, a long production) a **filter** sits over the list: type a word of the version's name, who it is from or went to, its colour or its date (`Blue`, `Anna`, `2026-11`, `Nov 2026`), and only the versions holding every word typed stay. ↑ and ↓ choose, Enter opens the one chosen, Esc clears the filter; a letter typed in the list goes to the filter too. With a version chosen:

- **Open** shows its text, read only.
- **Compare with Now** compares it with the document as it is now.
- **Continue from Here…** makes it the document's text again. The document as it was is saved as a version first, so nothing is lost, and Undo takes the text back. The next version you keep is based on this one.
- **Details…** changes its name, colour, who it came from and went to, its date, what it is based on and its line. Its text never changes.
- **Merge into Now…** (a received version) takes its changes into the script: see [Importing someone's version](#importing-someones-version).
- **Withdraw…** (the newest sent-out version) is explained under [Taking a version back](#taking-a-version-back).

**Versions > Continue from Here…** asks which version to continue from: past eight versions its list has the same filter.

## Comparing

**Versions > Compare…** opens the Compare tab: any two versions, a version and the script now, or a file. The changed scenes are shown with their changed elements, word by word. See [Compare and Merging](merging.md).

## Changes in the margin

The editor marks each changed line with a coloured bar in the margin. The PDF prints a `*` at the right of the line, and the revision's name and date at the top of a changed page (File > Page Setup…).

- **Flexible:** the marks are the changes since one version. That is your last sent-out version, unless you choose another under Versions > **Changes Since**. Changes since a sent-out version are in the next colour.
- **Rigid:** the marks are the official line's revision sets, each in its colour. Preferences > Versions & Production > "Revision marks since" shows the current set only, or every set.

## Rigid: locked pages and issued revisions

In the Rigid style the Versions tab has a **Rigid** group:

- **Issue Revision…** issues the next set (White, Blue, Pink…): the script as it is now, dated, in its colour. White locks the scene numbers first. It offers to lock the pages as the previous set printed them.
- **Lock Pages** keeps the pages as the PDF prints them now. From then on text that grows goes on to an A-page (12A), and a page whose text is gone gives its number to the page before (12-13). Every issue locks the pages again with their A-pages.

The colours follow the revision order (Preferences > Versions & Production > Revision Order; [Revision Colours](cheat-revisions.md)). On output (PDF, FDX), the colours, the locked pages and the A-pages come from the official line. When the script's `/* Production` block has lost its copy of the page lock, the PDF still prints the pages as the last sent-out version locked them.

The Production menu keeps its Lock, Issue and Withdraw commands too, for anyone used to them.

## Lines and the official line

Every version is on a **line**: the versions from one place, such as yours, a producer's, or a production office's. Your versions go on your own line unless you choose another in Details….

One line can be **official**: its sent-out versions are the revision sets, the colours on the pages. The first version you record as sent out makes its line official. Details… can make another line official. Versions on other lines are kept and compared, but they do not set colours.

## The relations file

The relations between versions live in a file, `history.toml`, next to the snapshots: inside an .accolade, or in the folder Accolade keeps for a plain script ([where it is kept](production.md#where-it-is-all-kept)). **Versions > Edit Relations File…** opens it. It is plain text, meant to be read and edited:

```toml
version = 1
official = "me"   # the line whose sent-out versions are the revision sets
head = "04-blue"  # the version the script now continues from

[[versions]]
id        = "04-blue"
name      = "Blue"
kind      = "sent"
line      = "me"
from      = "me"
to        = "Production office"
date      = 2026-11-20T14:03:00Z
sent      = "2026-11-20"
colour    = "Blue"
parents   = ["03-merged"]
snapshot  = "assets/drafts/04-blue/text.fountain"
```

A version of a document beside the script has `document = "synopsis"`, and the document's name is in its own table:

```toml
[documents.synopsis]
name     = "Synopsis"
language = "es"   # the language its scanned pages were read in

[[versions]]
id        = "05-synopsis"
name      = "synopsis"
kind      = "saved"
document  = "synopsis"
line      = "me"
parents   = ["03-synopsis"]
snapshot  = "assets/drafts/05-synopsis/text.md"
```

Change `parents` to change what a version is based on, `line` to move it to another line, and `official` to choose the official line. Names, colours and dates may be edited too. The snapshots never change, so no text can be lost.

Accolade checks the file every time it reads it. A version based on one that is not there, versions based on each other in a circle, a version based on a version of another document, a missing snapshot, two versions with one id, or versions sent out on two lines with none named official: each is shown with the line of the file. Nothing writes over the file until it is right again.

An Accolade of 0.24 or before does not know about documents beside the script: it shows their versions among the script's. It keeps them in `history.toml` as they are, and `drafts.json` leaves them out.

A script from before Versions keeps its drafts and issues. Accolade reads its old `drafts.json` as one line of versions, each based on the one before, with the issues as the sent-out versions on the official line. It writes `history.toml` the first time you keep a version. From then on `history.toml` is the one Accolade reads; `drafts.json` is written again from it each time, so an older Accolade (0.19) still finds every draft and issue.

## Taking a version back

- **Undo** right after recording a screenplay's version, or issuing one, takes it back in one step, with what it wrote into the script. **Redo** records it again.
- A version that may have gone out is never deleted. Accolade only knows it has *not* gone out when it was made in this session and nothing was exported, printed, saved in another format, or shared since. If it may have gone out, Undo takes its text back but keeps the version, **marked withdrawn**, with its colour.
- **Withdraw…** (the Versions view, or Production > Withdraw Last Issue…) works on the newest sent-out version only. If it is known not to have gone out, it is taken back as Undo does. Otherwise it is marked withdrawn: it keeps its text and its colour, and its changes are marked again with the next set.

## Where versions are kept

In an .accolade (or another bundle) the versions live inside the file. For a plain .fountain or .md, Accolade keeps them in its data folder for that file, and they follow a rename or Save As. See [File Formats](formats.md#bundles).
