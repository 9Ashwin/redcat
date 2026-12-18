# redcat（小红猫）设计：可插件化的桌面 GitHub 工作台

> 2026-12-18 · 设计 v0.1 + 实现落点
>
> 状态：首个 0.1 纵切已落地（MyGo 壳、本地 Go host、React 19 暖纸编辑流发现流、GitHub 个人区、Device Flow + 钥匙串、媒体代理、host 状态持久化、本地 Claude Code / Codex CLI README 速读、CI 与双平台 Release 工作流）。尚未完成项见 [plan.md](plan.md)。

**一句话**：一个以「刷」为主体验的桌面工作台。先把 GitHub 信息流做好，再把「看什么、怎么排、放在哪一页」交给用户和插件。

## 摘要（三色）

**已核验（2026-12-18 读数）**

- **MyGo 的「好用」有依据**：纯 Go、默认 `CGO_ENABLED=0`，同一台机器可以编 macOS / Windows / Linux；系统 WebView 之外还有可选的 GPU 自绘原生 UI；托盘、菜单、通知、全局快捷键、深链、单实例、签名更新（含增量更新）和安装包生成都在官方文档里。代价是**年轻**：2026-09-26 建仓，最新 `v1.0.0-beta.14`（12-17），尚未 GA；12-01 的 v0.11.0 有过 breaking change。
- **Wails v3 更成熟**：37,378★，v3.0.0（10-26）GA，最新稳定 v3.1.0（11-01），12-02 公告改为双周 minor；macOS/Linux 默认需要 CGO，跨平台编译要走 Docker；生态与已上线的应用更多。
- **四个先例没有「一键照抄」的通用插件方案**：magpie、Orca 有真正的插件系统，但都绑着自己的运行时和平台；T3 Code 明确不做通用插件（扩展走 ACP Registry、MCP Apps 和配置）；Cordis 是依赖注入式框架内核，DSH 的 Host/Client 双面插件值得学结构，但进程内插件并没有安全沙箱。

**推荐（可改）**

- **桌面壳：已定 MyGo（不再考虑 Wails）。** 双平台（macOS + Windows）＋一个人的开源项目，纯 Go 跨平台编译和少一层 C 工具链的收益很实在；我们的壳只需要 WebView 窗口、菜单/托盘、单实例、深链、通知、更新这很小一片 API。前提是 **Shell Firewall**（只有 `internal/shell` 导入 MyGo）、只用 WebView 模式、锁版本；实装遇到阻塞就只换 shell 包。
- **插件分档，先内置后外置。** 0.1 先把**内置模块 + 工作台配置**（页面 / 区块 / 数据源）做完整，内置 GitHub 模块也走同一套注册接口；0.3 再开放**外部数据源插件 = manifest + 独立进程 + stdio JSON-RPC + 宿主渲染卡片**。不做任意 React 组件注入，不做 in-process 动态加载，不把子进程叫作沙箱。
- **只借最小集**：Orca 的「贡献点 × 信任档位」「能力门 × 同意指纹」、magpie 的「apply / dispose + 设置 schema」、Cordis 的「可逆注册 + Host/Client 分工 + slot」。不抄 Orca 的 17 个贡献点和 42 个 host 方法，不抄 magpie 的共享 Bun 宿主，也不抄 Cordis 的 Node HMR。

**已拍板的 0.1 默认**

1. 外部插件首版是否只开放「数据源 + 动作」，UI 全由宿主渲染？（建议是；沙箱 iframe 面板有真实需求再加。）
2. 许可证用 MIT？（建议是，追随同作者其他个人项目的惯例；发布前定。）
3. 匿名可浏览发现流；登录用 GitHub Device Flow（OAuth App 公开 Client ID 通过 `REDCAT_GITHUB_CLIENT_ID` 注入），token 存在系统钥匙串。写操作（star / clone 等）留待下一小批。

## 0. v0.1 实现落点（2026-12-18）

- **发现流**：`internal/modules/github` 支持 `home / latest / following` 三种模式；home 走四组 GitHub Search 查询合并 + 频道过滤 + 缓存；latest 按 `created` 时间窗 + 最低 Star + `updated` 排序；following 读取 token 对应账户的 received events，筛选 Watch / Release / Create 事件并补齐仓库详情。
- **编辑层**：`editorial.go` 派生 hookTitle / summary / category / StarsPerDay；`cover.go` 抓 README 首个可用图片并拒绝 badge / svg / gif 噪声；没有图片时使用 `PosterCover` 生成海报，不再铺设默认 GitHub OG 卡片。
- **个人区**：`personal.go` 实现 `/user`、通知列表与未读统计、单条/全部已读、待审/我创建的 PR、指派 Issue、最近更新的仓库；全部需要 GitHub token，缺失时返回空结果与中文提示。
- **媒体代理**：`media.go` 只允许 GitHub 旗下 HTTPS 域名与限定路径，检查重定向、Content-Type、8 MiB 上限、24h/128 条内存缓存；前端 `mediaSrc` 统一转发。
- **登录**：`device.go` 实现 OAuth Device Flow（`/login/device/code`、`/login/oauth/access_token`），token 通过 `go-keyring` 落到系统钥匙串，服务端 `authToken()` 优先级为 env → keyring → `gh auth token`；可请求 `read:user notifications` 或附加 `repo`。
- **状态**：`internal/host/state.go` 原子写入 `state.json`（0600），保存 theme / channel / window / language / bookmarks；API 受每个会话一次性 token 与 loopback Host 校验保护。
- **AI README 速读**：`internal/modules/aicli` 自动发现 Claude Code 与 Codex CLI，提供 provider 配置（启用、首选、路径、模型）和带超时的调用；`readme.go` 读取并缓存 README；`analysis.go` 组合 README 与模型输出并缓存 6 小时，缺省或失败时退回规则速读。
- **桌面交付**：`mygo build` 生成 macOS universal `.app` / `.dmg` 与 Windows NSIS 安装器；GitHub Actions 的 `ci.yml` 做 lint + 测试 + 构建，`release.yml` 在 `v*` tag 上汇总资产、生成校验和并发布 Release。

## 1. 名字与定位

- 中文名：**小红猫**；英文与仓库名：**redcat**（`redcat`）。仓库：[9Ashwin/redcat](https://github.com/9Ashwin/redcat)。
- 英文名 **redcat** 是「小红猫」的直译（红 + 猫），中文昵称继续叫小红猫。这个名字并非唯一：npm 有 `redcat@10`，GitHub 上有 `aels/redcat`（328★ 的 AI red-team 项目）、redcat PHP 框架、`vhukze/redcat` 等同名项目，搜索辨识度差是已知代价；`9Ashwin/redcat` 仓库本身可用，靠副标题与清晰的 README 区分。本仓库与 GitHub 官方无关联。
- 英文定位：**A plugin-extensible desktop workbench for browsing GitHub.**
- GitHub 是第一个、也是 0.x 的主打数据源，但**不是应用本体**：host 只认 Page / Block / Item / Source 这些原语，GitHub 的全部逻辑在 `internal/modules/github`。

## 2. 桌面壳：MyGo（已定）

### 2.1 当天读数

| | Wails v3 | MyGo |
|---|---|---|
| 仓库年龄 | 2018-12 起 | 2026-09-26 起（约 3 个月） |
| 热度（2026-12-18） | 37,378★ · 454 open issues | 8,546★ · 198 open issues |
| 当前版本 | v3.0.0 GA（10-26）；最新稳定 v3.1.0（11-01）；nightly 到 12-16 | v1.0.0-beta.14（12-17）；未 GA |
| 发版节奏 | 双周 minor + nightly（12-02 公告） | 12-07 到 12-17 连续发了 beta.1 → beta.14 |
| 窗口 | 系统 WebView | 系统 WebView；另有 Go GPU 自绘 native UI |
| 编译 | macOS/Linux 需要 CGO；跨平台编要 Docker | 默认 `CGO_ENABLED=0`；一台机器编 macOS / Windows / Linux |
| Go 版本 | go 1.26 | Go 1.27.3+ |
| 打包 | DMG、MSIX、NSIS、Linux 安装包 | DMG、Windows installer、tar / deb / rpm / PKGBUILD |
| 更新 | `app.Updater` + GitHub Releases 等 provider | 签名更新 + 增量更新（delta） |
| 稳定依据 | semver、固定发版策略、v2→v3 迁移文档 | beta；v0.11.0（12-01）有 breaking change；文档快速补齐中 |
| 许可 | MIT | MIT |

### 2.2 为什么是 MyGo

1. **「好用」主要好在编译和交付**：没有 cgo；`mygo build -platform darwin/universal,windows/amd64,windows/arm64,...` 一条命令拿到各平台产物；打包、签名、公证、manifest、增量更新都有现成说明。对「macOS + Windows 都要」的独立项目，这比省几行 API 重要。
2. **它正好覆盖一个薄壳的需求**：窗口、菜单、托盘、单实例、深链、通知、全局快捷键、自动更新、文件关联。文档从 `architecture.md` 写到每个桌面 API，还有可运行的 app 测试替身。
3. **我们的 UI 仍然是 Web 技术**：MyGo 的「web 页面」模式就是系统 WebView；React / Vite / Tailwind 原样用。**0.x 不碰它的 `ui` 原生 UI**，也就不承担那部分的早期风险。
4. **Wails 不是差，只是没选**：它的社区、既有生产应用和 v3 的稳定节奏都更强；但默认 cgo + Docker 的跨平台路线，对无专职构建工程师的个人开源项目是实打实的摩擦。这里只保留它作为对照，不再作为计划中的退路。

### 2.3 护栏（比选题本身更重要）

- **Shell Firewall**：`internal/shell` 是唯一导入 MyGo 的包；`internal/host`、`internal/modules`、`internal/plugins`、`pkg/pluginapi` 全是纯 Go。换 shell 只改一个包。
- **只用 WebView 窗口一条路**：不依赖 `ui` / 原生 UI；只依赖窗口、菜单/托盘、单实例、深链、通知、更新六类 API。
- **锁版本**：pin `v1.0.0-beta.14` 与 Go 1.27.3；升级作为单独改动，先读 release notes 找 breaking change。
- **双平台冒烟**：每个版本在 macOS（arm64）与 Windows（amd64）实机拉起一个窗口、开一个 feed；Windows 要单独验证 WebView2 的运行前提和安装/卸载路径。
- **壳层仍需隔离**：虽然已定 MyGo，但只有 `internal/shell` 导入它，host 与前端保持框架无关；这是可测性和清洁边界，不再把 Wails 当作计划中的备选。

> 小提醒：MyGo 源码里的 `mygo.Use(mygo.Plugin{...})` 是**编译期**插件（官方 fetch / websocket 之类）的便利，不是我们的第三方插件系统，两者不要混为一谈。

## 3. 四个先例：插件怎样才不变成一团胶水

读法：2026-12-18 最新源码 + 仓库内官方文档，commit 为 magpie `main@2cf5f35e`、T3 Code `main@8ab6fe5`、Orca `main@6b58a840`，DeepSeek Harness（DSH）0.3.0-rc.2（vendored Cordis 4.2.0）。**只做了静态阅读，没有实际安装/运行插件。**

| 项目 | 有通用插件系统？ | 最值得借 |
|---|---|---|
| [magpie](https://github.com/yetone/magpie) | 有，两套 | 内置模块的 `Requires/Provides` 依赖图、apply/dispose、状态和设置 schema；第三方页面的 iframe 沙箱 |
| [T3 Code](https://github.com/pingdotgg/t3code) | 没有，明确拒绝 | ACP Registry 的「精确版本 + 校验和 + 按版本目录」；MCP Apps 的 iframe + permissions + 逐次审批 |
| [Orca](https://github.com/stablyai/orca) | 有，很全，但仍标 Alpha | 贡献点 × 四档信任、Host API 单一表、consent 指纹、contentHash 与回滚 |
| [DSH / Cordis](https://github.com/cordiverse/cordis) | Cordis 内核就是插件框架 | `inject` / Fiber 依赖驱动、`effect` 可逆注册、Host/Client 双面插件和 slot |

### 3.1 magpie：内置运行时很值得学，社区运行时不要照抄

- 两套同名东西：`plugins/` 下十几个 Go 包编译进二进制，由 `internal/pluginrt` 管；另一套是运行时安装的 npm / git / 本地目录插件，跑在一个 **共享的 Bun 宿主进程**里。
- 内置 `Manifest` 有 `ID / API / Requires / Provides / Apply / Disposes / Settings / Client`。`Reconcile` 先按依赖逆序 dispose 不再需要的提供者，再迭代 apply；状态有 `off/pending/active/failed/disposed`；一个插件失败不会炸掉其它；`InUse` 的插件强制开启。`Settings` 自动生成 JSON Schema 给窗口画表单并做服务端校验。
- 第三方页面是 `iframe sandbox="allow-scripts"` + 严格 CSP + 每次运行变化的 token + `magpie.permissions` allowlist；这是框架强制的。**但后端插件没有 per-plugin 隔离**，官方直说安装即信任。
- 借：内置模块的 manifest 依赖、apply 返回清理函数、失败原因可见、设置 schema 生成表单、页面沙箱。不借：共享 Bun 进程、npm/git 多套入口约定、社区插件没有 host API 版本握手。

### 3.2 T3 Code：不做通用插件，把扩展交给协议

- `CONTRIBUTING.md` 明确把 new provider 与 “extensions, plugins” 列为不受理；`ProviderDriver` 是内部接口，driver 是硬编码列表。**没有 T3 插件包 / manifest / 插件市场。**
- 真正接的扩展面是：**ACP Registry**（agent 清单 → 精确版本 npx/uvx/binary archive → `<home>/tools/<agent>/<version>/`，校验 SHA-256，有安装锁、后台更新、旧版本 prune）；**MCP servers + MCP Apps**（iframe `sandbox="allow-scripts allow-forms"`，刻意不给 `allow-same-origin`；permissions 映射到 `allow=`；工具范围限于来源 server 且服务端再校验；非只读工具、发消息、存文件都要逐次确认）；**workflows**（`~/.t3/workflows/*.ts` 同进程 `import()`，无沙箱，本地可信代码）；**主题 JSON/CSS**（有大小与数量上限、禁止远程资源）；**Custom Frontend**（整页替换，需要 Trust 与指纹校验）。
- 借：ACP Registry 那个很小的 manifest 字段集；按版本目录 + 精确版本 + 校验和；MCP Apps 的「iframe 沙箱 + 能力声明 + 服务端校验 + 逐次审批」；声明式 → 可信脚本 → 整页替换的分层。不要借「workflows 在主进程无隔离运行」当插件模型。

### 3.3 Orca：最完整的样本，也最该克制地抄

- 真正的平台级插件系统，但官方标注 **Alpha**：`orca-plugin.json` v2、17 个贡献点（data / declarative / sandboxed-ui / trusted-worker 四档）、Host API 1.10 共 42 个方法、独立 worker 进程（默认 5 个、idle 5 分钟回收、2s 优雅退出）、sandboxed `<webview>` 面板与自定义编辑器、Git catalog + `contentHash` + 回滚、consent 指纹。
- 值得抄的骨架：**先定「贡献点 × 信任档位」**；**Host API 用一张表作单一真源**（method → since / capability / 读写 / surfaces / 参数 schema），desktop、serve、relay 共用一个 deny-by-default 的 gate；**consent 指纹**覆盖 capabilities、执行档、入口与内容 hash，升档/加权限要重新同意；更新默认不放过权限增长；安装 staging → 原子发布 → 保留一个回滚；catalog 用 Git 仓库，release 锁 commit + contentHash + 最低 host 版本。
- 不该照抄的：17 个贡献点、42 个方法、17 种 catalog 类型的完整表面。**当天官方目录 46 个插件里 39 个是纯 data**，社区 1174 个里 877 个是 trusted-worker（拥有完整本机 Node 权限）。先用小型的最小集把生态跑起来，而不是先造一个平台。
- trusted-worker 是独立进程、**不是 OS 沙箱**；sandboxed 是 UI / 文件 / 网络的隔离，也不等于安全审计。

### 3.4 DSH / Cordis：可逆注册 + 双面插件

- Cordis 的模型：`Context` 上按名字取 `Service`，插件用 `inject` 声明依赖（缺服务就 pending，提供者出现/更换就自动激活/重载，消失就自动卸载）；`apply(ctx, config)` 可以是 async；`ctx.effect(...)` 把注册与清理函数绑定到 Fiber；事件有 emit / parallel / serial / bail / waterfall 五种分发。`Config` 用 schema（DSH 用 Schemastery）在激活前校验。
- 靠名字注入服务、依赖驱动启停，比手写初始化顺序可靠；`ctx.isolate` / scope 管的是依赖与注册的归属，**不是安全边界**。
- DSH 在 Cordis 上加了：profile → bundle → patch 的组合（`dsh.bundle.patch` 插入 loader row）；**Host/Client 双面插件**（同一个 npm 包包 `dsh.client` 与 `./client`，Client 是另一棵 Cordis 树，通过 slot 注册 UI）；Host 注册 projection，Client 通过类型化 view 读；写操作用已认证 RPC；`dsh.context` 这样的第三方包正是同包双面加载。
- 借：可逆注册（每个注册都带 cleanup）、服务依赖驱动激活、Host 持数据/密钥、Client 只拿视图与命令、slot 注册 UI。不要借：Node ESM loader 式 HMR、`!!js` 可执行配置、多层 patch 整块替换、把 scope/`node:vm` 当安全沙箱。上游 Cordis master 已迁到 `Component`/`ctx.use()`，与 DSH vendored 4.2.0 的 `ctx.plugin()` 命名有漂移，不要照抄命名。

### 3.5 四条共同结论

1. **内置模块和第三方插件要分开。** 所有四个项目里，最稳定、最能体现产品质量的都是编译进来的那一层；mature 的插件系统也只把少量高价值能力开放出去。
2. **最小的可靠单元是**：一个可列举的贡献点 + 生命周期（初始化 / 运行 / 清理）+ 配置 schema + 一个**默认拒绝**的能力表 + 同意记录。
3. **UI 扩展分档**：宿主渲染（声明式字段 / schema）→ 沙箱 iframe（受控 bridge）→ 直接在主 React 树里跑组件。越往后风险越大；Orca 也只给 sandboxed-ui 一套受控 API，而不是任意 React。
4. **隔离不能靠命名**：DSH 的 scope、Node 的 vm、iframe 都不保护后端；真实隔离要靠进程/OS 沙箱或 WASM。独立子进程只能隔离崩溃、依赖和版本，不等于能安全运行恶意代码。

## 4. 产品模型：把「刷」变成可拆装的工作台

首屏仍然是信息流：三列卡片瀑布、左侧导航、顶部搜索 + 时间窗 / 语言 / 频道，点开是详情。不同的是底下不写死 GitHub。

| 名词 | 是什么 | 谁来提供 |
|---|---|---|
| **Workspace** 工作台 | 一份用户配置：页面、启用的模块、主题、语言 | 用户 / 默认模板 |
| **Page** 页面 | 侧栏里的一个入口 + 一条路由 | 内置预设或用户自建 |
| **Block** 区块 | 页面里的一段：瀑布流、列表、统计条… | 宿主提供的版式 |
| **Item** 条目 | 统一的内容信封：标题、摘要、图、作者、标签、指标、时间、动作 | Source 返回 |
| **Source** 数据源 | 产生条目、支持分页查询 | 内置模块（GitHub、RSS…）或外部插件 |
| **Action** 动作 | 对一个条目或全局可执行的事 | 数据源声明；宿主执行或转交 |

**默认工作台**由 GitHub 模块自带一组页面：首页 / 关注 / 最新 / 收藏 / 通知 / 待审 PR / 我的 PR / Issue / 我的仓库。用户可以隐藏、排序、复制，然后自己拼新页面。

```yaml
schemaVersion: 1

pages:
  - id: home
    title: 首页
    blocks:
      - type: feed
        source: github
        title: GitHub 飙升
        query: { view: trending, window: 24h, channel: 推荐 }
        layout: masonry

  - id: ai-radar
    title: AI 雷达
    blocks:
      - type: feed
        source: github
        query: { view: search, q: "topic:ai stars:>500", window: 7d }
      - type: feed
        source: rss
        query: { feed: simonwillison }
```

- `workbench.yaml` 是**单一真源**。设置界面写它，高级用户可以直接编辑，导出/导入一页就是分享一小段 YAML；改配置不需要改代码。
- 每个 Block 的 `query` 由对应 Source 的 JSON Schema 约束，界面从 schema 自动生成表单。
- 宿主拥有排序、缓存、图片代理和用户反馈（赞 / 藏 / 不看 / 已读）；Source 只返回条目。这样任何 Source 都能受益于一致的 feed 体验。
- GitHub 的一等能力原样保留：时间窗、语言、频道（推荐 / AI / 效率 / 桌面 / 前端 / 后端 / 工具 / 其他）、搜索、收藏、关注、通知、PR / Issue、star / clone。0.x 不要求把每一个都做完，但数据模型不能挡路。

## 5. 架构

### 5.1 一张图

```text
            ┌────────────── 桌面壳（MyGo） ──────────────┐
            │ 窗口 · 菜单/托盘 · 单实例 · 深链 · 通知 · 更新 │
            └─────────────────────┬───────────────────────┘
                                  │ 打开本地 SPA（随机 token）
            ┌─────────────────────▼───────────────────────┐
            │ Host（纯 Go，可 headless 启动与测试）          │
            │ 配置 · 模块/插件注册表 · 调度器 · 缓存 · 凭据  │
            │ 媒体代理 · 能力门 · 127.0.0.1 HTTP + SSE       │
            └──────────┬────────────────────────┬──────────┘
                       │ 编译进来                 │ 子进程，stdio JSON-RPC
            ┌──────────▼──────────┐  ┌──────────▼────────────┐
            │ 内置模块             │  │ 外部数据源插件          │
            │ github · rss · …    │  │ plugin.json + 可执行文件 │
            └─────────────────────┘  └───────────────────────┘
                       ▲
            ┌──────────┴──────────────────────────────────┐
            │ React SPA（内嵌 dist）                        │
            │ 宿主组件 · Block · 主题 token · 命令面板       │
            └─────────────────────────────────────────────┘
```

### 5.2 Host 是状态所有者，React 只是视图

- **本地 API 走 loopback**（`127.0.0.1` 随机端口，每次启动随机 token，拒绝跨源、校验 Host 头，只读 + 命令 + SSE 失效事件）。这样壳可以换、host 可以 `httptest` 单测、headless 可以跑、前端能在浏览器里调。
- 壳只负责「开一个 WebView 窗口指向本地 SPA」和系统集成；不承载业务。
- 前端不碰本地文件、不拿 GitHub token；所有写操作都经 host 的 HTTP API。token 放系统钥匙串，不进 `localStorage`，不进日志。
- SSE 只发失效信号（例如「这个 source 有新数据」），由前端重新取快照；否则统一轮询就可以了，别先造事件总线。
- 长列表用虚拟化；瀑布流要按已知的图片宽高估算卡片高度，避免抖动。

建议的仓内边界：

```text
main.go              入口（MyGo CLI 的根 main 包约定）
internal/shell/      唯一 import MyGo 的包：窗口 / 菜单 / 托盘 / 深链 / 更新
internal/host/       配置、本地 API、调度器、缓存、凭据、能力门
internal/modules/    内置模块（github、rss、…）
internal/plugins/    manifest、校验、子进程 supervisor、JSON-RPC
pkg/pluginapi/       稳定的 wire 类型：Item、Query、Action、错误码（SDK 引用）
web/                 React SPA（路由、数据获取、模块的前端逻辑）
packages/ui/         @redcat/ui：纯展示设计系统（tokens + 原语 + 壳骨架 + feed 原语）
examples/plugins/    插件样例
docs/
```

### 5.3 插件档位：先窄后宽

| 档 | 形态 | 能做什么 | 何时做 |
|---|---|---|---|
| **A 内置模块** | 和仓库一起编译的 Go 包；前端组件在宿主 bundle 里 | 完整的一等功能（GitHub） | 0.1，先做 |
| **B 数据包** | JSON / YAML | 页面模板、频道/筛选预设、主题（纯数据，schema 校验） | 0.2 |
| **C 数据源插件** | `plugin.json` + 独立进程，stdio JSON-RPC | sources、actions、settings | 0.3 |
| **D 沙箱面板** | iframe + CSP + postMessage bridge | 自定义面板 / 小工具 UI | 有需求再做 |
| — | 主进程内任意代码（Go `.so`、React 组件） | — | **不做** |

- **A 档不等于是假插件**：内置模块也按 `Module{ID, Register(ctx)}` 注册，注册返回 cleanup，并能声明它提供的 source/action/page 预设。以后开放给外部的契约就是这套接口的线上形状。
- **B 档无代码**：主题、预设、模板是 schema 校验的数据，才能「一键装、自动更」是安全的。
- **C 档需要用户同意**：下列契约 v1 固定，不急着加贡献点。
- **D 档**：只给「确实不能用宿主组件表达」的 UI；iframe 用唯一 origin、每运行 token、窄 `postMessage`、CSP 默认 `'none'`；后端仍是 C 档的进程。做它之前先问一句是不是只需要一个 schema 控件。

### 5.4 外部数据源插件的最小契约（C 档，草案）

**规范性文本**：[plugin-spec.md](plugin-spec.md)（Draft 0.1）；机器可读的 Schema：[spec/v1/plugin.schema.json](../spec/v1/plugin.schema.json)、[item.schema.json](../spec/v1/item.schema.json)。下面只是摘要。

`plugin.json`：

```jsonc
{
  "schemaVersion": 1,
  "id": "dev.example.rss",
  "name": "RSS 订阅",
  "version": "0.1.0",
  "description": "把 RSS / Atom 订阅接入信息流",
  "host": ">=0.3.0 <1.0.0",
  "apiVersion": 1,
  "entry": "./rss-plugin",
  "contributes": {
    "sources": [
      { "id": "rss", "title": "RSS 订阅", "configSchema": "./rss.schema.json" }
    ],
    "actions": [{ "id": "refresh", "title": "刷新" }]
  },
  "capabilities": ["http:fetch", "storage:own", "notifications:show"]
}
```

- **发现**：用户把插件文件夹放进用户数据目录，或在应用里「从文件夹安装」；host 校验 manifest（id 格式、host 版本范围、apiVersion、贡献点、schema）。0.x 不做中心化市场，不做 npm。
- **启动**：host 以子进程方式拉起 `entry`，cwd 为插件自己的数据目录；stdin/stdout 按行 JSON-RPC 2.0（`initialize` → `source.query` / `action.invoke` → `shutdown`）；stderr 是日志。协议版本用 `apiVersion`（整数、只加不改）。第一个 SDK 是 Go，其它语言照 JSON 说也接得上。
- **分页**：`source.query({ source, query, cursor, limit }) → { items, nextCursor? }`；`cursor` 对宿主不透明。条目用统一信封，宿主渲染卡片；插件可给「封面图、强调色、指标」这类展示提示，但不能传 HTML。
- **配置**：源级配置以 JSON Schema 声明，宿主生成表单并校验；宿主保存配置，初始化时交给插件。加新字段不需要发新前端。
- **记录**：安装时存 version + content hash + 同意的 capability 指纹；升级换 hash 要重新同意；保留一个回滚版本；用户随时 disable / 卸载。
- **失败**：握手超时 → 该插件标 failed 带原因、其它继续；查询超时 → 该 Block 显示可重试错误；崩溃 → 有界重启，连续失败就停；绝不因为一个插件卡死整个窗口。

### 5.5 权限、同意与「不要假装有沙箱」

- Host API 只用**一张表**描述：method → since / capability / 是否写操作 / 参数与返回值 schema。能力门在 host 里（deny by default），前端只负责显示。默认能力先只留三类：`http:fetch`、`storage:own`、`notifications:show`；再加上宿主转交的 `openExternal`（必须用户手势）。
- 安装前用大白话展示：联网到哪些域名、读自己的哪些数据、会不会发通知、是否有写操作；**权限增长要重新同意**（consent 指纹 = 能力 + 档位 + 入口 + 内容 hash）。
- **C 档插件是可信代码**：独立进程只为崩溃、依赖和版本隔离；它仍以你的用户身份运行。安装就等于信任作者。这句话要写在插件文档和安装页里。
- 明确的字段：`http:fetch` 走宿主代理时可以按域名 allowlist 拦；但这不阻止插件自己发请求。想要把恶意代码也关住，得走 OS 沙箱或 WASM——那是以后的话题，0.x 不宣称。
- 第三方永远不进主 React 树。D 档的 iframe 不给 `allow-same-origin`、限制 `allow=`、CSP 默认拒绝，经过 bridge 才能请求宿主；宿主服务端再校验一次能力，不能只信前端。
- 不提供「安装脚本 / postinstall」。插件目录直接可读，源码可审查；`contentHash` 是完整性校验，不是作者签名。

### 5.6 明确不做（0.x）

- 不做插件市场、评分、付费，不做默认自动更新代码插件。
- 不用 Go `plugin.Open`：它不支持 Windows，要求工具链/build flags 完全一致，加载后不可卸载；Go 官方文档自己推荐用 IPC 作为替代。
- 不把 Node / JS 运行时塞进桌面壳；不做 Cordis 式泛化事件/DI 内核。
- 不为了「像插件系统」先造 17 个贡献点；v1 只有 sources、actions、settings 三项。

### 5.7 `@redcat/ui`：一个纯展示的 UI 包

`packages/ui`（包名 `@redcat/ui`）是和 `web/` 同一 pnpm workspace 的 React 19 + Tailwind v4 包，负责「长什么样、排版和交互手感」；**不负责数据**。设计原则是语义 token + 纯展示组件，这里只服务信息流风格的工作台。

- **硬边界**：不 import API client、路由或领域 store；不出现 `/api/*`；不 `fetch`、不读写 `localStorage`、不订阅 SSE。只接收 props、发回调。数据获取、排序、查询组装、模块和状态都在 `web/`。
- **视觉与 UI/UX 基调**（详表见 [docs/ui-ux.md](ui-ux.md)）：整体视觉直接从亮红猫脸标志生长——**暖纸白底（`#F7F6F3`）/ 深岩炭底（`#0F1012`）+ 纯净卡片面 + 克制深红强调（统一为图标红 `#FF2347`，文本链接用深红 `#D11433`）+ 12px/8px 利落几何圆角 + 右下折角收藏微隐喻**。大面积界面保持中性平静，避免整屏泛红与装饰噪音；卡片以 1px 细描边与稳定 16px 网格立住层次，详情走右侧滑入抽屉不丢浏览上下文。
- **包内四层**：
  - `tokens.css` — 语义 token 的唯一真源：surface / ink / border、accent（redcat 的红）、语义状态色、radius、motion、类型与间距。默认 light + `data-theme="dark"`；组件里不许写死色值。
  - 基础组件 — Button / IconButton、Input、SearchField、Badge / Tag、Tabs、Switch、Tooltip、Popover、Dialog / ConfirmModal、Toast、Skeleton、EmptyState、ScrollArea 等。
  - `AppShellLayout` — 只提供命名 slot（rail / sidebar / topbar / content / detail drawer）的骨架，不内置路由。
  - feed 原语 — `FeedMasonry`（按已知图片宽高定高，避免抖动）、`FeedCard`、`FeedMedia`、`StatRow`、`DetailDrawer`、`FilterBar`、`ChannelTabs`。把 Item 信封映射成 props 的活留给 `web/` 里的模块。
  - 通用 hooks — `useTheme`（DOM 的 data-theme 映射）、`useKeybinding`、`useMediaQuery`；不属于这个包的 hook 不放进来。
- **使用方式**（沿用本仓已验证的 workspace 约定）：`"@redcat/ui": "workspace:*"`；在 `web` 的 CSS 里 `@import "@redcat/ui/tokens.css";` 并让 Tailwind 扫描 `packages/ui/src` 源码；0.1 直接导出 TS 源码（内部包，不发 npm），先不增加构建步骤和 Storybook——用一个 dev-only playground 页面检查 light/dark、键盘与各状态。
- **纪律**：共享原语先进 `packages/ui`；带业务语义的（Repo、Issue、频道等）留在 `web/` 的模块里。加一条架构测试/ESLint 规则守卫「`@redcat/ui` 零 API 导入、零硬编码色值」。键盘可达、焦点管理、`aria-*`、`prefers-reduced-motion` 与对比度是基础件的完成条件；Markdown 由 app 先 sanitize 再交给展示件。

## 6. 路线图

| 版本 | 交付 | 完成标志 |
|---|---|---|
| **0.1 能刷** | MyGo 壳（WebView）+ host loopback + React SPA；`@redcat/ui` 的 tokens、原语、壳骨架与 feed 原语；GitHub 模块：瀑布流、详情、时间/语言/频道筛选、搜索、收藏、关注/最新；匿名可读；直连 GitHub API（不经 `gh` CLI）；本地缓存 + 图片代理；macOS、Windows 打包 | 两个平台各装一次，未登录也能刷；刷新和翻页不卡；断网有可读的错误态；组件里无硬编码色 |
| **0.2 能改** | `workbench.yaml` + 页面/区块编辑器（增删、排序、选 source、schema 表单）；内置 RSS / 另一个小 Source 验证不是 GitHub 特例；页面导入导出；命令面板 | 不改代码就能拼出一个「AI 雷达」页；内置模块全部走同一个 Module 接口 |
| **0.3 能插** | 外部数据源插件 API v1（[plugin-spec.md](plugin-spec.md)）：manifest 校验、子进程 supervisor、JSON-RPC、配置 schema、能力同意、失败隔离；示例 RSS 插件 + Go SDK + `redcat plugin check/test`；手动从文件夹安装 | 外部作者只看规范就能写一个 source 插件并通过一致性测试；装一个示例插件、关掉它，应用其余部分不受影响 |
| **1.0 能发** | 签名 + 公证的 macOS 包、Windows 安装包、应用内更新；键盘导航与无障碍；崩溃/日志；发布页和贡献指南 | 第二个人能照文档从零写一个 source 插件；升级不丢配置与收藏 |

**0.1 先要补的工程债**（相对一个只能看自己文件的本地原型）：GitHub 登录与 token 存放、直接 API 的限流与缓存、数据目录、日志与错误上报的最小边界、macOS/Windows 两端的 WebView 差异、媒体代理的 SSRF 白名单。AI 摘要可以作为可选 provider，默认降级到启发式；不要让 AI 成为能看 feed 的前提。

## 7. 核验方法与来源

- 星标、issue 数、版本号均为 **2026-12-18（Asia/Shanghai）** 的 GitHub API 读数，会变动。
- 插件先例是**源码 + 官方文档静态阅读**（未安装/运行插件）；行号与行为以文中 commit 为准，上游可能已变。
- 主要来源：
  - Wails：[repo](https://github.com/wailsapp/wails) · [v3.1.0 release](https://github.com/wailsapp/wails/releases/tag/v3.1.0) · [2026-12 月报](https://github.com/wailsapp/wails/blob/master/docs/mpress/content/blog/monthly-update-december-2026.md) · [发版政策](https://github.com/wailsapp/wails/blob/master/docs/mpress/content/contributing/release-policy.md) · [updater](https://github.com/wailsapp/wails/blob/master/docs/mpress/content/guides/updater.md) · [跨平台构建](https://github.com/wailsapp/wails/blob/master/docs/mpress/content/guides/build/cross-platform.md) · [macOS 打包](https://github.com/wailsapp/wails/blob/master/docs/mpress/content/guides/build/macos.md)
  - MyGo：[repo](https://github.com/egoist/mygo) · [v1.0.0-beta.14](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.14) · [architecture](https://github.com/egoist/mygo/blob/main/docs/architecture.md) · [distribution](https://github.com/egoist/mygo/blob/main/docs/distribution.md) · [updates](https://github.com/egoist/mygo/blob/main/docs/updates.md) · [frontend](https://github.com/egoist/mygo/blob/main/docs/frontend.md) · [plugin.go](https://github.com/egoist/mygo/blob/main/plugin.go)
  - magpie：[repo @ 2cf5f35e](https://github.com/yetone/magpie/tree/2cf5f35e) · [插件作者指南](https://github.com/yetone/magpie/blob/main/site/public/docs/plugins.html) · `internal/pluginrt/pluginrt.go` · `docs/subsystems/plugin-runtime.md`
  - T3 Code：[repo @ 8ab6fe5](https://github.com/pingdotgg/t3code/tree/8ab6fe5) · `CONTRIBUTING.md` · `docs/user/providers-acp.md` · `docs/user/html-renders.md` · `docs/user/workflows.md` · `docs/user/appearance.md`
  - Orca：[repo @ 6b58a840](https://github.com/stablyai/orca/tree/6b58a840) · `docs/reference/plugin-manifest.md` · `plugin-authoring.md` · `plugin-host-api.md` · `plugin-catalog.md` · `plugin-isolated-frames.md` · `plugin-declarative-ui.md`
  - Cordis：[repo](https://github.com/cordiverse/cordis) · [Cordis primer](https://deepseek-harness.github.io/deepseek-harness/reference/cordis-primer)
  - Go plugin 的警告：[pkg.go.dev/plugin](https://pkg.go.dev/plugin) · MCP stdio transport：[spec](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports)

## 8. 名字与标识：GitHub 的 Invertocat 不能改来用

- **GitHub 的主 logo 叫 Invertocat**（官方 SVG 的 viewBox 为 98×96）：一个近圆的实心盘（黑底版是黑盘），用负形切出一只白猫的尖耳、圆脸、肩线，以及左下方一根卷起的尾巴。官方 [Brand Toolkit · Logo](https://brand.github.com/foundations/logo) 说它和 wordmark 只应使用白、黑（少数情况灰/绿），不得改色、改形、加效果。
- 更关键的是同一页的 Do-not 清单直接写了 **「Do not use any GitHub logo as the icon or logo for your … project」** 和 **「Do not modify the permitted GitHub logos」**；法务段说明 GITHUB、INVERTOCAT、OCTOCAT 是注册商标，OCTOCAT 设计受版权保护，未经书面许可不得改编或使用。**所以不能把它微调、改色成「小红猫」的图标。** 本仓库不收录任何 GitHub logo 文件，也不以它为设计底稿。
- **Git 的 logo 是另一个东西**：[git-scm.com/community/logos](https://git-scm.com/community/logos)。作者 Jason Long，[CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/)；图形是旋转 45° 的圆角橙色菱形，里面是一条三节点分支（顶上一个节点，分成向右和向下两路），**不是猫**。该许可允许改写和商用（需署名）；我们只借「分支的节点和连线」这个抽象概念做自己的图形，不直接使用 Git 官方 logo。
- **redcat 的 mark** 已定稿落盘于 [`assets/logo/`](../assets/logo/)：亮红 `#FF2347` 圆角方形内白色线描猫脸与 `redcat>_` 终端字标，完全原创，未参考或描摹 GitHub Invertocat / Octocat 或 Git 官方 logo。全项目 UI/UX 视觉基调以此标为真源，见 [docs/ui-ux.md](ui-ux.md)。
- 提到 GitHub 时只用普通文字链接；不用它的 logo 做应用图标、社交头像、装饰或「合作」暗示。README 注明 **Not affiliated with GitHub, Inc.**。
