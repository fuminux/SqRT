//go:build windows

package sys

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/google/uuid"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	wininet                  = windows.NewLazySystemDLL("wininet.dll")
	procInternetSetOptionW   = wininet.NewProc("InternetSetOptionW")
	internetOptionRefresh    = uintptr(37)
	internetOptionSettingsCh = uintptr(39)
)

const internetSettingsRegPath = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// DeviceOS returns the OS identifier sent in subscription HWID headers.
func DeviceOS() string {
	return "Windows"
}

// XrayBinName returns the OS-specific xray core executable filename.
func XrayBinName() string {
	return "xray.exe"
}

// UserConfigDir returns the per-user configuration directory.
func UserConfigDir() (string, error) {
	return os.UserConfigDir()
}

// IsElevated reports whether the current process has Windows Administrator privileges.
func IsElevated() bool {
	token := windows.GetCurrentProcessToken()
	return token.IsElevated()
}

// CanUseTUN reports whether the process can create a system TUN adapter.
func CanUseTUN(_ string) bool {
	return IsElevated()
}

// RelaunchAsAdmin restarts the current executable with UAC elevation ("runas").
func RelaunchAsAdmin(args string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, _ = filepath.Abs(exe)
	cwd, _ := os.Getwd()

	verbPtr, _ := windows.UTF16PtrFromString("runas")
	exePtr, _ := windows.UTF16PtrFromString(exe)
	cwdPtr, _ := windows.UTF16PtrFromString(cwd)
	var argsPtr *uint16
	if args != "" {
		argsPtr, _ = windows.UTF16PtrFromString(args)
	}

	err = windows.ShellExecute(0, verbPtr, exePtr, argsPtr, cwdPtr, windows.SW_SHOWNORMAL)
	if err != nil {
		return fmt.Errorf("не удалось запросить права администратора: %w", err)
	}
	return nil
}

// OpenTarget opens a file, executable, or directory using the OS shell.
func OpenTarget(target, args, workDir string) error {
	verbPtr, _ := windows.UTF16PtrFromString("open")
	targetPtr, _ := windows.UTF16PtrFromString(target)
	var argsPtr *uint16
	if args != "" {
		argsPtr, _ = windows.UTF16PtrFromString(args)
	}
	var dirPtr *uint16
	if workDir != "" {
		dirPtr, _ = windows.UTF16PtrFromString(workDir)
	}
	return windows.ShellExecute(0, verbPtr, targetPtr, argsPtr, dirPtr, windows.SW_SHOWNORMAL)
}

// SetSystemProxy configures the Windows WinINet proxy for the current user.
func SetSystemProxy(httpHostPort string, bypassOverride string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, internetSettingsRegPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("не удалось открыть реестр прокси: %w", err)
	}
	defer key.Close()

	if err := key.SetDWordValue("ProxyEnable", 1); err != nil {
		return err
	}
	if err := key.SetStringValue("ProxyServer", httpHostPort); err != nil {
		return err
	}
	if bypassOverride == "" {
		bypassOverride = "localhost;127.*;10.*;172.16.*;172.17.*;172.18.*;172.19.*;172.20.*;172.21.*;172.22.*;172.23.*;172.24.*;172.25.*;172.26.*;172.27.*;172.28.*;172.29.*;172.30.*;172.31.*;192.168.*;<local>"
	}
	if err := key.SetStringValue("ProxyOverride", bypassOverride); err != nil {
		return err
	}
	notifyWinINet()
	return nil
}

// ClearSystemProxy disables the Windows WinINet system proxy.
func ClearSystemProxy() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsRegPath, registry.SET_VALUE)
	if err != nil {
		return nil
	}
	defer key.Close()
	if err := key.SetDWordValue("ProxyEnable", 0); err != nil {
		return err
	}
	notifyWinINet()
	return nil
}

func notifyWinINet() {
	_, _, _ = procInternetSetOptionW.Call(0, internetOptionSettingsCh, uintptr(unsafe.Pointer(nil)), 0)
	_, _, _ = procInternetSetOptionW.Call(0, internetOptionRefresh, uintptr(unsafe.Pointer(nil)), 0)
}

// HiddenSysProcAttr returns SysProcAttr that hides console windows on Windows.
func HiddenSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}

// GetDeviceInfo returns a deterministic Windows HWID, OS version, and device model for subscription headers.
func GetDeviceInfo() (hwid string, verOS string, model string) {
	var machineGUID string
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Cryptography`, registry.QUERY_VALUE|registry.WOW64_64KEY); err == nil {
		if v, _, err := k.GetStringValue("MachineGuid"); err == nil {
			machineGUID = strings.TrimSpace(v)
		}
		_ = k.Close()
	}

	hostname, _ := os.Hostname()
	if machineGUID != "" {
		sum := sha256.Sum256([]byte("sqrt-hwid:" + machineGUID))
		if u, err := uuid.FromBytes(sum[:16]); err == nil {
			hwid = u.String()
		}
	}
	if hwid == "" {
		sum := sha256.Sum256([]byte("sqrt-host:" + hostname))
		if u, err := uuid.FromBytes(sum[:16]); err == nil {
			hwid = u.String()
		}
	}

	verOS = "10.0"
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE|registry.WOW64_64KEY); err == nil {
		major, _, errMaj := k.GetIntegerValue("CurrentMajorVersionNumber")
		build, _, errBld := k.GetStringValue("CurrentBuildNumber")
		if errMaj == nil && errBld == nil {
			verOS = fmt.Sprintf("%d.0.%s", major, strings.TrimSpace(build))
		} else if disp, _, errD := k.GetStringValue("DisplayVersion"); errD == nil && disp != "" {
			verOS = strings.TrimSpace(disp)
		}
		_ = k.Close()
	}

	model = "Windows Desktop"
	if hostname != "" {
		model = "Windows (" + hostname + ")"
	}
	return hwid, verOS, model
}
