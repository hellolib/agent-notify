package agenthooks

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/hellolib/agent-notify/internal/config"
	"github.com/hellolib/agent-notify/internal/notify"
	"github.com/hellolib/agent-notify/internal/state"
)

func TestApplyFocusCacheRoutesByPlatform(t *testing.T) {
	cases := []struct {
		goos        string
		wantWindow  string
		wantCapture string
	}{
		{"linux", "123", ""},
		{"darwin", "", "123"},
		{"windows", "", "123"},
		{"freebsd", "", ""},
	}
	for _, c := range cases {
		msg := notify.Message{}
		applyFocusCache(&msg, c.goos, "123")
		if msg.FocusWindowID != c.wantWindow || msg.FocusCapture != c.wantCapture {
			t.Fatalf("%s: got FocusWindowID=%q FocusCapture=%q, want %q/%q",
				c.goos, msg.FocusWindowID, msg.FocusCapture, c.wantWindow, c.wantCapture)
		}
	}
}

func TestBuildSendersUsesClaudeCodeConfigByDefault(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.ClaudeCode.Channels.System.Enabled = true
	cfg.Notify.ClaudeCode.Channels.Feishu.Enabled = true
	cfg.Notify.ClaudeCode.Events = []string{"run_completed"}
	cfg.Notify.Codex.Channels.System.Enabled = false
	cfg.Notify.Codex.Channels.Feishu.Enabled = false

	senders := buildSenders(cfg, notify.Message{Event: "run_completed"})

	if len(senders) != 2 {
		t.Fatalf("len(senders) = %d, want 2", len(senders))
	}
	if senders[0].Name() != "system" {
		t.Fatalf("senders[0] = %q, want system", senders[0].Name())
	}
	if senders[1].Name() != "feishu" {
		t.Fatalf("senders[1] = %q, want feishu", senders[1].Name())
	}
}

func TestBuildSendersUsesCodexConfigForCodexMessages(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.ClaudeCode.Channels.System.Enabled = true
	cfg.Notify.ClaudeCode.Channels.Feishu.Enabled = true
	cfg.Notify.ClaudeCode.Events = []string{"run_completed"}
	cfg.Notify.Codex.Channels.System.Enabled = true
	cfg.Notify.Codex.Channels.Feishu.Enabled = false
	cfg.Notify.Codex.Events = []string{"run_completed"}

	senders := buildSenders(cfg, notify.Message{Agent: "codex", Event: "run_completed"})

	if len(senders) != 1 {
		t.Fatalf("len(senders) = %d, want 1", len(senders))
	}
	if senders[0].Name() != "system" {
		t.Fatalf("senders[0] = %q, want system", senders[0].Name())
	}
}

func TestBuildSendersFiltersCodexEventsNotSelected(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.Codex.Channels.System.Enabled = true
	cfg.Notify.Codex.Channels.Feishu.Enabled = true
	// 用户只订阅了 permission_required，run_completed 不应触发任何 sender
	cfg.Notify.Codex.Events = []string{"permission_required"}

	senders := buildSenders(cfg, notify.Message{Agent: "codex", Event: "run_completed"})

	if len(senders) != 0 {
		t.Fatalf("len(senders) = %d, want 0 (event not subscribed)", len(senders))
	}
}

func TestBuildSendersSendsSubscribedCodexEvent(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.Codex.Channels.System.Enabled = true
	cfg.Notify.Codex.Channels.Feishu.Enabled = true
	cfg.Notify.Codex.Events = []string{"permission_required", "run_completed"}

	senders := buildSenders(cfg, notify.Message{Agent: "codex", Event: "permission_required"})

	if len(senders) != 2 {
		t.Fatalf("len(senders) = %d, want 2", len(senders))
	}
}

func TestBuildSendersUsesGrokConfigForGrokMessages(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.ClaudeCode.Channels.System.Enabled = true
	cfg.Notify.ClaudeCode.Events = []string{"run_completed"}
	cfg.Notify.Grok.Channels.System.Enabled = true
	cfg.Notify.Grok.Channels.Feishu.Enabled = false
	cfg.Notify.Grok.Events = []string{"run_completed"}

	senders := buildSenders(cfg, notify.Message{Agent: "grok", Event: "run_completed"})

	if len(senders) != 1 {
		t.Fatalf("len(senders) = %d, want 1", len(senders))
	}
	if senders[0].Name() != "system" {
		t.Fatalf("senders[0] = %q, want system", senders[0].Name())
	}
}

func TestBuildSendersUsesDroidConfigForDroidMessages(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.ClaudeCode.Channels.System.Enabled = true
	cfg.Notify.ClaudeCode.Events = []string{"run_completed"}
	cfg.Notify.Droid.Channels.System.Enabled = true
	cfg.Notify.Droid.Channels.Feishu.Enabled = false
	cfg.Notify.Droid.Events = []string{"run_completed"}

	senders := buildSenders(cfg, notify.Message{Agent: "droid", Event: "run_completed"})

	if len(senders) != 1 {
		t.Fatalf("len(senders) = %d, want 1", len(senders))
	}
	if senders[0].Name() != "system" {
		t.Fatalf("senders[0] = %q, want system", senders[0].Name())
	}
}

// TestBuildSendersDroidEventNotEnabled verifies that a Droid message is
// dropped when its event is not in the enabled list, and that another agent's
// enabled event does not leak into Droid dispatch.
func TestBuildSendersDroidEventNotEnabled(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.Droid.Channels.System.Enabled = true
	cfg.Notify.Droid.Events = []string{"permission_required"}

	senders := buildSenders(cfg, notify.Message{Agent: "droid", Event: "run_completed"})

	if len(senders) != 0 {
		t.Fatalf("len(senders) = %d, want 0 for disabled event", len(senders))
	}
}

func TestBuildSendersAddsBarkForCodex(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.Codex.Channels.Bark.Enabled = true
	cfg.Notify.Codex.Channels.Bark.WebhookURL = "https://api.day.app/key"
	cfg.Notify.Codex.Events = []string{"run_completed"}

	senders := buildSenders(cfg, notify.Message{Agent: "codex", Event: "run_completed"})

	if len(senders) != 1 {
		t.Fatalf("len(senders) = %d, want 1", len(senders))
	}
	if senders[0].Name() != "bark" {
		t.Fatalf("senders[0] = %q, want bark", senders[0].Name())
	}
}

func TestFilterFrozenSendersDropsFrozenChannels(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	logPath := filepath.Join(dir, "log.txt")
	now := time.Now()
	store := state.NewFreezeStore(state.FreezePath(statePath))
	if err := store.Set(now.Add(time.Hour), []string{"feishu"}, now); err != nil {
		t.Fatal(err)
	}

	cfg := config.Default()
	cfg.Notify.ClaudeCode.Channels.System.Enabled = true
	cfg.Notify.ClaudeCode.Channels.Feishu.Enabled = true
	cfg.Notify.ClaudeCode.Events = []string{"run_completed"}
	senders := buildSenders(cfg, notify.Message{Event: "run_completed"})
	if len(senders) != 2 {
		t.Fatalf("precondition: len(senders)=%d", len(senders))
	}

	filtered := filterFrozenSenders(statePath, logPath, "run_completed", senders, now)
	if len(filtered) != 1 || filtered[0].Name() != "system" {
		names := make([]string, len(filtered))
		for i, s := range filtered {
			names[i] = s.Name()
		}
		t.Fatalf("filtered=%v, want [system]", names)
	}
}

func TestFilterFrozenSendersInactivePassthrough(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	logPath := filepath.Join(dir, "log.txt")

	cfg := config.Default()
	cfg.Notify.ClaudeCode.Channels.System.Enabled = true
	cfg.Notify.ClaudeCode.Channels.Feishu.Enabled = true
	cfg.Notify.ClaudeCode.Events = []string{"run_completed"}
	senders := buildSenders(cfg, notify.Message{Event: "run_completed"})

	filtered := filterFrozenSenders(statePath, logPath, "run_completed", senders, time.Now())
	if len(filtered) != len(senders) {
		t.Fatalf("len(filtered)=%d, want %d", len(filtered), len(senders))
	}
}

// DSH 走的是原生插件，事件名与其它 agent 一样是归一化后的名字；
// 这里锁住 buildSenders 能把 dsh 路由到 cfg.Notify.DSH，而不是落到
// ClaudeCode 的默认分支——那会让 DSH 的通知被 Claude 的事件列表过滤掉。
func TestBuildSendersRoutesDSHToItsOwnConfig(t *testing.T) {
	cfg := config.Default()
	// Claude Code 关掉 run_completed，DSH 打开：只有路由正确才会有 sender。
	cfg.Notify.ClaudeCode.Events = []string{"permission_required"}
	cfg.Notify.DSH.Events = []string{"run_completed"}
	cfg.Notify.DSH.Channels.System.Enabled = true

	senders := buildSenders(cfg, notify.Message{Agent: "dsh", Event: "run_completed"})
	if len(senders) != 1 {
		t.Fatalf("buildSenders(dsh, run_completed) returned %d senders, want 1", len(senders))
	}
}

// 反向：DSH 未订阅的事件不应产生 sender。
func TestBuildSendersRespectsDSHEventFilter(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.DSH.Events = []string{"permission_required"}
	cfg.Notify.DSH.Channels.System.Enabled = true

	senders := buildSenders(cfg, notify.Message{Agent: "dsh", Event: "run_completed"})
	if len(senders) != 0 {
		t.Fatalf("buildSenders(dsh, run_completed) returned %d senders, want 0", len(senders))
	}
}

func TestBuildSendersRoutesAntigravityToItsOwnConfig(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.ClaudeCode.Events = []string{"permission_required"}
	cfg.Notify.Antigravity.Events = []string{"run_completed"}
	cfg.Notify.Antigravity.Channels.Feishu.Enabled = true

	senders := buildSenders(cfg, notify.Message{Agent: "antigravity", Event: "run_completed"})
	if len(senders) != 1 || senders[0].Name() != "feishu" {
		t.Fatalf("buildSenders(antigravity, run_completed) = %v, want [feishu]", senders)
	}
}

func TestBuildSendersRespectsAntigravityEventFilter(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.Antigravity.Events = []string{"permission_required"}
	cfg.Notify.Antigravity.Channels.Feishu.Enabled = true

	senders := buildSenders(cfg, notify.Message{Agent: "antigravity", Event: "run_completed"})
	if len(senders) != 0 {
		t.Fatalf("buildSenders(antigravity, run_completed) returned %d senders, want 0", len(senders))
	}
}

func TestWxPusherSubscription(t *testing.T) {
	cfg := config.Default()
	cfg.Notify.Codex.Events = []string{"run_failed"}
	msg := notify.Message{Agent: "codex", Event: "run_failed"}
	if len(buildSenders(cfg, msg)) != 0 {
		t.Fatal("enabled by default")
	}
	cfg.Notify.Codex.Channels.WxPusher = config.WxPusherChannelConfig{Enabled: true, SPT: "SPT_example"}
	senders := buildSenders(cfg, msg)
	if len(senders) != 1 || senders[0].Name() != "wxpusher" {
		t.Fatal("missing sender")
	}
	msg.Event = "run_completed"
	if len(buildSenders(cfg, msg)) != 0 {
		t.Fatal("event filter ignored")
	}
}
