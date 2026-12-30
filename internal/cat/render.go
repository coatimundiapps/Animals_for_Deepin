package cat

import (
	"image"
	"math"

	"catcursor/internal/decor"
	"catcursor/internal/zoo"
)

// Renderer owns its scratch storage. Rendered pixels remain valid until its next Render.
// A frame is premultiplied RGBA. Origin is the projection of the point between the feet.
type Frame struct {
	Image  *image.RGBA
	Origin image.Point
	Ink    image.Rectangle
}

// frameCacheBudget caps cached pixels per Renderer (24 MiB). Cached frames
// are cropped to their drawn area, so a complete 36-frame Idle or Sleep cycle
// fits for the normal sizes even at 200% scale. A cycle that cannot fit is
// skipped, and stale frames are dropped instead of freezing a partial cache.
const frameCacheBudget = 24 << 20
const frameCacheCycle = 36

type frameKey struct {
	pose   Pose
	height int
}

type Renderer struct {
	frame                       Frame
	cache                       map[frameKey]Frame
	cacheBytes                  int
	cacheSkip                   map[int]bool
	samples, width              int
	k, cx, cy                   float64
	depth                       []float32
	part                        []uint8
	edge                        []uint8
	look, right, crown, headPos vec
	headRadius, shadowSize      float64
	headX, headY, headR         float64
	headAngle                   float64
	last                        Pose
	valid                       bool
	animals                     zoo.Renderer
	seamDepth                   float32
	drawn                       image.Rectangle
}

func (r *Renderer) Render(p Pose, height int) Frame {
	// Idle and sleep cycles reuse 36 quantized frames. Cache those frames so
	// a resting companion costs almost no CPU after its first animation cycle.
	if p.Action != Idle && p.Action != Sleep {
		return r.render(p, height)
	}
	key := frameKey{pose: p, height: height}
	if r.cache == nil {
		r.cache = map[frameKey]Frame{}
		r.cacheSkip = map[int]bool{}
	}
	if r.cacheSkip[height] {
		return r.render(p, height)
	}
	if f, ok := r.cache[key]; ok {
		return f
	}
	f := cropFrame(r.render(p, height))
	n := f.Image.Rect.Dx() * f.Image.Rect.Dy() * 4
	if n*frameCacheCycle > frameCacheBudget {
		// A full cycle cannot fit: keep no partial cache for this height.
		r.cache = map[frameKey]Frame{}
		r.cacheBytes = 0
		r.cacheSkip[height] = true
		return f
	}
	if r.cacheBytes+n > frameCacheBudget {
		// Drop stale frames instead of freezing a partial cache. The next
		// cycle of the current action is then cached completely.
		r.cache = map[frameKey]Frame{}
		r.cacheBytes = 0
	}
	img := image.NewRGBA(f.Image.Rect)
	copy(img.Pix, f.Image.Pix)
	f.Image = img
	r.cache[key] = f
	r.cacheBytes += n
	return f
}

// cropFrame trims the transparent border around a rendered frame. The image
// keeps the bounding box of all drawn pixels (including the soft shadow) plus
// a 2 px margin; Origin and Ink are shifted so Place, the panels and both
// overlays draw the pixels at the same position as before.
func cropFrame(f Frame) Frame {
	if f.Image == nil || f.Image.Rect.Empty() {
		return f
	}
	alpha := image.Rectangle{}
	for y := f.Image.Rect.Min.Y; y < f.Image.Rect.Max.Y; y++ {
		row := f.Image.Pix[(y-f.Image.Rect.Min.Y)*f.Image.Stride:]
		first, last := -1, -1
		for x := 0; x < f.Image.Rect.Dx(); x++ {
			if row[x*4+3] != 0 {
				if first < 0 {
					first = x
				}
				last = x
			}
		}
		if first >= 0 {
			left := f.Image.Rect.Min.X + first
			right := f.Image.Rect.Min.X + last + 1
			alpha = alpha.Union(image.Rect(left, y, right, y+1))
		}
	}
	crop := f.Ink.Union(alpha).Inset(-2).Intersect(f.Image.Rect)
	if crop.Empty() || crop == f.Image.Rect {
		return f
	}
	img := image.NewRGBA(image.Rect(0, 0, crop.Dx(), crop.Dy()))
	for y := 0; y < crop.Dy(); y++ {
		src := f.Image.Pix[(crop.Min.Y-f.Image.Rect.Min.Y+y)*f.Image.Stride+(crop.Min.X-f.Image.Rect.Min.X)*4:]
		dst := img.Pix[y*img.Stride:]
		copy(dst[:crop.Dx()*4], src[:crop.Dx()*4])
	}
	shift := crop.Min.Sub(f.Image.Rect.Min)
	if !f.Ink.Empty() {
		f.Ink = f.Ink.Sub(shift)
	}
	f.Origin = f.Origin.Sub(shift)
	f.Image = img
	return f
}

func (r *Renderer) render(p Pose, height int) Frame {
	if i := p.Coat.ZooIndex(); i >= 0 {
		pose := zoo.Pose{Action: zoo.Action(p.Action), Phase: p.Phase, Heading: p.Heading, Accessory: p.Accessory, Palette: p.Palette}
		return Frame(r.animals.Render(i, pose, height))
	}
	height = min(max(height, 16), 384)
	if r.valid && r.last == p && r.frame.Image.Rect.Dx() == height*2 {
		return r.frame
	}
	ss := 2
	if height < 62 {
		ss = 3
	} else if height > 190 {
		ss = 1
	}
	n := height * 2 * ss
	if r.width != n || r.samples != ss {
		r.width = n
		r.samples = ss
		r.depth = make([]float32, n*n)
		r.part = make([]uint8, n*n)
		r.edge = make([]uint8, n*n)
		r.frame.Image = image.NewRGBA(image.Rect(0, 0, height*2, height*2))
		r.frame.Origin = image.Pt(height, height*5/4)
		r.cx = float64(r.frame.Origin.X*ss) - .5
		r.cy = float64(r.frame.Origin.Y*ss) - .5
		r.k = float64(height*ss) / UnitHeight
	} else {
		clear(r.depth)
		clear(r.part)
		clear(r.edge)
	}
	r.seamDepth = float32(2 * r.k)
	r.last = p
	r.valid = true
	r.drawn = image.Rectangle{Min: image.Pt(r.width, r.width)}
	s, c := math.Sincos(p.Heading)
	rig{r, vec{c, s, 0}, vec{-s, c, 0}, vec{0, 0, 1}, vec{}}.pose(p)
	reach := int(math.Ceil(5.6*r.k)) + 4
	figure := r.drawn.Inset(-reach).Intersect(image.Rect(1, 1, r.width-1, r.width-1))
	r.outline(figure)
	r.composite(figure)
	fss := float64(max(1, r.samples))
	decor.Apply(r.frame.Image, &r.frame.Ink, p.Accessory, p.Palette, r.headX/fss, r.headY/fss, r.headR/fss, r.headAngle)
	return r.frame
}

// For an orthographic camera a sphere projects to a disc. Recover its exact
// front surface per sample. Adjacent primitives fuse without sorting limbs.
func (r *Renderer) sphere(v vec, radius float64, id uint8) {
	x, y := v.x*r.k+r.cx, (v.y*Pitch-v.z*rise)*r.k+r.cy
	r.disc(x, y, (v.y*rise+v.z*Pitch)*r.k+1024, radius*r.k, id)
}
func (r *Renderer) disc(x, y, z, w float64, id uint8) {
	n := r.width
	y0, y1 := max(0, int(math.Ceil(y-w))), min(n-1, int(y+w))
	d := &r.drawn
	d.Min.X, d.Min.Y = min(d.Min.X, max(0, int(x-w))), min(d.Min.Y, y0)
	d.Max.X, d.Max.Y = max(d.Max.X, min(n-1, int(x+w))+1), max(d.Max.Y, y1+1)
	depth, part := r.depth, r.part
	ww := w * w
	for j := y0; j <= y1; j++ {
		dy := float64(j) - y
		w2 := ww - dy*dy
		if w2 < 0 {
			continue
		}
		dx := math.Sqrt(w2)
		left, right := max(0, int(math.Ceil(x-dx))), min(n-1, int(x+dx))
		if left > right {
			continue
		}
		row := j * n
		rowDepth := depth[row+left : row+right+1]
		rowPart := part[row+left : row+right+1]
		fx := float64(left) - x
		for k := range rowDepth {
			front := float32(z + math.Sqrt(w2-fx*fx))
			if front > rowDepth[k] {
				rowDepth[k] = front
				rowPart[k] = id
			}
			fx++
		}
	}
}

func (r *Renderer) flash(foot vec, intensity float64) {
	x, y := r.cx+foot.x*r.k, r.cy+(foot.y*Pitch-foot.z*rise)*r.k
	angle := math.Atan2(math.Sin(r.last.Heading)*Pitch, math.Cos(r.last.Heading))
	for i := -2; i <= 2; i++ {
		s, c := math.Sincos(angle + float64(i)*.52)
		for d := 7.; d < 10.8; d += .45 {
			r.disc(x+c*d*r.k, y+s*d*r.k, 1800, .64*r.k*intensity, line)
		}
	}
}

func (r *Renderer) snores(v vec, phase float64) {
	x, y := r.cx+(v.x-1)*r.k, r.cy+(v.y*Pitch-v.z*rise-26)*r.k
	for j := 0; j < 2; j++ {
		w := r.k * (1.06 - float64(j)*.22)
		dx, dy := x+float64(j)*5*r.k, y+(-10*float64(j)+1.5*math.Sin(phase*tau+float64(j)))*r.k
		for i := 0; i <= 15; i++ {
			t := (float64(i)/15 - .5) * 6
			r.disc(dx+w*t, dy-w*3, 1800, .88*w, line)
			r.disc(dx-w*t, dy+w*t, 1800, .88*w, line)
			r.disc(dx+w*t, dy+w*3, 1800, .88*w, line)
		}
	}
}

// A chamfer distance transform supplies a uniform edge even where multiple
// legs, the head and the tail overlap. Zero is outside the soft shadow.
func (r *Renderer) outline(area image.Rectangle) {
	if area.Empty() {
		return
	}
	n, e, at := r.width, r.edge, r.part
	x0, x1 := area.Min.X, area.Max.X
	for y := area.Min.Y; y < area.Max.Y; y++ {
		base := y * n
		cur := e[base+x0-1 : base+x1+1]
		up := e[base-n+x0-1 : base-n+x1+1]
		parts := at[base+x0 : base+x1]
		for k := range parts {
			o := k + 1
			if parts[k] != 0 {
				cur[o] = 255
				continue
			}
			straight := int(max(cur[k], up[o])) - 8
			diagonal := int(max(up[k], up[k+2])) - 11
			cur[o] = uint8(max(0, straight, diagonal))
		}
	}
	for y := area.Max.Y - 1; y >= area.Min.Y; y-- {
		base := y * n
		cur := e[base+x0-1 : base+x1+1]
		down := e[base+n+x0-1 : base+n+x1+1]
		parts := at[base+x0 : base+x1]
		for k := len(parts) - 1; k >= 0; k-- {
			o := k + 1
			if cur[o] == 255 {
				continue
			}
			straight := int(max(cur[o+1], down[o])) - 8
			diagonal := int(max(down[k], down[k+2])) - 11
			cur[o] = uint8(max(int(cur[o]), straight, diagonal))
		}
	}
}

type rgb uint32

const (
	coal   rgb = 0x060608
	gold   rgb = 0xf2bd30
	cream  rgb = 0xfffdf6
	orange rgb = 0xf18b32
)

func (r *Renderer) faceColor(x, y, z float64) rgb {
	delta := vec{x, y*Pitch + z*rise, z*Pitch - y*rise}.add(r.headPos.mul(-1)).mul(1 / r.headRadius)
	f, s, u := delta.dot(r.look), delta.dot(r.right), delta.dot(r.crown)
	fur, ring, pupil := coal, gold, coal
	if r.last.Coat == Ginger {
		fur, ring, pupil = orange, cream, 0x371d14
		if f > .29 && u > .34 && u < .79 && math.Abs(s) < .44 {
			d := math.Abs(s)
			if (s*s*226+(u-.57)*(u-.57)*20 < 1) || ((d-.24)*(d-.24)*238+(u-.57)*(u-.57)*34 < 1) {
				return 0xb34b17
			}
		}
		if math.Abs(s) > .82 && f > .14 && ((u > -.21 && u < -.12) || (u < .04 && u > -.03)) {
			return 0xc65d1d
		}
	}
	if f < .32 {
		return fur
	}
	// Tangent-plane coordinates curve both eyes around the head.
	a, b := math.Abs(s)*.893-f*.45, u+.012
	if r.last.Action == Sleep || r.last.Action == Purr ||
		(r.last.Action == Idle && r.last.Phase > .74 && r.last.Phase < .79) {
		if r.last.Action == Purr {
			b = -b
		}
		if math.Abs(a) < .202 && math.Abs(b+.058-2.8*a*a) < .042 {
			return ring
		}
		return fur
	}
	if r.last.Action == Wake && r.last.Phase > .20 && r.last.Phase < .75 && math.Abs(s) < .18 && u < -.21 {
		if s*s*1.24+(u+.37)*(u+.37) < .026 {
			if u < -.4 {
				return 0xff8390
			}
			return 0xa12d43
		}
	}
	if a*a+b*b > .068 {
		return fur
	}
	if a*a+b*b > .035 {
		return ring
	}
	return pupil
}

func (r *Renderer) pigment(at int, x, y float64) rgb {
	id := r.part[at]
	depthAt := r.depth[at]
	n := r.width
	ginger := r.last.Coat == Ginger
	col := coal
	if ginger {
		col = orange
	}
	switch id {
	case line:
		return 0x4a4544
	case accent:
		return gold
	case paper:
		return cream
	case head:
		col = r.faceColor(x, y, (float64(depthAt)-1024)/r.k)
	case inner:
		if ginger {
			return 0xe77e30
		}
		return 0x0d0d10
	case tail:
		if ginger && y < -30 && math.Mod(math.Abs(y), 9) < 4 {
			col = 0xc35817
		}
	}
	// Only draw seams on a change of depth. The torso and leg roots blend.
	if at > n && at < len(r.part)-n-1 {
		for _, i := range [...]int{at - 1, at + 1, at - n, at + n} {
			other := r.part[i]
			if other != 0 && other != id && other != ear && id != ear && depthAt-r.depth[i] > r.seamDepth {
				if ginger {
					return 0xab501d
				}
				return 0x414044
			}
		}
	}
	return col
}

// Resolve samples in premultiplied space. The faint ground shadow rotates
// with the feet separately from the crisp white rim and its drop shadow.
func (r *Renderer) composite(figure image.Rectangle) {
	img := r.frame.Image
	n, ss := r.width, r.samples
	scale := 1 / r.k
	const rim = 2.16
	q := ss * ss
	half := q / 2
	shadowSize := r.shadowSize
	w := img.Rect.Dx()
	minX, minY, maxX, maxY := w, w, -1, -1
	sin, cos := math.Sincos(r.last.Heading)
	partAll, edgeAll, pix, stride := r.part, r.edge, img.Pix, img.Stride
	live := !figure.Empty()
	for j := 0; j < w; j++ {
		js := j * ss
		rowOff := j * stride
		for i := 0; i < w; i++ {
			red, green, blue, alpha := half, half, half, half
			solid := false
			sx := i * ss
			if live && sx < figure.Max.X && sx+ss > figure.Min.X && js < figure.Max.Y && js+ss > figure.Min.Y {
				for dy := 0; dy < ss; dy++ {
					y := float64(js+dy) - r.cy
					base := (js+dy)*n + sx
					partRow := partAll[base : base+ss]
					edgeRow := edgeAll[base : base+ss]
					for dx := range partRow {
						at := base + dx
						if partRow[dx] != 0 {
							x := float64(sx+dx) - r.cx
							col := r.pigment(at, x*scale, y*scale)
							red += int(col >> 16)
							green += int(col >> 8 & 255)
							blue += int(col & 255)
							alpha += 255
							solid = true
						} else if edgeRow[dx] != 0 {
							d := float64(255-edgeRow[dx]) * .125 * scale
							if d <= rim {
								red += 253
								green += 253
								blue += 250
								alpha += 255
								solid = true
							} else if d < 5.6 {
								v := 5.6 - d
								alpha += int(2.9 * v * v)
							}
						}
					}
				}
			}
			if solid {
				minX = min(minX, i)
				minY = min(minY, j)
				maxX = max(maxX, i)
				maxY = max(maxY, j)
			}
			red /= q
			green /= q
			blue /= q
			alpha /= q
			if alpha < 255 {
				x, y := (float64(sx)-r.cx)*scale-1, (float64(js)-r.cy)*scale/Pitch-2
				a, b := x*cos+y*sin, x*sin-y*cos
				falloff := 1 - a*a/1260 - b*b/300
				if falloff > 0 {
					alpha += int(float64(255-alpha) * .20 * falloff * falloff * shadowSize)
				}
			}
			off := rowOff + i*4
			pix[off+0], pix[off+1], pix[off+2], pix[off+3] = byte(red), byte(green), byte(blue), byte(alpha)
		}
	}
	r.frame.Ink = image.Rect(minX, minY, maxX+1, maxY+1)
}
