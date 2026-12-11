# Accolade 0.34.0

## A script format for ADR sheets

Format > Script Format has a new choice, **ADR cue sheet (three columns)**, from Lexington 1.86. It prints a script the way dubbing and animation recording sheets look: cue and timecodes on the left, character and line in the middle, reason and take on the right, side by side like the AV format.

Lexington 1.86 also makes ADR cue sheets, spotting lists and subtitles from a script and a cut's timing (SRT, WebVTT, Audacity labels or CSV). Inside Accolade this comes in a later release; the plan is in docs/TIMING.md.

## Lists in imported documents

Markdown documents now import through InQuire 0.6.0: a Word or LibreOffice list that stops and later continues keeps counting on (3, 4 after a paragraph in between), instead of starting again at 1.

