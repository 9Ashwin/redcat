# redcat 0.1 · 计划与现状

> 2026-12-18。真源：[设计](design.md) · [UI/UX](ui-ux.md) · [插件契约](plugin-spec.md)。
> 这里把「已经跑过的纵切」和「完整 0.1 还差什么」分开写；代码和检查命令不以计划代替验收。

## 已落地的 0.1 纵切

- **壳**：根 `main.go` + `internal/shell`（唯一 import MyGo 的包）。`pnpm dev` 实际生成并启动了 `redcat Dev` 窗口；生产路径为随机 loopback 端口 + 每次启动 token，`--serve` 可只跑 host 做浏览器调试。
- **host**：纯标准库 `internal/host`。`/api/health`、`/api/github/discover`、SPA fallback、`/api/*` token gate、Host 头 loopback 校验、静态资源缓存头、优雅关闭。
- **GitHub**：`internal/modules/github` 用 GitHub Search API 取「最近 24h / 3d / 7d 新建的仓库」，按 Star 排序；8 频道、9 语言、关键词搜索；匿名 + `GITHUB_TOKEN`；2 分钟内存缓存；限流 / 422 / 超时有可读错误码与中文错误态。
- **UI**：`@redcat/ui` 的 tokens（Warm Paper & Vermilion Deck，light/dark，reduced-motion 生效）、Button / Badge / Kbd / SearchField / Tabs / EmptyState / Skeleton / Toast、`AppShellLayout`、`DetailDrawer`、`FeedCard` / `FeedMasonry`、`useTheme`。
- **Web**：216px 侧栏、52px 顶栏、响应式瀑布流；频道 / 时间窗 / 语言筛选；搜索防抖；骨架 / 空态 / 错误态 / 无限加载；详情抽屉；右上折角收藏（会话级，带收藏页）；`⌘K` 命令面板；`J/K/Enter/S/O/Esc`；主题切换。
- **检查**：`make check` = `pnpm typecheck`、`pnpm build:web`、`gofmt`、`go test ./...`、`go build -o .local/redcat .`。本次还做了 1440×900 的 light/dark/detail/saved 浏览器截图检查、`pnpm dev` 实启，以及 `go build` 产物的生产窗口路径（随机 loopback 端口 + token gate + 内嵌 SPA）检查。

## 完整 0.1 还差（尚未完成）

- [ ] GitHub Device Flow 登录、token 进系统钥匙串，及 star / clone / 关注等写操作（当前匿名只读）。
- [ ] 侧栏的「关注」「最新」与关注源；目前只有推荐频道 + 时间窗 + 语言 / 搜索。
- [ ] 跨重启持久化：设置、收藏、数据缓存与数据目录（当前 theme / 收藏用 `sessionStorage`，卡片只缓存内存 2 分钟）。
- [ ] 图片 / 媒体代理与 SSRF 白名单（当前头像直连 GitHub 的 avatar URL）。
- [ ] CORS 与 CSP 收紧、SSE 失效信号尚未做（Host 头 loopback 校验与 API token gate 已做）。
- [ ] 瀑布流虚拟化 / 已知图片宽高的高度预估（当前是纯 CSS columns）。
- [ ] macOS 正式签名 / 公证 + Windows 安装包；两个平台各装一次的验收（当前只验证了 `go build` 与 macOS `pnpm dev` 窗口启动）。
- [ ] 0.3 才做：外部数据源插件 runtime（manifest、supervisor、JSON-RPC、能力同意）。规范草案已经在 `spec/v1/`。

## 轻量 harness

- `AGENTS.md`：真源入口、边界、workspace 命令与 UI/边界约定。
- `Makefile`：`make check`、`make build-web`、`make go-build`、`make serve`、`make fmt`。
- 本文件：计划与「没做完」的显式清单，避免把纵切当成整个 0.1。

## 下一批可独立开工的小项

1. 把 theme / 收藏 / 最近搜索放进 host 的数据目录（`internal/host` 的 state store + API）。
2. `/api/github/avatar` 媒体代理（只允许 GitHub avatar URL，做尺寸 / 类型 / 大小上限）。
3. 关注 / 最新频道：GitHub `stars:>…`、`pushed:>…` 的查询变体 + 频道配置化。
4. Windows：`GOOS=windows GOARCH=amd64 go build .` 的编译验证 → 安装包。
