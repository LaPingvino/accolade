// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The passages of sourceStory: 0 Part One, 1 Chapter 1 (headings), 2
// She opened, 3 Who's there, 4 a list item, 5 and another, 6 the rain,
// 7 Chapter 2 (a heading), 8 The next morning, 9 the rain again.

// An insertion only, a blank line around it, before the blocks at the
// end.
func TestInsertBlock(t *testing.T) {
	for _, k := range []struct{ text, want string }{
		{"A\n\nB\n", "A\n\nX\n\nB\n"},
		{"A\nB\n", "A\n\nX\n\nB\n"},
		{"A\n\n\nB\n", "A\n\n\nX\n\nB\n"},
	} {
		ed := insertBlock(k.text, lineIn(t, k.text, "B"), "X")
		r := []rune(k.text)
		if got := string(r[:ed.At]) + ed.Text + string(r[ed.Replace:]); got != k.want || ed.Replace != ed.At {
			t.Errorf("%q: %q, want %q", k.text, got, k.want)
		}
	}
	for _, k := range []struct{ text, want string }{
		{"A\n", "A\n\nX\n"},
		{"A", "A\n\nX\n"},
		{"", "X\n"},
		{"A\n\n/* Notes\nn\n*/\n", "A\n\nX\n\n/* Notes\nn\n*/\n"},
		{"A\n/* Notes\nn\n*/\n", "A\n\nX\n\n/* Notes\nn\n*/\n"},
	} {
		ed := insertBlock(k.text, 1000, "X")
		r := []rune(k.text)
		if got := string(r[:ed.At]) + ed.Text + string(r[ed.Replace:]); got != k.want || ed.Replace != ed.At {
			t.Errorf("end of %q: %q, want %q", k.text, got, k.want)
		}
	}
}

// lineIn is the line of script holding s.
func lineIn(t *testing.T, script, s string) int {
	t.Helper()
	for i, l := range strings.Split(script, "\n") {
		if strings.Contains(l, s) {
			return i
		}
	}
	t.Fatalf("no %q in\n%s", s, script)
	return -1
}

// shotTo writes the window's picture as SHOT_DIR/name.png.
func shotTo(t *testing.T, w *MainWindow, name string) {
	t.Helper()
	w.fyneWindow.Content().Refresh()
	f, err := os.Create(filepath.Join(os.Getenv("SHOT_DIR"), name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, w.fyneWindow.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}
