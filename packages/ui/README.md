# @redcat/ui（规划）

纯展示的 React 19 + Tailwind CSS v4 设计系统，由 `web/` 通过 pnpm workspace 引用。

- 边界、包内四层、token 规则与工程纪律见 [docs/design.md 的 §5.7](../../docs/design.md#57-redcatui一个纯展示的-ui-包)。
- 视觉与 UI/UX 基调（暖纸白 / 深岩炭 + 朱红强调色 `#F23E34` / `#FF5247` + 叠层卡片与折角微隐喻 + 完整语义 token 映射）见 [docs/ui-ux.md](../../docs/ui-ux.md)。
- 0.1 起步顺序：`tokens.css` → Button / IconButton / SearchField / Badge / Tabs / Dialog / Toast / EmptyState → `AppShellLayout` → `FeedMasonry` / `FeedCard` / `DetailDrawer`。
- 0.1 不引入单独构建与 Storybook；用一个 dev-only playground 检查 light/dark、键盘和各状态。
- 实现时先建 `package.json`（private；exports `.`、`./tokens.css`、`./components`、`./hooks`）与 `src/tokens.css`，再逐个加原语。

尚未实现——这个 README 只固定包的位置和边界。
