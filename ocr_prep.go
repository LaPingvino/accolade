// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image"
	"image/color"
	"math"
	"slices"
)

// Scan preprocessing for every OCR backend (tesseract, the built-in
// tompouce, prose and screenplay alike): a dirty, spotty, slightly
// skewed page is cleaned before any engine reads it, because the
// engines' line finding is ink projection — speckle between lines
// bridges the gaps projection needs, and a degree or two of skew
// makes neighbouring lines overlap in projection and fuse into one
// band. Measured on a 112-page typewritten scan (300 dpi, 1-bit,
// binder holes, spots): six sampled pages read 84 words raw and
// 643 after this cleaning; a clean fixture read the same words
// before and after.
//
// What it does, in order:
//   - binarise at an adaptive threshold (paper is the median
//     luminance, ink the dark core; their midpoint, capped at
//     mid-grey) — grey, dirty paper thresholds by its own paper,
//     not by a fixed level. Contrast under 40 levels is left
//     alone: there is no ink/paper distinction to clean by.
//   - despeckle: ink components no bigger than a punctuation
//     speck at this resolution (30 px at 300 dpi, scaled by dpi²)
//     are paper spots, not text. A period at 300 dpi is bigger.
//     Bigger spots are predicted by shape and place: a filled
//     blob no wider or taller than a letter's body, standing a
//     letter-height clear of any text, is a spot seen as a
//     character (~, @, °) — punctuation and diacritics always
//     stand close to their letter, so isolation is what keeps
//     them safe.
//   - deskew: the angle maximising row-projection variance over
//     ±3°, applied only when it clearly wins (score ratio ≥1.08);
//     a small rotation of a nearly level page blurs more than it
//     straightens, measured. Then despeckle again: rotation
//     re-thresholds edge pixels into new specks.
//
// The result is a clean black-on-white image of the same size, so
// word boxes still mean what they meant. It sits inside the OCR
// cache (ocr_cache.go): the cache key is the original page, the
// stored reading is of the cleaned page, and the key's version
// names the cleaning so a better cleaning re-reads.
func preprocessScan(img image.Image, dpi float64) image.Image {
	b := img.Bounds()
	if b.Dx() < 50 || b.Dy() < 50 {
		return img
	}
	if dpi <= 0 {
		// a scan's width over a page's width, roughly: enough to
		// scale the speck size
		dpi = math.Min(600, math.Max(150, float64(b.Dx())/8.5))
	}
	gray, paper, core := scanGray(img)
	if paper-core < 40 {
		return img // no ink/paper contrast to clean by
	}
	thresh := (paper + core) / 2
	if thresh > 128 {
		thresh = 128
	}
	ink := inkOf(gray, thresh)
	maxSpeck := int(30 * (dpi / 300) * (dpi / 300))
	if maxSpeck < 3 {
		maxSpeck = 3
	}
	// spots are whitened in the grey page, not binarised away with
	// everything else: a clean scan's anti-aliased strokes read
	// worse binarised (measured: the scanned fixture's "Just" and
	// "biscuit" broke), and the engines threshold for themselves.
	whitenSpecks(gray, ink, maxSpeck)
	if ang := skewAngle(ink, b.Dx(), b.Dy()); ang != 0 {
		gray = rotateGray(gray, -ang)
		ink = inkOf(gray, thresh)
		whitenSpecks(gray, ink, maxSpeck)
	}
	return gray
}

// scanGray is img as grey levels with its paper (median luminance)
// and ink core (0.1th percentile) levels.
func scanGray(img image.Image) (gray *image.Gray, paper, core int) {
	b := img.Bounds()
	gray = image.NewGray(b)
	var hist [256]int
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			v := color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y
			gray.SetGray(x, y, color.Gray{v})
			hist[v]++
		}
	}
	pct := func(frac float64) int {
		want := int(frac * float64(b.Dx()*b.Dy()))
		cum := 0
		for v, c := range hist {
			cum += c
			if cum >= want {
				return v
			}
		}
		return 255
	}
	return gray, pct(0.5), pct(0.001)
}

func inkOf(gray *image.Gray, thresh int) []bool {
	b := gray.Bounds()
	ink := make([]bool, b.Dx()*b.Dy())
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			ink[y*b.Dx()+x] = int(gray.GrayAt(b.Min.X+x, b.Min.Y+y).Y) < thresh
		}
	}
	return ink
}

func inkImage(ink []bool, b image.Rectangle) *image.Gray {
	out := image.NewGray(b)
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			v := uint8(255)
			if ink[y*b.Dx()+x] {
				v = 0
			}
			out.SetGray(b.Min.X+x, b.Min.Y+y, color.Gray{v})
		}
	}
	return out
}

// whitenSpecks whitens the speck components of ink in gray and
// clears them from ink.
func whitenSpecks(gray *image.Gray, ink []bool, maxSize int) {
	b := gray.Bounds()
	before := make([]bool, len(ink))
	copy(before, ink)
	despeckleInk(ink, b.Dx(), b.Dy(), maxSize)
	for i, was := range before {
		if was && !ink[i] {
			gray.SetGray(b.Min.X+i%b.Dx(), b.Min.Y+i/b.Dx(), color.Gray{255})
		}
	}
}

// despeckleInk removes ink components of at most maxSize pixels
// (8-connected): paper spots and scanner dust. Punctuation is
// bigger at any scan resolution this scales for. It also removes
// predicted spots: filled blobs of letter-body size or smaller
// standing isolated from text (see preprocessScan).
func despeckleInk(ink []bool, w, h, maxSize int) {
	type comp struct {
		pix    []int
		x0, y0 int
		x1, y1 int // exclusive
	}
	seen := make([]bool, w*h)
	var stack []int
	var comps []comp
	for i, v := range ink {
		if !v || seen[i] {
			continue
		}
		c := comp{x0: w, y0: h}
		stack = append(stack[:0], i)
		seen[i] = true
		for len(stack) > 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			c.pix = append(c.pix, p)
			px, py := p%w, p/w
			c.x0, c.y0 = min(c.x0, px), min(c.y0, py)
			c.x1, c.y1 = max(c.x1, px+1), max(c.y1, py+1)
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := px+dx, py+dy
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					if n := ny*w + nx; ink[n] && !seen[n] {
						seen[n] = true
						stack = append(stack, n)
					}
				}
			}
		}
		comps = append(comps, c)
	}
	// the letter body's height: the median height of components
	// too big to be specks
	var heights []int
	for _, c := range comps {
		if len(c.pix) > maxSize {
			heights = append(heights, c.y1-c.y0)
		}
	}
	body := 0
	if len(heights) > 0 {
		slices.Sort(heights)
		body = heights[len(heights)/2]
	}
	isSpot := func(ci int, c comp) bool {
		if len(c.pix) <= maxSize {
			return true
		}
		if body == 0 {
			return false
		}
		cw, ch := c.x1-c.x0, c.y1-c.y0
		// a filled blob no bigger than a letter's body
		if cw*5 > body*3 || ch*5 > body*3 || len(c.pix)*20 < cw*ch*9 {
			return false
		}
		// standing a letter-height clear of any text: the gap
		// to the nearest component that is not itself a speck
		for oi, o := range comps {
			if oi == ci || len(o.pix) <= maxSize {
				continue
			}
			gapX := max(o.x0-c.x1, c.x0-o.x1)
			gapY := max(o.y0-c.y1, c.y0-o.y1)
			if gapX <= body && gapY <= body {
				return false // close to text: punctuation, a diacritic, a letter part
			}
		}
		return true
	}
	for ci, c := range comps {
		if isSpot(ci, c) {
			for _, p := range c.pix {
				ink[p] = false
			}
		}
	}
}

// skewAngle is the page's skew in degrees, clockwise positive, by
// the angle whose row projection is sharpest (sum of squared row
// ink counts over rotated ink points, sampled every second pixel).
// 0 when no angle clearly beats level: rotating a nearly level
// page blurs it for nothing.
func skewAngle(ink []bool, w, h int) float64 {
	const step = 2
	var xs, ys []float64
	cx, cy := float64(w)/2, float64(h)/2
	for y := 0; y < h; y += step {
		for x := 0; x < w; x += step {
			if ink[y*w+x] {
				xs = append(xs, float64(x)-cx)
				ys = append(ys, float64(y)-cy)
			}
		}
	}
	if len(xs) < 500 {
		return 0
	}
	score := func(deg float64) float64 {
		rad := deg * math.Pi / 180
		s, c := math.Sin(rad), math.Cos(rad)
		// coordinates are full-resolution, sampled every step
		// pixels: bin rows at the sampled scale. A rotated row
		// coordinate reaches half the page's extent across the
		// turn, either way: offset by that, not by the width
		// (a tall narrow page ran off the histogram's low end).
		ext := (math.Abs(float64(h)*c) + math.Abs(float64(w)*s)) / 2
		off := int(ext/step) + 2
		hist := make([]int, 2*off+1)
		for i := range xs {
			hist[int((ys[i]*c-xs[i]*s)/step)+off]++
		}
		total := 0.0
		for _, n := range hist {
			total += float64(n * n)
		}
		return total
	}
	best, bestScore := 0.0, score(0)
	base := bestScore
	for deg := -3.0; deg <= 3.001; deg += 0.2 {
		if s := score(deg); s > bestScore {
			best, bestScore = deg, s
		}
	}
	for deg := best - 0.2; deg <= best+0.201; deg += 0.05 {
		if s := score(deg); s > bestScore {
			best, bestScore = deg, s
		}
	}
	if bestScore < base*1.08 {
		return 0
	}
	return best
}

// rotateGray rotates a grey image by deg degrees clockwise about
// its centre, bilinear, white where the page turns away.
func rotateGray(g *image.Gray, deg float64) *image.Gray {
	b := g.Bounds()
	out := image.NewGray(b)
	rad := deg * math.Pi / 180
	s, c := math.Sin(rad), math.Cos(rad)
	cx, cy := float64(b.Dx())/2, float64(b.Dy())/2
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			sx := dx*c + dy*s + cx
			sy := -dx*s + dy*c + cy
			out.SetGray(b.Min.X+x, b.Min.Y+y, color.Gray{bilinearGray(g, sx+float64(b.Min.X), sy+float64(b.Min.Y))})
		}
	}
	return out
}

func bilinearGray(g *image.Gray, x, y float64) uint8 {
	b := g.Bounds()
	x0, y0 := int(x), int(y)
	if x < float64(b.Min.X) || y < float64(b.Min.Y) || x0+1 >= b.Max.X || y0+1 >= b.Max.Y {
		return 255
	}
	fx, fy := x-float64(x0), y-float64(y0)
	v := func(xx, yy int) float64 { return float64(g.GrayAt(xx, yy).Y) }
	top := v(x0, y0)*(1-fx) + v(x0+1, y0)*fx
	bot := v(x0, y0+1)*(1-fx) + v(x0+1, y0+1)*fx
	return uint8(top*(1-fy) + bot*fy + 0.5)
}
