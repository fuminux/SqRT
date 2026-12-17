package updater

import "testing"

func TestCompareSemver(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.1", "1.0.0", 1},
		{"v1.2.0", "1.1.9", 1},
		{"1.0.0", "1.0.0", 0},
		{"1.0.0", "1.0.1", -1},
		{"2.0.0-beta.1", "1.9.9", 1},
	}
	for _, tc := range cases {
		if got := CompareSemver(tc.a, tc.b); got != tc.want {
			t.Fatalf("CompareSemver(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestSelectReleaseAsset(t *testing.T) {
	assets := []releaseAsset{
		{Name: "SqRT-Setup.exe", BrowserDownloadURL: "https://example.com/SqRT-Setup.exe"},
		{Name: "SqRT-win64.zip", BrowserDownloadURL: "https://example.com/SqRT-win64.zip"},
		{Name: "SqRT-linux-amd64.tar.gz", BrowserDownloadURL: "https://example.com/SqRT-linux-amd64.tar.gz"},
	}

	win := selectReleaseAsset(assets, "windows")
	if win == nil || win.Name != "SqRT-Setup.exe" {
		t.Fatalf("expected SqRT-Setup.exe for windows, got %+v", win)
	}

	lin := selectReleaseAsset(assets, "linux")
	if lin == nil || lin.Name != "SqRT-linux-amd64.tar.gz" {
		t.Fatalf("expected SqRT-linux-amd64.tar.gz for linux, got %+v", lin)
	}
}
