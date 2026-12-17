//go:build linux

package tray

import "testing"

func TestBuildARGB32PixmapAndMenuLayout(t *testing.T) {
	pix := buildARGB32Pixmap(connectedBg, connectedFg)
	if len(pix) != 1 || pix[0].Width != 32 || pix[0].Height != 32 {
		t.Fatalf("unexpected pixmap metadata: %+v", pix)
	}
	if len(pix[0].Pixels) != 32*32*4 {
		t.Fatalf("expected 4096 ARGB32 bytes, got %d", len(pix[0].Pixels))
	}

	layout := buildMenuLayout("en", true)
	if len(layout.Children) != 4 {
		t.Fatalf("expected 4 menu items, got %d", len(layout.Children))
	}
	first := layout.Children[0].Value().(dbusMenuLayout)
	if first.Properties["label"].Value().(string) != "Show SqRT" {
		t.Fatalf("unexpected first item label: %v", first.Properties["label"])
	}
}
