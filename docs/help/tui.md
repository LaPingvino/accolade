# Accolade in a Terminal

`accolade --tui film.fountain` opens the script in the terminal, over SSH too: an in-between from Lexington's command line to the full window. It reads and writes the same files as the window — a `.fountain`, a `.md`, an `.accolade` bundle with its versions, and the other programs' files it imports — so you can go from one to the other at any time. Everything is plain text in one column: the cursor is where you write, the line under the text says what happened, and nothing is shown by a picture alone, so a screen reader reads it as it reads any terminal.

`accolade --tui` alone starts a new screenplay; `:w name.fountain` (or `name.accolade`) gives it a file. `accolade --help` lists the ways in.

Plain `accolade film.fountain` starts here too when there is no display to open the window on — over SSH, on a console — and it was started in a terminal; the line under the text says so once. A display that is set but refuses (X forwarding off) does the same. `accolade --gui` always opens the window; started from a desktop launcher, a file manager or a pipe, Accolade never starts in the terminal.

## The screen

- **The top row:** the file's name, `[+]` while it has changes not saved.
- **The text:** laid out as the window lays it out — the script format's columns (cues and dialogue indented), scene headings in bold and colour, cues bold, parentheticals, transitions and notes quieter. A Markdown document is a column of prose, its emphasis shown.
- **The side pane:** on a terminal wide enough, a list beside the script (below).
- **The info row:** the keys' mode (`-- NORMAL --` with vim or helix keys), the cursor's element (Scene Heading, Character, Dialogue …) and its line and column; while the script is shared, how many others are here and who, each with the line they are on.
- **The keys row:** the few keys that matter where you are — writing, the side pane, a list, the menu or the ribbon, a question, a part open alone — each key then what it does, as many as fit. Preferences > Show the keys row turns it off; **F1** lists them all.
- **The bottom line:** what happened (saved, found, a version kept), and where a command asks for something — the command line, a name, a search — what you type.

## Keys

The editor keys are the window's, as Preferences > Look & Keys > Editor keys sets them (`:editor-keys Vim` changes them here too): **Standard**, **Vim** or **Helix**, the same keys doing the same as in the window ([Vim and Helix Modes](vim.md)). Tab and Enter write a screenplay as in the window: Tab on an empty line starts a character cue, Enter goes to the dialogue ([Coming from Final Draft](final-draft.md)).

- **:** (Escape with the standard keys) — the command line: every command, Accolade's own and vim's, completed with Tab — a command's options too (`:editor-keys` completes `standard`, `vim`, `helix`; `:omit`, `:move` and `:swap` the scenes; `:tag` the categories) — Up and Down for the ones given before. Every command and its options are listed to read in [Ex Commands](ex.md), no Tab needed. `:w` saves, `:q` closes, `:wq` both; `:e file` opens another; `:scene 12` goes to a scene; `:help` and a command or page explain it.
- **F10** (or **F9**) — the menu bar (with the Ribbon look, **F10** is the ribbon and **F9** the menu bar): the window's menus, made from the same list of commands. Left and Right go from menu to menu, Up and Down through its commands, a letter to the next one starting with it, Enter gives it, Escape closes. The bottom line says which is chosen.
- **The ribbon** — with the Ribbon look (chosen in the window or here: View > Ribbon, Preferences > Look), **F10** opens the window's ribbon over the top of the screen: its tabs in a row, then Commands and Menus; under them the chosen tab's groups, `Group: Button · Button ⋯`, with the ribbon's short labels. Left and Right go along the row, Down from the tabs to the buttons, Up and Down between rows of buttons and back to the tabs, Tab to the next group, Enter (or Space) gives the button, Escape goes back to the tabs and then closes it; **F9** goes to the menu bar. The window's key tips work too: the letter underlined in a tab shows its buttons, the letter underlined in a button gives it (a tip without its letter in the label shows after it in brackets). ⋯ lists a group's other commands; ↗ marks a button of the window's, which says where it is when given. The bottom line says the tab, or the group and the button's full name, its key and its key tip.
- **F1** — the keys of where you are (writing, the side pane, a list), then this page. **F8** and **Shift+F8** — the next and previous open item: to-dos, notes, cuts, beats without a scene, revision notes, import notes and, after choosing a version, the differences from it, each said on the bottom line, as the Revision tab's Next and Previous.
- **Ctrl** keys — the window's shortcuts of the commands that work here: Ctrl+S saves, Ctrl+F finds, Ctrl+B bold … ; Ctrl+Z, Ctrl+Y, Ctrl+A and Ctrl+X, Ctrl+C, Ctrl+V (the terminal's own clipboard). **Ctrl+Q** closes (asking if there are changes).

## Lists

Some commands show a list over the text (on a wide terminal, the side pane's beside it): Up and Down choose, Enter acts on the row, Escape closes.

- **Outline** (View > Outline, `:outline`): the sections and scenes, numbered; Enter goes there.
- **Notes** (View > Notes): to-dos, notes, cuts, beats and revision notes; Enter goes there.
- **Import Notes** (View > Import Notes): the readings a PDF import was in doubt about; Enter goes there, **1** to **9** take that alternative, **k** keeps the reading. At the cursor, Take Alternative and Keep Reading do the same for one.
- **Versions** (Versions > Versions…): newest first. **Enter** compares one with the script now as a word diff, by scene: each change said in a phrase, then its words, what was cut in `[- -]`, what was added in `{+ +}`. **d** makes F8 step through its differences in the script; **s** saves a new version (Save Version…, `:draft name`). **Import as Version…**, **Add a Document…**, **Edit Relations File…** (`history.toml` line by line, checked before saving) and **Merge Changes…** (including PDFs and revised-page overlays) run here too.
- **Adaptation (the source beside the script):** in the source list, **v** (or Shift with ↑↓) selects passages word for word, **k** links the selection to the cursor's part, **a** makes a new scene of it, **s** shows the cursor's part in the source, **o** / Enter goes to the script, **O** opens it alone, **g** guesses a scene's link, **L** runs Link Up the Script…, **h** turns source headings into sections, **l** lists what Accolade learned. Choose Source…, Save Source As…, Keep Source in the Script, Update Source Links, Lock/Unlock Source, Relink From Here and Start a Screenplay from This Source all run here.
- **Production & Beats:** **Break Down…** and **Schedule…** list the Production pane's stages (Enter goes, **x** does a row's own action, **n**/**d**/**t** step, mark done, tag; **a** adds a shoot day); **Show Tagged Words** underlines tagged words in their category's colour; the Stripboard tab's commands run from the menu on the board's cursor (**f** folds days). **Where the Beats Land** and **Next/Previous Off** lay the pages out on demand and step to sections outside their usual range.
- **Help pages** and **Cheat Sheets**: to read; Enter on a line with a link follows it.

## The side pane

A screenplay is about 60 columns wide; a terminal is often twice that. When the terminal is wide enough for the script at its format's columns, a rule and a pane of at least 32 columns (94 columns for a US screenplay), the lists show beside the script instead of over it: the **outline** and the **cards**, the **notes** and the **import notes**, the Revision tab's **open items**, the **characters**, the **versions** and **Compare**, and the **source** the script adapts. They are the same lists as full screen, and do the same.

- **Opening one:** its command (View > Outline, View > Notes, Versions > Versions…, View > Source Pane …) or `:side outline` (`cards`, `notes`, `import-notes`, `revision`, `characters`, `versions`, `compare`, `source`). On a narrower terminal they open full screen, as before.
- **It follows the cursor:** the scene the cursor is in is marked `▸` in the outline and the cards, the item at the cursor among the open items and notes, the character whose cue it is. The source marks the passages the cursor's part adapts (the part around it's, if it has none of its own) and says under its title where they are, as the window's Source pane lights them.
- **F6** gives the pane the keyboard and back (`:side` too); **Escape** goes back to the script. With the keyboard, Up and Down choose, and the bottom line says the row. **Enter** does what it does full screen: goes to the scene, the item or the part that adapts a passage (and back to the script), compares a version, lists a character's commands (in the pane: Escape goes back to the characters). The open items take **d** Done, **r** Restore, **x** Dismiss, **k** Keep, **e** Edit, **t** Take Theirs, **m** Keep Mine.
- **q** in the pane, `:side off` or View > Side Panes close it. The pane open is remembered for the next time.

Typing is never slowed by it: the pane's list is made again once you pause.

## Opening, importing and exporting

`accolade --tui film.celtx` (or `:e`) opens everything the window opens, through the same code: a Final Draft file (FDX, or 5–7's FDR) with its revisions, locked pages and breakdown tags; a Celtx project with its breakdown, in its kind's format; Fade In, Trelby, KIT Scenarist and the other programs Lexington reads; an outline (OPML); a PDF, as a screenplay or, a novel's, as Markdown — its scanned pages read with OCR in the language the file name or the preferences give, the pages read so far said on the line under the text. An import is a new script not saved yet: `:w` offers its name as a `.fountain`, and its revisions and tags go with it into the file. File > Import as Markdown…, Import with pandoc…, Import PDF as Screenplay… and as Markdown… take the file's path typed on the bottom line; Open Sample lists the samples.

`:export pdf` (or fdx, html, docx, opml, treatment-pdf …; Tab lists them, and `:export` alone shows them as a list) writes the export beside the script with the page setup's settings, as the window's Export writes it, and says where; `:export pdf ~/out/film.pdf` writes it there. A Markdown document exports the same way (`:export html`, `:export-as-pdf`). Export as PDF, Outline, Treatment, Writer's and Shooting Version and Clean Fountain (what was chosen last taken out) run here too. A script with no file yet is asked where.

**File > Receive from Phone…** (`:receive-from-phone`) and **Send to Phone…** (`:send-to-phone`) move scripts through a phone with Quick Share, as in the window. Receiving makes this machine visible to phones until something arrives or you choose Stop (or press Escape); each offer asks Accept or Decline with the PIN the phone shows too, and a received script opens. Sending lists the phones in sight as they are found; Enter on one sends the script as it is on screen, and the line under the title says the PIN to accept on the phone and how far it is. Escape stops.

**File > Page Setup…** (`:page-setup`) is the window's Page Setup as a list of its parts: the script format, the paper and template, the title page and scenes, colours, page breaks, the header and footer, dual dialogue and, once the script is issued, revision marks. Each row says what is set; Enter opens its form (Enter or Space changes a field, Ctrl+S saves, Escape goes back). Saved, it is what the next `:export pdf` prints with, as the window's PDF would. A Markdown document's Page Setup is one form: the paper, the title page, the notes and the pictures' captions.

## Writing together

A script in the terminal can be shared with people in Accolade's window, in the web version or in other terminals, as the window shares it ([Writing Together](together.md)): the same link, the same script, every edit reaching the others as you type.

- **Share:** `:edit-together` (Collaboration > Edit Together… in the menu bar) says first what sharing means; Share makes the links and shows them, and Share and record as sent out first keeps the script as it is in your versions, as sent out (`shared session (start)`). The web link is on the terminal's clipboard (`:paste` puts it in) and, where the terminal passes it on, on your computer's clipboard too. `:edit-together` again shows the link of the script shared.
- **Join:** `:join-shared-script` and the link (or its key) — or the command alone, and paste the link where it asks. The shared script takes the place of the one open, asking first if it has changes not saved. From the shell, `accolade --tui --join <link>` starts the terminal on the shared script (`--join` alone asks), and `accolade --tui <link>` does the same.
- **The two links:** Edit Together shows the web link (for any browser) and the Open in Accolade link (`accolade://join#k=…`, for Accolade itself), each wrapped over a few lines, with Copy the link and Copy the Accolade link under them. Either one joins.
- **Who is here:** the info row says how many others are here and who, each on which line: "Shared · 2 others: Ana on line 12; Bo on line 40". The line under the text says when someone comes or goes: "Ana is here", "Bo left the shared script".
- **Their places in the text:** where someone's cursor is, that letter is underlined (on a coloured background where the terminal has colours, in their colour), and their name follows the row in brackets: `[Ana]`. What they have selected is underlined (in their colour). Without colours the marks and names read the same.
- **Follow:** Session > Follow in the menu bar lists who is here; Enter follows one: your cursor goes to their line each time theirs moves, until you type. `:follow Ana` does the same, `:stop-following` stops.
- **Leaving:** `:leave-shared-script` (Session > Leave) leaves: the script stays here as it is, and goes on with the others. Opening or starting another document leaves too. Quitting lets go of the others at once; the script is kept for its link, so joining again with it later starts from where you were.
- **Recording what someone took away:** when someone else in the session saves or exports their copy (never auto-save), the line under the text says so and offers `:record-as-sent-out`: Record as Sent Out… opens with their name and the exact text they saved. Leaving, or the last of the others leaving, with nothing recorded offers the same for the text as it is then ([Writing Together](together.md)).

The window's breakdown tags and shooting schedule come to the terminal as they change, kept beside your copy of the script. The source and the Table Read's follow link stay the window's.

## Questions and forms

A command that asks something asks it here as the window's dialog does, in plain text:

- **A name or a line:** on the bottom line, what it is now typed in to change; Enter takes it, Escape gives nothing. A wrong one is said in front of it, and the line stays.
- **The bottom line's keys** are a shell's (readline's): **Ctrl+A** and **Ctrl+E** the start and the end, **Ctrl+B** and **Ctrl+F** a character, **Alt+B** and **Alt+F** (or Ctrl+Left and Ctrl+Right) a word, **Ctrl+W** or **Alt+Backspace** cuts the word before, **Alt+D** the word on, **Ctrl+K** to the end, **Ctrl+U** to the start, **Ctrl+Y** puts back what was cut, **Ctrl+T** swaps two characters, **Ctrl+P** and **Ctrl+N** go through the commands given before, and **Ctrl+D** on an empty line closes it.
- **A choice:** a list, the one now marked `*`. Typing narrows it to the rows holding every word typed; Backspace widens it again, Escape clears what was typed, then closes.
- **Yes, no or cancel:** a list of the answers under the question; Enter on one, or its first letter.
- **A form:** one row a field, `Label: value`, then OK and Cancel. Enter changes the field chosen — its text on the bottom line, its choice in a list, a check on or off (Space too) — and on OK takes the form; **Ctrl+S** takes it from anywhere. A field that is wrong keeps the form open with the cursor on it, and says why.

What runs this way: **Rename Everywhere**, Merge Into, Add Alias and Not a Character (`:rename-character`, or View > Characters: the characters, Enter on one for what to do with them; the one whose cue the cursor is on, else asked); **File > Rename…** and Undo Rename (`:rename-file new-name`; the script's files go with it, as in the window); **Script Language…** (only mark, keep words or translate the heading words) and the language and format of new scripts; **Lock, Unlock, Renumber, Omit and Restore** scene numbers and Number Scenes in Headings; **Title Page…** and the Title Page tab's Add; **Preferences…** (the editor keys, Enter's formatting, auto-save, new scripts' language and numbering, the interface language, your name — auto-save saves here too).

## Structure and the cards

**Alt+Up** and **Alt+Down** move the scene, section or speech at the cursor past the one before or after; **Alt+Left** and **Alt+Right** promote and demote it; with **Shift**, into the one before or after, and pass a speech on or take one in. `:move 3..5 after 9` and `:swap 3 with 8` move by scene numbers. The breakdown's tags, the schedule's strips and the scene numbers go with what moved, and back with Undo — as they do after a Rename Everywhere.

**View > Outline** and **View > Cards** list the sections and scenes as the cards show them: each with its synopsis (`= …`), the beats in it (`· …`) and its tags. Enter goes to one; Alt with the arrows moves it there in the list.

## Writing, folding and the Table Read

- **Writing:** Character Name… and Inside or Outside… are lists (the script's speakers, the most first; INT., EXT., INT./EXT. in the script's language); New Character, New Scene… (and New Scene from Beat), New Unsorted Note and a Markdown Table… are asked as forms, New Scene's heading said under its fields as it is filled in.
- **Fix Lines Like This…** is a list: the line at the cursor, Change it to (typed on the bottom line: the correction that does that is made), the correction in words and its fields as a form, what it matches and what they become; **a** applies it (one undo step, kept in the script's Fix-Up block if Keep it with the script is on), **c** copies it to My Corrections, **d** removes one; the script's own corrections, yours and the ready-made ones below, Enter loads one. After an import the Fix-Up tab's commands run here too.
- **Folding:** Fold or Unfold Here, Fold All, Headings Only, Unfold All, vim's z keys and Tab at a heading's start fold as in the window: a folded heading ends in `…`, Accolade's blocks at the script's end show as one line each. **Open Alone**, Zoom In and Out, Next and Previous Part, Dialogue Only and Hide Title Page show a part by itself; the info row names it (Open alone: Script › Act One › Scene 1) and the keys row says the way out (Show All) and on, and the cursor never rests on what is hidden. **Page Down** at the end of the part goes to the next part, **Page Up** at its top to the one before; within a longer part they page as ever. The window's Page Down and Page Up do the same.
- **The Table Read** (View > Table Read) shows a scene at a time as text: the heading, the narrator's mark, each cue with a letter for its actor's tint and the speech under it. **→** or **Space** is the next scene, **←** the one before, **p** picks what is read (from, to, a character's scenes, a tag's), **n** and **t** switch the narrator and the tints, Enter on a line goes there in the script. There is no sound.

## What is the window's

Full parity with the window is not the aim: the page view and the preview, the cards' grid and timeline, storyboard frame drawing, the timeline strip, Compare's side by side and Source in the Middle, the Table Read's full screen and following, new windows, and the window's looks, bars and panes stay in the window; the Production pane, Stages…, the Changes and References panes, scene colours and Suggest While Writing are not in the terminal yet. They are still in the terminal's menu, marked "(in the window)", and giving one says where it is in Accolade's window — and, where a line does the same, that line, such as `:export pdf` for Print and the preview.
