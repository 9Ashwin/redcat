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
pnpm build:web            # 构建 web/dist
go test ./...             # Go host / GitHub module
go build -o .local/redcat .   # 原生壳（入口是根 main.go，MyGo CLI 约定）
pnpm dev                  # MyGo dev：Vite 5173 + host 7788 + 窗口
pnpm dev:web              # 只起 Vite
go run . --serve          # 只起 host，不打开 MyGo 窗口（调试用）；会打印 token URL
make check                # typecheck + build:web + gofmt + go test + go build 一次的收口
```

## 边界与约定

- 版式三区：`AppShellLayout` 的 sidebar / topbar / content / detail slot；左侧栏 216px，顶栏 52px，三列瀑布 `gap:16px`，详情右侧抽屉 520–600px。
- 入口在仓库根 `main.go`（MyGo CLI 以根包构建）；host 根包为 `internal/host`，只有 `internal/shell` 能 import MyGo。
- 字号 / 圆角 / 间距 / 颜色一律读 `@redcat/ui/tokens.css` 的语义变量（`--bg-*`、`--ink-*`、`--accent*`、`--radius-*`）。
- Light 优先、Dark 同级；`prefers-reduced-motion` 必须生效；数值用 `tabular-nums`。
- 收藏的「折角」是品牌签名细节：已收藏卡片显示 10–12px 折角，未收藏只在 hover 露轮廓。
- 组件里不硬编码色值，不把朱红铺满导航或卡片；同一屏至多 1 个实心朱红主动作。
- 外部数据源插件只返回统一 `Item` 信封和展示提示，不允许任意 HTML/CSS。

## 收口

改完至少跑 `make check`（= `pnpm typecheck`、`pnpm build:web`、`gofmt -l`、`go test ./...`、`go build -o .local/redcat .`）。改 canonical token / 插件契约时同步更新 docs。
