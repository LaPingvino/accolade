# Accolade 0.43.2

## Performance & Fixes

- **Lazy, non-blocking spell-check:** Chunked line-by-line spell scanning now scans the visible area first and fills the rest in the background, eliminating hangs on long documents in both desktop and `--tui`.
- **Instant in-place spelling updates & paginated list:** `:spell` and **Edit > Spelling…** now load a page at a time (scanning further only on **More unknown words…** / **Scan further…**), compute and cache suggestions per word only for shown rows, and patch the cache in place on **Add**, **Ignore**, or taking a suggestion without triggering a full-document rescan.
- **Caching & concurrency hardening:** Keyed spell scan cache by buffer revision instead of hashing full text per frame, cached personal dictionary reads by file stamp and ghost-cast extraction, made background spell exemptions immutable (clone-on-write), and serialised editor `relayout` against background `RedrawMarks` redraws.
- **Landing page:** Added the 9M+ combinatorial writing prompts feature card across all 21 site locales with a test-pinned combination count.
