// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"testing"
)

// Enter on a value the check refuses says what is wrong and keeps the
// form up to fix it in, instead of dismissing it behind the error; a
// value taken is taken once, however often submit is reached (Enter and
// the OK button both).
func TestAskFormProblemKeepsFormAndSubmitOnce(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	overlays := func() int { return len(w.fyneWindow.Canvas().Overlays().List()) }
	var got []string
	windowAsker{w}.askText("Rename", "Name", "", func(s string) error {
		if s == "" {
			return errors.New("a name is needed")
		}
		return nil
	}, func(s string) { got = append(got, s) })
	if overlays() != 1 {
		t.Fatalf("the form is not up: %d overlays", overlays())
	}
	w.asked.ok() // empty: the error over the form, the form still there
	if len(got) != 0 {
		t.Fatalf("an empty name was taken: %q", got)
	}
	if overlays() != 2 {
		t.Fatalf("the form went away behind the error: %d overlays", overlays())
	}
	w.fyneWindow.Canvas().Overlays().Top().Hide() // the error dismissed
	w.asked.entries[0].SetText("Hale")
	w.asked.ok()
	w.asked.ok() // Enter and OK both reaching submit
	if len(got) != 1 || got[0] != "Hale" {
		t.Fatalf("taken %q, want Hale once", got)
	}
	if overlays() != 0 {
		t.Errorf("the taken form is still up: %d overlays", overlays())
	}
}
