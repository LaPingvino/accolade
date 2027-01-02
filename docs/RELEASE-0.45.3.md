# Accolade 0.45.3

## PDF Book Front Matter & OCR

- **`tompouce v0.24.0`:** Updates the built-in pure-Go OCR engine to `v0.24.0`.
- **Book front-matter preservation on screenplay PDF import:** Published paperback screenplay scans (with table of contents, preface, introduction, cast lists, or publication pages before the script) now preserve front matter inside a Fountain boneyard block (`/* ... */`) instead of treating editorial prose as script action, extracting title-page fields and supporting Unicode/multilingual markers and script openings.
- **Strict opening-transition matching:** `hasTransitionEnd` now requires the trailing colon (`:` or fullwidth `：`) and word boundary when a locale's transition suffix carries one (while preserving colonless suffixes such as Hindi ` टू`), preventing preface prose ending in words like `"to"` from opening the script prematurely.

## Build & Packaging

- **Plan 9 release fix (`inquire 17eff70`):** Bumps InQuire to `17eff70`, excluding Graphviz font lookup on Plan 9 so `GOOS=plan9 GOARCH=amd64 go build ./...` and the multi-platform Release workflow succeed cleanly.
