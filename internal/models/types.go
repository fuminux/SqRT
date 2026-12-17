package models

import "time"

// Protocol constants supported by the parser and Xray config generator.
const (
	ProtoVLESS       = "vless"
	ProtoVMess       = "vmess"
	ProtoTrojan      = "trojan"
	ProtoShadowsocks = "shadowsocks"
	ProtoSOCKS       = "socks"
	ProtoHTTP        = "http"
)

// TunnelMode defines how Xray attaches to Windows.
const (
	TunnelModeTUN         = "tun"         // Layer-3 Wintun adapter (requires Admin)
	TunnelModeSystemProxy = "systemproxy" // Windows Internet Settings HTTP/SOCKS proxy (no Admin required)
	TunnelModeMixed       = "mixed"       // TUN + System Proxy
)

// RoutingMode defines the high-level routing behavior.
const (
	RoutingModeRules  = "rules"  // Bypass LAN/RU/custom rules, proxy everything else
	RoutingModeGlobal = "global" // Proxy everything except LAN & hop servers
	RoutingModeDirect = "direct" // Direct connection (pass-through)
)

// ServerNode represents a single proxy node parsed from URI, subscription, or manual input.
type ServerNode struct {
	ID             string            `json:"id"`
	SubscriptionID string            `json:"subscriptionId,omitempty"`
	Name           string            `json:"name"`
	Protocol       string            `json:"protocol"`
	Address        string            `json:"address"`
	Port           int               `json:"port"`
	RawURI         string            `json:"rawUri,omitempty"`
	LatencyMs      int64             `json:"latencyMs"` // -1 = untested/error, >=0 = ms
	LastTestedAt   *time.Time        `json:"lastTestedAt,omitempty"`

	// Auth / User fields
	UUID       string `json:"uuid,omitempty"`
	Password   string `json:"password,omitempty"`
	Method     string `json:"method,omitempty"`     // Shadowsocks cipher or VMess security
	Encryption string `json:"encryption,omitempty"` // VLESS encryption ("none" default)
	Flow       string `json:"flow,omitempty"`       // e.g. "xtls-rprx-vision"
	AlterID    int    `json:"alterId,omitempty"`
	Username   string `json:"username,omitempty"`

	// Transport fields
	Network     string            `json:"network,omitempty"`     // tcp, ws, grpc, httpupgrade, xhttp, h2
	Host        string            `json:"host,omitempty"`        // WS/HTTP host header
	Path        string            `json:"path,omitempty"`        // WS/HTTPUpgrade/XHTTP path
	ServiceName string            `json:"serviceName,omitempty"` // gRPC serviceName
	Mode        string            `json:"mode,omitempty"`        // gRPC mode (gun/multi) or xhttp mode
	HeaderType  string            `json:"headerType,omitempty"`  // tcp header type (none/http)
	Extra       map[string]string `json:"extra,omitempty"`

	// Security / TLS / REALITY fields
	Security      string `json:"security,omitempty"` // none, tls, reality
	SNI           string `json:"sni,omitempty"`
	Fingerprint   string `json:"fingerprint,omitempty"`
	ALPN          string `json:"alpn,omitempty"` // comma-separated
	AllowInsecure bool   `json:"allowInsecure,omitempty"`
	PublicKey     string `json:"publicKey,omitempty"` // REALITY pbk
	ShortID       string `json:"shortId,omitempty"`   // REALITY sid
	SpiderX       string `json:"spiderX,omitempty"`   // REALITY spx
}

// Subscription represents a remote subscription URL with parsed metadata.
type Subscription struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	URL           string     `json:"url"`
	Enabled       bool       `json:"enabled"`
	AutoUpdateMin int        `json:"autoUpdateMin"`
	NodeCount     int        `json:"nodeCount"`
	UploadBytes   int64      `json:"uploadBytes,omitempty"`
	DownloadBytes int64      `json:"downloadBytes,omitempty"`
	TotalBytes    int64      `json:"totalBytes,omitempty"`
	ExpireUnix    int64      `json:"expireUnix,omitempty"`
	LastUpdated   *time.Time `json:"lastUpdated,omitempty"`
	LastError     string     `json:"lastError,omitempty"`
}

// RoutingConfig controls bypass & split-tunneling rules.
type RoutingConfig struct {
	Mode                string   `json:"mode"` // rules | global | direct
	BypassLAN           bool     `json:"bypassLan"`
	BypassRU            bool     `json:"bypassRu"`
	BlockAds            bool     `json:"blockAds"`
	CustomBypassDomains []string `json:"customBypassDomains"`
	CustomBypassIPs     []string `json:"customBypassIps"`
	CustomProxyDomains  []string `json:"customProxyDomains"`
	CustomBlockDomains  []string `json:"customBlockDomains"`
	RemoteDNS           string   `json:"remoteDns"` // e.g. "1.1.1.1"
	DirectDNS           string   `json:"directDns"` // e.g. "77.88.8.8"
}

// ChainPreset stores a reusable multi-hop VPN^n configuration.
type ChainPreset struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description,omitempty"`
	HopIDs      []string      `json:"hopIds"` // Ordered: Hop 1 (Entry) -> ... -> Hop N (Exit)
	TunnelMode  string        `json:"tunnelMode"`
	Routing     RoutingConfig `json:"routing"`
	UpdatedAt   time.Time     `json:"updatedAt"`
}

// AppSettings holds global client preferences.
type AppSettings struct {
	Language         string `json:"language"`   // ru | en
	Theme            string `json:"theme"`      // dark | light
	ColorTheme       string `json:"colorTheme"` // ocean | amber | radiation | winter | sakura | bloody
	DisableParticles bool   `json:"disableParticles"`
	TunnelMode       string `json:"tunnelMode"`
	SocksPort        int    `json:"socksPort"`
	HTTPPort         int    `json:"httpPort"`
	TunName          string `json:"tunName"`
	TunMTU           int    `json:"tunMtu"`
	EnableIPv6       bool   `json:"enableIpv6"`
	LogLevel         string `json:"logLevel"`
	AutoConnect      bool   `json:"autoConnect"`
	ActivePresetID   string `json:"activePresetId,omitempty"`
	SendHWID         bool   `json:"sendHwid"`
	DeviceHWID       string `json:"deviceHwid"`
	SubUserAgent     string `json:"subUserAgent"`
	CloseBehavior    string `json:"closeBehavior"` // "tray" | "exit"
}

// UpdateInfo describes an available GitHub release update.
type UpdateInfo struct {
	Available      bool   `json:"available"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	ReleaseURL     string `json:"releaseUrl"`
	AssetName      string `json:"assetName,omitempty"`
	AssetURL       string `json:"assetUrl,omitempty"`
	AssetSize      int64  `json:"assetSize,omitempty"`
	Notes          string `json:"notes,omitempty"`
}

// AppState is the persisted root application state.
type AppState struct {
	Settings      AppSettings    `json:"settings"`
	Subscriptions []Subscription `json:"subscriptions"`
	Nodes         []ServerNode   `json:"nodes"`
	ActiveChain   []string       `json:"activeChain"` // Ordered ServerNode IDs
	Routing       RoutingConfig  `json:"routing"`
	Presets       []ChainPreset  `json:"presets"`
}

// ConnectionStatus represents real-time VPN state pushed to the UI.
type ConnectionStatus struct {
	State         string   `json:"state"` // disconnected | connecting | connected | error
	Error         string   `json:"error,omitempty"`
	Platform      string   `json:"platform"` // windows | linux
	IsElevated    bool     `json:"isElevated"`
	TunnelMode    string   `json:"tunnelMode"`
	RoutingMode   string   `json:"routingMode"`
	HopCount      int      `json:"hopCount"`
	HopNames      []string `json:"hopNames"`
	ConnectedAt   int64    `json:"connectedAt,omitempty"`
	UplinkBytes   int64    `json:"uplinkBytes"`
	DownlinkBytes int64    `json:"downlinkBytes"`
	UplinkBps     int64    `json:"uplinkBps"`
	DownlinkBps   int64    `json:"downlinkBps"`
	XrayVersion   string   `json:"xrayVersion"`
}

// ChainTestResult reports real end-to-end verification of a multi-hop chain.
type ChainTestResult struct {
	Success   bool   `json:"success"`
	LatencyMs int64  `json:"latencyMs"`
	ExitIP    string `json:"exitIp,omitempty"`
	Country   string `json:"country,omitempty"`
	Error     string `json:"error,omitempty"`
}
