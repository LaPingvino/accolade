# Compare and Merging

Accolade keeps earlier versions of the script with it ([Versions and Revisions](versions.md)), so that you can see what changed, and take in changes someone made to a copy elsewhere.

## Compare

**Versions > Compare…** opens the Compare middle tab: From and To, any two versions, the script now, or a file (**File…**). Past eight versions, From and To open a filter instead of a plain list: type a word of a version's name, who it is from, its colour or its date, ↑ and ↓ to choose, Enter to take it, Esc to close. The changed scenes are shown with their changed elements, word by word: side by side on a wide screen, one under the other on a phone. Next and Previous Change go round the changed scenes. Comparing only reads: nothing is written.

Elements are lined up as you would read them, also between a script read from a PDF and the same script retyped. What differs only in form — case, curly or straight quotes and dashes, spacing and line breaks, emphasis, notes, scene numbers, (CONT'D) — counts as the same; an element one version has cut in two (a heading run into its action, two paragraphs joined) is matched with its pieces; a changed element is paired with the one most like it, however much was cut or added around it. Sections, synopses and notes are the outline: a scene whose text is the same and only its outline changed is counted with the same scenes, and the summary says how many outline elements and how many changes of form there were.

A changed element is shown inline, word by word, the cut words struck out and the new ones underlined (as `git diff --word-diff` shows it), or, with **Line by line** on (beside Side by side; on the ribbon's Compare tab and in the Compare menu), as its old lines and its new lines, a line changed at all shown out and in again (as a line diff shows it). Accolade remembers the choice. A changed row brought in front — Tab to it, or tap it — says what changed in a phrase under the summary and in the status bar (“Lidia” → “Lydia”, 3 words added, case only, joined with the next paragraph, moved); a screen reader reads the phrase with the row.

### Going through the differences in the script

**Step Through in the Script** (on the Compare tab's Changes group, the Compare menu and the bar over Compare) takes the version compared into the script itself: the side that is not the script now (To, when neither is). The script comes in front with the ribbon's Revision tab, the cursor on the first difference, and **Next** and **Previous** (F8, Shift+F8) stop at each place the script differs from that version, among the to-dos and notes, as aligned above. At each stop the readout says "Change" over its count, and the status bar says what differs (“Lidia” → “Lydia”, cut: 3 words, new: 5 words); a screen reader has the phrase in the readout's name. **Take Theirs** (the Item group's Take there) puts the version's text in the script's place there, as merging takes a change: a note, a source link or a locked scene number the version has not stays; a paragraph the version has alone goes back in, one the script has alone goes out, a join or a split is undone whole. **Keep Mine** (Keep there) leaves the script as it is and Next no longer stops there. Each is one undo step: Undo after Keep Mine brings the difference back. Changes of form only (case, punctuation, spacing, notes, a paragraph split the same words) are passed over unless asked for. The same can be started from the Revision tab, **Show > Since** (Differences From…), which also stops it; see [Structure](structure.md#going-through-it-the-revision-tab).

## Merge Changes

When a copy of the script was edited outside Accolade — a co-writer in Highland or Final Draft, production's FDX, a Clean Fountain someone worked on — **File > Merge Changes…** takes its changes in.

1. Choose the copy: a .fountain, .highland, .textbundle, .accolade, .fdx or a PDF. A PDF is first kept as a version from their side (as **Versions > Import as Version…** keeps it, on the line of whoever you last imported from), and the merge starts from that version at once; the status line says so. A PDF of revised pages only is put over the version it revises first, as Import as Version does ([Revised pages](versions.md#revised-pages)), and the whole script is merged.
2. Accolade finds the version it was made from among the versions: the one with most of the copy's unchanged parts (the **Base**; change it if it guessed wrong). With no versions the base is the script now, and every difference counts as theirs.
3. Compare shows only **their** changes since the base. Your own changes since then stay as they are and are not offered. Each change says what it is — they changed, cut or added an element, cut, added or moved a scene — and has **Take** and **Leave**; every change starts as Leave.
4. A **conflict** is a place you both changed: yours and theirs are shown both ways. Take theirs, Leave yours, or **Edit** to write it as it should be.
5. **Take All From This Scene** takes every change of a scene. On the ribbon's Compare tab (and in the Compare menu), Take, Leave and Take Scene act on the change in view and go on to the next.
6. **Merge Taken Changes** writes what you took, and only that, in one step that Undo takes back. The script as it was is kept as a version first ("Before merging …"), and the result as a new one ("Merged from …"), based on both. What you left is still offered, to take later.

What the copy could not carry is not counted as their change: a Final Draft file has no sections, synopses or boneyard; a Clean Fountain has no links to the source. Those stay as they are in your script. A change you take keeps your source links and the locked scene number on its heading; Accolade's blocks at the end (Source, Adaptation with its cut marks, Production, Characters, Notes) are always yours; breakdown tags and the schedule's strips follow their words and scenes.

Merging never writes into a kept version or an issued revision: each merge is a new version on top.

To keep any other file as it came, too, import it first: **Versions > Import as Version…** keeps it as a version from their side, and **Merge into Now…** in the Versions view merges it the same way, based on both your version and theirs ([Versions and Revisions](versions.md#importing-someones-version)). That also works for a PDF.
