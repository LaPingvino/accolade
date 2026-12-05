# Production

When a script goes into production, its scene numbers must stop moving, and the scenes must be broken down and scheduled. Accolade does this in the Production menu and the Production pane, on the same Fountain file.

Versions, what went out, revision colours and locked pages are on the **Versions** menu and tab, for everyone: see [Versions and Revisions](versions.md). This page is about what a production office does with the script.

The Production menu, the Production pane and the Production ribbon tab are there for every screenplay (not for Markdown documents), with nothing to switch on first, and so is tagging in the right-click menu. Production changes nothing in your text while you write: the tags and the shoot days are kept beside it, and every version can be compared and gone back to ([Versions and Revisions](versions.md)).

Accolade 0.14 to 0.23 had a Writer/Production switch (Working As, Start Production, Back to Writing) that put all of this away. It is gone. Your old choice set your versions style once: Production became Rigid, Writer became Flexible.

## The Production pane

View > Production opens a tab in the side panes (see [Help Contents](index.md), Side panes). It walks through the stages, one button each:

1. **Lock** — check the script, then lock the scene numbers and the pages, and issue the White draft.
2. **Revise** — the open revision: its colour, how many pages changed, which scenes.
3. **Break down** — tag what each scene needs.
4. **Schedule** — put the scenes on shoot days.

The pane opens at the stage the script is in. A "Day pack" stage is shown as coming: it is not there yet.

### The check before the lock

Before anything is locked, the Lock stage lists what to look at, each row going to its line when tapped:

- a heading without INT./EXT. or a time of day;
- scene numbers that are doubled, missing or left inside a heading;
- a `/*` or `[[` that is not closed;
- a cue spelled two ways, or a name the adaptation learned as another name for a character;
- scenes over about three pages;
- no title page.

## Scene numbers

### Locking them

Production > Lock Scene Numbers numbers every scene heading (`#1#`, `#2#` …) and records the lock in the script's `/* Production` block:

```
/* Production
scene numbers: locked, 10A
*/
```

Once a version of the script has been recorded as sent out or issued ([Versions and Revisions](versions.md)), a scene you write between 10 and 11 gets 10A once you leave its heading and stop typing. Before the first issue, and in the Flexible style ([Two styles](versions.md#two-styles)), nothing is written into your text: a new scene stays bare, the PDF and FDX still show its 10A, and the next issue writes it into the heading. The next one after it is 10B; one between 10A and 10B is 10AA, one between 10 and 10A is 10aA. Preferences > Versions & Production can give new scenes A11 instead of 10A, for scripts locked from then on.

Numbers are labels. Accolade numbers only labels like 10, 10A or A11, and never changes any other (`#I-1-A#`, `#PROLOGUE#`).

### Unlocking

Undo right after locking takes the numbers away again. Later, Production > Unlock Scene Numbers… asks:

- **Remove the Numbers** takes out the numbers the lock wrote and keeps those you typed yourself. This is the default while nothing has been issued.
- **Keep the Numbers** ends the lock but leaves every number. This is the default once a draft has been issued: the numbers have gone out.

### Renumbering

Production > Renumber Scenes… numbers the scenes again, with a preview of old and new numbers before anything changes:

- **Preset:** "Clean 1…n (before anything went out)", "After an issue: keep sent scenes" (every number in an issued draft stays), or "Last used".
- **Scenes:** all, the selected ones, from one scene to another, or from the cursor on.
- **Numbers:** keep a list of numbers as they are (`5, 12A, 20-24`), or renumber only the listed ones.
- **A-scenes:** fold them into whole numbers, or keep the letters.
- **OMITTED:** drop them and close the gaps, keep them with their numbers, or keep them and print each run as one line ("12-14 OMITTED").

After an issue, the dialog warns that sides, schedules and pages that went out use the old numbers, and offers "Save a Version, Then Renumber". The breakdown, the schedule and locked pages follow the scenes to their new numbers. One undo step.

### Numbers in the headings

Some languages write the scene number in the heading itself: Chinese `场景12 厨房 日 内`, Hebrew `12. פנים. משרד – יום.`, Hindi in Devanagari `12. रसोई/दिन/अंदर`, Arabic, German, French, Italian, Russian. That number is the scene's number, the same one Fountain writes as `#12#`: locking, A-numbers, Renumber, the breakdown and the schedule all use it. A heading that has both keeps them equal.

Format › **Number Scenes in Headings** keeps those numbers in step with the scenes. With it on, a scene you insert (New Scene…), move (Move Up/Down, Move…, Swap…, dragging in the outline or the cards) or delete renumbers the scenes 1, 2, 3… in their new order, in the same undo step as the edit, and the status line says "Scenes renumbered (3 changed)". A heading you type is numbered once you leave it. In a locked script the numbers stay with their scenes, and a new scene gets 12A in its words.

It is on by default for languages whose headings have a number, unless the script's headings have none. Turning it off takes the numbers out of the headings (a locked script's move to `#12#`); turning it on puts them back. Each is one undo step, and the choice is kept in the script's `/* Production` block (`numbers in headings: on`). It works for English too, with `#12#`. When it is off, Renumber Scenes… numbers on demand.

### Omitting and restoring

In a locked script, a cut scene keeps its number. Production > Omit Scene, with the cursor in the scene, turns its heading into `.OMITTED #12#` and keeps the scene in a boneyard under it. Production > Restore Scene brings it back.

## Issues, revisions and locked pages

Production > Issue Draft…, Withdraw Last Issue…, Lock Pages, Unlock Pages… and Revised Pages PDF… work as before. They are explained, with the Rigid style's Issue Revision… and Lock Pages on the Versions tab, in [Versions and Revisions](versions.md#rigid-locked-pages-and-issued-revisions). Page Setup "CONTINUED where a scene breaks" prints (CONTINUED) and CONTINUED: where a scene goes over a page.

## Stages and the two versions

Each stage locks what came before and adds on top of it: the source (locked when you start adapting: [Adapting a Story](adapting.md#the-source-locked)), the **writer's draft** (locked by the White issue), and the **shooting script**, the writer's draft with production's layers: scene numbers, OMITTED scenes, the later issues, the breakdown and the schedule. The window's title says where the script is: **Source**, **Writing**, **Locked** (White issued, nothing changed since) or **Shooting** (a revision after it). A script without a source and with nothing issued shows none.

View > Stages… lists what is locked, oldest first, each with **Compare** (with the script now), and what can be done next.

One script exports both versions. File > Export Writer's Version… is the writer's draft as White locked it (before any issue, the script now), without scene numbers, OMITTED scenes, revision marks, locked pages or Accolade's data; the file's name ends in "- writer". File > Export Shooting Version… is the script now with all of it, as Export… always made. The Export dialog has the same choice (Version), and says what each one is.

## Breakdown

The breakdown tags what each scene needs: cast, props, vehicles, wardrobe and so on. The categories are Final Draft's (the same as Movie Magic's), with their colours; you can add your own. They are in the [Breakdown Categories](cheat-breakdown.md) cheat sheet.

- **Tag:** select words and choose Production > Tag Selection… (Ctrl+Shift+B), or right-click. Pick a category and an element, or type a new one.
- **Untag** takes the tags off the selected words, or the words at the cursor.
- **Show Tagged Words** colours and underlines the tagged words in the editor.

Production > Break Down… opens the pane's Break down stage: how much is done ("33% broken down · 2 scenes to go"), and for the cursor's scene its length in eighths of a page, its location, its cast (from the cues, numbered) and its elements by category. Next Scene goes to the next scene not done, and Mark Scene Done marks this one.

Tags are not written in the script. Each tag is found again by its words and its scene, so editing elsewhere, even in another program, does not move it. A tag whose words are gone is listed as lost, never dropped.

## Schedule

### The stripboard

Production > Stripboard shows the scenes as strips, in a tab beside the script's. While it is in front the ribbon has a Stripboard tab with its commands (in the Menus look, the Production menu has them). A strip's colour says interior or exterior, day or night (white, yellow, blue, green). It shows the scene's number, location, length in eighths and cast numbers.

- **Shoot days** each have a date, a call time and notes, and end with a bar like "End of Day 1 — 4 6/8 pages". Add Day makes one.
- **Moving strips:** drag them, or select one and use Move Up / Move Down (Alt+Up / Alt+Down) or Move To. Unschedule puts it back in the pool of unscheduled scenes. On a phone, drag a strip by its grip (≡) at its end; a long press shows what you can do with it.
- **Folding days:** the ▾ by a day's head folds it to one band, with its scenes and length; Fold Days folds them all.
- **Group by Location** and **Group by Cast** sort the strips once.
- **Undo** on the board takes back the last move.
- A scene changed in a revision since it was scheduled is flagged on its strip. Checked clears the flag.
- The Script tab returns to the editor; Close closes the board.

Production > Schedule… opens the pane's Schedule stage: how many scenes are on a day, and buttons for the board, the reports and the calendar.

### Calendar

Production > Export Shoot Days (.ics)… writes the dated shoot days as a calendar file, for any calendar app. Days without a date are left out.

## Reports

Production > Reports… makes, from the script as Export would print it:

- **Scenes**, **Locations**, **Characters** and **Cast** (numbered by size);
- **Breakdown sheets**, one per scene, and **Elements**, every tagged element;
- **One-liner**, the schedule day by day;
- **Day out of days**, which actor works which day, with the usual codes ([Day Out of Days Codes](cheat-dood.md)).

Each can be sorted, saved as CSV, saved as PDF or printed.

## Sides

File > Export… can print one character's sides: choose the character, then Full scenes, Cue lines or Lines only. The same dialog can print only the scenes with a tag or colour on their heading.

## Where it is all kept

- **In the script,** in the `/* Production` block: the scene number lock, the current revision, the page lock and the OMITTED print setting. Undo works on them like on any text, and they survive any other Fountain app.
- **In a bundle** (.accolade, .highland, .textbundle, .textpack): the versions (with `history.toml`, their relations), the breakdown and schedule, inside it under `assets/`.
- **For a plain .fountain:** the same files in a copy Accolade keeps in its data folder for that script, which follows a rename or Save As.
- **In a folder beside it:** when you save a bundle as a plain .fountain on the desktop, you can have them in `Name.production/` next to it, to take along or put in version control.

File > Save As… offers .accolade once a script has versions or a lock. More in [File Formats](formats.md#bundles).
