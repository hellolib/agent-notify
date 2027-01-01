package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunDshHelpListsSubcommands(t *testing.T) {
	var stdout bytes.Buffer
	err := Run(context.Background(), []string{"dsh", "--help"}, strings.NewReader(""), &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	for _, want := range []string{"print-hooks", "install-hooks", "uninstall-hooks"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("stdout = %q, want %q", stdout.String(), want)
		}
	}
}

// TestRunDshPrintHooks 断言 print-hooks 输出的是安装计划而不是一份伪造的
// settings JSON —— DSH 没有可写的 hook 配置文件，如实报告落点与命令才有用。
func TestRunDshPrintHooks(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("DSH_HOME", home)

	var stdout bytes.Buffer
	err := Run(context.Background(), []string{"dsh", "print-hooks"}, strings.NewReader(""), &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	out := stdout.String()
	for _, want := range []string{
		"agent-notify-dsh",
		"dsh plugin --profile web add agent-notify-dsh",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout = %q, want it to contain %q", out, want)
		}
	}

	// 落点路径按平台分隔符比较：Windows 上是反斜杠，硬编码正斜杠会误报失败。
	var plan struct {
		ProfileDir   string `json:"profile_dir"`
		ManifestPath string `json:"manifest_path"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &plan); err != nil {
		t.Fatalf("print-hooks output is not valid JSON: %v\n%s", err, out)
	}
	if want := filepath.Join(home, "profiles", "web", "package.json"); plan.ManifestPath != want {
		t.Errorf("manifest_path = %q, want %q", plan.ManifestPath, want)
	}
	if want := filepath.Join(home, "profiles", "web"); plan.ProfileDir != want {
		t.Errorf("profile_dir = %q, want %q", plan.ProfileDir, want)
	}
}

// TestRunDshPrintHooksProjectScopeFails 断言 project scope 明确报错：
// DSH 的插件装在 profile 下，没有项目级落点。
func TestRunDshPrintHooksRejectsUnknownScope(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := Run(context.Background(), []string{"dsh", "install-hooks", "--scope", "project"},
		strings.NewReader(""), &stdout, &stderr)
	if err == nil {
		t.Fatal("Run() error = nil, want a scope error")
	}
}
