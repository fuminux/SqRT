package xray

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"sqrt/internal/models"
	"sqrt/internal/storage"
)

func TestBuildMultiHopConfigValidatesWithXray(t *testing.T) {
	def := storage.DefaultState()
	def.Settings.TunnelMode = models.TunnelModeTUN

	chain := []models.ServerNode{
		{
			ID:          "n1",
			Name:        "RU Entry",
			Protocol:    models.ProtoVLESS,
			Address:     "entry.example.com",
			Port:        443,
			UUID:        "11111111-1111-1111-1111-111111111111",
			Network:     "tcp",
			Security:    "reality",
			SNI:         "www.microsoft.com",
			Fingerprint: "chrome",
			PublicKey:   "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			ShortID:     "01234567",
			Flow:        "xtls-rprx-vision",
		},
		{
			ID:       "n2",
			Name:     "NL Middle",
			Protocol: models.ProtoShadowsocks,
			Address:  "198.51.100.20",
			Port:     8388,
			Method:   "aes-256-gcm",
			Password: "secret",
		},
		{
			ID:          "n3",
			Name:        "US Exit",
			Protocol:    models.ProtoTrojan,
			Address:     "exit.example.org",
			Port:        443,
			Password:    "trojanpass",
			Network:     "grpc",
			ServiceName: "grpc-svc",
			Security:    "tls",
			SNI:         "exit.example.org",
		},
	}

	raw, err := BuildConfig(BuildOptions{
		Settings: def.Settings,
		Routing:  def.Routing,
		Chain:    chain,
		APIPort:  10085,
	})
	if err != nil {
		t.Fatalf("BuildConfig error: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("invalid json: %v", err)
	}

	xrayExe, err := filepath.Abs(filepath.Join("..", "..", "bin", "xray.exe"))
	if err == nil {
		if _, statErr := os.Stat(xrayExe); statErr == nil {
			tmpCfg := filepath.Join(t.TempDir(), "xray_test.json")
			if err := os.WriteFile(tmpCfg, raw, 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(xrayExe, "run", "-test", "-c", tmpCfg)
			cmd.Dir = filepath.Dir(xrayExe)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("xray.exe -test failed: %v\n%s", err, string(out))
			}
		}
	}
}
