// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package storyread

import (
	"strings"
	"testing"
)

// The sentence that says who speaks is a piece of its own, a tag, so the
// narration around it can be taken without it.
func TestTags(t *testing.T) {
	r := Read([]Passage{
		{Text: "“Out,” said Tom, shaking his coat. He sat down. “Is there tea?”"},
		{Text: "Tom said: “No.”"},
	}, "en", Hints{})
	var got []string
	for _, p := range r.Passages {
		for _, pc := range p.Pieces {
			kind := "narration"
			switch {
			case pc.Speech:
				kind = "speech"
			case pc.Tag:
				kind = "tag"
			}
			got = append(got, kind+": "+pc.Text)
		}
	}
	want := []string{"speech: Out,", "tag: said Tom, shaking his coat.", "narration: He sat down.",
		"speech: Is there tea?", "tag: Tom said:", "speech: No."}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("pieces:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A tag that says more than who speaks has that as an action line, in
// the story's own words (Piece.Action): the speaker put first where the
// verb came first. One that only says who speaks, and how, has none.
func TestTagActions(t *testing.T) {
	r := Read([]Passage{
		{Text: "\"The tide was against me,\" answered Jonas, tying up the boat."},
		{Text: "“Out,” said Tom, shaking his coat. He sat down."},
		{Text: "\"No,\" said he, and left the room."},
		{Text: "\"No,\" cried his wife, impatiently."},
		{Text: "\"No,\" said Tom to her."},
		{Text: "\"Go,\" Tom said quietly."},
		{Text: "Tom said: \"Go.\""},
	}, "en", Hints{})
	want := []string{"Jonas answered, tying up the boat.", "Tom said, shaking his coat.", "He said, and left the room.", "", "", "", ""}
	for i, p := range r.Passages {
		got, tags := "", 0
		for _, pc := range p.Pieces {
			if pc.Tag {
				got, tags = pc.Action, tags+1
			} else if pc.Action != "" {
				t.Errorf("passage %d: narration with an action %q", i, pc.Action)
			}
		}
		if tags != 1 || got != want[i] {
			t.Errorf("passage %d: %d tags, action %q, want %q", i, tags, got, want[i])
		}
	}
}
