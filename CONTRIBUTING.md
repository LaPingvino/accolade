<!-- SPDX-License-Identifier: MIT OR GPL-3.0-or-later -->

# Contributing to Accolade

Accolade is a Go program built with Fyne; see the README for building it.
Every change keeps `go test ./...` and `go vet .` passing, and the web build
too: `GOOS=js GOARCH=wasm go build -o /dev/null .`. New files start with the
SPDX line (`// SPDX-License-Identifier: MIT OR GPL-3.0-or-later`).

## Releasing

1. Check `main`: the tests, vet and the web build as above, and CI green.
2. Write `docs/RELEASE-<version>.md`, what the release brings.
3. **Add the release's upgrade file.** Save the sample as this release saves
   it, from the commit you are about to tag, and commit it with the release:

   ```sh
   UPGRADE_OUT=testdata/upgrade/<version>/sample.accolade go test -count=1 -run 'TestMakeUpgradeFixture$' .
   ```

   `TestUpgrade` opens every release's file in `testdata/upgrade/` with the
   current build and checks that the text, title page, language, format,
   drafts, source, notes, beats and tags all survive, and that saving the
   file again loses nothing. A file once committed is never made again: it
   is what that release wrote.
4. **Make the README's screenshots again**, all of the sample, and look at
   each before committing them:

   ```sh
   UPDATE_SCREENSHOTS=1 go test -count=1 -timeout 20m -run 'TestReadmeScreenshots$' .
   ```

   It writes `screenshots/` (`SHOT_DIR` elsewhere), shrunk by `zopflipng`
   or `optipng` when either is installed.
5. Bump the version in `FyneApp.toml` (a "Version <version>" commit).
6. Tag `v<version>` (annotated, a one-line summary) and push `main` and the
   tag: the release workflow builds the packages (Linux and its AppImage,
   Windows, macOS) and the release.
7. The AUR package (its own repository): `pkgver`, `pkgrel=1`, the sha256 of
   the tag's tarball, `makepkg --printsrcinfo > .SRCINFO`, `makepkg -sf`
   builds and the binary starts, then push it.
