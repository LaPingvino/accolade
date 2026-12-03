# Accolade 0.21.0

## Adapting a story: a reference, not a to-do list

The Adaptation pane is now the story as one text you read and select in, so you can link scenes to it without working through it passage by passage. See Adapting a Story in the help.

- **Select any stretch, from a few words to whole chapters,** and choose **Link Selection Here** (Ctrl+Alt+K). The link goes to whatever the cursor is in:
  - on an act's or sequence's heading, it covers everything in that section;
  - on a beat, it stays with the beat and with a scene you grow from it;
  - in a scene, it links that scene.
- **New Scene from Selection** (Ctrl+Alt+A) adds a scene after the current one, with the heading the story suggests and the link already in.
- **The script and the story follow each other.** With the cursor on an act, its whole block in the story lights up; on a scene, its own sentences light up inside the act's fainter block. In the story, "Used in: Scene 4 · Act One" takes you there. The outline and the cards show each part's span: "Chapter 2 – Chapter 4".
- **Nothing to tick off.** "Still to do", Adapt…, Mark as Cut and the "% adapted" count are gone. Unused text simply stays unmarked, and a scene with no source is as normal as any other.
- **From the top down:** Start a Screenplay from This Source and Source Headings as Sections turn the chapters into sections, each linked to its whole chapter, ready to restructure.
- **Source Headings as Sections no longer writes before the title page.** Sections go before the first scene that adapts their chapter, or after the script's text.

Your existing links read exactly as before; the format is unchanged. Older scripts keep their cut marks, which simply no longer do anything.

## Open Alone: one part of the script at a time

- **Open Alone** (the View tab's new Open Alone group, View menu, Ctrl+Alt+Enter) shows only the section, beat or scene you are in. You edit as usual; undo, search, completion, the page count and export still work on the whole script.
- **A breadcrumb** over the editor ("Script › Act One › Scene 14") zooms out a level at a time. Previous and Next Part (Ctrl+Alt+PgUp/PgDn) go scene to scene or section to section.
- **Dialogue Only** shows a scene's speeches alone, and pages speech by speech.
- **Hide Title Page** hides it while you write, remembered per script; it still prints.
- **The outline, the cards and the Adaptation pane** each offer Go To and Open Alone. The Cards view has a switch for what a tap does: Select (to rearrange), Jump or Open Alone.
- **Vim and Helix:** `zi`, `zu` and `zU` zoom, and `]z` and `[z` page.

To make room on the View tab, Stages moved to the Versions tab, and a few once-in-a-while items moved behind the groups' More menus. All of them are still in the menus, the palette and their keys.

## Fixes

- **A speech and its translation with the name once (Page Setup) now shows in the preview** and in what the preview saves and prints. The title page template had the same problem and is fixed too.
- **The name once is each script's own choice.** A PDF imported with translation pairs keeps that look; Page Setup switches it off for that script.
- **"Open the containing folder?"** after an export now opens the folder in your file manager. Before, it only showed its path. The web version no longer asks.
- **Fix Lines Like This** can **Remove emphasis** (underlines and bold put on every transition or heading by a Final Draft template) and **Rewrite them from Result**, and it recognises a line wrapped in emphasis when it proposes a pattern.

## Lexington 1.73

- **Long PDFs read in seconds again.** Since 0.20, every letter re-read its font's widths from the file: Hope Talks took over a minute and froze the web version. It now reads in a few seconds.
- **New script formats** in Write > Script Format, from Final Draft's own templates: one-hour TV drama, multi-camera sitcom, animated half-hour, daytime serial, UK screenplay, UK continuing drama and UK serial; and the French continuité dialoguée.
- **Final Draft files (.fdr, .fdx) come in without the template's styling in the text:** an underlined transition comes in as `CUT TO:`.
- **Colours from a PDF give one note,** both the colour and its tag: `[[Blue]]`, or `[[#943634]]` for a colour without a plain name.
- **Dual dialogue in a coloured scene** now prints in the scene's colour when colours print as text over the whole scene.
- **PDF import:** Amélie's narrated layout, many more scanned scripts read right (speeches that sit on pages printed slightly askew), short translation pairs, and a parenthetical printed once over both columns read back on both sides.
