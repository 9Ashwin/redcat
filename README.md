<p align="center">
  <img src="assets/logo/mark-256.png" alt="redcat 小红猫" width="112" />
</p>

<h1 align="center">redcat · 小红猫</h1>

<p align="center"><strong>一个本地优先、可插件化的桌面 GitHub 工作台。先把「刷 GitHub」做到像刷小红书一样顺手，再让每个人把它改成自己的工作台。</strong></p>

<p align="center"><a href="README.en.md">English</a> · 简体中文</p>

> 状态：`0.1.0` 开发者预览。macOS 与 Windows 安装包由 GitHub Actions 的 tag 发布流水线构建；当前没有 Developer ID / 代码签名证书，安装包是未签名的预览构建。

<p align="center">
  <img src="docs/screenshots/home-light.png" alt="redcat 发现页（浅色）" width="920" />
</p>
<p align="center">
  <a href="docs/screenshots/detail-light.png">详情弹窗与 README 速读</a> ·
  <a href="docs/screenshots/home-dark.png">深色主题</a> ·
  <a href="docs/screenshots/saved.png">折角收藏</a> ·
  <a href="docs/screenshots/ai-settings.png">AI 工具设置</a>
</p>

## 现在能做什么

- **小红书式发现流**：暖纸色左侧栏、居中胶囊搜索、时间窗分段、语言下拉、频道红色下划线；四列瀑布流；README 图片封面经 host 白名单媒体代理；没有可用封面时生成带荧光笔划线的文字海报（薰衣草 / 奶油 / 薄荷 / 天空 / Notes 五套主题），不再把 GitHub 默认 OG 白卡直接铺进信息流。
- **卡片细节**：作者头像与用户名、爱心计数、图片右上 `+Star` 计数胶囊、品牌折角收藏签名；`+` 计数、收藏状态与主题写入 host 本地状态文件，重启继续。
- **双栏详情弹窗**：左侧 620px 视觉舞台 + 右侧 440px 内容栏；圆角卡片、左上悬浮关闭、作者条 + 深红主按钮、AI 速读、话题标签、README 与底部收藏/分享栏。
- **多种 GitHub 视图**：`首页 / 关注 / 最新 / 收藏`，以及 GitHub 个人区——`通知`（未读与全部已读）、`待审 PR`、`我的 PR`、`Issue`、`仓库`。
- **连接 GitHub**：OAuth Device Flow 作为正式登录入口（在弹窗展示一次性验证码、自动轮询、可选请求 `repo` 权限）；access token 只保存在 host 侧的系统钥匙串（macOS Keychain / Windows Credential Manager / Linux Secret Service）。也支持 `GITHUB_TOKEN` / `REDCAT_GITHUB_TOKEN` 环境变量和本机 `gh auth token` 兜底。
- **AI README 速读**：自动发现并导入本机已有的 **Claude Code CLI** 与 **Codex CLI**，复用它们各自已登录的账户；在侧栏「AI 分析工具」或 `⌘K` 中配置首选工具、启用开关、自定义可执行文件路径与模型。详情页按需调用 CLI 生成标题、摘要、亮点、标签与适用人群；失败或没有可用 CLI 时降级为规则速读。分析结果缓存 6 小时，README 缓存 15 分钟。
- **本地优先**：本地 Go host 持有业务状态（主题、频道、时间窗、语言、收藏、AI 工具配置），原子写入并限制为 `0600`；React 只负责视图。每个会话的 API 有一次性 token，Host 头只接受 loopback，媒体代理只允许白名单 HTTPS 来源、8 MiB 与图片类型。
- **键盘与无障碍**：`J/K` 或方向键移动、`Enter` 打开、`S` 收藏、`O` 外开、`/` 聚焦搜索、`⌘K / Ctrl+K` 命令面板、`Esc` 关闭弹窗；`aria-*`、骨架屏、空态、错误态与 `prefers-reduced-motion` 降级。

## 运行

要求：Go 1.27+、Node.js 24+、pnpm 11。项目固定使用 MyGo `1.0.0-beta.14`。

```sh
pnpm install
pnpm dev                 # MyGo dev：Vite + 本地 host + 桌面窗口
```

生产构建与浏览器调试：

```sh
pnpm build:web
go build -o .local/redcat ./cmd/redcat
.local/redcat             # 桌面窗口（内嵌 SPA + 随机 loopback 端口 + 一次性 token）
go run ./cmd/redcat --serve   # 只跑本地 host，打印带 token 的地址
```

开发桌面安装包：

```sh
pnpm exec mygo build -platform darwin/universal     # macOS：build/darwin-universal/redcat-0.1.0.dmg
pnpm exec mygo build -platform windows/amd64        # 需要 NSIS；macOS 上未安装 NSIS 时会跳过安装器
```

## 登录与配置

| 变量 | 作用 |
| --- | --- |
| `REDCAT_GITHUB_CLIENT_ID` | 已启用 Device Flow 的 GitHub OAuth App 的公开 Client ID；未设置时「连接 GitHub」弹窗会显示配置说明，并可回退到 `gh` / `GITHUB_TOKEN`。 |
| `REDCAT_GITHUB_TOKEN` / `GITHUB_TOKEN` | 直接提供 GitHub token（可选）；匿名搜索限流约 10 次/分钟，带 token 额度更高。 |
| `REDCAT_STATE_DIR` | 覆盖 host 状态目录（默认 `os.UserConfigDir()/redcat`；状态写在其中的 `state.json` 与 `ai-providers.json`）。 |
| `REDCAT_GITHUB_API_BASE` | 覆盖 GitHub API 地址（仅测试/企业代理时使用）。 |
| `REDCAT_GITHUB_OAUTH_BASE` | 覆盖 OAuth 地址（仅测试时使用）。 |

- **Device Flow 配置**：在 GitHub 的 Developer settings 创建 OAuth App，在应用设置中启用 Device Flow，然后把公开的 Client ID 放进 `REDCAT_GITHUB_CLIENT_ID`。默认申请 `read:user notifications`；在登录弹窗勾选「读取私有仓库与私有通知」时会额外申请 `repo`。Token 只在 host 侧落到系统钥匙串，不进入页面代码、URL 或日志。
- **CLI / 环境变量兜底**：host 依次尝试显式 token、系统钥匙串里的 Device Flow token、`gh auth token`。`GITHUB_TOKEN` 只对当前进程生效，不会被写入磁盘。
- **系统钥匙串不可用**（例如无桌面会话的 Linux）：登录仍会在本次 host 会话内生效，前端会给出提示；重新启动后需要重新登录。

## AI 分析工具

打开侧栏底部的「AI 分析工具」，或 `⌘K` → `AI 分析工具…`。

- 自动探测 `PATH`、`~/.local/bin`、`~/.cargo/bin`、`~/go/bin`、`/opt/homebrew/bin`、`/usr/local/bin` 中的 `claude` 与 `codex`；检测到即自动启用。
- 可配置首选工具（自动：先 Claude Code，再 Codex CLI）、分别启用/停用、自定义可执行文件路径与模型。
- 调用方式：
  - Claude Code：`claude -p --tools "" --no-session-persistence --output-format json`，prompt 走 stdin。
  - Codex CLI：`codex exec --skip-git-repo-check --ephemeral --sandbox read-only --color never --output-last-message <tmp> -`，prompt 走 stdin。
  - 两者都在临时目录里运行，优先使用已登录的本机账户；redcat 不读取或保存这些 CLI 的凭据、不启用工具执行。失败时按首选顺序回退，仍失败则展示规则速读并保留「刷新速读」重试。
- **README 读取**：通过 GitHub API raw README 读取（可含私有仓库，带 token 时使用当前登录），最多保存 60,000 字到响应中，超过时截断并提示。
- **分析缓存**：每个仓库的分析结果在 host 内存中缓存 6 小时；点「刷新速读」会强制重新调用 CLI。

使用前可先用 `claude auth status` 与 `codex login status` 确认两个 CLI 各自已登录。

## 开发与检查

```sh
pnpm typecheck           # web + packages/ui
pnpm lint                # ESLint 10 + typescript-eslint + React hooks 规则
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 --version # 或使用已安装的 golangci-lint
make lint                # pnpm lint + golangci-lint run ./...
make check               # typecheck + lint + build:web + fmt-check + go test + go build
```

前端 ESLint 配置在 `eslint.config.js`，Go lint 配置在 `.golangci.yml`（默认标准集合，加上 bodyclose、errorlint、misspell、modernize、noctx、unconvert、usestdlibvars）。`make lint` 需要本机已安装 `golangci-lint` v2.16.0 或更新版本。

```text
cmd/redcat/main.go          MyGo 原生壳入口（mygo.config.ts 的 main 指向这里）
internal/host/              loopback API、认证门、媒体/状态/上传路由、host 生命周期
internal/shell/             唯一导入 mygo 的桌面壳代码
internal/modules/github/    发现流、个人视图、Device Flow、媒体代理、封面解析、README、AI 分析
internal/modules/aicli/     Claude Code / Codex CLI 发现、配置持久化与调用
internal/plugins/           内置插件 manifest/registry：github 与 ai-digest
web/                        React 19 + Vite SPA
packages/ui/                tokens 与纯展示组件（卡片、海报、布局、搜索框、按钮）
docs/                       设计、计划、UI/UX 与截图
```

## CI 与 Release

- `.github/workflows/ci.yml`：push / PR 到 `main` 时在 Ubuntu 上执行 `pnpm install --frozen-lockfile`、类型检查、ESLint、golangci-lint、SPA 构建、`gofmt` 检查、Go 单测与 host 构建。
- `.github/workflows/release.yml`：推送 `v*` tag（或手动运行 `workflow_dispatch`）后构建：
  - macOS universal：`redcat-0.1.0.dmg`
  - Windows：`redcat-setup-0.1.0-amd64.exe` 与 `redcat-setup-0.1.0-arm64.exe`（在 Ubuntu runner 上使用 NSIS 生成）
  - 发布 job 汇总产物，生成 `SHA256SUMS.txt`，创建或更新 GitHub Release。
- **签名**：当前工作流没有配置 Apple Developer ID / 公证与 Windows 代码签名证书，产物为未签名预览版；正式分发前应补齐签名与公证 secrets。
- **Release 之前**：确认 `package.json`、`mygo.config.ts` 的版本与 tag 一致，例如 `0.1.0` ↔ `v0.1.0`。

## 已知边界

- GitHub 写操作（Star、Clone、评论等）尚未开放；详情页主按钮是「打开 GitHub」，收藏是本机书签。
- Device Flow 的可用性取决于 `REDCAT_GITHUB_CLIENT_ID` 是否配置；仓库不包含真实 Client ID。
- README 以清理后的纯文本呈现，不执行 README 中的 HTML，也不下载其中的远程图片；完整 Markdown 排版留待后续。
- AI CLI 的分析质量取决于本机已登录 CLI 的可用模型与配额；未安装或在离线环境时会显示规则速读。
- 0.1 的发布构建尚未在 Windows 实机验证；macOS 实机验证记录见 `docs/plan.md`。

## 参与与许可

欢迎在 Issues 里提建议，或从 [docs/plan.md](docs/plan.md) 里未完成的条目开始。项目采用 [MIT](LICENSE)。

设计细节见 [docs/design.md](docs/design.md)、[docs/ui-ux.md](docs/ui-ux.md)、[docs/plugin-spec.md](docs/plugin-spec.md) 与 [spec/v1](spec/v1/)。

---

redcat is not affiliated with GitHub, Inc. GitHub, Invertocat and Octocat are trademarks of GitHub, Inc. The redcat mark is original artwork — see [assets/logo](assets/logo/).
