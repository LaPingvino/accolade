# Accolade 0.16.1

The interface now shows how the text works by giving examples in the script itself, so you learn the expected way of writing just by using it.

## New Character…

The Characters pane has a **New Character…** button beside the filter. It came from a user who couldn't find how to add a character.

- It writes the character **into the script at the cursor**: their cue and a sample line of dialogue (`What Clara says (type over this).`), selected so you can type over it. It is one undo step, and the pane opens the new character.
- A character who already speaks just opens.
- With nobody speaking yet, the empty pane says that a cue, or New Character…, puts someone there.

## Samples to type over

- **Element keys and buttons on an empty line** (Ctrl+1–8, the header bar, the quick buttons) now put in a sample in the element's shape, selected to type over:
  - `INT. PLACE - DAY`, `(quietly)`, `> CUT TO:`, `> THE END <`, `~A line of the song`;
  - `…` in scripts in other languages.
- A line that already has text is converted as before. Typing over the heading sample and pressing Enter still gives the blank line and the action.
- **Format buttons** whose marks say little come with a sample too, for example:
  - `BEGIN MONTAGE:` / `Shots of the days going by.` / `END MONTAGE.`;
  - `SUPER: LONDON, 1944`;
  - `Panel 2. What the panel shows.`;
  - `> 2. SONG TITLE <`;
  - French ones in the bande dessinée formats.
- In your own formats, an `Insert` can hold a sample as `{:words}`. One without a sample works as before.

## Empty states

- An empty **Outline** says how to start: a heading such as `INT. PLACE - DAY` makes a scene, `# Act One` a section, and `=` under it a synopsis. There are lines for Markdown documents, a source, and a filter that hides everything.
- The **Cards** view with no scenes says that New scene writes a heading into the script, as one typed there would.
