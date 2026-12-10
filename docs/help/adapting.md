# Adapting a Story

Accolade can keep a story beside the script you make from it: a novel, a short story, a play in prose. The source is a reference to stay on track and to move around in, not a list to work through: link any stretch of it to any part of the script, an act to the first third of the novel, a beat to a few paragraphs, a scene to a single sentence, and go from one to the other at whatever level you are working on. What no part of the script uses is simply not lit; nothing is counted and nothing is owed.

Everything Accolade writes for this is ordinary Fountain: a note in the script for each link, and a boneyard block at the end for what it learned. Other Fountain apps open the script and print it without them.

The commands are in the Adaptation menu, which is there for screenplays (not for Markdown documents).

## The source

The source is a story in Markdown. Its paragraphs, headings, quotes and list items are its passages; a link can name a few words of one, or a stretch over many.

### Choosing a source

Adaptation > Choose Source… takes a story as Markdown (.md, .markdown), plain text (.txt), Word (.docx, .doc), OpenDocument (.odt), RTF (.rtf), an e-book (.epub, .fb2) or a web page (.html). Accolade converts it to Markdown and keeps that copy for the script, so the script finds it again after a rename or Save As.

A story you have as PDF or another format: open it with File > Import as Markdown… (or Import with pandoc… on the desktop), save it as .md, then choose that.

A screenplay is a source too, when the script was made from it (a conversion to fix up): Choose Source… takes a Fountain file, a Final Draft file (.fdx) or a screenplay's PDF, and the Source pane then compares instead of adapting. See Fixing an Imported Script, "Against its source".

### Where the source is kept

Accolade looks for a script's source in this order and uses the first it finds. The pane names the one in use.

1. **In the script,** in a `/* Source` block at its end. Adaptation > Keep Source in the Script moves it in, and again to move it out. Off by default.
2. **In the bundle,** for a script saved as .accolade, .highland or another bundle: the source travels inside the file.
3. **Kept by Accolade,** the copy Choose Source… made, in Accolade's data folder (in the browser, its kept settings).
4. **Beside the script:** `story.md` next to `story.fountain`.

Adaptation > Save Source As… writes the source out as a file of its own (the browser downloads it).

### Starting from a story

With a story open as a Markdown document, File > Start a Screenplay from This Source (also a button in the toolbar) makes a new script for it:

- a title page that names the story (`Source: Based on …`);
- the story's chapters as sections, each linked to its whole chapter: `## Chapter 3 [[from: …]]`.

Then work from the top down. Rename the sections, merge three chapters into one act, split one in two, move them: each keeps its link, so it still knows its stretch of the story (an act merged from three chapters: select the three in the source and Link again, see below). Within an act, add beats and scenes and link each to the part of the act's block it adapts, as far down as you like.

A saved .md on the desktop stays the source itself, so you can go on writing the story. A script that has a source but nothing written yet gets the same offer in the source pane. Adaptation > Source Headings as Sections does the same in a script you have: the chapters it does not have yet, as linked sections, between its scenes where they link to the story (see below).

## The source pane

View > Source, or Adaptation > Source Pane, shows the source as a tab in the side panes (at the bottom at first, beside Notes if it is shown; right-click the tab to move it to the top). It is the story's text to read: scroll it, select in it with the mouse, a finger or Shift and the arrows, as in any text.

- **The cursor's part of the script lights its stretch.** With the cursor in a scene, the words it adapts are lit; on an act's heading, the act's whole block (with what its scenes adapt). A scene with a stretch of its own inside an act shows the act's block fainter around it, so you see where you are at both levels. The line at the top names the part and where its stretch is: "Act One ↗ Chapter 1 – Chapter 4 · 0–33%". The source scrolls there when the cursor comes to another part, unless the source's own cursor is in that stretch already.
- **The source's cursor shows where its words are used:** "Used in: Scene 4 · Act One", the deepest part first. Tap one to go there; it flashes. At rest, the source's cursor takes the script to the deepest part using its words, unless the script's cursor is in one of those parts already (so you can stay in a scene while you look around in its act's block). Selecting never moves the script: that is for linking.
- **A quiet mark beside each paragraph some part uses**, and after a paragraph where a part's stretch starts, its name ("← Scene 4"): tap it to go there. This is a map, not a checklist: what is unmarked is simply not used.
- **Link** links the selected words to the cursor's part of the script, **New Scene** starts a scene for them (see below).
- **Edit** opens the source as text in the pane; **Done** saves it where it is kept. If another program changes the source file, the pane reads it again.
- **What the source shows,** at the bottom, is how Accolade reads the selected words (or the paragraph the source's cursor is in): who says what, the scene heading it suggests, what a camera cannot see, the names in it.

Right-click (or press and hold) in the source for Link Selection Here, New Scene from Selection, the parts using the words, and Show the Cursor's Part Here. Enter goes to the script, as Go to the Script from the Source does.

On a narrow screen (a phone), the side panes go under the script as one row of tabs, and a toolbar button shows or hides the source.

## Linking at any level

Select the words in the source, put the cursor in the part of the script that adapts them, and choose **Link Selection Here** (the pane's Link, Ctrl+Alt+K, or the right-click menu). The selection can be a few words of a paragraph, a paragraph, or a rough block over several paragraphs or chapters. Where the cursor is decides whose link it is:

- **On a section's heading** (an act, a sequence, a chapter): on the heading's line, `# Act One [[from: …]]`. The section's link covers everything inside it.
- **On a beat or synopsis** (`= …`): at the end of its line, so the beat carries it when it moves, and a scene grown from it (New Scene on the beat) keeps it as its own.
- **In a scene**, or in a section before its first scene: at the cursor, as before (under a heading, after a line of dialogue, on an empty line).
- **With the cursor in a link**, that link is written anew for the selection: an act's block made larger or smaller.

A part can have several links (a scene adapting two places), and parts without one are normal: a scene invented for the script, an act not linked yet.

**New Scene from Selection** (the pane's New Scene, Ctrl+Alt+A) puts a new scene after the cursor's scene (in a section's lead or a beat: after the cursor's paragraph), with the heading the source suggests for the words (its words after INT. selected, to type over) and the link. One undo step.

**Show in the Source** (Ctrl+Alt+S) selects the cursor's part's stretch in the source pane; **Go to the Script from the Source** (Ctrl+Alt+O, or Enter in the source) goes from the source's cursor to the part using its words, the deepest first, the next one each time.

The Outline and the Cards show each part's stretch after its name: "↗ Chapter 2 – Chapter 4 · 10–35%", or the chapter and the first words for a stretch within one. Tap it on a card to go there and see it in the source.

## Links

A link is a Fountain note, in the browsers' Text Fragment form. For a stretch of whole paragraphs it holds as few of their words as find them and nothing else in the story: its first words, then after a comma (the range's comma) its last words. For part of a paragraph it holds the selection's own first and last words, just as a browser marks a text fragment. Often one or two of each are enough. A comma in the story's own words is written `%2C`, so it is not read as the range's.

```
# Act One [[from: #:~:text=Chapter 1,the door shut.]]

INT. KITCHEN - NIGHT

[[from: #:~:text=She opened,rain.]]
```

The editor draws a link as a small chip, **↗ source** (or **↗ 3 passages** for a link to several; **↗ 2 places** or **↗ source?** when it cannot find its words alone, see below). Point at it, or press and hold on a touch screen, to read its words as the story has them: "She opened the door … into the rain." Click it, or move the cursor into it, and the link's own text shows, to edit; it is a chip again when the cursor leaves.

Because a link holds words, not a line number, the story can change around it and the link still finds its words.

### Telling places apart

When the same words are in the story more than once, Accolade quotes more of them, or the words just before or after (`text=said Anna.-,Yes.`). If two places and their neighbours are exactly alike, the link cannot tell them apart and the status bar says so.

Links written before read as they are, whole paragraphs as ever; one is written again only when the source changes under it, as below. A link written by hand, or by another program, in the browsers' form is read as a browser reads it.

### When the source changes

Because links are short, a change to the story can break one: a new paragraph elsewhere with the same few words makes it fit two places, and editing the words it quotes loses it. So Accolade looks at every link again whenever the source changes: when you edit it in Accolade (as the cursor leaves the passage, at Done, or at Save), when its file changed and is read again, when you open a script whose source changed since it was last saved, and at Adaptation > Update Source Links. Accolade writes a link again by itself only when it is sure which passage it is: the passage is unchanged (the link is lengthened), or its words changed but it is the only passage left between two that did not and still shares a good part of its words (the link is re-anchored to its new words). That is one undo step, and the status bar says how many, for example "2 links lengthened".

A link to part of a paragraph is written again only while that paragraph's words are unchanged; otherwise it keeps finding its own words where they are.

When Accolade is not sure (several passages next to each other reworded, a passage moved and edited), it leaves the link as it is and its chip says **↗ check?**. Point at it to read which passage it seems to be now; press and hold it (or right-click) for **Move It There**, one undo step, or **Keep As It Is**.

Some links cannot be fixed. When two passages and the words around them are exactly alike, the chip says **↗ 2 places**; when the passage was taken out of the story, it says **↗ source?**. Point at the chip to read why. The Source pane says so too: the cursor's part's links under its name, and the parts with such links in the line about the whole script.

### Another version of the source

Choose a new version of the story with Adaptation > Choose Source… (a new draft, a heavily edited copy, a translation), and Accolade lines the whole old version up with the new one, passage by passage in order. Links whose passage it is sure of move at once, in one undo step; the rest get **↗ check?** as above. The status bar says, for example, "7 links moved, 3 to check, 1 not found".

### The source, locked

When you link the first passage, Accolade locks the source as you adapted it: a copy is kept in the drafts as **Source 1**, and the status bar says so. Editing the story after that does not touch the lock; the story as it is now is the next version in the making. Adaptation > Unlock Source takes the lock out again (Lock Source puts it back), and Adaptation > Lock Source locks a script that was linked before locks were kept.

When linked words differ from the locked source, the pane says how many links that is ("2 links' words changed since the script was linked"), and the cursor's part's own: check those against the story. Without a lock, the story as the pane first read it in this session is what it is measured from.

**Relink From Here** (in the Adaptation menu) asks first, then looks at the links again from the locked source to the story as it is now, and locks the story as it is now as the next source (Source 2). The notices go; the earlier lock stays in the drafts, to compare. View > Stages… lists the locks.

### Old links

Earlier versions of Accolade wrote the first words in quotes: `[[from: "She opened the door to the…"]]`. These are still read. Adaptation > Update Source Links rewrites every link it can find in the new form, in one undo step. Links it cannot place are left as they are.

### Linking up a script written without links

A script written before it had a source has no links. Accolade reads its scenes against the source, in order (the rarer words they share, and where the scenes around them are), and guesses where each comes from. A guess is never written into the script:

- A scene it is fairly sure of gets a faint **↗ link?** after its heading (just **↗?** where the line has no room). It is not text: the cursor passes it. Tap it (or Adaptation > Link Guess for This Scene…, Ctrl+Alt+G; in vim mode `gs`) for **Accept** (the link goes in, one undo step), **Adjust…** (the guess selected in the source pane, to select the right words and Link them) or **Not This** (not offered for that scene again). A scene it is not sure of, or one invented for the script, gets nothing.
- Adaptation > Link Up the Script… lists all the guesses at once, to check and write in one go (one undo step).

## Cuts from earlier versions

Earlier versions of Accolade worked through the source passage by passage, with Adapt…, Next Source Passage, Mark as Cut and a count of what was "still to do". That made the adaptation follow the book too closely, and is gone: nothing is owed to the source. Scripts that have `cut:` entries in their `/* Adaptation` block still open and read as before; the entries are kept as written and simply no longer matter. Delete them from the block if you like.

## Sections from the source

Adaptation > Source Headings as Sections writes the story's headings into the script as Fountain sections (`## Chapter 3`), at the same levels, each linked to its chapter, never in or before the title page:

- when scenes already link to the source, each heading goes before the first scene whose link falls in its chapter, so the chapters interleave with the scenes in the source's order;
- a heading already in the script stays where it is, and a missing one with no scene of its own goes before the next one placed;
- whatever is left goes after the script's text (before the notes and other blocks at its end): with no links at all, that is where they all go.

A heading is never written twice. One undo step.

## Suggestions while writing

With a source, Accolade offers the next piece of the story in the status bar as you write, as "Tab: …". Tab takes it, in one undo step; Tab again offers the next one; Esc puts it away for that line.

- **After a cue** (or on the empty line under it): that character's next line in the passage, with how they say it as a parenthetical.
- **Typing a cue:** the names of the passage's speakers first.
- **On an empty line:** the next piece not yet in the scene, a line of dialogue with its cue, or the narration as action.
- **Typing a scene heading:** INT. or EXT., the place and the time, as read from the passage.

The suggestions come from the passages the scene links to, else the words selected in the source. On a phone, a small "Tab" button before the hint does the same as Tab. Preferences > Writing > "Suggest from the source" turns them off.

Accolade reads the story with word lists for English, Dutch, Portuguese, Spanish, French, German and Esperanto. It is a heuristic reader, with no AI: it gets most lines right, and some speakers wrong. It needs no network.

## What Accolade learned

As you adapt, Accolade learns from what you do, quietly, as part of your own undo step:

- **A name:** you rename a cue Tab put in (TOM to THOMAS), so the story's name becomes another name for that character.
- **Not a name:** you throw away a cue Tab put in twice (Monday, Lord), so the word is no character.
- **A place:** you write your own heading for a linked scene, so that place gets your heading from then on.
- **A skipped link:** a guessed link you turned down (Not This) is not offered to that scene again.

It keeps them in the script's `/* Adaptation` block:

```
/* Adaptation
characters: ANNA = Anna, Annie, Miss Kovač
not characters: Monday, Lord
places: the house = INT. KOVAČ HOUSE
*/
```

Adaptation > What Accolade Learned… opens the list in the pane. Each lesson has a button that takes it away, and it is not learned again in that session. You can edit the block by hand too. While you edit the script together with others, only the one who wrote a heading or cue learns from it ([Writing Together](together.md#automatic-changes)).

See also: [Fountain Reference](fountain.md#source-links), [Markdown Syntax](cheat-markdown.md), [Accolade Blocks & Links](cheat-blocks.md).
