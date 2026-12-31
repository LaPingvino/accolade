# Accolade 0.44.0

## Collaboration Chat

- **Built-in chat pane:** Auto-opens when sharing or joining a script, shows who is present and unread counts (with a live `Chat (N)` badge on the button while the pane is away), syncs your display name with **Preferences > General > Your name** on Enter or Send, and keeps chat history strictly in session state (never saved into script files).
- **Discoverable everywhere:** Accessible from the **Collaboration** menu & ribbon, **View > Panes**, the **Session** tab, and `:chat` in `--tui`.
- **32-peer stress-tested:** Verified 800 concurrent messages with late-joiner catch-up and identical ordering across 32 peers (race-clean).

## Smarter Built-in Markov Suggestions

- **Order-5 backoff, element-aware:** Learns from dialogue for dialogue and action for action with up to 5-word context backoff, rune-safe half-word completion through case folding and punctuation, sentence-starter gating mid-sentence, and a cached table trained outside the lock.

## Web & Concurrency Fixes

- **No more web tab-return freezes:** Coalesced background spell redraws and debounced chat catch-up bursts, and made long background work (spell scanning, Markov training) yield through unclamped event-loop turns while the tab is hidden; away/back presence transitions are generation-guarded.
- **Spell race fix:** Viewport scans synchronously before the background goroutine starts, and headless test builds gate off inline background redraws.
