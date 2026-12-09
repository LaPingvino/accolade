// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import (
	"testing"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/accolade/internal/editor/wrap"
	isyntax "github.com/LaPingvino/inquire/syntax"
	"github.com/LaPingvino/lexington/syntax"
)

// Without an arrangement, up and down (and Page Up and Page Down) move by
// screen rows exactly as they always did: a stretch is a row.
func TestVerticalUnarrangedAsBefore(t *testing.T) {
	const text = "INT. BARN - DAY\n\nRain falls on the roof, on the hay, on the old cart in the corner.\n\nBOB\nWe should have left before the storm came over the hill.\n(beat)\nToo late now.\n"
	formats := map[isyntax.Kind]wrap.Format{
		syntax.Character:     {Indent: 20},
		syntax.Dialogue:      {Indent: 10, Width: 30},
		syntax.Parenthetical: {Indent: 15, Width: 20},
	}
	for _, formatted := range []bool{false, true} {
		e := NewHeadless(text, 40)
		e.SetPageRows(4)
		if formatted {
			e.Format = func(k isyntax.Kind) wrap.Format { return formats[k] }
			e.Refresh()
		}
		n := len([]rune(text))
		for _, key := range []fyne.KeyName{fyne.KeyDown, fyne.KeyUp, fyne.KeyPageDown, fyne.KeyPageUp} {
			d := map[fyne.KeyName]int{fyne.KeyDown: 1, fyne.KeyUp: -1, fyne.KeyPageDown: 3, fyne.KeyPageUp: -3}[key]
			for off := 0; off <= n; off++ {
				e.SetCursorOffset(off)
				e.goalCol = -1
				row, col := e.layout.RowCol(e.buf.Cursor())
				want := 0
				switch target := row + d; {
				case target < 0:
				case target >= len(e.layout.Rows):
					want = n
				default:
					want = e.clusterEdge(e.layout.Offset(target, col), false)
				}
				e.Key(key, false)
				if got := e.CursorOffset(); got != want {
					t.Errorf("formatted %v: %s from %d went to %d, by rows %d", formatted, key, off, got, want)
				}
			}
		}
	}
}
