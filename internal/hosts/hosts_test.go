package hosts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdatePreservesExistingAndReplacesManagedBlock(t *testing.T) {
	p := filepath.Join(t.TempDir(), "hosts")
	initial := "127.0.0.1 localhost\n# custom entry\n10.0.0.1 nas.local\n"
	if err := os.WriteFile(p, []byte(initial), 0644); err != nil {
		t.Fatal(err)
	}

	err := Update(p, []Entry{
		{IP: "104.16.1.1", Hostname: "cdn.example.com"},
		{IP: "104.16.2.2", Hostname: "img.example.com"},
	})
	if err != nil {
		t.Fatalf("first Update() err = %v", err)
	}

	err = Update(p, []Entry{
		{IP: "172.64.1.1", Hostname: "cdn.example.com"},
	})
	if err != nil {
		t.Fatalf("second Update() err = %v", err)
	}

	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "127.0.0.1 localhost") || !strings.Contains(text, "10.0.0.1 nas.local") {
		t.Fatalf("existing hosts entries lost:\n%s", text)
	}
	if strings.Contains(text, "104.16.1.1") || strings.Contains(text, "img.example.com") {
		t.Fatalf("stale managed entries not replaced:\n%s", text)
	}
	if !strings.Contains(text, "172.64.1.1 cdn.example.com") {
		t.Fatalf("new entry missing:\n%s", text)
	}
}
