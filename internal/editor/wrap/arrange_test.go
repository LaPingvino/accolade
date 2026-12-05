// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package wrap

import (
	"reflect"
	"strings"
	"testing"
)

// shown is a layout's rows as they look: each stretch at its column, what
// is shown besides the text in (its Pre and Post).
func shown(l Layout, text []rune) []string {
	var out []string
	for _, r := range l.Rows {
		var row []rune
		for _, s := range r.Segs() {
			for len(row) < s.Col {
				row = append(row, ' ')
			}
			row = append(row, []rune(s.Pre)...)
			row = append(row, text[s.Start:s.End]...)
			row = append(row, []rune(s.Post)...)
		}
		out = append(out, strings.TrimRight(string(row), " "))
	}
	return out
}

func TestArrange(t *testing.T) {
	cue := Format{Indent: 20, Width: 20}
	dialog := Format{Indent: 8, Width: 30}
	action := Format{Width: 50}
	for _, c := range []struct {
		name    string
		text    string
		formats []Format
		want    []string
	}{
		{"postfix", "BOB\nHello.", []Format{{Post: ":"}, {Indent: 8}},
			[]string{"BOB:", "        Hello."}},
		{"prefix and postfix wrap", "one two three", []Format{{Width: 12, Pre: "[ ", Post: " ]"}},
			[]string{"[ one two", "three ]"}},
		{"a parenthetical on the name's line", "BOB\n(quietly)\nHello.",
			[]Format{cue, {Indent: 14, Width: 20, Join: JoinAfter}, dialog},
			[]string{"                    BOB (quietly)", "        Hello."}},
		{"a long one goes on at its own column", "BOB\n(very quietly, as if the walls had ears)\nHello.",
			[]Format{cue, {Indent: 14, Width: 20, Join: JoinAfter}, dialog},
			[]string{"                    BOB (very", "              quietly, as if the", "              walls had ears)", "        Hello."}},
		{"NAME: speech", "BOB\nHello there, all of you, and the dog.",
			[]Format{{Width: 50}, {Indent: 10, Width: 20, Join: JoinAfter, Sep: ": "}},
			[]string{"BOB: Hello there, all of you,", "          and the dog."}},
		{"a transition at the action's end, across the blank line", "He waits.\n\nCUT TO:",
			[]Format{action, {Join: JoinRight}, {Width: 50, Join: JoinRight}},
			[]string{"He waits.                                  CUT TO:"}},
		{"centred together", "PIERRE\n(off)",
			[]Format{{Indent: 10, Width: 30, Align: 'C'}, {Indent: 10, Width: 30, Align: 'C', Join: JoinAfter}},
			[]string{"                   PIERRE (off)"}},
		{"a shot and its sound side by side", "WIDE: a field.\nThe sun.\n\nVO\nIt was summer.\n\nMUSIC\nStrings.\n\nNext.",
			[]Format{{Width: 15, Side: SideShot}, {Width: 15, Side: SideShot}, {Join: JoinAfter},
				{Indent: 20, Width: 20, Side: SideSound, Post: ":"}, {Indent: 20, Width: 20, Side: SideSound},
				{Indent: 20, Side: SideSound}, {Indent: 20, Width: 20, Side: SideSound, Post: ":"}, {Indent: 20, Width: 20, Side: SideSound},
				{}, {Width: 50}},
			[]string{"WIDE: a field.      VO:", "The sun.            It was summer.", "", "                    MUSIC:", "                    Strings.", "", "Next."}},
	} {
		text := []rune(c.text)
		l := WrapFormatted(text, 60, c.formats)
		if got := shown(l, text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
		// every place in the text has its cell, and comes back from it
		for off := 0; off <= len(text); off++ {
			row, col := l.RowCol(off)
			if back := l.Offset(row, col); back != off {
				t.Errorf("%s: %d is at %d:%d, which gives %d", c.name, off, row, col, back)
			}
		}
	}
}

// A format that arranges nothing lays the rows out as before.
func TestArrangeNothingAsBefore(t *testing.T) {
	text := []rune("INT. A - DAY\n\nPia waits by the window for a long while.\n\nPIA\n(softly)\nHello there, all of you.\n\nCUT TO:")
	fs := []Format{{Width: 40}, {}, {Width: 40}, {}, {Indent: 15, Width: 20}, {Indent: 10, Width: 20}, {Indent: 5, Width: 25}, {}, {Indent: 30, Width: 10, Align: 'R'}}
	var old []Row
	for line, start, i := 0, 0, 0; i <= len(text); i++ {
		if i < len(text) && text[i] != '\n' {
			continue
		}
		old = formatLine(old, newLine(text[start:i], start, nil, nil), start, line, 50, fs[line])
		line, start = line+1, i+1
	}
	if got := WrapFormatted(text, 50, fs).Rows; !reflect.DeepEqual(got, old) {
		t.Errorf("rows\n%+v\nwere\n%+v", got, old)
	}
}
