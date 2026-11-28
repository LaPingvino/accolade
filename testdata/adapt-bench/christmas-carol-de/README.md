# A Christmas Carol in German against Barnett's play

The adaptation benchmark's second cross-language pair
(`adapt_bench_test.go`), after `../christmas-carol-fr`: the English play
measured against a German translation of the story.

- `source.md`: Charles Dickens, *Der Weihnachtsabend. Eine
  Geistergeschichte*, translated by Julius Seybt (Reclam, Leipzig),
  Project Gutenberg eBook #22465. The five chapters ("Erstes Kapitel")
  are `##` headings, each with its subtitle (the line after it) joined on,
  and each paragraph is one passage. The title page, the table of contents
  (added by the transcribers) and the transcribers' notes at the end are
  left out, and so are the two footnotes and their `[1]` `[2]` marks, and
  the closing "Ende.". Gutenberg's marks for a change of type (`=en gros=`
  for Antiqua, `+Ende.+` for bold) are dropped and the words kept; `_`
  (letter-spaced in the print) stays, as Markdown emphasis. The one
  hyphen at a line's end is a suspended compound (`Erd-` / `und
  Himmelsgloben`), so nothing is joined.
- `script.ref`: the script is the Christmas Carol pair's
  (`../christmas-carol/script.fountain`, Barnett 1844, in English).
- `mapping.tsv`: the Christmas Carol pair's hand-checked mapping, with its
  passages moved onto the German. First a paragraph alignment of the
  English story against the German, chapter by chapter (lengths, plus
  names and numbers shared as anchors; a script written for this, not
  Accolade's aligner, so the truth does not come from what is being
  measured), proposed where each English passage went; the German splits
  or joins about 30 paragraphs. The same script run on the French
  reproduces the French pair's hand-checked mapping exactly. Then every
  range's first and last passage, and the one after it, was read in both
  languages. German 445 joins "Uncle Scrooge had imperceptibly" (the end
  of ACT I SCENE V) to "Much they saw" (the start of ACT II SCENE I's
  second range) in one passage, so 445 is in both.

Measured on 2026-11-28 (Accolade unchanged, nothing tuned to the pair):

| | German | French | English |
|---|---|---|---|
| scenes: right, wrong, silent | 7, 1, 4 | 3, 1, 8 | 12, 0, 0 |
| scenes: invented one | guessed (wrong) | silent | silent |
| scenes: right by chance, guesses as wide | 0.8 | 0.6 | 1.2 |
| align: right, wrong (sure pairs) | 5, 7 (0) | 6, 6 (0) | 6, 6 (0) |
| script words found in the source | 9% (303 of 3382) | 9% | 92% |
| cut offered | Stave I, wrong | Stave I, wrong | none |

Every guess is one passage wide. The words each shares with its scene
(Accolade's own words, logged once and read):

- ACT I SCENE I, 258, right: Fezziwig, Dick, Ebenezer, Robinson, and
  German "die" read as English.
- ACT II SCENE I, 361, right, and the invented street scene, 361, wrong:
  Mrs, Cratchit, Tiny Tim, Martha (the invented scene names the family
  too).
- ACT II SCENE III, 531, right: Joe, and German "was".
- ACT II SCENE IV, 547, right, and ACT II SCENE V, 547, wrong (one
  passage before its range): only "Scene" (the period's German
  spelling), "was" and "in". Scene IV is right by false friends.
- ACT II SCENE VI, 600, right: Peter, Mrs, Cratchit.
- ACT II SCENE VII, 624, right: Ebenezer Scrooge, the gravestone.
- ACT II SCENE VIII, 686, right: "Sir", the two-word passage "»Ja,
  Sir.«" inside a range of 68.

The French got ACT I SCENE III (by "robe"); the German does not. The
German keeps Mrs., Peter and Sir in English form where the French has
"mistress" and "Pierre", which accounts for II.VI and II.VIII; the
French has Joe, Martha, Tiny Tim and Cratchit too and stayed silent on
those scenes, so names alone do not explain the gap between 7 and 3.
The block aligner has no sure pair; its right ones are the order spread
over the source, as in French.

The text is public domain in the United States. It was fetched on
2026-11-28 as the ISO-8859-1 file `22465-8.txt` from the mirror
mirrors.xmission.com/gutenberg (www.gutenberg.org answered 503, down for
maintenance) and converted to UTF-8. Regenerate `source.md` with

    iconv -f latin1 -t utf-8 22465-8.txt | tr -d '\r' > pg22465.txt
    go run ./testdata/adapt-bench/convert christmas-carol-de pg22465.txt
