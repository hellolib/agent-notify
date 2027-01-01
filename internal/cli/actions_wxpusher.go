package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/hellolib/agent-notify/internal/app/setup"
	"github.com/hellolib/agent-notify/internal/config"
	"github.com/hellolib/agent-notify/internal/i18n"
	"github.com/hellolib/agent-notify/internal/notify"
)

// 不同 Agent 使用不同令牌时，不猜测全局测试的收件人。
func sharedWxPusherSPT(cfg config.Config) (string, error) {
	var token string
	for _, agent := range cfg.Notify.All() {
		spt := agent.Channels.WxPusher.SPT
		if spt == "" {
			continue
		}
		if token != "" && token != spt {
			return "", errors.New(i18n.T("err.wxpusher_multiple"))
		}
		token = spt
	}
	return token, nil
}

func runTestWxPusher(ctx context.Context, streams Streams) error {
	cfg, _, err := loadDefaultConfig()
	if err != nil {
		return err
	}
	spt, err := sharedWxPusherSPT(cfg)
	if err != nil {
		return err
	}
	if spt == "" {
		return errors.New(i18n.T("err.wxpusher_not_configured"))
	}
	msg := notify.Message{Title: i18n.T("test.msg_title"), Body: i18n.T("test.msg_body_wxpusher")}
	if err := notify.NewWxPusherTextSender(spt).Send(ctx, msg); err != nil {
		return err
	}
	fmt.Fprintln(streams.Stdout, "✅ "+i18n.T("test.wxpusher_sent"))
	return nil
}

func runInitWxPusher(streams Streams, prompter Prompter) error {
	cfg, path, err := loadDefaultConfig()
	if err != nil {
		return err
	}
	current, err := sharedWxPusherSPT(cfg)
	if err != nil {
		return err
	}
	spt, err := setup.PromptWxPusherSPT(prompter.Password, current)
	if err != nil {
		return err
	}
	applyChannelToAgents(&cfg, func(enabled bool, agent *config.AgentNotifyConfig) {
		agent.Channels.WxPusher = config.WxPusherChannelConfig{Enabled: enabled, SPT: spt}
	})
	if err := config.Save(path, cfg); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("err.save_failed"), err)
	}
	fmt.Fprintln(streams.Stdout, i18n.T("wxpusher.init_done"))
	fmt.Fprintf(streams.Stdout, i18n.T("msg.config_file")+"\n", path)
	return nil
}
