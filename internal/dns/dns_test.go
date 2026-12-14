package dns

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCloudflareResolveVerifyAndUpdate(t *testing.T) {
	var createdPayloads []map[string]any
	var deletedIDs []string
	zoneCalls := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Auth-Email") != "test@example.com" || r.Header.Get("X-Auth-Key") != "secret-key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":10000,"message":"Authentication error"}]}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/zones":
			zoneCalls++
			name := r.URL.Query().Get("name")
			if name == "example.com" {
				_, _ = w.Write([]byte(`{"success":true,"result":[{"id":"zone123","name":"example.com"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"success":true,"result":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/zones/zone123":
			_, _ = w.Write([]byte(`{"success":true,"result":{"id":"zone123","name":"example.com"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/zones/zone123/dns_records":
			_, _ = w.Write([]byte(`{"success":true,"result":[{"id":"rec1","type":"A","name":"cdn.example.com","content":"1.1.1.1"}]}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/zones/zone123/dns_records/rec1":
			deletedIDs = append(deletedIDs, "rec1")
			_, _ = w.Write([]byte(`{"success":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/zones/zone123/dns_records":
			var m map[string]any
			_ = json.NewDecoder(r.Body).Decode(&m)
			createdPayloads = append(createdPayloads, m)
			_, _ = w.Write([]byte(`{"success":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := NewCloudflareClient("test@example.com", "secret-key")
	client.BaseURL = srv.URL

	ctx := context.Background()
	if err := client.VerifyAccount(ctx, "cdn.example.com"); err != nil {
		t.Fatalf("VerifyAccount error = %v", err)
	}
	// Second resolve should hit cache without extra /zones?name calls.
	before := zoneCalls
	zid, err := client.ResolveZoneID(ctx, "cdn.example.com")
	if err != nil || zid != "zone123" || zoneCalls != before {
		t.Fatalf("cached ResolveZoneID failed: zid=%s err=%v zoneCalls=%d vs %d", zid, err, zoneCalls, before)
	}

	client.DeleteOldRecords(ctx, zid, "cdn.example.com", nil)
	if len(deletedIDs) != 1 || deletedIDs[0] != "rec1" {
		t.Fatalf("expected rec1 deleted, got %v", deletedIDs)
	}
	if err := client.CreateRecord(ctx, zid, "cdn.example.com", "104.16.1.1"); err != nil {
		t.Fatalf("CreateRecord error = %v", err)
	}
	if len(createdPayloads) != 1 || createdPayloads[0]["type"] != "A" || createdPayloads[0]["content"] != "104.16.1.1" {
		t.Fatalf("unexpected created payloads: %+v", createdPayloads)
	}
}

func TestCloudflareNonJSONErrorExplicit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`<html>502 Bad Gateway</html>`))
	}))
	defer srv.Close()

	client := NewCloudflareClient("a@b.com", "k")
	client.BaseURL = srv.URL
	_, err := client.ResolveZoneID(context.Background(), "cdn.example.com")
	if err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("expected explicit 502 error, got %v", err)
	}
}
