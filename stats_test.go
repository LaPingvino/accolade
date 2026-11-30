// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
)

func TestComputeStats(t *testing.T) {
	script := "Title: The Barn\nAuthor: Jane\n\n" +
		"INT. BARN - DAY\n\nRain falls.\n\n" +
		"EXT. FIELD - NIGHT\n\nJOHN\nIt's coming.\n"
	if got := computeStats(script, 0, nil); got.Scenes != 2 || got.Scene != 0 || got.Words != 11 || got.Pages != 1 {
		t.Errorf("at the title page: %+v", got)
	}
	inField := strings.Index(script, "JOHN")
	if got := computeStats(script, inField, nil).Scene; got != 2 {
		t.Errorf("cursor in the second scene: scene %d", got)
	}
	if got := computeStats(script, strings.Index(script, "Rain"), nil).Scene; got != 1 {
		t.Errorf("cursor in the first scene: scene %d", got)
	}
	long := strings.Repeat("INT. ROOM - DAY\n\n"+strings.Repeat("Words go here. ", 20)+"\n\n", 30)
	if got := computeStats(long, 0, nil).Pages; got < 3 || got > 5 {
		t.Errorf("30 scenes with 5-line action: ~%d pages, want about 4", got)
	}
	if got := computeStats("  \n", 0, nil); got != (scriptStats{}) {
		t.Errorf("empty script: %+v", got)
	}
}

func TestStatsText(t *testing.T) {
	for st, want := range map[scriptStats]string{
		{Scenes: 3, Scene: 2, Words: 412, Pages: 2}: "Scene 2 of 3 · 412 words · ~2 pages",
		{Scenes: 3, Words: 40, Pages: 1}:            "3 scenes · 40 words · ~1 page",
		{Words: 1, Pages: 1}:                        "1 word · ~1 page",
		{}:                                          "0 words",
	} {
		if got := st.String(); got != want {
			t.Errorf("%+v: %q, want %q", st, got, want)
		}
	}
}

func TestStatusBarShowsLiveStats(t *testing.T) {
	w := newTestWindow(t, "INT. BARN - DAY\n\nRain falls.")
	if got := w.statsLabel.Text; !strings.Contains(got, "5 words") || !strings.Contains(got, "Scene 1 of 1") {
		t.Errorf("after loading: %q", got)
	}
	w.textEditor.SetText("INT. BARN - DAY\n\nRain falls hard.\n\nEXT. FIELD - DAY")
	w.textEditor.SetCursorOffset(len("INT. BARN - DAY\n\nRain"))
	if got := w.statsLabel.Text; !strings.Contains(got, "Scene 1 of 2") || !strings.Contains(got, "9 words") {
		t.Errorf("after editing: %q", got)
	}
}

// The status bar counts the script as printed: not the blocks at its
// end, its notes (source links too) or its boneyard. The Chameleon
// sample once showed ~6 pages, its reports 3 2/8.
func TestStatsCountThePrintedScript(t *testing.T) {
	script := "INT. BARN - DAY\n\nRain falls. [[a long note that is not printed at all]]\n\n" +
		"/* Omitted 2\nINT. SHED - DAY\n\nMany words kept in the boneyard here.\n*/\n\n"
	tail := "/* Characters\nJOHN: " + strings.Repeat("A farmer with a long note. ", 400) + "\n*/\n\n/* Notes\n" + strings.Repeat("Notes go on. ", 400) + "\n*/\n"
	got := computeStats(script+tail, 0, nil)
	if got.Words != 5 || got.Pages != 1 || got.Scenes != 1 {
		t.Errorf("counted %+v: want 5 words (the heading's and the action's), 1 page, 1 scene", got)
	}
	// the sample: about its reports' 3 2/8 pages
	w := sampleWindow(t, sampleAccolade)
	if st := computeStats(w.textEditor.Text(), 0, w.sceneStarts()); st.Pages != 3 {
		t.Errorf("the sample: %s", st)
	}
}
