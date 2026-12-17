package parser

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"

	"sqrt/internal/models"
)

// FetchOptions configures client identification and HWID headers for subscription requests.
type FetchOptions struct {
	UserAgent   string
	SendHWID    bool
	HWID        string
	DeviceOS    string
	VerOS       string
	DeviceModel string
}

// SubscriptionFetchResult holds parsed nodes and metadata from a subscription URL.
type SubscriptionFetchResult struct {
	Title         string
	Nodes         []models.ServerNode
	UploadBytes   int64
	DownloadBytes int64
	TotalBytes    int64
	ExpireUnix    int64
}

// FetchSubscription downloads and parses a subscription URL into ServerNodes and metadata.
func FetchSubscription(ctx context.Context, subURL string, subID string, opts FetchOptions) (SubscriptionFetchResult, error) {
	var res SubscriptionFetchResult
	parsedURL, err := url.Parse(strings.TrimSpace(subURL))
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		return res, errors.New("некорректный URL подписки (нужен http:// или https://)")
	}

	primaryUA := strings.TrimSpace(opts.UserAgent)
	if primaryUA == "" {
		primaryUA = "Happ/2.4.0/Windows"
	}

	candidates := []string{primaryUA}
	for _, fb := range []string{"v2RayTun/3.0.0", "FlClashX/0.8.0", "v2rayN/6.60", "ClashMeta/1.18.0"} {
		if !strings.EqualFold(fb, primaryUA) {
			candidates = append(candidates, fb)
		}
	}

	var lastStatus int
	var lastCT string
	var lastSnippet string
	var lastErr error

	for _, ua := range candidates {
		curOpts := opts
		curOpts.UserAgent = ua
		attempt, statusCode, ct, rawBody, fetchErr := fetchOnce(ctx, parsedURL.String(), subID, curOpts)
		if fetchErr == nil && len(attempt.Nodes) > 0 {
			return attempt, nil
		}
		if statusCode > 0 {
			lastStatus = statusCode
			lastCT = ct
			lastSnippet = makeSnippet(rawBody)
		}
		if fetchErr != nil {
			lastErr = fetchErr
		}
		// Keep metadata headers from first 200 response if available
		if attempt.Title != "" && res.Title == "" {
			res.Title = attempt.Title
		}
	}

	if lastSnippet != "" {
		if strings.HasPrefix(strings.ToLower(lastSnippet), "happ://crypt") {
			return res, errors.New("панель вернула зашифрованную ссылку happ://crypt (выберите другой User-Agent в Настройках или отключите шифрование подписки в панели)")
		}
		return res, fmt.Errorf("в подписке не найдено поддерживаемых серверов (HTTP %d, %s): %s", lastStatus, lastCT, lastSnippet)
	}
	if lastErr != nil {
		return res, lastErr
	}
	return res, errors.New("в подписке не найдено ни одного поддерживаемого сервера")
}

func fetchOnce(ctx context.Context, targetURL string, subID string, opts FetchOptions) (SubscriptionFetchResult, int, string, string, error) {
	var res SubscriptionFetchResult
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return res, 0, "", "", err
	}
	req.Header.Set("User-Agent", opts.UserAgent)
	req.Header.Set("Accept", "*/*")

	if opts.SendHWID {
		if opts.HWID != "" {
			req.Header.Set("x-hwid", opts.HWID)
		}
		req.Header.Set("x-device-os", firstNonEmpty(opts.DeviceOS, "Windows"))
		if opts.VerOS != "" {
			req.Header.Set("x-ver-os", opts.VerOS)
		}
		if opts.DeviceModel != "" {
			req.Header.Set("x-device-model", opts.DeviceModel)
		}
	}

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return res, 0, "", "", fmt.Errorf("ошибка загрузки подписки: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return res, resp.StatusCode, resp.Header.Get("Content-Type"), "", err
	}
	bodyStr := string(body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return res, resp.StatusCode, resp.Header.Get("Content-Type"), bodyStr, fmt.Errorf("сервер подписки вернул HTTP %d", resp.StatusCode)
	}

	if title := resp.Header.Get("profile-title"); title != "" {
		res.Title = decodeProfileTitle(title)
	}
	if userInfo := resp.Header.Get("subscription-userinfo"); userInfo != "" {
		res.UploadBytes, res.DownloadBytes, res.TotalBytes, res.ExpireUnix = parseUserInfo(userInfo)
	}

	nodes, parseErr := ParseContent(bodyStr, subID)
	res.Nodes = nodes
	return res, resp.StatusCode, resp.Header.Get("Content-Type"), bodyStr, parseErr
}

func makeSnippet(s string) string {
	s = strings.TrimSpace(strings.TrimPrefix(s, "\ufeff"))
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 140 {
		return s[:140] + "…"
	}
	return s
}

func decodeProfileTitle(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToLower(raw), "base64:") {
		b64 := strings.TrimSpace(raw[7:])
		if decoded, err := decodeBase64Flexible(b64); err == nil {
			return strings.TrimSpace(string(decoded))
		}
	}
	if unescaped, err := url.PathUnescape(raw); err == nil {
		return unescaped
	}
	return raw
}

func parseUserInfo(header string) (upload, download, total, expire int64) {
	parts := strings.Split(header, ";")
	for _, part := range parts {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(kv[0]))
		val, err := strconv.ParseInt(strings.TrimSpace(kv[1]), 10, 64)
		if err != nil {
			continue
		}
		switch key {
		case "upload":
			upload = val
		case "download":
			download = val
		case "total":
			total = val
		case "expire":
			expire = val
		}
	}
	return
}

// ParseContent parses raw text containing URIs, Base64-encoded content, JSON (Xray/sing-box), or Clash YAML.
func ParseContent(content string, subID string) ([]models.ServerNode, error) {
	trimmed := strings.TrimSpace(strings.TrimPrefix(content, "\ufeff"))
	if trimmed == "" {
		return nil, errors.New("пустой ввод")
	}

	// 1. Try JSON subscription (Xray JSON object/array or sing-box JSON).
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		if nodes, ok := parseJSONSubscription(trimmed, subID); ok && len(nodes) > 0 {
			return nodes, nil
		}
	}

	// 2. Try direct URI lines first if proxy URI schemes exist.
	if containsProxyURIScheme(trimmed) {
		nodes := parseURILines(trimmed, subID)
		if len(nodes) > 0 {
			return nodes, nil
		}
	}

	// 3. Try Base64 decoding (standard subscription format, may contain URIs, JSON, or YAML).
	if decoded, err := decodeBase64Flexible(trimmed); err == nil {
		decStr := strings.TrimSpace(strings.TrimPrefix(string(decoded), "\ufeff"))
		if strings.HasPrefix(decStr, "{") || strings.HasPrefix(decStr, "[") {
			if nodes, ok := parseJSONSubscription(decStr, subID); ok && len(nodes) > 0 {
				return nodes, nil
			}
		}
		if containsProxyURIScheme(decStr) {
			nodes := parseURILines(decStr, subID)
			if len(nodes) > 0 {
				return nodes, nil
			}
		}
		if nodes, ok := parseClashYAML(decStr, subID); ok && len(nodes) > 0 {
			return nodes, nil
		}
	}

	// 4. Try Clash / Mihomo YAML format.
	if nodes, ok := parseClashYAML(trimmed, subID); ok && len(nodes) > 0 {
		return nodes, nil
	}

	// 5. Fallback line-by-line scan (handles http:// proxy lines too).
	nodes := parseURILines(trimmed, subID)
	return nodes, nil
}

func containsProxyURIScheme(s string) bool {
	lower := strings.ToLower(s)
	for _, prefix := range []string{"vless://", "vmess://", "trojan://", "ss://", "socks://", "socks5://"} {
		if strings.Contains(lower, prefix) {
			return true
		}
	}
	return false
}

func parseURILines(text string, subID string) []models.ServerNode {
	var nodes []models.ServerNode
	lines := strings.FieldsFunc(text, func(r rune) bool {
		return r == '\n' || r == '\r'
	})
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		if node, err := ParseURI(line, subID); err == nil {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

// ParseURI parses a single proxy share link into a ServerNode.
func ParseURI(raw string, subID string) (models.ServerNode, error) {
	raw = strings.TrimSpace(raw)
	lower := strings.ToLower(raw)

	var node models.ServerNode
	var err error
	switch {
	case strings.HasPrefix(lower, "vless://"):
		node, err = parseVLESS(raw)
	case strings.HasPrefix(lower, "vmess://"):
		node, err = parseVMess(raw)
	case strings.HasPrefix(lower, "trojan://"):
		node, err = parseTrojan(raw)
	case strings.HasPrefix(lower, "ss://"):
		node, err = parseShadowsocks(raw)
	case strings.HasPrefix(lower, "socks://") || strings.HasPrefix(lower, "socks5://"):
		node, err = parseSOCKS(raw)
	case strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://"):
		node, err = parseHTTPProxy(raw)
	default:
		return models.ServerNode{}, fmt.Errorf("неподдерживаемая схема ссылки")
	}
	if err != nil {
		return models.ServerNode{}, err
	}

	node.ID = uuid.NewString()
	node.SubscriptionID = subID
	node.RawURI = raw
	node.LatencyMs = -1
	if strings.TrimSpace(node.Name) == "" {
		node.Name = fmt.Sprintf("%s:%d", node.Address, node.Port)
	}
	return node, nil
}

func parseVLESS(raw string) (models.ServerNode, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return models.ServerNode{}, err
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 || u.Hostname() == "" {
		return models.ServerNode{}, errors.New("некорректный адрес/порт VLESS")
	}
	q := u.Query()
	enc := firstNonEmpty(q.Get("encryption"), "none")
	netType := firstNonEmpty(q.Get("type"), "tcp")
	security := firstNonEmpty(q.Get("security"), "none")

	node := models.ServerNode{
		Name:          unescapeFragment(u.Fragment),
		Protocol:      models.ProtoVLESS,
		Address:       u.Hostname(),
		Port:          port,
		UUID:          u.User.Username(),
		Encryption:    enc,
		Flow:          q.Get("flow"),
		Network:       strings.ToLower(netType),
		HeaderType:    q.Get("headerType"),
		Host:          q.Get("host"),
		Path:          q.Get("path"),
		ServiceName:   firstNonEmpty(q.Get("serviceName"), q.Get("path")),
		Mode:          q.Get("mode"),
		Security:      strings.ToLower(security),
		SNI:           firstNonEmpty(q.Get("sni"), q.Get("peer")),
		Fingerprint:   q.Get("fp"),
		ALPN:          q.Get("alpn"),
		AllowInsecure: isTruthy(firstNonEmpty(q.Get("allowInsecure"), q.Get("insecure"))),
		PublicKey:     q.Get("pbk"),
		ShortID:       q.Get("sid"),
		SpiderX:       q.Get("spx"),
	}
	return node, nil
}

func parseTrojan(raw string) (models.ServerNode, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return models.ServerNode{}, err
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 || u.Hostname() == "" {
		return models.ServerNode{}, errors.New("некорректный адрес/порт Trojan")
	}
	q := u.Query()
	security := firstNonEmpty(q.Get("security"), "tls")
	netType := firstNonEmpty(q.Get("type"), "tcp")

	return models.ServerNode{
		Name:          unescapeFragment(u.Fragment),
		Protocol:      models.ProtoTrojan,
		Address:       u.Hostname(),
		Port:          port,
		Password:      u.User.Username(),
		Network:       strings.ToLower(netType),
		HeaderType:    q.Get("headerType"),
		Host:          q.Get("host"),
		Path:          q.Get("path"),
		ServiceName:   firstNonEmpty(q.Get("serviceName"), q.Get("path")),
		Mode:          q.Get("mode"),
		Security:      strings.ToLower(security),
		SNI:           firstNonEmpty(q.Get("sni"), q.Get("peer")),
		Fingerprint:   q.Get("fp"),
		ALPN:          q.Get("alpn"),
		AllowInsecure: isTruthy(firstNonEmpty(q.Get("allowInsecure"), q.Get("insecure"))),
		PublicKey:     q.Get("pbk"),
		ShortID:       q.Get("sid"),
		SpiderX:       q.Get("spx"),
	}, nil
}

type flexInt int

func (fi *flexInt) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		*fi = 0
		return nil
	}
	if strings.HasPrefix(s, "\"") {
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		if str == "" {
			*fi = 0
			return nil
		}
		v, err := strconv.Atoi(strings.TrimSpace(str))
		if err != nil {
			return err
		}
		*fi = flexInt(v)
		return nil
	}
	var v int
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*fi = flexInt(v)
	return nil
}

type vmessJSON struct {
	PS   string  `json:"ps"`
	Add  string  `json:"add"`
	Port flexInt `json:"port"`
	ID   string  `json:"id"`
	Aid  flexInt `json:"aid"`
	Scy  string  `json:"scy"`
	Net  string  `json:"net"`
	Type string  `json:"type"`
	Host string  `json:"host"`
	Path string  `json:"path"`
	TLS  string  `json:"tls"`
	SNI  string  `json:"sni"`
	ALPN string  `json:"alpn"`
	FP   string  `json:"fp"`
}

func parseVMess(raw string) (models.ServerNode, error) {
	payload := strings.TrimSpace(raw[len("vmess://"):])
	// Support both standard base64-JSON and URL-style vmess://uuid@host:port?...
	if strings.Contains(payload, "@") {
		u, err := url.Parse(raw)
		if err == nil && u.Hostname() != "" && u.Port() != "" {
			port, _ := strconv.Atoi(u.Port())
			q := u.Query()
			return models.ServerNode{
				Name:        unescapeFragment(u.Fragment),
				Protocol:    models.ProtoVMess,
				Address:     u.Hostname(),
				Port:        port,
				UUID:        u.User.Username(),
				Method:      firstNonEmpty(q.Get("encryption"), "auto"),
				Network:     firstNonEmpty(q.Get("type"), "tcp"),
				Host:        q.Get("host"),
				Path:        q.Get("path"),
				ServiceName: q.Get("serviceName"),
				Security:    firstNonEmpty(q.Get("security"), "none"),
				SNI:         q.Get("sni"),
				Fingerprint: q.Get("fp"),
				ALPN:        q.Get("alpn"),
			}, nil
		}
	}

	// Strip optional fragment on base64 payload if any
	if idx := strings.Index(payload, "#"); idx != -1 {
		payload = payload[:idx]
	}
	decoded, err := decodeBase64Flexible(payload)
	if err != nil {
		return models.ServerNode{}, fmt.Errorf("ошибка декодирования VMess: %w", err)
	}
	var vj vmessJSON
	if err := json.Unmarshal(decoded, &vj); err != nil {
		return models.ServerNode{}, fmt.Errorf("ошибка разбора JSON VMess: %w", err)
	}
	if vj.Add == "" || int(vj.Port) <= 0 || vj.ID == "" {
		return models.ServerNode{}, errors.New("неполные данные VMess")
	}
	sec := "none"
	if strings.EqualFold(vj.TLS, "tls") {
		sec = "tls"
	}
	netType := firstNonEmpty(strings.ToLower(vj.Net), "tcp")
	node := models.ServerNode{
		Name:        vj.PS,
		Protocol:    models.ProtoVMess,
		Address:     vj.Add,
		Port:        int(vj.Port),
		UUID:        vj.ID,
		AlterID:     int(vj.Aid),
		Method:      firstNonEmpty(vj.Scy, "auto"),
		Network:     netType,
		HeaderType:  vj.Type,
		Host:        vj.Host,
		Path:        vj.Path,
		ServiceName: vj.Path,
		Security:    sec,
		SNI:         firstNonEmpty(vj.SNI, vj.Host),
		ALPN:        vj.ALPN,
		Fingerprint: vj.FP,
	}
	return node, nil
}

func parseShadowsocks(raw string) (models.ServerNode, error) {
	rest := raw[len("ss://"):]
	var fragment string
	if idx := strings.Index(rest, "#"); idx != -1 {
		fragment = unescapeFragment(rest[idx+1:])
		rest = rest[:idx]
	}
	// Strip query string (e.g., ?plugin=...)
	if idx := strings.Index(rest, "?"); idx != -1 {
		rest = rest[:idx]
	}

	var userInfo, hostPort string
	if idx := strings.Index(rest, "@"); idx != -1 {
		left := rest[:idx]
		hostPort = rest[idx+1:]
		if strings.Contains(left, ":") {
			userInfo = left
		} else {
			dec, err := decodeBase64Flexible(left)
			if err != nil {
				return models.ServerNode{}, errors.New("ошибка декодирования SS userinfo")
			}
			userInfo = string(dec)
		}
	} else {
		dec, err := decodeBase64Flexible(rest)
		if err != nil {
			return models.ServerNode{}, errors.New("ошибка декодирования SS ссылки")
		}
		full := string(dec)
		atIdx := strings.LastIndex(full, "@")
		if atIdx == -1 {
			return models.ServerNode{}, errors.New("некорректный формат SS")
		}
		userInfo = full[:atIdx]
		hostPort = full[atIdx+1:]
	}

	colon := strings.Index(userInfo, ":")
	if colon == -1 {
		return models.ServerNode{}, errors.New("некорректный метод/пароль SS")
	}
	method := userInfo[:colon]
	password := userInfo[colon+1:]

	u, err := url.Parse("ss://" + hostPort)
	if err != nil || u.Hostname() == "" || u.Port() == "" {
		return models.ServerNode{}, errors.New("некорректный адрес/порт SS")
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 {
		return models.ServerNode{}, errors.New("некорректный порт SS")
	}

	return models.ServerNode{
		Name:     fragment,
		Protocol: models.ProtoShadowsocks,
		Address:  u.Hostname(),
		Port:     port,
		Method:   method,
		Password: password,
	}, nil
}

func parseSOCKS(raw string) (models.ServerNode, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.Port() == "" {
		return models.ServerNode{}, errors.New("некорректная ссылка SOCKS")
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 {
		return models.ServerNode{}, errors.New("некорректный порт SOCKS")
	}
	pass, _ := u.User.Password()
	return models.ServerNode{
		Name:     unescapeFragment(u.Fragment),
		Protocol: models.ProtoSOCKS,
		Address:  u.Hostname(),
		Port:     port,
		Username: u.User.Username(),
		Password: pass,
	}, nil
}

func parseHTTPProxy(raw string) (models.ServerNode, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.Port() == "" {
		return models.ServerNode{}, errors.New("некорректная ссылка HTTP прокси")
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 {
		return models.ServerNode{}, errors.New("некорректный порт HTTP прокси")
	}
	pass, _ := u.User.Password()
	sec := "none"
	if strings.EqualFold(u.Scheme, "https") {
		sec = "tls"
	}
	return models.ServerNode{
		Name:     unescapeFragment(u.Fragment),
		Protocol: models.ProtoHTTP,
		Address:  u.Hostname(),
		Port:     port,
		Username: u.User.Username(),
		Password: pass,
		Security: sec,
	}, nil
}

type clashConfig struct {
	Proxies []map[string]any `yaml:"proxies"`
}

func parseClashYAML(content string, subID string) ([]models.ServerNode, bool) {
	var cfg clashConfig
	if err := yaml.Unmarshal([]byte(content), &cfg); err != nil || len(cfg.Proxies) == 0 {
		return nil, false
	}

	var nodes []models.ServerNode
	for _, p := range cfg.Proxies {
		ptype := strings.ToLower(strVal(p["type"]))
		name := strVal(p["name"])
		server := strVal(p["server"])
		port := intVal(p["port"])
		if server == "" || port <= 0 {
			continue
		}

		var node models.ServerNode
		node.ID = uuid.NewString()
		node.SubscriptionID = subID
		node.Name = name
		node.Address = server
		node.Port = port
		node.LatencyMs = -1

		switch ptype {
		case "vless":
			node.Protocol = models.ProtoVLESS
			node.UUID = strVal(p["uuid"])
			node.Encryption = "none"
			node.Flow = strVal(p["flow"])
			node.Network = firstNonEmpty(strings.ToLower(strVal(p["network"])), "tcp")
			node.SNI = firstNonEmpty(strVal(p["servername"]), strVal(p["sni"]))
			node.Fingerprint = strVal(p["client-fingerprint"])
			node.AllowInsecure = boolVal(p["skip-cert-verify"])
			if boolVal(p["tls"]) {
				node.Security = "tls"
			} else {
				node.Security = "none"
			}
			if ro, ok := p["reality-opts"].(map[string]any); ok {
				node.Security = "reality"
				node.PublicKey = strVal(ro["public-key"])
				node.ShortID = strVal(ro["short-id"])
			}
			applyClashTransport(&node, p)
		case "vmess":
			node.Protocol = models.ProtoVMess
			node.UUID = strVal(p["uuid"])
			node.AlterID = intVal(p["alterId"])
			node.Method = firstNonEmpty(strVal(p["cipher"]), "auto")
			node.Network = firstNonEmpty(strings.ToLower(strVal(p["network"])), "tcp")
			node.SNI = firstNonEmpty(strVal(p["servername"]), strVal(p["sni"]))
			node.Fingerprint = strVal(p["client-fingerprint"])
			node.AllowInsecure = boolVal(p["skip-cert-verify"])
			if boolVal(p["tls"]) {
				node.Security = "tls"
			} else {
				node.Security = "none"
			}
			applyClashTransport(&node, p)
		case "trojan":
			node.Protocol = models.ProtoTrojan
			node.Password = strVal(p["password"])
			node.Network = firstNonEmpty(strings.ToLower(strVal(p["network"])), "tcp")
			node.Security = "tls"
			node.SNI = strVal(p["sni"])
			node.Fingerprint = strVal(p["client-fingerprint"])
			node.AllowInsecure = boolVal(p["skip-cert-verify"])
			if ro, ok := p["reality-opts"].(map[string]any); ok {
				node.Security = "reality"
				node.PublicKey = strVal(ro["public-key"])
				node.ShortID = strVal(ro["short-id"])
			}
			applyClashTransport(&node, p)
		case "ss":
			node.Protocol = models.ProtoShadowsocks
			node.Method = strVal(p["cipher"])
			node.Password = strVal(p["password"])
		case "socks5":
			node.Protocol = models.ProtoSOCKS
			node.Username = strVal(p["username"])
			node.Password = strVal(p["password"])
		case "http":
			node.Protocol = models.ProtoHTTP
			node.Username = strVal(p["username"])
			node.Password = strVal(p["password"])
			if boolVal(p["tls"]) {
				node.Security = "tls"
			}
		default:
			continue
		}
		if node.Name == "" {
			node.Name = fmt.Sprintf("%s:%d", node.Address, node.Port)
		}
		nodes = append(nodes, node)
	}
	return nodes, len(nodes) > 0
}

func applyClashTransport(node *models.ServerNode, p map[string]any) {
	if ws, ok := p["ws-opts"].(map[string]any); ok {
		node.Path = strVal(ws["path"])
		if hdrs, ok := ws["headers"].(map[string]any); ok {
			node.Host = firstNonEmpty(strVal(hdrs["Host"]), strVal(hdrs["host"]))
		}
	}
	if grpc, ok := p["grpc-opts"].(map[string]any); ok {
		node.ServiceName = strVal(grpc["grpc-service-name"])
	}
	if hu, ok := p["http-opts"].(map[string]any); ok {
		if paths, ok := hu["path"].([]any); ok && len(paths) > 0 {
			node.Path = strVal(paths[0])
		}
	}
}

func decodeBase64Flexible(s string) ([]byte, error) {
	clean := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, s)
	if m := len(clean) % 4; m != 0 {
		clean += strings.Repeat("=", 4-m)
	}
	if b, err := base64.StdEncoding.DecodeString(clean); err == nil {
		return b, nil
	}
	return base64.URLEncoding.DecodeString(clean)
}

func unescapeFragment(frag string) string {
	if frag == "" {
		return ""
	}
	if u, err := url.PathUnescape(frag); err == nil {
		return strings.TrimSpace(u)
	}
	return strings.TrimSpace(frag)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func isTruthy(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "1" || v == "true" || v == "yes"
}

func strVal(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

func intVal(v any) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		i, _ := strconv.Atoi(t)
		return i
	default:
		return 0
	}
}

func boolVal(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return isTruthy(t)
	default:
		return false
	}
}

// parseJSONSubscription parses Xray JSON (single config or array of configs) and sing-box JSON.
func parseJSONSubscription(content string, subID string) ([]models.ServerNode, bool) {
	var raw any
	if err := json.Unmarshal([]byte(content), &raw); err != nil {
		return nil, false
	}

	var nodes []models.ServerNode
	switch v := raw.(type) {
	case []any:
		for _, item := range v {
			if obj, ok := item.(map[string]any); ok {
				nodes = append(nodes, parseJSONConfigObject(obj, subID)...)
			}
		}
	case map[string]any:
		nodes = append(nodes, parseJSONConfigObject(v, subID)...)
	}
	return nodes, len(nodes) > 0
}

func parseJSONConfigObject(obj map[string]any, subID string) []models.ServerNode {
	remarks := strVal(obj["remarks"])
	outboundsRaw, ok := obj["outbounds"].([]any)
	if !ok {
		return nil
	}

	var nodes []models.ServerNode
	for _, obAny := range outboundsRaw {
		ob, ok := obAny.(map[string]any)
		if !ok {
			continue
		}
		// Detect sing-box outbound ("type" field + "server") vs Xray outbound ("protocol" field + "settings")
		if _, hasType := ob["type"]; hasType && ob["protocol"] == nil {
			if n, ok := parseSingBoxOutbound(ob, subID, remarks); ok {
				nodes = append(nodes, n)
			}
			continue
		}
		if n, ok := parseXrayOutbound(ob, subID, remarks); ok {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

func parseXrayOutbound(ob map[string]any, subID string, remarks string) (models.ServerNode, bool) {
	proto := strings.ToLower(strVal(ob["protocol"]))
	tag := strVal(ob["tag"])
	settings, _ := ob["settings"].(map[string]any)
	if settings == nil {
		return models.ServerNode{}, false
	}

	var node models.ServerNode
	node.ID = uuid.NewString()
	node.SubscriptionID = subID
	node.LatencyMs = -1
	node.Name = firstNonEmpty(remarks, tag)

	switch proto {
	case models.ProtoVLESS:
		vnext, _ := settings["vnext"].([]any)
		if len(vnext) == 0 {
			return models.ServerNode{}, false
		}
		srv, _ := vnext[0].(map[string]any)
		users, _ := srv["users"].([]any)
		if len(users) == 0 {
			return models.ServerNode{}, false
		}
		usr, _ := users[0].(map[string]any)
		node.Protocol = models.ProtoVLESS
		node.Address = strVal(srv["address"])
		node.Port = intVal(srv["port"])
		node.UUID = strVal(usr["id"])
		node.Encryption = firstNonEmpty(strVal(usr["encryption"]), "none")
		node.Flow = strVal(usr["flow"])
	case models.ProtoVMess:
		vnext, _ := settings["vnext"].([]any)
		if len(vnext) == 0 {
			return models.ServerNode{}, false
		}
		srv, _ := vnext[0].(map[string]any)
		users, _ := srv["users"].([]any)
		if len(users) == 0 {
			return models.ServerNode{}, false
		}
		usr, _ := users[0].(map[string]any)
		node.Protocol = models.ProtoVMess
		node.Address = strVal(srv["address"])
		node.Port = intVal(srv["port"])
		node.UUID = strVal(usr["id"])
		node.AlterID = intVal(usr["alterId"])
		node.Method = firstNonEmpty(strVal(usr["security"]), "auto")
	case models.ProtoTrojan:
		servers, _ := settings["servers"].([]any)
		if len(servers) == 0 {
			return models.ServerNode{}, false
		}
		srv, _ := servers[0].(map[string]any)
		node.Protocol = models.ProtoTrojan
		node.Address = strVal(srv["address"])
		node.Port = intVal(srv["port"])
		node.Password = strVal(srv["password"])
	case models.ProtoShadowsocks:
		servers, _ := settings["servers"].([]any)
		if len(servers) == 0 {
			return models.ServerNode{}, false
		}
		srv, _ := servers[0].(map[string]any)
		node.Protocol = models.ProtoShadowsocks
		node.Address = strVal(srv["address"])
		node.Port = intVal(srv["port"])
		node.Method = strVal(srv["method"])
		node.Password = strVal(srv["password"])
	case models.ProtoSOCKS, models.ProtoHTTP:
		servers, _ := settings["servers"].([]any)
		if len(servers) == 0 {
			return models.ServerNode{}, false
		}
		srv, _ := servers[0].(map[string]any)
		node.Protocol = proto
		node.Address = strVal(srv["address"])
		node.Port = intVal(srv["port"])
		if users, ok := srv["users"].([]any); ok && len(users) > 0 {
			if usr, ok := users[0].(map[string]any); ok {
				node.Username = strVal(usr["user"])
				node.Password = strVal(usr["pass"])
			}
		}
	default:
		return models.ServerNode{}, false
	}

	if node.Address == "" || node.Port <= 0 {
		return models.ServerNode{}, false
	}
	if node.Name == "" {
		node.Name = fmt.Sprintf("%s:%d", node.Address, node.Port)
	}

	if ss, ok := ob["streamSettings"].(map[string]any); ok {
		node.Network = firstNonEmpty(strings.ToLower(strVal(ss["network"])), "tcp")
		node.Security = firstNonEmpty(strings.ToLower(strVal(ss["security"])), "none")
		if ws, ok := ss["wsSettings"].(map[string]any); ok {
			node.Path = strVal(ws["path"])
			node.Host = strVal(ws["host"])
			if hdrs, ok := ws["headers"].(map[string]any); ok && node.Host == "" {
				node.Host = firstNonEmpty(strVal(hdrs["Host"]), strVal(hdrs["host"]))
			}
		}
		if grpc, ok := ss["grpcSettings"].(map[string]any); ok {
			node.ServiceName = strVal(grpc["serviceName"])
			if boolVal(grpc["multiMode"]) {
				node.Mode = "multi"
			}
		}
		if hu, ok := ss["httpupgradeSettings"].(map[string]any); ok {
			node.Path = strVal(hu["path"])
			node.Host = strVal(hu["host"])
		}
		if xh, ok := ss["xhttpSettings"].(map[string]any); ok {
			node.Path = strVal(xh["path"])
			node.Host = strVal(xh["host"])
			node.Mode = strVal(xh["mode"])
		}
		if tls, ok := ss["tlsSettings"].(map[string]any); ok {
			node.SNI = strVal(tls["serverName"])
			node.Fingerprint = strVal(tls["fingerprint"])
			node.AllowInsecure = boolVal(tls["allowInsecure"])
			if alpn, ok := tls["alpn"].([]any); ok && len(alpn) > 0 {
				var parts []string
				for _, a := range alpn {
					parts = append(parts, strVal(a))
				}
				node.ALPN = strings.Join(parts, ",")
			}
		}
		if real, ok := ss["realitySettings"].(map[string]any); ok {
			node.SNI = strVal(real["serverName"])
			node.Fingerprint = strVal(real["fingerprint"])
			node.PublicKey = strVal(real["publicKey"])
			node.ShortID = strVal(real["shortId"])
			node.SpiderX = strVal(real["spiderX"])
		}
	}

	return node, true
}

func parseSingBoxOutbound(ob map[string]any, subID string, remarks string) (models.ServerNode, bool) {
	sbType := strings.ToLower(strVal(ob["type"]))
	addr := strVal(ob["server"])
	port := intVal(ob["server_port"])
	if addr == "" || port <= 0 {
		return models.ServerNode{}, false
	}

	var node models.ServerNode
	node.ID = uuid.NewString()
	node.SubscriptionID = subID
	node.LatencyMs = -1
	node.Address = addr
	node.Port = port
	node.Name = firstNonEmpty(strVal(ob["tag"]), remarks, fmt.Sprintf("%s:%d", addr, port))
	node.Network = "tcp"
	node.Security = "none"

	switch sbType {
	case "vless":
		node.Protocol = models.ProtoVLESS
		node.UUID = strVal(ob["uuid"])
		node.Encryption = "none"
		node.Flow = strVal(ob["flow"])
	case "vmess":
		node.Protocol = models.ProtoVMess
		node.UUID = strVal(ob["uuid"])
		node.AlterID = intVal(ob["alter_id"])
		node.Method = firstNonEmpty(strVal(ob["security"]), "auto")
	case "trojan":
		node.Protocol = models.ProtoTrojan
		node.Password = strVal(ob["password"])
	case "shadowsocks":
		node.Protocol = models.ProtoShadowsocks
		node.Method = strVal(ob["method"])
		node.Password = strVal(ob["password"])
	case "socks":
		node.Protocol = models.ProtoSOCKS
		node.Username = strVal(ob["username"])
		node.Password = strVal(ob["password"])
	case "http":
		node.Protocol = models.ProtoHTTP
		node.Username = strVal(ob["username"])
		node.Password = strVal(ob["password"])
	default:
		return models.ServerNode{}, false
	}

	if tls, ok := ob["tls"].(map[string]any); ok && boolVal(tls["enabled"]) {
		node.Security = "tls"
		node.SNI = strVal(tls["server_name"])
		node.AllowInsecure = boolVal(tls["insecure"])
		if utls, ok := tls["utls"].(map[string]any); ok {
			node.Fingerprint = strVal(utls["fingerprint"])
		}
		if real, ok := tls["reality"].(map[string]any); ok && boolVal(real["enabled"]) {
			node.Security = "reality"
			node.PublicKey = strVal(real["public_key"])
			node.ShortID = strVal(real["short_id"])
		}
	}
	if tr, ok := ob["transport"].(map[string]any); ok {
		tType := strings.ToLower(strVal(tr["type"]))
		if tType != "" {
			node.Network = tType
		}
		node.Path = strVal(tr["path"])
		node.ServiceName = strVal(tr["service_name"])
		if hdrs, ok := tr["headers"].(map[string]any); ok {
			node.Host = firstNonEmpty(strVal(hdrs["Host"]), strVal(hdrs["host"]))
		}
	}
	return node, true
}
