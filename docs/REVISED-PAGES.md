# Revised pages over a version

Status: built in Accolade 0.25 / Lexington 1.77 (steps 1–3); step 4, tuning on real sets, is open. Joop: best effort, real samples over copying others. Builds on the production model
(PRODUCTION.md) and Import as Version (0.24).

## The case

In production, nobody resends the whole script. A revision goes out as **revised pages**: only the pages that
changed, with the set's name and date in the header, a mark in the right margin by each changed line,
A-pages (12A) where a page overflowed, and OMITTED pages where text was cut. The receiver slots them into
their binder. Accolade prints such PDFs itself: Production > Revised Pages PDF…, Lexington's
`Revisions.PagesOnly`.

Accolade 0.24 refuses such a PDF when it comes in: a coloured PDF with fewer than half the scenes of the
version it is based on gives "looks like revised pages only". This design slots the pages into the version
they revise, as a binder does. The result is an ordinary received version: full text, comparable and
mergeable.

## Decisions

1. **Content first, page numbers second.** A revised page is mostly unchanged text with a few marked lines.
   It is placed by **aligning its text with the base version** (scriptdiff, the diff Compare and Merge use).
   It is not placed by trusting that our pagination of the base matches theirs, which it rarely will: other
   fonts, margins, software.
   - **The printed page label:** decides only order and ties, and places a page with no text in common with
     the base (all new) between its neighbours.
   - **No labels at all:** the pages' order in the file is used. Labels are a help, never a requirement, so
     no coloured PDF ends at a refusal.
2. **A page replaces a span, not a page.** Each revised page maps to a span of base rows, from the first base
   row its text aligns to, to the last. The spans of consecutive revised pages (12, 12A, 13) meet, so text cut
   between them goes with them.
3. **The seams are checked.** A span's edges must sit where the base's text continues an unchanged page
   before and after it. A seam that doesn't fit is flagged, never silently guessed.
4. **Deletions show in two ways, and both delete.** A page saying only OMITTED removes the base span between
   the revised pages around it. So does a **range label** ("3A-4", "12-13"): Lexington's own writer prints
   one instead of an OMITTED page when a locked page's text is gone entirely. A heading marked OMITTED stays
   as the omitted heading.
5. **Marks become the version's marks** (history.toml `marks`, as 0.24 writes for whole revised PDFs), and a
   sender's unmarked change is never lost. Where a set marks its changes and an element differs from the
   base without a mark:
   - **the same text read another way** (equal once both are read alike: a heading's words in any order, as
     a format's heading slots print them; case, wrapping, punctuation, CONT'D, scene numbers) keeps the
     base's text;
   - **a real difference** takes the page's text, and the review flags the element "changed but not marked",
     with its words' difference, and **Keep the Version's** keeps the base's text with one click.
   A set that marks nothing takes the pages' text as it is.
6. **The base is chosen by likeness, over the pages' spans only**, because a handful of pages is always
   unlike a whole script. The dialog lets you pick another base.
7. **Several sets at once** (Blue pages, then Pink pages) apply in revision order, each on the previous
   result, and each is a version of its own.
8. **Confidence decides what is asked.** A page that aligns well and has good seams goes in. A page with weak
   alignment or a flagged seam is listed in the dialog, with the span it would replace shown, to accept,
   move to the next or previous possible span, or skip.

## Where the pieces live

- **Lexington** (`pdfin`) keeps each printed page's facts, which it reads today and then drops. Each page
  has:
  - its printed label ("12", "12A", "12-13"), taken from the page number pdfin removes from the text, or from
    the revision header's line, where Lexington prints it ("Blue Revision – 15/12/26 12A.");
  - its set and date, from the header (`ReadRevisions` already returns the sets);
  - whether it is an OMITTED page;
  - its rows (a range in the result);
  - its marked rows (pdfin's star reading).

  New: a `ReadPages` beside `ReadRevisions` returns them. The script's text stays as it is now.
- **Accolade** (Lexington's `overlay`, beside its `scriptdiff`):
  - `Overlay(base, pages) (text, Report)` aligns, builds the spans, checks the seams and splices. pdfin joins a
    paragraph across a page break even where the two pages were not neighbours in the script (12, then 30);
    ReadPages reports such shared rows, and Overlay splits them first, then joins a speech a seam cuts as it
    stood in the base.
  - The Report lists each page's span, its confidence (the share of its rows aligned) and its seam checks.
  - It lives in Accolade because scriptdiff does. If Lexington later gets scriptdiff, Overlay can move with
    it, along with an `-overlay` command-line option.

## Accolade: the flow

- **The question:** Import as Version, given a coloured PDF that holds few scenes, asks "These look like
  revised pages (12, 12A, 30–31, Blue, 1 December). Put them over 'Production Draft'?"
  - **Put Them Over…** opens the review below.
  - **Keep as They Are** keeps the pages alone as a version, for reference.
- **Put Them Over…** shows the Report: each page with its span lit up in the base, flagged pages first.
  **Apply** makes the received version on the sender's line, with the marks.
- **Other ways in:** Merge Changes… with a PDF, and opening or dropping a file, take the same route.
- **Flexible or Rigid:** no difference; it's the same model.

## Tests

- **Synthetic:**
  - print a script with Accolade, locked;
  - change it and print Revised Pages PDF;
  - overlay the pages on the White: the result must be the changed script, with the marks on the changed
    lines.
  - Variants: an A-page, an OMITTED page, a speech split over a seam, an all-new page, and pages without
    labels.
- **Real:** any revision sets of revised pages in the screenplay test set (private, never committed).
- **Never a wrong splice:** pages with no alignment, or with labels out of order, give a flagged page.

## Steps

1. **Groundwork (Lexington):** `ReadPages`, with nothing using it yet; the corpus output stays identical. Done.
2. **Overlay and Report** in Accolade, with the synthetic tests. Done (0.25).
3. **The dialog** (strings in all languages, help, findability routes). Done (0.25).
4. **Real revision sets,** and tuning the confidence thresholds on them. Real sets found so far (copyrighted,
   kept out of the repo): John August's pages-only issues of Charlie and the Chocolate Factory (Blue, Pink;
   born-digital Final Draft, read right by `ReadPages`) and Sliders TV issues from 1997–98 (mostly scans, with
   "(X)" marks, OMITTED scenes and A-pages, one five-issue chain). What they showed for this step:
   - a title page can give a set's date on its own line with a weekday ("3rd White Revisions / Tuesday, June
     15th, 2021"), and the title page and the headers can disagree on a date (the list keeps the title's,
     each page its header's);
   - combined labels ("21 and 21A", "33-35.") and scene ranges split over lines ("13 / THRU / 15 OMITTED");
   - collated scripts whose headers name only the latest set, and a "Revision History" table after the title
     page that is not read as sets yet;
   - none of the pages-only sets has a page saying only OMITTED: omissions come as OMITTED scenes on
     ordinary pages.

## What steps 2 and 3 found

- **The base's own pages are needed** for what the pages' text cannot say: what an OMITTED page or a range
  label takes out when the next page is not in the PDF, and where a page whose top is new text starts.
  Overlay takes them as `Breaks` (the base's lock, else its layout now) and uses them only where they agree
  with the pages' text (a page that starts or ends with an element as it is must start or end on one); a
  lock is trusted unless the text disagrees. Without them those seams and cuts are flagged.
- **Unmarked differences:** see decision 5 (Lexington's overlay's FormatSame tells the reading's from a real
  change).
- **Neighbouring pages meet:** 12 then 12A or 13 (by their labels, and the base's pages where known) replace
  everything between their texts; an element pdfin joined over them is taken once, with both pages' marks.
- **Thresholds** (Lexington's overlay/place.go): a page is placed by its text when its anchors weigh 0.9 (a
  unique element of six words or more weighs 1); it is flagged under half its elements found, unless the
  base's pages confirm both edges (a page of mostly new text). Measured on the synthetic sets: pages with a
  few changes 0.6–1.0 found, A-pages and pages of mostly new text 0.25–0.6, other scripts' pages placed
  nowhere. Step 4 tunes them on real sets.
- **A paragraph over two neighbouring pages that pdfin read as two** (another layout, no CONT'D) is joined
  again when the first begins a base element and the second ends it.
- **Apply** takes every page not skipped, flagged ones as placed; a page with no place is left out.
- Lexington: revised pages whose first page is an A-page of new text alone were read as a title page
  (fixed in Lexington 1.77: a page whose header carries a page number is never one).

## Out of scope

- Repairing a base other than the one the pages were made against: the seams flag it, and Compare shows it.
- Tuning for scanned (OCR) revised pages.
