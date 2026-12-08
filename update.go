package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/creativeprojects/go-selfupdate"
)

type installMethod int

const (
	methodUnknown installMethod = iota
	methodArchive
	methodHomebrew
	methodDeb
	methodRPM
	methodApk
	methodArch
	methodIpk
	methodTermux
	methodFlatpak
	methodMSIX
	methodAppImage
)

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func fileContains(path, needle string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.Contains(string(b), needle)
}

func globExists(pattern string) bool {
	m, err := filepath.Glob(pattern)
	return err == nil && len(m) > 0
}

func checkWritableDir(dir string) error {
	f, err := os.CreateTemp(dir, ".mtproxy-write-test-*")
	if err != nil {
		return err
	}
	name := f.Name()
	_ = f.Close()
	return os.Remove(name)
}

func termuxPrefix() string {
	if p := os.Getenv("PREFIX"); p != "" {
		return p
	}
	return "/data/data/com.termux/files/usr"
}

func isTermux(exe string) bool {
	return runtime.GOOS == "android" ||
		os.Getenv("TERMUX_VERSION") != "" ||
		strings.Contains(exe, "/com.termux/")
}

func detectInstallMethod() installMethod {
	exe, err := os.Executable()
	if err != nil {
		return methodUnknown
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}

	if isTermux(exe) {
		if fileExists(filepath.Join(termuxPrefix(), "var/lib/dpkg/info", packageName+".list")) {
			return methodTermux
		}
		return methodArchive
	}

	switch runtime.GOOS {
	case "windows":
		if strings.Contains(strings.ToLower(exe), `\windowsapps\`) {
			return methodMSIX
		}

	case "darwin":
		if strings.Contains(exe, "/Caskroom/") || strings.Contains(exe, "/Cellar/") {
			return methodHomebrew
		}

	case "linux":
		if os.Getenv("APPIMAGE") != "" {
			return methodAppImage
		}
		if fileExists("/.flatpak-info") {
			return methodFlatpak
		}
		if strings.HasPrefix(exe, "/usr/bin/") {
			switch {
			case fileExists("/var/lib/dpkg/info/" + packageName + ".list"):
				return methodDeb
			case globExists("/var/lib/pacman/local/" + packageName + "-*"):
				return methodArch
			case fileContains("/lib/apk/db/installed", "P:"+packageName+"\n"):
				return methodApk
			case fileExists("/usr/lib/opkg/info/" + packageName + ".list"),
				fileExists("/var/lib/opkg/info/" + packageName + ".list"):
				return methodIpk
			case exec.Command("rpm", "-qf", exe).Run() == nil:
				return methodRPM
			}
		}
	}

	return methodArchive
}

func isDevVersion(v string) bool {
	return v == "" || v == "dev"
}

func detectNewRelease(ctx context.Context, currentVersion string) (*selfupdate.Release, error) {
	repo := selfupdate.ParseSlug(repoSlug)
	latest, found, err := selfupdate.DetectLatest(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("couldn't check for updates: %w", err)
	}
	if !found {
		return nil, fmt.Errorf("couldn't find the latest release for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	if latest.LessOrEqual(currentVersion) {
		return nil, nil
	}
	return latest, nil
}

func startUpdateCheck(currentVersion string) <-chan string {
	ch := make(chan string, 1)
	if isDevVersion(currentVersion) {
		ch <- ""
		return ch
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		latest, err := detectNewRelease(ctx, currentVersion)
		if err != nil || latest == nil {
			ch <- ""
			return
		}
		ch <- latest.Version()
	}()
	return ch
}

func reportUpdate(ch <-chan string, currentVersion string) {
	select {
	case v := <-ch:
		if v == "" {
			return
		}
		fmt.Fprintln(os.Stderr)
		ui.say(ui.icons.Info, "A new version is available: %s (you have %s). Run `%s --update` to update.",
			v, currentVersion, packageName)
	case <-time.After(2 * time.Second):
	}
}

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type ghRelease struct {
	TagName string    `json:"tag_name"`
	Assets  []ghAsset `json:"assets"`
}

func fetchLatestAssets(ctx context.Context) ([]ghAsset, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesAPI, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned %s", resp.Status)
	}
	var rel ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, err
	}
	return rel.Assets, nil
}

func packageSuffix(m installMethod) string {
	switch m {
	case methodDeb, methodTermux:
		return ".deb"
	case methodRPM:
		return ".rpm"
	case methodApk:
		return ".apk"
	case methodArch:
		return ".pkg.tar.zst"
	case methodIpk:
		return ".ipk"
	case methodFlatpak:
		return ".flatpak"
	case methodMSIX:
		return ".msix"
	case methodAppImage:
		return ".appimage"
	}
	return ""
}

func archAliases() []string {
	switch runtime.GOARCH {
	case "amd64":
		return []string{"amd64", "x86_64"}
	case "arm64":
		return []string{"arm64", "aarch64"}
	}
	return []string{runtime.GOARCH}
}

func containsToken(name, token string) bool {
	isSep := func(b byte) bool { return b == '_' || b == '-' || b == '.' }
	for i := 0; i < len(name); {
		j := strings.Index(name[i:], token)
		if j < 0 {
			return false
		}
		start := i + j
		end := start + len(token)
		if (start == 0 || isSep(name[start-1])) && (end == len(name) || isSep(name[end])) {
			return true
		}
		i = start + 1
	}
	return false
}

func containsAnyToken(name string, tokens ...string) bool {
	for _, t := range tokens {
		if containsToken(name, t) {
			return true
		}
	}
	return false
}

func findAssetForMethod(assets []ghAsset, method installMethod) (*ghAsset, error) {
	suffix := packageSuffix(method)
	if suffix == "" {
		return nil, fmt.Errorf("unsupported install method")
	}
	arch := archAliases()

	for i := range assets {
		a := &assets[i]
		name := strings.ToLower(a.Name)
		if !strings.HasSuffix(name, suffix) || !containsAnyToken(name, arch...) {
			continue
		}

		android := containsAnyToken(name, "android", "termux")
		if method == methodTermux {
			if !android {
				continue
			}
		} else if android {
			continue
		}
		return a, nil
	}
	return nil, fmt.Errorf("no %s asset for %s/%s", suffix, runtime.GOOS, runtime.GOARCH)
}

func downloadAsset(ctx context.Context, asset *ghAsset, destDir string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.BrowserDownloadURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download returned %s", resp.Status)
	}

	dest := filepath.Join(destDir, asset.Name)
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	n, err := io.Copy(f, resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && asset.Size > 0 && n != asset.Size {
		err = fmt.Errorf("incomplete download: got %d of %d bytes", n, asset.Size)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return dest, nil
}

func downloadFile(ctx context.Context, url, dest string, expectedSize int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned %s", resp.Status)
	}

	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && expectedSize > 0 && n != expectedSize {
		err = fmt.Errorf("incomplete download: got %d of %d bytes", n, expectedSize)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func quoteArg(p string) string {
	if runtime.GOOS == "windows" {
		return `"` + p + `"`
	}
	if !strings.ContainsAny(p, " \t'\"$`\\&;()<>|*?#~!") {
		return p
	}
	return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'"
}

func installCommands(m installMethod, path string) []string {
	p := quoteArg(path)
	switch m {
	case methodDeb:
		return []string{"sudo apt install " + p}
	case methodRPM:
		switch {
		case hasCmd("zypper"):
			return []string{"sudo zypper --no-gpg-checks install " + p}
		case hasCmd("dnf"):
			return []string{"sudo dnf install " + p}
		case hasCmd("yum"):
			return []string{"sudo yum install " + p}
		}
		return []string{"sudo rpm -U " + p}
	case methodApk:
		return []string{"sudo apk add --allow-untrusted --upgrade " + p}
	case methodArch:
		return []string{"sudo pacman -U " + p}
	case methodIpk:
		return []string{"opkg install " + p}
	case methodTermux:
		return []string{"apt install " + p}
	case methodFlatpak:
		return []string{"flatpak install --user --reinstall " + p}
	case methodMSIX:
		return []string{"Add-AppxPackage -Path " + p + " -ForceApplicationShutdown"}
	}
	return nil
}

func hasCmd(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func updateFromGitHub(currentVersion string) error {
	if isDevVersion(currentVersion) {
		ui.say(ui.icons.Info, "This is a development build - automatic updates are not available.")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	latest, err := detectNewRelease(ctx, currentVersion)
	if err != nil {
		return err
	}
	if latest == nil {
		ui.say(ui.icons.OK, "You already have the latest version installed (%s)", currentVersion)
		return nil
	}

	ui.say(ui.icons.Info, "A new version is available: %s (you have %s).", latest.Version(), currentVersion)

	switch method := detectInstallMethod(); method {
	case methodArchive, methodUnknown:
		return selfUpdateBinary(ctx, latest)
	case methodAppImage:
		return selfUpdateAppImage(ctx, latest)
	case methodHomebrew:
		printHomebrewUpdate()
		return nil
	default:
		return downloadPackageAndPrintInstall(ctx, method)
	}
}

func selfUpdateBinary(ctx context.Context, latest *selfupdate.Release) error {
	exe, err := selfupdate.ExecutablePath()
	if err != nil {
		ui.say(ui.icons.Info, "Download the update manually from %s", releasesPage)
		return fmt.Errorf("couldn't determine the executable path: %w", err)
	}
	ui.say(ui.icons.Download, "Updating %s...", exe)
	if err := selfupdate.UpdateTo(ctx, latest.AssetURL, latest.AssetName, exe); err != nil {
		ui.say(ui.icons.Info, "If the file isn't writable, run the command with the needed permissions or download the update manually from %s", releasesPage)
		return fmt.Errorf("couldn't self-update: %w", err)
	}
	ui.say(ui.icons.Party, "Successfully updated to version %s", latest.Version())
	return nil
}

func selfUpdateAppImage(ctx context.Context, latest *selfupdate.Release) error {
	appImagePath := os.Getenv("APPIMAGE")
	if appImagePath == "" {
		ui.say(ui.icons.Info, "Download the update manually from %s", releasesPage)
		return fmt.Errorf("APPIMAGE environment variable is not set")
	}
	if resolved, err := filepath.EvalSymlinks(appImagePath); err == nil {
		appImagePath = resolved
	}

	dir := filepath.Dir(appImagePath)
	if err := checkWritableDir(dir); err != nil {
		ui.say(ui.icons.Info, "The AppImage is in a directory that isn't writable (%s).", dir)
		ui.say(ui.icons.Info, "Move it to a writable folder or download the update manually from %s", releasesPage)
		return fmt.Errorf("AppImage directory is not writable: %w", err)
	}

	assets, err := fetchLatestAssets(ctx)
	if err != nil {
		ui.say(ui.icons.Info, "Download the update manually from %s", releasesPage)
		return fmt.Errorf("couldn't fetch the release asset list: %w", err)
	}

	asset, err := findAssetForMethod(assets, methodAppImage)
	if err != nil {
		ui.say(ui.icons.Info, "Download the update manually from %s", releasesPage)
		return fmt.Errorf("couldn't find a suitable AppImage in the release: %w", err)
	}

	tmpPath := appImagePath + ".new"
	ui.say(ui.icons.Download, "Downloading %s...", asset.Name)
	if err := downloadFile(ctx, asset.BrowserDownloadURL, tmpPath, asset.Size); err != nil {
		_ = os.Remove(tmpPath)
		ui.say(ui.icons.Info, "Download the update manually from %s", releasesPage)
		return fmt.Errorf("couldn't download %s: %w", asset.Name, err)
	}

	if err := os.Chmod(tmpPath, 0o755); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("couldn't make the new AppImage executable: %w", err)
	}

	if err := os.Rename(tmpPath, appImagePath); err != nil {
		_ = os.Remove(tmpPath)
		ui.say(ui.icons.Info, "Download the update manually from %s", releasesPage)
		return fmt.Errorf("couldn't replace the AppImage: %w", err)
	}

	ui.say(ui.icons.Party, "Successfully updated to version %s", latest.Version())
	ui.say(ui.icons.Info, "The new AppImage will be used the next time you launch it.")
	return nil
}

func printHomebrewUpdate() {
	ui.say(ui.icons.Info, "This copy was installed with Homebrew. To update, run:")
	ui.say(ui.icons.Info, "  brew update && brew upgrade --cask %s", packageName)
}

func downloadPackageAndPrintInstall(ctx context.Context, method installMethod) error {
	assets, err := fetchLatestAssets(ctx)
	if err != nil {
		ui.say(ui.icons.Info, "Download the update manually from %s", releasesPage)
		return fmt.Errorf("couldn't fetch the release asset list: %w", err)
	}

	asset, err := findAssetForMethod(assets, method)
	if err != nil {
		ui.say(ui.icons.Info, "Download the update manually from %s", releasesPage)
		return fmt.Errorf("couldn't find a suitable package in the release: %w", err)
	}

	path, err := downloadAsset(ctx, asset, storageDir())
	if err != nil {
		ui.say(ui.icons.Info, "Download the update manually from %s", releasesPage)
		return fmt.Errorf("couldn't download %s: %w", asset.Name, err)
	}
	ui.say(ui.icons.Save, "Downloaded %s to %s", asset.Name, path)

	ui.say(ui.icons.Info, "To install the update, run:")
	for _, c := range installCommands(method, path) {
		ui.say(ui.icons.Info, "  %s", c)
	}
	switch method {
	case methodFlatpak:
		ui.say(ui.icons.Info, "(run this from a regular terminal, outside the Flatpak sandbox)")
	case methodMSIX:
		ui.say(ui.icons.Info, "(run this in PowerShell; the package is unsigned, so Windows may ask you to enable developer mode or trust it)")
	}
	return nil
}
