package cat

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
)

// MarkerColor parses "#rrggbb". Bad values fall back to the default pink.
func MarkerColor(text string) color.NRGBA {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "#") && len(text) == 7 {
		if n, err := strconv.ParseUint(text[1:], 16, 32); err == nil {
			return color.NRGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}
		}
	}
	return color.NRGBA{0xff, 0x4d, 0x8d, 255}
}

// ValidMarkerColor reports whether text is a supported #rrggbb colour.
func ValidMarkerColor(text string) bool {
	if strings.HasPrefix(text, "#") && len(text) == 7 {
		_, err := strconv.ParseUint(text[1:], 16, 32)
		return err == nil
	}
	return false
}

type markerLayer struct {
	inside func(x, y float64) bool
	col    color.NRGBA
}

func premul(c color.NRGBA) color.RGBA {
	a := uint32(c.A)
	return color.RGBA{uint8(uint32(c.R) * a / 255), uint8(uint32(c.G) * a / 255), uint8(uint32(c.B) * a / 255), c.A}
}

func insideEllipse(x, y, cx, cy, rx, ry float64) bool {
	dx, dy := (x-cx)/rx, (y-cy)/ry
	return dx*dx+dy*dy <= 1
}

// MarkerImage draws a small click marker centred on its square canvas.
// Supported kinds are "dot", "ring" and "paw". Other kinds return nil.
func MarkerImage(kind string, size int, hex string) *image.RGBA {
	size = max(6, min(64, size))
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	tint := MarkerColor(hex)
	white := color.NRGBA{255, 255, 255, 255}
	shadow := color.NRGBA{0, 0, 0, 95}
	c := float64(size) / 2
	n := float64(size)
	var layers []markerLayer
	switch kind {
	case "dot":
		r := n * .29
		layers = []markerLayer{
			{func(x, y float64) bool { return math.Hypot(x-c, y-c-.7) <= r+1.7 }, shadow},
			{func(x, y float64) bool { return math.Hypot(x-c, y-c) <= r+1.1 }, white},
			{func(x, y float64) bool { return math.Hypot(x-c, y-c) <= r }, tint},
		}
	case "ring":
		ro := n * .37
		ri := ro - max(2.2, n*.16)
		layers = []markerLayer{
			{func(x, y float64) bool { d := math.Hypot(x-c, y-c); return d <= ro+2.0 && d >= ri-2.0 }, shadow},
			{func(x, y float64) bool { d := math.Hypot(x-c, y-c); return d <= ro+1.1 && d >= ri-1.1 }, white},
			{func(x, y float64) bool { d := math.Hypot(x-c, y-c); return d <= ro && d >= ri }, tint},
		}
	case "paw":
		ell := []struct{ cx, cy, rx, ry float64 }{
			{c, c + n*.17, n * .25, n * .18},
			{c - n*.28, c - n*.12, n * .095, n * .13},
			{c - n*.10, c - n*.28, n * .095, n * .14},
			{c + n*.10, c - n*.28, n * .095, n * .14},
			{c + n*.28, c - n*.12, n * .095, n * .13},
		}
		anyIn := func(grow float64) func(float64, float64) bool {
			return func(x, y float64) bool {
				for _, e := range ell {
					if insideEllipse(x, y, e.cx, e.cy, e.rx+grow, e.ry+grow) {
						return true
					}
				}
				return false
			}
		}
		layers = []markerLayer{
			{func(x, y float64) bool { return anyIn(1.0)(x, y+.7) }, shadow},
			{anyIn(max(.8, n*.055)), white},
			{anyIn(0), tint},
		}
	default:
		return nil
	}
	// Four samples per axis give soft edges without a separate drawing library.
	const ss = 4
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var acc [4]float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					x := float64(px) + (float64(sx)+.5)/ss
					y := float64(py) + (float64(sy)+.5)/ss
					out := [4]float64{}
					for _, l := range layers {
						if !l.inside(x, y) {
							continue
						}
						lc := premul(l.col)
						a := float64(lc.A) / 255
						ch := [3]uint8{lc.R, lc.G, lc.B}
						for i := 0; i < 3; i++ {
							out[i] = float64(ch[i]) + out[i]*(1-a)
						}
						out[3] = float64(lc.A) + out[3]*(1-a)
					}
					for i := range acc {
						acc[i] += out[i]
					}
				}
			}
			const samples = ss * ss
			off := img.PixOffset(px, py)
			img.Pix[off] = uint8(math.Round(acc[0] / samples))
			img.Pix[off+1] = uint8(math.Round(acc[1] / samples))
			img.Pix[off+2] = uint8(math.Round(acc[2] / samples))
			img.Pix[off+3] = uint8(math.Round(acc[3] / samples))
		}
	}
	return img
}
