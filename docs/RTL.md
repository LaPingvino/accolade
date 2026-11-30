# Right to left: what to mirror (proposal, for review)

Accolade's interface can now be shown in Arabic and Hebrew (i18n.go,
i18n/ar.toml, i18n/he.toml), but it is **not mirrored yet**: the strings
are translated, the layout stays left to right. A script's own text is
already right to left where it should be (Hekaya, a line's direction,
`Right to Left Line`). This page proposes, area by area, what an RTL
interface should mirror and what it should keep. Nothing here is built.
Joop reviews it first.

## What the guidance says

- **Material Design** (m1.material.io/usability/bidirectionality): an
  RTL layout is "the mirror image of an LTR layout". Back and forward
  are reversed. Icons that show a direction are mirrored. Timelines and
  the passage of time run right to left. A progress bar fills from the
  right. Some things stay as they are: numbers (clocks, phone numbers),
  clocks and circular arrows (still clockwise), physical objects
  (keyboards, media players), the search icon's handle, slashes, and
  untranslated LTR text. Material also says: "Do not mirror media
  playback buttons and the media progress indicator", and it lists
  "Charts and graphs" among the things not mirrored.
- **Mozilla's RTL guidelines** (firefox-source-docs): mirror the
  navigation order, directional icons, progress bars and the Tab focus
  order. Keep text, numbers, symmetric icons, code, checkmarks,
  video/audio player controls, logos and sizes (`1920x1080`). Arabic
  locales use Arabic-Indic digits (١ ٢ ٣); Hebrew uses 1 2 3.
- **Wikimedia Codex**: don't mirror media icons, time icons or checks.
  Don't mirror charts "when mirroring could impact data interpretation",
  nor a video player's timeline. Do mirror step-by-step progress.
- **Apple's HIG** has a Right to Left page, but its text could not be
  fetched here (the page needs JavaScript). Check it before building.
  As I remember it, the rules are the same: flip the layout and
  directional controls, and keep playback controls, clocks and non-text
  images.

## What users report

- **Spotify** (engineering blog, 2019, Arabic): Spotify mirrored the
  layout, back and forward, and its carousels. It kept the playback
  buttons and the progress bar left to right, because they "refer to
  the direction of tape being played" and Arabic-speaking testers
  expected them that way. It used Western digits throughout.
- **Hebrew speakers**: a study reported in STC Intercom found that they
  preferred a left-to-right timeline and range slider, against Google's
  RTL guidance. Reading of ambiguous controls such as star ratings
  depended on the person's background. (The article was offline when
  checked: confirm it before citing it.)
- **Arabic visualisation practitioners** (KCL, VIS 2026 preprint): they
  mirror charts by hand and work around alignment, because the tools
  assume LTR. There is no single expectation.

So the parts that fit the guidance and the reports are: mirror
navigation and reading order, and keep time-media controls and number
axes. Charts are the open question.

## What the Arabic and Hebrew screenshots show now

The words are shaped and joined correctly (Arabic letters join, Hebrew
and Devanagari render; CJK falls back to a system font). One fault is
already visible without any mirroring: a paragraph that wraps (a
Preferences hint, a dialog's message) is laid out left to right, so an
Arabic sentence's second line can come first, and Latin words inside it
(Accolade, Ctrl+S) land in the wrong place. Fyne's labels wrap without
the Unicode bidirectional algorithm per paragraph. Mirroring the layout
does not fix this; text in an RTL interface language needs bidi-aware
wrapping (the script editor has it already: its lines follow their
text's direction). This is the first thing to build, before any
mirroring.

## Accolade, area by area

| Area | Proposal | Why |
|---|---|---|
| **Window layout** (side panes, middle tabs, status bar) | **Mirror**: the left and right side panes swap sides, the dock order reverses, the status bar's message starts at the right | Reading order. Material and Mozilla agree. |
| **Ribbon tabs and groups** | **Mirror** the order: the first tab and group on the right, the ☰ and palette at the left end, a group's More launcher in its bottom-left corner | The ribbon is read like a line of text. (Office's Arabic and Hebrew ribbons are said to run right to left; I have not checked them.) |
| **Ribbon buttons' icon and label** | **Mirror** the position (icon right of a small button's label). **Keep** the icons themselves except directional ones (below) | Layout follows the text; the pictures are not text. |
| **Menus, key tips, palette** | **Mirror** the alignment and the submenu arrow (opens to the left). **Keep** shortcut text such as `Ctrl+Shift+K` LTR | Fyne draws the menus; key names are LTR tokens. |
| **Prev / Next, Back, ◀ ▶ in panes** (Next Source Passage, Next Open Item, Previous/Next Page, Find Next) | **Mirror** the arrows: Next points left | They mean "on in reading order", which is leftward. |
| **Promote / Demote, Indent, Move into** | **Mirror** | Outline depth is indentation, which starts from the right. |
| **Undo / Redo icons** | **Mirror** (the curl flips) | My judgement: they show a direction of travel, which the guidance mirrors; neither page fetched names them. |
| **Table Read timeline and play controls** (play, pause, the scene strip, the time read) | **Keep** LTR | Media controls and the media progress bar are not mirrored (Material, Mozilla, Codex, Spotify's Arabic testers). The Hebrew study found the same for timelines. |
| **Cards timeline, stripboard days, schedule** | **Mirror**: story time runs right to left, the first shoot day on the right | This is a sequence of events, not media playback. Material mirrors timelines and calendars. **Joop to decide**, since the Hebrew study leans LTR. |
| **Numbers** (page numbers, scene numbers 12A, counts, times) | **Keep** LTR, and keep Western digits for now | Scene and page numbers must match the printed script and the crew's papers. Arabic-Indic digits in the interface could follow later as a setting. |
| **Charts** (Where the Beats Land, the tension curve, the cards' lanes) | **Keep** the axes LTR for now: page 1 on the left | The page axis is the script's page count, read like a number line. Material and Codex keep charts. Practitioners' habits vary. Revisit with an Arabic or Hebrew writer. |
| **Live Preview and page view, page order** | **Follow the script**, not the interface: an RTL script (Hekaya, Hebrew) lays pages out right to left (page 2 to the left of page 1, like a book), an LTR script left to right, whatever the interface language | Page order is the document's reading order. An English script in a Hebrew interface still reads LTR. |
| **The script editor and source pane** | **Keep** as now: each line's direction comes from its text and its language (already built) | Script content is the document's, not the interface's. |
| **Icons that are pictures** (camera, lock, tag, palette, checkmark, ✕, search, clock, refresh) | **Keep** | Non-directional. Clocks and refresh still turn clockwise. |
| **Icons with text or a list in them** (bulleted list, numbered list, align left/right, ¶ RTL line) | **Mirror** the list icons. **Keep** align left/right as they are: they say where the text goes | A list's bullets stand at the line's start. Alignment names the physical side. |
| **Dialogs** (buttons' order, form labels) | **Mirror**: labels on the right, the default button on the left end | This is the platform convention in RTL. Fyne decides part of it. |
| **Text entries** (find, palette, names) | **Follow the text typed** (bidi per paragraph) | Users type mixed Latin and Arabic or Hebrew. |
| **Scrollbars** | **Mirror** the side panes' scrollbars to the left. **Keep** the editor's scrollbar where the script's direction puts it | This matches Mozilla's split between UI and content. |

## Before building

1. Check how far Fyne can mirror: as far as I know it has no RTL layout
   mode (to verify in the fork). Mirroring
   means reversing HBox and Border orders in Accolade's own containers
   (ribbon, docks, header bar), and flipping the directional icons
   (`theme.NavigateNextIcon` and the others) through a helper.
2. Decide the open rows above: the cards timeline and the schedule's
   direction, and whether charts are mirrored.
3. Then build it behind the interface language (ar, he), with
   screenshots from an Arabic and a Hebrew writer before release.
