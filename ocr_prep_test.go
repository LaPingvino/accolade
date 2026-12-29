// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// textPage is a synthetic scanned page: lines of word-like bars at
// 300 dpi, with paper spots between the lines and, when skew is
// set, the whole page turned by that many degrees.
func textPage(skew float64, spots bool) *image.Gray {
	w, h := 1700, 2200
	img := image.NewGray(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	bar := func(x, y, bw, bh int) {
		for yy := y; yy < y+bh && yy < h; yy++ {
			for xx := x; xx < x+bw && xx < w; xx++ {
				if xx >= 0 && yy >= 0 {
					img.SetGray(xx, yy, color.Gray{0})
				}
			}
		}
	}
	// 30 lines, 40px tall, 70px leading, words of bars
	for line := 0; line < 30; line++ {
		y := 150 + line*70
		x := 250
		for word := 0; word < 6; word++ {
			bar(x, y, 90, 40)
			x += 150
		}
		if spots {
			// paper spots in the gap below the line, bridging
			// the rows projection needs empty
			for s := 0; s < 14; s++ {
				bar(200+s*110, y+48, 4, 4)
				bar(260+s*110, y+58, 3, 3)
			}
		}
	}
	if skew != 0 {
		img = rotateGray(img, skew)
	}
	return img
}

// inkRowBands counts maximal bands of rows containing ink: lines
// found by projection, before any merging.
func inkRowBands(img image.Image) int {
	b := img.Bounds()
	bands, inBand := 0, false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := false
		for x := b.Min.X; x < b.Max.X; x++ {
			if color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y < 128 {
				row = true
				break
			}
		}
		if row && !inBand {
			bands++
		}
		inBand = row
	}
	return bands
}

// A dirty, skewed scan cleans to separate lines: spots between
// lines and two degrees of skew fuse a page's projection bands;
// after preprocessScan the lines stand apart again. A clean page
// is left with its lines as they were.
func TestPreprocessScan(t *testing.T) {
	clean := textPage(0, false)
	if got := inkRowBands(preprocessScan(clean, 300)); got != 30 {
		t.Errorf("clean page: %d bands, want 30", got)
	}
	dirty := textPage(0, true)
	if before := inkRowBands(dirty); before == 30 {
		t.Fatalf("dirty page already 30 bands; fixture has no spots between lines")
	}
	if got := inkRowBands(preprocessScan(dirty, 300)); got != 30 {
		t.Errorf("dirty page cleaned: %d bands, want 30", got)
	}
	skewed := textPage(2, true)
	if before := inkRowBands(skewed); before >= 30 {
		t.Fatalf("skewed page already %d bands; fixture does not fuse", before)
	}
	if got := inkRowBands(preprocessScan(skewed, 300)); got != 30 {
		t.Errorf("skewed dirty page cleaned: %d bands, want 30", got)
	}
}

// The skew estimate finds a turned page's angle and leaves a level
// page level (rotating it would only blur).
func TestSkewAngle(t *testing.T) {
	for _, want := range []float64{0, 1, 2, -1.5} {
		img := textPage(want, false)
		ink := inkOf(img, 128)
		got := skewAngle(ink, img.Bounds().Dx(), img.Bounds().Dy())
		if want == 0 && got != 0 {
			t.Errorf("level page: skew %v, want 0", got)
		}
		if want != 0 && math.Abs(got-want) > 0.3 {
			t.Errorf("page turned %v°: skew %v", want, got)
		}
	}
}

// A tall, narrow scan (a receipt, a column cut from a page) must
// not panic the skew estimate: its row histogram is offset by the
// width, and height beyond twice the width ran off the low end.
func TestSkewAngleTallNarrow(t *testing.T) {
	w, h := 200, 2000
	ink := make([]bool, w*h)
	for y := 50; y+20 < h; y += 70 {
		for yy := y; yy < y+20; yy++ {
			for x := 20; x < w-20; x++ {
				ink[yy*w+x] = true
			}
		}
	}
	if got := skewAngle(ink, w, h); got != 0 {
		t.Errorf("level tall narrow page: skew %v, want 0", got)
	}
}

// A page with no ink/paper contrast is returned as it came: there
// is nothing to clean by, and binarising noise invents text.
func TestPreprocessScanBlank(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 800, 1000))
	for i := range img.Pix {
		img.Pix[i] = 240
	}
	if got := preprocessScan(img, 300); got != image.Image(img) {
		t.Errorf("blank page changed: %T", got)
	}
}

// Spot prediction: a filled blob of letter-body size standing
// clear of text is a spot; the same blob beside a letter, a
// period on the baseline and a dot over a stem are punctuation
// and letter parts, and stand.
func TestDespeckleSpots(t *testing.T) {
	w, h := 1200, 800
	img := image.NewGray(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	bar := func(x, y, bw, bh int) {
		for yy := y; yy < y+bh; yy++ {
			for xx := x; xx < x+bw; xx++ {
				img.SetGray(xx, yy, color.Gray{0})
			}
		}
	}
	for line := 0; line < 6; line++ { // letter-height bars, 40px
		for word := 0; word < 5; word++ {
			bar(200+word*150, 150+line*100, 90, 40)
		}
	}
	bar(100, 100, 20, 20)  // isolated spot, far from text
	bar(1050, 700, 18, 18) // isolated spot below the text
	bar(294, 180, 10, 10)  // a period, beside its word
	bar(320, 130, 10, 10)  // a dot over a stem's place, close above
	bar(900, 150, 20, 20)  // a blob beside text: kept, could be punctuation
	clean := preprocessScan(img, 300)
	inkAt := func(x, y int) bool {
		return color.GrayModel.Convert(clean.At(x, y)).(color.Gray).Y < 128
	}
	if inkAt(110, 110) || inkAt(1059, 709) {
		t.Errorf("isolated spots survived cleaning")
	}
	if !inkAt(299, 185) || !inkAt(325, 135) || !inkAt(910, 160) {
		t.Errorf("punctuation or near-text blob eaten by cleaning")
	}
	if !inkAt(245, 170) {
		t.Errorf("text eaten by cleaning")
	}
}
