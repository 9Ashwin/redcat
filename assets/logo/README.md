# RedCat mark

- `mark.png` — 主标。1024×1024 透明 PNG：黑色猫头剪影；左右胡须各由三个圆点和直线组成（一根主干分两路，像最小的 git 分支图）；唯一的彩色是朱红色鼻尖。
- `mark-256.png` / `mark-64.png` — README 与界面用的小尺寸。
- `mark-on-dark.png` — 深色背景用的白身版本（保留红鼻尖）。
- `mark-mono.png` — 单色黑版本（鼻尖并入黑色，用于单色场景）。

这是为 RedCat（小红猫）**原创**的标志：不是 GitHub 的 Invertocat / Octocat，也不是 Git 的菱形 logo，没有包含或描摹任何第三方 logo 文件。GitHub 的 logo 是注册商标，其品牌规范明确不允许改作自己的项目图标、不允许改形改色（依据见 [docs/design.md §8](../../docs/design.md#8-名字与标识github-的-invertocat-不能改来用)）。Git 的 logo 由 Jason Long 以 CC BY 3.0 授权，可改写但需署名；我们只借用了「分支的节点和连线」这一抽象概念，图形本身原创。

**生成过程**：2026-12-18 用 Codex CLI 内置的 imagegen（`image_gen`）技能生成候选，选中猫头剪影那一张；再用 Pillow 依 alpha 边界裁切、居中、留约 7.5% 边距并缩到 1024×1024，另做了白色与单色变体。生成时的 prompt（候选 1，原样）：

> 黑色猫头剪影，左右胡须由 3 个圆点和直线组成，像一条简单的 git 分支（fork）图；可有一个很小的朱红色鼻尖或圆点点缀。扁平矢量风格，粗而干净的形状，无渐变、无阴影、无纹理；没有文字、没有字母、没有 watermark；正方形内居中，四周留白足够；缩小到 32px 仍能辨认。primary 用近黑色 #111111。原创设计，不要模仿 GitHub 的 Invertocat / Octocat，不要用任何现有品牌 logo。

Logo 版权与项目一致：[MIT](../../LICENSE)。
