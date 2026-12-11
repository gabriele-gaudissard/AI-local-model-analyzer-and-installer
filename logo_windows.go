package main

import (
	"encoding/binary"
	"math"
	"unsafe"
)

// Small original cyber shield with circuit traces, no lettering. 32-bit BGRA icon.
func makeLogo() uintptr {
	if universal() {
		// Use the original preview artwork embedded in cyber.ico.
		b := cyberIcon
		if len(b) >= 22 && binary.LittleEndian.Uint16(b[4:6]) > 0 {
			size := int(binary.LittleEndian.Uint32(b[14:18]))
			off := int(binary.LittleEndian.Uint32(b[18:22]))
			if size > 0 && off >= 22 && off <= len(b) && size <= len(b)-off {
				h, _, _ := user32.NewProc("CreateIconFromResourceEx").Call(
					uintptr(unsafe.Pointer(&b[off])), uintptr(size), 1, 0x30000, 32, 32, 0)
				if h != 0 {
					return h
				}
			}
		}
	}
	const n = 32
	var pix [n * n * 4]byte
	var mask [n * 4]byte
	for i := range mask {
		mask[i] = 255
	}
	dot := func(x, y int, r, g, b byte) {
		if x < 0 || y < 0 || x >= n || y >= n {
			return
		}
		i := (y*n + x) * 4
		pix[i] = b
		pix[i+1] = g
		pix[i+2] = r
		pix[i+3] = 255
		mask[y*4+x/8] &= ^byte(1 << (7 - x%8))
	}
	for y := 2; y < 30; y++ {
		for x := 2; x < 30; x++ {
			if (x-16)*(x-16)+(y-16)*(y-16) <= 190 {
				dot(x, y, 13, 27, 37)
			}
		}
	}
	line := func(x, y, a, b int, r, g, bb byte) {
		steps := int(math.Max(math.Abs(float64(a-x)), math.Abs(float64(b-y))))
		if steps < 1 {
			steps = 1
		}
		for i := 0; i <= steps; i++ {
			xx := x + (a-x)*i/steps
			yy := y + (b-y)*i/steps
			dot(xx, yy, r, g, bb)
			dot(xx+1, yy, r, g, bb)
		}
	}
	pts := [][2]int{{16, 5}, {25, 10}, {24, 20}, {16, 27}, {7, 20}, {6, 10}, {16, 5}}
	for i := 1; i < len(pts); i++ {
		line(pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1], 61, 231, 173)
	}
	line(16, 10, 16, 22, 113, 251, 204)
	line(10, 12, 16, 16, 113, 251, 204)
	line(22, 12, 16, 16, 113, 251, 204)
	line(12, 21, 16, 18, 113, 251, 204)
	line(20, 21, 16, 18, 113, 251, 204)
	p, _, _ := user32.NewProc("CreateIcon").Call(instance, n, n, 1, 32, uintptr(unsafe.Pointer(&mask[0])), uintptr(unsafe.Pointer(&pix[0])))
	return p
}
