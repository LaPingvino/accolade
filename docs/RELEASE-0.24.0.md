# Accolade 0.24.0

## Production is an ordinary tab

There is no longer a Writer or Production role to switch between. The Production menu, pane and ribbon tab, the stripboard, tagging from the right-click menu and Ctrl+Shift+B are there for every screenplay. Production used to be locked away because its actions felt final. With versions, nothing is final: you can always compare and go back.

- Your settings carry over. If you worked as Production, the style becomes Rigid (locked pages, Blue pages, A-pages); if you worked as Writer, it becomes Flexible.
- In the Flexible style, a new scene in a locked script still stays unlettered until the next version is recorded as sent out. In Rigid, it gets its letter (10A) as you type.
- Cast numbers, the actor field, tag colours and the CONTINUEDs box in Page Setup are always available.

## Import as Version: a file someone sent you

**Versions > Import as Version…**, also in the File menu after Merge Changes…, keeps a file from someone else as a version from their side. It can be a PDF, Final Draft (.fdx or .fdr), Fountain or anything Merge Changes… reads. Your own script doesn't change: you compare their version with yours, and take their changes with **Merge into Now…** in the Versions view.

- **Rebuilding a history from PDFs:** add several revised PDFs, or a whole folder. They are put in the order of their revision colours, with the colours, dates and marked lines read from the PDFs.
- **Merge Changes… now takes a PDF.** It is kept as a version from the sender, and the merge opens on it right away.
- **Opening or dropping a file that looks like a version of the open script** asks whether to open it as its own script (the default) or add it as a version. Unrelated files open as before.
- **Opening a Final Draft file:** its revisions and locked pages become a version received from that file.
- A PDF that holds only the revised pages is refused; import the whole script as it went out.

## Change case

UPPERCASE, lowercase and Sentence case for the selection, or for the line the cursor is on:

- **Where:** the Edit tab's Case group, Edit > Change Case, the right-click menu, and Shift+F3, which cycles through them. Title Case is behind the group's More.
- **Names:** Sentence case keeps the capitals of words the script itself writes as names, so "LIDIA AND ZOFIA" becomes "Lidia and Zofia" in a script that names them.
- **Over several lines,** cues, scene headings and transitions keep their capitals.
- **vim mode:** `gU`, `gu`, `g~` with any motion, `~`, and `gS` for Sentence case. **helix mode:** `` ` ``, `` Alt+` ``, `~` and `` Alt+~ ``.

## The editor shows what the page shows

For a format that puts a speech on its name's line, an AV script's picture and sound side by side, or text before and after an element, the editor now lays the lines out as the page does. Formats without these lay out exactly as before.

## Smaller changes

- **Fix Lines:** where a correction takes apart lines a script printed on one row (such as NAME: speech), it offers to keep the page as it was, with a format of the script's own that joins them.
- **Celtx:** a stage play or audio play opens in its own format, not as a screenplay.
- **Import Notes:**
  - **Keep All** keeps a whole group as it was read;
  - rows wrap at any width;
  - the Fix-Up block at the end of a script folds like the other blocks;
  - a parenthetical's case note no longer capitalises little words such as "And".
- **Corrections:** a new ready-made correction, **Long parentheticals as action**, turns parentheticals of fifteen words or more, such as "(TO IMAGES OF …)", into action. It is never applied on its own: long acting notes are parentheticals too.

## Lexington 1.76

- **Scripts from web archives and typescripts:** an `.html` page with the script in a `<pre>` block, or a `.txt` typed as on paper, opens as a script. Title pages, scene numbers, dual dialogue typed side by side and bold or underlined text are read as in a PDF.
- **"Name once" works in every output:** HTML, Print, Word and ODT now print a shared dual-dialogue name once, as the PDF already did.
- **Better PDF reading:**
  - a script typed in two layouts, or with pages that wander by up to an inch, keeps its speeches;
  - "INT. KITCHEN … DAY" reads as one heading;
  - "Based on" goes to the title page's Source;
  - a draft's date goes to the Draft date;
  - a name of initials ("K.T.") is a name.
- **A scene heading's time joined at the right** no longer takes the scene number with it.
