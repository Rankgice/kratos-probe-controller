// Package alert 告警通知模块 - Webhook 通知器
package alert

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// WebhookNotifier Webhook 通知器
type WebhookNotifier struct {
	client *http.Client
	log    *log.Helper
}

// NewWebhookNotifier 创建 Webhook 通知器
func NewWebhookNotifier(logger log.Logger) *WebhookNotifier {
	return &WebhookNotifier{
		client: &http.Client{Timeout: 10 * time.Second},
		log:    log.NewHelper(logger),
	}
}

func (w *WebhookNotifier) Name() string {
	return "webhook"
}

func (w *WebhookNotifier) Notify(event AlertEvent) error {
	// 从告警规则配置中解析 Webhook 配置
	var config WebhookRuleConfig
	if err := json.Unmarshal([]byte(event.ChannelConfig), &config); err != nil {
		return fmt.Errorf("parse webhook config failed: %w", err)
	}

	if config.URL == "" {
		w.log.Warn("Webhook URL is empty, skip")
		return nil
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event failed: %w", err)
	}

	signature := w.sign(body, config.Secret)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", config.URL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "kratos-probe-controller/1.0")
	req.Header.Set("X-Signature", "sha256="+signature)
	req.Header.Set("X-Timestamp", time.Now().UTC().Format(time.RFC3339))
	req.Header.Set("X-Event-ID", event.EventID)
	req.Header.Set("X-Event-Type", event.EventType)

	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("send request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}

	w.log.Infof("Webhook sent to %s, status: %d", config.URL, resp.StatusCode)
	return nil
}

// sign 对请求体签名
func (w *WebhookNotifier) sign(body []byte, secret string) string {
	if secret == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}
