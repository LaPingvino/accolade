# Accolade 0.27.0

## Formal hand-off in live collaboration

When you edit a script together, each person keeps their own `.accolade` workshop while the live session shares the clean script. Accolade now helps you keep track of exactly what went out to your co-writers:

- **When a peer saves or exports:** whenever another writer in your shared session explicitly saves or exports their copy (Save, Save As, Export, or `:w` / `:export` — never auto-save), Accolade quietly offers to record that exact version in your own local history as **sent out to them**. Even if you keep typing before accepting, the recorded checkpoint holds the exact text they saved, without mutating the live script.
  - **Window:** appears on the non-blocking notice row above the status bar (**Record as Sent Out**, **Details…**, or **Not now**).
  - **Terminal (`--tui`):** appears on the status line with `:record-as-sent-out` opening the form pre-filled with their name and that saved snapshot.
- **Start and end of a shared session:**
  - **Edit Together…** offers an optional **Record as sent out before sharing** checkpoint (**Share and record as sent out** in a terminal), keeping the pre-share script in your history (`shared session (start)`).
  - When you **Leave / Stop sharing** or the last other peer leaves, if at least one peer joined and the final text was not already recorded as sent out, Accolade quietly offers to record it locally as sent out to the people from that session.
- **Smart recipient default:** opening **Versions > Record as Sent Out…** manually during a shared session pre-fills **To** with whoever else is connected.
- **Backward-compatible & translated:** peer-save announcements travel over existing Protocol 6 metadata (older `0.26.x` builds stay compatible with no protocol bump), and all new strings are translated across all 18 interface languages.
