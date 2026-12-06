# Fixing an Imported Script

A script read from a PDF, a scan or another app's file comes out as well as Accolade can read it, but older and unusual layouts have their own ways: headings written "Scene 6 - int. day -", names in mixed case with the parenthetical on the same line, a typescript's double spacing, page numbers in the text. Instead of fixing them one at a time, fix every line of a kind at once.

## Fix Lines Like This

Put the cursor on one line of the kind and choose **Edit > Fix Lines Like This…** (also in the editor's right-click menu, the Adaptation menu, and on the ribbon under Edit > Fix-Up). Right after an import from a PDF or Final Draft, the ribbon has a **Fix-Up** tab in front, until the script is saved or you choose Done Fixing: Fix Lines Like This…, Apply the Script's Corrections Again…, the script's **Format** (a Final Draft file comes in its own layout, *From CSI.fdr*; its list has the nearest standard format one click away, and back), and for a PDF Read with OCR Again… and Check for Garbled Text, which says how many pages are scans and how many have text that looks garbled.

What the dialog works with is a **correction**: a rule that says which lines it matches and what it does to them. Nothing in it is guessed when it is applied; it is shown in plain words at the top ("On action, like “Scene <number> - <text>”: rewrite it as “<text> #<number>#”; write it in capitals; make it a scene heading.") and every part of it is a field you can change. The same corrections work on the command line (`lexington -fix …`, [Lexington](lexington.md)).

1. **Line like this** is the cursor's line. The dialog opens with the correction it suggests for every line like it: for "Scene 6 - int. day -" a scene heading made of its parts, for `12.` taking the page numbers out, for `THE WOMAN(very calmly)` the parenthetical split off the name.
2. **Change it to**: change the line here as you want it, by hand (write `EXT. YARD #4#` for "Scene 4 - ext. yard", or empty it to take it out; Enter starts a new line, for a name and its parenthetical). The correction that does just that is made below, its pattern the line's shape, so it does the same to every line like it. If no correction does exactly what you wrote, the nearest is there, to finish by hand.
3. **Lines it matches**:
   - **Elements**: the kinds of line it looks at (none ticked: any line of the script; never the title page, a boneyard or Accolade's blocks at the end).
   - **Pattern**: what the line's text is like, in plain words with parts: `Scene <number> - <text>`. It is matched against each whole line as it reads, without its emphasis and its marks (`!`, `.`, `@`, `>`), words in any case, any dash for a dash. Empty: any text. The count under it and the lines lit in the script follow as you type.
   - **Emphasis**: only lines with underlining, bold, italics or any emphasis in them.
4. **What it does**, in this order:
   - **Rewrite as**: the line's new text from the pattern's parts (`<text> #<number>#` makes "Scene 6 - int. day -" into `int. day #6#`), the dashes, colons and commas around a part taken off; `<line>` is the whole line.
   - **Remove emphasis**: the underlining, bold or italics (or all of it) taken off, the rest kept: `_CUT TO:_` becomes `CUT TO:`.
   - **Spaces**: runs of spaces made one (a justified typescript's).
   - **Split off**: a parenthetical at the line's end onto a line of its own (an extension, V.O. or CONT'D, stays with the name), or what follows its first colon (`BOB: Hello.`, the speech under the name).
   - **Case**: capitals, small letters, each word capitalised (a part split off keeps its own).
   - **Make it**: the element the line becomes. A character cue takes the lines under it as its speech, across a blank line when there are none right under it; a heading's scene word is written as Fountain reads it (EXT – STREET: EXT. STREET), with the point in front when it starts with none.
   - **Cue above it**: a speech without a name gets one (NARRATOR (V.O.)).
   - **Join**: the lines of its paragraph into one; the next paragraph across a blank line where it goes on in small letters (a sentence a page break cut), again while the line still matches; or words broken by hyphens ("sol- diers"), the script's own words saying how: a word it has whole elsewhere is joined, one whose second part it has as a word of its own keeps its hyphen (self-portrait).
   - **Take the lines out (page debris)**: page numbers, (MORE), a running title; one blank line is left where they stood. It goes with nothing else.
5. **Preview** lists each change, the lines as they are and what they become. Nothing changes until **Apply**, and one Undo takes all of it back.

The parts a pattern can have: `<number>` (12, 12A), `<int/ext>` (INT, EXT, INT./EXT., I/E), `<CAPITALS>` (words in capitals), `<NAME>` (a name in capitals, one to four words), `<Name>` (one to four capitalised words, Mrs. Schultz), `<unfinished>` (text that does not end a sentence), `<spaces>` (two spaces or more) and `<text>` (anything). In Rewrite As, a part is written as in the pattern, a second `<text>` as `<text 2>`.

Under **Pattern parts, regular expression** a regular expression can be written by hand; it is used instead of the pattern (its groups go in Rewrite As as `<1>`, `<2>`, or by their names). One that does not read says so and changes nothing.

### Underlining that is the format's

A Final Draft file keeps its template's look: when its template underlines every scene heading or transition, that underlining is the script's **format** (*From CSI.fdr*), not its text, and no correction can take it off. Fix Lines says so when a correction is to remove emphasis the format prints: change the format under **Page > Script Format**, or choose the standard format nearest to it there. Underlining in the text itself (`_CUT TO:_`, as older imports and other apps write it) is what Remove Emphasis takes off.

### What was on one line keeps its look

A parenthetical taken off the name's line (`BOB (quietly)`), or a speech off `BOB: Hello.`, is what some formats print on one line again: a format's **Join** (the French continuité puts the parenthetical on the name's line). Such a correction takes apart what the page showed, for Fountain's sake, so Fix Lines offers, ticked under the preview, to keep the page as it was: **Keep the page as it was** makes the script's format with that element on the line before it the script's own (*Screenplay, parentheticals on the line before*, a format of its own as a Final Draft file's is), and Apply switches to it. Untick it to keep the format as it is; a format that prints them so already is said to, and nothing is offered.

## The corrections there are

Under the editor, **Corrections** lists every correction there is; tap one to put it in the editor, see what it does to this script, change it and apply it.

- **This script's**: the corrections applied with **Keep it with the script** ticked (as it starts). Edited and applied again, one stays in its place. **Remove** takes one out; **Apply Them All Again…** runs them all in order, after a count of what each changes, in one undo step.
- **My Corrections**: your own, for every script, kept in your lexington.toml (`[Corrections.page-numbers]`), so `lexington -fix page-numbers` uses them too. **Copy to My Corrections…** keeps the correction in the editor there, under a name you give; **Remove** takes one out again (scripts that keep a copy keep it).
- **Ready-made**: Lexington's own: Split glued cues, Parentheticals off the cue's line, Split NAME: speech, Join across blank lines, Join words broken by hyphens, Collapse runs of spaces, Remove emphasis, Remove underlining, Drop page numbers, Drop (MORE) and (CONT'D), Scene headings in capitals. One of your own of the same name takes its place.

## Against its source

When the script was converted from another (a PDF read by an older tool, a Fountain made elsewhere), make the original its source: **Adaptation > Choose Source…** and pick the Fountain, Final Draft or PDF file. Accolade sees it is a screenplay (scene headings, cues and speeches) and the Source pane compares it with the script instead of showing passages to adapt:

- The first line sums it up: how many scenes match the source, how many differ, how many it has that the script lost ("missing"), and how many only the script has.
- The pane follows the cursor: the scene you are in lists what the source has otherwise, the words that differ marked. **Take the Source's** writes the source's form there (one Undo takes it back; the script's notes, links and a locked scene number stay); **Keep Mine** leaves it as it is and stops showing it while the window is open. **Take All in This Scene** takes every difference of the scene at once.
- **Next** and **◀** in the pane (Adaptation > Next and Previous Difference from the Source, Ctrl+Alt+J and Shift+Ctrl+Alt+J) go to the scenes that differ, round from the end.

What the source's pages leave in its text is not counted: page numbers, (MORE), CONTINUED, a cue's (CONT'D), a word broken over a line. The same in the script is a difference, to fix. A speech wrapped over lines, capitals against small letters, the scenes' numbers and Fountain's forcing marks are no difference. Nothing is written until you take it.

## The corrections stay with the script

The script keeps its corrections in its `/* Fix-Up */` block at its end, in Lexington's words:

```
/* Fix-Up
[Corrections.1]
Pattern = "Scene <number> - <text>"
Result = "<text> #<number>#"
Case = "upper"
Element = "scene"

[Corrections.2]
On = ["action"]
Pattern = "<number>."
Drop = true
*/
```

A block of the rules older versions kept, one a line (`heading: Scene <number> - <text> → <text> #<number>#`), is read as the corrections that do the same, and written in the new way the next time one is kept. When you import the same file again (File > Open of the PDF, with this script in the window), the new import keeps the corrections and Accolade asks whether to apply them; it never applies them by itself. `lexington -fix script` applies them on the command line. Export Clean Fountain leaves the block out, as Accolade's other blocks.

## Readings in doubt: Import Notes

Where the PDF does not show which of two readings the script had, the import picks one and says so in a note on the line, an **import note**: a word in small capitals read as `jews` that may be `Jews`, a name used twice a letter off one used often (`FURHMANN` for `FUHRMANN`), `ANNA AND BEN` over two columns of dual dialogue that may be two speakers, a parenthetical read as typed where the script writes them in capitals. In the editor each is a chip in the warning colour after its reading, `⚑ or FUHRMANN?`; hover over it for why, tap it (or right-click it) to **Take** an alternative, **Keep** the reading, or see them all.

Right after the import a line above the status bar says how many there are, with **Review Import Notes**; it is also in the **Edit** menu, on the **Fix-Up** tab, on the **Revision** tab (All at Once > Import Notes), in the palette (type *import notes* or *doubts*) and among the side panes (View > Import Notes). The **Revision** tab steps through them with the to-dos and the rest: **Next** (F8) goes to the next note's reading, **Take** offers its alternatives and **Keep** keeps the reading; **Show > Import** leaves them out of the stepping ([Going through it](structure.md#going-through-it-the-revision-tab)). The **Import Notes** pane lists them by group, like ones together ("Parenthetical case — dual columns (110)", "Name variant — FURHMANN (2)"): each note with its kind and line, the line as it reads, the reading and a button for each alternative, and **Keep**. Tap a note to see it in the script; tap a group's head to fold it.

Taking an alternative writes it in the reading's place and takes the note out; Keep takes the note out and leaves the reading. Each is one edit, as if typed: one Undo takes it back, and after an issue the revision marks show the changed line in the open set's colour. **Take Group…** on a group's head opens a preview of the group's notes, each with a box ticked to take it (and its alternative to choose, where it has more than one): untick the ones to leave, and **Take** changes the ticked ones only, in one undo step; the others keep their lines and their notes. A group is never taken without that preview. Where a choice holds for every line like it — a name variant's spelling, a word's capital, a parenthetical as written — **…and All Like It** (beside the alternative in the pane, in the chip's menu as *Take “…” and All Like It…*, and in a group's preview) makes it a correction: it shows the rule in plain words ("On character cues, reading exactly “FURHMANN”: rewrite it as “FUHRMANN”"; "On every line, with the word “jews”: write the word as “Jews”") and every line it changes, noted or not, each with its box. **Take** makes the ticked changes in one undo step; the import notes they settle go with them, the unticked lines keep theirs. With every line ticked, the rule is kept in the script's Fix-Up block too, so it applies again after a re-import (listed with the others under Corrections, above); with some left out, only these changes are made and the rule is not kept, so that it never changes later a line you left out. A note whose line was changed by hand since cannot be taken: its reading is no longer where the note says (the preview shows it unticked), and the status says so.

Import notes come from the script itself too, where a check finds a place to look at again: **Check Each Place**, the third answer when a script relied on Lexington's old, looser reading ([Fountain](fountain.md)), notes each line the two readings make something else of (Take reads it as before, Keep as the spec does); **Find Notes Meant Printed** (Revision > All at Once's More, the Fix-Up tab, the palette: *sfx*, *sound cue*) notes each Fountain note that reads as a sound or music cue, `[[SFX: a door slams]]`, which no output prints (Take prints it, Keep leaves it a note; a note found before is not noted twice). A PDF's printed double brackets, which used to vanish as notes, stay printed text, an import note offering the note instead (*Printed double brackets*); the pane and the chips say which reading prints, `[[SFX: a door slams]] (printed)` or `(a note)`.

The notes are plain Fountain notes: other apps keep them, they never print, Export Clean Fountain leaves them out with the other notes, and on the command line Lexington's `-doubts` lists and takes them (`lexington -doubts list -i script.fountain`, [Lexington](lexington.md)).

## What the PDF import does by itself

Some of this is read on import already, where it is sure: headings numbered "Scene 12 - …" (the number kept as the scene number) or with the number on the line above; a name with a blank line before its speech, a short speech centred under it, a parenthetical under the name wherever it stands; a name at its speech's indent, or glued to its parenthetical; a scan's stray marks between the lines, which no longer make every line a paragraph of its own; a word broken at a line's end, joined where the script has the whole word elsewhere. Where it is not sure, the line is left as it was printed, for the fixer.

A scan that came with a text layer of its own (made by the scanner's OCR) is read from that layer. If that text looks garbled — stray marks at the lines' ends, words of one line at two heights — Accolade asks first whether to read the scanned pages with OCR instead (Read with OCR), or to keep the text as it is (Keep the Text); it never does so on its own. Either way, what is left is what the fixer is for.
