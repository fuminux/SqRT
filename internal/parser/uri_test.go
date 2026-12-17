package parser

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"sqrt/internal/models"
)

func TestParseVLESSReality(t *testing.T) {
	uri := "vless://e2b6f1a0-4c8d-4e29-9b3f-7a1d2c5e8f90@203.0.113.42:443?encryption=none&flow=xtls-rprx-vision&security=reality&sni=www.microsoft.com&fp=chrome&pbk=p9QkTestKey000000000000000000000000000000A0&sid=3a7f9c1e&spx=%2F&type=tcp#Germany%20Node%201"
	node, err := ParseURI(uri, "sub1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if node.Protocol != models.ProtoVLESS || node.Address != "203.0.113.42" || node.Port != 443 {
		t.Fatalf("unexpected parsed node: %+v", node)
	}
	if node.Security != "reality" || node.Flow != "xtls-rprx-vision" || node.PublicKey == "" || node.ShortID != "3a7f9c1e" {
		t.Fatalf("reality fields mismatch: %+v", node)
	}
	if node.Name != "Germany Node 1" {
		t.Fatalf("unexpected name: %q", node.Name)
	}
}

func TestParseVMessBase64(t *testing.T) {
	jsonPayload := `{"v":"2","ps":"Finland Relay","add":"198.51.100.10","port":"8443","id":"11111111-1111-1111-1111-111111111111","aid":"0","scy":"auto","net":"ws","type":"none","host":"cdn.example.com","path":"/ws","tls":"tls","sni":"cdn.example.com"}`
	uri := "vmess://" + base64.StdEncoding.EncodeToString([]byte(jsonPayload))
	node, err := ParseURI(uri, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if node.Protocol != models.ProtoVMess || node.Port != 8443 || node.Network != "ws" || node.Security != "tls" || node.Name != "Finland Relay" {
		t.Fatalf("unexpected vmess node: %+v", node)
	}
}

func TestParseShadowsocksAndTrojanAndBase64Sub(t *testing.T) {
	ssCreds := base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:mysecret"))
	subRaw := "ss://" + ssCreds + "@192.0.2.5:8388#NL%20Exit\n" +
		"trojan://pass123@example.org:443?security=tls&sni=example.org&type=grpc&serviceName=grpc#Trojan%20GRPC\n"
	subB64 := base64.StdEncoding.EncodeToString([]byte(subRaw))

	nodes, err := ParseContent(subB64, "sub-a")
	if err != nil {
		t.Fatalf("ParseContent failed: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(nodes))
	}
	if nodes[0].Protocol != models.ProtoShadowsocks || nodes[0].Method != "aes-256-gcm" || nodes[0].Name != "NL Exit" {
		t.Fatalf("unexpected ss node: %+v", nodes[0])
	}
	if nodes[1].Protocol != models.ProtoTrojan || nodes[1].Network != "grpc" || nodes[1].ServiceName != "grpc" {
		t.Fatalf("unexpected trojan node: %+v", nodes[1])
	}
}

func TestParseClashYAML(t *testing.T) {
	yamlContent := `
proxies:
  - name: "Relay-1"
    type: vless
    server: 1.2.3.4
    port: 443
    uuid: 11111111-2222-3333-4444-555555555555
    tls: true
    servername: example.com
    reality-opts:
      public-key: pubkey123
      short-id: abcd
`
	nodes, err := ParseContent(yamlContent, "sub-yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 1 || nodes[0].Security != "reality" || nodes[0].PublicKey != "pubkey123" {
		t.Fatalf("unexpected yaml node: %+v", nodes)
	}
}

func TestFetchSubscriptionSendsHWIDHeaders(t *testing.T) {
	var gotUA, gotHWID, gotOS, gotVer, gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotHWID = r.Header.Get("x-hwid")
		gotOS = r.Header.Get("x-device-os")
		gotVer = r.Header.Get("x-ver-os")
		gotModel = r.Header.Get("x-device-model")
		w.Header().Set("profile-title", "TestSub")
		_, _ = w.Write([]byte("vless://11111111-1111-1111-1111-111111111111@1.1.1.1:443?security=tls&type=tcp#Node1"))
	}))
	defer srv.Close()

	res, err := FetchSubscription(context.Background(), srv.URL, "sub1", FetchOptions{
		UserAgent:   "Happ/2.4.0/Windows",
		SendHWID:    true,
		HWID:        "test-hwid-1234",
		DeviceOS:    "Windows",
		VerOS:       "10.0.19044",
		DeviceModel: "Windows (TESTPC)",
	})
	if err != nil {
		t.Fatalf("FetchSubscription failed: %v", err)
	}
	if len(res.Nodes) != 1 || res.Title != "TestSub" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if gotUA != "Happ/2.4.0/Windows" || gotHWID != "test-hwid-1234" || gotOS != "Windows" || gotVer != "10.0.19044" || gotModel != "Windows (TESTPC)" {
		t.Fatalf("headers mismatch: ua=%q hwid=%q os=%q ver=%q model=%q", gotUA, gotHWID, gotOS, gotVer, gotModel)
	}
}

func TestParseXrayAndSingBoxJSONAndFallbackUA(t *testing.T) {
	xrayArray := `[
	  {
	    "remarks": "DE Reality",
	    "outbounds": [
	      {
	        "tag": "proxy",
	        "protocol": "vless",
	        "settings": {"vnext": [{"address": "203.0.113.9", "port": 443, "users": [{"id": "11111111-1111-1111-1111-111111111111", "encryption": "none", "flow": "xtls-rprx-vision"}]}]},
	        "streamSettings": {"network": "tcp", "security": "reality", "realitySettings": {"serverName": "yahoo.com", "fingerprint": "chrome", "publicKey": "pubkey123", "shortId": "abcd"}}
	      },
	      {"tag": "direct", "protocol": "freedom", "settings": {}}
	    ]
	  }
	]`
	nodes, err := ParseContent(xrayArray, "sub-xray")
	if err != nil || len(nodes) != 1 || nodes[0].Name != "DE Reality" || nodes[0].Security != "reality" || nodes[0].PublicKey != "pubkey123" {
		t.Fatalf("xray json parse failed: err=%v nodes=%+v", err, nodes)
	}

	singboxJSON := `{
	  "outbounds": [
	    {"type": "direct", "tag": "direct"},
	    {"type": "vless", "tag": "FI Singbox", "server": "198.51.100.77", "server_port": 443, "uuid": "22222222-2222-2222-2222-222222222222", "tls": {"enabled": true, "server_name": "cdn.fi", "utls": {"fingerprint": "chrome"}}}
	  ]
	}`
	sbNodes, err := ParseContent(singboxJSON, "sub-sb")
	if err != nil || len(sbNodes) != 1 || sbNodes[0].Name != "FI Singbox" || sbNodes[0].Security != "tls" || sbNodes[0].SNI != "cdn.fi" {
		t.Fatalf("sing-box json parse failed: err=%v nodes=%+v", err, sbNodes)
	}

	// Verify automatic fallback when Happ UA returns encrypted happ://crypt
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-hwid") == "" {
			http.Error(w, "missing hwid", 403)
			return
		}
		if r.Header.Get("User-Agent") == "Happ/2.4.0/Windows" {
			_, _ = w.Write([]byte("happ://crypt3/someencryptedpayload"))
			return
		}
		_, _ = w.Write([]byte(xrayArray))
	}))
	defer srv.Close()

	res, err := FetchSubscription(context.Background(), srv.URL, "sub-fb", FetchOptions{
		UserAgent: "Happ/2.4.0/Windows",
		SendHWID:  true,
		HWID:      "abc1234567890",
	})
	if err != nil || len(res.Nodes) != 1 || res.Nodes[0].Name != "DE Reality" {
		t.Fatalf("fallback UA fetch failed: err=%v res=%+v", err, res)
	}
}
