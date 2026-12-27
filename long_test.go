// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"testing"
)

// longTest skips a test that takes long for what it finds in most changes,
// unless ACCOLADE_LONG=1, as CI sets it on every push (.github/workflows):
// the focus tests, which draw the window twice for every control Tab
// reaches, some two minutes together. Run them for a change to a dialog,
// a pane, a widget or the theme:
//
//	ACCOLADE_LONG=1 go test -run 'Focus(Is)?Visible$' .
func longTest(t *testing.T) {
	t.Helper()
	if os.Getenv("ACCOLADE_LONG") == "" {
		t.Skip("takes long: ACCOLADE_LONG=1 runs it, as CI does")
	}
}
