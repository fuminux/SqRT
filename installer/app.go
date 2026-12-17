package main

import (
	"archive/zip"
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed payload.zip
var payloadZip []byte

// AppVersion matches the bundled SqRT release version.
var AppVersion = "1.0.0"

const uninstallRegKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\SqRT`

// BootInfo describes the installer launch mode and default paths.
type BootInfo struct {
	Mode       string `json:"mode"` // install | update | uninstall
	DefaultDir string `json:"defaultDir"`
	Version    string `json:"version"`
	PayloadMB  int    `json:"payloadMb"`
}

// ProgressEvent is emitted during install/uninstall.
type ProgressEvent struct {
	Percent int    `json:"percent"`
	Detail  string `json:"detail"`
}

// SetupApp exposes installer and uninstaller actions to the WebView2 UI.
type SetupApp struct {
	ctx        context.Context
	mode       string
	presetDir  string
	installDir string
}

// NewSetupApp inspects CLI arguments to determine install, update, or uninstall mode.
func NewSetupApp() *SetupApp {
	mode := "install"
	var dir string
	for _, arg := range os.Args[1:] {
		switch {
		case arg == "--update":
			mode = "update"
		case arg == "--uninstall":
			mode = "uninstall"
		case strings.HasPrefix(arg, "--dir="):
			dir = strings.Trim(strings.TrimPrefix(arg, "--dir="), `"`)
		}
	}
	if dir == "" {
		if mode == "uninstall" {
			if exe, err := os.Executable(); err == nil {
				dir = filepath.Dir(exe)
			}
		}
	}
	if dir == "" {
		localApp := os.Getenv("LOCALAPPDATA")
		if localApp == "" {
			localApp, _ = os.UserCacheDir()
		}
		dir = filepath.Join(localApp, "Programs", "SqRT")
	}
	return &SetupApp{
		mode:      mode,
		presetDir: dir,
	}
}

func (a *SetupApp) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetBootInfo returns initial configuration to the installer frontend.
func (a *SetupApp) GetBootInfo() BootInfo {
	mb := len(payloadZip) / (1024 * 1024)
	if mb < 1 {
		mb = 1
	}
	return BootInfo{
		Mode:       a.mode,
		DefaultDir: a.presetDir,
		Version:    AppVersion,
		PayloadMB:  mb,
	}
}

// BrowseFolder opens a native Windows folder picker dialog.
func (a *SetupApp) BrowseFolder(current string) (string, error) {
	dir, err := wailsrt.OpenDirectoryDialog(a.ctx, wailsrt.OpenDialogOptions{
		Title:            "Select SqRT install folder",
		DefaultDirectory: current,
	})
	if err != nil {
		return current, err
	}
	if dir == "" {
		return current, nil
	}
	if !strings.EqualFold(filepath.Base(dir), "SqRT") {
		dir = filepath.Join(dir, "SqRT")
	}
	return dir, nil
}

func (a *SetupApp) emitProgress(pct int, detail string) {
	if a.ctx != nil {
		wailsrt.EventsEmit(a.ctx, "setup:progress", ProgressEvent{Percent: pct, Detail: detail})
	}
}

// StartInstall extracts SqRT, creates shortcuts, and registers the Windows uninstaller.
func (a *SetupApp) StartInstall(targetDir string, desktopShortcut bool, startMenuShortcut bool, launchAfter bool) error {
	targetDir = strings.TrimSpace(targetDir)
	if targetDir == "" {
		return fmt.Errorf("specify an installation folder")
	}
	absTarget, err := filepath.Abs(targetDir)
	if err != nil {
		return err
	}
	a.installDir = absTarget

	a.emitProgress(5, "Stopping running SqRT instances…")
	stopRunningProcesses()

	if err := os.MkdirAll(absTarget, 0o755); err != nil {
		return fmt.Errorf("cannot create folder: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(payloadZip), int64(len(payloadZip)))
	if err != nil {
		return fmt.Errorf("corrupted installer payload: %w", err)
	}

	var totalSize int64
	for _, f := range zr.File {
		totalSize += int64(f.UncompressedSize64)
	}
	if totalSize == 0 {
		totalSize = 1
	}

	var written int64
	cleanBase := filepath.Clean(absTarget) + string(os.PathSeparator)

	for _, f := range zr.File {
		destPath := filepath.Clean(filepath.Join(absTarget, f.Name))
		if !strings.HasPrefix(destPath, cleanBase) && destPath != filepath.Clean(absTarget) {
			continue
		}
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(destPath, 0o755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
			return err
		}

		a.emitProgress(10+int((written*75)/totalSize), f.Name)

		rc, err := f.Open()
		if err != nil {
			return err
		}
		outFile, err := os.Create(destPath)
		if err != nil {
			_ = rc.Close()
			return fmt.Errorf("cannot write %s: %w", f.Name, err)
		}
		n, copyErr := io.Copy(outFile, rc)
		_ = outFile.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
		written += n
	}

	a.emitProgress(88, "Installing uninstaller…")
	uninstallerPath := filepath.Join(absTarget, "SqRT-Uninstall.exe")
	if selfExe, err := os.Executable(); err == nil {
		if selfBytes, rErr := os.ReadFile(selfExe); rErr == nil {
			_ = os.WriteFile(uninstallerPath, selfBytes, 0o755)
		}
	}

	exePath := filepath.Join(absTarget, "SqRT.exe")

	a.emitProgress(93, "Creating shortcuts…")
	if desktopShortcut {
		_ = createShortcut(filepath.Join(getDesktopDir(), "SqRT.lnk"), exePath, "", absTarget, "SqRT Multi-Hop VPN")
	}
	if startMenuShortcut {
		smDir := filepath.Join(getStartMenuProgramsDir(), "SqRT")
		_ = os.MkdirAll(smDir, 0o755)
		_ = createShortcut(filepath.Join(smDir, "SqRT.lnk"), exePath, "", absTarget, "SqRT Multi-Hop VPN")
		_ = createShortcut(filepath.Join(smDir, "Uninstall SqRT.lnk"), uninstallerPath, "--uninstall", absTarget, "Uninstall SqRT")
	}

	a.emitProgress(97, "Registering Windows uninstall entry…")
	_ = registerUninstallEntry(absTarget, exePath, uninstallerPath, totalSize/1024)

	a.emitProgress(100, "Done")
	if launchAfter {
		_ = launchApp(exePath, absTarget)
	}
	return nil
}

// LaunchInstalled launches SqRT.exe from the installed directory and closes Setup.
func (a *SetupApp) LaunchInstalled(targetDir string) error {
	if targetDir == "" {
		targetDir = a.installDir
	}
	exePath := filepath.Join(targetDir, "SqRT.exe")
	if err := launchApp(exePath, targetDir); err != nil {
		return err
	}
	if a.ctx != nil {
		wailsrt.Quit(a.ctx)
	}
	return nil
}

// StartUninstall removes SqRT binaries, shortcuts, and Windows registry registration.
func (a *SetupApp) StartUninstall(targetDir string) error {
	if targetDir == "" {
		targetDir = a.presetDir
	}
	absTarget, err := filepath.Abs(targetDir)
	if err != nil {
		return err
	}

	a.emitProgress(15, "Stopping SqRT…")
	stopRunningProcesses()

	a.emitProgress(45, "Removing shortcuts…")
	_ = os.Remove(filepath.Join(getDesktopDir(), "SqRT.lnk"))
	_ = os.RemoveAll(filepath.Join(getStartMenuProgramsDir(), "SqRT"))

	a.emitProgress(70, "Removing registry entry…")
	_ = registry.DeleteKey(registry.CURRENT_USER, uninstallRegKey)

	a.emitProgress(88, "Removing application files…")
	_ = os.Remove(filepath.Join(absTarget, "SqRT.exe"))
	_ = os.RemoveAll(filepath.Join(absTarget, "bin"))

	// Schedule removal of SqRT-Uninstall.exe and empty folder after process exits.
	cmdLine := fmt.Sprintf(`ping 127.0.0.1 -n 3 >nul & rd /s /q "%s"`, absTarget)
	cmd := exec.Command("cmd.exe", "/C", cmdLine)
	cmd.SysProcAttr = hiddenAttr()
	_ = cmd.Start()

	a.emitProgress(100, "Uninstalled")
	return nil
}

// Window controls
func (a *SetupApp) WindowMinimize() {
	if a.ctx != nil {
		wailsrt.WindowMinimise(a.ctx)
	}
}

func (a *SetupApp) WindowClose() {
	if a.ctx != nil {
		wailsrt.Quit(a.ctx)
	}
}

func stopRunningProcesses() {
	for _, proc := range []string{"SqRT.exe", "xray.exe"} {
		cmd := exec.Command("taskkill.exe", "/F", "/IM", proc)
		cmd.SysProcAttr = hiddenAttr()
		_ = cmd.Run()
	}
	time.Sleep(450 * time.Millisecond)
}

func launchApp(exePath, workDir string) error {
	verbPtr, _ := windows.UTF16PtrFromString("open")
	exePtr, _ := windows.UTF16PtrFromString(exePath)
	dirPtr, _ := windows.UTF16PtrFromString(workDir)
	return windows.ShellExecute(0, verbPtr, exePtr, nil, dirPtr, windows.SW_SHOWNORMAL)
}

func createShortcut(lnkPath, targetPath, args, workDir, desc string) error {
	esc := func(s string) string { return strings.ReplaceAll(s, "'", "''") }
	ps := fmt.Sprintf(
		`$s = (New-Object -ComObject WScript.Shell).CreateShortcut('%s'); $s.TargetPath = '%s'; $s.Arguments = '%s'; $s.WorkingDirectory = '%s'; $s.Description = '%s'; $s.Save()`,
		esc(lnkPath), esc(targetPath), esc(args), esc(workDir), esc(desc),
	)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", ps)
	cmd.SysProcAttr = hiddenAttr()
	return cmd.Run()
}

func registerUninstallEntry(installDir, exePath, uninstallerPath string, estSizeKB int64) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, uninstallRegKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	_ = k.SetStringValue("DisplayName", "SqRT")
	_ = k.SetStringValue("DisplayVersion", AppVersion)
	_ = k.SetStringValue("Publisher", "fuminux & Antigravity")
	_ = k.SetStringValue("URLInfoAbout", "https://github.com/fuminux/SqRT")
	_ = k.SetStringValue("DisplayIcon", exePath)
	_ = k.SetStringValue("InstallLocation", installDir)
	_ = k.SetStringValue("UninstallString", fmt.Sprintf(`"%s" --uninstall --dir="%s"`, uninstallerPath, installDir))
	_ = k.SetDWordValue("EstimatedSize", uint32(estSizeKB))
	_ = k.SetDWordValue("NoModify", 1)
	_ = k.SetDWordValue("NoRepair", 1)
	return nil
}

func getDesktopDir() string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0); err == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Desktop")
}

func getStartMenuProgramsDir() string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0); err == nil {
		return p
	}
	appData := os.Getenv("APPDATA")
	return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs")
}

func hiddenAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000,
	}
}
