package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"sqrt/internal/models"
	"sqrt/internal/sys"
)

// Store manages thread-safe atomic persistence of AppState on disk.
type Store struct {
	mu       sync.RWMutex
	filePath string
	state    models.AppState
}

// DefaultState returns sensible initial defaults for a fresh installation.
func DefaultState() models.AppState {
	hwid, _, _ := sys.GetDeviceInfo()
	return models.AppState{
		Settings: models.AppSettings{
			Language:      "ru",
			Theme:         "dark",
			ColorTheme:    "ocean",
			TunnelMode:    models.TunnelModeTUN,
			SocksPort:     10808,
			HTTPPort:      10809,
			TunName:       "SqRT",
			TunMTU:        1500,
			EnableIPv6:    false,
			LogLevel:      "warning",
			SendHWID:      true,
			DeviceHWID:    hwid,
			SubUserAgent:  "Happ/2.4.0/Windows",
			CloseBehavior: "tray",
		},
		Subscriptions: []models.Subscription{},
		Nodes:         []models.ServerNode{},
		ActiveChain:   []string{},
		Routing: models.RoutingConfig{
			Mode:                models.RoutingModeRules,
			BypassLAN:           true,
			BypassRU:            true,
			BlockAds:            false,
			CustomBypassDomains: []string{},
			CustomBypassIPs:     []string{},
			CustomProxyDomains:  []string{},
			CustomBlockDomains:  []string{},
			RemoteDNS:           "1.1.1.1",
			DirectDNS:           "77.88.8.8",
		},
		Presets: []models.ChainPreset{},
	}
}

// NewStore initializes the store under %APPDATA%\SqRT\state.json (migrating legacy PowVPN state if present).
func NewStore() (*Store, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = "."
	}
	appDir := filepath.Join(cfgDir, "SqRT")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return nil, err
	}

	statePath := filepath.Join(appDir, "state.json")
	if _, statErr := os.Stat(statePath); os.IsNotExist(statErr) {
		legacyPath := filepath.Join(cfgDir, "PowVPN", "state.json")
		if rawLegacy, readErr := os.ReadFile(legacyPath); readErr == nil {
			_ = os.WriteFile(statePath, rawLegacy, 0o644)
		}
	}

	s := &Store{
		filePath: statePath,
		state:    DefaultState(),
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// DataDir returns the application data directory path.
func (s *Store) DataDir() string {
	return filepath.Dir(s.filePath)
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filePath)
	if os.IsNotExist(err) {
		return s.saveLocked()
	}
	if err != nil {
		return err
	}

	var loaded models.AppState
	if err := json.Unmarshal(data, &loaded); err != nil {
		return err
	}
	// Apply defaults for any zero-value fields added across versions.
	def := DefaultState()
	if loaded.Settings.Language == "" {
		loaded.Settings.Language = def.Settings.Language
	}
	if loaded.Settings.Theme == "" {
		loaded.Settings.Theme = def.Settings.Theme
	}
	if loaded.Settings.ColorTheme == "" {
		loaded.Settings.ColorTheme = def.Settings.ColorTheme
	}
	if loaded.Settings.TunnelMode == "" {
		loaded.Settings.TunnelMode = def.Settings.TunnelMode
	}
	if loaded.Settings.SocksPort == 0 {
		loaded.Settings.SocksPort = def.Settings.SocksPort
	}
	if loaded.Settings.HTTPPort == 0 {
		loaded.Settings.HTTPPort = def.Settings.HTTPPort
	}
	if loaded.Settings.TunName == "" || loaded.Settings.TunName == "PowVPN" {
		loaded.Settings.TunName = def.Settings.TunName
	}
	if loaded.Settings.TunMTU == 0 {
		loaded.Settings.TunMTU = def.Settings.TunMTU
	}
	if loaded.Settings.LogLevel == "" {
		loaded.Settings.LogLevel = def.Settings.LogLevel
	}
	if loaded.Settings.SubUserAgent == "" {
		loaded.Settings.SubUserAgent = def.Settings.SubUserAgent
		loaded.Settings.SendHWID = true
	}
	if loaded.Settings.DeviceHWID == "" {
		loaded.Settings.DeviceHWID = def.Settings.DeviceHWID
	}
	if loaded.Settings.CloseBehavior == "" {
		loaded.Settings.CloseBehavior = def.Settings.CloseBehavior
	}
	if loaded.Routing.Mode == "" {
		loaded.Routing.Mode = def.Routing.Mode
	}
	if loaded.Routing.RemoteDNS == "" {
		loaded.Routing.RemoteDNS = def.Routing.RemoteDNS
	}
	if loaded.Routing.DirectDNS == "" {
		loaded.Routing.DirectDNS = def.Routing.DirectDNS
	}
	if loaded.Subscriptions == nil {
		loaded.Subscriptions = []models.Subscription{}
	}
	if loaded.Nodes == nil {
		loaded.Nodes = []models.ServerNode{}
	}
	if loaded.ActiveChain == nil {
		loaded.ActiveChain = []string{}
	}
	if loaded.Presets == nil {
		loaded.Presets = []models.ChainPreset{}
	}
	if loaded.Routing.CustomBypassDomains == nil {
		loaded.Routing.CustomBypassDomains = []string{}
	}
	if loaded.Routing.CustomBypassIPs == nil {
		loaded.Routing.CustomBypassIPs = []string{}
	}
	if loaded.Routing.CustomProxyDomains == nil {
		loaded.Routing.CustomProxyDomains = []string{}
	}
	if loaded.Routing.CustomBlockDomains == nil {
		loaded.Routing.CustomBlockDomains = []string{}
	}

	s.state = loaded
	return nil
}

// Get returns a deep-enough copy of AppState.
func (s *Store) Get() models.AppState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	raw, _ := json.Marshal(s.state)
	var copyState models.AppState
	_ = json.Unmarshal(raw, &copyState)
	return copyState
}

// Update mutates state atomically under lock and persists it to disk.
func (s *Store) Update(fn func(*models.AppState) error) (models.AppState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, _ := json.Marshal(s.state)
	var candidate models.AppState
	_ = json.Unmarshal(raw, &candidate)

	if err := fn(&candidate); err != nil {
		return s.state, err
	}
	s.state = candidate
	if err := s.saveLocked(); err != nil {
		return s.state, err
	}
	return s.GetLocked(), nil
}

// GetLocked returns a copy assuming the caller holds s.mu.
func (s *Store) GetLocked() models.AppState {
	raw, _ := json.Marshal(s.state)
	var copyState models.AppState
	_ = json.Unmarshal(raw, &copyState)
	return copyState
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	tmpPath := s.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpPath, s.filePath)
}
