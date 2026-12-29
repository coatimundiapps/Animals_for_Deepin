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
	r.seamDepth = float32(2 * r.k)
	r.drawn = image.Rectangle{Min: image.Pt(n, n)}
	q := rig{&r, vec{c, s, 0}, vec{-s, c, 0}, vec{0, 0, 1}, vec{}}
	q.face(vec{}, 14.4, -.29, 0, 0, 0)
	reach := int(math.Ceil(5.6*r.k)) + 4
	figure := r.drawn.Inset(-reach).Intersect(image.Rect(1, 1, n-1, n-1))
	r.outline(figure)
	r.composite(figure)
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

// IconTheme adds a round plate behind the portrait: a light plate for dark
// panels and a dark plate for light panels, so the tray icon stays readable.
func IconTheme(coat Coat, size int, dark bool) *image.RGBA {
	head := Icon(coat, size)
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	cx, cy := float64(size-1)/2, float64(size-1)/2
	radius := float64(size)/2 - .5
	border := math.Max(1.5, float64(size)*.045)
	bg := [3]float64{244, 239, 230}
	edge := [3]float64{201, 191, 174}
	if dark {
		bg = [3]float64{37, 41, 50}
		edge = [3]float64{238, 232, 222}
	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			alpha := clamp(radius+.5-d, 0, 1)
			if alpha <= 0 {
				continue
			}
			t := clamp((radius-d)/border, 0, 1)
			r := edge[0] + (bg[0]-edge[0])*t
			g := edge[1] + (bg[1]-edge[1])*t
			b := edge[2] + (bg[2]-edge[2])*t
			o := out.PixOffset(x, y)
			out.Pix[o] = uint8(r * alpha)
			out.Pix[o+1] = uint8(g * alpha)
			out.Pix[o+2] = uint8(b * alpha)
			out.Pix[o+3] = uint8(255 * alpha)
		}
	}
	margin := max(1, size*8/100)
	dst := image.Rect(margin, margin, size-margin, size-margin)
	draw.CatmullRom.Scale(out, dst, head, head.Bounds(), draw.Over, nil)
	return out
}

func TrayIcon(coat Coat) []byte {
	return PNG(IconTheme(coat, 64, false))
}

func TrayIconTheme(coat Coat, dark bool) []byte {
	return PNG(IconTheme(coat, 64, dark))
}
