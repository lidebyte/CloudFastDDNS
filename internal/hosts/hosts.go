package hosts

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	startMarker = "# >>> CloudFastDDNS START >>>"
	endMarker   = "# <<< CloudFastDDNS END <<<"
)

// Entry represents a single hosts file IP-to-hostname mapping.
type Entry struct {
	IP       string
	Hostname string
}

// DefaultPath returns the OS-appropriate system hosts file path.
func DefaultPath() string {
	if runtime.GOOS == "windows" {
		sysRoot := strings.TrimSpace(os.Getenv("SystemRoot"))
		if sysRoot == "" {
			sysRoot = `C:\Windows`
		}
		return filepath.Join(sysRoot, "System32", "drivers", "etc", "hosts")
	}
	return "/etc/hosts"
}

// Update replaces only the CloudFastDDNS-managed section inside hostsPath in place,
// preserving all existing user/system entries and avoiding file deletion (safe for Docker mounts).
func Update(hostsPath string, entries []Entry) error {
	if hostsPath == "" {
		hostsPath = DefaultPath()
	}

	rawBytes, err := os.ReadFile(hostsPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("读取 hosts 文件 (%s) 失败: %w", hostsPath, err)
	}

	raw := string(rawBytes)
	lineEnding := "\n"
	if strings.Contains(raw, "\r\n") || (raw == "" && runtime.GOOS == "windows") {
		lineEnding = "\r\n"
	}

	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	var kept []string
	inManagedBlock := false
	for _, line := range strings.Split(normalized, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == startMarker {
			inManagedBlock = true
			continue
		}
		if trimmed == endMarker {
			inManagedBlock = false
			continue
		}
		if !inManagedBlock {
			kept = append(kept, line)
		}
	}

	for len(kept) > 0 && strings.TrimSpace(kept[len(kept)-1]) == "" {
		kept = kept[:len(kept)-1]
	}

	var outLines []string
	outLines = append(outLines, kept...)
	if len(entries) > 0 {
		if len(outLines) > 0 {
			outLines = append(outLines, "")
		}
		outLines = append(outLines, startMarker)
		for _, e := range entries {
			ip := strings.TrimSpace(e.IP)
			host := strings.TrimSpace(e.Hostname)
			if ip != "" && host != "" {
				outLines = append(outLines, ip+" "+host)
			}
		}
		outLines = append(outLines, endMarker)
	}

	content := ""
	if len(outLines) > 0 {
		content = strings.Join(outLines, lineEnding) + lineEnding
	}

	if err := os.WriteFile(hostsPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("写入 hosts 文件 (%s) 失败: %w", hostsPath, err)
	}
	return nil
}
