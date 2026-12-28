# Accolade 0.40.4

## Fixes

- **OCR for scanned screenplays:** screenplay grammar now settles OCR confusions where the context is strong and the evidence agrees — slugline dashes (`—-` → `-`), scene heading words (`1NT.` / `lNT.` → `INT.`, including lines with a left-margin scene number), times of day (digit confusions such as `N1GHT` and unique monospaced box-width fits), transitions ending in `TO:` / `IN:` / `OUT.`, character extensions (`(V.O.)`, `(O.S.)`, `(CONT'D)`), and ages (`(4@s)` → `(40s)`). Free action, dialogue, and prose imports are left untouched, and cached raw hOCR pages benefit too.
- **Terminal (`--tui`) folding and scrolling:** Fold All (Sections Only) and `zM` now fold the cursor's section instead of leaving it open, placing the cursor on its outermost folded heading. Typewriter scrolling in the terminal now centres the first and last lines as well as the middle, matching the window.
- **Terminal structural keys and ranges:** vim/helix `Tab` and `Shift+Tab` folding, `gh`, `gl`, `gs`, Alt structural moves, `:go-parent-section` and `:go-first-inside` now work in the terminal. `:omit` and `:restore` now honour their range instead of acting only on the cursor scene.
- **Terminal chords:** `Ctrl+Alt`, `Ctrl+Shift`, `Ctrl+1`–`Ctrl+8`, `Ctrl+Shift+.` and `Shift+F3` now dispatch to their own commands where the terminal reports them instead of running the plain `Ctrl` key (`Ctrl+Alt+S` no longer saves). Window-only chords and `F11` report where they live in the window.
- **Site:** the language switcher now names every language as itself without marking drafts inline.

## New

- **Site:** Ido (`io`) version of the landing page and Fountain cheat sheet.
