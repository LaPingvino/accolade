# Accolade 0.16.0

## Celtx

Accolade opens and saves desktop Celtx projects (`.celtx`, the Celtx 2.x of around 2010) through Lexington 1.68.0.

- **Open a `.celtx`** from the file picker's Screenplay kind: its first script comes in with its elements, emphasis, notes, a stage play's acts as sections, the index cards as synopses and the title page.
- **Breakdown tags come along.** A project's tagged words become the breakdown's tags. Celtx's departments become Accolade's categories by their names (Cast, Props, Sound and the rest, plus SpecialFX and Livestock); any other department (Actor, Lighting …) stays a category of its own, with a colour of its own.
- **Save As… and Export to Celtx** write the breakdown back as Celtx's Cast, Props and Sound, so that Celtx builds its catalogue from them.
- **Coming from…** has a Celtx section of its own: what comes in, and what a copy keeps.

## Scene objects in vim and helix keys

The screenplay's own pieces are text objects and motions in the vim and helix keys, read by the structure engine and the script's language.

- **Objects:** speeches (`ad` `id`), cues (`ac` `ic`), beats (`aB` `iB`), notes (`an` `in`) and action paragraphs (`aa` `ia`), with `d` `c` `y` `v` `m` `p`.
- **Motions:** `]d` `[d`, `]B` `[B`, `]n` `[n`, with counts. In helix, the motions select, `m` with an object selects it, and `M` selects every speech of the cue's character.
- **Helix `s` and `S` by kind:** `s @cue`, `s @dialogue`, `S @speech` … select the elements of a kind inside the selections; the prompt completes the `@` names, and `@@` is a literal `@`. **Select All Character Cues** and the rest work in any keys too (the palette, `:select-cue`, Edit > Clipboard's More).
- **Key hints and tips in the status bar:** after `]`, `[`, `m` or an object's `i` or `a`, the status bar shows what can follow; tips for what you are doing come first, then random ones from Fun Things to Try, never while you type. View > Show > More has Show a Tip and Tips in the Status Bar (on by default, also in Preferences).

## Export for another app

**File > Export…** asks, for a format Lexington writes in two modes (Trelby, Celtx, Fade In, OSF):

- **Keep everything:** what the other app has no place for is kept as Fountain's markers in the text, so nothing is lost on the way back. This is what Save As… writes too.
- **Clean for it:** only what that app shows as its own (Lexington's `-mode clean`), for a file to hand on. A line says what that format drops or changes.

The choice is remembered per format.

## Also new

- **Dual licence.** Accolade's own code is now offered under **MIT or GPL-3.0-or-later**, at your choice. LICENSING.md holds the audit: nothing of Apostrophe's is left. The About dialog, the packages and the Windows installer carry both licences.
- **Help > Report a Problem…** opens a prefilled GitHub issue with Accolade's and Lexington's versions, your system and the kind of build, and the questions What happened? and What did you expect?. Nothing of your script or its path goes in it. It replaces Send Feedback…, and is also in Edit > Settings' More and the palette.
- **Every release's files keep opening.** A new test opens the sample `.accolade` as 0.12.0, 0.13.0, 0.14.0, 0.14.1 and 0.15.0 saved it, checks its text, title page, language, format, drafts, source, notes, beats and tags, then saves it again and checks that nothing in it is lost. Every release adds its own file to the test.
- **Scene words keep their dot.** Since Lexington 1.67.3 (this release builds in 1.68.0), a scene word of a language's own starts a heading only with its dot (Esperanto's `ENE.` and `EK.`, Hebrew's `פנים.` and `חוץ.`), so a line such as "Ene de la aŭto li dormas." is action without a `!`.
