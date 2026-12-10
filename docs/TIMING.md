# Timed scripts: ADR cue sheets and subtitles (plan)

Joop, 2026-12-10: "support ADR as a customizable report at least visually. SRT export and ADR export. Maybe with an
external timing file? … reuse the adaptation tag thing the other way around, together with ordering … maybe a csv
with start, end, timestamp".

## What exists to build on

- **Reports** (Lexington `report`, Accolade's Reports dialog): tables with typed columns, sortable, columns shown
  or hidden, written as CSV or a printable HTML page. An ADR cue sheet is one more report kind.
- **Adaptation links** (ADAPTATION.md): a script part tied to a passage of another text by its words, matched in
  order, tolerant of small edits, saying when a link became near or ambiguous. Timing is the same problem the other
  way round: a timed line of a cut tied to a line of the script.

## There is no ADR standard; there are timing formats

ADR scripts follow a convention, not a standard: cue number (often character initials + reel + line, `JOH 2-014`),
character, timecode in and out (SMPTE `HH:MM:SS:FF` at a frame rate), the line, a reason (noise, performance, new
line, TV version), notes. Dubbing houses' spotting lists and distributors' CCSLs are the same columns plus more.
Studios exchange them as spreadsheets. So the cue sheet is a report with configurable columns, not a file format.

Timing itself does come in formats people already have, and the timing file is any of them:

| Format | Who makes it | Has text | Has speaker |
|---|---|---|---|
| SRT | every subtitle tool, YouTube, Whisper | yes | sometimes (`JOHN:` or `- `) |
| WebVTT | browsers, YouTube, Whisper | yes | `<v John>` |
| Audacity / Tenacity labels (`start⇥end⇥label`) | audio editors, many transcription tools | yes | in the label |
| CSV: `start,end,text[,character][,reason]` | anyone, a spreadsheet | yes | optional column |
| CMX 3600 EDL, markers | Premiere, Resolve, Avid, Pro Tools | marker names only | no |

The first four carry the words, so they can be matched to the script. An EDL or marker list carries cuts, not lines:
read later, for scene and reel times, not for lines.

## The design

### 1. Timing stays beside the script

The script is never cluttered with timecodes. A timing file sits next to it (`film.srt`, `film.vtt`,
`film.timing.csv`, an Audacity label file), or inside the `.accolade` bundle as a layer. Several are fine: the
editor's cut, a re-cut, a TV version; one is active.

### 2. Matching, as adaptation links in reverse

Each timed entry is matched to a dialogue line (or action line, for SDH) of the script by its words, **in order**:
the next entry is searched after the previous match first, so repeated lines ("Yes.") land right. The matcher is
the adaptation one: normalised words, near matches when the line was changed on set or in the cut, ambiguous ones
said as such. An entry that matches no line is an **added line** (improvised, a new ADR line); a script line no entry
matches is **cut**. Both are shown, never dropped.

What the match produces is kept in the timing layer, not the script: per entry its time, the script line it belongs
to (as a text fragment, like an adaptation link), and the match quality. Editing the script keeps the timing,
like adaptation links survive edits.

### 3. ADR marks

A line is marked for ADR with a reason and notes. The mark belongs to the timing layer (it is about a take, not
the writing), so it never shows up in the script's exports. Marking from the script view (a key, a menu item,
the ribbon) and from the cue sheet are the same command.

### 4. The ADR sheet is a page layout, like AV

Joop, 2026-12-10: an ADR sheet as used in animation (Dan Povenmire's) looks a lot like the AV format: columns
side by side, read across. So beside the report table there is an **ADR layout**, built on the AV preset
(`rules/presets/av.toml`) and its two-column page code: the left column the cue and timecodes (in, out,
duration), the right the character and the line, a narrow column for the reason and takes. It is a page format
like AV: shown in the editor's page view, printed and exported as PDF the way an AV script is, the line still
editable in place (it is the script's line). The column set and widths are the report's columns, so the table
and the page are one thing, shown two ways.

### 5. Reports and exports

- **ADR cue sheet:** a report kind with columns cue, reel, character, in, out, duration, line as shot, line to
  record, reason, notes, take; the cue number pattern is a setting (`{initials} {reel}-{n:03}`), the reel length
  and the frame rate too (23.976, 24, 25, 29.97 DF, 30). Shown in the Reports dialog (sort, columns), printed,
  exported as CSV, PDF or Word through InQuire.
- **Spotting / dialogue list:** the same report with all lines, not only ADR.
- **Subtitles:** SRT and WebVTT exports from the script and the active timing: the script's current text at the
  matched times (so a corrected line exports corrected), the speaker as WebVTT's `<v>` or SRT's dash style,
  `(TRANSLATION)`/`(SUBTITLE)` cues as the text where present. Line length and reading speed are checked (42
  characters, 17 characters per second are the common defaults; settings) and reported, not cut silently.
- **Subtitles → script:** importing an SRT or VTT without a script makes a draft screenplay: speakers from voice
  tags or dashes, scene breaks suggested at long gaps, the doubtful ones as import notes.

### 6. Where the code goes

- **Lexington:** timing formats (read SRT, VTT, Audacity labels, CSV; write SRT and VTT), the matcher on a
  script's lines (moved from Accolade's adaptation code where needed), the ADR and spotting reports, `lexington
  -timing film.srt -to adr.csv` and `-to srt`. Timecode arithmetic with frame rates, drop-frame included.
- **Accolade:** the timing layer in the bundle, marking lines, the cue sheet in the Reports dialog, the matching
  results visible beside the script (time in a margin column, like AV's), exports in the Export menu; the TUI
  gets the same commands.

## Order

1. Lexington: timecodes, the four timing formats, matching, SRT/VTT export, ADR and spotting reports (CLI).
2. Accolade: the timing layer, margin column, marking, cue sheet in Reports, exports.
3. Subtitles → draft screenplay.
4. Later: EDL/markers for reels and scene times; a CCSL layout.
