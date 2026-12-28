"""Python preview and checks for Cat Cursor, without the Go toolchain.

It verifies the animal list in the Go sources and the saved preferences, then
writes a PNG sheet with every zoo animal. The thirty animals already in
docs/animals.png are copied from that image. The Coati, which is newer than
the image, is drawn by a small Python port of the portfolio renderer
(internal/zoo/engine.go and pose.go).

Usage:
    python3 tests/preview.py [output.png]

Requires Pillow (python3-pil).
"""
import json
import math
import os
import re
import sys
from pathlib import Path

try:
    from PIL import Image
except ImportError:
    sys.exit("Pillow is missing. Install it with: sudo apt install python3-pil")

ROOT = Path(__file__).resolve().parents[1]

UNIT, PITCH, RISE, TAU = 66.0, .57, .8216446920658588, math.pi * 2
IDLE, WALK, RUN, TAP, REACH, GRAB, SLEEP, WAKE, PURR, TUMBLE = range(10)
GOLD = 0xf2bd30


# --------------------------------------------------------------------------
# Source checks

def check_sources():
    zoo = (ROOT / "internal/zoo/animals.go").read_text()
    body = re.search(r"var Animals = \[\]\*Animal\{(.*?)\n\}", zoo, re.S)
    assert body, "Animals list not found in internal/zoo/animals.go"
    order = re.findall(r"(\w+)\(\)", body.group(1))
    names = {}
    for fn, name in re.findall(r'func (\w+)\(\) \*Animal \{.*?Name: "([^"]+)"', zoo, re.S):
        names[fn] = name
    missing = [fn for fn in order if fn not in names]
    assert not missing, f"animal functions without a Name: {missing}"
    listed = [names[fn] for fn in order]
    assert len(listed) == 32, f"expected 32 zoo animals, found {len(listed)}"
    assert len(set(listed)) == len(listed), "duplicate animal names"
    assert listed[:2] == ["Coati", "Deepin"], "Coati and Deepin must be first in the list"
    model = (ROOT / "internal/panel/model.go").read_text()
    consts = {}
    for names, values in re.findall(r"const\s+([\w, ]+)\s*=\s*([0-9., ]+)", model):
        for n, v in zip(names.split(","), values.split(",")):
            try:
                consts[n.strip()] = float(v)
            except ValueError:
                pass
    columns = int(consts["columns"])
    rows = math.ceil((len(listed) + 2) / columns)
    grid_y, cell_y = consts["gridY"], consts["cellY"]
    first_y = consts["firstY"]
    bottom = grid_y + (rows - 1) * cell_y + cell_y / 2
    assert bottom < first_y - 17, f"grid row {rows} overlaps the sliders"
    print(f"Animals: 2 cats + {len(listed)} zoo animals = {len(listed) + 2} companions")
    print(f"Grid: {columns} columns, {rows} rows, clear of the sliders")
    return listed


def check_preferences(zoo):
    base = os.environ.get("XDG_CONFIG_HOME") or os.path.join(os.path.expanduser("~"), ".config")
    path = Path(base) / "cat-cursor-desktop" / "preferences.json"
    if not path.exists():
        print(f"Preferences: no saved file at {path}")
        return
    try:
        s = json.loads(path.read_text())
    except (OSError, ValueError) as err:
        print(f"Preferences: unreadable ({err})")
        return
    ok = (isinstance(s.get("Coat"), int) and 0 <= s["Coat"] < len(zoo) + 2
          and isinstance(s.get("Size"), int) and 32 <= s["Size"] <= 116
          and isinstance(s.get("Gap"), int) and 0 <= s["Gap"] <= 32
          and isinstance(s.get("Speed"), int) and 0 <= s["Speed"] <= 100)
    if ok:
        coat = s["Coat"]
        name = ("Black cat", "Orange tabby")[coat] if coat < 2 else zoo[coat - 2]
        print(f"Preferences: valid ({path.name}: {name}, size {s['Size']}, gap {s['Gap']}, speed {s['Speed']})")
    else:
        print(f"Preferences: INVALID values in {path}: {s}")


# --------------------------------------------------------------------------
# Vector and geometry helpers (internal/zoo/engine.go)

def add(a, b): return (a[0] + b[0], a[1] + b[1], a[2] + b[2])
def sub(a, b): return (a[0] - b[0], a[1] - b[1], a[2] - b[2])
def mul(a, k): return (a[0] * k, a[1] * k, a[2] * k)
def dot(a, b): return a[0] * b[0] + a[1] * b[1] + a[2] * b[2]
def cross(a, b): return (a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0])
def blend(a, b, t): return add(mul(a, 1 - t), mul(b, t))
def clamp(x, lo, hi): return max(lo, min(x, hi))
def smooth(x): x = clamp(x, 0, 1); return x * x * (3 - 2 * x)


def curve(a, b, c, d, t):
    u = 1 - t
    return add(add(mul(a, u * u * u), mul(b, 3 * t * u * u)), add(mul(c, 3 * t * t * u), mul(d, t * t * t)))


def remainder(x, y): return math.remainder(x, y)


def stripe(x, period, width): return abs(remainder(x, period)) < width


class Part:
    __slots__ = ("col", "shade", "frame", "k", "soft")

    def __init__(self):
        self.col, self.shade, self.frame, self.k, self.soft = 0, None, None, 1.0, False


class Canvas:
    def __init__(self):
        self.n = self.ss = 0
        self.k = self.cx = self.cy = 0.0
        self.depth = []
        self.at = bytearray()
        self.edge = bytearray()
        self.parts = [Part()]
        self.drawn = (0, 0, 0, 0)  # min x, min y, max x, max y
        self.shadow_size = self.shadow_len = 1.0
        self.pose = None

    def touch(self, x0, y0, x1, y1):
        a, b, c, d = self.drawn
        self.drawn = (min(a, x0), min(b, y0), max(c, x1 + 1), max(d, y1 + 1))


class Rig:
    __slots__ = ("c", "forward", "side", "up", "origin")

    def __init__(self, c, forward, side, up, origin):
        self.c, self.forward, self.side, self.up, self.origin = c, forward, side, up, origin

    def copy(self):
        return Rig(self.c, self.forward, self.side, self.up, self.origin)

    def pos(self, v):
        f, s, u, o = self.forward, self.side, self.up, self.origin
        return (o[0] + f[0] * v[0] + s[0] * v[1] + u[0] * v[2],
                o[1] + f[1] * v[0] + s[1] * v[1] + u[1] * v[2],
                o[2] + f[2] * v[0] + s[2] * v[1] + u[2] * v[2])

    def to(self, v):
        r = self.copy()
        r.origin = self.pos(v)
        return r

    def nod(self, a):
        s, c = math.sin(a), math.cos(a)
        f, u = self.forward, self.up
        r = self.copy()
        r.forward = add(mul(f, c), mul(u, s))
        r.up = add(mul(u, c), mul(f, -s))
        return r

    def yaw(self, a):
        s, c = math.sin(a), math.cos(a)
        f, side = self.forward, self.side
        r = self.copy()
        r.forward = add(mul(f, c), mul(side, s))
        r.side = add(mul(side, c), mul(f, -s))
        return r

    def roll(self, a):
        s, c = math.sin(a), math.cos(a)
        d, u = self.side, self.up
        r = self.copy()
        r.side = add(mul(d, c), mul(u, s))
        r.up = add(mul(u, c), mul(d, -s))
        return r

    def paint(self, col):
        return self._add(PartWith(col=col))

    def soft(self, col):
        return self._add(PartWith(col=col, soft=True))

    def shader(self, k, f):
        return self._add(PartWith(shade=f, k=k))

    def _add(self, part):
        part.frame = self.copy()
        if part.k == 0:
            part.k = 1.0
        self.c.parts.append(part)
        return len(self.c.parts) - 1

    def ball(self, v, radius, ident):
        self.c.sphere(self.pos(v), radius, ident)

    def limb(self, a, b, c, r0, r1, ident):
        d = math.sqrt(dot(sub(a, c), sub(a, c)))
        n = 14 + int(8 * d / max(.6, min(r0, r1)))
        for i in range(n + 1):
            t = i / n
            u = 1 - t
            p = add(add(mul(a, u * u), mul(b, 2 * t * u)), mul(c, t * t))
            self.ball(p, r0 + (r1 - r0) * t, ident)

    def tube(self, a, b, c, d, w, ident):
        for i in range(201):
            u = i / 200
            self.ball(curve(a, b, c, d, u), w(u), ident(u))

    def egg(self, v, rx, ry, rz, ident):
        c = self.c
        o = self.pos(v)
        ax = [mul(self.forward, 1 / rx), mul(self.side, 1 / ry), mul(self.up, 1 / rz)]
        down, toward = (0, PITCH, -RISE), (0, RISE, PITCH)
        f, s, u = self.forward, self.side, self.up
        hx = math.sqrt((rx * f[0]) ** 2 + (ry * s[0]) ** 2 + (rz * u[0]) ** 2)
        hy = math.sqrt((rx * dot(f, down)) ** 2 + (ry * dot(s, down)) ** 2 + (rz * dot(u, down)) ** 2)
        sx, sy = o[0], dot(o, down)
        x0 = max(0, int((sx - hx) * c.k + c.cx))
        x1 = min(c.n - 1, int((sx + hx) * c.k + c.cx) + 1)
        y0 = max(0, int((sy - hy) * c.k + c.cy))
        y1 = min(c.n - 1, int((sy + hy) * c.k + c.cy) + 1)
        c.touch(x0, y0, x1, y1)
        q1 = [dot(toward, ax[m]) for m in range(3)]
        A = sum(q * q for q in q1)
        for j in range(y0, y1 + 1):
            base = add((0, 0, 0), mul(down, (j - c.cy) / c.k))
            base = add(base, mul(o, -1))
            for i in range(x0, x1 + 1):
                p = add((((i - c.cx) / c.k), 0, 0), base)
                B, C = 0.0, -1.0
                for m in range(3):
                    q = dot(p, ax[m])
                    B += q * q1[m]
                    C += q * q
                d = B * B - A * C
                if d < 0:
                    continue
                c.put(j * c.n + i, (-B + math.sqrt(d)) / A * c.k + 4096, ident)


class PartWith(Part):
    def __init__(self, col=0, shade=None, soft=False, k=1.0):
        self.col, self.shade, self.frame, self.k, self.soft = col, shade, None, k, soft


def canvas_put(c, at, z, ident):
    if z > c.depth[at]:
        c.depth[at] = z
        c.at[at] = ident


def canvas_sphere(c, v, radius, ident):
    c.disc(v[0] * c.k + c.cx, (v[1] * PITCH - v[2] * RISE) * c.k + c.cy,
           (v[1] * RISE + v[2] * PITCH) * c.k + 4096, radius * c.k, ident)


def canvas_disc(c, x, y, z, w, ident):
    n = c.n
    y0, y1 = max(0, int(math.ceil(y - w))), min(n - 1, int(y + w))
    c.touch(max(0, int(x - w)), y0, min(n - 1, int(x + w)), y1)
    for j in range(y0, y1 + 1):
        w2 = w * w - (j - y) ** 2
        if w2 < 0:
            continue
        dx = math.sqrt(w2)
        for i in range(max(0, int(math.ceil(x - dx))), min(n - 1, int(x + dx)) + 1):
            canvas_put(c, j * n + i, z + math.sqrt(max(0, w2 - (i - x) ** 2)), ident)


Canvas.put = lambda self, at, z, ident: canvas_put(self, at, z, ident)
Canvas.sphere = lambda self, v, radius, ident: canvas_sphere(self, v, radius, ident)
Canvas.disc = lambda self, x, y, z, w, ident: canvas_disc(self, x, y, z, w, ident)


# --------------------------------------------------------------------------
# Animal model (internal/zoo/pose.go, kit.go, animals.go)

class Build:
    def __init__(self, **kw):
        self.Len = self.Fat = self.LegW = self.HeadR = self.NeckW = 0.0
        self.Leg = self.Neck = self.HeadX = self.HeadZ = 0.0
        self.Wide = self.Ahead = self.Above = 0.0
        self.Hoof = 0
        self.Bird = self.Upright = False
        self.__dict__.update(kw)


class Eyes:
    def __init__(self, **kw):
        self.Up = self.Gap = self.Size = 0.0
        self.Ring = self.Pupil = 0
        self.NoEyes = False
        self.__dict__.update(kw)


class Animal:
    def __init__(self, **kw):
        self.Name = ""
        self.Build = Build()
        self.Eyes = Eyes()
        self.Fur = 0
        self.Coat = self.Leg = self.Face = self.Head = self.Torso = self.Tail = None
        self.__dict__.update(kw)


class Motion:
    def __init__(self, action, phase, heading):
        self.Action, self.Phase, self.Heading = action, phase, heading


class Head:
    def __init__(self, r, R, m):
        self.r, self.R, self.m = r, R, m

    def e(self, x, y, z, rx, ry, rz, ident):
        self.r.egg(mul((x, y, z), self.R), rx * self.R, ry * self.R, rz * self.R, ident)

    def b(self, x, y, z, w, ident):
        self.r.ball(mul((x, y, z), self.R), w * self.R, ident)

    def l(self, a, b, c, r0, r1, ident):
        R = self.R
        self.r.limb(mul(a, R), mul(b, R), mul(c, R), r0 * R, r1 * R, ident)

    def soft(self, col): return self.r.soft(col)
    def paint(self, col): return self.r.paint(col)

    def at(self, x, y, z):
        return Head(self.r.to(mul((x, y, z), self.R)), self.R, self.m)


def or_(x, d): return d if x == 0 else x


def animal_eye(a, m, f, s, u):
    e = a.Eyes
    if e.NoEyes or f < .30:
        return None
    k = 1 / or_(e.Size, 1)
    x = (abs(s) * .893 - f * .45 * or_(e.Gap, 1)) * k
    y = (u + .012 - e.Up) * k
    if m.Action in (SLEEP, PURR) or (m.Action == IDLE and .74 < m.Phase < .79):
        if m.Action == PURR:
            y = -y
        if abs(x) < .202 and abs(y + .058 - 2.8 * x * x) < .042:
            return e.Ring
        return None
    d = x * x + y * y
    if d > .068:
        return None
    if d > .035:
        return e.Ring
    return e.Pupil


def face(a, r, m, nod, tilt, turn):
    R = 14.4 * or_(a.Build.HeadR, 1)
    f = add(mul(r.forward, math.cos(turn)), mul(r.side, math.sin(turn)))
    s = add(mul(r.side, math.cos(turn)), mul(r.forward, -math.sin(turn)))
    f = add(mul(f, math.cos(nod)), mul(r.up, -math.sin(nod)))
    u = cross(f, s)
    s = add(mul(s, math.cos(tilt)), mul(u, math.sin(tilt)))
    u = cross(f, s)
    h = Rig(r.c, f, s, u, r.pos(m.skull))
    look = h.nod(.22)

    def skin(q):
        c = animal_eye(a, m, q[0], q[1], q[2])
        if c is not None:
            return c
        if a.Face is not None:
            return a.Face(q[0], q[1], q[2])
        return a.Fur

    ident = look.shader(R, skin)
    look.ball((0, 0, 0), R, ident)
    if a.Head is not None:
        a.Head(Head(look, R, m))


def round_ear(h, y, z, r, depth, outer, inner, k):
    for d in (-1, 1):
        e = h.at(-.10 - .15 * h.m.fold, d * y, z - .10 * h.m.fold)
        e = Head(e.r.yaw(d * .30), e.R, e.m)
        e.e(0, 0, 0, depth, r, r, outer)
        if inner != 0:
            e.e(depth * .62, 0, -.02, depth * .62, r * k, r * k, inner)


def cat_tail(b, m, long, w, ident):
    a0 = add(m.rump, (-6, 0, 2))
    b0 = add(a0, (-10, 0, 6))
    c = (-27, 4 + m.sn * 7, 42)
    tip = (-26, -2 + 9 * math.sin(m.t - .9), 49 + m.cs * 1.6)
    if m.moving:
        c = (-27, 3 * m.sn, 42)
        tip = (-26, 5 * math.sin(m.t - .7), 46 + 2 * math.cos(2 * m.t - .8))
    if m.sprint:
        c = (-34, 4 * m.sn, 29)
        tip = (-43, 6 * m.sn, 29 + m.cs * 6)
    if m.sleeping:
        a0 = add(m.rump, (-7, 0, 0))
        b0, c, tip = (-31, 6, 4), (-16, 23, 3), (5, 16, 4 + m.sn * .9)
    else:
        c = blend(a0, c, long)
        tip = blend(a0, tip, long)
    b.tube(a0, b0, c, tip, w, ident)


def mix_col(a, b, t):
    t = clamp(t, 0, 1)
    r = (a >> 16 & 255) * (1 - t) + (b >> 16 & 255) * t
    g = (a >> 8 & 255) * (1 - t) + (b >> 8 & 255) * t
    bl = (a & 255) * (1 - t) + (b & 255) * t
    return int(r + .5) << 16 | int(g + .5) << 8 | int(bl + .5)


def brush(b, m, fat, up, ident):
    a0 = add(m.rump, (-6, 0, 1))
    b0 = add(a0, (-10, 0, -1))
    c = add(a0, (-19, 5 * m.sn, 4 + up * .6))
    tip = add(a0, (-25, 8 * math.sin(m.t - .8), 13 + up + m.cs * 1.4))
    if m.sprint:
        c, tip = add(a0, (-20, 3 * m.sn, 1)), add(a0, (-33, 5 * m.sn, 2 + 4 * m.cs))
    if m.sleeping:
        b0, c, tip = add(a0, (-13, 6, -3)), (-14, 24, 6), (6, 17, 6 + m.sn * .7)
    b.tube(a0, b0, c, tip,
           lambda u: fat * (.42 + 1.0 * math.sin(math.pi * u ** .80 * .90) ** .9) * (1 - .30 * u * u), ident)


def coati():
    top, mid, low = 0xffa02e, 0xf4703a, 0xd93e63
    cream, muzzle, nose = 0xffdc7a, 0xfff0c0, 0x3a1c3c
    inner, purple, paw = 0xc24a6a, 0x7d3f8f, 0xb23a62

    def coat(q):
        return mix_col(mix_col(top, mid, clamp((3 - q[2]) / 7, 0, 1)), low, clamp((-3 - q[2]) / 7, 0, 1))

    def leg(front, z):
        if z < 4:
            return paw
        return mix_col(mid, low, clamp((8 - z) / 8, 0, 1))

    def face_col(f, s, u):
        if u < .22 or (f > .55 and abs(s) < .55 and u < .55):
            return cream
        return top

    def head(h):
        skin = h.soft(muzzle)
        for i in range(21):
            t = i / 20
            h.b(.60 + .66 * t, 0, -.28 - .03 * t, .33 - .20 * t, skin)
        h.e(1.32, 0, -.31, .075, .115, .085, h.paint(nose))
        round_ear(h, .68, .74, .31, .19, h.paint(top), h.paint(inner), .58)

    def tail(b, m):
        o, p = b.paint(top), b.paint(purple)
        cat_tail(b, m, 1.12, lambda u: 4.0 - .9 * u,
                 lambda u: p if u > .90 or (u > .08 and stripe(u - .03, .20, .055)) else o)

    return Animal(Name="Coati", Fur=mid,
                  Build=Build(Len=.98, Fat=.86, LegW=.82, HeadR=.98, HeadX=1.5, NeckW=.88, Hoof=paw),
                  Eyes=Eyes(Ring=GOLD, Pupil=0x2a1424, Up=.06),
                  Coat=coat, Leg=leg, Face=face_col, Head=head, Tail=tail)


def deepin():
    fur, cream, mask, blue, nose = 0xc98a52, 0xfff1de, 0x8a5632, 0x2f6fe0, 0x3a231a

    def coat(q):
        if q[2] > 1:
            return blue
        if q[0] > 4 and q[2] > -6:
            return cream
        return fur

    def leg(front, z):
        return blue if front and z > 7 else fur

    def face_col(f, s, u):
        d = abs(s)
        c = .08 - .36 * (d - .36)
        if f > -.15 and d > .12 and c - .25 < u < c + .25:
            return mask
        if f > -.15 and ((d > .14 and c + .25 <= u < c + .46) or c - .60 < u <= c - .25):
            return cream
        if d <= .12 and f > .2:
            return nose
        return fur

    def head(h):
        h.e(.80, 0, -.32, .34, .40, .28, h.paint(cream))
        h.e(1.14, 0, -.20, .11, .16, .11, h.paint(nose))
        round_ear(h, .72, .74, .34, .20, h.paint(fur), h.paint(cream), .58)

    def tail(b, m):
        g, k = b.paint(fur), b.paint(mask)
        brush(b, m, 5.8, 8, lambda u: k if u > .88 or stripe(u - .02, .22, .060) else g)

    return Animal(Name="Deepin", Fur=fur,
                  Build=Build(Len=.96, Fat=1.02, LegW=.90, HeadR=1.04, HeadX=1, Hoof=0x5c3a26),
                  Eyes=Eyes(Ring=GOLD, Pupil=0x1e120c, Up=.06),
                  Coat=coat, Leg=leg, Face=face_col, Head=head, Tail=tail)


# The first two companions in the list, drawn by the Python port.
NEW = [coati(), deepin()]


# --------------------------------------------------------------------------
# Pose drawing (internal/zoo/pose.go, quad only)

def tumble(r, m):
    if m.Action != TUMBLE:
        return r, 0.0
    j = math.sin(math.pi * m.Phase)
    o = r.origin
    r = r.copy()
    r.origin = (o[0], o[1], 14 + 10 * j)
    r.forward = add(mul(r.forward, m.cs), mul(r.up, -m.sn))
    r.up = cross(r.forward, r.side)
    r.origin = add(r.origin, mul(r.up, -14))
    return r, j


def mood(m, nod, tilt, turn):
    if not m.moving:
        turn = .20 * math.cos(m.Heading)
        tilt += .065 * math.cos(m.Heading)
    if m.Action == WAKE:
        nod -= .46 * math.sin(m.t / 2)
        tilt += .18 * m.sn
    elif m.Action == PURR:
        nod -= .12
        turn += .18 * math.sin(3 * m.t)
        tilt += .22 * math.sin(3 * m.t)
    elif m.Action == GRAB:
        nod += .18
        m.fold = .27
    elif m.Action == RUN:
        nod -= .075
        m.fold = .33 + .1 * m.sn
    if m.tap:
        nod += .15 * m.stretch
        m.fold = .17 * m.stretch
    return nod, tilt, turn


def flash(r, foot, intensity):
    c, ident = r.c, r.soft(0x4a4544)
    x, y = c.cx + foot[0] * c.k, c.cy + (foot[1] * PITCH - foot[2] * RISE) * c.k
    a = math.atan2(math.sin(c.pose[2]) * PITCH, math.cos(c.pose[2]))
    for i in range(-2, 3):
        s, cs = math.sin(a + i * .52), math.cos(a + i * .52)
        d = 7.0
        while d < 10.8:
            c.disc(x + cs * d * c.k, y + s * d * c.k, 7000, .64 * c.k * intensity, ident)
            d += .3


def snores(r, v, lift):
    c, ident = r.c, r.soft(0x4a4544)
    x, y = c.cx + (v[0] - 1) * c.k, c.cy + (v[1] * PITCH - v[2] * RISE - lift) * c.k
    for j in range(2):
        w = c.k * (1.06 - j * .22)
        dx = x + j * 5 * c.k
        dy = y + (-10 * j + 1.5 * math.sin(c.pose[1] * TAU + j)) * c.k
        for i in range(41):
            t = (i / 40 - .5) * 6
            c.disc(dx + w * t, dy - w * 3, 7000, .88 * w, ident)
            c.disc(dx - w * t, dy + w * t, 7000, .88 * w, ident)
            c.disc(dx + w * t, dy + w * 3, 7000, .88 * w, ident)


def quad(a, r, m):
    b = a.Build
    ln, fat, lw = or_(b.Len, 1), or_(b.Fat, 1), or_(b.LegW, 1)
    travel, step, bounce = 0.0, 0.0, .42 * m.sn
    if m.moving:
        travel, step, bounce = 7.3, 4.5, 1.25 - .98 * math.cos(2 * m.t)
        if m.sprint:
            travel, step, bounce = 12.0, 7.0, 2.5 + 2.35 * math.cos(2 * m.t)
    r, jump = tumble(r, m)
    if jump > 0:
        step = 8 * jump
    nod, tilt, turn = mood(m, -.16, .035 * m.sn, 0)
    lift = b.Leg + (fat - 1) * 7
    m.rump = (-10 * ln, 0, 14 + bounce + lift)
    m.chest = (8 * ln, 0, 16 + bounce + lift)
    m.skull = (13 + 8 * (ln - 1) + b.HeadX + 1.8 * m.stretch, 0,
               29 + b.Neck + b.HeadZ + bounce + lift - .9 * m.stretch)
    if m.moving:
        m.skull = (m.skull[0] + 1.25, 0, m.skull[2] - 1.5)
        tilt += m.sn * .045
    if m.sprint:
        m.skull = (m.skull[0] + 2 + b.Neck * .2, 0, m.skull[2] - 2.2)
    if m.sleeping:
        m.rump = (-8 * ln, 0, 8 * fat)
        m.chest = (6 * ln, 0, 8 * fat + .38 * m.sn)
        m.skull = (15 + 6 * (ln - 1) + b.HeadX, -1, 14 * or_(b.HeadR, 1) + b.Neck * .42 + m.sn * .38)
        nod, tilt, turn, m.fold = .055, .13, .37 * math.cos(m.Heading), .42
    if m.Action == REACH:
        m.skull = (m.skull[0], m.skull[1], m.skull[2] + 3 * m.stretch)
        nod -= .39 * m.stretch
    m.skull = (m.skull[0], m.skull[1], m.skull[2] - .75 * b.Neck * jump)
    r.c.shadow_size = 1 - .25 * jump
    r.c.shadow_len = ln
    mid = blend(m.rump, m.chest, .5)
    coat = r.to(mid).shader(1, a.Coat if a.Coat is not None else (lambda q: a.Fur))
    m.coat = coat
    r.ball(m.rump, 10.6 * fat, coat)
    r.ball(m.chest, 10.2 * fat, coat)
    for j in range(1, 10):
        r.ball(blend(m.rump, m.chest, j / 10), 10.15 * fat, coat)
    nw = or_(b.NeckW, 1)
    r.limb(m.chest, blend(m.chest, m.skull, .5), m.skull, 9.3 * min(1, nw * 1.15), 9 * nw, coat)

    for pair in range(2):
        front = pair == 0
        for side in range(2):
            d = float(side * 2 - 1)
            hip = m.chest if front else m.rump
            hip = (hip[0], d * (5.7 * fat + b.Wide * .5), hip[2])
            phase = m.t + (pair + side) * math.pi
            if m.sprint:
                phase = m.t + pair * math.pi + d * .47
            foot = (hip[0] + 1.8 + travel * math.cos(phase),
                    d * (6.2 * max(1, fat * .96) + b.Wide),
                    4.25 * min(1, lw) + step * max(0.0, -math.sin(phase)))
            if not front:
                foot = (foot[0] - 2, foot[1], foot[2])
            if m.sprint:
                foot = (foot[0], foot[1], foot[2] + bounce * .66)
            if m.sleeping:
                foot = (foot[0] + 4, foot[1] * .8, foot[2])
            if m.tap and front and ((m.Action == TAP) == (side == 1)):
                toe = (32 + b.HeadX, .5, 3.1)
                if m.Action == REACH:
                    toe = (29 + b.HeadX, -3, 16)
                foot = blend(foot, toe, m.stretch)
                foot = (foot[0], foot[1], foot[2] + 3 * math.sin(math.pi * m.stretch))
                if m.Action == TAP and m.stretch > .86:
                    flash(r, r.pos(foot), m.stretch)
            if m.Action == GRAB and front:
                foot = (32 + b.HeadX, d * 3.6, 3.75)
                hip = (hip[0] + 1.5, hip[1], hip[2])
            if m.Action == TUMBLE:
                foot = (foot[0] + d * 4 * jump, foot[1], foot[2] + jump * 4)
            knee = blend(hip, foot, .57)
            knee = (knee[0] - 3.5, knee[1], knee[2]) if front else (knee[0] + 3, knee[1], knee[2])
            leg = a.Leg
            ident = r.to(foot).shader(1, lambda q: leg(front, q[2]) if leg is not None else a.Fur)
            r.limb(hip, knee, foot, 5.45 * lw, 3.76 * lw, ident)
            if b.Hoof != 0:
                ident = r.paint(b.Hoof)
            r.ball(add(foot, (.83, 0, 0)), 4.84 * lw, ident)
    if a.Torso is not None:
        a.Torso(r, m)
    if a.Tail is not None:
        a.Tail(r, m)
    face(a, r, m, nod, tilt, turn)
    if m.sleeping:
        snores(r, r.pos(m.skull), 26 + (or_(b.HeadR, 1) - 1) * 14)


# --------------------------------------------------------------------------
# Renderer (internal/zoo/engine.go)

class Renderer:
    def __init__(self):
        self.c = Canvas()
        self.width = self.height = 0
        self.image = None
        self.pose = None

    def reset(self, w, ss, k, origin):
        c = self.c
        n = w * ss
        if c.n != n or c.ss != ss:
            c.n, c.ss = n, ss
            c.depth = [0.0] * (n * n)
            c.at = bytearray(n * n)
            c.edge = bytearray(n * n)
            self.image = bytearray(w * w * 4)
        else:
            c.depth[:] = [0.0] * (n * n)
            c.at[:] = bytes(n * n)
            c.edge[:] = bytes(n * n)
            self.image[:] = bytes(w * w * 4)
        self.width = w
        c.k, c.cx, c.cy = k, origin[0] * ss - .5, origin[1] * ss - .5
        c.parts = [Part()]
        c.drawn = (n, n, 0, 0)
        c.shadow_size, c.shadow_len = 1.0, 1.0

    def render(self, animal, p, height):
        height = min(max(height, 16), 384)
        ss = 2
        if height < 62:
            ss = 3
        elif height > 190:
            ss = 1
        w = height * 26 // 10
        origin = (w // 2, w * 7 // 10)
        self.height = height
        self.pose = (p[0], p[1], p[2])
        self.reset(w, ss, height * ss / UNIT, origin)
        c = self.c
        c.pose = self.pose
        s, cs = math.sin(p[2]), math.cos(p[2])
        r = Rig(c, (cs, s, 0), (-s, cs, 0), (0, 0, 1), (0, 0, 0))
        a = NEW[animal]
        m = Motion(p[0], p[1], p[2])
        m.t = p[1] * TAU
        m.sn, m.cs = math.sin(m.t), math.cos(m.t)
        m.fold = m.stretch = m.flap = 0.0
        m.moving = p[0] in (RUN, WALK, GRAB)
        m.sprint = p[0] == RUN
        m.sleeping = p[0] == SLEEP
        m.tap = p[0] in (TAP, REACH)
        if m.tap:
            m.stretch = smooth(p[1] * 3.4) * (1 - smooth((p[1] - .48) * 2))
        quad(a, r, m)
        self.finish()
        return self.frame(w)

    def outline(self, area):
        c, n, e = self.c, self.c.n, self.c.edge
        x0, y0, x1, y1 = area
        for y in range(y0, y1):
            for i in range(y * n + x0, y * n + x1):
                if c.at[i] != 0:
                    e[i] = 255
                    continue
                straight = max(e[i - 1], e[i - n]) - 8
                diagonal = max(e[i - n - 1], e[i - n + 1]) - 11
                e[i] = max(0, straight, diagonal)
        for y in range(y1 - 1, y0 - 1, -1):
            for i in range(y * n + x1 - 1, y * n + x0 - 1, -1):
                if e[i] == 255:
                    continue
                straight = max(e[i + 1], e[i + n]) - 8
                diagonal = max(e[i + n - 1], e[i + n + 1]) - 11
                e[i] = max(e[i], straight, diagonal)

    @staticmethod
    def seam(col):
        r, g, b = col >> 16, (col >> 8) & 255, col & 255
        if .3 * r + .59 * g + .11 * b < 62:
            return int(r * .8 + 54) << 16 | int(g * .8 + 54) << 8 | int(b * .8 + 56)
        return int(r * .72) << 16 | int(g * .62) << 8 | int(b * .62)

    def pigment(self, at, x, y):
        c = self.c
        ident = c.at[at]
        p = c.parts[ident]
        col = p.col
        if p.shade is not None:
            z = (c.depth[at] - 4096) / c.k
            d = (x, y * PITCH + z * RISE, z * PITCH - y * RISE)
            d = sub(d, p.frame.origin)
            k = 1 / p.k
            fr = p.frame
            col = p.shade((dot(d, fr.forward) * k, dot(d, fr.side) * k, dot(d, fr.up) * k))
        n = c.n
        if not p.soft and 2 * n < at < len(c.at) - 2 * n - 1:
            w = max(1, int(c.k * .34 + .5))
            for i in (at - w, at + w, at - w * n, at + w * n):
                if i < 0 or i >= len(c.at):
                    continue
                o = c.at[i]
                if o != 0 and o != ident and not c.parts[o].soft and c.depth[at] - c.depth[i] > 2 * c.k:
                    return self.seam(col)
        return col

    def composite(self, area):
        c = self.c
        img, n, ss = self.image, c.n, c.ss
        scale = 1 / c.k
        rim = 2.16
        q = ss * ss
        half = q // 2
        w = self.width
        sin_h, cos_h = math.sin(c.pose[2]), math.cos(c.pose[2])
        min_x = min_y = w
        max_x = max_y = -1
        c_at, c_depth, c_edge, c_parts = c.at, c.depth, c.edge, c.parts
        for j in range(area[1], area[3]):
            for i in range(area[0], area[2]):
                red = green = blue = alpha = half
                solid = False
                for dy in range(ss):
                    yy = j * ss + dy - c.cy
                    for dx in range(ss):
                        xx = i * ss + dx - c.cx
                        at = (dy + j * ss) * n + i * ss + dx
                        if c_at[at] != 0:
                            col = self.pigment(at, xx * scale, yy * scale)
                            red += col >> 16
                            green += (col >> 8) & 255
                            blue += col & 255
                            alpha += 255
                            solid = True
                        elif c_edge[at] != 0:
                            d = (255 - c_edge[at]) * .125 * scale
                            if d <= rim:
                                red += 253
                                green += 253
                                blue += 250
                                alpha += 255
                                solid = True
                            elif d < 5.6:
                                alpha += int(2.9 * (5.6 - d) * (5.6 - d))
                if solid:
                    min_x, min_y = min(min_x, i), min(min_y, j)
                    max_x, max_y = max(max_x, i), max(max_y, j)
                red, green, blue, alpha = red // q, green // q, blue // q, alpha // q
                if alpha < 255:
                    x = (i * ss - c.cx) * scale - 1
                    y = (j * ss - c.cy) * scale / PITCH - 2
                    a = x * cos_h + y * sin_h
                    b = x * sin_h - y * cos_h
                    fall = 1 - a * a / (1260 * c.shadow_len) - b * b / 300
                    if fall > 0:
                        alpha += int((255 - alpha) * .20 * fall * fall * c.shadow_size)
                o = (j * w + i) * 4
                img[o], img[o + 1], img[o + 2], img[o + 3] = red, green, blue, max(0, min(255, alpha))
        return min_x, min_y, max_x + 1, max_y + 1

    def finish(self):
        c = self.c
        reach = int(5.6 * c.k) + 2
        dx0, dy0, dx1, dy1 = c.drawn
        x0 = max(1, dx0 - reach)
        y0 = max(1, dy0 - reach)
        x1 = min(c.n - 1, dx1 + reach)
        y1 = min(c.n - 1, dy1 + reach)
        area = (x0, y0, x1, y1)
        self.outline(area)
        sin_h, cos_h = math.sin(c.pose[2]), math.cos(c.pose[2])
        long, wide = 1260 * c.shadow_len, 300.0
        x = math.sqrt(long * cos_h * cos_h + wide * sin_h * sin_h) * c.k
        y = math.sqrt(long * sin_h * sin_h + wide * cos_h * cos_h) * c.k * PITCH
        cx, cy = c.cx + c.k, c.cy + 2 * PITCH * c.k
        gx0, gy0, gx1, gy1 = int(cx - x) - 1, int(cy - y) - 1, int(cx + x) + 2, int(cy + y) + 2
        x0, y0 = min(x0, gx0), min(y0, gy0)
        x1, y1 = max(x1, gx1), max(y1, gy1)
        x0, y0 = max(0, x0), max(0, y0)
        x1, y1 = min(c.n, x1), min(c.n, y1)
        ss = c.ss
        out = (x0 // ss, y0 // ss, (x1 + ss - 1) // ss, (y1 + ss - 1) // ss)
        self.ink = self.composite(out)

    def frame(self, w):
        return self.image, w, self.ink


# --------------------------------------------------------------------------
# Sheet

def render_new(animal, height=84):
    p = (IDLE, 0.0, math.pi - .81)
    r = Renderer()
    img, w, ink = r.render(animal, p, height)
    return img, w, ink


def build_sheet(out):
    src = Image.open(ROOT / "docs/animals.png").convert("RGB")
    columns, side = 10, 136
    total = 32  # 2 new + 30 older zoo animals
    rows = math.ceil(total / columns)
    sheet = Image.new("RGB", (columns * side, rows * side), (242, 239, 222))
    # docs/animals.png is in list order: Coati and Deepin first, then the 30
    # older animals. Copy the older cells and draw the first two in Python.
    for i in range(len(NEW), total):
        cell = ((i % columns) * side, (i // columns) * side)
        sheet.paste(src.crop((cell[0], cell[1], cell[0] + side, cell[1] + side)), cell)
    bx = sheet.load()
    for idx in range(len(NEW)):
        img, w, ink = render_new(idx)
        frame = Image.frombytes("RGBA", (w, w), bytes(img))
        # Frame pixels are premultiplied RGBA. Pillow expects straight alpha,
        # so blend the premultiplied colour onto the background by hand.
        fx = frame.load()
        i = idx
        cell = ((i % columns) * side + side // 2, (i // columns) * side + side // 2)
        cx, cy = (ink[0] + ink[2]) // 2, (ink[1] + ink[3]) // 2
        left, top = cell[0] - cx, cell[1] - cy
        for y in range(max(0, top), min(sheet.height, top + w)):
            for x in range(max(0, left), min(sheet.width, left + w)):
                r, g, b, a = fx[x - left, y - top]
                if a == 0:
                    continue
                br, bg, bb = bx[x, y]
                k = 255 - a
                bx[x, y] = (r + br * k // 255, g + bg * k // 255, b + bb * k // 255)
    out.parent.mkdir(parents=True, exist_ok=True)
    sheet.save(out)
    names = ", ".join(a.Name for a in NEW)
    print(f"Wrote {out} ({sheet.width}x{sheet.height}, {total} zoo animals: {names} first)")


def main():
    zoo = check_sources()
    check_preferences(zoo)
    out = Path(sys.argv[1]) if len(sys.argv) > 1 else ROOT / "out/preview.png"
    build_sheet(out)


if __name__ == "__main__":
    main()
