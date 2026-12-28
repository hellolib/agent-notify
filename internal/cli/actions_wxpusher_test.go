package cli

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/hellolib/agent-notify/internal/config"
	"github.com/hellolib/agent-notify/internal/testutil"
)

func TestWxPusherConfigAndFreeze(t *testing.T) {
	testutil.IsolateHome(t)
	path, err := config.DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	if _, err := newConfiguredSender(cfg, "codex", "wxpusher"); err == nil {
		t.Fatal("missing token accepted")
	}
	cfg.Agent.Codex.Enabled = true
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	streams := Streams{Stdout: &out}
	for _, value := range []string{"SPT_example", ""} {
		if err := runInitWxPusher(streams, &fakePrompter{inputs: []string{value}}); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := printCurrentNotifyConfig(streams); err != nil {
		t.Fatal(err)
	}
	token, err := sharedWxPusherSPT(cfg)
	if err != nil || strings.Contains(out.String(), "SPT_example") || strings.Contains(out.String(), "%!") || !strings.Contains(out.String(), "WxPusher") || token != "SPT_example" {
		t.Fatal("SPT exposed or not saved")
	}
	if !cfg.Notify.Codex.Channels.WxPusher.Enabled || cfg.Notify.ClaudeCode.Channels.WxPusher.Enabled {
		t.Fatal("wrong active agents")
	}
	if !slices.Contains(enabledRemoteFreezeChannels(cfg), "wxpusher") {
		t.Fatal("missing freeze channel")
	}
	if _, err := parseFreezeChannels("wxpusher"); err != nil {
		t.Fatal(err)
	}
	s, err := newConfiguredSender(cfg, "codex", "wxpusher")
	if err != nil || s.Name() != "wxpusher" {
		t.Fatal("missing explicit sender")
	}
	cfg.Notify.Droid.Channels.WxPusher.SPT = "SPT_other"
	if _, err := sharedWxPusherSPT(cfg); err == nil {
		t.Fatal("ambiguous test recipient")
	}
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	if err := runInitWxPusher(streams, &fakePrompter{inputs: []string{"SPT_replace"}}); err == nil {
		t.Fatal("overwrote per-agent tokens")
	}
	saved, err := config.Load(path)
	if err != nil || saved.Notify.Codex.Channels.WxPusher.SPT != "SPT_example" || saved.Notify.Droid.Channels.WxPusher.SPT != "SPT_other" {
		t.Fatal("per-agent tokens not preserved")
	}
}
