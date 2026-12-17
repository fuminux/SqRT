//go:build linux

package sys

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/google/uuid"
	"golang.org/x/sys/unix"
)

var (
	linuxProxyMu      sync.Mutex
	linuxProxyApplied bool
)

// DeviceOS returns the OS identifier sent in subscription HWID headers.
func DeviceOS() string {
	return "Linux"
}

// XrayBinName returns the OS-specific xray core executable filename.
func XrayBinName() string {
	return "xray"
}

// UserConfigDir returns the desktop user's XDG config dir even when elevated via pkexec or sudo.
func UserConfigDir() (string, error) {
	if os.Geteuid() == 0 {
		for _, envName := range []string{"PKEXEC_UID", "SUDO_UID"} {
			if uid := strings.TrimSpace(os.Getenv(envName)); uid != "" {
				if u, err := user.LookupId(uid); err == nil && u.HomeDir != "" {
					return filepath.Join(u.HomeDir, ".config"), nil
				}
			}
		}
	}
	return os.UserConfigDir()
}

// IsElevated reports whether SqRT is running as root.
func IsElevated() bool {
	return os.Geteuid() == 0
}

// CanUseTUN reports whether SqRT or its xray binary can create /dev/net/tun interfaces.
func CanUseTUN(xrayPath string) bool {
	if os.Geteuid() == 0 {
		return true
	}
	if hasProcessCapNetAdmin() {
		return true
	}
	if xrayPath != "" && hasFileCapNetAdmin(xrayPath) {
		return true
	}
	return false
}

func hasProcessCapNetAdmin() bool {
	raw, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "CapEff:") {
			hexStr := strings.TrimSpace(strings.TrimPrefix(line, "CapEff:"))
			v, err := strconv.ParseUint(hexStr, 16, 64)
			if err == nil {
				return (v & (1 << 12)) != 0 // CAP_NET_ADMIN
			}
		}
	}
	return false
}

func hasFileCapNetAdmin(path string) bool {
	buf := make([]byte, 32)
	n, err := unix.Getxattr(path, "security.capability", buf)
	if err != nil || n < 20 {
		return false
	}
	magic := binary.LittleEndian.Uint32(buf[0:4])
	const vfsCapFlagsEffective = 0x00000001
	if (magic & vfsCapFlagsEffective) == 0 {
		return false
	}
	permitted := binary.LittleEndian.Uint32(buf[4:8])
	return (permitted & (1 << 12)) != 0 // CAP_NET_ADMIN
}

// RelaunchAsAdmin restarts SqRT via Polkit (pkexec), preserving GUI/display/config environment.
func RelaunchAsAdmin(extraArg string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, _ = filepath.Abs(exe)

	pkexecPath, err := exec.LookPath("pkexec")
	if err != nil {
		return errors.New("pkexec не найден; запустите SqRT через sudo или выполните: sudo setcap cap_net_admin,cap_net_bind_service+ep ./bin/xray")
	}
	envPath, err := exec.LookPath("env")
	if err != nil {
		envPath = "/usr/bin/env"
	}

	args := []string{envPath}
	for _, key := range []string{
		"DISPLAY",
		"WAYLAND_DISPLAY",
		"XAUTHORITY",
		"XDG_RUNTIME_DIR",
		"DBUS_SESSION_BUS_ADDRESS",
		"XDG_CURRENT_DESKTOP",
		"HOME",
		"XDG_CONFIG_HOME",
	} {
		if val := os.Getenv(key); val != "" {
			args = append(args, key+"="+val)
		}
	}
	if cfgDir, cfgErr := UserConfigDir(); cfgErr == nil && cfgDir != "" {
		args = append(args, "XDG_CONFIG_HOME="+cfgDir)
	}
	args = append(args, exe)
	if extraArg != "" {
		args = append(args, extraArg)
	}

	cmd := exec.Command(pkexecPath, args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("не удалось запустить pkexec: %w", err)
	}
	return nil
}

// OpenTarget opens a URL, file, or directory via xdg-open on Linux.
func OpenTarget(target, _ string, _ string) error {
	opener, err := exec.LookPath("xdg-open")
	if err != nil {
		return errors.New("xdg-open не найден")
	}
	cmd := exec.Command(opener, target)
	return cmd.Start()
}

// SetSystemProxy configures GNOME (gsettings) and/or KDE Plasma (kwriteconfig) desktop proxy.
func SetSystemProxy(httpHostPort string, _ string) error {
	host, portStr, err := net.SplitHostPort(httpHostPort)
	if err != nil {
		return fmt.Errorf("некорректный адрес прокси %q: %w", httpHostPort, err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		return fmt.Errorf("некорректный порт прокси %q", portStr)
	}

	applied := false
	var errs []string

	if gs, err := exec.LookPath("gsettings"); err == nil {
		cmds := [][]string{
			{"set", "org.gnome.system.proxy", "mode", "manual"},
			{"set", "org.gnome.system.proxy.http", "host", host},
			{"set", "org.gnome.system.proxy.http", "port", strconv.Itoa(port)},
			{"set", "org.gnome.system.proxy.https", "host", host},
			{"set", "org.gnome.system.proxy.https", "port", strconv.Itoa(port)},
			{"set", "org.gnome.system.proxy", "ignore-hosts", "['localhost', '127.0.0.0/8', '10.0.0.0/8', '172.16.0.0/12', '192.168.0.0/16', '::1']"},
		}
		gnomeOK := true
		for _, c := range cmds {
			if out, runErr := exec.Command(gs, c...).CombinedOutput(); runErr != nil {
				gnomeOK = false
				errs = append(errs, "gsettings: "+strings.TrimSpace(string(out)))
				break
			}
		}
		if gnomeOK {
			applied = true
		}
	}

	if kw := findKWriteConfig(); kw != "" {
		proxyURL := fmt.Sprintf("http://%s:%d", host, port)
		kdeCmds := [][]string{
			{"--file", "kioslaverc", "--group", "Proxy Settings", "--key", "ProxyType", "1"},
			{"--file", "kioslaverc", "--group", "Proxy Settings", "--key", "httpProxy", proxyURL},
			{"--file", "kioslaverc", "--group", "Proxy Settings", "--key", "httpsProxy", proxyURL},
			{"--file", "kioslaverc", "--group", "Proxy Settings", "--key", "NoProxyFor", "localhost,127.0.0.0/8,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,::1"},
		}
		kdeOK := true
		for _, c := range kdeCmds {
			if out, runErr := exec.Command(kw, c...).CombinedOutput(); runErr != nil {
				kdeOK = false
				errs = append(errs, kw+": "+strings.TrimSpace(string(out)))
				break
			}
		}
		if kdeOK {
			applied = true
			if ds, err := exec.LookPath("dbus-send"); err == nil {
				_ = exec.Command(ds, "--type=signal", "/KIO/Scheduler", "org.kde.KIO.Scheduler.reparseConfiguration", "string:").Run()
			}
		}
	}

	if applied {
		linuxProxyMu.Lock()
		linuxProxyApplied = true
		linuxProxyMu.Unlock()
		return nil
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return fmt.Errorf("не найден gsettings/kwriteconfig; задайте HTTP_PROXY=http://%s вручную", httpHostPort)
}

// ClearSystemProxy reverts GNOME/KDE desktop proxy settings if SqRT enabled them.
func ClearSystemProxy() error {
	linuxProxyMu.Lock()
	shouldClear := linuxProxyApplied
	linuxProxyApplied = false
	linuxProxyMu.Unlock()

	if !shouldClear {
		return nil
	}

	if gs, err := exec.LookPath("gsettings"); err == nil {
		_ = exec.Command(gs, "set", "org.gnome.system.proxy", "mode", "none").Run()
	}
	if kw := findKWriteConfig(); kw != "" {
		_ = exec.Command(kw, "--file", "kioslaverc", "--group", "Proxy Settings", "--key", "ProxyType", "0").Run()
		if ds, err := exec.LookPath("dbus-send"); err == nil {
			_ = exec.Command(ds, "--type=signal", "/KIO/Scheduler", "org.kde.KIO.Scheduler.reparseConfiguration", "string:").Run()
		}
	}
	return nil
}

func findKWriteConfig() string {
	for _, name := range []string{"kwriteconfig6", "kwriteconfig5"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

// HiddenSysProcAttr returns nil on Linux where subprocesses have no console window to hide.
func HiddenSysProcAttr() *syscall.SysProcAttr {
	return nil
}

// GetDeviceInfo returns a deterministic Linux HWID (/etc/machine-id), distro version, and model.
func GetDeviceInfo() (hwid string, verOS string, model string) {
	var machineID string
	for _, p := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
		if raw, err := os.ReadFile(p); err == nil {
			if s := strings.TrimSpace(string(raw)); s != "" {
				machineID = s
				break
			}
		}
	}

	hostname, _ := os.Hostname()
	seed := "sqrt-host:" + hostname
	if machineID != "" {
		seed = "sqrt-hwid:" + machineID
	}
	sum := sha256.Sum256([]byte(seed))
	if u, err := uuid.FromBytes(sum[:16]); err == nil {
		hwid = u.String()
	}

	verOS = "Linux"
	if raw, err := os.ReadFile("/etc/os-release"); err == nil {
		if pretty := ParseOSReleasePretty(string(raw)); pretty != "" {
			verOS = pretty
		}
	}

	model = "Linux Desktop"
	if hostname != "" {
		model = "Linux (" + hostname + ")"
	}
	return hwid, verOS, model
}
