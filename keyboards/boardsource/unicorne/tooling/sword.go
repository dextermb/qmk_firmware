package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

const (
	BITMAP_PATH  = "../greatsword_bitmap.h"
	SWORD_WIDTH  = 32
	SWORD_HEIGHT = 470
	SWORD_PAGES  = SWORD_WIDTH / 8
)

var SWORD_STOPS = [4]int{342, 228, 116, 0}

var LAYER_NAMES = [4]string{"BASE", "SYM", "NAV", "FN"}

var DIGITS = [4][]string{
	{"....####....", "..########..", ".###....###.", ".##......##.", "###......###", "###......###", "###......###", "###......###", "###......###", "###......###", "###......###", "###......###", "###......###", "###......###", ".##......##.", ".###....###.", "..########..", "....####...."},
	{".....###....", "...#####....", ".#######....", ".###.###....", ".....###....", ".....###....", ".....###....", ".....###....", ".....###....", ".....###....", ".....###....", ".....###....", ".....###....", ".....###....", ".....###....", ".....###....", "..#########.", "..#########."},
	{"...######...", ".##########.", "###......###", ".........###", ".........###", ".........###", "........###.", ".......###..", "......###...", ".....###....", "....###.....", "...###......", "..###.......", ".###........", "###.........", "###.........", "############", "############"},
	{"..########..", ".##########.", "###......###", ".........###", ".........###", ".........###", "........###.", "....######..", "....######..", "........###.", ".........###", ".........###", ".........###", ".........###", "###......###", "###......###", ".##########.", "..########.."},
}

var FONT3 = map[rune][]string{
	'B': {"##.", "#.#", "##.", "#.#", "##."},
	'A': {".#.", "#.#", "###", "#.#", "#.#"},
	'S': {".##", "#..", ".#.", "..#", "##."},
	'E': {"###", "#..", "##.", "#..", "###"},
	'Y': {"#.#", "#.#", ".#.", ".#.", ".#."},
	'M': {"#.#", "###", "###", "#.#", "#.#"},
	'N': {"##.", "#.#", "#.#", "#.#", "#.#"},
	'V': {"#.#", "#.#", "#.#", "#.#", ".#."},
	'F': {"###", "#..", "##.", "#..", "#.."},
}

type point [2]float64

type frame struct {
	w, h int
	px   []bool
}

func newFrame(w, h int) *frame {
	return &frame{w: w, h: h, px: make([]bool, w*h)}
}

func (f *frame) set(x, y int, v bool) {
	if x < 0 || y < 0 || x >= f.w || y >= f.h {
		return
	}
	f.px[y*f.w+x] = v
}

func jsRound(v float64) int {
	return int(math.Floor(v + 0.5))
}

func mod(a, n int) int {
	return ((a % n) + n) % n
}

func shadeAt(level float64, x, y int) bool {
	a, b := mod(x+y, 64), mod(x-y, 64)
	switch min(7, max(0, jsRound(level))) {
	case 0:
		return false
	case 1:
		return a%5 == 0 && y%2 == 0
	case 2:
		return a%4 == 0
	case 3:
		return a%3 == 0
	case 4:
		return a%3 == 0 || b%4 == 0
	case 5:
		return a%2 == 0 || b%3 == 0
	case 6:
		return !(a%3 == 1 && b%3 == 1)
	default:
		return true
	}
}

type mulberry32 struct {
	seed uint32
}

func (m *mulberry32) next() float64 {
	m.seed += 0x6D2B79F5
	t := m.seed
	t = (t ^ t>>15) * (1 | t)
	t = (t + (t^t>>7)*(61|t)) ^ t
	return float64(t^t>>14) / 4294967296
}

type pen struct {
	f *frame
}

func (p pen) dot(x, y float64, v bool) {
	p.f.set(jsRound(x), jsRound(y), v)
}

func (p pen) line(x0f, y0f, x1f, y1f float64, v bool) {
	x0, y0, x1, y1 := jsRound(x0f), jsRound(y0f), jsRound(x1f), jsRound(y1f)
	dx, sx := abs(x1-x0), 1
	if x0 >= x1 {
		sx = -1
	}
	dy, sy := -abs(y1-y0), 1
	if y0 >= y1 {
		sy = -1
	}
	err := dx + dy
	for {
		p.f.set(x0, y0, v)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func (p pen) fill(pts []point, paint func(x, y int) bool) {
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, pt := range pts {
		minY = math.Min(minY, pt[1])
		maxY = math.Max(maxY, pt[1])
	}
	for y := max(0, int(math.Floor(minY))); y <= min(p.f.h-1, int(math.Ceil(maxY))); y++ {
		cy := float64(y) + 0.5
		xs := []float64{}
		for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
			a, b := pts[i], pts[j]
			if (a[1] > cy) != (b[1] > cy) {
				xs = append(xs, a[0]+(cy-a[1])/(b[1]-a[1])*(b[0]-a[0]))
			}
		}
		sort.Float64s(xs)
		for k := 0; k+1 < len(xs); k += 2 {
			for x := max(0, int(math.Ceil(xs[k]-0.5))); x <= min(p.f.w-1, int(math.Floor(xs[k+1]-0.5))); x++ {
				p.f.set(x, y, paint(x, y))
			}
		}
	}
}

func solid(v bool) func(x, y int) bool {
	return func(int, int) bool { return v }
}

func shade(level func(x, y int) float64) func(x, y int) bool {
	return func(x, y int) bool { return shadeAt(level(x, y), x, y) }
}

func (p pen) rect(x, y, w, h float64, v bool) {
	p.fill([]point{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}}, solid(v))
}

func (p pen) glyph(rows []string, x, y int, v bool) {
	for j, row := range rows {
		for i, c := range row {
			if c == '#' {
				p.f.set(x+i, y+j, v)
			}
		}
	}
}

func (p pen) word(text string, cx float64, y int, v bool) {
	x := jsRound(cx - float64(len(text)*4-1)/2)
	for k, c := range text {
		p.glyph(FONT3[c], x+k*4, y, v)
	}
}

func (p pen) path(pts []point, v bool) {
	for i := 0; i+1 < len(pts); i++ {
		p.line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], v)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func swordImage() *frame {
	f := newFrame(SWORD_WIDTH, SWORD_HEIGHT)
	p := pen{f: f}
	r := &mulberry32{seed: 11}

	blade := []point{{18, 2}, {23, 9}, {27, 20}, {30, 34}, {30, 356}, {1, 356}, {1, 30}, {6, 16}, {12, 6}}
	inner := []point{{17, 14}, {20, 20}, {23, 30}, {24, 40}, {24, 352}, {7, 352}, {7, 38}, {9, 28}, {13, 19}}

	wear := make([][3]float64, 14)
	for k := range wear {
		wear[k] = [3]float64{2 + r.next()*28, 40 + r.next()*310, 3 + r.next()*6}
	}
	p.fill(blade, shade(func(x, _ int) float64 {
		if x < 16 {
			return 6
		}
		return 3
	}))
	p.fill(inner, shade(func(x, y int) float64 {
		lv := 0.0
		if x < 11 {
			lv = 2
		} else if x < 20 {
			lv = 1
		}
		for _, w := range wear {
			dx, dy := float64(x)-w[0], (float64(y)-w[1])/2.5
			if dx*dx+dy*dy < w[2]*w[2]*0.5 {
				lv = 0
			}
		}
		return lv
	}))
	for i := 0; i+1 < len(inner); i++ {
		a, b := inner[i], inner[i+1]
		p.line(a[0], a[1], b[0], b[1], !(a[0] <= 16 && b[0] <= 16))
	}
	p.line(1, 34, 1, 356, true)
	p.line(30, 34, 30, 356, true)
	p.path([]point{{18, 2}, {12, 6}, {6, 16}, {1, 30}}, true)
	p.path([]point{{18, 2}, {23, 9}, {27, 20}, {30, 34}}, true)
	for hy := 30.0; hy < 350; hy += 2 + math.Floor(r.next()*6) {
		hl := 3 + math.Floor(r.next()*14)
		p.line(4, hy, 4, math.Min(350, hy+hl), true)
		p.line(5, hy, 5, math.Min(350, hy+hl), false)
		hy += hl
	}
	p.fill([]point{{15, 44}, {17, 44}, {17, 340}, {15, 340}}, solid(false))
	p.line(14, 44, 14, 340, true)

	for s := 0; s < 34; s++ {
		sx, sy, length := 8+r.next()*15, 44+r.next()*300, 2+r.next()*4
		dir := -1.0
		if r.next() < 0.5 {
			dir = 1
		}
		p.line(sx, sy, sx+length*dir, sy+length*0.6, r.next() < 0.7)
	}
	for c := 0; c < 22; c++ {
		left := c%2 == 0
		cy, depth, tall := 44+r.next()*300, 2+math.Floor(r.next()*3), 3+math.Floor(r.next()*5)
		ex, dirx := 30.0, -1.0
		if left {
			ex, dirx = 1, 1
		}
		p.fill([]point{{ex - dirx, cy - tall/2}, {ex + dirx*depth, cy}, {ex - dirx, cy + tall/2}}, solid(false))
		p.line(ex+dirx*depth, cy, ex, cy-tall/2, true)
		p.line(ex+dirx*depth, cy, ex, cy+tall/2, true)
	}

	for l := 1; l < 4; l++ {
		cyp := float64(SWORD_STOPS[l] + 64)
		if l == 3 {
			cyp += 16
		}
		p.rect(6, cyp-17, 20, 34, false)
		p.line(6, cyp-17, 25, cyp-17, true)
		p.line(6, cyp+16, 25, cyp+16, true)
		p.line(6, cyp-17, 6, cyp+16, true)
		p.line(25, cyp-17, 25, cyp+16, true)
		p.line(8, cyp-15, 23, cyp-15, true)
		p.line(8, cyp+14, 23, cyp+14, true)
		p.line(8, cyp-15, 8, cyp+14, true)
		p.line(23, cyp-15, 23, cyp+14, true)
		p.glyph(DIGITS[l], 10, int(cyp)-12, true)
		p.word(LAYER_NAMES[l], 16, int(cyp)+7, true)
		p.rect(7, cyp-18, 1, 1, false)
	}

	p.fill([]point{{-4, 356}, {36, 356}, {36, 376}, {-4, 376}}, shade(func(_, y int) float64 {
		switch {
		case y < 362:
			return 6
		case y < 368:
			return 4
		default:
			return 2
		}
	}))
	p.line(-4, 356, 36, 356, true)
	p.line(-4, 362, 36, 362, false)
	p.line(-4, 375, 36, 375, false)
	p.line(-4, 376, 36, 376, true)
	for _, rx := range []float64{3, 28} {
		p.rect(rx-1, 364, 3, 3, true)
		p.dot(rx, 365, false)
	}
	p.rect(9, 365, 14, 9, false)
	p.line(9, 365, 22, 365, true)
	p.line(9, 373, 22, 373, true)
	p.word(LAYER_NAMES[0], 16, 367, true)
	p.fill([]point{{11, 348}, {21, 348}, {21, 356}, {11, 356}}, shade(func(x, y int) float64 {
		if (x+y)%4 == 0 {
			return 0
		}
		return 6
	}))
	p.line(11, 348, 11, 356, false)
	p.line(21, 348, 21, 356, false)
	for w := 349.0; w < 356; w += 3 {
		p.line(11, w, 21, w+1, false)
	}

	p.fill([]point{{10, 377}, {22, 377}, {22, 438}, {10, 438}}, shade(func(x, y int) float64 {
		if mod(x+y, 7) == 0 || mod(x-y, 7) == 0 {
			return 0
		}
		if x < 16 {
			return 6
		}
		return 3
	}))
	p.line(9, 377, 9, 438, true)
	p.line(22, 377, 22, 438, true)
	p.line(10, 377, 10, 438, false)
	p.line(21, 377, 21, 438, false)

	pcx, pcy := 16.0, 453.0
	for py := 436; py < SWORD_HEIGHT; py++ {
		for px := 0; px < SWORD_WIDTH; px++ {
			dx, dy := float64(px)-pcx+0.5, float64(py)-pcy+0.5
			d := math.Sqrt(dx*dx + dy*dy)
			if d <= 14.5 && d > 11.5 {
				level := 3.0
				if float64(px+py) < pcx+pcy {
					level = 6
				}
				f.set(px, py, shadeAt(level, px, py))
			} else if d <= 11.5 {
				f.set(px, py, false)
			}
			if math.Abs(d-14.5) < 0.5 || math.Abs(d-11.5) < 0.5 {
				f.set(px, py, true)
			}
		}
	}
	p.glyph(DIGITS[0], 10, 444, true)
	for _, pt := range []point{{16, 440}, {16, 466}, {3, 453}, {29, 453}} {
		p.dot(pt[0], pt[1], false)
	}
	p.fill([]point{{13, 438}, {19, 438}, {19, 441}, {13, 441}}, solid(true))

	return f
}

func swordBitmap(f *frame) []byte {
	out := make([]byte, 0, f.h*SWORD_PAGES)
	for v := 0; v < f.h; v++ {
		for page := 0; page < SWORD_PAGES; page++ {
			var b byte
			for bit := 0; bit < 8; bit++ {
				if f.px[v*f.w+page*8+bit] {
					b |= 1 << bit
				}
			}
			out = append(out, b)
		}
	}
	return out
}

func bitmapHeader(data []byte) []byte {
	var out bytes.Buffer
	stops := make([]string, len(SWORD_STOPS))
	for i, s := range SWORD_STOPS {
		stops[i] = fmt.Sprint(s)
	}
	fmt.Fprintf(&out, "#pragma once\n\n#include <stdint.h>\n#include \"progmem.h\"\n\n")
	fmt.Fprintf(&out, "#define GREATSWORD_ROWS %d\n", len(data)/SWORD_PAGES)
	fmt.Fprintf(&out, "#define GREATSWORD_STOPS {%s}\n\n", strings.Join(stops, ", "))
	fmt.Fprintf(&out, "static const uint8_t PROGMEM greatsword_bitmap[GREATSWORD_ROWS * %d] = {\n", SWORD_PAGES)
	for i := 0; i < len(data); i += 16 {
		end := min(i+16, len(data))
		cells := make([]string, 0, 16)
		for _, b := range data[i:end] {
			cells = append(cells, fmt.Sprintf("0x%02x", b))
		}
		fmt.Fprintf(&out, "    %s,\n", strings.Join(cells, ", "))
	}
	out.WriteString("};\n")
	return out.Bytes()
}

func writeBitmap(path string) error {
	return os.WriteFile(path, bitmapHeader(swordBitmap(swordImage())), 0o644)
}
