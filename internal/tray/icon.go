package tray

import (
	"math"
)

type argbIcon struct {
	Width  int32
	Height int32
	Pixels []byte // ARGB32
}

func makeRobotIcon(pct float64, known bool) argbIcon {
	// 64x64 icon, ARGB32.
	const w, h = 64, 64
	p := make([]byte, w*h*4)
	set := func(x, y int, r, g, b, a byte) {
		if x < 0 || x >= w || y < 0 || y >= h {
			return
		}
		i := (y*w + x) * 4
		// ARGB
		p[i+0], p[i+1], p[i+2], p[i+3] = a, r, g, b
	}
	fillRect := func(x0, y0, x1, y1 int, r, g, b, a byte) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				set(x, y, r, g, b, a)
			}
		}
	}
	fillCircle := func(cx, cy, rad int, r, g, b, a byte) {
		for y := cy - rad; y <= cy+rad; y++ {
			for x := cx - rad; x <= cx+rad; x++ {
				dx, dy := x-cx, y-cy
				if dx*dx+dy*dy <= rad*rad {
					set(x, y, r, g, b, a)
				}
			}
		}
	}
	strokeRect := func(x0, y0, x1, y1 int, r, g, b, a byte) {
		for x := x0; x < x1; x++ {
			set(x, y0, r, g, b, a)
			set(x, y1-1, r, g, b, a)
		}
		for y := y0; y < y1; y++ {
			set(x0, y, r, g, b, a)
			set(x1-1, y, r, g, b, a)
		}
	}

	// Background transparent; robot face in light gray.
	fillRect(14, 10, 50, 44, 220, 225, 230, 255) // face
	strokeRect(14, 10, 50, 44, 70, 75, 85, 255)
	// Antenna
	fillRect(31, 3, 33, 10, 70, 75, 85, 255)
	fillCircle(32, 4, 2, 120, 200, 255, 255)
	// Ears
	fillRect(10, 22, 14, 32, 160, 165, 175, 255)
	fillRect(50, 22, 54, 32, 160, 165, 175, 255)
	// Eyes
	fillCircle(24, 24, 4, 40, 45, 55, 255)
	fillCircle(40, 24, 4, 40, 45, 55, 255)
	fillCircle(25, 23, 1, 180, 240, 255, 255)
	fillCircle(41, 23, 1, 180, 240, 255, 255)
	// Mouth
	fillRect(24, 34, 40, 38, 70, 75, 85, 255)
	for x := 26; x < 39; x += 3 {
		fillRect(x, 35, x+1, 37, 140, 220, 255, 255)
	}

	// Usage bar at bottom.
	barX0, barY0, barX1, barY1 := 8, 50, 56, 60
	fillRect(barX0, barY0, barX1, barY1, 50, 55, 65, 255) // background
	strokeRect(barX0, barY0, barX1, barY1, 90, 95, 105, 255)

	if !known {
		// unknown: draw gray hatch-ish dots
		for x := barX0 + 2; x < barX1-2; x += 3 {
			for y := barY0 + 2; y < barY1-2; y++ {
				set(x, y, 150, 150, 150, 255)
			}
		}
	} else {
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		innerW := (barX1 - 2) - (barX0 + 2)
		fillW := int(math.Round((pct / 100.0) * float64(innerW)))
		if fillW < 0 {
			fillW = 0
		}
		if fillW > innerW {
			fillW = innerW
		}
		// Color gradient blue (cold/low) -> yellow -> red (hot/high)
		r, g, b := usageColor(pct)
		fillRect(barX0+2, barY0+2, barX0+2+fillW, barY1-2, r, g, b, 255)
		// small marker for 100% edge visibility
	}
	return argbIcon{Width: w, Height: h, Pixels: p}
}

func usageColor(pct float64) (byte, byte, byte) {
	// 0%: blue, 50%: yellow, 100%: red
	clamp := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	var r, g, b float64
	if pct <= 50 {
		t := clamp(pct / 50.0)
		// blue (80,160,255) -> yellow (255,220,80)
		r = 80 + t*(255-80)
		g = 160 + t*(220-160)
		b = 255 + t*(80-255)
	} else {
		t := clamp((pct - 50) / 50.0)
		// yellow -> red (255,90,80)
		r = 255
		g = 220 + t*(90-220)
		b = 80 + t*(80-80)
	}
	return byte(r), byte(g), byte(b)
}
