// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import (
	"strings"
	"testing"

	"github.com/LaPingvino/accolade/internal/editor/cluster"
)

// A ghost longer than the row wraps within the editor's width:
// segments fit their room, words whole where they can, the rest
// on extra display rows pushing the text below down.
func TestGhostSegmentsWrap(t *testing.T) {
	ghost := "A lighthouse keeper who has not spoken in ten years finds a child washed ashore."
	for _, first := range []int{0, 1, 5, 12, 24, 40, 200} {
		segs := GhostSegments(ghost, first, 24)
		if len(segs) == 0 {
			t.Fatalf("first room %d: no segments", first)
		}
		for i, seg := range segs {
			room := 24
			if i == 0 {
				room = first
			}
			if w := cluster.Width(seg); w > max(room, 1) {
				t.Errorf("first room %d segment %d %q width %d over room %d", first, i, seg, w, room)
			}
		}
		if joined := strings.Join(segs, " "); !strings.Contains(joined, "lighthouse keeper") ||
			!strings.Contains(joined, "washed ashore.") {
			t.Errorf("first room %d segments lost text: %q", first, segs)
		}
	}
	// a leading space is the ghost's own, kept on the first segment
	if segs := GhostSegments(" that thing again", 6, 10); len(segs) == 0 || !strings.HasPrefix(segs[0], " ") {
		t.Errorf("leading-space ghost segments %q", segs)
	}
	// one word longer than a row breaks across rows
	segs := GhostSegments("antidisestablishmentarianism rules", 10, 10)
	if len(segs) < 3 {
		t.Errorf("long word segments %q", segs)
	}
	for _, seg := range segs {
		if cluster.Width(seg) > 10 {
			t.Errorf("long word segment %q over width", seg)
		}
	}
	if GhostSegments("", 10, 10) != nil {
		t.Error("empty ghost has segments")
	}
}

// At a narrow width the prompt ghost wraps onto extra display
// rows, every row within the width, and the text below is
// pushed down, not covered.
func TestGhostWrapsNarrow(t *testing.T) {
	text := "INT. HARBOUR - DAWN\n\nMARA\nI never said\n\nJONAH\nYou did."
	e := New(text)
	e.SetColumns(24)
	e.SetCursorOffset(len([]rune("INT. HARBOUR - DAWN\n\nMARA\nI never said")))
	e.SetGhost(" that the ferry would not come back before winter.")
	var rows []string
	for i := 0; ; i++ {
		r := e.GridRow(i)
		if len(r.Cells) == 0 && i > 20 {
			break
		}
		var b strings.Builder
		for _, cell := range r.Cells {
			b.WriteRune(cell.Rune)
		}
		rows = append(rows, b.String())
		if len(rows) > 30 {
			break
		}
	}
	joined := strings.Join(rows, "\n")
	for _, want := range []string{"that the", "ferry would not come", "back before winter.", "JONAH", "You did."} {
		if !strings.Contains(joined, want) {
			t.Errorf("narrow ghost rows lack %q:\n%s", want, joined)
		}
	}
	for i, row := range rows {
		if w := cluster.Width(row); w > 24 {
			t.Errorf("row %d width %d over 24: %q", i, w, row)
		}
	}
	// the text below comes after the ghost's last segment
	if strings.Index(joined, "before winter.") > strings.Index(joined, "JONAH") {
		t.Errorf("text below not pushed under the ghost:\n%s", joined)
	}
	if e.Text() != text {
		t.Errorf("ghost got into the text: %q", e.Text())
	}
	// clearing the ghost takes the extra rows away
	e.SetGhost("")
	if e.displayRows() != len(e.layout.Rows) {
		t.Errorf("display rows %d, layout %d after clearing", e.displayRows(), len(e.layout.Rows))
	}
}

// The headless editor (the terminal) wraps the same way.
func TestGhostWrapsHeadless(t *testing.T) {
	e := NewHeadless("", 24)
	e.SetGhost("A lighthouse keeper who has not spoken in ten years finds a child washed ashore.")
	v := e.View()
	if len(v.GhostSegs) < 3 {
		t.Fatalf("headless ghost segments %q, want wrapped", v.GhostSegs)
	}
	for i, seg := range v.GhostSegs {
		if w := cluster.Width(seg); w > 24 {
			t.Errorf("segment %d %q width %d over 24", i, seg, w)
		}
	}
}

// A background redraw (the lazy spell scan's RedrawMarks) landing
// while the UI relayouts a shorter text with a wrapped ghost up
// must not panic: relayouts serialise (CI 2026-12-30, ubuntu:
// rowCells index 48 of 48).
func TestConcurrentRedrawMarks(t *testing.T) {
	long := strings.Repeat("INT. HARBOUR - DAWN\n\nMARA\nI never said that.\n\n", 12)
	e := New(long)
	e.SetColumns(24)
	e.SetCursorOffset(len([]rune(long)))
	e.SetGhost(" that the ferry would not come back before winter, whatever the harbourmaster promised.")
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 200; i++ {
			e.RedrawMarks()
		}
	}()
	for i := 0; i < 200; i++ {
		if i%2 == 0 {
			e.SetText("INT. HARBOUR - DAWN\n")
		} else {
			e.SetText(long)
		}
		e.SetCursorOffset(len([]rune(e.Text())))
		e.SetGhost(" that the ferry would not come back before winter.")
	}
	<-done
}
