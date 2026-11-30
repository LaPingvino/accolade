# Accolade 0.17.0

With Lexington 1.69.0.

## Celtx Desktop export, revived

Celtx 2.x exported PDFs through a Celtx web service that no longer exists. `accolade serve --celtx-render` stands in for it on your own computer:

- `POST /as/pdf` returns the PDF.
- `POST /as/html` returns the paginated preview, one page per `<div class="page">`, in CSS old Gecko can show, with the cursor kept in its place.

Point Celtx's `celtx.server.render.selection` at `127.0.0.1:7290`. The README's "Celtx Desktop export" section has the one-line http change Celtx needs.

Also:

- **A bare Celtx script** (its HTML, or a zip without `project.rdf`) can be the input.
- **Celtx's `CX.*` settings are the defaults:** format, page size, scene numbering, the (MORE)/(CONT'D) texts and the title page.
- **For callers that can't wait on a process,** such as a program under Wine:
  - `-o` writes atomically;
  - `--status-file` says why a run failed.

## AV scripts

A new preset, **AV script (two-column)** (`-e av`): each shot in the VIDEO column beside its sound in the AUDIO column. Segments run across the page. Dual dialogue is stacked in AUDIO. Celtx AV scripts open in it.

Celtx's other kinds open as themselves too: a stage play, an audio play, a comic, and a text document as prose.

## Round trips

Through FDX, Celtx, Fade In, OSF, Trelby and KIT Scenarist, a script now comes back as it went out:

- the Draft date and Source are kept;
- the lines of one paragraph stay together;
- scene numbers are kept;
- the boneyard is kept, as a note holding `/* … */`.

Export has three modes:

- **clean** for a hand-off: no boneyard, no omitted text;
- **roundtrip**, the default;
- **full**, which also carries Accolade's own blocks (notes, source, characters).

## Easier to find

A round of checks of the places a writer would look first for each common task:

- **New Character…** ends the Character button's list. It writes the cue and a sample line at the cursor.
- **Add Section** and **Add Synopsis** are new. **Add Note** is on right-click, in Markdown too. Format has a **Script Format** menu.
- **Start Production** (and **Back to Writing**) is at the end of the header row and in the File menu. It is the way into the production tools.
- **Ribbon** is in the View menu, the way back from the menus.
- **The command palette** finds what writers call things ("add character", "stage play", "fdx", "share", "revert"…).
- **A greyed button says why** it is greyed, when tapped.

## Fixes

- **The web version** no longer stops when its window gets narrow.
- **The command palette** no longer stops when you type "helix".
- **FADE IN:** opens at the left margin, in every language.
- **The Table Read** names the narrator in the script's language, and opens on scene 1.
- **Card headings** keep their time of day.
- **Combining marks** that Courier Badi lacks come from your computer's fonts.
