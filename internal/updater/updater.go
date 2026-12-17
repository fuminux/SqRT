package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"sqrt/internal/models"
	"sqrt/internal/sys"
)

// CurrentVersion is the semantic version of SqRT; overridden via -ldflags during CI builds.
var CurrentVersion = "1.0.0"

// GitHubRepo points to the official repository for release checks.
const GitHubRepo = "fuminux/SqRT"

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type githubRelease struct {
	TagName string         `json:"tag_name"`
	HTMLURL string         `json:"html_url"`
	Body    string         `json:"body"`
	Draft   bool           `json:"draft"`
	Assets  []releaseAsset `json:"assets"`
}

// CheckUpdate queries GitHub Releases for a newer version of SqRT.
func CheckUpdate(ctx context.Context) (models.UpdateInfo, error) {
	info := models.UpdateInfo{
		CurrentVersion: strings.TrimPrefix(CurrentVersion, "v"),
		LatestVersion:  strings.TrimPrefix(CurrentVersion, "v"),
		ReleaseURL:     "https://github.com/" + GitHubRepo + "/releases",
	}

	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", GitHubRepo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("User-Agent", "SqRT-Updater/"+info.CurrentVersion)
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return info, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// Repository has no published releases yet.
		return info, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return info, fmt.Errorf("GitHub API HTTP %d", resp.StatusCode)
	}

	var rel githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&rel); err != nil {
		return info, err
	}
	if rel.TagName == "" {
		return info, nil
	}

	latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
	info.LatestVersion = latest
	if rel.HTMLURL != "" {
		info.ReleaseURL = rel.HTMLURL
	}
	info.Notes = rel.Body
	info.Available = CompareSemver(latest, info.CurrentVersion) > 0

	if chosen := selectReleaseAsset(rel.Assets, runtime.GOOS); chosen != nil {
		info.AssetName = chosen.Name
		info.AssetURL = chosen.BrowserDownloadURL
		info.AssetSize = chosen.Size
	}

	return info, nil
}

func selectReleaseAsset(assets []releaseAsset, goos string) *releaseAsset {
	if goos == "linux" {
		for _, matcher := range []func(string) bool{
			func(low string) bool { return strings.HasSuffix(low, ".appimage") },
			func(low string) bool {
				return strings.Contains(low, "linux") && (strings.HasSuffix(low, ".tar.gz") || strings.HasSuffix(low, ".tgz"))
			},
			func(low string) bool { return strings.HasSuffix(low, ".deb") },
			func(low string) bool { return strings.HasSuffix(low, ".tar.gz") },
		} {
			for i := range assets {
				if matcher(strings.ToLower(assets[i].Name)) {
					return &assets[i]
				}
			}
		}
		return nil
	}

	for _, matcher := range []func(string) bool{
		func(low string) bool { return strings.Contains(low, "setup") && strings.HasSuffix(low, ".exe") },
		func(low string) bool { return strings.HasSuffix(low, ".exe") },
		func(low string) bool { return strings.HasSuffix(low, ".zip") },
	} {
		for i := range assets {
			if matcher(strings.ToLower(assets[i].Name)) {
				return &assets[i]
			}
		}
	}
	return nil
}

// DownloadAndLaunch downloads the update installer asset and launches it cleanly.
func DownloadAndLaunch(ctx context.Context, assetURL, assetName, installDir string, onProgress func(int)) error {
	if assetURL == "" {
		return errors.New("ссылка на файл обновления не найдена")
	}
	if assetName == "" {
		assetName = "SqRT-Setup.exe"
	}
	safeName := filepath.Base(assetName)

	updDir := filepath.Join(os.TempDir(), "SqRT-Update")
	if err := os.MkdirAll(updDir, 0o755); err != nil {
		return err
	}
	destPath := filepath.Join(updDir, safeName)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "SqRT-Updater/"+CurrentVersion)

	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("ошибка скачивания обновления: HTTP %d", resp.StatusCode)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return err
	}

	total := resp.ContentLength
	var downloaded int64
	buf := make([]byte, 32*1024)
	lastPct := -1

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				_ = f.Close()
				return wErr
			}
			downloaded += int64(n)
			if total > 0 && onProgress != nil {
				pct := int((downloaded * 100) / total)
				if pct != lastPct {
					lastPct = pct
					onProgress(pct)
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = f.Close()
			return readErr
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if onProgress != nil {
		onProgress(100)
	}

	if strings.HasSuffix(strings.ToLower(safeName), ".exe") && runtime.GOOS == "windows" {
		args := "--update"
		if installDir != "" {
			args = fmt.Sprintf(`--update --dir="%s"`, installDir)
		}
		return sys.OpenTarget(destPath, args, updDir)
	}

	if strings.HasSuffix(strings.ToLower(safeName), ".appimage") && runtime.GOOS == "linux" {
		_ = os.Chmod(destPath, 0o755)
		return sys.OpenTarget(destPath, "", updDir)
	}

	// Open containing folder for archive packages (.tar.gz / .zip / .deb).
	return sys.OpenTarget(updDir, "", updDir)
}

// CompareSemver compares two semantic version strings (e.g. "1.2.0" vs "1.1.9").
func CompareSemver(a, b string) int {
	pa := parseSemverParts(a)
	pb := parseSemverParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

func parseSemverParts(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(v, "-+"); idx != -1 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		out[i] = n
	}
	return out
}
