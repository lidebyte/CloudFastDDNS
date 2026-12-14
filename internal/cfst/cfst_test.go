package cfst

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xbajiu/CloudFastDDNS/internal/config"
)

func TestAssetCandidates(t *testing.T) {
	cases := []struct {
		goos    string
		goarch  string
		armVar  string
		wantExt string
		want0   string
	}{
		{"windows", "amd64", "", ".zip", "cfst_windows_amd64.zip"},
		{"windows", "arm64", "", ".zip", "cfst_windows_arm64.zip"},
		{"linux", "amd64", "", ".tar.gz", "cfst_linux_amd64.tar.gz"},
		{"linux", "arm64", "", ".tar.gz", "cfst_linux_arm64.tar.gz"},
		{"linux", "arm", "armv7", ".tar.gz", "cfst_linux_armv7.tar.gz"},
		{"linux", "mipsle", "", ".tar.gz", "cfst_linux_mipsle.tar.gz"},
		{"linux", "mips64", "", ".tar.gz", "cfst_linux_mips64.tar.gz"},
	}

	for _, tc := range cases {
		ext, list, err := AssetCandidates(tc.goos, tc.goarch, tc.armVar)
		if err != nil {
			t.Fatalf("AssetCandidates(%s,%s) err: %v", tc.goos, tc.goarch, err)
		}
		if ext != tc.wantExt || len(list) == 0 || list[0] != tc.want0 {
			t.Errorf("got (%q, %v), want (%q, %q...)", ext, list, tc.wantExt, tc.want0)
		}
	}
}

func TestSanitizeLineAndStreamProcessor(t *testing.T) {
	raw := "\x1b[32m4257 / 5955 [----------------↗________] 可用: 1584\x1b[0m"
	got := SanitizeLine(raw)
	want := "[测速进度] 延迟测速: 4257 / 5955 (71%) | 可用: 1584"
	if got != want {
		t.Fatalf("SanitizeLine = %q, want %q", got, want)
	}

	var lines []string
	var progresses []string
	sp := NewStreamProcessor(
		func(s string) { lines = append(lines, s) },
		func(p, _, _ string) { progresses = append(progresses, p) },
		func(s string) { lines = append(lines, "COMMIT:"+s) },
	)
	sp.Feed([]byte("开始延迟测速\n10 / 20 [---↗___] 可用: 5"))
	sp.Feed([]byte("\r20 / 20 [------] 可用: 8\n测速完毕\n"))
	sp.Flush()

	if len(progresses) == 0 {
		t.Fatal("expected transient progress update")
	}
	joined := strings.Join(lines, "|")
	if !strings.Contains(joined, "开始延迟测速") || !strings.Contains(joined, "测速完毕") {
		t.Fatalf("unexpected lines: %v", lines)
	}
}

func TestReadResults(t *testing.T) {
	dir := t.TempDir()
	csvContent := "IP 地址,已发送,已接收,丢包率,平均延迟,下载速度 (MB/s),地区码\n104.16.1.1,4,4,0.00,45.20,12.50,HKG\n"
	if err := os.WriteFile(filepath.Join(dir, "result.csv"), []byte(csvContent), 0644); err != nil {
		t.Fatal(err)
	}
	res := ReadResults(dir)
	if res.UpdatedAt == nil || len(res.Items) != 1 {
		t.Fatalf("unexpected ReadResults: %+v", res)
	}
	if res.Items[0].IP != "104.16.1.1" || res.Items[0].Speed != "12.50" || res.Items[0].Colo != "HKG" {
		t.Fatalf("unexpected item: %+v", res.Items[0])
	}
}

func TestNormalizeParams(t *testing.T) {
	cfg := config.Default()
	cfg.CFST_DN = "2"
	cfg.CFST_TP = "99999"
	p := NormalizeParams(cfg, 5)
	if p.DN != 5 || p.P != 5 {
		t.Errorf("DN/P = %d/%d, want 5/5", p.DN, p.P)
	}
	if p.TP != "443" {
		t.Errorf("TP = %s, want 443", p.TP)
	}
}
