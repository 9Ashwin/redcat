<p align="center">
  <img src="assets/logo/mark-256.png" alt="redcat 小红猫" width="112" />
</p>

<h1 align="center">redcat · 小红猫</h1>

<p align="center"><strong>一个可插件化的桌面 GitHub 工作台。先把「刷 GitHub」做到最好，再让每个人把它改成自己的工作台。</strong></p>

> 状态：0.1 的首个纵切已经在 `main` 上跑通——MyGo 壳 + 本地 Go host + `@redcat/ui` + GitHub 发现流。完整 0.1 还差的项目见 [docs/plan.md](docs/plan.md)。设计与调研见 [docs/design.md](docs/design.md)，视觉与 UI/UX 基调见 [docs/ui-ux.md](docs/ui-ux.md)。

<p align="center">
  <img src="docs/screenshots/home-light.png" alt="redcat 发现页（浅色）" width="860" />
</p>
<p align="center">
  <a href="docs/screenshots/detail-light.png">详情抽屉</a> ·
  <a href="docs/screenshots/home-dark.png">深色</a> ·
  <a href="docs/screenshots/saved.png">收藏</a>
</p>

## 现在能做什么

- 按 24 小时 / 3 天 / 7 天、8 个频道、9 种语言筛 GitHub 新仓库，按 Star 排序；
- 瀑布流卡片、无限加载、搜索、骨架 / 空态 / 可读错误态；
- 右侧详情抽屉、折角收藏（本次会话）、`J/K` 移动、`Enter` 详情、`S` 收藏、`O` 外开、`Esc` 关闭；
- `⌘K`（Ctrl+K）命令面板、浅色 / 深色主题、三区 216px 侧栏 + 52px 顶栏的证据化版式。

还没有登录、关注 / 最新、跨重启持久化、媒体代理和安装包；这些是 [0.1 余下清单](docs/plan.md)，不是已完成项。匿名刷 GitHub 不需要登录。

## 想做成什么样

- **像刷信息流一样刷 GitHub**：三列瀑布卡片、按时间/语言/频道挑、收藏、关注、通知、PR、Issue 都在一个窗口里。
- **GitHub 是第一个主功能，不是应用本体**：页面、区块、数据源都是配置出来的；以后可以接 RSS、博客、书签……
- **可定制的工作台**：选数据源、改筛选、拼页面、调顺序，不用改代码。
- **插件化**：先做内置模块，再把稳定的数据源插件接口开放出去。
- **本地优先**：配置、缓存、收藏都在本机；凭据进系统钥匙串。

## 运行

要求：Go 1.27+、Node.js 与 pnpm 11。MyGo 是固定的 `1.0.0-beta.14`。

```sh
pnpm install
pnpm dev                 # MyGo dev：Vite 5173 + 本地 host 7788 + 桌面窗口
```

编译后的二进制和浏览器调试：

```sh
pnpm build:web
go build -o .local/redcat .
.local/redcat             # 打开桌面窗口
go run . --serve          # 只跑本地 host，会打印带 token 的地址
```

GitHub 匿名搜索限流是 10 次/分钟；`GITHUB_TOKEN=… pnpm dev` 可以提高额度。改完跑 `make check`。

## 技术方向

- Go + React；桌面壳用 MyGo（已定，WebView 模式）。
- 纯 Go host 拥有数据与状态，React 只是视图；本地 loopback API + SSE。
- 插件分档：内置模块 → 数据包 → 独立进程数据源插件（manifest + JSON-RPC/stdio）→ 沙箱面板（以后）。
- 插件契约见 [docs/plugin-spec.md](docs/plugin-spec.md)（v1 Draft）与 [spec/v1](spec/v1/)：manifest、JSON-RPC/stdio、Item 信封、能力与一致性用例。
- macOS 与 Windows 都是一等平台。

## 参与

0.1 仍在补：欢迎在 Issues 里拍砖，或从 [docs/plan.md](docs/plan.md) 里没打勾的小项开始。

## License

[MIT](LICENSE)

---

redcat is not affiliated with GitHub, Inc. GitHub, Invertocat and Octocat are trademarks of GitHub, Inc. The redcat mark is original artwork — see [assets/logo](assets/logo/).
