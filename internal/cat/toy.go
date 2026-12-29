package cat

import (
	"image"
	"image/color"
	"math"
)

// Toy kinds. The companion cycles through them at each new play session.
const (
	ToyYarn = iota
	ToyBall
	ToyBubbles
)

// DrawToy draws a yarn ball, kept for callers that do not choose a kind.
func DrawToy(dst *image.RGBA, anchor image.Point, height int, phase float64) {
	DrawToyKind(dst, anchor, height, phase, ToyYarn)
}

// DrawToyKind draws a toy near the resting companion. anchor is the screen
// position of the animal's feet, height its drawn size and phase elapsed
// seconds since the toy appeared. The destination image is premultiplied RGBA.
func DrawToyKind(dst *image.RGBA, anchor image.Point, height int, phase float64, kind int) {
	switch kind {
	case ToyBall:
		drawBall(dst, anchor, height, phase)
		return
	case ToyBubbles:
		drawBubbles(dst, anchor, height, phase)
		return
	}
	if dst == nil || height <= 0 {
		return
	}
	h := float64(height)
	r := math.Max(2.5, h*.15)
	// The ball rolls gently from side to side in front of the animal, with a
	// small bounce. It stays in the lower part of the 2h x 2h frame.
	cx := float64(anchor.X) + .78*h*math.Sin(phase*1.35)
	cy := float64(anchor.Y) + .34*h - math.Abs(math.Sin(phase*2.7))*.10*h
	// Soft shadow on the ground.
	shc := color.NRGBA{0, 0, 0, 70}
	for y := int(cy + r*.45); y <= int(cy+r*.95); y++ {
		for x := int(cx - r*1.15); x <= int(cx+r*1.15); x++ {
			dx, dy := (float64(x)-cx)/(r*1.15), (float64(y)-(cy+r*.72))/(r*.28)
			if dx*dx+dy*dy <= 1 {
				blendPixel(dst, x, y, shc, .35)
			}
		}
	}
	// Trailing thread, a loose curve behind the ball.
	thread := color.NRGBA{214, 120, 110, 255}
	turn := phase * 2.2
	for i := 0; i < int(r*3.2); i++ {
		t := float64(i) / (r * 3.2)
		tx := cx - t*r*2.6 - math.Cos(turn)*r*.4
		ty := cy + r*.85 + math.Sin(t*5+phase*1.4)*r*.38*(1-t)
		dot(dst, int(math.Round(tx)), int(math.Round(ty)), max(1, int(math.Round(r*.10))), thread)
	}
	// Yarn ball: shaded sphere with curved strands.
	base := color.NRGBA{224, 132, 120, 255}
	light := color.NRGBA{248, 186, 170, 255}
	shade := color.NRGBA{164, 86, 86, 255}
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			dx, dy := float64(x)+.5-cx, float64(y)+.5-cy
			d := math.Hypot(dx, dy)
			if d > r+.5 {
				continue
			}
			cov := clamp(r+.5-d, 0, 1)
			nx, ny := dx/r, dy/r
			// Light from the upper left.
			l := clamp(.72-.42*nx-.46*ny, 0, 1)
			c := mixColor(shade, base, light, l)
			// Strands wrap around the ball; the angle turns with the roll.
			ang := math.Atan2(ny, nx)
			stripe := math.Sin(ang*5+turn) * math.Cos((ny+phase*.35)*7)
			if stripe > .74 {
				c = mixRGBA(c, color.NRGBA{255, 224, 206, 255}, .55)
			}
			blendPixel(dst, x, y, c, cov)
		}
	}
	// Small tail knot on top.
	knot := color.NRGBA{238, 154, 140, 255}
	dot(dst, int(cx+r*.28), int(cy-r*.92), max(1, int(r*.22)), knot)
}

func mixColor(shade, base, light color.NRGBA, t float64) color.NRGBA {
	// Dark at the bottom, light at the top.
	if t < .5 {
		return mixRGBA(shade, base, t*2)
	}
	return mixRGBA(base, light, (t-.5)*2)
}

func mixRGBA(a, b color.NRGBA, t float64) color.NRGBA {
	t = clamp(t, 0, 1)
	return color.NRGBA{
		uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		a.A,
	}
}

func dot(dst *image.RGBA, cx, cy, r int, c color.NRGBA) {
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r {
				blendPixel(dst, x, y, c, 1)
			}
		}
	}
}

func blendPixel(dst *image.RGBA, x, y int, c color.NRGBA, alpha float64) {
	if !image.Pt(x, y).In(dst.Rect) {
		return
	}
	a := float64(c.A) / 255 * clamp(alpha, 0, 1)
	if a <= 0 {
		return
	}
	i := dst.PixOffset(x, y)
	// Premultiplied RGBA destination and source.
	sr, sg, sb := float64(c.R)*a, float64(c.G)*a, float64(c.B)*a
	da := float64(dst.Pix[i+3]) / 255
	inv := 1 - a
	dst.Pix[i+0] = uint8(clamp(sr+float64(dst.Pix[i+0])*inv, 0, 255))
	dst.Pix[i+1] = uint8(clamp(sg+float64(dst.Pix[i+1])*inv, 0, 255))
	dst.Pix[i+2] = uint8(clamp(sb+float64(dst.Pix[i+2])*inv, 0, 255))
	dst.Pix[i+3] = uint8(clamp((a+da*inv)*255, 0, 255))
}

func drawBall(dst *image.RGBA, anchor image.Point, height int, phase float64) {
	if dst == nil || height <= 0 {
		return
	}
	h := float64(height)
	r := math.Max(2.5, h*.13)
	cx := float64(anchor.X) + .78*h*math.Sin(phase*1.5)
	// Bounce on the ground line in front of the animal.
	bounce := math.Abs(math.Sin(phase*3.2)) * .22 * h
	cy := float64(anchor.Y) + .34*h - bounce
	shc := color.NRGBA{0, 0, 0, 70}
	for y := int(cy + r*.45); y <= int(cy+r*1.15); y++ {
		for x := int(cx - r*1.15); x <= int(cx+r*1.15); x++ {
			dx, dy := (float64(x)-cx)/(r*1.15), (float64(y)-(cy+r*.72))/(r*.28)
			if dx*dx+dy*dy <= 1 {
				blendPixel(dst, x, y, shc, .35)
			}
		}
	}
	base := color.NRGBA{86, 168, 232, 255}
	light := color.NRGBA{196, 228, 255, 255}
	shade := color.NRGBA{40, 98, 170, 255}
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			dx, dy := float64(x)+.5-cx, float64(y)+.5-cy
			d := math.Hypot(dx, dy)
			if d > r+.5 {
				continue
			}
			cov := clamp(r+.5-d, 0, 1)
			l := clamp(.72-.42*(dx/r)-.46*(dy/r), 0, 1)
			c := mixColor(shade, base, light, l)
			// A pale curved stripe moves as the ball bounces.
			stripe := math.Sin(math.Atan2(dy, dx)*2 + phase*4)
			if math.Abs(dx/r)+math.Abs(dy/r) < .62 && stripe > -.2 {
				c = mixRGBA(c, color.NRGBA{250, 250, 250, 255}, .5)
			}
			blendPixel(dst, x, y, c, cov)
		}
	}
}

func drawBubbles(dst *image.RGBA, anchor image.Point, height int, phase float64) {
	if dst == nil || height <= 0 {
		return
	}
	h := float64(height)
	for i := 0; i < 5; i++ {
		fi := float64(i)
		r := math.Max(2, h*(.055+.022*math.Sin(fi*2.1+1)))
		cx := float64(anchor.X) + .55*h*math.Sin(phase*(.8+.13*fi)+fi*1.7)
		cy := float64(anchor.Y) + .28*h - math.Mod(phase*(.28+.06*fi)+fi*.23, 1.0)*.72*h
		alpha := .55 * math.Sin(math.Pi*math.Mod(phase*(.28+.06*fi)+fi*.23, 1.0))
		if alpha <= .02 {
			continue
		}
		fill := color.NRGBA{190, 230, 255, 255}
		edge := color.NRGBA{120, 185, 240, 255}
		for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
			for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
				dx, dy := float64(x)+.5-cx, float64(y)+.5-cy
				d := math.Hypot(dx, dy)
				if d > r+.5 {
					continue
				}
				cov := clamp(r+.5-d, 0, 1)
				ring := clamp(1-(r-d)/math.Max(1, r*.28), 0, 1)
				c := mixRGBA(fill, edge, ring)
				blendPixel(dst, x, y, c, cov*alpha)
				// Small white highlight at the upper left.
				hx, hy := dx+r*.35, dy+r*.35
				if hx*hx+hy*hy < (r*.22)*(r*.22) {
					blendPixel(dst, x, y, color.NRGBA{255, 255, 255, 255}, cov*alpha*1.5)
				}
			}
		}
	}
}

// ToyTile draws a placed toy on a transparent tile. The returned image and
// anchor point let the desktop place the toy at fixed screen coordinates.
func ToyTile(height int, phase float64, kind int) (*image.RGBA, image.Point) {
	if height <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1)), image.Point{}
	}
	h := float64(height)
	w := int(math.Ceil(h * 2.4))
	ht := int(math.Ceil(h * 1.6))
	tile := image.NewRGBA(image.Rect(0, 0, max(1, w), max(1, ht)))
	anchor := image.Pt(w/2, int(math.Round(h*.9)))
	DrawToyKind(tile, anchor, height, phase, kind)
	return tile, anchor
}
