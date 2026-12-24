# redcat 0.1 · 计划与现状

> 2026-12-18。真源：[设计](design.md) · [UI/UX](ui-ux.md) · [插件契约](plugin-spec.md)。
> 这里把已完成、仍待做与验证方式分开写；不以计划代替验收。

## 已落地（0.1.0 预览）

- **壳与入口**：根 `main.go` + `internal/shell`（唯一导入 MyGo 的包）。`mygo dev` 实际启动 `redcat Dev`；生产构建是内嵌 SPA + 随机 loopback 端口 + 一次性 token。`mygo build -platform darwin/universal` 已在 macOS 实机生成 `.app` 与 `.dmg`。
- **Host**：纯 Go 标准库 `internal/host`。包含 `/api/health`、发现流、个人区、媒体代理、Device Flow、`/api/state`、`/api/ai/providers`、README 与分析路由、SPA fallback、token gate、Host loopback 校验、静态缓存头与优雅关闭。
- **GitHub 模块**：
  - 发现流：home / latest / following 三种模式，24h / 3d / 7d 时间窗，8 个频道，9 种语言，关键词搜索；2 分钟响应缓存。
  - README 封面解析与 `PosterCover` 文字海报；默认 OG 白卡已从信息流移除。
  - 个人区：profile、通知列表、未读 / 可行动计数、单条已读、全部已读、待审 PR、我创建的 PR、指派 Issue、最近更新的仓库。
  - 媒体代理：GitHub 域名 / 路径 allowlist、HTTPS、重定向检查、图片类型检查、8 MiB 上限、24h 内存缓存。
  - 登录：OAuth Device Flow + `go-keyring` 系统钥匙串持久化；`GITHUB_TOKEN` / `REDCAT_GITHUB_TOKEN` / 本机 `gh auth token` 兜底。
  - AI 速读：自动发现本机 Claude Code 与 Codex CLI；偏好、启用、路径与模型可配置并持久化；README 读取（15 分钟缓存）与分析结果（6 小时缓存）；失败退回规则速读。
- **UI / UX**：暖纸画布 + 白色内容面 + 深红强调；编辑流式侧栏、居中胶囊搜索、时间窗分段、语言下拉、频道下划线 tab、四列瀑布流、图片 + 海报卡、爱心计数、`+Stars` 胶囊、折角收藏；双栏详情弹窗（左舞台 flex-1 / 右 440）、左上悬浮关闭、上下安全留白（底栏不贴边）；AI 速读、话题标签、README 与底栏；登录弹窗与 AI 工具设置弹窗。
- **状态与快捷键**：主题、频道、时间窗、语言、收藏、AI 配置跨重启保存；`J/K`、方向键、`Enter`、`S`、`O`、`/`、`⌘K`、`Esc`；骨架 / 空态 / 错误态 / 减少动效。
- **工程化**：
  - ESLint 10 + typescript-eslint + React hooks 规则：`pnpm lint`。
  - golangci-lint v2.16.0 + `.golangci.yml`（modernize、bodyclose、errorlint、misspell、noctx、unconvert、usestdlibvars）：`make lint`。
  - 新增 Go 单测：state store（原子写 / 权限 / 校验）、Device Flow（pending → authenticated、错误状态、未配置）、README / 分析解析与缓存、AI CLI 探测 / 配置 / 调用回退。
  - `.github/workflows/ci.yml`：类型检查、ESLint、golangci-lint、SPA 构建、`gofmt`、`go test ./...`、host 构建。
  - `.github/workflows/release.yml`：`v*` tag 或 `workflow_dispatch` 构建 macOS universal DMG 与 Windows amd64/arm64 安装器，汇总生成 `SHA256SUMS.txt` 并发布 GitHub Release。
  - 中文 [README](../README.md) 与英文 [README.en.md](../README.en.md) 互链。

## 验证记录

- `pnpm typecheck`、`pnpm lint`、`pnpm build:web`、`golangci-lint run ./...`（0 issues）、`go test ./...` 通过。
- 本地真实数据检查（host loopback + token）：`/api/github/profile`、通知、PR、Issue、仓库、发现流 home / following / latest 均返回有效数据；`/api/ai/providers` 探测到本机 Claude Code 2.1.352 与 Codex CLI 0.179.0 且均为已登录状态。
- 真实 AI 调用：Claude Code 与 Codex CLI 分别通过 host 的 README 分析接口返回结构化速读；无可用 CLI 时返回规则速读。
- 浏览器（1440×900）验证浅色 / 深色、发现流、详情弹窗、收藏与状态持久化。
- 详情弹窗自适应已实测：视口高度 720/700 时面板自动收缩（如 1280×700 下高 580、底部保留 40px 留白），右列内部滚动，底栏始终可见；弹窗不再使用 `h-full` 百分比高度。
- GitHub Actions 正式跑通：CI（`50246708533`）全绿；`v0.1.0` Release（`50246719360`）在 `de5b354` 基础上修复 Windows 安装器扁平化后重新打 tag 成功发布，资产 `redcat-0.1.0.dmg`、`redcat-setup-0.1.0-amd64.exe`、`redcat-setup-0.1.0-arm64.exe`、`SHA256SUMS.txt` 已下载并通过 `shasum -a 256 -c` 校验。
- 原生 `.app` 通过 DSH CUA 在 macOS 实机启动：AX 树确认 1440×900 窗口、左侧导航、居中搜索与发现流；`invoke`「关注」后加载出真实关注动态；打开「AI 分析工具」后确认 Claude Code 与 Codex CLI 均显示“已自动发现并导入”，随后关闭弹窗与窗口。CUA 窗口截图接口在该次 webview 上超时（`NATIVE_TIMEOUT`），视觉截图取自同一构建的浏览器版本。Windows 安装器仅由 CI 构建，未在 Windows 实机运行。

## 0.1 发布前仍需注意

- [ ] **Device Flow Client ID**：仓库不包含真实 OAuth App Client ID；需由维护者创建启用 Device Flow 的 OAuth App 并通过 `REDCAT_GITHUB_CLIENT_ID` 提供。发布版若希望双击即用 Device Flow，需要把该公开 Client ID 注入构建 / 随包配置（当前仅运行时环境变量）。
- [ ] **签名与公证**：Release 工作流当前生成 ad-hoc 签名的 macOS 包与未签名 Windows 安装器；正式分发前需配置 Apple Developer ID / 公证与 Windows 代码签名证书 secrets。
- [ ] **Windows 实机冒烟**：CI 构建 Windows amd64/arm64 安装器；尚未在 Windows 实机启动 WebView2 窗口、走登录与发现流。
- [ ] **README 呈现**：目前清理 Markdown 后以纯文本呈现，未做完整 Markdown / 图片渲染。
- [ ] **写操作**：Star / Clone / 评论 / 关注等 GitHub 写操作未开放；当前登录用于提高限额与个人区读能力。

## 后续（0.2+）

### 0.2 预览（`main` 分支，尚未发版）

- 入口迁到 `cmd/redcat/main.go`，MyGo 配置改为 `main: "./cmd/redcat"`；`make check` 与 `pnpm exec mygo build -platform darwin/universal` 已验证。
- Host 增加内置插件注册：`hostPlugins()` 注册 `github`（source）与 `ai-digest`（feature）两个 manifest 及各自路由；`/api/plugins` 返回列表。GitHub 与 AI 日报已走同一注册入口，但前端 GitHub 页面本身仍由核心 UI 渲染，尚未做到动态页面 loader 的“一切皆插件”。
- 新增 AI 日报插件（`internal/plugins/digest` + `DigestView`）：已升级为 Whale 风格研究简报——多源并发抓取、跨日去重/记忆/Star 增速、策略评分、模型约束评审、结构化综合（核心信号/项目与论文/分领域动态/来源索引）与确定性降级；按日期原子存档、按月归档、关键词与来源筛选、晨报/原文切换；侧栏「AI 日报」与命令面板入口。
- 模型提供商扩展：`opencode` CLI（`opencode run --model …`，沿用 opencode.json 的 provider/headers）、OpenAI 兼容 API（Base URL、模型、自定义请求头、API Key 存系统钥匙串，不回传/不落配置文件）；设置页可配置，支持首选与回退；Go 单测覆盖 API Key/headers/digest。
- 工作台壳子：左侧顶层插件切换（总览 / GitHub / AI 日报），GitHub 二级导航只在 GitHub 插件内显示；新增总览面板（账号、未读/收藏、模型可用性/首选/发现列表、今日 AI 日报、插件卡片、常用入口），默认启动进入总览，`⌘1` / 命令面板可到达。
- 模型提供商完整化：除 OpenCode CLI 与 OpenAI 兼容 API 外，新增 Anthropic Messages / Gemini 原生协议、`agy`（Antigravity）最小 ACP 客户端（真实已登录 agy 实测通过）、models.dev host 侧目录（ETag/TTL/32MiB/0600/stale，`/api/ai/catalog` + 设置页模型 datalist）。发现改为「只发现、不导入」，用户勾选导入/填写配置并保存后才启用；API Key 仍只进钥匙串。通用 AI 模块抽为 `internal/modules/ai`（`Request{Task, System, Prompt, Locale, JSON}`、`Generator` / `JSONCompleter` / `CompleteJSON`），GitHub 与 AI 日报只依赖窄接口。
- 界面与 i18n：Vera 风格 zh/en 词表、类型化 key、占位符检查与硬编码 CJK 检查（515 keys）；UI 壳、总览、侧栏、发现流、详情弹窗、登录/模型设置、AI 日报、命令面板全部双语；locale 持久化到 host state；总览英文截图。默认图标红 `#ff2347` 在浅/深色与折角/按钮/下划线/角标一致；新增自定义配色弹窗（6 预设 + 任意 hex + 对比色 + host state 持久化）。
- 文档与贡献：`packages/ui/DESIGN.md`、English `AGENTS.md`、English `CONTRIBUTING.md`、社区/安全/支持/维护者/CHANGELOG、Issue/PR 模板、Dependabot、`docs/plugin-authoring.md` 与 `.agents/skills/{redcat-plugin,redcat-ui,redcat-ai-provider}`。README/README.en 换成含总览、**打开的 GitHub 详情弹窗**、模型设置、AI 日报、英文界面的实机截图。
- README 按需翻译（参考 DSH 思考翻译插件）：新增 `internal/modules/translate` 与 `POST /api/translate`，默认 Bing 匿名机翻，可选 Google 或已配置模型；按空行与 UTF-16 上限分段并保留空白，片段级 7 天缓存（内存 + `cache/translate/translations.json` 0600），部分失败保留已完成片段，失败不自动切换 provider；详情弹窗 README 支持原文/译文切换、加载与失败重试，设置 → 翻译可持久化选择服务与目标语言（跟随界面 / zh-CN / zh-TW / en / ja / ko）。
- 已验证：`make check` 级别命令（typecheck、ESLint + i18n check、web build、gofmt、Go tests、golangci-lint、host build）通过；`/api/ai/catalog?source=anthropic` 按供应商返回 models.dev 模型列表；AI 日报经 agy 真实生成并存档；详情弹窗经 agy 真实 AI 速读；自定义配色经浏览器设置靛蓝 → 重载仍保持 → 恢复默认验证；中英切换验证。Windows 实机、外部云 API 真实调用与完整浏览器自动化回归仍未验证。
- 仍未落地：「一切皆插件」的动态前端页面 loader、外部可执行插件 runtime（0.3 草案）、完整 Markdown README 渲染、GitHub 写操作、GitHub/AI 日报的 AI 输出按 locale 切换（当前 host prompt 仍为中文）、Windows 实机验证与签名/公证。

- 外部数据源插件 runtime（manifest、supervisor、JSON-RPC、能力同意）；规范草案已在 `spec/v1/`。
- 把更多数据源（RSS、博客、书签）接到统一 Item 模型；可配置工作台页面。
- SSE 失效信号、流式 AI 速读、README 完整 Markdown 渲染与图片代理。
- 精细化图片尺寸提取与瀑布流高度预估 / 虚拟化。
- 星标 / 克隆等写操作与更完整的关注动态。
