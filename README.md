<div align="center">
  <img src="assets/logo/mark-256.png" alt="redcat 小红猫" width="96" />
  <h1>redcat · 小红猫</h1>
  <p><strong>一个本地优先、可插件化的桌面 GitHub 工作台。外层是工作台，GitHub 与 AI 日报都是可切换的插件。</strong></p>
  <p>
    <a href="https://github.com/9Ashwin/redcat/releases/latest"><img src="https://img.shields.io/badge/%E2%AC%87%20%E4%B8%8B%E8%BD%BD-v0.2.0-EA4C89?style=flat-square" alt="下载 v0.2.0" /></a>
    <img src="https://img.shields.io/badge/macOS%20%2B%20Windows-preview-EA4C89?style=flat-square" alt="macOS + Windows preview" />
    <img src="https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square" alt="Go 1.27" />
    <img src="https://img.shields.io/badge/React-19-61DAFB?style=flat-square" alt="React 19" />
    <img src="https://img.shields.io/badge/MyGo-1.0.0--beta.14-4355E8?style=flat-square" alt="MyGo 1.0.0-beta.14" />
  </p>
  <p><a href="README.en.md">English</a> · 简体中文</p>
</div>

> **下载正式版：[v0.2.0 · 小红猫](https://github.com/9Ashwin/redcat/releases/latest)** · **最新预览版：[v0.2.12 (preview)](https://github.com/9Ashwin/redcat/releases/tag/v0.2.12)** —— macOS universal DMG（支持 Apple Silicon + Intel）、Windows amd64/arm64 安装器、`SHA256SUMS.txt`。
> 状态：`v0.2.0` 为 Latest 正式版；`v0.2.12` 预览版已加入 GitHub 发现流 & AI 速读 SSE 流式渲染、多处并发/缓存修复与新图标截图。macOS 本地包为 ad-hoc 签名，下载 DMG 首次打开可能需要在 Finder 右键打开；Windows 安装器由 CI 构建，尚未在 Windows 实机验证。

## 界面预览

<p align="center">
  <img src="docs/screenshots/overview.png" alt="redcat 工作台总览：工作台插件切换、GitHub / 模型提供商 / AI 日报状态卡片" width="920" />
  <br/><sub><strong>工作台总览</strong>：左侧顶层是工作台与插件切换（总览 / GitHub / AI 日报），不是把 GitHub 当作整个应用；总览汇总账号、模型可用性、今日日报和常用入口。</sub>
</p>

| 打开 GitHub 详情弹窗（AI 速读 + README） | 暖纸编辑流发现页 |
| :---: | :---: |
| <a href="docs/screenshots/detail-light.png"><img src="docs/screenshots/detail-light.png" alt="打开的 GitHub 详情弹窗：AI 速读、README、收藏与复制链接底栏" width="100%" /></a> | <a href="docs/screenshots/home-light.png"><img src="docs/screenshots/home-light.png" alt="暖纸编辑流发现页" width="100%" /></a> |
| **详情弹窗**：双栏舞台 + 440px 内容列，固定底部操作栏，打开时展示真实 AI 速读与 README | **GitHub 插件**：胶囊搜索、频道下划线、四列瀑布流、海报封面、爱心计数与折角收藏 |

| 模型提供商与引导 | 模型 API：协议 / models.dev / 自定义头 |
| :---: | :---: |
| <a href="docs/screenshots/ai-settings.png"><img src="docs/screenshots/ai-settings.png" alt="模型提供商设置：只发现不自动导入，CLI 发现状态与导入入口" width="100%" /></a> | <a href="docs/screenshots/ai-providers.png"><img src="docs/screenshots/ai-providers.png" alt="模型 API 配置：OpenAI / Anthropic / Gemini 协议、models.dev 模型建议、自定义 headers" width="100%" /></a> |
| **发现 ≠ 导入**：自动发现本机 Claude Code / Codex / OpenCode / Antigravity CLI，用户勾选「导入并启用」或填自定义路径 / API 后才生效 | **通用 AI 模块**：OpenAI 兼容 / Anthropic Messages / Gemini 原生协议；模型建议来自 host 缓存的 models.dev；API Key 写系统钥匙串 |

| AI 日报插件 | 工作台英文界面 |
| :---: | :---: |
| <a href="docs/screenshots/digest.png"><img src="docs/screenshots/digest.png" alt="AI 日报插件：今日标题、摘要、标签与精选项目卡片" width="100%" /></a> | <a href="docs/screenshots/overview-en.png"><img src="docs/screenshots/overview-en.png" alt="redcat workspace overview in English" width="100%" /></a> |
| 多源聚合 GitHub / Hacker News / arXiv / AI 博客，模型评审后生成核心信号、精选项目与分领域动态；支持期号归档、本周主题、来源/关键词筛选与原文视图 | 中文 / English 即时切换，标题、空态、错误、日期数字与 aria 文案全部切换 |

| 整套色板轮转：靛蓝总览 | 轮转后的详情弹窗（Notes 海报 + 主按钮） |
| :---: | :---: |
| <a href="docs/screenshots/palette-indigo-overview.png"><img src="docs/screenshots/palette-indigo-overview.png" alt="靛蓝配色下的工作台总览：冷紫画布、靛蓝按钮、卡片和边框一起转" width="100%" /></a> | <a href="docs/screenshots/palette-indigo-detail.png"><img src="docs/screenshots/palette-indigo-detail.png" alt="靛蓝配色下的详情弹窗：Notes 封面变为玫粉色，主按钮和水墨变为靛蓝" width="100%" /></a> |
| 画布、表面、卡片、边框、文字、链接与角标一起派生，不只换按钮 | 五套海报与荧光笔高亮按色相轮转；浅/深色各自生成整套色板 |

<p align="center">
  <a href="docs/screenshots/settings.png">设置弹窗（含 GitHub 登录）</a> ·
  <a href="docs/screenshots/palette-dialog.png">配色方案弹窗</a> ·
  <a href="docs/screenshots/home-dark.png">深色主题</a> ·
  <a href="docs/screenshots/saved.png">折角收藏</a>
</p>

## 现在能做什么

### 工作台壳子
- **一切入口从工作台开始**：左侧顶层是「工作台」插件切换器（总览 / GitHub / AI 日报），选中 GitHub 才显示 GitHub 的首页、关注、最新、收藏与个人区二级导航；AI 日报只显示自己的页面。
- **设置入口**：侧栏底部只保留一个「设置」与版本号；主题（浅色/深色）、语言（中文/EN）、配色方案、模型提供商、GitHub AI 开关、检查更新 / 一键更新与「刷新当前页面」都在设置弹窗里，`⌘K` 命令面板仍可直接调用。
- **总览面板**：账号连接状态、未读通知与收藏数、模型提供商可用数 / 首选 / 已发现列表、今日 AI 日报摘要、工作区插件卡片、常用入口；`⌘1` / `Ctrl+1` 或命令面板可回到总览，刷新会同时刷新各数据源。
- **默认配色图标红 `#ff2347`**（与新标同色；暖纸浅色底 + 白色内容面 + 深色同级），折角收藏、未读角标、激活下划线、主按钮和 AI 日报重点标记统一使用同一红色；话题/链接文字使用同色系深红 `#d11433`（暗色 `#ff8a9a`），错误提示同属红色系。支持 **自定义配色**（设置 → 配色方案：6 个预设 + 任意 `#rrggbb` 颜色，自动计算按钮上的深浅文字），保存在 host `state.json`，重启保持，随时恢复默认。
- **整套色板轮转**：选非默认配色时，不只换主强调色——暖纸画布、卡片表面、边框、主/次/弱文字、链接、五套文字海报（Notes 等）和荧光笔高亮都按所选色相重新派生，浅色与深色分别生成合适明度；圆角与排版不变。默认图标红不派生，保留原暖纸 tokens。颜色保存在 host `state.json`，重启保持，恢复默认会清除所有内联覆写。
- **中英双语**：`zh` / `en` 词表类型化、`{name}` 插值、缺失回退；URL `?lang=zh|en` 可覆盖，持久化到 host state；统一收进侧栏「设置」与命令面板。数字/时间按 locale 使用 `Intl` / 本地化格式，`web/scripts/check-i18n.mjs` 检查 key/占位符一致与硬编码 CJK。

### GitHub 插件
- **GitHub 登录设置**（设置 → GitHub）：账号行显示 `@login · 来源`（钥匙串 / gh CLI / 环境变量）、OAuth Client ID（公共标识，可存 `state.json`；留空回退 `REDCAT_GITHUB_CLIENT_ID`）、OAuth Client Secret（**只写，只存系统钥匙串，不写 `state.json`、不回显**）与「退出登录」。本地 `gh` 登录自动检测并使用（含 `/opt/homebrew/bin`、`~/.local/bin` 等 GUI PATH 外兜底，无需手动勾选开关）；退出登录会清除钥匙串令牌并关闭 `gh` 兜底（持久化到 `state.json`），「使用本机已有认证」可重新启用；环境变量令牌则标注应用内不可退出。
- **登录方式**：默认用 **验证码登录（Device Flow）**——首次连接弹窗内给出「3 步向导」：一键打开 GitHub 创建 OAuth App 页，列出可复制的 `Application name / Homepage URL / Redirect URI` 和「勾 Enable Device Flow；取消 Expire user access tokens」；粘贴 **Client ID** → 「保存并获取验证码」→ GitHub 输入验证码即登录。**不需要 Client Secret**。
- **浏览器一键授权（可选，自用本地模式）**：在向导里展开「浏览器一键授权（可选）」，填入自己 OAuth App 的 **Client Secret**（只写，只存系统钥匙串，不写 `state.json`、不回显）并保存后，登录弹窗可切换到「在浏览器中授权 GitHub」——点按钮 → 系统浏览器 GitHub 授权页 → 点 **Authorize** → 自动回到 redcat。OAuth App 的 Redirect URI 设为 `http://127.0.0.1/`（host 用随机 loopback 端口，GitHub 允许 loopback 端口不同）；Authorization Code + PKCE(S256) + `state` 防重放。公开分发仍建议默认 Device Flow 或自有 OAuth relay，不建议把公共应用的唯一 Secret 打包分发。
- **发现流**：暖纸画布、208px 侧栏、居中胶囊搜索、`24h / 3d / 7d` 时间窗与语言筛选、首页频道下划线、四列瀑布流、图片封面或五套文字海报（薰衣草 / 奶油 / 薄荷 / 天空 / Notes）、可点击的爱心 Star 按钮（真实 Star / 取消 Star，点亮变红）、`+N` 胶囊、折角收藏。支持 **SSE 流式加载与渐进渲染**（`/api/github/discover/stream` 分段推送缓存与最新卡片，减少首屏等待），发现流 / README / AI 速读 / profile 均有本机持久缓存（`DefaultStateDir()/cache/github/`，15 分钟新鲜期 + 过期先显示再后台刷新 + 失败回退），个人资料 `/user` 与未读通知并行拉取，重启后首屏直接读缓存不再每次拉取。
- **GitHub AI 开关**（设置 → AI）：可关闭 GitHub 插件的大模型功能；关闭后详情页只显示本地规则速读，不调用模型，AI 日报不受影响。模型调用失败时详情页会显示实际失败原因并允许重试，失败回退仅缓存 2 分钟。
- **详情弹窗**：桌面 `height: min(760px, calc(100dvh - 7.5rem))`，左视觉舞台 + 右 440px 内容列，左上悬浮关闭，固定底栏在 1440×900 与 1280×700 均留在视口内。**AI 速读支持 SSE 流式输出**（`/api/github/analysis/stream`，覆盖 Claude CLI `stream-json` 与 OpenAI / Anthropic / Gemini 原生流式协议，标题/摘要/介绍/亮点随生成渐进渲染）+ README 纯文本 + 收藏 / 复制链接 / 外开。
- **个人区**：通知（未读与全部已读）、待审 PR、我的 PR、指派 Issue、仓库；GitHub OAuth Device Flow 登录，token 仅进 host 系统钥匙串，支持 `GITHUB_TOKEN` / `gh auth token` 兜底；可选 `repo` 权限。
- **本地优先**：主题、频道、时间窗、语言、locale、收藏、自定义强调色、AI 配置保存在 host `state.json` / `ai-providers.json`（原子写、`0600`）；页面不把业务状态放 localStorage。

### AI 日报插件
- 作为第一方功能插件注册 manifest 与路由，出现在工作台插件切换器、总览与命令面板，路由 `/api/plugins/digest*`。
- **多源并发聚合**（参考 Whale 日报流水线）：GitHub 搜索（热门/新仓库，复用 host 只读 GitHub 凭据避免匿名 403）、Hacker News（Algolia）、Hugging Face Daily Papers、arXiv、Simon Willison / HF Blog / OpenAI News / Latent Space Atom/RSS；默认窗口 HN 48h、GitHub 7d、arXiv 72h、博客 72h，单源失败只记 warning 不阻塞。
- **跨日去重与规则排序**：从近 7 天存档与 `plugins/digest/memory.json` 构建已推荐索引与 GitHub Star 快照（计算增速），按来源权重、关键词、时效、增速打分；候选不足时自动放宽去重并提示。
- **模型评审 + 综合撰写**：先让模型从候选中按约束筛选 10–14 条（≥5 来源、单源 ≤4、GitHub ≤50%，评审失败自动回退规则选择），再撰写结构化简报：`今日核心信号`（含「可借鉴」）、`值得关注的项目与论文`、`分领域动态`、`原始信息源索引`；项目与链接只接受候选池内的真实 URL，模型异常/超时/无 provider 时生成确定性降级日报并记录原因。
- **视图**：左侧按期号归档（按月折叠、上一期/下一期）、本周主题标签（点击跳到收录该主题的最新一期）、本期关键词筛选、来源筛选（全部 / GitHub / Hacker News / arXiv / 博客）、GitHub 项目卡片可点击 **Star**、晨报视图 / 原文（安全 Markdown 渲染，无 HTML 注入）切换、生成提示与规则降级横幅；保存模型配置后自动重建规则降级日报。
- 按日期原子存档（`0600`）到 `DefaultStateDir()/plugins/digest/digests/<date>.json`（含结构化字段与 Markdown 正文；旧版 highlights 存档读取时自动兼容），当前 Claude Code 与 `agy`（Antigravity ACP）已实测生成。
- **检查更新与一键更新**（设置 → 工作区）：启动后静默检查 + 手动检查 GitHub Releases（支持预览版），展示版本与更新说明；macOS 一键下载 DMG、校验 `SHA256SUMS.txt` 后原子替换并重启（与 Firefly 相同的备份 / 回滚 / 清隔离流程），非安装版或 Windows 提示前往发布页。

### 通用 AI 模块（不只给 GitHub 用）
业务功能只依赖 `internal/modules/ai` 的 `ai.Generator`（自由文本）或 `ai.JSONCompleter` / `ai.CompleteJSON`（结构化 JSON），传 `ai.Request{Task, System, Prompt, Locale, JSON}`；prompt 组装、provider 首选与回退、凭据、协议、超时与错误分类都由模块处理。详见 [docs/plugin-authoring.md](docs/plugin-authoring.md) 与 [.agents/skills/redcat-plugin/SKILL.md](.agents/skills/redcat-plugin/SKILL.md)。

- **CLI 提供商**（只做自动发现，不自动导入；设置里勾选「导入并启用」并保存）：
  - Claude Code：`claude -p --tools "" --no-session-persistence --output-format json`，prompt 走 stdin。
  - Codex CLI：`codex exec --skip-git-repo-check --ephemeral --sandbox read-only --color never --output-last-message <tmp> -`。
  - OpenCode：`opencode run --model <provider/model>`，沿用用户自己的 `opencode.json / opencode.jsonc`（provider、models、自定义 headers 都在 OpenCode 自己的配置里）。
  - Antigravity (`agy`)：通过 `agy acp` 的最小 **Agent Client Protocol** 客户端调用（initialize → session/new → 可选 session/set_model → session/prompt），只收集 `agent_message_chunk` 文本；客户端不声明 fs/terminal 能力、拒绝权限请求，不传 `--dangerously-skip-permissions`。已用本机已登录 agy 实测。
- **模型 API 提供商**（`GET/PUT /api/ai/providers`，配置保存于 host，Key 只进系统钥匙串）：
  - 协议：**OpenAI 兼容 Chat Completions**、**Anthropic Messages**（`x-api-key` + `anthropic-version: 2023-06-01`）、**Google Gemini `generateContent`**（`x-goog-api-key`）。
  - 可配 Base URL（选协议自动填默认值）、模型、API Key（只写，不回显）、自定义请求头（每行 `Name: Value`，最多 20 个；可覆盖默认 Authorization）。
  - **models.dev 目录（供应商优先）**：host 侧拉取 `https://models.dev/api.json`（客户端不能传 URL），ETag 复用、30 分钟 TTL、32 MiB 上限、`0600` 磁盘快照、过期回退；从 `npm` 与默认端点归一化出 300+ 模型供应商（协议 / 默认 Base URL / API Key 环境变量 / 模型列表）；设置页先选供应商自动填协议与 Base URL，再从其模型列表建议中选择；`GET /api/ai/catalog` 返回供应商摘要，`GET /api/ai/catalog?source=<id>` 返回单个供应商模型；仍保留「自定义」手动填协议与 Base URL。
- 首选失败/不可用时按顺序回退到其它已导入且可用的提供商；全部不可用则功能降级。
- 自定义路径、模型与首选都在 AI 设置弹窗中管理；单测用 fake 依赖/httptest，默认不调用真实模型。

## 快速开始

要求：Go 1.27+、Node.js 24+、pnpm 11。项目固定 MyGo `1.0.0-beta.14`。

```sh
pnpm install --frozen-lockfile
pnpm dev                                  # MyGo：Vite + 本地 host + 桌面窗口
pnpm build:web && go build -o .local/redcat ./cmd/redcat
.local/redcat                             # 桌面窗口（内嵌 SPA + loopback host + 一次性 token）
go run ./cmd/redcat --serve --addr 127.0.0.1:7788   # 只跑 host，打印带 token 的本地地址
```

打包：

```sh
pnpm exec mygo build -platform darwin/universal     # macOS build/darwin-universal/redcat-0.1.0.dmg（本地 ad-hoc）
pnpm exec mygo build -platform windows/amd64        # 需要 NSIS；Windows 产物主要由 CI 构建
```

macOS 已打包后安装到 `/Applications`（并把 LaunchServices 指向安装后的真实路径）：

```sh
chmod +x scripts/install-macos.sh
make install-macos            # 或 ./scripts/install-macos.sh --open
```

DMG 里已经带 `Applications` 快捷方式；请把 `redcat.app` 拖进 Applications 后再打开。直接从只读 DMG 里运行、弹出磁盘后再点旧图标会提示「应用程序 redcat 已不能再打开」；用 `make install-macos` 或拖入 Applications 即可避免。

## 配置

| 变量 | 作用 |
| --- | --- |
| `REDCAT_GITHUB_CLIENT_ID` | 已启用 Device Flow 的 GitHub OAuth App 公开 Client ID；未设置时可在登录弹窗回退到 `gh` / `GITHUB_TOKEN` |
| `REDCAT_GITHUB_TOKEN` / `GITHUB_TOKEN` | 可选 GitHub token（匿名搜索约 10 次/分钟）；只对当前进程生效，不落盘 |
| `REDCAT_STATE_DIR` | 覆盖 host 状态目录（默认 `os.UserConfigDir()/redcat`；含 `state.json`、`ai-providers.json`、`cache/models-dev.json`、`plugins/`） |
| `REDCAT_GITHUB_API_BASE` / `REDCAT_GITHUB_OAUTH_BASE` | 仅测试/企业代理时覆盖 GitHub API / OAuth 地址 |
| `REDCAT_LIVE_AGY` | 设为 `1` 才运行真实 `agy acp` 测试（`go test ./internal/modules/ai -run TestAgyACPGenerateLive`） |

- **Device Flow**：在 GitHub Developer settings 创建 OAuth App 并启用 Device Flow，然后导出 Client ID。默认申请 `read:user notifications`；勾选「读取私有仓库与私有通知」时额外申请 `repo`。Token 只由 host 写入系统钥匙串，不进入页面/URL/日志。
- **模型 API Key**：只由 host 写入系统钥匙串（`go-keyring`）；`GET /api/ai/providers` 只返回 `hasApiKey`。CLI 凭据由各 CLI 自己保管，redcat 不读取/保存。

## 开发与检查

```sh
make check            # 唯一门禁：typecheck + ESLint/i18n + build:web + gofmt + go test + go build
make lint             # ESLint + i18n check + golangci-lint
pnpm check:i18n       # zh/en key、占位符、UI 硬编码 CJK 检查
REDCAT_LIVE_AGY=1 go test ./internal/modules/ai -run TestAgyACPGenerateLive -v
```

```text
cmd/redcat/main.go          MyGo 桌面壳入口（mygo.config.ts main: "./cmd/redcat"）
internal/host/              loopback API、token gate、插件注册、状态、媒体/模型目录代理
internal/shell/             唯一导入 MyGo 的桌面壳代码
internal/modules/ai/        通用 AI 模块（providers / manager / request / api / cli / agy）
internal/modules/modelcatalog/  models.dev 拉取、归一化、缓存与过期回退
internal/modules/github/    GitHub 插件后端（发现、个人区、Device Flow、媒体、README、AI 速览）
internal/plugins/           插件 manifest/registry；github 与 ai-digest 插件
web/                        React 19 + Vite SPA（页面、I/O、i18n 词表、配色）
packages/ui/                纯展示包：tokens.css、DESIGN.md、组件与 hooks
docs/                       设计、计划、UI/UX、插件指南与截图
.agents/skills/             给编码代理的开发 skills（插件、UI/i18n/截图、AI provider）
```

## 开发插件 & 用 AI 接入功能

- [CONTRIBUTING.md](CONTRIBUTING.md) · [docs/plugin-authoring.md](docs/plugin-authoring.md) · [.agents/skills/redcat-plugin/SKILL.md](.agents/skills/redcat-plugin/SKILL.md) · [.agents/skills/redcat-ai-provider/SKILL.md](.agents/skills/redcat-ai-provider/SKILL.md)
- 外部可执行插件规范（0.3 草案，当前内置插件尚不走外部进程）：[docs/plugin-spec.md](docs/plugin-spec.md)
- 社区与安全：[SECURITY.md](SECURITY.md)、[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)、[SUPPORT.md](SUPPORT.md)、[MAINTAINERS.md](MAINTAINERS.md)、[CHANGELOG.md](CHANGELOG.md)

## CI 与 Release

- `.github/workflows/ci.yml`：push/PR 到 `main` 执行 `pnpm install --frozen-lockfile`、typecheck、ESLint + i18n 检查、golangci-lint、web build、gofmt 检查、Go 单测与 host build。
- `.github/workflows/release.yml`：
  - **push `main` / 手动 `workflow_dispatch`**：`scripts/release-version.mjs` 用 `package.json` 的 major.minor（当前 `0.2.0`）+ workflow run number 生成 `v0.2.<run>`（纯数字 semver，兼容 DMG 文件名与 Windows NSIS 版本资源），构建 macOS universal DMG 与 Windows amd64/arm64 安装器，扁平化产物后生成 `SHA256SUMS.txt`，自动创建一个 **pre-release** Release 并上传资产（不抢正式版的 Latest）。
  - **push `v*` tag**：要求 tag（去掉 `v`）与 `package.json`/`mygo.config.ts` 版本一致，构建相同资产并发布为正式 Latest Release（`v0.2.0` 走此路径，文档/截图等纯文档 push 已通过 `paths-ignore` 跳过预览构建）。
  - 发布前（若需正式版）把 `package.json`、`web/package.json`、`packages/ui/package.json`、`mygo.config.ts` 版本对齐并打 tag；本地自测可用 `pnpm exec mygo build -platform darwin/universal -version 0.2.77`。
- `v0.1.0`（2026-12-18）、**`v0.2.0`（2026-12-18，Latest）** 与最新预览版 **[`v0.2.12`](https://github.com/9Ashwin/redcat/releases/tag/v0.2.12)** 已发布；`main` 上每次 push 的预览版以 pre-release 形式出现在 Releases。下载页统一为 [Releases / latest](https://github.com/9Ashwin/redcat/releases/latest)。正式分发前仍应配置 Apple Developer ID 公证与 Windows 代码签名证书。

## 已知边界

- 外部进程插件 runtime、动态前端插件加载与完整“一切皆插件”仍属 0.3 计划；当前内置插件走 manifest + 路由注册，页面仍在 `web/src` 编译。
- 通用 AI 模块支持 `Locale` 与单次 `Timeout` 覆盖，但 GitHub README 速览与 AI 日报当前使用中文 host 提示词；英文界面下这两处 AI 生成内容可能仍为中文（heuristic 枚举已做英文显示映射）。UI 壳、标签、空态、错误与设置都已双语。
- README 展示清理后的纯文本，不执行 README HTML / 远程图片；完整 Markdown 渲染仍在后续。
- GitHub 写操作（Star/Clone/评论等）未开放；详情主按钮是「打开 GitHub」。
- Windows 安装器仅由 CI 构建，未在 Windows 实机验证；macOS 本地包为 ad-hoc 签名。
- `agy` 只用无 fs/terminal 能力的一次性 ACP 会话做只读分析；复杂工具型 Agent 会话不在本版范围。
- 浏览器一键授权当前走本地 OAuth App + 本地钥匙串保存 Client Secret（自用）；未用真实 GitHub Client Secret 走完整线上同意页，只通过 Go 单测的 mock OAuth/API 与本地 host 的 loopback 回调、取消分支、轮询状态端到端验证；公开分发需改用 relay / 后端保密或 Device Flow。

## 参与与许可

欢迎贡献！先读 [CONTRIBUTING.md](CONTRIBUTING.md)、[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)；安全问题按 [SECURITY.md](SECURITY.md) 私下报告。项目采用 [MIT](LICENSE)。

---

redcat 与 GitHub, Inc. 无关联。GitHub 及相关名称是其各自所有者的商标；redcat 标志为原创作品，见 [assets/logo](assets/logo/)。
