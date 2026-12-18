# redcat 视觉与 UI/UX 基调（v0.1）

> 2026-12-18 · 真源：`packages/ui/src/tokens.css`。组件不写死颜色/圆角，必须消费语义 token。

## 1. 气质

**暖纸底上的编辑流（Warm Paper & Editorial Feed）**：白色内容面、暖米色画布与侧栏、深红强调色、圆角媒体、柔和的手感荧光笔标题。redcat 自己的 logo（亮红圆角方形 + 白色猫脸与 `redcat>_` 字标）仍是品牌锚点，不出现 GitHub logo 或第三方产品名。

- 信息流是主角：封面 / 文字海报占视觉面积，标题最多两行，作者与爱心计数退到 12px 辅助层。
- 深红 `--accent` 只用于主按钮、当前激活下划线、关键红点和收藏态，不铺满导航或卡片底色。
- 暖纸色不等于低对比：正文、辅助、占位三层 ink 仍保持清晰的 AA 层级。

## 2. 色彩 Token

### Light（默认）

| Token | 值 | 用途 |
| --- | --- | --- |
| `--bg-canvas` | `#f7f5f1` | 画布与左侧栏底色，暖纸色 |
| `--bg-surface` | `#ffffff` | 弹窗内容列、搜索胶囊、卡片按钮 |
| `--bg-subtle` | `#f1efea` | 导航激活底、建议胶囊底、分页加载按钮 |
| `--bg-inset` | `#f5f5f5` | 详情左侧视觉舞台的留白底色（中性浅灰） |
| `--border-subtle` / `--border-strong` | `#e7e5e1` / `#d6d3cd` | 发丝分割线 / 悬停与聚焦描边 |
| `--ink-primary` / `--ink-secondary` / `--ink-muted` | `#1c1b19` / `#5a5752` / `#8a8680` | 标题 / 正文摘要 / 辅助信息 |
| `--accent` / `--accent-strong` / `--accent-soft` | `#ff2347` / `#ff2347` / `rgba(255,35,71,.10)` | 图标红（与 `assets/logo` 新标一致的亮红 `#FF2347`）：主按钮、激活下划线、未读角标、折角收藏同色；深色也保持同一红色 |
| `--link` | `#d11433` | 话题标签、README 错误重试等文本链接；图标红的深色无障碍变体（白底对比度 5.4:1） |
| `--status-success` / `--status-warning` / `--status-danger` | `#1f8a4c` / `#b86b00` / `#b9102c` | 同步通过 / 限流提示 / 错误（错误红同属图标红色系） |
| `--overlay` | `rgba(0,0,0,.36)` | 弹窗遮罩 |
| `--shadow-panel` | `0 2px 8px rgba(0,0,0,.08), 0 32px 80px -24px rgba(0,0,0,.2)` | 详情与设置弹窗 |

### Dark

`--bg-canvas #101114`、`--bg-surface #17181c`、`--bg-subtle #1f2127`、`--bg-inset #131417`、`--bg-elevated #24262e`；`--ink-primary #f2f1ee`、`--ink-secondary #a3a09a`、`--ink-muted #6e6c67`；`--accent #ff2347`、`--accent-strong #ff2347`、`--accent-soft rgba(255,35,71,.18)`、`--link #ff8a9a`、`--status-danger #ff6b7f`。`prefers-color-scheme: dark` 且未显式选择主题时使用同一套暗色。

### 媒体上文字与胶囊

`--media-pill-bg rgba(17,17,20,.55)`、`--media-pill-ink #ffffff`；图片上的语言胶囊使用 `color-mix(oklab, var(--bg-surface) 82%, transparent)`，暗色下依然可读。

## 3. 卡片：编辑流瀑布流

- 桌面 `≥1280px` 四列，`lg` 三列，`sm` 两列，手机单列；列间距 `--feed-gap: 20px`；CSS columns，卡片 `break-inside: avoid`。
- **封面**：`--radius-cover: 16px` 圆角，默认 `aspect-[4/3]`，`object-cover`，hover 轻微放大（`1.02`，200ms，`prefers-reduced-motion` 下关闭）。没有可用 README 图片时改用文字海报（不再使用 GitHub 默认 OG 白卡）。
- **文字海报（`PosterCover`）**：五套主题按仓库名 hash 选择，背景色为白色与主题色的 `color-mix`，并用深一号的同色系做引号/标题、荧光笔用 `linear-gradient(transparent 56%, 高亮色 58%)` 只划过标题中段：
  - Lavender：`--poster-tint-lavender`，高亮 `--poster-highlight-amber`，引号与末行短线；
  - Cream：`--poster-tint-cream`，高亮 `--poster-highlight-mint`；
  - Mint：`--poster-tint-mint`，高亮 `--poster-highlight-sky`；
  - Sky：`--poster-tint-sky`，高亮 `--poster-highlight-yellow`；
  - Notes：`--poster-tint-notes`，左上 `‹ Notes`、右上语言 chip 与底部分割线，5% 暖 tint，高亮 `--poster-highlight-notes`。
- **图片封面叠加**：左上语言胶囊（语言色点 + 名称）；右上 `+N` 星标计数胶囊（在折角左侧，`--media-pill-bg` 半透明深色 + 白字，`tabular-nums`）；`title` 属性说明是已获得 Star 总数。数字按 `formatCompact` 缩写（≥1k 用 k、≥10k 用万）。
- **折角收藏（redcat 品牌签名）**：右上 16px 折角，已收藏为深红实心；未收藏仅 hover/focus 显灰轮廓。`button` 尺寸 36px，`aria-pressed`，点按不触发打开卡片。键盘 `S` 同步。
- **卡片脚注**：`px-1 pt-2.5`，标题 `14px / 1.45 / font-medium` 两行截断；下方 `12px` 行左侧 20px 圆形头像 + 用户名，右侧 **爱心（`Heart`）描边图标** + Star 计数（不是星形图标）。可选 `reason` 行仅在跟随动态出现，11px muted。
- 聚焦态：`ring-2 ring-[var(--accent)] ring-offset-2 ring-offset-[var(--bg-canvas)]`；卡片 `tabIndex=-1`，通过 `J/K` 由应用移动焦点，Enter/Space 打开。

## 4. 详情弹窗（对齐编辑流的双栏比例）

- 桌面居中 `w-[min(94vw,1060px)]`，高度显式写 `height: min(760px, calc(100dvh - 7.5rem))`（不依赖 `h-full` 百分比解析），外框 `rounded-[20px]`、1px 暖发丝边、`--shadow-panel`，覆盖 `--overlay` 并带 2px backdrop blur。遮罩留白 `pt-20 pb-10`（小屏 `pt-16 pb-8`）；即便浏览器窗口被 Dock 压低或不能拉满，底栏也始终留在视口内，底部至少保留 40px 呼吸位，不贴边、不被裁切。
- **左上悬浮关闭按钮**：`fixed top-7 left-7`，40px 圆形白色 90% 底 + 发丝 ring；`autoFocus`，`Esc` 与点遮罩都可关闭。
- **左视觉舞台**：`flex-1`（约 620px 宽）`bg-[var(--bg-inset)]`，图片 `object-contain` 填满并居中；无图片时显示大号文字海报（`PosterCover large`，更大的边距与 26px 标题）。窄屏（<md）隐藏左舞台，内容列占满。
- **右内容列**：固定 `440px`，`bg-[var(--bg-surface)]`，左侧发丝边；三段式：固定作者栏 / 可滚动内容 / 固定底栏。
  - 作者栏：36px 圆头像 + 14px 用户名 + 11px 等宽仓库名；右侧深红胶囊主按钮「打开 GitHub」（唯一实心深红动作）。
  - 滚动内容：18px 速读标题（有 AI 结果用 `hookTitle`，否则用卡片标题）；摘要 `text-[14px] leading-[1.65]`，首句 primary、正文 secondary；亮点项目圆点列表；规则速读时显示 11.5px 提示与「配置 AI 工具」链接；输入中显示三行脉冲骨架。
  - 话题标签：`#topic` 列表使用 `--link` 色，最多 10 个。
  - 元信息行：分类 · 语言 · 爱心 + Star 数 · 绿色 `+N`（平均每天新增 Star，`title` 解释）；右侧 BrainCircuit 图标 +「刷新速读 / 分析中…」（11.5px，加载时旋转，禁用）。
  - README 区：12px 标题 + 等宽/斜体数字字数（`N 字`）；加载文案「正在读取 README…」；无 README 显示「该项目没有 README。」；失败提供重试；正文为清理 Markdown 后的 12.5px/1.72 可滚动纯文本（此处不渲染 HTML / 远程图片）。
  - 底栏：左侧两个 32px 胶囊次按钮「收藏 / 已收藏」「复制链接」（`bg-subtle`，hover 变 inset）；右侧爱心 + Star 数、GitFork + Fork 数、外开图标按钮（`ExternalLink`）。全部 `tabular-nums`。
- 锁定滚动：弹窗内仅右列 README 滚动；Esc、遮罩点击、关闭按钮统一走 `onClose`。打开时取消旧请求（`AbortController`）；每个 repo key 对应新实例。

## 5. 外壳、导航与头部

- `AppShellLayout`：全高 flex。左侧栏 `--sidebar-width: 208px`，**与画布同为暖纸色 `--bg-canvas`**，右侧发丝分割线；主区 `flex-1` 自己管理滚动。
- **侧栏**：顶部 redcat 原标（34px）+ `redcat` 19px 粗体 + 「小红猫 · 本地优先工作台」11px（English：`redcat` / `Local-first workspace`）；主导航（首页 / 关注 / 最新 / 收藏）与「我的 GitHub」分组（通知 / 待审 PR / 我的 PR / Issue / 账户 / 仓库入口）使用 40px 高胶囊行、18px lucide 描边图标。账户入口显示 `mediaSrc(avatar)` 圆形头像 + 登录名（未登录则显示钥匙图标 +「连接 GitHub」），不再显示「我 · 仓库」文案。分组底部分割线下只保留一个「设置」（Settings 图标）与 `v0.1.0 · 本地优先` 版本行；AI 工具、刷新、主题、语言、配色都收进设置弹窗（`⌘K` 命令面板仍可直接调用）。未读通知红点用 `--accent` 底白字。
- **头部（发现页）**：`DiscoverHeader` 在内容区顶部居中放置 44px 高的白色胶囊搜索框（`SearchField pill`，`max-w-[560px] xl:max-w-[620px]`，⌘K 提示）。右上角不再放账户 chip。非收藏页显示时间窗分段（首页用 `24h 热榜 / 3天 / 7天`，其他页用短标签）与语言下拉（`全部语言`）。首页额外显示频道横排下划线 tab：`推荐 / AI / 效率 / 桌面 / 前端 / 后端 / 工具 / 其他`，激活为 2.5px 深红短线。收藏页隐藏筛选行。
- **信息流页眉**：一行 12px 辅助信息，左侧为当前上下文说明，右侧显示缓存标记、结果数、更新时间（等宽数字）。
- **空态 / 骨架 / 错误**：居中的 EmptyState 带图标、标题、说明和单个主要动作；加载时 12 个两行骨架列；错误卡片带重试。列表尾部若还有下一页，用 `IntersectionObserver` 距底 720px 自动触发加载更多；末页显示「共 N 个开源项目」和键盘提示。

## 6. AI 工具设置与登录弹窗

- `AISettingsDialog`：`z-80` 遮罩 + 最大 620px 圆角面板，`max-h-[min(90vh,780px)]`，头部标题/说明 + 关闭；内容可滚动。首选项 `select`（自动先 Claude Code / Claude Code / Codex CLI）；每个 provider 卡片含图标、状态徽章（已自动发现并导入 / 自定义路径已导入 / 未检测到）、路径与版本（等宽 11px）、启用 checkbox、自定义路径与模型输入（留空自动）；底部「重新检测 / 关闭 / 保存配置」。错误显示在内容区内。
- `ConnectGitHubDialog`：480px 面板。流程：检查登录方式 → 未配置 Client ID 时显示配置说明与 `gh`/`GITHUB_TOKEN` 兜底 → 已配置时显示可选 `repo` 权限复选框与「获取 GitHub 验证码」→ 大字等宽一次性代码、`在 GitHub 打开`、`复制验证码`、自动轮询提示、重新获取。轮询节奏按服务端 `interval`（`slow_down` 会再加 5s），过期的验证码自动停止并提示重新获取；成功通过 toast 提示并回调刷新 profile。所有关闭路径统一清理 `setTimeout`。
- 两种弹窗都锁定 `role="dialog"`、`aria-modal`，点击遮罩关闭，`Esc` 关闭；打开任一弹窗时全局键盘导航暂停。

## 7. 0.2 工作台壳子与配色补充

- **顶层是工作台**：左侧栏顶部「工作台」分组固定列出总览、GitHub 插件、AI 日报插件；GitHub 的首页/关注/最新/收藏与「我的 GitHub」二级导航仅在 GitHub 插件激活时显示。默认启动进入总览；总览包含连接状态、未读数、收藏数、模型提供商可用数 / 首选 / 已发现列表、今日 AI 日报摘要、工作区插件卡片与常用入口。插件页通过 `/api/plugins` manifest 的 `primary` 进入。
- **图标红与整套色板轮转**：默认强调色为 `#ff2347`（与新标同色，浅/深色同一值），主按钮、激活下划线、未读角标、折角收藏、AI 日报重点标记都使用它；文本链接用同色系深红 `#d11433`（暗色 `#ff8a9a`），错误红 `#b9102c`，避免蓝色链接与红色按钮混用。设置 →「配色方案」（命令面板也可打开）：6 个预设（图标红（默认）、靛蓝、天青、青柠、琥珀、紫藤）+ 任意 `#rrggbb`；选择非默认色时 `accent.ts` 的 `buildAccentScheme` 按所选色相派生整套色板：`--bg-canvas` / `--bg-surface` / `--bg-subtle` / `--bg-inset` / `--bg-elevated`、`--border-subtle` / `--border-strong`、`--ink-primary` / `--ink-secondary` / `--ink-muted`、`--link`，以及 `--poster-tint-*` / `--poster-ink-*` / `--poster-highlight-*`（五套海报与高亮按默认色到所选色的色相偏移轮转）；`--accent` / `--accent-strong` 保留精确所选色，`--accent-soft` 按主题透明度混色，`--ink-on-accent` 按亮度自动取深/浅，浅色与深色各生成一套明度。值写入 host state `accentColor`，切换浅/深色时重新派生；恢复默认会移除全部内联覆写，回到 tokens.css 暖纸 + 图标红。圆角与排版不变。
- **AI 设置引导**：顶部三步引导「① 只发现 → ② 导入并启用 / 填写自定义路径或 API 配置 → ③ 保存」；CLI 徽章区分「已发现 · 待导入」与「已导入并启用」，未导入时不显示为可用。模型 API 卡片提供协议（OpenAI 兼容 / Anthropic Messages / Gemini）、默认 Base URL、来自 `/api/ai/catalog` 的模型 datalist、只写的 API Key 与多行自定义请求头；`agy` 卡片注明经 `agy acp` 无 fs/terminal 权限调用。
- **设置弹窗与双语**：单一设置弹窗分「外观（主题 / 语言 / 配色方案）/ AI（模型提供商）/ 工作区（刷新当前页面）」三组图标行，底部只留版本与关闭；中英切换在设置与命令面板可用。总览只保留「浏览 GitHub / 打开 AI 日报」两个动作，卡片与插件卡片仅保留必要短句与图标，避免高密度解释文案。截图位于 `docs/screenshots/`，被 `README.md` / `README.en.md` 引用。
- **GitHub 登录设置**：设置弹窗顶部「GitHub」组——账号行显示 `@login · 来源`（`keychain` 钥匙串 Device Flow / `gh` CLI / `env` 环境变量；点击打开 `ConnectGitHubDialog`）、未登录显示「未登录」、`OAuth Client ID` 输入（公开 Client ID，存 host state `githubClientId`；`github.Service.SetOAuthClientID` 热更新 `AuthOptions` 与 Device Flow，留空回退 `REDCAT_GITHUB_CLIENT_ID`）与「退出登录」；本地 `gh` 登录自动检测并使用（不再提供手动勾选开关，路径兜底 `/opt/homebrew/bin` 等目录）。退出登录：先持久化 `githubDisableGhCli:true`，再调用 `/api/github/auth/logout` 删除钥匙串令牌并关闭 gh 兜底，因此本机有 gh CLI 时也能真正退出，之后可直接走 Device Flow；环境变量令牌来源时隐藏退出按钮并显示「令牌来自环境变量，应用内无法退出」。设备流成功后 `finishDeviceLogin` 写钥匙串并优先于 gh。已实测：环境变量来源下账号行显示 `@Ashwin · 环境变量`、退出按钮隐藏、开关持久化 `githubDisableGhCli` 并回读；Go 单测覆盖钥匙串登录→退出后 `authToken==""` / `AuthSource=="none"`、`useGhCLI=false`、环境变量令牌退出后仍为 env。
- **弹窗内 3 步向导（默认 Device Flow）**：未配置 Client ID 时 `ConnectGitHubDialog` 显示「首次连接只需 3 步」——①「在 GitHub 创建 OAuth App」按钮（host `POST /api/system/open` 调系统浏览器），列出带复制图标的 `Application name / Homepage URL / Redirect URI` 和「勾 Enable Device Flow；取消 Expire user access tokens」；② 粘贴 Client ID 后主按钮「保存并获取验证码」保存 Client ID 并直接进入 Device Flow（`获取 GitHub 验证码`），无需 Client Secret；「浏览器一键授权（可选）」折叠项才显示 Client Secret 输入与「保存并用浏览器授权」，保存后切到浏览器授权模式。已有 Client ID（含已存 Secret）时打开弹窗默认仍为验证码登录，可在底部切到浏览器一键授权；Device Flow-only 状态可切回向导配置 Secret。实测：空配置 → 填 Client ID → 保存并获取验证码 → 进入「获取 GitHub 验证码」；以及填 Client ID+Secret → 保存并用浏览器授权 → 切到「在浏览器中授权 GitHub」，state 不含 Secret。
- **浏览器一键授权**：Client ID + Client Secret 都配置后，`ConnectGitHubDialog` 默认进入浏览器授权模式（`AuthOptions.browserFlow`）：说明一句、可选 `repo` 勾选、主按钮「在浏览器中授权 GitHub」、底部文本按钮切换「改用验证码登录（Device Flow）」。点击时同步预开 `about:blank` 标签再导航到 host 返回的 `authorizeUrl`（避免被弹窗拦截），等待页显示 spinner、可「重新打开授权页 / 取消」，每秒轮询 `/api/github/auth/browser/status`。host：`POST /api/github/auth/browser/start` 生成 PKCE `S256` + `state` 与 `http://127.0.0.1:<随机端口>/` 回调；GitHub 授权后浏览器回 root `?code&state`，host 根 handler 校验 `state` 后与 GitHub 交换 token（`client_secret` 只由 host 携带、只存系统钥匙串 `github-oauth-client-secret`、不写 `state.json`/不回显），写钥匙串并保存登录；回调页为独立暖纸 HTML 成功/失败页；轮询已测：启动→等待→取消回调→UI 错误并停止轮询。设置页 Secret 为 password 输入 +「保存」/清除图标，仅展示 `hasClientSecret`。

- **AI 日报视图**：主区左侧内嵌 220px 期号归档（按月折叠、当前激活左红条、`今天` 徽标），顶部工具条含上一期/下一期、当前标题、`N 条信源`、降级徽标、关键词搜索、`晨报视图 / 原文` 分段与刷新（窄屏用日期下拉代替归档栏）；下方为本周主题 chips。晨报卡片依次为元信息/标题/摘要/标签/降级横幅/生成提示折叠、`今日核心信号`（编号 + 加粗 lead + 正文 + 引用块式「可借鉴」）、`精选项目与论文`（来源筛选胶囊 + 两列卡片 + GitHub 项目 Star 爱心）、`分领域动态`（分组面板）、`原始信息源索引` 与底栏（规则/模型引擎说明 + 重新生成/回到今日）。原文视图用安全 React Markdown 渲染（标题、有序/无序列表、引用、表格、链接、粗体、行内代码），不开 `dangerouslySetInnerHTML`。截图 `docs/screenshots/digest.png`。


## 7. 动效与无障碍

- `--motion-fast: 140ms`，`--motion-ease: cubic-bezier(.2,0,0,1)`；按钮/导航/收藏折角通过 `.rc-transition` 过渡颜色、背景、边框、阴影、transform、opacity。
- 悬停只做轻微放大或颜色变化，不做弹跳与发光。全局 `prefers-reduced-motion: reduce` 将动画与过渡降到 0.01ms，卡片放大在 `motion-reduce:transform-none` 下关闭。
- 滚动条使用 `--scrollbar-thumb`（细圆角）；`.rc-scroll` 含 `overscroll-behavior: contain`。
- 所有图标按钮带 `aria-label` 或可见文字；选中状态用 `aria-current="page"` / `aria-pressed` / `aria-selected`；异步区域用 `aria-live="polite"`；焦点环使用 `--focus-ring`。
- 字体栈：系统无衬线 + PingFang/Segoe/微软雅黑，等宽用于仓库名、数字、CLI 与快捷键；数字默认 `tabular-nums`。

## 8. 明确不做

- 不把文字海报换回默认 GitHub OG 卡片；不引入第三方产品 logo 或 GitHub logo 图标。
- 不在卡片底部使用星形图标充当互动计数（互动统一用爱心）。
- 不新增组件内硬编码色值；不把深红铺满导航、信息流背景或横向渐变。
- 不给外部数据源或 README 任意 HTML/CSS 执行能力。
