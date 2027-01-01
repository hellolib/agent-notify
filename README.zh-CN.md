<div align="center">

<img src="assist/brand/bell-only-128.png" alt="Agent Notify" width="90">

# Agent Notify

<p align="center"><b>在 Agent 需要你时通知你</b>

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.25-blue.svg)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Release](https://img.shields.io/github/v/release/hellolib/agent-notify.svg)](https://github.com/hellolib/agent-notify/releases)

<p align="center"><a href="README.md">English</a> | <b>简体中文</b></p>

</div>

## 项目简介

一个面向 AI Agent 的通知配置工具。支持将 Claude Code、Codex、OpenCode、ZCode (Z.ai)、Grok、Droid、OMP (oh-my-pi)、DeepSeek Harness、Antigravity 等 Agent 的事件通知推送到飞书、企业微信、钉钉、Bark、ntfy、WxPusher 和系统通知。

<p align="center">
  <img src="assist/demo.gif" alt="Agent Notify 演示" width="800">
</p>

## 快速开始

免安装直接运行：

```bash
npx agent-notify@latest
```

也可以全局安装，把 `agent-notify` 命令放进 `PATH`，之后直接调用：

```bash
npm install -g agent-notify
agent-notify
```

之后升级全局安装：

```bash
npm update -g agent-notify
```

两种方式跑的是同一个启动器：首次运行都会把平台二进制下载到 `~/.agent-notify/`，所以 npm 包本身只是个引导程序。启动器是按**它所来自的那个 npm 包版本**更新二进制的，并不会自己去追最新版本，所以要让包本身保持最新：`npx agent-notify@latest` 每次都会重新向 registry 解析，全局安装则只有跑 `npm update -g agent-notify` 才会动。如果你要经常直接调用 `agent-notify`（`agent-notify doctor`、`agent-notify send`、`agent-notify freeze`），全局安装更顺手，不必每次都走 `npx`。需要锁定版本可以 `npm install -g agent-notify@0.17.0`。

也可以直接通过已配置的渠道发送自定义消息：

```bash
agent-notify send --channel wechat-work --agent omp "部署完成，请检查服务"
agent-notify send --channel ntfy --agent omp --title "构建结果" --message "构建成功"
```

`send` 会读取对应 Agent 的渠道配置，并显式发送一条消息，不受该渠道 `enabled` 开关和事件订阅列表限制。支持 `system`、`feishu`、`wechat`、`wechat-work`、`dingtalk`、`bark`、`ntfy`、`slack` 和 `wxpusher`。


## 功能特性
### 支持的通知渠道
|   通知渠道   | 说明 | 绑定方式   |
|:--------|------|--------|
| 🖥️ 系统通知 | 支持 macOS、Linux、Windows 系统通知 | 原生支持   |
| <img src="assist/logo/feishu.png" width="24" align="absmiddle"> 飞书   | 支持一键扫码绑定、支持飞书机器人消息推送 | 二维码扫描  |
| <img src="assist/logo/qiyeweixin.png" width="24" align="absmiddle"> 企业微信  | 支持通过企业微信群机器人 Webhook 推送通知消息 | Webhook |
| <img src="assist/logo/dingding.png" width="24" align="absmiddle"> 钉钉  | 支持通过钉钉群机器人 Webhook 推送通知消息 | Webhook |
| <img src="assist/logo/bark.png" width="24" align="absmiddle"> Bark  | 支持通过 Bark Webhook URL 推送到 iOS 设备 | Webhook |
| <img src="assist/logo/ntfy.png" width="24" align="absmiddle"> ntfy  | 通过 ntfy.sh 或自托管 ntfy 服务推送 | Topic |
| <img src="assist/logo/slack.png" width="24" align="absmiddle"> Slack | 通过 Slack Incoming Webhook 推送 | Webhook |
| WxPusher | 向本人发送纯文本通知 | 个人推送令牌（SPT） |
| <img src="assist/logo/discord.png" width="24" align="absmiddle"> Discord | 通过 Discord 频道 Webhook 推送 | 🚧 Webhook |
| <img src="assist/logo/telegram.png" width="24" align="absmiddle"> Telegram | 通过 Telegram Bot API 推送 | 🚧 Bot token |

### 支持的事件

| 事件 | Claude Code | Codex | OpenCode | ZCode | Grok | Droid | OMP | DSH | Antigravity |
|------|:---:|:---:|:---:|:---:|:----:|:---:|:---:|:---:|:---:|
| `permission_required` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅* | ✅ | ✅ |
| `input_required` | ✅ | — | ✅ | — | ✅ | ✅ | ✅ | ✅ | ✅ |
| `run_completed` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| `run_failed` | ✅ | — | ✅ | ✅ | ✅ | — | ✅ | ✅ | ✅ |

说明：

- Claude Code 通过 `~/.claude/settings.json` 的 hooks 订阅：`PermissionRequest`、`Notification`、`Stop`、`PostToolUseFailure`、`SessionStart`。
- Codex 通过 `~/.codex/hooks.json` 订阅 `PermissionRequest`、`Stop`（映射到 `permission_required` / `run_completed`）以及 `SessionStart`。`input_required` 与 `run_failed` Codex 目前没有对应 hook，因此暂不支持。
- OpenCode 使用 JS 插件而非原生 hooks：插件写入 `~/.agent-notify/opencode-plugin.js`（二进制路径烘焙进 JS），路径注册到 `~/.config/opencode/opencode.json`（user）或 `./opencode.json`（project）的 `plugin` 数组。插件订阅 `session.created`→`session_start`、`permission.asked`→`permission_required`、`session.status`(idle)→`input_required`、`session.idle`→`run_completed`、`session.error`→`run_failed`。
- ZCode 通过 `~/.zcode/cli/config.json` 订阅 `SessionStart`、`PermissionRequest`、`PostToolUseFailure`、`Stop`，映射到 `permission_required`、`run_failed`、`run_completed`。ZCode 没有 `Notification` 事件（因此不支持 `input_required`），且其 hook 配置格式较为严格——无法识别的事件名称会导致整个 hooks 配置被静默丢弃。
- Grok 通过 `~/.grok/hooks/agent-notify.json` 订阅 `SessionStart`、`Notification`、`Stop`、`StopFailure`、`PostToolUseFailure`。Grok 没有独立的 `PermissionRequest` 事件，带 permission/approval 语义的 `Notification` 会映射为 `permission_required`（表中 *）；其它通知映射为 `input_required`。`StopFailure` / `PostToolUseFailure` 映射为 `run_failed`。
- Droid 通过 `~/.factory/hooks.json` 订阅 `SessionStart`、`Notification`、`Stop`，映射为 `session_start` / `permission_required`|`input_required` / `run_completed`。Droid 无失败事件，故不支持 `run_failed`。`session_start` 仅用于点击聚焦的窗口捕获，不作为通知事件。
- OMP 使用原生 TS Extension，而不是 JSON command hook：用户级默认写入 `~/.omp/agent/extensions/agent-notify.ts`，项目级写入 `.omp/extensions/agent-notify.ts`。扩展监听 `session_start`、`tool_approval_requested`、`tool_execution_start` 和 `session_stop`，分别映射到聚焦、`permission_required`、`input_required` 和 `run_completed`/`run_failed`。`ask` 工具会阻塞会话等待用户回答，因此其 `tool_execution_start` 映射为 `input_required`；运行成败由 `session_stop` 携带的 stop reason 判定——`stop_reason: "error"`（或带错误信息的 aborted）映射为 `run_failed`，普通单工具报错不视为运行失败。`permission_required` 只有 OMP 实际启用了工具审批并产生审批请求时才会触发。
- OMP 用户目录会遵循 `OMP_PROFILE` / `PI_PROFILE` profile，以及 `PI_CODING_AGENT_DIR` 覆盖路径。
- DeepSeek Harness（DSH）使用原生 Cordis 插件，而不是 JSON command hook。插件是独立包 [`agent-notify-dsh`](https://github.com/wanfanggreat/agent-notify-dsh)，直接订阅 harness 的生命周期扩展点：`agent/created`→`session_start`、`approval/request`→`permission_required`、`user-questions/request`→`input_required`、`agent/turn-stopping`→`run_completed`、`agent/error`→`run_failed`；投递时以分离式 `spawn` 调起 `agent-notify handle-dsh-hook`，绝不阻塞 agent。安装：`dsh plugin --profile web add agent-notify-dsh`。走原生路线是刻意的：DSH 自带的 Claude Code hook bridge 只认 `SessionStart` 和 `Stop`，`PermissionRequest` 与 `Notification` 会被**静默丢弃**，而「等待授权」恰恰是最该收到的通知。只上报根 agent，子 agent 事件会被过滤，避免通知刷屏。
- Antigravity（App / CLI / IDE）通过 `~/.gemini/config/hooks.json`（user）或 `.agents/hooks.json`（project）中的独立具名 hook `"agent-notify"` 接入：订阅 `SessionStart`→`session_start`、`PreToolUse`（`ask_permission`→`permission_required`、`ask_question`→`input_required`）以及 `Stop`→`run_completed` / `run_failed`（无错误的用户主动取消 `USER_CANCELED` 静默跳过）。可在 Antigravity CLI 中运行 `/hooks`（或在 App/IDE 的 Customizations → Hooks 面板）确认已加载。
- **`SessionStart` 不产生任何通知。** 它在所有 agent 上被订阅，仅用于在会话启动时捕获终端窗口，为 Linux 的窗口级点击聚焦提供支持（见下方「点击聚焦」一节）；在 macOS/Windows 上该 hook 为空操作。

### 支持的平台

| 平台 | 架构 | 状态 |
|:---:|:---:|:---:|
| macOS | amd64 / arm64 | ✅ |
| Linux | amd64 / arm64 | ✅ |
| Windows | amd64 / arm64 | ✅ |

macOS 需 10.14 及以上（内置的 terminal-notifier 3.x 通知助手要求）。

### 点击聚焦（Click-to-Focus）

系统通知可点击——点击后会跳回运行 agent 的终端 / 窗口。各平台行为不同：

- **macOS** — 默认应用级（激活 agent 所在的终端/IDE 应用）。若要窗口级（多窗口时也精确跳回那一个），在登录 shell 环境（如 `~/.zshrc`）里设置 `AGENT_NOTIFY_FOCUS_PRECISION=window`；这会用到内置 helper 并需要「辅助功能」权限。不设置则保持应用级。
- **Linux（X11）** — 窗口级。在会话启动时（通过 `SessionStart` hook）捕获精确的终端窗口，点击时跳回，因此能区分单进程多窗口终端（deepin-terminal、GNOME Terminal 等）的兄弟窗口。原生 Wayland 窗口无法定位。
- **Windows** — 通过内置 helper 跳回终端窗口。

> **`AGENT_NOTIFY_FOCUS_PRECISION`** 接受 `window`（窗口级）或 `app`（应用级，默认值）。取值不区分大小写、会去除首尾空白；未设置或无法识别的值都回退为 `app`。该变量**仅对 macOS 生效**——Linux 始终是窗口级，Windows 用自己的 helper。

系统渠道默认开启点击聚焦；目标应用/窗口会从 hook 的环境变量与进程树自动识别。

## 安装说明

```bash
npx agent-notify@latest
```

首次运行会从 GitHub Releases 下载当前 npm 包版本对应平台的二进制文件，并安装到：

- macOS / Linux: `~/.agent-notify/agent-notify`
- Windows: `~/.agent-notify/agent-notify.exe`

之后每次运行都会把本地二进制版本和 launcher 所来自的那个 npm 包版本做比较：不存在则自动下载，不一致则自动更新，否则直接运行。要升级到新发布版本就用 `npx agent-notify@latest`（全局安装则 `npm update -g agent-notify`）。launcher 不会持久修改 PATH，始终用绝对路径执行。

> **注意**: Codex 通过 `~/.codex/hooks.json` 接入官方 hooks 系统，目前仅订阅 `PermissionRequest`、`Stop` 两个事件。首次安装后请在 codex 内运行 `/hooks` 完成 trust 审核。
>
> **Grok**: 写入 `~/.grok/hooks/agent-notify.json`。全局 hooks 始终可信；项目级 hooks（`.grok/hooks/`）需在仓库内运行 `/hooks-trust` 或使用 `--trust`。安装后可在 Grok 中运行 `/hooks`（或 `Ctrl+L`）确认已加载。


## 配置说明

> agent-notify 不需要手动处理配置文件，该章节仅是为了说明配置相关信息。

agent-notify 自身配置位于 `~/.agent-notify/config.yaml`。**新安装默认关闭所有 Agent 与通知渠道**——需运行一次 `npx agent-notify@latest`（配置向导）启用你需要的 Agent 与渠道。这样可避免只配置了一个 Agent 后，在「查看配置 / 诊断」里把未配置的 Agent 显示为已就绪。已有配置文件不受影响。

Agent 集成配置位置：

- Claude Code: `~/.claude/settings.json`（写入 hooks → 命令 `agent-notify handle-claude-hook`）
- Codex: `~/.codex/hooks.json`（写入 hooks → 命令 `agent-notify handle-codex-hook`，需在 codex 内运行 `/hooks` 完成 trust）
- OpenCode: `~/.config/opencode/opencode.json`（写入 `plugin` 数组 → `~/.agent-notify/opencode-plugin.js`，命令 `agent-notify handle-opencode-hook`；项目 scope 为 `./opencode.json`）
- ZCode: `~/.zcode/cli/config.json`（写入 `hooks.events.<Event>` + `hooks.enabled` → 命令 `agent-notify handle-zcode-hook`；重启 ZCode 使配置生效）
- Grok: `~/.grok/hooks/agent-notify.json`（写入 hooks → 命令 `agent-notify handle-grok-hook`；项目 scope 为 `.grok/hooks/agent-notify.json`）
- Droid: `~/.factory/hooks.json`（写入 hooks → 命令 `agent-notify handle-droid-hook`；项目 scope 为 `.factory/hooks.json`）
- OMP: `~/.omp/agent/extensions/agent-notify.ts`（写入原生 TS Extension；项目 scope 为 `.omp/extensions/agent-notify.ts`）
- DSH: `<DSH_HOME>/profiles/<profile>/package.json`（写入 `agent-notify-dsh` bundle；实际安装由 `dsh plugin --profile <profile> add agent-notify-dsh` 完成，DSH 无项目级落点）
- Antigravity: `~/.gemini/config/hooks.json`（写入具名 hook `"agent-notify"` → 命令 `agent-notify handle-antigravity-hook`；项目 scope 为 `.agents/hooks.json`）

### WxPusher 个人推送

1. 在 WxPusher 客户端的「我的 → SPT」复制个人推送令牌。运行 `agent-notify init`，选择 Agent 和 WxPusher，在隐藏输入提示下粘贴令牌。已配置时可留空保留原值。
2. 将 `~/.agent-notify/config.yaml` 的访问权限限于本人。令牌以明文保存在该文件中。每个 Agent 的 `channels.wxpusher` 下有 `enabled` 和 `spt` 两个配置项。
3. 运行 `agent-notify test wxpusher` 会**实际发送一条测试通知**。成功返回只表示 WxPusher 已受理，请在客户端确认收件。不同 Agent 使用不同 SPT 时，全局渠道配置和测试会暂停。请分别配置，并用 `send -a` 指定 Agent。

自动提醒只包含 Agent 名称和事件类别，省略提示词、工作目录和对话内容。手动运行 `agent-notify send -a codex -c wxpusher "构建完成"` 会使用 Codex 的配置发送标题和正文。

### 企业微信机器人绑定小技巧

1. **创建单人通知群**：在企业微信中发起群聊（随便拉几个同事），创建成功后**不要在群里发言**，直接将其他人移出，此时该群将变成你的单人通知群；
2. **添加机器人**：「群设置」->「消息推送」->「添加」-> 「自定义消息推送」，命名并保存；
3. **获取 Webhook 地址**：复制生成的地址，格式类似 `https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=xxx`；
4. **绑定配置**：运行 `npx agent-notify@latest`，在配置向导中选择启用企业微信渠道，粘贴 Webhook URL 即可；
> 旧版企业微信添加机器人步骤：「群设置」->「群机器人」->「添加机器人」-> 「新建机器人」，命名并保存

## 工作流程

<p align="center">
  <img src="assist/workflow.png" alt="工作流程图" />
</p>

## 效果图

| | |
|:---:|:---:|
| <img src="assist/launch-setting.png" alt="软件配置" width="75%"> | <img src="assist/feishu-bind.png" alt="飞书绑定" width="75%"> |
| **软件配置** | **飞书绑定** |
| <img src="assist/feishu-notify-phone.png" alt="飞书通知" width="55%"> | <img src="assist/wecom-notify.jpg" alt="企业微信通知" width="55%"> |
| **飞书通知** | **企业微信通知** |
| <img src="assist/system-notify.png" alt="系统通知" width="55%"> | |
| **系统通知** | |

## 致谢

感谢 [LINUX DO](https://linux.do/) 社区朋友们的支持与反馈。
