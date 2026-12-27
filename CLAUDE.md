# Working on Accolade

A push to `main` releases the web version and runs CI on four systems,
so `main` gets nothing that has not passed the whole suite.

## Before pushing

Run the whole suite, as CI does, not only the tests near the change:

    go vet -tags accessibility ./...
    go test -count=1 -timeout 45m -tags accessibility ./...

A few long tests (that the focus is visible, pixel by pixel) are off by
default; for a change to a dialog, a pane, a widget or the theme, run them
too, as CI always does:

    ACCOLADE_LONG=1 go test -count=1 -run 'Focus(Is)?Visible$' .

The race detector runs at night and for releases (race.yml); start it by
hand on a branch that changes background work.

Many checks look at the whole repository, not at your package: every
command (its TUI mark, Fun line, keyboard reach), every interface string,
every plain `fyne.Do`, and the generated pages. On a machine too slow for
the suite, push to a branch, let CI run there, and merge only once it
passes.

## When a check asks for something

- **Generated pages** (docs/help, the `:help` text, the Fun page,
  KEYBOARD.md): regenerate them, don't edit them by hand:

      UPDATE_HELP=1 go test .          # help pages, ex help, docs/help/fun.md
      UPDATE_KEYBOARD=1 go test -run TestKeyboardAudit .

  Golden files have their own switches (UPDATE_GOLDEN,
  UPDATE_COMMANDS_GOLDEN, UPDATE_RIBBON_GOLDEN, UPDATE_SCREENSHOTS). Read
  the diff before committing it.
- **A new command**: give it a mark in tui_marks.go (or a `tuiWindowOnly`
  entry, listed in docs/TUI.md with the counts updated), a line in
  fun.go's `funLines` (or a place in `funQuiet`), and a state in
  keyboard_test.go's `keyEnvs` where it shows.
- **Interface text** goes through `T()` (`TN` with a count, `TL` for a
  table label). Only text that is not interface text (log lines, file
  formats, proper names) goes on i18n/allow.txt, one `file.go "string"`
  line, in file order.
- **Background goroutines** hand UI work over with `uiDo` or
  `inBackground` (background.go), never a plain `fyne.Do`.
- **Network and other outside effects** get a package variable the tests
  swap in testmain_test.go: the keyboard audit opens every "…" dialog.
- Every Go file starts with `// SPDX-License-Identifier: MIT OR
  GPL-3.0-or-later` and a blank line.
