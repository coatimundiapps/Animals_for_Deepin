// Package decor adds optional seasonal accessories and colour themes to a
// rendered frame. It changes pixels only when the caller asks for them.
package decor

import (
	"image"
	"math"
)

const (
	AccessoryNone uint8 = iota
	AccessoryHat
	AccessoryLeaf
)

const (
	PaletteNone uint8 = iota
	PaletteWarm
	PaletteCool
	PalettePastel
	PaletteMono
)

// Apply recolours the frame and draws an accessory over the head. hx, hy and
// hr are the head centre and radius in output pixels. angle rotates the
// accessory with the head, in radians. Ink grows to include the accessory so
// window placement keeps it on screen.
func Apply(img *image.RGBA, ink *image.Rectangle, accessory, palette uint8, hx, hy, hr, angle float64) {
	if palette != PaletteNone {
		recolour(img, palette)
	}
	if accessory == AccessoryNone || ink.Empty() || hr <= 0 {
		return
	}
	switch accessory {
	case AccessoryHat:
		drawHat(img, ink, hx, hy, hr, angle)
	case AccessoryLeaf:
		drawLeaf(img, ink, hx, hy, hr, angle)
	}
}

func recolour(img *image.RGBA, palette uint8) {
	b := img.Rect
	pix := img.Pix
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			o := img.PixOffset(x, y)
			r, g, bl, a := int(pix[o]), int(pix[o+1]), int(pix[o+2]), int(pix[o+3])
			if a == 0 {
				continue
			}
			switch palette {
			case PaletteWarm:
				r = min(255, r+34)
				g = min(255, g+10)
				bl = max(0, bl-24)
			case PaletteCool:
				r = max(0, r-18)
				g = min(255, g+10)
				bl = min(255, bl+34)
			case PalettePastel:
				r = (r*3 + 255) / 4
				g = (g*3 + 255) / 4
				bl = (bl*3 + 255) / 4
			case PaletteMono:
				v := (r*77 + g*150 + bl*29) / 256
				// A little contrast keeps the eyes and outline readable.
				v = max(0, min(255, (v-128)*5/4+128))
				r, g, bl = v, v, v
			}
			// Keep premultiplied RGBA valid for transparent pixels.
			pix[o], pix[o+1], pix[o+2] = byte(min(a, r)), byte(min(a, g)), byte(min(a, bl))
		}
	}
}

func blend(img *image.RGBA, x, y int, r, g, b, cov float64) {
	if cov <= 0 || !image.Pt(x, y).In(img.Rect) {
		return
	}
	if cov > 1 {
		cov = 1
	}
	o := img.PixOffset(x, y)
	dr, dg, db, da := float64(img.Pix[o]), float64(img.Pix[o+1]), float64(img.Pix[o+2]), float64(img.Pix[o+3])
	sr, sg, sb, sa := r*cov, g*cov, b*cov, 255*cov
	keep := 1 - sa/255
	outR, outG, outB, outA := sr+dr*keep, sg+dg*keep, sb+db*keep, sa+da*keep
	img.Pix[o] = byte(math.Round(min(255, outR)))
	img.Pix[o+1] = byte(math.Round(min(255, outG)))
	img.Pix[o+2] = byte(math.Round(min(255, outB)))
	img.Pix[o+3] = byte(math.Round(min(255, outA)))
}

// fill paints pixels in a small box with 2x2 coverage for soft edges.
func fill(img *image.RGBA, box image.Rectangle, inside func(x, y float64) bool, r, g, b int) image.Rectangle {
	box = box.Intersect(img.Rect)
	drawn := image.Rectangle{}
	if box.Empty() {
		return drawn
	}
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			n := 0
			for _, dy := range [...]float64{.25, .75} {
				for _, dx := range [...]float64{.25, .75} {
					if inside(float64(x)+dx, float64(y)+dy) {
						n++
					}
				}
			}
			if n > 0 {
				blend(img, x, y, float64(r), float64(g), float64(b), float64(n)/4)
				pt := image.Rect(x, y, x+1, y+1)
				if drawn.Empty() {
					drawn = pt
				} else {
					drawn = drawn.Union(pt)
				}
			}
		}
	}
	return drawn
}

func addDrawn(dst *image.Rectangle, r image.Rectangle) {
	if r.Empty() {
		return
	}
	if dst.Empty() {
		*dst = r
		return
	}
	*dst = dst.Union(r)
}

func ellipse(px, py, cx, cy, rx, ry, angle float64) bool {
	if rx <= 0 || ry <= 0 {
		return false
	}
	dx, dy := px-cx, py-cy
	c, s := math.Cos(angle), math.Sin(angle)
	u := dx*c + dy*s
	v := -dx*s + dy*c
	return u*u/(rx*rx)+v*v/(ry*ry) <= 1
}

// paintLocal runs a shape test in head-local coordinates, so every part of an
// accessory rotates together with the head.
func paintLocal(img *image.RGBA, hx, hy, hr, angle float64, inside func(lx, ly float64) bool, r, g, b int) image.Rectangle {
	ca, sa := math.Cos(angle), math.Sin(angle)
	box := image.Rect(int(hx-2.6*hr), int(hy-2.6*hr), int(hx+2.6*hr)+1, int(hy+2.6*hr)+1)
	return fill(img, box, func(x, y float64) bool {
		dx, dy := x-hx, y-hy
		return inside(dx*ca+dy*sa, -dx*sa+dy*ca)
	}, r, g, b)
}

func hatCone(lx, ly, baseY, height, half, lean, pad float64) bool {
	if ly < baseY-height-pad || ly > baseY+pad {
		return false
	}
	t := (baseY - ly) / height
	t = max(0, min(1, t))
	center := lean * t * t
	hw := half*math.Pow(1-t, .80) + pad
	return math.Abs(lx-center) <= hw
}

func drawHat(img *image.RGBA, ink *image.Rectangle, hx, hy, hr, angle float64) {
	baseY := -hr * .52
	height := hr * 1.50
	half := hr * .86
	lean := hr * .34
	drawn := image.Rectangle{}
	// Curved red cone with a dark outline and a soft lighter stripe.
	addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
		return hatCone(lx, ly, baseY, height, half, lean, 1.15)
	}, 92, 30, 34))
	addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
		return hatCone(lx, ly, baseY, height, half, lean, 0)
	}, 214, 49, 54))
	addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
		return hatCone(lx+hr*.16, ly, baseY-hr*.06, height*.74, half*.30, lean*.74, 0)
	}, 240, 92, 78))
	// Fluffy white brim made of overlapping soft puffs.
	puffs := 5
	puffAt := func(i int) (float64, float64, float64) {
		x := (float64(i) - 2) * hr * .35
		y := baseY + hr*.06 + hr*.10*(x/(hr*.74))*(x/(hr*.74))
		return x, y, hr * .30
	}
	for _, pass := range []struct {
		pad     float64
		ox, oy  float64
		scale   float64
		r, g, b int
	}{
		{1.15, 0, 0, 1, 92, 30, 34},
		{0, 0, 0, 1, 230, 219, 204},
		{0, -.05, -.07, .80, 255, 250, 240},
	} {
		for i := 0; i < puffs; i++ {
			x, y, radius := puffAt(i)
			rr := radius*pass.scale + pass.pad
			addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
				return ellipse(lx, ly, x+pass.ox*rr, y+pass.oy*rr, rr, rr*.86, 0)
			}, pass.r, pass.g, pass.b))
		}
	}
	// Bright pom-pom at the bent tip.
	tipX, tipY := lean, baseY-height
	for _, pass := range []struct {
		pad     float64
		ox, oy  float64
		scale   float64
		r, g, b int
	}{
		{1.15, 0, 0, .25, 92, 30, 34},
		{0, 0, 0, .25, 230, 219, 204},
		{0, -.045, -.06, .18, 255, 250, 240},
	} {
		rr := hr*pass.scale + pass.pad
		addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
			return ellipse(lx, ly, tipX+pass.ox*rr, tipY+pass.oy*rr, rr, rr, 0)
		}, pass.r, pass.g, pass.b))
	}
	if !drawn.Empty() {
		*ink = ink.Union(drawn)
	}
}

type lobe struct{ angle, length, half float64 }

func lobeInside(lx, ly, bx, by float64, l lobe, pad float64) bool {
	dx, dy := lx-bx, ly-by
	c, s := math.Cos(l.angle), math.Sin(l.angle)
	u, v := dx*c+dy*s, -dx*s+dy*c
	L := l.length
	if u < -pad || u > L+pad {
		return false
	}
	t := max(0, min(1, u/L))
	width := (l.half+pad)*math.Pow(math.Sin(math.Pi*t), .62) + pad*.35
	return math.Abs(v) <= width
}

func drawLeaf(img *image.RGBA, ink *image.Rectangle, hx, hy, hr, angle float64) {
	bx, by := hr*.66, -hr*.58
	lobes := []lobe{
		{-1.36, hr * .86, hr * .29},
		{-0.28, hr * .82, hr * .27},
		{-0.86, hr * 1.24, hr * .39},
	}
	drawn := image.Rectangle{}
	// Stem points back toward the head.
	stemAngle := 2.48
	sx, sy := bx+math.Cos(stemAngle)*hr*.24, by+math.Sin(stemAngle)*hr*.24
	addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
		return ellipse(lx, ly, sx, sy, hr*.34, hr*.115, stemAngle)
	}, 92, 48, 20))
	addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
		return ellipse(lx, ly, sx, sy, hr*.29, hr*.065, stemAngle)
	}, 154, 82, 32))
	// Dark edge around all lobes, then the amber fills.
	for _, l := range lobes {
		addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
			return lobeInside(lx, ly, bx, by, l, 1.15)
		}, 100, 50, 20))
	}
	addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
		return lobeInside(lx, ly, bx, by, lobes[0], 0)
	}, 217, 122, 34))
	addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
		return lobeInside(lx, ly, bx, by, lobes[1], 0)
	}, 229, 139, 48))
	addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
		return lobeInside(lx, ly, bx, by, lobes[2], 0)
	}, 236, 150, 55))
	// Soft highlight on the main lobe.
	addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
		c, s := math.Cos(-0.86), math.Sin(-0.86)
		cx, cy := bx+c*hr*.68-s*(-hr*.21), by+s*hr*.68+c*(-hr*.21)
		return ellipse(lx, ly, cx, cy, hr*.40, hr*.13, -0.86)
	}, 255, 197, 107))
	// Centre veins on the three lobes.
	for _, l := range lobes {
		c, s := math.Cos(l.angle), math.Sin(l.angle)
		cx, cy := bx+c*l.length*.46, by+s*l.length*.46
		addDrawn(&drawn, paintLocal(img, hx, hy, hr, angle, func(lx, ly float64) bool {
			return ellipse(lx, ly, cx, cy, l.length*.34, hr*.055, l.angle)
		}, 125, 61, 22))
	}
	if !drawn.Empty() {
		*ink = ink.Union(drawn)
	}
}
