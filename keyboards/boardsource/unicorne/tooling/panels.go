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
	PANELS_PATH   = "../panels_bitmap.h"
	PANEL_WIDTH   = 32
	PANEL_HEIGHT  = 128
	PANEL_PLANES  = 3
	PANEL_MAX_LVL = 7
)

type levelMap struct {
	w, h int
	lv   []float64
}

func newLevelMap() *levelMap {
	return &levelMap{w: PANEL_WIDTH, h: PANEL_HEIGHT, lv: make([]float64, PANEL_WIDTH*PANEL_HEIGHT)}
}

func (m *levelMap) set(x, y int, v float64) {
	if x < 0 || y < 0 || x >= m.w || y >= m.h {
		return
	}
	m.lv[y*m.w+x] = v
}

func (m *levelMap) get(x, y int) float64 {
	if x < 0 || y < 0 || x >= m.w || y >= m.h {
		return 0
	}
	return m.lv[y*m.w+x]
}

type levelPen struct {
	m *levelMap
}

func (p levelPen) dot(x, y, v float64) {
	p.m.set(jsRound(x), jsRound(y), v)
}

func (p levelPen) line(x0f, y0f, x1f, y1f, v float64) {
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
		p.m.set(x0, y0, v)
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

func bezier(pts []point, steps int) []point {
	out := make([]point, 0, steps+1)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		u := 1 - t
		var x, y float64
		if len(pts) == 3 {
			x = float64(u*u*pts[0][0]) + float64(2*u*t*pts[1][0]) + float64(t*t*pts[2][0])
			y = float64(u*u*pts[0][1]) + float64(2*u*t*pts[1][1]) + float64(t*t*pts[2][1])
		} else {
			x = float64(u*u*u*pts[0][0]) + float64(3*u*u*t*pts[1][0]) + float64(3*u*t*t*pts[2][0]) + float64(t*t*t*pts[3][0])
			y = float64(u*u*u*pts[0][1]) + float64(3*u*u*t*pts[1][1]) + float64(3*u*t*t*pts[2][1]) + float64(t*t*t*pts[3][1])
		}
		out = append(out, point{x, y})
	}
	return out
}

func (p levelPen) curve(pts []point, v float64) {
	q := bezier(pts, 32)
	for i := 0; i+1 < len(q); i++ {
		p.line(q[i][0], q[i][1], q[i+1][0], q[i+1][1], v)
	}
}

func (p levelPen) fill(pts []point, paint func(x, y int) float64) {
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, pt := range pts {
		minY = math.Min(minY, pt[1])
		maxY = math.Max(maxY, pt[1])
	}
	for y := max(0, int(math.Floor(minY))); y <= min(p.m.h-1, int(math.Ceil(maxY))); y++ {
		cy := float64(y) + 0.5
		xs := []float64{}
		for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
			a, b := pts[i], pts[j]
			if (a[1] > cy) != (b[1] > cy) {
				xs = append(xs, a[0]+float64(float64(cy-a[1])/float64(b[1]-a[1])*float64(b[0]-a[0])))
			}
		}
		sort.Float64s(xs)
		for k := 0; k+1 < len(xs); k += 2 {
			for x := max(0, int(math.Ceil(xs[k]-0.5))); x <= min(p.m.w-1, int(math.Floor(xs[k+1]-0.5))); x++ {
				p.m.set(x, y, paint(x, y))
			}
		}
	}
}

func level(v float64) func(x, y int) float64 {
	return func(int, int) float64 { return v }
}

func grain(x, y int) float64 {
	h := uint32(int32(x))*374761393 + uint32(int32(y))*668265263
	h = (h ^ h>>13) * 1274126177
	h ^= h >> 16
	return float64(h) / 4294967296
}

func disc(m *levelMap, cx, cy, r, v float64) {
	for y := int(math.Floor(cy - r - 1)); float64(y) <= cy+r+1; y++ {
		for x := int(math.Floor(cx - r - 1)); float64(x) <= cx+r+1; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if float64(dx*dx)+float64(dy*dy) <= float64(r*r) {
				m.set(x, y, v)
			}
		}
	}
}

func eclipse(m *levelMap, cx, cy, r, glow float64) {
	for y := 0; y < PANEL_HEIGHT; y++ {
		for x := 0; x < PANEL_WIDTH; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d := math.Sqrt(float64(dx*dx) + float64(dy*dy))
			switch {
			case d < r:
				m.set(x, y, 0)
			case d < r+1.6:
				m.set(x, y, 7)
			case d < r+3.5:
				ang := math.Atan2(dy, dx)
				if math.Abs(math.Sin(ang*9)) > 0.7 && d < r+3.5-float64(math.Abs(math.Sin(ang*5))*1.5) {
					m.set(x, y, 7)
				} else {
					m.set(x, y, math.Max(m.get(x, y), glow))
				}
			case d < r+9:
				m.set(x, y, math.Max(m.get(x, y), glow-float64((d-r-3.5)*0.35)))
			}
		}
	}
}

func panelHorizon() *levelMap {
	m := newLevelMap()
	p := levelPen{m: m}
	for y := 0; y < 86; y++ {
		fy := float64(y)
		for x := 0; x < PANEL_WIDTH; x++ {
			fx := float64(x)
			inner := float64(fy*0.55) + float64(math.Sin(float64(fx*0.21)+float64(fy*0.13))*1.8) + float64(math.Sin(float64(fx*0.07)-float64(fy*0.21))*1.4)
			band := math.Sin(inner) * (0.75 + float64(0.25*math.Sin(float64(fx*0.4)+float64(fy*0.05))))
			lv := 3.6
			if y > 60 {
				lv += float64((fy - 60) * 0.04)
			}
			if band > 0.5 {
				lv = 1.4
			}
			if band > 0.82 {
				lv = 0.7
			}
			m.set(x, y, lv)
		}
	}
	eclipse(m, 16, 27, 9.5, 5)
	for x := 0; x < PANEL_WIDTH; x++ {
		fx := float64(x)
		top := 80 + float64(math.Sin(fx*0.33)*1.6) + float64(math.Sin(float64(fx*0.9)+1)*0.7)
		for y := int(math.Floor(top)); y < 87; y++ {
			m.set(x, y, 0)
		}
		for y := 87; y < 108; y++ {
			v := 0.0
			if grain(x, y) < 0.62-float64(float64(y-87)*0.018) {
				v = 7
			}
			m.set(x, y, v)
		}
	}
	for y := 108; y < PANEL_HEIGHT; y++ {
		for x := 0; x < PANEL_WIDTH; x++ {
			m.set(x, y, 0)
		}
	}
	for _, s := range [][3]float64{{1, 12, 4}, {7, 7, 2}, {11, 10, 4}, {20, 8, 3}, {27, 14, 2}} {
		x0, h, w := s[0], s[1], s[2]
		foot := 99.0
		top := foot - h
		disc(m, x0+w/2, top+1.2, 1.3, 0)
		p.fill([]point{{x0, top + 2}, {x0 + w, top + 2}, {x0 + w - 0.4, foot}, {x0 + 0.4, foot}}, level(0))
		p.line(x0-0.6, top+3, x0-0.8, top+float64(h*0.6), 0)
		p.line(x0+w+0.6, top+3, x0+w+0.8, top+float64(h*0.6), 0)
		p.line(x0+w/2-0.6, top+0.2, x0+w/2-0.6, top-0.6, 7)
	}
	p.fill([]point{{16, 95}, {20, 100}, {21, 106}, {11, 106}, {12, 100}}, level(6))
	p.fill([]point{{13.5, 101}, {18.5, 101}, {18, 105}, {14, 105}}, level(0))
	p.dot(15, 102.6, 7)
	p.dot(17, 102.6, 7)
	p.fill([]point{{11, 106}, {21, 106}, {25, 128}, {7, 128}}, func(_, y int) float64 {
		if y%3 == 0 {
			return 0
		}
		return 5
	})
	p.line(11, 106, 7, 128, 7)
	p.line(21, 106, 25, 128, 7)
	p.line(16, 107, 16, 128, 0)
	p.curve([]point{{12, 110}, {9, 116}, {7, 121}}, 7)
	p.curve([]point{{20, 110}, {23, 116}, {25, 121}}, 7)
	return m
}

func panelSunset() *levelMap {
	m := newLevelMap()
	p := levelPen{m: m}
	for y := 0; y < PANEL_HEIGHT; y++ {
		for x := 0; x < PANEL_WIDTH; x++ {
			dx, dy := float64(x)+0.5-21, float64(y)+0.5-66
			d := math.Sqrt(float64(dx*dx) + float64(dy*dy))
			lv := 2.6 + math.Max(0, 3.6-float64((d-12.5)*0.12))
			if d < 12.5 {
				lv = 7
			}
			m.set(x, y, lv)
		}
	}
	for i, c := range [][3]float64{{9, 0.45, 2.2}, {20, 0.3, 1.6}, {31, 0.5, 1.4}, {70, 0.35, 1.2}} {
		fi := float64(i)
		for x := 0; x < PANEL_WIDTH; x++ {
			fx := float64(x)
			cy := c[0] + float64(math.Sin(float64(fx*c[1])+fi)*1.6)
			th := c[2] + float64(math.Sin(float64(fx*0.7)+float64(fi*2))*0.8)
			for y := int(math.Floor(cy)); float64(y) < cy+th; y++ {
				m.set(x, y, 0.6)
			}
			rim := 4.0
			if math.Abs(fx-21) < 13 {
				rim = 7
			}
			m.set(x, int(math.Floor(cy))-1, rim)
		}
	}
	for x := 0; x < PANEL_WIDTH; x++ {
		g := 95 + float64(math.Sin(float64(x)*0.25)*1.2)
		for y := int(math.Floor(g)); y < PANEL_HEIGHT; y++ {
			v := 0.8
			if shadeAt(2, x, y) {
				v = 2
			} else if grain(x, y) < 0.12 {
				v = 4
			}
			m.set(x, y, v)
		}
	}
	for _, b := range [][2]float64{{24, 3}, {28, 2}, {31, 3}} {
		disc(m, b[0], 94, b[1], 0.4)
	}
	p.line(2, 96, 2, 78, 0)
	p.line(2, 86, 0, 80, 0)
	p.line(2, 82, 4, 76, 0)
	p.line(2, 90, 5, 85, 0)
	p.line(4, 76, 5, 73, 0)

	stump := []point{{1, 112}, {2, 72}, {4, 60}, {6, 66}, {8, 52}, {10, 61}, {12, 55}, {13, 64}, {15, 70}, {16, 112}}
	p.fill(stump, func(x, y int) float64 {
		if (x*2+y)%7 == 0 {
			return 2
		}
		return 0.4
	})
	p.line(13, 64, 15, 70, 7)
	p.line(15, 70, 16, 100, 7)
	p.line(12, 55, 13, 64, 7)

	p.fill([]point{{15, 66}, {22, 65}, {25, 72}, {26, 100}, {13, 102}, {13, 72}}, level(0.3))
	disc(m, 19.5, 61, 3.4, 0.3)
	for _, s := range [][4]float64{{16.5, 58, 15.5, 55}, {18.5, 57.5, 18, 54}, {20.5, 57.5, 21.5, 54.5}, {22.5, 59.5, 24, 57}} {
		p.line(s[0], s[1], s[2], s[3], 0.3)
	}
	p.curve([]point{{22.5, 59}, {23.4, 62}, {22, 64.5}}, 7)
	p.curve([]point{{22, 65}, {25.5, 70}, {26, 84}}, 7)
	p.fill([]point{{16, 98}, {26, 96}, {31, 101}, {31, 106}, {24, 106}, {16, 104}}, level(0.3))
	p.line(26, 96, 31, 100, 7)
	p.fill([]point{{29, 98}, {32, 98}, {32, 107}, {29, 107}}, level(0.3))
	p.line(17, 78, 24, 76, 7)

	s0, s1 := point{-2, 123}, point{32, 112}
	p.fill([]point{{s0[0], s0[1] - 1.5}, {s1[0], s1[1] - 1.5}, {s1[0], s1[1] + 1.5}, {s0[0], s0[1] + 1.5}}, level(6))
	p.line(s0[0], s0[1]+1.5, s1[0], s1[1]+1.5, 0)
	p.line(s0[0], s0[1]-0.2, s1[0], s1[1]-0.2, 4)
	p.fill([]point{{1, 118}, {4, 117}, {7, 125}, {4, 126}}, level(0))
	p.line(1, 118, 4, 117, 7)
	return m
}

func panelSwarm() *levelMap {
	m := newLevelMap()
	p := levelPen{m: m}
	for y := 0; y < PANEL_HEIGHT; y++ {
		fy := float64(y)
		for x := 0; x < PANEL_WIDTH; x++ {
			fx := float64(x)
			n := grain(x, y)
			swirl := math.Sin(float64(fx*0.5)+float64(fy*0.18)) + math.Sin(float64(fy*0.35)-float64(fx*0.2))
			m.set(x, y, math.Max(0, 1.6+float64(swirl*0.9)+float64(n*1.2)-float64(fy*0.008)))
		}
	}
	eclipse(m, 9, 15, 6, 4.5)

	palm := []point{{17, -2}, {33, -2}, {33, 20}, {27, 27}, {20, 25}, {16, 14}}
	p.fill(palm, func(x, y int) float64 {
		if (x-y)%5 == 0 {
			return 3
		}
		return 5.6
	})
	for _, f := range [][4]float64{{17, 22, 10, 40}, {21, 25, 15, 45}, {25, 27, 21, 46}, {29, 24, 28, 41}} {
		nx, ny := f[3]-f[1], f[0]-f[2]
		length := math.Sqrt(float64(nx*nx) + float64(ny*ny))
		w := 1.6
		nx = float64(nx/length) * w
		ny = float64(ny/length) * w
		p.fill([]point{{f[0] + nx, f[1] + ny}, {f[2] + float64(nx*0.7), f[3] + float64(ny*0.7)}, {f[2] - float64(nx*0.7), f[3] - float64(ny*0.7)}, {f[0] - nx, f[1] - ny}}, level(5.6))
		p.line(f[0]+nx, f[1]+ny, f[2]+float64(nx*0.7), f[3]+float64(ny*0.7), 0)
		p.line(f[0]-nx, f[1]-ny, f[2]-float64(nx*0.7), f[3]-float64(ny*0.7), 0)
		kx, ky := f[0]+float64((f[2]-f[0])*0.5), f[1]+float64((f[3]-f[1])*0.5)
		p.line(kx-nx, ky-ny, kx+nx, ky+ny, 0)
		p.dot(f[2], f[3], 7)
	}
	p.curve([]point{{16, 14}, {20, 20}, {27, 27}}, 0)

	p.fill([]point{{-1, 50}, {8, 46}, {16, 44}, {25, 46}, {33, 51}, {33, 92}, {-1, 92}}, level(0.5))
	for i, e := range [][2]float64{{7, 56}, {16, 52.5}, {25, 56}} {
		r := 2.6
		if i == 1 {
			r = 3.0
		}
		disc(m, e[0], e[1], r, 7)
		disc(m, e[0]+0.3, e[1]+0.3, 1.1, 0)
		p.dot(e[0]-0.8, e[1]-0.8, 7)
	}
	p.curve([]point{{1, 50}, {4, 44}, {3, 38}}, 7)
	p.curve([]point{{31, 51}, {29, 44}, {31, 38}}, 7)
	for cx := 0; cx < PANEL_WIDTH; cx++ {
		q := float64(cx-16) / 14
		span := math.Sqrt(math.Max(0, 1-float64(q*q)))
		top := 66 - float64(span*4)
		bot := 82 + float64(span*5)
		for cy := jsRound(top); cy <= jsRound(bot); cy++ {
			m.set(cx, cy, 0)
		}
		m.set(cx, jsRound(top)-1, 6)
		m.set(cx, jsRound(bot)+1, 6)
	}
	for t := 0; t < 7; t++ {
		tx := 3 + float64(float64(t)*4.3)
		odd := float64(t % 2)
		p.fill([]point{{tx - 1.6, 64.5}, {tx + 1.6, 64.5}, {tx, 71 - odd*2}}, level(7))
		p.fill([]point{{tx + 0.4, 84.5}, {tx + 3.2, 84.5}, {tx + 1.8, 78 + odd*2}}, level(7))
	}
	p.curve([]point{{14, 74}, {16, 76}, {18, 74}}, 3)

	for k := 0; k < 6; k++ {
		ex, ey := float64(4+(k*11)%26), float64(98+(k*7)%26)
		disc(m, ex, ey, 1.8, 7)
		p.dot(ex, ey, 0)
	}
	p.fill([]point{{2, 112}, {9, 107}, {16, 110}, {14, 118}, {5, 119}}, level(0))
	for u := 0; u < 3; u++ {
		fu := float64(u) * 3.5
		p.fill([]point{{4 + fu, 111}, {6.5 + fu, 111}, {5.2 + fu, 115}}, level(7))
	}
	p.curve([]point{{33, 92}, {24, 100}, {28, 112}, {20, 128}}, 7)
	p.curve([]point{{-1, 96}, {6, 100}, {3, 108}}, 7)
	return m
}

var PANEL_MAKERS = []func() *levelMap{panelHorizon, panelSunset, panelSwarm}

func panelLevels() [][]uint8 {
	out := make([][]uint8, len(PANEL_MAKERS))
	for i, draw := range PANEL_MAKERS {
		out[i] = quantize(draw())
	}
	return out
}

func quantize(m *levelMap) []uint8 {
	levels := make([]uint8, len(m.lv))
	for i, v := range m.lv {
		levels[i] = uint8(min(PANEL_MAX_LVL, max(0, jsRound(v))))
	}
	return levels
}

func panelPlanes(levels []uint8) [PANEL_PLANES][512]byte {
	var planes [PANEL_PLANES][512]byte
	for page := 0; page < PANEL_WIDTH/8; page++ {
		for x := 0; x < PANEL_HEIGHT; x++ {
			v := PANEL_HEIGHT - 1 - x
			for bit := 0; bit < 8; bit++ {
				u := page*8 + bit
				lv := levels[v*PANEL_WIDTH+u]
				for b := 0; b < PANEL_PLANES; b++ {
					if lv>>b&1 == 1 {
						planes[b][page*PANEL_HEIGHT+x] |= 1 << bit
					}
				}
			}
		}
	}
	return planes
}

func panelsHeader(all [][]uint8) []byte {
	var out bytes.Buffer
	fmt.Fprintf(&out, "#pragma once\n\n#include <stdint.h>\n#include \"progmem.h\"\n\n")
	fmt.Fprintf(&out, "#define PANEL_COUNT %d\n#define PANEL_PLANES %d\n#define PANEL_BYTES 512\n\n", len(all), PANEL_PLANES)
	out.WriteString("static const uint8_t PROGMEM panel_planes[PANEL_COUNT][PANEL_PLANES][PANEL_BYTES] = {\n")
	for _, levels := range all {
		planes := panelPlanes(levels)
		out.WriteString("    {\n")
		for _, plane := range planes {
			out.WriteString("        {\n")
			for i := 0; i < len(plane); i += 16 {
				cells := make([]string, 0, 16)
				for _, b := range plane[i : i+16] {
					cells = append(cells, fmt.Sprintf("0x%02x", b))
				}
				fmt.Fprintf(&out, "            %s,\n", strings.Join(cells, ", "))
			}
			out.WriteString("        },\n")
		}
		out.WriteString("    },\n")
	}
	out.WriteString("};\n")
	return out.Bytes()
}

func writePanels(path string) error {
	return os.WriteFile(path, panelsHeader(panelLevels()), 0o644)
}
