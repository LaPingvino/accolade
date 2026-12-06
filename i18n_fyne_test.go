// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"testing"
)

// An English interface on a system in another language asks Fyne for
// English too: on a Portuguese system Fyne otherwise looked its own words
// up in Portuguese and logged "(Select one)" not found in "pt" at every
// drop-down.
func TestFyneFollowsEnglishInterface(t *testing.T) {
	t.Setenv("LANG", "pt_PT.UTF-8")
	t.Setenv("LANGUAGE", "")
	t.Cleanup(func() { setUILanguage("en") })
	fyneMu.Lock()
	delete(fyneLoaded, "en")
	fyneMu.Unlock()
	fyneLanguage("en")
	if got := os.Getenv("LANGUAGE"); got != "en" {
		t.Errorf("an English interface on a pt_PT system asks Fyne for %q, want en", got)
	}
}
