package setup

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hellolib/agent-notify/internal/common"
	"github.com/hellolib/agent-notify/internal/config"
	"github.com/hellolib/agent-notify/internal/i18n"
	"github.com/hellolib/agent-notify/internal/notify"
)

const (
	agentClaude      = "claude"
	agentCodex       = "codex"
	agentZcode       = "zcode"
	agentGrok        = "grok"
	agentDroid       = "droid"
	agentOpencode    = "opencode"
	agentOMP         = "omp"
	agentDSH         = "dsh"
	agentAntigravity = "antigravity"
	channelSystem    = "system"
	channelFeishu    = "feishu"
	channelWechat    = "wechat"
	channelWXWork    = "wechat-work"
	channelDingTalk  = "dingtalk"
	channelBark      = "bark"
	channelNtfy      = "ntfy"
	channelSlack     = "slack"
	channelWxPusher  = "wxpusher"
	installScopeUsr  = "user"
	installScopePrj  = "project"
)

func channelOptions() []PromptOption {
	return []PromptOption{
		{Label: i18n.T("channel.system"), Value: channelSystem},
		{Label: i18n.T("channel.feishu"), Value: channelFeishu},
		{Label: i18n.T("channel.wechat_personal"), Value: channelWechat},
		{Label: i18n.T("channel.wechat"), Value: channelWXWork},
		{Label: i18n.T("channel.dingtalk"), Value: channelDingTalk},
		{Label: i18n.T("channel.bark"), Value: channelBark},
		{Label: i18n.T("channel.ntfy"), Value: channelNtfy},
		{Label: i18n.T("channel.slack"), Value: channelSlack},
		{Label: i18n.T("channel.wxpusher"), Value: channelWxPusher},
	}
}

type channelSelection struct {
	System     bool
	Feishu     bool
	Wechat     bool
	WechatWork bool
	DingTalk   bool
	Bark       bool
	Ntfy       bool
	Slack      bool
	WxPusher   bool
}

func (c channelSelection) hasAny() bool {
	return c.System || c.Feishu || c.Wechat || c.WechatWork || c.DingTalk || c.Bark || c.Ntfy || c.Slack || c.WxPusher
}

type configureAgentRequest struct {
	ctx        context.Context
	prompter   Prompter
	output     OutputWriter
	cfg        config.Config
	agent      string
	channels   channelSelection
	events     []string
	binaryPath string
}

type configuredAgent struct {
	cfg          config.Config
	settingsPath string
}

func (s *Service) selectAgent(prompter Prompter, cfg config.Config) (string, error) {
	agentOptions, defaultAgent := s.agentOptions(cfg)
	if len(agentOptions) == 0 {
		return "", errors.New("Claude Code, Codex, ZCode, Grok, Droid, OpenCode, OMP, DeepSeek Harness or Antigravity not detected; please install one first")
	}
	if defaultAgent == "" {
		defaultAgent = agentOptions[0].Value
	}
	return prompter.Select(i18n.T("setup.select_agent"), agentOptions, defaultAgent)
}

func (s *Service) agentOptions(cfg config.Config) ([]PromptOption, string) {
	var options []PromptOption
	var defaultAgent string
	if s.claudeIntegration.DetectInstalled() {
		options = append(options, PromptOption{Label: "Claude Code", Value: agentClaude})
		if cfg.Agent.ClaudeCode.Enabled {
			defaultAgent = agentClaude
		}
	}
	if s.codexIntegration.DetectInstalled() {
		options = append(options, PromptOption{Label: "Codex", Value: agentCodex})
		if cfg.Agent.Codex.Enabled && defaultAgent == "" {
			defaultAgent = agentCodex
		}
	}
	if s.zcodeIntegration != nil && s.zcodeIntegration.DetectInstalled() {
		options = append(options, PromptOption{Label: "ZCode", Value: agentZcode})
		if cfg.Agent.ZCode.Enabled && defaultAgent == "" {
			defaultAgent = agentZcode
		}
	}
	if s.grokIntegration != nil && s.grokIntegration.DetectInstalled() {
		options = append(options, PromptOption{Label: "Grok", Value: agentGrok})
		if cfg.Agent.Grok.Enabled && defaultAgent == "" {
			defaultAgent = agentGrok
		}
	}
	if s.droidIntegration != nil && s.droidIntegration.DetectInstalled() {
		options = append(options, PromptOption{Label: "Droid", Value: agentDroid})
		if cfg.Agent.Droid.Enabled && defaultAgent == "" {
			defaultAgent = agentDroid
		}
	}
	if s.opencodeIntegration != nil && s.opencodeIntegration.DetectInstalled() {
		options = append(options, PromptOption{Label: "OpenCode", Value: agentOpencode})
		if cfg.Agent.OpenCode.Enabled && defaultAgent == "" {
			defaultAgent = agentOpencode
		}
	}
	if s.ompIntegration != nil && s.ompIntegration.DetectInstalled() {
		options = append(options, PromptOption{Label: "OMP (oh-my-pi)", Value: agentOMP})
		if cfg.Agent.OMP.Enabled && defaultAgent == "" {
			defaultAgent = agentOMP
		}
	}
	if s.dshIntegration != nil && s.dshIntegration.DetectInstalled() {
		options = append(options, PromptOption{Label: "DeepSeek Harness", Value: agentDSH})
		if cfg.Agent.DSH.Enabled && defaultAgent == "" {
			defaultAgent = agentDSH
		}
	}
	if s.antigravityIntegration != nil && s.antigravityIntegration.DetectInstalled() {
		options = append(options, PromptOption{Label: "Antigravity", Value: agentAntigravity})
		if cfg.Agent.Antigravity.Enabled && defaultAgent == "" {
			defaultAgent = agentAntigravity
		}
	}
	return options, defaultAgent
}

func promptChannelSelection(prompter Prompter, channels config.ChannelsConfig) (channelSelection, error) {
	choices, err := prompter.MultiSelect(i18n.T("setup.select_channels"), channelOptions(), currentChannelValues(channels))
	if err != nil {
		return channelSelection{}, err
	}
	return channelSelectionFromChoices(choices), nil
}

func currentChannelValues(channels config.ChannelsConfig) []string {
	opts := channelOptions()
	values := make([]string, 0, len(opts))
	if channels.System.Enabled {
		values = append(values, channelSystem)
	}
	if channels.Feishu.Enabled {
		values = append(values, channelFeishu)
	}
	if channels.Wechat.Enabled {
		values = append(values, channelWechat)
	}
	if channels.WechatWork.Enabled {
		values = append(values, channelWXWork)
	}
	if channels.DingTalk.Enabled {
		values = append(values, channelDingTalk)
	}
	if channels.Bark.Enabled {
		values = append(values, channelBark)
	}
	if channels.Ntfy.Enabled {
		values = append(values, channelNtfy)
	}
	if channels.Slack.Enabled {
		values = append(values, channelSlack)
	}
	if channels.WxPusher.Enabled {
		values = append(values, channelWxPusher)
	}
	return values
}

func channelSelectionFromChoices(choices []string) channelSelection {
	return channelSelection{
		System:     slices.Contains(choices, channelSystem),
		Feishu:     slices.Contains(choices, channelFeishu),
		Wechat:     slices.Contains(choices, channelWechat),
		WechatWork: slices.Contains(choices, channelWXWork),
		DingTalk:   slices.Contains(choices, channelDingTalk),
		Bark:       slices.Contains(choices, channelBark),
		Ntfy:       slices.Contains(choices, channelNtfy),
		Slack:      slices.Contains(choices, channelSlack),
		WxPusher:   slices.Contains(choices, channelWxPusher),
	}
}

func promptEvents(prompter Prompter, agent string, currentEvents []string) ([]string, error) {
	return prompter.MultiSelect(i18n.T("setup.select_events"), eventOptionsForAgent(agent), currentEvents)
}

func eventOptionsForAgent(agent string) []PromptOption {
	switch agent {
	case agentClaude:
		return claudeEventOptionsFn()
	case agentZcode:
		return zcodeEventOptionsFn()
	case agentGrok:
		return grokEventOptionsFn()
	case agentDroid:
		return droidEventOptionsFn()
	case agentOpencode:
		return opencodeEventOptionsFn()
	case agentOMP:
		return ompEventOptionsFn()
	case agentDSH:
		return dshEventOptionsFn()
	case agentAntigravity:
		return antigravityEventOptionsFn()
	default:
		return codexEventOptionsFn()
	}
}

func channelsForAgent(cfg config.Config, agent string) config.ChannelsConfig {
	switch agent {
	case agentClaude:
		return cfg.Notify.ClaudeCode.Channels
	case agentZcode:
		return cfg.Notify.ZCode.Channels
	case agentGrok:
		return cfg.Notify.Grok.Channels
	case agentDroid:
		return cfg.Notify.Droid.Channels
	case agentOpencode:
		return cfg.Notify.OpenCode.Channels
	case agentOMP:
		return cfg.Notify.OMP.Channels
	case agentDSH:
		return cfg.Notify.DSH.Channels
	case agentAntigravity:
		return cfg.Notify.Antigravity.Channels
	default:
		return cfg.Notify.Codex.Channels
	}
}

func eventsForAgent(cfg config.Config, agent string) []string {
	switch agent {
	case agentClaude:
		return cfg.Notify.ClaudeCode.Events
	case agentZcode:
		return cfg.Notify.ZCode.Events
	case agentGrok:
		return cfg.Notify.Grok.Events
	case agentDroid:
		return cfg.Notify.Droid.Events
	case agentOpencode:
		return cfg.Notify.OpenCode.Events
	case agentOMP:
		return cfg.Notify.OMP.Events
	case agentDSH:
		return cfg.Notify.DSH.Events
	case agentAntigravity:
		return cfg.Notify.Antigravity.Events
	default:
		return cfg.Notify.Codex.Events
	}
}

func (s *Service) configureAgent(req configureAgentRequest) (configuredAgent, error) {
	switch req.agent {
	case agentClaude:
		return s.configureClaude(req)
	case agentCodex:
		return s.configureCodex(req)
	case agentZcode:
		return s.configureZcode(req)
	case agentGrok:
		return s.configureGrok(req)
	case agentDroid:
		return s.configureDroid(req)
	case agentOpencode:
		return s.configureOpenCode(req)
	case agentOMP:
		return s.configureOMP(req)
	case agentDSH:
		return s.configureDSH(req)
	case agentAntigravity:
		return s.configureAntigravity(req)
	default:
		return configuredAgent{}, fmt.Errorf("unsupported agent: %s", req.agent)
	}
}

func (s *Service) configureClaude(req configureAgentRequest) (configuredAgent, error) {
	next := req.cfg
	next.Notify.ClaudeCode.Channels = applyChannelSelection(next.Notify.ClaudeCode.Channels, req.channels)
	next.Notify.ClaudeCode.Events = dedupeStrings(req.events)
	if err := s.prepareSelectedChannels(req.ctx, req.channels); err != nil {
		return configuredAgent{}, err
	}
	channels, err := promptWebhookURLs(req.prompter, next.Notify.ClaudeCode.Channels, req.channels)
	if err != nil {
		return configuredAgent{}, err
	}
	next.Notify.ClaudeCode.Channels = channels

	agentScope := normalizedInstallScope(next.Agent.ClaudeCode.InstallScope)
	settingsPath, err := s.claudeIntegration.SettingsPath(agentScope)
	if err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.claude_hooks_err"), err)
	}
	resolvedBinary := common.ResolveBinaryPath(req.binaryPath)
	if err := s.claudeIntegration.Install(settingsPath, resolvedBinary); err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.claude_install_err"), err)
	}
	req.output.Writef(i18n.T("setup.claude_hooks_done"), settingsPath)
	next.Agent.ClaudeCode.InstallScope = agentScope
	next.Agent.ClaudeCode.InstalledPaths = config.RecordInstalledPath(
		next.Agent.ClaudeCode.InstalledPaths, settingsPath)
	next.Agent.ClaudeCode.Enabled = true
	return configuredAgent{cfg: next, settingsPath: settingsPath}, nil
}

func (s *Service) configureCodex(req configureAgentRequest) (configuredAgent, error) {
	next := req.cfg
	next.Notify.Codex.Channels = applyChannelSelection(next.Notify.Codex.Channels, req.channels)
	next.Notify.Codex.Events = dedupeStrings(req.events)
	if err := s.prepareSelectedChannels(req.ctx, req.channels); err != nil {
		return configuredAgent{}, err
	}
	channels, err := promptWebhookURLs(req.prompter, next.Notify.Codex.Channels, req.channels)
	if err != nil {
		return configuredAgent{}, err
	}
	next.Notify.Codex.Channels = channels

	agentScope := normalizedInstallScope(next.Agent.Codex.InstallScope)
	settingsPath, err := s.codexIntegration.SettingsPath(agentScope)
	if err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.codex_hooks_err"), err)
	}
	resolvedBinary := common.ResolveBinaryPath(req.binaryPath)
	if err := s.codexIntegration.Install(settingsPath, resolvedBinary); err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.codex_install_err"), err)
	}
	req.output.Writef(i18n.T("setup.codex_hooks_done"), settingsPath)
	req.output.Writef(i18n.T("setup.codex_tip"))
	next.Agent.Codex.InstallScope = agentScope
	next.Agent.Codex.InstalledPaths = config.RecordInstalledPath(
		next.Agent.Codex.InstalledPaths, settingsPath)
	next.Agent.Codex.Enabled = true
	return configuredAgent{cfg: next, settingsPath: settingsPath}, nil
}

// configureZcode 配置 ZCode 的通知渠道、事件，并把 hook 写入
// ~/.zcode/cli/config.json（user scope）或 .zcode/cli/config.json（project scope）。
func (s *Service) configureZcode(req configureAgentRequest) (configuredAgent, error) {
	next := req.cfg
	next.Notify.ZCode.Channels = applyChannelSelection(next.Notify.ZCode.Channels, req.channels)
	next.Notify.ZCode.Events = dedupeStrings(req.events)
	if err := s.prepareSelectedChannels(req.ctx, req.channels); err != nil {
		return configuredAgent{}, err
	}
	channels, err := promptWebhookURLs(req.prompter, next.Notify.ZCode.Channels, req.channels)
	if err != nil {
		return configuredAgent{}, err
	}
	next.Notify.ZCode.Channels = channels

	agentScope := normalizedInstallScope(next.Agent.ZCode.InstallScope)
	settingsPath, err := s.zcodeIntegration.SettingsPath(agentScope)
	if err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.zcode_hooks_err"), err)
	}
	resolvedBinary := common.ResolveBinaryPath(req.binaryPath)
	if err := s.zcodeIntegration.Install(settingsPath, resolvedBinary); err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.zcode_install_err"), err)
	}
	req.output.Writef(i18n.T("setup.zcode_hooks_done"), settingsPath)
	req.output.Writef(i18n.T("setup.zcode_tip"))
	next.Agent.ZCode.InstallScope = agentScope
	next.Agent.ZCode.InstalledPaths = config.RecordInstalledPath(
		next.Agent.ZCode.InstalledPaths, settingsPath)
	next.Agent.ZCode.Enabled = true
	return configuredAgent{cfg: next, settingsPath: settingsPath}, nil
}

// configureGrok 配置 Grok 的通知渠道、事件，并把 hook 写入
// ~/.grok/hooks/agent-notify.json（user scope）或 .grok/hooks/agent-notify.json（project scope）。
func (s *Service) configureGrok(req configureAgentRequest) (configuredAgent, error) {
	next := req.cfg
	next.Notify.Grok.Channels = applyChannelSelection(next.Notify.Grok.Channels, req.channels)
	next.Notify.Grok.Events = dedupeStrings(req.events)
	if err := s.prepareSelectedChannels(req.ctx, req.channels); err != nil {
		return configuredAgent{}, err
	}
	channels, err := promptWebhookURLs(req.prompter, next.Notify.Grok.Channels, req.channels)
	if err != nil {
		return configuredAgent{}, err
	}
	next.Notify.Grok.Channels = channels

	agentScope := normalizedInstallScope(next.Agent.Grok.InstallScope)
	settingsPath, err := s.grokIntegration.SettingsPath(agentScope)
	if err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.grok_hooks_err"), err)
	}
	resolvedBinary := common.ResolveBinaryPath(req.binaryPath)
	if err := s.grokIntegration.Install(settingsPath, resolvedBinary); err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.grok_install_err"), err)
	}
	req.output.Writef(i18n.T("setup.grok_hooks_done"), settingsPath)
	req.output.Writef(i18n.T("setup.grok_tip"))
	next.Agent.Grok.InstallScope = agentScope
	next.Agent.Grok.InstalledPaths = config.RecordInstalledPath(
		next.Agent.Grok.InstalledPaths, settingsPath)
	next.Agent.Grok.Enabled = true
	return configuredAgent{cfg: next, settingsPath: settingsPath}, nil
}

// configureDroid 配置 Droid 的通知渠道、事件，并把 hook 写入
// ~/.factory/hooks.json（user scope）或 .factory/hooks.json（project scope）。
func (s *Service) configureDroid(req configureAgentRequest) (configuredAgent, error) {
	next := req.cfg
	next.Notify.Droid.Channels = applyChannelSelection(next.Notify.Droid.Channels, req.channels)
	next.Notify.Droid.Events = dedupeStrings(req.events)
	if err := s.prepareSelectedChannels(req.ctx, req.channels); err != nil {
		return configuredAgent{}, err
	}
	channels, err := promptWebhookURLs(req.prompter, next.Notify.Droid.Channels, req.channels)
	if err != nil {
		return configuredAgent{}, err
	}
	next.Notify.Droid.Channels = channels

	agentScope := normalizedInstallScope(next.Agent.Droid.InstallScope)
	settingsPath, err := s.droidIntegration.SettingsPath(agentScope)
	if err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.droid_hooks_err"), err)
	}
	resolvedBinary := common.ResolveBinaryPath(req.binaryPath)
	if err := s.droidIntegration.Install(settingsPath, resolvedBinary); err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.droid_install_err"), err)
	}
	req.output.Writef(i18n.T("setup.droid_hooks_done"), settingsPath)
	req.output.Writef(i18n.T("setup.droid_tip"))
	next.Agent.Droid.InstallScope = agentScope
	next.Agent.Droid.InstalledPaths = config.RecordInstalledPath(
		next.Agent.Droid.InstalledPaths, settingsPath)
	next.Agent.Droid.Enabled = true
	return configuredAgent{cfg: next, settingsPath: settingsPath}, nil
}

// configureOpenCode 配置 OpenCode 的通知渠道、事件，并写入 agent-notify 插件
// 到 ~/.agent-notify/opencode-plugin.js，同时把插件路径注册到
// ~/.config/opencode/opencode.json（user scope）或 ./opencode.json（project scope）。
func (s *Service) configureOpenCode(req configureAgentRequest) (configuredAgent, error) {
	next := req.cfg
	next.Notify.OpenCode.Channels = applyChannelSelection(next.Notify.OpenCode.Channels, req.channels)
	next.Notify.OpenCode.Events = dedupeStrings(req.events)
	if err := s.prepareSelectedChannels(req.ctx, req.channels); err != nil {
		return configuredAgent{}, err
	}
	channels, err := promptWebhookURLs(req.prompter, next.Notify.OpenCode.Channels, req.channels)
	if err != nil {
		return configuredAgent{}, err
	}
	next.Notify.OpenCode.Channels = channels

	agentScope := normalizedInstallScope(next.Agent.OpenCode.InstallScope)
	settingsPath, err := s.opencodeIntegration.SettingsPath(agentScope)
	if err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.opencode_hooks_err"), err)
	}
	resolvedBinary := common.ResolveBinaryPath(req.binaryPath)
	if err := s.opencodeIntegration.Install(settingsPath, resolvedBinary); err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.opencode_install_err"), err)
	}
	req.output.Writef(i18n.T("setup.opencode_hooks_done"), settingsPath)
	req.output.Writef(i18n.T("setup.opencode_tip"))
	next.Agent.OpenCode.InstallScope = agentScope
	next.Agent.OpenCode.InstalledPaths = config.RecordInstalledPath(
		next.Agent.OpenCode.InstalledPaths, settingsPath)
	next.Agent.OpenCode.Enabled = true
	return configuredAgent{cfg: next, settingsPath: settingsPath}, nil
}

// configureOMP installs the native OMP TypeScript extension under the selected
// OMP user/profile or project extension directory.
func (s *Service) configureOMP(req configureAgentRequest) (configuredAgent, error) {
	next := req.cfg
	next.Notify.OMP.Channels = applyChannelSelection(next.Notify.OMP.Channels, req.channels)
	next.Notify.OMP.Events = dedupeStrings(req.events)
	if err := s.prepareSelectedChannels(req.ctx, req.channels); err != nil {
		return configuredAgent{}, err
	}
	channels, err := promptWebhookURLs(req.prompter, next.Notify.OMP.Channels, req.channels)
	if err != nil {
		return configuredAgent{}, err
	}
	next.Notify.OMP.Channels = channels

	agentScope := normalizedInstallScope(next.Agent.OMP.InstallScope)
	settingsPath, err := s.ompIntegration.SettingsPath(agentScope)
	if err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.omp_hooks_err"), err)
	}
	resolvedBinary := common.ResolveBinaryPath(req.binaryPath)
	if err := s.ompIntegration.Install(settingsPath, resolvedBinary); err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.omp_install_err"), err)
	}
	req.output.Writef(i18n.T("setup.omp_hooks_done"), settingsPath)
	req.output.Writef(i18n.T("setup.omp_tip"))
	next.Agent.OMP.InstallScope = agentScope
	next.Agent.OMP.InstalledPaths = config.RecordInstalledPath(
		next.Agent.OMP.InstalledPaths, settingsPath)
	next.Agent.OMP.Enabled = true
	return configuredAgent{cfg: next, settingsPath: settingsPath}, nil
}

// configureDSH installs the agent-notify plugin into a DeepSeek Harness profile.
//
// Unlike every other agent here, "install" is a package-manager action rather
// than a file write, and the result is recorded in the profile's package.json
// bundles list. SettingsPath therefore yields that manifest, and the install
// call drives `dsh plugin add` (see internal/dshhooks/settings.go).
//
// The resolved binary path is deliberately not passed through: the plugin
// locates agent-notify at its own runtime (AGENT_NOTIFY_BINARY, then
// ~/.agent-notify/agent-notify), which is where both the npx launcher and
// `make local` place it, so there is nothing to bake into the profile.
func (s *Service) configureDSH(req configureAgentRequest) (configuredAgent, error) {
	next := req.cfg
	next.Notify.DSH.Channels = applyChannelSelection(next.Notify.DSH.Channels, req.channels)
	next.Notify.DSH.Events = dedupeStrings(req.events)
	if err := s.prepareSelectedChannels(req.ctx, req.channels); err != nil {
		return configuredAgent{}, err
	}
	channels, err := promptWebhookURLs(req.prompter, next.Notify.DSH.Channels, req.channels)
	if err != nil {
		return configuredAgent{}, err
	}
	next.Notify.DSH.Channels = channels

	// DSH has no project-level install location, so the scope is always user.
	settingsPath, err := s.dshIntegration.SettingsPath(installScopeUsr)
	if err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.dsh_hooks_err"), err)
	}
	if err := s.dshIntegration.Install(settingsPath, common.ResolveBinaryPath(req.binaryPath)); err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.dsh_install_err"), err)
	}
	req.output.Writef(i18n.T("setup.dsh_hooks_done"), settingsPath)
	req.output.Writef(i18n.T("setup.dsh_tip"))
	next.Agent.DSH.InstallScope = installScopeUsr
	next.Agent.DSH.InstalledPaths = config.RecordInstalledPath(
		next.Agent.DSH.InstalledPaths, settingsPath)
	next.Agent.DSH.Enabled = true
	return configuredAgent{cfg: next, settingsPath: settingsPath}, nil
}

// configureAntigravity 配置 Antigravity 的通知渠道、事件，并把 hook 写入
// ~/.gemini/config/hooks.json（user scope）或 .agents/hooks.json（project scope）。
func (s *Service) configureAntigravity(req configureAgentRequest) (configuredAgent, error) {
	next := req.cfg
	next.Notify.Antigravity.Channels = applyChannelSelection(next.Notify.Antigravity.Channels, req.channels)
	next.Notify.Antigravity.Events = dedupeStrings(req.events)
	if err := s.prepareSelectedChannels(req.ctx, req.channels); err != nil {
		return configuredAgent{}, err
	}
	channels, err := promptWebhookURLs(req.prompter, next.Notify.Antigravity.Channels, req.channels)
	if err != nil {
		return configuredAgent{}, err
	}
	next.Notify.Antigravity.Channels = channels

	agentScope := normalizedInstallScope(next.Agent.Antigravity.InstallScope)
	settingsPath, err := s.antigravityIntegration.SettingsPath(agentScope)
	if err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.antigravity_hooks_err"), err)
	}
	resolvedBinary := common.ResolveBinaryPath(req.binaryPath)
	if err := s.antigravityIntegration.Install(settingsPath, resolvedBinary); err != nil {
		return configuredAgent{}, fmt.Errorf("%s: %w", i18n.T("setup.antigravity_install_err"), err)
	}
	req.output.Writef(i18n.T("setup.antigravity_hooks_done"), settingsPath)
	req.output.Writef(i18n.T("setup.antigravity_tip"))
	next.Agent.Antigravity.InstallScope = agentScope
	next.Agent.Antigravity.InstalledPaths = config.RecordInstalledPath(
		next.Agent.Antigravity.InstalledPaths, settingsPath)
	next.Agent.Antigravity.Enabled = true
	return configuredAgent{cfg: next, settingsPath: settingsPath}, nil
}

func applyChannelSelection(channels config.ChannelsConfig, selection channelSelection) config.ChannelsConfig {
	next := channels
	next.System.Enabled = selection.System
	next.Feishu.Enabled = selection.Feishu
	next.Wechat.Enabled = selection.Wechat
	next.WechatWork.Enabled = selection.WechatWork
	next.DingTalk.Enabled = selection.DingTalk
	next.Bark.Enabled = selection.Bark
	next.Ntfy.Enabled = selection.Ntfy
	next.Slack.Enabled = selection.Slack
	next.WxPusher.Enabled = selection.WxPusher
	return next
}

func (s *Service) prepareSelectedChannels(ctx context.Context, selection channelSelection) error {
	if !selection.Feishu {
		return nil
	}
	if err := s.prepareFeishu(ctx); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("setup.feishu_init_err"), err)
	}
	return nil
}

func promptWebhookURLs(
	prompter Prompter,
	channels config.ChannelsConfig,
	selection channelSelection,
) (config.ChannelsConfig, error) {
	next := channels
	if selection.Wechat {
		webhookURL, err := prompter.Input(i18n.T("prompt.wechat_personal_webhook"), next.Wechat.WebhookURL)
		if err != nil {
			return config.ChannelsConfig{}, err
		}
		next.Wechat.WebhookURL = webhookURL
	}
	if selection.WechatWork {
		webhookURL, err := prompter.Input(i18n.T("prompt.wechat_webhook"), next.WechatWork.WebhookURL)
		if err != nil {
			return config.ChannelsConfig{}, err
		}
		next.WechatWork.WebhookURL = webhookURL
	}
	if selection.DingTalk {
		webhookURL, err := prompter.Input(i18n.T("prompt.dingtalk_webhook"), next.DingTalk.WebhookURL)
		if err != nil {
			return config.ChannelsConfig{}, err
		}
		next.DingTalk.WebhookURL = webhookURL
	}
	if selection.Bark {
		webhookURL, err := prompter.Input(i18n.T("prompt.bark_webhook"), next.Bark.WebhookURL)
		if err != nil {
			return config.ChannelsConfig{}, err
		}
		next.Bark.WebhookURL = webhookURL
	}
	if selection.Ntfy {
		topicURL, err := prompter.Input(i18n.T("prompt.ntfy_topic_url"), next.Ntfy.TopicURL)
		if err != nil {
			return config.ChannelsConfig{}, err
		}
		next.Ntfy.TopicURL = topicURL
	}
	if selection.Slack {
		webhookURL, err := prompter.Input(i18n.T("prompt.slack_webhook"), next.Slack.WebhookURL)
		if err != nil {
			return config.ChannelsConfig{}, err
		}
		next.Slack.WebhookURL = webhookURL
	}
	if selection.WxPusher {
		spt, err := PromptWxPusherSPT(prompter.Password, next.WxPusher.SPT)
		if err != nil {
			return config.ChannelsConfig{}, err
		}
		next.WxPusher.SPT = spt
	}
	return next, nil
}

// PromptWxPusherSPT 不向终端回显现有令牌。空输入仅可保留已有值。
func PromptWxPusherSPT(password func(string) (string, error), current string) (string, error) {
	spt, err := password(i18n.T("prompt.wxpusher_spt"))
	if err != nil {
		return "", err
	}
	spt = strings.TrimSpace(spt)
	if spt == "" {
		spt = current
	}
	if !notify.ValidWxPusherSPT(spt) {
		return "", errors.New(i18n.T("err.wxpusher_invalid"))
	}
	return spt, nil
}

func normalizedInstallScope(scope string) string {
	if scope == installScopePrj {
		return installScopePrj
	}
	return installScopeUsr
}
