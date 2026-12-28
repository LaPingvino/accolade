# Accolade 0.39.1

## Fixes

- The fold arrows and other symbols showed as empty boxes on systems without a font that has them. Accolade's own fonts fill in now.
- On Plan 9, saving a file opened by its name alone failed.
- System fonts were not found on Windows XP and ReactOS.

## New

- **A Plan 9 build** (amd64) with every release, cross-built: `Accolade-<version>-plan9-amd64.tar.gz`. Building for Plan 9 yourself works too: `CGO_ENABLED=0 GOOS=plan9 GOARCH=amd64 go build .` (Fyne's file dialog now works there, and pion/ice comes from a fork with the Plan 9 change). 32-bit Plan 9 waits on Lexington and Inquire.
