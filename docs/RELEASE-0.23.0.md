# Accolade 0.23.0

## Import notes: what a PDF import was unsure of, for you to decide

A PDF has no script in it, only printed text, and Lexington has to guess where some things are. Until now it chose quietly. Now, when you open or import a PDF, every reading it was unsure of becomes a note on its line, with the other reading offered:

- In the editor such a note is a chip in the warning colour, such as "⚑ or FUHRMANN?", with its reason when you hover over it. Tap it or right-click it to **Take** the other reading, **Keep** the one you have, or open all the import notes.
- **The Import Notes pane** (View > Panes > More, Edit > Review Import Notes, the Fix-Up tab, or the notice row right after the import) lists them in groups, such as one name spelled two ways, or the parentheticals in dual dialogue. Each note shows its line, a button per reading and Keep.
- **Take Group…** opens a preview of the whole group, with a box per note and the lines lit up in the script. Only the ticked notes are taken, in one Undo step.
- **…and All Like It** turns one choice into a correction for every line like it, whether it has a note or not: a name's spelling on every cue of that name, a proper noun everywhere, a parenthetical's case. The preview shows the rule in plain words and every line it changes, each with a box. With every line ticked, the rule is kept in the script's Fix-Up block, so it applies again after a re-import. With some lines left out, only the ticked changes are made and no rule is kept, so it can never later change a line you left alone.
- A note whose line has changed since the import cannot be taken by accident; the status bar says so.
- Taking or keeping is an ordinary edit: after an issue, revision marks show it like anything you typed.
- Import notes are not listed as your own notes in the Notes pane, and a note on a character's line no longer makes a new character in the Characters pane.

On the command line: `lexington -importnotes` writes the notes, `-doubts list` lists them by group, and `-doubts 3,7:2` takes the ones you name.

## Page counts are the PDF's

The page count used to be an estimate, and a script with a lot of dual dialogue came out about a quarter longer than its PDF. Now Accolade lays the script out exactly as Preview and Export do, with your paper, page breaks, locked pages and dual dialogue settings, and counts that:

- the status bar and the Production pane show the real count. While you type, the last count shows with "~" and the growth since; the exact count follows a moment after you stop.
- Statistics waits for the count ("Laying the pages out…").
- The table read and the OTIO export time each scene by the rows it really prints.

In the browser version the exact count is made only when you ask for it (Statistics, the OTIO export).

## Dual dialogue over a page break: what comes back after (CONT'D)

When dual dialogue is broken over a page, the next page starts with NAME (CONT'D). **Page Setup** (and the Page tab, under Translations > More) now lets you choose what comes back with it:

- **the name only**, the strict standard;
- **the name and the labels over the columns**, such as "(English)" (the default, as before);
- **also the opening parentheticals** both sides had, such as "(voiceover)".

Export, Print, Preview and the page count all follow the choice.

## Revision marks ignore notes

Notes never print, so adding, editing or removing a note after an issue no longer marks the line as revised or opens a new revision set. Changing the text beside a note still does.

## Smaller changes

- The Fix-Up block at the end of a script is no longer read as script text, so its lines are not marked revised and its notes are not listed.

## Lexington 1.75

The import notes, exact counts and the DualContd setting above come from Lexington 1.75, which also brings:

- **PDFs on A4 or A5 read as well as Letter ones.** Dual dialogue on smaller paper was often missed.
- **Better PDF reading:** small capitals are kept as typed; headings and names too long for one line are joined back; a paragraph cut by a page break is joined where its sentence clearly goes on; dual dialogue broken over pages reads back as one; a script of talk only no longer has its names read as action; a first page of dialogue is no longer taken for a title page; a revision mark beside a name is not taken for a second speaker.
- **Better printing of dual dialogue:** dual dialogue taller than a page starts where it stands when its start fits, both (MORE)s stand on one line, and a column that printed nothing gets no (MORE) or (CONT'D).
- **Lines joined on one row** (a speech on its name's line, a transition at the end of an action) break over pages properly.
- **Fountain saved reads back as itself**, including cues, headings and transitions that start with a special mark; a stray `/*` no longer hides the rest of the script.
- **Pages are laid out about three times faster.**
- **Corrections can match exact text or a whole word**, which is what …and All Like It uses.
