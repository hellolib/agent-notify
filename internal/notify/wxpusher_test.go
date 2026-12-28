package notify

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type wxPusherTransport func(*http.Request) (*http.Response, error)

func (f wxPusherTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestWxPusherSend(t *testing.T) {
	for _, tc := range []struct {
		name   string
		sender *WxPusherSender
		want   string
	}{
		{"hook", NewWxPusherSender("SPT_demo"), "Codex 等待授权"},
		{"explicit", NewWxPusherTextSender("SPT_demo"), "Title\nBody"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			tc.sender.client.Transport = wxPusherTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != "POST" || r.URL.String() != "https://wxpusher.zjiecode.com/api/send/message/simple-push" || r.Header.Get("Content-Type") != "application/json" {
					t.Fatal("unexpected request")
				}
				var payload map[string]any
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if len(payload) != 3 || payload["spt"] != "SPT_demo" || payload["content"] != tc.want || payload["contentType"] != float64(1) {
					t.Fatal("unexpected payload")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"code":1000,"success":true,"data":[{"code":1000}]}`))}, nil
			})
			msg := Message{Agent: "codex", Event: "permission_required", Workspace: "private", Title: "Title", Body: "Body", SessionID: "do-not-forward"}
			if err := tc.sender.Send(t.Context(), msg); err != nil || calls != 1 {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
		})
	}
}

func TestWxPusherRejectsUnsafeInput(t *testing.T) {
	for _, tc := range []struct{ spt, agent, event string }{
		{"", "codex", "run_failed"}, {"SPT_", "codex", "run_failed"}, {"SPT_one,SPT_two", "codex", "run_failed"},
		{"https://example.invalid/SPT_one", "codex", "run_failed"},
		{"SPT_one", "unknown", "run_failed"}, {"SPT_one", "codex", "manual"}, {"SPT_one", "codex", "session_start"},
	} {
		s := NewWxPusherSender(tc.spt)
		s.client.Transport = wxPusherTransport(func(*http.Request) (*http.Response, error) {
			t.Fatal("unexpected request")
			return nil, nil
		})
		if s.Send(t.Context(), Message{Agent: tc.agent, Event: tc.event, Body: "private"}) == nil {
			t.Fatal("accepted invalid input")
		}
	}
}

func TestWxPusherRejectsFailureWithoutRetry(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"transport", 0, ""}, {"redirect", 307, ""}, {"server", 503, "SPT_demo"}, {"invalid", 200, "SPT_demo"},
		{"oversized", 200, strings.Repeat(" ", 65537) + `{"code":1000,"data":[{"code":1000}]}`},
		{"rejected", 200, `{"code":1001,"msg":"SPT_demo","data":[{"code":1000}]}`},
		{"false", 200, `{"code":1000,"success":false,"data":[{"code":1000}]}`},
		{"missing", 200, `{"code":1000}`},
		{"multiple", 200, `{"code":1000,"data":[{"code":1000},{"code":1000}]}`},
		{"recipient", 200, `{"code":1000,"data":[{"code":1001,"spt":"SPT_demo"}]}`},
		{"recipient false", 200, `{"code":1000,"data":[{"code":1000,"success":false}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewWxPusherSender("SPT_demo")
			calls := 0
			s.client.Transport = wxPusherTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if tc.status == 0 {
					return nil, errors.New("SPT_demo")
				}
				return &http.Response{StatusCode: tc.status, Header: http.Header{"Location": {"https://example.invalid/"}}, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})
			err := s.Send(context.Background(), Message{Agent: "claude_code", Event: "run_failed"})
			if err == nil || calls != 1 || strings.Contains(err.Error(), "SPT_demo") {
				t.Fatalf("unexpected result, calls=%d", calls)
			}
		})
	}
}
