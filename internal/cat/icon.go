package cat

import (
	"bytes"
	"image"
	"image/png"
	"math"

	"catcursor/internal/zoo"
	"golang.org/x/image/draw"
)

// Icon reuses the 3-D head and eye shader so the small menu and file icons
// follow the same proportions, stroke and coat as the desktop companion.
func Icon(coat Coat, size int) *image.RGBA {
	if i := coat.ZooIndex(); i >= 0 {
		return crop(Frame(zoo.Portrait(i, max(320, size*4))), size)
	}
	n := max(320, size*2)
	r := Renderer{
		width: n, samples: 1, k: float64(n) / 46, cx: float64(n) / 2, cy: float64(n) * .60,
		depth: make([]float32, n*n), part: make([]uint8, n*n), edge: make([]uint8, n*n),
		last: Pose{Coat: coat}, frame: Frame{Image: image.NewRGBA(image.Rect(0, 0, n, n))},
	}
	h := math.Pi * .50
	s, c := math.Sincos(h)
	q := rig{&r, vec{c, s, 0}, vec{-s, c, 0}, vec{0, 0, 1}, vec{}}
	q.face(vec{}, 14.4, -.29, 0, 0, 0)
	r.outline()
	r.composite()
	return crop(r.frame, size)
}

func crop(f Frame, size int) *image.RGBA {
	src := f.Ink
	center := src.Min.Add(src.Max).Div(2)
	a := (max(src.Dx(), src.Dy()) + 6) / 2
	src = image.Rect(center.X-a, center.Y-a, center.X+a, center.Y+a)
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(out, out.Bounds(), f.Image, src, draw.Src, nil)
	return out
}

func PNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func TrayIcon(coat Coat) []byte {
	return PNG(Icon(coat, 64))
}
