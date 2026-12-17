package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"sqrt/internal/models"
)

func TestAppEndToEndChainAndPresets(t *testing.T) {
	// Isolate APPDATA for test store so user config isn't touched.
	t.Setenv("APPDATA", t.TempDir())

	app, err := NewApp()
	if err != nil {
		t.Fatalf("NewApp failed: %v", err)
	}

	vmessJSON := `{"v":"2","ps":"Hop-2","add":"198.51.100.2","port":8443,"id":"22222222-2222-2222-2222-222222222222","aid":"0","net":"ws","path":"/ws","tls":"tls"}`
	links := "vless://11111111-1111-1111-1111-111111111111@198.51.100.1:443?security=reality&sni=www.microsoft.com&fp=chrome&pbk=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa&sid=01234567&flow=xtls-rprx-vision&type=tcp#Hop-1\n" +
		"vmess://" + base64.StdEncoding.EncodeToString([]byte(vmessJSON)) + "\n" +
		"trojan://secretpass@198.51.100.3:443?security=tls&sni=cdn.example.com&type=grpc&serviceName=svc#Hop-3\n" +
		"socks://user:pass@198.51.100.4:1080#Hop-4\n"
	count, err := app.ImportLinks(links)
	if err != nil {
		t.Fatalf("ImportLinks error: %v", err)
	}
	if count != 4 {
		t.Fatalf("expected 4 imported nodes, got %d (nodes=%+v)", count, app.GetState().Nodes)
	}

	st := app.GetState()
	chainIDs := []string{st.Nodes[0].ID, st.Nodes[1].ID, st.Nodes[2].ID, st.Nodes[3].ID}
	st, err = app.SetActiveChain(chainIDs)
	if err != nil {
		t.Fatalf("SetActiveChain error: %v", err)
	}
	if len(st.ActiveChain) != 4 {
		t.Fatalf("expected 4 hops, got %d", len(st.ActiveChain))
	}

	// Save & apply preset
	st, err = app.SavePreset(models.ChainPreset{
		Name:       "4-Hop Cascade",
		HopIDs:     chainIDs,
		TunnelMode: models.TunnelModeSystemProxy,
		Routing:    st.Routing,
	})
	if err != nil || len(st.Presets) != 1 {
		t.Fatalf("SavePreset failed: %v", err)
	}
	st, err = app.ApplyPreset(st.Presets[0].ID)
	if err != nil {
		t.Fatalf("ApplyPreset failed: %v", err)
	}

	cfgJSON, err := app.PreviewConfigJSON()
	if err != nil {
		t.Fatalf("PreviewConfigJSON error: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal([]byte(cfgJSON), &parsed); err != nil {
		t.Fatalf("invalid generated JSON: %v", err)
	}

	xrayExe, err := filepath.Abs(filepath.Join("bin", "xray.exe"))
	if err == nil {
		if _, statErr := os.Stat(xrayExe); statErr == nil {
			tmpCfg := filepath.Join(t.TempDir(), "app_e2e_xray.json")
			if err := os.WriteFile(tmpCfg, []byte(cfgJSON), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(xrayExe, "run", "-test", "-c", tmpCfg)
			cmd.Dir = filepath.Dir(xrayExe)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("xray.exe -test failed on 4-hop cascade: %v\n%s", err, string(out))
			}
		}
	}
}

func TestChainLockedWhileActive(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	app, err := NewApp()
	if err != nil {
		t.Fatalf("NewApp failed: %v", err)
	}
	if _, err := app.ImportLinks("vless://11111111-1111-1111-1111-111111111111@198.51.100.1:443?security=tls&sni=example.com#Node-A"); err != nil {
		t.Fatalf("ImportLinks error: %v", err)
	}
	st := app.GetState()
	nodeID := st.Nodes[0].ID
	if _, err := app.SetActiveChain([]string{nodeID}); err != nil {
		t.Fatalf("SetActiveChain error: %v", err)
	}
	if st, err = app.SavePreset(models.ChainPreset{
		Name:   "Test",
		HopIDs: []string{nodeID},
	}); err != nil || len(st.Presets) == 0 {
		t.Fatalf("SavePreset failed: %v", err)
	}
	presetID := st.Presets[0].ID

	// Simulate active connection state.
	app.statusMu.Lock()
	app.connState = "connected"
	app.statusMu.Unlock()

	if _, err := app.SetActiveChain([]string{}); err == nil {
		t.Fatal("expected SetActiveChain to fail while connected")
	}
	if _, err := app.DeleteNode(nodeID); err == nil {
		t.Fatal("expected DeleteNode of active hop to fail while connected")
	}
	if _, err := app.ApplyPreset(presetID); err == nil {
		t.Fatal("expected ApplyPreset to fail while connected")
	}
	if len(app.GetState().ActiveChain) != 1 {
		t.Fatalf("expected active chain to remain intact, got %v", app.GetState().ActiveChain)
	}
}
