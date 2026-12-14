package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/xbajiu/CloudFastDDNS/internal/config"
)

// Sender dispatches summary notifications to configured messaging channels.
type Sender struct {
	HTTPClient      *http.Client
	PushPlusURL     string
	ServerChanBase  string
	PushDeerURL     string
	TelegramDefault string
	WeComDefault    string
}

// NewSender creates a Sender with standard endpoints and 20s timeout.
func NewSender() *Sender {
	return &Sender{
		HTTPClient:      &http.Client{Timeout: 20 * time.Second},
		PushPlusURL:     "http://www.pushplus.plus/send",
		ServerChanBase:  "https://sctapi.ftqq.com",
		PushDeerURL:     "https://api2.pushdeer.com/message/push",
		TelegramDefault: "api.telegram.org",
		WeComDefault:    "qyapi.weixin.qq.com",
	}
}

// SendAll sends message to all configured notification channels.
func SendAll(ctx context.Context, cfg config.Config, message string, logFn func(string)) {
	NewSender().SendAll(ctx, cfg, message, logFn)
}

func normalizeProxyBase(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimRight(s, "/")
	return s
}

func (s *Sender) httpClient() *http.Client {
	if s.HTTPClient != nil {
		return s.HTTPClient
	}
	return &http.Client{Timeout: 20 * time.Second}
}

func (s *Sender) baseURL(hostOrURL string) string {
	if strings.HasPrefix(hostOrURL, "http://") || strings.HasPrefix(hostOrURL, "https://") {
		return strings.TrimRight(hostOrURL, "/")
	}
	return "https://" + strings.TrimRight(hostOrURL, "/")
}

// SendAll dispatches message to every channel configured in cfg.
func (s *Sender) SendAll(ctx context.Context, cfg config.Config, message string, logFn func(string)) {
	log := func(msg string) {
		if logFn != nil {
			logFn(msg)
		}
	}

	rawMsg := strings.TrimRight(message, "\r\n")
	if strings.TrimSpace(rawMsg) == "" {
		log("无推送摘要内容，跳过消息推送")
		return
	}

	s.sendTelegram(ctx, cfg, rawMsg, log)
	s.sendPushPlus(ctx, cfg, rawMsg, log)
	s.sendServerChan(ctx, cfg, rawMsg, log)
	s.sendPushDeer(ctx, cfg, rawMsg, log)
	s.sendWeCom(ctx, cfg, rawMsg, log)
	s.sendSynology(ctx, cfg, rawMsg, log)
}

func (s *Sender) sendTelegram(ctx context.Context, cfg config.Config, rawMsg string, log func(string)) {
	if cfg.TelegramBotToken == "" {
		log("未配置TG推送")
		return
	}
	host := normalizeProxyBase(cfg.ProxyTG)
	if host == "" {
		host = s.TelegramDefault
		if host == "" {
			host = "api.telegram.org"
		}
	}
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", s.baseURL(host), cfg.TelegramBotToken)
	payload, _ := json.Marshal(map[string]string{
		"chat_id": cfg.TelegramBotUserID,
		"text":    rawMsg,
	})
	var res struct {
		OK bool `json:"ok"`
	}
	err := s.postJSON(ctx, endpoint, payload, &res)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		if strings.Contains(err.Error(), "Client.Timeout") || strings.Contains(err.Error(), "context deadline exceeded") {
			log("TG_api请求超时,请检查网络是否能够访问TG")
		} else {
			log("TG推送失败，请检查TG机器人token和ID是否正确")
		}
		return
	}
	if res.OK {
		log("TG推送成功")
	} else {
		log("TG推送失败，请检查TG机器人token和ID是否正确")
	}
}

func (s *Sender) sendPushPlus(ctx context.Context, cfg config.Config, rawMsg string, log func(string)) {
	if cfg.PushPlusToken == "" {
		log("未配置PushPlus推送")
		return
	}
	endpoint := s.PushPlusURL
	if endpoint == "" {
		endpoint = "http://www.pushplus.plus/send"
	}
	ppHTML := strings.ReplaceAll(html.EscapeString(rawMsg), "\n", "<br>")
	form := url.Values{
		"token":    {cfg.PushPlusToken},
		"title":    {"cf优选ip推送"},
		"content":  {ppHTML},
		"template": {"html"},
	}
	var res struct {
		Code int `json:"code"`
	}
	err := s.postForm(ctx, endpoint, form, &res)
	if err != nil {
		if strings.Contains(err.Error(), "deadline exceeded") || strings.Contains(err.Error(), "Timeout") {
			log("PushPlus请求超时，请检查网络是否正常")
		} else {
			log("PushPlus推送失败，请检查PushPlusToken是否填写正确")
		}
		return
	}
	if res.Code == 200 {
		log("PushPlus推送成功")
	} else {
		log("PushPlus推送失败，请检查PushPlusToken是否填写正确")
	}
}

func (s *Sender) sendServerChan(ctx context.Context, cfg config.Config, rawMsg string, log func(string)) {
	if cfg.ServerSendKey == "" {
		log("未配置Server酱推送")
		return
	}
	base := s.ServerChanBase
	if base == "" {
		base = "https://sctapi.ftqq.com"
	}
	endpoint := fmt.Sprintf("%s/%s.send", strings.TrimRight(base, "/"), cfg.ServerSendKey)
	form := url.Values{
		"title": {"cf优选ip推送"},
		"desp":  {rawMsg},
	}
	var res struct {
		Code *int `json:"code"`
	}
	err := s.postForm(ctx, endpoint, form, &res)
	if err != nil {
		if strings.Contains(err.Error(), "deadline exceeded") || strings.Contains(err.Error(), "Timeout") {
			log("Server酱请求超时,请检查网络是否可用")
		} else {
			log("Server酱推送失败，请检查Server酱SendKey是否填写正确")
		}
		return
	}
	if res.Code != nil && *res.Code == 0 {
		log("Server酱推送成功")
	} else {
		log("Server酱推送失败，请检查Server酱SendKey是否填写正确")
	}
}

func (s *Sender) sendPushDeer(ctx context.Context, cfg config.Config, rawMsg string, log func(string)) {
	if cfg.PushDeerPushKey == "" {
		log("未配置PushDeer推送")
		return
	}
	endpoint := s.PushDeerURL
	if endpoint == "" {
		endpoint = "https://api2.pushdeer.com/message/push"
	}
	form := url.Values{
		"pushkey": {cfg.PushDeerPushKey},
		"text":    {"cf优选ip推送"},
		"desp":    {rawMsg},
		"type":    {"text"},
	}
	var res struct {
		Code *int `json:"code"`
	}
	err := s.postForm(ctx, endpoint, form, &res)
	if err != nil {
		if strings.Contains(err.Error(), "deadline exceeded") || strings.Contains(err.Error(), "Timeout") {
			log("PushDeer_api请求超时,请检查网络是否正常")
		} else {
			log("PushDeer推送失败，请检查PushDeerPushKey是否填写正确")
		}
		return
	}
	if res.Code != nil && *res.Code == 0 {
		log("PushDeer推送成功")
	} else {
		log("PushDeer推送失败，请检查PushDeerPushKey是否填写正确")
	}
}

func (s *Sender) sendWeCom(ctx context.Context, cfg config.Config, rawMsg string, log func(string)) {
	if cfg.CORPID == "" {
		log("未配置企业微信推送")
		return
	}
	host := normalizeProxyBase(cfg.ProxyWX)
	if host == "" {
		host = s.WeComDefault
		if host == "" {
			host = "qyapi.weixin.qq.com"
		}
	}
	base := s.baseURL(host)
	tokURL := fmt.Sprintf("%s/cgi-bin/gettoken?corpid=%s&corpsecret=%s",
		base, url.QueryEscape(cfg.CORPID), url.QueryEscape(cfg.SECRET))

	var tokResp struct {
		ErrCode     *int   `json:"errcode"`
		AccessToken string `json:"access_token"`
	}
	if err := s.getJSON(ctx, tokURL, &tokResp); err != nil {
		if strings.Contains(err.Error(), "deadline exceeded") || strings.Contains(err.Error(), "Timeout") {
			log("企业微信_api请求超时,请检查网络是否正常")
		} else {
			log("获取access_token失败，请检查CORPID和SECRET是否填写正确")
		}
		return
	}
	if tokResp.ErrCode == nil || *tokResp.ErrCode != 0 || tokResp.AccessToken == "" {
		log("获取access_token失败，请检查CORPID和SECRET是否填写正确")
		return
	}
	log("获取access_token成功")

	toUser := strings.TrimSpace(cfg.USERID)
	if toUser == "" {
		toUser = "@all"
	}
	payload, _ := json.Marshal(map[string]any{
		"touser":  toUser,
		"msgtype": "text",
		"agentid": cfg.AGENTID,
		"text":    map[string]string{"content": rawMsg},
	})
	sendURL := fmt.Sprintf("%s/cgi-bin/message/send?access_token=%s", base, url.QueryEscape(tokResp.AccessToken))
	var sendResp struct {
		ErrCode *int `json:"errcode"`
	}
	if err := s.postJSON(ctx, sendURL, payload, &sendResp); err != nil {
		if strings.Contains(err.Error(), "deadline exceeded") || strings.Contains(err.Error(), "Timeout") {
			log("企业微信_api请求超时,请检查网络是否正常")
		} else {
			log("企业微信推送失败，请检查AGENTID和USERID是否填写正确")
		}
		return
	}
	if sendResp.ErrCode != nil && *sendResp.ErrCode == 0 {
		log("企业微信推送成功")
	} else {
		log("企业微信推送失败，请检查AGENTID和USERID是否填写正确")
	}
}

func (s *Sender) sendSynology(ctx context.Context, cfg config.Config, rawMsg string, log func(string)) {
	if cfg.SynologyChatURL == "" {
		log("未配置Synology Chat推送")
		return
	}
	payloadBytes, _ := json.Marshal(map[string]string{"text": rawMsg})
	form := url.Values{
		"payload": {string(payloadBytes)},
	}
	var res struct {
		Success bool `json:"success"`
	}
	err := s.postForm(ctx, cfg.SynologyChatURL, form, &res)
	if err != nil {
		if strings.Contains(err.Error(), "deadline exceeded") || strings.Contains(err.Error(), "Timeout") {
			log("Synology_Chat请求超时,请检查网络是否正常")
		} else {
			log("Synology_Chat推送失败，请检查Synology_Chat_URL是否填写正确")
		}
		return
	}
	if res.Success {
		log("Synology_Chat推送成功")
	} else {
		log("Synology_Chat推送失败，请检查Synology_Chat_URL是否填写正确")
	}
}

func (s *Sender) getJSON(ctx context.Context, endpoint string, out any) error {
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	return s.doDecode(req, out)
}

func (s *Sender) postJSON(ctx context.Context, endpoint string, body []byte, out any) error {
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	return s.doDecode(req, out)
}

func (s *Sender) postForm(ctx context.Context, endpoint string, form url.Values, out any) error {
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return s.doDecode(req, out)
}

func (s *Sender) doDecode(req *http.Request, out any) error {
	req.Header.Set("User-Agent", "CloudFastDDNS")
	resp, err := s.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}
