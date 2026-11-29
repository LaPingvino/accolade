// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// A format's buttons insert a paragraph of their own, numbered.
func TestInsertButton(t *testing.T) {
	comic := formatButtons("comic")
	page, panel := comic[0], comic[1]
	b := buffer.New("")
	insertButton(b, page)
	insertButton(b, panel)
	b.Insert("Rain.")
	insertButton(b, panel)
	insertButton(b, page)
	insertButton(b, panel)
	want := ".PAGE ONE\n\nPanel 1. Rain.\n\nPanel 2. What the panel shows.\n\n===\n\n.PAGE TWO\n\nPanel 1. What the panel shows."
	if b.Text() != want {
		t.Errorf("got %q\nwant %q", b.Text(), want)
	}
	if got := b.SelectedText(); got != "What the panel shows." {
		t.Errorf("selected %q, want the sample", got)
	}
}

// A button's {:sample} goes in selected to type over (the button shows
// what goes after its marks), the number before it still counted; an
// Insert without one (one's own format, one a script carries) goes in as
// it always did, the cursor after it.
func TestInsertButtonSample(t *testing.T) {
	b := buffer.New("ANNA\nHi.\n")
	b.SetCursor(b.Len(), false)
	insertButton(b, formatButton{Insert: "BEGIN MONTAGE:\n\n{:Shots.}\n\nEND MONTAGE."})
	if want := "ANNA\nHi.\n\nBEGIN MONTAGE:\n\nShots.\n\nEND MONTAGE."; b.Text() != want {
		t.Errorf("got %q", b.Text())
	}
	if got := b.SelectedText(); got != "Shots." {
		t.Errorf("selected %q", got)
	}
	b.Undo()
	if b.Text() != "ANNA\nHi.\n" {
		t.Errorf("one undo left %q", b.Text())
	}
	b = buffer.New("> 1. OPENING <")
	b.SetCursor(b.Len(), false)
	insertButton(b, formatButton{Insert: "> {n}. {:SONG} <"})
	if want := "> 1. OPENING <\n\n> 2. SONG <"; b.Text() != want || b.SelectedText() != "SONG" {
		t.Errorf("numbered: %q, selected %q", b.Text(), b.SelectedText())
	}
	b = buffer.New("")
	insertButton(b, formatButton{Insert: "SUPER: "})
	if b.Text() != "SUPER: " || b.HasSelection() || b.Cursor() != 7 {
		t.Errorf("no sample: %q, cursor %d", b.Text(), b.Cursor())
	}
}

// Series acts as Lexington's example has them; a song counts songs, not
// every transition.
func TestInsertButtonSeries(t *testing.T) {
	series := formatButtons("series")
	b := buffer.New("")
	insertButton(b, series[2]) // Act
	insertButton(b, series[3]) // End of Act
	insertButton(b, series[2])
	if want := "# ACT ONE\n\n>ACT ONE<\n\n>END OF ACT ONE<\n\n===\n\n# ACT TWO\n\n>ACT TWO<"; b.Text() != want {
		t.Errorf("got %q", b.Text())
	}
	musical := formatButtons("musical")
	b = buffer.New("> 1. OPENING <\n\n> BLACKOUT.")
	b.SetCursor(b.Len(), false)
	insertButton(b, musical[1])
	if want := "> 1. OPENING <\n\n> BLACKOUT.\n\n> 2. SONG TITLE <"; b.Text() != want {
		t.Errorf("got %q", b.Text())
	}
}

// Lyrics go on the next line, under the singer.
func TestInsertLyrics(t *testing.T) {
	lyrics := formatButtons("musical")[2]
	b := buffer.New("ANNA")
	b.SetCursor(b.Len(), false)
	insertButton(b, lyrics)
	b.Insert("Who took the biscuit?")
	insertButton(b, lyrics)
	if want := "ANNA\n~Who took the biscuit?\n~A line of the song"; b.Text() != want || b.SelectedText() != "A line of the song" {
		t.Errorf("got %q", b.Text())
	}
}
