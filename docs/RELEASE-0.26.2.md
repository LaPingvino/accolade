# Accolade 0.26.2

## Write together in the terminal

`:edit-together` shares the script from the terminal, and `:join-shared-script <link>` joins one, with the same sessions as the window. A window and a terminal, or two terminals, can edit the same script at once.

- **Others' cursors** are underlined, in their colour where the terminal has colours, with their name after the line. They read the same without colour.
- **Who's here** shows on the info line ("Shared · 1 other: Ana on line 12"), and comings and goings on the status line, all as plain text a screen reader reads.
- **The Session menu** (F10) has Follow, Stop Following, Copy the Link and Leave. The link also goes to the clipboard, over SSH too.

## The terminal asks what it needs

Commands that ask something now ask it in the terminal: a line to type in, a list you type to narrow, yes or no, or a short form. 213 commands now run there, against 162 in 0.26.1. Among them:

- **Characters:** the list, Rename Everywhere, Merge Into, Add Alias, Not a Character, and stepping through a character's cues and scenes. The breakdown and the schedule follow a rename.
- **File > Rename…** and Undo Rename (`:rename-file`), including turning a plain file into a bundle and back.
- **Script Language…** (only mark, keep words or translate), and the language and format for new scripts.
- **Scene numbers:** lock, unlock, renumber, omit, restore, and number the headings.
- **Title Page…** and **Preferences…** as forms. Auto-save now works in the terminal too.
- **Structure:** moving scenes and sections with Alt+arrows or `:move`, and Cards as a list with synopses, beats and tags.

The preview, page view and Print point to `:export pdf` instead. What still needs the window says where it is.

## Fixed

- **Older PDFs:** Lexington 1.77.1 reads LZW-compressed PDFs (Acrobat Distiller 2–4, 90s PDFs made with TeX) and TeX's own fonts, so ligatures, quotes, dashes and bullets come through, and "ﬁ" reads as "fi".
- **An English interface on a system in another language** no longer logs a translation error for every drop-down.
- **In the terminal,** a PDF's progress line ends before what follows.
