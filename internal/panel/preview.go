package panel

import (
	"image"
	"image/draw"
	"math"
	"time"

	"catcursor/internal/cat"
)

// Preview draws the live animal preview shown by the Qt settings window.
// Size and mouse are in device pixels; scale is device pixels per logical unit.
type Preview struct {
	follower cat.Follower
	renderer cat.Renderer
	bg       *image.RGBA
	last     time.Time
}

func (p *Preview) background(size image.Point, scale float64) *image.RGBA {
	img := image.NewRGBA(image.Rectangle{Max: size})
	r := 14 * scale
	for y := 0; y < size.Y; y++ {
		v := float64(y) / float64(size.Y)
		for x := 0; x < size.X; x++ {
			u := float64(x) / float64(size.X)
			off := y*img.Stride + x*4
			img.Pix[off+0] = uint8(248 - 24*u - 3*v)
			img.Pix[off+1] = uint8(240 - 5*u - 4*v)
			img.Pix[off+2] = uint8(223 + 3*u - 5*v)
			img.Pix[off+3] = 255
		}
	}
	// Round the four corners with a soft alpha edge.
	for _, c := range [][2]float64{{0, 0}, {float64(size.X), 0}, {0, float64(size.Y)}, {float64(size.X), float64(size.Y)}} {
		sx, sy := 1.0, 1.0
		if c[0] == 0 {
			sx = -1
		}
		if c[1] == 0 {
			sy = -1
		}
		cx, cy := c[0]+sx*r, c[1]+sy*r
		for y := max(0, int(cy-r)); y < min(size.Y, int(cy+r)+1); y++ {
			for x := max(0, int(cx-r)); x < min(size.X, int(cx+r)+1); x++ {
				// Inside the corner square only.
				if (c[0] == 0) != (float64(x) < cx) || (c[1] == 0) != (float64(y) < cy) {
					continue
				}
				d := math.Hypot(float64(x)+.5-cx, float64(y)+.5-cy)
				a := math.Max(0, math.Min(1, r+.5-d))
				off := y*img.Stride + x*4
				img.Pix[off+3] = uint8(a * 255)
				img.Pix[off+0] = uint8(float64(img.Pix[off+0]) * a)
				img.Pix[off+1] = uint8(float64(img.Pix[off+1]) * a)
				img.Pix[off+2] = uint8(float64(img.Pix[off+2]) * a)
			}
		}
	}
	return img
}

// Draw renders one preview frame. The returned image is premultiplied RGBA.
func (p *Preview) Draw(s cat.Settings, size, mouse image.Point, buttons uint8, scale float64, now time.Time) *image.RGBA {
	if size.X < 8 || size.Y < 8 {
		return nil
	}
	if scale <= 0 {
		scale = 1
	}
	if p.bg == nil || p.bg.Rect.Size() != size {
		p.bg = p.background(size, scale)
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	copy(img.Pix, p.bg.Pix)
	dt := now.Sub(p.last).Seconds()
	if dt > 1 || dt <= 0 {
		dt = 1. / 60.
	}
	p.last = now
	preview := image.Rectangle{Max: size}.Inset(int(3 * scale))
	tracking := mouse.In(preview)
	if !tracking {
		margin := int(math.Ceil(36 * scale))
		x := max(margin, min(size.X*44/100, size.X-margin))
		y := max(margin, min(size.Y*86/100, size.Y-margin))
		mouse = image.Pt(x, y)
		buttons = 0
	}
	sc := p.follower.Advance(dt, cat.Sample{Pointer: mouse, Screen: preview, Scale: scale * 1.4, Buttons: buttons, Now: now}, s)
	if s.Seasonal {
		sc.Pose.Accessory = cat.SeasonalAccessory(now)
	}
	sc.Pose.Palette = cat.ColorThemeIndex(s.CoatTheme)
	f := p.renderer.Render(sc.Pose, sc.Height)
	pos := f.Place(sc.Origin, preview)
	target := f.Image.Rect.Add(pos).Intersect(preview)
	draw.Draw(img, target, f.Image, target.Min.Sub(pos), draw.Over)
	if !tracking {
		Arrow(img, mouse, scale*1.04)
	}
	return img
}
