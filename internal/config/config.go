package config

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the root configuration structure for agent-notify.
type Config struct {
	Version      int            `yaml:"version"`                 // 配置版本号
	Agent        AgentConfig    `yaml:"agent"`                   // Agent 安装配置
	Notify       NotifyConfig   `yaml:"notify"`                  // 通知配置
	Behavior     BehaviorConfig `yaml:"behavior"`                // 行为配置
	StarPrompted bool           `yaml:"star_prompted,omitempty"` // 是否已展示过一次性 GitHub star 引导
}

// AgentConfig holds configuration for supported agents.
type AgentConfig struct {
	ClaudeCode  AgentTargetConfig `yaml:"claude_code"` // Claude Code 配置
	Codex       AgentTargetConfig `yaml:"codex"`       // Codex 配置
	ZCode       AgentTargetConfig `yaml:"zcode"`       // ZCode 配置
	Grok        AgentTargetConfig `yaml:"grok"`        // Grok 配置
	Droid       AgentTargetConfig `yaml:"droid"`       // Droid 配置
	OpenCode    AgentTargetConfig `yaml:"opencode"`    // OpenCode 配置
	OMP         AgentTargetConfig `yaml:"omp"`         // OMP (oh-my-pi) 配置
	DSH         AgentTargetConfig `yaml:"dsh"`         // DeepSeek Harness 配置
	Antigravity AgentTargetConfig `yaml:"antigravity"` // Antigravity 配置
}

// AgentTargetConfig holds configuration for a specific agent.
type AgentTargetConfig struct {
	Enabled      bool   `yaml:"enabled"`       // 是否启用该 Agent 的通知
	InstallScope string `yaml:"install_scope"` // 安装范围: user 或 project
	// InstalledPaths 是实际写入过 hook 的配置文件绝对路径。
	// install_scope 只记 "user"/"project",而 project scope 解析成的相对路径
	// (.claude/settings.json)依赖当时的工作目录——换个目录执行 clean 就再也
	// 找不到它。记下绝对路径才能可靠地清理,也支持在多个项目里分别安装。
	InstalledPaths []string `yaml:"installed_paths,omitempty"`
}

// RecordInstalledPath 把 path 的绝对形式并入 paths(已存在则不重复追加)。
func RecordInstalledPath(paths []string, path string) []string {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	if slices.Contains(paths, abs) {
		return paths
	}
	return append(paths, abs)
}

// NotifyConfig holds notification configuration for all agents.
type NotifyConfig struct {
	ClaudeCode  AgentNotifyConfig `yaml:"claude_code"` // Claude Code 通知配置
	Codex       AgentNotifyConfig `yaml:"codex"`       // Codex 通知配置
	ZCode       AgentNotifyConfig `yaml:"zcode"`       // ZCode 通知配置
	Grok        AgentNotifyConfig `yaml:"grok"`        // Grok 通知配置
	Droid       AgentNotifyConfig `yaml:"droid"`       // Droid 通知配置
	OpenCode    AgentNotifyConfig `yaml:"opencode"`    // OpenCode 通知配置
	OMP         AgentNotifyConfig `yaml:"omp"`         // OMP (oh-my-pi) 通知配置
	DSH         AgentNotifyConfig `yaml:"dsh"`         // DeepSeek Harness 通知配置
	Antigravity AgentNotifyConfig `yaml:"antigravity"` // Antigravity 通知配置
}

// All 按固定顺序返回全部 agent 的通知配置，供只读遍历使用。
//
// 新增 agent 时唯一需要同步的枚举点：调用方（如 freeze 解析「已配置的远程渠道」）
// 各自手写 agent 列表时漏掉新 agent 是个已经发生过的 bug —— Droid 接入后
// enabledRemoteFreezeChannels 仍只遍历前四个，导致只配 Droid 的用户完全冻结不了。
// TestNotifyConfigAllCoversEveryAgent 会在字段数与此处不一致时失败。
func (n NotifyConfig) All() []AgentNotifyConfig {
	return []AgentNotifyConfig{n.ClaudeCode, n.Codex, n.ZCode, n.Grok, n.Droid, n.OpenCode, n.OMP, n.DSH, n.Antigravity}
}

// AgentNotifyConfig holds notification configuration for a single agent.
type AgentNotifyConfig struct {
	Events   []string       `yaml:"events,omitempty"` // 通知事件列表，如: permission_required, input_required, run_completed, run_failed
	Channels ChannelsConfig `yaml:"channels"`         // 通知渠道配置
}

// ChannelsConfig holds configuration for notification channels.
type ChannelsConfig struct {
	Feishu     ChannelConfig           `yaml:"feishu"`             // 飞书通知配置
	System     SystemChannelConfig     `yaml:"system"`             // 系统通知配置
	Wechat     WechatChannelConfig     `yaml:"wechat"`             // 微信个人/网关 Webhook 通知配置
	WechatWork WechatWorkChannelConfig `yaml:"wechat_work"`        // 企业微信通知配置
	DingTalk   DingTalkChannelConfig   `yaml:"dingtalk"`           // 钉钉通知配置
	Bark       BarkChannelConfig       `yaml:"bark"`               // Bark 通知配置
	Ntfy       NtfyChannelConfig       `yaml:"ntfy"`               // Ntfy 通知配置
	Slack      SlackChannelConfig      `yaml:"slack"`              // Slack 通知配置
	WxPusher   WxPusherChannelConfig   `yaml:"wxpusher,omitempty"` // WxPusher 个人推送
}

// WxPusherChannelConfig 配置单个收件人的极简推送令牌。
type WxPusherChannelConfig struct {
	Enabled bool   `yaml:"enabled"`
	SPT     string `yaml:"spt,omitempty"`
}

// ChannelConfig holds configuration for a single notification channel.
type ChannelConfig struct {
	Enabled bool `yaml:"enabled"` // 是否启用该通知渠道
}

const (
	FocusPrecisionApp    = "app"
	FocusPrecisionWindow = "window"
)

// SystemChannelConfig holds configuration for OS-native system notifications.
type SystemChannelConfig struct {
	Enabled      bool `yaml:"enabled"`               // 是否启用系统通知渠道
	ClickToFocus bool `yaml:"click_to_focus"`        // 点击通知是否激活宿主应用；识别不到 BundleID 时自动降级
	FocusDebug   bool `yaml:"focus_debug,omitempty"` // 点击聚焦探针日志开关；env AGENT_NOTIFY_FOCUS_DEBUG 可覆盖
}

// FocusPrecisionFromEnv reads AGENT_NOTIFY_FOCUS_PRECISION fresh on each call.
// "window" (case-insensitive, trimmed) -> window; anything else / unset -> app.
func FocusPrecisionFromEnv() string {
	if strings.ToLower(strings.TrimSpace(os.Getenv("AGENT_NOTIFY_FOCUS_PRECISION"))) == FocusPrecisionWindow {
		return FocusPrecisionWindow
	}
	return FocusPrecisionApp
}

// EffectiveFocusDebug returns whether to enable focus debug logging. Environment variable
// AGENT_NOTIFY_FOCUS_DEBUG set to 1/true/yes (case-insensitive) forces it on, overriding config.
func (c SystemChannelConfig) EffectiveFocusDebug() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("AGENT_NOTIFY_FOCUS_DEBUG"))) {
	case "1", "true", "yes":
		return true
	}
	return c.FocusDebug
}

// WechatChannelConfig holds configuration for personal WeChat / notify-gateway webhooks.
// Payload: {"msgType":"text","title":"...","content":"..."}.
type WechatChannelConfig struct {
	Enabled    bool   `yaml:"enabled"`     // 是否启用微信通知
	WebhookURL string `yaml:"webhook_url"` // 推送 API URL，如 https://host/api/notify/xxx
}

// WechatWorkChannelConfig holds configuration for WeChat Work (企业微信) webhook notifications.
type WechatWorkChannelConfig struct {
	Enabled    bool   `yaml:"enabled"`     // 是否启用企业微信通知
	WebhookURL string `yaml:"webhook_url"` // 群机器人 Webhook URL
}

// DingTalkChannelConfig holds configuration for DingTalk (钉钉) webhook notifications.
type DingTalkChannelConfig struct {
	Enabled    bool   `yaml:"enabled"`     // 是否启用钉钉通知
	WebhookURL string `yaml:"webhook_url"` // 群机器人 Webhook URL
}

// BarkChannelConfig holds configuration for Bark webhook notifications.
type BarkChannelConfig struct {
	Enabled    bool   `yaml:"enabled"`     // 是否启用 Bark 通知
	WebhookURL string `yaml:"webhook_url"` // Bark 推送 URL
}

// NtfyChannelConfig holds configuration for ntfy.sh topic notifications.
type NtfyChannelConfig struct {
	Enabled  bool   `yaml:"enabled"`   // 是否启用 Ntfy 通知
	TopicURL string `yaml:"topic_url"` // Ntfy topic URL, e.g. https://ntfy.sh/mytopic
}

// SlackChannelConfig holds configuration for Slack Incoming Webhook notifications.
type SlackChannelConfig struct {
	Enabled    bool   `yaml:"enabled"`     // 是否启用 Slack 通知
	WebhookURL string `yaml:"webhook_url"` // Slack Incoming Webhook URL
}

// BehaviorConfig holds behavior configuration.
type BehaviorConfig struct {
	DedupeSeconds      int    `yaml:"dedupe_seconds"`       // 去重时间窗口（秒）；同一会话、同一内容在此时间内不重复发送，超窗口再次触发则重提醒
	SendTimeoutSeconds int    `yaml:"send_timeout_seconds"` // 发送超时时间（秒）
	Locale             string `yaml:"locale"`               // 语言设置，如: zh-CN, en-US
}

// currentConfigVersion 是配置结构的当前版本号。
// 每次升版都要在 Load 里补一段对应迁移，见 migrateV1ToV2。
const currentConfigVersion = 2

func Default() Config {
	allEvents := []string{"permission_required", "input_required", "run_completed", "run_failed"}
	// Codex hooks 托管 SessionStart / PermissionRequest / Stop 三个事件。
	// session_start 仅用于点击聚焦的窗口捕获，不作为通知事件，故不出现在这里。
	codexEvents := []string{"permission_required", "run_completed"}
	// ZCode hooks 支持的事件：与 Claude Code 基本一致，但没有 input_required
	// （ZCode 没有 Notification 事件）。session_start 仅用于点击聚焦的窗口
	// 捕获，不作为通知事件，故不出现在这里。
	zcodeEvents := []string{"permission_required", "run_completed", "run_failed"}
	// Grok hooks 支持 SessionStart / Notification / Stop / StopFailure / PostToolUseFailure。
	// 无 PermissionRequest；授权等待通过 Notification 映射为 permission_required。
	// session_start 同样只用于聚焦捕获，不作为通知事件。
	grokEvents := []string{"permission_required", "input_required", "run_completed", "run_failed"}
	// Droid hooks 支持 SessionStart / Notification / Stop。
	// Notification 通过 notification_type 区分 permission_prompt / idle_prompt。
	// Droid 无失败事件，故不支持 run_failed。session_start 仅用于聚焦捕获。
	droidEvents := []string{"permission_required", "input_required", "run_completed"}
	// OpenCode 插件订阅 session.created / permission.asked / session.status /
	// session.idle / session.error。session_start 仅用于聚焦捕获。
	opencodeEvents := []string{"permission_required", "input_required", "run_completed", "run_failed"}
	// OMP Extension API: session_start / tool_approval_requested / 工具执行
	// tool_execution_start（ask → question_asked） / session_stop。ask 工具阻塞
	// 等用户回答 → input_required；运行成败由 session_stop 的 stop_reason 判定
	// （error → run_failed）。
	ompEvents := []string{"permission_required", "input_required", "run_completed", "run_failed"}
	// DSH 原生插件订阅 agent/created / approval/request / user-questions/request /
	// agent/turn-stopping / agent/error，是唯一能拿全四个通知事件的接入——
	// DSH 自带的 Claude Code bridge 只认 SessionStart / Stop，PermissionRequest
	// 与 Notification 会被静默丢弃。session_start 同样仅用于聚焦捕获。
	dshEvents := []string{"permission_required", "input_required", "run_completed", "run_failed"}
	// Antigravity hooks 订阅 SessionStart / PreToolUse(ask_question|ask_permission) / Stop。
	// ask_permission → permission_required，ask_question → input_required，
	// Stop 按 terminationReason / error 区分 run_completed / run_failed。
	// session_start 同样仅用于聚焦捕获，不作为通知事件。
	antigravityEvents := []string{"permission_required", "input_required", "run_completed", "run_failed"}

	// BREAKING (vs pre-Grok defaults): Claude Code is no longer enabled by default,
	// and System notification is no longer pre-enabled for any agent.
	//
	// Previously Default() set Agent.ClaudeCode.Enabled=true and
	// Notify.ClaudeCode/ZCode/Grok Channels.System.Enabled=true. That made
	// "view config" show unconfigured agents as ready after a single-agent setup,
	// and channel-menu init could enable webhooks on agents the user never chose.
	//
	// Channels and agents now start disabled. Enabling happens only when the user
	// runs the setup wizard or channel-menu init for agents that are already enabled.
	// Existing ~/.agent-notify/config.yaml files are unaffected (Load preserves values).
	// New installs must run `agent-notify` / the setup wizard once.
	disabledChannels := func() ChannelsConfig {
		return ChannelsConfig{
			System:     SystemChannelConfig{Enabled: false, ClickToFocus: true},
			Feishu:     ChannelConfig{Enabled: false},
			Wechat:     WechatChannelConfig{Enabled: false, WebhookURL: ""},
			WechatWork: WechatWorkChannelConfig{Enabled: false, WebhookURL: ""},
			DingTalk:   DingTalkChannelConfig{Enabled: false, WebhookURL: ""},
			Bark:       BarkChannelConfig{Enabled: false, WebhookURL: ""},
			Ntfy:       NtfyChannelConfig{Enabled: false, TopicURL: ""},
			Slack:      SlackChannelConfig{Enabled: false, WebhookURL: ""},
		}
	}

	return Config{
		Version: currentConfigVersion,
		Agent: AgentConfig{
			ClaudeCode: AgentTargetConfig{
				Enabled:      false,
				InstallScope: "user",
			},
			Codex: AgentTargetConfig{
				Enabled:      false,
				InstallScope: "user",
			},
			ZCode: AgentTargetConfig{
				Enabled:      false,
				InstallScope: "user",
			},
			Grok: AgentTargetConfig{
				Enabled:      false,
				InstallScope: "user",
			},
			Droid: AgentTargetConfig{
				Enabled:      false,
				InstallScope: "user",
			},
			OpenCode: AgentTargetConfig{
				Enabled:      false,
				InstallScope: "user",
			},
			OMP: AgentTargetConfig{
				Enabled:      false,
				InstallScope: "user",
			},
			DSH: AgentTargetConfig{
				Enabled:      false,
				InstallScope: "user",
			},
			Antigravity: AgentTargetConfig{
				Enabled:      false,
				InstallScope: "user",
			},
		},
		Notify: NotifyConfig{
			ClaudeCode: AgentNotifyConfig{
				Events:   append([]string(nil), allEvents...),
				Channels: disabledChannels(),
			},
			Codex: AgentNotifyConfig{
				Events:   append([]string(nil), codexEvents...),
				Channels: disabledChannels(),
			},
			ZCode: AgentNotifyConfig{
				Events:   append([]string(nil), zcodeEvents...),
				Channels: disabledChannels(),
			},
			Grok: AgentNotifyConfig{
				Events:   append([]string(nil), grokEvents...),
				Channels: disabledChannels(),
			},
			Droid: AgentNotifyConfig{
				Events:   append([]string(nil), droidEvents...),
				Channels: disabledChannels(),
			},
			OpenCode: AgentNotifyConfig{
				Events:   append([]string(nil), opencodeEvents...),
				Channels: disabledChannels(),
			},
			OMP: AgentNotifyConfig{
				Events:   append([]string(nil), ompEvents...),
				Channels: disabledChannels(),
			},
			DSH: AgentNotifyConfig{
				Events:   append([]string(nil), dshEvents...),
				Channels: disabledChannels(),
			},
			Antigravity: AgentNotifyConfig{
				Events:   append([]string(nil), antigravityEvents...),
				Channels: disabledChannels(),
			},
		},
		Behavior: BehaviorConfig{
			DedupeSeconds:      10,
			SendTimeoutSeconds: 5,
			Locale:             "zh-CN",
		},
	}
}

func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".agent-notify", "config.yaml"), nil
}

func StatePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".agent-notify", "state.json"), nil
}

func LogPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".agent-notify", "agent-notify.log"), nil
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Config{}, err
	}

	// 先单独把版本号读出来：下面要把 YAML 解析进 Default()，而 Default() 自带
	// 当前版本号，解析完就分不清原文件本来是哪个版本了。
	var meta struct {
		Version int `yaml:"version"`
	}
	if err := yaml.Unmarshal(data, &meta); err != nil {
		return Config{}, err
	}

	// 解析进 Default() 而非零值结构体：YAML 里没写的字段直接保留默认值。
	// 早先是解析进零值再手工补一串字段，补漏一个就意味着该字段的默认值在
	// Load 与 Default 之间相反——click_to_focus 正是这么丢的（默认 true，
	// 零值 false），新增 agent 时尤其容易漏。
	cfg := Default()
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	if meta.Version < currentConfigVersion {
		migrateV1ToV2(&cfg)
		cfg.Version = currentConfigVersion
	}

	// Channel-only setup (e.g. menu → 微信) enables webhooks without writing events.
	// Empty events mean dispatch never sends; backfill defaults when any channel is on.
	def := Default()
	cfg.Notify.ClaudeCode.Events = ensureEvents(cfg.Notify.ClaudeCode, def.Notify.ClaudeCode.Events)
	cfg.Notify.Codex.Events = ensureEvents(cfg.Notify.Codex, def.Notify.Codex.Events)
	cfg.Notify.ZCode.Events = ensureEvents(cfg.Notify.ZCode, def.Notify.ZCode.Events)
	cfg.Notify.Grok.Events = ensureEvents(cfg.Notify.Grok, def.Notify.Grok.Events)
	cfg.Notify.Droid.Events = ensureEvents(cfg.Notify.Droid, def.Notify.Droid.Events)
	cfg.Notify.OpenCode.Events = ensureEvents(cfg.Notify.OpenCode, def.Notify.OpenCode.Events)
	cfg.Notify.OMP.Events = ensureEvents(cfg.Notify.OMP, def.Notify.OMP.Events)
	cfg.Notify.DSH.Events = ensureEvents(cfg.Notify.DSH, def.Notify.DSH.Events)
	cfg.Notify.Antigravity.Events = ensureEvents(cfg.Notify.Antigravity, def.Notify.Antigravity.Events)

	return cfg, nil
}

// migrateV1ToV2 把 v1 配置里被错误固化的 click_to_focus: false 翻回 true。
//
// v1 的 Load 把 YAML 解析进零值结构体，于是 YAML 里没写 click_to_focus 的 agent
// 段拿到 Go 零值 false，而 Default() 给的是 true。任何在某个 agent 支持上线之前
// 就已存在的配置，都会在向导下次保存时把这个 false 固化到磁盘——OpenCode 用户
// 因此普遍点不动通知。
//
// 代价是明知的：真的手动关过该开关的人会被重新打开一次。v1 的 bool 存不下
// 「没写」与「写了 false」的差别，只能二选一，这里选让绝大多数人可用。
func migrateV1ToV2(cfg *Config) {
	for _, system := range []*SystemChannelConfig{
		&cfg.Notify.ClaudeCode.Channels.System,
		&cfg.Notify.Codex.Channels.System,
		&cfg.Notify.ZCode.Channels.System,
		&cfg.Notify.Grok.Channels.System,
		&cfg.Notify.Droid.Channels.System,
		&cfg.Notify.OpenCode.Channels.System,
	} {
		system.ClickToFocus = true
	}
}

// ensureEvents keeps existing events. When channels are enabled but events were never
// persisted (common after channel-menu-only setup), fill agent-specific defaults.
func ensureEvents(notifyCfg AgentNotifyConfig, defaults []string) []string {
	if len(notifyCfg.Events) > 0 {
		return notifyCfg.Events
	}
	if !anyChannelEnabled(notifyCfg.Channels) {
		return notifyCfg.Events
	}
	return append([]string(nil), defaults...)
}

func anyChannelEnabled(c ChannelsConfig) bool {
	return c.System.Enabled ||
		c.Feishu.Enabled ||
		c.Wechat.Enabled ||
		c.WechatWork.Enabled ||
		c.DingTalk.Enabled ||
		c.Bark.Enabled ||
		c.Ntfy.Enabled ||
		c.Slack.Enabled ||
		c.WxPusher.Enabled
}

func Save(path string, cfg Config) error {
	// Config holds webhook URLs and other secrets — keep the directory and file
	// owner-only (issue #20).
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	// WriteFile's permission bits only apply on create. Chmod after write so an
	// existing 0644 config is tightened on the next Save.
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}
