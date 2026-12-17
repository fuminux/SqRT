package tray

import (
	"image/color"
	"testing"
)

func TestBuildBadgeIcon(t *testing.T) {
	h := buildBadgeIcon(color.RGBA{R: 0, G: 101, B: 139, A: 255}, color.RGBA{R: 195, G: 231, B: 255, A: 255})
	if h == 0 {
		t.Fatal("buildBadgeIcon returned 0 HICON")
	}
	_, _, _ = procDestroyIcon.Call(h)
}
