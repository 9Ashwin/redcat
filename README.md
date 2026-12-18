<p align="center">
  <img src="assets/logo/mark-256.png" alt="redcat 小红猫" width="112" />
</p>

<h1 align="center">redcat · 小红猫</h1>

<p align="center"><strong>一个可插件化的桌面 GitHub 工作台。先把「刷 GitHub」做到最好，再让每个人把它改成自己的工作台。</strong></p>

> 状态：设计阶段，还没有可运行代码。架构设计与调研见 [docs/design.md](docs/design.md)，视觉与 UI/UX 基调见 [docs/ui-ux.md](docs/ui-ux.md)。

## 想做成什么样

- **像刷信息流一样刷 GitHub**：三列瀑布卡片、按时间/语言/频道挑、收藏、关注、通知、PR、Issue 都在一个窗口里。
- **GitHub 是第一个主功能，不是应用本体**：页面、区块、数据源都是配置出来的；以后可以接 RSS、博客、书签……
- **可定制的工作台**：选数据源、改筛选、拼页面、调顺序，不用改代码。
- **插件化**：先做内置模块，再把稳定的数据源插件接口开放出去。
- **本地优先**：配置、缓存、收藏都在本机；凭据进系统钥匙串。

## 技术方向（暂定）

- Go + React；桌面壳用 MyGo（WebView 模式）。
- 纯 Go host 拥有数据与状态，React 只是视图；本地 loopback API + SSE。
- 插件分档：内置模块 → 数据包 → 独立进程数据源插件（manifest + JSON-RPC/stdio）→ 沙箱面板（以后）。
- 插件契约见 [docs/plugin-spec.md](docs/plugin-spec.md)（v1 Draft）与 [spec/v1](spec/v1/)：manifest、JSON-RPC/stdio、Item 信封、能力与一致性用例。
- macOS 与 Windows 都是一等平台。

## 参与

还在设计阶段。欢迎在 Issues 里拍砖；实现开始后会有 `good first issue`。

## License

[MIT](LICENSE)

---

redcat is not affiliated with GitHub, Inc. GitHub, Invertocat and Octocat are trademarks of GitHub, Inc. The redcat mark is original artwork — see [assets/logo](assets/logo/).
