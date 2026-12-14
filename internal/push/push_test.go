package push

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xbajiu/CloudFastDDNS/internal/config"
)

func TestSendAllTelegramAndPushPlus(t *testing.T) {
	var tgGot, ppGot bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(r.URL.Path, "/bot123:abc/sendMessage"):
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			tgGot = (body["chat_id"] == "999" && strings.Contains(body["text"], "104.16.1.1"))
			_, _ = w.Write([]byte(`{"ok":true}`))
		case r.URL.Path == "/pushplus":
			_ = r.ParseForm()
			ppGot = (r.Form.Get("token") == "pptok" && strings.Contains(r.Form.Get("content"), "<br>"))
			_, _ = w.Write([]byte(`{"code":200}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	s := NewSender()
	s.TelegramDefault = srv.URL
	s.PushPlusURL = srv.URL + "/pushplus"

	cfg := config.Default()
	cfg.TelegramBotToken = "123:abc"
	cfg.TelegramBotUserID = "999"
	cfg.PushPlusToken = "pptok"

	var logs []string
	s.SendAll(context.Background(), cfg, "line1\n104.16.1.1", func(m string) {
		logs = append(logs, m)
	})

	if !tgGot || !ppGot {
		t.Fatalf("expected both tgGot (%v) and ppGot (%v), logs=%v", tgGot, ppGot, logs)
	}
}
