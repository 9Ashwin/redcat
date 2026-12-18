# redcat plugin schema v1 — Draft 0.1

- [plugin.schema.json](plugin.schema.json) — `plugin.json` manifest 的 JSON Schema。
- [item.schema.json](item.schema.json) — `source.query` 的 Item 信封。

规范性说明看 [docs/plugin-spec.md](../../docs/plugin-spec.md)。本目录与协议都在 0.3 实装；`apiVersion: 1` 的最终文本以 0.3 发布时为准。

生成物不要手改：将来 Go 类型、`redcat plugin check` 与文档都由这里的 schema 生成。
