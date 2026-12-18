# redcat mark

- `mark.png` — 主标。1024×1024 透明 PNG：亮红圆角方形（`#FF2347`）内用白色线条绘制猫脸与 `redcat>_` 字标，圆角外为透明；画布四周留 7.5% 透明边距，适配 macOS / Windows 应用图标、README 与品牌展示。
- `mark-256.png` / `mark-64.png` — README、侧栏与小图标尺寸（由主标等比导出）。
- `mark-on-dark.png` — 深色背景版本（与主标同一亮红 `#FF2347`，白色猫脸与字标在深色底上保持高对比）。
- `mark-mono.png` — 单色中性灰版本（红底映射为 `#161618`，白猫与字标映射为 `#F2F2F4`，用于单色与系统托盘等场景）。

设计隐喻对应 redcat（小红猫）的核心产品体验：**猫脸（redcat）+ 终端字标（`redcat>_`）**；同时保留旧版品牌交接中的暖纸、折角与 Editorial Red 交互语言，详见 [docs/ui-ux.md](../../docs/ui-ux.md)。

这是为 redcat **原创**的标志：不是 GitHub 的 Invertocat / Octocat，也不是 Git 官方 logo，没有包含或描摹任何第三方 logo 文件（依据见 [docs/design.md §8](../../docs/design.md#8-名字与标识github-的-invertocat-不能改来用)）。

**处理方式**：2026-12-18 新标定稿；由 1024×1024 原稿提取红色圆角方形内部并重建抗锯齿圆角遮罩（去掉白底与外缘白边），统一导出 `resources/icon.png` 与 `assets/logo/*`；`web/public/favicon.png` 同源导出。

Logo 版权与项目一致：[MIT](../../LICENSE)。
