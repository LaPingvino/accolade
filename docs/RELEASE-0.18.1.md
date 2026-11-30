# Accolade 0.18.1

## Right to left

With the interface in Arabic or Hebrew (or another right-to-left language), Accolade now mirrors itself where direction carries meaning.

- **Text:** wrapped labels, Preferences and the error, information and confirmation dialogs lay out each paragraph from the right. Their lines come in order, and Latin words like Accolade or Ctrl+S land where they are read.
- **Layout:**
  - The side panes move to the right of the script, Live Preview to the left.
  - The status bar reads from the right.
  - Menus open leftwards.
  - A dialog's default button is at the left end.
- **Ribbon:** the first tab and group are on the right, and the ☰ and the palette at the left end. A group's More is bottom left, and a button's icon is right of its label.
- **Arrows:** Next and Previous, Find Next, Promote and Demote, Undo and Redo, and the bulleted list all point the right way.

Kept left to right, as Arabic and Hebrew users tend to expect:

- the cards timeline, the stripboard and the schedule;
- charts and the Table Read;
- numbers, shortcuts and picture icons.

The script itself, in the editor and on the page, follows its own direction as before.

Not yet mirrored are the parts Fyne draws itself: buttons' and menus' own text, entries, tabs, scrollbars, and Fyne's built-in dialogs. Those need a change in Fyne. docs/RTL.md lists what is done and what is left. Feedback from Arabic and Hebrew writers is very welcome.
