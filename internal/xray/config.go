package xray

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"runtime"
	"strings"

	"sqrt/internal/models"
)

// BuildOptions customizes Xray config generation.
type BuildOptions struct {
	Settings models.AppSettings
	Routing  models.RoutingConfig
	Chain    []models.ServerNode
	APIPort  int
}

// BuildConfig generates a complete Xray-core JSON configuration for multi-hop VPN^n.
func BuildConfig(opts BuildOptions) ([]byte, error) {
	if len(opts.Chain) == 0 && opts.Routing.Mode != models.RoutingModeDirect {
		return nil, errors.New("цепочка серверов пуста — добавьте хотя бы 1 сервер")
	}

	logLevel := opts.Settings.LogLevel
	if logLevel == "" {
		logLevel = "warning"
	}

	// Build ordered outbounds: Hop N-1 ... Hop 0, plus direct & block.
	outbounds := make([]map[string]any, 0, len(opts.Chain)+2)
	hopDomains := make([]string, 0, len(opts.Chain))
	hopIPs := make([]string, 0, len(opts.Chain))

	for i := len(opts.Chain) - 1; i >= 0; i-- {
		node := opts.Chain[i]
		tag := fmt.Sprintf("hop-%d", i)
		var dialerProxy string
		if i > 0 {
			dialerProxy = fmt.Sprintf("hop-%d", i-1)
		}
		ob, err := buildOutbound(node, tag, dialerProxy)
		if err != nil {
			return nil, fmt.Errorf("узел %d (%s): %w", i+1, node.Name, err)
		}
		outbounds = append(outbounds, ob)

		if ip := net.ParseIP(node.Address); ip != nil {
			hopIPs = append(hopIPs, node.Address)
		} else if node.Address != "" {
			hopDomains = append(hopDomains, "full:"+node.Address)
		}
	}

	outbounds = append(outbounds,
		map[string]any{
			"tag":      "direct",
			"protocol": "freedom",
			"settings": map[string]any{},
			"streamSettings": map[string]any{
				"sockopt": map[string]any{
					"domainStrategy": "UseIP",
				},
			},
		},
		map[string]any{
			"tag":      "block",
			"protocol": "blackhole",
			"settings": map[string]any{
				"response": map[string]any{"type": "http"},
			},
		},
		map[string]any{
			"tag":      "dns-out",
			"protocol": "dns",
		},
	)

	// DNS settings resolved early so TUN adapter can use clean IP values.
	remoteDNS := strings.TrimSpace(opts.Routing.RemoteDNS)
	if remoteDNS == "" {
		remoteDNS = "1.1.1.1"
	}
	directDNS := strings.TrimSpace(opts.Routing.DirectDNS)
	if directDNS == "" {
		directDNS = "77.88.8.8"
	}

	tunDNS := []string{"1.1.1.1", "8.8.8.8"}
	if ip := net.ParseIP(remoteDNS); ip != nil {
		if remoteDNS == "8.8.8.8" {
			tunDNS = []string{"8.8.8.8", "1.1.1.1"}
		} else {
			tunDNS = []string{remoteDNS, "8.8.8.8"}
		}
	}

	// Inbounds
	inbounds := []map[string]any{}
	activeInboundTags := []string{"socks-in", "http-in", "dns-internal"}
	hasTun := opts.Settings.TunnelMode == models.TunnelModeTUN || opts.Settings.TunnelMode == models.TunnelModeMixed

	if opts.APIPort > 0 {
		inbounds = append(inbounds, map[string]any{
			"tag":      "api",
			"listen":   "127.0.0.1",
			"port":     opts.APIPort,
			"protocol": "dokodemo-door",
			"settings": map[string]any{"address": "127.0.0.1"},
		})
	}

	if hasTun {
		tunName := opts.Settings.TunName
		if tunName == "" {
			tunName = "SqRT"
		}
		mtu := opts.Settings.TunMTU
		if mtu <= 0 {
			mtu = 1500
		}
		gateways := []string{"172.19.0.1/30"}
		autoRoutes := []string{"0.0.0.0/0"}
		if opts.Settings.EnableIPv6 {
			gateways = append(gateways, "fc00::1/64")
			autoRoutes = append(autoRoutes, "::/0")
		}
		tunDesc := "SqRT Wintun"
		if runtime.GOOS != "windows" {
			tunDesc = "SqRT TUN"
		}
		tunSettings := map[string]any{
			"name":                   tunName,
			"desc":                   tunDesc,
			"mtu":                    mtu,
			"gateway":                gateways,
			"dns":                    tunDNS,
			"autoSystemRoutingTable": autoRoutes,
			"autoOutboundsInterface": "auto",
			"autoSystemDnsToGateway": false,
		}
		if runtime.GOOS == "windows" {
			tunSettings["autoSystemWfpBlockLeak"] = []string{"dns", "misconfigtun"}
		}
		inbounds = append(inbounds, map[string]any{
			"tag":      "tun-in",
			"protocol": "tun",
			"settings": tunSettings,
			"sniffing": map[string]any{
				"enabled":      true,
				"destOverride": []string{"http", "tls", "quic"},
			},
		})
		activeInboundTags = append(activeInboundTags, "tun-in")
	}

	socksPort := opts.Settings.SocksPort
	if socksPort <= 0 {
		socksPort = 10808
	}
	httpPort := opts.Settings.HTTPPort
	if httpPort <= 0 {
		httpPort = 10809
	}

	inbounds = append(inbounds,
		map[string]any{
			"tag":      "socks-in",
			"listen":   "127.0.0.1",
			"port":     socksPort,
			"protocol": "socks",
			"settings": map[string]any{"auth": "noauth", "udp": true},
			"sniffing": map[string]any{
				"enabled":      true,
				"destOverride": []string{"http", "tls", "quic"},
			},
		},
		map[string]any{
			"tag":      "http-in",
			"listen":   "127.0.0.1",
			"port":     httpPort,
			"protocol": "http",
			"settings": map[string]any{},
			"sniffing": map[string]any{
				"enabled":      true,
				"destOverride": []string{"http", "tls", "quic"},
			},
		},
	)

	directDNSDomains := make([]string, 0, len(hopDomains)+8)
	directDNSDomains = append(directDNSDomains, hopDomains...)
	directDNSDomains = append(directDNSDomains, "geosite:private")
	if opts.Routing.Mode == models.RoutingModeRules && opts.Routing.BypassRU {
		directDNSDomains = append(directDNSDomains, "geosite:category-ru", "domain:ru", "domain:xn--p1ai", "domain:su")
	}
	for _, d := range opts.Routing.CustomBypassDomains {
		if c := strings.TrimSpace(d); c != "" {
			directDNSDomains = append(directDNSDomains, normalizeDomainRule(c))
		}
	}

	dnsServers := []any{
		remoteDNS,
		map[string]any{
			"address":      directDNS,
			"domains":      directDNSDomains,
			"skipFallback": true,
		},
	}

	// Routing rules (ordered top-to-bottom)
	exitTag := "direct"
	if len(opts.Chain) > 0 && opts.Routing.Mode != models.RoutingModeDirect {
		exitTag = fmt.Sprintf("hop-%d", len(opts.Chain)-1)
	}

	rules := make([]map[string]any, 0, 12)
	if opts.APIPort > 0 {
		rules = append(rules, map[string]any{
			"type":        "field",
			"inboundTag":  []string{"api"},
			"outboundTag": "api",
		})
	}

	// 0. Hijack system DNS queries entering TUN into Xray's built-in DNS engine.
	if hasTun {
		rules = append(rules, map[string]any{
			"type":        "field",
			"inboundTag":  []string{"tun-in"},
			"port":        53,
			"outboundTag": "dns-out",
		})
	}

	// 1. Bootstrap & anti-loop direct rules for hop endpoints and DirectDNS
	directHostIPs := append([]string{directDNS}, hopIPs...)
	if len(directHostIPs) > 0 {
		rules = append(rules, map[string]any{
			"type":        "field",
			"ip":          directHostIPs,
			"outboundTag": "direct",
		})
	}
	if len(hopDomains) > 0 {
		rules = append(rules, map[string]any{
			"type":        "field",
			"domain":      hopDomains,
			"outboundTag": "direct",
		})
	}

	// 2. Custom force-proxy domains (highest user priority, overrides bypass)
	if len(opts.Routing.CustomProxyDomains) > 0 && exitTag != "direct" {
		rules = append(rules, map[string]any{
			"type":        "field",
			"domain":      normalizeDomainSlice(opts.Routing.CustomProxyDomains),
			"outboundTag": exitTag,
		})
	}

	// 3. Adblock & custom block domains
	var blockDomains []string
	if opts.Routing.BlockAds {
		blockDomains = append(blockDomains, "geosite:category-ads-all")
	}
	blockDomains = append(blockDomains, normalizeDomainSlice(opts.Routing.CustomBlockDomains)...)
	if len(blockDomains) > 0 {
		rules = append(rules, map[string]any{
			"type":        "field",
			"domain":      blockDomains,
			"outboundTag": "block",
		})
	}

	// 4. Bypass LAN
	if opts.Routing.BypassLAN {
		rules = append(rules,
			map[string]any{
				"type":        "field",
				"ip":          []string{"geoip:private"},
				"outboundTag": "direct",
			},
			map[string]any{
				"type":        "field",
				"domain":      []string{"geosite:private"},
				"outboundTag": "direct",
			},
		)
	}

	// 5. Custom bypass domains and IPs
	if len(opts.Routing.CustomBypassDomains) > 0 {
		rules = append(rules, map[string]any{
			"type":        "field",
			"domain":      normalizeDomainSlice(opts.Routing.CustomBypassDomains),
			"outboundTag": "direct",
		})
	}
	if len(opts.Routing.CustomBypassIPs) > 0 {
		rules = append(rules, map[string]any{
			"type":        "field",
			"ip":          cleanSlice(opts.Routing.CustomBypassIPs),
			"outboundTag": "direct",
		})
	}

	// 6. RU bypass when in rules mode
	if opts.Routing.Mode == models.RoutingModeRules && opts.Routing.BypassRU {
		rules = append(rules,
			map[string]any{
				"type":        "field",
				"ip":          []string{"geoip:ru"},
				"outboundTag": "direct",
			},
			map[string]any{
				"type":        "field",
				"domain":      []string{"geosite:category-ru", "domain:ru", "domain:xn--p1ai", "domain:su"},
				"outboundTag": "direct",
			},
		)
	}

	// 7. Catch-all for active inbounds -> exitTag
	rules = append(rules, map[string]any{
		"type":        "field",
		"inboundTag":  activeInboundTags,
		"outboundTag": exitTag,
	})

	root := map[string]any{
		"log": map[string]any{
			"loglevel": logLevel,
		},
		"stats": map[string]any{},
		"policy": map[string]any{
			"system": map[string]any{
				"statsOutboundUplink":   true,
				"statsOutboundDownlink": true,
			},
		},
		"dns": map[string]any{
			"tag":     "dns-internal",
			"servers": dnsServers,
		},
		"inbounds":  inbounds,
		"outbounds": outbounds,
		"routing": map[string]any{
			"domainStrategy": "IPIfNonMatch",
			"rules":          rules,
		},
	}
	if opts.APIPort > 0 {
		root["api"] = map[string]any{
			"tag":      "api",
			"services": []string{"StatsService"},
		}
	}

	return json.MarshalIndent(root, "", "  ")
}

// BuildTestConfig generates a lightweight SOCKS-only Xray config for testing a node or full N-hop chain.
func BuildTestConfig(chain []models.ServerNode, socksPort int) ([]byte, error) {
	if len(chain) == 0 {
		return nil, errors.New("цепочка пуста")
	}
	outbounds := make([]map[string]any, 0, len(chain)+1)
	for i := len(chain) - 1; i >= 0; i-- {
		tag := fmt.Sprintf("hop-%d", i)
		var dialer string
		if i > 0 {
			dialer = fmt.Sprintf("hop-%d", i-1)
		}
		ob, err := buildOutbound(chain[i], tag, dialer)
		if err != nil {
			return nil, err
		}
		outbounds = append(outbounds, ob)
	}
	outbounds = append(outbounds, map[string]any{
		"tag":      "direct",
		"protocol": "freedom",
		"settings": map[string]any{},
	})

	exitTag := fmt.Sprintf("hop-%d", len(chain)-1)
	root := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"inbounds": []map[string]any{
			{
				"tag":      "test-in",
				"listen":   "127.0.0.1",
				"port":     socksPort,
				"protocol": "socks",
				"settings": map[string]any{"auth": "noauth", "udp": true},
			},
		},
		"outbounds": outbounds,
		"routing": map[string]any{
			"domainStrategy": "AsIs",
			"rules": []map[string]any{
				{"type": "field", "inboundTag": []string{"test-in"}, "outboundTag": exitTag},
			},
		},
	}
	return json.MarshalIndent(root, "", "  ")
}

func buildOutbound(node models.ServerNode, tag string, dialerProxy string) (map[string]any, error) {
	if node.Address == "" || node.Port <= 0 {
		return nil, errors.New("некорректный адрес или порт узла")
	}

	var settings map[string]any
	proto := strings.ToLower(node.Protocol)
	netType := strings.ToLower(node.Network)
	if netType == "" {
		netType = "tcp"
	}

	switch proto {
	case models.ProtoVLESS:
		user := map[string]any{
			"id":         node.UUID,
			"encryption": firstOr(node.Encryption, "none"),
		}
		// XTLS Vision flow is only valid on TCP + TLS/REALITY.
		if node.Flow != "" && netType == "tcp" && (node.Security == "tls" || node.Security == "reality") {
			user["flow"] = node.Flow
		}
		settings = map[string]any{
			"vnext": []map[string]any{
				{
					"address": node.Address,
					"port":    node.Port,
					"users":   []map[string]any{user},
				},
			},
		}
	case models.ProtoVMess:
		settings = map[string]any{
			"vnext": []map[string]any{
				{
					"address": node.Address,
					"port":    node.Port,
					"users": []map[string]any{
						{
							"id":       node.UUID,
							"alterId":  node.AlterID,
							"security": firstOr(node.Method, "auto"),
						},
					},
				},
			},
		}
	case models.ProtoTrojan:
		settings = map[string]any{
			"servers": []map[string]any{
				{
					"address":  node.Address,
					"port":     node.Port,
					"password": node.Password,
				},
			},
		}
	case models.ProtoShadowsocks:
		settings = map[string]any{
			"servers": []map[string]any{
				{
					"address":  node.Address,
					"port":     node.Port,
					"method":   firstOr(node.Method, "aes-256-gcm"),
					"password": node.Password,
				},
			},
		}
	case models.ProtoSOCKS:
		srv := map[string]any{
			"address": node.Address,
			"port":    node.Port,
		}
		if node.Username != "" || node.Password != "" {
			srv["users"] = []map[string]any{
				{"user": node.Username, "pass": node.Password},
			}
		}
		settings = map[string]any{
			"servers": []map[string]any{srv},
		}
	case models.ProtoHTTP:
		srv := map[string]any{
			"address": node.Address,
			"port":    node.Port,
		}
		if node.Username != "" || node.Password != "" {
			srv["users"] = []map[string]any{
				{"user": node.Username, "pass": node.Password},
			}
		}
		settings = map[string]any{
			"servers": []map[string]any{srv},
		}
	default:
		return nil, fmt.Errorf("неподдерживаемый протокол: %s", node.Protocol)
	}

	streamSettings := buildStreamSettings(node, netType, dialerProxy)

	return map[string]any{
		"tag":            tag,
		"protocol":       proto,
		"settings":       settings,
		"streamSettings": streamSettings,
	}, nil
}

func buildStreamSettings(node models.ServerNode, netType string, dialerProxy string) map[string]any {
	ss := map[string]any{
		"network": netType,
	}

	switch netType {
	case "ws":
		ws := map[string]any{
			"path": firstOr(node.Path, "/"),
		}
		if node.Host != "" {
			ws["host"] = node.Host
		}
		ss["wsSettings"] = ws
	case "grpc":
		grpc := map[string]any{
			"serviceName": node.ServiceName,
		}
		if strings.EqualFold(node.Mode, "multi") {
			grpc["multiMode"] = true
		}
		ss["grpcSettings"] = grpc
	case "httpupgrade":
		hu := map[string]any{
			"path": firstOr(node.Path, "/"),
		}
		if node.Host != "" {
			hu["host"] = node.Host
		}
		ss["httpupgradeSettings"] = hu
	case "xhttp", "splithttp":
		ss["network"] = "xhttp"
		xh := map[string]any{
			"path": firstOr(node.Path, "/"),
		}
		if node.Host != "" {
			xh["host"] = node.Host
		}
		if node.Mode != "" {
			xh["mode"] = node.Mode
		}
		ss["xhttpSettings"] = xh
	case "h2", "http":
		ss["network"] = "http"
		h2 := map[string]any{
			"path": firstOr(node.Path, "/"),
		}
		if node.Host != "" {
			h2["host"] = strings.Split(node.Host, ",")
		}
		ss["httpSettings"] = h2
	default:
		if node.HeaderType == "http" {
			tcp := map[string]any{
				"header": map[string]any{
					"type": "http",
				},
			}
			ss["tcpSettings"] = tcp
		}
	}

	sec := strings.ToLower(node.Security)
	if node.Protocol == models.ProtoShadowsocks || node.Protocol == models.ProtoSOCKS {
		sec = "none"
	}
	switch sec {
	case "tls":
		ss["security"] = "tls"
		tls := map[string]any{
			"allowInsecure": node.AllowInsecure,
		}
		if sni := firstOr(node.SNI, node.Host); sni != "" {
			tls["serverName"] = sni
		}
		if node.Fingerprint != "" {
			tls["fingerprint"] = node.Fingerprint
		}
		if node.ALPN != "" {
			tls["alpn"] = cleanSlice(strings.Split(node.ALPN, ","))
		}
		ss["tlsSettings"] = tls
	case "reality":
		if node.PublicKey == "" {
			ss["security"] = "none"
			break
		}
		ss["security"] = "reality"
		reality := map[string]any{
			"serverName":  firstOr(node.SNI, node.Host),
			"fingerprint": firstOr(node.Fingerprint, "chrome"),
			"publicKey":   node.PublicKey,
			"shortId":     node.ShortID,
		}
		if node.SpiderX != "" {
			reality["spiderX"] = node.SpiderX
		}
		ss["realitySettings"] = reality
	default:
		ss["security"] = "none"
	}

	if dialerProxy != "" {
		ss["sockopt"] = map[string]any{
			"dialerProxy": dialerProxy,
		}
	}

	return ss
}

func normalizeDomainRule(d string) string {
	d = strings.TrimSpace(d)
	for _, prefix := range []string{"domain:", "full:", "regexp:", "keyword:", "geosite:"} {
		if strings.HasPrefix(d, prefix) {
			return d
		}
	}
	return "domain:" + d
}

func normalizeDomainSlice(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if c := strings.TrimSpace(item); c != "" {
			out = append(out, normalizeDomainRule(c))
		}
	}
	return out
}

func cleanSlice(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if c := strings.TrimSpace(item); c != "" {
			out = append(out, c)
		}
	}
	return out
}

func firstOr(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}
