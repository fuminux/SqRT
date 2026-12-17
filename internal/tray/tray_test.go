package tray

import "testing"

func TestRenderBadgeRGBA(t *testing.T) {
	img := renderBadgeRGBA(idleBg, idleFg)
	if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 32 {
		t.Fatalf("expected 32x32 badge, got %v", img.Bounds())
	}
	if img.NRGBAAt(0, 0).A != 0 {
		t.Fatalf("expected transparent rounded corner, got alpha=%d", img.NRGBAAt(0, 0).A)
	}
	if img.NRGBAAt(16, 16).A != 255 {
		t.Fatalf("expected opaque center pixel, got alpha=%d", img.NRGBAAt(16, 16).A)
	}
}
