# Accolade 0.35.1

## Fixes

- **Send to Phone stops looking once its dialog is gone.** If the window closed under the Send to Phone dialog, the search for phones went on in the background. It now stops with the dialog, and after a failed search (no network, for instance) it waits a few seconds before looking again instead of trying at once.

## For contributors

- The tests no longer touch the network for phone transfer: the search and the receiver are swapped for stand-ins.
- A CLAUDE.md lists what to run before pushing and how to answer the repository-wide checks.
