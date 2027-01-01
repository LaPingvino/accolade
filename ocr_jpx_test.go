// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"fmt"
	"image/color"
	"os"
	"testing"

	"github.com/LaPingvino/inquire/pdfparse"
	"github.com/LaPingvino/inquire/pdfread"
)

// A JPXDecode (JPEG 2000) scan decodes, and a layered scan's 1-bit
// SMask reads as ink on paper: the Internet Archive MRC shape that
// read as white on black (0 OCR lines) before the InQuire bump.
// testdata/jpx.pdf is synthetic (OpenJPEG via Pillow, as Lexington's).
func TestJPXAndSMaskScansRead(t *testing.T) {
	f, r, err := pdfparse.Open("testdata/jpx.pdf")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if r.NumPage() != 2 {
		t.Fatalf("%d pages, want 2", r.NumPage())
	}
	for i := 1; i <= 2; i++ {
		img, err := pdfread.PageImage(r.Page(i))
		if err != nil {
			t.Fatalf("page %d: %v", i, err)
		}
		if b := img.Bounds(); b.Dx() != 850 || b.Dy() != 400 {
			t.Fatalf("page %d bounds %v, want 850x400", i, b)
		}
		var sum, dark, n int
		for y := 0; y < 400; y++ {
			for x := 0; x < 850; x++ {
				g := color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y
				sum += int(g)
				n++
				if g < 128 {
					dark++
				}
			}
		}
		if mean := float64(sum) / float64(n); mean < 200 {
			t.Errorf("page %d mean luminance %.1f, want a mostly-white page", i, mean)
		}
		if dark < 1000 {
			t.Errorf("page %d has %d dark pixels, want the text and bars", i, dark)
		}
	}

	// The MRC shape: a JPX foreground through a 1-bit SMask, ink in
	// columns 2 and 3. In a mask 0 is transparent (paper) and 1
	// opaque (ink), through the Decode array either way.
	for _, tc := range []struct {
		name   string
		decode string
		row    []byte
	}{
		{"default Decode", "", []byte{0x30, 0x00}},
		{"Decode [1 0]", "/Decode [1 0]", []byte{0xcf, 0xff}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := mrcScanPDF(tc.decode, bytes.Repeat(tc.row, 8))
			rd, err := pdfparse.NewReader(bytes.NewReader(data), int64(len(data)))
			if err != nil {
				t.Fatal(err)
			}
			img, err := pdfread.PageImage(rd.Page(1))
			if err != nil {
				t.Fatal(err)
			}
			gray := func(x, y int) uint8 {
				return color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y
			}
			if g := gray(0, 0); g != 255 {
				t.Errorf("paper pixel is %d, want 255 (white)", g)
			}
			if g := gray(2, 0); g != 0 {
				t.Errorf("ink pixel is %d, want 0 (black)", g)
			}
		})
	}
	if _, err := os.Stat("testdata/jpx.pdf"); err != nil {
		t.Fatal(err)
	}
}

func mrcScanPDF(decode string, mask []byte) []byte {
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 16 8] /Resources << /XObject << /Im0 4 0 R >> >> >>",
		"<< /Type /XObject /Subtype /Image /Width 16 /Height 8 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /JPXDecode /SMask 5 0 R /Length 4 >>\nstream\nxxxx\nendstream",
		fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 16 /Height 8 /ColorSpace /DeviceGray /BitsPerComponent 1 %s /Length %d >>\nstream\n%s\nendstream",
			decode, len(mask), mask),
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offs := make([]int, len(objs))
	for i, o := range objs {
		offs[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}
