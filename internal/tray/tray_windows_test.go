//go:build windows

package tray

import "testing"

func TestBuildBadgeIcon(t *testing.T) {
	h := buildBadgeIcon(idleBg, idleFg)
	if h == 0 {
		t.Fatal("buildBadgeIcon returned 0 HICON")
	}
	_, _, _ = procDestroyIcon.Call(h)
}
