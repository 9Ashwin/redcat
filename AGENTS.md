# redcat

redcat（小红猫）是一个可插件化的桌面 GitHub 工作台：Go host + MyGo WebView 壳 + React 19 / Tailwind v4 前端。项目处于 0.1 阶段。

## 先读真源

- 视觉与交互：[docs/ui-ux.md](docs/ui-ux.md)、[assets/logo/README.md](assets/logo/README.md)。改 UI 前先读它们；不要在组件里发明新的颜色、圆角或动效。
- 产品与架构：[docs/design.md](docs/design.md)。插件契约是规范性文本：[docs/plugin-spec.md](docs/plugin-spec.md) 与 [spec/v1/](spec/v1/)。
- 桌面壳已定 **MyGo**（不再用 Wails）；只有 `internal/shell` 可 import `github.com/egoist/mygo`。
- `packages/ui` 是纯展示层：不 import `web/` 的 API、路由或 store；不 fetch、不读写 localStorage、不订阅 SSE；只收 props、发回调。
- 不在仓库里写真实 token、个人路径、公司名或内部项目名。示例用中性占位。

## 命令

```sh
pnpm install              # 根 workspace（web + packages/ui）
pnpm typecheck            # 全 workspace TS
pnpm lint                 # ESLint（web/src + packages/ui/src）
pnpm lint:go              # golangci-lint run ./...（需要 v2.16.0+）
pnpm build:web            # 构建 web/dist
go test ./...             # Go host / GitHub module
go build -o .local/redcat ./cmd/redcat   # 原生壳（入口 cmd/redcat；mygo.config.ts main 指向它）
pnpm dev                  # MyGo dev：Vite 5173 + host 7788 + 窗口
pnpm dev:web              # 只起 Vite
go run ./cmd/redcat --serve   # 只起 host，不打开 MyGo 窗口（调试用）；会打印 token URL
make lint                 # pnpm lint + golangci-lint
make check                # typecheck + lint + build:web + gofmt + go test + go build 一次的收口
```

## 边界与约定

- 版式：`AppShellLayout` 的暖纸色 sidebar（208px、与画布同底色）+ 主区；发现页无顶栏，`DiscoverHeader` 负责居中胶囊搜索、时间窗 / 语言、首页频道下划线 tab；四列瀑布 `gap:20px`；详情是独立双栏弹窗（左侧 flex-1 舞台 + 右侧 440px，`max-h-[760px]`，上下保留安全留白，关闭按钮固定左上），不再使用旧 DetailDrawer。
- 卡片：图片封面或 `PosterCover` 文字海报（不再把默认 GitHub OG 白卡放进信息流）；作者行 + **Heart 爱心**计数；右上 `+N` 胶囊与折角收藏；侧栏账户入口显示头像 + 登录名，不使用「我 · 仓库」文案。
- 详情：AI README 速读 + README 纯文本清理；`PosterDetailModal` 内容是只滚动区域，左舞台用 `--bg-inset`，右列白底、`--accent` 主按钮、`--link` 话题标签；弹窗不得贴住视口底部。
- 入口在 `cmd/redcat/main.go`（`mygo.config.ts` 的 `main: "./cmd/redcat"`）；host 根包为 `internal/host`，只有 `internal/shell` 能 import MyGo。
- 字号 / 圆角 / 间距 / 颜色一律读 `@redcat/ui/tokens.css` 的语义变量（`--bg-*`、`--ink-*`、`--accent*`、`--radius-*`）。
- Light 优先、Dark 同级；`prefers-reduced-motion` 必须生效；数值用 `tabular-nums`。
- 收藏的「折角」是品牌签名细节：已收藏卡片显示深红折角，未收藏只在 hover / focus 露轮廓；点折角不触发打开卡片。
- 组件里不硬编码色值，不把深红 `--accent` 铺满导航或卡片；同一屏至多 1 个实心深红主动作；话题/文本链接用 `--link`。
- 本地凭据：Device Flow token 只进系统钥匙串（`go-keyring`，host 侧）；`GITHUB_TOKEN` 只作 env 兜底；不得写入日志、页面代码或提交进仓库。要求真实 Client ID 时用 `REDCAT_GITHUB_CLIENT_ID`，仓库不内置真实值。
- AI 工具：`internal/modules/aicli` 只发现/调用本机已登录的 `claude` / `codex`；prompt 走 stdin，Claude 禁用工具，Codex 用 `--ephemeral --sandbox read-only` 和临时目录；不得读取或保存 CLI 凭据。调用失败应退回规则速读而非阻断详情页。
- Host 状态：`state.json` / `ai-providers.json` 位于 `os.UserConfigDir()/redcat`（可用 `REDCAT_STATE_DIR` 覆盖），原子写、权限 `0600`；页面不依赖 localStorage / sessionStorage 存业务状态（sessionStorage 仅保留一次性 API token）。
- 外部数据源插件只返回统一 `Item` 信封和展示提示，不允许任意 HTML/CSS。

## 收口

改完至少跑 `make check`（= `pnpm typecheck`、`pnpm lint`、`golangci-lint run ./...`、`pnpm build:web`、`gofmt` 检查、`go test ./...`、`go build -o .local/redcat .`）。`make lint` 需要 `golangci-lint` v2.16.0+。改 canonical token / 插件契约 / 路由时同步更新 README、README.en.md 与 docs；新增 Go 行为配单测。CI 在 `.github/workflows/ci.yml`，tag 发布在 `.github/workflows/release.yml`。
