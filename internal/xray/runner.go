package xray

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/proxy"

	"sqrt/internal/models"
	"sqrt/internal/sys"
)

// Runner supervises the xray-core subprocess, logs, and tests.
type Runner struct {
	mu          sync.Mutex
	cmd         *exec.Cmd
	cancel      context.CancelFunc
	binDir      string
	xrayPath    string
	xrayVersion string
	configPath  string
	apiPort     int
	tunnelMode  string
	running     bool
	connectedAt time.Time

	logs   []string
	logCap int
	onLog  func(string)
	onExit func(error)
}

// NewRunner creates a Runner and locates xray.exe + asset files.
func NewRunner(dataDir string, onLog func(string), onExit func(error)) *Runner {
	xrayPath, binDir := locateXrayBinary()
	ver := detectXrayVersion(xrayPath)
	return &Runner{
		binDir:      binDir,
		xrayPath:    xrayPath,
		xrayVersion: ver,
		configPath:  filepath.Join(dataDir, "xray_active.json"),
		logCap:      500,
		logs:        make([]string, 0, 128),
		onLog:       onLog,
		onExit:      onExit,
	}
}

func locateXrayBinary() (string, string) {
	binName := sys.XrayBinName()
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "bin", binName),
			filepath.Join(exeDir, binName),
			filepath.Join(exeDir, "..", "lib", "sqrt", "bin", binName),
			filepath.Join(exeDir, "..", "share", "sqrt", "bin", binName),
			filepath.Join(exeDir, "..", "..", "bin", binName),
		)
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates,
			filepath.Join(wd, "bin", binName),
			filepath.Join(wd, binName),
		)
	}
	if runtime.GOOS == "windows" {
		candidates = append(candidates, `c:\asdasd\bin\xray.exe`)
	}

	for _, c := range candidates {
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if st, err := os.Stat(abs); err == nil && !st.IsDir() {
			return abs, filepath.Dir(abs)
		}
	}
	if p, err := exec.LookPath(binName); err == nil {
		abs, _ := filepath.Abs(p)
		return abs, filepath.Dir(abs)
	}
	return "", ""
}

func detectXrayVersion(xrayPath string) string {
	if xrayPath == "" {
		return "не найден"
	}
	cmd := exec.Command(xrayPath, "version")
	cmd.SysProcAttr = sys.HiddenSysProcAttr()
	out, err := cmd.Output()
	if err != nil {
		return "неизвестно"
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 {
		fields := strings.Fields(lines[0])
		if len(fields) >= 2 {
			return fields[0] + " " + fields[1]
		}
		return strings.TrimSpace(lines[0])
	}
	return "ok"
}

// XrayVersion returns the detected core version string.
func (r *Runner) XrayVersion() string {
	return r.xrayVersion
}

// BinDir returns the directory containing the xray binary and GeoIP/Geosite data.
func (r *Runner) BinDir() string {
	return r.binDir
}

// XrayPath returns the resolved path to the xray core executable.
func (r *Runner) XrayPath() string {
	return r.xrayPath
}

// IsRunning returns whether xray.exe is currently active.
func (r *Runner) IsRunning() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}

// ConnectedAtUnix returns the Unix timestamp when the current session started.
func (r *Runner) ConnectedAtUnix() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.running || r.connectedAt.IsZero() {
		return 0
	}
	return r.connectedAt.Unix()
}

// Logs returns a snapshot of captured Xray logs.
func (r *Runner) Logs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.logs))
	copy(out, r.logs)
	return out
}

// ClearLogs clears the in-memory log buffer.
func (r *Runner) ClearLogs() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logs = r.logs[:0]
}

// ActiveConfigJSON returns the currently written Xray config JSON.
func (r *Runner) ActiveConfigJSON() string {
	b, err := os.ReadFile(r.configPath)
	if err != nil {
		return ""
	}
	return string(b)
}

func (r *Runner) appendLog(line string) {
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return
	}
	r.mu.Lock()
	if len(r.logs) >= r.logCap {
		copy(r.logs, r.logs[1:])
		r.logs[len(r.logs)-1] = line
	} else {
		r.logs = append(r.logs, line)
	}
	cb := r.onLog
	r.mu.Unlock()

	if cb != nil {
		cb(line)
	}
}

// Start writes the Xray config and starts the xray.exe core process.
func (r *Runner) Start(opts BuildOptions) error {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		if err := r.Stop(); err != nil {
			return err
		}
		r.mu.Lock()
	}

	if r.xrayPath == "" {
		r.mu.Unlock()
		return fmt.Errorf("%s не найден в папке bin", sys.XrayBinName())
	}

	needAdmin := opts.Settings.TunnelMode == models.TunnelModeTUN || opts.Settings.TunnelMode == models.TunnelModeMixed
	if needAdmin && !sys.CanUseTUN(r.xrayPath) {
		r.mu.Unlock()
		if runtime.GOOS == "linux" {
			return errors.New("для режима TUN-адаптера на Linux требуются права root (pkexec) или capability cap_net_admin на bin/xray (либо выберите «Системный прокси»)")
		}
		return errors.New("для режима TUN-адаптера требуются права администратора (нажмите «Перезапустить с правами администратора» или выберите «Системный прокси»)")
	}

	if needAdmin {
		if runtime.GOOS == "windows" {
			wintunPath := filepath.Join(r.binDir, "wintun.dll")
			if _, err := os.Stat(wintunPath); err != nil {
				r.mu.Unlock()
				return errors.New("не найден драйвер wintun.dll рядом с xray.exe")
			}
		} else if runtime.GOOS == "linux" {
			if _, err := os.Stat("/dev/net/tun"); err != nil {
				r.mu.Unlock()
				return errors.New("устройство /dev/net/tun недоступно в системе")
			}
		}
	}

	apiPort, err := sys.FindFreePort()
	if err != nil {
		apiPort = 10085
	}
	opts.APIPort = apiPort

	cfgBytes, err := BuildConfig(opts)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	if err := os.WriteFile(r.configPath, cfgBytes, 0o644); err != nil {
		r.mu.Unlock()
		return fmt.Errorf("не удалось записать конфиг Xray: %w", err)
	}

	// Pre-flight config validation before spawning long-running process.
	valCmd := exec.Command(r.xrayPath, "run", "-test", "-c", r.configPath)
	valCmd.Dir = r.binDir
	valCmd.Env = append(os.Environ(), "XRAY_LOCATION_ASSET="+r.binDir)
	valCmd.SysProcAttr = sys.HiddenSysProcAttr()
	if valOut, valErr := valCmd.CombinedOutput(); valErr != nil {
		r.mu.Unlock()
		return fmt.Errorf("ошибка конфигурации Xray: %s", strings.TrimSpace(string(valOut)))
	}

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, r.xrayPath, "run", "-c", r.configPath)
	cmd.Dir = r.binDir
	cmd.Env = append(os.Environ(), "XRAY_LOCATION_ASSET="+r.binDir)
	cmd.SysProcAttr = sys.HiddenSysProcAttr()

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		r.mu.Unlock()
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		r.mu.Unlock()
		return err
	}

	if err := cmd.Start(); err != nil {
		cancel()
		r.mu.Unlock()
		return fmt.Errorf("не удалось запустить %s: %w", sys.XrayBinName(), err)
	}

	r.cmd = cmd
	r.cancel = cancel
	r.apiPort = apiPort
	r.tunnelMode = opts.Settings.TunnelMode
	r.running = true
	r.connectedAt = time.Now()
	r.mu.Unlock()

	r.appendLog(fmt.Sprintf("[SqRT] Запущен %s (режим: %s, узлов в цепочке: %d)", r.xrayVersion, opts.Settings.TunnelMode, len(opts.Chain)))

	go r.streamPipe(stdout)
	go r.streamPipe(stderr)

	// Configure Windows System Proxy if requested.
	if opts.Settings.TunnelMode == models.TunnelModeSystemProxy || opts.Settings.TunnelMode == models.TunnelModeMixed {
		httpAddr := fmt.Sprintf("127.0.0.1:%d", opts.Settings.HTTPPort)
		if opts.Settings.HTTPPort <= 0 {
			httpAddr = "127.0.0.1:10809"
		}
		if err := sys.SetSystemProxy(httpAddr, ""); err != nil {
			r.appendLog("[SqRT] Предупреждение системного прокси: " + err.Error())
		} else {
			r.appendLog("[SqRT] Системный прокси активирован: " + httpAddr)
		}
	}

	// Supervise process exit.
	go func(c *exec.Cmd) {
		waitErr := c.Wait()
		r.mu.Lock()
		wasExpected := !r.running
		if r.cmd == c {
			r.running = false
			r.cmd = nil
			r.connectedAt = time.Time{}
		}
		exitCb := r.onExit
		r.mu.Unlock()

		_ = sys.ClearSystemProxy()
		if !wasExpected {
			msg := "[SqRT] Процесс Xray неожиданно завершился"
			if waitErr != nil {
				msg += ": " + waitErr.Error()
			}
			r.appendLog(msg)
			if exitCb != nil {
				exitCb(waitErr)
			}
		}
	}(cmd)

	// Wait briefly to catch immediate startup failures (e.g. Wintun permissions or port conflict).
	time.Sleep(350 * time.Millisecond)
	r.mu.Lock()
	stillRunning := r.running
	r.mu.Unlock()
	if !stillRunning {
		return errors.New("Xray завершился сразу после запуска — проверьте журнал логов")
	}
	return nil
}

func (r *Runner) streamPipe(pipe io.ReadCloser) {
	scanner := bufio.NewScanner(pipe)
	scanner.Buffer(make([]byte, 0, 64*1024), 512*1024)
	for scanner.Scan() {
		r.appendLog(scanner.Text())
	}
}

// Stop terminates the running xray.exe cleanly and clears system proxy settings.
func (r *Runner) Stop() error {
	r.mu.Lock()
	if !r.running || r.cmd == nil {
		r.running = false
		r.mu.Unlock()
		_ = sys.ClearSystemProxy()
		return nil
	}
	cmd := r.cmd
	cancel := r.cancel
	r.running = false
	r.cmd = nil
	r.connectedAt = time.Time{}
	r.mu.Unlock()

	_ = sys.ClearSystemProxy()
	if cancel != nil {
		cancel()
	}
	if cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	r.appendLog("[SqRT] Отключено. Адаптер и системный прокси очищены.")
	return nil
}

type flexInt64 int64

func (fi *flexInt64) UnmarshalJSON(b []byte) error {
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
		var v int64
		if _, err := fmt.Sscan(str, &v); err != nil {
			return err
		}
		*fi = flexInt64(v)
		return nil
	}
	var v int64
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*fi = flexInt64(v)
	return nil
}

type xrayStatItem struct {
	Name  string    `json:"name"`
	Value flexInt64 `json:"value"`
}

type xrayStatsResponse struct {
	Stat []xrayStatItem `json:"stat"`
}

// QueryTrafficStats fetches cumulative uplink/downlink bytes across outbound traffic from Xray's API.
func (r *Runner) QueryTrafficStats() (uplink int64, downlink int64) {
	r.mu.Lock()
	running := r.running
	apiPort := r.apiPort
	xrayPath := r.xrayPath
	binDir := r.binDir
	r.mu.Unlock()

	if !running || apiPort <= 0 || xrayPath == "" {
		return 0, 0
	}

	ctx, cancel := context.WithTimeout(context.Background(), 900*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, xrayPath, "api", "statsquery", fmt.Sprintf("--server=127.0.0.1:%d", apiPort), "-pattern=outbound>>>")
	cmd.Dir = binDir
	cmd.SysProcAttr = sys.HiddenSysProcAttr()
	out, err := cmd.Output()
	if err != nil {
		return 0, 0
	}

	var resp xrayStatsResponse
	if err := json.Unmarshal(out, &resp); err != nil {
		return 0, 0
	}
	for _, st := range resp.Stat {
		if strings.Contains(st.Name, ">>>api>>>") {
			continue
		}
		if strings.HasSuffix(st.Name, ">>>uplink") {
			uplink += int64(st.Value)
		} else if strings.HasSuffix(st.Name, ">>>downlink") {
			downlink += int64(st.Value)
		}
	}
	return uplink, downlink
}

// TestNodeTCP performs a fast TCP handshake latency measurement to a node.
func TestNodeTCP(ctx context.Context, node models.ServerNode) int64 {
	addr := net.JoinHostPort(node.Address, fmt.Sprintf("%d", node.Port))
	start := time.Now()
	dialer := net.Dialer{Timeout: 3500 * time.Millisecond}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return -1
	}
	_ = conn.Close()
	ms := time.Since(start).Milliseconds()
	if ms == 0 {
		ms = 1
	}
	return ms
}

// TestChain spins up an ephemeral Xray instance to verify the entire N-hop chain end-to-end.
func (r *Runner) TestChain(ctx context.Context, chain []models.ServerNode) models.ChainTestResult {
	if len(chain) == 0 {
		return models.ChainTestResult{Success: false, Error: "цепочка пуста"}
	}
	if r.xrayPath == "" {
		return models.ChainTestResult{Success: false, Error: sys.XrayBinName() + " не найден"}
	}

	port, err := sys.FindFreePort()
	if err != nil {
		return models.ChainTestResult{Success: false, Error: err.Error()}
	}

	cfgBytes, err := BuildTestConfig(chain, port)
	if err != nil {
		return models.ChainTestResult{Success: false, Error: err.Error()}
	}

	tmpCfg := filepath.Join(os.TempDir(), fmt.Sprintf("sqrt_test_%d.json", time.Now().UnixNano()))
	if err := os.WriteFile(tmpCfg, cfgBytes, 0o644); err != nil {
		return models.ChainTestResult{Success: false, Error: err.Error()}
	}
	defer os.Remove(tmpCfg)

	testCtx, cancel := context.WithTimeout(ctx, 14*time.Second)
	defer cancel()

	cmd := exec.CommandContext(testCtx, r.xrayPath, "run", "-c", tmpCfg)
	cmd.Dir = r.binDir
	cmd.Env = append(os.Environ(), "XRAY_LOCATION_ASSET="+r.binDir)
	cmd.SysProcAttr = sys.HiddenSysProcAttr()
	if err := cmd.Start(); err != nil {
		return models.ChainTestResult{Success: false, Error: err.Error()}
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	// Wait until SOCKS5 port accepts connections.
	socksAddr := fmt.Sprintf("127.0.0.1:%d", port)
	ready := false
	for i := 0; i < 25; i++ {
		c, dialErr := net.DialTimeout("tcp", socksAddr, 120*time.Millisecond)
		if dialErr == nil {
			_ = c.Close()
			ready = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !ready {
		return models.ChainTestResult{Success: false, Error: "тестовый Xray не открыл локальный порт"}
	}

	dialer, err := proxy.SOCKS5("tcp", socksAddr, nil, proxy.Direct)
	if err != nil {
		return models.ChainTestResult{Success: false, Error: err.Error()}
	}

	httpClient := &http.Client{
		Timeout: 9 * time.Second,
		Transport: &http.Transport{
			DialContext: func(c context.Context, network, addr string) (net.Conn, error) {
				return dialer.Dial(network, addr)
			},
		},
	}

	start := time.Now()
	req, _ := http.NewRequestWithContext(testCtx, http.MethodGet, "https://www.gstatic.com/generate_204", nil)
	resp, err := httpClient.Do(req)
	if err != nil {
		return models.ChainTestResult{Success: false, LatencyMs: -1, Error: "цепочка не отвечает: " + err.Error()}
	}
	_ = resp.Body.Close()
	latency := time.Since(start).Milliseconds()

	var exitIP string
	ipReq, _ := http.NewRequestWithContext(testCtx, http.MethodGet, "https://api.ipify.org", nil)
	if ipResp, ipErr := httpClient.Do(ipReq); ipErr == nil {
		b, _ := io.ReadAll(io.LimitReader(ipResp.Body, 128))
		_ = ipResp.Body.Close()
		exitIP = strings.TrimSpace(string(b))
	}

	return models.ChainTestResult{
		Success:   true,
		LatencyMs: latency,
		ExitIP:    exitIP,
	}
}
