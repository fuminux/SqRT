package tray

import (
	"image"
	"image/color"
)

// Callbacks invoked by tray interactions across platforms.
type Callbacks struct {
	OnShow   func()
	OnToggle func()
	OnExit   func()
}

var (
	idleBg      = color.RGBA{R: 0, G: 101, B: 139, A: 255}
	idleFg      = color.RGBA{R: 195, G: 231, B: 255, A: 255}
	connectedBg = color.RGBA{R: 0, G: 108, B: 73, A: 255}
	connectedFg = color.RGBA{R: 155, G: 255, B: 206, A: 255}
)

// renderBadgeRGBA draws a crisp 32x32 rounded square badge with the √ glyph.
func renderBadgeRGBA(bg, fg color.RGBA) *image.NRGBA {
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if inRoundedRect(x, y, size, size, 8) {
				img.SetNRGBA(x, y, color.NRGBA(bg))
			}
		}
	}

	// Left tick down-right: (5,16) -> (9,22)
	for i := 0; i <= 6; i++ {
		drawThickDot(img, 5+i*4/6, 16+i, 1, fg)
	}
	// Up-right diagonal: (9,22) -> (15,9)
	for i := 0; i <= 13; i++ {
		drawThickDot(img, 9+i*6/13, 22-i, 1, fg)
	}
	// Top horizontal bar: (15,9) -> (26,9)
	for x := 15; x <= 26; x++ {
		drawThickDot(img, x, 9, 1, fg)
	}
	return img
}

func inRoundedRect(x, y, w, h, r int) bool {
	if x < 0 || y < 0 || x >= w || y >= h {
		return false
	}
	cx := x
	if x >= w-r {
		cx = w - 1 - x
	} else if x >= r {
		return true
	}
	cy := y
	if y >= h-r {
		cy = h - 1 - y
	} else if y >= r {
		return true
	}
	dx := r - cx
	dy := r - cy
	return dx*dx+dy*dy <= r*r
}

func drawThickDot(img *image.NRGBA, cx, cy, rad int, c color.RGBA) {
	b := img.Bounds()
	for dy := -rad; dy <= rad; dy++ {
		for dx := -rad; dx <= rad; dx++ {
			if dx*dx+dy*dy <= rad*rad+1 {
				px, py := cx+dx, cy+dy
				if px >= b.Min.X && px < b.Max.X && py >= b.Min.Y && py < b.Max.Y {
					img.SetNRGBA(px, py, color.NRGBA(c))
				}
			}
		}
	}
}
