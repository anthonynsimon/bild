package transform

import (
	"image"
	"testing"

	"github.com/anthonynsimon/bild/util"
)

// benchResult is used to avoid having the compiler optimize the benchmark code calls
var benchResult interface{}

func BenchmarkTranslate(b *testing.B) {
	img := image.NewRGBA(image.Rect(0, 0, 1024, 1024))
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		benchResult = Translate(img, 512, 512)
	}
}

func TestTranslate(t *testing.T) {
	cases := []struct {
		name     string
		dx       int
		dy       int
		img      *image.RGBA
		expected *image.RGBA
	}{
		{
			name: "empty with translation",
			dx:   2,
			dy:   2,
			img: &image.RGBA{
				Stride: 0,
				Rect:   image.Rect(0, 0, 0, 0),
				Pix:    []uint8{},
			},
			expected: &image.RGBA{
				Stride: 0,
				Rect:   image.Rect(0, 0, 0, 0),
				Pix:    []uint8{},
			},
		},
		{
			name: "empty no translation",
			dx:   0,
			dy:   0,
			img: &image.RGBA{
				Stride: 0,
				Rect:   image.Rect(0, 0, 0, 0),
				Pix:    []uint8{},
			},
			expected: &image.RGBA{
				Stride: 0,
				Rect:   image.Rect(0, 0, 0, 0),
				Pix:    []uint8{},
			},
		},
		{
			name: "no translation",
			dx:   0,
			dy:   0,
			img: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0xFF, 0xFF, 0xFF, 0xFF, 0x40, 0x40, 0x40, 0xFF,
					0x80, 0x80, 0x80, 0xFF, 0x20, 0x20, 0x20, 0xFF,
				},
			},
			expected: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0xFF, 0xFF, 0xFF, 0xFF, 0x40, 0x40, 0x40, 0xFF,
					0x80, 0x80, 0x80, 0xFF, 0x20, 0x20, 0x20, 0xFF,
				},
			},
		},
		{
			name: "dx +1",
			dx:   1,
			dy:   0,
			img: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0xFF, 0xFF, 0xFF, 0xFF, 0x40, 0x40, 0x40, 0xFF,
					0x80, 0x80, 0x80, 0xFF, 0x20, 0x20, 0x20, 0xFF,
				},
			},
			expected: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0x00, 0x00, 0x00, 0x00, 0xFF, 0xFF, 0xFF, 0xFF,
					0x00, 0x00, 0x00, 0x00, 0x80, 0x80, 0x80, 0xFF,
				},
			},
		},
		{
			name: "dy +1",
			dx:   0,
			dy:   1,
			img: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0xFF, 0xFF, 0xFF, 0xFF, 0x40, 0x40, 0x40, 0xFF,
					0x80, 0x80, 0x80, 0xFF, 0x20, 0x20, 0x20, 0xFF,
				},
			},
			expected: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0x80, 0x80, 0x80, 0xFF, 0x20, 0x20, 0x20, 0xFF,
					0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
				},
			},
		},
		{
			name: "dx +1 dy +1",
			dx:   1,
			dy:   1,
			img: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0xFF, 0xFF, 0xFF, 0xFF, 0x40, 0x40, 0x40, 0xFF,
					0x80, 0x80, 0x80, 0xFF, 0x20, 0x20, 0x20, 0xFF,
				},
			},
			expected: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0x00, 0x00, 0x00, 0x00, 0x80, 0x80, 0x80, 0xFF,
					0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
				},
			},
		},
		{
			name: "dx -1",
			dx:   -1,
			dy:   0,
			img: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0xFF, 0xFF, 0xFF, 0xFF, 0x40, 0x40, 0x40, 0xFF,
					0x80, 0x80, 0x80, 0xFF, 0x20, 0x20, 0x20, 0xFF,
				},
			},
			expected: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0x40, 0x40, 0x40, 0xFF, 0x00, 0x00, 0x00, 0x00,
					0x20, 0x20, 0x20, 0xFF, 0x00, 0x00, 0x00, 0x00,
				},
			},
		},
		{
			name: "dy -3",
			dx:   0,
			dy:   -3,
			img: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0xFF, 0xFF, 0xFF, 0xFF, 0x40, 0x40, 0x40, 0xFF,
					0x80, 0x80, 0x80, 0xFF, 0x20, 0x20, 0x20, 0xFF,
				},
			},
			expected: &image.RGBA{
				Stride: 2 * 4,
				Rect:   image.Rect(0, 0, 2, 2),
				Pix: []uint8{
					0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
					0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
				},
			},
		},
	}

	for _, c := range cases {
		result := Translate(c.img, c.dx, c.dy)
		if !util.RGBAImageEqual(result, c.expected) {
			t.Errorf("%s:\nexpected:%v\nactual:%v", "Translate "+c.name, util.RGBAToString(c.expected), util.RGBAToString(result))
		}
	}
}

func TestTranslateSubImage(t *testing.T) {
	parent := image.NewRGBA(image.Rect(0, 0, 6, 5))
	src := parent.SubImage(image.Rect(1, 1, 5, 4)).(*image.RGBA)
	for y := 1; y < 4; y++ {
		for x := 1; x < 5; x++ {
			src.Pix[src.PixOffset(x, y)] = byte(10*y + x)
			src.Pix[src.PixOffset(x, y)+3] = 255
		}
	}
	got := Translate(src, 0, 1)
	if got.Bounds() != src.Bounds() {
		t.Fatalf("bounds = %v, want %v", got.Bounds(), src.Bounds())
	}
	for y := 1; y < 4; y++ {
		for x := 1; x < 5; x++ {
			if color, want := got.RGBAAt(x, y), src.RGBAAt(x, y+1); color != want {
				t.Errorf("pixel (%d,%d) = %v, want %v", x, y, color, want)
			}
		}
	}
}
