package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/google/uuid"
	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"

	"sqrt/internal/models"
	"sqrt/internal/parser"
	"sqrt/internal/storage"
	"sqrt/internal/sys"
	"sqrt/internal/tray"
	"sqrt/internal/updater"
	"sqrt/internal/xray"
)

// App exposes backend capabilities to the WebView2 UI via Wails bindings.
type App struct {
	ctx    context.Context
	store  *storage.Store
	runner *xray.Runner
	tray   *tray.Tray

	statusMu      sync.Mutex
	connState     string // disconnected | connecting | connected | error
	connErr       string
	lastUplink    int64
	lastDownlink  int64
	uplinkBps     int64
	downlinkBps   int64
	stopTicker    chan struct{}
	quitting      bool
}

// NewApp creates the application controller.
func NewApp() (*App, error) {
	store, err := storage.NewStore()
	if err != nil {
		return nil, err
	}
	app := &App{
		store:     store,
		connState: "disconnected",
	}
	app.runner = xray.NewRunner(
		store.DataDir(),
		func(line string) {
			if app.ctx != nil {
				wailsrt.EventsEmit(app.ctx, "vpn:log", line)
			}
		},
		func(err error) {
			app.statusMu.Lock()
			app.connState = "error"
			if err != nil {
				app.connErr = "Ядро Xray остановилось: " + err.Error()
			} else {
				app.connErr = "Ядро Xray остановилось"
			}
			app.uplinkBps = 0
			app.downlinkBps = 0
			app.statusMu.Unlock()
			app.emitStatus()
		},
	)
	return app, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.stopTicker = make(chan struct{})
	go a.statsLoop()

	a.tray = tray.Start(tray.Callbacks{
		OnShow: func() {
			a.ShowWindow()
		},
		OnToggle: func() {
			if a.runner.IsRunning() {
				_ = a.Disconnect()
			} else {
				_ = a.Connect()
			}
		},
		OnExit: func() {
			a.QuitApp()
		},
	})
	a.syncTrayStatus()

	st := a.store.Get()
	if st.Settings.AutoConnect && len(st.ActiveChain) > 0 {
		go func() {
			time.Sleep(400 * time.Millisecond)
			_ = a.Connect()
		}()
	}
}

func (a *App) beforeClose(ctx context.Context) bool {
	a.statusMu.Lock()
	quitting := a.quitting
	a.statusMu.Unlock()
	if quitting {
		return false
	}
	st := a.store.Get()
	if st.Settings.CloseBehavior != "exit" && a.tray != nil && a.tray.IsActive() {
		wailsrt.WindowHide(ctx)
		return true
	}
	return false
}

func (a *App) shutdown(ctx context.Context) {
	if a.stopTicker != nil {
		select {
		case <-a.stopTicker:
		default:
			close(a.stopTicker)
		}
	}
	if a.tray != nil {
		a.tray.Close()
	}
	_ = a.runner.Stop()
	_ = sys.ClearSystemProxy()
}

func (a *App) statsLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-a.stopTicker:
			return
		case <-ticker.C:
			if !a.runner.IsRunning() {
				continue
			}
			up, down := a.runner.QueryTrafficStats()
			a.statusMu.Lock()
			if up >= a.lastUplink {
				a.uplinkBps = up - a.lastUplink
			} else {
				a.uplinkBps = 0
			}
			if down >= a.lastDownlink {
				a.downlinkBps = down - a.lastDownlink
			} else {
				a.downlinkBps = 0
			}
			a.lastUplink = up
			a.lastDownlink = down
			a.statusMu.Unlock()
			a.emitStatus()
		}
	}
}

func (a *App) emitStatus() {
	a.syncTrayStatus()
	if a.ctx != nil {
		wailsrt.EventsEmit(a.ctx, "vpn:status", a.GetStatus())
	}
}

func (a *App) syncTrayStatus() {
	if a.tray == nil {
		return
	}
	st := a.GetStatus()
	lang := a.store.Get().Settings.Language
	if lang == "" {
		lang = "ru"
	}
	tip := "SqRT — Отключено"
	if lang == "en" {
		tip = "SqRT — Disconnected"
	}
	switch st.State {
	case "connected":
		if lang == "en" {
			tip = fmt.Sprintf("SqRT — Connected (%d hops)", st.HopCount)
		} else {
			tip = fmt.Sprintf("SqRT — Подключено (%d узел/ов)", st.HopCount)
		}
	case "connecting":
		if lang == "en" {
			tip = "SqRT — Connecting..."
		} else {
			tip = "SqRT — Подключение..."
		}
	case "error":
		if lang == "en" {
			tip = "SqRT — Error"
		} else {
			tip = "SqRT — Ошибка"
		}
	}
	a.tray.SetStatus(st.State == "connected", lang, tip)
}

// GetState returns the persisted application state.
func (a *App) GetState() models.AppState {
	return a.store.Get()
}

// GetStatus returns the live connection and adapter status.
func (a *App) GetStatus() models.ConnectionStatus {
	st := a.store.Get()
	chainNodes := a.resolveChainNodes(st)
	hopNames := make([]string, 0, len(chainNodes))
	for _, n := range chainNodes {
		hopNames = append(hopNames, n.Name)
	}

	a.statusMu.Lock()
	state := a.connState
	errStr := a.connErr
	up := a.lastUplink
	down := a.lastDownlink
	upBps := a.uplinkBps
	downBps := a.downlinkBps
	a.statusMu.Unlock()

	if a.runner.IsRunning() && state != "connected" {
		state = "connected"
	} else if !a.runner.IsRunning() && state == "connected" {
		state = "disconnected"
	}

	return models.ConnectionStatus{
		State:         state,
		Error:         errStr,
		Platform:      runtime.GOOS,
		IsElevated:    sys.CanUseTUN(a.runner.XrayPath()),
		TunnelMode:    st.Settings.TunnelMode,
		RoutingMode:   st.Routing.Mode,
		HopCount:      len(chainNodes),
		HopNames:      hopNames,
		ConnectedAt:   a.runner.ConnectedAtUnix(),
		UplinkBytes:   up,
		DownlinkBytes: down,
		UplinkBps:     upBps,
		DownlinkBps:   downBps,
		XrayVersion:   a.runner.XrayVersion(),
	}
}

// GetLogs returns buffered Xray logs.
func (a *App) GetLogs() []string {
	return a.runner.Logs()
}

// ClearLogs clears buffered Xray logs.
func (a *App) ClearLogs() {
	a.runner.ClearLogs()
}

// PreviewConfigJSON builds and returns the Xray config JSON for the current settings and chain.
func (a *App) PreviewConfigJSON() (string, error) {
	st := a.store.Get()
	chain := a.resolveChainNodes(st)
	raw, err := xray.BuildConfig(xray.BuildOptions{
		Settings: st.Settings,
		Routing:  st.Routing,
		Chain:    chain,
		APIPort:  10085,
	})
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// SaveSettings updates global application settings.
func (a *App) SaveSettings(settings models.AppSettings) (models.AppState, error) {
	updated, err := a.store.Update(func(st *models.AppState) error {
		st.Settings = settings
		return nil
	})
	a.emitStatus()
	return updated, err
}

// SaveRouting updates routing and bypass rules.
func (a *App) SaveRouting(routing models.RoutingConfig) (models.AppState, error) {
	updated, err := a.store.Update(func(st *models.AppState) error {
		st.Routing = routing
		return nil
	})
	a.emitStatus()
	return updated, err
}

// isChainLocked reports whether the VPN connection is active or starting.
func (a *App) isChainLocked() bool {
	if a.runner.IsRunning() {
		return true
	}
	a.statusMu.Lock()
	state := a.connState
	a.statusMu.Unlock()
	return state == "connected" || state == "connecting"
}

func (a *App) chainLockedError(st models.AppState) error {
	if st.Settings.Language == "en" {
		return errors.New("disconnect VPN before modifying the active chain")
	}
	return errors.New("сначала отключите VPN, чтобы изменить цепочку")
}

// SetActiveChain updates the ordered list of node IDs in the multi-hop VPN^n chain.
func (a *App) SetActiveChain(hopIDs []string) (models.AppState, error) {
	if a.isChainLocked() {
		st := a.store.Get()
		return st, a.chainLockedError(st)
	}
	updated, err := a.store.Update(func(st *models.AppState) error {
		nodeSet := make(map[string]bool, len(st.Nodes))
		for _, n := range st.Nodes {
			nodeSet[n.ID] = true
		}
		valid := make([]string, 0, len(hopIDs))
		for _, id := range hopIDs {
			if nodeSet[id] {
				valid = append(valid, id)
			}
		}
		st.ActiveChain = valid
		st.Settings.ActivePresetID = ""
		return nil
	})
	a.emitStatus()
	return updated, err
}

func (a *App) buildFetchOptions() parser.FetchOptions {
	st := a.store.Get()
	defaultHWID, verOS, model := sys.GetDeviceInfo()
	hwid := st.Settings.DeviceHWID
	if hwid == "" {
		hwid = defaultHWID
	}
	ua := st.Settings.SubUserAgent
	if ua == "" {
		ua = "Happ/2.4.0/Windows"
	}
	return parser.FetchOptions{
		UserAgent:   ua,
		SendHWID:    st.Settings.SendHWID,
		HWID:        hwid,
		DeviceOS:    sys.DeviceOS(),
		VerOS:       verOS,
		DeviceModel: model,
	}
}

// RegenerateHWID creates a new random DeviceHWID in settings.
func (a *App) RegenerateHWID() (models.AppState, error) {
	return a.store.Update(func(st *models.AppState) error {
		st.Settings.DeviceHWID = uuid.NewString()
		return nil
	})
}

// AddSubscription adds and fetches a new subscription URL.
func (a *App) AddSubscription(name, subURL string) (models.AppState, error) {
	subID := uuid.NewString()
	ctx, cancel := context.WithTimeout(context.Background(), 22*time.Second)
	defer cancel()

	res, err := parser.FetchSubscription(ctx, subURL, subID, a.buildFetchOptions())
	if err != nil {
		return a.store.Get(), err
	}

	subName := name
	if subName == "" {
		subName = res.Title
	}
	if subName == "" {
		subName = "Подписка"
	}
	now := time.Now()
	sub := models.Subscription{
		ID:            subID,
		Name:          subName,
		URL:           subURL,
		Enabled:       true,
		AutoUpdateMin: 60,
		NodeCount:     len(res.Nodes),
		UploadBytes:   res.UploadBytes,
		DownloadBytes: res.DownloadBytes,
		TotalBytes:    res.TotalBytes,
		ExpireUnix:    res.ExpireUnix,
		LastUpdated:   &now,
	}

	return a.store.Update(func(st *models.AppState) error {
		st.Subscriptions = append(st.Subscriptions, sub)
		st.Nodes = append(st.Nodes, res.Nodes...)
		return nil
	})
}

// RefreshSubscription re-fetches a subscription and preserves active chain references where host+port+protocol match.
func (a *App) RefreshSubscription(id string) (models.AppState, error) {
	cur := a.store.Get()
	var target *models.Subscription
	for i := range cur.Subscriptions {
		if cur.Subscriptions[i].ID == id {
			target = &cur.Subscriptions[i]
			break
		}
	}
	if target == nil {
		return cur, errors.New("подписка не найдена")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 22*time.Second)
	defer cancel()
	res, err := parser.FetchSubscription(ctx, target.URL, id, a.buildFetchOptions())
	if err != nil {
		_, _ = a.store.Update(func(st *models.AppState) error {
			for i := range st.Subscriptions {
				if st.Subscriptions[i].ID == id {
					st.Subscriptions[i].LastError = err.Error()
				}
			}
			return nil
		})
		return a.store.Get(), err
	}

	now := time.Now()
	return a.store.Update(func(st *models.AppState) error {
		// Map old nodes by fingerprint so activeChain & presets stay valid across subscription updates.
		oldByID := make(map[string]models.ServerNode)
		kept := make([]models.ServerNode, 0, len(st.Nodes))
		for _, n := range st.Nodes {
			if n.SubscriptionID == id {
				oldByID[n.ID] = n
			} else {
				kept = append(kept, n)
			}
		}

		// Remap matching nodes to preserve IDs where possible.
		usedOld := make(map[string]bool)
		for i := range res.Nodes {
			newN := &res.Nodes[i]
			for oldID, oldN := range oldByID {
				if usedOld[oldID] {
					continue
				}
				if oldN.Protocol == newN.Protocol && oldN.Address == newN.Address && oldN.Port == newN.Port && oldN.Name == newN.Name {
					newN.ID = oldID
					newN.LatencyMs = oldN.LatencyMs
					usedOld[oldID] = true
					break
				}
			}
		}

		st.Nodes = append(kept, res.Nodes...)
		for i := range st.Subscriptions {
			if st.Subscriptions[i].ID == id {
				if st.Subscriptions[i].Name == "Подписка" && res.Title != "" {
					st.Subscriptions[i].Name = res.Title
				}
				st.Subscriptions[i].NodeCount = len(res.Nodes)
				st.Subscriptions[i].UploadBytes = res.UploadBytes
				st.Subscriptions[i].DownloadBytes = res.DownloadBytes
				st.Subscriptions[i].TotalBytes = res.TotalBytes
				st.Subscriptions[i].ExpireUnix = res.ExpireUnix
				st.Subscriptions[i].LastUpdated = &now
				st.Subscriptions[i].LastError = ""
			}
		}
		return nil
	})
}

// RefreshAllSubscriptions refreshes all enabled subscriptions.
func (a *App) RefreshAllSubscriptions() (models.AppState, error) {
	cur := a.store.Get()
	var lastErr error
	for _, s := range cur.Subscriptions {
		if !s.Enabled {
			continue
		}
		if _, err := a.RefreshSubscription(s.ID); err != nil {
			lastErr = err
		}
	}
	return a.store.Get(), lastErr
}

// DeleteSubscription removes a subscription and all nodes belonging to it.
func (a *App) DeleteSubscription(id string) (models.AppState, error) {
	locked := a.isChainLocked()
	return a.store.Update(func(st *models.AppState) error {
		subs := make([]models.Subscription, 0, len(st.Subscriptions))
		for _, s := range st.Subscriptions {
			if s.ID != id {
				subs = append(subs, s)
			}
		}
		removed := make(map[string]bool)
		nodes := make([]models.ServerNode, 0, len(st.Nodes))
		for _, n := range st.Nodes {
			if n.SubscriptionID == id {
				removed[n.ID] = true
			} else {
				nodes = append(nodes, n)
			}
		}
		if locked {
			for _, hopID := range st.ActiveChain {
				if removed[hopID] {
					return a.chainLockedError(*st)
				}
			}
		}
		st.Subscriptions = subs
		st.Nodes = nodes

		chain := make([]string, 0, len(st.ActiveChain))
		for _, hopID := range st.ActiveChain {
			if !removed[hopID] {
				chain = append(chain, hopID)
			}
		}
		st.ActiveChain = chain
		return nil
	})
}

// ImportLinks parses one or more URIs / Base64 / Clash YAML pasted by the user.
func (a *App) ImportLinks(rawText string) (int, error) {
	nodes, err := parser.ParseContent(rawText, "")
	if err != nil {
		return 0, err
	}
	if len(nodes) == 0 {
		return 0, errors.New("не найдено ни одной валидной ссылки (vless://, vmess://, trojan://, ss://, socks://, http://)")
	}
	_, err = a.store.Update(func(st *models.AppState) error {
		st.Nodes = append(st.Nodes, nodes...)
		return nil
	})
	return len(nodes), err
}

// AddManualNode adds a single manually configured server node.
func (a *App) AddManualNode(node models.ServerNode) (models.AppState, error) {
	if node.Address == "" || node.Port <= 0 {
		return a.store.Get(), errors.New("укажите корректный адрес и порт сервера")
	}
	if node.ID == "" {
		node.ID = uuid.NewString()
	}
	if node.Name == "" {
		node.Name = fmt.Sprintf("%s:%d", node.Address, node.Port)
	}
	node.LatencyMs = -1
	return a.store.Update(func(st *models.AppState) error {
		st.Nodes = append(st.Nodes, node)
		return nil
	})
}

// DeleteNode removes a server node and cleans up activeChain references.
func (a *App) DeleteNode(id string) (models.AppState, error) {
	locked := a.isChainLocked()
	return a.store.Update(func(st *models.AppState) error {
		if locked {
			for _, hopID := range st.ActiveChain {
				if hopID == id {
					return a.chainLockedError(*st)
				}
			}
		}
		nodes := make([]models.ServerNode, 0, len(st.Nodes))
		for _, n := range st.Nodes {
			if n.ID != id {
				nodes = append(nodes, n)
			}
		}
		st.Nodes = nodes

		chain := make([]string, 0, len(st.ActiveChain))
		for _, hopID := range st.ActiveChain {
			if hopID != id {
				chain = append(chain, hopID)
			}
		}
		st.ActiveChain = chain
		return nil
	})
}

// PingNode measures TCP handshake latency to a single node.
func (a *App) PingNode(id string) (int64, error) {
	st := a.store.Get()
	var target *models.ServerNode
	for i := range st.Nodes {
		if st.Nodes[i].ID == id {
			target = &st.Nodes[i]
			break
		}
	}
	if target == nil {
		return -1, errors.New("сервер не найден")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	ms := xray.TestNodeTCP(ctx, *target)
	now := time.Now()
	_, _ = a.store.Update(func(s *models.AppState) error {
		for i := range s.Nodes {
			if s.Nodes[i].ID == id {
				s.Nodes[i].LatencyMs = ms
				s.Nodes[i].LastTestedAt = &now
			}
		}
		return nil
	})
	return ms, nil
}

// PingAllNodes measures TCP latency concurrently for all stored nodes.
func (a *App) PingAllNodes() (models.AppState, error) {
	st := a.store.Get()
	results := make(map[string]int64, len(st.Nodes))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)

	for _, n := range st.Nodes {
		wg.Add(1)
		go func(node models.ServerNode) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			ms := xray.TestNodeTCP(ctx, node)
			mu.Lock()
			results[node.ID] = ms
			mu.Unlock()
		}(n)
	}
	wg.Wait()

	now := time.Now()
	return a.store.Update(func(s *models.AppState) error {
		for i := range s.Nodes {
			if ms, ok := results[s.Nodes[i].ID]; ok {
				s.Nodes[i].LatencyMs = ms
				s.Nodes[i].LastTestedAt = &now
			}
		}
		return nil
	})
}

// SavePreset creates or updates a reusable VPN^n preset.
func (a *App) SavePreset(preset models.ChainPreset) (models.AppState, error) {
	if preset.Name == "" {
		return a.store.Get(), errors.New("введите название пресета")
	}
	if preset.ID == "" {
		preset.ID = uuid.NewString()
	}
	preset.UpdatedAt = time.Now()

	return a.store.Update(func(st *models.AppState) error {
		found := false
		for i := range st.Presets {
			if st.Presets[i].ID == preset.ID {
				st.Presets[i] = preset
				found = true
				break
			}
		}
		if !found {
			st.Presets = append(st.Presets, preset)
		}
		st.Settings.ActivePresetID = preset.ID
		return nil
	})
}

// ApplyPreset loads a preset's hop chain, tunnel mode, and routing config into active state.
func (a *App) ApplyPreset(id string) (models.AppState, error) {
	if a.isChainLocked() {
		st := a.store.Get()
		return st, a.chainLockedError(st)
	}
	updated, err := a.store.Update(func(st *models.AppState) error {
		var target *models.ChainPreset
		for i := range st.Presets {
			if st.Presets[i].ID == id {
				target = &st.Presets[i]
				break
			}
		}
		if target == nil {
			return errors.New("пресет не найден")
		}
		nodeSet := make(map[string]bool, len(st.Nodes))
		for _, n := range st.Nodes {
			nodeSet[n.ID] = true
		}
		validHops := make([]string, 0, len(target.HopIDs))
		for _, hid := range target.HopIDs {
			if nodeSet[hid] {
				validHops = append(validHops, hid)
			}
		}
		st.ActiveChain = validHops
		if target.TunnelMode != "" {
			st.Settings.TunnelMode = target.TunnelMode
		}
		st.Routing = target.Routing
		st.Settings.ActivePresetID = target.ID
		return nil
	})
	a.emitStatus()
	return updated, err
}

// DeletePreset deletes a saved preset.
func (a *App) DeletePreset(id string) (models.AppState, error) {
	return a.store.Update(func(st *models.AppState) error {
		out := make([]models.ChainPreset, 0, len(st.Presets))
		for _, p := range st.Presets {
			if p.ID != id {
				out = append(out, p)
			}
		}
		st.Presets = out
		if st.Settings.ActivePresetID == id {
			st.Settings.ActivePresetID = ""
		}
		return nil
	})
}

// Connect starts Xray with the current multi-hop chain and routing configuration.
func (a *App) Connect() error {
	st := a.store.Get()
	chain := a.resolveChainNodes(st)

	a.statusMu.Lock()
	a.connState = "connecting"
	a.connErr = ""
	a.lastUplink = 0
	a.lastDownlink = 0
	a.uplinkBps = 0
	a.downlinkBps = 0
	a.statusMu.Unlock()
	a.emitStatus()

	err := a.runner.Start(xray.BuildOptions{
		Settings: st.Settings,
		Routing:  st.Routing,
		Chain:    chain,
	})
	if err != nil {
		a.statusMu.Lock()
		a.connState = "error"
		a.connErr = err.Error()
		a.statusMu.Unlock()
		a.emitStatus()
		return err
	}

	a.statusMu.Lock()
	a.connState = "connected"
	a.connErr = ""
	a.statusMu.Unlock()
	a.emitStatus()
	return nil
}

// Disconnect stops Xray and restores network state.
func (a *App) Disconnect() error {
	err := a.runner.Stop()
	a.statusMu.Lock()
	a.connState = "disconnected"
	a.connErr = ""
	a.uplinkBps = 0
	a.downlinkBps = 0
	a.statusMu.Unlock()
	a.emitStatus()
	return err
}

// TestCurrentChain verifies the entire active multi-hop chain end-to-end.
func (a *App) TestCurrentChain() models.ChainTestResult {
	st := a.store.Get()
	chain := a.resolveChainNodes(st)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.runner.TestChain(ctx, chain)
}

// GetAppVersion returns the semantic version of SqRT.
func (a *App) GetAppVersion() string {
	return updater.CurrentVersion
}

// CheckForUpdates checks GitHub Releases for a newer version of SqRT.
func (a *App) CheckForUpdates() (models.UpdateInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return updater.CheckUpdate(ctx)
}

// InstallUpdate downloads the release installer asset and launches it, exiting SqRT.
func (a *App) InstallUpdate(assetURL, assetName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	installDir := ""
	if exe, err := os.Executable(); err == nil {
		installDir = filepath.Dir(exe)
	}

	_ = a.runner.Stop()
	err := updater.DownloadAndLaunch(ctx, assetURL, assetName, installDir, func(pct int) {
		if a.ctx != nil {
			wailsrt.EventsEmit(a.ctx, "updater:progress", pct)
		}
	})
	if err != nil {
		return err
	}
	go func() {
		time.Sleep(300 * time.Millisecond)
		a.QuitApp()
	}()
	return nil
}

// RelaunchAsAdmin restarts SqRT with Windows UAC elevation for Wintun TUN mode.
func (a *App) RelaunchAsAdmin() error {
	_ = a.runner.Stop()
	if a.tray != nil {
		a.tray.Close()
	}
	a.statusMu.Lock()
	a.quitting = true
	a.statusMu.Unlock()
	if err := sys.RelaunchAsAdmin("--relaunch"); err != nil {
		a.statusMu.Lock()
		a.quitting = false
		a.statusMu.Unlock()
		return err
	}
	if a.ctx != nil {
		wailsrt.Quit(a.ctx)
	}
	return nil
}

// ShowWindow restores and brings the main window to the front.
func (a *App) ShowWindow() {
	if a.ctx == nil {
		return
	}
	wailsrt.WindowShow(a.ctx)
	wailsrt.WindowUnminimise(a.ctx)
	if runtime.GOOS == "windows" {
		wailsrt.WindowSetAlwaysOnTop(a.ctx, true)
		wailsrt.WindowSetAlwaysOnTop(a.ctx, false)
	}
}

// QuitApp exits PowVPN completely (from tray menu or when closeBehavior == "exit").
func (a *App) QuitApp() {
	a.statusMu.Lock()
	a.quitting = true
	a.statusMu.Unlock()
	if a.tray != nil {
		a.tray.Close()
	}
	_ = a.runner.Stop()
	_ = sys.ClearSystemProxy()
	if a.ctx != nil {
		wailsrt.Quit(a.ctx)
	}
}

// Custom frameless window controls.
func (a *App) WindowMinimize() {
	if a.ctx != nil {
		wailsrt.WindowMinimise(a.ctx)
	}
}

func (a *App) WindowToggleMaximize() {
	if a.ctx != nil {
		wailsrt.WindowToggleMaximise(a.ctx)
	}
}

func (a *App) WindowIsMaximised() bool {
	if a.ctx != nil {
		return wailsrt.WindowIsMaximised(a.ctx)
	}
	return false
}

func (a *App) WindowClose() {
	if a.ctx == nil {
		return
	}
	st := a.store.Get()
	if st.Settings.CloseBehavior != "exit" && a.tray != nil && a.tray.IsActive() {
		wailsrt.WindowHide(a.ctx)
		return
	}
	a.QuitApp()
}

func (a *App) resolveChainNodes(st models.AppState) []models.ServerNode {
	byID := make(map[string]models.ServerNode, len(st.Nodes))
	for _, n := range st.Nodes {
		byID[n.ID] = n
	}
	chain := make([]models.ServerNode, 0, len(st.ActiveChain))
	for _, id := range st.ActiveChain {
		if n, ok := byID[id]; ok {
			chain = append(chain, n)
		}
	}
	return chain
}
