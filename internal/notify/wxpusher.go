package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var wxPusherSPT = regexp.MustCompile(`^SPT_[A-Za-z0-9_-]+$`)

// ValidWxPusherSPT 只接受单个极简推送令牌，不接受完整推送 URL。
func ValidWxPusherSPT(spt string) bool { return wxPusherSPT.MatchString(spt) }

// WxPusherSender 通过极简推送 API 发送纯文本。
type WxPusherSender struct {
	spt          string
	explicitText bool
	client       *http.Client
}

// NewWxPusherSender 用于自动通知，仅发送已知的 Agent 和事件名称。
func NewWxPusherSender(spt string) *WxPusherSender {
	return &WxPusherSender{spt: spt, client: &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// NewWxPusherTextSender 仅供用户显式调用的 send 和 test 命令使用。
func NewWxPusherTextSender(spt string) *WxPusherSender {
	s := NewWxPusherSender(spt)
	s.explicitText = true
	return s
}

func (s *WxPusherSender) Name() string { return "wxpusher" }

func (s *WxPusherSender) content(m Message) string {
	if s.explicitText {
		return strings.TrimSpace(m.Title + "\n" + m.Body)
	}
	// FormatTitle 对未知值会原样返回，不能让外部事件携带任意文本。
	switch m.Agent {
	case "claude_code", "codex", "zcode", "grok", "droid", "opencode", "omp", "dsh", "antigravity":
	default:
		return ""
	}
	switch m.Event {
	case "permission_required", "input_required", "run_completed", "run_failed":
		return FormatTitle(m.Agent, m.Event)
	}
	return ""
}

type wxPusherResult struct {
	Code    int             `json:"code"`
	Success json.RawMessage `json:"success"`
}

func (r wxPusherResult) accepted() bool {
	return r.Code == 1000 && (r.Success == nil || string(r.Success) == "true")
}

func (s *WxPusherSender) Send(ctx context.Context, msg Message) error {
	if !ValidWxPusherSPT(s.spt) {
		return errors.New("wxpusher: invalid SPT")
	}
	content := s.content(msg)
	if content == "" {
		return errors.New("wxpusher: missing text or unsupported event")
	}
	payload, err := json.Marshal(map[string]any{"spt": s.spt, "content": content, "contentType": 1})
	if err != nil {
		return errors.New("wxpusher: cannot encode message")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://wxpusher.zjiecode.com/api/send/message/simple-push", bytes.NewReader(payload))
	if err != nil {
		return errors.New("wxpusher: cannot create request")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return errors.New("wxpusher: request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("wxpusher: HTTP %d", resp.StatusCode)
	}
	// 返回数据可能含令牌和收件信息，不输出响应原文。
	const maxBody = 64 << 10
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	var result struct {
		wxPusherResult
		Data []wxPusherResult `json:"data"`
	}
	if err != nil || len(raw) > maxBody || json.Unmarshal(raw, &result) != nil {
		return errors.New("wxpusher: invalid response")
	}
	if !result.accepted() || len(result.Data) != 1 || !result.Data[0].accepted() {
		return errors.New("wxpusher: notification not accepted")
	}
	return nil
}
