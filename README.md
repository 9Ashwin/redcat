<div align="right">
  <span>[<a href="./README.md">简体中文</a>]</span>
  <span>[<a href="./README.en.md">English</a>]</span>
</div>

<div align="center">
  <img src="assets/logo/mark-256.png" alt="redcat 小红猫" height="84" />
  <h1>redcat · 小红猫</h1>
  <p>本地优先、可插件化的桌面 GitHub 工作台，开源。<br />
  发现流、AI 速读、多源 AI 日报与个人工作区 — 打开即用，数据留在自己电脑里。</p>
  <p>
    <a href="https://github.com/9Ashwin/redcat/releases/latest">
      <img src="https://img.shields.io/github/v/release/9Ashwin/redcat?color=ff2347&label=%E4%B8%8B%E8%BD%BD" alt="Latest Release" />
    </a>
    <img src="https://img.shields.io/badge/macOS%20%2B%20Windows-v0.2.1-ff2347" alt="macOS + Windows" />
    <img src="https://img.shields.io/github/stars/9Ashwin/redcat?style=social" alt="Stars" />
    <img src="https://img.shields.io/github/forks/9Ashwin/redcat?style=social" alt="Forks" />
  </p>
  <h3>
    <a href="https://github.com/9Ashwin/redcat/releases/latest">下载最新版</a> ·
    <a href="#开始使用">开始使用</a> ·
    <a href="#界面预览">界面预览</a> ·
    <a href="#为什么选-redcat">特性</a> ·
    <a href="docs/plugin-authoring.md">插件开发</a> ·
    <a href="CHANGELOG.md">更新日志</a>
  </h3>
  <img src="docs/screenshots/overview.png" alt="redcat 工作台总览" width="960" />
</div>

## redcat 是什么？

redcat 是一个面向开发者的开源本地桌面工作台。外层是轻量壳子，**GitHub** 与 **AI 日报** 都是可切换的第一方插件 — 不需要部署后端，也不把你的账号和 API Key 交给任何第三方服务器。

用内置的零配置 GitHub 验证码登录（或自动复用本机 `gh` 认证），几秒内即可浏览暖纸瀑布流发现页、真实 Star、看通知/PR/Issue；点开任意仓库即可流式生成 AI 速读与 README 预览，并可按需机翻 README、随时切回原文。

接入你本机已有的 **Claude Code / Codex / OpenCode / Antigravity (`agy`)**，或填入 **OpenAI / Anthropic / Gemini**（支持 models.dev 300+ 供应商）的 API Key，即可每日聚合 GitHub、Hacker News、arXiv 与 AI 博客生成结构化 AI 日报。

## 开始使用

### 直接下载（推荐）

前往 [**GitHub Releases (Latest)**](https://github.com/9Ashwin/redcat/releases/latest) 下载安装包（含 `SHA256SUMS.txt`）：

从 v0.2.4 起，Windows 安装版可在「设置 → 检查更新」一键更新。应用校验安装包后退出，安装失败时恢复上一版。旧版本可从发布页下载安装包，关闭 RedCat 后覆盖安装。

- **macOS（Apple Silicon + Intel 通用）**：下载 `redcat-<version>.dmg`，把 `redcat.app` 拖入「应用程序」后打开。
- **Windows**：下载 `amd64` 或 `arm64` 安装器（CI 自动构建，欢迎反馈实机体验）。

> **macOS 首次打开提示**：安装包目前为 ad-hoc 签名，首次打开如遇系统拦截，请在「应用程序」中**右键 → 打开**；若系统提示「已损坏」，在终端执行一次：
> ```bash
> xattr -cr /Applications/redcat.app
> ```

### 连接 GitHub（2 步完成）

1. 如果本机已用 `gh auth login` 登录过，redcat 启动时会自动识别，**无需任何配置**。
2. 未安装 `gh` 的用户：点击「连接 GitHub」→ 自动生成并复制 8 位验证码 → 点击「在 GitHub 打开」粘贴确认即可登录（内置公开 Device Flow Client ID，Token 仅存系统钥匙串）。

<details>
<summary><strong>从源码运行、打包与开发者配置</strong></summary>

要求：Go 1.27+、Node.js 24+、pnpm 11（桌面壳固定 MyGo `1.0.0-beta.14`）。

```bash
git clone https://github.com/9Ashwin/redcat.git
cd redcat
pnpm install --frozen-lockfile
pnpm dev                                              # 开发模式：Vite + host + 桌面窗口
```

构建与本地安装：

```bash
pnpm exec mygo build -platform darwin/universal       # 打包 macOS universal app + DMG
make install-macos                                    # 安装到 /Applications/redcat.app
make check                                            # 完整检查：typecheck + lint + i18n + go test + build
```

常用环境变量（均可选）：

| 变量 | 作用 |
| --- | --- |
| `REDCAT_GITHUB_CLIENT_ID` | 覆盖内置的公开 GitHub OAuth App Client ID |
| `REDCAT_GITHUB_TOKEN` / `GITHUB_TOKEN` | 进程级 GitHub Token（不落盘） |
| `REDCAT_STATE_DIR` | 自定义本地状态与缓存目录（默认 `os.UserConfigDir()/redcat`） |

项目结构：

```text
cmd/redcat/                 MyGo 桌面壳入口
internal/host/              loopback API、一次性 token 校验、插件注册、状态与媒体代理
internal/modules/ai/        通用 AI 模块（CLI + OpenAI/Anthropic/Gemini + 流式输出）
internal/modules/github/    GitHub 发现流、SSE 流式加载、Device Flow、README 与 AI 速读
internal/modules/modelcatalog/  models.dev 300+ 供应商目录缓存与归一化
internal/modules/translate/ README 机翻（Bing / Google / 已配置模型 + 片段缓存）
internal/plugins/           第一方插件（github、ai-digest）与 manifest 注册
web/                        React 19 + Vite 前端（双语 i18n、整套色板轮转）
packages/ui/                纯展示设计系统（tokens.css、DESIGN.md、组件与 hooks）
```

</details>

## 为什么选 redcat？

- **开箱即用的 GitHub 体验**：内置公开 OAuth Client ID 验证码登录 + 自动检测本机 `gh`，Token 与模型 API Key 仅存系统钥匙串，不写明文、不经中转服务器。
- **流式加载，秒开不卡**：发现流与详情页 AI 速读均支持 SSE 渐进渲染，搭配本机持久化缓存（15 分钟新鲜期 + 后台静默刷新 + 失败回退），重启即看。
- **README 按需翻译**：参考 DSH 思考翻译插件，支持 Bing / Google 免密钥机翻或已配置模型；按空行分段保留格式，本机缓存 7 天；详情页一键切换原文 / 译文，失败保留原文并可重试；设置里选择翻译服务与目标语言。
- **多源 AI 日报**：并发抓取 GitHub、Hacker News、Hugging Face Papers、arXiv 与 AI 博客，7 日跨日去重、模型筛选与结构化撰写，支持按月归档与本周主题筛选。
- **自带通用 AI 引擎**：自动发现但不擅自导入本机 CLI（Claude Code / Codex / OpenCode / `agy`），内置 models.dev 300+ 模型供应商预设，也支持一键关闭 GitHub AI 仅保留规则速读。
- **暖纸美学与整套换肤**：默认图标红 `#ff2347` 暖纸浅色 / 深色主题，支持自定义任意主题色并联动派生整套画布、卡片、海报与高亮色板；完整中英双语 + 应用内检查与一键更新。

## 界面预览

| 发现流（暖纸四列瀑布流） | 详情弹窗（流式 AI 速读 + 可翻译 README） |
| :---: | :---: |
| <a href="docs/screenshots/home-light.png"><img src="docs/screenshots/home-light.png" alt="暖纸编辑流发现页" width="100%" /></a> | <a href="docs/screenshots/detail-light.png"><img src="docs/screenshots/detail-light.png" alt="GitHub 详情弹窗与 README 译文" width="100%" /></a> |

| AI 日报（多源聚合与按月归档） | 整套色板轮转（靛蓝主题） |
| :---: | :---: |
| <a href="docs/screenshots/digest.png"><img src="docs/screenshots/digest.png" alt="AI 日报插件" width="100%" /></a> | <a href="docs/screenshots/palette-indigo-overview.png"><img src="docs/screenshots/palette-indigo-overview.png" alt="靛蓝配色工作台总览" width="100%" /></a> |

<details>
<summary><strong>查看更多截图（深色主题 / 模型设置 / 英文界面 / 收藏）</strong></summary>

| 模型提供商与 CLI 发现 | 模型 API（models.dev 供应商预设） |
| :---: | :---: |
| <a href="docs/screenshots/ai-settings.png"><img src="docs/screenshots/ai-settings.png" alt="模型提供商设置" width="100%" /></a> | <a href="docs/screenshots/ai-providers.png"><img src="docs/screenshots/ai-providers.png" alt="模型 API 设置" width="100%" /></a> |

| 英文界面 | 深色主题 |
| :---: | :---: |
| <a href="docs/screenshots/overview-en.png"><img src="docs/screenshots/overview-en.png" alt="英文工作台总览" width="100%" /></a> | <a href="docs/screenshots/home-dark.png"><img src="docs/screenshots/home-dark.png" alt="深色主题发现流" width="100%" /></a> |

更多页面：[设置弹窗与翻译配置](docs/screenshots/settings.png) · [配色方案](docs/screenshots/palette-dialog.png) · [折角收藏](docs/screenshots/saved.png) · [靛蓝详情页](docs/screenshots/palette-indigo-detail.png)

</details>

## 文档与扩展

- [插件开发指南](docs/plugin-authoring.md) · [外部插件规范（0.3 草案）](docs/plugin-spec.md) · [设计系统 tokens](packages/ui/DESIGN.md)
- [贡献指南](CONTRIBUTING.md) · [更新日志](CHANGELOG.md) · [安全策略](SECURITY.md) · [支持说明](SUPPORT.md)

## 项目状态

![License](https://img.shields.io/github/license/9Ashwin/redcat) ![Last Commit](https://img.shields.io/github/last-commit/9Ashwin/redcat) ![Issues](https://img.shields.io/github/issues/9Ashwin/redcat) ![Pull Requests](https://img.shields.io/github/issues-pr/9Ashwin/redcat)

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=9Ashwin/redcat&type=Date)](https://star-history.com/#9Ashwin/redcat&Date)

## Contributors

<a href="https://github.com/9Ashwin/redcat/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=9Ashwin/redcat" alt="Contributors" />
</a>

---

**LICENSE**: [MIT](LICENSE)

redcat 与 GitHub, Inc. 无关联。GitHub 及相关名称是其各自所有者的商标；redcat 标志为原创作品，见 [assets/logo](assets/logo/)。
