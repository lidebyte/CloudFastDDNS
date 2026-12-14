package cfst

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// ArmVariant may be injected at build time via -ldflags (e.g. "armv7").
var ArmVariant = ""

const fallbackVersion = "v2.3.5"

var versionTagRE = regexp.MustCompile(`^v[0-9]+`)

type ghRelease struct {
	TagName string    `json:"tag_name"`
	Assets  []ghAsset `json:"assets"`
}

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// BinaryName returns "cfst.exe" on Windows and "cfst" on other platforms.
func BinaryName() string {
	if runtime.GOOS == "windows" {
		return "cfst.exe"
	}
	return "cfst"
}

// BinaryPath returns the expected cfst binary path under dataDir.
func BinaryPath(dataDir string) string {
	return filepath.Join(dataDir, "cf_ddns", BinaryName())
}

// FlagPath returns the initialization marker file path (.ran_before) under dataDir.
func FlagPath(dataDir string) string {
	return filepath.Join(dataDir, ".ran_before")
}

// IsReady reports whether the cfst binary exists on disk.
func IsReady(dataDir string) bool {
	info, err := os.Stat(BinaryPath(dataDir))
	return err == nil && !info.IsDir()
}

// IsInitialized reports whether the .ran_before marker exists on disk.
func IsInitialized(dataDir string) bool {
	info, err := os.Stat(FlagPath(dataDir))
	return err == nil && !info.IsDir()
}

// EffectiveArmVariant resolves the ARM sub-architecture variant for linux/arm.
func EffectiveArmVariant() string {
	if ArmVariant != "" {
		return ArmVariant
	}
	if runtime.GOOS == "linux" && runtime.GOARCH == "arm" {
		if data, err := os.ReadFile("/proc/cpuinfo"); err == nil {
			low := strings.ToLower(string(data))
			switch {
			case strings.Contains(low, "armv7") || strings.Contains(low, "cpu architecture: 7"):
				return "armv7"
			case strings.Contains(low, "armv6") || strings.Contains(low, "cpu architecture: 6"):
				return "armv6"
			case strings.Contains(low, "armv5") || strings.Contains(low, "cpu architecture: 5"):
				return "armv5"
			}
		}
		return "armv7"
	}
	return ""
}

// AssetCandidates returns the archive extension and ordered asset filename candidates
// for XIU2/CloudflareSpeedTest releases.
func AssetCandidates(goos, goarch, armVariant string) (string, []string, error) {
	var ext string
	var archTags []string

	switch goos {
	case "windows":
		ext = ".zip"
		switch goarch {
		case "amd64":
			archTags = []string{"windows_amd64"}
		case "arm64":
			archTags = []string{"windows_arm64"}
		case "386":
			archTags = []string{"windows_386"}
		default:
			return "", nil, fmt.Errorf("不支持的 Windows 架构: %s", goarch)
		}
	case "linux":
		ext = ".tar.gz"
		switch goarch {
		case "amd64":
			archTags = []string{"linux_amd64"}
		case "arm64":
			archTags = []string{"linux_arm64"}
		case "386":
			archTags = []string{"linux_386"}
		case "arm":
			switch strings.ToLower(armVariant) {
			case "armv5":
				archTags = []string{"linux_armv5"}
			case "armv6":
				archTags = []string{"linux_armv6", "linux_armv5"}
			default:
				archTags = []string{"linux_armv7", "linux_armv6", "linux_armv5"}
			}
		case "mips64":
			archTags = []string{"linux_mips64"}
		case "mips64le":
			archTags = []string{"linux_mips64le"}
		case "mips":
			archTags = []string{"linux_mips"}
		case "mipsle":
			archTags = []string{"linux_mipsle"}
		default:
			return "", nil, fmt.Errorf("不支持的 Linux 架构: %s", goarch)
		}
	case "darwin":
		ext = ".tar.gz"
		switch goarch {
		case "amd64":
			archTags = []string{"darwin_amd64"}
		case "arm64":
			archTags = []string{"darwin_arm64"}
		default:
			return "", nil, fmt.Errorf("不支持的 macOS 架构: %s", goarch)
		}
	default:
		return "", nil, fmt.Errorf("不支持的操作系统: %s/%s", goos, goarch)
	}

	var candidates []string
	for _, tag := range archTags {
		candidates = append(candidates, "cfst_"+tag+ext)
	}
	for _, tag := range archTags {
		candidates = append(candidates, "CloudflareST_"+tag+ext)
	}
	return ext, candidates, nil
}

// EnsureInstalled downloads and extracts cfst once when .ran_before or the cfst binary is missing.
func EnsureInstalled(ctx context.Context, dataDir, proxy string, logFn func(string)) error {
	log := func(msg string) {
		if logFn != nil {
			logFn(msg)
		}
	}

	binPath := BinaryPath(dataDir)
	flagPath := FlagPath(dataDir)
	cfDir := filepath.Join(dataDir, "cf_ddns")

	if IsInitialized(dataDir) && IsReady(dataDir) {
		if runtime.GOOS != "windows" {
			_ = os.Chmod(binPath, 0755)
		}
		return nil
	}

	if err := os.MkdirAll(cfDir, 0755); err != nil {
		return fmt.Errorf("创建 cf_ddns 目录失败: %w", err)
	}

	if !IsReady(dataDir) {
		log("首次部署初始化：正在检查运行环境与 cfst 组件...")

		ext, candidates, err := AssetCandidates(runtime.GOOS, runtime.GOARCH, EffectiveArmVariant())
		if err != nil {
			return err
		}

		normProxy := strings.TrimSpace(proxy)
		if normProxy != "" && !strings.HasSuffix(normProxy, "/") {
			normProxy += "/"
		}

		version, assetURLs := resolveReleaseAssets(ctx, candidates)
		proxyDesc := normProxy
		if proxyDesc == "" {
			proxyDesc = "无"
		}
		log(fmt.Sprintf("获取到 XIU2/CloudflareSpeedTest 版本: %s，使用代理: %s", version, proxyDesc))

		tmpDir := filepath.Join(cfDir, "tmp")
		_ = os.RemoveAll(tmpDir)
		if err := os.MkdirAll(tmpDir, 0755); err != nil {
			return fmt.Errorf("创建临时解压目录失败: %w", err)
		}
		defer os.RemoveAll(tmpDir)

		archivePath := filepath.Join(tmpDir, "cfst_archive"+ext)
		var downloadErr error
		downloaded := false

		for _, directURL := range assetURLs {
			if normProxy != "" {
				proxiedURL := normProxy + directURL
				log(fmt.Sprintf("正在下载: %s", proxiedURL))
				if err := downloadFile(ctx, proxiedURL, archivePath); err == nil {
					downloaded = true
					break
				} else {
					downloadErr = err
					log(fmt.Sprintf("通过代理下载失败 (%v)，尝试直接从 GitHub 下载: %s", err, directURL))
				}
			} else {
				log(fmt.Sprintf("正在下载: %s", directURL))
			}

			if err := downloadFile(ctx, directURL, archivePath); err == nil {
				downloaded = true
				break
			} else {
				downloadErr = err
			}
		}

		if !downloaded {
			return fmt.Errorf("下载 cfst (%s/%s) 失败，请检查网络或代理设置 (%s): %v", runtime.GOOS, runtime.GOARCH, normProxy, downloadErr)
		}

		extractDir := filepath.Join(tmpDir, "extracted")
		if err := os.MkdirAll(extractDir, 0755); err != nil {
			return err
		}
		if ext == ".zip" {
			if err := extractZip(archivePath, extractDir); err != nil {
				return fmt.Errorf("解压 zip 安装包失败: %w", err)
			}
		} else {
			if err := extractTarGz(archivePath, extractDir); err != nil {
				return fmt.Errorf("解压 tar.gz 安装包失败: %w", err)
			}
		}

		if err := installExtractedFiles(extractDir, cfDir, binPath); err != nil {
			return err
		}
	}

	if !IsReady(dataDir) {
		return fmt.Errorf("未找到 %s 可执行文件，初始化失败", binPath)
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(binPath, 0755)
	}

	if err := os.WriteFile(flagPath, []byte("initialized\n"), 0644); err != nil {
		return fmt.Errorf("写入初始化标记失败: %w", err)
	}
	log("初始化完成！")
	return nil
}

func resolveReleaseAssets(ctx context.Context, candidates []string) (string, []string) {
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, "https://api.github.com/repos/XIU2/CloudflareSpeedTest/releases/latest", nil)
	if err == nil {
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "CloudFastDDNS")
		if resp, err := client.Do(req); err == nil {
			defer resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				var rel ghRelease
				if err := json.NewDecoder(resp.Body).Decode(&rel); err == nil && versionTagRE.MatchString(rel.TagName) {
					byName := make(map[string]string, len(rel.Assets))
					for _, a := range rel.Assets {
						if a.Name != "" && a.BrowserDownloadURL != "" {
							byName[a.Name] = a.BrowserDownloadURL
						}
					}
					var matched []string
					for _, name := range candidates {
						if u, ok := byName[name]; ok {
							matched = append(matched, u)
						}
					}
					if len(matched) > 0 {
						return rel.TagName, matched
					}
					return rel.TagName, buildFallbackURLs(rel.TagName, candidates)
				}
			}
		}
	}
	return fallbackVersion, buildFallbackURLs(fallbackVersion, candidates)
}

func buildFallbackURLs(version string, candidates []string) []string {
	urls := make([]string, 0, len(candidates))
	for _, name := range candidates {
		urls = append(urls, fmt.Sprintf("https://github.com/XIU2/CloudflareSpeedTest/releases/download/%s/%s", version, name))
	}
	return urls
}

func downloadFile(ctx context.Context, urlStr, dstPath string) error {
	dlCtx, cancel := context.WithTimeout(ctx, 180*time.Second)
	defer cancel()

	client := &http.Client{Timeout: 180 * time.Second}
	req, err := http.NewRequestWithContext(dlCtx, http.MethodGet, urlStr, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "CloudFastDDNS")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	tmpOut := dstPath + ".part"
	f, err := os.OpenFile(tmpOut, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	n, copyErr := io.Copy(f, resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmpOut)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpOut)
		return closeErr
	}
	if n == 0 {
		_ = os.Remove(tmpOut)
		return fmt.Errorf("下载文件为空")
	}
	return os.Rename(tmpOut, dstPath)
}

func extractZip(archivePath, dstDir string) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer zr.Close()

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		base := filepath.Base(strings.ReplaceAll(f.Name, "\\", "/"))
		if base == "" || base == "." || base == ".." {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		target := filepath.Join(dstDir, base)
		err = writeStreamFile(target, rc, 0644)
		_ = rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func extractTarGz(archivePath, dstDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		base := filepath.Base(strings.ReplaceAll(hdr.Name, "\\", "/"))
		if base == "" || base == "." || base == ".." {
			continue
		}
		target := filepath.Join(dstDir, base)
		if err := writeStreamFile(target, tr, 0644); err != nil {
			return err
		}
	}
	return nil
}

func writeStreamFile(dst string, r io.Reader, mode os.FileMode) error {
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, r)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func installExtractedFiles(extractDir, cfDir, binPath string) error {
	entries, err := os.ReadDir(extractDir)
	if err != nil {
		return err
	}

	var foundBin string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		low := strings.ToLower(name)
		full := filepath.Join(extractDir, name)

		switch {
		case runtime.GOOS == "windows" && (low == "cfst.exe" || low == "cloudflarest.exe"):
			if foundBin == "" || low == "cfst.exe" {
				foundBin = full
			}
		case runtime.GOOS != "windows" && (low == "cfst" || low == "cloudflarest"):
			if foundBin == "" || low == "cfst" {
				foundBin = full
			}
		case low == "ip.txt" || low == "ipv6.txt":
			dst := filepath.Join(cfDir, low)
			if info, statErr := os.Stat(dst); os.IsNotExist(statErr) || (statErr == nil && info.Size() == 0) {
				_ = copyFile(full, dst, 0644)
			}
		}
	}

	if foundBin == "" {
		return fmt.Errorf("压缩包中未找到可用的 cfst 可执行文件")
	}

	mode := os.FileMode(0644)
	if runtime.GOOS != "windows" {
		mode = 0755
	}
	return copyFile(foundBin, binPath, mode)
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(tmp, mode)
	}
	return os.Rename(tmp, dst)
}
